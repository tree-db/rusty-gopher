package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strconv"
	"strings"
)

// Closed integer pipelines match Go objects and capabilities, not
// function names or observed traces. A separately sealed serial shape has
// one consumer per stage. The existing sync shapes have shared-input
// mappers, a WaitGroup-closing fan-in, and full-drain or cancelling sinks.
type boundedIntPipeline struct {
	code    map[*ast.FuncDecl]string
	imports map[*ast.ImportSpec]bool
}

func (c *Compiler) collectBoundedIntPipeline() {
	if len(c.pkgs) != 1 || c.pkgs["sync"] != nil || c.pkgs["fmt"] != nil {
		return
	}
	for k, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[k] {
			return
		}
		a := &boundedChannels{e: Emitter{c: c, p: p}, funcs: map[*types.Func]*ast.FuncDecl{}}
		imports := map[*ast.ImportSpec]bool{}
		var main *ast.FuncDecl
		for _, f := range p.Files {
			physical := c.fs.File(f.Pos())
			if physical == nil || strings.HasSuffix(filepath.Base(physical.Name()), "_test.go") {
				return
			}
			for _, g := range f.Comments {
				for _, comment := range g.List {
					if strings.HasPrefix(comment.Text, "//go:") {
						return
					}
				}
			}
			for _, d := range f.Decls {
				switch n := d.(type) {
				case *ast.GenDecl:
					if n.Tok != token.IMPORT {
						return
					}
					for _, item := range n.Specs {
						im := item.(*ast.ImportSpec)
						path, err := strconv.Unquote(im.Path.Value)
						if err != nil || (path != "sync" && path != "fmt") || im.Name != nil && (im.Name.Name == "_" || im.Name.Name == ".") {
							return
						}
						if path == "sync" {
							imports[im] = true
						}
					}
				case *ast.FuncDecl:
					fn, ok := p.Info.Defs[n.Name].(*types.Func)
					if !ok || fn.Exported() || n.Name.Name == "init" || n.Recv != nil || n.Type.TypeParams != nil || n.Body == nil {
						return
					}
					a.funcs[fn] = n
					if n.Name.Name == "main" {
						main = n
					}
				default:
					return
				}
			}
		}
		if main == nil {
			return
		}
		var code map[*ast.FuncDecl]string
		if len(imports) == 0 {
			if plan := a.proveSerialIntPipeline(main); plan != nil {
				code = a.renderSerialIntPipeline(plan)
			}
		} else if c.stockWorkerSync && len(a.funcs) == 4 {
			code = a.bindIntPipeline(main)
			if code == nil {
				code = a.bindIntCancelledPipeline(main)
			}
		}
		if code != nil {
			c.intPipeline = &boundedIntPipeline{code: code, imports: imports}
		}
	}
}

const pipeScopeParam = "scope: &'s std::thread::Scope<'s, 'e>"
const pipeRustReceiver = "std::sync::mpsc::Receiver<i64>"

func pipeIntChan(t types.Type, read bool) bool {
	ch := boundedChannelType(t)
	return ch != nil && types.Identical(ch.Elem(), types.Typ[types.Int]) && (!read || ch.Dir() != types.SendOnly)
}

func (a *boundedChannels) pipeResult(f *types.Func, variadic bool) *types.Signature {
	s := f.Type().(*types.Signature)
	if s.Variadic() != variadic || s.Params().Len() != 1 || s.Results().Len() != 1 || !pipeIntChan(s.Results().At(0).Type(), true) {
		return nil
	}
	return s
}

func (a *boundedChannels) pipeName(f *types.Func) string {
	return a.e.c.readableName(f, f.Name())
}

func (a *boundedChannels) pipeCall(call *ast.CallExpr) *types.Func {
	if call == nil || call.Ellipsis.IsValid() {
		return nil
	}
	f, _ := workerUse(a.e.p, call.Fun).(*types.Func)
	if a.funcs[f] == nil {
		return nil
	}
	return f
}

