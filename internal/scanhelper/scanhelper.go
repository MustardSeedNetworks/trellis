// SPDX-License-Identifier: BUSL-1.1

// Package scanhelper carries Wi-Fi scans from the signed-in user's scan helper
// to the trellisd service (ADR-0015 #7).
//
// Windows grants WLAN scanning to a user's Location consent, which a service
// never holds. So the service listens, a helper running in the console user's
// session connects, and the service sends it requests over that one
// connection: scan an adapter, or read the Location consent. The protocol is
// newline-delimited JSON, one reply per request, and the service sends one
// request at a time.
//
// The transport and the peer checks are the caller's: [Server.Serve] takes a
// listener and a check for each connection, and [Run] a dialer and a check of
// the server, so this package is the same on every OS and tested on all of
// them.
package scanhelper

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
)

// Operations a request names.
const (
	OpScan    = "scan"
	OpConsent = "consent"
)

// Kinds of failure a reply names, so the service reports the capture error the
// helper hit rather than a string.
const (
	kindPermission  = "permission"
	kindNoInterface = "no_interface"
	kindServiceOff  = "service_off"
	kindAborted     = "aborted"
)

// Remedy is the next step when no helper is connected.
const Remedy = "Sign in to Windows on this computer. Trellis's scan helper starts at sign-in " +
	"and scans as you, because Windows ties Wi-Fi scanning to your Location setting."

// ErrNoHelper means no signed-in user's scan helper is connected.
var ErrNoHelper = errors.New("no scan helper is connected: nobody signed in to this computer is running Trellis's scan helper")

// maxLine bounds one message: a dense floor's scan is a few hundred networks.
const maxLine = 4 << 20

// requestTimeout bounds a request whose context has no deadline. A Windows
// scan waits for its completion notification for at most a few seconds.
const requestTimeout = 30 * time.Second

// Request is what the service asks.
type Request struct {
	Op string `json:"op"`
	// Adapter is the interface GUID to scan; empty is the first one.
	Adapter string `json:"adapter,omitempty"`
}

// Response is the helper's answer.
type Response struct {
	Networks []wifi.ScannedNetwork `json:"networks,omitempty"`
	Receiver wifi.Receiver         `json:"receiver,omitzero"`
	// HardwareAddr is the receiver's, which its own JSON leaves out.
	HardwareAddr string `json:"hardwareAddr,omitempty"`
	// Proven is left out by a helper that does not know it, and empty when it
	// proves nothing.
	Proven  *wifi.ProvenBands `json:"provenBands,omitempty"`
	Consent capture.Consent   `json:"consent,omitempty"`
	Error   string            `json:"error,omitempty"`
	Kind    string            `json:"kind,omitempty"`
}

// Server is the service's end: it keeps the newest verified helper and sends
// it requests.
type Server struct {
	verify    func(net.Conn) error
	onConnect func()

	// mu serializes requests: a reply carries no ID, so only one may be in
	// flight.
	mu   sync.Mutex
	conn *helperConn

	// connMu guards conn for Serve's replacement, which must not wait for a
	// request in flight on the old connection.
	connMu sync.Mutex
}

type helperConn struct {
	net.Conn
	reader *bufio.Reader

	// consent is the consent the helper last reported, which every reply
	// carries, for a read that arrives while a scan holds the connection.
	consent atomic.Int64
}

func newHelperConn(conn net.Conn) *helperConn {
	c := &helperConn{Conn: conn, reader: bufio.NewReaderSize(conn, 64<<10)}
	c.consent.Store(int64(capture.ConsentUnknown))
	return c
}

// NewServer returns a server that admits a connection only when verify
// accepts it, and calls onConnect after each admitted one.
func NewServer(verify func(net.Conn) error, onConnect func()) *Server {
	return &Server{verify: verify, onConnect: onConnect}
}

