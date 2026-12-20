package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A closed normal command can use zeroed, private int slots without claiming
// general package initialization, shared globals, or mutable package state
// across threads. Recognize the entire source graph before selecting TLS.
func (c *Compiler) planDefaultIntPackageSwaps() {
	if len(c.pkgs) != 1 || c.stdlibCallAudit != nil || c.heapProfileName != "" || !c.literalNumericProfile() {
		return
	}
	for _, p := range c.pkgs {
		e := Emitter{c: c, p: p}
		if !e.standaloneTextErrorGraph() || p.Type.Scope().Lookup("main") == nil || len(p.Info.InitOrder) != 0 {
			return
		}
		globals := map[*types.Var]bool{}
		panics := map[*ast.CallExpr]string{}
		for _, file := range p.Files {
			if len(file.Imports) != 0 {
				return
			}
			for _, raw := range file.Decls {
				switch d := raw.(type) {
				case *ast.FuncDecl:
					if d.Name.Name == "init" || d.Body == nil || d.Recv != nil || d.Type.TypeParams != nil {
						return
					}
				case *ast.GenDecl:
					if d.Tok == token.CONST {
						continue
					}
					if d.Tok != token.VAR {
						return
					}
					for _, raw := range d.Specs {
						spec := raw.(*ast.ValueSpec)
						if len(spec.Values) != 0 {
							return
						}
						for _, id := range spec.Names {
							v, ok := p.Info.Defs[id].(*types.Var)
							if id.Name == "_" || ast.IsExported(id.Name) || !ok || v.Parent() != p.Type.Scope() ||
								!types.Identical(v.Type(), types.Typ[types.Int]) {
								return
							}
							globals[v] = true
						}
					}
				default:
					return
				}
			}
		}
		if len(globals) == 0 {
			return
		}
		tuple, supported := false, true
		for _, file := range p.Files {
			ast.Inspect(file, func(node ast.Node) bool {
				if !supported {
					return false
				}
				switch x := node.(type) {
				case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.ChanType, *ast.SelectStmt, *ast.SendStmt:
					supported = false
				case *ast.UnaryExpr:
					supported = x.Op != token.AND && x.Op != token.ARROW
				case *ast.IncDecStmt:
					supported = !globals[e.globalVar(x.X)]
				case *ast.RangeStmt:
					supported = !globals[e.globalVar(x.Key)] && !globals[e.globalVar(x.Value)]
				case *ast.AssignStmt:
					n := 0
					for _, lhs := range x.Lhs {
						if globals[e.globalVar(lhs)] {
							n++
						}
					}
					if n != 0 {
						supported = x.Tok == token.ASSIGN && n == len(x.Lhs) && (len(x.Rhs) == n || len(x.Rhs) == 1)
						tuple = tuple || supported && n > 1
					}
				case *ast.CallExpr:
					if !e.recoverBuiltin(x, "panic", 1) {
						break
					}
					value := p.Info.Types[ast.Unparen(x.Args[0])].Value
					if !ordinaryPackageInitStringPanic(p.Info, x) || value == nil || value.Kind() != constant.String {
						supported = false
						break
					}
					msg := constant.StringVal(value)
					for i := 0; i < len(msg); i++ {
						if msg[i] != '\n' && (msg[i] < 0x20 || msg[i] > 0x7e) {
							supported = false
							break
						}
					}
					// The shared terminal runtime formats newlines.
					panics[x] = msg
				}
				return supported
			})
		}
		if !supported || !tuple {
			return
		}
		c.defaultIntPackageSlots, c.defaultIntPackagePanics = globals, panics
		for _, file := range p.Files {
			e.checkPackageStateSiblingOrder(file, func(v *types.Var) bool { return globals[v] }, "unsupported")
		}
	}
}

func (e Emitter) defaultIntPackageAssignment(n *ast.AssignStmt) string {
	if len(e.c.defaultIntPackageSlots) == 0 {
		return ""
	}
	var dest []*types.Var
	for _, lhs := range n.Lhs {
		v := e.globalVar(lhs)
		if !e.c.defaultIntPackageSlots[v] {
			return ""
		}
		dest = append(dest, v)
	}
	if len(dest) == 0 {
		return ""
	}
	if n.Tok != token.ASSIGN {
		e.reject(n, "plain int package slots require ordinary assignment")
	}
	if len(dest) == 1 {
		return "{ let _rg_pkg_rhs = " + e.eval(n.Rhs[0], dest[0].Type()) + ";\n" +
			e.closedInitStore(dest[0], "_rg_pkg_rhs") + "}\n"
	}
	names, typesOf := make([]string, len(dest)), make([]types.Type, len(dest))
	for i, v := range dest {
		names[i], typesOf[i] = fmt.Sprintf("_rg_pkg_rhs_%d", i), v.Type()
	}
	var rhs string
	if len(n.Rhs) == 1 {
		rhs = e.eval(n.Rhs[0], nil)
	} else {
		rhs = e.tupleValues(n.Rhs, typesOf, n)
	}
	var out strings.Builder
	fmt.Fprintf(&out, "{ let (%s) = %s;\n", strings.Join(names, ", "), rhs)
	// Go evaluates all RHS before the first store; the stores then run in
	// source order. A repeated destination deliberately keeps the last value.
	for i, v := range dest {
		out.WriteString(e.closedInitStore(v, names[i]))
	}
	out.WriteString("}\n")
	return out.String()
}

// This new whole-command admission cannot inherit Rust's process status
// for a possible zero integer divisor. Accept only an exact typed Go
// constant known to be nonzero; ordinary signed overflow behavior remains
// handled by wrapping_div/wrapping_rem. Keep the guard local to this lane.
func (e Emitter) checkDefaultIntPackageDivisors(body *ast.BlockStmt) {
	if len(e.c.defaultIntPackageSlots) == 0 {
		return
	}
	info := e.p.Info
	ast.Inspect(body, func(n ast.Node) bool {
		var target, divisor ast.Expr
		switch x := n.(type) {
		case *ast.BinaryExpr:
			if x.Op == token.QUO || x.Op == token.REM {
				target, divisor = x, x.Y
			}
		case *ast.AssignStmt:
			if x.Tok == token.QUO_ASSIGN || x.Tok == token.REM_ASSIGN {
				target, divisor = x.Lhs[0], x.Rhs[0]
			}
		}
		if divisor == nil {
			return true
		}
		t := info.TypeOf(target)
		if t == nil {
			e.reject(divisor, "plain int package slots require typed arithmetic")
		}
		b, ok := types.Unalias(t).Underlying().(*types.Basic)
		if !ok || b.Info()&types.IsInteger == 0 {
			return true
		}
		v := info.Types[ast.Unparen(divisor)].Value
		if v == nil || constant.ToInt(v).Kind() != constant.Int || constant.Sign(v) == 0 {
			e.reject(divisor, "plain int package slots require a proved nonzero integer divisor")
		}
		return true
	})
}
