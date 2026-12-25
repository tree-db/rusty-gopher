package compiler

// Explicit readonly byte-view copy-out through a separately proved
// ordinary no-growth spread append. The resource byte suffix is read,
// not retained: the append result has the independent, actual local
// destination backing. The C source/IR no-growth proof is mandatory;
// this leaf neither grants general append growth nor emits an operation.

import (
	"fmt"
	"reflect"
)

const typedIRManualResourceBoundedSpreadCopyOutMode = "bounded_spread_append_no_growth"

type typedIRManualResourceCopyOutSite struct {
	Function IRSymbolID `json:"function"`
	Instance IRInstanceID `json:"instance"`
	Block IRBlockID `json:"block"`
	Index int `json:"index"`
	GoSpan IRSpan `json:"go_span"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	DestinationSymbol IRSymbolID `json:"destination_symbol"`
	Destination IRValueID `json:"destination"`
	Suffix IRValueID `json:"suffix"`
	Result IRValueID `json:"result"`
}

type typedIRManualResourceCopyOutReceipt struct {
	Mode string `json:"mode"`
	Sites []typedIRManualResourceCopyOutSite `json:"sites"`
}

type typedIRManualResourceCopyOut struct {
	proof *typedIRBoundedSpreadAppendProof
	receipt typedIRManualResourceCopyOutReceipt
}

func prepareTypedIRManualResourceCopyOut(r *typedIRManualResourceUseProof)(*typedIRManualResourceCopyOut,error){
	fail:=func()(*typedIRManualResourceCopyOut,error){
		return nil,fmt.Errorf("missing actual explicit readonly resource bounded spread append proof")
	}
	if r==nil||r.program==nil||r.bindings==nil||r.source==nil{return fail()}
	switch r.source.spec.ViewCopyOutMode{
	case "":
		// Old scalar and record view profiles do not admit a
		// byte-consuming append, even if some other proof exists.
		return nil,nil
	case typedIRManualResourceBoundedSpreadCopyOutMode:
	default:return nil,fmt.Errorf("unsupported explicit readonly resource view copy-out mode")
	}
	proof:=r.program.boundedSpreadAppend
	if proof==nil||proof.program!=r.program||proof.bindings!=r.bindings||
		r.bindings.Program!=r.program||proof.planner==nil||
		proof.planner.program!=r.program||proof.planner.familyBindings!=r.bindings||
		proof.planner.inventoryPending||len(proof.sites)==0{return fail()}
	if err:=proof.revalidate();err!=nil{return nil,err}
	return &typedIRManualResourceCopyOut{proof:proof,receipt:typedIRManualResourceCopyOutReceipt{
		Mode:typedIRManualResourceBoundedSpreadCopyOutMode,Sites:[]typedIRManualResourceCopyOutSite{}}},nil
}

// The whole monotone byte-view closure has completed before this
// consumer check. Both the actual fresh destination local and its
// sampled SSA header must be untainted, as must the resulting header.
// No borrowed suffix may be used as the destination, or be propagated
// into result storage. The existing C proof independently establishes
// fresh backing, sole actual store and no intervening alias/mutation,
// and the exact capacity/guard/loop shape.
func(c *typedIRManualResourceCopyOut) add(r *typedIRManualResourceUseProof,f *IRFunction,
	block IRBlockID,index,argument int,value IRValueID,i IRInstr,
	values map[typedIRManualResourceValue]bool,slots map[typedIRManualResourceViewSlot]bool)error{
	fail:=func()error{return irUnsupported(i.Span,"unproved actual readonly resource bounded spread append copy-out")}
	if c==nil||c.proof==nil||r==nil||r.program==nil||r.source==nil||r.bindings==nil||
		c.proof!=r.program.boundedSpreadAppend||c.proof.program!=r.program||c.proof.bindings!=r.bindings||
		r.source.spec.ViewCopyOutMode!=typedIRManualResourceBoundedSpreadCopyOutMode||
		f==nil||argument!=1||i.Op!=IRAppend||!i.Spread||len(i.Inputs)!=2||len(i.Results)!=1||
		value==0||value!=i.Inputs[1]||!values[typedIRManualResourceValue{f,value}]{return fail()}
	p:=r.program
	site,ok:=c.proof.site(f,block,index)
	if !ok||site==nil||site.function!=f||site.block!=block||site.index!=index||
		site.actual!=&f.Blocks[block].Instrs[index]||
		!reflect.DeepEqual(typedIRBoundedAppendCopyInstruction(i),site.instruction)||
		site.destination!=i.Inputs[0]||site.suffix!=value||site.result!=i.Results[0]||
		site.destination==0||site.result==0||site.destination==site.suffix||site.result==site.suffix||
		values[typedIRManualResourceValue{f,site.destination}]||
		values[typedIRManualResourceValue{f,site.result}]{
		return fail()
	}
	if !typedIRManualResourceByteSlice(typedIRMethodSiteValueType(p,f,site.destination))||
		!typedIRManualResourceByteSlice(typedIRMethodSiteValueType(p,f,site.suffix))||
		!typedIRManualResourceByteSlice(typedIRMethodSiteValueType(p,f,site.result)){return fail()}
	slot,ok:=typedIRManualResourceViewSlotFor(p,f,site.destinationSymbol)
	if !ok||slot.function!=f||slot.symbol!=site.destinationSymbol||slots[slot]{return fail()}
	// The C destination is an ordinary local, not a formal slot.
	local:=0
	for _,id:=range f.Locals{if id==site.destinationSymbol{local++}}
	if local!=1{return fail()}
	for _,prior:=range c.receipt.Sites{
		if prior.Function==f.Symbol&&prior.Block==block&&prior.Index==index{return fail()}
	}
	span:=i.Span
	if span.File==0||int(span.File)>=len(p.Files){return fail()}
	file:=p.Files[span.File]
	if site.source==nil||site.source.pkg==nil||file.ID!=span.File||file.Source==nil||file.AST==nil||
		p.SourcePackage(file.Package)!=site.source.pkg||p.fileIDs[file.AST]!=file.ID||
		span.Start<0||span.End<=span.Start||span.End>len(file.Source){return fail()}
	c.receipt.Sites=append(c.receipt.Sites,typedIRManualResourceCopyOutSite{
		Function:f.Symbol,Instance:f.Instance,Block:block,Index:index,GoSpan:span,
		GoFile:file.Path,GoSHA256:typedIRManualDigest(file.Source),DestinationSymbol:site.destinationSymbol,
		Destination:site.destination,Suffix:site.suffix,Result:site.result})
	return nil
}

func(c *typedIRManualResourceCopyOut) interfaceScope(r *typedIRManualResourceUseProof,q *typedIRInterfacePlanner)error{
	if c==nil||r==nil||r.program==nil||r.source==nil||r.bindings==nil||q==nil||
		c.proof==nil||c.proof!=r.program.boundedSpreadAppend||c.proof.program!=r.program||
		c.proof.bindings!=r.bindings||c.proof.planner!=q||q.program!=r.program||
		q.familyBindings!=r.bindings||q.inventoryPending||
		r.source.spec.ViewCopyOutMode!=typedIRManualResourceBoundedSpreadCopyOutMode||
		c.receipt.Mode!=typedIRManualResourceBoundedSpreadCopyOutMode||len(c.receipt.Sites)==0{
		return fmt.Errorf("different actual final readonly resource bounded spread append scope")
	}
	// checkViews already revalidated the whole source/IR receipt;
	// the resource use's own revalidate repeats that census. Bind
	// every selected copy-out row again to this same final C site.
	for _,row:=range c.receipt.Sites{
		f:=r.program.Function(row.Function)
		site,ok:=c.proof.site(f,row.Block,row.Index)
		if !ok||site==nil||f.Instance!=row.Instance||site.instruction.Span!=row.GoSpan||
			site.destinationSymbol!=row.DestinationSymbol||site.destination!=row.Destination||
			site.suffix!=row.Suffix||site.result!=row.Result{
			return fmt.Errorf("different actual retained readonly resource bounded spread append site")
		}
	}
	return nil
}
