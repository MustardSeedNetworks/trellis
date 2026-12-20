// SPDX-License-Identifier: BUSL-1.1

//go:build unix

package datamigrate

import "syscall"

// noFollow makes opening a file that became a link between the walk and the
// copy fail instead of reading the link's target.
const noFollow = syscall.O_NOFOLLOW