func (a *boundedChannels) pipeBinding(st ast.Stmt) (*types.Var, *ast.CallExpr) {
	d, ok := closeWorkerShort(st)
	if !ok || len(d.Lhs) != 1 {
		return nil, nil
	}
	v := a.v(d.Lhs[0], true)
	q, _ := ast.Unparen(d.Rhs[0]).(*ast.CallExpr)
	if v == nil || !pipeIntChan(v.Type(), true) || a.pipeCall(q) == nil {
		return nil, nil
	}
	return v, q
}

func (a *boundedChannels) bindIntPipeline(main *ast.FuncDecl) map[*ast.FuncDecl]string {
	st := main.Body.List
	if len(st) < 3 || len(st) > 11 {
		return nil
	}
	src, genCall := a.pipeBinding(st[0])
	gen := a.pipeCall(genCall)
	if gen == nil || a.funcs[gen] == main || len(genCall.Args) > 4096 {
		return nil
	}
	genCode, ok := a.pipeGenerator(gen)
	if !ok {
		return nil
	}
	var numbers []string
	for _, arg := range genCall.Args {
		n, ok := workerConstInt(a.e.p, arg)
		if !ok {
			return nil
		}
		numbers = append(numbers, fmt.Sprintf("%di64", n))
	}

	sink, ok := st[len(st)-1].(*ast.RangeStmt)
	if !ok || sink.Tok != token.DEFINE || sink.Value != nil || len(sink.Body.List) != 1 {
		return nil
	}
	item := a.v(sink.Key, true)
	if item == nil || !types.Identical(item.Type(), types.Typ[types.Int]) {
		return nil
	}
	print := closeWorkerCall(sink.Body.List[0])
	if print == nil || print.Ellipsis.IsValid() || len(print.Args) != 1 || a.v(print.Args[0], false) != item ||
		!plainPrintlnIdentity(a.e.c.standardImportedFunc(a.e.p, print)) {
		return nil
	}
	end := len(st) - 1
	mergeCall, direct := ast.Unparen(sink.X).(*ast.CallExpr)
	if !direct {
		if end < 3 {
			return nil
		}
		v, call := a.pipeBinding(st[end-1])
		if v == nil || a.v(sink.X, false) != v {
			return nil
		}
		mergeCall, end = call, end-1
	}
	merge := a.pipeCall(mergeCall)
	if merge == nil || merge == gen || a.funcs[merge] == main || len(mergeCall.Args) != end-1 || end < 2 || end > 9 {
		return nil
	}
	mergeCode, ok := a.pipeMerge(merge)
	if !ok {
		return nil
	}
	var mapper *types.Func
	maps := map[*types.Var]bool{}
	var order []*types.Var
	for _, stmt := range st[1:end] {
		v, call := a.pipeBinding(stmt)
		fn := a.pipeCall(call)
		if v == nil || fn == nil || fn == gen || fn == merge || a.funcs[fn] == main ||
			len(call.Args) != 1 || a.v(call.Args[0], false) != src || mapper != nil && fn != mapper {
			return nil
		}
		mapper = fn
		order = append(order, v)
		maps[v] = true
	}
	mapCode, ok := a.pipeMapper(mapper)
	if !ok {
		return nil
	}
	var inputs []string
	for _, arg := range mergeCall.Args {
		v := a.v(arg, false)
		if !maps[v] {
			return nil // reject alias/repeated/missing/orphaned map output
		}
		delete(maps, v)
		inputs = append(inputs, "crate::go_int_pipeline::Input::Owned("+boundedChannelVar(v)+")")
	}
	if len(maps) != 0 {
		return nil
	}

	p, c := a.e.p, a.e.c
	member := func(f *types.Func) string { return "crate::" + c.layoutPackageMember(p.ImportPath, f, f.Name()) }
	var b strings.Builder
	fmt.Fprintf(&b, "pub fn %s() {\nuse std::io::Write as _;\nstd::thread::scope(|scope| {\n", c.readableName(p.Info.Defs[main.Name], main.Name.Name))
	fmt.Fprintf(&b, "let source = %s(scope, vec![%s]);\n", member(gen), strings.Join(numbers, ", "))
	use := "crate::go_int_pipeline::Input::Owned(source)"
	if len(order) > 1 {
		b.WriteString("let source = std::sync::Arc::new(std::sync::Mutex::new(source));\n")
		use = "crate::go_int_pipeline::Input::Shared(source.clone())"
	}
	for _, v := range order {
		fmt.Fprintf(&b, "let %s = %s(scope, %s);\n", boundedChannelVar(v), member(mapper), use)
	}
	fmt.Fprintf(&b, "let output = %s(scope, vec![%s]);\nfor value in output {\nlet _ = writeln!(std::io::stdout().lock(), \"{}\", value);\n}\n});\n}\n",
		member(merge), strings.Join(inputs, ", "))
	return map[*ast.FuncDecl]string{main: b.String(), a.funcs[gen]: genCode, a.funcs[mapper]: mapCode, a.funcs[merge]: mergeCode}
}

