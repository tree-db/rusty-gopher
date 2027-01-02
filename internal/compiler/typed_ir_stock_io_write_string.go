package compiler

import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "reflect"
)

// The ordinary stock WriteString operation introduces no IO capability
// of its own. Rejoin the actual checked direct call and canonical
// Writer/StringWriter method sets, allowing only the existing generated
// dynamic method machinery for local concrete writer receivers.
func (q *typedIRInterfacePlanner) proveOrdinaryIOWriteString(f *IRFunction,op IRInstr) error {
 fail:=func(detail string)error{return irUnsupported(op.Span,"unproved ordinary canonical io.WriteString: "+detail)}
 if q==nil||q.program==nil||q.familyBindings==nil||q.familyBindings.Program!=q.program||f==nil||
   op.Op!=IRCall||op.Symbol==0||int(op.Symbol)>=len(q.program.Symbols){
  return fail("actual checked source/physical owner")
 }
 p:=q.program
 origin,_:=p.Symbols[op.Symbol].Object.(*types.Func)
 if origin==nil||origin.Pkg()==nil||origin.Pkg().Path()!="io"||origin.Name()!="WriteString"||origin.Origin()!=origin{
  return fail("actual canonical selected declaration")
 }
 canonical,e:=q.actualStockPackage("io")
 if e!=nil||canonical==nil||origin.Pkg()!=canonical||canonical.Scope().Lookup("WriteString")!=origin||!canonical.Complete(){
  return fail("actual canonical selected package")
 }
 var block IRBlockID
 index:=-1
 for bi:=1;bi<len(f.Blocks);bi++{for i,in:=range f.Blocks[bi].Instrs{
  if reflect.DeepEqual(in,op){if index>=0{return fail("unique actual physical call")};block=IRBlockID(bi);index=i}
 }}
 if index<0{return fail("actual physical call position")}
 site,e:=typedIRCheckedDirectDependencyFunctionCall(q.familyBindings,f,block,index,origin)
 if e!=nil||site==nil||site.source==nil||site.expression==nil{return fail("actual checked direct source/physical argument and result identity")}
 original:=site.source.typedIRStockOriginalCalls
 if original==nil||!original.matches(site.source,site.source.Type,typedIRStockOriginalSelectors()){
  return fail("actual eager original checked source")
 }
 occurrence,ok:=original.calls[site.expression]
 if !ok||occurrence.origin!=origin||occurrence.call!=site.expression{return fail("actual original direct call occurrence")}
 writer,_:=canonical.Scope().Lookup("Writer").(*types.TypeName)
 stringWriter,_:=canonical.Scope().Lookup("StringWriter").(*types.TypeName)
 if writer==nil||stringWriter==nil{return fail("actual canonical Writer/StringWriter owner")}
 wi,ok:=writer.Type().Underlying().(*types.Interface)
 si,ok2:=stringWriter.Type().Underlying().(*types.Interface)
 if !ok||!ok2||wi.NumMethods()!=1||si.NumMethods()!=1{return fail("actual canonical Writer/StringWriter method sets")}
 // Both keys are demanded by the existing typed method table. Restrict
 // the entire possible boxed Writer roster to actual generated local
 // methods; no external concrete writer adapter is granted by this
 // wrapper (including methods of a promoted external receiver).
 receivers:=0
 for _,d:=range q.dynamic{
  if d==nil||d.Go==nil||!q.boxed[d.ID]||!types.Implements(d.Go,wi){continue}
  receivers++
  methods:=types.NewMethodSet(d.Go)
  names:=[]string{wi.Method(0).Name()}
  if types.Implements(d.Go,si){names=append(names,si.Method(0).Name())}
  for _,name:=range names{
   sel:=methods.Lookup(nil,name)
   if sel==nil{return fail("actual local writer method selection")}
   root,_,_,dynamic,e:=typedIRRootForSelection(sel)
   if e!=nil||dynamic||root.Func==nil||root.Func.Pkg()==nil||p.packageIDs[root.Func.Pkg()]==0{
    return fail(fmt.Sprintf("generated local writer method %s",name))
   }
  }
 }
 if receivers==0{return fail("actual boxed local Writer receiver roster")}
 if !q.ordinaryIOWriteStringNonNil(site,writer.Type()){return fail("actual nonnil local Writer operand or immutable direct callers")}
 return nil
}

