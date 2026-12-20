package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

func directVoidFunctionLiteral(call *ast.CallExpr) *ast.FuncLit {
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil
	}
	lit, _ := ast.Unparen(call.Fun).(*ast.FuncLit)
	if lit == nil || len(lit.Type.Params.List) != 0 || lit.Type.Results != nil || lit.Body == nil {
		return nil
	}
	return lit
}

// A nonescaping zero-argument/zero-result literal with no nonlocal exits can
// reuse the enclosing scalar bindings for the duration of one lexical block.
// Unlike a stored closure, there is no lifetime beyond this statement.
func (e Emitter) immediateScalarVoidStatement(stmt *ast.ExprStmt) string {
	call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
	lit := directVoidFunctionLiteral(call)
	if lit == nil {
		return ""
	}
	if !e.production() || e.genericName != "" {
		e.reject(lit, "immediate scalar closure requires ordinary production code")
	}
	if n, detail := e.immediateScalarVoidIssue(lit); n != nil {
		e.reject(n, detail)
	}
	e.checkScopedRuntimeOperands(lit.Body, "immediate scalar closures require ", true)
	e.checkImmediateScalarContinuation(stmt, lit)
	return "{\n" + e.seq(lit.Body.List, nil) + "}\n"
}

func (e Emitter) immediateScalarVoidIssue(lit *ast.FuncLit) (ast.Node, string) {
	var invalid ast.Node
	var detail string
	reject := func(n ast.Node, why string) { invalid, detail = n, why }
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if invalid != nil {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.ReturnStmt, *ast.DeferStmt, *ast.GoStmt, *ast.LabeledStmt:
			reject(x, "immediate scalar closure requires a simple local body")
		case *ast.UnaryExpr:
			if x.Op == token.AND || x.Op == token.ARROW {
				reject(x, "immediate scalar closure does not admit address-taking or channel receive")
			}
		case *ast.BranchStmt:
			if x.Label != nil {
				reject(x, "immediate scalar closure does not admit labeled branches")
			}
		case *ast.CallExpr:
			if e.recoverBuiltin(x, "panic", 1) {
				_, numeric := e.c.terminalIntegerPanicSites[x]
				text := e.c.terminalTextPanicSites[x] != nil && !e.c.unprovedTextPanicSites[x]
				_, closureText := e.c.immediateScalarStringPanics[x]
				if !numeric && !text && !closureText {
					reject(x, "immediate scalar closure panic requires a proved terminal lowering")
				}
			}
		case *ast.Ident:
			obj := e.p.Info.Uses[x]
			if obj == types.Universe.Lookup("recover") {
				reject(x, "immediate scalar closure does not admit recover")
			}
			v, ok := obj.(*types.Var)
			if !ok || v.IsField() || v.Pos() >= lit.Pos() && v.Pos() < lit.End() {
				return true
			}
			b, ok := types.Unalias(v.Type()).(*types.Basic)
			if !ok || b.Info()&(types.IsBoolean|types.IsInteger|types.IsString) == 0 ||
				v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == e.p.Type.Scope() || e.slots[v] {
				reject(x, "immediate scalar closure requires a non-addressed enclosing local scalar")
			}
		}
		return true
	})
	return invalid, detail
}

// Ordinary callers can reach closure effects through other functions or
// files. Select the sibling order fence before rendering any function.
func (c *Compiler) collectImmediateScalarVoidOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		if !e.production() {
			continue
		}
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				f, ok := raw.(*ast.FuncDecl)
				if !ok || f.Body == nil || f.Type.TypeParams != nil {
					continue
				}
				obj, ok := p.Info.Defs[f.Name].(*types.Func)
				if !ok || obj.Type().(*types.Signature).RecvTypeParams().Len() != 0 {
					continue
				}
				ast.Inspect(f.Body, func(n ast.Node) bool {
					if c.immediateScalarVoidOrder {
						return false
					}
					// Other supported emitters can execute an inline literal
					// with child.seq (for example, a sort.Search predicate).
					// Discover the same typed statement there without admitting
					// any previously unsupported closure by itself.
					stmt, ok := n.(*ast.ExprStmt)
					if !ok {
						return true
					}
					call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
					if lit := directVoidFunctionLiteral(call); lit != nil {
						if bad, _ := e.immediateScalarVoidIssue(lit); bad == nil {
							// The emitter repeats the proof with address-slot
							// information before emitting the lexical block.
							c.immediateScalarVoidOrder = true
						}
					}
					return !c.immediateScalarVoidOrder
				})
				if c.immediateScalarVoidOrder {
					return
				}
			}
		}
	}
}