func (a *boundedChannels) pipeGoBody(st ast.Stmt) []ast.Stmt {
	g, ok := st.(*ast.GoStmt)
	if !ok || len(g.Call.Args) != 0 || g.Call.Ellipsis.IsValid() {
		return nil
	}
	f, ok := ast.Unparen(g.Call.Fun).(*ast.FuncLit)
	if !ok || f.Type.Params.NumFields() != 0 || f.Type.Results.NumFields() != 0 {
		return nil
	}
	return f.Body.List
}

func (a *boundedChannels) pipeReturned(st ast.Stmt, channel *types.Var) bool {
	r, ok := st.(*ast.ReturnStmt)
	return ok && len(r.Results) == 1 && a.v(r.Results[0], false) == channel
}

func (a *boundedChannels) pipeClosed(st ast.Stmt, channel *types.Var) bool {
	return a.pipeCloseCall(closeWorkerCall(st), channel)
}

func (a *boundedChannels) pipeCloseCall(q *ast.CallExpr, channel *types.Var) bool {
	return q != nil && !q.Ellipsis.IsValid() && len(q.Args) == 1 && a.isBuiltin(q.Fun, "close") && a.v(q.Args[0], false) == channel
}

func (a *boundedChannels) pipeRangeSend(st ast.Stmt, input, out *types.Var, slice bool) (*types.Var, ast.Expr) {
	r, ok := st.(*ast.RangeStmt)
	if !ok || r.Tok != token.DEFINE || len(r.Body.List) != 1 || a.v(r.X, false) != input {
		return nil, nil
	}
	var item *types.Var
	if slice {
		blank, ok := ast.Unparen(r.Key).(*ast.Ident)
		if !ok || blank.Name != "_" {
			return nil, nil
		}
		item = a.v(r.Value, true)
	} else if r.Value == nil {
		item = a.v(r.Key, true)
	}
	send, ok := r.Body.List[0].(*ast.SendStmt)
	if !ok || item == nil || a.v(send.Chan, false) != out {
		return nil, nil
	}
	return item, send.Value
}

func (a *boundedChannels) pipeGeneratorCapacity(f *types.Func) (int64, bool) {
	sig := a.pipeResult(f, true)
	st := a.funcs[f].Body.List
	if sig == nil || len(st) != 3 {
		return 0, false
	}
	input := sig.Params().At(0)
	s, ok := types.Unalias(input.Type()).(*types.Slice)
	if !ok || !types.Identical(s.Elem(), types.Typ[types.Int]) {
		return 0, false
	}
	out, capacity := a.workerQueue(st[0], types.Typ[types.Int])
	worker := a.pipeGoBody(st[1])
	if out == nil || len(worker) != 2 || !a.pipeReturned(st[2], out) || !a.pipeClosed(worker[1], out) {
		return 0, false
	}
	item, payload := a.pipeRangeSend(worker[0], input, out, true)
	if item == nil || a.v(payload, false) != item {
		return 0, false
	}
	return capacity, true
}

