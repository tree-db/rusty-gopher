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
	return e.staticValueStringer(typ, make(map[*types.Func]bool), e.production())
}

func (e Emitter) staticValueStringer(typ types.Type, active map[*types.Func]bool, callerProduction bool) *types.Func {
	n, ok := types.Unalias(typ).(*types.Named)
	if !ok || (!e.c.checkPlainRecord(n, false) && !e.plainNamedValueRecord(n)) {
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
	if active[fn] || len(active) == 32 {
		return nil
	}
	active[fn] = true
	defer delete(active, fn)
	d, bodyProduction := e.staticFormatBody(fn, callerProduction)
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
	format, arg := constant.StringVal(f), 1
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		d, issue := readFormatDirective(format, i+1, false)
		if issue != "" {
			return nil
		}
		i = d.end
		if d.verb == '%' {
			continue
		}
		if arg == len(call.Args) {
			return nil
		}
		a := call.Args[arg]
		arg++
		t := e.p.Info.TypeOf(a)
		if _, ok := types.Unalias(t).(*types.Basic); ok {
			if e.p.Info.Types[a].Value == nil && !e.staticReceiverProjection(a, sig.Recv()) {
				return nil
			}
		} else if d.verb != 's' || !e.staticRecordProjection(a, sig.Recv(), bodyProduction) ||
			e.staticValueStringer(t, active, bodyProduction) == nil {
			return nil
		}
	}
	if arg != len(call.Args) {
		return nil
	}
	return fn
}

// Match only nested direct, non-promoted value fields of the receiver.
// This is a value projection, not an arbitrary method computation.
func (e Emitter) staticReceiverProjection(x ast.Expr, recv *types.Var) bool {
	switch v := ast.Unparen(x).(type) {
	case *ast.Ident:
		return e.p.Info.ObjectOf(v) == recv
	case *ast.SelectorExpr:
		s := e.p.Info.Selections[v]
		return s != nil && s.Kind() == types.FieldVal && !s.Indirect() && len(s.Index()) == 1 &&
			e.staticReceiverProjection(v.X, recv)
	}
	return false
}

// A direct accessor may copy a record of constant and receiver-projected
// fields. Neither method body nor selection may perform arbitrary work.
func (e Emitter) staticRecordProjection(x ast.Expr, recv *types.Var, callerProduction bool) bool {
	if e.staticReceiverProjection(x, recv) {
		return true
	}
	c, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || len(c.Args) != 0 || c.Ellipsis.IsValid() {
		return false
	}
	m, ok := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if !ok || !e.staticReceiverProjection(m.X, recv) {
		return false
	}
	s := e.p.Info.Selections[m]
	if s == nil || s.Kind() != types.MethodVal || s.Indirect() || len(s.Index()) != 1 {
		return false
	}
	fn := s.Obj().(*types.Func)
	fsig := fn.Type().(*types.Signature)
	if !types.Identical(e.p.Info.TypeOf(m.X), fsig.Recv().Type()) ||
		fsig.Results().Len() != 1 || !e.plainNamedValueRecord(fsig.Results().At(0).Type()) {
		return false
	}
	f, _ := e.staticFormatBody(fn, callerProduction)
	if f == nil || len(f.Body.List) != 1 {
		return false
	}
	r, ok := f.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		return false
	}
	l, ok := ast.Unparen(r.Results[0]).(*ast.CompositeLit)
	if !ok || !types.Identical(e.p.Info.TypeOf(l), fsig.Results().At(0).Type()) {
		return false
	}
	for _, a := range l.Elts {
		if pair, ok := a.(*ast.KeyValueExpr); ok {
			a = pair.Value
		}
		if e.p.Info.Types[a].Value == nil && !e.staticReceiverProjection(a, fsig.Recv()) {
			return false
		}
	}
	return true
}

func (e Emitter) emitStaticTestStringer(x ast.Expr, n types.Type, fn *types.Func, value string) string {
	method := e.receiverType(n, x) + "::" + name(fn.Name())
	if v := e.flatReceiver(n); v != nil {
		method = "crate::" + packageName(v.Obj().Pkg().Path()) + "::" + flatMethodName(v, fn.Name())
	}
	return method + "(" + value + ")"
}

// Check the physical definition, not a //line-adjusted name or the method
// set of the tests-inclusive Go package. When following a formatting body,
// its own Rust module scope governs its dependencies, even if a test calls it.
func (e Emitter) staticFormatBody(fn *types.Func, callerProduction bool) (*ast.FuncDecl, bool) {
	file := e.c.fs.File(fn.Pos())
	if file == nil {
		return nil, false
	}
	production := !strings.HasSuffix(file.Name(), "_test.go") && !e.c.testOnly[e.p.ImportPath]
	if callerProduction && !production {
		return nil, false
	}
	return e.localBody(fn), production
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
