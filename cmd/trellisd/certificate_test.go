// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"crypto/tls"
	"encoding/json"
	"encoding/pem"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
	"github.com/MustardSeedNetworks/roots/pkg/truststore"
	"github.com/MustardSeedNetworks/trellis/gen/trellis/daemon/v1/daemonv1connect"
	"github.com/MustardSeedNetworks/trellis/gen/trellis/survey/v1/surveyv1connect"
)

// writeCert writes a certificate generated with opts and returns its path.
func writeCert(t *testing.T, opts httpserver.CertOptions) string {
	t.Helper()
	pair, err := httpserver.SelfSignedCertificate(opts)
	if err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(t.TempDir(), httpserver.DefaultCertFileName)
	if err := os.WriteFile(path, chainPEM(pair), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// chainPEM is the pair's certificates as Trellis stores them: the one it
// serves, then the authority that signed it.
func chainPEM(pair tls.Certificate) []byte {
	var out []byte
	for _, der := range pair.Certificate {
		out = append(out, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})...)
	}
	return out
}

// The download is served anonymously, through the daemon's own routing, in
// either form; anything else is refused in the fleet's error shape.
func TestCertificateDownload(t *testing.T) {
	served := writeCert(t, certOptions())
	foreign := certOptions()
	foreign.DNSNames = []string{"localhost", "bank.example"}

	tests := []struct {
		name        string
		certPath    string
		query       string
		wantStatus  int
		wantType    string
		wantFile    string
		wantCode    string
		wantField   string
		bodyContain string
	}{
		{
			name: "macOS profile", certPath: served, query: "?format=macos",
			wantStatus: http.StatusOK, wantType: truststore.MobileConfigContentType,
			wantFile: "trellis.mobileconfig", bodyContain: "com.apple.security.root",
		},
		{
			name: "crt", certPath: served, query: "?format=crt",
			wantStatus: http.StatusOK, wantType: truststore.CertificateContentType,
			wantFile: "trellis.crt", bodyContain: "-----BEGIN CERTIFICATE-----",
		},
		{
			name: "no format", certPath: served, query: "",
			wantStatus: http.StatusBadRequest, wantCode: "invalid_input", wantField: "format",
		},
		{
			name: "unknown format", certPath: served, query: "?format=p12",
			wantStatus: http.StatusBadRequest, wantCode: "invalid_input", wantField: "format",
		},
		{
			// An operator's own certificate (TRELLIS_TLS_CERT) is not made a root.
			name: "certificate trellisd did not generate", certPath: writeCert(t, foreign), query: "?format=crt",
			wantStatus: http.StatusUnprocessableEntity, wantCode: "precondition",
		},
		{
			name: "certificate missing", certPath: filepath.Join(t.TempDir(), "absent.crt"), query: "?format=crt",
			wantStatus: http.StatusInternalServerError, wantCode: "internal",
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			mux := newMux(muxDeps{
				survey:         surveyv1connect.UnimplementedSurveyServiceHandler{},
				daemon:         daemonv1connect.UnimplementedDaemonServiceHandler{},
				tlsFingerprint: func() string { return "" },
				gate:           claimedGate(t),
				ui:             http.NotFoundHandler(),
				readiness:      http.NotFoundHandler(),
				certPath:       tc.certPath,
			})
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodGet, certificatePath+tc.query, nil))

			if rec.Code != tc.wantStatus {
				t.Fatalf("GET %s%s = %d, want %d (%s)", certificatePath, tc.query, rec.Code, tc.wantStatus, rec.Body.String())
			}
			if tc.wantStatus == http.StatusOK {
				if got := rec.Header().Get("Content-Type"); got != tc.wantType {
					t.Errorf("Content-Type = %q, want %q", got, tc.wantType)
				}
				if got := rec.Header().Get("Content-Disposition"); !strings.Contains(got, `filename="`+tc.wantFile+`"`) {
					t.Errorf("Content-Disposition = %q, want the file %s", got, tc.wantFile)
				}
				if got := rec.Header().Get("Cache-Control"); got != "no-store" {
					t.Errorf("Cache-Control = %q, want no-store", got)
				}
				if !strings.Contains(rec.Body.String(), tc.bodyContain) {
					t.Errorf("body does not contain %q", tc.bodyContain)
				}
				return
			}
			var body struct {
				Code  string `json:"code"`
				Field string `json:"field"`
				Hint  string `json:"hint"`
			}
			if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil {
				t.Fatalf("refusal is not the fleet's error shape: %v (%q)", err, rec.Body.String())
			}
			if body.Code != tc.wantCode || body.Field != tc.wantField || body.Hint == "" {
				t.Errorf("refusal = %+v, want code %q field %q and a hint", body, tc.wantCode, tc.wantField)
			}
		})
	}
}

// The download is a read: a write to it is not served.
func TestCertificateDownloadIsReadOnly(t *testing.T) {
	mux := newMux(muxDeps{
		survey:         surveyv1connect.UnimplementedSurveyServiceHandler{},
		daemon:         daemonv1connect.UnimplementedDaemonServiceHandler{},
		tlsFingerprint: func() string { return "" },
		gate:           claimedGate(t),
		ui:             http.NotFoundHandler(),
		readiness:      http.NotFoundHandler(),
		certPath:       writeCert(t, certOptions()),
	})
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequestWithContext(t.Context(), http.MethodPost, certificatePath+"?format=crt", nil))
	if rec.Code == http.StatusOK {
		t.Fatalf("POST %s = 200, want it refused", certificatePath)
	}
}
