package main

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// The record arrives by value. This narrow Stringer proof avoids the need
// to model fmt's arbitrary interface dispatch or recovery from user panics.
func (e Emitter) staticTestStringer(typ types.Type) *types.Func {
	n, ok := typ.(*types.Named)
	if !ok || !e.c.checkPlainRecord(n, false) {
		return nil
	}
	set := types.NewMethodSet(n)
	if set.Lookup(nil, "Format") != nil || set.Lookup(nil, "Error") != nil {
		return nil // fmt could choose a method before String.
	}
	m := set.Lookup(nil, "String")
	if m == nil || m.Indirect() || len(m.Index()) != 1 {
		return nil
	}
	fn := m.Obj().(*types.Func)
	sig := fn.Type().(*types.Signature)
	if !types.Identical(sig.Recv().Type(), n) || sig.Params().Len() != 0 ||
		sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	d := e.localBody(fn)
	if d == nil || len(d.Body.List) != 1 {
		return nil
	}
	r, ok := d.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		return nil
	}
	call, ok := ast.Unparen(r.Results[0]).(*ast.CallExpr)
	if !ok || len(call.Args) == 0 || call.Ellipsis.IsValid() {
		return nil
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	target, ok := e.p.Info.Uses[sel.Sel].(*types.Func)
	if !ok || target.Pkg() == nil || target.Pkg().Path() != "fmt" ||
		target.Name() != "Sprintf" || e.c.pkgs["fmt"] != nil {
		return nil
	}
	packageID, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	pkg, ok := e.p.Info.Uses[packageID].(*types.PkgName)
	if !ok || pkg.Imported() != target.Pkg() {
		return nil
	}
	f := e.p.Info.Types[call.Args[0]].Value
	if f == nil || f.Kind() != constant.String {
		return nil
	}
	for _, a := range call.Args[1:] {
		if _, ok := types.Unalias(e.p.Info.TypeOf(a)).(*types.Basic); !ok {
			return nil
		}
		if e.p.Info.Types[a].Value != nil {
			continue
		}
		f, ok := ast.Unparen(a).(*ast.SelectorExpr)
		if !ok {
			return nil
		}
		r, ok := ast.Unparen(f.X).(*ast.Ident)
		s := e.p.Info.Selections[f]
		if !ok || e.p.Info.ObjectOf(r) != sig.Recv() || s == nil || s.Kind() != types.FieldVal ||
			s.Indirect() || len(s.Index()) != 1 {
			return nil
		}
	}
	return fn
}

func (e Emitter) emitStaticTestStringer(x ast.Expr, n types.Type, fn *types.Func, value string) string {
	method := e.receiverType(n, x) + "::" + name(fn.Name())
	if v := e.flatReceiver(n); v != nil {
		method = "crate::" + packageName(v.Obj().Pkg().Path()) + "::" + flatMethodName(v, fn.Name())
	}
	return method + "(" + value + ")"
}

// Return only an ordinary definition from this emitted package. Go
// compiler directives are out of scope for these transitive purity proofs.
func (e Emitter) localBody(fn *types.Func) *ast.FuncDecl {
	if fn.Pkg() != e.p.Type {
		return nil
	}
	for _, file := range e.p.Files {
		for _, n := range file.Decls {
			d, ok := n.(*ast.FuncDecl)
			if !ok || e.p.Info.Defs[d.Name] != fn {
				continue
			}
			if d.Doc != nil {
				for _, comment := range d.Doc.List {
					if strings.HasPrefix(comment.Text, "//go:") {
						return nil
					}
				}
			}
			if d.Body == nil {
				return nil
			}
			return d
		}
	}
	return nil
}