// A possible dynamic type roster is not a proof about this actual Writer
// operand. Restrict this operation to a checked direct local address box,
// or an immutable private formal with a complete direct incoming roster.
// Nil interface and typed-nil pointer operands stay outside this provider.
func (q *typedIRInterfacePlanner) ordinaryIOWriteStringNonNil(site *typedIRCheckedExternalFunctionSite, want types.Type) bool {
	if q == nil || site == nil || q.familyBindings == nil || site.bindings != q.familyBindings || site.program != q.program || site.caller == nil ||
		site.source == nil || site.expression == nil || want == nil || len(site.expression.Args) != 2 || len(site.instruction.Inputs) != 2 {
		return false
	}
	p, b, f := q.program, q.familyBindings, site.caller
	ix := newTypedIRStaticCallableIndex(b, f, newTypedIRRecursiveMethodFileIndex(p))
	at := typedIRStaticCallablePosition{site.block, site.index}
	if ix == nil || ix.base == nil || ix.base.source != site.source || !ix.instructionAt(at, site.instruction) {
		return false
	}
	if q.ordinaryIOWriterLocalAddressBox(ix, site.expression, site.expression.Args[0], site.instruction.Inputs[0], want, at) {
		return true
	}
	// The only nonlocal form in the independently observed ordinary cohort
	// is a private generated function whose exact interface formal is loaded
	// directly at this call. Authenticate immutable slot and all its callers.
	id, ok := ast.Unparen(site.expression.Args[0]).(*ast.Ident)
	if !ok || f.Closure != 0 || f.Receiver != 0 || f.InitOwner || f.ManualAdapter != 0 || f.localResource != nil || len(f.Captures) != 0 || len(f.CapturedCells) != 0 ||
		!typedIRStaticCallableFamilyBody(b, f) {
		return false
	}
	obj, ok := site.source.Info.Uses[id].(*types.Var)
	if !ok || obj == nil || !types.Identical(obj.Type(), want) {
		return false
	}
	inst := b.Graph.Instance(f.Instance)
	if inst == nil || inst.Origin == nil || inst.Origin.Exported() || inst.Package != site.source || inst.Signature == nil || inst.Signature.Variadic() || inst.Signature.Params().Len() != len(f.Params) {
		return false
	}
	lexical, ok := inst.Origin.Type().(*types.Signature)
	if !ok || lexical.Recv() != nil || lexical.Params().Len() != len(f.Params) {
		return false
	}
	ordinal := -1
	for j := 0; j < lexical.Params().Len(); j++ {
		if lexical.Params().At(j) == obj {
			if ordinal >= 0 {
				return false
			}
			ordinal = j
		}
	}
	if ordinal < 0 || !types.Identical(inst.Signature.Params().At(ordinal).Type(), want) {
		return false
	}
	slot := f.Params[ordinal]
	if slot == 0 || int(slot) >= len(p.Symbols) || b.locals[f.Instance][obj] != slot {
		return false
	}
	sym := p.Symbols[slot]
	if sym.ID != slot || sym.Object != obj || sym.Global || sym.External || sym.Package != f.Package || !typedIRMethodSiteIdentical(typedIRMethodSiteType(p, sym.Type), want) {
		return false
	}
	// Exactly the one original formal occurrence at this direct call. No
	// reassignment, retention, match by spelling, closure use, or escape.
	uses := 0
	for other, actual := range site.source.Info.Uses {
		if actual == obj {
			if other != id {
				return false
			}
			uses++
		}
	}
	if uses != 1 {
		return false
	}
	value := site.instruction.Inputs[0]
	x := typedIRClosedIndexedSourceStorage(b, f, ix)
	if !x.value(id, value, want, at, 0, false) {
		return false
	}
	ld, ok := ix.producer(value)
	if !ok || ld.Op != IRLoad || len(ld.Places) != 1 {
		return false
	}
	pid := ld.Places[0]
	if pid == 0 || int(pid) >= len(f.Places) || f.Places[pid].Symbol != slot {
		return false
	}
	census := typedIRClosedIndexedEdges(f)
	if census.uses[value] != 1 || census.symbols[slot] != 0 || census.parents[pid] != 0 || len(census.placeUses[pid]) != 1 {
		return false
	}
	for j, place := range f.Places {
		if place.Symbol == slot && IRPlaceID(j) != pid {
			return false
		}
	}
	for _, other := range p.Functions {
		if other == nil {
			return false
		}
		for _, captured := range append(append([]IRSymbolID{}, other.Captures...), other.CapturedCells...) {
			if captured == slot {
				return false
			}
		}
		if other == f {
			continue
		}
		for _, place := range other.Places {
			if place.Symbol == slot {
				return false
			}
		}
		for _, blk := range other.Blocks {
			for _, op := range blk.Instrs {
				if op.Symbol == slot {
					return false
				}
			}
		}
	}
	rows, ok := typedIRClosedDirectIncomingRoster(p, b, f)
	if !ok || len(rows) == 0 {
		return false
	}
	files := newTypedIRRecursiveMethodFileIndex(p)
	for _, row := range rows {
		if len(row.call.Args) != len(f.Params) || len(row.op.Inputs) != len(f.Params) {
			return false
		}
		caller := newTypedIRStaticCallableIndex(b, row.caller, files)
		if caller == nil || caller.base == nil || caller.base.source != site.source || !caller.instructionAt(row.at, row.op) ||
			!q.ordinaryIOWriterLocalAddressBox(caller, row.call, row.call.Args[ordinal], row.op.Inputs[ordinal], want, row.at) {
			return false
		}
	}
	return true
}

