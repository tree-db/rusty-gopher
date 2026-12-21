package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// A straight-line command with owned integer queues and late receive
// destinations. Every admitted select has one proved ready receive.
type boundedReceiveDestinations struct {
	main  *ast.FuncDecl
	steps []boundedDestinationStep
}

type boundedDestinationKind uint8

const (
	boundedDestinationRecord boundedDestinationKind = iota + 1
	boundedDestinationMake
	boundedDestinationSend
	boundedDestinationSelect
	boundedDestinationPrint
)

type boundedDestinationStep struct {
	kind     boundedDestinationKind
	record   *boundedDestinationSlot
	queue    *types.Var
	capacity int64
	value    int64
	arms     []boundedDestinationArm
	effects  []boundedDestinationEffect
}

type boundedDestinationSlot struct {
	owner, field *types.Var
}

type boundedDestinationArm struct {
	queue   *types.Var
	slot    *boundedDestinationSlot
	factory *types.Func
	effects []boundedDestinationEffect
}

type boundedDestinationEffect struct {
	// Either a constant string println or a string and a direct field read.
	label string
	value *boundedDestinationSlot
	guard *boundedDestinationSlot
	want  int64
}

type boundedDestinationState struct {
	queues    map[*types.Var]*boundedQueue
	records   map[*types.Var]*boundedDestinationSlot
	factories map[*types.Func]*ast.FuncDecl
	retained  map[*types.Func]bool
}

func (a *boundedChannels) destinationSlot(s *boundedDestinationState, x ast.Expr) *boundedDestinationSlot {
	sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok {
		return nil
	}
	slot := s.records[a.v(sel.X, false)]
	if slot == nil || !statefulField(a.e.p, sel, slot.owner, slot.field) {
		return nil
	}
	return slot
}

func (a *boundedChannels) destinationPrint(s *boundedDestinationState, st ast.Stmt) (boundedDestinationEffect, bool) {
	call := closeWorkerCall(st)
	if call == nil || !a.isBuiltin(call.Fun, "println") || call.Ellipsis.IsValid() ||
		len(call.Args) < 1 || len(call.Args) > 2 {
		return boundedDestinationEffect{}, false
	}
	label, ok := workerConstString(a.e.p, call.Args[0])
	effect := boundedDestinationEffect{label: label}
	if len(call.Args) == 2 {
		effect.value = a.destinationSlot(s, call.Args[1])
		ok = ok && effect.value != nil
	}
	return effect, ok
}

func (a *boundedChannels) destinationEffects(s *boundedDestinationState, statements []ast.Stmt) ([]boundedDestinationEffect, bool) {
	if len(statements) > 16 {
		return nil, false
	}
	var effects []boundedDestinationEffect
	for _, st := range statements {
		if effect, ok := a.destinationPrint(s, st); ok {
			effects = append(effects, effect)
			continue
		}
		check, ok := st.(*ast.IfStmt)
		if !ok || check.Init != nil || check.Else != nil || len(check.Body.List) != 1 {
			return nil, false
		}
		predicate, ok := ast.Unparen(check.Cond).(*ast.BinaryExpr)
		if !ok || predicate.Op != token.NEQ {
			return nil, false
		}
		slot := a.destinationSlot(s, predicate.X)
		want, numeric := workerConstInt(a.e.p, predicate.Y)
		leaf, printable := a.destinationPrint(s, check.Body.List[0])
		if slot == nil || !numeric || !printable {
			return nil, false
		}
		leaf.guard, leaf.want = slot, want
		effects = append(effects, leaf)
	}
	return effects, true
}

func (a *boundedChannels) destinationRecord(st *ast.DeclStmt) *boundedDestinationSlot {
	g, ok := st.Decl.(*ast.GenDecl)
	if !ok || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil
	}
	d, ok := g.Specs[0].(*ast.ValueSpec)
	if !ok || len(d.Names) != 1 || d.Type == nil || len(d.Values) != 0 {
		return nil
	}
	v := a.v(d.Names[0], true)
	if v == nil {
		return nil
	}
	r, ok := types.Unalias(v.Type()).(*types.Struct)
	if !ok || r.NumFields() != 1 || r.Tag(0) != "" || r.Field(0).Name() == "_" || r.Field(0).Embedded() ||
		!types.Identical(r.Field(0).Type(), types.Typ[types.Int]) {
		return nil
	}
	return &boundedDestinationSlot{owner: v, field: r.Field(0)}
}

