//go:build windows && !server && webview2_handoff_test

package application

import (
	"log/slog"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Run with go test -tags webview2_handoff_test -run TestLiveWebviewReadyGivesTheController
// on a Windows desktop with the WebView2 runtime.
//
// TestLiveWebviewReadyGivesTheController sets up the WebView2 of a window
// and checks that WindowsOptions.WebviewReady received the window, its
// ICoreWebView2 and its controller once, and that a rebuild of the
// controller tells WebviewClosed before it gives the new controller.
func TestLiveWebviewReadyGivesTheController(t *testing.T) {
	w := newTestMenuWindow(t)
	if err := windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED); err != nil {
		t.Fatal(err)
	}
	defer windows.CoUninitialize()
	previous := globalApplication
	t.Cleanup(func() { globalApplication = previous })
	type given struct {
		window              uintptr
		webview, controller unsafe.Pointer
	}
	var ready []given
	var closed []uintptr
	globalApplication = &App{Logger: slog.New(slog.NewTextHandler(os.Stderr, nil)), options: Options{Windows: WindowsOptions{
		WebviewUserDataPath: filepath.Join(t.TempDir(), "webview"),
		WebviewReady: func(window uintptr, webview, controller unsafe.Pointer) {
			ready = append(ready, given{window, webview, controller})
		},
		WebviewClosed: func(window uintptr) { closed = append(closed, window) },
	}}}
	w.parent.options.HTML = "<p>handoff</p>"
	w.chromium = w.newChromium()
	if !w.setupChromium(true) {
		t.Fatal("the WebView2 of the window was not set up")
	}
	if len(ready) != 1 {
		t.Fatalf("WebviewReady was called %d times, want once", len(ready))
	}
	first := ready[0]
	if first.window != w.hwnd || first.webview != unsafe.Pointer(w.chromium.GetWebView()) ||
		first.controller != unsafe.Pointer(w.chromium.GetController()) || first.webview == nil || first.controller == nil {
		t.Fatalf("WebviewReady received %+v, want the window %#x with its web view and controller", first, w.hwnd)
	}
	w.rebuildWebView()
	if len(closed) != 1 || closed[0] != w.hwnd {
		t.Fatalf("WebviewClosed received %v before the rebuild, want the window %#x once", closed, w.hwnd)
	}
	if len(ready) != 2 || ready[1].controller == first.controller {
		t.Fatalf("the rebuild gave %d controllers, want a second, new one", len(ready))
	}
	w.closeGivenWebview()
	w.chromium.Close()
}
