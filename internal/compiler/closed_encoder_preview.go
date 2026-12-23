package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type encoderPreviewPlan struct {
	declaration *ast.FuncDecl
	fresh       *ast.CompositeLit
	limit       *types.Var
	writer      *types.Var
	result      *types.Var
	encode      *ast.CallExpr
	recover     *ast.DeferStmt
	methods     map[*types.Func]string
	stop        map[*ast.CallExpr]bool
	callerSizes map[*ast.CallExpr]int64
}

func previewID(info *types.Info, x ast.Expr, def bool) types.Object {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil
	}
	if def {
		return info.Defs[id]
	}
	return info.Uses[id]
}

func previewCall(x ast.Expr) *ast.CallExpr {
	n, _ := ast.Unparen(x).(*ast.CallExpr)
	if n == nil || n.Ellipsis.IsValid() {
		return nil
	}
	return n
}

func previewBuiltin(info *types.Info, call *ast.CallExpr, name string, args int) bool {
	return call != nil && len(call.Args) == args && previewID(info, call.Fun, false) == types.Universe.Lookup(name)
}

func previewField(info *types.Info, x ast.Expr, owner *types.Var, field *types.Var) bool {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || previewID(info, s.X, false) != owner {
		return false
	}
	sel := info.Selections[s]
	return sel != nil && sel.Kind() == types.FieldVal && len(sel.Index()) == 1 && sel.Obj() == field
}

func previewDataWindow(info *types.Info, x ast.Expr, owner, data, off *types.Var, prefix bool) bool {
	s, _ := ast.Unparen(x).(*ast.SliceExpr)
	if s == nil || s.Slice3 || s.Max != nil || !previewField(info, s.X, owner, data) {
		return false
	}
	if prefix {
		return s.Low == nil && s.High != nil && previewField(info, s.High, owner, off)
	}
	return s.High == nil && s.Low != nil && previewField(info, s.Low, owner, off)
}

func previewReachedLimit(info *types.Info, test ast.Expr, owner, data, off *types.Var) bool {
	cmp, _ := ast.Unparen(test).(*ast.BinaryExpr)
	if cmp == nil || cmp.Op != token.EQL || !previewField(info, cmp.X, owner, off) {
		return false
	}
	length := previewCall(cmp.Y)
	return previewBuiltin(info, length, "len", 1) && previewField(info, length.Args[0], owner, data)
}

func previewStop(info *types.Info, stop *ast.IfStmt, owner, data, off, copied *types.Var) *ast.CallExpr {
	if stop == nil || stop.Body == nil || stop.Else != nil || len(stop.Body.List) != 1 ||
		!previewReachedLimit(info, stop.Cond, owner, data, off) {
		return nil
	}
	if copied == nil {
		up, _ := stop.Init.(*ast.IncDecStmt)
		if up == nil || up.Tok != token.INC || !previewField(info, up.X, owner, off) {
			return nil
		}
	} else {
		up, _ := stop.Init.(*ast.AssignStmt)
		if up == nil || up.Tok != token.ADD_ASSIGN || len(up.Lhs) != 1 || len(up.Rhs) != 1 ||
			!previewField(info, up.Lhs[0], owner, off) || previewID(info, up.Rhs[0], false) != copied {
			return nil
		}
	}
	expr, _ := stop.Body.List[0].(*ast.ExprStmt)
	if expr == nil {
		return nil
	}
	panicCall := previewCall(expr.X)
	if !previewBuiltin(info, panicCall, "panic", 1) {
		return nil
	}
	empty, _ := ast.Unparen(panicCall.Args[0]).(*ast.CompositeLit)
	if empty == nil || len(empty.Elts) != 0 {
		return nil
	}
	t, _ := empty.Type.(*ast.StructType)
	if t == nil || t.Fields == nil || len(t.Fields.List) != 0 {
		return nil
	}
	return panicCall
}

