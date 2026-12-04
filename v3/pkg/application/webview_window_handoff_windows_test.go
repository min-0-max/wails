//go:build windows && !server && !cef

package application

import "testing"

// TestWindowsWebviewClosedHearsOfAGivenControllerOnce covers
// WindowsOptions.WebviewClosed: a window whose controller WebviewReady gave
// tells it once, with its HWND, before the controller closes, and a window
// that gave none tells nothing.
func TestWindowsWebviewClosedHearsOfAGivenControllerOnce(t *testing.T) {
	w := newTestMenuWindow(t)
	previous := globalApplication
	t.Cleanup(func() { globalApplication = previous })
	var closed []uintptr
	globalApplication = &App{options: Options{Windows: WindowsOptions{WebviewClosed: func(window uintptr) { closed = append(closed, window) }}}}
	w.closeGivenWebview()
	if len(closed) != 0 {
		t.Fatalf("a window that gave no controller told %v", closed)
	}
	w.webviewGiven = true
	w.closeGivenWebview()
	w.closeGivenWebview()
	if len(closed) != 1 || closed[0] != w.hwnd {
		t.Fatalf("WebviewClosed received %v, want the window %#x once", closed, w.hwnd)
	}
}
