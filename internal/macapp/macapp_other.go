// SPDX-License-Identifier: BUSL-1.1

//go:build !darwin || !cgo

package macapp

// Run runs serve: only macOS has an application to be.
func Run(serve func() error, _ func()) error { return serve() }
