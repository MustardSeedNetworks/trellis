// SPDX-License-Identifier: BUSL-1.1

package api

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"runtime"
	"strings"

	"github.com/MustardSeedNetworks/roots/pkg/apierr"
	"github.com/MustardSeedNetworks/roots/pkg/ifpolicy"

	daemonv1 "github.com/MustardSeedNetworks/trellis/gen/trellis/daemon/v1"
	"github.com/MustardSeedNetworks/trellis/internal/auth"
	"github.com/MustardSeedNetworks/trellis/internal/capture"
	"github.com/MustardSeedNetworks/trellis/internal/captureadapter"
)

// outcomeNotRequired is the audit outcome of choosing an adapter that took no
// approval: the auto-detected one in scan mode, or one approved before.
const outcomeNotRequired = "not_required"

// ListCaptureAdapters lists every Wi-Fi adapter on the host. Every user sees
// which ones need approval; approving one is the administrator's, through the
// step-up ApproveCaptureAdapter requires.
func (h *DaemonServiceHandler) ListCaptureAdapters(
	_ context.Context,
	_ *daemonv1.ListCaptureAdaptersRequest,
) (*daemonv1.ListCaptureAdaptersResponse, error) {
	adapters, err := h.adapters.List()
	if err != nil {
		return nil, h.adapterFailure(err)
	}
	resp := &daemonv1.ListCaptureAdaptersResponse{Adapters: adapterMessages(adapters)}
	if p, ok := h.adapters.Pending(); ok {
		resp.PendingApproval = &daemonv1.PendingAdapterApproval{Name: p.Name, Label: p.Label, Mode: string(p.Mode)}
	}
	return resp, nil
}

// SelectCaptureAdapter switches to an adapter and mode that need no approval
// or have one, without a restart. Anything else is refused with
// interface_not_approved, which the UI answers with the approval dialog.
func (h *DaemonServiceHandler) SelectCaptureAdapter(
	ctx context.Context,
	req *daemonv1.SelectCaptureAdapterRequest,
) (*daemonv1.SelectCaptureAdapterResponse, error) {
	name, mode, err := adapterChoice(req.GetName(), req.GetMode())
	if err != nil {
		return nil, err
	}
	if err := h.adapters.Select(name, mode); err != nil {
		return nil, h.adapterFailure(err)
	}
	slog.InfoContext(ctx, "capture adapter selected",
		"event", "capture.adapter_selected", "username", auth.Username(ctx), "adapter", name, "mode", mode)
	adapters, err := h.adapters.List()
	if err != nil {
		return nil, h.adapterFailure(err)
	}
	return &daemonv1.SelectCaptureAdapterResponse{Adapters: adapterMessages(adapters), CaptureMode: h.adapters.Mode()}, nil
}

// ApproveCaptureAdapter approves the named adapter in the mode asked for when
// it takes an approval, then switches to it without a restart. The gate has
// confirmed the password (cmd/trellisd lists this as a host action).
func (h *DaemonServiceHandler) ApproveCaptureAdapter(
	ctx context.Context,
	req *daemonv1.ApproveCaptureAdapterRequest,
) (*daemonv1.ApproveCaptureAdapterResponse, error) {
	name, mode, err := adapterChoice(req.GetName(), req.GetMode())
	if err != nil {
		return nil, err
	}
	outcome, err := h.adapters.Approve(name, mode)
	if err != nil {
		slog.WarnContext(ctx, "capture adapter not approved",
			"event", "capture.adapter_approval_failed", "username", auth.Username(ctx),
			"adapter", name, "mode", mode, "error", err)
		return nil, h.adapterFailure(err)
	}
	logged := string(outcome)
	if logged == "" {
		logged = outcomeNotRequired
	}
	slog.InfoContext(ctx, "capture adapter approved",
		"event", "capture.adapter_approved", "username", auth.Username(ctx),
		"adapter", name, "mode", mode, "outcome", logged)

	adapters, err := h.adapters.List()
	if err != nil {
		return nil, h.adapterFailure(err)
	}
	return &daemonv1.ApproveCaptureAdapterResponse{Adapters: adapterMessages(adapters), CaptureMode: h.adapters.Mode()}, nil
}

// WithdrawCaptureAdapterApproval removes the approval of the named adapter.
// When it is in use Trellis falls back to the auto-detected adapter without a
// restart. The gate has confirmed the password (cmd/trellisd lists this as a
// host action).
func (h *DaemonServiceHandler) WithdrawCaptureAdapterApproval(
	ctx context.Context,
	req *daemonv1.WithdrawCaptureAdapterApprovalRequest,
) (*daemonv1.WithdrawCaptureAdapterApprovalResponse, error) {
	name := req.GetName()
	if name == "" {
		return nil, missing("name")
	}
	if err := h.adapters.Withdraw(name); err != nil {
		slog.WarnContext(ctx, "capture adapter approval not withdrawn",
			"event", "capture.adapter_withdrawal_failed", "username", auth.Username(ctx),
			"adapter", name, "error", err)
		return nil, h.adapterFailure(err)
	}
	slog.InfoContext(ctx, "capture adapter approval withdrawn",
		"event", "capture.adapter_approval_withdrawn", "username", auth.Username(ctx), "adapter", name)

	adapters, err := h.adapters.List()
	if err != nil {
		return nil, h.adapterFailure(err)
	}
	return &daemonv1.WithdrawCaptureAdapterApprovalResponse{
		Adapters: adapterMessages(adapters), CaptureMode: h.adapters.Mode(),
	}, nil
}

