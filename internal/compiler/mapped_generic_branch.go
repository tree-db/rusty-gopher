package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// A single application of the same synchronous mapper to the selected input.
// Typed declaration/body, not package or function names, establish both results.
type mappedBranch struct{ cond, fn, yes, no int }

func mappedBranchDecl(p *Package, f *ast.FuncDecl, sig *types.Signature) *mappedBranch {
	if !ast.IsExported(f.Name.Name) || f.Recv != nil || f.Body == nil || sig.Variadic() || sig.TypeParams().Len() != 2 || sig.Params().Len() != 4 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" {
		return nil
	}
	t, r := sig.TypeParams().At(0), sig.TypeParams().At(1)
	anyt := types.Universe.Lookup("any").Type()
	if !types.Identical(t.Constraint(), anyt) || !types.Identical(r.Constraint(), anyt) || sig.Results().At(0).Type() != r {
		return nil
	}
	b := &mappedBranch{cond: -1, fn: -1}
	pos := map[types.Object]int{}
	vals := 0
	for i := 0; i < 4; i++ {
		v := sig.Params().At(i)
		pos[v] = i
		switch typ := v.Type(); {
		case types.Identical(typ, types.Typ[types.Bool]):
			if b.cond != -1 {
				return nil
			}
			b.cond = i
		case typ == t:
			vals++
		default:
			s, ok := typ.(*types.Signature)
			if !ok || s.Variadic() || s.Params().Len() != 1 || s.Params().At(0).Type() != t || s.Results().Len() != 1 || s.Results().At(0).Type() != r || b.fn != -1 {
				return nil
			}
			b.fn = i
		}
	}
	if vals != 2 || b.cond < 0 || b.fn < 0 || len(f.Body.List) == 0 {
		return nil
	}
	iff, ok := f.Body.List[0].(*ast.IfStmt)
	if !ok || iff.Init != nil || len(iff.Body.List) != 1 {
		return nil
	}
	obj := func(x ast.Expr) types.Object {
		if id, ok := ast.Unparen(x).(*ast.Ident); ok {
			return p.Info.Uses[id]
		}
		return nil
	}
	if obj(iff.Cond) != sig.Params().At(b.cond) {
		return nil
	}
	pick := func(s ast.Stmt) int {
		ret, ok := s.(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			return -1
		}
		call, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() || obj(call.Fun) != sig.Params().At(b.fn) {
			return -1
		}
		i, ok := pos[obj(call.Args[0])]
		if !ok || sig.Params().At(i).Type() != t {
			return -1
		}
		return i
	}
	b.yes = pick(iff.Body.List[0])
	if iff.Else == nil {
		if len(f.Body.List) != 2 {
			return nil
		}
		b.no = pick(f.Body.List[1])
	} else {
		bb, ok := iff.Else.(*ast.BlockStmt)
		if !ok || len(bb.List) != 1 || len(f.Body.List) != 1 {
			return nil
		}
		b.no = pick(bb.List[0])
	}
	if b.yes < 0 || b.no < 0 {
		return nil
	}
	return b
}

func (b *mappedBranch) rust(f *ast.FuncDecl) string {
	args := make([]string, 4)
	for j := range args {
		t := "T"
		if j == b.cond {
			t = "bool"
		} else if j == b.fn {
			t = "impl FnOnce(T) -> R"
		}
		args[j] = fmt.Sprintf("x%d: %s", j, t)
	}
	return fmt.Sprintf("pub fn %s<T,R>(%s) -> R { x%d(if x%d { x%d } else { x%d }) }\n", name(f.Name.Name), strings.Join(args, ", "), b.fn, b.cond, b.yes, b.no)
}
func (c *Compiler) bindMappedBranch(call *ast.CallExpr, id *ast.Ident, d *genericDecl, ins types.Instance) {
	sig, ok := ins.Type.(*types.Signature)
	if !ok || ins.TypeArgs.Len() != 2 || !genericScalar(types.Unalias(ins.TypeArgs.At(0))) || !genericScalar(types.Unalias(ins.TypeArgs.At(1))) || len(call.Args) != 4 || call.Ellipsis.IsValid() {
		c.bad(id.Pos(), "unsupported", "mapped generic selector requires two concrete scalar types and four direct arguments")
	}
	c.genericCalls[call] = &genericSpec{Package: d.pkg.ImportPath, Symbol: name(d.node.Name.Name), signature: sig, branch: d.branch}
}
func (e Emitter) emitMappedBranch(n *ast.CallExpr, s *genericSpec) string {
	// The Go producer admits only constants and direct scalar variable reads.
	// In particular, the selected call cannot reorder values across a sibling
	// call, trap, or mutation. The exported native Rust function has no such ABI limitation.
	args := make([]string, len(n.Args))
	for j, x := range n.Args {
		if j != s.branch.mapped.fn {
			if e.p.Info.Types[x].Value == nil {
				var val *types.Var
				if id, ok := ast.Unparen(x).(*ast.Ident); ok {
					val, _ = e.p.Info.Uses[id].(*types.Var)
				}
				if val == nil {
					e.reject(x, "mapped selector expects constants or direct scalar values; nontrivial eager operands are not supported")
				}
			}
			args[j] = e.eval(x, s.signature.Params().At(j).Type())
			continue
		}
		var id *ast.Ident
		switch v := ast.Unparen(x).(type) {
		case *ast.Ident:
			id = v
		case *ast.SelectorExpr:
			if e.p.Info.Selections[v] == nil {
				id = v.Sel
			}
		}
		var fn *types.Func
		if id != nil {
			fn, _ = e.p.Info.Uses[id].(*types.Func)
		}
		if fn == nil || fn.Pkg() == nil || fn.Parent() != fn.Pkg().Scope() || e.c.pkgs[fn.Pkg().Path()] == nil || !types.Identical(fn.Type(), s.signature.Params().At(j).Type()) {
			e.reject(x, "mapped selector needs a compiled named unary function; mutable function values and closures are not supported")
		}
		args[j] = e.object(fn, fn.Name())
	}
	return "crate::" + packageName(s.Package) + "::" + s.Symbol + "(" + strings.Join(args, ", ") + ")"
}
