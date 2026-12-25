package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

type typedIRManualResourceLocation struct {
	function *IRFunction
	block IRBlockID
	index int
}
type typedIRManualResourceValue struct{ function *IRFunction; id IRValueID }
type typedIRManualResourcePlace struct{ function *IRFunction; id IRPlaceID }
type typedIRManualResourceSlot struct {
	function *IRFunction
	variable *types.Var
	symbol IRSymbolID
}
type typedIRManualResourceForward struct {
	from,to typedIRManualResourceSlot
	location typedIRManualResourceLocation
	argument int
	expression *ast.CallExpr
	name *ast.Ident
	sample IRValueID
	place IRPlaceID
	loadIndex int
	instruction,load IRInstr
}
type typedIRManualResourceRoot struct {
	open,close *typedIRManualResourceSite
	slot,errSlot typedIRManualResourceSlot
	assign *ast.AssignStmt
	guard *ast.IfStmt
	declare,store int
	place IRPlaceID
	errorBlock,successBlock IRBlockID
}
type typedIRManualResourceUseProof struct {
	program *IRProgram
	bindings *typedIRInstanceBindings
	source *typedIRManualResourceSource
	namedType,pointerType IRTypeID
	sites []*typedIRManualResourceSite
	root *typedIRManualResourceRoot
	forwards []typedIRManualResourceForward
	readonlyBoundary typedIRManualResourceReadonlyBoundary
	views *typedIRManualResourceViews
}

func typedIRManualResourceSlotFor(p *IRProgram,f *IRFunction,variable *types.Var,slots []IRSymbolID)(typedIRManualResourceSlot,bool){
	var out typedIRManualResourceSlot
	if p==nil||f==nil||variable==nil{return out,false}
	for _,id:=range slots{
		if id==0||int(id)>=len(p.Symbols){return out,false}
		row:=p.Symbols[id]
		if row.Object!=variable{continue}
		if out.symbol!=0||row.ID!=id||row.Kind!=IRSymbolVar||row.Global||row.External||
			!types.Identical(typedIRMethodSiteType(p,row.Type),variable.Type()){return out,false}
		out=typedIRManualResourceSlot{f,variable,id}
	}
	return out,out.symbol!=0
}

func typedIRManualResourceProducer(f *IRFunction,id IRValueID)(typedIRManualResourceLocation,IRInstr,bool){
	var at typedIRManualResourceLocation
	var instr IRInstr
	count:=0
	if f==nil||id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id{return at,instr,false}
	for _,b:=range f.Blocks[1:]{
		for j,i:=range b.Instrs{for _,v:=range i.Results{if v==id{at=typedIRManualResourceLocation{f,b.ID,j};instr=i;count++}}}
	}
	return at,instr,count==1
}

// Actual direct header load, not a pointer reconstructed from a type
// spelling, private field, converted value or resource-bearing aggregate.
func typedIRManualResourceLoad(p *IRProgram,f *IRFunction,id IRValueID,block IRBlockID,before int,
	slot typedIRManualResourceSlot,name *ast.Ident)(typedIRManualResourceLocation,IRInstr,IRPlaceID,bool){
	loc,i,ok:=typedIRManualResourceProducer(f,id)
	if !ok||loc.block!=block||loc.index>=before||i.Op!=IRLoad||len(i.Results)!=1||len(i.Places)!=1||
		i.Span!=p.SpanNode(name)||i.Type!=f.Values[id].Type||f.Values[id].Span!=i.Span{return loc,i,0,false}
	placeID:=i.Places[0]
	if placeID==0||int(placeID)>=len(f.Places){return loc,i,0,false}
	place:=f.Places[placeID]
	return loc,i,placeID,place.ID==placeID&&place.Kind==IRPlaceSymbol&&place.Symbol==slot.symbol&&
		place.Type==i.Type&&place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0&&place.Span==p.SpanNode(name)
}

func typedIRManualResourceAssignment(p *IRProgram,site *typedIRManualResourceSite,assign *ast.AssignStmt,
	slot typedIRManualResourceSlot,name *ast.Ident,result IRValueID)(int,int,IRPlaceID,bool){
	f,block:=site.function,site.block
	decl,store:=-1,-1
	var placeID IRPlaceID
	for j,i:=range f.Blocks[block].Instrs{
		if i.Op==IRDeclare&&i.Symbol==slot.symbol{
			if decl!=-1||j<=site.index||i.Span!=p.SpanNode(assign)||i.Type!=p.Symbols[slot.symbol].Type{return -1,-1,0,false}
			decl=j
		}
		if i.Op!=IRStore||len(i.Inputs)!=1||i.Inputs[0]!=result{continue}
		if store!=-1||j<=site.index||len(i.Places)!=1||i.Span!=p.SpanNode(assign){return -1,-1,0,false}
		placeID=i.Places[0]
		if placeID==0||int(placeID)>=len(f.Places){return -1,-1,0,false}
		place:=f.Places[placeID]
		if place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Symbol!=slot.symbol||
			place.Type!=p.Symbols[slot.symbol].Type||place.Parent!=0||place.Base!=0||place.Index!=0||
			len(place.Field)!=0||place.Span!=p.SpanNode(name){return -1,-1,0,false}
		store=j
	}
	uses:=0
	for _,b:=range f.Blocks[1:]{
		for j,i:=range b.Instrs{
			if i.Callee==result{return -1,-1,0,false}
			for k,v:=range i.Inputs{if v==result{if b.ID!=block||j!=store||k!=0{return -1,-1,0,false};uses++}}
		}
		for _,v:=range b.Term.Inputs{if v==result{return -1,-1,0,false}}
	}
	for _,place:=range f.Places[1:]{if place.Base==result||place.Index==result{return -1,-1,0,false}}
	return decl,store,placeID,decl>=0&&store>decl&&uses==1
}

