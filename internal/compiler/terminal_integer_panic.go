package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strconv"
)

const terminalIntegerPanicFeature = "closed terminal builtin constant-int panic"

// Use the existing terminal panic message boundary only when no Go source
// can unwind or recover the integer payload. Confine this first admission
// to import-free executables; it does not reinterpret a recoverable Go panic
// as text, and it never drops any Go statement.
func (c *Compiler) collectTerminalIntegerPanics() {
	if len(c.pkgs) != 1 || c.stdlibCallAudit != nil {
		return
	}
	for _, p := range c.pkgs {
		e := Emitter{c: c, p: p}
		if !e.standaloneTextErrorGraph() {
			return
		}
		hasMain := false
		for _, file := range p.Files {
			if len(file.Imports) != 0 {
				return
			}
			for _, raw := range file.Decls {
				if f, ok := raw.(*ast.FuncDecl); ok && f.Recv == nil && f.Name.Name == "main" && f.Body != nil {
					hasMain = true
				}
			}
		}
		if !hasMain {
			return
		}

		var sites map[*ast.CallExpr]string
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				f, ok := raw.(*ast.FuncDecl)
				if !ok || f.Body == nil || f.Recv != nil || f.Type.TypeParams != nil || f.Name.Name == "init" {
					continue
				}
				ast.Inspect(f.Body, func(n ast.Node) bool {
					switch x := n.(type) {
					case *ast.FuncLit:
						return false
					case *ast.ExprStmt:
						call, ok := ast.Unparen(x.X).(*ast.CallExpr)
						if !ok || !e.recoverBuiltin(call, "panic", 1) {
							return true
						}
						arg := p.Info.Types[ast.Unparen(call.Args[0])]
						if arg.Type == nil || arg.Value == nil || arg.Value.Kind() != constant.Int ||
							!types.Identical(types.Default(types.Unalias(arg.Type)), types.Typ[types.Int]) {
							return true
						}
						if number, ok := constant.Int64Val(arg.Value); ok {
							if sites == nil {
								sites = make(map[*ast.CallExpr]string)
							}
							sites[call] = strconv.FormatInt(number, 10)
						}
					}
					return true
				})
			}
		}
		if len(sites) == 0 {
			return
		}
		// Every builtin panic in this command must have the same proved
		// terminal boundary. Otherwise a mixed graph can reach the ordinary
		// Rust fallback (different exit status and panic formatting).
		for _, file := range p.Files {
			mixed := false
			ast.Inspect(file, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok && e.recoverBuiltin(call, "panic", 1) {
					if _, proved := sites[call]; !proved {
						mixed = true
					}
				}
				return !mixed
			})
			if mixed {
				return
			}
		}
		if c.heapProfileName != "" || !c.literalNumericProfile() {
			// Leave the sites on the existing unsupported builtin path
			// outside the exact pinned terminal-format profile.
			return
		}
		c.terminalIntegerPanicSites = sites
	}
}

func (e Emitter) terminalIntegerPanic(call *ast.CallExpr) string {
	message, ok := e.c.terminalIntegerPanicSites[call]
	if p := e.c.sealedNominal; p != nil {
		message, ok = p.panics[call]
	}
	if !ok {
		return e.closedBoxPanic(call)
	}
	if !e.production() || e.example || e.genericName != "" {
		e.reject(call, terminalIntegerPanicFeature+" requires an ordinary production command site")
	}
	e.c.usesTerminalTextPanic = true
	// The existing private runtime formats a terminal diagnostic under the
	// same no-Go-recover proof. An exact typed constant has no effects to move.
	return "crate::go_terminal_text_panic::raise(" + rustByteLiteral(message) + ")"
}
