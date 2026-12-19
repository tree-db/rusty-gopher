package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

const terminalStringPanicFeature = "closed terminal builtin string panic"
const terminalStringPanicTarget = `all(target_os="linux",target_arch="x86_64",target_pointer_width="64",target_env="gnu")`

type terminalStringPanicPlan struct {
	main    *ast.FuncDecl
	body    string
	imports map[*ast.ImportSpec]bool
}

// This is an executable boundary, not a normal Rust or recoverable Go
// panic. All Go files have already been type-checked, including the dead
// suffix. The only reachable statements permitted are exact stock
// constant-string Printlns and the first direct, unconditional builtin
// string panic. No user initialization or concurrent/recovery paths exist.
func (c *Compiler) collectTerminalStringPanic() {
	if len(c.pkgs) != 1 || c.stdlibCallAudit != nil {
		return
	}
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] {
			return
		}
		plan := &terminalStringPanicPlan{imports: map[*ast.ImportSpec]bool{}}
		for _, file := range p.Files {
			phys := c.fs.File(file.Pos())
			if phys == nil || strings.HasSuffix(phys.Name(), "_test.go") {
				return
			}
			for _, group := range file.Comments {
				for _, comment := range group.List {
					if strings.HasPrefix(comment.Text, "//go:") {
						return
					}
				}
			}
			for _, im := range file.Imports {
				path, err := strconv.Unquote(im.Path.Value)
				imp := testImportObject(p, im)
				if err != nil || imp == nil || imp.Name() == "_" || imp.Name() == "." ||
					imp.Imported().Path() != path || c.pkgs[path] != nil {
					return
				}
				switch path {
				case "fmt":
					if !c.standardFmtErrors {
						return
					}
				case "os":
					if !c.stockProcessOS {
						return
					}
				case "path/filepath":
					if !c.standardLexicalFilepath {
						return
					}
				default:
					return
				}
				// These authenticated, pinned stock imports may remain used
				// by the Go suffix, without any live call to their APIs.
				plan.imports[im] = true
			}
			for _, decl := range file.Decls {
				switch f := decl.(type) {
				case *ast.GenDecl:
					if f.Tok != token.IMPORT {
						return
					}
				case *ast.FuncDecl:
					if f.Name.Name != "main" || f.Recv != nil || f.Body == nil || plan.main != nil {
						return
					}
					plan.main = f
				default:
					return
				}
			}
		}
		if plan.main == nil || len(plan.main.Body.List) == 0 || len(plan.main.Body.List) > 64 {
			return
		}
		closed := true
		ast.Inspect(plan.main.Body, func(n ast.Node) bool {
			switch a := n.(type) {
			case *ast.DeferStmt, *ast.GoStmt:
				closed = false
			case *ast.Ident:
				if p.Info.Uses[a] == types.Universe.Lookup("recover") {
					closed = false
				}
			}
			return closed
		})
		if !closed {
			return
		}

		var text strings.Builder
		for _, stmt := range plan.main.Body.List {
			if _, empty := stmt.(*ast.EmptyStmt); empty {
				continue
			}
			expr, ok := stmt.(*ast.ExprStmt)
			if !ok {
				return // A branch, label, alias or other prefix can alter reachability.
			}
			call, ok := ast.Unparen(expr.X).(*ast.CallExpr)
			if !ok || call.Ellipsis.IsValid() {
				return
			}
			if id, direct := ast.Unparen(call.Fun).(*ast.Ident); direct && p.Info.Uses[id] == types.Universe.Lookup("panic") {
				if len(call.Args) != 1 {
					return
				}
				arg := ast.Unparen(call.Args[0])
				v := p.Info.Types[arg]
				if v.Value == nil || v.Value.Kind() != constant.String ||
					!types.Identical(types.Default(v.Type), types.Typ[types.String]) {
					return
				}
				msg := constant.StringVal(v.Value)
				if len(msg) > 4096 {
					return
				}
				if c.heapProfileName != "" || !c.literalNumericProfile() {
					c.bad(call.Pos(), "unsupported", terminalStringPanicFeature+" requires pinned Go1.26.3 Linux amd64-v1 with default append profile")
				}
				plan.body = renderTerminalStringPanic(text.String(), msg)
				c.terminalStringPanic = plan
				return // The source after this unconditional transfer is unreachable.
			}
			if !plainPrintlnIdentity(c.standardImportedFunc(p, call)) {
				return
			}
			line, ok := terminalPrintln(p, call, false)
			if !ok {
				return
			}
			text.WriteString(line)
		}
	}
}

func renderTerminalStringPanic(prefix, msg string) string {
	// Same raw runtime.printindented rule as terminalTextPanicRuntime.
	// Qualification deliberately uses GOTRACEBACK=none and writable
	// descriptors. Never decode the Go string as UTF-8.
	message := "panic: " + strings.ReplaceAll(msg, "\n", "\n\t") + "\n"
	return fmt.Sprintf("pub fn g_main() {\n// %s\n#[cfg(not(%s))]\n"+
		"compile_error!(\"%s requires Linux GNU x86_64\");\n%s"+
		"{ use std::io::Write as _; let _ = std::io::stdout().lock().flush(); "+
		"let mut stderr = std::io::stderr().lock(); let _ = stderr.write_all(%s); let _ = stderr.flush(); }\n"+
		"std::process::exit(2);\n}\n", terminalStringPanicFeature, terminalStringPanicTarget,
		terminalStringPanicFeature, prefix, rustByteLiteral(message))
}