// Source-level single owner: the actual two-result open short declaration,
// its immediate error guard, and later retirement with an ordinary
// materialized Close result assignment. A statement-discarded Close is
// outside the selected call-site proof. No source is rewritten or branch
// pruned. The actual IR guard/CFG are joined below.
func typedIRManualResourceRootFor(p *IRProgram,open,close *typedIRManualResourceSite)(*typedIRManualResourceRoot,error){
	fail:=func()(*typedIRManualResourceRoot,error){return nil,fmt.Errorf("unproved actual opaque resource open/close owner")}
	if p==nil||open==nil||close==nil||open.open==nil||open.function==nil||open.function!=close.function||
		open.caller==nil||open.caller!=close.caller||open.function.Decl==nil||open.function.Body!=open.function.Decl.Body||
		open.function.Closure!=0||open.function.InitOwner||open.function.Receiver!=0{return fail()}
	f:=open.function
	list:=f.Body.List
	openRow,closeRow:=-1,-1
	var assign *ast.AssignStmt
	for j,stmt:=range list{
		a,ok:=stmt.(*ast.AssignStmt)
		if ok&&len(a.Rhs)==1&&ast.Unparen(a.Rhs[0])==open.expression{
			if openRow!=-1||a.Tok!=token.DEFINE||len(a.Lhs)!=2{return fail()}
			openRow,assign=j,a
		}
		if ok&&len(a.Rhs)==1&&ast.Unparen(a.Rhs[0])==close.expression{
			if closeRow!=-1{return fail()};closeRow=j
		}
	}
	if openRow<0||openRow+1>=len(list)||closeRow<=openRow+1{return fail()}
	guard,ok:=list[openRow+1].(*ast.IfStmt)
	if !ok||guard.Init!=nil||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)==0{return fail()}
	if _,ok:=guard.Body.List[len(guard.Body.List)-1].(*ast.ReturnStmt);!ok{return fail()}
	name,_:=ast.Unparen(assign.Lhs[0]).(*ast.Ident)
	errName,_:=ast.Unparen(assign.Lhs[1]).(*ast.Ident)
	if name==nil||errName==nil{return fail()}
	info:=open.caller.Info
	variable,_:=info.Defs[name].(*types.Var)
	errVariable,_:=info.Defs[errName].(*types.Var)
	if variable==nil||errVariable==nil||variable!=close.receiver||
		!types.Identical(errVariable.Type(),types.Universe.Lookup("error").Type()){return fail()}
	root,ok:=typedIRManualResourceSlotFor(p,f,variable,f.Locals)
	errorSlot,errOK:=typedIRManualResourceSlotFor(p,f,errVariable,f.Locals)
	if !ok||!errOK||close.receiverSymbol!=root.symbol{return fail()}
	decl,store,place,ok:=typedIRManualResourceAssignment(p,open,assign,root,name,open.instruction.Results[0])
	_,errStore,_,errOK:=typedIRManualResourceAssignment(p,open,assign,errorSlot,errName,open.instruction.Results[1])
	if !ok||!errOK||errStore<=store{return fail()}
	cond,_:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if cond==nil||cond.Op!=token.NEQ{return fail()}
	var testName *ast.Ident
	if info.Types[ast.Unparen(cond.Y)].IsNil(){testName,_=ast.Unparen(cond.X).(*ast.Ident)}
	if info.Types[ast.Unparen(cond.X)].IsNil(){testName,_=ast.Unparen(cond.Y).(*ast.Ident)}
	if testName==nil||info.Uses[testName]!=errVariable{return fail()}
	term:=f.Blocks[open.block].Term
	if term.Kind!=IRBranch||term.Span!=p.SpanNode(guard)||len(term.Inputs)!=1||len(term.Targets)!=2{return fail()}
	testPos,test,ok:=typedIRManualResourceProducer(f,term.Inputs[0])
	if !ok||testPos.block!=open.block||testPos.index<=errStore||test.Op!=IRIsNil||test.Token!=token.NEQ||
		test.Span!=p.SpanNode(cond)||len(test.Inputs)!=1||len(test.Results)!=1{return fail()}
	errPos,_,_,ok:=typedIRManualResourceLoad(p,f,test.Inputs[0],open.block,testPos.index,errorSlot,testName)
	if !ok||errPos.index<=errStore{return fail()}
	// This scope excludes asynchronous/deferred/nested resource
	// lifetimes and jumps bypassing a source-owned normal region.
	bad:=false
	ast.Inspect(f.Body,func(n ast.Node)bool{
		switch x:=n.(type){
		case *ast.FuncLit,*ast.DeferStmt,*ast.GoStmt:bad=true
		case *ast.BranchStmt:if x.Tok==token.GOTO{bad=true}
		}
		return !bad
	})
	if bad{return fail()}
	return &typedIRManualResourceRoot{open:open,close:close,slot:root,errSlot:errorSlot,
		assign:assign,guard:guard,declare:decl,store:store,place:place,errorBlock:term.Targets[0],successBlock:term.Targets[1]},nil
}

