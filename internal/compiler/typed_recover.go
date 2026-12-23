package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type typedRecoverPlan struct {
	entry   *ast.DeferStmt
	caught  *taggedErrorPlan
	outputs *types.Tuple
	result  *types.Var
	slots   map[*types.Var]string
}

// Certify a leading deferred catch of exactly one named string error,
// local to the function doing the catching. The rejected forms must not
// accidentally receive raw Rust unwind semantics.
func (e Emitter) planTypedRecover(f *ast.FuncDecl, sig *types.Signature) *typedRecoverPlan {
	var found []*ast.DeferStmt
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if s, ok := n.(*ast.DeferStmt); ok {
			found = append(found, s)
		}
		return true
	})
	if len(found) == 0 {
		return nil
	}
	d := found[0]
	fail := func(n ast.Node) {
		e.reject(n, "defer/recover requires one leading typed string-error recovery into a named result")
	}
	if len(found) != 1 || f.Body.List[0] != d || e.test || e.genericName != "" {
		fail(d)
	}
	lit, ok := ast.Unparen(d.Call.Fun).(*ast.FuncLit)
	if !ok || len(d.Call.Args) != 0 || d.Call.Ellipsis.IsValid() || len(lit.Body.List) != 2 {
		fail(d)
	}
	ds := e.p.Info.TypeOf(lit).(*types.Signature)
	if ds.Params().Len() != 0 || ds.Results().Len() != 0 {
		fail(d)
	}
	init, ok := lit.Body.List[0].(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		fail(d)
	}
	bind, ok := ast.Unparen(init.Lhs[0]).(*ast.Ident)
	get, call := ast.Unparen(init.Rhs[0]).(*ast.CallExpr)
	if !ok || !call || !e.recoverBuiltin(get, "recover", 0) {
		fail(d)
	}
	thrown := e.p.Info.Defs[bind]
	switchStmt, ok := lit.Body.List[1].(*ast.TypeSwitchStmt)
	if !ok || switchStmt.Init != nil || len(switchStmt.Body.List) != 3 {
		fail(d)
	}
	sw, ok := switchStmt.Assign.(*ast.AssignStmt)
	if !ok || sw.Tok != token.DEFINE || len(sw.Lhs) != 1 || len(sw.Rhs) != 1 {
		fail(d)
	}
	swID, ok := ast.Unparen(sw.Lhs[0]).(*ast.Ident)
	take, assert := ast.Unparen(sw.Rhs[0]).(*ast.TypeAssertExpr)
	if !ok || swID.Name == "_" || !assert || take.Type != nil || !e.recoverRef(take.X, thrown) {
		fail(d)
	}
	plan := &typedRecoverPlan{entry: d, outputs: sig.Results()}
	nilCase, otherwise := false, false
	for _, s := range switchStmt.Body.List {
		c := s.(*ast.CaseClause)
		dynamic := e.p.Info.Implicits[c]
		if dynamic == nil || len(c.Body) != 1 || len(c.List) > 1 {
			fail(c)
		}
		switch {
		case len(c.List) == 0:
			again, ok := c.Body[0].(*ast.ExprStmt)
			if !ok {
				fail(c)
			}
			p, ok := ast.Unparen(again.X).(*ast.CallExpr)
			if !ok || !e.recoverBuiltin(p, "panic", 1) || !e.recoverRef(p.Args[0], dynamic) {
				fail(c)
			}
			otherwise = true
		case e.nilLiteral(c.List[0]):
			r, ok := c.Body[0].(*ast.ReturnStmt)
			if !ok || len(r.Results) != 0 {
				fail(c)
			}
			nilCase = true
		default:
			tag := e.taggedErrorPlan(e.p.Info.TypeOf(c.List[0]))
			if tag == nil || !tag.stringValue || plan.caught != nil {
				fail(c)
			}
			assign, ok := c.Body[0].(*ast.AssignStmt)
			if !ok || assign.Tok != token.ASSIGN || len(assign.Lhs) != 1 || len(assign.Rhs) != 1 || !e.recoverRef(assign.Rhs[0], dynamic) {
				fail(c)
			}
			for i := 0; i < sig.Results().Len(); i++ {
				result := sig.Results().At(i)
				if e.recoverRef(assign.Lhs[0], result) && goError(result.Type()) {
					plan.result = result
				}
			}
			if plan.result == nil {
				fail(c)
			}
			plan.caught = tag
		}
	}
	if !nilCase || !otherwise || plan.caught == nil {
		fail(d)
	}
	resultByName := make(map[string]int, plan.outputs.Len())
	for i := 0; i < plan.outputs.Len(); i++ {
		named := plan.outputs.At(i)
		if named.Name() == "" || named.Name() == "_" {
			fail(d)
		}
		resultByName[named.Name()] = i
	}
	// Only the original named result gets a reserved Rust name. A
	// synthetic return store must reach it even inside a Rust scope
	// that declares a source variable with the same spelling.
	shadow := func(obj types.Object) {
		v, ok := obj.(*types.Var)
		if !ok || v.IsField() {
			return
		}
		i, ok := resultByName[v.Name()]
		if !ok || v == plan.outputs.At(i) {
			return
		}
		if plan.slots == nil {
			plan.slots = map[*types.Var]string{}
		}
		plan.slots[plan.outputs.At(i)] = fmt.Sprintf("_g_recover_slot%d", i)
	}
	for _, s := range f.Body.List[1:] {
		ast.Inspect(s, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.Ident:
				shadow(e.p.Info.Defs[n])
			case *ast.CaseClause:
				shadow(e.p.Info.Implicits[n])
			}
			if _, ok := n.(*ast.FuncLit); ok {
				fail(n)
			}
			if p, ok := n.(*ast.CallExpr); ok && e.recoverBuiltin(p, "recover", 0) {
				fail(p)
			}
			return true
		})
	}
	e.markTypedPanic()
	return plan
}

