//go:build linux && cgo && gtk3 && !android && !server && !purego

package mainthread

/*
#cgo linux pkg-config: glib-2.0

#include "mainthread_linux.h"
*/
import "C"

import "runtime"

// The worker runs the Go code of every main-thread step: the closures of
// InvokeSync and InvokeAsync and the callbacks of the native code.
func init() {
	go func() {
		runtime.LockOSThread()
		C.wailsWorkerRun()
	}()
}

// IsWorker reports whether the caller runs on the worker, which runs the Go
// code of the main-thread steps.
func IsWorker() bool {
	return bool(C.wailsIsWorkerThread())
}