func typedIRManualResourceReach(f *IRFunction,starts []IRBlockID,stop IRBlockID)(map[IRBlockID]bool,bool,error){
	seen:=map[IRBlockID]bool{}
	ret:=false
	queue:=append([]IRBlockID(nil),starts...)
	for len(queue)>0{
		id:=queue[0];queue=queue[1:]
		if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id{return nil,false,fmt.Errorf("different resource owner CFG")}
		if seen[id]{continue};seen[id]=true
		if id==stop{continue}
		term:=f.Blocks[id].Term
		switch term.Kind{
		case IRReturn:ret=true
		case IRJump:if len(term.Targets)!=1{return nil,false,fmt.Errorf("different resource owner jump")};queue=append(queue,term.Targets...)
		case IRBranch:if len(term.Targets)!=2{return nil,false,fmt.Errorf("different resource owner branch")};queue=append(queue,term.Targets...)
		default:return nil,false,fmt.Errorf("unsupported normal resource owner CFG terminal")
		}
	}
	return seen,ret,nil
}

func (r *typedIRManualResourceRoot) lifetime(sites []*typedIRManualResourceSite,forwards []typedIRManualResourceForward)error{
	f:=r.open.function
	beforeOpen,_,err:=typedIRManualResourceReach(f,[]IRBlockID{f.Entry},r.open.block)
	if err!=nil{return err}
	if !beforeOpen[r.open.block]||beforeOpen[r.close.block]{return fmt.Errorf("different actual resource constructor entry path")}
	errorPath,returns,err:=typedIRManualResourceReach(f,[]IRBlockID{r.errorBlock},0)
	if err!=nil{return err}
	if !returns||errorPath[r.close.block]||errorPath[r.open.block]{return fmt.Errorf("different resource open error lifetime")}
	success,earlyReturn,err:=typedIRManualResourceReach(f,[]IRBlockID{r.successBlock},r.close.block)
	if err!=nil{return err}
	if earlyReturn||!success[r.close.block]||success[r.open.block]{return fmt.Errorf("resource path can return or reopen before ordinary retirement")}
	after,returns,err:=typedIRManualResourceReach(f,f.Blocks[r.close.block].Term.Targets,0)
	if err!=nil{return err}
	if f.Blocks[r.close.block].Term.Kind==IRReturn{returns=true}
	if !returns||after[r.close.block]||after[r.open.block]{return fmt.Errorf("resource retirement can repeat or skip normal return")}
	// No pointer or borrowed byte access may cross this lifecycle
	// boundary. The view proof separately includes every derived use.
	beforeClose:=func(block IRBlockID,index int)bool{
		return success[block]&&!beforeOpen[block]&&!errorPath[block]&&!after[block]&&(block!=r.close.block||index<r.close.index)
	}
	for _,s:=range sites{
		if s==r.open||s==r.close||s.function!=f{continue}
		if !beforeClose(s.block,s.index){return fmt.Errorf("resource call outside actual successful owner lifetime")}
	}
	for _,s:=range forwards{
		if s.location.function==f&&!beforeClose(s.location.block,s.location.index){return fmt.Errorf("resource forwarding outside actual successful owner lifetime")}
	}
	return nil
}

