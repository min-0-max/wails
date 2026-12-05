// Package mainthread runs the Go code of the main-thread steps of the GTK 3
// backend on a worker thread, so that no Go code runs on the main thread of
// the process (mainthread_linux.h). The application package and the asset
// server's web view package both reach it, so it is a package of its own: each
// links the one worker of the process through it.
//
// It is built only for the cgo GTK 3 backend on Linux; on other platforms the
// package is empty.
package mainthread
