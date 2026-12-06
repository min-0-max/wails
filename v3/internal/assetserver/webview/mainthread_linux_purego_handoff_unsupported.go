//go:build linux && purego && !android && !amd64 && !arm64

package webview

import "github.com/ebitengine/purego"

// registerWebviewOnMainThread binds fptr to the C function cfn. The handoff
// of purego exists only on linux/amd64 and linux/arm64, so on this
// architecture every call runs on the calling thread.
func registerWebviewOnMainThread(fptr any, cfn uintptr) {
	purego.RegisterFunc(fptr, cfn)
}
