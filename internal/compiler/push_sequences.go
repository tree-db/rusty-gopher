package compiler

import (
	_ "embed"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const pushSeqFeature = "closed lazy generic push sequences"

// The emitted static adapter type nests through each transform. Keep a
// bounded margin below Rust's default trait and type recursion limits.
const pushSeqMaxTransforms = 12

//go:embed runtime/push_sequence.rs
var pushSequenceRust string

//go:embed runtime/push_sequence_collect.rs
var pushSequenceCollectRust string

type pushOp uint8

const (
	pushMap pushOp = iota + 1
	pushFilter
	pushValues
)

type pushBinding struct {
	op       pushOp
	local    *types.Var
	input    *types.Var
	target   *types.Func
	operand  ast.Expr
	callback *ast.FuncLit
}

type pushPrint struct {
	input *types.Var
	kind  types.BasicKind
}

type pushSeqPlan struct {
	itoa    bool
	runeFormat bool
	eager map[*types.Func]pushOp
	decls   map[*types.Func]pushOp
	imports map[*ast.Ident]bool
	ids     map[*ast.CallExpr]*ast.Ident
	binds   map[*ast.AssignStmt]pushBinding
	prints  map[*ast.ExprStmt]pushPrint
}

func pushSequenceElement(t types.Type) types.Type {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != "iter" ||
		n.Obj() != n.Obj().Pkg().Scope().Lookup("Seq") || n.TypeArgs().Len() != 1 {
		return nil
	}
	sig, ok := n.Underlying().(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 {
		return nil
	}
	element := n.TypeArgs().At(0)
	if !exactIntYieldCallback(sig.Params().At(0).Type(), element) {
		return nil
	}
	return element
}

func pushUnary(t, input, output types.Type) bool {
	s, ok := types.Unalias(t).(*types.Signature)
	return ok && !s.Variadic() && s.Params().Len() == 1 && s.Results().Len() == 1 &&
		types.Identical(s.Params().At(0).Type(), input) && types.Identical(s.Results().At(0).Type(), output)
}

func pushLocalID(p *Package, x ast.Expr, obj types.Object) bool {
	return obj != nil && sameSliceIndexObject(p, x, obj)
}

func pushOneReturn(body *ast.BlockStmt) ast.Expr {
	if body != nil && len(body.List) == 1 {
		if r, ok := body.List[0].(*ast.ReturnStmt); ok && len(r.Results) == 1 {
			return r.Results[0]
		}
	}
	return nil
}

func pushDirect(p *Package, x ast.Expr, obj types.Object) *ast.CallExpr {
	n, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || n.Ellipsis.IsValid() || len(n.Args) != 1 || !pushLocalID(p, n.Fun, obj) {
		return nil
	}
	return n
}

// This is the entire exported body, not a proof attached to a name. The
// captured input and callback are by value; neither is evaluated at
// construction, and the consumer's boolean is returned to the producer.
func pushTransformDecl(p *Package, d *ast.FuncDecl, fn *types.Func) pushOp {
	s := fn.Type().(*types.Signature)
	if !fn.Exported() || s.Recv() != nil || s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 1 ||
		s.TypeParams().Len() < 1 || s.TypeParams().Len() > 2 {
		return 0
	}
	elem := pushSequenceElement(s.Params().At(0).Type())
	result := pushSequenceElement(s.Results().At(0).Type())
	if elem == nil || result == nil {
		return 0
	}
	isAnyParam := func(t types.Type) bool {
		for i := 0; i < s.TypeParams().Len(); i++ {
			param := s.TypeParams().At(i)
			if param == t && types.Identical(param.Constraint(), types.Universe.Lookup("any").Type()) {
				return true
			}
		}
		return false
	}
	if !isAnyParam(elem) || !isAnyParam(result) {
		return 0
	}
	op := pushMap
	out := result
	if elem == result {
		if s.TypeParams().Len() != 1 {
			return 0
		}
		op, out = pushFilter, types.Typ[types.Bool]
	} else if s.TypeParams().Len() != 2 {
		return 0
	}
	seq, cb := s.Params().At(0), s.Params().At(1)
	if !pushUnary(cb.Type(), elem, out) {
		return 0
	}
	produce, ok := ast.Unparen(pushOneReturn(d.Body)).(*ast.FuncLit)
	if !ok || len(produce.Body.List) != 1 {
		return 0
	}
	yield := p.Info.TypeOf(produce).(*types.Signature).Params().At(0)
	drive, ok := produce.Body.List[0].(*ast.ExprStmt)
	if !ok {
		return 0
	}
	call := pushDirect(p, drive.X, seq)
	if call == nil {
		return 0
	}
	visit, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
	if !ok || !pushUnary(p.Info.TypeOf(visit), elem, types.Typ[types.Bool]) {
		return 0
	}
	item := p.Info.TypeOf(visit).(*types.Signature).Params().At(0)
	if op == pushMap {
		emit := pushDirect(p, pushOneReturn(visit.Body), yield)
		if emit == nil {
			return 0
		}
		apply := pushDirect(p, emit.Args[0], cb)
		if apply == nil || !pushLocalID(p, apply.Args[0], item) {
			return 0
		}
		return op
	}
	if len(visit.Body.List) != 2 {
		return 0
	}
	decide, ok := visit.Body.List[0].(*ast.IfStmt)
	if !ok || decide.Init != nil || decide.Else != nil {
		return 0
	}
	apply := pushDirect(p, decide.Cond, cb)
	emit := pushDirect(p, pushOneReturn(decide.Body), yield)
	last, ok := visit.Body.List[1].(*ast.ReturnStmt)
	if apply == nil || emit == nil || !pushLocalID(p, apply.Args[0], item) ||
		!pushLocalID(p, emit.Args[0], item) || !ok || len(last.Results) != 1 ||
		!pushLocalID(p, last.Results[0], types.Universe.Lookup("true")) {
		return 0
	}
	return op
}

func (c *Compiler) pushSeqGraph() bool { return c.pushSequences != nil }
func (c *Compiler) pushSeqCollects() bool {
	return c.pushSeqGraph() && (len(c.pushSequences.prints) != 0 || c.eagerPushGraph())
}

func (c *Compiler) eagerPushGraph() bool {
	return c.pushSeqGraph() && len(c.pushSequences.eager) != 0
}

func (c *Compiler) pushTransform(fn *types.Func) pushOp {
	if fn == nil || !c.pushSeqGraph() {
		return 0
	}
	return c.pushSequences.decls[fn.Origin()]
}

func (c *Compiler) pushIterImport(p *Package, im *ast.ImportSpec, path string) bool {
	if path != "iter" || !c.pushSeqGraph() {
		return false
	}
	binding := testImportObject(p, im)
	if binding == nil {
		return false
	}
	seen := false
	for id, obj := range p.Info.Uses {
		if obj == binding {
			if !c.pushSequences.imports[id] {
				return false
			}
			seen = true
		}
	}
	return seen
}

// The first consumer routes are typed, straight-line example statements
// with immutable sequence bindings. No general iterator value, assignment,
// returned sequence, arbitrary producer, or callback capture is admitted.
func (c *Compiler) collectPushSequences() {
	if !c.stockIterSeq || c.pkgs["iter"] != nil || c.rustLayout != nil {
		return
	}
	q := &pushSeqPlan{
		decls: map[*types.Func]pushOp{}, imports: map[*ast.Ident]bool{},
		eager: map[*types.Func]pushOp{},
		ids: map[*ast.CallExpr]*ast.Ident{}, binds: map[*ast.AssignStmt]pushBinding{},
		prints: map[*ast.ExprStmt]pushPrint{},
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			if strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go") {
				continue
			}
			for _, raw := range f.Decls {
				d, ok := raw.(*ast.FuncDecl)
				if !ok || d.Type.TypeParams == nil {
					continue
				}
				fn, ok := p.Info.Defs[d.Name].(*types.Func)
				if !ok {
					continue
				}
				if op := pushTransformDecl(p, d, fn); op != 0 {
					q.decls[fn.Origin()] = op
					ast.Inspect(d.Type, func(n ast.Node) bool {
						if s, ok := n.(*ast.SelectorExpr); ok {
							if x, ok := s.X.(*ast.Ident); ok {
								if pn, ok := p.Info.Uses[x].(*types.PkgName); ok &&
									pn.Imported().Path() == "iter" && p.Info.Uses[s.Sel] == pn.Imported().Scope().Lookup("Seq") {
									q.imports[x] = true
								}
							}
						}
						return true
					})
				}
			}
		}
	}
	if len(q.decls) == 0 {
		return
	}
	c.pushSequences = q
	if c.standardOrderedSlices {
		c.collectEagerPushDecls()
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			for _, raw := range f.Decls {
				d, ok := raw.(*ast.FuncDecl)
				if !ok {
					continue
				}
				fn, ok := p.Info.Defs[d.Name].(*types.Func)
				if !ok {
					continue
				}
				if _, example := c.testExamples[fn]; example && d.Body != nil {
					c.planPushExample(p, d)
				}
			}
		}
	}
	if !c.pushSeqCollects() {
		return
	}
	if c.heapProfileName != heapMode || c.heapGoRoot == "" {
		fail("append-profile", pushSeqFeature+" Collect requires the pinned Go heap profile")
	}
	if c.stdlibCallAudit != nil {
		fail("stdlib-calls", pushSeqFeature+" has no complete stdlib-call catalog entry")
	}
	c.qualifyPushSeqStockSources()
}

