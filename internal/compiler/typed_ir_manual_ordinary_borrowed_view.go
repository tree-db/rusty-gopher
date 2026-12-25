package compiler

// First standalone generated borrowed snapshot view observer. The hand
// profile exposes the actual immutable original byte window, not Go
// allocator capacity. Therefore every successful or nil view result
// must be materialized into one ordinary local header and sampled
// solely by len, nil test or visible byte index read. No cap, reslice,
// address, mutation, alias/return, unknown call or owner-retirement
// escape is granted. A later view-capacity profile is separate.

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type typedIRManualOrdinaryBorrowedUse struct{
	location typedIRManualResourceLocation
	kind string
	load typedIRManualResourceLocation
	value IRValueID
	headerPlace,elementPlace IRPlaceID
	node ast.Node
}
type typedIRManualOrdinaryBorrowedView struct{
	site *typedIRManualLocalResourceSite
	assignment *ast.AssignStmt
	slot,errorSlot typedIRManualResourceSlot
	declare,store,errorDeclare,errorStore int
	place,errorPlace IRPlaceID
	uses []typedIRManualOrdinaryBorrowedUse
}
type typedIRManualOrdinaryBorrowedSourceUse struct{
	name *ast.Ident
	node ast.Node
	kind string
}

func typedIRManualOrdinaryBorrowedViewFor(p *IRProgram,site *typedIRManualLocalResourceSite)(
	*typedIRManualOrdinaryBorrowedView,error){
	fail:=func(reason string)(*typedIRManualOrdinaryBorrowedView,error){
		return nil,fmt.Errorf("unproved actual ordinary borrowed readonly byte window: %s",reason)
	}
	if p==nil||site==nil||site.program!=p||site.source==nil||site.source.ordinaryInput==nil||site.source.readonly==nil||
		site.member!=site.source.readonly.Read||site.member.Mode!="read_view"||site.function==nil||site.caller==nil||
		site.caller.Info==nil||len(site.instruction.Results)!=2||site.expression==nil||site.function.Body==nil{
		return fail("actual checked read-view call receipt")
	}
	view,err:=typedIRManualOrdinaryBorrowedViewAt(p,site.bindings,site.function,site.caller,site.block,site.index,site.expression)
	if err!=nil{return nil,err}
	view.site=site
	return view,nil
}

