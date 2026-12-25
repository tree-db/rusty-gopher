package compiler

// Explicit dual-resource transaction: two independently proved actual
// nominal headers, one ordinary owner function, nested local acquisition
// and retirement inside the older resource's successful normal lifetime.
// Shared ordinary calls retain a separate sampled positional argument
// for each type. No cross-alias, shared ownership, new resource operation
// or dynamic/recursive borrow follows from the same call location.

import (
	"fmt"
	"go/types"
	"reflect"
)

type typedIRManualDualResourceForward struct {
	function *IRFunction
	outer,local typedIRManualResourceForward
}

type typedIRManualDualResourceUseProof struct {
	program *IRProgram
	bindings *typedIRInstanceBindings
	planner *typedIRInterfacePlanner
	outer *typedIRManualResourceUseProof
	local *typedIRManualLocalResourceUseProof
	shared []typedIRManualDualResourceForward
}

func prepareTypedIRManualDualResourceUseProof(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,
	outer *typedIRManualResourceUseProof,local *typedIRManualLocalResourceUseProof)(*typedIRManualDualResourceUseProof,error){
	fail:=func(reason string)(*typedIRManualDualResourceUseProof,error){
		return nil,fmt.Errorf("unproved actual dual nominal resource use: %s",reason)
	}
	if p==nil||b==nil||b.Program!=p||q==nil||q.program!=p||q.familyBindings!=b||q.inventoryPending||
		p.dependencyCapsuleInput==nil||p.dependencyCapsuleInput.plan==nil||!p.dependencyCapsuleInput.plan.localV5()||
		outer==nil||outer.program!=p||outer.bindings!=b||outer.source==nil||outer.root==nil||
		local==nil||local.program!=p||local.bindings!=b||local.planner!=q||local.source==nil||local.root==nil||
		p.manualResourcePlan==nil||p.manualResourcePlan.use!=outer||
		p.manualLocalResourcePlan==nil||p.manualLocalResourcePlan.use!=local||
		p.manualResourcePlan.source!=outer.source||p.manualLocalResourcePlan.source!=local.source||
		outer.namedType==0||outer.pointerType==0||local.namedType==0||local.pointerType==0||
		outer.namedType==local.namedType||outer.pointerType==local.pointerType||
		outer.source.named==local.source.named||types.Identical(outer.source.named,local.source.named)||
		outer.source.owner==local.source.owner{return fail("distinct actual selected owners and nominal pointers")}
	if err:=outer.revalidate();err!=nil{return nil,err}
	if err:=outer.interfaceScope(q);err!=nil{return nil,err}
	if err:=local.revalidate();err!=nil{return nil,err}
	f:=outer.root.slot.function
	if f==nil||f!=local.root.slot.function||f!=outer.root.open.function||f!=outer.root.close.function||
		f!=local.root.construct.function||f!=local.root.retire.function||
		outer.root.slot.symbol==local.root.slot.symbol||outer.root.slot.variable==local.root.slot.variable||
		p.Symbols[outer.root.slot.symbol].Type!=outer.pointerType||p.Symbols[local.root.slot.symbol].Type!=local.pointerType{
		return fail("same actual ordinary owner, distinct source and Place slots")
	}
	// The original source-owned resource retains its guarded
	// constructor lifetime. The independent local root is acquired
	// and retired inside that successful region. Both checks include
	// same-block instruction ordering; the local root's own normal
	// lifetime proves no pre-acquire/after-retire use independently.
	before,_,err:=typedIRManualResourceReach(f,[]IRBlockID{f.Entry},outer.root.open.block)
	if err!=nil{return nil,err}
	failure,_,err:=typedIRManualResourceReach(f,[]IRBlockID{outer.root.errorBlock},0)
	if err!=nil{return nil,err}
	success,_,err:=typedIRManualResourceReach(f,[]IRBlockID{outer.root.successBlock},outer.root.close.block)
	if err!=nil{return nil,err}
	after,_,err:=typedIRManualResourceReach(f,f.Blocks[outer.root.close.block].Term.Targets,0)
	if err!=nil{return nil,err}
	inside:=func(block IRBlockID,index int)bool{
		return success[block]&&!before[block]&&!failure[block]&&!after[block]&&
			(block!=outer.root.close.block||index<outer.root.close.receiverIndex)
	}
	for _,loc:=range []typedIRManualLocalResourcePosition{
		{local.root.construct.block,local.root.construct.index},{local.root.construct.block,local.root.store},
		{local.root.retire.block,local.root.retire.receiverIndex},{local.root.retire.block,local.root.retire.index},
		{local.root.retire.block,local.root.retireStore},
	}{
		if !inside(loc.block,loc.index){return fail("local acquisition/retirement outside outer successful interval")}
	}
	r:=&typedIRManualDualResourceUseProof{program:p,bindings:b,planner:q,outer:outer,local:local}
	outerBySite:=map[typedIRManualResourceLocation]typedIRManualResourceForward{}
	localBySite:=map[typedIRManualResourceLocation]typedIRManualResourceForward{}
	for _,edge:=range outer.forwards{
		if _,dup:=outerBySite[edge.location];dup{return fail("duplicate outer positional borrow at one site")}
		outerBySite[edge.location]=edge
	}
	for _,edge:=range local.forwards{
		if _,dup:=localBySite[edge.location];dup{return fail("duplicate local positional borrow at one site")}
		localBySite[edge.location]=edge
	}
	// Per-resource forwarding proofs already cover every live header
	// input independently. Join any common invocation without assuming
	// that all calls carry both resources (an ordinary borrower may
	// forward only one). The actual shared IR has two different
	// positional source formals, sole sampled SSA values and Places.
	for _,inner:=range local.forwards{
		ext,ok:=outerBySite[inner.location]
		if !ok{continue}
		if inner.location.function==nil||ext.location.function!=inner.location.function||
			ext.expression!=inner.expression||ext.from.function!=inner.from.function||
			ext.to.function!=inner.to.function||ext.from.symbol==inner.from.symbol||ext.to.symbol==inner.to.symbol||
			ext.from.variable==inner.from.variable||ext.to.variable==inner.to.variable||
			ext.argument==inner.argument||ext.sample==inner.sample||ext.place==inner.place||
			ext.loadIndex==inner.loadIndex||!reflect.DeepEqual(ext.instruction,inner.instruction){
			return fail("different two independent samples at common direct call")
		}
		r.shared=append(r.shared,typedIRManualDualResourceForward{inner.location.function,ext,inner})
	}
	return r,nil
}