type pushLocal struct {
	element types.Type
	depth   int
}

func pushReadLocal(p *Package, x ast.Expr, bindings map[*types.Var]pushLocal) (*types.Var, pushLocal) {
	if id, ok := ast.Unparen(x).(*ast.Ident); ok {
		v, _ := p.Info.Uses[id].(*types.Var)
		return v, bindings[v]
	}
	return nil, pushLocal{}
}

func pushScalarTag(t types.Type) types.BasicKind {
	if t == nil {
		return types.Invalid
	}
	t = types.Default(types.Unalias(t))
	switch {
	case types.Identical(t, types.Typ[types.Int]):
		return types.Int
	case types.Identical(t, types.Typ[types.String]):
		return types.String
	case types.Identical(t, types.Typ[types.Bool]):
		return types.Bool
	}
	return types.Invalid
}

func (c *Compiler) planPushExample(p *Package, d *ast.FuncDecl) {
	if !c.standardOrderedSlices || d.Recv != nil || d.Type.TypeParams != nil {
		return
	}
	locals := map[*types.Var]pushLocal{}
	binds := map[*ast.AssignStmt]pushBinding{}
	prints := map[*ast.ExprStmt]pushPrint{}
	ids := map[*ast.CallExpr]*ast.Ident{}
	usesItoa := false
	firstOverDepth := token.NoPos
	for _, raw := range d.Body.List {
		switch s := raw.(type) {
		case *ast.AssignStmt:
			if s.Tok != token.DEFINE || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
				return
			}
			id, _ := s.Lhs[0].(*ast.Ident)
			v, _ := p.Info.Defs[id].(*types.Var)
			n, ok := ast.Unparen(s.Rhs[0]).(*ast.CallExpr)
			if v == nil || v.Name() == "_" || !ok {
				return
			}
			res := pushSequenceElement(v.Type())
			if k := pushScalarTag(res); k != types.Int && k != types.String {
				return
			}
			if std := c.exactImportedGeneric(p, n, "slices", "Values"); std != nil {
				t := p.Info.TypeOf(n.Args[0])
				if !types.Identical(t, types.NewSlice(res)) ||
					!types.Identical(p.Info.TypeOf(n), v.Type()) || !pushLiteralSlice(p, n.Args[0], res) {
					return
				}
				binds[s] = pushBinding{op: pushValues, local: v, operand: n.Args[0]}
				ids[n], locals[v] = std, pushLocal{element: res}
				continue
			}
			fid := qualifiedGenericCallee(p.Info, n.Fun)
			target, _ := p.Info.Uses[fid].(*types.Func)
			op := c.pushTransform(target)
			if op == 0 || len(n.Args) != 2 || n.Ellipsis.IsValid() {
				return
			}
			input, producer := pushReadLocal(p, n.Args[0], locals)
			element := producer.element
			cb, ok := ast.Unparen(n.Args[1]).(*ast.FuncLit)
			var out types.Type = res
			if op == pushFilter {
				if !types.Identical(element, res) {
					return
				}
				out = types.Typ[types.Bool]
			}
			if element == nil || !ok || !pushUnary(p.Info.TypeOf(cb), element, out) ||
				!types.Identical(p.Info.TypeOf(n), v.Type()) || !c.pushCallback(p, cb) {
				return
			}
			if n, ok := ast.Unparen(pushOneReturn(cb.Body)).(*ast.CallExpr); ok && c.pushItoa(p, n) {
				usesItoa = true
			}
			depth := producer.depth + 1
			if depth > pushSeqMaxTransforms && !firstOverDepth.IsValid() {
				firstOverDepth = n.Pos()
			}
			binds[s] = pushBinding{op: op, local: v, input: input, target: target, callback: cb}
			ids[n], locals[v] = fid, pushLocal{element: res, depth: depth}
		case *ast.ExprStmt:
			print, ok := ast.Unparen(s.X).(*ast.CallExpr)
			if !ok || len(print.Args) != 1 || print.Ellipsis.IsValid() ||
				!plainPrintlnIdentity(c.standardImportedFunc(p, print)) {
				return
			}
			cid := c.exactImportedGeneric(p, print.Args[0], "slices", "Collect")
			if cid == nil {
				return
			}
			call := ast.Unparen(print.Args[0]).(*ast.CallExpr)
			v, producer := pushReadLocal(p, call.Args[0], locals)
			t := producer.element
			if t == nil || !types.Identical(p.Info.TypeOf(call), types.NewSlice(t)) {
				return
			}
			prints[s], ids[call] = pushPrint{input: v, kind: pushScalarTag(t)}, cid
		default:
			return
		}
	}
	if len(prints) == 0 {
		return
	}
	// Do not commit, or change the refusal for an unrelated unsupported
	// body, during speculative matching. No proved pipeline is published if
	// any of its emitted bindings would exceed the static nesting budget.
	if firstOverDepth.IsValid() {
		c.bad(firstOverDepth, "unsupported", fmt.Sprintf("%s: pipeline exceeds %d Map/Filter transforms on one chain", pushSeqFeature, pushSeqMaxTransforms))
	}
	c.pushSequences.itoa = c.pushSequences.itoa || usesItoa
	for k, v := range binds {
		c.pushSequences.binds[k] = v
	}
	for k, v := range prints {
		c.pushSequences.prints[k] = v
	}
	for k, v := range ids {
		c.pushSequences.ids[k] = v
	}
}

