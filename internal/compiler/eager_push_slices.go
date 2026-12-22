package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

const eagerPushFeature = "eager generic slice transforms"

type eagerPushCall struct {
	op       pushOp
	target   *types.Func
	in, out  types.Type
	callback *ast.FuncLit
	runeArg  ast.Expr
}

func eagerPushDefine(p *Package, raw ast.Stmt) (*types.Var, *ast.CallExpr) {
	a, ok := raw.(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	id, ok := a.Lhs[0].(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil, nil
	}
	obj, _ := p.Info.Defs[id].(*types.Var)
	call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	return obj, call
}

func eagerPushElem(t types.Type) *types.TypeParam {
	list, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return nil
	}
	tp, ok := types.Unalias(list.Elem()).(*types.TypeParam)
	if !ok || !types.Identical(tp.Constraint(), types.Universe.Lookup("any").Type()) {
		return nil
	}
	return tp
}

// Only exact stock Values, one certified imported lazy transform with a
// transparent callback forwarding function, and the proven terminal store.
// No arbitrary iterator state, output alias, or callback execution during
// construction is admitted by this certificate.
func (c *Compiler) eagerPushDecl(p *Package, f *ast.FuncDecl) pushOp {
	fn, ok := p.Info.Defs[f.Name].(*types.Func)
	if !ok || !fn.Exported() || f.Body == nil || len(f.Body.List) != 3 {
		return 0
	}
	s := fn.Type().(*types.Signature)
	if s.Recv() != nil || s.Variadic() || s.Params().Len() != 2 || s.Results().Len() != 1 ||
		s.Results().At(0).Name() != "" || s.TypeParams().Len() < 1 || s.TypeParams().Len() > 2 {
		return 0
	}
	input, callback := s.Params().At(0), s.Params().At(1)
	elem, result := eagerPushElem(input.Type()), eagerPushElem(s.Results().At(0).Type())
	if elem == nil || result == nil {
		return 0
	}
	op := pushMap
	var cbResult types.Type = result
	if elem == result {
		op, cbResult = pushFilter, types.Typ[types.Bool]
	}
	if op == pushMap && s.TypeParams().Len() != 2 || op == pushFilter && s.TypeParams().Len() != 1 ||
		!pushUnary(callback.Type(), elem, cbResult) {
		return 0
	}
	source, values := eagerPushDefine(p, f.Body.List[0])
	if source == nil || values == nil || c.exactImportedGeneric(p, values, "slices", "Values") == nil ||
		!sameSliceIndexObject(p, values.Args[0], input) || !types.Identical(pushSequenceElement(source.Type()), elem) {
		return 0
	}
	sink, transform := eagerPushDefine(p, f.Body.List[1])
	if sink == nil || transform == nil || len(transform.Args) != 2 || transform.Ellipsis.IsValid() ||
		!sameSliceIndexObject(p, transform.Args[0], source) || !types.Identical(pushSequenceElement(sink.Type()), result) {
		return 0
	}
	target, _ := p.Info.Uses[qualifiedGenericCallee(p.Info, transform.Fun)].(*types.Func)
	fwd, ok := ast.Unparen(transform.Args[1]).(*ast.FuncLit)
	if c.pushTransform(target) != op || !ok || !pushUnary(p.Info.TypeOf(fwd), elem, cbResult) {
		return 0
	}
	arg := p.Info.TypeOf(fwd).(*types.Signature).Params().At(0)
	pass := pushDirect(p, pushOneReturn(fwd.Body), callback)
	if pass == nil || !sameSliceIndexObject(p, pass.Args[0], arg) {
		return 0
	}
	ret, ok := f.Body.List[2].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return 0
	}
	tail, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if !ok {
		return 0
	}
	if op == pushFilter {
		if c.exactImportedGeneric(p, tail, "slices", "Collect") != nil && sameSliceIndexObject(p, tail.Args[0], sink) {
			return op
		}
		return 0
	}
	if c.exactImportedGenericArity(p, tail, "slices", "AppendSeq", 2) == nil ||
		!sameSliceIndexObject(p, tail.Args[1], sink) {
		return 0
	}
	makeCall, ok := ast.Unparen(tail.Args[0]).(*ast.CallExpr)
	if !ok || makeCall.Ellipsis.IsValid() || len(makeCall.Args) != 3 ||
		!sameSliceIndexObject(p, makeCall.Fun, types.Universe.Lookup("make")) ||
		!p.Info.Types[makeCall.Args[0]].IsType() || !types.Identical(p.Info.TypeOf(makeCall.Args[0]), s.Results().At(0).Type()) ||
		!liveSliceIntConstant(p, makeCall.Args[1], 0) {
		return 0
	}
	size := pushDirect(p, makeCall.Args[2], types.Universe.Lookup("cap"))
	if size == nil || !sameSliceIndexObject(p, size.Args[0], input) {
		return 0
	}
	return op
}

