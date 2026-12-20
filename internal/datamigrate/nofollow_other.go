// SPDX-License-Identifier: BUSL-1.1

//go:build !unix

package datamigrate

// noFollow is zero where the migration never runs; os.Root still keeps every
// open inside the source.
const noFollow = 0
