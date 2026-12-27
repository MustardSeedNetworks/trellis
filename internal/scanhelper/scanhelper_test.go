// SPDX-License-Identifier: BUSL-1.1

package scanhelper_test

import (
	"context"
	"errors"
	"net"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"github.com/MustardSeedNetworks/trellis/core/wifi"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/scanhelper"
)

type fakeHelper struct {
	networks []wifi.ScannedNetwork
	receiver wifi.Receiver
	proven   *wifi.ProvenBands
	err      error
	consent  capture.Consent
	adapter  atomic.Value
}

func (f *fakeHelper) Scan(_ context.Context, adapter string) (wifi.Sweep, error) {
	f.adapter.Store(adapter)
	return wifi.Sweep{Networks: f.networks, Receiver: f.receiver, Proven: f.proven}, f.err
}

func (f *fakeHelper) Consent() capture.Consent { return f.consent }

// pipeListener hands Serve one end of each net.Pipe a test dials.
type pipeListener struct {
	conns  chan net.Conn
	closed chan struct{}
	busy   atomic.Int32 // how many times Accept fails first
}

func newPipeListener() *pipeListener {
	return &pipeListener{conns: make(chan net.Conn), closed: make(chan struct{})}
}

func (l *pipeListener) Accept() (net.Conn, error) {
	if l.busy.Add(-1) >= 0 {
		return nil, &net.OpError{Op: "accept", Net: "unix", Err: syscall.EMFILE}
	}
	select {
	case c := <-l.conns:
		return c, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

func (l *pipeListener) Close() error {
	select {
	case <-l.closed:
	default:
		close(l.closed)
	}
	return nil
}

func (l *pipeListener) Addr() net.Addr { return &net.UnixAddr{Name: "pipe", Net: "unix"} }

func (l *pipeListener) dial(context.Context) (net.Conn, error) {
	server, client := net.Pipe()
	select {
	case l.conns <- server:
		return client, nil
	case <-l.closed:
		return nil, net.ErrClosed
	}
}

// serve starts a server and a helper answering it, and waits until the helper
// is admitted.
func serve(t *testing.T, h scanhelper.Handler, verify func(net.Conn) error) *scanhelper.Server {
	t.Helper()
	return serveOn(t, newPipeListener(), h, verify)
}

func serveOn(t *testing.T, ln *pipeListener, h scanhelper.Handler, verify func(net.Conn) error) *scanhelper.Server {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	t.Cleanup(cancel)
	connected := make(chan struct{}, 4)
	srv := scanhelper.NewServer(verify, func() { connected <- struct{}{} })
	go func() { _ = srv.Serve(ctx, ln) }()
	go scanhelper.Run(ctx, ln.dial, func(net.Conn) error { return nil }, h, 10*time.Millisecond)
	select {
	case <-connected:
	case <-time.After(5 * time.Second):
		t.Fatal("helper never connected")
	}
	return srv
}

func accept(net.Conn) error { return nil }

func TestATemporaryAcceptErrorKeepsTheSocketOpen(t *testing.T) {
	ln := newPipeListener()
	ln.busy.Store(2)
	srv := serveOn(t, ln, &fakeHelper{consent: capture.ConsentGranted}, accept)
	if got := srv.Consent(t.Context()); got != capture.ConsentGranted {
		t.Errorf("Consent = %v, want granted", got)
	}
}

func TestScanAndConsentRoundTrip(t *testing.T) {
	seen := time.Date(2026, 12, 19, 12, 0, 0, 0, time.UTC)
	helper := &fakeHelper{
		networks: []wifi.ScannedNetwork{{SSID: "Office", BSSID: "aa:bb:cc:dd:ee:ff", Signal: -52, Channel: 36, LastSeen: seen}},
		receiver: wifi.Receiver{Model: "Wi-Fi 7 BE200", Mode: "scan", HardwareAddr: "00:11:22:33:44:55"},
		consent:  capture.ConsentGranted,
	}
	srv := serve(t, helper, accept)

	sweep, err := srv.Scan(t.Context(), "{GUID}")
	if err != nil {
		t.Fatalf("Scan: %v", err)
	}
	networks := sweep.Networks
	if len(networks) != 1 || networks[0].SSID != "Office" || !networks[0].LastSeen.Equal(seen) {
		t.Errorf("networks = %+v", networks)
	}
	if sweep.Receiver != helper.receiver {
		t.Errorf("receiver = %+v, want %+v", sweep.Receiver, helper.receiver)
	}
	if got := helper.adapter.Load(); got != "{GUID}" {
		t.Errorf("helper scanned %v, want {GUID}", got)
	}
	if got := srv.Consent(t.Context()); got != capture.ConsentGranted {
		t.Errorf("Consent = %v, want granted", got)
	}
}

func TestScanErrorsKeepTheirKind(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want error
	}{
		{"permission", capture.ErrPermission, capture.ErrPermission},
		{"no interface", capture.ErrNoInterface, capture.ErrNoInterface},
		{"service off", capture.ErrServiceOff, capture.ErrServiceOff},
		{"aborted", capture.ErrScanAborted, capture.ErrScanAborted},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv := serve(t, &fakeHelper{err: tt.err}, accept)
			if _, err := srv.Scan(t.Context(), ""); !errors.Is(err, tt.want) {
				t.Errorf("Scan = %v, want %v", err, tt.want)
			}
		})
	}
	t.Run("other", func(t *testing.T) {
		srv := serve(t, &fakeHelper{err: errors.New("driver fault")}, accept)
		if _, err := srv.Scan(t.Context(), ""); err == nil || err.Error() != "driver fault" {
			t.Errorf("Scan = %v, want the helper's message", err)
		}
	})
}

