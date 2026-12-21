package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Match one channel-producing expression in Go argument-evaluation order.
// Only the current bound endpoint may be moved, and staging builds proof
// data only: no runtime helper or command body is rendered here.
func (a *boundedChannels) proveSerialIntInput(p *serialIntPipelineProof, x ast.Expr, depth int) bool {
	if depth == 0 || !pipeIntChan(a.tv(x), true) {
		return false
	}
	if owner := a.v(x, false); owner != nil {
		return p.moveTail(owner)
	}
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	if !ok {
		return false
	}
	fn := a.pipeCall(call)
	if fn == nil {
		return false
	}
	if fn.Type().(*types.Signature).Variadic() {
		if len(call.Args) > serialIntMaxItems {
			return false
		}
		capacity, ok := a.pipeGeneratorCapacity(fn)
		if !ok {
			return false
		}
		values := make([]int64, 0, len(call.Args))
		for _, arg := range call.Args {
			value, ok := workerConstInt(a.e.p, arg)
			if !ok {
				return false
			}
			values = append(values, value)
		}
		return p.start(serialIntProducer{fn: fn, capacity: capacity, values: values})
	}
	if len(call.Args) != 1 {
		return false
	}
	spec, ok := a.pipeMapperSpec(fn)
	if !ok || !a.proveSerialIntInput(p, call.Args[0], depth-1) {
		return false
	}
	return p.addMapper(serialIntMapper{fn: fn, spec: spec})
}

func (a *boundedChannels) serialIntPrintArg(st ast.Stmt) ast.Expr {
	print := closeWorkerCall(st)
	if print == nil || print.Ellipsis.IsValid() || len(print.Args) != 1 ||
		!plainPrintlnIdentity(a.e.c.standardImportedFunc(a.e.p, print)) {
		return nil
	}
	return print.Args[0]
}

func (a *boundedChannels) proveSerialIntPipeline(main *ast.FuncDecl) *provedSerialIntPipeline {
	st := main.Body.List
	if len(a.funcs) < 3 || len(a.funcs) > serialIntMaxStages+1 ||
		len(st) == 0 || len(st) > serialIntMaxItems+serialIntMaxStages {
		return nil
	}
	mainFn, _ := a.e.p.Info.Defs[main.Name].(*types.Func)
	if mainFn == nil || a.funcs[mainFn] != main {
		return nil
	}
	var proof serialIntPipelineProof
	i := 0
	for ; i < len(st); i++ {
		bound, call := a.pipeBinding(st[i])
		if bound == nil {
			break
		}
		if !a.proveSerialIntInput(&proof, call, serialIntMaxStages) || !proof.nameTail(bound) {
			return nil
		}
	}
	if i == len(st) {
		return nil
	}
	if sink, ok := st[i].(*ast.RangeStmt); ok && i+1 == len(st) {
		if sink.Tok != token.DEFINE || sink.Value != nil || len(sink.Body.List) != 1 {
			return nil
		}
		item := a.v(sink.Key, true)
		value := a.serialIntPrintArg(sink.Body.List[0])
		if item == nil || !types.Identical(item.Type(), types.Typ[types.Int]) ||
			value == nil || a.v(value, false) != item ||
			!a.proveSerialIntInput(&proof, sink.X, serialIntMaxStages) {
			return nil
		}
		return proof.finish(mainFn, a.funcs, serialIntDrainRange, nil)
	}

	reads := make([]*types.Var, 0, len(st)-i)
	for _, stmt := range st[i:] {
		value := a.serialIntPrintArg(stmt)
		if value == nil {
			return nil
		}
		recv := closeWorkerRecv(value)
		if recv == nil {
			return nil
		}
		reads = append(reads, a.v(recv.X, false))
	}
	return proof.finish(mainFn, a.funcs, serialIntDrainReceives, reads)
}

// The renderer only accepts a finished plan. A receiver is always moved
// directly into the next scoped worker or consumed by the one proved sink.
func (a *boundedChannels) renderSerialIntPipeline(plan *provedSerialIntPipeline) map[*ast.FuncDecl]string {
	const dropFn = "::std::mem::drop"
	p, c := a.e.p, a.e.c
	member := func(fn *types.Func) string {
		return "crate::" + c.layoutPackageMember(p.ImportPath, fn, fn.Name())
	}
	src := plan.producer
	code := map[*ast.FuncDecl]string{
		a.funcs[src.fn]: a.renderPipeGenerator(src.fn, src.capacity, dropFn),
	}

	var body strings.Builder
	fmt.Fprintf(&body, "pub fn %s() {\nuse std::io::Write as _;\nstd::thread::scope(|scope| {\n", c.readableName(plan.main, plan.main.Name()))
	values := make([]string, 0, len(src.values))
	for _, n := range src.values {
		values = append(values, fmt.Sprintf("%di64", n))
	}
	fmt.Fprintf(&body, "let receiver_0 = %s(scope, vec![%s]);\n", member(src.fn), strings.Join(values, ", "))
	for i, stage := range plan.mappers {
		decl := a.funcs[stage.fn]
		if _, emitted := code[decl]; !emitted {
			code[decl] = a.renderPipeMapper(stage.fn, stage.spec, false, dropFn)
		}
		fmt.Fprintf(&body, "let receiver_%d = %s(scope, crate::go_int_pipeline::Input::Owned(receiver_%d));\n", i+1, member(stage.fn), i)
	}

	last := len(plan.mappers)
	switch plan.drain {
	case serialIntDrainRange:
		fmt.Fprintf(&body, "for value in receiver_%d {\nlet _ = writeln!(std::io::stdout().lock(), \"{}\", value);\n}\n", last)
	case serialIntDrainReceives:
		for range src.values {
			fmt.Fprintf(&body, "let value = receiver_%d.recv().expect(\"proved serial pipeline item\");\nlet _ = writeln!(std::io::stdout().lock(), \"{}\", value);\n", last)
		}
	}
	body.WriteString("});\n}\n")
	code[a.funcs[plan.main]] = body.String()
	return code
}