func (a *boundedChannels) destinationFactory(decl *ast.FuncDecl, fn *types.Func) bool {
	sig := fn.Type().(*types.Signature)
	intType := types.Typ[types.Int]
	if sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		sig.Results().At(0).Name() != "" || !types.Identical(sig.Results().At(0).Type(), types.NewPointer(intType)) ||
		len(decl.Body.List) == 0 || len(decl.Body.List) > 16 {
		return false
	}
	b := decl.Body.List
	for _, preceding := range b[:len(b)-1] {
		// Unlike select-arm effects, this factory is emitted as an
		// ordinary function. Match the direct builtin spelling its
		// existing println dispatch accepts for these proved effects.
		call := closeWorkerCall(preceding)
		if call == nil {
			return false
		}
		if _, direct := call.Fun.(*ast.Ident); !direct {
			return false
		}
		if _, ok := a.destinationPrint(&boundedDestinationState{}, preceding); !ok {
			return false
		}
	}
	ret, ok := b[len(b)-1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	n, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if !ok || !a.isBuiltin(n.Fun, "new") || len(n.Args) != 1 || n.Ellipsis.IsValid() {
		return false
	}
	return a.e.p.Info.Types[n.Args[0]].IsType() && types.Identical(a.tv(n.Args[0]), intType)
}

func (a *boundedChannels) destinationSelect(s *boundedDestinationState, n *ast.SelectStmt) ([]boundedDestinationArm, bool) {
	if len(n.Body.List) < 1 || len(n.Body.List) > 4 {
		return nil, false
	}
	var arms []boundedDestinationArm
	var selected *boundedQueue
	for _, raw := range n.Body.List {
		clause, ok := raw.(*ast.CommClause)
		if !ok {
			return nil, false
		}
		stmt, ok := clause.Comm.(*ast.AssignStmt)
		if !ok || stmt.Tok != token.ASSIGN || len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 {
			return nil, false
		}
		recv := closeWorkerRecv(stmt.Rhs[0])
		if recv == nil {
			return nil, false
		}
		// Direct known handles only: a separate operand evaluation pass in
		// Rust snapshots them all before any receive destination can run.
		v := a.v(recv.X, false)
		q := s.queues[v]
		if q == nil {
			return nil, false
		}
		if q.count > 0 {
			if selected != nil {
				return nil, false
			}
			selected = q
		}
		arm := boundedDestinationArm{queue: v}
		lhs := ast.Unparen(stmt.Lhs[0])
		if ptr, ok := lhs.(*ast.StarExpr); ok {
			call, ok := ast.Unparen(ptr.X).(*ast.CallExpr)
			if !ok || len(call.Args) != 0 || call.Ellipsis.IsValid() {
				return nil, false
			}
			fn, _ := workerUse(a.e.p, call.Fun).(*types.Func)
			if s.factories[fn] == nil {
				return nil, false
			}
			arm.factory = fn
		} else {
			arm.slot = a.destinationSlot(s, lhs)
			if arm.slot == nil {
				return nil, false
			}
		}
		arm.effects, ok = a.destinationEffects(s, clause.Body)
		if !ok {
			return nil, false
		}
		arms = append(arms, arm)
	}
	if selected == nil {
		return nil, false
	}
	selected.count--
	for _, arm := range arms {
		if arm.factory != nil {
			s.retained[arm.factory] = true
		}
	}
	return arms, true
}

func (a *boundedChannels) proveReceiveDestinations(f *ast.File) *boundedReceiveDestinations {
	p := a.e.p
	if len(f.Decls) == 0 || len(f.Decls) > 5 || len(f.Imports) != 0 {
		return nil
	}
	r := &boundedReceiveDestinations{}
	s := &boundedDestinationState{
		queues: map[*types.Var]*boundedQueue{}, records: map[*types.Var]*boundedDestinationSlot{},
		factories: map[*types.Func]*ast.FuncDecl{}, retained: map[*types.Func]bool{},
	}
	for _, d := range f.Decls {
		decl, ok := d.(*ast.FuncDecl)
		if !ok || decl.Recv != nil || decl.Type.TypeParams != nil || decl.Body == nil {
			return nil
		}
		fn, ok := p.Info.Defs[decl.Name].(*types.Func)
		if !ok || fn.Pkg() != p.Type || p.Type.Scope().Lookup(fn.Name()) != fn {
			return nil
		}
		switch fn.Name() {
		case "main":
			ms := fn.Type().(*types.Signature)
			if r.main != nil || ms.Variadic() || ms.Params().Len() != 0 || ms.Results().Len() != 0 {
				return nil
			}
			r.main = decl
		case "init", "_":
			return nil
		default:
			if fn.Exported() || !a.destinationFactory(decl, fn) {
				return nil
			}
			s.factories[fn] = decl
		}
	}
	if r.main == nil || len(r.main.Body.List) > 64 {
		return nil
	}
	sawSelect := false
	for _, st := range r.main.Body.List {
		var step boundedDestinationStep
		switch n := st.(type) {
		case *ast.DeclStmt:
			record := a.destinationRecord(n)
			if record == nil || s.records[record.owner] != nil {
				return nil
			}
			s.records[record.owner] = record
			step = boundedDestinationStep{kind: boundedDestinationRecord, record: record}
		case *ast.AssignStmt:
			v, x := statefulAssignment(p, n)
			if v == nil || s.queues[v] != nil {
				return nil
			}
			q, capacity := a.freshSignalChannel(x)
			if q == nil || !types.Identical(v.Type(), q) || !types.Identical(q.Elem(), types.Typ[types.Int]) {
				return nil
			}
			s.queues[v] = &boundedQueue{capacity: int(capacity)}
			step = boundedDestinationStep{kind: boundedDestinationMake, queue: v, capacity: capacity}
		case *ast.SendStmt:
			v := a.v(n.Chan, false)
			q := s.queues[v]
			value, constant := workerConstInt(p, n.Value)
			if q == nil || q.count >= q.capacity || !constant {
				return nil
			}
			q.count++
			step = boundedDestinationStep{kind: boundedDestinationSend, queue: v, value: value}
		case *ast.SelectStmt:
			arms, ok := a.destinationSelect(s, n)
			if !ok {
				return nil
			}
			sawSelect = true
			step = boundedDestinationStep{kind: boundedDestinationSelect, arms: arms}
		case *ast.ExprStmt, *ast.IfStmt:
			effects, ok := a.destinationEffects(s, []ast.Stmt{st})
			if !ok {
				return nil
			}
			step = boundedDestinationStep{kind: boundedDestinationPrint, effects: effects}
		default:
			return nil
		}
		r.steps = append(r.steps, step)
	}
	if !sawSelect || len(s.retained) != len(s.factories) {
		return nil
	}
	return r
}

func (s *boundedDestinationSlot) place() string {
	return boundedChannelVar(s.owner) + "." + name(s.field.Name())
}

func renderBoundedDestinationEffects(b *strings.Builder, effects []boundedDestinationEffect) {
	for _, effect := range effects {
		if effect.guard != nil {
			fmt.Fprintf(b, "if %s != %di64 {\n", effect.guard.place(), effect.want)
		}
		fmt.Fprintf(b, "{ use std::io::Write as _; let mut _g_line = std::io::stderr().lock(); let _ = _g_line.write_all(%s); ", rustByteLiteral(effect.label))
		if effect.value == nil {
			b.WriteString("let _ = _g_line.write_all(b\"\\n\"); }\n")
		} else {
			fmt.Fprintf(b, "let _ = writeln!(_g_line, \" {}\", %s); }\n", effect.value.place())
		}
		if effect.guard != nil {
			b.WriteString("}\n")
		}
	}
}

func renderBoundedDestinationSelect(b *strings.Builder, arms []boundedDestinationArm) {
	b.WriteString("{\n")
	for i, arm := range arms {
		fmt.Fprintf(b, "let _g_dest_channel_%d = %s.clone();\n", i, boundedChannelVar(arm.queue))
	}
	for i, arm := range arms {
		if i != 0 {
			b.WriteString(" else ")
		}
		fmt.Fprintf(b, "if _g_dest_channel_%d.can_recv() {\nlet _g_selected_value = _g_dest_channel_%d.recv();\n", i, i)
		if arm.factory != nil {
			fmt.Fprintf(b, "let _g_selected_place = %s();\n_g_selected_place.with_mut(|place| *place = _g_selected_value);\n", name(arm.factory.Name()))
		} else {
			fmt.Fprintf(b, "%s = _g_selected_value;\n", arm.slot.place())
		}
		renderBoundedDestinationEffects(b, arm.effects)
		b.WriteString("}")
	}
	b.WriteString("\n}\n")
}

func (r *boundedReceiveDestinations) rust() string {
	var b strings.Builder
	b.WriteString("pub fn g_main() {\n")
	for _, op := range r.steps {
		switch op.kind {
		case boundedDestinationRecord:
			field, slot := name(op.record.field.Name()), boundedChannelVar(op.record.owner)
			typ := fmt.Sprintf("_g_receive_slot_%d", op.record.owner.Pos())
			fmt.Fprintf(&b, "struct %s { %s: i64 }\nlet mut %s = %s { %s: 0i64 };\n", typ, field, slot, typ, field)
		case boundedDestinationMake:
			fmt.Fprintf(&b, "let %s = crate::go_channel::Channel::<i64>::new(%d);\n", boundedChannelVar(op.queue), op.capacity)
		case boundedDestinationSend:
			fmt.Fprintf(&b, "%s.send(%di64);\n", boundedChannelVar(op.queue), op.value)
		case boundedDestinationSelect:
			renderBoundedDestinationSelect(&b, op.arms)
		case boundedDestinationPrint:
			renderBoundedDestinationEffects(&b, op.effects)
		}
	}
	b.WriteString("}\n")
	return b.String()
}

func (c *Compiler) collectBoundedReceiveDestinations(p *Package) bool {
	if len(p.Files) != 1 || c.rustLayout != nil {
		return false
	}
	f := p.Files[0]
	physical := c.fs.File(f.Pos())
	if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
		return false
	}
	for _, g := range f.Comments {
		for _, comment := range g.List {
			if strings.HasPrefix(comment.Text, "//go:") {
				return false
			}
		}
	}
	a := &boundedChannels{e: Emitter{c: c, p: p}}
	if plan := a.proveReceiveDestinations(f); plan != nil {
		// A proved factory is still generated by the original ordinary
		// function and scalar-new emitter, not the select renderer.
		c.boundedChannelCode = map[*ast.FuncDecl]string{plan.main: plan.rust()}
		return true
	}
	return false
}