func (e Emitter) markTypedPanic() {
	e.c.usesTypedPanic = true
	e.c.typedPanicProduction = e.c.typedPanicProduction || e.production()
}

func (c *Compiler) hasNamedStringPanicType() bool {
	for _, plan := range c.taggedErrorPlans {
		if plan.stringValue {
			return true
		}
	}
	return false
}

func (e Emitter) recoverBuiltin(c *ast.CallExpr, want string, argc int) bool {
	if c == nil || len(c.Args) != argc || c.Ellipsis.IsValid() {
		return false
	}
	id, ok := ast.Unparen(c.Fun).(*ast.Ident)
	return ok && e.p.Info.ObjectOf(id) == types.Universe.Lookup(want)
}
func (e Emitter) recoverRef(x ast.Expr, obj types.Object) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	return ok && obj != nil && e.p.Info.ObjectOf(id) == obj
}

// In a crate carrying named-string panic payloads, guarding only the
// recovering function misses ordinary helpers it calls before recovering.
// Newly admitted fixture reads, private static lookups and closed testing.TB
// forwarding need the same fence, including ordinary helpers reached by tests.
// Test-only commands likewise newly admit the full graph of native test helpers.
func (e Emitter) needsNativeOrderFence() bool {
	// The new lexical control proof changes only this body. Do not
	// turn on operand-order checks merely because a dependency uses it.
	if e.localSwitchRestart != nil || e.forwardLocalLabels != nil {
		return true
	}
	return e.c.usesFixedStableUnique || e.c.recursiveScalarAny || e.c.plannedFrontendFeatureFor(plannedNativeOrder, nil) != nil || e.c.localSwitchClock != nil || e.c.testRecordVectorGraph || len(e.c.indexedReadonlyPointers) != 0 || len(e.c.indexedRecordSliceFields) != 0 || len(e.c.privateIntSnapshotCalls) != 0 || len(e.c.freshBufferFormats) != 0 || e.c.stockDurationGraph() || len(e.c.literalNumericCalls) != 0 || e.c.mapConsumerGraph() || len(e.c.scalarPointerPrintSites) != 0 || len(e.c.recordPrints) != 0 || len(e.c.errorPrints) != 0 || len(e.c.recursiveIntRecurrences) != 0 || e.c.linkedIntList != nil || e.c.statefulCounterGraph() || e.c.lexicalPaths != nil || e.c.stockByteBuiltinGraph() != "" || e.c.pointerValueMethodOrderGraph || len(e.c.copyBufferCalls) != 0 || len(e.c.exampleStreamCloses) != 0 || e.c.testFixtureReadOrder || e.c.closedLiteralTableOrder != nil && e.c.closedLiteralTableOrder.opaque || e.c.staticStringMapLookupOrder || e.c.stringPartitionOrder || e.c.closedTestTBOrder || e.c.plainAliasOrder || e.c.fixedFieldBitwiseOrder || e.c.anonScalarTestOrder || len(e.c.slicedUnsignedUpdates) != 0 || e.c.testAggregateSliceOrder || e.c.sortInterfaceOrder || e.c.testOnlyCommand != nil || len(e.c.nativePrintfs) != 0 || len(e.c.nominalStringerPrints) != 0 || len(e.c.nominalTextErrors) != 0
}
func (e Emitter) checkNamedPanicOperands(operands []ast.Expr, detail string) {
	if !e.skipPanicOrder && (e.c.hasNamedStringPanicType() || e.needsNativeOrderFence() || e.closedLiteralTableOrderOperands(operands)) {
		e.checkSiblingTrapOrder(operands, detail)
	}
}

