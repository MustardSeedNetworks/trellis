// SPDX-License-Identifier: BUSL-1.1

package captureadapter

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/MustardSeedNetworks/roots/pkg/ifpolicy"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/core/wifi"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
)

var (
	scan    = capture.ModeScan
	monitor = capture.ModeMonitor
)

func TestCodecRoundTrip(t *testing.T) {
	tests := []struct {
		line    string
		want    Entry
		wantErr bool
	}{
		{"wlan1", Entry{"wlan1", scan}, false},
		{"wlan1 monitor", Entry{"wlan1", monitor}, false},
		{"{4D36E972-E325-11CE-BFC1-08002BE10318}", Entry{"{4D36E972-E325-11CE-BFC1-08002BE10318}", scan}, false},
		{"wlan1 scan", Entry{}, true},
		{"wlan1 monitor extra", Entry{}, true},
		{"", Entry{}, true},
		{"#wlan1", Entry{}, true},
	}
	for _, tt := range tests {
		t.Run(tt.line, func(t *testing.T) {
			got, err := Codec{}.Parse(tt.line)
			if (err != nil) != tt.wantErr {
				t.Fatalf("Parse(%q) error = %v, want error %v", tt.line, err, tt.wantErr)
			}
			if err != nil {
				return
			}
			if got != tt.want {
				t.Errorf("Parse(%q) = %+v, want %+v", tt.line, got, tt.want)
			}
			if back := (Codec{}).Format(got); back != tt.line {
				t.Errorf("Format(Parse(%q)) = %q", tt.line, back)
			}
		})
	}
}

func TestCodecTransitionKeepsOneLinePerAdapter(t *testing.T) {
	tests := []struct {
		name         string
		existing     []Entry
		approve      Entry
		wantResult   Entry
		wantReplaced []Entry
	}{
		{"new adapter", nil, Entry{"wlan1", scan}, Entry{"wlan1", scan}, nil},
		{"monitor widens scan", []Entry{{"wlan1", scan}}, Entry{"wlan1", monitor},
			Entry{"wlan1", monitor}, []Entry{{"wlan1", scan}}},
		{"scan is inside monitor", []Entry{{"wlan1", monitor}}, Entry{"wlan1", scan}, Entry{"wlan1", monitor}, nil},
		{"other adapters untouched", []Entry{{"wlan2", monitor}}, Entry{"wlan1", scan}, Entry{"wlan1", scan}, nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Codec{}.Transition(tt.existing, tt.approve)
			if got.Result != tt.wantResult || !slices.Equal(got.Replaced, tt.wantReplaced) {
				t.Errorf("Transition = %+v, want result %+v replacing %+v", got, tt.wantResult, tt.wantReplaced)
			}
		})
	}
	if err := (Codec{}).Validate([]Entry{{"wlan1", scan}, {"wlan1", monitor}}); err == nil {
		t.Error("Validate accepted one adapter on two lines")
	}
}

func TestStoreApprovesAndSelects(t *testing.T) {
	store := Open(t.TempDir())
	if got, err := store.Approved(); err != nil || len(got) != 0 {
		t.Fatalf("Approved on a new data dir = %v, %v; want nothing", got, err)
	}
	if _, ok, err := store.Selected(); ok || err != nil {
		t.Fatalf("Selected on a new data dir = %v, %v; want none", ok, err)
	}

	for _, step := range []struct {
		approve Entry
		want    ifpolicy.Outcome
	}{
		{Entry{"wlan1", scan}, ifpolicy.Added},
		{Entry{"wlan1", scan}, ifpolicy.Present},
		{Entry{"wlan1", monitor}, ifpolicy.Changed},
		{Entry{"wlan1", scan}, ifpolicy.Present},
	} {
		if got, err := store.Approve(step.approve); err != nil || got != step.want {
			t.Fatalf("Approve(%+v) = %q, %v; want %q", step.approve, got, err, step.want)
		}
	}
	if got, err := store.Approved(); err != nil || !slices.Equal(got, []Entry{{"wlan1", monitor}}) {
		t.Errorf("Approved = %v, %v; want wlan1 monitor alone", got, err)
	}

	if err := store.Select(Entry{"wlan1", monitor}); err != nil {
		t.Fatalf("Select: %v", err)
	}
	if got, ok, err := store.Selected(); err != nil || !ok || got != (Entry{"wlan1", monitor}) {
		t.Errorf("Selected = %+v, %v, %v; want wlan1 monitor", got, ok, err)
	}
}