func (c *Compiler) collectEagerPushDecls() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[key] {
			continue
		}
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				f, ok := raw.(*ast.FuncDecl)
				if !ok || f.Type.TypeParams == nil {
					continue
				}
				if op := c.eagerPushDecl(p, f); op != 0 {
					fn := p.Info.Defs[f.Name].(*types.Func)
					c.pushSequences.eager[fn.Origin()] = op
				}
			}
		}
	}
}

// Stock bare %c dispatch converts the full int to uint64 first, refuses
// values above MaxRune, and AppendRune replaces surrogates. No width,
// flags, format string can vary, custom Formatter, or source execution.
func (c *Compiler) eagerPushRune(p *Package, x ast.Expr, param *types.Var) ast.Expr {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 2 || !c.standardFmtErrors {
		return nil
	}
	f := c.standardImportedFunc(p, call)
	if f == nil || f.Pkg().Path() != "fmt" || f != f.Pkg().Scope().Lookup("Sprintf") {
		return nil
	}
	format := p.Info.Types[call.Args[0]].Value
	arg := call.Args[1]
	if format == nil || format.Kind() != constant.String || constant.StringVal(format) != "%c" ||
		!types.Identical(p.Info.TypeOf(arg), types.Typ[types.Int]) || !pushCallbackScalar(p, arg, param) {
		return nil
	}
	return arg
}

func (c *Compiler) bindEagerPush(p *Package, call *ast.CallExpr, id *ast.Ident, d *genericDecl, ins types.Instance) {
	sig, ok := ins.Type.(*types.Signature)
	if !ok || len(call.Args) != 2 || call.Ellipsis.IsValid() || sig.Params().Len() != 2 || sig.Results().Len() != 1 {
		c.bad(id.Pos(), "unsupported", eagerPushFeature+" requires a direct slice and callback")
	}
	a, aok := types.Unalias(sig.Params().At(0).Type()).(*types.Slice)
	b, bok := types.Unalias(sig.Results().At(0).Type()).(*types.Slice)
	if !aok || !bok {
		c.bad(id.Pos(), "unsupported", eagerPushFeature+" requires unnamed slice headers")
	}
	input, out := a.Elem(), b.Elem()
	valid := func(t types.Type) bool { k := pushScalarTag(t); return k == types.Int || k == types.String }
	if !valid(input) || !valid(out) {
		c.bad(id.Pos(), "unsupported", eagerPushFeature+" currently supports builtin int and string slice elements")
	}
	cb, ok := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	if !ok {
		c.bad(call.Args[1].Pos(), "unsupported", eagerPushFeature+" requires a capture-free scalar callback literal")
	}
	var result types.Type = out
	if d.eagerPush == pushFilter {
		result = types.Typ[types.Bool]
	}
	if !pushUnary(p.Info.TypeOf(cb), input, result) {
		c.bad(cb.Pos(), "unsupported", eagerPushFeature+" callback signature differs")
	}
	value := pushOneReturn(cb.Body)
	param := p.Info.TypeOf(cb).(*types.Signature).Params().At(0)
	var runeArg ast.Expr
	if !pushCallbackScalar(p, value, param) {
		if d.eagerPush == pushMap && pushScalarTag(out) == types.String {
			runeArg = c.eagerPushRune(p, value, param)
		}
		if runeArg == nil {
			c.bad(cb.Pos(), "unsupported", eagerPushFeature+" requires a capture-free scalar callback literal")
		}
		if !c.pushSequences.runeFormat {
			c.qualifyEagerRuneFormatSources()
			c.pushSequences.runeFormat = true
		}
	}
	fn, _ := p.Info.Defs[id].(*types.Func)
	if fn == nil {
		fn, _ = p.Info.Uses[id].(*types.Func)
	}
	c.genericCalls[call] = &genericSpec{eagerPush: &eagerPushCall{
		op: d.eagerPush, target: fn, in: input, out: out, callback: cb, runeArg: runeArg,
	}, signature: sig}
}

