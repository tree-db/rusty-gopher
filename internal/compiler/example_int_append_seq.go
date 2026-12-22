package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
)

const exampleIntAppendSeqFeature = "slices.AppendSeq of a closed finite integer yield loop in a selected Example"

type exampleIntAppendSeqPlan struct {
	producer, result  *ast.AssignStmt
	call              *ast.CallExpr
	selector          *ast.Ident
	seed              ast.Expr
	start, stop, step int64
}

type exampleIntAppendSeqProducer struct {
	binding           *ast.AssignStmt
	start, stop, step int64
}

// A plain local slice read copies the header, not the backing. An unnamed
// unkeyed integer literal is also a safe seed; other evaluation surfaces
// keep the ordinary compiler gates.
func exampleIntAppendSeqSeed(p *Package, x ast.Expr, want types.Type) bool {
	if !types.Identical(p.Info.TypeOf(x), want) {
		return false
	}
	switch n := ast.Unparen(x).(type) {
	case *ast.Ident:
		v, ok := p.Info.Uses[n].(*types.Var)
		return ok && v.Pkg() == p.Type && v.Parent() != nil && v.Parent() != p.Type.Scope() && !v.IsField()
	case *ast.CompositeLit:
		for _, raw := range n.Elts {
			elem := p.Info.Types[raw]
			if elem.Value == nil || !types.AssignableTo(elem.Type, types.Typ[types.Int]) {
				return false
			}
		}
		return true
	}
	return false
}

// Share Collect's complete finite-loop proof, but do not share its
// output-only size abstraction. AppendSeq has a live initial header, and
// callers may read its exact capacity or any still-shared backing cells.
func (c *Compiler) checkedExampleIntAppendSeq(p *Package, d *ast.FuncDecl) []*exampleIntAppendSeqPlan {
	if !c.standardOrderedSlices || c.pkgs["slices"] != nil || c.pkgs["iter"] != nil || d == nil || d.Body == nil {
		return nil
	}
	producers := map[*types.Var]exampleIntAppendSeqProducer{}
	uses := map[*types.Var]int{}
	for _, stmt := range d.Body.List {
		binding, local, x := checkedExampleIntCollectDefine(p, stmt)
		lit, ok := x.(*ast.FuncLit)
		if local == nil || !ok || !types.Identical(local.Type(), p.Info.TypeOf(lit)) {
			continue
		}
		if start, stop, step, ok := exampleIntCollectLoop(p, lit); ok {
			producers[local] = exampleIntAppendSeqProducer{binding, start, stop, step}
		}
	}
	if len(producers) == 0 {
		return nil
	}
	ast.Inspect(d.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v, ok := p.Info.Uses[id].(*types.Var); ok && producers[v].binding != nil {
				uses[v]++
			}
		}
		return true
	})

	i := types.Typ[types.Int]
	want := types.NewSlice(i)
	var out []*exampleIntAppendSeqPlan
	for _, stmt := range d.Body.List {
		result, dst, x := checkedExampleIntCollectDefine(p, stmt)
		call, ok := x.(*ast.CallExpr)
		if dst == nil || !ok || len(call.Args) != 2 || call.Ellipsis.IsValid() ||
			!types.Identical(dst.Type(), want) || !types.Identical(p.Info.TypeOf(call), want) ||
			!exampleIntAppendSeqSeed(p, call.Args[0], want) {
			continue
		}
		seq, ok := listIdent(p.Info, call.Args[1]).(*types.Var)
		q := producers[seq]
		if !ok || q.binding == nil || uses[seq] != 1 || q.binding.Pos() >= result.Pos() {
			continue
		}
		selector := c.exactImportedGenericArity(p, call, "slices", "AppendSeq", 2)
		if selector == nil {
			continue
		}
		inst, ok := p.Info.Instances[selector]
		if !ok || inst.TypeArgs.Len() != 2 || !types.Identical(inst.TypeArgs.At(0), want) ||
			!types.Identical(inst.TypeArgs.At(1), i) {
			continue
		}
		sig, ok := inst.Type.(*types.Signature)
		if !ok || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
			!types.Identical(sig.Params().At(0).Type(), want) || !types.Identical(sig.Results().At(0).Type(), want) ||
			!types.AssignableTo(seq.Type(), sig.Params().At(1).Type()) {
			continue
		}
		iter, ok := types.Unalias(sig.Params().At(1).Type()).(*types.Named)
		if !ok || iter.Obj().Name() != "Seq" || iter.Obj().Pkg() == nil || iter.Obj().Pkg().Path() != "iter" ||
			iter.Obj().Pkg().Scope().Lookup("Seq") != iter.Obj() || iter.TypeArgs().Len() != 1 ||
			!types.Identical(iter.TypeArgs().At(0), i) {
			continue
		}
		out = append(out, &exampleIntAppendSeqPlan{
			producer: q.binding, result: result, call: call, selector: selector, seed: call.Args[0],
			start: q.start, stop: q.stop, step: q.step,
		})
	}
	return out
}

