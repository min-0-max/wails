//go:build linux && !android && !server && !(purego && gtk3 && (amd64 || arm64))

package application

import "testing"

// TestLinuxMainThreadOptionsRefused checks that a build other than the purego
// GTK3 build on linux/amd64 and linux/arm64 refuses a run loop and a worker
// query, because only that build hands its calls and callbacks to them.
func TestLinuxMainThreadOptionsRefused(t *testing.T) {
	for _, options := range []LinuxOptions{{RunLoop: 1}, {WorkerQuery: 1}, {RunLoop: 1, WorkerQuery: 1}} {
		if err := installLinuxMainThread(options); err == nil {
			t.Errorf("installLinuxMainThread(%+v) accepted the options", options)
		}
	}
	if err := installLinuxMainThread(LinuxOptions{}); err != nil {
		t.Errorf("installLinuxMainThread without options: %v", err)
	}
}
