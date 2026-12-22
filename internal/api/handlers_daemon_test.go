// SPDX-License-Identifier: BUSL-1.1

package api_test

import (
	"errors"
	"regexp"
	"strings"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	daemonv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/daemon/v1"
	"github.com/MustardSeedNetworks/trellis/internal/api"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
)

func TestDaemonGetConfigReportsEffectiveConfig(t *testing.T) {
	tests := []struct {
		name   string
		cfg    api.DaemonConfig
		host   captureadapter.Host
		choose capture.Mode
		want   *daemonv1.GetConfigResponse
	}{
		{
			name: "loopback desktop daemon",
			cfg:  api.DaemonConfig{ListenAddr: "127.0.0.1:8446", DataDir: "/data/trellis"},
			host: linuxHost(),
			want: &daemonv1.GetConfigResponse{
				ListenAddr: "127.0.0.1:8446", DataDir: "/data/trellis", CaptureMode: "scan",
			},
		},
		{
			name: "routable daemon with a log file, surveying in monitor mode",
			cfg: api.DaemonConfig{
				ListenAddr: "0.0.0.0:8446", DataDir: "/srv/trellis", LogFile: "/var/log/trellis.log",
			},
			host:   linuxHost(),
			choose: capture.ModeMonitor,
			want: &daemonv1.GetConfigResponse{
				ListenAddr: "0.0.0.0:8446", DataDir: "/srv/trellis", CaptureMode: "monitor",
				LogFile: "/var/log/trellis.log",
			},
		},
		{
			name: "host with no capture backend",
			cfg:  api.DaemonConfig{ListenAddr: "127.0.0.1:8447", DataDir: "/d"},
			host: noRadio{},
			want: &daemonv1.GetConfigResponse{ListenAddr: "127.0.0.1:8447", DataDir: "/d", CaptureMode: "unavailable"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			adapters := startedController(t, tt.host)
			if tt.choose != "" {
				if _, err := adapters.Approve("wlan0", tt.choose); err != nil {
					t.Fatalf("Approve: %v", err)
				}
			}
			got, err := api.NewDaemonServiceHandler(tt.cfg, adapters, nil).GetConfig(t.Context(), &daemonv1.GetConfigRequest{})
			if err != nil {
				t.Fatalf("GetConfig: %v", err)
			}
			if !proto.Equal(got, tt.want) {
				t.Errorf("GetConfig = %v, want %v", got, tt.want)
			}
		})
	}
}

// secretish matches a field name that would carry a credential, key material
// or token. The response message is closed over what an operator may read off
// their own launch environment, so a name like this appearing is a contract
// change that has to be argued for, not slipped in.
var secretish = regexp.MustCompile(`(?i)pass|secret|token|credential|private|key|cert|hash|salt|csrf|session|cookie`)

func TestDaemonConfigResponseHasNoSecretField(t *testing.T) {
	fields := (&daemonv1.GetConfigResponse{}).ProtoReflect().Descriptor().Fields()
	for i := range fields.Len() {
		if name := string(fields.Get(i).Name()); secretish.MatchString(name) {
			t.Errorf("GetConfigResponse field %q looks like a secret; the Daemon tab must stay non-secret", name)
		}
	}
}

func TestDaemonGetConfigNeverEchoesSecretsFromTheEnvironment(t *testing.T) {
	const keyPath = "/etc/trellis/tls-private.key"
	t.Setenv("TRELLIS_TLS_KEY", keyPath)

	resp, err := api.NewDaemonServiceHandler(api.DaemonConfig{
		ListenAddr: "0.0.0.0:8446", DataDir: "/srv/trellis",
	}, startedController(t, linuxHost()), nil).GetConfig(t.Context(), &daemonv1.GetConfigRequest{})
	if err != nil {
		t.Fatalf("GetConfig: %v", err)
	}

	wire, err := protojson.Marshal(resp)
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	for _, secret := range []string{keyPath} {
		if strings.Contains(string(wire), secret) {
			t.Errorf("response %s contains %q", wire, secret)
		}
	}
}

// RestartDaemon asks for the restart and answers with this run's startedAt,
// which the UI waits to see change on /__version.
func TestDaemonRestartAsksForTheRestart(t *testing.T) {
	asked := 0
	h := api.NewDaemonServiceHandler(api.DaemonConfig{
		StartedAt: "2026-12-14T20:00:00.123456789Z",
		Restart:   func() { asked++ },
	}, nil, nil)
	resp, err := h.RestartDaemon(t.Context(), &daemonv1.RestartDaemonRequest{})
	if err != nil {
		t.Fatalf("RestartDaemon: %v", err)
	}
	if resp.GetStartedAt() != "2026-12-14T20:00:00.123456789Z" {
		t.Errorf("startedAt = %q, want this run's", resp.GetStartedAt())
	}
	if asked != 1 {
		t.Errorf("restart asked %d times, want 1", asked)
	}
}

// A daemon composed without a restart hook says so rather than pretending.
func TestDaemonRestartWithoutAHookIsUnavailable(t *testing.T) {
	h := api.NewDaemonServiceHandler(api.DaemonConfig{}, nil, nil)
	_, err := h.RestartDaemon(t.Context(), &daemonv1.RestartDaemonRequest{})
	var e *apierr.Error
	if !errors.As(err, &e) || e.Code != apierr.Unavailable {
		t.Fatalf("RestartDaemon without a hook = %v, want unavailable", err)
	}
}