// One exact ordinary receiverless local positional forward. Neither
// unknown native code, callable capture nor a new resource-bearing
// aggregate receives the header.
func typedIRManualResourceForwardFor(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
	block IRBlockID,index int,pointer IRTypeID)(typedIRManualResourceForward,error){
	var out typedIRManualResourceForward
	fail:=func()(typedIRManualResourceForward,error){return out,fmt.Errorf("unproved local opaque resource header forwarding")}
	i:=f.Blocks[block].Instrs[index]
	if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Instance==0||i.Callee!=0||i.Closure!=0||
		i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.Places)!=0||i.Spread||i.Ellipsis||
		i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=token.ILLEGAL||i.Constant!=nil||i.Index!=0||
		i.Span.File==0||int(i.Span.File)>=len(p.Files){return fail()}
	target:=p.Function(i.Symbol)
	inst:=b.Graph.Instance(i.Instance)
	if target==nil||target.Instance!=i.Instance||target.ManualAdapter!=0||target.InitOwner||target.Closure!=0||target.Receiver!=0||
		target.Decl==nil||target.Body!=target.Decl.Body||inst==nil||inst.External||inst.InitOwner||inst.Package==nil||
		inst.Decl!=target.Decl||inst.Origin==nil||inst.Signature==nil||inst.Signature.Recv()!=nil||inst.Signature.Variadic()||
		len(inst.Args)!=0||b.functions[inst.ID]!=target.Symbol||p.Symbols[i.Symbol].Object!=inst.Origin||
		len(target.Params)!=len(i.Inputs)||inst.Signature.Params().Len()!=len(i.Inputs){return fail()}
	sig,ok:=typedIRExternalFunctionSignature(p,i.Type,inst.Signature)
	targetSig,targetOK:=typedIRExternalFunctionSignature(p,target.Signature,inst.Signature)
	if !ok||!targetOK||!typedIRManualSameTypeIDs(sig.Params,targetSig.Params)||
		!typedIRManualSameTypeIDs(sig.Results,targetSig.Results)||len(i.Results)!=len(sig.Results){return fail()}
	callPos:=typedIRStaticCallablePosition{block,index}
	for j,v:=range i.Inputs{
		def,_,ok:=typedIRManualResourceProducer(f,v)
		if !ok||f.Values[v].Type!=sig.Params[j]||
			!typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{def.block,def.index},callPos){return fail()}
	}
	for j,v:=range i.Results{
		def,_,ok:=typedIRManualResourceProducer(f,v)
		if !ok||f.Values[v].Type!=sig.Results[j]||def.block!=block||def.index!=index{return fail()}
	}
	argument:=-1
	for j,value:=range i.Inputs{
		if value==0||int(value)>=len(f.Values)||f.Values[value].ID!=value{return fail()}
		if f.Values[value].Type==pointer{if argument!=-1{return fail()};argument=j}
	}
	if argument<0{return fail()}
	formal:=inst.Signature.Params().At(argument)
	to,ok:=typedIRManualResourceSlotFor(p,target,formal,target.Params)
	if !ok||to.symbol!=target.Params[argument]||p.Symbols[to.symbol].Type!=pointer{return fail()}
	file:=p.Files[i.Span.File]
	if file.ID!=i.Span.File||file.AST==nil||file.Source==nil||file.Package!=f.Package||p.fileIDs[file.AST]!=file.ID{return fail()}
	var expression *ast.CallExpr
	var caller *Package
	count:=0
	ast.Inspect(file.AST,func(n ast.Node)bool{
		x,ok:=n.(*ast.CallExpr)
		if ok&&p.SpanNode(x)==i.Span{
			q,owner:=typedIRMethodSiteSourceOwner(b,f,x)
			if q!=nil&&owner==b.Graph.Instance(f.Instance){expression,caller=x,q;count++}
		}
		return true
	})
	if count!=1||caller==nil||caller.Info==nil||caller!=p.SourcePackage(f.Package)||
		expression==nil||expression.Ellipsis.IsValid()||len(expression.Args)!=len(i.Inputs){return fail()}
	ref,ok:=b.Graph.Resolve(f.Instance,expression.Fun)
	if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=inst.Origin||ref.Instance!=inst.ID||
		ref.Closure!=0||ref.Selection!=nil||ref.ReceiverMode!=typedIRNoReceiver||ref.ReceiverBase!=nil||
		ref.ReceiverType!=nil||ref.DeclaredReceiver!=nil||len(ref.ReceiverPath)!=0||ref.Indirect||ref.DynamicInterface||
		ref.Signature==nil||!types.Identical(ref.Signature,inst.Signature){return fail()}
	name,_:=ast.Unparen(expression.Args[argument]).(*ast.Ident)
	if name==nil{return fail()}
	variable,_:=caller.Info.Uses[name].(*types.Var)
	if variable==nil||!types.Identical(variable.Type(),typedIRMethodSiteType(p,pointer)){return fail()}
	from,ok:=typedIRManualResourceSlotFor(p,f,variable,append(append([]IRSymbolID(nil),f.Locals...),f.Params...))
	if !ok{return fail()}
	sample:=i.Inputs[argument]
	pos,load,place,ok:=typedIRManualResourceLoad(p,f,sample,block,index,from,name)
	if !ok{return fail()}
	return typedIRManualResourceForward{from:from,to:to,location:typedIRManualResourceLocation{f,block,index},
		argument:argument,expression:expression,name:name,sample:sample,place:place,loadIndex:pos.index,
		instruction:typedIRMethodSiteCloneInstruction(i),load:typedIRMethodSiteCloneInstruction(load)},nil
}

type typedIRManualResourceGraphUseKey struct{ instance IRInstanceID; expression ast.Expr }

func typedIRManualResourceTypeClosure(p *IRProgram,named IRTypeID)map[IRTypeID]bool{
	contains:=map[IRTypeID]bool{named:true}
	for changed:=true;changed;{
		changed=false
		for j:=1;j<len(p.Types);j++{
			t:=p.Types[j]
			if contains[t.ID]{continue}
			children:=[]IRTypeID{t.Underlying,t.Elem,t.Key,t.Receiver,t.RangeSource,t.RangeKey,t.RangeValue}
			children=append(children,t.Params...)
			children=append(children,t.Results...)
			for _,field:=range t.Fields{children=append(children,field.Type)}
			for _,id:=range children{if contains[id]{contains[t.ID]=true;changed=true;break}}
		}
	}
	return contains
}

type typedIRManualResourceValueUse struct {
	producer,consumer typedIRManualResourceLocation
	operand int
}

