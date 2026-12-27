// SPDX-License-Identifier: BUSL-1.1

package captureadapter

import (
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"sync"

	"github.com/MustardSeedNetworks/roots/pkg/ifpolicy"

	"github.com/MustardSeedNetworks/trellis/core/survey"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
)

// Host is the machine's side: its adapters, what this process may do with
// them, and a backend reading one. The e2e build scripts it.
type Host interface {
	Adapters() ([]capture.Adapter, error)
	RequireCapabilities(mode capture.Mode) error
	Open(name string, mode capture.Mode) (survey.Scanner, error)
}

// Use installs the backend the survey engine reads, or reports why there is
// none.
type Use func(scanner survey.Scanner, err error)

// ErrNotApproved is a choice that needs the administrator's approval first.
var ErrNotApproved = errors.New("the adapter needs the administrator's approval in this mode")

// ErrUnknownAdapter is a name that is not one of this host's Wi-Fi adapters.
var ErrUnknownAdapter = errors.New("no Wi-Fi adapter by that name on this host")

// UnsupportedError is an adapter this platform cannot read in the mode asked
// for. Reason is empty when the platform has no such mode at all.
type UnsupportedError struct {
	Name   string
	Mode   capture.Mode
	Reason string
}

func (e *UnsupportedError) Error() string {
	if e.Reason != "" {
		return fmt.Sprintf("%s cannot be read in %s mode: %s", e.Name, e.Mode, e.Reason)
	}
	return fmt.Sprintf("%s mode is not available on this platform", e.Mode)
}

// ModeState is one way an adapter can be read.
type ModeState struct {
	Mode capture.Mode
	// Approved means an approval covering this mode is recorded.
	Approved bool
	// NeedsApproval means choosing it asks for the administrator's
	// password first.
	NeedsApproval bool
	// Selected means Trellis surveys with this adapter in this mode now.
	Selected bool
}

// AdapterState is one host adapter as the picker shows it.
type AdapterState struct {
	Name         string
	Label        string
	AutoDetected bool
	Unsupported  string
	Modes        []ModeState
}

// auto is what Trellis surveys with when nothing usable is selected: the
// auto-detected adapter, resolved on every scan, in OS-scan mode.
var auto = Entry{Mode: capture.ModeScan}

// Controller owns which adapter the survey engine reads, so a choice applies
// without a restart. Choices are serialised: two at once would race to
// install their backends.
type Controller struct {
	store Store
	host  Host
	use   Use

	mu      sync.Mutex
	current Entry
	// failed is why no backend is running, nil while one is.
	failed error
}

// errNotStarted is why no backend runs before Start.
var errNotStarted = errors.New("no adapter has been opened yet")

// NewController returns a controller that has installed nothing yet; Start
// installs the first backend.
func NewController(store Store, host Host, use Use) *Controller {
	return &Controller{store: store, host: host, use: use, failed: errNotStarted}
}

// Start installs the selected adapter, or the auto-detected one when nothing
// is selected or the selection is no longer usable: unplugged, its approval
// withdrawn, or refused by the OS.
func (c *Controller) Start() {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry := c.startEntry()
	scanner, err := c.host.Open(entry.Name, entry.Mode)
	if err != nil && entry != auto {
		slog.Warn("the selected Wi-Fi adapter could not be opened; surveying with the auto-detected one in scan mode",
			"adapter", entry.Name, "mode", entry.Mode, "error", err)
		entry = auto
		scanner, err = c.host.Open(entry.Name, entry.Mode)
	}
	c.install(entry, scanner, err)
}

// startEntry is the selection if it is still usable, and auto otherwise.
func (c *Controller) startEntry() Entry {
	selected, ok, err := c.store.Selected()
	if err != nil {
		slog.Warn("the selected Wi-Fi adapter could not be read; surveying with the auto-detected one in scan mode",
			"error", err)
		return auto
	}
	if !ok {
		return auto
	}
	if err := c.usable(selected); err != nil {
		slog.Warn("the selected Wi-Fi adapter is not usable; surveying with the auto-detected one in scan mode",
			"adapter", selected.Name, "mode", selected.Mode, "error", err)
		return auto
	}
	return selected
}