// fakeHost is a host with wlan0 (auto-detected) and wlan1, both readable in
// the modes given, and an optional capability refusal.
type fakeHost struct {
	adapters []capture.Adapter
	missing  error
	opened   []Entry
}

func newFakeHost(modes ...capture.Mode) *fakeHost {
	return &fakeHost{adapters: []capture.Adapter{
		{Name: "wlan0", Label: "wlan0", AutoDetected: true, Modes: modes},
		{Name: "wlan1", Label: "wlan1", Modes: modes},
		{Name: "en1", Label: "en1", Unsupported: "macOS scans with the default Wi-Fi adapter only"},
	}}
}

func (h *fakeHost) Adapters() ([]capture.Adapter, error) { return h.adapters, nil }

func (h *fakeHost) RequireCapabilities(capture.Mode) error { return h.missing }

func (h *fakeHost) Open(name string, mode capture.Mode) (survey.Scanner, error) {
	if name != "" && !slices.ContainsFunc(h.adapters, func(a capture.Adapter) bool { return a.Name == name }) {
		return nil, capture.ErrNoInterface
	}
	h.opened = append(h.opened, Entry{name, mode})
	return scanner{Entry{name, mode}}, nil
}

// scanner is the backend a fake host opened, identified by what it reads.
type scanner struct{ reads Entry }

func (scanner) Scan(context.Context) (wifi.Sweep, error) { return wifi.Sweep{}, nil }

// recorder keeps what the controller installed.
type recorder struct {
	scanner survey.Scanner
	err     error
}

func (r *recorder) use(s survey.Scanner, err error) { r.scanner, r.err = s, err }

func TestApprove(t *testing.T) {
	capErr := &capture.CapabilityError{Mode: monitor, Missing: []string{"CAP_NET_RAW"}}
	tests := []struct {
		name        string
		host        *fakeHost
		adapter     string
		mode        capture.Mode
		wantOutcome ifpolicy.Outcome
		wantErr     func(error) bool
	}{
		{"auto-detected in scan mode takes no approval", newFakeHost(scan, monitor), "wlan0", scan, "", nil},
		{"another adapter is approved", newFakeHost(scan, monitor), "wlan1", scan, ifpolicy.Added, nil},
		{"monitor on the auto-detected adapter is approved", newFakeHost(scan, monitor), "wlan0", monitor, ifpolicy.Added, nil},
		{"unknown adapter is refused", newFakeHost(scan, monitor), "eth0", scan, "",
			func(err error) bool { return errors.Is(err, ErrUnknownAdapter) }},
		{"monitor where the platform has none is refused", newFakeHost(scan), "wlan1", monitor, "",
			func(err error) bool {
				u, ok := errors.AsType[*UnsupportedError](err)
				return ok && u.Reason == ""
			}},
		{"an adapter the OS cannot scan with is refused", newFakeHost(scan), "en1", scan, "",
			func(err error) bool {
				u, ok := errors.AsType[*UnsupportedError](err)
				return ok && u.Reason != ""
			}},
		{"missing capability is refused with its command", &fakeHost{adapters: newFakeHost(scan, monitor).adapters, missing: capErr},
			"wlan1", monitor, "", func(err error) bool { return errors.Is(err, capErr) }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := Open(t.TempDir())
			var rec recorder
			c := NewController(store, tt.host, rec.use)
			c.Start()

			outcome, err := c.Approve(tt.adapter, tt.mode)
			if tt.wantErr != nil {
				if !tt.wantErr(err) {
					t.Fatalf("Approve = %v, want the refusal this case names", err)
				}
				if approved, _ := store.Approved(); len(approved) != 0 {
					t.Errorf("a refused selection recorded %v", approved)
				}
				if _, ok, _ := store.Selected(); ok {
					t.Error("a refused selection was recorded as the adapter in use")
				}
				if rec.scanner != (scanner{auto}) {
					t.Errorf("a refused selection installed %v", rec.scanner)
				}
				return
			}
			if err != nil || outcome != tt.wantOutcome {
				t.Fatalf("Approve = %q, %v; want %q", outcome, err, tt.wantOutcome)
			}
			want := Entry{tt.adapter, tt.mode}
			if rec.scanner != (scanner{want}) {
				t.Errorf("installed %v, want a backend reading %+v", rec.scanner, want)
			}
			if c.Mode() != string(tt.mode) {
				t.Errorf("Mode = %q, want %q", c.Mode(), tt.mode)
			}
			states, err := c.List()
			if err != nil {
				t.Fatalf("List: %v", err)
			}
			for _, a := range states {
				for _, m := range a.Modes {
					if m.Selected != (a.Name == tt.adapter && m.Mode == tt.mode) {
						t.Errorf("%s %s selected = %v after choosing %+v", a.Name, m.Mode, m.Selected, want)
					}
					if a.Name == tt.adapter && m.Mode == tt.mode && m.NeedsApproval {
						t.Errorf("%s %s still needs approval after it was chosen", a.Name, m.Mode)
					}
				}
			}
		})
	}
}