func (r *typedIRManualResourceUseProof) checkHeaderUses()error{
	p:=r.program
	contains:=typedIRManualResourceTypeClosure(p,r.namedType)
	allowedSlots:=map[IRSymbolID]typedIRManualResourceSlot{r.root.slot.symbol:r.root.slot}
	forwardTargets:=map[*IRFunction]bool{}
	nested:=p.dependencyCapsuleInput!=nil&&p.dependencyCapsuleInput.plan!=nil&&p.dependencyCapsuleInput.plan.resourceBorrowDAG()
	if nested{
		var err error
		allowedSlots,forwardTargets,err=r.rootedForwardingSlots()
		if err!=nil{return err}
	}
	instructions:=map[typedIRManualResourceLocation]bool{}
	places:=map[typedIRManualResourcePlace]typedIRManualResourceLocation{}
	values:=map[typedIRManualResourceValue]typedIRManualResourceValueUse{}
	uses:=map[*types.Var]map[*ast.Ident]bool{}
	registerUse:=func(slot typedIRManualResourceSlot,id *ast.Ident)bool{
		if id==nil||slot.variable==nil{return false}
		if uses[slot.variable]==nil{uses[slot.variable]=map[*ast.Ident]bool{}}
		if uses[slot.variable][id]{return false}
		uses[slot.variable][id]=true;return true
	}
	// The original v3 source role retains its first direct-only
	// resource bound. The explicit selected v4 role has independently
	// proved every ordinary direct nested edge in the same rooted
	// acyclic borrow graph. Neither role permits a borrower to retire.
	// All source-use and physical sample/Place checks below remain
	// identical, including the sole original owner retirement.
	for _,edge:=range r.forwards{
		if !nested{
			if edge.from!=r.root.slot||edge.to.function==r.root.slot.function{return fmt.Errorf("unsupported nested or recursive resource forwarding")}
			if prior,ok:=allowedSlots[edge.to.symbol];ok&&prior!=edge.to{return fmt.Errorf("different actual resource parameter slot")}
			allowedSlots[edge.to.symbol]=edge.to
			forwardTargets[edge.to.function]=true
		}else if allowedSlots[edge.from.symbol]!=edge.from||allowedSlots[edge.to.symbol]!=edge.to||
			!forwardTargets[edge.to.function]{
			return fmt.Errorf("different actual owner-rooted resource forwarding edge")
		}
		if !registerUse(edge.from,edge.name){return fmt.Errorf("different actual resource forwarding source use")}
		loadAt:=typedIRManualResourceLocation{edge.location.function,edge.location.block,edge.loadIndex}
		instructions[loadAt],instructions[edge.location]=true,true
		placeKey:=typedIRManualResourcePlace{edge.location.function,edge.place}
		valueKey:=typedIRManualResourceValue{edge.location.function,edge.sample}
		if _,ok:=places[placeKey];ok{return fmt.Errorf("duplicate resource forwarding Place")}
		if _,ok:=values[valueKey];ok{return fmt.Errorf("duplicate resource forwarding sample")}
		places[placeKey]=loadAt
		values[valueKey]=typedIRManualResourceValueUse{loadAt,edge.location,edge.argument}
	}
	root:=r.root
	f:=root.open.function
	openAt:=typedIRManualResourceLocation{f,root.open.block,root.open.index}
	declareAt:=typedIRManualResourceLocation{f,root.open.block,root.declare}
	storeAt:=typedIRManualResourceLocation{f,root.open.block,root.store}
	instructions[openAt],instructions[declareAt],instructions[storeAt]=true,true,true
	places[typedIRManualResourcePlace{f,root.place}]=storeAt
	values[typedIRManualResourceValue{f,root.open.instruction.Results[0]}]=typedIRManualResourceValueUse{openAt,storeAt,0}
	for _,site:=range r.sites{
		if site==root.open{continue}
		slot,ok:=allowedSlots[site.receiverSymbol]
		if !ok||slot.function!=site.function||slot.variable!=site.receiver||
			(site.member.Spec.Role=="close"&&slot!=root.slot){return fmt.Errorf("opaque resource receiver is not an actual live owner or borrower")}
		name,_:=ast.Unparen(site.selector.X).(*ast.Ident)
		if !registerUse(slot,name){return fmt.Errorf("different actual resource method source use")}
		loadAt:=typedIRManualResourceLocation{site.function,site.block,site.receiverIndex}
		callAt:=typedIRManualResourceLocation{site.function,site.block,site.index}
		instructions[loadAt],instructions[callAt]=true,true
		placeKey:=typedIRManualResourcePlace{site.function,site.receiverPlace}
		valueKey:=typedIRManualResourceValue{site.function,site.receiverValue}
		if _,ok:=places[placeKey];ok{return fmt.Errorf("duplicate resource method Place")}
		if _,ok:=values[valueKey];ok{return fmt.Errorf("duplicate actual resource method sample")}
		places[placeKey]=loadAt
		values[valueKey]=typedIRManualResourceValueUse{loadAt,callAt,0}
	}
	for _,slot:=range allowedSlots{
		if slot.function==nil||slot.function.Body==nil||slot.variable==nil{return fmt.Errorf("missing actual resource source slot")}
		q:=p.SourcePackage(slot.function.Package)
		if q==nil||q.Info==nil{return fmt.Errorf("missing actual resource source slot checker")}
		expected:=uses[slot.variable]
		n:=0
		bad:=false
		ast.Inspect(slot.function.Body,func(x ast.Node)bool{
			if id,ok:=x.(*ast.Ident);ok&&q.Info.Uses[id]==slot.variable{
				n++
				if !expected[id]{bad=true}
			}
			// Borrows may not acquire hidden asynchronous or deferred
			// execution lifetime even when the pointer is not a capture.
			switch x.(type){case *ast.DeferStmt,*ast.GoStmt:bad=true}
			return !bad
		})
		if bad||n==0||n!=len(expected){return fmt.Errorf("opaque resource source header escapes exact direct use census")}
	}
	for _,sym:=range p.Symbols[1:]{
		if sym.Kind==IRSymbolVar&&sym.Global&&contains[sym.Type]{return fmt.Errorf("opaque resource cannot occupy a global or external value slot")}
	}
	produced,consumed:=map[typedIRManualResourceValue]int{},map[typedIRManualResourceValue]int{}
	usedPlaces:=map[typedIRManualResourcePlace]int{}
	for _,f:=range p.Functions{
		if f==nil||p.Function(f.Symbol)!=f||len(f.Values)==0||len(f.Places)==0||len(f.Blocks)<2{return fmt.Errorf("missing actual resource retained function")}
		if contains[f.Signature]&&!forwardTargets[f]{return fmt.Errorf("opaque resource appears in an unsupported function signature")}
		for group,slots:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells,[]IRSymbolID{f.Receiver}}{
			for _,id:=range slots{
				if id==0{if group==5{continue};return fmt.Errorf("missing actual resource function slot")}
				if int(id)>=len(p.Symbols){return fmt.Errorf("different resource function slot")}
				if !contains[p.Symbols[id].Type]{continue}
				slot,ok:=allowedSlots[id]
				if !ok||slot.function!=f||p.Symbols[id].Type!=r.pointerType||
					(group!=0&&group!=2)||(group==2&&slot!=root.slot)||(group==0&&slot==root.slot){
					return fmt.Errorf("opaque resource in unsupported formal/capture/local storage")
				}
			}
		}
		for j,v:=range f.Values[1:]{
			if v.ID!=IRValueID(j+1){return fmt.Errorf("different actual resource value ID")}
			if !contains[v.Type]{continue}
			if v.Type!=r.pointerType{ return fmt.Errorf("opaque resource whole value, aggregate or callable materialization") }
			if _,ok:=values[typedIRManualResourceValue{f,v.ID}];!ok{return fmt.Errorf("unproved actual opaque resource header value")}
		}
		for j,place:=range f.Places[1:]{
			if place.ID!=IRPlaceID(j+1)||place.Parent>=place.ID{return fmt.Errorf("different actual resource Place ID")}
			if _,ok:=values[typedIRManualResourceValue{f,place.Base}];ok{return fmt.Errorf("opaque resource pointer projected into a Place")}
			if _,ok:=values[typedIRManualResourceValue{f,place.Index}];ok{return fmt.Errorf("opaque resource pointer used as a Place index")}
			if place.Parent!=0&&contains[f.Places[place.Parent].Type]{return fmt.Errorf("opaque resource private Place projection")}
			if !contains[place.Type]{continue}
			if place.Type!=r.pointerType{return fmt.Errorf("opaque resource pointee materialized as a Place")}
			if _,ok:=places[typedIRManualResourcePlace{f,place.ID}];!ok{return fmt.Errorf("unproved actual opaque resource header Place")}
		}
		for _,block:=range f.Blocks[1:]{
			for j,i:=range block.Instrs{
				loc:=typedIRManualResourceLocation{f,block.ID,j}
				if contains[i.Type]&&!instructions[loc]{return fmt.Errorf("unsupported actual opaque resource instruction type")}
				if i.Symbol!=0{
					if int(i.Symbol)>=len(p.Symbols){return fmt.Errorf("different resource instruction symbol")}
					sym:=p.Symbols[i.Symbol]
					if (contains[sym.Type]||sym.Object!=nil&&sym.Object.Pkg()==r.source.owner.Type)&&!instructions[loc]{
						return fmt.Errorf("unsupported actual opaque resource symbolic observer")
					}
				}
				if _,ok:=values[typedIRManualResourceValue{f,i.Callee}];ok{return fmt.Errorf("opaque resource header used as a callable")}
				for a,v:=range i.Inputs{
					key:=typedIRManualResourceValue{f,v}
					if claim,ok:=values[key];ok{
						if claim.consumer!=loc||claim.operand!=a{return fmt.Errorf("opaque resource header escapes actual sampled call/store")}
						consumed[key]++
					}
				}
				for _,v:=range i.Results{
					key:=typedIRManualResourceValue{f,v}
					if claim,ok:=values[key];ok{
						if claim.producer!=loc{return fmt.Errorf("different actual opaque resource header producer")}
						produced[key]++
					}
				}
				for _,id:=range i.Places{
					key:=typedIRManualResourcePlace{f,id}
					if claim,ok:=places[key];ok{
						if claim!=loc{return fmt.Errorf("opaque resource header Place escapes actual load/store")}
						usedPlaces[key]++
					}
				}
			}
			for _,id:=range block.Term.Inputs{if _,ok:=values[typedIRManualResourceValue{f,id}];ok{return fmt.Errorf("opaque resource header escapes ordinary return/control")}}
		}
	}
	for key:=range values{if produced[key]!=1||consumed[key]!=1{return fmt.Errorf("incomplete exact opaque resource sampled value census")}}
	for key:=range places{if usedPlaces[key]!=1{return fmt.Errorf("incomplete exact opaque resource Place census")}}
	return nil
}

