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

// The private slots admit commands that formerly could not emit any Rust.
// Do not inherit unchecked Rust runtime traps from unrelated lowerings.
func (e Emitter) checkDefaultIntPackageOperands(body *ast.BlockStmt) {
	if len(e.c.defaultIntPackageSlots) == 0 {
		return
	}
	info := e.p.Info
	const prefix = "plain int package slots require "
	var stackCells int64
	ast.Inspect(body, func(n ast.Node) bool {
		if x, ok := n.(ast.Expr); ok {
			e.checkScopedArrayStackCells(x, prefix, &stackCells)
		}
		e.checkScopedArithmeticOperand(n, prefix)
		switch x := n.(type) {
		case *ast.IndexExpr:
			if !defaultIntPackageStaticIndex(info, x) {
				e.reject(x, prefix+"a statically bounded array or constant-string index")
			}
		case *ast.SliceExpr:
			e.reject(x, prefix+"no slicing")
		case *ast.TypeAssertExpr:
			e.reject(x, prefix+"no type assertions")
		case *ast.StarExpr:
			if !info.Types[x].IsType() {
				e.reject(x, prefix+"no pointer dereference")
			}
		case *ast.SelectorExpr:
			if sel := info.Selections[x]; sel != nil && sel.Indirect() {
				e.reject(x, prefix+"no implicit pointer dereference")
			}
		case *ast.CallExpr:
			f := ast.Unparen(x.Fun)
			if info.Types[f].IsType() {
				// Do not inherit length-dependent slice-to-array or
				// slice-to-array-pointer conversions.
				if _, ok := types.Unalias(info.TypeOf(x)).Underlying().(*types.Basic); !ok {
					e.reject(x, prefix+"scalar conversions")
				}
				break
			}
			id, ok := f.(*ast.Ident)
			if !ok {
				e.reject(x, prefix+"direct function calls")
				break
			}
			switch obj := info.Uses[id].(type) {
			case *types.Func:
				// Includes a local package function named len; never
				// recognize a builtin by spelling.
			case *types.Builtin:
				if x.Fun != f && obj.Name() != "print" {
					e.reject(x, prefix+"unparenthesized builtin calls")
				}
				switch obj.Name() {
				case "print", "println", "panic", "cap", "len":
				default:
					e.reject(x, prefix+"supported scalar builtins")
				}
			default:
				e.reject(x, prefix+"direct function calls")
			}
		}
		return true
	})
}

func defaultIntPackageStaticIndex(info *types.Info, x *ast.IndexExpr) bool {
	v := info.Types[ast.Unparen(x.Index)].Value
	if v == nil {
		return false
	}
	i, exact := constant.Int64Val(constant.ToInt(v))
	if !exact || i < 0 {
		return false
	}
	if t := info.TypeOf(x.X); t != nil {
		if a, ok := types.Unalias(t).Underlying().(*types.Array); ok {
			return i < a.Len()
		}
	}
	s := info.Types[ast.Unparen(x.X)].Value
	return s != nil && s.Kind() == constant.String && i < int64(len(constant.StringVal(s)))
}

// Admission profiles that unlock executable code must not expose unchecked
// Rust traps on Go integer divisors and shift counts. The profile supplies its
// own lifetime and decides independently which non-arithmetic traps to admit.
func (e Emitter) checkScopedArithmetic(body ast.Node, prefix string) {
	skip := map[ast.Node]bool{}
	ast.Inspect(body, func(n ast.Node) bool {
		if skip[n] {
			return false
		}
		e.markScopedRuntimeSkippedChildren(skip, n, true)
		if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
			return false
		}
		e.checkScopedArithmeticOperand(n, prefix)
		return true
	})
}

func (e Emitter) checkScopedArithmeticOperand(n ast.Node, prefix string) {
	switch x := n.(type) {
	case *ast.BinaryExpr:
		switch x.Op {
		case token.QUO, token.REM:
			e.checkScopedIntegerDivisor(x, x.Y, prefix)
		case token.SHL, token.SHR:
			e.checkScopedShiftCount(x.Y, prefix)
		}
	case *ast.AssignStmt:
		switch x.Tok {
		case token.QUO_ASSIGN, token.REM_ASSIGN:
			e.checkScopedIntegerDivisor(x.Lhs[0], x.Rhs[0], prefix)
		case token.SHL_ASSIGN, token.SHR_ASSIGN:
			e.checkScopedShiftCount(x.Rhs[0], prefix)
		}
	}
}

func (e Emitter) checkScopedIntegerDivisor(target, divisor ast.Expr, prefix string) {
	t := e.p.Info.TypeOf(target)
	if t == nil {
		e.reject(divisor, prefix+"typed arithmetic")
	}
	b, ok := types.Unalias(t).Underlying().(*types.Basic)
	if !ok || b.Info()&types.IsInteger == 0 {
		return
	}
	v := e.p.Info.Types[ast.Unparen(divisor)].Value
	if v == nil || constant.ToInt(v).Kind() != constant.Int || constant.Sign(v) == 0 {
		e.reject(divisor, prefix+"a proved nonzero integer divisor")
	}
}

func (e Emitter) checkScopedShiftCount(count ast.Expr, prefix string) {
	tv := e.p.Info.Types[ast.Unparen(count)]
	if tv.Value != nil {
		if v := constant.ToInt(tv.Value); v.Kind() == constant.Int && constant.Sign(v) >= 0 {
			return
		}
	}
	if tv.Type != nil {
		if b, ok := types.Unalias(tv.Type).Underlying().(*types.Basic); ok && b.Info()&types.IsUnsigned != 0 {
			return
		}
	}
	e.reject(count, prefix+"a proved nonnegative shift count")
}
