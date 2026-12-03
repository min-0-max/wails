//go:build darwin && purego && !ios && !server

package application

import "testing"

// The webview answers acceptsFirstMouse: with the preference set on it, and refuses the first mouse when the
// preference is unset, as WKWebView does.
func TestWebViewAcceptsFirstMouse(t *testing.T) {
	cls := registerWebViewClass()
	runOnMain(func() {
		config := class("WKWebViewConfiguration").send("new")
		defer config.send("release")
		for _, accept := range []bool{false, true} {
			webView := cls.send("alloc").send("initWithFrame:configuration:", rect(0, 0, 10, 10), config)
			webView.send("setAcceptsFirstMouseClick:", accept)
			if got := get[bool](webView, "acceptsFirstMouse:", id(0)); got != accept {
				t.Errorf("acceptsFirstMouse: = %v with the preference %v", got, accept)
			}
			webView.send("release")
		}
	})
}