func prepareTypedIRManualResourceUseProof(p *IRProgram,b *typedIRInstanceBindings,
	source *typedIRManualResourceSource,readonlyBoundary typedIRManualResourceReadonlyBoundary)(*typedIRManualResourceUseProof,error){
	fail:=func()(*typedIRManualResourceUseProof,error){return nil,fmt.Errorf("unproved actual complete opaque resource retained use")}
	if p==nil||b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
		source==nil||source.compiler!=p.Compiler||p.manualResourcePlan==nil||p.manualResourcePlan.program!=p||
		p.manualResourcePlan.source!=source||p.packageIDs[source.owner.Type]!=0||b.Graph.packages[source.owner.Type]!=nil{return fail()}
	if err:=source.revalidate();err!=nil{return nil,err}
	r:=&typedIRManualResourceUseProof{program:p,bindings:b,source:source,readonlyBoundary:readonlyBoundary}
	for j:=1;j<len(p.Types);j++{
		t:=p.Types[j]
		if t.ID!=IRTypeID(j){return fail()}
		if t.Go==source.named{
			// The actual original Go named type still carries its full
			// checked source layout. Its selected IR carrier is an
			// explicit terminal, not interned private storage metadata.
			if t.Kind!=IRTypeNamed||r.namedType!=0||t.Underlying!=0||t.Elem!=0||t.Key!=0||
				t.Len!=0||t.Basic!=0||len(t.Fields)!=0||len(t.Params)!=0||len(t.Results)!=0||
				t.Receiver!=0||t.RangeSource!=0||t.RangeKey!=0||t.RangeValue!=0||t.Variadic{return fail()}
			r.namedType=t.ID
		}
		if t.Go!=nil&&types.Identical(t.Go,types.NewPointer(source.named)){
			if t.Kind!=IRTypePointer||r.pointerType!=0{return fail()};r.pointerType=t.ID
		}
	}
	if r.namedType==0||r.pointerType==0||p.Types[r.pointerType].Elem!=r.namedType{return fail()}
	byRole:=map[string]int{}
	var open,close *typedIRManualResourceSite
	selectedSites:=map[typedIRManualResourceLocation]bool{}
	expected:=map[typedIRManualResourceGraphUseKey]*types.Func{}
	origins:=map[*types.Func]bool{}
	for origin:=range source.members{origins[origin]=true}
	for _,f:=range p.Functions{
		if f==nil||p.Function(f.Symbol)!=f||len(f.Blocks)<2||len(f.Values)==0||len(f.Places)==0{return fail()}
		for _,block:=range f.Blocks[1:]{
			for j,i:=range block.Instrs{
				if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
				origin,_:=p.Symbols[i.Symbol].Object.(*types.Func)
				member:=source.members[origin]
				if member==nil{continue}
				site,err:=typedIRManualResourceSiteForCall(p,b,source,f,block.ID,j,member)
				if err!=nil{return nil,err}
				key:=typedIRManualResourceGraphUseKey{f.Instance,ast.Unparen(site.expression.Fun)}
				if expected[key]!=nil{return fail()}
				expected[key]=origin
				r.sites=append(r.sites,site)
				selectedSites[typedIRManualResourceLocation{f,block.ID,j}]=true
				byRole[member.Spec.Role]++
				switch member.Spec.Role{case "open":open=site;case "close":close=site}
			}
		}
	}
	if byRole["open"]!=1||byRole["close"]!=1||byRole["get"]==0||byRole["set_verify"]==0||byRole["count"]==0{return fail()}
	root,err:=typedIRManualResourceRootFor(p,open,close)
	if err!=nil{return nil,err};r.root=root
	for _,f:=range p.Functions{
		for _,block:=range f.Blocks[1:]{
			for j,i:=range block.Instrs{
				if i.Op!=IRCall||selectedSites[typedIRManualResourceLocation{f,block.ID,j}]{continue}
				has:=false
				for _,v:=range i.Inputs{if v!=0&&int(v)<len(f.Values)&&f.Values[v].Type==r.pointerType{has=true}}
				if !has{continue}
				edge,err:=typedIRManualResourceForwardFor(p,b,f,block.ID,j,r.pointerType)
				if err!=nil{return nil,err}
				target:=b.Graph.Instance(edge.to.function.Instance)
				if target==nil||target.Origin==nil{return fail()}
				origins[target.Origin]=true
				key:=typedIRManualResourceGraphUseKey{f.Instance,ast.Unparen(edge.expression.Fun)}
				if expected[key]!=nil{return fail()}
				expected[key]=target.Origin
				r.forwards=append(r.forwards,edge)
			}
		}
	}
	seen:=map[typedIRManualResourceGraphUseKey]bool{}
	for instance,refs:=range b.Graph.refs{
		for expression,ref:=range refs{
			if !origins[ref.Origin]{continue}
			key:=typedIRManualResourceGraphUseKey{instance,ast.Unparen(expression)}
			if expected[key]!=ref.Origin||seen[key]{return fail()}
			seen[key]=true
		}
	}
	if len(seen)!=len(expected){return fail()}
	if err:=r.checkHeaderUses();err!=nil{return nil,err}
	if err:=root.lifetime(r.sites,r.forwards);err!=nil{return nil,err}
	r.views,err=r.checkViews(readonlyBoundary)
	if err!=nil{return nil,err}
	return r,nil
}

