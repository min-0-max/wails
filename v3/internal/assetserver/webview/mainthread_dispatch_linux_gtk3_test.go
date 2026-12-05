//go:build linux && cgo && gtk3 && !android && !purego

package webview

import (
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/wailsapp/wails/v3/internal/mainthread"
)

// The main goroutine stays on the main thread, which turns the main loop of the
// tests, as the application package locks it there in its init.
func init() {
	runtime.LockOSThread()
}

// TestMain runs the tests on their own goroutine while the main thread turns
// the default GLib main context, as g_application_run does.
func TestMain(m *testing.M) {
	var code int
	done := make(chan struct{})
	go func() {
		defer close(done)
		testWaitLoopRunning()
		code = m.Run()
		testQuitMainLoop()
	}()
	testRunMainLoop()
	<-done
	os.Exit(code)
}

// withWatchdog runs body and fails the test if it does not finish within d. A
// deadlock in the dispatch path would otherwise hang the whole test binary; this
// turns it into a clear failure instead.
func withWatchdog(t *testing.T, d time.Duration, name string, body func()) {
	t.Helper()
	done := make(chan struct{})
	go func() {
		body()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(d):
		t.Fatalf("%s did not complete within %s (deadlock?)", name, d)
	}
}

// TestMainThreadDispatch exercises invokeOnMainSync and DisableMainThreadDispatch
// of the GTK 3 backend, whose main thread runs no Go code: the main thread
// hands each callback to the main-thread worker. The subtests run in order and
// share the process-global dispatch-enabled flag: DisableRaceDoesNotDeadlock
// flips it off permanently, and InlineAfterDisable depends on that.
func TestMainThreadDispatch(t *testing.T) {
	t.Run("ConcurrentDispatchOnWorker", func(t *testing.T) {
		const workers, perWorker = 64, 50
		var ran, offWorker int64

		withWatchdog(t, 30*time.Second, "concurrent dispatch", func() {
			var wg sync.WaitGroup
			wg.Add(workers)
			for w := 0; w < workers; w++ {
				go func() {
					defer wg.Done()
					for i := 0; i < perWorker; i++ {
						invokeOnMainSync(func() {
							if !mainthread.IsWorker() {
								atomic.AddInt64(&offWorker, 1)
							}
							atomic.AddInt64(&ran, 1)
						})
					}
				}()
			}
			wg.Wait()
		})

		if got, want := atomic.LoadInt64(&ran), int64(workers*perWorker); got != want {
			t.Fatalf("callbacks run = %d, want %d", got, want)
		}
		if n := atomic.LoadInt64(&offWorker); n != 0 {
			t.Fatalf("%d callbacks ran off the worker while dispatch enabled", n)
		}
	})

	// A callback that runs on the worker calls invokeOnMainSync for its own
	// WebKit calls: the main thread waits for the worker, so the inner call
	// runs at once instead of waiting for a later turn of the main loop.
	t.Run("NestedDispatchRunsInline", func(t *testing.T) {
		var nested bool
		withWatchdog(t, 10*time.Second, "nested dispatch", func() {
			invokeOnMainSync(func() {
				invokeOnMainSync(func() { nested = mainthread.IsWorker() })
			})
		})
		if !nested {
			t.Fatal("the nested callback did not run on the worker")
		}
	})

	t.Run("DisableRaceDoesNotDeadlock", func(t *testing.T) {
		const workers = 64
		withWatchdog(t, 30*time.Second, "disable race", func() {
			var wg sync.WaitGroup
			wg.Add(workers + 1)
			for w := 0; w < workers; w++ {
				go func() {
					defer wg.Done()
					for i := 0; i < 100; i++ {
						invokeOnMainSync(func() {})
					}
				}()
			}
			go func() {
				defer wg.Done()
				// Flip the flag partway through the burst.
				time.Sleep(2 * time.Millisecond)
				DisableMainThreadDispatch()
			}()
			wg.Wait()
		})
	})

	// After disable, invokeOnMainSync runs the callback inline on the calling
	// goroutine, and invokeOnMainSyncIfEnabled leaves it uncalled.
	t.Run("InlineAfterDisable", func(t *testing.T) {
		var ranInline, ranIfEnabled bool
		var enabled bool
		withWatchdog(t, 10*time.Second, "inline after disable", func() {
			invokeOnMainSync(func() { ranInline = !mainthread.IsWorker() })
			enabled = invokeOnMainSyncIfEnabled(func() { ranIfEnabled = true })
		})
		if !ranInline {
			t.Fatal("callback did not run inline on the calling goroutine after disable")
		}
		if enabled || ranIfEnabled {
			t.Fatal("invokeOnMainSyncIfEnabled ran its callback after disable")
		}
	})
}
