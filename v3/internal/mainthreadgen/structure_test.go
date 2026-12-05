//go:build linux

package main

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"
	"unicode"
)

// root is the v3 directory, relative to this package.
const root = "../.."

// packages are the directories, relative to the v3 directory, whose cgo files
// the GTK 3 build compiles.
var packages = []string{"internal/assetserver/webview", "pkg/application"}

// exempt lists the cgo files of the GTK 3 build that are no source of the
// forwards, each with its reason.
var exempt = map[string]string{
	"pkg/application/global_shortcut_linux_x11.go": "the X11 global shortcuts open their own Xlib display connection and use it only on their own locked thread; they call no GTK, GDK, WebKit or GLib function",
}

// gtk3Context is the build of the cgo GTK 3 backend, with the files of its
// integration tests.
func gtk3Context() build.Context {
	context := build.Default
	context.GOOS = "linux"
	context.CgoEnabled = true
	context.BuildTags = []string{"gtk3", "wailsintegration"}
	return context
}

type packageFiles struct {
	// cgo are the cgo Go files, as paths relative to the v3 directory.
	cgo []string
	// c are the C files.
	c []string
}

func gtk3Files(t *testing.T, dir string) packageFiles {
	t.Helper()
	context := gtk3Context()
	pkg, err := context.ImportDir(filepath.Join(root, dir), 0)
	if err != nil {
		t.Fatal(err)
	}
	var files packageFiles
	for _, name := range pkg.CgoFiles {
		files.cgo = append(files.cgo, filepath.ToSlash(filepath.Join(dir, name)))
	}
	for _, name := range pkg.CFiles {
		files.c = append(files.c, filepath.ToSlash(filepath.Join(dir, name)))
	}
	return files
}

// TestSourcesAreTheCgoFilesOfTheGTK3Build keeps the sources of the forwards
// equal to the cgo files that the GTK 3 build compiles, so that a cgo file
// that calls C reaches the other checks.
func TestSourcesAreTheCgoFilesOfTheGTK3Build(t *testing.T) {
	var want []string
	for _, dir := range packages {
		for _, file := range gtk3Files(t, dir).cgo {
			if _, ok := exempt[file]; !ok {
				want = append(want, file)
			}
		}
	}
	sort.Strings(want)
	got := slices.Clone(sources)
	sort.Strings(got)
	for _, file := range want {
		if !slices.Contains(got, file) {
			t.Errorf("%s is a cgo file of the GTK 3 build and no source of mainthreadgen", file)
		}
	}
	for _, file := range got {
		if !slices.Contains(want, file) {
			t.Errorf("%s is a source of mainthreadgen and no cgo file of the GTK 3 build", file)
		}
	}
}

// TestForwardHeadersAreCurrent fails when a forward header differs from the
// one that the sources produce.
func TestForwardHeadersAreCurrent(t *testing.T) {
	if err := run(root, true, false); err != nil {
		t.Fatal(err)
	}
}