// Pure actual ordinary checked SSA consumer geometry. The normal
// resource wrapper above additionally binds the actual selected
// resource member. This helper has no resource or hand authority and
// can be structurally tested on ordinary generated Go function calls.
func typedIRManualOrdinaryBorrowedViewAt(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,caller *Package,
	block IRBlockID,index int,expression *ast.CallExpr)(*typedIRManualOrdinaryBorrowedView,error){
	fail:=func(reason string)(*typedIRManualOrdinaryBorrowedView,error){
		return nil,fmt.Errorf("unproved actual ordinary borrowed readonly byte window: %s",reason)
	}
	if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||p.Function(f.Symbol)!=f||f.Body==nil||
		caller==nil||caller.Info==nil||caller!=p.SourcePackage(f.Package)||block==0||int(block)>=len(f.Blocks)||
		f.Blocks[block].ID!=block||index<0||index>=len(f.Blocks[block].Instrs)||expression==nil{
		return fail("actual original checked call context")
	}
	i:=f.Blocks[block].Instrs[index]
	owner,frame:=typedIRMethodSiteSourceOwner(b,f,expression)
	ref,ok:=b.Graph.Resolve(f.Instance,expression.Fun)
	if owner!=caller||frame==nil||frame!=b.Graph.Instance(f.Instance)||!ok||i.Op!=IRCall||i.Symbol==0||
		int(i.Symbol)>=len(p.Symbols)||ref.Origin==nil||ref.Instance!=i.Instance||p.Symbols[i.Symbol].Object!=ref.Origin||
		i.Callee!=0||i.Closure!=0||i.Span!=p.SpanNode(expression)||len(i.Results)!=2||
		!typedIRManualResourceByteSlice(typedIRMethodSiteValueType(p,f,i.Results[0]))||
		!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Results[1]),types.Universe.Lookup("error").Type()){
		return fail("actual direct source and typed byte/error tuple")
	}
	tuple,_:=caller.Info.TypeOf(expression).(*types.Tuple)
	if tuple==nil||tuple.Len()!=2||!typedIRManualResourceByteSlice(tuple.At(0).Type())||
		!typedIRMethodSiteIdentical(tuple.At(1).Type(),types.Universe.Lookup("error").Type()){
		return fail("actual original tuple source result type")
	}
	for _,value:=range i.Results{
		at,_,ok:=typedIRManualResourceProducer(f,value)
		if !ok||at.block!=block||at.index!=index{return fail("actual single direct tuple producer")}
	}
	info:=caller.Info
	parents:=typedIRManualLocalReadonlyParents(f.Body)
	assign,_:=parents[expression].(*ast.AssignStmt)
	if assign==nil||assign.Tok!=token.DEFINE||len(assign.Lhs)!=2||len(assign.Rhs)!=1||
		ast.Unparen(assign.Rhs[0])!=expression{return fail("actual materialized same view/error tuple")}
	name,_:=ast.Unparen(assign.Lhs[0]).(*ast.Ident)
	errorName,_:=ast.Unparen(assign.Lhs[1]).(*ast.Ident)
	if name==nil||errorName==nil||name.Name=="_"||errorName.Name=="_"{return fail("actual materialized view/error locals")}
	variable,_:=info.Defs[name].(*types.Var)
	errorVar,_:=info.Defs[errorName].(*types.Var)
	if variable==nil||errorVar==nil||!typedIRManualResourceByteSlice(variable.Type())||
		!typedIRMethodSiteIdentical(errorVar.Type(),types.Universe.Lookup("error").Type()){return fail("checked actual byte/error type")}
	slot,ok:=typedIRManualResourceSlotFor(p,f,variable,f.Locals)
	errSlot,ok2:=typedIRManualResourceSlotFor(p,f,errorVar,f.Locals)
	if !ok||!ok2{return fail("actual distinct view/error local storage")}
	d,st,pl,ok:=typedIRManualLocalResourceAssignmentAt(p,f,block,index,assign,slot,name,i.Results[0])
	ed,es,ep,ok2:=typedIRManualLocalResourceAssignmentAt(p,f,block,index,assign,errSlot,errorName,i.Results[1])
	if !ok||!ok2||st>=es{return fail("actual sole materialized view result store")}
	// Exactly every original checked use. These source facts do not
	// substitute for the independent physical Place/value census.
	expected:=map[IRSpan]typedIRManualOrdinaryBorrowedSourceUse{}
	var problem bool
	ast.Inspect(f.Body,func(n ast.Node)bool{
		if problem{return false}
		id,ok:=n.(*ast.Ident)
		if !ok||info.Uses[id]!=variable{return true}
		var use typedIRManualOrdinaryBorrowedSourceUse
		switch x:=parents[id].(type){
		case *ast.CallExpr:
			fn,_:=ast.Unparen(x.Fun).(*ast.Ident)
			if fn==nil||info.Uses[fn]!=types.Universe.Lookup("len")||len(x.Args)!=1||x.Args[0]!=id||x.Ellipsis.IsValid(){problem=true;break}
			use=typedIRManualOrdinaryBorrowedSourceUse{id,x,"len"}
		case *ast.BinaryExpr:
			if (x.Op!=token.EQL&&x.Op!=token.NEQ)||
				!(x.X==id&&typedIRManualLocalReadonlyNil(info,x.Y)||x.Y==id&&typedIRManualLocalReadonlyNil(info,x.X)){
				problem=true;break
			}
			use=typedIRManualOrdinaryBorrowedSourceUse{id,x,"nil"}
		case *ast.IndexExpr:
			if x.X!=id||!typedIRManualLocalReadonlyReadUse(parents,x){problem=true;break}
			use=typedIRManualOrdinaryBorrowedSourceUse{id,x,"index"}
		default:problem=true
		}
		span:=p.SpanNode(id)
		if problem||span.File==0||expected[span].name!=nil{problem=true;return false}
		expected[span]=use
		return true
	})
	if problem||len(expected)==0{return fail("unsupported source view observer")}
	for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells,[]IRSymbolID{f.Receiver}}{
		for _,id:=range ids{if id==slot.symbol{return fail("nonlocal captured/result view storage")}}
	}
	out:=&typedIRManualOrdinaryBorrowedView{assignment:assign,slot:slot,errorSlot:errSlot,
		declare:d,store:st,errorDeclare:ed,errorStore:es,place:pl,errorPlace:ep}
	// Remember the original call block; the later iteration variables
	// are different actual physical blocks.
	callBlock:=block
	headerPlaces:=map[IRPlaceID]typedIRManualResourceLocation{pl:{f,callBlock,st}}
	headers:=map[IRValueID]typedIRManualOrdinaryBorrowedUse{}
	seen:=map[IRSpan]bool{}
	for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
		if i.Symbol==slot.symbol&&(i.Op!=IRDeclare||block.ID!=callBlock||j!=d){return fail("other view local declaration/symbol observer")}
		for _,id:=range i.Places{
			if id==0||int(id)>=len(f.Places){return fail("actual view Place table")}
			place:=f.Places[id]
			if place.Symbol!=slot.symbol{continue}
			if block.ID==callBlock&&j==st&&i.Op==IRStore&&id==pl{continue}
			if i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||len(i.Inputs)!=0||
				headerPlaces[id].function!=nil{return fail("view header mutation/address or extra local storage")}
			u,ok:=expected[i.Span]
			if !ok||seen[i.Span]{return fail("different actual original view header load")}
			v:=i.Results[0]
			loc,_,actualPlace,ok:=typedIRManualResourceLoad(p,f,v,block.ID,j+1,slot,u.name)
			if !ok||loc.index!=j||actualPlace!=id||!typedIRManualResourceByteSlice(typedIRMethodSiteValueType(p,f,v))||
				headers[v].load.function!=nil{return fail("actual same local sampled view header")}
			use:=typedIRManualOrdinaryBorrowedUse{kind:u.kind,load:loc,value:v,headerPlace:id,node:u.node}
			headers[v]=use;headerPlaces[id]=loc;seen[i.Span]=true
		}
	}}
	if len(seen)!=len(expected){return fail("incomplete actual original sampled view use roster")}
	elementPlaces:=map[IRPlaceID]IRValueID{}
	counts:=map[IRValueID]int{}
	for _,place:=range f.Places[1:]{
		if place.Symbol==slot.symbol&&headerPlaces[place.ID].function==nil{return fail("unproved actual view local Place")}
		if place.Parent!=0&&headerPlaces[place.Parent].function!=nil{return fail("view header projected/addressed")}
		if u,ok:=headers[place.Base];ok{
			if u.kind!="index"||place.Kind!=IRPlaceIndex||place.Parent!=0||place.Index==0||
				place.Span!=p.SpanNode(u.node)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,place.Type),types.Typ[types.Uint8]){
				return fail("actual visible byte index Place")
			}
			elementPlaces[place.ID]=place.Base;counts[place.Base]++
		}
		if _,ok:=headers[place.Index];ok{return fail("view header as Place index")}
	}
	seenPlaces:=map[IRPlaceID]int{}
	elemReads:=map[IRPlaceID]int{}
	for _,block:=range f.Blocks[1:]{
		for j,i:=range block.Instrs{
			loc:=typedIRManualResourceLocation{f,block.ID,j}
			if _,ok:=headers[i.Callee];ok{return fail("view header used as callable")}
			for _,id:=range i.Places{
				if expected,ok:=headerPlaces[id];ok{
					if expected!=loc||len(i.Places)!=1{return fail("other actual retained view local Place use")}
					seenPlaces[id]++
				}
				if value,ok:=elementPlaces[id];ok{
					u:=headers[value]
					if i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||i.Span!=p.SpanNode(u.node)||
						!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Results[0]),types.Typ[types.Uint8]){
						return fail("view byte mutation/address or wrong read")
					}
					u.location=loc;u.elementPlace=id;headers[value]=u;elemReads[id]++
				}
			}
			for a,v:=range i.Inputs{
				u,ok:=headers[v]
				if !ok{continue}
				if a!=0||len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0||
					i.Span!=p.SpanNode(u.node){return fail("other actual sampled view operand")}
				switch u.kind{
				case "len":
					if i.Op!=IRLen||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=types.Universe.Lookup("len"){
						return fail("actual original len observer")
					}
				case "nil":
					if i.Op!=IRIsNil||(i.Token!=token.EQL&&i.Token!=token.NEQ){return fail("actual original nil observer")}
				default:return fail("view header forwarded or escaped")
				}
				u.location=loc;headers[v]=u;counts[v]++
			}
		}
		for _,v:=range block.Term.Inputs{if _,ok:=headers[v];ok{return fail("actual view header return/control escape")}}
	}
	for _,place:=range f.Places[1:]{if place.Parent!=0&&elementPlaces[place.Parent]!=0{return fail("view byte Place projection")}}
	for id:=range headerPlaces{if seenPlaces[id]!=1{return fail("complete actual view header Place census")}}
	for id:=range elementPlaces{if elemReads[id]!=1{return fail("complete actual byte read Place census")}}
	// Stable actual source/IR order; no map traversal determines the
	// proof receipt, and every sampled header has one permitted use.
	for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{for _,v:=range i.Results{
		u,ok:=headers[v];if !ok{continue}
		if counts[v]!=1||u.location.function!=f{return fail("incomplete actual one-use byte view sample")}
		out.uses=append(out.uses,u)
	}}}
	if len(out.uses)!=len(headers){return fail("complete actual sampled view receipt")}
	return out,nil
}
