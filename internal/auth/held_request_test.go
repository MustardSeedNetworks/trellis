// SPDX-License-Identifier: BUSL-1.1

package auth_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"
	"github.com/MustardSeedNetworks/roots/pkg/credstore"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/rpcerr"
	"google.golang.org/protobuf/types/known/emptypb"
)

// bodyAfter is a request body that runs before when it is first read.
type bodyAfter struct {
	io.Reader

	before func()
}

func (b *bodyAfter) Read(p []byte) (int, error) {
	if b.before != nil {
		b.before()
		b.before = nil
	}
	return b.Reader.Read(p)
}

// sessionEnds is how a session ends on the host or in another browser.
var sessionEnds = map[string]func(*credstore.Store) error{
	"recovery": func(s *credstore.Store) error { return s.ResetPassword(replacementHash) },
	"password change": func(s *credstore.Store) error {
		return s.Update(func(a *credstore.Account) error { a.PasswordHash = replacementHash; return nil })
	},
}

const replacementHash = "$argon2id$v=19$m=65536,t=3,p=4$b3RoZXJzYWx0$b3RoZXJoYXNob3RoZXJoYXNob3RoZXJoYXNob3RoZXI"

// withoutSession are the writes that need no session: they are how one is
// opened, renewed or ended.
var withoutSession = map[string]bool{
	"POST /api/v1/setup/complete":            true,
	"POST /api/v1/recovery/complete":         true,
	"POST /api/v1/recovery/passkey/begin":    true,
	"POST /api/v1/recovery/passkey/finish":   true,
	"POST /api/v1/recovery/passkey/complete": true,
	"POST /api/v1/auth/login":                true,
	"POST /api/v1/auth/login/totp":           true,
	"POST /api/v1/auth/login/passkey/begin":  true,
	"POST /api/v1/auth/login/passkey/finish": true,
	"POST /api/v1/auth/logout":               true,
	"POST /api/v1/auth/refresh":              true,
}

// TestEveryWriteChecksTheSession goes through the gate's routes, so
// a new write is covered the day it is added.
func TestEveryWriteChecksTheSession(t *testing.T) {
	t.Parallel()
	for _, pattern := range auth.Patterns(newPasskeyFixture(t).gate) {
		method, path, _ := strings.Cut(pattern, " ")
		if method == http.MethodGet || withoutSession[pattern] {
			continue
		}
		for how, end := range sessionEnds {
			t.Run(pattern+"/"+how, func(t *testing.T) {
				t.Parallel()
				f := newPasskeyFixture(t)
				_, s := login(t, f.mux, testUsername, testPassword)
				var after credstore.Account
				read := false
				req := httptest.NewRequestWithContext(t.Context(), method, strings.NewReplacer("{", "", "}", "").Replace(path),
					&bodyAfter{Reader: strings.NewReader("{}"), before: func() {
						read = true
						if err := end(f.store); err != nil {
							t.Errorf("end the session: %v", err)
						}
						after, _ = f.store.Account()
					}})
				req.Header = s.header()
				rec := httptest.NewRecorder()
				f.mux.ServeHTTP(rec, req)
				if rec.Code != http.StatusUnauthorized || !read {
					t.Errorf("status %d, body read %v; want 401 after the body: %s", rec.Code, read, rec.Body)
				}
				if got, err := f.store.Account(); err != nil || !reflect.DeepEqual(got, after) {
					t.Errorf("the refused request changed the account (%v)", err)
				}
			})
		}
	}
}

// factorChange is a change to a sign-in method, ready to be sent.
type factorChange struct {
	method, path, body string
	header             http.Header
}

