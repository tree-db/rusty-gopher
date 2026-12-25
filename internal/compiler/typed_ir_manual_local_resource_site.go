package compiler

// Checked ordinary caller sites and instruction-position owner lifetime
// for one explicit local opaque nominal resource. A real local selected
// shell retains its canonical original declaration, independently of
// the old external source-owned resource. No fake export or method value.

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

type typedIRManualLocalResourceSite struct {
	source *typedIRManualLocalResourceSource
	member *typedIRManualLocalResourceMember
	program *IRProgram
	bindings *typedIRInstanceBindings
	function,target *IRFunction
	instance *typedIRInstance
	caller *Package
	expression *ast.CallExpr
	selector *ast.SelectorExpr
	block IRBlockID
	index int
	instruction IRInstr
	receiver typedIRManualResourceSlot
	receiverValue IRValueID
	receiverPlace IRPlaceID
	receiverIndex int
	receiverLoad IRInstr
}

func typedIRManualLocalResourceShell(p *IRProgram,b *typedIRInstanceBindings,s *typedIRManualLocalResourceSource,
	m *typedIRManualLocalResourceMember)(*IRFunction,*typedIRInstance,error){
	fail:=func()(*IRFunction,*typedIRInstance,error){return nil,nil,fmt.Errorf("different actual local resource operation shell")}
	if p==nil||b==nil||b.Program!=p||b.Graph==nil||s==nil||!s.matchesProgram(p)||
		m==nil||m.Origin==nil||s.members[m.Origin]!=m||
		m.Package!=s.owner||m.Decl==nil||m.Signature==nil{return fail()}
	if s.ordinaryInput==nil{
		if p.manualLocalResourceSource!=s{return fail()}
	}else{
		input:=s.ordinaryInput
		plan:=input.plans[s]
		if p.manualOrdinaryResources!=input||!input.containsSource(s)||plan==nil||plan.program!=p||
			plan.ordinary!=input||plan.source!=s{return fail()}
	}
	id,ok:=b.Graph.concreteOrigin(m.Origin,nil)
	if !ok||id==0{return fail()}
	x:=b.Graph.Instance(id)
	symbol:=b.functions[id]
	if symbol==0||int(symbol)>=len(p.Symbols){return fail()}
	f:=p.Function(symbol)
	if x==nil||x.ID!=id||x.External||x.InitOwner||x.Origin!=m.Origin||x.Package!=m.Package||x.Decl!=m.Decl||
		x.Manual!=nil||x.LocalResource!=m||len(x.Args)!=0||!typedIRMethodSiteIdentical(x.Signature,m.Signature)||
		symbol==0||int(symbol)>=len(p.Symbols)||p.Symbols[symbol].ID!=symbol||p.Symbols[symbol].Object!=m.Origin||
		p.Symbols[symbol].Kind!=IRSymbolFunc||p.Symbols[symbol].External||f==nil||f.Symbol!=symbol||f.Instance!=id||
		f.localResource!=m||f.ManualAdapter!=0||f.InitOwner||f.Closure!=0||f.Decl!=m.Decl||f.Body!=m.Decl.Body||
		p.SourcePackage(f.Package)!=s.owner||f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].Path!=m.GoFile||
		p.Files[f.File].Source==nil||typedIRManualDigest(p.Files[f.File].Source)!=m.Source.GoSHA256{
		return fail()
	}
	if typedIRManualLocalResourceConstructMode(m.Mode){
		if f.Receiver!=0{return fail()}
	}else{
		if f.Receiver==0||int(f.Receiver)>=len(p.Symbols){return fail()}
		row:=p.Symbols[f.Receiver]
		if row.ID!=f.Receiver||row.Object!=m.Signature.Recv()||row.Kind!=IRSymbolVar||row.Global||row.External||
			!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,row.Type),m.Signature.Recv().Type()){return fail()}
	}
	if len(f.Params)!=m.Signature.Params().Len(){return fail()}
	for j,id:=range f.Params{
		if id==0||int(id)>=len(p.Symbols){return fail()}
		row:=p.Symbols[id]
		if row.ID!=id||row.Object!=m.Signature.Params().At(j)||row.Kind!=IRSymbolVar||row.Global||row.External||
			!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,row.Type),m.Signature.Params().At(j).Type()){return fail()}
	}
	// F separately verifies the actual dedicated local manual invoke
	// inside precisely this shell, including its formal/result binding,
	// return shape, hand asset and callback capabilities.
	return f,x,nil
}