func (c *Compiler) collectExampleIntAppendSeq() {
	if !c.stdoutExampleSelection || !c.standardOrderedSlices || c.rustLayout != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest == "" {
			continue
		}
		for _, f := range p.Files {
			for _, raw := range f.Decls {
				d, ok := raw.(*ast.FuncDecl)
				if !ok {
					continue
				}
				fn, _ := p.Info.Defs[d.Name].(*types.Func)
				if _, selected := c.testExamples[fn]; !selected {
					continue
				}
				for _, plan := range c.checkedExampleIntAppendSeq(p, d) {
					if c.heapProfileName != heapMode || c.heapClasses == "" || c.heapGoRoot == "" {
						c.bad(plan.call.Pos(), "append-profile", exampleIntAppendSeqFeature+" requires "+heapMode)
					}
					if c.stdlibCallAudit != nil {
						c.bad(plan.call.Pos(), "unsupported", exampleIntAppendSeqFeature+" has no complete stdlib-call catalog entry")
					}
					if c.exampleIntAppendSeqBindings == nil {
						c.exampleIntAppendSeqBindings = map[*ast.AssignStmt]*exampleIntAppendSeqPlan{}
						c.exampleIntAppendSeqCalls = map[*ast.CallExpr]*ast.Ident{}
					}
					c.exampleIntAppendSeqBindings[plan.producer], c.exampleIntAppendSeqBindings[plan.result] = plan, plan
					c.exampleIntAppendSeqCalls[plan.call] = plan.selector
				}
			}
		}
	}
	if len(c.exampleIntAppendSeqCalls) != 0 {
		c.recordExampleIntYieldSources("slices-example-append-seq-source", exampleIntAppendSeqFeature,
			"go2rust-slices-example-append-seq.json", c.heapGoRoot)
	}
}

func (e Emitter) emitExampleIntAppendSeq(n *ast.AssignStmt) string {
	plan := e.c.exampleIntAppendSeqBindings[n]
	if plan == nil || !e.example {
		return ""
	}
	if plan.producer == n {
		return "// Closed local Go yield callback is consumed by its checked slices.AppendSeq.\n"
	}
	e.c.usesSlice, e.c.usesExampleIntAppendSeq = true, true
	// Apply Go heap append one value at a time. Coalescing appends would
	// change rounding/growth and writes visible through an existing alias.
	// With no yields the seed header, including nilness, is returned as-is.
	seed := e.eval(plan.seed, types.NewSlice(types.Typ[types.Int]))
	init := fmt.Sprintf("{ let mut _g_append_seed = %s; let mut _g_append_i = %di64; "+
		"while _g_append_i < %di64 { "+
		"_g_append_seed = _g_append_seed.append_borrowed_values(std::slice::from_ref(&_g_append_i),8,false); "+
		"_g_append_i += %di64; } _g_append_seed }",
		seed, plan.start, plan.stop, plan.step)
	// This checked short declaration precedes the ordinary slot branch.
	// Preserve that branch's header storage for address-taken results.
	if v := e.slotVar(n.Lhs[0]); v != nil {
		return "let " + e.object(v, v.Name()) + " = <" + e.valueType(types.NewPointer(v.Type()), n) + ">::new(" + init + ");\n"
	}
	return "let mut " + e.lhs(n.Lhs[0]) + " = " + init + ";\n"
}
