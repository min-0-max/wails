//go:build linux && cgo && gtk3 && !android && !server && !purego

package application

import (
	"os"
	"os/exec"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/mainthread"
	"github.com/wailsapp/wails/v3/pkg/application/internal/mainthreadharness"
)

// stepBudget is the time limit of one main-thread step of these tests, which
// takes well under a millisecond when the protocol works.
const stepBudget = 10 * time.Second

// TestMain runs the package's tests on their own goroutine while the main
// thread turns the default GLib main context, as g_application_run does. The
// main goroutine runs on the main thread, which init_desktop.go locks it to.
func TestMain(m *testing.M) {
	var code int
	done := make(chan struct{})
	go func() {
		defer close(done)
		code = m.Run()
		mainthreadharness.StopLoop()
	}()
	mainthreadharness.RunLoop()
	<-done
	os.Exit(code)
}

// scheduleOnMainForTest queues fn for the main thread exactly as
// App.dispatchOnMainThread does, without needing a running application.
func scheduleOnMainForTest(fn func()) {
	dispatchOnMainThread(storeMainThreadFunction(fn))
}

// storeMainThreadFunction puts fn into the main-thread function store and
// returns its identifier.
func storeMainThreadFunction(fn func()) uint {
	mainThreadFunctionStoreLock.Lock()
	defer mainThreadFunctionStoreLock.Unlock()
	id := generateFunctionStoreID()
	mainThreadFunctionStore[id] = fn
	return id
}

// runStep runs fn as a main-thread step and fails the test when the step does
// not end within stepBudget.
func runStep(t *testing.T, fn func()) {
	t.Helper()
	done := make(chan struct{})
	scheduleOnMainForTest(func() {
		defer close(done)
		fn()
	})
	select {
	case <-done:
	case <-time.After(stepBudget):
		t.Fatalf("the main-thread step did not end within %s", stepBudget)
	}
}

// TestMainThreadStepRunsOnWorker covers the dispatch of InvokeSync and
// InvokeAsync: the main thread runs the step's Go code on the worker, and the
// worker counts as the main thread for the dispatch, so work for the main
// thread that the step starts runs inline.
func TestMainThreadStepRunsOnWorker(t *testing.T) {
	var onWorker, mainThreadWork bool
	runStep(t, func() {
		onWorker = mainthread.IsWorker()
		mainThreadWork = isOnMainThread()
	})
	if !onWorker {
		t.Error("the main-thread step ran outside the worker")
	}
	if !mainThreadWork {
		t.Error("isOnMainThread reported false on the worker")
	}
}

// TestForwardedCallRunsOnMainThread covers a C call of a step: the worker
// forwards it to the main thread, which waits for the step.
func TestForwardedCallRunsOnMainThread(t *testing.T) {
	var onMain bool
	runStep(t, func() { onMain = mainthreadharness.ForwardedCallRunsOnMain() })
	if !onMain {
		t.Fatal("the forwarded call did not run on the main thread")
	}
}

// TestCallbackDuringForwardedCallRunsOnWorker covers a callback into Go that a
// forwarded call makes on the main thread, as a signal that a GTK call of a
// step emits, a modal dialog or a menu does, or a release that a native call
// starts: the main thread hands it to the worker, which waits for the forwarded
// call, and the callback ends before the forwarded call returns.
func TestCallbackDuringForwardedCallRunsOnWorker(t *testing.T) {
	var order []string
	var nestedOnWorker bool
	runStep(t, func() {
		nested := storeMainThreadFunction(func() {
			nestedOnWorker = mainthread.IsWorker()
			order = append(order, "callback")
		})
		order = append(order, "forward")
		mainthreadharness.DispatchFromForwardedCall(nested)
		order = append(order, "returned")
	})
	if got := strings.Join(order, ","); got != "forward,callback,returned" {
		t.Fatalf("order %s, expected forward,callback,returned", got)
	}
	if !nestedOnWorker {
		t.Fatal("the callback of the forwarded call ran outside the worker")
	}
}

// TestCallbackFromForeignThreadEndsProcess covers a callback into Go from a
// thread that is neither the main thread nor the worker: running it there
// would run Go code on a thread that GTK may hold, so the process ends with
// the name of the entry.
func TestCallbackFromForeignThreadEndsProcess(t *testing.T) {
	if os.Getenv("WAILS_TEST_FOREIGN_CALLBACK") == "1" {
		mainthreadharness.DispatchFromThisThread(storeMainThreadFunction(func() {}))
		t.Fatal("the callback from a foreign thread returned")
	}
	expectAbort(t, "TestCallbackFromForeignThreadEndsProcess", "WAILS_TEST_FOREIGN_CALLBACK",
		"wails: dispatchOnMainThreadCallback was called on a thread that is neither the main thread nor the main-thread worker")
}

// TestForwardWithoutWaitingMainEndsProcess covers a forward from the worker
// while the main thread does not wait for it: no thread would run the call, so
// the process ends.
func TestForwardWithoutWaitingMainEndsProcess(t *testing.T) {
	if os.Getenv("WAILS_TEST_FORWARD_WITHOUT_MAIN") == "1" {
		t.Fatal(mainthreadharness.ForwardWithoutWaitingMain())
	}
	expectAbort(t, "TestForwardWithoutWaitingMainEndsProcess", "WAILS_TEST_FORWARD_WITHOUT_MAIN",
		"wails: the worker forwarded a call to the main thread while the main thread does not wait for the worker")
}

// expectAbort runs test in a child process with variable set and requires that
// the child wrote message and then ended by abort(3): on a thread of the Go
// runtime, the runtime receives the SIGABRT, reports "SIGABRT: abort" and exits
// with status 2; on a thread that C created, the signal ends the process.
func expectAbort(t *testing.T, test, variable, message string) {
	t.Helper()
	cmd := exec.Command(os.Args[0], "-test.run=^"+test+"$")
	cmd.Env = append(os.Environ(), variable+"=1")
	output, err := cmd.CombinedOutput()
	exit, ok := err.(*exec.ExitError)
	if !ok {
		t.Fatalf("the child process did not fail: %v\n%s", err, output)
	}
	status, ok := exit.Sys().(syscall.WaitStatus)
	reported := status.Exited() && status.ExitStatus() == 2 && strings.Contains(string(output), "SIGABRT: abort")
	signaled := status.Signaled() && status.Signal() == syscall.SIGABRT
	if !ok || !(reported || signaled) {
		t.Fatalf("the child process ended with %v, expected the abort report of the Go runtime\n%s", exit, output)
	}
	if !strings.Contains(string(output), message) {
		t.Fatalf("the child process did not write %q\n%s", message, output)
	}
}