// Serve accepts helpers until ctx ends, then closes the listener and the
// current helper. A newer helper replaces the one connected before it.
func (s *Server) Serve(ctx context.Context, ln net.Listener) error {
	ln = httpserver.RetryAccept(ln, slog.Default())
	stop := context.AfterFunc(ctx, func() { _ = ln.Close() })
	defer stop()
	defer s.replace(nil)
	for {
		conn, err := ln.Accept()
		if err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return err
		}
		if err := s.verify(conn); err != nil {
			slog.Warn("refused a scan helper connection", "event", "scanhelper.rejected", "error", err)
			_ = conn.Close()
			continue
		}
		slog.Info("scan helper connected", "event", "scanhelper.connected")
		s.replace(newHelperConn(conn))
		if s.onConnect != nil {
			s.onConnect()
		}
	}
}

func (s *Server) replace(conn *helperConn) {
	s.connMu.Lock()
	old := s.conn
	s.conn = conn
	s.connMu.Unlock()
	if old != nil {
		_ = old.Close()
	}
}

func (s *Server) current() *helperConn {
	s.connMu.Lock()
	defer s.connMu.Unlock()
	return s.conn
}

// drop forgets conn if it is still the current helper, after it failed.
func (s *Server) drop(conn *helperConn) {
	s.connMu.Lock()
	if s.conn == conn {
		s.conn = nil
	}
	s.connMu.Unlock()
	_ = conn.Close()
}

// Scan asks the helper to scan adapter.
func (s *Server) Scan(ctx context.Context, adapter string) (wifi.Sweep, error) {
	resp, err := s.do(ctx, Request{Op: OpScan, Adapter: adapter})
	if err != nil {
		return wifi.Sweep{}, err
	}
	if resp.Error != "" {
		return wifi.Sweep{}, replyError(resp)
	}
	resp.Receiver.HardwareAddr = resp.HardwareAddr
	return wifi.Sweep{Networks: resp.Networks, Receiver: resp.Receiver, Proven: resp.Proven}, nil
}

// Consent asks the helper for the user's Location consent. While a scan holds
// the helper it answers with the consent the helper last reported rather than
// wait for the scan. With no helper, or one that does not answer, the consent
// cannot be read.
func (s *Server) Consent(ctx context.Context) capture.Consent {
	if err := ctx.Err(); err != nil {
		return capture.ConsentUnknown
	}
	if !s.mu.TryLock() {
		if conn := s.current(); conn != nil {
			return capture.Consent(conn.consent.Load())
		}
		return capture.ConsentUnknown
	}
	defer s.mu.Unlock()
	resp, err := s.doLocked(ctx, Request{Op: OpConsent})
	if err != nil || resp.Error != "" {
		return capture.ConsentUnknown
	}
	return resp.Consent
}

