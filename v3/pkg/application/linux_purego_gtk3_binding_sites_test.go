//go:build linux && purego && gtk3 && !android && !server

package application

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"path/filepath"
	"sort"
	"strconv"
	"testing"
)

// gtk3BindingSites lists every purego binding of the purego GTK3 build on
// linux/amd64, as "<file relative to v3>:<function>:<purego function>", with
// the reason for its form. A call that RegisterFuncHandoff binds runs on the
// main thread once the application installs the purego handoffs; a call that
// RegisterFunc binds runs on the calling thread.
var gtk3BindingSites = map[string]string{
	"pkg/application/linux_purego_gtk3_handoff.go:registerGTK3OnMainThread:RegisterFuncHandoff":                       "binds every GTK, GDK, GLib, WebKitGTK and JavaScriptCore function of the application package that is not in gtk3MainThreadFree",
	"pkg/application/linux_purego_gtk3_shims.go:bindGTK3Symbol:RegisterFunc":                                          "binds the functions of gtk3MainThreadFree, each of which states why it runs on the calling thread",
	"pkg/application/linux_purego_gtk3_handoff.go:installLinuxMainThread:RegisterFunc":                                "binds the run loop, which appRun calls on the main thread, and the worker query, which reads the calling thread",
	"pkg/application/global_shortcut_linux_x11_purego.go:gsX11Load:RegisterFunc":                                      "binds libX11 for a display connection of the global shortcuts, which only their own goroutine uses",
	"internal/assetserver/webview/mainthread_linux_purego_handoff.go:registerWebviewOnMainThread:RegisterFuncHandoff": "binds every WebKitGTK, GLib, GIO and libsoup function of the asset server that is not in webviewMainThreadFree",
	"internal/assetserver/webview/mainthread_linux_purego.go:mustRegisterWebviewFunc:RegisterFunc":                    "binds the functions of webviewMainThreadFree, each of which states why it runs on the calling thread",
	"internal/operatingsystem/webkit_linux_purego.go:loadWebkitVersionFuncs:RegisterFunc":                             "binds the WebKitGTK version getters, which return constants of the library on any thread",
}

// gtk3MainThreadFreeLists names the maps of the functions that a binding site
// binds for the calling thread. Each entry needs its reason.
var gtk3MainThreadFreeLists = map[string]string{
	"pkg/application/linux_purego_gtk3_shims.go":              "gtk3MainThreadFree",
	"internal/assetserver/webview/mainthread_linux_purego.go": "webviewMainThreadFree",
}

// TestGTK3BindingSites reads the sources of the purego GTK3 build and fails on
// a purego binding outside gtk3BindingSites, on a site of the list that the
// sources lack, and on an entry of a main-thread-free list without its reason.
func TestGTK3BindingSites(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	context := build.Default
	context.GOOS, context.GOARCH, context.CgoEnabled = "linux", "amd64", false
	context.BuildTags = []string{"purego", "gtk3"}
	found := map[string]bool{}
	lists := map[string]bool{}
	for _, dir := range []string{"pkg/application", "internal/assetserver/webview", "internal/operatingsystem"} {
		pkg, err := context.ImportDir(filepath.Join(root, dir), 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, name := range pkg.GoFiles {
			path := dir + "/" + name
			file, err := parser.ParseFile(token.NewFileSet(), filepath.Join(root, path), nil, 0)
			if err != nil {
				t.Fatal(err)
			}
			for _, site := range gtk3PuregoBindings(file) {
				found[path+":"+site] = true
			}
			if list, ok := gtk3MainThreadFreeLists[path]; ok {
				lists[path] = true
				for _, problem := range gtk3MainThreadFreeProblems(file, list) {
					t.Errorf("%s: %s", path, problem)
				}
			}
		}
	}
	var sites []string
	for site := range found {
		sites = append(sites, site)
	}
	sort.Strings(sites)
	for _, site := range sites {
		if _, ok := gtk3BindingSites[site]; !ok {
			t.Errorf("%s binds a function outside the declared binding sites", site)
		}
	}
	for site := range gtk3BindingSites {
		if !found[site] {
			t.Errorf("the declared binding site %s is not in the sources", site)
		}
	}
	for path, list := range gtk3MainThreadFreeLists {
		if !lists[path] {
			t.Errorf("%s, which declares %s, is not a source of the build", path, list)
		}
	}
}

// gtk3PuregoBindings returns "<function>:<purego function>" for each call of
// a purego function that binds or calls a C function in a top-level function
// of file. A binding outside a function is reported under "package scope".
func gtk3PuregoBindings(file *ast.File) []string {
	var sites []string
	record := func(scope string, node ast.Node) {
		ast.Inspect(node, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			selector, ok := call.Fun.(*ast.SelectorExpr)
			if !ok {
				return true
			}
			pkg, ok := selector.X.(*ast.Ident)
			if !ok || pkg.Name != "purego" {
				return true
			}
			switch selector.Sel.Name {
			case "RegisterFunc", "RegisterLibFunc", "RegisterFuncHandoff", "SyscallN":
				sites = append(sites, scope+":"+selector.Sel.Name)
			}
			return true
		})
	}
	for _, decl := range file.Decls {
		if function, ok := decl.(*ast.FuncDecl); ok {
			record(function.Name.Name, function)
		} else {
			record("package scope", decl)
		}
	}
	return sites
}

// gtk3MainThreadFreeProblems checks that file declares the map list as a
// composite literal whose keys and values are non-empty string literals.
func gtk3MainThreadFreeProblems(file *ast.File, list string) []string {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok {
			continue
		}
		for _, spec := range gen.Specs {
			value, ok := spec.(*ast.ValueSpec)
			if !ok || len(value.Names) != 1 || value.Names[0].Name != list || len(value.Values) != 1 {
				continue
			}
			literal, ok := value.Values[0].(*ast.CompositeLit)
			if !ok {
				return []string{list + " is not a composite literal"}
			}
			var problems []string
			for _, element := range literal.Elts {
				entry, ok := element.(*ast.KeyValueExpr)
				if !ok {
					problems = append(problems, list+" holds an element that is not a key and a value")
					continue
				}
				key, keyErr := gtk3StringLiteral(entry.Key)
				reason, reasonErr := gtk3StringLiteral(entry.Value)
				if keyErr != nil || key == "" {
					problems = append(problems, list+" holds a key that is not a non-empty string literal")
				}
				if reasonErr != nil || reason == "" {
					problems = append(problems, list+" entry "+strconv.Quote(key)+" has no reason")
				}
			}
			return problems
		}
	}
	return []string{list + " is not declared"}
}

func gtk3StringLiteral(expr ast.Expr) (string, error) {
	literal, ok := expr.(*ast.BasicLit)
	if !ok || literal.Kind != token.STRING {
		return "", strconv.ErrSyntax
	}
	return strconv.Unquote(literal.Value)
}
