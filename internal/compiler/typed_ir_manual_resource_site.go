package compiler

// Actual direct calls of an explicitly selected checked source-only
// resource member. Neither a type spelling nor a matching Rust carrier
// selects a native method. A separate retained-resource lifetime/observer
// proof and selected source/effect/import/provider receipt are mandatory.
import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

type typedIRManualResourcePosition struct { block IRBlockID; index int }

type typedIRManualResourceSite struct {
	source *typedIRManualResourceSource
	member *typedIRManualResourceMember
	program *IRProgram
	bindings *typedIRInstanceBindings
	function *IRFunction
	caller *Package
	target *typedIRInstance
	expression *ast.CallExpr
	selector *ast.SelectorExpr
	block IRBlockID
	index int
	symbol IRSymbolID
	instruction IRInstr
	open *typedIRCheckedExternalFunctionSite
	receiver *types.Var
	receiverSymbol IRSymbolID
	receiverValue IRValueID
	receiverPlace IRPlaceID
	receiverIndex int
	receiverLoad IRInstr
}

func typedIRManualResourceSiteForCall(p *IRProgram,b *typedIRInstanceBindings,s *typedIRManualResourceSource,
	f *IRFunction,block IRBlockID,index int,m *typedIRManualResourceMember)(*typedIRManualResourceSite,error){
	fail:=func()(*typedIRManualResourceSite,error){return nil,fmt.Errorf("unproved actual direct opaque resource operation")}
	if p==nil||b==nil||b.Program!=p||b.Graph==nil||s==nil||s.compiler!=p.Compiler||m==nil||
		m.Origin==nil||s.members[m.Origin]!=m||m.Package!=s.owner||m.Signature==nil||
		f==nil||f.ManualAdapter!=0||f.Instance==0||p.Function(f.Symbol)!=f||
		block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block||index<0||index>=len(f.Blocks[block].Instrs){return fail()}
	if p.packageIDs[s.owner.Type]!=0||b.Graph.packages[s.owner.Type]!=nil{return fail()}
	i:=f.Blocks[block].Instrs[index]
	site:=&typedIRManualResourceSite{source:s,member:m,program:p,bindings:b,function:f,
		block:block,index:index,symbol:i.Symbol,instruction:typedIRMethodSiteCloneInstruction(i)}
	if m.Spec.Role=="open"{
		open,err:=typedIRCheckedDirectDependencyFunctionCall(b,f,block,index,m.Origin)
		if err!=nil{return nil,err}
		if open==nil||len(i.Results)!=2||len(open.results)!=2||
			!types.Identical(typedIRMethodSiteValueType(p,f,i.Results[0]),types.NewPointer(s.named)){return fail()}
		site.open,site.caller,site.target,site.expression=open,open.source,open.instance,open.expression
		return site,nil
	}
	if m.Signature.Recv()==nil||i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Instance==0||
		i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverPointer||i.DeclaringReceiver!=0||
		len(i.FieldPath)!=0||len(i.Places)!=0||i.Spread||i.Ellipsis||i.BoundMask!=0||
		len(i.CompositeKeys)!=0||i.Token!=token.ILLEGAL||i.Constant!=nil||i.Index!=0||
		i.Span.File==0||int(i.Span.File)>=len(p.Files){return fail()}
	pointer:=m.Signature.Recv().Type()
	sym:=p.Symbols[i.Symbol]
	target:=b.Graph.Instance(i.Instance)
	actual,ok:=b.Graph.concreteOrigin(m.Origin,nil)
	if sym.ID!=i.Symbol||sym.Object!=m.Origin||sym.Kind!=IRSymbolFunc||!sym.External||
		sym.Global!=(m.Origin.Parent()==m.Origin.Pkg().Scope())||p.symbolIDs[m.Origin]!=i.Symbol||
		sym.Package!=0||sym.Name!=m.Origin.Name()||p.Function(i.Symbol)!=nil||
		!ok||actual!=i.Instance||target==nil||target.ID!=i.Instance||target.Origin!=m.Origin||
		!target.External||target.InitOwner||target.Package!=nil||target.Decl!=nil||target.Manual!=nil||
		len(target.Args)!=0||target.Signature==nil||target.Signature.Recv()==nil||
		!types.Identical(target.Signature.Recv().Type(),pointer)||!types.Identical(target.Signature,m.Signature)||
		b.functions[i.Instance]!=i.Symbol{return fail()}
	canonical:=typedIRSignatureWithoutReceiver(m.Signature)
	sig,ok:=typedIRExternalFunctionSignature(p,i.Type,canonical)
	symSig,symbolOK:=typedIRExternalFunctionSignature(p,sym.Type,canonical)
	if !ok||!symbolOK||!typedIRManualSameTypeIDs(sig.Params,symSig.Params)||
		!typedIRManualSameTypeIDs(sig.Results,symSig.Results)||
		len(i.Inputs)!=len(sig.Params)+1||len(i.Results)!=len(sig.Results){return fail()}
	file:=p.Files[i.Span.File]
	if file.ID!=i.Span.File||file.Package!=f.Package||file.AST==nil||file.Source==nil||
		p.fileIDs[file.AST]!=i.Span.File{return fail()}
	var expression *ast.CallExpr
	var caller *Package
	count:=0
	ast.Inspect(file.AST,func(n ast.Node)bool{
		x,ok:=n.(*ast.CallExpr)
		if !ok||p.SpanNode(x)!=i.Span{return true}
		q,owner:=typedIRMethodSiteSourceOwner(b,f,x)
		r,other:=typedIRMethodSiteSourceOwner(b,f,x.Fun)
		if q!=nil&&q==r&&owner!=nil&&owner==other&&owner==b.Graph.Instance(f.Instance){
			expression,caller=x,q;count++
		}
		return true
	})
	if count!=1||expression==nil||expression.Ellipsis.IsValid()||caller==nil||caller.Info==nil||
		p.SourcePackage(f.Package)!=caller||len(expression.Args)!=len(sig.Params){return fail()}
	imports:=0
	for _,dep:=range caller.Type.Imports(){if dep==s.owner.Type{imports++}}
	if imports!=1{return fail()}
	selector,_:=ast.Unparen(expression.Fun).(*ast.SelectorExpr)
	if selector==nil{return fail()}
	ref,ok:=b.Graph.Resolve(f.Instance,expression.Fun)
	if !ok||ref.Origin!=m.Origin||ref.Instance!=target.ID||ref.Selection!=caller.Info.Selections[selector]||
		ref.ReceiverBase!=selector.X||!types.Identical(caller.Info.TypeOf(selector.X),pointer){return fail()}
	receiverType,owned,err:=s.receiver(ref)
	if err!=nil{return nil,err}
	if !owned||!types.Identical(receiverType,pointer){return fail()}
	// First profile uses an actual local header slot or an authenticated
	// positional formal. Never reconstruct a private field or borrow a
	// whole original resource value to synthesize the native handle.
	name,_:=ast.Unparen(selector.X).(*ast.Ident)
	if name==nil{return fail()}
	variable,_:=caller.Info.Uses[name].(*types.Var)
	if variable==nil||variable.Pkg()!=caller.Type||!types.Identical(variable.Type(),pointer)||
		!caller.Info.Types[name].Addressable(){return fail()}
	positions:=map[IRValueID]typedIRManualResourcePosition{}
	definitions:=map[IRValueID]int{}
	uses:=0
	sample:=i.Inputs[0]
	callCount:=0
	for j:=1;j<len(f.Blocks);j++{
		body:=f.Blocks[j]
		if body.ID!=IRBlockID(j){return fail()}
		for k,op:=range body.Instrs{
			if reflect.DeepEqual(op,i){callCount++}
			for _,v:=range op.Results{definitions[v]++;positions[v]=typedIRManualResourcePosition{body.ID,k}}
			if op.Callee==sample{return fail()}
			for a,v:=range op.Inputs{
				if v==sample{
					if body.ID!=block||k!=index||a!=0{return fail()}
					uses++
				}
			}
		}
		for _,v:=range body.Term.Inputs{if v==sample{return fail()}}
	}
	for _,place:=range f.Places[1:]{if place.Base==sample||place.Index==sample{return fail()}}
	pos:=positions[sample]
	if callCount!=1||uses!=1||sample==0||int(sample)>=len(f.Values)||f.Values[sample].ID!=sample||
		definitions[sample]!=1||pos.block!=block||pos.index>=index||pos.index<0||
		!types.Identical(typedIRMethodSiteValueType(p,f,sample),pointer){return fail()}
	load:=f.Blocks[block].Instrs[pos.index]
	if load.Op!=IRLoad||len(load.Results)!=1||load.Results[0]!=sample||len(load.Places)!=1||
		load.Type!=f.Values[sample].Type||f.Values[sample].Span!=load.Span||
		load.Span!=p.SpanNode(name){return fail()}
	placeID:=load.Places[0]
	if placeID==0||int(placeID)>=len(f.Places){return fail()}
	place:=f.Places[placeID]
	if place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Type!=load.Type||place.Parent!=0||place.Base!=0||
		place.Index!=0||len(place.Field)!=0||place.Span!=p.SpanNode(name)||place.Symbol==0||
		int(place.Symbol)>=len(p.Symbols){return fail()}
	slot:=p.Symbols[place.Symbol]
	if slot.ID!=place.Symbol||slot.Kind!=IRSymbolVar||slot.Object!=variable||slot.Global||slot.Type!=place.Type{return fail()}
	for j,v:=range i.Inputs[1:]{
		arg:=positions[v]
		if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||definitions[v]!=1||
			f.Values[v].Type!=sig.Params[j]||arg.block!=block||arg.index<=pos.index||arg.index>=index{return fail()}
	}
	for j,v:=range i.Results{
		if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||definitions[v]!=1||
			f.Values[v].Type!=sig.Results[j]||positions[v]!=(typedIRManualResourcePosition{block,index})||
			f.Values[v].Span!=i.Span{return fail()}
	}
	site.caller,site.target,site.expression,site.selector=caller,target,expression,selector
	site.receiver,site.receiverSymbol,site.receiverValue=variable,place.Symbol,sample
	site.receiverPlace,site.receiverIndex=placeID,pos.index
	site.receiverLoad=typedIRMethodSiteCloneInstruction(load)
	return site,nil
}

func (a *typedIRManualResourceSite) same(b *typedIRManualResourceSite)bool{
	if a==nil||b==nil||a.source!=b.source||a.member!=b.member||a.program!=b.program||a.bindings!=b.bindings||
		a.function!=b.function||a.caller!=b.caller||a.target!=b.target||a.expression!=b.expression||
		a.selector!=b.selector||a.block!=b.block||a.index!=b.index||a.symbol!=b.symbol||
		a.receiver!=b.receiver||a.receiverSymbol!=b.receiverSymbol||a.receiverValue!=b.receiverValue||
		a.receiverPlace!=b.receiverPlace||a.receiverIndex!=b.receiverIndex||
		!reflect.DeepEqual(a.instruction,b.instruction)||!reflect.DeepEqual(a.receiverLoad,b.receiverLoad){return false}
	if a.open==nil||b.open==nil{return a.open==nil&&b.open==nil}
	return a.open.same(b.open)
}
