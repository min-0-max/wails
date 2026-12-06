//go:build linux && !android && !server && !(purego && gtk3)

package application

import "errors"

// installLinuxMainThread refuses a run loop and a worker query, because only
// the purego GTK3 build hands its toolkit calls and callbacks to them.
func installLinuxMainThread(options LinuxOptions) error {
	if options.RunLoop != 0 || options.WorkerQuery != 0 {
		return errors.New("Linux.RunLoop and Linux.WorkerQuery need the purego GTK3 build on linux/amd64 or linux/arm64")
	}
	return nil
}
