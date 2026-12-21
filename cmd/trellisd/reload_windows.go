// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"context"
	"os"

	"github.com/MustardSeedNetworks/roots/pkg/httpserver"
)

// notifyHangup returns no channel: Windows has no SIGHUP.
func notifyHangup() (hangups <-chan os.Signal, stop func()) { return nil, func() {} }

// reloadOnHangup does nothing: the listener's file poll picks up a renewed
// certificate on its own.
func reloadOnHangup(context.Context, <-chan os.Signal, *httpserver.Listener) {}
