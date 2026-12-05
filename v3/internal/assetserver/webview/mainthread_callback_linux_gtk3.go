//go:build linux && cgo && gtk3 && !android && !purego

package webview

/*
#include <stdint.h>
*/
import "C"

import "github.com/wailsapp/wails/v3/internal/mainthread"

// goWebviewMainThreadCallback runs on the main-thread worker: the C function
// webviewMainThreadCallback of callbacks_linux.c hands it there from the main
// thread.
//
//export goWebviewMainThreadCallback
func goWebviewMainThreadCallback(id C.uintptr_t) {
	runMainThreadCallback(uintptr(id))
}

// onMainThreadWorker reports whether the caller runs on the main-thread worker,
// which runs the Go code of the main-thread steps and calls C on the main
// thread through its forwards.
func onMainThreadWorker() bool {
	return mainthread.IsWorker()
}