// Select takes no password, so it switches only to what needs no approval or
// is approved already, and refuses the rest without recording anything.
func TestSelectSwitchesOnlyToWhatIsApproved(t *testing.T) {
	store := Open(t.TempDir())
	var rec recorder
	c := NewController(store, newFakeHost(scan, monitor), rec.use)
	c.Start()

	steps := []struct {
		name    string
		entry   Entry
		approve bool
		wantErr error
	}{
		{"another adapter before approval", Entry{"wlan1", scan}, false, ErrNotApproved},
		{"monitor before approval", Entry{"wlan0", monitor}, false, ErrNotApproved},
		{"approve it", Entry{"wlan1", scan}, true, nil},
		{"back to the auto-detected adapter", Entry{"wlan0", scan}, false, nil},
		{"back to the approved one, no approval", Entry{"wlan1", scan}, false, nil},
		{"a scan approval does not cover monitor", Entry{"wlan1", monitor}, false, ErrNotApproved},
	}
	for _, step := range steps {
		var err error
		if step.approve {
			_, err = c.Approve(step.entry.Name, step.entry.Mode)
		} else {
			err = c.Select(step.entry.Name, step.entry.Mode)
		}
		if !errors.Is(err, step.wantErr) {
			t.Fatalf("%s: err = %v, want %v", step.name, err, step.wantErr)
		}
		if err == nil && rec.scanner != (scanner{step.entry}) {
			t.Errorf("%s: installed %v, want %+v", step.name, rec.scanner, step.entry)
		}
	}
	if approved, _ := store.Approved(); !slices.Equal(approved, []Entry{{"wlan1", scan}}) {
		t.Errorf("approvals = %v, want only the one approved", approved)
	}
}

func TestStartFallsBackToTheAutoDetectedAdapter(t *testing.T) {
	tests := []struct {
		name     string
		approved []Entry
		selected Entry
		host     *fakeHost
		want     Entry
	}{
		{"nothing selected", nil, Entry{}, newFakeHost(scan, monitor), auto},
		{"approved selection is used", []Entry{{"wlan1", monitor}}, Entry{"wlan1", monitor},
			newFakeHost(scan, monitor), Entry{"wlan1", monitor}},
		{"selection without its approval", nil, Entry{"wlan1", scan}, newFakeHost(scan, monitor), auto},
		{"monitor approval withdrawn to scan", []Entry{{"wlan1", scan}}, Entry{"wlan1", monitor},
			newFakeHost(scan, monitor), auto},
		{"selected adapter unplugged", []Entry{{"wlan9", scan}}, Entry{"wlan9", scan}, newFakeHost(scan), auto},
		{"capability since removed", []Entry{{"wlan1", monitor}}, Entry{"wlan1", monitor},
			&fakeHost{adapters: newFakeHost(scan, monitor).adapters, missing: errors.New("no CAP_NET_RAW")}, auto},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dir := t.TempDir()
			store := Open(dir)
			for _, e := range tt.approved {
				if _, err := store.Approve(e); err != nil {
					t.Fatalf("Approve: %v", err)
				}
			}
			if tt.selected != (Entry{}) {
				if err := store.Select(tt.selected); err != nil {
					t.Fatalf("Select: %v", err)
				}
			}
			var rec recorder
			NewController(store, tt.host, rec.use).Start()
			if rec.err != nil || rec.scanner != (scanner{tt.want}) {
				t.Errorf("Start installed %v (%v), want a backend reading %+v", rec.scanner, rec.err, tt.want)
			}
		})
	}
}