// adapterChoice reads the adapter and mode a choice names.
func adapterChoice(name, rawMode string) (string, capture.Mode, error) {
	if name == "" {
		return "", "", missing("name")
	}
	mode, err := captureadapter.ParseMode(rawMode)
	if err != nil {
		return "", "", apierr.Wrap(err, apierr.InvalidInput, "The capture mode must be scan or monitor.",
			"Reload the page and choose the adapter again.").WithField("mode")
	}
	return name, mode, nil
}

func adapterMessages(adapters []captureadapter.AdapterState) []*daemonv1.CaptureAdapter {
	out := make([]*daemonv1.CaptureAdapter, 0, len(adapters))
	for _, a := range adapters {
		msg := &daemonv1.CaptureAdapter{
			Name: a.Name, Label: a.Label, AutoDetected: a.AutoDetected, UnsupportedReason: a.Unsupported,
		}
		for _, m := range a.Modes {
			msg.Modes = append(msg.Modes, &daemonv1.CaptureAdapterMode{
				Mode: string(m.Mode), Approved: m.Approved, NeedsApproval: m.NeedsApproval, Selected: m.Selected,
			})
		}
		out = append(out, msg)
	}
	return out
}

// adapterFailure is the next step for a choice the daemon refused: the service
// when the process lacks a capability, the file and its fix when the
// approvals cannot be trusted.
func (h *DaemonServiceHandler) adapterFailure(err error) error {
	if capErr, ok := errors.AsType[*capture.CapabilityError](err); ok {
		return apierr.Wrap(err, apierr.PermissionDenied,
			fmt.Sprintf("Trellis does not have the Linux capabilities %s mode needs (%s).",
				capErr.Mode, strings.Join(capErr.Missing, ", ")),
			capture.CapabilityRemedy)
	}
	if unsupported, ok := errors.AsType[*captureadapter.UnsupportedError](err); ok {
		// Every platform scans, so a mode with no reason is monitor.
		if unsupported.Reason == "" {
			return apierr.Wrap(err, apierr.Precondition,
				"Monitor mode is available on Linux only.",
				"Choose scan mode instead.").WithField("mode")
		}
		return apierr.Wrap(err, apierr.Precondition,
			fmt.Sprintf("Trellis cannot survey with %s: %s.", unsupported.Name, unsupported.Reason),
			"Choose the adapter marked as detected automatically.").WithField("name")
	}
	path := h.adapters.ApprovalsPath()
	switch {
	case errors.Is(err, captureadapter.ErrNotApproved):
		return apierr.Wrap(err, apierr.InterfaceNotApproved,
			"Trellis has not been allowed to survey with this adapter in this mode.",
			"Choose it in Settings > Daemon > Wi-Fi adapter and confirm with your password.").WithField("name")
	case errors.Is(err, captureadapter.ErrUnknownAdapter):
		return apierr.Wrap(err, apierr.InterfaceNotFound,
			"That Wi-Fi adapter is not on this host. It may have been unplugged.",
			"Plug it back in, or pick another adapter from the list.").WithField("name")
	case errors.Is(err, captureadapter.ErrNoApproval):
		return apierr.Wrap(err, apierr.NotFound,
			"Trellis has no approval of this adapter to withdraw.",
			"Reload the page to see which adapters are approved now.").WithField("name")
	case errors.Is(err, captureadapter.ErrCannotRecord):
		return apierr.Wrap(err, apierr.PermissionDenied,
			"This Trellis cannot record adapter approvals in "+path+".",
			cannotRecordHint(runtime.GOOS))
	case errors.Is(err, ifpolicy.ErrUntrusted):
		return apierr.Wrap(err, apierr.ConfigInvalid,
			fmt.Sprintf("The adapter approvals file %s is not trusted, so no adapter is approved.", path),
			fmt.Sprintf("Make it owned by the account Trellis runs as and writable only by it "+
				"(`chmod go-w %s`), then retry.", path))
	case errors.Is(err, ifpolicy.ErrMalformed):
		return apierr.Wrap(err, apierr.ConfigInvalid,
			fmt.Sprintf("The adapter approvals file %s cannot be read, so no adapter is approved.", path),
			"Fix or delete the line the daemon log names: each line is an adapter name, "+
				"optionally followed by `monitor`.")
	}
	return toAPIError(err)
}

// cannotRecordHint is the next step for a daemon that cannot write approvals.
// On Windows that is every survey session (ADR-0014); elsewhere it is a daemon
// started as an account that does not own its data directory.
func cannotRecordHint(goos string) string {
	if goos == "windows" {
		return "Survey with the adapter detected automatically: Trellis cannot approve another adapter on Windows yet."
	}
	return "Start Trellis as the account that owns its data directory, then choose the adapter again."
}