func pushLiteralSlice(p *Package, x ast.Expr, elem types.Type) bool {
	v, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok {
		return false
	}
	for _, item := range v.Elts {
		tv := p.Info.Types[item]
		if tv.Value == nil || !types.Identical(types.Default(tv.Type), elem) {
			return false
		}
	}
	return true
}

func pushCallbackScalar(p *Package, x ast.Expr, param *types.Var) bool {
	if x == nil || pushScalarTag(p.Info.TypeOf(x)) == types.Invalid {
		return false
	}
	if p.Info.Types[x].Value != nil || pushLocalID(p, x, param) {
		return true
	}
	if b, ok := ast.Unparen(x).(*ast.BinaryExpr); ok {
		switch b.Op {
		case token.ADD, token.SUB, token.MUL, token.EQL, token.NEQ, token.LSS, token.LEQ,
			token.GTR, token.GEQ, token.LAND, token.LOR:
			return pushCallbackScalar(p, b.X, param) && pushCallbackScalar(p, b.Y, param)
		case token.REM:
			v := p.Info.Types[b.Y].Value
			return v != nil && v.Kind() == constant.Int && constant.Sign(v) > 0 &&
				pushCallbackScalar(p, b.X, param) && pushCallbackScalar(p, b.Y, param)
		}
	}
	return false
}