// factorChanges prepare each change up to its last request.
var factorChanges = map[string]func(*testing.T, *totpFixture) factorChange{
	"confirm the authenticator app": func(t *testing.T, f *totpFixture) factorChange {
		var begun struct {
			Secret string `json:"secret"`
		}
		if err := json.NewDecoder(f.begin(t, f.session).Body).Decode(&begun); err != nil {
			t.Fatal(err)
		}
		return factorChange{
			http.MethodPost, "/api/v1/auth/totp/confirm", `{"code":"` + f.code(t, begun.Secret) + `"}`, f.session.header(),
		}
	},
	"remove the authenticator app": func(t *testing.T, f *totpFixture) factorChange {
		code := f.code(t, f.enrol(t))
		_, token := stepUp(t, f.mux, f.session, testPassword)
		return factorChange{
			http.MethodPost, "/api/v1/auth/totp/remove", `{"code":"` + code + `"}`, with(f.session.header(), token),
		}
	},
	"add a passkey": func(t *testing.T, f *totpFixture) factorChange {
		begun, options := beginRegistration(t, f.fixture, f.session)
		credential := newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin).register(t, options.Challenge)
		return factorChange{
			http.MethodPost, "/api/v1/auth/passkeys/finish", `{"name":"Laptop","credential":` + string(credential) + `}`,
			withCookies(f.session.header(), begun),
		}
	},
	"rename a passkey": func(t *testing.T, f *totpFixture) factorChange {
		return factorChange{http.MethodPatch, passkeyPath(t, f), `{"name":"Work"}`, f.session.header()}
	},
	"remove a passkey": func(t *testing.T, f *totpFixture) factorChange {
		path := passkeyPath(t, f)
		_, token := stepUp(t, f.mux, f.session, testPassword)
		return factorChange{http.MethodDelete, path, "", with(f.session.header(), token)}
	},
}

// passkeyPath adds a passkey and returns its address.
func passkeyPath(t *testing.T, f *totpFixture) string {
	t.Helper()
	enrolPasskey(t, f.fixture, f.session, newSoftAuthenticator(t, testPasskeyRPID, testPasskeyOrigin), "Laptop")
	return "/api/v1/auth/passkeys/" + listPasskeys(t, f.fixture, f.session)[0].ID
}

// TestFactorChangesCheckTheSessionInTheStore: the account store takes the change
// only from a session in force.
func TestFactorChangesCheckTheSessionInTheStore(t *testing.T) {
	t.Parallel()
	for name, prepare := range factorChanges {
		for _, ended := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/ended=%v", name, ended), func(t *testing.T) {
				t.Parallel()
				f := newTOTPFixture(t)
				if err := f.gate.EnablePasskeys("", testPasskeyPort); err != nil {
					t.Fatal(err)
				}
				change := prepare(t, f)
				var before credstore.Account
				mux := auth.FactorChanges(f.gate, func() {
					if ended {
						if err := sessionEnds["password change"](f.store); err != nil {
							t.Errorf("end the session: %v", err)
						}
					}
					before, _ = f.store.Account()
				})
				want := http.StatusNoContent
				if ended {
					want = http.StatusUnauthorized
				}
				rec := send(t, mux, change.method, change.path, change.body, "10.0.0.1", change.header)
				if rec.Code != want {
					t.Errorf("status %d, want %d: %s", rec.Code, want, rec.Body)
				}
				after, err := f.store.Account()
				if err != nil || reflect.DeepEqual(before, after) != ended {
					t.Errorf("account changed: %v (%v)", !reflect.DeepEqual(before, after), err)
				}
			})
		}
	}
}

// TestAWriteWithoutASessionIsRefusedUnread: nobody makes the daemon hold a body
// without signing in.
func TestAWriteWithoutASessionIsRefusedUnread(t *testing.T) {
	t.Parallel()
	f := newClaimedFixture(t)
	read := false
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/v1/auth/passkeys/finish",
		&bodyAfter{Reader: strings.NewReader("{}"), before: func() { read = true }})
	rec := httptest.NewRecorder()
	f.mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusUnauthorized || read {
		t.Errorf("status %d, body read %v; want 401 with the body unread", rec.Code, read)
	}
}