// usable checks a selection against the host as it is now.
func (c *Controller) usable(e Entry) error {
	adapter, err := c.adapter(e.Name, e.Mode)
	if err != nil {
		return err
	}
	approved, err := c.store.Approved()
	if err != nil {
		return err
	}
	if needsApproval(adapter, e, approved) {
		return errors.New("its approval is no longer recorded")
	}
	return c.host.RequireCapabilities(e.Mode)
}

// adapter finds name among the host's adapters and checks it can be read in
// mode.
func (c *Controller) adapter(name string, mode capture.Mode) (capture.Adapter, error) {
	adapters, err := c.host.Adapters()
	if err != nil {
		return capture.Adapter{}, err
	}
	i := slices.IndexFunc(adapters, func(a capture.Adapter) bool { return a.Name == name })
	if i < 0 {
		return capture.Adapter{}, fmt.Errorf("%w: %q", ErrUnknownAdapter, name)
	}
	adapter := adapters[i]
	if !slices.Contains(adapter.Modes, mode) {
		return capture.Adapter{}, &UnsupportedError{Name: name, Mode: mode, Reason: adapter.Unsupported}
	}
	return adapter, nil
}

// needsApproval is whether using e takes an approval: everything but the
// auto-detected adapter in scan mode, unless one is recorded.
func needsApproval(adapter capture.Adapter, e Entry, approved []Entry) bool {
	if adapter.AutoDetected && e.Mode == capture.ModeScan {
		return false
	}
	return !slices.ContainsFunc(approved, func(a Entry) bool { return a.covers(e) })
}

// Mode is the capture mode running now, or "unavailable" when no backend is.
func (c *Controller) Mode() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.failed != nil {
		return "unavailable"
	}
	return string(c.current.Mode)
}

// List is every Wi-Fi adapter on the host and how each can be read. An
// approvals file that cannot be trusted or read approves nothing, so the list
// is still shown, with everything but the auto-detected adapter in scan mode
// needing approval; choosing one reports why.
func (c *Controller) List() ([]AdapterState, error) {
	adapters, err := c.host.Adapters()
	if err != nil {
		return nil, err
	}
	// A daemon that cannot write approvals cannot have recorded any it
	// trusts, so there is nothing to read or to warn about on every load.
	var approved []Entry
	if c.store.Writable() {
		if approved, err = c.store.Approved(); err != nil {
			slog.Warn("the adapter approvals file approves nothing until it is fixed",
				"path", c.store.Path(), "error", err)
		}
	}

	c.mu.Lock()
	current, running := c.current, c.failed == nil
	c.mu.Unlock()

	states := make([]AdapterState, 0, len(adapters))
	for _, a := range adapters {
		state := AdapterState{Name: a.Name, Label: a.Label, AutoDetected: a.AutoDetected, Unsupported: a.Unsupported}
		for _, mode := range a.Modes {
			e := Entry{Name: a.Name, Mode: mode}
			state.Modes = append(state.Modes, ModeState{
				Mode:          mode,
				Approved:      slices.ContainsFunc(approved, func(x Entry) bool { return x.covers(e) }),
				NeedsApproval: needsApproval(a, e, approved),
				Selected: running && current.Mode == mode &&
					(current.Name == a.Name || current.Name == "" && a.AutoDetected),
			})
		}
		states = append(states, state)
	}
	return states, nil
}

// Pending is an adapter chosen earlier that Trellis no longer surveys with
// because its approval is not recorded: the approvals file lost it, so Start
// fell back to the auto-detected adapter. Approving it puts it back.
type Pending struct {
	Name  string
	Label string
	Mode  capture.Mode
}