func (q *typedIRInterfacePlanner) ordinaryIOWriterLocalAddressBox(ix *typedIRStaticCallableIndex, call *ast.CallExpr, arg ast.Expr, value IRValueID, want types.Type, before typedIRStaticCallablePosition) bool {
	if q == nil || ix == nil || ix.base == nil || ix.base.source == nil || call == nil || arg == nil || value == 0 || want == nil {
		return false
	}
	p, b, f := q.program, q.familyBindings, ix.f
	if ix.p != p || ix.bindings != b || f == nil {
		return false
	}
	unary, ok := ast.Unparen(arg).(*ast.UnaryExpr)
	if !ok || unary.Op != token.AND {
		return false
	}
	id, ok := ast.Unparen(unary.X).(*ast.Ident)
	if !ok {
		return false
	}
	obj, ok := ix.base.source.Info.Uses[id].(*types.Var)
	if !ok || obj == nil {
		return false
	}
	slot := b.locals[f.Instance][obj]
	if slot == 0 || int(slot) >= len(p.Symbols) {
		return false
	}
	sym := p.Symbols[slot]
	if sym.ID != slot || sym.Object != obj || sym.Global || sym.External || sym.Package != f.Package {
		return false
	}
	x := typedIRClosedIndexedSourceStorage(b, f, ix)
	concrete := x.actual(unary)
	if concrete == nil {
		return false
	}
	ptr, ok := types.Unalias(concrete).(*types.Pointer)
	if !ok || !types.Identical(ptr.Elem(), obj.Type()) || !types.AssignableTo(concrete, want) {
		return false
	}
	box, ok := ix.producer(value)
	boxAt := ix.positions[value]
	c := typedIRClosedIndexedEdges(f)
	if !ok || box.Op != IRBox || len(box.Results) != 1 || box.Results[0] != value || len(box.Inputs) != 1 || len(box.Places) != 0 || box.Symbol != 0 ||
		!typedIRRetainedPlainLocalEffect(box) || (!x.span(call, box.Span) && !x.span(arg, box.Span)) || !ix.dominates(boxAt, before) || c.uses[value] != 1 ||
		!typedIRMethodSiteIdentical(typedIRMethodSiteType(p, box.Type), want) || !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p, f, value), want) {
		return false
	}
	member := box.Inputs[0]
	if member == 0 || c.uses[member] != 1 || !x.value(unary, member, concrete, boxAt, 0, false) {
		return false
	}
	address, ok := ix.producer(member)
	if !ok || address.Op != IRAddress || len(address.Places) != 1 {
		return false
	}
	pid := address.Places[0]
	if pid == 0 || int(pid) >= len(f.Places) || f.Places[pid].Kind != IRPlaceSymbol || f.Places[pid].Symbol != slot {
		return false
	}
	for _, d := range q.dynamic {
		if d != nil && d.Go != nil && q.boxed[d.ID] && types.Identical(d.Go, concrete) {
			return true
		}
	}
	return false
}