func (s *Server) do(ctx context.Context, req Request) (Response, error) {
	if err := ctx.Err(); err != nil {
		return Response{}, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.doLocked(ctx, req)
}

// doLocked sends req and reads its reply; the caller holds mu.
func (s *Server) doLocked(ctx context.Context, req Request) (Response, error) {
	conn := s.current()
	if conn == nil {
		return Response{}, ErrNoHelper
	}
	deadline, ok := ctx.Deadline()
	if !ok {
		deadline = time.Now().Add(requestTimeout)
	}
	if err := conn.SetDeadline(deadline); err != nil {
		s.drop(conn)
		return Response{}, err
	}
	if err := writeLine(conn, req); err != nil {
		s.drop(conn)
		return Response{}, fmt.Errorf("%w: %w", ErrNoHelper, err)
	}
	var resp Response
	if err := readLine(conn.reader, &resp); err != nil {
		// A reply that missed its deadline would answer the next request,
		// so the connection goes; the helper reconnects.
		s.drop(conn)
		return Response{}, fmt.Errorf("%w: %w", ErrNoHelper, err)
	}
	conn.consent.Store(int64(resp.Consent))
	return resp, nil
}

func replyError(resp Response) error {
	switch resp.Kind {
	case kindPermission:
		return fmt.Errorf("%w: %s", capture.ErrPermission, resp.Error)
	case kindNoInterface:
		return fmt.Errorf("%w: %s", capture.ErrNoInterface, resp.Error)
	case kindServiceOff:
		return fmt.Errorf("%w: %s", capture.ErrServiceOff, resp.Error)
	case kindAborted:
		return fmt.Errorf("%w: %s", capture.ErrScanAborted, resp.Error)
	default:
		return errors.New(resp.Error)
	}
}

// Handler is what the helper does with a request.
type Handler interface {
	Scan(ctx context.Context, adapter string) (wifi.Sweep, error)
	Consent() capture.Consent
}

// Answer serves requests on conn until it closes or ctx ends.
func Answer(ctx context.Context, conn net.Conn, h Handler) error {
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	reader := bufio.NewReaderSize(conn, 64<<10)
	for {
		var req Request
		if err := readLine(reader, &req); err != nil {
			if errors.Is(err, io.EOF) || ctx.Err() != nil {
				return nil
			}
			return err
		}
		if err := writeLine(conn, answer(ctx, h, req)); err != nil {
			return err
		}
	}
}

func answer(ctx context.Context, h Handler, req Request) Response {
	switch req.Op {
	case OpConsent:
		return Response{Consent: h.Consent()}
	case OpScan:
		sweep, err := h.Scan(ctx, req.Adapter)
		if err != nil {
			return Response{Error: err.Error(), Kind: kindOf(err), Consent: h.Consent()}
		}
		return Response{
			Networks: sweep.Networks, Receiver: sweep.Receiver, HardwareAddr: sweep.Receiver.HardwareAddr,
			Proven: sweep.Proven, Consent: h.Consent(),
		}
	default:
		return Response{Error: fmt.Sprintf("unknown operation %q", req.Op), Consent: h.Consent()}
	}
}

func kindOf(err error) string {
	switch {
	case errors.Is(err, capture.ErrPermission):
		return kindPermission
	case errors.Is(err, capture.ErrNoInterface):
		return kindNoInterface
	case errors.Is(err, capture.ErrServiceOff):
		return kindServiceOff
	case errors.Is(err, capture.ErrScanAborted):
		return kindAborted
	default:
		return ""
	}
}

// Run connects to the service and answers it, reconnecting every retry after
// the connection fails or the service is not there, until ctx ends. A server
// that verifyServer refuses is never answered.
func Run(ctx context.Context, dial func(context.Context) (net.Conn, error),
	verifyServer func(net.Conn) error, h Handler, retry time.Duration,
) {
	for ctx.Err() == nil {
		if err := connectOnce(ctx, dial, verifyServer, h); err != nil {
			slog.Debug("scan helper not connected; retrying", "error", err, "retry", retry)
		}
		select {
		case <-ctx.Done():
		case <-time.After(retry):
		}
	}
}

func connectOnce(ctx context.Context, dial func(context.Context) (net.Conn, error),
	verifyServer func(net.Conn) error, h Handler,
) error {
	conn, err := dial(ctx)
	if err != nil {
		return err
	}
	defer func() { _ = conn.Close() }()
	if err := verifyServer(conn); err != nil {
		slog.Warn("refused to answer a server that is not the Trellis service",
			"event", "scanhelper.server_rejected", "error", err)
		return err
	}
	slog.Info("connected to the Trellis service", "event", "scanhelper.connected")
	return Answer(ctx, conn, h)
}

func writeLine(w io.Writer, v any) error {
	data, err := json.Marshal(v)
	if err != nil {
		return err
	}
	_, err = w.Write(append(data, '\n'))
	return err
}

func readLine(r *bufio.Reader, v any) error {
	var line []byte
	for {
		chunk, isPrefix, err := r.ReadLine()
		if err != nil {
			return err
		}
		line = append(line, chunk...)
		if len(line) > maxLine {
			return errors.New("message too long")
		}
		if !isPrefix {
			break
		}
	}
	return json.Unmarshal(line, v)
}