// A stock closure1 assertion contains panic even though it is not reached.
// Keep the statement and lower it as a terminal panic, not as Rust panic!.
// This path only accepts constant printable strings with a closed command
// that cannot unwind through a defer or recover or reach an unproved panic.
func (c *Compiler) collectImmediateScalarStringPanics() {
	if len(c.pkgs) != 1 || c.stdlibCallAudit != nil || c.heapProfileName != "" {
		return
	}
	for _, p := range c.pkgs {
		e := Emitter{c: c, p: p}
		if !e.standaloneTextErrorGraph() {
			return
		}
		sites := map[*ast.CallExpr]string{}
		main := false
		for _, file := range p.Files {
			if len(file.Imports) != 0 {
				return
			}
			for _, raw := range file.Decls {
				f, ok := raw.(*ast.FuncDecl)
				if !ok || f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || f.Name.Name == "init" {
					continue
				}
				main = main || f.Name.Name == "main"
				ast.Inspect(f.Body, func(n ast.Node) bool {
					if _, nested := n.(*ast.FuncLit); nested {
						return false
					}
					stmt, ok := n.(*ast.ExprStmt)
					if !ok {
						return true
					}
					call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
					lit := directVoidFunctionLiteral(call)
					if lit == nil {
						return true
					}
					ast.Inspect(lit.Body, func(n ast.Node) bool {
						if _, nested := n.(*ast.FuncLit); nested {
							return false
						}
						stmt, ok := n.(*ast.ExprStmt)
						if !ok {
							return true
						}
						q, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
						if !ok || !e.recoverBuiltin(q, "panic", 1) {
							return true
						}
						arg := p.Info.Types[ast.Unparen(q.Args[0])]
						if arg.Type == nil || arg.Value == nil || arg.Value.Kind() != constant.String ||
							!types.Identical(types.Default(types.Unalias(arg.Type)), types.Typ[types.String]) {
							return true
						}
						v := constant.StringVal(arg.Value)
						for i := 0; i < len(v); i++ {
							if v[i] < 0x20 || v[i] > 0x7e {
								return true
							}
						}
						sites[q] = v
						return true
					})
					return true
				})
			}
		}
		if !main || len(sites) == 0 || !c.literalNumericProfile() {
			return
		}
		for _, file := range p.Files {
			unproved := false
			ast.Inspect(file, func(n ast.Node) bool {
				if q, ok := n.(*ast.CallExpr); ok && e.recoverBuiltin(q, "panic", 1) {
					_, printable := sites[q]
					_, numeric := c.terminalIntegerPanicSites[q]
					// ast.Inspect still visits siblings after a false return.
					unproved = unproved || (!printable && !numeric && c.terminalTextPanicSites[q] == nil)
				}
				return !unproved
			})
			if unproved {
				return
			}
		}
		c.immediateScalarStringPanics = sites
	}
}

func (e Emitter) immediateScalarStringPanic(n *ast.CallExpr) string {
	v, ok := e.c.immediateScalarStringPanics[n]
	if !ok {
		return ""
	}
	if !e.production() || e.example || e.genericName != "" {
		e.reject(n, "immediate scalar closure panic requires an ordinary production command site")
	}
	e.c.usesTerminalTextPanic = true
	return "crate::go_terminal_text_panic::raise(" + rustByteLiteral(v) + ")"
}