// Pending reports the stored selection that waits on the administrator's
// approval. ok is false when there is none to approve: nothing selected, the
// selection in use or no longer on the host, or a daemon that cannot record
// approvals (or trust its approvals file) and so could not keep one.
func (c *Controller) Pending() (p Pending, ok bool) {
	if !c.store.Writable() {
		return Pending{}, false
	}
	selected, ok, err := c.store.Selected()
	if err != nil || !ok {
		return Pending{}, false
	}
	adapter, err := c.adapter(selected.Name, selected.Mode)
	if err != nil {
		return Pending{}, false
	}
	approved, err := c.store.Approved()
	if err != nil && !errors.Is(err, ifpolicy.ErrMalformed) || !needsApproval(adapter, selected, approved) {
		return Pending{}, false
	}
	return Pending{Name: adapter.Name, Label: adapter.Label, Mode: selected.Mode}, true
}

// Select surveys with the named adapter in mode from the next scan on. It
// takes no password, so it refuses with [ErrNotApproved] a choice that needs
// an approval not yet recorded; Approve is the way to that one.
func (c *Controller) Select(name string, mode capture.Mode) error {
	_, err := c.choose(name, mode, false)
	return err
}

// Approve records the administrator's approval of the named adapter in mode
// when it takes one, then selects it as Select does. The caller has confirmed
// the administrator's password. outcome is empty when no approval was needed.
func (c *Controller) Approve(name string, mode capture.Mode) (ifpolicy.Outcome, error) {
	return c.choose(name, mode, true)
}

// choose is Select and Approve. Nothing is recorded unless the adapter opens,
// so a refusal leaves the daemon as it was.
func (c *Controller) choose(name string, mode capture.Mode, approve bool) (outcome ifpolicy.Outcome, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry := Entry{Name: name, Mode: mode}
	adapter, err := c.adapter(name, mode)
	if err != nil {
		return "", err
	}
	if err := c.host.RequireCapabilities(mode); err != nil {
		return "", err
	}
	needed, err := c.approvalNeeded(adapter, entry)
	if approve && errors.Is(err, ifpolicy.ErrMalformed) { // which Approve sets aside
		needed, err = true, nil
	}
	if err != nil {
		return "", err
	}
	if needed && !approve {
		return "", fmt.Errorf("%w: %s in %s mode", ErrNotApproved, name, mode)
	}
	if needed && !c.store.Writable() {
		return "", ErrCannotRecord
	}
	scanner, err := c.host.Open(name, mode)
	if err != nil {
		return "", err
	}
	if needed {
		if outcome, err = c.store.Approve(entry); err != nil {
			return "", err
		}
	}
	if err := c.store.Select(entry); err != nil {
		return outcome, err
	}
	c.install(entry, scanner, nil)
	return outcome, nil
}

// approvalNeeded reads the approvals only for a choice that can need one, so
// the auto-detected adapter stays selectable whatever state the file is in. A
// daemon that cannot write approvals has none it trusts.
func (c *Controller) approvalNeeded(adapter capture.Adapter, e Entry) (bool, error) {
	if !needsApproval(adapter, e, nil) {
		return false, nil
	}
	if !c.store.Writable() {
		return true, nil
	}
	approved, err := c.store.Approved()
	if err != nil {
		return false, err
	}
	return needsApproval(adapter, e, approved), nil
}

// Withdraw removes the administrator's approval of the named adapter, which
// need not be plugged in. Trellis stops surveying with it at once, falling back
// to the auto-detected adapter, and forgets it as the adapter in use: it was
// withdrawn on purpose, so it is not left waiting on a new approval.
func (c *Controller) Withdraw(name string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, err := c.store.Withdraw(name); err != nil {
		return err
	}
	if c.current.Name == name {
		scanner, err := c.host.Open(auto.Name, auto.Mode)
		c.install(auto, scanner, err)
	}
	// Start may have fallen back from the stored selection, so it can name
	// the adapter while another is in use. One that does not parse is
	// Start's to warn about, not the withdrawal's.
	if selected, ok, err := c.store.Selected(); err == nil && ok && selected.Name == name {
		return c.store.Deselect()
	}
	return nil
}

func (c *Controller) install(e Entry, scanner survey.Scanner, err error) {
	c.current, c.failed = e, err
	if err != nil {
		c.use(nil, err)
		return
	}
	c.use(scanner, nil)
}

// ApprovalsPath is the approvals file, for an error that names it.
func (c *Controller) ApprovalsPath() string { return c.store.Path() }