func typedIRManualLocalResourceSiteForCall(p *IRProgram,b *typedIRInstanceBindings,s *typedIRManualLocalResourceSource,
	f *IRFunction,block IRBlockID,index int,m *typedIRManualLocalResourceMember)(*typedIRManualLocalResourceSite,error){
	fail:=func()(*typedIRManualLocalResourceSite,error){return nil,fmt.Errorf("unproved actual direct local opaque resource operation")}
	if p==nil||b==nil||b.Program!=p||b.Graph==nil||s==nil||!s.matchesProgram(p)||m==nil||
		f==nil||p.Function(f.Symbol)!=f||f.Instance==0||f.ManualAdapter!=0||f.localResource!=nil||f.InitOwner||
		block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block||index<0||index>=len(f.Blocks[block].Instrs){return fail()}
	target,x,err:=typedIRManualLocalResourceShell(p,b,s,m)
	if err!=nil{return nil,err}
	i:=f.Blocks[block].Instrs[index]
	mode,receiverArgs:=IRReceiverNone,0
	if !typedIRManualLocalResourceConstructMode(m.Mode){mode,receiverArgs=IRReceiverPointer,1}
	if i.Op!=IRCall||i.Symbol!=target.Symbol||i.Instance!=x.ID||i.Callee!=0||i.Closure!=0||
		i.Receiver!=mode||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.Places)!=0||
		i.Spread||i.Ellipsis||i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=token.ILLEGAL||
		i.Constant!=nil||i.Index!=0||i.Span.File==0||int(i.Span.File)>=len(p.Files){return fail()}
	canonical:=m.Signature
	if receiverArgs!=0{canonical=typedIRSignatureWithoutReceiver(m.Signature)}
	shape,ok:=typedIRExternalFunctionSignature(p,i.Type,canonical)
	shellShape,shellOK:=typedIRExternalFunctionSignature(p,target.Signature,canonical)
	if !ok||!shellOK||!typedIRManualSameTypeIDs(shape.Params,shellShape.Params)||
		!typedIRManualSameTypeIDs(shape.Results,shellShape.Results)||
		len(i.Inputs)!=len(shape.Params)+receiverArgs||len(i.Results)!=len(shape.Results)||
		(s.ordinaryInput==nil&&len(shape.Results)!=1){return fail()}
	file:=p.Files[i.Span.File]
	if file.ID!=i.Span.File||file.Package!=f.Package||file.AST==nil||file.Source==nil||p.fileIDs[file.AST]!=file.ID{return fail()}
	var expression *ast.CallExpr
	var caller *Package
	count:=0
	ast.Inspect(file.AST,func(n ast.Node)bool{
		call,ok:=n.(*ast.CallExpr)
		if !ok||p.SpanNode(call)!=i.Span{return true}
		q,owner:=typedIRMethodSiteSourceOwner(b,f,call)
		other,frame:=typedIRMethodSiteSourceOwner(b,f,call.Fun)
		if q!=nil&&q==other&&owner!=nil&&owner==frame&&owner==b.Graph.Instance(f.Instance){
			expression,caller=call,q;count++
		}
		return true
	})
	if count!=1||expression==nil||expression.Ellipsis.IsValid()||caller==nil||caller.Info==nil||
		p.SourcePackage(f.Package)!=caller||len(expression.Args)!=len(shape.Params)||
		!typedIRMethodSiteIdentical(caller.Info.TypeOf(expression.Fun),canonical){return fail()}
	if len(shape.Results)==1{
		if !typedIRMethodSiteIdentical(caller.Info.TypeOf(expression),m.Signature.Results().At(0).Type()){return fail()}
	}else if s.ordinaryInput==nil||s.readonly==nil{
		return fail()
	}else{
		switch m.Mode{
		case "construct_checked","read_view":
			tuple,_:=caller.Info.TypeOf(expression).(*types.Tuple)
			if tuple==nil||tuple.Len()!=len(shape.Results){return fail()}
			for j:=0;j<tuple.Len();j++{
				if !typedIRMethodSiteIdentical(tuple.At(j).Type(),m.Signature.Results().At(j).Type()){return fail()}
			}
		case "operation_void":
			if len(shape.Results)!=0||caller.Info.Types[expression].IsValue(){return fail()}
			if t:=caller.Info.TypeOf(expression);t!=nil{
				if tuple,ok:=t.(*types.Tuple);!ok||tuple.Len()!=0{return fail()}
			}
			count:=0
			ast.Inspect(f.Body,func(n ast.Node)bool{
				if statement,ok:=n.(*ast.ExprStmt);ok&&ast.Unparen(statement.X)==expression{count++}
				return true
			})
			if count!=1{return fail()}
		default:return fail()
		}
	}
	if caller!=s.owner{
		imports:=0
		for _,dep:=range caller.Type.Imports(){if dep==s.owner.Type{imports++}}
		if imports!=1{return fail()}
	}
	ref,ok:=b.Graph.Resolve(f.Instance,expression.Fun)
	if !ok||ref.Origin!=m.Origin||ref.Instance!=x.ID||ref.Closure!=0||ref.DynamicInterface||
		ref.Signature==nil||!typedIRMethodSiteIdentical(ref.Signature,canonical){return fail()}
	r:=&typedIRManualLocalResourceSite{source:s,member:m,program:p,bindings:b,function:f,target:target,
		instance:x,caller:caller,expression:expression,block:block,index:index,
		instruction:typedIRMethodSiteCloneInstruction(i),receiverIndex:-1}
	before:=-1
	if receiverArgs==0{
		if ref.Kind!=typedIRDirectFunction||ref.Selection!=nil||ref.ReceiverMode!=typedIRNoReceiver||
			ref.ReceiverBase!=nil||ref.ReceiverType!=nil||ref.DeclaredReceiver!=nil||
			len(ref.ReceiverPath)!=0||ref.Indirect{return fail()}
	}else{
		sel,_:=ast.Unparen(expression.Fun).(*ast.SelectorExpr)
		if sel==nil||ref.Selection!=caller.Info.Selections[sel]||ref.ReceiverBase!=sel.X||
			!typedIRMethodSiteIdentical(caller.Info.TypeOf(sel.X),m.Signature.Recv().Type()){return fail()}
		receiver,owned,err:=s.receiver(ref)
		if err!=nil{return nil,err}
		if !owned||!typedIRMethodSiteIdentical(receiver,m.Signature.Recv().Type()){return fail()}
		name,_:=ast.Unparen(sel.X).(*ast.Ident)
		if name==nil{return fail()}
		variable,_:=caller.Info.Uses[name].(*types.Var)
		if variable==nil||variable.Pkg()!=caller.Type||!caller.Info.Types[name].Addressable()||
			!typedIRMethodSiteIdentical(variable.Type(),receiver){return fail()}
		slot,ok:=typedIRManualResourceSlotFor(p,f,variable,append(append([]IRSymbolID(nil),f.Locals...),f.Params...))
		if !ok{return fail()}
		sample:=i.Inputs[0]
		pos,load,place,ok:=typedIRManualResourceLoad(p,f,sample,block,index,slot,name)
		if !ok||!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,sample),receiver){return fail()}
		r.selector,r.receiver,r.receiverValue=sel,slot,sample
		r.receiverPlace,r.receiverIndex,r.receiverLoad=place,pos.index,typedIRMethodSiteCloneInstruction(load)
		before=pos.index
	}
	// The actual sampled receiver precedes every ordinary input
	// producer in this first direct shape. No call/Place may consume
	// the header separately; the full source/SSA census follows.
	for j,v:=range i.Inputs[receiverArgs:]{
		pos,_,ok:=typedIRManualResourceProducer(f,v)
		if !ok||pos.block!=block||pos.index<=before||pos.index>=index||
			f.Values[v].Type!=shape.Params[j]{return fail()}
		before=pos.index
	}
	for j,result:=range i.Results{
		pos,_,ok:=typedIRManualResourceProducer(f,result)
		if !ok||pos.block!=block||pos.index!=index||f.Values[result].Type!=shape.Results[j]||
			f.Values[result].Span!=i.Span{return fail()}
	}
	return r,nil
}

