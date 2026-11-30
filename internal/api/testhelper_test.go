package api_test

// testhelper_test.go centralises survey-manager construction for this suite,
// mirroring core/survey's helper. NewManager opens a database and can fail; a
// test that ignored that would fail later on a nil handle, pointing at the
// symptom instead of the cause.

import (
	"testing"

	"connectrpc.com/connect/v2"
	"github.com/MustardSeedNetworks/foundation/pkg/apierr"

	"github.com/MustardSeedNetworks/trellis/core/survey"
)

// wireCode is the Connect code a client receives for a handler's error: an
// *apierr.Error leaves through the error interceptor with its code's mapping,
// and anything else is reported as the transport would.
func wireCode(err error) connect.Code {
	if e, ok := apierr.As(err); ok {
		return connect.Code(e.Code.ConnectCode())
	}
	return connect.CodeOf(err)
}

func mustManager(
	tb testing.TB,
	path string,
	scanner survey.Scanner,
	conn survey.ConnectionMonitor,
	meter survey.ThroughputMeter,
	detector survey.AnomalyDetector,
) *survey.Manager {
	tb.Helper()
	m, err := survey.NewManager(path, scanner, conn, meter, detector)
	if err != nil {
		tb.Fatalf("NewManager(%q): %v", path, err)
	}
	tb.Cleanup(func() { _ = m.Close() })
	return m
}