func previewWriterMethod(info *types.Info, decl *ast.FuncDecl, method *types.Func, data, off *types.Var) (kind string, stop *ast.CallExpr) {
	if decl == nil || decl.Body == nil || method == nil {
		return "", nil
	}
	sig, _ := method.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || sig.Variadic() {
		return "", nil
	}
	r, body := sig.Recv(), decl.Body.List
	if method.Name() == "Bytes" {
		if len(body) != 1 || sig.Params().Len() != 0 || sig.Results().Len() != 1 || !goBytes(sig.Results().At(0).Type()) {
			return "", nil
		}
		ret, _ := body[0].(*ast.ReturnStmt)
		if ret != nil && len(ret.Results) == 1 && previewDataWindow(info, ret.Results[0], r, data, off, true) {
			return "bytes", nil
		}
		return "", nil
	}
	if len(body) != 3 || sig.Params().Len() != 1 {
		return "", nil
	}
	arg := sig.Params().At(0)
	ret, _ := body[2].(*ast.ReturnStmt)
	cond, _ := body[1].(*ast.IfStmt)
	if ret == nil {
		return "", nil
	}
	if method.Name() == "WriteByte" {
		set, _ := body[0].(*ast.AssignStmt)
		if set == nil || set.Tok != token.ASSIGN || len(set.Lhs) != 1 || len(set.Rhs) != 1 ||
			previewID(info, set.Rhs[0], false) != arg || len(ret.Results) != 1 ||
			previewID(info, ret.Results[0], false) != types.Universe.Lookup("nil") ||
			!types.Identical(arg.Type(), types.Typ[types.Byte]) || sig.Results().Len() != 1 ||
			!goError(sig.Results().At(0).Type()) {
			return "", nil
		}
		i, _ := ast.Unparen(set.Lhs[0]).(*ast.IndexExpr)
		if i == nil || !previewField(info, i.X, r, data) || !previewField(info, i.Index, r, off) {
			return "", nil
		}
		if mark := previewStop(info, cond, r, data, off, nil); mark != nil {
			return "write_byte", mark
		}
		return "", nil
	}
	switch method.Name() {
	case "Write":
		if !goBytes(arg.Type()) {
			return "", nil
		}
		kind = "write"
	case "WriteString":
		if !types.Identical(arg.Type(), types.Typ[types.String]) {
			return "", nil
		}
		kind = "write_string"
	default:
		return "", nil
	}
	bind, _ := body[0].(*ast.AssignStmt)
	if bind == nil || bind.Tok != token.DEFINE || len(bind.Lhs) != 1 || len(bind.Rhs) != 1 ||
		len(ret.Results) != 2 || sig.Results().Len() != 2 || !goError(sig.Results().At(1).Type()) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
		return "", nil
	}
	count, _ := previewID(info, bind.Lhs[0], true).(*types.Var)
	copy := previewCall(bind.Rhs[0])
	if count == nil || !previewBuiltin(info, copy, "copy", 2) ||
		!previewDataWindow(info, copy.Args[0], r, data, off, false) ||
		previewID(info, copy.Args[1], false) != arg || previewID(info, ret.Results[0], false) != count ||
		previewID(info, ret.Results[1], false) != types.Universe.Lookup("nil") {
		return "", nil
	}
	if mark := previewStop(info, cond, r, data, off, count); mark != nil {
		return kind, mark
	}
	return "", nil
}

func previewAttachedBytes(info *types.Info, d *ast.DeferStmt, result, writer *types.Var, bytesMethod *types.Func) bool {
	if d == nil || d.Call == nil || len(d.Call.Args) != 0 || d.Call.Ellipsis.IsValid() {
		return false
	}
	lit, _ := ast.Unparen(d.Call.Fun).(*ast.FuncLit)
	if lit == nil || lit.Body == nil || len(lit.Body.List) != 2 {
		return false
	}
	pop, _ := lit.Body.List[0].(*ast.AssignStmt)
	save, _ := lit.Body.List[1].(*ast.AssignStmt)
	if pop == nil || pop.Tok != token.ASSIGN || len(pop.Lhs) != 1 || len(pop.Rhs) != 1 ||
		save == nil || save.Tok != token.ASSIGN || len(save.Lhs) != 1 || len(save.Rhs) != 1 {
		return false
	}
	blank, _ := ast.Unparen(pop.Lhs[0]).(*ast.Ident)
	if blank == nil || blank.Name != "_" || !previewBuiltin(info, previewCall(pop.Rhs[0]), "recover", 0) ||
		previewID(info, save.Lhs[0], false) != result {
		return false
	}
	value := previewCall(save.Rhs[0])
	if value == nil || len(value.Args) != 0 {
		return false
	}
	s, _ := ast.Unparen(value.Fun).(*ast.SelectorExpr)
	if s == nil || previewID(info, s.X, false) != writer {
		return false
	}
	sel := info.Selections[s]
	return sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) == 1 && sel.Obj() == bytesMethod
}

