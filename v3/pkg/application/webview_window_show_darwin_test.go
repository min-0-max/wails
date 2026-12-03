//go:build darwin && !ios && !server

package application

import (
	"testing"
	"time"
	"unsafe"
)

// TestMacOptionsWindowShowShowsAStandardWindow covers the show of a standard window
// with MacOptions.WindowShow. The window stays off the screen, because the option
// takes the place of the call that puts it there.
func TestMacOptionsWindowShowShowsAStandardWindow(t *testing.T) {
	if !appKitReady {
		t.Fatal("AppKit is not available")
	}
	var shown []unsafe.Pointer
	app := NewTestApp(t, Options{Mac: MacOptions{WindowShow: func(window unsafe.Pointer) { shown = append(shown, window) }}})
	app.impl = newPlatformApp(app)
	go func() {
		for range windowEvents {
		}
	}()
	window := NewWindow(WebviewWindowOptions{Width: 400, Height: 300, Hidden: true, HTML: "<html></html>"})
	window.Run()
	var native unsafe.Pointer
	for deadline := time.Now().Add(10 * time.Second); native == nil && time.Now().Before(deadline); time.Sleep(10 * time.Millisecond) {
		InvokeSync(func() { native = window.impl.(*macosWebviewWindow).nsWindow })
	}
	if native == nil {
		t.Fatal("the window has no native window")
	}
	window.Show()
	if len(shown) != 1 || shown[0] != native {
		t.Fatalf("the window show received %v, want the window %v once", shown, native)
	}
	var visible bool
	InvokeSync(func() { visible = window.impl.isVisible() })
	if visible {
		t.Fatal("the window is on the screen, so Show ordered it itself")
	}
}
