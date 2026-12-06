//go:build linux && purego && gtk3 && !android && !server && !amd64 && !arm64

package application

import (
	"errors"

	"github.com/ebitengine/purego"
)

// registerGTK3OnMainThread binds fptr to the C function cfn. The handoff of
// purego exists only on linux/amd64 and linux/arm64, so on this architecture
// every call runs on the calling thread.
func registerGTK3OnMainThread(fptr any, cfn uintptr) {
	purego.RegisterFunc(fptr, cfn)
}

// installLinuxMainThread refuses a run loop and a worker query, because the
// handoff of purego exists only on linux/amd64 and linux/arm64.
func installLinuxMainThread(options LinuxOptions) error {
	if options.RunLoop != 0 || options.WorkerQuery != 0 {
		return errors.New("Linux.RunLoop and Linux.WorkerQuery need the purego GTK3 build on linux/amd64 or linux/arm64")
	}
	return nil
}