func planEncoderPreview(p *Package, f *ast.FuncDecl, owners *closedEncoderWriterPlan) *encoderPreviewPlan {
	if p == nil || p.Info == nil || p.Type == nil || f == nil || f.Recv != nil || f.Body == nil ||
		len(f.Body.List) != 4 || owners == nil || owners.local == nil {
		return nil
	}
	info := p.Info
	obj, _ := info.Defs[f.Name].(*types.Func)
	if obj == nil || obj.Exported() || obj.Pkg() != p.Type {
		return nil
	}
	sig, _ := obj.Type().(*types.Signature)
	if sig == nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 2 ||
		!types.Identical(sig.Params().At(1).Type(), types.Typ[types.Int]) || sig.Results().Len() != 1 ||
		sig.Results().At(0).Name() == "" || sig.Results().At(0).Name() == "_" || !goBytes(sig.Results().At(0).Type()) {
		return nil
	}
	st, _ := owners.local.Underlying().(*types.Struct)
	if st == nil || st.NumFields() != 2 {
		return nil
	}
	data, off := st.Field(0), st.Field(1)
	plan := &encoderPreviewPlan{
		declaration: f,
		limit: sig.Params().At(1), result: sig.Results().At(0),
		methods: make(map[*types.Func]string), stop: make(map[*ast.CallExpr]bool),
		callerSizes: make(map[*ast.CallExpr]int64),
	}
	var bytesMethod *types.Func
	seen := make(map[string]bool)
	for _, file := range p.Files {
		for _, declaration := range file.Decls {
			d, _ := declaration.(*ast.FuncDecl)
			if d == nil || d.Recv == nil {
				continue
			}
			m, _ := info.Defs[d.Name].(*types.Func)
			if m == nil {
				return nil
			}
			ms, _ := m.Type().(*types.Signature)
			if ms == nil || ms.Recv() == nil || !encoderOwnedPtr(ms.Recv().Type(), owners.local) {
				continue
			}
			kind, stop := previewWriterMethod(info, d, m, data, off)
			if kind == "" || seen[kind] {
				return nil
			}
			seen[kind] = true
			plan.methods[m] = kind
			if kind == "bytes" {
				bytesMethod = m
			} else {
				plan.stop[stop] = true
			}
		}
	}
	if bytesMethod == nil || len(plan.methods) != 4 || len(plan.stop) != 3 {
		return nil
	}
	init, _ := f.Body.List[0].(*ast.AssignStmt)
	if init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		return nil
	}
	plan.writer, _ = previewID(info, init.Lhs[0], true).(*types.Var)
	addr, _ := ast.Unparen(init.Rhs[0]).(*ast.UnaryExpr)
	if plan.writer == nil || !encoderOwnedPtr(plan.writer.Type(), owners.local) || addr == nil || addr.Op != token.AND {
		return nil
	}
	plan.fresh, _ = ast.Unparen(addr.X).(*ast.CompositeLit)
	if plan.fresh == nil || len(plan.fresh.Elts) != 1 || !types.Identical(info.TypeOf(plan.fresh), owners.local) {
		return nil
	}
	fresh, _ := plan.fresh.Elts[0].(*ast.KeyValueExpr)
	if fresh == nil || previewID(info, fresh.Key, false) != data {
		return nil
	}
	makebuf := previewCall(fresh.Value)
	if !previewBuiltin(info, makebuf, "make", 2) || !info.Types[makebuf.Args[0]].IsType() ||
		!goBytes(info.TypeOf(makebuf)) || previewID(info, makebuf.Args[1], false) != plan.limit {
		return nil
	}
	plan.recover, _ = f.Body.List[1].(*ast.DeferStmt)
	if !previewAttachedBytes(info, plan.recover, plan.result, plan.writer, bytesMethod) {
		return nil
	}
	invoke, _ := f.Body.List[2].(*ast.ExprStmt)
	returned, _ := f.Body.List[3].(*ast.ReturnStmt)
	if invoke == nil || returned == nil || len(returned.Results) != 0 {
		return nil
	}
	plan.encode = previewCall(invoke.X)
	if plan.encode == nil || len(plan.encode.Args) != 1 || previewID(info, plan.encode.Args[0], false) != sig.Params().At(0) {
		return nil
	}
	m, _ := ast.Unparen(plan.encode.Fun).(*ast.SelectorExpr)
	if m == nil {
		return nil
	}
	target, _ := ast.Unparen(m.X).(*ast.UnaryExpr)
	if target == nil || target.Op != token.AND {
		return nil
	}
	ownerLiteral, _ := ast.Unparen(target.X).(*ast.CompositeLit)
	box := owners.boxes[ownerLiteral]
	if box.family != encoderWriterLocal || previewID(info, box.expression, false) != plan.writer {
		return nil
	}
	for _, file := range p.Files {
		parents := parentNodes(file)
		for q := range ast.Preorder(file) {
			id, _ := q.(*ast.Ident)
			if id == nil {
				continue
			}
			used := info.Uses[id]
			if used == owners.local.Obj() {
				host := fixtureOuter(id, parents)
				if !encoderOwnerTypeUse(id, parents, owners.local, info) {
					return nil
				}
				if v, literal := parents[host].(*ast.CompositeLit); literal && v != plan.fresh {
					return nil
				}
			}
			if used != obj {
				continue
			}
			host := fixtureOuter(id, parents)
			call, _ := parents[host].(*ast.CallExpr)
			if call == nil || call.Fun != host || call.Ellipsis.IsValid() || len(call.Args) != 2 {
				return nil
			}
			v := info.Types[call.Args[1]].Value
			if v == nil || v.Kind() != constant.Int {
				return nil
			}
			n, ok := constant.Int64Val(v)
			if !ok || n <= 0 || n > 64 {
				return nil
			}
			plan.callerSizes[call] = n
		}
	}
	if len(plan.callerSizes) == 0 {
		return nil
	}
	return plan
}