func(r *typedIRManualDualResourceUseProof) revalidate()error{
	if r==nil{return fmt.Errorf("missing actual retained dual resource use proof")}
	now,err:=prepareTypedIRManualDualResourceUseProof(r.program,r.bindings,r.planner,r.outer,r.local)
	if err!=nil{return err}
	if !reflect.DeepEqual(now.shared,r.shared){return fmt.Errorf("different actual retained dual resource common call census")}
	return nil
}

type typedIRManualDualResourceReceiptForward struct {
	Function IRSymbolID `json:"function"`
	Instance IRInstanceID `json:"instance"`
	Target IRSymbolID `json:"target"`
	TargetInstance IRInstanceID `json:"target_instance"`
	Block IRBlockID `json:"block"`
	Index int `json:"index"`
	OuterArgument int `json:"outer_argument"`
	LocalArgument int `json:"local_argument"`
	OuterFrom IRSymbolID `json:"outer_from_symbol"`
	LocalFrom IRSymbolID `json:"local_from_symbol"`
	OuterTo IRSymbolID `json:"outer_to_symbol"`
	LocalTo IRSymbolID `json:"local_to_symbol"`
	OuterSample IRValueID `json:"outer_sample"`
	LocalSample IRValueID `json:"local_sample"`
	OuterPlace IRPlaceID `json:"outer_place"`
	LocalPlace IRPlaceID `json:"local_place"`
	OuterLoadIndex int `json:"outer_load_index"`
	LocalLoadIndex int `json:"local_load_index"`
	GoSpan IRSpan `json:"go_span"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
}
func(r *typedIRManualDualResourceUseProof) receipt()(any,error){
	if err:=r.revalidate();err!=nil{return nil,err}
	rows:=[]typedIRManualDualResourceReceiptForward{}
	for _,s:=range r.shared{
		a,b:=s.outer,s.local
		span:=a.instruction.Span
		file,digest,err:=typedIRManualLocalResourceReceiptFile(r.program,span)
		if err!=nil{return nil,err}
		rows=append(rows,typedIRManualDualResourceReceiptForward{
			Function:s.function.Symbol,Instance:s.function.Instance,Target:a.to.function.Symbol,TargetInstance:a.to.function.Instance,
			Block:a.location.block,Index:a.location.index,OuterArgument:a.argument,LocalArgument:b.argument,
			OuterFrom:a.from.symbol,LocalFrom:b.from.symbol,OuterTo:a.to.symbol,LocalTo:b.to.symbol,
			OuterSample:a.sample,LocalSample:b.sample,OuterPlace:a.place,LocalPlace:b.place,
			OuterLoadIndex:a.loadIndex,LocalLoadIndex:b.loadIndex,GoSpan:span,GoFile:file,GoSHA256:digest})
	}
	return struct{
		Schema string `json:"schema"`
		OwnerFunction IRSymbolID `json:"owner_function"`
		OwnerInstance IRInstanceID `json:"owner_instance"`
		OuterNamedType IRTypeID `json:"outer_named_type"`
		OuterPointerType IRTypeID `json:"outer_pointer_type"`
		LocalNamedType IRTypeID `json:"local_named_type"`
		LocalPointerType IRTypeID `json:"local_pointer_type"`
		OuterOwnerSymbol IRSymbolID `json:"outer_owner_symbol"`
		LocalOwnerSymbol IRSymbolID `json:"local_owner_symbol"`
		NestedNormalLifetime bool `json:"nested_normal_lifetime"`
		SharedForwards []typedIRManualDualResourceReceiptForward `json:"shared_forwards"`
	}{"go2rust-dual-nominal-resource-use/v1",r.outer.root.slot.function.Symbol,r.outer.root.slot.function.Instance,
		r.outer.namedType,r.outer.pointerType,r.local.namedType,r.local.pointerType,
		r.outer.root.slot.symbol,r.local.root.slot.symbol,true,rows},nil
}
