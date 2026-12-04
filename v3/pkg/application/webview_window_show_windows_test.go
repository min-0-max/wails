//go:build windows && !server && !cef

package application

import (
	"testing"

	"github.com/wailsapp/wails/v3/pkg/w32"
)

// TestWindowsOptionsWindowShowShowsAWindow covers the show of a window with
// WindowsOptions.WindowShow. The window stays off the screen, because the
// option takes the place of the call that puts it there.
func TestWindowsOptionsWindowShowShowsAWindow(t *testing.T) {
	w := newTestMenuWindow(t)
	previous := globalApplication
	t.Cleanup(func() { globalApplication = previous })
	var shown []uintptr
	globalApplication = &App{options: Options{Windows: WindowsOptions{WindowShow: func(window uintptr) { shown = append(shown, window) }}}}
	w.show()
	if w.visibilityTimeout != nil {
		w.visibilityTimeout.Stop()
	}
	if len(shown) != 1 || shown[0] != w.hwnd {
		t.Fatalf("the window show received %v, want the window %#x once", shown, w.hwnd)
	}
	if w32.IsWindowVisible(w.hwnd) {
		t.Fatal("the window is on the screen, which the window show did not ask for")
	}
}

// TestWindowsShowWithoutWindowShowShowsTheWindow covers the show of a window
// without the option, which puts the window on the screen.
func TestWindowsShowWithoutWindowShowShowsTheWindow(t *testing.T) {
	w := newTestMenuWindow(t)
	previous := globalApplication
	t.Cleanup(func() { globalApplication = previous })
	globalApplication = &App{}
	w.show()
	if w.visibilityTimeout != nil {
		w.visibilityTimeout.Stop()
	}
	if !w32.IsWindowVisible(w.hwnd) {
		t.Fatal("the window is not on the screen after its show")
	}
}
