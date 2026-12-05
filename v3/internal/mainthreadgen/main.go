// Command mainthreadgen generates the forwards through which the Go code of
// the GTK 3 backend calls C on the main thread.
//
// No Go code runs on the main thread of the GTK 3 backend
// (internal/mainthread/mainthread_linux.h): the Go code of a main-thread step
// runs on the worker, and each C function that it calls runs on the main
// thread through wailsRunOnMain. Go code calls such a function C.f through its
// forward C.wailsMain_f, which takes the arguments and the result of f. For
// each source file the command writes the forwards of the functions that the
// file calls through wailsMain_ to <file>_forward.h, which the file includes at
// the end of its preamble, so a forward also covers a static function of the
// preamble.
//
// cmd/cgo extracts the C types: the command runs it on a copy of each file in
// which every C.wailsMain_f is C.f, and reads the record of arguments that
// cgo writes for f. The C types of that record are those of the declaration of
// f, except a function pointer, which the record holds as void*.
//
// Usage, from the v3 directory:
//
//	go run ./internal/mainthreadgen           write the forward headers
//	go run ./internal/mainthreadgen -check    fail if a forward header differs
//	go run ./internal/mainthreadgen -rewrite  call each C function of the sources
//	                                          that mainThreadFree does not list
//	                                          through its forward, then write
//	                                          the forward headers
package main

import (
	"flag"
	"fmt"
	"os"
)

func main() {
	check := flag.Bool("check", false, "fail if a forward header differs from the generated one")
	rewrite := flag.Bool("rewrite", false, "call each C function that needs the main thread through its forward")
	flag.Parse()
	if err := run(".", *check, *rewrite); err != nil {
		fmt.Fprintln(os.Stderr, "mainthreadgen:", err)
		os.Exit(1)
	}
}

func run(root string, check, rewrite bool) error {
	if check && rewrite {
		return fmt.Errorf("-check and -rewrite exclude each other")
	}
	var stale []string
	for _, source := range sources {
		if rewrite {
			if err := rewriteSource(root, source); err != nil {
				return err
			}
		}
		path, header, err := generate(root, source)
		if err != nil {
			return err
		}
		current, readErr := os.ReadFile(path)
		exists := readErr == nil
		if readErr != nil && !os.IsNotExist(readErr) {
			return readErr
		}
		if check {
			if exists != (header != nil) || string(current) != string(header) {
				stale = append(stale, path)
			}
			continue
		}
		if header == nil {
			if exists {
				if err := os.Remove(path); err != nil {
					return err
				}
			}
			continue
		}
		if err := os.WriteFile(path, header, 0o644); err != nil {
			return err
		}
	}
	if len(stale) > 0 {
		return fmt.Errorf("the forward headers %v differ from the generated ones; run go run ./internal/mainthreadgen", stale)
	}
	return nil
}