const encoderPreviewWriterRuntime = `
#[cfg(not(panic = "unwind"))]
compile_error!("the admitted Go encoder preview requires Rust panic=unwind");

use std::any::Any;
use std::cell::Cell;
use std::rc::Rc;
use crate::go_io::{GError, WriteResult};
use crate::go_slice::Slice;
use crate::go_string::Str;

#[derive(Clone)]
pub(crate) struct PreviewWriter(Rc<PreviewStorage>);

struct PreviewStorage {
    data: Slice<u8>,
    off: Cell<usize>,
}

// The stock private cap stop does not run Rust's terminal panic hook.
struct ReachedPreviewCapacity;

impl PreviewWriter {
    fn new(cap: i64) -> Self {
        let n = usize::try_from(cap).expect("positive proved preview size");
        assert!((1..=64).contains(&n), "proved preview size");
        Self(Rc::new(PreviewStorage { data: Slice::make(n, None), off: Cell::new(0) }))
    }

    fn commit(&self, count: usize) {
        let end = self.0.off.get() + count;
        self.0.off.set(end);
        if end == self.0.data.len() as usize {
            std::panic::resume_unwind(Box::new(ReachedPreviewCapacity));
        }
    }

    pub(crate) fn write(&self, input: Slice<u8>) -> WriteResult {
        let target = self.0.data.view(Some(self.0.off.get()), None, None);
        let n = target.copy_from(input);
        self.commit(n as usize);
        (n, None)
    }

    pub(crate) fn write_byte(&self, byte: u8) -> GError {
        self.0.data.set(self.0.off.get(), byte);
        self.commit(1);
        None
    }

    pub(crate) fn write_string(&self, string: Str) -> WriteResult {
        let target = self.0.data.view(Some(self.0.off.get()), None, None);
        let n = target.write_prefix(string.bytes());
        self.commit(n as usize);
        (n, None)
    }

    pub(crate) fn bytes(&self) -> Slice<u8> {
        self.0.data.view(None, Some(self.0.off.get()), None)
    }
}

// Only a downstream complete Go panic-domain certificate may call this
// frame. The generated predicate identifies the other actual Go panic
// payload ABI(s) reachable from this encoder. Never swallow a host Rust
// panic just because the original deferred handler uses bare recover().
pub(crate) fn bounded_encoder_preview(
    cap: i64,
    encode: impl FnOnce(PreviewWriter),
    actual_go_panic: fn(&(dyn Any + Send)) -> bool,
) -> Slice<u8> {
    let w = PreviewWriter::new(cap);
    if let Err(payload) = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| encode(w.clone()))) {
        if !payload.is::<ReachedPreviewCapacity>() && !actual_go_panic(payload.as_ref()) {
            std::panic::resume_unwind(payload);
        }
    }
    w.bytes()
}
`
