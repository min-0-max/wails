//go:build linux && cgo && !gtk3 && !purego && !android

package webview

/*
#cgo linux pkg-config: gobject-2.0
#include <glib-object.h>
#include <stdint.h>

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
*/
import "C"

import "unsafe"

// retainRequestRef adds the toggle reference of a request.
func retainRequestRef(object unsafe.Pointer, handle uintptr) {
	C.retain_request((*C.GObject)(object), C.uintptr_t(handle))
}

// releaseRequestRef removes the toggle reference that retainRequest added.
func releaseRequestRef(object unsafe.Pointer, handle uintptr) {
	C.release_request((*C.GObject)(object), C.uintptr_t(handle))
}

//export webviewRequestReleased
func webviewRequestReleased(handle C.uintptr_t) {
	requestReleased(uintptr(handle))
}
