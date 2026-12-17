package main

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

const staticStringerMaxDepth = 32

type staticStringerKey struct {
	record           *types.Named
	packageScope     *Package
	callerProduction bool
}

type staticStringerProof struct {
	fn     *types.Func
	height int // longest chain including fn
}

// The record arrives by value. This narrow Stringer proof avoids the need
// to model fmt's arbitrary interface dispatch or recovery from user panics.
func (e Emitter) staticTestStringer(typ types.Type) *types.Func {
	return e.staticValueStringer(typ, make(map[*types.Func]bool), e.production()).fn
}

func (e Emitter) staticValueStringer(typ types.Type, active map[*types.Func]bool, callerProduction bool) staticStringerProof {
	n, ok := types.Unalias(typ).(*types.Named)
	if !ok || len(active) >= staticStringerMaxDepth {
		return staticStringerProof{}
	}
	key := staticStringerKey{n, e.p, callerProduction}
	if proof, seen := e.c.staticStringers[key]; seen {
		// A successful proof visits every dependency, so a reachable
		// cycle could not have been cached. Still apply the same active
		// method and remaining depth checks at the new call site.
		if active[proof.fn] || len(active)+proof.height > staticStringerMaxDepth {
			return staticStringerProof{}
		}
		return proof
	}
	if !e.c.checkPlainRecord(n, false) && !e.plainNamedValueRecord(n) {
		return staticStringerProof{}
	}
	set := types.NewMethodSet(n)
	if set.Lookup(nil, "Format") != nil || set.Lookup(nil, "Error") != nil {
		return staticStringerProof{} // fmt could choose a method before String.
	}
	m := set.Lookup(nil, "String")
	if m == nil || m.Indirect() || len(m.Index()) != 1 {
		return staticStringerProof{}
	}
	fn := m.Obj().(*types.Func)
	sig := fn.Type().(*types.Signature)
	if !types.Identical(sig.Recv().Type(), n) || sig.Params().Len() != 0 ||
		sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return staticStringerProof{}
	}
	if active[fn] {
		return staticStringerProof{}
	}
	active[fn] = true
	defer delete(active, fn)
	d, bodyProduction := e.staticFormatBody(fn, callerProduction)
	if d == nil || len(d.Body.List) != 1 {
		return staticStringerProof{}
	}
	r, ok := d.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(r.Results) != 1 {
		return staticStringerProof{}
	}
	call, ok := ast.Unparen(r.Results[0]).(*ast.CallExpr)
	if !ok || len(call.Args) == 0 || call.Ellipsis.IsValid() {
		return staticStringerProof{}
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return staticStringerProof{}
	}
	target, ok := e.p.Info.Uses[sel.Sel].(*types.Func)
	if !ok || target.Pkg() == nil || target.Pkg().Path() != "fmt" ||
		target.Name() != "Sprintf" || e.c.pkgs["fmt"] != nil {
		return staticStringerProof{}
	}
	packageID, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return staticStringerProof{}
	}
	pkg, ok := e.p.Info.Uses[packageID].(*types.PkgName)
	if !ok || pkg.Imported() != target.Pkg() {
		return staticStringerProof{}
	}
	f := e.p.Info.Types[call.Args[0]].Value
	if f == nil || f.Kind() != constant.String {
		return staticStringerProof{}
	}
	format, arg, height := constant.StringVal(f), 1, 1
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		d, issue := readFormatDirective(format, i+1, false)
		if issue != "" {
			return staticStringerProof{}
		}
		i = d.end
		if d.verb == '%' {
			continue
		}
		if arg == len(call.Args) {
			return staticStringerProof{}
		}
		a := call.Args[arg]
		arg++
		t := e.p.Info.TypeOf(a)
		if _, ok := types.Unalias(t).(*types.Basic); ok {
			if e.p.Info.Types[a].Value == nil && !e.staticReceiverProjection(a, sig.Recv()) {
				return staticStringerProof{}
			}
		} else {
			if d.verb != 's' || !e.staticRecordProjection(a, sig.Recv(), bodyProduction) {
				return staticStringerProof{}
			}
			child := e.staticValueStringer(t, active, bodyProduction)
			if child.fn == nil {
				return staticStringerProof{}
			}
			height = max(height, child.height+1)
		}
	}
	if arg != len(call.Args) {
		return staticStringerProof{}
	}
	// Do not memoize failures: in particular a deep caller's refusal
	// must not poison a shallower invocation of the same valid body.
	if e.c.staticStringers == nil {
		e.c.staticStringers = make(map[staticStringerKey]staticStringerProof)
	}
	proof := staticStringerProof{fn, height}
	e.c.staticStringers[key] = proof
	return proof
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