func TestNoHelper(t *testing.T) {
	srv := scanhelper.NewServer(accept, nil)
	if _, err := srv.Scan(t.Context(), ""); !errors.Is(err, scanhelper.ErrNoHelper) {
		t.Errorf("Scan = %v, want ErrNoHelper", err)
	}
	if got := srv.Consent(t.Context()); got != capture.ConsentUnknown {
		t.Errorf("Consent = %v, want unknown", got)
	}
}

func TestRefusedHelperIsNeverAsked(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	refused := make(chan struct{}, 1)
	srv := scanhelper.NewServer(func(net.Conn) error {
		select {
		case refused <- struct{}{}:
		default:
		}
		return errors.New("not the installed helper")
	}, nil)
	ln := newPipeListener()
	go func() { _ = srv.Serve(ctx, ln) }()
	go scanhelper.Run(ctx, ln.dial, accept, &fakeHelper{}, 10*time.Millisecond)
	select {
	case <-refused:
	case <-time.After(5 * time.Second):
		t.Fatal("verify never ran")
	}
	if _, err := srv.Scan(t.Context(), ""); !errors.Is(err, scanhelper.ErrNoHelper) {
		t.Errorf("Scan after a refusal = %v, want ErrNoHelper", err)
	}
}

func TestHelperRefusesAnUnverifiedServer(t *testing.T) {
	server, client := net.Pipe()
	defer func() { _ = server.Close() }()
	dialed := false
	dial := func(context.Context) (net.Conn, error) {
		if dialed {
			return nil, errors.New("done")
		}
		dialed = true
		return client, nil
	}
	ctx, cancel := context.WithTimeout(t.Context(), 200*time.Millisecond)
	defer cancel()
	helper := &fakeHelper{}
	go func() {
		// A request the helper must never answer.
		_, _ = server.Write([]byte(`{"op":"scan"}` + "\n"))
	}()
	scanhelper.Run(ctx, dial, func(net.Conn) error { return errors.New("not SYSTEM") }, helper, 10*time.Millisecond)
	if helper.adapter.Load() != nil {
		t.Error("helper scanned for a server it refused")
	}
}

// A request that outlives its deadline drops the helper, so its late reply
// can never answer the next request.
func TestTimedOutRequestDropsTheHelper(t *testing.T) {
	block := make(chan struct{})
	defer close(block)
	srv := serve(t, slowHelper{block}, accept)
	ctx, cancel := context.WithTimeout(t.Context(), 50*time.Millisecond)
	defer cancel()
	if _, err := srv.Scan(ctx, ""); !errors.Is(err, scanhelper.ErrNoHelper) {
		t.Errorf("Scan past its deadline = %v, want ErrNoHelper", err)
	}
}

type slowHelper struct{ block chan struct{} }

func (s slowHelper) Scan(ctx context.Context, _ string) (wifi.Sweep, error) {
	select {
	case <-s.block:
	case <-ctx.Done():
	}
	return wifi.Sweep{}, nil
}

func (slowHelper) Consent() capture.Consent { return capture.ConsentGranted }

// A consent read during a scan answers from the helper's last reply instead of
// waiting the scan out; before any reply it is unknown.
func TestConsentDoesNotWaitForAScan(t *testing.T) {
	helper := &gatedHelper{started: make(chan struct{}), release: make(chan struct{})}
	srv := serve(t, helper, accept)

	scanned := make(chan error, 1)
	go func() {
		_, err := srv.Scan(t.Context(), "")
		scanned <- err
	}()
	<-helper.started
	if got := srv.Consent(t.Context()); got != capture.ConsentUnknown {
		t.Errorf("Consent before any reply = %v, want unknown", got)
	}
	close(helper.release)
	if err := <-scanned; err != nil {
		t.Fatalf("Scan: %v", err)
	}

	helper.started, helper.release = make(chan struct{}), make(chan struct{})
	go func() {
		_, err := srv.Scan(t.Context(), "")
		scanned <- err
	}()
	<-helper.started
	if got := srv.Consent(t.Context()); got != capture.ConsentDenied {
		t.Errorf("Consent during a scan = %v, want the last reply's denied", got)
	}
	close(helper.release)
	if err := <-scanned; err != nil {
		t.Fatalf("Scan: %v", err)
	}
}

// gatedHelper holds each scan until release closes. The test swaps the
// channels only between scans, when no helper goroutine reads them.
type gatedHelper struct {
	started, release chan struct{}
}

func (g *gatedHelper) Scan(ctx context.Context, _ string) (wifi.Sweep, error) {
	close(g.started)
	select {
	case <-g.release:
	case <-ctx.Done():
	}
	return wifi.Sweep{}, nil
}

func (*gatedHelper) Consent() capture.Consent { return capture.ConsentDenied }

// The service has to tell a helper that proves nothing from one that says
// nothing about it, as a helper older than the field does.
func TestAScanKeepsWhatItProvesOnTheWayToTheService(t *testing.T) {
	for name, proven := range map[string]*wifi.ProvenBands{
		"not recorded": nil, "nothing proven": wifi.ProvenOn(), "two bands": wifi.ProvenOn("2.4 GHz", "5 GHz"),
	} {
		t.Run(name, func(t *testing.T) {
			sweep, err := serve(t, &fakeHelper{proven: proven}, accept).Scan(t.Context(), "")
			if err != nil {
				t.Fatal(err)
			}
			if (sweep.Proven == nil) != (proven == nil) || proven != nil && *sweep.Proven != *proven {
				t.Errorf("the service got %v, want %v", sweep.Proven, proven)
			}
		})
	}
}
