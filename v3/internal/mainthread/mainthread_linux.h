//go:build linux && cgo && gtk3 && !android && !server && !purego

#ifndef mainthread_linux_h
#define mainthread_linux_h

#include <stdbool.h>

// Go code never runs on the main thread of the GTK 3 backend. WebKitGTK
// creates a JavaScriptCore VM in the application process, and the collector of
// that VM suspends the main thread with a signal whose handler JavaScriptCore
// installs without SA_ONSTACK. While the main thread runs Go code, its stack
// pointer lies on a goroutine stack in the Go heap, so the kernel writes the
// signal frame and the handler writes its frames below the stack pointer of
// that goroutine, which keeps only a small guard area there.
//
// The work that runs on the main thread in Go runs instead on one worker
// thread, which a goroutine locked to it serves. A callback that needs Go code
// hands it to the worker and the main thread waits in C. While it waits, the
// main thread runs only the calls that the worker forwards to it for that
// step, so the step stays one main-thread step and an answer that GTK or
// WebKit expects from a callback stays synchronous. While the worker waits for
// a forwarded call, it runs the Go work that the main thread hands it, which is
// how a callback reaches Go from a nested main loop of a modal dialog, a menu
// or a drag.
//
// The main thread is the thread whose thread identifier is the process
// identifier. Linux has no blocks, so a task is a C function with a context
// pointer, and a task runs before the call that runs it returns.

// wailsTask is a unit of work: a C function and the context it receives.
typedef void (*wailsTask)(void *context);

// wailsRunOnWorker runs task where Go code runs. On the main thread it hands
// the task to the worker and returns when the task has returned, running the
// calls that the worker forwards meanwhile. On the worker it runs the task
// directly. On any other thread it ends the process with a message that names
// entry, because the task would run Go code on a thread that GTK may hold.
void wailsRunOnWorker(const char *entry, wailsTask task, void *context);

// wailsRunOnMain runs call on the main thread. On the main thread it runs the
// call directly. On the worker it forwards the call to the main thread, which
// waits for the worker, and returns when the call has returned, running the Go
// work that the main thread hands over meanwhile; it ends the process when the
// main thread does not wait for the worker. On any other thread it invokes the
// call on the default main context with g_main_context_invoke and waits until
// the call has returned. When no thread runs that context, GLib runs the call
// on the calling thread.
void wailsRunOnMain(wailsTask call, void *context);

// wailsIsWorkerThread reports whether the calling thread is the worker.
bool wailsIsWorkerThread(void);

// wailsWorkerRun makes the calling thread the worker and serves Go work on it.
// It does not return. The goroutine that calls it must be locked to its
// thread, and a process has one worker.
void wailsWorkerRun(void);

#endif
