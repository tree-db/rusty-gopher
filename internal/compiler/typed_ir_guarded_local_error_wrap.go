package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A nonnil branch can qualify an already checked ordinary local error
// sample without granting its dynamic family or formatter. The existing
// packed-value and formatting proofs still apply to that actual operand.
func (d *typedIRFmtDomain) provedGuardedLocalErrorOperand(value IRValueID, slot IRSymbolID) bool {
	if d == nil || d.q == nil || d.fn == nil {
		return false
	}
	p, b, f := d.q.program, d.q.familyBindings, d.fn
	if p == nil || b == nil || b.Program != p || b.Graph == nil ||
		b.Graph.archiveCutObservation != nil || b.Graph.selectedSourceProgram != nil || b.Graph.manualPlan != nil ||
		p.Entry == 0 || len(p.TestRoots) != 0 || p.archiveSource != nil || p.ownedV7 != nil ||
		p.archiveDisposableTerminal != nil || p.archiveStartupPreview != nil ||
		p.TestingPackage != nil || p.TestingType != nil || p.Compiler == nil ||
		!typedIRNativeReturnedOrdinaryProfile(p) || len(p.Functions) > 128 ||
		slot == 0 || int(slot) >= len(p.Symbols) || !d.locals[slot] || d.escaped[slot] || p.Symbols[slot].Global {
		return false
	}
	obj, ok := p.Symbols[slot].Object.(*types.Var)
	if !ok || obj == nil || !types.Identical(obj.Type(), types.Universe.Lookup("error").Type()) ||
		b.locals[f.Instance][obj] != slot {
		return false
	}
	sampleWrite, ok := typedIRObserveLocalErrorWrite(p, b, f, obj, value)
	if !ok {
		return false
	}
	sample, sampleAt, ok := typedIRSelectedValueProducer(f, value)
	if !ok || sample.Op != IRLoad || len(sample.Results) != 1 || sample.Results[0] != value ||
		len(sample.Places) != 1 || sampleAt.block == 0 || int(sampleAt.block) >= len(f.Blocks) {
		return false
	}
	owner := p.SourcePackage(f.Package)
	if owner == nil || owner.Info == nil || f.Body == nil {
		return false
	}
	// The guarded block must be entered only by the actual true edge
	// of a single checked branch. No join or backedge may bypass the
	// test or re-evaluate the reaching store between these two loads.
	var from *IRBlock
	for j := 1; j < len(f.Blocks); j++ {
		block := &f.Blocks[j]
		for _, target := range block.Term.Targets {
			if target == sampleAt.block {
				if from != nil {
					return false
				}
				from = block
			}
		}
	}
	if from == nil || from.ID == sampleAt.block || from.Term.Kind != IRBranch ||
		len(from.Term.Targets) != 2 || from.Term.Targets[0] != sampleAt.block ||
		from.Term.Targets[1] == sampleAt.block || len(from.Term.Inputs) != 1 {
		return false
	}
	test, testAt, ok := typedIRSelectedValueProducer(f, from.Term.Inputs[0])
	if !ok || test.Op != IRIsNil || test.Token != token.NEQ ||
		len(test.Inputs) != 1 || testAt.block != from.ID ||
		len(test.Results) != 1 || test.Results[0] != from.Term.Inputs[0] {
		return false
	}
	guardValue := test.Inputs[0]
	guard, guardAt, ok := typedIRSelectedValueProducer(f, guardValue)
	if !ok || guard.Op != IRLoad || len(guard.Results) != 1 || guard.Results[0] != guardValue ||
		len(guard.Places) != 1 || guardAt.block != from.ID || guardAt.index >= testAt.index ||
		!typedIRStaticCallableDominates(f, guardAt, sampleAt) {
		return false
	}
	guardWrite, ok := typedIRObserveLocalErrorWrite(p, b, f, obj, guardValue)
	if !ok || guardWrite != sampleWrite {
		return false
	}

	// Join the physical branch and the two load spans to the original
	// checker identities. The sample must be a use within the checked
	// true body; a same-spelled variable or an unrelated nil test does
	// not refine this local.
	found := 0
	ast.Inspect(f.Body, func(n ast.Node) bool {
		stmt, ok := n.(*ast.IfStmt)
		if !ok || stmt.Body == nil || p.SpanNode(stmt) != from.Term.Span {
			return true
		}
		cond, ok := ast.Unparen(stmt.Cond).(*ast.BinaryExpr)
		if !ok || cond.Op != token.NEQ || p.SpanNode(cond) != test.Span {
			return true
		}
		var id *ast.Ident
		if owner.Info.Types[ast.Unparen(cond.Y)].IsNil() {
			id, _ = ast.Unparen(cond.X).(*ast.Ident)
		}
		if owner.Info.Types[ast.Unparen(cond.X)].IsNil() {
			if id != nil {
				return true
			}
			id, _ = ast.Unparen(cond.Y).(*ast.Ident)
		}
		if id == nil || owner.Info.Uses[id] != obj || p.SpanNode(id) != guard.Span {
			return true
		}
		nUses := 0
		ast.Inspect(stmt.Body, func(node ast.Node) bool {
			if _, nested := node.(*ast.FuncLit); nested {
				return false
			}
			if use, ok := node.(*ast.Ident); ok && owner.Info.Uses[use] == obj && p.SpanNode(use) == sample.Span {
				nUses++
			}
			return true
		})
		if nUses == 1 {
			found++
		}
		return true
	})
	return found == 1
}