func(a *typedIRManualLocalResourceSite) same(b *typedIRManualLocalResourceSite)bool{
	return a!=nil&&b!=nil&&a.source==b.source&&a.member==b.member&&a.program==b.program&&a.bindings==b.bindings&&
		a.function==b.function&&a.target==b.target&&a.instance==b.instance&&a.caller==b.caller&&
		a.expression==b.expression&&a.selector==b.selector&&a.block==b.block&&a.index==b.index&&
		a.receiver==b.receiver&&a.receiverValue==b.receiverValue&&a.receiverPlace==b.receiverPlace&&
		a.receiverIndex==b.receiverIndex&&reflect.DeepEqual(a.instruction,b.instruction)&&reflect.DeepEqual(a.receiverLoad,b.receiverLoad)
}

type typedIRManualLocalResourceRoot struct {
	construct,retire *typedIRManualLocalResourceSite
	slot,retireErrorSlot typedIRManualResourceSlot
	assignment,retireAssignment *ast.AssignStmt
	declare,store,retireDeclare,retireStore int
	place,retirePlace IRPlaceID
}

func typedIRManualLocalResourceAssignment(p *IRProgram,site *typedIRManualLocalResourceSite,assign *ast.AssignStmt,
	slot typedIRManualResourceSlot,name *ast.Ident,result IRValueID)(int,int,IRPlaceID,bool){
	if site==nil{return -1,-1,0,false}
	return typedIRManualLocalResourceAssignmentAt(p,site.function,site.block,site.index,assign,slot,name,result)
}

