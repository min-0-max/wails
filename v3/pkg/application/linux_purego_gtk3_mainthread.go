//go:build linux && purego && gtk3 && !android && !server

package application

import (
	"fmt"
	"os"
	"sync"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/wailsapp/wails/v3/internal/assetserver/webview"
)

// The purego GTK3 build holds appRun and isOnMainThread itself, in place of
// their port from linux_cgo_gtk3.go (see "replaced" in
// internal/puregogen/gtk3.json), because they use the run loop and the worker
// query of LinuxOptions, which only this build takes.

var (
	// gtk3RunLoop and gtk3WorkerQuery are LinuxOptions.RunLoop and
	// LinuxOptions.WorkerQuery, bound by installLinuxMainThread, or nil when
	// the application installs neither.
	gtk3RunLoop     func(loop, application uintptr, argc int32, argv, ended uintptr) int32
	gtk3WorkerQuery func() bool

	// gtk3RunningApplication is the GApplication that the run loop runs, which
	// gtk3LoopEnded releases.
	gtk3RunningApplication *_Ctype_GApplication

	// gtk3LoopEnded is the ended function of the run loop. It is made once,
	// because purego callbacks are never freed.
	gtk3LoopEnded     uintptr
	gtk3LoopEndedOnce sync.Once
)

// gtk3EndApplication runs the work of Run that follows the main loop and ends
// the process with the exit status of the loop: it releases the application,
// reports a status other than 0, cancels the application context, shuts the
// services down and calls os.Exit. The run loop calls gtk3LoopEnded on the
// main thread, which the callback handoff runs on the worker, and the worker
// starts this function on a goroutine and returns at once, so the main thread
// keeps iterating the default main context while the toolkit calls of this
// function run there.
func gtk3EndApplication(status int32) {
	_Cfunc_g_application_release(gtk3RunningApplication)
	_Cfunc_g_object_unref(_Ctype_gpointer(unsafe.Pointer(gtk3RunningApplication)))
	if status != 0 {
		globalApplication.error("exit code: %d", int(status))
	}
	globalApplication.cancel()
	globalApplication.shutdownServices()
	os.Exit(int(status))
}

func appRun(app pointer) error {
	application := (*_Ctype_GApplication)(app)
	_Cfunc_g_application_hold(application)

	signal := _Cfunc_CString("activate")
	defer _Cfunc_free(unsafe.Pointer(signal))
	_Cfunc_signal_connect(unsafe.Pointer(application), signal, _Cfpvar_fp_activateLinux, 0)

	if gtk3RunLoop != nil {
		loop, err := purego.Dlsym(gtk3Library, "g_application_run")
		if err != nil {
			return fmt.Errorf("resolve g_application_run for Linux.RunLoop: %w", err)
		}
		gtk3LoopEndedOnce.Do(func() {
			gtk3LoopEnded = purego.NewCallback(func(status int32) {
				go gtk3EndApplication(status)
			})
		})
		gtk3RunningApplication = application
		status := gtk3RunLoop(loop, uintptr(app), 0, 0, gtk3LoopEnded)
		return fmt.Errorf("Linux.RunLoop returned with the status %d; it must not return", status)
	}

	status := _Cfunc_g_application_run(application, 0, nil)

	webview.DisableMainThreadDispatch()
	_Cfunc_g_application_release(application)
	_Cfunc_g_object_unref(_Ctype_gpointer(app))

	var err error
	if status != 0 {
		err = fmt.Errorf("exit code: %d", status)
	}
	return err
}

// isOnMainThread reports whether the calling thread runs the main-thread work
// of Wails: the main thread, or the worker that LinuxOptions.WorkerQuery
// names.
func isOnMainThread() bool {
	if gtk3WorkerQuery != nil && gtk3WorkerQuery() {
		return true
	}
	threadId := _Cfunc_g_thread_self()
	return threadId == mainThreadId
}
