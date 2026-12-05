//go:build linux && !android && purego && gtk3 && !server

package buildguard

// The GTK 3 backend runs no Go code on the main thread: a worker thread runs
// the Go code of each main-thread step while the main thread waits in C
// (internal/mainthread). The CGO-free backend calls Go from GTK signals and
// GLib sources through purego callbacks, which run Go code on the main thread,
// where the JavaScriptCore suspend signal writes its frames on the goroutine
// stack. Build the GTK 3 backend with CGO_ENABLED=1 and -tags gtk3, without
// purego.
var _ = the_GTK3_backend_needs_cgo_because_purego_callbacks_run_Go_code_on_the_main_thread
