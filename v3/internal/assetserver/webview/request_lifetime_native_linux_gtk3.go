//go:build linux && cgo && gtk3 && !purego && !android

package webview

/*
#cgo linux pkg-config: gobject-2.0
#cgo CFLAGS: -I${SRCDIR}/../../mainthread
#include <glib-object.h>
#include <stdint.h>

// The C function of callbacks_linux.c that runs goWebviewRequestReleased on
// the main-thread worker.
extern void webviewRequestReleased(uintptr_t handle);

static void request_toggle_notify(gpointer data, GObject *object, gboolean last) {
	if (last) {
		webviewRequestReleased((uintptr_t)data);
	}
}

static void retain_request(GObject *request, uintptr_t handle) {
	g_object_add_toggle_ref(request, request_toggle_notify, (gpointer)handle);
}

static void release_request(GObject *request, uintptr_t handle) {
	g_object_remove_toggle_ref(request, request_toggle_notify, (gpointer)handle);
}

#include "request_lifetime_native_linux_gtk3_forward.h"
*/
import "C"

import "unsafe"

// retainRequestRef adds the toggle reference of a request on the main thread.
func retainRequestRef(object unsafe.Pointer, handle uintptr) {
	C.wailsMain_retain_request((*C.GObject)(object), C.uintptr_t(handle))
}

// releaseRequestRef removes the toggle reference that retainRequest added, on
// the main thread.
func releaseRequestRef(object unsafe.Pointer, handle uintptr) {
	C.wailsMain_release_request((*C.GObject)(object), C.uintptr_t(handle))
}

// goWebviewRequestReleased runs on the main-thread worker: the C function
// webviewRequestReleased of callbacks_linux.c hands it there from the toggle
// notification on the main thread.
//
//export goWebviewRequestReleased
func goWebviewRequestReleased(handle C.uintptr_t) {
	requestReleased(uintptr(handle))
}
