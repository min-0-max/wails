// Package mainthreadharness drives the main loop of the main thread so the
// main thread dispatch tests can schedule work at it: an AppKit run loop on
// macOS, in which a test also nests a loop inside a dispatched callback, as a
// modal dialog or an open menu does, and the default GLib main context for the
// GTK 3 backend on Linux, with C entries that forward calls and run Go
// callbacks the way GTK signals do.
//
// It is a package of its own, rather than a file in package application,
// because the go tool does not allow cgo in _test.go files and these helpers
// must not be linked into the shipped package. Only the tests import it.
//
// The package holds code for macOS and for the cgo GTK 3 backend on Linux; on
// other platforms it is empty.
package mainthreadharness
