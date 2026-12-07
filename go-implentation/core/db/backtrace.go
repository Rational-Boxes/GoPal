package db

import (
	"runtime"
	"strings"
)

// Frame is one entry of debug_backtrace(): File and Line are where Function (of Class,
// called with Type "->" or "::") was called from.
type Frame struct {
	File     string
	Line     int
	Function string
	Class    string
	Type     string
	Args     []any
}

// RemoveDatabaseEntriesFromDebugBacktrace is removeDatabaseEntriesFromDebugBacktrace():
// the stack from the outermost frame whose class starts with one of namespaces (the
// database API's and the driver's). With none, PHP's array_slice($backtrace, -1) keeps
// the last frame.
func RemoveDatabaseEntriesFromDebugBacktrace(stack []Frame, namespaces ...string) []Frame {
	n := len(stack) - 1
	for ; n >= 0; n-- {
		if hasAnyPrefix(stack[n].Class, namespaces) {
			break
		}
	}
	if n < 0 {
		n = max(len(stack)-1, 0)
	}
	return append([]Frame(nil), stack[n:]...)
}

func hasAnyPrefix(s string, prefixes []string) bool {
	for _, p := range prefixes {
		if strings.HasPrefix(s, p) {
			return true
		}
	}
	return false
}

// CallerFromBacktrace is the loop of findCallerFromDebugBacktrace() over a stack the
// database entries were removed from: the first frame with a file gives the file and line,
// the next one the function. ok is false when no frame has a file.
func CallerFromBacktrace(stack []Frame) (Frame, bool) {
	for i, f := range stack {
		if f.File == "" {
			continue
		}
		caller := Frame{File: f.File, Line: f.Line, Args: []any{}}
		if i+1 < len(stack) {
			next := stack[i+1]
			caller.Function, caller.Class, caller.Type = next.Function, next.Class, next.Type
			if next.Args != nil {
				caller.Args = next.Args
			}
		}
		return caller, true
	}
	return Frame{}, false
}

// dbPackage is this package's import path; with the driver packages under its dialect
// directory, it plays the part of the Drupal\Core\Database namespace and the driver's.
// Other packages under it (the kernel tests in core/db/kernel) are callers, as
// Drupal\KernelTests\Core\Database is in PHP.
var dbPackage = func() string {
	pc, _, _, _ := runtime.Caller(0)
	return packageOf(runtime.FuncForPC(pc).Name()) // the name is ".../core/db.init.func1"
}()

// packageOf is the package path of a runtime function name.
func packageOf(name string) string {
	slash := strings.LastIndex(name, "/") + 1
	if dot := strings.Index(name[slash:], "."); dot >= 0 {
		return name[:slash+dot]
	}
	return name
}

// DebugBacktrace is getDebugBacktrace() for Go: the caller's stack as PHP shapes it. A
// Go frame names the running function and the line inside it, a PHP frame the called
// function and the line of the call, so each PHP frame takes the function of one Go frame
// and the file and line of the next. Class is the package path for a function and
// "package.Type" for a method (Type "->"). The stack starts with the function calling
// DebugBacktrace, after skip more frames are left out.
func DebugBacktrace(skip int) []Frame {
	pcs := make([]uintptr, 64)
	n := runtime.Callers(skip+2, pcs)
	frames := runtime.CallersFrames(pcs[:n])
	var goFrames []runtime.Frame
	for {
		f, more := frames.Next()
		goFrames = append(goFrames, f)
		if !more {
			break
		}
	}
	out := make([]Frame, len(goFrames))
	for i, g := range goFrames {
		out[i] = goFrame(g.Function)
		if i+1 < len(goFrames) {
			out[i].File, out[i].Line = goFrames[i+1].File, goFrames[i+1].Line
		}
	}
	return out
}

// goFrame splits a runtime function name ("path/pkg.(*T).M", "path/pkg.F",
// "path/pkg.F.func1") into PHP's class, type and function.
func goFrame(name string) Frame {
	pkg := packageOf(name)
	if pkg == name {
		return Frame{Function: name}
	}
	rest := name[len(pkg)+1:]
	parts := strings.Split(rest, ".")
	isMethod := strings.HasPrefix(parts[0], "(") ||
		(len(parts) > 1 && !strings.HasPrefix(parts[1], "func") && !strings.HasPrefix(parts[1], "gowrap"))
	if isMethod {
		return Frame{Function: strings.Join(parts[1:], "."), Class: pkg + "." + strings.Trim(parts[0], "(*)"), Type: "->"}
	}
	return Frame{Function: rest, Class: pkg}
}

// FindCallerFromDebugBacktrace is findCallerFromDebugBacktrace(): where the database API
// was called from, outside this package, its driver packages and the driver's namespace.
func (c *Connection) FindCallerFromDebugBacktrace() (Frame, bool) {
	namespaces := []string{dbPackage + ".", dbPackage + "/dialect/"}
	if ns := phpString(c.options.Value("namespace")); ns != "" {
		namespaces = append(namespaces, ns)
	}
	return CallerFromBacktrace(RemoveDatabaseEntriesFromDebugBacktrace(DebugBacktrace(0), namespaces...))
}
