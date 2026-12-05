package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// sources are the cgo files of the GTK 3 backend whose Go code calls C, as
// paths relative to the v3 directory. TestSourcesAreTheCgoFilesOfTheGTK3Build
// keeps the list equal to the cgo files that the GTK 3 build compiles.
var sources = []string{
	"internal/assetserver/webview/mainthread_callback_linux_gtk3.go",
	"internal/assetserver/webview/mainthread_linux.go",
	"internal/assetserver/webview/mainthread_testsupport_linux.go",
	"internal/assetserver/webview/request_lifetime_native_linux_gtk3.go",
	"internal/assetserver/webview/request_linux_gtk3.go",
	"internal/assetserver/webview/responsewriter_linux_gtk3.go",
	"internal/assetserver/webview/webkit_linux_gtk3.go",
	"pkg/application/application_linux_gtk3.go",
	"pkg/application/linux_cgo_gtk3.go",
	"pkg/application/menu_linux_gtk3_testsupport.go",
}

// mainThreadFree lists the C functions that the Go code of the sources calls
// directly, on any thread, each with the reason it needs no main thread.
var mainThreadFree = map[string]string{
	"CString":                       "a cgo conversion that copies Go memory to C memory",
	"GoString":                      "a cgo conversion that copies C memory to Go memory",
	"free":                          "the C library allocator, which any thread may call",
	"g_free":                        "the GLib allocator, which any thread may call",
	"dispatchOnMainThread":          "it only adds an idle source with g_idle_add, which GLib allows from any thread, and the source runs on the main thread",
	"webview_invoke_on_main_sync":   "it only adds an invocation with g_main_context_invoke, which GLib allows from any thread, and waits for it on a GCond",
	"webview_disable_main_dispatch": "it only sets a flag under a GMutex",
	"webview_test_run_loop":         "test scaffolding that turns the GLib main loop of the web view tests on the thread that calls it",
	"webview_test_wait_running":     "test scaffolding that waits on a GCond until the main loop of the web view tests turns",
	"webview_test_quit_loop":        "test scaffolding that quits the GLib main loop of the web view tests, which GLib allows from any thread",
	"webview_test_on_loop_thread":   "test scaffolding that compares the calling thread with the thread of the test loop",
}

// pkgConfig names the packages whose compiler flags the sources need.
var pkgConfig = []string{"gtk+-3.0", "gdk-3.0", "webkit2gtk-4.1", "libsoup-3.0", "gio-unix-2.0", "glib-2.0", "gobject-2.0"}

// mainThreadDir holds mainthread_linux.h, relative to the v3 directory.
const mainThreadDir = "internal/mainthread"

const forwardPrefix = "wailsMain_"

// headerName returns the name of the forward header of a source file.
func headerName(source string) string {
	return strings.TrimSuffix(filepath.Base(source), ".go") + "_forward.h"
}

// cFunction is the C signature of a function as the record of arguments that
// cgo writes for it gives it.
type cFunction struct {
	name   string
	params []cParam
	// result is the C type of the result, empty for void.
	result string
}

type cParam struct {
	name string
	// cType is the C type of the field of the record.
	cType string
	// function reports a function pointer, which the record holds as void*
	// and the forward takes as a pointer to a function.
	function bool
}

// forwardCalls returns the names of the C functions that a Go file calls
// through their forward, and the names of all the C functions it calls with
// the forward prefix removed.
func forwardCalls(file *ast.File) (forwarded, called []string) {
	seenForward, seenCall := map[string]bool{}, map[string]bool{}
	ast.Inspect(file, func(node ast.Node) bool {
		call, ok := node.(*ast.CallExpr)
		if !ok {
			return true
		}
		name, ok := cSelector(call.Fun)
		if !ok {
			return true
		}
		if strings.HasPrefix(name, forwardPrefix) {
			name = strings.TrimPrefix(name, forwardPrefix)
			if !seenForward[name] {
				seenForward[name] = true
				forwarded = append(forwarded, name)
			}
		}
		if !seenCall[name] {
			seenCall[name] = true
			called = append(called, name)
		}
		return true
	})
	sort.Strings(forwarded)
	sort.Strings(called)
	return forwarded, called
}

// cSelector returns the name of a C.name expression.
func cSelector(expr ast.Expr) (string, bool) {
	selector, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	pkg, ok := selector.X.(*ast.Ident)
	if !ok || pkg.Name != "C" {
		return "", false
	}
	return selector.Sel.Name, true
}

// extracted is what cgo reports for a copy of a source in which each forward
// is its function.
type extracted struct {
	// functions are the C functions that the copy calls, by name.
	functions map[string]cFunction
	// pointers are the C functions whose address the copy takes.
	pointers []string
}

