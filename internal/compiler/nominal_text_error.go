package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strconv"
	"strings"
)

const nominalTextErrorFeature = "native total nominal integer Stringer Errorf"
const terminalTextErrorFeature = "standalone terminal stock text error panic"

func (e Emitter) nominalTextErrorFormat(n *ast.CallExpr) *types.Func {
	if n == nil || len(n.Args) != 2 || n.Ellipsis.IsValid() {
		return nil
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg() == nil || f.Pkg().Path() != "fmt" || f.Name() != "Errorf" ||
		f.Pkg().Scope().Lookup("Errorf") != f || e.c.pkgs["fmt"] != nil {
		return nil
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || !s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(s.Params().At(1).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) ||
		!goError(s.Results().At(0).Type()) {
		return nil
	}
	v := e.p.Info.Types[n.Args[0]].Value
	if v == nil || v.Kind() != constant.String {
		return nil
	}
	form, operands := constant.StringVal(v), 0
	for i := 0; i < len(form); i++ {
		if form[i] != '%' {
			continue
		}
		i++
		if i >= len(form) {
			return nil
		}
		switch form[i] {
		case '%':
		case 's':
			operands++
		default:
			return nil
		}
	}
	if operands != 1 {
		return nil
	}
	return e.productionNominalStringer(e.p.Info.TypeOf(n.Args[1]))
}

// This is not a general recoverable Go error panic. Admit the terminal
// transfer only in a whole single-package executable with no source
// path that can observe or replace its payload on the way to main.
func (e Emitter) standaloneTextErrorGraph() bool {
	if len(e.c.pkgs) != 1 || e.p.Name != "main" || e.p.ForTest != "" || e.c.testOnly[e.p.ImportPath] {
		return false
	}
	for _, file := range e.p.Files {
		physical := e.c.fs.File(file.Pos())
		if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
			return false
		}
		for _, decl := range file.Comments {
			for _, comment := range decl.List {
				// Keep inert, already-selected build directives outside
				// the scope too; no source/linker/runtime exceptions here.
				if strings.HasPrefix(comment.Text, "//go:") {
					return false
				}
			}
		}
		for _, imp := range file.Imports {
			path, err := strconv.Unquote(imp.Path.Value)
			if err != nil || path != "fmt" {
				return false
			}
		}
		unobservable := true
		ast.Inspect(file, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.DeferStmt, *ast.GoStmt:
				unobservable = false
			case *ast.Ident:
				if e.p.Info.Uses[n] == types.Universe.Lookup("recover") {
					unobservable = false
				}
			}
			return unobservable
		})
		if !unobservable {
			return false
		}
	}
	return true
}

func (c *Compiler) collectNominalTextErrors() {
	if !c.standardFmtErrors || c.pkgs["fmt"] != nil {
		return
	}
	c.nominalTextErrors = make(map[*ast.CallExpr]*types.Func)
	c.terminalTextPanicSites = make(map[*ast.CallExpr]*ast.CallExpr)
	c.unprovedTextPanicSites = make(map[*ast.CallExpr]bool)
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.ForTest != "" || c.testOnly[k] {
			continue
		}
		e := Emitter{c: c, p: p}
		closed := e.standaloneTextErrorGraph()
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, raw := range file.Decls {
				f, ok := raw.(*ast.FuncDecl)
				if !ok || f.Body == nil || f.Recv != nil || f.Type.TypeParams != nil || f.Name.Name == "init" {
					continue
				}
				ast.Inspect(f.Body, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
						return false
					case *ast.CallExpr:
						if m := e.nominalTextErrorFormat(n); m != nil {
							c.nominalTextErrors[n] = m
						}
					case *ast.ExprStmt:
						call, ok := ast.Unparen(n.X).(*ast.CallExpr)
						if !ok || !e.recoverBuiltin(call, "panic", 1) {
							return true
						}
						id, direct := call.Fun.(*ast.Ident)
						inner, _ := ast.Unparen(call.Args[0]).(*ast.CallExpr)
						if m := e.nominalTextErrorFormat(inner); m != nil {
							if closed && direct && p.Info.Uses[id] == types.Universe.Lookup("panic") {
								c.terminalTextPanicSites[call] = inner
							} else {
								c.unprovedTextPanicSites[call] = true
							}
						}
					}
					return true
				})
			}
		}
	}
}