func (r *typedIRManualResourceUseProof) revalidate()error{
	if r==nil{return fmt.Errorf("missing actual resource retained use proof")}
	now,err:=prepareTypedIRManualResourceUseProof(r.program,r.bindings,r.source,r.readonlyBoundary)
	if err!=nil{return err}
	if now.namedType!=r.namedType||now.pointerType!=r.pointerType||len(now.sites)!=len(r.sites)||len(now.forwards)!=len(r.forwards)||
		!reflect.DeepEqual(now.views,r.views){
		return fmt.Errorf("different actual resource retained use census")
	}
	for j,site:=range now.sites{if !site.same(r.sites[j]){return fmt.Errorf("different actual resource retained call site")}}
	for j,edge:=range now.forwards{if !reflect.DeepEqual(edge,r.forwards[j]){return fmt.Errorf("different actual resource positional borrow")}}
	if now.root.slot!=r.root.slot||now.root.errSlot!=r.root.errSlot||now.root.assign!=r.root.assign||now.root.guard!=r.root.guard||
		now.root.declare!=r.root.declare||now.root.store!=r.root.store||now.root.place!=r.root.place||
		now.root.errorBlock!=r.root.errorBlock||now.root.successBlock!=r.root.successBlock||
		!now.root.open.same(r.root.open)||!now.root.close.same(r.root.close){
		return fmt.Errorf("different actual opaque resource owner lifetime")
	}
	return nil
}