func (c *Compiler) pushCallback(p *Package, cb *ast.FuncLit) bool {
	sig := p.Info.TypeOf(cb).(*types.Signature)
	x := pushOneReturn(cb.Body)
	if pushCallbackScalar(p, x, sig.Params().At(0)) {
		return true
	}
	if n, ok := ast.Unparen(x).(*ast.CallExpr); ok && c.pushItoa(p, n) {
		return pushCallbackScalar(p, n.Args[0], sig.Params().At(0))
	}
	return false
}

func (c *Compiler) pushItoa(p *Package, n *ast.CallExpr) bool {
	f := c.standardImportedFunc(p, n)
	return c.standardLiteralStrconv && f != nil && f.Pkg().Path() == "strconv" &&
		f == f.Pkg().Scope().Lookup("Itoa") && len(n.Args) == 1 && !n.Ellipsis.IsValid() &&
		types.Identical(p.Info.TypeOf(n.Args[0]), types.Typ[types.Int]) &&
		types.Identical(p.Info.TypeOf(n), types.Typ[types.String])
}

func (e Emitter) emitPushBinding(n *ast.AssignStmt) string {
	if !e.c.pushSeqGraph() {
		return ""
	}
	q, ok := e.c.pushSequences.binds[n]
	if !ok || !e.example {
		return ""
	}
	if q.op == pushValues {
		return "let " + e.object(q.local, q.local.Name()) + " = crate::go_push_seq::values(" +
			e.eval(q.operand, e.p.Info.TypeOf(q.operand)) + ");\n"
	}
	sig := e.p.Info.TypeOf(q.callback).(*types.Signature)
	arg := sig.Params().At(0)
	x := pushOneReturn(q.callback.Body)
	var body string
	if n, ok := ast.Unparen(x).(*ast.CallExpr); ok && e.c.pushItoa(e.p, n) {
		e.c.usesItoa = true
		body = "crate::go_string::format_i64_decimal(" + e.eval(n.Args[0], types.Typ[types.Int]) + ")"
	} else {
		body = e.eval(x, sig.Results().At(0).Type())
	}
	return "let " + e.object(q.local, q.local.Name()) + " = crate::" +
		packageName(q.target.Pkg().Path()) + "::" + name(q.target.Name()) + "(" +
		e.object(q.input, q.input.Name()) + ".clone(), Some(|" + e.object(arg, arg.Name()) +
		": " + e.valueType(arg.Type(), q.callback) + "| " + body + "));\n"
}