func (e Emitter) terminalTextPanic(n *ast.CallExpr) string {
	if e.c.unprovedTextPanicSites[n] {
		e.reject(n, terminalTextErrorFeature+" requires direct builtin panic in a single-package command without defer, recover, go, foreign imports or test files")
	}
	inner := e.c.terminalTextPanicSites[n]
	if inner == nil {
		return ""
	}
	if !e.production() || e.example || e.genericName != "" {
		e.reject(n, terminalTextErrorFeature+" requires an ordinary production command site")
	}
	// First produce the real stock text-error value so no method call,
	// formatting, allocation, or argument order is dropped. Its private
	// payload can then travel to main as bytes tagged with the error kind.
	expr := e.eval(inner, nil)
	view := e.errorByteView("_g_terminal_error")
	e.c.usesTerminalTextPanic = true
	return "{ let _g_terminal_error = (" + expr + ").expect(\"non-nil stock Go fmt.Errorf\"); " +
		"crate::go_terminal_text_panic::raise(" + view + ") }"
}

const terminalTextPanicRuntime = `#[cfg(not(panic = "unwind"))]
compile_error!("Go terminal text-error panic requires Rust panic=unwind");

use std::io::Write as _;

// Transports the terminal text of a stock *errors.errorString or of a
// builtin string panic admitted by the closed command profile. Neither
// path exposes this payload to Go recover or a Rust library caller.
struct TerminalTextError {
    bytes: Vec<u8>,
}

pub(crate) fn raise(bytes: &[u8]) -> ! {
    std::panic::resume_unwind(Box::new(TerminalTextError { bytes: bytes.to_vec() }));
}

pub(crate) fn run(main: fn()) {
    if let Err(payload) = std::panic::catch_unwind(main) {
        match payload.downcast::<TerminalTextError>() {
            Ok(error) => {
                let _ = std::io::stdout().lock().flush();
                let mut stderr = std::io::stderr().lock();
                let _ = stderr.write_all(b"panic: ");
                // Go 1.26.3 runtime.printindented inserts a tab after
                // each embedded LF, even at the end of the payload.
                for line in error.bytes.split_inclusive(|&b| b == b'\n') {
                    let _ = stderr.write_all(line);
                    if line.last() == Some(&b'\n') {
                        let _ = stderr.write_all(b"\t");
                    }
                }
                let _ = stderr.write_all(b"\n");
                let _ = stderr.flush();
                std::process::exit(2);
            }
            Err(other) => std::panic::resume_unwind(other),
        }
    }
}
`

func (c *Compiler) terminalTextPanicForProgram() []byte {
	runtime := terminalTextPanicRuntime
	if c.usesStartupFmtNominalPanic {
		runtime = strings.Replace(runtime, "        match payload.downcast::<TerminalTextError>() {",
			"        if let Some(value) = payload.downcast_ref::<FmtSelfPanic>() { terminal_fmt_self_panic(value); }\n"+
				"        match payload.downcast::<TerminalTextError>() {", 1)
		runtime += startupFmtNominalPanicRuntime
	}
	if c.closedEncoderWriterEmission != nil {
		runtime += encoderTerminalTextProbe
	}
	return []byte(runtime)
}

// A proved Preview frame recognizes the same private Go text value as the
// existing command boundary. Foreign Rust panic payloads remain opaque.
const encoderTerminalTextProbe = `
pub(crate) fn is_terminal_text(value: &(dyn std::any::Any + Send)) -> bool {
    value.is::<TerminalTextError>()
}
`