// TestToolkitCallsGoThroughForwards fails on each call of a C function from
// the Go code of a source other than through its forward, unless
// mainThreadFree lists the function, and on each entry of mainThreadFree that
// no source calls.
func TestToolkitCallsGoThroughForwards(t *testing.T) {
	used := map[string]bool{}
	for _, source := range sources {
		found, err := extract(root, source)
		if err != nil {
			t.Fatal(err)
		}
		fset := token.NewFileSet()
		file, err := parser.ParseFile(fset, filepath.Join(root, source), nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		ast.Inspect(file, func(node ast.Node) bool {
			call, ok := node.(*ast.CallExpr)
			if !ok {
				return true
			}
			name, ok := cSelector(call.Fun)
			if !ok || strings.HasPrefix(name, forwardPrefix) {
				return true
			}
			if _, ok := found.functions[name]; !ok {
				return true
			}
			if _, ok := mainThreadFree[name]; ok {
				used[name] = true
				return true
			}
			t.Errorf("%s: Go code calls the C function %s, not its forward %s%s", fset.Position(call.Pos()), name, forwardPrefix, name)
			return true
		})
		_, called := forwardCalls(file)
		for _, name := range called {
			if _, ok := mainThreadFree[name]; ok {
				used[name] = true
			}
		}
	}
	for name := range mainThreadFree {
		if !used[name] {
			t.Errorf("mainThreadFree lists %s, which no source calls", name)
		}
	}
}

// TestExportsRunThroughWrappers fails when Go code exports a function that
// native code reaches other than through its C wrapper on the worker: each
// export goF has a C function f, which runs the task fTask with
// wailsRunOnWorker, and fTask is the only C code that calls goF.
func TestExportsRunThroughWrappers(t *testing.T) {
	var cText []cSource
	exports := map[string]string{}
	for _, dir := range packages {
		files := gtk3Files(t, dir)
		for _, path := range files.c {
			data, err := os.ReadFile(filepath.Join(root, path))
			if err != nil {
				t.Fatal(err)
			}
			cText = append(cText, cSource{path: path, text: string(data)})
		}
		for _, path := range files.cgo {
			fset := token.NewFileSet()
			file, err := parser.ParseFile(fset, filepath.Join(root, path), nil, parser.ParseComments)
			if err != nil {
				t.Fatal(err)
			}
			cText = append(cText, cSource{path: path + " (preamble)", text: preamble(file)})
			for _, decl := range file.Decls {
				function, ok := decl.(*ast.FuncDecl)
				if !ok || function.Doc == nil {
					continue
				}
				for _, comment := range function.Doc.List {
					if name, ok := strings.CutPrefix(comment.Text, "//export "); ok {
						exports[strings.TrimSpace(name)] = path
					}
				}
			}
			ast.Inspect(file, func(node ast.Node) bool {
				if expr, ok := node.(ast.Expr); ok {
					if name, ok := cSelector(expr); ok {
						if _, exported := exports[name]; exported || isGoHandler(name) {
							t.Errorf("%s: Go code refers to the export C.%s instead of its wrapper", fset.Position(expr.Pos()), name)
						}
					}
				}
				return true
			})
		}
	}
	if len(exports) == 0 {
		t.Fatal("found no export")
	}
	functions := map[string]cFunctionSpan{}
	var spans []cFunctionSpan
	for _, source := range cText {
		for _, span := range cFunctionSpans(source) {
			if _, ok := functions[span.name]; ok {
				t.Errorf("%s: the C function %s has a second definition", source.path, span.name)
			}
			functions[span.name] = span
			spans = append(spans, span)
		}
	}
	for export, path := range exports {
		if !isGoHandler(export) {
			t.Errorf("%s: the export %s has no prefix go, so it has no C wrapper", path, export)
			continue
		}
		wrapper := string(unicode.ToLower(rune(export[2]))) + export[3:]
		task := wrapper + "Task"
		wrapperSpan, ok := functions[wrapper]
		if !ok {
			t.Errorf("%s: the export %s has no C wrapper %s", path, export, wrapper)
			continue
		}
		taskSpan, ok := functions[task]
		if !ok {
			t.Errorf("%s: the C wrapper %s has no task %s", path, wrapper, task)
			continue
		}
		if calls := calledNames(taskSpan.body); !slices.Equal(calls, []string{export}) {
			t.Errorf("%s: the task %s calls %v, expected only %s", taskSpan.path, task, calls, export)
		}
		pattern := regexp.MustCompile(`\bwailsRunOnWorker\("` + regexp.QuoteMeta(wrapper) + `", ` + regexp.QuoteMeta(task) + `, `)
		if !pattern.MatchString(wrapperSpan.original) {
			t.Errorf("%s: the C wrapper %s does not run %s with wailsRunOnWorker(%q, %s, ...)", wrapperSpan.path, wrapper, task, wrapper, task)
		}
		for _, span := range spans {
			if span.name != task && containsName(span.body, export) {
				t.Errorf("%s: the C function %s refers to the export %s outside its task %s", span.path, span.name, export, task)
			}
			if span.name != wrapper && containsName(span.body, task) {
				t.Errorf("%s: the C function %s refers to the task %s outside its wrapper %s", span.path, span.name, task, wrapper)
			}
		}
	}
}

func isGoHandler(name string) bool {
	return len(name) > 2 && strings.HasPrefix(name, "go") && unicode.IsUpper(rune(name[2]))
}

type cSource struct {
	path string
	text string
}

// preamble returns the cgo preamble of a Go file.
func preamble(file *ast.File) string {
	for _, decl := range file.Decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.IMPORT {
			continue
		}
		for _, spec := range gen.Specs {
			if spec.(*ast.ImportSpec).Path.Value != strconv.Quote("C") {
				continue
			}
			doc := gen.Doc
			if doc == nil {
				doc = spec.(*ast.ImportSpec).Doc
			}
			if doc != nil {
				return doc.Text()
			}
		}
	}
	return ""
}

