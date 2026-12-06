//go:build linux && purego && !android && (amd64 || arm64)

package webview

import "github.com/ebitengine/purego"

// registerWebviewOnMainThread binds fptr to the C function cfn with
// RegisterFuncHandoff, so that each call runs on the main thread once the
// application installs the call handoff with purego.SetHandoff. Without the
// handoff the call runs on the calling thread, as RegisterFunc does.
func registerWebviewOnMainThread(fptr any, cfn uintptr) {
	purego.RegisterFuncHandoff(fptr, cfn)
}
