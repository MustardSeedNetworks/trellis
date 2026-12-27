// SPDX-License-Identifier: BUSL-1.1

package main

import (
	"errors"
	"fmt"
	"io"

	"github.com/MustardSeedNetworks/roots/pkg/winservice"
)

// showServiceStatus also says why the service is stopped, unless that was on request.
func showServiceStatus(service winservice.Service, out io.Writer) error {
	state, err := service.Status()
	if err != nil {
		return err
	}
	reason, reasonErr := service.StopReason()
	if reason != "" {
		reason = "Reason:  " + reason + "\n"
	}
	_, err = fmt.Fprintf(out, "Service: %s\nStatus:  %s\n%s", serviceDisplayName, state, reason)
	return errors.Join(err, reasonErr)
}
