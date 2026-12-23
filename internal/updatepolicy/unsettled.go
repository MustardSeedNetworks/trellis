// SPDX-License-Identifier: BUSL-1.1

package updatepolicy

import (
	"errors"
	"fmt"
	"runtime"

	"github.com/MustardSeedNetworks/roots/pkg/securedir"
	"github.com/MustardSeedNetworks/roots/pkg/update"
)

// ErrUnfinished is an update or a rollback that was cut off and is not finished.
var ErrUnfinished = errors.New("an update was cut off and is not finished")

// RefuseUnsettled refuses a data directory that an update still has to finish
// with. Every command that changes the data while the service is stopped asks it:
// finishing the update can put an older state back, over what the command did.
//
// It asks as root, who alone can read the record of an update. The service asks
// update.CheckState instead: a new version starts while its update is under way.
func RefuseUnsettled(dataDir string, trust securedir.Options) error {
	if err := update.CheckState(Product(), dataDir); err != nil {
		return err
	}
	if update.Unfinished(Product(), dataDir, trust) {
		return fmt.Errorf("%w: run %s to finish it, then try again", ErrUnfinished, finishCommand(runtime.GOOS))
	}
	return nil
}

// finishCommand is what finishes an update by hand on goos.
func finishCommand(goos string) string {
	if goos == "windows" {
		return "`trellisd update` as administrator"
	}
	return "`sudo trellisd update`"
}