func (a *boundedChannels) pipeGenerator(f *types.Func) (string, bool) {
	capacity, ok := a.pipeGeneratorCapacity(f)
	if !ok {
		return "", false
	}
	return a.renderPipeGenerator(f, capacity, "drop"), true
}

func (a *boundedChannels) renderPipeGenerator(f *types.Func, capacity int64, dropFn string) string {
	return fmt.Sprintf("pub fn %s<'s, 'e>(%s, values: Vec<i64>) -> %s {\nlet (tx, rx) = std::sync::mpsc::sync_channel(%d);\nscope.spawn(move || {\nfor value in values { tx.send(value).expect(\"proved source receiver\"); }\n%s(tx);\n});\nrx\n}\n",
		a.pipeName(f), pipeScopeParam, pipeRustReceiver, capacity, dropFn)
}

func (a *boundedChannels) pipeMapper(f *types.Func) (string, bool) {
	return a.pipeMapperSchedule(f, false)
}

func (a *boundedChannels) pipeMapperSchedule(f *types.Func, detached bool) (string, bool) {
	spec, ok := a.pipeMapperSpec(f)
	if !ok {
		return "", false
	}
	return a.renderPipeMapper(f, spec, detached, "drop"), true
}

type intPipeMapperSpec struct {
	capacity int64
	value    string
}

func (a *boundedChannels) pipeMapperSpec(f *types.Func) (intPipeMapperSpec, bool) {
	sig := a.pipeResult(f, false)
	st := a.funcs[f].Body.List
	if sig == nil || len(st) != 3 || !pipeIntChan(sig.Params().At(0).Type(), true) {
		return intPipeMapperSpec{}, false
	}
	out, capacity := a.workerQueue(st[0], types.Typ[types.Int])
	worker := a.pipeGoBody(st[1])
	if out == nil || len(worker) != 2 || !a.pipeReturned(st[2], out) || !a.pipeClosed(worker[1], out) {
		return intPipeMapperSpec{}, false
	}
	item, payload := a.pipeRangeSend(worker[0], sig.Params().At(0), out, false)
	if item == nil {
		return intPipeMapperSpec{}, false
	}
	v, ok := a.closeProducerExpr(payload, map[*types.Var]string{item: "value"}, 16)
	if !ok {
		return intPipeMapperSpec{}, false
	}
	return intPipeMapperSpec{capacity: capacity, value: v}, true
}

func (a *boundedChannels) renderPipeMapper(f *types.Func, spec intPipeMapperSpec, detached bool, dropFn string) string {
	if detached {
		return fmt.Sprintf("pub fn %s(input: crate::go_int_pipeline::Input) -> %s {\nlet (tx, rx) = std::sync::mpsc::sync_channel(%d);\ndrop(std::thread::spawn(move || {\nwhile let Ok(value) = input.receive() { tx.send(%s).expect(\"proved mapper receiver\"); }\ndrop(tx);\n}));\nrx\n}\n",
			a.pipeName(f), pipeRustReceiver, spec.capacity, spec.value)
	}
	return fmt.Sprintf("pub fn %s<'s, 'e>(%s, input: crate::go_int_pipeline::Input) -> %s {\nlet (tx, rx) = std::sync::mpsc::sync_channel(%d);\nscope.spawn(move || {\nwhile let Ok(value) = input.receive() { tx.send(%s).expect(\"proved mapper receiver\"); }\n%s(tx);\n});\nrx\n}\n",
		a.pipeName(f), pipeScopeParam, pipeRustReceiver, spec.capacity, spec.value, dropFn)
}

