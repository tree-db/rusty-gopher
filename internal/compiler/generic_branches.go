package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// A typed, parametric selector (not a name-based library adapter).
// It picks a value or invokes a zero-argument thunk once. Nothing escapes.
// The formals can be reordered and the two branches may use the same one.
type branchGeneric struct {
	mapped        *mappedBranch
	kinds         [3]byte // b=bool, v=T, f=func()T
	cond, yes, no int
}

func branchGenericDecl(p *Package, f *ast.FuncDecl, sig *types.Signature) *branchGeneric {
	if mapped := mappedBranchDecl(p, f, sig); mapped != nil {
		return &branchGeneric{mapped: mapped}
	}
	if !ast.IsExported(f.Name.Name) || f.Recv != nil || sig.Variadic() || sig.TypeParams().Len() != 1 || sig.Params().Len() != 3 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" {
		return nil
	}
	t := sig.TypeParams().At(0)
	if !types.Identical(t.Constraint(), types.Universe.Lookup("any").Type()) || sig.Results().At(0).Type() != t {
		return nil
	}
	b := &branchGeneric{cond: -1}
	positions := map[types.Object]int{}
	for i := range b.kinds {
		v := sig.Params().At(i)
		positions[v] = i
		switch typ := v.Type(); {
		case types.Identical(typ, types.Typ[types.Bool]):
			if b.cond >= 0 {
				return nil
			}
			b.cond = i
			b.kinds[i] = 'b'
		case typ == t:
			b.kinds[i] = 'v'
		default:
			fs, ok := typ.(*types.Signature)
			if !ok || fs.Variadic() || fs.Params().Len() != 0 || fs.Results().Len() != 1 || fs.Results().At(0).Type() != t {
				return nil
			}
			b.kinds[i] = 'f'
		}
	}
	if b.cond < 0 || len(f.Body.List) == 0 {
		return nil
	}
	branch, ok := f.Body.List[0].(*ast.IfStmt)
	if !ok || branch.Init != nil || len(branch.Body.List) != 1 {
		return nil
	}
	id, ok := ast.Unparen(branch.Cond).(*ast.Ident)
	if !ok || p.Info.Uses[id] != sig.Params().At(b.cond) {
		return nil
	}
	which := func(stmt ast.Stmt) int {
		r, ok := stmt.(*ast.ReturnStmt)
		if !ok || len(r.Results) != 1 {
			return -1
		}
		x := ast.Unparen(r.Results[0])
		k := byte('v')
		if c, ok := x.(*ast.CallExpr); ok {
			if len(c.Args) != 0 || c.Ellipsis.IsValid() {
				return -1
			}
			x = ast.Unparen(c.Fun)
			k = 'f'
		}
		id, ok := x.(*ast.Ident)
		if !ok {
			return -1
		}
		i, ok := positions[p.Info.Uses[id]]
		if !ok || b.kinds[i] != k {
			return -1
		}
		return i
	}
	b.yes = which(branch.Body.List[0])
	if branch.Else == nil {
		if len(f.Body.List) != 2 {
			return nil
		}
		b.no = which(f.Body.List[1])
	} else {
		bb, ok := branch.Else.(*ast.BlockStmt)
		if !ok || len(bb.List) != 1 || len(f.Body.List) != 1 {
			return nil
		}
		b.no = which(bb.List[0])
	}
	if b.yes < 0 || b.no < 0 {
		return nil
	}
	return b
}

func (b *branchGeneric) rust(f *ast.FuncDecl) string {
	if b.mapped != nil {
		return b.mapped.rust(f)
	}
	args := make([]string, 3)
	for i, k := range b.kinds {
		typ := "T"
		if k == 'b' {
			typ = "bool"
		} else if k == 'f' {
			typ = "impl FnOnce() -> T"
		}
		args[i] = fmt.Sprintf("x%d: %s", i, typ)
	}
	val := func(i int) string {
		s := fmt.Sprintf("x%d", i)
		if b.kinds[i] == 'f' {
			s += "()"
		}
		return s
	}
	return fmt.Sprintf("pub fn %s<T>(%s) -> T { if x%d { %s } else { %s } }\n", name(f.Name.Name), strings.Join(args, ", "), b.cond, val(b.yes), val(b.no))
}

