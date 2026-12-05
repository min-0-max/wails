//go:build linux && cgo && gtk3 && !android && !purego

#include <stdint.h>
#include "mainthread_linux.h"

// The native code reaches the Go code of this package only through these
// functions. Each one runs its Go handler with wailsRunOnWorker, so that a
// callback on the main thread runs its Go code on the worker while the main
// thread waits in C. The Go handlers have the name of their function with the
// prefix go.
extern void goWebviewMainThreadCallback(uintptr_t id);
extern void goWebviewRequestReleased(uintptr_t handle);

typedef struct {
	uintptr_t id;
} WebviewMainThreadCallbackCall;

static void webviewMainThreadCallbackTask(void *context) {
	WebviewMainThreadCallbackCall *call = context;
	goWebviewMainThreadCallback(call->id);
}

void webviewMainThreadCallback(uintptr_t id) {
	WebviewMainThreadCallbackCall call = { id };
	wailsRunOnWorker("webviewMainThreadCallback", webviewMainThreadCallbackTask, &call);
}

typedef struct {
	uintptr_t handle;
} WebviewRequestReleasedCall;

static void webviewRequestReleasedTask(void *context) {
	WebviewRequestReleasedCall *call = context;
	goWebviewRequestReleased(call->handle);
}

void webviewRequestReleased(uintptr_t handle) {
	WebviewRequestReleasedCall call = { handle };
	wailsRunOnWorker("webviewRequestReleased", webviewRequestReleasedTask, &call);
}
