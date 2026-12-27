// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"errors"
	"fmt"
	"io/fs"
	"runtime"
	"strings"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/i18n"
	"github.com/MustardSeedNetworks/trellis/internal/throughput"
)

// Every engine condition an operator can act on reaches them as a sentence and
// a next step, whatever detail the engine wrapped around the sentinel.
func TestDomainErrorsAreActionable(t *testing.T) {
	t.Parallel()
	for _, d := range domainErrors {
		t.Run(d.sentinel.Error(), func(t *testing.T) {
			t.Parallel()
			wrapped := fmt.Errorf("%w: detail-for-the-log", d.sentinel)
			if placed := valuesOfInput(d.why); placed != nil {
				wrapped = &survey.InputError{Reason: d.sentinel, Values: placed, Cause: errors.New("detail-for-the-log")}
			}
			e, ok := apierr.As(toAPIError(wrapped))
			if !ok {
				t.Fatalf("%v is not an operator error", wrapped)
			}
			if e.Code != d.code || !e.Code.Valid() {
				t.Errorf("code = %q, want %q", e.Code, d.code)
			}
			if e.Code == apierr.Internal {
				t.Errorf("a condition the operator can act on is reported as an internal fault")
			}
			if !strings.HasSuffix(e.Message, ".") || e.Message[0] < 'A' || e.Message[0] > 'Z' {
				t.Errorf("message %q is not a sentence", e.Message)
			}
			if strings.Contains(e.Message, "detail-for-the-log") {
				t.Errorf("message %q carries the wrapped detail; that is the log's", e.Message)
			}
			// The permission remedy is empty only where there is no capture
			// backend at all, so no permission to grant.
			if e.Hint == "" && (!errors.Is(d.sentinel, capture.ErrPermission) || capture.PermissionRemedy != "") {
				t.Errorf("%s has no next step", d.sentinel)
			}
			if strings.Contains(e.Message+e.Hint, "{{") {
				t.Errorf("a value is missing in %q / %q", e.Message, e.Hint)
			}
			if e.Text == nil || e.Text.Code != string(d.why) {
				t.Errorf("text = %+v, want the code %q for the page", e.Text, d.why)
			}
			if !errors.Is(e, d.sentinel) {
				t.Errorf("the cause is not kept for the log")
			}
		})
	}
}

// valuesOfInput is an example of the values that come with a refused file; nil
// for a refusal that has none. TestARefusedFileNamesThePlace holds the engine
// to them.
func valuesOfInput(why i18n.Refusal) map[string]any {
	switch why {
	case i18n.RefusedAirMapperPartUnreadable, i18n.RefusedAirMapperPartDamaged:
		return map[string]any{"part": ".serial", "byte": 1}
	case i18n.RefusedAirMagnetColumnMissing:
		return map[string]any{"column": "Xpos"}
	case i18n.RefusedAirMagnetPointTooFar:
		return map[string]any{"line": 1}
	case i18n.RefusedAirMagnetTooLarge, i18n.RefusedAirMagnetTooManyRows,
		i18n.RefusedPlanImageTooLarge, i18n.RefusedPlanImageTooManyPixels:
		return map[string]any{"limit": 1, "width": 1, "height": 1}
	default:
		return nil
	}
}

// The two remedies the daemon already knew are kept as the next step rather
// than appended to the message.
func TestCaptureRemediesAreTheNextStep(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		err      error
		code     apierr.Code
		wantHint string
	}{
		{"denied capture", fmt.Errorf("scan: %w", capture.ErrPermission), apierr.PermissionDenied, capture.PermissionRemedy},
		{"only remembered scans", fmt.Errorf("scan at (1,2): %w", survey.ErrRememberedScan), apierr.Unavailable, "Wait about 15 seconds"},
		{"aborted scan", fmt.Errorf("%w on wlp2s0", capture.ErrScanAborted), apierr.Unavailable, "Take the reading again"},
		{"stopped Wi-Fi service", fmt.Errorf("%w: 1062", capture.ErrServiceOff), apierr.Precondition, capture.ServiceOffRemedy},
		{"no iperf3", fmt.Errorf("%w: install iperf3", throughput.ErrNotInstalled), apierr.Precondition, "iperf3"},
		{"not associated", fmt.Errorf("%w: en0 is not associated", throughput.ErrNoAddress), apierr.Precondition, "Join the Wi-Fi network"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e, ok := apierr.As(toAPIError(tt.err))
			if !ok || e.Code != tt.code {
				t.Fatalf("toAPIError(%v) = %v, want %s", tt.err, e, tt.code)
			}
			if !strings.Contains(e.Hint, tt.wantHint) {
				t.Errorf("hint = %q, want it to contain %q", e.Hint, tt.wantHint)
			}
		})
	}
}

