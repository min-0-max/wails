package application

import (
	"go/build"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// darwinMinimum is the oldest macOS that the Go version of go.mod supports.
const darwinMinimum = "-mmacosx-version-min=12.0"

// Every cgo package of the module compiles its darwin objects for one minimum, and none sets the link target, which
// the program that links the binary decides. A package that sets no minimum takes the SDK version of the build host,
// and a link target below the minimum of the objects makes ld warn that each object was built for a newer macOS.
func TestDarwinCgoPackagesBuildForOneMinimum(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	context := build.Default
	context.GOOS = "darwin"
	context.GOARCH = "arm64"
	context.CgoEnabled = true
	packages := 0
	err = filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() {
			return nil
		}
		name := entry.Name()
		if path != root && (name == "testdata" || name == "node_modules" || strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_")) {
			return filepath.SkipDir
		}
		if path != root {
			if _, err := os.Stat(filepath.Join(path, "go.mod")); err == nil {
				return filepath.SkipDir
			}
		}
		pkg, err := context.ImportDir(path, 0)
		if err != nil {
			if _, none := err.(*build.NoGoError); none {
				return nil
			}
			t.Errorf("%s: %v", path, err)
			return nil
		}
		if len(pkg.CgoFiles) == 0 {
			return nil
		}
		packages++
		relative, _ := filepath.Rel(root, path)
		minimum := false
		for _, flag := range pkg.CgoCFLAGS {
			if strings.HasPrefix(flag, "-mmacosx-version-min=") {
				if flag != darwinMinimum {
					t.Errorf("%s compiles for %s, want %s", relative, flag, darwinMinimum)
				}
				minimum = true
			}
		}
		if !minimum {
			t.Errorf("%s sets no %s in its cgo CFLAGS", relative, darwinMinimum)
		}
		for _, flag := range pkg.CgoLDFLAGS {
			if strings.HasPrefix(flag, "-mmacosx-version-min=") {
				t.Errorf("%s sets the link target %s in its cgo LDFLAGS", relative, flag)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if packages == 0 {
		t.Fatal("no darwin cgo package was found")
	}
}