// Pure actual ordinary assignment geometry. This is not authority for
// the call producing the result; each selected site proof supplies it.
func typedIRManualLocalResourceAssignmentAt(p *IRProgram,f *IRFunction,block IRBlockID,index int,assign *ast.AssignStmt,
	slot typedIRManualResourceSlot,name *ast.Ident,result IRValueID)(int,int,IRPlaceID,bool){
	if p==nil||f==nil||slot.function!=f||name==nil||slot.symbol==0||int(slot.symbol)>=len(p.Symbols)||
		result==0||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){
		return -1,-1,0,false
	}
	decl,store:=-1,-1
	var placeID IRPlaceID
	for j,i:=range f.Blocks[block].Instrs{
		if i.Op==IRDeclare&&i.Symbol==slot.symbol{
			if decl!=-1||j<=index||i.Span!=p.SpanNode(assign)||i.Type!=p.Symbols[slot.symbol].Type{return -1,-1,0,false}
			decl=j
		}
		if i.Op!=IRStore||len(i.Inputs)!=1||i.Inputs[0]!=result{continue}
		if store!=-1||j<=index||len(i.Places)!=1||i.Span!=p.SpanNode(assign){return -1,-1,0,false}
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

func typedIRManualLocalResourceRootFor(p *IRProgram,construct,retire *typedIRManualLocalResourceSite)(*typedIRManualLocalResourceRoot,error){
	fail:=func()(*typedIRManualLocalResourceRoot,error){return nil,fmt.Errorf("unproved actual local resource owner construction and retirement")}
	if p==nil||construct==nil||retire==nil||construct.function==nil||construct.function!=retire.function||
		construct.source==nil||construct.source!=retire.source||construct.member!=construct.source.construct||retire.member!=retire.source.retire||
		construct.caller==nil||construct.caller!=retire.caller||construct.caller.Info==nil||
		len(construct.instruction.Results)!=1||len(retire.instruction.Results)!=1{return fail()}
	f:=construct.function
	if f.Decl==nil||f.Body==nil||f.Body!=f.Decl.Body||f.Closure!=0||f.InitOwner||f.Receiver!=0{return fail()}
	var start,end *ast.AssignStmt
	startRow,endRow:=-1,-1
	info:=construct.caller.Info
	for j,node:=range f.Body.List{
		a,ok:=node.(*ast.AssignStmt)
		if !ok{
			// A top-level if initializer retires before the conditional
			// branch. Bind the same fresh checked error variable and nil
			// comparison, then require the unchanged actual IR assignment
			// geometry and normal CFG lifetime proof below.
			conditional,ok:=node.(*ast.IfStmt)
			if !ok{continue}
			a,ok=conditional.Init.(*ast.AssignStmt)
			if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1||
				ast.Unparen(a.Rhs[0])!=retire.expression{continue}
			errName,_:=ast.Unparen(a.Lhs[0]).(*ast.Ident)
			test,_:=ast.Unparen(conditional.Cond).(*ast.BinaryExpr)
			if errName==nil||test==nil||test.Op!=token.NEQ{return fail()}
			left,_:=ast.Unparen(test.X).(*ast.Ident)
			right,_:=ast.Unparen(test.Y).(*ast.Ident)
			variable,_:=info.Defs[errName].(*types.Var)
			if left==nil||right==nil||variable==nil||info.Uses[left]!=variable||
				info.Uses[right]!=types.Universe.Lookup("nil")||
				!typedIRMethodSiteIdentical(variable.Type(),types.Universe.Lookup("error").Type()){return fail()}
		}
		if len(a.Rhs)!=1{continue}
		switch ast.Unparen(a.Rhs[0]){
		case construct.expression:
			if start!=nil||a.Tok!=token.DEFINE||len(a.Lhs)!=1{return fail()}
			start,startRow=a,j
		case retire.expression:
			if end!=nil||a.Tok!=token.DEFINE||len(a.Lhs)!=1{return fail()}
			end,endRow=a,j
		}
	}
	if startRow<0||endRow<=startRow{return fail()}
	name,_:=ast.Unparen(start.Lhs[0]).(*ast.Ident)
	errName,_:=ast.Unparen(end.Lhs[0]).(*ast.Ident)
	if name==nil||errName==nil||name.Name=="_"||errName.Name=="_"{return fail()}
	variable,_:=info.Defs[name].(*types.Var)
	errVar,_:=info.Defs[errName].(*types.Var)
	if variable==nil||errVar==nil||variable!=retire.receiver.variable||
		!typedIRMethodSiteIdentical(variable.Type(),types.NewPointer(construct.source.named))||
		!typedIRMethodSiteIdentical(errVar.Type(),types.Universe.Lookup("error").Type()){return fail()}
	slot,ok:=typedIRManualResourceSlotFor(p,f,variable,f.Locals)
	errSlot,errOK:=typedIRManualResourceSlotFor(p,f,errVar,f.Locals)
	if !ok||!errOK||slot!=retire.receiver{return fail()}
	decl,store,place,ok:=typedIRManualLocalResourceAssignment(p,construct,start,slot,name,construct.instruction.Results[0])
	ed,es,ep,errOK:=typedIRManualLocalResourceAssignment(p,retire,end,errSlot,errName,retire.instruction.Results[0])
	if !ok||!errOK{return fail()}
	bad:=false
	ast.Inspect(f.Body,func(n ast.Node)bool{
		switch x:=n.(type){
		case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:bad=true
		case *ast.BranchStmt:if x.Tok==token.GOTO{bad=true}
		}
		return !bad
	})
	if bad{return fail()}
	return &typedIRManualLocalResourceRoot{construct:construct,retire:retire,slot:slot,retireErrorSlot:errSlot,
		assignment:start,retireAssignment:end,declare:decl,store:store,retireDeclare:ed,retireStore:es,place:place,retirePlace:ep},nil
}

// Positions are before instruction[index], or before the actual block
// terminator at index==len(Instrs). This avoids treating two owners in
// the same block as acquisitions/retirements at the same instant.
type typedIRManualLocalResourcePosition struct{ block IRBlockID; index int }
type typedIRManualLocalResourceNormalRegion struct {
	before,during,after map[typedIRManualLocalResourcePosition]bool
}

func typedIRManualLocalResourcePositionValid(f *IRFunction,x typedIRManualLocalResourcePosition)bool{
	return f!=nil&&x.block!=0&&int(x.block)<len(f.Blocks)&&f.Blocks[x.block].ID==x.block&&
		x.index>=0&&x.index<=len(f.Blocks[x.block].Instrs)
}
func typedIRManualLocalResourceWalk(f *IRFunction,start,stop typedIRManualLocalResourcePosition)(map[typedIRManualLocalResourcePosition]bool,bool,error){
	seen:=map[typedIRManualLocalResourcePosition]bool{}
	returns:=false
	queue:=[]typedIRManualLocalResourcePosition{start}
	for len(queue)>0{
		x:=queue[0];queue=queue[1:]
		if seen[x]{continue}
		if !typedIRManualLocalResourcePositionValid(f,x){return nil,false,fmt.Errorf("different actual local resource CFG position")}
		seen[x]=true
		if x==stop{continue}
		block:=f.Blocks[x.block]
		if x.index<len(block.Instrs){
			queue=append(queue,typedIRManualLocalResourcePosition{x.block,x.index+1})
			continue
		}
		term:=block.Term
		switch term.Kind{
		case IRReturn:
			if len(term.Targets)!=0{return nil,false,fmt.Errorf("different actual local resource return")}
			returns=true
		case IRJump:
			if len(term.Targets)!=1{return nil,false,fmt.Errorf("different actual local resource jump")}
		case IRBranch:
			if len(term.Targets)!=2{return nil,false,fmt.Errorf("different actual local resource branch")}
		default:return nil,false,fmt.Errorf("unsupported normal local resource CFG terminal")
		}
		for _,to:=range term.Targets{queue=append(queue,typedIRManualLocalResourcePosition{to,0})}
	}
	return seen,returns,nil
}

// Prove construction/retirement geometry independently of a type or
// provider: normal returns before acquisition are permitted, normal
// returns after acquisition must pass the sole retirement. Cyclic
// ordinary loops within a live region are not a recursive borrow.
func typedIRManualLocalResourceNormalLifetime(f *IRFunction,construct,store,retire typedIRManualLocalResourcePosition)(*typedIRManualLocalResourceNormalRegion,error){
	fail:=func(reason string)(*typedIRManualLocalResourceNormalRegion,error){
		return nil,fmt.Errorf("unproved actual local resource normal lifetime: %s",reason)
	}
	if !typedIRManualLocalResourcePositionValid(f,construct)||!typedIRManualLocalResourcePositionValid(f,store)||
		!typedIRManualLocalResourcePositionValid(f,retire)||construct.block!=store.block||construct.index>=store.index||
		store.index>=len(f.Blocks[store.block].Instrs)||retire.index>=len(f.Blocks[retire.block].Instrs)||
		f.Blocks[construct.block].Instrs[construct.index].Op!=IRCall||f.Blocks[store.block].Instrs[store.index].Op!=IRStore||
		f.Blocks[retire.block].Instrs[retire.index].Op!=IRCall{return fail("construction/store/retirement positions")}
	empty:=typedIRManualLocalResourcePosition{}
	before,_,err:=typedIRManualLocalResourceWalk(f,typedIRManualLocalResourcePosition{f.Entry,0},construct)
	if err!=nil{return nil,err}
	if !before[construct]||before[store]||before[retire]{return fail("constructor entry or unacquired retirement")}
	during,returns,err:=typedIRManualLocalResourceWalk(f,typedIRManualLocalResourcePosition{store.block,store.index+1},retire)
	if err!=nil{return nil,err}
	if returns||!during[retire]||during[construct]||during[store]{return fail("normal return/reacquisition before retirement")}
	after,returns,err:=typedIRManualLocalResourceWalk(f,typedIRManualLocalResourcePosition{retire.block,retire.index+1},empty)
	if err!=nil{return nil,err}
	if !returns||after[construct]||after[store]||after[retire]{return fail("retirement repetition or no normal return")}
	return &typedIRManualLocalResourceNormalRegion{before:before,during:during,after:after},nil
}

func(r *typedIRManualLocalResourceNormalRegion) live(block IRBlockID,index int)bool{
	x:=typedIRManualLocalResourcePosition{block,index}
	return r!=nil&&r.during[x]&&!r.before[x]&&!r.after[x]
}
func(r *typedIRManualLocalResourceRoot) lifetime(sites []*typedIRManualLocalResourceSite,forwards []typedIRManualResourceForward)(*typedIRManualLocalResourceNormalRegion,error){
	f:=r.construct.function
	region,err:=typedIRManualLocalResourceNormalLifetime(f,
		typedIRManualLocalResourcePosition{r.construct.block,r.construct.index},
		typedIRManualLocalResourcePosition{r.construct.block,r.store},
		typedIRManualLocalResourcePosition{r.retire.block,r.retire.index})
	if err!=nil{return nil,err}
	for _,site:=range sites{
		if site==r.construct||site.function!=f{continue}
		if !region.live(site.block,site.receiverIndex)||!region.live(site.block,site.index){
			return nil,fmt.Errorf("local resource method outside actual live owner region")
		}
	}
	for _,edge:=range forwards{
		if edge.location.function==f&&(!region.live(edge.location.block,edge.loadIndex)||
			!region.live(edge.location.block,edge.location.index)){
			return nil,fmt.Errorf("local resource forwarding outside actual live owner region")
		}
	}
	return region,nil
}