// Independently fence the actual final dynamic/interface inventory.
// Inert original private type metadata is not a runtime layout or
// method grant; only active boxing/dispatch/formatting is relevant.
func (r *typedIRManualResourceUseProof) interfaceScope(q *typedIRInterfacePlanner)error{
	if r==nil||q==nil||r.source==nil||q.program!=r.program||q.familyBindings!=r.bindings||q.inventoryPending{
		return fmt.Errorf("missing actual final opaque resource interface scope")
	}
	contains:=typedIRManualResourceTypeClosure(r.program,r.namedType)
	var carriers *typedIRManualResourceCarriers
	var copyOut *typedIRManualResourceCopyOut
	if r.views!=nil{carriers,copyOut=r.views.carriers,r.views.copyOut}
	switch r.source.spec.ViewCopyOutMode{
	case "":
		if copyOut!=nil{return fmt.Errorf("unexpected actual readonly resource bounded spread append scope")}
	case typedIRManualResourceBoundedSpreadCopyOutMode:
		if err:=copyOut.interfaceScope(r,q);err!=nil{return err}
	default:return fmt.Errorf("unsupported explicit readonly resource view copy-out mode")
	}
	seen:=map[IRTypeID]bool{}
	for _,d:=range q.dynamic{
		if d==nil||d.ID==0||seen[d.ID]||!typedIRMethodSiteIdentical(typedIRMethodSiteType(r.program,d.ID),d.Go){
			return fmt.Errorf("different final resource dynamic type inventory")
		}
		seen[d.ID]=true
		if !q.boxed[d.ID]&&q.fmtNestedMethods[d.ID]==0{continue}
		if contains[d.ID]{return fmt.Errorf("opaque resource cannot be boxed or observed through a formatter")}
		if carriers!=nil&&(typedIRMethodSiteIdentical(d.Go,carriers.fact.named)||
			typedIRMethodSiteIdentical(d.Go,types.NewPointer(carriers.fact.named))){
			return fmt.Errorf("readonly resource record carrier cannot be boxed or observed through a formatter")
		}
		for _,m:=range d.Methods{
			if m.Method==nil||m.Selection==nil{return fmt.Errorf("different actual resource dynamic method inventory")}
			if m.Method.Origin().Pkg()==r.source.owner.Type&&(q.boxed[d.ID]||q.fmtNestedMethods[d.ID]==m.ID){
				return fmt.Errorf("opaque resource source method cannot enter a dynamic receiver")
			}
			if carriers!=nil&&carriers.methodOrigins[m.Method.Origin()]&&
				(q.boxed[d.ID]||q.fmtNestedMethods[d.ID]==m.ID){
				return fmt.Errorf("readonly resource carrier method cannot enter a dynamic receiver")
			}
		}
	}
	for id,boxed:=range q.boxed{if boxed&&!seen[id]{return fmt.Errorf("missing resource boxed type inventory")}}
	for id,method:=range q.fmtNestedMethods{if method!=0&&!seen[id]{return fmt.Errorf("missing resource formatter type inventory")}}
	for selection:=range q.methodSymbols{
		if selection==nil{return fmt.Errorf("missing actual resource interface method selection")}
		if method,ok:=selection.Obj().(*types.Func);ok{
			if method.Origin().Pkg()==r.source.owner.Type{
				return fmt.Errorf("opaque resource source method cannot be dynamically selected")
			}
			if carriers!=nil&&carriers.methodOrigins[method.Origin()]{
				return fmt.Errorf("readonly resource carrier method cannot be dynamically selected")
			}
		}
	}
	return nil
}