func (a *boundedChannels) pipeWaitGroup(st ast.Stmt) *types.Var {
	d, ok := st.(*ast.DeclStmt)
	if !ok {
		return nil
	}
	g, ok := d.Decl.(*ast.GenDecl)
	if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil
	}
	spec := g.Specs[0].(*ast.ValueSpec)
	if len(spec.Names) != 1 || len(spec.Values) != 0 || spec.Type == nil {
		return nil
	}
	v := a.v(spec.Names[0], true)
	if v == nil {
		return nil
	}
	t, ok := types.Unalias(v.Type()).(*types.Named)
	if !ok || t.Obj().Pkg() == nil || t.Obj().Pkg().Path() != "sync" || t.Obj().Pkg().Scope().Lookup("WaitGroup") != t.Obj() {
		return nil
	}
	return v
}

func (a *boundedChannels) pipeWGMethod(call *ast.CallExpr, wg *types.Var, method string, arity int) bool {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != arity {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || a.v(sel.X, false) != wg {
		return false
	}
	use := a.e.p.Info.Selections[sel]
	if use == nil || use.Kind() != types.MethodVal {
		return false
	}
	fn, ok := use.Obj().(*types.Func)
	return ok && fn.Pkg() != nil && fn.Pkg().Path() == "sync" && fn.Name() == method &&
		types.Identical(fn.Type().(*types.Signature).Recv().Type(), types.NewPointer(wg.Type()))
}

func (a *boundedChannels) pipeMerge(f *types.Func) (string, bool) {
	return a.pipeMergeSchedule(f, false, false)
}

func (a *boundedChannels) pipeMergeSchedule(f *types.Func, cancelled, stop bool) (string, bool) {
	var sig *types.Signature
	var signal *types.Var
	var input *types.Var
	if cancelled {
		sig = f.Type().(*types.Signature)
		if !sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
			!pipeIntChan(sig.Results().At(0).Type(), true) || !pipeSignalType(sig.Params().At(0).Type(), types.RecvOnly) {
			return "", false
		}
		signal, input = sig.Params().At(0), sig.Params().At(1)
	} else {
		sig = a.pipeResult(f, true)
		if sig == nil {
			return "", false
		}
		input = sig.Params().At(0)
	}
	st := a.funcs[f].Body.List
	if len(st) != 7 {
		return "", false
	}
	slice, ok := types.Unalias(input.Type()).(*types.Slice)
	if !ok || !pipeIntChan(slice.Elem(), true) {
		return "", false
	}
	wg := a.pipeWaitGroup(st[0])
	out, capacity := a.workerQueue(st[1], types.Typ[types.Int])
	if wg == nil || out == nil || (cancelled && capacity != 0) || !a.pipeReturned(st[6], out) {
		return "", false
	}
	def, ok := closeWorkerShort(st[2])
	if !ok || len(def.Lhs) != 1 {
		return "", false
	}
	forward := a.v(def.Lhs[0], true)
	fun, ok := ast.Unparen(def.Rhs[0]).(*ast.FuncLit)
	if forward == nil || !ok || len(fun.Body.List) != 2 {
		return "", false
	}
	forwardSig := a.tv(fun).(*types.Signature)
	if forwardSig.Variadic() || forwardSig.Params().Len() != 1 || forwardSig.Results().Len() != 0 ||
		!pipeIntChan(forwardSig.Params().At(0).Type(), true) {
		return "", false
	}
	body, done := fun.Body.List[0], closeWorkerCall(fun.Body.List[1])
	d, deferred := fun.Body.List[0].(*ast.DeferStmt)
	if deferred {
		body, done = fun.Body.List[1], d.Call
	}
	if !a.pipeWGMethod(done, wg, "Done", 0) || stop && !deferred {
		return "", false
	}
	param := forwardSig.Params().At(0)
	if cancelled {
		item, payload := a.pipeCancellationSend(body, param, out, signal, stop)
		if item == nil || a.v(payload, false) != item {
			return "", false
		}
	} else {
		item, payload := a.pipeRangeSend(body, param, out, false)
		if item == nil || a.v(payload, false) != item {
			return "", false
		}
	}
	add := closeWorkerCall(st[3])
	if !a.pipeWGMethod(add, wg, "Add", 1) {
		return "", false
	}
	length, ok := ast.Unparen(add.Args[0]).(*ast.CallExpr)
	if !ok || !a.isBuiltin(length.Fun, "len") || len(length.Args) != 1 || a.v(length.Args[0], false) != input {
		return "", false
	}
	loop, ok := st[4].(*ast.RangeStmt)
	if !ok || loop.Tok != token.DEFINE || a.v(loop.X, false) != input || len(loop.Body.List) != 1 {
		return "", false
	}
	blank, ok := ast.Unparen(loop.Key).(*ast.Ident)
	source := a.v(loop.Value, true)
	spawn, okSpawn := loop.Body.List[0].(*ast.GoStmt)
	if !ok || blank.Name != "_" || source == nil || !okSpawn || spawn.Call.Ellipsis.IsValid() ||
		a.v(spawn.Call.Fun, false) != forward || len(spawn.Call.Args) != 1 || a.v(spawn.Call.Args[0], false) != source {
		return "", false
	}
	closer := a.pipeGoBody(st[5])
	if len(closer) != 2 || !a.pipeWGMethod(closeWorkerCall(closer[0]), wg, "Wait", 0) || !a.pipeClosed(closer[1], out) {
		return "", false
	}
	if cancelled {
		// Only the final sink owns this receiver. Retirement wakes
		// every blocked forwarder. A returning forwarder also drops
		// its sole mapper receiver; a draining one keeps it alive.
		forward := "let _ = forwarding.send(value);"
		if stop {
			forward = "if forwarding.send(value).is_err() { break; }"
		}
		return fmt.Sprintf("pub fn %s(inputs: Vec<crate::go_int_pipeline::Input>) -> %s {\nlet (tx, rx) = std::sync::mpsc::sync_channel(%d);\nfor input in inputs {\nlet forwarding = tx.clone();\ndrop(std::thread::spawn(move || {\nwhile let Ok(value) = input.receive() { %s }\ndrop(forwarding);\n}));\n}\ndrop(tx);\nrx\n}\n",
			a.pipeName(f), pipeRustReceiver, capacity, forward), true
	}
	// Non-escaping send capabilities stand for the WaitGroup: an
	// initial owner survives all launches, and each forwarder's
	// capability expires exactly after its last send.
	return fmt.Sprintf("pub fn %s<'s, 'e>(%s, inputs: Vec<crate::go_int_pipeline::Input>) -> %s {\nlet (tx, rx) = std::sync::mpsc::sync_channel(%d);\nfor input in inputs {\nlet forwarding = tx.clone();\nscope.spawn(move || {\nwhile let Ok(value) = input.receive() { forwarding.send(value).expect(\"proved full fan-in drain\"); }\ndrop(forwarding);\n});\n}\ndrop(tx);\nrx\n}\n",
		a.pipeName(f), pipeScopeParam, pipeRustReceiver, capacity), true
}

const boundedIntPipelineRuntime = `
use std::sync::{Arc, Mutex, mpsc::{Receiver, RecvError}};

pub enum Input {
    Owned(Receiver<i64>),
    Shared(Arc<Mutex<Receiver<i64>>>),
}

impl Input {
    pub fn receive(&self) -> Result<i64, RecvError> {
        match self {
            Self::Owned(receiver) => receiver.recv(),
            Self::Shared(receiver) => {
                let held = receiver.lock().expect("non-panicking receive section");
                held.recv()
            }
        }
    } // any receive guard is gone before computation or output send
}
`
