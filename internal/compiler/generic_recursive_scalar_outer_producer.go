package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A future closed caller first resolves these exact declaration objects
// from the selected constructor, receiver methods and typed call edges.
// This is not permission to assign roles based on package or file names.
type recursiveOuterProducerRoles struct {
	ctor, of, len, enqueue, empty, clear, each *ast.FuncDecl
	tryPeek, tryDequeue, peek, dequeue         *ast.FuncDecl
	peekAll, dequeueAll, copy                  *ast.FuncDecl
}

type recursiveOuterProducer struct {
	decl         *ast.TypeSpec
	layout       *recursiveScalarOuterLayout
	rustRecord   string
	bodies       map[*ast.FuncDecl]string
	budget       map[*types.Func]recursiveOuterAllocation
	stringPanics map[*types.Func]bool
}

// Pure prepared output for the complete one-file outer producer. It
// accepts only actual producer declarations and exact checked inner
// bindings. It deliberately does not decide original-root admission,
// allocate a global runtime, or trust the caller's reachability.
func (q *recursiveScalarOuterLayout) prepareRecursiveOuterProducer(p *Package, file *ast.File,
	family *recursiveScalarBodyFamily, r recursiveOuterProducerRoles, innerRust string,
	supplier *recursiveScalarFactoryBinding, pushOne, remove *recursiveOuterDirectMethod,
	walk *recursiveScalarCallableMethod) *recursiveOuterProducer {
	if q == nil || q.inner == nil || q.inner.named == nil || p == nil || p.Info == nil || file == nil || r.ctor == nil || r.of == nil ||
		innerRust == "" || supplier == nil || supplier.pkg == nil ||
		supplier.pkg.Type != q.inner.named.Obj().Pkg() || !types.Identical(supplier.concrete, q.inner.named) {
		return nil
	}
	physical := false
	for _, candidate := range p.Files {
		physical = physical || candidate == file
	}
	if !physical || len(file.Imports) != 1 {
		return nil
	}
	imp := testImportObject(p, file.Imports[0])
	if imp == nil || imp.Name() == "_" || imp.Name() == "." || imp.Imported() != supplier.pkg.Type {
		return nil
	}
	newSymbol, ofSymbol := name(r.ctor.Name.Name)+"_int", name(r.of.Name.Name)+"_int"
	if newSymbol == ofSymbol || newSymbol == q.symbol || ofSymbol == q.symbol {
		return nil
	}
	producer := &recursiveOuterProducer{
		layout: q, rustRecord: q.rustDecl(innerRust), bodies: map[*ast.FuncDecl]string{}, budget: map[*types.Func]recursiveOuterAllocation{},
		stringPanics: map[*types.Func]bool{},
	}
	put := func(d *ast.FuncDecl, code string, allocation recursiveOuterAllocation) bool {
		if d == nil || code == "" || producer.bodies[d] != "" {
			return false
		}
		o, _ := p.Info.Defs[d.Name].(*types.Func)
		if o == nil || o.Pkg() != p.Type || o.Name() == "_" {
			return false
		}
		producer.bodies[d] = code
		producer.budget[o.Origin()] = allocation
		return true
	}
	if !put(r.ctor, q.rustConstructor(p, r.ctor, newSymbol, supplier), recursiveOuterFixedAllocations) ||
		!put(r.len, q.rustCounterGetter(p, r.len), recursiveOuterFixedAllocations) ||
		!put(r.enqueue, q.rustForwardThenCount(p, r.enqueue, pushOne), recursiveOuterFixedAllocations) ||
		!put(r.empty, q.rustNodeNilGetter(p, family, r.empty), recursiveOuterFixedAllocations) ||
		!put(r.clear, q.rustResetCounterThenFactory(p, r.clear, supplier), recursiveOuterFixedAllocations) ||
		!put(r.each, q.rustDirectCallableForward(p, family, r.each, walk), recursiveOuterForwardedCallback) ||
		!put(r.tryPeek, q.rustTryReadPair(p, family, r.tryPeek, r.empty), recursiveOuterFixedAllocations) ||
		!put(r.tryDequeue, q.rustTryTakePair(p, family, r.tryDequeue, r.empty, remove), recursiveOuterFixedAllocations) {
		return nil
	}
	peek := q.planGuardedScalarRead(p, family, r.peek, r.empty)
	take := q.planGuardedScalarTake(p, family, r.dequeue, r.tryDequeue, r.empty, remove)
	if peek == nil || take == nil || !put(r.peek, peek.rust, recursiveOuterFixedAllocations) ||
		!put(r.dequeue, take.rust, recursiveOuterFixedAllocations) {
		return nil
	}
	producer.stringPanics[peek.origin.Origin()] = true
	producer.stringPanics[take.origin.Origin()] = true
	for _, d := range []struct {
		decl *ast.FuncDecl
		body *recursiveOuterCollectionBody
	}{
		{r.of, q.planSliceFactory(p, r.of, r.ctor, r.enqueue, newSymbol, ofSymbol, supplier, pushOne)},
		{r.peekAll, q.planCountedSnapshot(p, family, r.peekAll, walk)},
		{r.dequeueAll, q.planCountedDrain(p, r.dequeueAll, take)},
		{r.copy, q.planRetainedCopy(p, family, r.copy, r.ctor, r.each, r.enqueue, newSymbol, supplier, walk, pushOne)},
	} {
		if d.body == nil || p.Info.Defs[d.decl.Name] != d.body.origin || !put(d.decl, d.body.rust, d.body.allocation) {
			return nil
		}
	}
	seen := 0
	for _, raw := range file.Decls {
		switch d := raw.(type) {
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			if d.Tok != token.TYPE || len(d.Specs) != 1 || producer.decl != nil {
				return nil
			}
			spec, _ := d.Specs[0].(*ast.TypeSpec)
			if spec == nil || spec.Assign.IsValid() || p.Info.Defs[spec.Name] != q.named.Origin().Obj() {
				return nil
			}
			producer.decl = spec
		case *ast.FuncDecl:
			if producer.bodies[d] == "" {
				return nil
			}
			seen++
		default:
			return nil
		}
	}
	if producer.decl == nil || seen != len(producer.bodies) || seen != 2+q.named.NumMethods() ||
		len(producer.budget) != seen || producer.rustRecord == "" {
		return nil
	}
	return producer
}
