package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// These slots model mutable, address-free builtin bools in one import-free
// executable. They are not an ABI or a package-init or goroutine feature.
func (c *Compiler) planClosedCommandBools(tests string) {
	if tests != "omit" || len(c.pkgs) != 1 || c.stdlibCallAudit != nil {
		return
	}
	for _, p := range c.pkgs {
		e := Emitter{c: c, p: p}
		if !e.standaloneTextErrorGraph() {
			return
		}
		initial := map[*types.Var]bool{}
		hasMain := false
		for _, f := range p.Files {
			if len(f.Imports) != 0 {
				return
			}
			for _, d := range f.Decls {
				if fn, ok := d.(*ast.FuncDecl); ok {
					if fn.Body == nil || fn.Recv == nil && fn.Name.Name == "init" {
						return
					}
					hasMain = hasMain || fn.Recv == nil && fn.Name.Name == "main"
				}
				g, ok := d.(*ast.GenDecl)
				if !ok || g.Tok != token.VAR {
					continue
				}
				for _, raw := range g.Specs {
					s := raw.(*ast.ValueSpec)
					if len(s.Names) != 1 || len(s.Values) > 1 {
						return
					}
					v, ok := p.Info.Defs[s.Names[0]].(*types.Var)
					if !ok || v.Name() == "_" || v.Exported() || types.Unalias(v.Type()) != types.Typ[types.Bool] {
						return
					}
					initial[v] = false
					if len(s.Values) != 0 {
						value := p.Info.Types[ast.Unparen(s.Values[0])].Value
						if value == nil || value.Kind() != constant.Bool {
							return
						}
						initial[v] = constant.BoolVal(value)
					}
				}
			}
		}
		if !hasMain || len(initial) == 0 {
			return
		}
		known := func(v *types.Var) bool { _, ok := initial[v]; return ok }
		safe, writes := true, 0
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if !safe {
					return false
				}
				switch x := n.(type) {
				case *ast.FuncLit, *ast.GoStmt, *ast.SendStmt, *ast.SelectStmt, *ast.ChanType:
					safe = false
				case *ast.UnaryExpr:
					safe = x.Op != token.ARROW && (x.Op != token.AND || !known(e.globalVar(x.X)))
				case *ast.AssignStmt:
					for _, lhs := range x.Lhs {
						if !known(e.globalVar(lhs)) {
							continue
						}
						_, bare := ast.Unparen(lhs).(*ast.Ident)
						safe = safe && bare && x.Tok == token.ASSIGN && len(x.Lhs) == 1 && len(x.Rhs) == 1
						writes++
					}
				}
				return safe
			})
		}
		if safe && writes != 0 {
			c.closedCommandBools = initial
			// The whole-command proof above forbids any defer or recover.
			// Permit exact printable constant strings through the existing
			// terminal transport, without admitting arbitrary Rust panics.
			c.collectClosedBoolStringPanics(p)
			for _, f := range p.Files {
				e.checkPackageStateSiblingOrder(f, known, "unsupported")
				e.checkScopedArithmetic(f, "mutable bool commands require ")
			}
		}
	}
}

func (c *Compiler) collectClosedBoolStringPanics(p *Package) {
	for _, file := range p.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || !ordinaryPackageInitStringPanic(p.Info, call) {
				return true
			}
			v := p.Info.Types[ast.Unparen(call.Args[0])].Value
			if v == nil || v.Kind() != constant.String {
				return true
			}
			payload := constant.StringVal(v)
			for _, b := range []byte(payload) {
				if b != '\n' && (b < 0x20 || b > 0x7e) {
					return true
				}
			}
			if c.closedBoolStringPanics == nil {
				if c.heapProfileName != "" || !c.literalNumericProfile() {
					return false
				}
				c.closedBoolStringPanics = make(map[*ast.CallExpr]string)
			}
			c.closedBoolStringPanics[call] = payload
			return true
		})
	}
}

func (c *Compiler) closedCommandBool(v *types.Var) bool {
	_, ok := c.closedCommandBools[v]
	return ok
}

func (e Emitter) closedCommandBoolDecl(v *types.Var) (string, string) {
	leaf := "_rg_command_bool_" + name(v.Name())
	return fmt.Sprintf("std::thread_local! { pub(crate) static %s: std::cell::Cell<bool> = const { std::cell::Cell::new(%t) }; }\n",
		leaf, e.c.closedCommandBools[v]), leaf + " as " + name(v.Name())
}

func (e Emitter) closedCommandBoolAssignment(n *ast.AssignStmt) string {
	if len(n.Lhs) != 1 || len(n.Rhs) != 1 || n.Tok != token.ASSIGN {
		return ""
	}
	v := e.globalVar(n.Lhs[0])
	if !e.c.closedCommandBool(v) {
		return ""
	}
	// Keep the RHS's complete effects before the write.
	return "{ let _rg_command_bool_rhs = " + e.eval(n.Rhs[0], v.Type()) + ";\n" +
		e.object(v, v.Name()) + ".with(|_rg_slot| _rg_slot.set(_rg_command_bool_rhs)); }\n"
}