type cFunctionSpan struct {
	path string
	name string
	// body is the body of the function without comments and with the content
	// of each string and character literal blanked.
	body string
	// original is the body as the source writes it.
	original string
}

var definitionPattern = regexp.MustCompile(`(\w+)\s*\([^()]*\)\s*$`)

// cFunctionSpans returns the function definitions of a C text.
func cFunctionSpans(source cSource) []cFunctionSpan {
	text := blank(source.text)
	var spans []cFunctionSpan
	depth, start, declStart := 0, 0, 0
	name := ""
	for i := 0; i < len(text); i++ {
		switch text[i] {
		case '#':
			if depth == 0 {
				for i < len(text) && text[i] != '\n' {
					if text[i] == '\\' {
						i++
					}
					i++
				}
				declStart = i
			}
		case '{':
			if depth == 0 {
				name = ""
				if match := definitionPattern.FindStringSubmatch(text[declStart:i]); match != nil {
					name = match[1]
				}
				start = i
			}
			depth++
		case '}':
			depth--
			if depth == 0 {
				if name != "" {
					spans = append(spans, cFunctionSpan{path: source.path, name: name, body: text[start : i+1], original: source.text[start : i+1]})
				}
				declStart = i + 1
			}
		case ';':
			if depth == 0 {
				declStart = i + 1
			}
		}
	}
	return spans
}

// blank replaces comments and the content of string and character literals of
// a C text with spaces, keeping each offset.
func blank(text string) string {
	b := []byte(text)
	for i := 0; i < len(b); i++ {
		switch {
		case b[i] == '/' && i+1 < len(b) && b[i+1] == '/':
			for i < len(b) && b[i] != '\n' {
				b[i] = ' '
				i++
			}
		case b[i] == '/' && i+1 < len(b) && b[i+1] == '*':
			for i < len(b) && !(b[i] == '*' && i+1 < len(b) && b[i+1] == '/') {
				if b[i] != '\n' {
					b[i] = ' '
				}
				i++
			}
			if i+1 < len(b) {
				b[i], b[i+1] = ' ', ' '
				i++
			}
		case b[i] == '"' || b[i] == '\'':
			quote := b[i]
			i++
			for i < len(b) && b[i] != quote {
				if b[i] == '\\' && i+1 < len(b) {
					b[i] = ' '
					i++
				}
				b[i] = ' '
				i++
			}
		}
	}
	return string(b)
}

var callPattern = regexp.MustCompile(`\b([A-Za-z_]\w*)\s*\(`)

// calledNames returns the names that a C body calls, without keywords.
func calledNames(body string) []string {
	var names []string
	for _, match := range callPattern.FindAllStringSubmatch(body, -1) {
		switch match[1] {
		case "if", "for", "while", "switch", "return", "sizeof":
			continue
		}
		if !slices.Contains(names, match[1]) {
			names = append(names, match[1])
		}
	}
	sort.Strings(names)
	return names
}

func containsName(body, name string) bool {
	return regexp.MustCompile(`\b` + regexp.QuoteMeta(name) + `\b`).MatchString(body)
}
