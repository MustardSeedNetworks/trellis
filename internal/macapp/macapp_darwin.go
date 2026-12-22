// SPDX-License-Identifier: BUSL-1.1

//go:build darwin && cgo

package macapp

/*
#cgo CFLAGS: -fobjc-arc -Wall
#cgo LDFLAGS: -framework AppKit
#include "macapp_darwin.h"
*/
import "C"

import (
	"os"
	"runtime"
	"sync/atomic"
	"syscall"
)

// AppKit runs on the process's first thread, which is the main goroutine's
// only while it is locked there from the start.
func init() { runtime.LockOSThread() }

var onReopen atomic.Pointer[func()]

// Run runs serve as a macOS application and returns what it returns. Call it
// from main's goroutine.
//
// macOS never starts a second copy of an application that is running: it asks
// the running one to reopen, and Run answers by calling reopened. A request to
// quit, from the operator or a logout, becomes the SIGTERM serve already
// stops on; AppKit then exits the process once serve has returned, and Run does
// not return.
func Run(serve func() error, reopened func()) error {
	onReopen.Store(&reopened)
	result := make(chan error, 1)
	go func() {
		result <- serve()
		C.macapp_stop()
	}()
	C.macapp_run()
	return <-result
}

//export macappReopened
func macappReopened() {
	if f := onReopen.Load(); f != nil {
		go (*f)()
	}
}

//export macappQuit
func macappQuit() { _ = syscall.Kill(os.Getpid(), syscall.SIGTERM) }