// Arguments are eager whether the target is an emitted function or an
// adapter. Inline callback bodies and conversions are not additional
// evaluated arguments. Recursive/reporter and specially checked calls
// retain their operation-specific operand diagnostics.
func (e Emitter) checkNamedPanicCall(n *ast.CallExpr) {
	if e.skipPanicOrder || len(n.Args) == 0 {
		return
	}
	nativeFence := e.needsNativeOrderFence()
	var operands []ast.Expr
	if order := e.c.closedLiteralTableOrder; order != nil && !nativeFence {
		operands = append([]ast.Expr{n.Fun}, n.Args...)
		nativeFence = order.calls[n] || e.closedLiteralTableOrderOperands(operands)
	}
	if !e.c.hasNamedStringPanicType() && !nativeFence {
		return
	}
	fun := ast.Unparen(n.Fun)
	if sel, ok := fun.(*ast.SelectorExpr); ok && nativeFence && e.testHandle(sel.X) && e.typedTestNumericDiagnostic(n) {
		// The active harness handle is non-nil, not an ordinary Rust
		// receiver. Its formatter checks the actual arguments in order.
		return
	}
	switch x := fun.(type) {
	case *ast.IndexExpr:
		fun = ast.Unparen(x.X)
	case *ast.IndexListExpr:
		fun = ast.Unparen(x.X)
	}
	var obj types.Object
	switch x := fun.(type) {
	case *ast.Ident:
		obj = e.p.Info.ObjectOf(x)
	case *ast.SelectorExpr:
		obj = e.p.Info.ObjectOf(x.Sel)
	}
	switch fn := obj.(type) {
	case *types.Func:
		if fn.Pkg() == nil {
			return
		}
		if path := fn.Pkg().Path(); e.c.pkgs[path] == nil {
			switch path {
			case "cmp":
				if fn.Name() == "Compare" {
					return // compareExactOrdered checks both exact types
				}
			case "fmt":
				switch fn.Name() {
				case "Sprintf", "Errorf", "Println":
					return // use the formatter's actual evaluated arguments
				}
			}
		}
	case *types.Var:
		if e.closures[fn] == nil {
			return
		}
	default:
		return
	}
	if operands == nil {
		operands = append([]ast.Expr{n.Fun}, n.Args...)
	}
	if sel, ok := fun.(*ast.SelectorExpr); ok && nativeFence && e.testHandle(sel.X) {
		method := e.p.Info.Selections[sel]
		if method != nil && method.Kind() == types.MethodVal && standardTestT(method.Recv()) &&
			method.Obj().Pkg() != nil && method.Obj().Pkg().Path() == "testing" && method.Obj().Name() == "Error" {
			// This receiver is the active harness cell, not an indirect
			// Go pointer load. Keep every real argument in the order check.
			operands = n.Args
		}
	}
	e.checkSiblingTrapOrder(operands, "ordinary call mixes calls with potentially trapping operands")
}

