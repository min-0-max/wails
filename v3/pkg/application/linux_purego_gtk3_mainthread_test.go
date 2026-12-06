//go:build linux && purego && gtk3 && !android && !server && (amd64 || arm64)

package application

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/ebitengine/purego"
)

// gtk3TestRunLoopShutdown records the shutdown of the services of the run
// loop test process on its standard output.
type gtk3TestRunLoopShutdown struct{}

func (*gtk3TestRunLoopShutdown) ServiceShutdown() error {
	fmt.Println("service shutdown")
	return nil
}

// TestGTK3RunLoopRunsTheLoop starts an application with a run loop and a
// worker query of the test in a process of its own. The run loop of the test
// reports its arguments, calls ended with the status 7 and then waits, as a
// run loop that does not return. The process must end with the status 7 after
// the services shut down, and Run must not return.
func TestGTK3RunLoopRunsTheLoop(t *testing.T) {
	if os.Getenv("DISPLAY") == "" && os.Getenv("WAYLAND_DISPLAY") == "" {
		t.Skip("GTK display unavailable")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, os.Args[0], "-test.run=^TestGTK3RunLoopRunsTheLoopProcess$", "-test.v")
	cmd.Env = append(os.Environ(), "WAILS_TEST_PUREGO_GTK3_RUN_LOOP=1")
	output, err := cmd.CombinedOutput()
	var exit *exec.ExitError
	if !errors.As(err, &exit) || exit.ExitCode() != 7 {
		t.Fatalf("run loop process ended with %v, want the exit status 7\n%s", err, output)
	}
	for _, want := range []string{
		"run loop: loop is g_application_run, application is set, argc 0, argv 0, ended is set",
		"service shutdown",
	} {
		if !strings.Contains(string(output), want) {
			t.Errorf("run loop process output lacks %q\n%s", want, output)
		}
	}
	if strings.Contains(string(output), "Run returned") {
		t.Errorf("Run returned in the run loop process\n%s", output)
	}
}

func TestGTK3RunLoopRunsTheLoopProcess(t *testing.T) {
	if os.Getenv("WAILS_TEST_PUREGO_GTK3_RUN_LOOP") != "1" {
		t.Skip("run by TestGTK3RunLoopRunsTheLoop")
	}
	ensureGTK3Libraries()
	if gtk3LibsErr != nil {
		t.Fatal(gtk3LibsErr)
	}
	applicationRun, err := purego.Dlsym(gtk3Library, "g_application_run")
	if err != nil {
		t.Fatal(err)
	}
	runLoop := purego.NewCallback(func(loop, application uintptr, argc int32, argv, ended uintptr) int32 {
		state := func(holds bool, text string) string {
			if holds {
				return text
			}
			return "not " + text
		}
		fmt.Printf("run loop: %s, %s, argc %d, argv %d, %s\n",
			state(loop == applicationRun, "loop is g_application_run"), state(application != 0, "application is set"),
			argc, argv, state(ended != 0, "ended is set"))
		purego.SyscallN(ended, 7)
		select {}
	})
	workerQuery := purego.NewCallback(func() bool { return false })
	app := New(Options{
		Name:     "run loop test",
		Services: []Service{NewService(&gtk3TestRunLoopShutdown{})},
		Linux:    LinuxOptions{RunLoop: runLoop, WorkerQuery: workerQuery},
	})
	err = app.Run()
	fmt.Printf("Run returned: %v\n", err)
}

// TestGTK3WorkerQueryCountsAsMainThread installs a worker query of the test
// and checks that isOnMainThread answers with it on a thread that is not the
// main thread.
func TestGTK3WorkerQueryCountsAsMainThread(t *testing.T) {
	ensureGTK3Libraries()
	if gtk3LibsErr != nil {
		t.Skip(gtk3LibsErr)
	}
	var worker atomic.Bool
	query := purego.NewCallback(func() bool { return worker.Load() })
	runLoop := purego.NewCallback(func(loop, application uintptr, argc int32, argv, ended uintptr) int32 { return 0 })
	t.Cleanup(func() { gtk3RunLoop, gtk3WorkerQuery = nil, nil })
	if err := installLinuxMainThread(LinuxOptions{RunLoop: runLoop, WorkerQuery: query}); err != nil {
		t.Fatal(err)
	}
	answers := make(chan [2]bool)
	go func() {
		runtime.LockOSThread()
		defer runtime.UnlockOSThread()
		var answer [2]bool
		worker.Store(true)
		answer[0] = isOnMainThread()
		worker.Store(false)
		answer[1] = isOnMainThread()
		answers <- answer
	}()
	answer := <-answers
	if !answer[0] {
		t.Error("isOnMainThread is false on a thread that the worker query names")
	}
	if answer[1] {
		t.Error("isOnMainThread is true on a thread that is neither the main thread nor the worker")
	}
}

// TestGTK3MainThreadOptionsNeedEachOther checks that a run loop without a
// worker query and a worker query without a run loop are refused.
func TestGTK3MainThreadOptionsNeedEachOther(t *testing.T) {
	t.Cleanup(func() { gtk3RunLoop, gtk3WorkerQuery = nil, nil })
	for _, options := range []LinuxOptions{{RunLoop: 1}, {WorkerQuery: 1}} {
		if err := installLinuxMainThread(options); err == nil {
			t.Errorf("installLinuxMainThread(%+v) accepted one of the two options", options)
		}
	}
	if err := installLinuxMainThread(LinuxOptions{}); err != nil {
		t.Errorf("installLinuxMainThread without options: %v", err)
	}
	if gtk3RunLoop != nil || gtk3WorkerQuery != nil {
		t.Error("installLinuxMainThread without options installed a run loop or a worker query")
	}
}