func TestStartReportsAHostWithNoBackend(t *testing.T) {
	var rec recorder
	c := NewController(Open(t.TempDir()), noRadio{}, rec.use)
	c.Start()
	if rec.scanner != nil || !errors.Is(rec.err, capture.ErrNoInterface) {
		t.Errorf("Start installed %v, %v; want no backend and the reason", rec.scanner, rec.err)
	}
	if c.Mode() != "unavailable" {
		t.Errorf("Mode = %q, want unavailable", c.Mode())
	}
}

type noRadio struct{}

func (noRadio) Adapters() ([]capture.Adapter, error) { return nil, nil }

func (noRadio) RequireCapabilities(capture.Mode) error { return nil }

func (noRadio) Open(string, capture.Mode) (survey.Scanner, error) { return nil, capture.ErrNoInterface }

// A selection file that cannot be read, such as one without a number, is a
// fallback to the adapter that needs no approval, not a failed start.
func TestStartSurvivesAnUnreadableSelection(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, SelectionFile), []byte("wlan1 monitor\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	var rec recorder
	NewController(Open(dir), newFakeHost(scan), rec.use).Start()
	if rec.scanner != (scanner{auto}) {
		t.Errorf("Start installed %v, want the auto-detected adapter", rec.scanner)
	}
}

// Pending is the stored selection Start fell back from for want of its
// approval, and nothing else; approving it clears it and surveys with it.
func TestPending(t *testing.T) {
	tests := []struct {
		name     string
		approved []Entry
		selected Entry
		host     *fakeHost
		want     Pending
		wantOK   bool
	}{
		{"nothing selected", nil, Entry{}, newFakeHost(scan, monitor), Pending{}, false},
		{"approved selection in use", []Entry{{"wlan1", monitor}}, Entry{"wlan1", monitor},
			newFakeHost(scan, monitor), Pending{}, false},
		{"auto-detected adapter in scan mode", nil, Entry{"wlan0", scan}, newFakeHost(scan, monitor), Pending{}, false},
		{"selection without its approval", nil, Entry{"wlan1", scan}, newFakeHost(scan, monitor),
			Pending{Name: "wlan1", Label: "wlan1", Mode: scan}, true},
		{"monitor approval withdrawn to scan", []Entry{{"wlan1", scan}}, Entry{"wlan1", monitor},
			newFakeHost(scan, monitor), Pending{Name: "wlan1", Label: "wlan1", Mode: monitor}, true},
		{"selected adapter unplugged", nil, Entry{"wlan9", scan}, newFakeHost(scan), Pending{}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := Open(t.TempDir())
			for _, e := range tt.approved {
				if _, err := store.Approve(e); err != nil {
					t.Fatalf("Approve: %v", err)
				}
			}
			if tt.selected != (Entry{}) {
				if err := store.Select(tt.selected); err != nil {
					t.Fatalf("Select: %v", err)
				}
			}
			var rec recorder
			c := NewController(store, tt.host, rec.use)
			c.Start()
			got, ok := c.Pending()
			if ok != tt.wantOK || got != tt.want {
				t.Fatalf("Pending = %+v, %v; want %+v, %v", got, ok, tt.want, tt.wantOK)
			}
			if !ok {
				return
			}
			if _, err := c.Approve(got.Name, got.Mode); err != nil {
				t.Fatalf("Approve the pending selection: %v", err)
			}
			if p, ok := c.Pending(); ok {
				t.Errorf("Pending = %+v after approving it", p)
			}
			want := Entry{got.Name, got.Mode}
			if rec.scanner != (scanner{want}) {
				t.Errorf("installed %v after approval, want a backend reading %+v", rec.scanner, want)
			}
		})
	}
}