var (
	stubPattern    = regexp.MustCompile(`(?m)^_cgo_[0-9a-f]+_Cfunc_(\w+)\(void \*v\)\n\{\n((?:\tstruct \{\n(?:\t\t.*\n)*\t\} __attribute__)?)`)
	fieldPattern   = regexp.MustCompile(`^\t\t(.+?)\s*\b(p\d+|r);$`)
	padPattern     = regexp.MustCompile(`^\t\tchar __pad\d+\[\d+\];$`)
	goFuncPattern  = regexp.MustCompile(`(?m)^func _Cfunc_(\w+)\((.*?)\) \(r1 (.+?)\) \{$`)
	goParamPattern = regexp.MustCompile(`p\d+ (\S+)`)
	pointerPattern = regexp.MustCompile(`(?m)^var _Cfpvar_fp_(\w+) `)
)

// extract runs cgo on a copy of source in which each C.wailsMain_f is C.f
// and the forward header is not included.
func extract(root, source string) (*extracted, error) {
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(filepath.Join(root, source))
	if err != nil {
		return nil, err
	}
	include := fmt.Sprintf("#include %q\n", headerName(source))
	text := strings.ReplaceAll(string(data), include, "")
	text = strings.ReplaceAll(text, "C."+forwardPrefix, "C.")
	dir, err := os.MkdirTemp("", "mainthreadgen-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir)
	copyPath := filepath.Join(dir, filepath.Base(source))
	if err := os.WriteFile(copyPath, []byte(text), 0o600); err != nil {
		return nil, err
	}
	flags, err := exec.Command("pkg-config", append([]string{"--cflags"}, pkgConfig...)...).Output()
	if err != nil {
		return nil, fmt.Errorf("pkg-config: %w", err)
	}
	objdir := filepath.Join(dir, "obj")
	args := []string{"tool", "cgo", "-objdir", objdir, "--"}
	args = append(args, strings.Fields(string(flags))...)
	args = append(args, "-I"+filepath.Join(root, mainThreadDir), "-I"+filepath.Join(root, filepath.Dir(source)))
	args = append(args, copyPath)
	cmd := exec.Command("go", args...)
	cmd.Dir = dir
	if output, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("cgo %s: %w\n%s", source, err, output)
	}
	base := strings.TrimSuffix(filepath.Base(source), ".go")
	stubs, err := os.ReadFile(filepath.Join(objdir, base+".cgo2.c"))
	if err != nil {
		return nil, err
	}
	gotypes, err := os.ReadFile(filepath.Join(objdir, "_cgo_gotypes.go"))
	if err != nil {
		return nil, err
	}
	result := &extracted{functions: map[string]cFunction{}}
	goParams := map[string][]string{}
	goResults := map[string]string{}
	for _, match := range goFuncPattern.FindAllStringSubmatch(string(gotypes), -1) {
		var params []string
		for _, param := range goParamPattern.FindAllStringSubmatch(match[2], -1) {
			params = append(params, strings.TrimSuffix(param[1], ","))
		}
		goParams[match[1]] = params
		goResults[match[1]] = match[3]
	}
	for _, match := range stubPattern.FindAllStringSubmatch(string(stubs), -1) {
		name := match[1]
		function := cFunction{name: name}
		if match[2] != "" {
			lines := strings.Split(match[2], "\n")
			for _, line := range lines[1 : len(lines)-1] {
				if padPattern.MatchString(line) {
					continue
				}
				field := fieldPattern.FindStringSubmatch(line)
				if field == nil {
					return nil, fmt.Errorf("%s: cgo record of %s has the field %q", source, name, line)
				}
				if field[2] == "r" {
					function.result = field[1]
					continue
				}
				function.params = append(function.params, cParam{name: field[2], cType: field[1]})
			}
		}
		params, ok := goParams[name]
		if !ok || len(params) != len(function.params) {
			return nil, fmt.Errorf("%s: cgo gives %s %d parameters in its record and %d in Go", source, name, len(function.params), len(params))
		}
		for i, goType := range params {
			if goType == "*[0]byte" {
				function.params[i].function = true
			}
		}
		if goResults[name] == "*[0]byte" {
			return nil, fmt.Errorf("%s: %s returns a function pointer, which a forward does not return", source, name)
		}
		result.functions[name] = function
	}
	for _, match := range pointerPattern.FindAllStringSubmatch(string(gotypes), -1) {
		result.pointers = append(result.pointers, match[1])
	}
	sort.Strings(result.pointers)
	return result, nil
}

// generate returns the path and the content of the forward header of source.
// A source that calls no forward has no header, and the content is nil.
func generate(root, source string) (string, []byte, error) {
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, filepath.Join(root, source), nil, parser.ParseComments)
	if err != nil {
		return "", nil, err
	}
	forwarded, _ := forwardCalls(file)
	path := filepath.Join(root, filepath.Dir(source), headerName(source))
	var functions []cFunction
	if len(forwarded) > 0 {
		found, err := extract(root, source)
		if err != nil {
			return "", nil, err
		}
		for _, name := range forwarded {
			function, ok := found.functions[name]
			if !ok {
				return "", nil, fmt.Errorf("%s: cgo wrote no record for %s", source, name)
			}
			functions = append(functions, function)
		}
	}
	if len(functions) == 0 {
		return path, nil, nil
	}
	return path, render(source, functions), nil
}

