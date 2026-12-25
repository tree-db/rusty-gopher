package compiler

// Explicit readonly resource view carrier. This is a proof over the
// existing generic record, Slice and sampled-method IR; it is not a
// renderer, a detached byte copy or an opaque-resource layout grant.
// The original scalar-only view proof remains the default.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

const typedIRManualResourceLocalRecordViewMode = "local_record_field_readonly"

type typedIRManualResourceCarrierFact struct {
	typ IRTypeID
	named *types.Named
	field *types.Var
	ordinal int
}
type typedIRManualResourceCarrierSite struct {
	Role string `json:"role"`
	Function IRSymbolID `json:"function"`
	Instance IRInstanceID `json:"instance"`
	Block IRBlockID `json:"block"`
	Index int `json:"index"`
	GoSpan IRSpan `json:"go_span"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	FieldOrdinal int `json:"field_ordinal"` // -1 for non-field operation
	Value IRValueID `json:"value,omitempty"`
	Place IRPlaceID `json:"place,omitempty"`
	Target IRSymbolID `json:"target,omitempty"`
}
type typedIRManualResourceCarrierReceipt struct {
	GoPackage string `json:"go_package"`
	Type string `json:"type"`
	Field string `json:"field"`
	FieldOrdinal int `json:"field_ordinal"`
	TypeID IRTypeID `json:"type_id"`
	Values int `json:"values"`
	Slots int `json:"slots"`
	Sites []typedIRManualResourceCarrierSite `json:"sites"`
}
type typedIRManualResourceCarriers struct {
	fact typedIRManualResourceCarrierFact
	composites map[typedIRManualResourceLocation]IRValueID
	methodOrigins map[*types.Func]bool
	observations []typedIRManualResourceViewObservation
	receipt typedIRManualResourceCarrierReceipt
}

func typedIRManualResourceCarrierPlain(i IRInstr)bool{
	return i.Receiver==IRReceiverNone&&i.DeclaringReceiver==0&&len(i.FieldPath)==0&&!i.Spread&&!i.Ellipsis&&
		i.BoundMask==0&&i.Token==token.ILLEGAL&&i.Constant==nil&&i.Index==0
}
func typedIRManualResourceCarrierScalar(t types.Type)bool{
	if t==nil{return false}
	_,basic:=t.Underlying().(*types.Basic)
	return basic&&typedIRManualValueType(t,map[types.Type]bool{})
}
func typedIRManualResourceCarrierShape(p *IRProgram,f *IRFunction,value IRValueID,ordinal int)(typedIRManualResourceCarrierFact,bool){
	var out typedIRManualResourceCarrierFact
	if value==0||int(value)>=len(f.Values)||f.Values[value].ID!=value{return out,false}
	id:=f.Values[value].Type
	if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id||p.Types[id].Kind!=IRTypeNamed{return out,false}
	named,ok:=p.Types[id].Go.(*types.Named)
	if !ok||named.Obj()==nil||named.Obj().Pkg()==nil||named.Obj().Parent()!=named.Obj().Pkg().Scope()||
		named.Obj().Pkg().Scope().Lookup(named.Obj().Name())!=named.Obj()||named.Origin()!=named||
		typedIRParamLen(named.TypeParams())!=0||p.packageIDs[named.Obj().Pkg()]==0{return out,false}
	record,ok:=named.Underlying().(*types.Struct)
	if !ok||ordinal<0||ordinal>=record.NumFields(){return out,false}
	field:=record.Field(ordinal)
	underlying:=p.Types[id].Underlying
	if field.Embedded()||!typedIRManualResourceByteSlice(field.Type())||underlying==0||int(underlying)>=len(p.Types)||
		p.Types[underlying].Kind!=IRTypeStruct||len(p.Types[underlying].Fields)!=record.NumFields()||
		p.Types[underlying].Fields[ordinal].Go!=field||
		!typedIRManualResourceByteSlice(typedIRMethodSiteType(p,p.Types[underlying].Fields[ordinal].Type)){return out,false}
	return typedIRManualResourceCarrierFact{id,named,field,ordinal},true
}

// A carrier slot is an original ordinary local variable. No captured,
// formal/result/global/native slot or arbitrary pointer location can
// acquire the resource-backed field through this first scope.
func typedIRManualResourceCarrierSlot(p *IRProgram,f *IRFunction,id IRPlaceID,fact typedIRManualResourceCarrierFact)(typedIRManualResourceViewSlot,bool){
	var out typedIRManualResourceViewSlot
	if id==0||int(id)>=len(f.Places){return out,false}
	place:=f.Places[id]
	symbol:=place.Symbol
	if place.ID!=id||place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
		place.Type!=fact.typ||symbol==0||int(symbol)>=len(p.Symbols){return out,false}
	s:=p.Symbols[symbol]
	v,ok:=s.Object.(*types.Var)
	pkg:=p.SourcePackage(f.Package)
	if !ok||pkg==nil||v.Pkg()!=pkg.Type||v.Parent()==pkg.Type.Scope()||s.ID!=symbol||
		s.Kind!=IRSymbolVar||s.Type!=fact.typ||s.Package!=f.Package||s.Global||s.External||
		!types.Identical(v.Type(),fact.named){return out,false}
	for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells,[]IRSymbolID{f.Receiver}}{
		for _,x:=range group{if x==symbol{return out,false}}
	}
	count:=0
	for _,x:=range f.Locals{if x==symbol{count++}}
	return typedIRManualResourceViewSlot{f,symbol},count==1
}

func typedIRManualResourceCarrierFieldPlace(p *IRProgram,f *IRFunction,place IRPlace,fact typedIRManualResourceCarrierFact,
	slots map[typedIRManualResourceViewSlot]bool)(typedIRManualResourceViewSlot,*types.Var,bool){
	var out typedIRManualResourceViewSlot
	if place.Kind!=IRPlaceField||place.Symbol!=0||place.Base!=0||place.Index!=0||len(place.Field)!=1||place.Parent==0{return out,nil,false}
	slot,ok:=typedIRManualResourceCarrierSlot(p,f,place.Parent,fact)
	if !ok||!slots[slot]{return out,nil,false}
	i:=place.Field[0]
	record:=fact.named.Underlying().(*types.Struct)
	if i<0||i>=record.NumFields()||i==fact.ordinal{return out,nil,false}
	field:=record.Field(i)
	if field.Embedded()||!typedIRManualResourceCarrierScalar(field.Type())||
		!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,place.Type),field.Type()){return out,nil,false}
	return slot,field,true
}

func typedIRManualResourceCarrierSourceNode(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,span IRSpan,
	accept func(ast.Node)bool)(ast.Node,*Package,bool){
	if span.File==0||int(span.File)>=len(p.Files)||span.End<=span.Start{return nil,nil,false}
	file:=p.Files[span.File]
	if file.AST==nil||file.Source==nil||file.Package!=f.Package||p.fileIDs[file.AST]!=span.File{return nil,nil,false}
	source:=p.SourcePackage(f.Package)
	x:=b.Graph.Instance(f.Instance)
	if source==nil||source.Info==nil||x==nil||x.External||x.Package!=source||x.Decl==nil||
		f.Decl!=x.Decl||f.Body==nil||f.Body!=x.Decl.Body||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||
		b.functions[x.ID]!=f.Symbol||p.Function(f.Symbol)!=f{return nil,nil,false}
	var found ast.Node
	count:=0
	ast.Inspect(f.Body,func(n ast.Node)bool{
		if n==nil{return false}
		switch z:=n.(type){
		case *ast.FuncLit:return false
		case *ast.RangeStmt:
			if b.Graph.RangeClosure(f.Instance,z)!=nil{return false}
		}
		if !accept(n)||p.SpanNode(n)!=span{return true}
		if expr,ok:=n.(ast.Expr);ok{
			pkg,owner:=typedIRMethodSiteSourceOwner(b,f,expr)
			if pkg!=source||owner!=x{return false}
		}
		found=n;count++
		return true
	})
	return found,source,count==1
}

func typedIRManualResourceCarrierConstructor(b *typedIRInstanceBindings,f *IRFunction,fact typedIRManualResourceCarrierFact)(*typedIRInstance,bool){
	p:=b.Program
	x:=b.Graph.Instance(f.Instance)
	if x==nil||x.External||x.InitOwner||x.Manual!=nil||x.Origin==nil||x.Decl==nil||x.Package==nil||
		len(x.Args)!=0||x.Signature==nil||x.Signature.Recv()!=nil||x.Signature.Variadic()||
		x.Signature.Params().Len()!=1||x.Signature.Results().Len()!=1||x.Signature.Results().At(0).Name()!=""||
		!typedIRManualResourceByteSlice(x.Signature.Params().At(0).Type())||
		!types.Identical(x.Signature.Results().At(0).Type(),fact.named)||
		f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].Object!=x.Origin||p.Symbols[f.Symbol].External||
		b.functions[x.ID]!=f.Symbol||p.Function(f.Symbol)!=f||f.Decl!=x.Decl||f.Body!=x.Decl.Body||
		f.Package!=p.packageIDs[x.Package.Type]||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||f.Receiver!=0||
		len(f.Params)!=1||len(f.Results)!=1||len(f.Captures)!=0||len(f.CapturedCells)!=0||
		f.Params[0]==0||int(f.Params[0])>=len(p.Symbols)||p.Symbols[f.Params[0]].Object!=x.Signature.Params().At(0){
		return nil,false
	}
	return x,true
}

// One original keyed composite, one directly sampled byte formal, one
// checked field. Other fields are ordinary implicit zero values.
func typedIRManualResourceCarrierComposite(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,loc typedIRManualResourceLocation,
	i IRInstr,slots map[typedIRManualResourceViewSlot]bool)(typedIRManualResourceCarrierFact,error){
	var out typedIRManualResourceCarrierFact
	fail:=func()(typedIRManualResourceCarrierFact,error){return out,irUnsupported(i.Span,"unproved actual readonly resource record composite")}
	if i.Op!=IRComposite||len(i.Inputs)!=1||len(i.Results)!=1||len(i.CompositeKeys)!=1||len(i.CompositeKeys[0])!=1||
		len(i.Places)!=0||i.Symbol!=0||i.Instance!=0||i.Callee!=0||i.Closure!=0||!typedIRManualResourceCarrierPlain(i){return fail()}
	fact,ok:=typedIRManualResourceCarrierShape(p,f,i.Results[0],i.CompositeKeys[0][0])
	if !ok||i.Type!=fact.typ{return fail()}
	x,ok:=typedIRManualResourceCarrierConstructor(b,f,fact)
	if !ok{return fail()}
	sourceNode,source,ok:=typedIRManualResourceCarrierSourceNode(p,b,f,i.Span,func(n ast.Node)bool{_,ok:=n.(*ast.CompositeLit);return ok})
	if !ok{return fail()}
	lit:=sourceNode.(*ast.CompositeLit)
	if len(lit.Elts)!=1||!types.Identical(source.Info.TypeOf(lit),fact.named){return fail()}
	kv,ok:=lit.Elts[0].(*ast.KeyValueExpr)
	if !ok{return fail()}
	key,_:=kv.Key.(*ast.Ident)
	name,_:=ast.Unparen(kv.Value).(*ast.Ident)
	if key==nil||name==nil||source.Info.Uses[key]!=fact.field||source.Info.Uses[name]!=x.Signature.Params().At(0){return fail()}
	sample,op,ok:=typedIRManualResourceProducer(f,i.Inputs[0])
	if !ok||op.Op!=IRLoad||len(op.Places)!=1||len(op.Results)!=1||op.Results[0]!=i.Inputs[0]||
		op.Span!=p.SpanNode(name)||!typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{sample.block,sample.index},
			typedIRStaticCallablePosition{loc.block,loc.index}){return fail()}
	slot,ok:=typedIRManualResourceViewPlace(p,f,op.Places[0])
	if !ok||!slots[slot]||slot.symbol!=f.Params[0]{return fail()}
	return fact,nil
}

func typedIRManualResourceCarrierOnlyUse(f *IRFunction,value IRValueID)(typedIRManualResourceLocation,bool,int,bool){
	var out typedIRManualResourceLocation
	callee,operand,count:=false,-1,0
	if value==0{return out,false,-1,false}
	for _,place:=range f.Places[1:]{if place.Base==value||place.Index==value{return out,false,-1,false}}
	for _,block:=range f.Blocks[1:]{
		for j,i:=range block.Instrs{
			if i.Callee==value{out,callee,operand=typedIRManualResourceLocation{f,block.ID,j},true,-1;count++}
			for a,v:=range i.Inputs{if v==value{out,callee,operand=typedIRManualResourceLocation{f,block.ID,j},false,a;count++}}
		}
		for _,v:=range block.Term.Inputs{if v==value{return out,false,-1,false}}
	}
	return out,callee,operand,count==1
}

// The receiver method is ordinary generated source, not a provider.
// Only its actual single disjoint scalar field read is admitted. Join
// source and exact existing IR pointer/field geometry independently.
func typedIRManualResourceCarrierScalarMethod(p *IRProgram,b *typedIRInstanceBindings,target *IRFunction,
	fact typedIRManualResourceCarrierFact)(*typedIRInstance,int,error){
	fail:=func()(*typedIRInstance,int,error){return nil,0,fmt.Errorf("unproved actual readonly resource carrier scalar method")}
	if target==nil||target.Receiver==0||int(target.Receiver)>=len(p.Symbols)||target.Closure!=0||
		target.ManualAdapter!=0||target.InitOwner||len(target.Params)!=0||len(target.Results)!=1||
		len(target.Locals)!=0||len(target.Captures)!=0||len(target.CapturedCells)!=0||
		target.Entry!=1||len(target.Blocks)!=2||len(target.Values)!=3||len(target.Places)!=4{return fail()}
	x:=b.Graph.Instance(target.Instance)
	if x==nil||x.External||x.InitOwner||x.Manual!=nil||x.Origin==nil||x.Package==nil||x.Decl==nil||
		x.Decl!=target.Decl||x.Decl.Body!=target.Body||x.Decl.Body==nil||x.Package.Type!=fact.named.Obj().Pkg()||
		target.Package!=p.packageIDs[x.Package.Type]||target.Symbol==0||int(target.Symbol)>=len(p.Symbols)||
		p.Symbols[target.Symbol].Object!=x.Origin||p.Symbols[target.Symbol].External||
		b.functions[x.ID]!=target.Symbol||p.Function(target.Symbol)!=target||
		x.Signature==nil||x.Signature.Recv()==nil||len(x.Args)!=0||x.Signature.Variadic()||
		x.Signature.Params().Len()!=0||x.Signature.Results().Len()!=1||x.Signature.Results().At(0).Name()!=""||
		!types.Identical(x.Signature.Recv().Type(),types.NewPointer(fact.named))||
		p.Symbols[target.Receiver].Object!=x.Signature.Recv()||
		!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,target.Signature),x.Signature)||
		!typedIRManualResourceCarrierScalar(x.Signature.Results().At(0).Type()){return fail()}
	body:=target.Body
	if len(body.List)!=1{return fail()}
	ret,_:=body.List[0].(*ast.ReturnStmt)
	if ret==nil||len(ret.Results)!=1{return fail()}
	selector,_:=ast.Unparen(ret.Results[0]).(*ast.SelectorExpr)
	if selector==nil{return fail()}
	name,_:=ast.Unparen(selector.X).(*ast.Ident)
	info:=x.Package.Info
	if info==nil||name==nil||info.Uses[name]!=x.Signature.Recv(){return fail()}
	sel:=info.Selections[selector]
	if sel==nil||sel.Kind()!=types.FieldVal||len(sel.Index())!=1{return fail()}
	ordinal:=sel.Index()[0]
	record:=fact.named.Underlying().(*types.Struct)
	if ordinal<0||ordinal>=record.NumFields()||ordinal==fact.ordinal{return fail()}
	field:=record.Field(ordinal)
	if field.Embedded()||sel.Obj()!=field||info.Uses[selector.Sel]!=field||
		!typedIRManualResourceCarrierScalar(field.Type())||!types.Identical(field.Type(),x.Signature.Results().At(0).Type()){return fail()}
	block:=target.Blocks[1]
	if block.ID!=1||len(block.Instrs)!=2||block.Term.Kind!=IRReturn||block.Term.UseResultSlots||
		len(block.Term.Inputs)!=1||len(block.Term.Targets)!=0||block.Term.Span!=p.SpanNode(ret){return fail()}
	load,read:=block.Instrs[0],block.Instrs[1]
	if load.Op!=IRLoad||len(load.Places)!=1||len(load.Results)!=1||len(load.Inputs)!=0||
		load.Span!=p.SpanNode(name)||read.Op!=IRLoad||len(read.Places)!=1||len(read.Results)!=1||len(read.Inputs)!=0||
		read.Span!=p.SpanNode(selector)||block.Term.Inputs[0]!=read.Results[0]{return fail()}
	for _,op:=range []IRInstr{load,read}{
		if !typedIRManualResourceCarrierPlain(op)||op.Symbol!=0||op.Callee!=0||op.Instance!=0||op.Closure!=0||
			len(op.CompositeKeys)!=0||op.Results[0]==0||int(op.Results[0])>=len(target.Values)||
			op.Type!=target.Values[op.Results[0]].Type{return fail()}
	}
	rp,dp,fp:=target.Places[1],target.Places[2],target.Places[3]
	if load.Places[0]!=1||read.Places[0]!=3||rp.ID!=1||rp.Kind!=IRPlaceSymbol||rp.Symbol!=target.Receiver||
		rp.Parent!=0||rp.Base!=0||rp.Index!=0||len(rp.Field)!=0||rp.Span!=p.SpanNode(name)||
		!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,rp.Type),x.Signature.Recv().Type())||
		dp.ID!=2||dp.Kind!=IRPlaceDeref||dp.Parent!=0||dp.Base!=load.Results[0]||dp.Symbol!=0||dp.Index!=0||len(dp.Field)!=0||
		dp.Type!=fact.typ||dp.Span!=p.SpanNode(selector)||fp.ID!=3||fp.Kind!=IRPlaceField||fp.Parent!=2||
		fp.Base!=0||fp.Symbol!=0||fp.Index!=0||len(fp.Field)!=1||fp.Field[0]!=ordinal||fp.Span!=p.SpanNode(selector)||
		!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,fp.Type),field.Type())||
		!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,target,read.Results[0]),field.Type())||
		!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,target,load.Results[0]),x.Signature.Recv().Type()){
		return fail()
	}
	return x,ordinal,nil
}

type typedIRManualResourceCarrierMethodSite struct{
	address,method,invoke typedIRManualResourceLocation
	selector *ast.SelectorExpr
	target *typedIRInstance
	field int
}

// Exact implicit address sampling of an actual ordinary local record,
// immediate MethodRef formation, and sole ordinary callable call.
func typedIRManualResourceCarrierMethod(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
	at typedIRManualResourceLocation,slot typedIRManualResourceViewSlot,fact typedIRManualResourceCarrierFact)(typedIRManualResourceCarrierMethodSite,error){
	var out typedIRManualResourceCarrierMethodSite
	i:=f.Blocks[at.block].Instrs[at.index]
	fail:=func()(typedIRManualResourceCarrierMethodSite,error){return out,irUnsupported(i.Span,"unproved actual readonly resource carrier method receiver")}
	if i.Op!=IRAddress||len(i.Places)!=1||len(i.Results)!=1||len(i.Inputs)!=0||
		!typedIRManualResourceCarrierPlain(i)||i.Symbol!=0||i.Callee!=0||i.Instance!=0||i.Closure!=0||len(i.CompositeKeys)!=0||
		!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Results[0]),types.NewPointer(fact.named))||
		f.Values[i.Results[0]].Span!=i.Span||i.Type!=f.Values[i.Results[0]].Type{return fail()}
	method,isCallee,arg,ok:=typedIRManualResourceCarrierOnlyUse(f,i.Results[0])
	if !ok||isCallee||arg!=0||method.block!=at.block||method.index!=at.index+1{return fail()}
	m:=f.Blocks[method.block].Instrs[method.index]
	if !typedIRCheckedMethodInstructionShape(m)||m.Receiver!=IRReceiverPointer||len(m.FieldPath)!=0||
		m.Span!=i.Span||m.Inputs[0]!=i.Results[0]||m.Symbol==0||int(m.Symbol)>=len(p.Symbols){return fail()}
	target:=p.Function(m.Symbol)
	x,field,err:=typedIRManualResourceCarrierScalarMethod(p,b,target,fact)
	if err!=nil{return out,err}
	if x.ID!=m.Instance||b.functions[x.ID]!=m.Symbol||p.Symbols[m.Symbol].Object!=x.Origin{return fail()}
	invoke,isCallee,_,ok:=typedIRManualResourceCarrierOnlyUse(f,m.Results[0])
	if !ok||!isCallee||invoke.block!=at.block||invoke.index!=method.index+1{return fail()}
	callOp:=f.Blocks[invoke.block].Instrs[invoke.index]
	if callOp.Op!=IRCall||callOp.Callee!=m.Results[0]||callOp.Symbol!=0||callOp.Instance!=0||callOp.Closure!=0||
		!typedIRManualResourceCarrierPlain(callOp)||len(callOp.Places)!=0||len(callOp.CompositeKeys)!=0||
		len(callOp.Inputs)!=0||len(callOp.Results)!=1{return fail()}
	n,source,ok:=typedIRManualResourceCarrierSourceNode(p,b,f,callOp.Span,func(n ast.Node)bool{_,ok:=n.(*ast.CallExpr);return ok})
	if !ok{return fail()}
	call:=n.(*ast.CallExpr)
	selector,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if selector==nil||p.SpanNode(call.Fun)!=m.Span||len(call.Args)!=0||call.Ellipsis.IsValid(){return fail()}
	name,_:=ast.Unparen(selector.X).(*ast.Ident)
	if name==nil||source.Info.Uses[name]!=p.Symbols[slot.symbol].Object||!source.Info.Types[name].Addressable()||
		!typedIRMethodSiteIdentical(source.Info.TypeOf(name),fact.named)||f.Places[i.Places[0]].Span!=p.SpanNode(name){return fail()}
	ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
	if !ok||ref.Kind!=typedIRBoundMethod||ref.Origin!=x.Origin||ref.Instance!=x.ID||ref.Closure!=0||
		ref.DynamicInterface||ref.ReceiverMode!=typedIRPointerReceiver||ref.ReceiverBase!=selector.X||
		ref.Selection==nil||ref.Selection!=source.Info.Selections[selector]||ref.Selection.Kind()!=types.MethodVal||
		ref.Selection.Obj()!=x.Origin||len(ref.Selection.Index())!=1||len(ref.ReceiverPath)!=0||
		ref.Indirect!=ref.Selection.Indirect()||!typedIRMethodSiteIdentical(ref.ReceiverType,fact.named)||
		!typedIRMethodSiteIdentical(ref.Selection.Recv(),fact.named)||
		!typedIRMethodSiteIdentical(ref.DeclaredReceiver,x.Signature.Recv().Type())||ref.Signature==nil||ref.Signature.Recv()!=nil||
		!typedIRMethodSiteIdentical(ref.Signature,typedIRSignatureWithoutReceiver(x.Signature))||
		!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,m.Type),ref.Signature)||
		!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,m.Results[0]),ref.Signature)||
		!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,callOp.Type),ref.Signature)||
		!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,callOp.Results[0]),x.Signature.Results().At(0).Type()){
		return fail()
	}
	return typedIRManualResourceCarrierMethodSite{at,method,invoke,selector,x,field},nil
}


// One monotone field-path closure after the ordinary byte-view closure
// has reached its fixed point. This profile never projects a byte
// field back into a slice, so no second byte-view propagation is needed.
func(r *typedIRManualResourceUseProof) checkRecordCarriers(byteValues map[typedIRManualResourceValue]bool,
	byteSlots map[typedIRManualResourceViewSlot]bool)(*typedIRManualResourceCarriers,error){
	p,b:=r.program,r.bindings
	fail:=func()(*typedIRManualResourceCarriers,error){return nil,fmt.Errorf("unproved actual complete readonly resource record carrier")}
	c:=&typedIRManualResourceCarriers{composites:map[typedIRManualResourceLocation]IRValueID{},
		methodOrigins:map[*types.Func]bool{}}
	records:=map[typedIRManualResourceValue]bool{}
	slots:=map[typedIRManualResourceViewSlot]bool{}
	var constructor *IRFunction
	for _,f:=range p.Functions{
		for _,block:=range f.Blocks[1:]{
			for j,i:=range block.Instrs{
				if i.Op!=IRComposite{continue}
				hit:=false
				for _,v:=range i.Inputs{if byteValues[typedIRManualResourceValue{f,v}]{hit=true}}
				if !hit{continue}
				loc:=typedIRManualResourceLocation{f,block.ID,j}
				fact,err:=typedIRManualResourceCarrierComposite(p,b,f,loc,i,byteSlots)
				if err!=nil{return nil,err}
				// First explicit mode has one original carrier construction,
				// one canonical record identity and one direct byte field.
				if constructor!=nil{return fail()}
				c.fact,constructor=fact,f
				c.composites[loc]=i.Inputs[0]
				records[typedIRManualResourceValue{f,i.Results[0]}]=true
			}
		}
	}
	if constructor==nil||len(c.composites)!=1{return fail()}
	fact:=c.fact
	ctor,ok:=typedIRManualResourceCarrierConstructor(b,constructor,fact)
	if !ok{return fail()}
	hasReturn:=false
	type directCall struct{location typedIRManualResourceLocation; expression *ast.CallExpr; result IRValueID}
	calls:=map[typedIRManualResourceLocation]directCall{}
	for changed:=true;changed;{
		changed=false
		for _,f:=range p.Functions{
			for _,block:=range f.Blocks[1:]{
				for j,i:=range block.Instrs{
					switch i.Op{
					case IRStore:
						if len(i.Inputs)!=1||!records[typedIRManualResourceValue{f,i.Inputs[0]}]{continue}
						if len(i.Places)!=1{return fail()}
						slot,ok:=typedIRManualResourceCarrierSlot(p,f,i.Places[0],fact)
						if !ok{return fail()}
						if !slots[slot]{slots[slot]=true;changed=true}
					case IRLoad:
						if len(i.Places)!=1{continue}
						slot,ok:=typedIRManualResourceCarrierSlot(p,f,i.Places[0],fact)
						if !ok||!slots[slot]{continue}
						if len(i.Results)!=1||i.Type!=fact.typ||i.Results[0]==0||int(i.Results[0])>=len(f.Values)||
							f.Values[i.Results[0]].Type!=fact.typ{return fail()}
						key:=typedIRManualResourceValue{f,i.Results[0]}
						if !records[key]{records[key]=true;changed=true}
					case IRCall:
						if !hasReturn||p.Function(i.Symbol)!=constructor{continue}
						if f==constructor||len(i.Inputs)!=1||!byteValues[typedIRManualResourceValue{f,i.Inputs[0]}]||
							len(i.Results)!=1||i.Results[0]==0||int(i.Results[0])>=len(f.Values)||
							f.Values[i.Results[0]].Type!=fact.typ{return fail()}
						loc:=typedIRManualResourceLocation{f,block.ID,j}
						if _,known:=calls[loc];!known{
							slot,local,err:=typedIRManualResourceLocalViewArgument(p,b,f,block.ID,j,0)
							if err!=nil{return nil,err}
							if !local||slot.function!=constructor||slot.symbol!=constructor.Params[0]||!byteSlots[slot]{return fail()}
							n,source,ok:=typedIRManualResourceCarrierSourceNode(p,b,f,i.Span,func(n ast.Node)bool{_,ok:=n.(*ast.CallExpr);return ok})
							if !ok{return fail()}
							call:=n.(*ast.CallExpr)
							ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
							if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=ctor.Origin||ref.Instance!=ctor.ID||
								source.Info==nil||len(call.Args)!=1{return fail()}
							calls[loc]=directCall{loc,call,i.Results[0]}
						}
						key:=typedIRManualResourceValue{f,i.Results[0]}
						if !records[key]{records[key]=true;changed=true}
					}
				}
				for _,v:=range block.Term.Inputs{
					if !records[typedIRManualResourceValue{f,v}]{continue}
					if f!=constructor||block.Term.Kind!=IRReturn||block.Term.UseResultSlots||len(block.Term.Inputs)!=1{return fail()}
					if !hasReturn{hasReturn=true;changed=true}
				}
			}
		}
	}
	if !hasReturn||len(calls)==0||len(slots)==0{return fail()}

	c.receipt=typedIRManualResourceCarrierReceipt{GoPackage:fact.named.Obj().Pkg().Path(),
		Type:fact.named.Obj().Name(),Field:fact.field.Name(),FieldOrdinal:fact.ordinal,TypeID:fact.typ,
		Values:len(records),Slots:len(slots),Sites:[]typedIRManualResourceCarrierSite{}}
	add:=func(role string,loc typedIRManualResourceLocation,span IRSpan,value IRValueID,place IRPlaceID,target IRSymbolID,arg int,field ...int){
		ordinal:=-1
		if len(field)==1{ordinal=field[0]}
		c.receipt.Sites=append(c.receipt.Sites,typedIRManualResourceCarrierSite{
			Role:role,Function:loc.function.Symbol,Instance:loc.function.Instance,Block:loc.block,Index:loc.index,
			GoSpan:span,FieldOrdinal:ordinal,Value:value,Place:place,Target:target})
		c.observations=append(c.observations,typedIRManualResourceViewObservation{loc,arg,false})
	}
	expected:=map[typedIRManualResourceGraphUseKey]*types.Func{}
	for _,call:=range calls{
		key:=typedIRManualResourceGraphUseKey{call.location.function.Instance,ast.Unparen(call.expression.Fun)}
		if expected[key]!=nil{return fail()}
		expected[key]=ctor.Origin
	}
	methodSites:=map[typedIRManualResourceLocation]typedIRManualResourceCarrierMethodSite{}
	expectedSource:=map[typedIRManualResourceViewSlot]map[*ast.Ident]bool{}
	declared:=map[typedIRManualResourceViewSlot]int{}
	produced:=map[typedIRManualResourceValue]int{}
	stored:=map[typedIRManualResourceViewSlot]int{}
	returns:=0
	for _,f:=range p.Functions{
		rootPlaces:=map[IRPlaceID]typedIRManualResourceViewSlot{}
		fieldPlaces:=map[IRPlaceID]typedIRManualResourceViewSlot{}
		for _,place:=range f.Places[1:]{
			if records[typedIRManualResourceValue{f,place.Base}]||records[typedIRManualResourceValue{f,place.Index}]{
				return fail()
			}
			if slot,ok:=typedIRManualResourceCarrierSlot(p,f,place.ID,fact);ok&&slots[slot]{
				n,source,ok:=typedIRManualResourceCarrierSourceNode(p,b,f,place.Span,func(n ast.Node)bool{_,ok:=n.(*ast.Ident);return ok})
				if !ok{return fail()}
				name:=n.(*ast.Ident)
				obj:=p.Symbols[slot.symbol].Object
				if source.Info.Uses[name]==obj{
					if expectedSource[slot]==nil{expectedSource[slot]=map[*ast.Ident]bool{}}
					expectedSource[slot][name]=true
				}else if source.Info.Defs[name]!=obj{return fail()}
				rootPlaces[place.ID]=slot
				continue
			}
			if _,ok:=rootPlaces[place.Parent];ok{
				slot,field,ok:=typedIRManualResourceCarrierFieldPlace(p,f,place,fact,slots)
				if !ok{return fail()}
				n,source,ok:=typedIRManualResourceCarrierSourceNode(p,b,f,place.Span,func(n ast.Node)bool{_,ok:=n.(*ast.SelectorExpr);return ok})
				if !ok{return fail()}
				selector:=n.(*ast.SelectorExpr)
				name,_:=ast.Unparen(selector.X).(*ast.Ident)
				sel:=source.Info.Selections[selector]
				if name==nil||source.Info.Uses[name]!=p.Symbols[slot.symbol].Object||
					sel==nil||sel.Kind()!=types.FieldVal||len(sel.Index())!=1||sel.Index()[0]!=place.Field[0]||
					sel.Obj()!=field||source.Info.Uses[selector.Sel]!=field||
					f.Places[place.Parent].Span!=p.SpanNode(name){return fail()}
				fieldPlaces[place.ID]=slot
			}else if _,ok:=fieldPlaces[place.Parent];ok{return fail()}
		}
		for _,block:=range f.Blocks[1:]{
			for j,i:=range block.Instrs{
				loc:=typedIRManualResourceLocation{f,block.ID,j}
				if records[typedIRManualResourceValue{f,i.Callee}]{return fail()}
				if slot:=(typedIRManualResourceViewSlot{f,i.Symbol});slots[slot]{
					if i.Op!=IRDeclare||i.Type!=fact.typ||len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0{return fail()}
					declared[slot]++
				}
				for _,id:=range i.Places{
					if slot,ok:=rootPlaces[id];ok{
						if len(i.Places)!=1{return fail()}
						switch i.Op{
						case IRStore:
							if len(i.Inputs)!=1||!records[typedIRManualResourceValue{f,i.Inputs[0]}]{return fail()}
							stored[slot]++
							add("store_local_carrier",loc,i.Span,i.Inputs[0],id,0,0)
						case IRLoad:
							if len(i.Results)!=1||!records[typedIRManualResourceValue{f,i.Results[0]}]{return fail()}
							add("load_local_carrier",loc,i.Span,i.Results[0],id,0,-1)
						case IRAddress:
							site,err:=typedIRManualResourceCarrierMethod(p,b,f,loc,slot,fact)
							if err!=nil{return nil,err}
							if _,ok:=methodSites[site.method];ok{return fail()}
							methodSites[site.method]=site
							key:=typedIRManualResourceGraphUseKey{f.Instance,site.selector}
							if expected[key]!=nil{return fail()}
							expected[key]=site.target.Origin
							m:=f.Blocks[site.method.block].Instrs[site.method.index]
							call:=f.Blocks[site.invoke.block].Instrs[site.invoke.index]
							add("sample_local_carrier_address",loc,i.Span,i.Results[0],id,m.Symbol,-1)
							add("form_local_carrier_scalar_method",site.method,m.Span,m.Results[0],0,m.Symbol,0)
							add("invoke_local_carrier_scalar_method",site.invoke,call.Span,call.Results[0],0,m.Symbol,-1)
							if !c.methodOrigins[site.target.Origin]{
								c.methodOrigins[site.target.Origin]=true
								target:=p.Function(m.Symbol)
								read:=target.Blocks[1].Instrs[1]
								add("read_disjoint_receiver_scalar",typedIRManualResourceLocation{target,1,1},read.Span,read.Results[0],read.Places[0],m.Symbol,-1,site.field)
							}
						default:return fail()
						}
					}else if _,ok:=fieldPlaces[id];ok{
						if len(i.Places)!=1{return fail()}
						switch i.Op{
						case IRStore:
							if len(i.Inputs)!=1||records[typedIRManualResourceValue{f,i.Inputs[0]}]||
								byteValues[typedIRManualResourceValue{f,i.Inputs[0]}]||
								!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Inputs[0]),typedIRMethodSiteType(p,f.Places[id].Type)){return fail()}
							add("store_disjoint_local_scalar",loc,i.Span,i.Inputs[0],id,0,0,f.Places[id].Field[0])
						case IRLoad:
							if len(i.Results)!=1{return fail()}
							add("read_disjoint_local_scalar",loc,i.Span,i.Results[0],id,0,-1,f.Places[id].Field[0])
						default:return fail()
						}
					}
				}
				for a,v:=range i.Inputs{
					if !records[typedIRManualResourceValue{f,v}]{continue}
					// Whole record copies remain ordinary local storage.
					if a!=0||i.Op!=IRStore||len(i.Inputs)!=1||len(i.Places)!=1||rootPlaces[i.Places[0]].symbol==0{return fail()}
				}
				for _,v:=range i.Results{
					key:=typedIRManualResourceValue{f,v}
					if !records[key]{continue}
					switch i.Op{
					case IRComposite:
						if c.composites[loc]==0{return fail()}
						add("construct_record_view",loc,i.Span,v,0,0,-1,fact.ordinal)
					case IRLoad:
						if len(i.Places)!=1||rootPlaces[i.Places[0]].symbol==0{return fail()}
					case IRCall:
						call,ok:=calls[loc];if !ok||call.result!=v{return fail()}
						add("receive_direct_record_result",loc,i.Span,v,0,i.Symbol,-1)
					default:return fail()
					}
					produced[key]++
				}
			}
			for _,v:=range block.Term.Inputs{
				if !records[typedIRManualResourceValue{f,v}]{continue}
				if f!=constructor||block.Term.Kind!=IRReturn||block.Term.UseResultSlots||len(block.Term.Inputs)!=1{return fail()}
				n,source,ok:=typedIRManualResourceCarrierSourceNode(p,b,f,block.Term.Span,func(n ast.Node)bool{_,ok:=n.(*ast.ReturnStmt);return ok})
				if !ok{return fail()}
				ret:=n.(*ast.ReturnStmt)
				if len(ret.Results)!=1{return fail()}
				name,_:=ast.Unparen(ret.Results[0]).(*ast.Ident)
				_,op,ok:=typedIRManualResourceProducer(f,v)
				if !ok||name==nil||op.Op!=IRLoad||len(op.Places)!=1{return fail()}
				slot:=rootPlaces[op.Places[0]]
				if slot.symbol==0||source.Info.Uses[name]!=p.Symbols[slot.symbol].Object||op.Span!=p.SpanNode(name){return fail()}
				add("return_local_record_view",typedIRManualResourceLocation{f,block.ID,len(block.Instrs)},block.Term.Span,v,op.Places[0],0,-1)
				returns++
			}
			if f==constructor&&block.Term.Kind==IRReturn&&
				(len(block.Term.Inputs)!=1||!records[typedIRManualResourceValue{f,block.Term.Inputs[0]}]){return fail()}
		}
		// Rejoin every original checked local variable use. An unsafe
		// layout query, excluded closure, unknown address or expression
		// cannot silently avoid this exact physical Place census.
		for slot:=range slots{
			if slot.function!=f{continue}
			if f.Body==nil||f.Closure!=0||f.ManualAdapter!=0||f.InitOwner{return fail()}
			pkg:=p.SourcePackage(f.Package);if pkg==nil||pkg.Info==nil{return fail()}
			obj:=p.Symbols[slot.symbol].Object
			count:=0;bad:=false
			ast.Inspect(f.Body,func(n ast.Node)bool{
				id,ok:=n.(*ast.Ident)
				if ok&&pkg.Info.Uses[id]==obj{
					count++
					if !expectedSource[slot][id]{bad=true;return false}
				}
				return !bad
			})
			if bad||count!=len(expectedSource[slot])||declared[slot]!=1||stored[slot]==0{return fail()}
		}
	}
	if returns==0||len(methodSites)==0{return fail()}
	for v:=range records{if produced[v]!=1{return fail()}}

	// Every reached reference to the constructor and scalar methods
	// must be the actual direct source site already checked above.
	// No independently retained function value or dynamic method.
	seen:=map[typedIRManualResourceGraphUseKey]bool{}
	for instance,refs:=range b.Graph.refs{
		for expr,ref:=range refs{
			if ref.Origin!=ctor.Origin&&!c.methodOrigins[ref.Origin]{continue}
			key:=typedIRManualResourceGraphUseKey{instance,ast.Unparen(expr)}
			if expected[key]!=ref.Origin||seen[key]{return fail()}
			seen[key]=true
		}
	}
	if len(seen)!=len(expected){return fail()}
	for _,f:=range p.Functions{
		for _,block:=range f.Blocks[1:]{
			for j,i:=range block.Instrs{
				if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
				fn,_:=p.Symbols[i.Symbol].Object.(*types.Func)
				if fn==nil{continue}
				loc:=typedIRManualResourceLocation{f,block.ID,j}
				if fn.Origin()==ctor.Origin{
					if _,ok:=calls[loc];!ok||i.Op!=IRCall{return fail()}
				}else if c.methodOrigins[fn.Origin()]{
					if _,ok:=methodSites[loc];!ok||i.Op!=IRMethodRef{return fail()}
				}
			}
		}
	}
	for j:=range c.receipt.Sites{
		site:=&c.receipt.Sites[j]
		span:=site.GoSpan
		if span.File==0||int(span.File)>=len(p.Files){return fail()}
		file:=p.Files[span.File]
		if file.ID!=span.File||file.Source==nil||span.Start<0||span.End<=span.Start||span.End>len(file.Source){return fail()}
		site.GoFile,site.GoSHA256=file.Path,typedIRManualDigest(file.Source)
	}
	return c,nil
}
