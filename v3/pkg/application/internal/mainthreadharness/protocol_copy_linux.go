//go:build linux && cgo && gtk3 && !android && !server && !purego

package mainthreadharness

/*
#cgo linux pkg-config: glib-2.0
#cgo CFLAGS: -I${SRCDIR}/../../../../internal/mainthread

// A copy of the worker protocol under other names, so that a test can put a
// thread into a state that the protocol itself never enters: the worker
// running while the main thread does not wait for it.
#define wailsRunOnWorker wailsHarnessCopyRunOnWorker
#define wailsRunOnMain wailsHarnessCopyRunOnMain
#define wailsIsWorkerThread wailsHarnessCopyIsWorkerThread
#define wailsWorkerRun wailsHarnessCopyWorkerRun
#include "mainthread_linux.c"

static void wailsHarnessNothing(void *context) {
	(void)context;
}

static void *wailsHarnessForwardWithoutMain(void *unused) {
	(void)unused;
	wailsOnWorker = true;
	wailsHarnessCopyRunOnMain(wailsHarnessNothing, NULL);
	return NULL;
}

// wailsHarnessCopyForwardWithoutMain forwards a call from a thread that the
// copy of the protocol takes for its worker while no main thread waits for it.
static int wailsHarnessCopyForwardWithoutMain(void) {
	pthread_t thread;
	int failure = pthread_create(&thread, NULL, wailsHarnessForwardWithoutMain, NULL);
	if (failure != 0) {
		return failure;
	}
	return pthread_join(thread, NULL);
}
*/
import "C"

import "fmt"

// ForwardWithoutWaitingMain forwards a call with a copy of wailsRunOnMain from
// a thread that the copy takes for its worker while no main thread waits for
// the worker. The protocol ends the process there, so ForwardWithoutWaitingMain
// returns only when it could not start the thread.
func ForwardWithoutWaitingMain() error {
	if failure := C.wailsHarnessCopyForwardWithoutMain(); failure != 0 {
		return fmt.Errorf("the forwarding thread failed: error %d", int(failure))
	}
	return fmt.Errorf("the forward without a waiting main thread returned")
}