func (c *Compiler) bindBranch(call *ast.CallExpr, id *ast.Ident, d *genericDecl, ins types.Instance) {
	if d.branch.mapped != nil {
		c.bindMappedBranch(call, id, d, ins)
		return
	}
	sig, ok := ins.Type.(*types.Signature)
	if !ok || ins.TypeArgs.Len() != 1 || !genericScalar(types.Unalias(ins.TypeArgs.At(0))) || len(call.Args) != 3 || call.Ellipsis.IsValid() {
		c.bad(id.Pos(), "unsupported", "generic selector requires one admitted concrete scalar type and three direct arguments")
	}
	c.genericCalls[call] = &genericSpec{Package: d.pkg.ImportPath, Symbol: name(d.node.Name.Name), signature: sig, branch: d.branch}
}

// Function identifiers must refer to an included package declaration; reject
// function variables (including nil) and closures whose evaluation or capture
// semantics cannot be certified by this profile.
func (e Emitter) branchNamedFn(x ast.Expr) *types.Func {
	var id *ast.Ident
	switch z := ast.Unparen(x).(type) {
	case *ast.Ident:
		id = z
	case *ast.SelectorExpr:
		if e.p.Info.Selections[z] == nil {
			id = z.Sel
		}
	}
	if id == nil {
		return nil
	}
	fn, _ := e.p.Info.Uses[id].(*types.Func)
	if fn == nil || fn.Pkg() == nil || fn.Parent() != fn.Pkg().Scope() || e.c.pkgs[fn.Pkg().Path()] == nil {
		return nil
	}
	s := fn.Type().(*types.Signature)
	if s.Recv() != nil || s.TypeParams().Len() != 0 || s.Params().Len() != 0 || s.Results().Len() != 1 {
		return nil
	}
	return fn
}

func (e Emitter) branchLiteral(x ast.Expr, t types.Type) string {
	if f := e.branchNamedFn(x); f != nil {
		return e.object(f, f.Name())
	}
	fn, ok := ast.Unparen(x).(*ast.FuncLit)
	if !ok || len(fn.Body.List) == 0 {
		e.reject(x, "generic selector needs an inline zero-argument thunk or a compiled zero-argument function")
	}
	// Synchronous closed values, optionally reporting to the existing testing.T.
	// No assignments, captured mutable locals, defer, labels, or nested closures.
	// Each thunk has its own return boundary, never the surrounding function's.
	last := len(fn.Body.List) - 1
	for i, st := range fn.Body.List {
		if i == last {
			r, ok := st.(*ast.ReturnStmt)
			if !ok || len(r.Results) != 1 {
				e.reject(st, "selector thunk must end in one scalar return")
			}
			v := ast.Unparen(r.Results[0])
			if e.p.Info.Types[v].Value != nil {
				continue
			}
			if call, ok := v.(*ast.CallExpr); ok && len(call.Args) == 0 && e.branchNamedFn(call.Fun) != nil {
				continue
			}
			e.reject(v, "selector thunk return must be a constant or a compiled zero-argument call")
		}
		es, ok := st.(*ast.ExprStmt)
		if !ok {
			e.reject(st, "selector thunk statements must use the active test handle")
		}
		call, ok := ast.Unparen(es.X).(*ast.CallExpr)
		if !ok || len(call.Args) != 1 || call.Ellipsis.IsValid() {
			e.reject(st, "unsupported generic selector thunk effect")
		}
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || !e.testHandle(sel.X) || sel.Sel.Name != "Error" || e.p.Info.Types[call.Args[0]].Value == nil {
			e.reject(st, "selector thunk supports testing.T.Error on a constant only")
		}
	}
	child := e
	child.naked = ""
	child.staticDefers = false
	child.typedRecover = nil
	child.recursiveResume = ""
	child.loopExit = ""
	child.loopNext = ""
	child.loopLabels = nil
	return "|| -> " + child.valueType(t, fn) + " {\n" + child.seq(fn.Body.List, t) + "}"
}

func (e Emitter) emitBranchCall(n *ast.CallExpr, s *genericSpec) string {
	if s.branch.mapped != nil {
		return e.emitMappedBranch(n, s)
	}
	args := make([]string, 3)
	for i, x := range n.Args {
		if s.branch.kinds[i] == 'f' {
			args[i] = e.branchLiteral(x, s.signature.Results().At(0).Type())
		} else {
			args[i] = e.eval(x, s.signature.Params().At(i).Type())
		}
	}
	return "crate::" + packageName(s.Package) + "::" + s.Symbol + "(" + strings.Join(args, ", ") + ")"
}
