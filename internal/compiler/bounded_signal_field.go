package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A buffered signal field is not a general channel-valued record ABI. The
// sealed command owns all of the records and runs without competing senders.
type boundedSignalField struct {
	record               *ast.TypeSpec
	method, main         *ast.FuncDecl
	typ                  *types.Named
	field                *types.Var
	fn                   *types.Func
	sent, unavailable    []*ast.CallExpr
	steps                []boundedSignalFieldStep
}

type boundedSignalFieldStepKind uint8

const (
	boundedSignalFieldMake boundedSignalFieldStepKind = iota + 1
	boundedSignalFieldTry
	boundedSignalFieldTake
	boundedSignalFieldPrint
)

type boundedSignalFieldStep struct {
	kind     boundedSignalFieldStepKind
	owner    *types.Var
	capacity int64
	print    *ast.CallExpr
}

func (a *boundedChannels) signalFieldPrint(st ast.Stmt) *ast.CallExpr {
	call := closeWorkerCall(st)
	if call == nil || !a.isBuiltin(call.Fun, "println") || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return nil
	}
	value := a.e.p.Info.Types[ast.Unparen(call.Args[0])].Value
	if value == nil || value.Kind() != constant.String {
		return nil
	}
	return call
}

func (a *boundedChannels) proveBoundedSignalField(file *ast.File) *boundedSignalField {
	info := a.e.p.Info
	if len(file.Decls) != 3 || len(file.Imports) != 0 {
		return nil
	}
	var ts *ast.TypeSpec
	var method, main *ast.FuncDecl
	for _, decl := range file.Decls {
		switch n := decl.(type) {
		case *ast.GenDecl:
			if ts != nil || n.Tok != token.TYPE || len(n.Specs) != 1 {
				return nil
			}
			ts, _ = n.Specs[0].(*ast.TypeSpec)
		case *ast.FuncDecl:
			if n.Body == nil || n.Type.TypeParams != nil {
				return nil
			}
			if n.Recv == nil {
				if main != nil || n.Name.Name != "main" {
					return nil
				}
				main = n
			} else {
				if method != nil {
					return nil
				}
				method = n
			}
		default:
			return nil
		}
	}
	if ts == nil || method == nil || main == nil || ts.Assign.IsValid() || ts.TypeParams != nil {
		return nil
	}
	obj, ok := info.Defs[ts.Name].(*types.TypeName)
	if !ok || obj.IsAlias() || obj.Pkg() != a.e.p.Type || obj.Parent() != a.e.p.Type.Scope() {
		return nil
	}
	typ, ok := obj.Type().(*types.Named)
	if !ok {
		return nil
	}
	st, ok := typ.Underlying().(*types.Struct)
	if !ok || st.NumFields() != 1 || st.Tag(0) != "" || st.Field(0).Embedded() || st.Field(0).Name() == "_" {
		return nil
	}
	field := st.Field(0)
	channel, ok := types.Unalias(field.Type()).(*types.Chan)
	if !ok || channel.Dir() != types.SendRecv {
		return nil
	}
	if rust, _ := zeroChannelToken(channel.Elem()); rust != "()" {
		return nil
	}
	fn, ok := info.Defs[method.Name].(*types.Func)
	if !ok || fn.Pkg() != a.e.p.Type || len(method.Body.List) != 1 {
		return nil
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 0 ||
		sig.Recv() == nil || sig.Recv().Name() == "_" || !types.Identical(sig.Recv().Type(), types.NewPointer(typ)) {
		return nil
	}
	sel, ok := method.Body.List[0].(*ast.SelectStmt)
	if !ok || len(sel.Body.List) != 2 {
		return nil
	}
	plan := &boundedSignalField{record: ts, method: method, main: main, typ: typ, field: field, fn: fn}
	var hasSend, hasDefault bool
	for _, raw := range sel.Body.List {
		clause, ok := raw.(*ast.CommClause)
		if !ok || len(clause.Body) > 64 {
			return nil
		}
		var lines []*ast.CallExpr
		for _, stmt := range clause.Body {
			call := a.signalFieldPrint(stmt)
			if call == nil {
				return nil
			}
			lines = append(lines, call)
		}
		switch op := clause.Comm.(type) {
		case nil:
			if hasDefault {
				return nil
			}
			hasDefault, plan.unavailable = true, lines
		case *ast.SendStmt:
			lit, ok := ast.Unparen(op.Value).(*ast.CompositeLit)
			if hasSend || !ok || len(lit.Elts) != 0 || !types.Identical(info.TypeOf(lit), channel.Elem()) ||
				!statefulField(a.e.p, op.Chan, sig.Recv(), field) {
				return nil
			}
			hasSend, plan.sent = true, lines
		default:
			return nil
		}
	}
	mainFn, ok := info.Defs[main.Name].(*types.Func)
	if !ok || mainFn != a.e.p.Type.Scope().Lookup("main") || !hasSend || !hasDefault ||
		len(main.Body.List) < 2 || len(main.Body.List) > 64 {
		return nil
	}
	mainSig := mainFn.Type().(*types.Signature)
	if mainSig.Params().Len() != 0 || mainSig.Results().Len() != 0 || mainSig.Variadic() {
		return nil
	}
	// A different Go variable gets a different owned record and allocation.
	// No other form can expose a receiver or change the queue state.
	queues := map[*types.Var]*boundedQueue{}
	tried := false
	for _, stmt := range main.Body.List {
		if owner, value := statefulAssignment(a.e.p, stmt); owner != nil {
			address, ok := ast.Unparen(value).(*ast.UnaryExpr)
			if !ok || address.Op != token.AND || !types.Identical(owner.Type(), types.NewPointer(typ)) || queues[owner] != nil {
				return nil
			}
			lit, ok := ast.Unparen(address.X).(*ast.CompositeLit)
			if !ok || len(lit.Elts) != 1 || !types.Identical(info.TypeOf(lit), typ) {
				return nil
			}
			key, ok := lit.Elts[0].(*ast.KeyValueExpr)
			if !ok || workerUse(a.e.p, key.Key) != field {
				return nil
			}
			shape, cap := a.freshSignalChannel(key.Value)
			if shape == nil || !types.Identical(shape, channel) || cap == 0 {
				return nil
			}
			queues[owner] = &boundedQueue{capacity: int(cap)}
			plan.steps = append(plan.steps, boundedSignalFieldStep{kind: boundedSignalFieldMake, owner: owner, capacity: cap})
			continue
		}
		if call := a.signalFieldPrint(stmt); call != nil {
			plan.steps = append(plan.steps, boundedSignalFieldStep{kind: boundedSignalFieldPrint, print: call})
			continue
		}
		call := closeWorkerCall(stmt)
		if call != nil && !call.Ellipsis.IsValid() && len(call.Args) == 0 {
			target, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if !ok {
				return nil
			}
			selection := info.Selections[target]
			owner := a.v(target.X, false)
			queue := queues[owner]
			if queue == nil || selection == nil || selection.Kind() != types.MethodVal || len(selection.Index()) != 1 ||
				selection.Obj() != fn || !types.Identical(selection.Recv(), owner.Type()) {
				return nil
			}
			if queue.count < queue.capacity {
				queue.count++
			}
			tried = true
			plan.steps = append(plan.steps, boundedSignalFieldStep{kind: boundedSignalFieldTry, owner: owner})
			continue
		}
		take, ok := stmt.(*ast.ExprStmt)
		if !ok {
			return nil
		}
		receive, ok := ast.Unparen(take.X).(*ast.UnaryExpr)
		if !ok || receive.Op != token.ARROW {
			return nil
		}
		endpoint, ok := ast.Unparen(receive.X).(*ast.SelectorExpr)
		if !ok {
			return nil
		}
		owner := a.v(endpoint.X, false)
		queue := queues[owner]
		if queue == nil || queue.count == 0 || !statefulField(a.e.p, endpoint, owner, field) {
			return nil
		}
		queue.count--
		plan.steps = append(plan.steps, boundedSignalFieldStep{kind: boundedSignalFieldTake, owner: owner})
	}
	if !tried {
		return nil
	}
	return plan
}

func (p *boundedSignalField) recordRust() string {
	return fmt.Sprintf("struct %s { %s: crate::go_channel::Channel<()> }\n", name(p.typ.Obj().Name()), name(p.field.Name()))
}

func (p *boundedSignalField) methodRust(e Emitter) string {
	var out strings.Builder
	fmt.Fprintf(&out, "impl %s { fn %s(&self) {\nlet _g_signal_queue = self.%s.clone();\n",
		name(p.typ.Obj().Name()), name(p.fn.Name()), name(p.field.Name()))
	out.WriteString("let _g_signal_token = ();\nif _g_signal_queue.can_send() {\n_g_signal_queue.send(_g_signal_token);\n")
	for _, call := range p.sent {
		out.WriteString(e.builtinPrintln(call) + "\n")
	}
	out.WriteString("} else {\n")
	for _, call := range p.unavailable {
		out.WriteString(e.builtinPrintln(call) + "\n")
	}
	out.WriteString("}\n} }\n")
	return out.String()
}

func (p *boundedSignalField) mainRust(e Emitter) string {
	var out strings.Builder
	out.WriteString("pub fn g_main() {\n")
	for _, step := range p.steps {
		switch step.kind {
		case boundedSignalFieldMake:
			fmt.Fprintf(&out, "let %s = %s { %s: crate::go_channel::Channel::<()>::new(%d) };\n",
				boundedChannelVar(step.owner), name(p.typ.Obj().Name()), name(p.field.Name()), step.capacity)
		case boundedSignalFieldTry:
			fmt.Fprintf(&out, "%s.%s();\n", boundedChannelVar(step.owner), name(p.fn.Name()))
		case boundedSignalFieldTake:
			fmt.Fprintf(&out, "let _ = %s.%s.recv();\n", boundedChannelVar(step.owner), name(p.field.Name()))
		case boundedSignalFieldPrint:
			out.WriteString(e.builtinPrintln(step.print) + "\n")
		}
	}
	out.WriteString("}\n")
	return out.String()
}
