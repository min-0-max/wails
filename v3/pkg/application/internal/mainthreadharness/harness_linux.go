//go:build linux && cgo && gtk3 && !android && !server && !purego

package mainthreadharness

/*
#cgo linux pkg-config: glib-2.0
#cgo CFLAGS: -I${SRCDIR}/../../../../internal/mainthread

#ifndef _GNU_SOURCE
#define _GNU_SOURCE
#endif
#include <glib.h>
#include <stdbool.h>
#include <stdint.h>
#include <sys/types.h>
#include <unistd.h>
#include "mainthread_linux.h"

// Defined in package application: the C function that runs a function of the
// main-thread function store on the worker.
extern void dispatchOnMainThreadCallback(unsigned int id);

static GMainLoop *wailsHarnessLoop;
static GMutex wailsHarnessLoopLock;

// wailsHarnessLoopRun turns the default main context on the calling thread
// until wailsHarnessLoopStop is called. A stop before the run is kept.
static void wailsHarnessLoopRun(void) {
	g_mutex_lock(&wailsHarnessLoopLock);
	if (wailsHarnessLoop == NULL) {
		wailsHarnessLoop = g_main_loop_new(NULL, TRUE);
	}
	GMainLoop *loop = g_main_loop_ref(wailsHarnessLoop);
	g_mutex_unlock(&wailsHarnessLoopLock);
	if (g_main_loop_is_running(loop)) {
		g_main_loop_run(loop);
	}
	g_main_loop_unref(loop);
}

static void wailsHarnessLoopStop(void) {
	g_mutex_lock(&wailsHarnessLoopLock);
	if (wailsHarnessLoop == NULL) {
		wailsHarnessLoop = g_main_loop_new(NULL, TRUE);
	}
	g_main_loop_quit(wailsHarnessLoop);
	g_mutex_unlock(&wailsHarnessLoopLock);
}

static bool wailsHarnessOnMainThread(void) {
	return gettid() == getpid();
}

static void wailsHarnessRecordThread(void *context) {
	*(bool *)context = wailsHarnessOnMainThread();
}

// wailsHarnessForwardedCallRunsOnMain forwards a call with wailsRunOnMain and
// reports whether it ran on the main thread.
static bool wailsHarnessForwardedCallRunsOnMain(void) {
	bool onMain = false;
	wailsRunOnMain(wailsHarnessRecordThread, &onMain);
	return onMain;
}

static void wailsHarnessDispatch(void *context) {
	dispatchOnMainThreadCallback((unsigned int)(uintptr_t)context);
}

// wailsHarnessDispatchFromForwardedCall forwards a call with wailsRunOnMain
// that, on the main thread, runs the function id of the main-thread function
// store through dispatchOnMainThreadCallback, which hands it to the worker while
// the worker waits for the forwarded call. A signal that a forwarded GTK call
// emits reaches Go in the same way.
static void wailsHarnessDispatchFromForwardedCall(unsigned int id) {
	wailsRunOnMain(wailsHarnessDispatch, (void *)(uintptr_t)id);
}

// wailsHarnessDispatchFromThisThread runs the function id of the main-thread
// function store through dispatchOnMainThreadCallback on the calling thread.
static void wailsHarnessDispatchFromThisThread(unsigned int id) {
	dispatchOnMainThreadCallback(id);
}
*/
import "C"

// RunLoop turns the default GLib main context on the calling thread until
// StopLoop is called. It returns at once when StopLoop was called first.
func RunLoop() { C.wailsHarnessLoopRun() }

// StopLoop stops RunLoop. It is safe to call from any thread, and before
// RunLoop.
func StopLoop() { C.wailsHarnessLoopStop() }

// ForwardedCallRunsOnMain forwards a call to the main thread with
// wailsRunOnMain and reports whether the call ran on the main thread.
func ForwardedCallRunsOnMain() bool { return bool(C.wailsHarnessForwardedCallRunsOnMain()) }

// DispatchFromForwardedCall forwards a call to the main thread that runs the
// function id of the main-thread function store through the C function
// dispatchOnMainThreadCallback, as a signal that a forwarded GTK call emits
// runs its Go handler. It returns when the forwarded call has returned.
func DispatchFromForwardedCall(id uint) { C.wailsHarnessDispatchFromForwardedCall(C.uint(id)) }

// DispatchFromThisThread runs the function id of the main-thread function store
// through the C function dispatchOnMainThreadCallback on the calling thread.
func DispatchFromThisThread(id uint) { C.wailsHarnessDispatchFromThisThread(C.uint(id)) }