// render writes the forward header of the functions of source.
func render(source string, functions []cFunction) []byte {
	var b bytes.Buffer
	guard := strings.ReplaceAll(strings.TrimSuffix(headerName(source), ".h"), "-", "_") + "_h"
	fmt.Fprintf(&b, "// Code generated by internal/mainthreadgen from %s; DO NOT EDIT.\n\n", filepath.Base(source))
	fmt.Fprintf(&b, "// Each function wailsMain_f calls f with its arguments on the main thread\n")
	fmt.Fprintf(&b, "// through wailsRunOnMain (mainthread_linux.h) and returns the result of f.\n\n")
	fmt.Fprintf(&b, "#ifndef %s\n#define %s\n\n#include \"mainthread_linux.h\"\n", guard, guard)
	for _, function := range functions {
		name := function.name
		var params, fields, arguments, initial []string
		for _, param := range function.params {
			if param.function {
				params = append(params, fmt.Sprintf("void (*%s)(void)", param.name))
				initial = append(initial, "(void *)"+param.name)
			} else {
				params = append(params, declare(param.cType, param.name))
				initial = append(initial, param.name)
			}
			fields = append(fields, "\t"+declare(param.cType, param.name)+";\n")
			arguments = append(arguments, "call->"+param.name)
		}
		if function.result != "" {
			fields = append(fields, "\t"+declare(function.result, "r")+";\n")
		}
		result := "void"
		if function.result != "" {
			result = function.result
		}
		signature := "void"
		if len(params) > 0 {
			signature = strings.Join(params, ", ")
		}
		invocation := fmt.Sprintf("%s(%s)", name, strings.Join(arguments, ", "))
		b.WriteString("\n")
		if len(fields) == 0 {
			fmt.Fprintf(&b, "static inline void wailsMainTask_%s(void *context) {\n\t(void)context;\n\t%s;\n}\n\n", name, invocation)
			fmt.Fprintf(&b, "static inline void wailsMain_%s(void) {\n\twailsRunOnMain(wailsMainTask_%s, NULL);\n}\n", name, name)
			continue
		}
		fmt.Fprintf(&b, "typedef struct {\n%s} wailsMainCall_%s;\n\n", strings.Join(fields, ""), name)
		fmt.Fprintf(&b, "static inline void wailsMainTask_%s(void *context) {\n\twailsMainCall_%s *call = context;\n", name, name)
		if function.result != "" {
			fmt.Fprintf(&b, "\tcall->r = (__typeof__(call->r))%s;\n}\n\n", invocation)
		} else {
			fmt.Fprintf(&b, "\t%s;\n}\n\n", invocation)
		}
		fmt.Fprintf(&b, "static inline %s wailsMain_%s(%s) {\n", result, name, signature)
		fmt.Fprintf(&b, "\twailsMainCall_%s call = { %s };\n", name, strings.Join(initial, ", "))
		fmt.Fprintf(&b, "\twailsRunOnMain(wailsMainTask_%s, &call);\n", name)
		if function.result != "" {
			b.WriteString("\treturn call.r;\n")
		}
		b.WriteString("}\n")
	}
	fmt.Fprintf(&b, "\n#endif\n")
	return b.Bytes()
}

// declare declares name with the C type cType.
func declare(cType, name string) string {
	base := strings.TrimRight(cType, "*")
	return base + " " + cType[len(base):] + name
}

// rewriteSource calls each C function of source that mainThreadFree does not
// list through its forward.
func rewriteSource(root, source string) error {
	path := filepath.Join(root, source)
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	found, err := extract(root, source)
	if err != nil {
		return err
	}
	fset := token.NewFileSet()
	file, err := parser.ParseFile(fset, path, data, parser.ParseComments)
	if err != nil {
		return err
	}
	var offsets []int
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
			return true
		}
		offsets = append(offsets, fset.Position(call.Fun.(*ast.SelectorExpr).Sel.Pos()).Offset)
		return true
	})
	if len(offsets) == 0 {
		return nil
	}
	sort.Ints(offsets)
	var b bytes.Buffer
	last := 0
	for _, offset := range offsets {
		b.Write(data[last:offset])
		b.WriteString(forwardPrefix)
		last = offset
	}
	b.Write(data[last:])
	// The longer names change the alignment of comments, which gofmt sets.
	formatted, err := format.Source(b.Bytes())
	if err != nil {
		return fmt.Errorf("%s: %w", source, err)
	}
	return os.WriteFile(path, formatted, 0o644)
}
