package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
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
	if e.test {
		if f := e.closedScalarStringer(typ); f != nil {
			return f
		}
		if f := e.staticFixedFloatStringer(typ); f != nil {
			return f
		}
	}
	return e.staticValueStringer(typ, make(map[*types.Func]bool), e.production()).fn
}

// This is only the direct by-value String method of the closed finite
// record plan. Its checked body formats a copied exact scalar; it never
// receives a typed nil pointer, calls an arbitrary formatting method, or
// needs fmt's recovery of a panicking user method. Keep it out of the
// ordinary Stringer candidate function, whose callers also consider
// array elements, different verbs and stdout example formatting.
func (e Emitter) finiteValueDiagnosticStringer(t types.Type) *types.Func {
	if !e.test || e.example || e.benchmark != nil || e.genericName != "" ||
		e.p.rebuiltFmt != nil || e.c.pkgs["fmt"] != nil || e.c.pkgs["testing"] != nil ||
		!e.c.finiteValueRowField(t) {
		return nil
	}
	n := t.(*types.Named)
	plan := e.c.mutableRecordNames[n.Origin()]
	set := types.NewMethodSet(n)
	// Go fmt tries Formatter first and error before Stringer. Refuse
	// even a differently typed method with either competing name.
	if set.Lookup(nil, "Format") != nil || set.Lookup(nil, "Error") != nil {
		return nil
	}
	sel := set.Lookup(nil, "String")
	if sel == nil || sel.Kind() != types.MethodVal || sel.Indirect() || len(sel.Index()) != 1 {
		return nil
	}
	f, ok := sel.Obj().(*types.Func)
	if !ok || f.Pkg() != n.Obj().Pkg() || plan.value.bodies[f.Origin()].op != fvrText {
		return nil
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() == nil || !types.Identical(sig.Recv().Type(), n) || sig.Variadic() ||
		sig.Params().Len() != 0 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	decl := plan.methods[f.Origin()]
	if decl == nil || e.c.mutableRecordMethods[decl] != plan {
		return nil
	}
	file := e.c.fs.File(decl.Pos())
	if file == nil || strings.HasSuffix(file.Name(), "_test.go") {
		return nil
	}
	if decl.Doc != nil {
		for _, comment := range decl.Doc.List {
			if strings.HasPrefix(comment.Text, "//go:") {
				return nil
			}
		}
	}
	return f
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

// A closed scalar Stringer can format copies of its receiver in test
// diagnostics. Exclude mutable state, effects other than statically typed
// formatting, trapping operators, dynamic shifts, and fallback hooks.
// Go fmt's panic recovery for arbitrary user methods is still unsupported.
func (e Emitter) closedScalarStringer(typ types.Type) *types.Func {
	t := e.nominalScalar(types.Unalias(typ))
	if t == nil || t.Obj().Pkg() != e.p.Type || t.Underlying().(*types.Basic).Info()&types.IsInteger == 0 {
		return nil
	}
	m := types.NewMethodSet(t)
	if m.Lookup(nil, "Format") != nil || m.Lookup(nil, "Error") != nil {
		return nil
	}
	sel := m.Lookup(nil, "String")
	if sel == nil || sel.Indirect() || len(sel.Index()) != 1 {
		return nil
	}
	f := sel.Obj().(*types.Func)
	sig := f.Type().(*types.Signature)
	v := sig.Recv()
	if !types.Identical(v.Type(), t) || sig.Params().Len() != 0 ||
		sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return nil
	}
	d := e.localBody(f)
	if d == nil || len(d.Body.List) == 0 {
		return nil
	}
	info := e.p.Info
	isReceiver := func(x ast.Expr) bool {
		id, _ := ast.Unparen(x).(*ast.Ident)
		return id != nil && info.ObjectOf(id) == v
	}
	var scalar func(ast.Expr) bool
	scalar = func(x ast.Expr) bool {
		if a := info.Types[x].Value; a != nil {
			return a.Kind() == constant.Int || a.Kind() == constant.Bool
		}
		if isReceiver(x) {
			return true
		}
		switch n := ast.Unparen(x).(type) {
		case *ast.UnaryExpr:
			return (n.Op == token.SUB || n.Op == token.XOR || n.Op == token.ADD || n.Op == token.NOT) && scalar(n.X)
		case *ast.BinaryExpr:
			switch n.Op {
			case token.SHL, token.SHR:
				count := info.Types[n.Y].Value
				return count != nil && count.Kind() == constant.Int && constant.Sign(count) >= 0 && scalar(n.X)
			case token.ADD, token.SUB, token.MUL, token.AND, token.OR, token.XOR, token.AND_NOT,
				token.LSS, token.LEQ, token.GTR, token.GEQ, token.EQL, token.NEQ, token.LAND, token.LOR:
				return scalar(n.X) && scalar(n.Y)
			}
		case *ast.CallExpr:
			rt, builtin := types.Unalias(info.TypeOf(n)).(*types.Basic)
			return len(n.Args) == 1 && !n.Ellipsis.IsValid() && info.Types[n.Fun].IsType() &&
				builtin && rt.Info()&types.IsInteger != 0 && rt.Kind() != types.Uintptr && scalar(n.Args[0])
		}
		return false
	}
	result := func(x ast.Expr) bool {
		if v := info.Types[x].Value; v != nil {
			return v.Kind() == constant.String
		}
		call, _ := ast.Unparen(x).(*ast.CallExpr)
		if call == nil || len(call.Args) == 0 || call.Ellipsis.IsValid() || !e.directPaddedDecimalSprintf(call) {
			return false
		}
		v := info.Types[call.Args[0]].Value
		if v == nil || v.Kind() != constant.String {
			return false
		}
		form := constant.StringVal(v)
		arg := 1
		for i := 0; i < len(form); i++ {
			if form[i] != '%' {
				continue
			}
			op, err := readFormatDirective(form, i+1, false)
			if err != "" {
				return false
			}
			i = op.end
			if op.verb == '%' {
				continue
			}
			if op.verb != 'd' || arg >= len(call.Args) || !scalar(call.Args[arg]) {
				return false
			}
			t := info.TypeOf(call.Args[arg])
			b, ok := types.Unalias(t).(*types.Basic)
			if (!ok || b.Info()&types.IsInteger == 0 || b.Kind() == types.Uintptr) &&
				!(op.decimalPadding == 0 && e.plainNominalDecimal(t)) {
				return false
			}
			arg++
		}
		return arg == len(call.Args)
	}
	var check func(ast.Stmt) bool
	check = func(s ast.Stmt) bool {
		switch n := s.(type) {
		case *ast.DeclStmt:
			decl, ok := n.Decl.(*ast.GenDecl)
			return ok && decl.Tok == token.CONST
		case *ast.AssignStmt:
			return n.Tok == token.ASSIGN && len(n.Lhs) == 1 && len(n.Rhs) == 1 && isReceiver(n.Lhs[0]) && scalar(n.Rhs[0])
		case *ast.IfStmt:
			if n.Init != nil || n.Else != nil || !scalar(n.Cond) {
				return false
			}
			for _, item := range n.Body.List {
				if !check(item) {
					return false
				}
			}
			return true
		case *ast.SwitchStmt:
			if n.Init != nil || !isReceiver(n.Tag) {
				return false
			}
			for _, raw := range n.Body.List {
				c, ok := raw.(*ast.CaseClause)
				if !ok {
					return false
				}
				for _, label := range c.List {
					v := info.Types[label].Value
					if v == nil || v.Kind() != constant.Int {
						return false
					}
				}
				for _, item := range c.Body {
					if !check(item) {
						return false
					}
				}
			}
			return true
		case *ast.ReturnStmt:
			return len(n.Results) == 1 && result(n.Results[0])
		}
		return false
	}
	for _, s := range d.Body.List {
		if !check(s) {
			return nil
		}
	}
	switch end := d.Body.List[len(d.Body.List)-1].(type) {
	case *ast.ReturnStmt:
		return f
	case *ast.SwitchStmt:
		// The purity walk above has already checked this is an integer
		// receiver switch with constant labels and no control transfers.
		// A terminal switch also needs a returning default and case arms.
		hasDefault := false
		for _, raw := range end.Body.List {
			c := raw.(*ast.CaseClause)
			hasDefault = hasDefault || len(c.List) == 0
			if len(c.Body) == 0 {
				return nil
			}
			if _, ok := c.Body[len(c.Body)-1].(*ast.ReturnStmt); !ok {
				return nil
			}
		}
		if hasDefault {
			return f
		}
	}
	return nil
}
// A checked integer Stringer on a copied local receiver has no user-visible
// effects. A direct local map lookup returning a string for the same scalar
// key has no call, pointer dereference, or dynamic hash trap. A harness
// diagnostic may additionally pass that copied scalar and constants.
func (e Emitter) closedScalarStringerMapGroup(node ast.Node, group []ast.Expr) bool {
	switch n := node.(type) {
	case *ast.BinaryExpr:
		if n.Op != token.EQL && n.Op != token.NEQ || len(group) != 2 ||
			group[0] != n.X || group[1] != n.Y {
			return false
		}
	case *ast.CallExpr:
		if !e.typedTestNumericDiagnostic(n) || len(group) != len(n.Args) {
			return false
		}
		for i, arg := range n.Args {
			if group[i] != arg {
				return false
			}
		}
	default:
		return false
	}
	return e.closedScalarStringerMapOperands(group)
}

func (e Emitter) closedScalarStringerMapOperands(group []ast.Expr) bool {
	if !e.test || len(group) < 2 {
		return false
	}
	local := func(x ast.Expr) *types.Var {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil
		}
		v, _ := e.p.Info.Uses[id].(*types.Var)
		if v == nil || v.Pkg() != e.p.Type || v.Parent() == e.p.Type.Scope() {
			return nil
		}
		return v
	}
	var call *ast.CallExpr
	var index *ast.IndexExpr
	var copies []*types.Var
	for _, arg := range group {
		switch a := ast.Unparen(arg).(type) {
		case *ast.CallExpr:
			if call != nil {
				return false
			}
			call = a
		case *ast.IndexExpr:
			if index != nil {
				return false
			}
			index = a
		default:
			if e.p.Info.Types[arg].Value != nil {
				continue
			}
			v := local(arg)
			if v == nil {
				return false
			}
			copies = append(copies, v)
		}
	}
	if call == nil || index == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return false
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return false
	}
	recv, table := local(sel.X), local(index.X)
	if recv == nil || table == nil || local(index.Index) != recv {
		return false
	}
	for _, copy := range copies {
		if copy != recv {
			return false
		}
	}
	m, _ := types.Unalias(table.Type()).(*types.Map)
	if m == nil || !types.Identical(m.Key(), recv.Type()) || !types.Identical(m.Elem(), types.Typ[types.String]) {
		return false
	}
	method := e.p.Info.Selections[sel]
	if method == nil || method.Kind() != types.MethodVal || method.Indirect() ||
		!types.Identical(method.Recv(), recv.Type()) {
		return false
	}
	fn := e.closedScalarStringer(recv.Type())
	return fn != nil && method.Obj() == fn
}
