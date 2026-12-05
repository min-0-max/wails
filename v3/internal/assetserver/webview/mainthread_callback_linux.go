//go:build linux && cgo && !gtk3 && !android && !purego

package webview

/*
#include <stdint.h>
*/
import "C"

//export webviewMainThreadCallback
func webviewMainThreadCallback(id C.uintptr_t) {
	runMainThreadCallback(uintptr(id))
}

// onMainThreadWorker reports false: the GTK 4 backend has no main-thread
// worker, and its Go code of the main-thread steps runs on the main thread.
func onMainThreadWorker() bool {
	return false
}