// Readiness and the command line say the same next step as the refusal.
func TestPlatformHintsAreTheEnginesOwn(t *testing.T) {
	t.Parallel()
	for _, goos := range []string{"darwin", "linux", "windows"} {
		text, err := iperf3Missing(goos).Text(nil)
		if err != nil || text.Hint != throughput.InstallHint(goos) {
			t.Errorf("%s: hint = %q, %v, want %q", goos, text.Hint, err, throughput.InstallHint(goos))
		}
	}
	text, err := captureDenied(runtime.GOOS).Text(nil)
	if err != nil || capture.PermissionRemedy != "" && text.Hint != capture.PermissionRemedy {
		t.Errorf("hint = %q, %v, want %q", text.Hint, err, capture.PermissionRemedy)
	}
}

// An OS failure the engine does not name is classified; one nobody recognises
// is left for the interceptor to report as an internal fault, and a fallback
// names the subsystem without the raw text.
func TestUnnamedFailures(t *testing.T) {
	t.Parallel()
	diskFull := &fs.PathError{Op: "write", Path: "/data/surveys.db", Err: errors.New("read-only file system")}
	tests := []struct {
		name     string
		err      error
		fallback func(error) *apierr.Error
		code     apierr.Code
		inMsg    string
		notInMsg string
	}{
		{"read-only store", diskFull, nil, apierr.Precondition, "read-only", ""},
		{"unknown fault", errors.New("sqlite: corrupt page 7"), nil, "", "", ""},
		{"radio fault", errors.New("nl80211: EBUSY from driver"), radioFailed, apierr.Unavailable, "Wi-Fi adapter", "nl80211"},

		{"sentinel beats fallback", fmt.Errorf("%w: x", survey.ErrNotWalking), radioFailed, apierr.Precondition, "not in progress", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := toAPIError(tt.err)
			if tt.fallback != nil {
				got = orElse(tt.err, tt.fallback)
			}
			e, ok := apierr.As(got)
			if tt.code == "" {
				if ok {
					t.Fatalf("an unrecognised error became %v; the interceptor must report it as internal", e)
				}
				return
			}
			if !ok || e.Code != tt.code {
				t.Fatalf("got %v, want code %s", got, tt.code)
			}
			if !strings.Contains(e.Message, tt.inMsg) {
				t.Errorf("message %q, want %q in it", e.Message, tt.inMsg)
			}
			if tt.notInMsg != "" && strings.Contains(e.Message+e.Hint, tt.notInMsg) {
				t.Errorf("raw text %q reached the operator: %q / %q", tt.notInMsg, e.Message, e.Hint)
			}
			if e.Hint == "" {
				t.Error("no next step")
			}
		})
	}
}

func TestThroughputError(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		err   error
		code  apierr.Code
		inMsg string
	}{
		{"server refused", errors.New("dial 10.0.0.9:5201: connection refused"), apierr.Unreachable, "could not reach the iperf3 server"},
		{"iperf3 output unreadable", errors.New("iperf3: exit 1 bad json"), apierr.Unreachable, "did not complete"},
		{"no target set", survey.ErrNoThroughputTarget, apierr.Precondition, "No iperf3 server is set"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e, ok := apierr.As(throughputError(tt.err))
			if !ok || e.Code != tt.code || !strings.Contains(e.Message, tt.inMsg) {
				t.Fatalf("throughputError(%v) = %v, want %s with %q", tt.err, e, tt.code, tt.inMsg)
			}
			if strings.Contains(e.Message+e.Hint, "bad json") || e.Hint == "" {
				t.Errorf("message %q / hint %q: want no raw text and a next step", e.Message, e.Hint)
			}
		})
	}
}

// A code that a failed throughput test is stored under is in databases: it keeps its
// text for good.
func TestFailureReason(t *testing.T) {
	t.Parallel()
	denied := &fs.PathError{Op: "open", Path: "/dev/rfkill", Err: fs.ErrPermission}
	for name, tt := range map[string]struct {
		kind survey.Type
		err  error
		want i18n.Refusal
	}{
		"no adapter":         {survey.TypePassive, fmt.Errorf("sweep: %w", capture.ErrNoInterface), i18n.RefusedNoInterface},
		"an unknown failure": {survey.TypePassive, errors.New("nl80211: -71"), i18n.RefusedRadioFailed},
		"a panic":            {survey.TypePassive, fmt.Errorf("%w: index out of range", survey.ErrWalkFault), i18n.RefusedWalkFault},
		"a file, by path":    {survey.TypePassive, denied, i18n.RefusedOSAccessDenied},
		"stored: refused":    {survey.TypeThroughput, errors.New("dial 10.0.0.9:5201: connection refused"), i18n.RefusedIperf3ServerUnreachable},
		"stored: unreadable": {survey.TypeThroughput, errors.New("iperf3: exit 1 bad json"), i18n.RefusedThroughputTestFailed},
		"stored: no address": {survey.TypeThroughput, throughput.ErrNoAddress, i18n.RefusedNoAddress},
		"stored: not run":    {survey.TypeThroughput, denied, i18n.RefusedThroughputTestFailed},
	} {
		got := FailureReason(tt.kind, tt.err)
		if got.Code != string(tt.want) {
			t.Errorf("%s: %q, want %q", name, got.Code, tt.want)
		}
		if byPath := tt.want == i18n.RefusedOSAccessDenied; byPath != (got.Values["path"] == "/dev/rfkill") {
			t.Errorf("%s: values %v", name, got.Values)
		}
	}
}
