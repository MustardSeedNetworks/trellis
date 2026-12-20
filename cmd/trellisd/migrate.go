// SPDX-License-Identifier: BUSL-1.1

package main

const migrateUsage = `Usage: trellisd migrate-data [--from DIR]

Copies an operator's surveys from the store the old user unit kept in their
home into the service's data directory, owned by the trellis account
(ADR-0015). The package runs it at install; run it as root with --from to
migrate a store it did not find, such as one under a custom XDG_DATA_HOME.
It copies only into an empty data directory and leaves the source in place.
Stop the service first: systemctl stop trellisd.

Flags:
`
