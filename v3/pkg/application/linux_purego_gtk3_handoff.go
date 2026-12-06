//go:build linux && purego && gtk3 && !android && !server && (amd64 || arm64)

package application

import (
	"errors"

	"github.com/ebitengine/purego"
)

// registerGTK3OnMainThread binds fptr to the C function cfn with
// RegisterFuncHandoff, so that each call runs on the main thread once the
// application installs the call handoff with purego.SetHandoff. Without the
// handoff the call runs on the calling thread, as RegisterFunc does.
func registerGTK3OnMainThread(fptr any, cfn uintptr) {
	purego.RegisterFuncHandoff(fptr, cfn)
}

// installLinuxMainThread binds the run loop and the worker query of options,
// which are set together or not at all. appRun calls the run loop on the main
// thread, and the worker query reads the calling thread, so both run on the
// calling thread.
func installLinuxMainThread(options LinuxOptions) error {
	if (options.RunLoop == 0) != (options.WorkerQuery == 0) {
		return errors.New("Linux.RunLoop and Linux.WorkerQuery are set together or not at all")
	}
	if options.RunLoop == 0 {
		return nil
	}
	var runLoop func(loop, application uintptr, argc int32, argv, ended uintptr) int32
	var workerQuery func() bool
	purego.RegisterFunc(&runLoop, options.RunLoop)
	purego.RegisterFunc(&workerQuery, options.WorkerQuery)
	gtk3RunLoop, gtk3WorkerQuery = runLoop, workerQuery
	return nil
}