// Withdrawing an approval stops Trellis using the adapter at once and leaves
// nothing pending: the administrator withdrew it on purpose.
func TestWithdraw(t *testing.T) {
	tests := []struct {
		name         string
		approved     []Entry
		choose       Entry
		host         *fakeHost
		withdraw     string
		wantErr      error
		wantApproved []Entry
		wantInUse    Entry
		wantSelected bool
	}{
		{"an approved adapter not in use", []Entry{{"wlan1", scan}}, Entry{}, newFakeHost(scan, monitor),
			"wlan1", nil, nil, auto, false},
		{"the adapter in use falls back to the auto-detected one", []Entry{{"wlan1", monitor}},
			Entry{"wlan1", monitor}, newFakeHost(scan, monitor), "wlan1", nil, nil, auto, false},
		{"monitor on the auto-detected adapter in use", []Entry{{"wlan0", monitor}},
			Entry{"wlan0", monitor}, newFakeHost(scan, monitor), "wlan0", nil, nil, auto, false},
		{"another adapter's approval leaves the one in use", []Entry{{"wlan0", monitor}, {"wlan1", scan}},
			Entry{"wlan1", scan}, newFakeHost(scan, monitor), "wlan0", nil, []Entry{{"wlan1", scan}},
			Entry{"wlan1", scan}, true},
		{"an unplugged adapter", []Entry{{"wlan9", scan}}, Entry{}, newFakeHost(scan, monitor),
			"wlan9", nil, nil, auto, false},
		{"an adapter with no approval", []Entry{{"wlan1", scan}}, Entry{"wlan1", scan}, newFakeHost(scan, monitor),
			"wlan0", ErrNoApproval, []Entry{{"wlan1", scan}}, Entry{"wlan1", scan}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := Open(t.TempDir())
			var rec recorder
			c := NewController(store, tt.host, rec.use)
			c.Start()
			for _, e := range tt.approved {
				if _, err := store.Approve(e); err != nil {
					t.Fatalf("Approve: %v", err)
				}
			}
			if tt.choose != (Entry{}) {
				if err := c.Select(tt.choose.Name, tt.choose.Mode); err != nil {
					t.Fatalf("Select: %v", err)
				}
			}

			if err := c.Withdraw(tt.withdraw); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Withdraw(%q) = %v, want %v", tt.withdraw, err, tt.wantErr)
			}
			if got, err := store.Approved(); err != nil || !slices.Equal(got, tt.wantApproved) {
				t.Errorf("Approved = %v, %v; want %v", got, err, tt.wantApproved)
			}
			if rec.err != nil || rec.scanner != (scanner{tt.wantInUse}) {
				t.Errorf("installed %v (%v), want a backend reading %+v", rec.scanner, rec.err, tt.wantInUse)
			}
			if _, ok, _ := store.Selected(); ok != tt.wantSelected {
				t.Errorf("a stored selection = %v, want %v", ok, tt.wantSelected)
			}
			if p, ok := c.Pending(); ok {
				t.Errorf("Pending = %+v after the withdrawal", p)
			}
		})
	}
}

// A selection Start fell back from (its capability went) is forgotten with
// its approval, so it does not come back as pending.
func TestWithdrawForgetsASelectionNotInUse(t *testing.T) {
	store := Open(t.TempDir())
	if _, err := store.Approve(Entry{"wlan1", monitor}); err != nil {
		t.Fatalf("Approve: %v", err)
	}
	if err := store.Select(Entry{"wlan1", monitor}); err != nil {
		t.Fatalf("Select: %v", err)
	}
	var rec recorder
	host := &fakeHost{adapters: newFakeHost(scan, monitor).adapters, missing: errors.New("no CAP_NET_RAW")}
	c := NewController(store, host, rec.use)
	c.Start()
	if rec.scanner != (scanner{auto}) {
		t.Fatalf("Start installed %v, want the auto-detected adapter", rec.scanner)
	}
	if err := c.Withdraw("wlan1"); err != nil {
		t.Fatalf("Withdraw: %v", err)
	}
	if _, ok, _ := store.Selected(); ok {
		t.Error("the withdrawn adapter is still the stored selection")
	}
}