func (e Emitter) emitEagerPush(call *ast.CallExpr, s *genericSpec) string {
	q := s.eagerPush
	sig := e.p.Info.TypeOf(q.callback).(*types.Signature)
	bound := sig.Params().At(0)
	var body string
	if q.runeArg != nil {
		body = "crate::go_push_seq::format_codepoint(" + e.eval(q.runeArg, types.Typ[types.Int]) + ")"
	} else {
		body = e.eval(pushOneReturn(q.callback.Body), sig.Results().At(0).Type())
	}
	typesText := e.valueType(q.in, call)
	if q.op == pushMap {
		typesText += ", " + e.valueType(q.out, call)
	}
	return "crate::" + packageName(q.target.Pkg().Path()) + "::" + name(q.target.Name()) + "::<" + typesText + ", _>(" +
		e.eval(call.Args[0], s.signature.Params().At(0).Type()) + ", Some(|" +
		e.object(bound, bound.Name()) + ": " + e.valueType(q.in, call) + "| " + body + "))"
}

// This remains a single stock fmt.Println, not a mocked Go Example result.
func (e Emitter) emitEagerPushExampleStrings(raw *ast.ExprStmt) string {
	if !e.example || (!e.c.eagerPushGraph() && !e.c.stockStringPrints[raw]) {
		return ""
	}
	call, ok := ast.Unparen(raw.X).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		!plainPrintlnIdentity(e.c.standardImportedFunc(e.p, call)) ||
		!types.Identical(e.p.Info.TypeOf(call.Args[0]), types.NewSlice(types.Typ[types.String])) {
		return ""
	}
	e.c.usesPlainSlicePrint = true
	return "{ let _g_slice = " + e.eval(call.Args[0], nil) + "; let mut _g_line = Vec::new(); crate::go_slice::append_print_strings(&mut _g_line, &_g_slice); _g_line.push(b'\\n'); crate::go_example::append(&_g_line); }\n"
}

func eagerPushRust(f *ast.FuncDecl, op pushOp) string {
	if op == pushMap {
		return fmt.Sprintf(`pub fn %s<T: Clone + Default,V: Clone + Default,F: Fn(T) -> V>(
    input: crate::go_slice::Slice<T>, mapper: Option<F>,
) -> crate::go_slice::Slice<V> {
    crate::go_push_seq::map_slice(input, mapper)
}
`, name(f.Name.Name))
	}
	return fmt.Sprintf(`pub fn %s<T: crate::go_push_seq::CollectElement,F: Fn(T) -> bool>(
    input: crate::go_slice::Slice<T>, predicate: Option<F>,
) -> crate::go_slice::Slice<T> {
    crate::go_push_seq::collect(&crate::go_push_seq::filter(crate::go_push_seq::values(input), predicate))
}
`, name(f.Name.Name))
}

const eagerPushMapRust = `
pub(crate) fn map_slice<T: Clone + Default,V: Clone + Default,F: Fn(T) -> V>(input: Slice<T>, mapper: Option<F>) -> Slice<V> {
    let len = input.len();
    // Go makes a non-nil output with capacity cap(input), even for nil
    // or empty input. Exactly len outputs will be written, so no growth
    // or observable intermediate header is required.
    let dst = Slice::make(len as usize, Some(input.cap() as usize));
    let mut i = 0;
    values(input).drive(&mut |value| {
        dst.set(i, mapper.as_ref().expect("call of nil mapper")(value));
        i += 1;
        true
    });
    dst
}
`

const eagerRuneFormatRust = `
pub(crate) fn format_codepoint(v: i64) -> crate::go_string::Str {
    let code = u32::try_from(v as u64).ok().and_then(char::from_u32).unwrap_or('\u{fffd}');
    let mut bytes = [0;4];
    crate::go_string::Str::new(code.encode_utf8(&mut bytes).as_bytes())
}
`