func (e Emitter) typedRecoverReturn(n *ast.ReturnStmt) string {
	if len(n.Results) == 0 {
		return "return;\n"
	}
	p := e.typedRecover
	typesOut := make([]types.Type, p.outputs.Len())
	names := make([]string, len(typesOut))
	for i := range typesOut {
		typesOut[i] = p.outputs.At(i).Type()
		names[i] = fmt.Sprintf("_g_recover_ret%d", i)
	}
	// Evaluate every expression before rebinding the output slots. If one
	// expression panics, Go still exposes the values from before the return.
	// A competing operand trap can also replace the panic that Go recovers.
	e.checkSiblingTrapOrder(n.Results, "recovered return mixes calls with potentially trapping operands")
	value := ""
	if len(typesOut) == 1 && len(n.Results) == 1 {
		value = "(" + e.eval(n.Results[0], typesOut[0]) + ",)"
	} else {
		value = e.tupleValues(n.Results, typesOut, n)
	}
	lhs := strings.Join(names, ", ")
	if len(names) == 1 {
		lhs += ","
	}
	var b strings.Builder
	fmt.Fprintf(&b, "let (%s) = %s;\n", lhs, value)
	for i, local := range names {
		fmt.Fprintf(&b, "%s = %s;\n", e.object(p.outputs.At(i), p.outputs.At(i).Name()), local)
	}
	return b.String() + "return;\n"
}
func (e Emitter) typedRecoverBody(code string) string {
	plan := e.typedRecover
	return "let _g_caught = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {\n" + code +
		"}));\nif let Err(_g_payload) = _g_caught {\n" + fmt.Sprintf(
		"match crate::go_typed_panic::recover_named_str(_g_payload.as_ref(), %d) { Some(val) => %s = crate::go_error::new_str(%d, val), None => std::panic::resume_unwind(_g_payload) }\n",
		plan.caught.id, e.object(plan.result, plan.result.Name()), plan.caught.id) + "}\n" + e.naked + "\n"
}

const typedPanicRuntime = `#[cfg(not(panic = "unwind"))]
compile_error!("Go typed recovery requires Rust panic=unwind");

use crate::go_string::Str;
use std::any::Any;

// The Rust unwinder owns the byte string, not the generated single-thread
// Go String handle (which is Rc and intentionally not Send).
#[derive(Debug)]
pub struct NamedStringPanic {
    id:u32,
    pub name: &'static str,
    pub bytes:Vec<u8>,
}

pub(crate) fn panic_named_str(id:u32, name:&'static str, value:Str)->! {
    std::panic::resume_unwind(Box::new(NamedStringPanic{id,name,bytes:value.bytes().to_vec()}))
}

pub(crate) fn recover_named_str(payload:&(dyn Any+Send), id:u32)->Option<Str> {
    let value=payload.downcast_ref::<NamedStringPanic>()?;
    (value.id==id).then(||Str::new(&value.bytes))
}
`

const typedPanicTestRuntime = `
#[cfg(test)]
pub(crate) fn run_test(f: impl FnOnce()) {
    if let Err(payload) = std::panic::catch_unwind(std::panic::AssertUnwindSafe(f)) {
        // Only the terminal test boundary reports a named panic. A
        // matching recover remains quiet, and child test contexts can
        // propagate the original payload without printing it twice.
        if let Some(value) = payload.downcast_ref::<NamedStringPanic>() {
            use std::io::Write as _;
            let mut out = std::io::stderr().lock();
            let _ = write!(out, "Go panic ({}): ", value.name);
            let _ = out.write_all(&value.bytes);
            let _ = out.write_all(b"\n");
        }
        std::panic::resume_unwind(payload);
    }
}
`