// TestInterceptorChecksTheSessionForEachMessage: the handler gets a message only
// while the session is in force.
func TestInterceptorChecksTheSessionForEachMessage(t *testing.T) {
	t.Parallel()
	for how, end := range sessionEnds {
		t.Run(how, func(t *testing.T) {
			t.Parallel()
			f := newClaimedFixture(t)
			_, s := login(t, f.mux, testUsername, testPassword)
			received := false
			rpc := connect.NewServer(rpcerr.Interceptor(slog.New(slog.DiscardHandler)), f.gate.Interceptor())
			rpc.Register(connect.Method{
				Spec: connect.Spec{StreamType: connect.StreamTypeUnary, Procedure: testProcedure},
				Handler: func(_ context.Context, _ connect.Spec, stream connect.ServerStream) error {
					if err := stream.Receive(&emptypb.Empty{}); err != nil {
						return err
					}
					received = true
					return stream.Send(&emptypb.Empty{})
				},
			})
			mux := http.NewServeMux()
			connecthttp.Mount(mux, rpc)
			post := func(before func()) *httptest.ResponseRecorder {
				req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, testProcedure,
					&bodyAfter{Reader: strings.NewReader("{}"), before: before})
				req.Header = s.header()
				req.Header.Set("Content-Type", "application/json")
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)
				return rec
			}
			if rec := post(nil); rec.Code != http.StatusOK || !received {
				t.Fatalf("with the session in force: %d %s", rec.Code, rec.Body)
			}
			received = false
			rec := post(func() {
				if err := end(f.store); err != nil {
					t.Errorf("end the session: %v", err)
				}
			})
			if rec.Code != http.StatusUnauthorized || received {
				t.Errorf("status %d, received %v; want 401 before the handler's work: %s", rec.Code, received, rec.Body)
			}
		})
	}
}

// TestInterceptorChecksTheSessionBetweenMessages: a client stream whose session
// ends after its first message delivers no second one.
func TestInterceptorChecksTheSessionBetweenMessages(t *testing.T) {
	t.Parallel()
	const message = "\x00\x00\x00\x00\x02{}" // no flags, two bytes long
	for how, end := range sessionEnds {
		for _, ended := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s/ended=%v", how, ended), func(t *testing.T) {
				t.Parallel()
				f := newClaimedFixture(t)
				_, s := login(t, f.mux, testUsername, testPassword)
				received := 0
				rpc := connect.NewServer(rpcerr.Interceptor(slog.New(slog.DiscardHandler)), f.gate.Interceptor())
				rpc.Register(connect.Method{
					Spec: connect.Spec{StreamType: connect.StreamTypeClient, Procedure: testProcedure},
					Handler: func(_ context.Context, _ connect.Spec, stream connect.ServerStream) error {
						for {
							err := stream.Receive(&emptypb.Empty{})
							if errors.Is(err, io.EOF) {
								return stream.Send(&emptypb.Empty{})
							}
							if err != nil {
								return err
							}
							received++
						}
					},
				})
				mux := http.NewServeMux()
				connecthttp.Mount(mux, rpc)
				second := &bodyAfter{Reader: strings.NewReader(message), before: func() {
					if received != 1 {
						t.Errorf("%d messages received before the second was sent, want 1", received)
					}
					if ended {
						if err := end(f.store); err != nil {
							t.Errorf("end the session: %v", err)
						}
					}
				}}
				req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, testProcedure,
					io.MultiReader(strings.NewReader(message), second))
				req.Header = s.header()
				req.Header.Set("Content-Type", "application/connect+json")
				rec := httptest.NewRecorder()
				mux.ServeHTTP(rec, req)
				want := 2
				if ended {
					want = 1
				}
				if refused := strings.Contains(rec.Body.String(), `"unauthenticated"`); refused != ended || received != want {
					t.Errorf("received %d, refused %v; want %d, %v: %q", received, refused, want, ended, rec.Body)
				}
			})
		}
	}
}