func (e Emitter) emitPushPrint(n *ast.ExprStmt) string {
	if !e.c.pushSeqGraph() {
		return ""
	}
	q, ok := e.c.pushSequences.prints[n]
	if !ok || !e.example {
		return ""
	}
	e.c.usesPlainSlicePrint = true
	render := "append_print_ints"
	if q.kind == types.String {
		render = "append_print_strings"
	}
	return "{ let _g_collected = crate::go_push_seq::collect(&" + e.object(q.input, q.input.Name()) +
		"); let mut _g_output = Vec::new(); crate::go_slice::" + render +
		"(&mut _g_output, &_g_collected); _g_output.push(b'\\n'); crate::go_example::append(&_g_output); }\n"
}

func openPushRust(d *ast.FuncDecl, op pushOp) string {
	if op == pushMap {
		return "pub fn " + name(d.Name.Name) + "<S, F, U>(input: S, mapper: Option<F>) -> impl crate::go_push_seq::PushSeq<Item=U> + Clone\n" +
			"where S: crate::go_push_seq::PushSeq + Clone, F: Fn(S::Item) -> U { crate::go_push_seq::map(input, mapper) }\n"
	}
	return "pub fn " + name(d.Name.Name) + "<S, F>(input: S, predicate: Option<F>) -> impl crate::go_push_seq::PushSeq<Item=S::Item> + Clone\n" +
		"where S: crate::go_push_seq::PushSeq + Clone, S::Item: Clone, F: Fn(S::Item) -> bool { crate::go_push_seq::filter(input, predicate) }\n"
}
