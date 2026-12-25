package compiler

// Ordinary guarded readonly resource owner. The actual local shell
// yields one typed pointer+error tuple; both are materialized before
// the exact original not-nil branch. The resource exists only on the
// separately proved normal successful path. No discarded pointer or
// implicit extra construction, recursion, escaping borrower, failed
// host outcome or fault parity is inferred here.

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

type typedIRManualOrdinaryGuardedRoot struct{
	construct,retire *typedIRManualLocalResourceSite
	slot,errorSlot,retireErrorSlot typedIRManualResourceSlot
	assignment,retireAssignment *ast.AssignStmt
	guard *ast.IfStmt
	guardName *ast.Ident
	declare,store,errorDeclare,errorStore,retireDeclare,retireStore int
	place,errorPlace,retirePlace IRPlaceID
	guardPlace IRPlaceID
	guardLoad,guardTest int
	errorBlock,successBlock IRBlockID
	before,failure,success,after map[IRBlockID]bool
}


// A direct original Go comparison in an if condition has the
// checker's actual boolean type, commonly untyped bool. The lowerer
// deliberately preserves this type in IRIsNil; an if branch does
// not materialize a typed bool assignment or an extra conversion.
// Rejoin the actual checked source and SSA instead of normalizing
// arbitrary booleans or inventing a typed result.
func typedIRManualOrdinaryGuardedErrorTestAt(p *IRProgram,f *IRFunction,block IRBlockID,
	errorStore int,guard *ast.IfStmt,cond *ast.BinaryExpr)(int,IRInstr,bool){
	fail:=func()(int,IRInstr,bool){return -1,IRInstr{},false}
	if p==nil||f==nil||p.Function(f.Symbol)!=f||guard==nil||cond==nil||
		ast.Unparen(guard.Cond)!=cond||cond.Op!=token.NEQ||block==0||int(block)>=len(f.Blocks)||
		f.Blocks[block].ID!=block||errorStore<0||errorStore>=len(f.Blocks[block].Instrs){
		return fail()
	}
	pkg:=p.SourcePackage(f.Package)
	if pkg==nil||pkg.Info==nil{return fail()}
	checked:=pkg.Info.TypeOf(cond)
	basic,ok:=checked.(*types.Basic)
	if !ok||basic==nil||(basic.Kind()!=types.Bool&&basic.Kind()!=types.UntypedBool){return fail()}
	term:=f.Blocks[block].Term
	if term.Kind!=IRBranch||term.Span!=p.SpanNode(guard)||len(term.Inputs)!=1||len(term.Targets)!=2||
		term.Targets[0]==term.Targets[1]{return fail()}
	at,test,ok:=typedIRManualResourceProducer(f,term.Inputs[0])
	if !ok||at.block!=block||at.index<=errorStore||test.Op!=IRIsNil||test.Token!=token.NEQ||
		test.Span!=p.SpanNode(cond)||len(test.Inputs)!=1||len(test.Results)!=1||test.Results[0]!=term.Inputs[0]||
		!typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,test.Results[0]),checked){
		return fail()
	}
	return at.index,test,true
}

func typedIRManualOrdinaryGuardedRootFor(p *IRProgram,construct,retire *typedIRManualLocalResourceSite)(
	*typedIRManualOrdinaryGuardedRoot,error){
	fail:=func(reason string)(*typedIRManualOrdinaryGuardedRoot,error){
		return nil,fmt.Errorf("unproved actual ordinary readonly constructor and retirement: %s",reason)
	}
	if p==nil||construct==nil||retire==nil||construct.function==nil||construct.function!=retire.function||
		construct.source==nil||construct.source!=retire.source||construct.source.readonly==nil||
		construct.source.ordinaryInput==nil||construct.member!=construct.source.construct||retire.member!=construct.source.retire||
		construct.member.Mode!="construct_checked"||construct.caller==nil||construct.caller!=retire.caller||
		construct.caller.Info==nil||len(construct.instruction.Results)!=2||len(retire.instruction.Results)!=1{
		return fail("actual same checked local shell owner")
	}
	f,info:=construct.function,construct.caller.Info
	if f.Decl==nil||f.Body==nil||f.Body!=f.Decl.Body||f.Closure!=0||f.InitOwner||f.Receiver!=0{return fail("original ordinary owner")}
	var start,end *ast.AssignStmt
	startRow,endRow:=-1,-1
	for j,node:=range f.Body.List{
		a,ok:=node.(*ast.AssignStmt)
		if !ok||len(a.Rhs)!=1{continue}
		switch ast.Unparen(a.Rhs[0]){
		case construct.expression:
			if start!=nil||a.Tok!=token.DEFINE||len(a.Lhs)!=2{return fail("materialized constructor tuple")}
			start,startRow=a,j
		case retire.expression:
			if end!=nil||a.Tok!=token.DEFINE||len(a.Lhs)!=1{return fail("materialized retirement result")}
			end,endRow=a,j
		}
	}
	if startRow<0||endRow<=startRow+1||startRow+1>=len(f.Body.List){return fail("actual top-level owner order")}
	guard,_:=f.Body.List[startRow+1].(*ast.IfStmt)
	if guard==nil||guard.Init!=nil||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)==0{
		return fail("actual immediate original constructor nil guard")
	}
	if _,ok:=guard.Body.List[len(guard.Body.List)-1].(*ast.ReturnStmt);!ok{return fail("original guarded failure returns")}
	rootName,_:=ast.Unparen(start.Lhs[0]).(*ast.Ident)
	errorName,_:=ast.Unparen(start.Lhs[1]).(*ast.Ident)
	closeName,_:=ast.Unparen(end.Lhs[0]).(*ast.Ident)
	if rootName==nil||errorName==nil||closeName==nil||rootName.Name=="_"||errorName.Name=="_"||closeName.Name=="_"{return fail("original local result variables")}
	rootVar,_:=info.Defs[rootName].(*types.Var)
	errorVar,_:=info.Defs[errorName].(*types.Var)
	closeVar,_:=info.Defs[closeName].(*types.Var)
	errType:=types.Universe.Lookup("error").Type()
	if rootVar==nil||rootVar!=retire.receiver.variable||errorVar==nil||closeVar==nil||errorVar==closeVar||
		!typedIRMethodSiteIdentical(rootVar.Type(),types.NewPointer(construct.source.named))||
		!typedIRMethodSiteIdentical(errorVar.Type(),errType)||!typedIRMethodSiteIdentical(closeVar.Type(),errType){
		return fail("actual pointer and canonical error locals")
	}
	slot,ok:=typedIRManualResourceSlotFor(p,f,rootVar,f.Locals)
	errSlot,ok2:=typedIRManualResourceSlotFor(p,f,errorVar,f.Locals)
	closeSlot,ok3:=typedIRManualResourceSlotFor(p,f,closeVar,f.Locals)
	if !ok||!ok2||!ok3||slot!=retire.receiver{return fail("actual independent local storage")}
	d,st,pl,ok:=typedIRManualLocalResourceAssignment(p,construct,start,slot,rootName,construct.instruction.Results[0])
	ed,es,ep,ok2:=typedIRManualLocalResourceAssignment(p,construct,start,errSlot,errorName,construct.instruction.Results[1])
	cd,cs,cp,ok3:=typedIRManualLocalResourceAssignment(p,retire,end,closeSlot,closeName,retire.instruction.Results[0])
	if !ok||!ok2||!ok3||st>=es{return fail("actual same tuple store and sole distinct close result")}
	cond,_:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if cond==nil||cond.Op!=token.NEQ{return fail("actual canonical not-nil error guard")}
	var name *ast.Ident
	if typedIRManualLocalReadonlyNil(info,cond.X){name,_=ast.Unparen(cond.Y).(*ast.Ident)}
	if typedIRManualLocalReadonlyNil(info,cond.Y){name,_=ast.Unparen(cond.X).(*ast.Ident)}
	if name==nil||info.Uses[name]!=errorVar{return fail("same original stored error condition")}
	block:=f.Blocks[construct.block]
	term:=block.Term
	if term.Kind!=IRBranch||term.Span!=p.SpanNode(guard)||len(term.Inputs)!=1||len(term.Targets)!=2||term.Targets[0]==term.Targets[1]{
		return fail("actual constructor error CFG branch")
	}
	testIndex,test,ok:=typedIRManualOrdinaryGuardedErrorTestAt(p,f,construct.block,es,guard,cond)
	if !ok{return fail("actual error test result")}
	var termUses int
	for _,row:=range f.Blocks[1:]{
		for _,op:=range row.Instrs{
			if op.Callee==term.Inputs[0]{return fail("guard result as callable")}
			for _,v:=range op.Inputs{if v==term.Inputs[0]{return fail("other guard result use")}}
		}
		for _,v:=range row.Term.Inputs{
			if v==term.Inputs[0]{if row.ID!=construct.block{return fail("other actual guard branch")};termUses++}
		}
	}
	for _,place:=range f.Places[1:]{if place.Base==term.Inputs[0]||place.Index==term.Inputs[0]{return fail("guard result Place use")}}
	if termUses!=1{return fail("sole actual error guard branch")}
	load,_,guardPlace,ok:=typedIRManualResourceLoad(p,f,test.Inputs[0],construct.block,testIndex,errSlot,name)
	if !ok||load.index<=es||!typedIRSelectedStockOnlyValueUse(f,test.Inputs[0],construct.block,testIndex,false){
		return fail("same materialized actual error local tested")
	}
	// Other error observations (e.g. the actual failure printing)
	// remain ordinary checked error operations. They may not reset,
	// address or capture this sole constructor error cell.
	for _,id:=range append(append([]IRSymbolID(nil),f.Captures...),f.CapturedCells...){if id==errSlot.symbol{return fail("captured constructor error cell")}}
	for _,row:=range f.Blocks[1:]{for j,op:=range row.Instrs{
		if op.Symbol==errSlot.symbol&&(op.Op!=IRDeclare||row.ID!=construct.block||j!=ed){return fail("other constructor error cell symbol operation")}
		for _,id:=range op.Places{
			if id==0||int(id)>=len(f.Places){return fail("actual constructor error Place")}
			place:=f.Places[id]
			if place.Symbol!=errSlot.symbol{continue}
			if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
				(op.Op!=IRLoad&&(op.Op!=IRStore||row.ID!=construct.block||j!=es||id!=ep)){
				return fail("constructor error cell reset/address")
			}
		}
	}}
	for _,place:=range f.Places[1:]{
		if place.Parent!=0&&(int(place.Parent)>=len(f.Places)||f.Places[place.Parent].Symbol==errSlot.symbol){
			return fail("constructor error Place projection")
		}
	}
	bad:=false
	ast.Inspect(f.Body,func(n ast.Node)bool{
		switch x:=n.(type){
		case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:bad=true
		case *ast.BranchStmt:if x.Tok==token.GOTO||x.Label!=nil{bad=true}
		}
		return !bad
	})
	if bad{return fail("unknown owner reentry/capture")}
	r:=&typedIRManualOrdinaryGuardedRoot{construct:construct,retire:retire,slot:slot,errorSlot:errSlot,retireErrorSlot:closeSlot,
		assignment:start,retireAssignment:end,guard:guard,guardName:name,declare:d,store:st,errorDeclare:ed,errorStore:es,
		retireDeclare:cd,retireStore:cs,place:pl,errorPlace:ep,retirePlace:cp,guardPlace:guardPlace,
		guardLoad:load.index,guardTest:testIndex,errorBlock:term.Targets[0],successBlock:term.Targets[1]}
	region,err:=typedIRManualOrdinaryGuardedNormalRegion(f,construct.block,retire.block,r.errorBlock,r.successBlock)
	if err!=nil{return nil,err}
	r.before,r.failure,r.success,r.after=region.before,region.failure,region.success,region.after
	return r,nil
}

type typedIRManualOrdinaryGuardedRegion struct{
	before,failure,success,after map[IRBlockID]bool
}

// Pure actual ordinary CFG guarded normal-ownership theorem. The
// enclosing resource proof authenticates original constructor/error
// and retirement instruction positions independently. No resource
// authority follows from this standalone control-flow helper.
func typedIRManualOrdinaryGuardedNormalRegion(f *IRFunction,construct,retire,failure,success IRBlockID)(
	*typedIRManualOrdinaryGuardedRegion,error){
	fail:=func(reason string)(*typedIRManualOrdinaryGuardedRegion,error){
		return nil,fmt.Errorf("unproved actual ordinary guarded normal region: %s",reason)
	}
	if f==nil||construct==0||retire==0||failure==0||success==0||construct==retire||failure==success||
		int(construct)>=len(f.Blocks)||int(retire)>=len(f.Blocks)||int(failure)>=len(f.Blocks)||int(success)>=len(f.Blocks){
		return fail("actual constructor/retirement/branch blocks")
	}
	term:=f.Blocks[construct].Term
	if term.Kind!=IRBranch||len(term.Targets)!=2||term.Targets[0]!=failure||term.Targets[1]!=success{
		return fail("actual error and success branch order")
	}
	r:=&typedIRManualOrdinaryGuardedRegion{}
	var err error
	var returns bool
	r.before,_,err=typedIRManualResourceReach(f,[]IRBlockID{f.Entry},construct)
	if err!=nil{return nil,err}
	if !r.before[construct]||r.before[retire]||r.before[failure]||r.before[success]{
		return fail("actual constructor entry path")
	}
	r.failure,returns,err=typedIRManualResourceReach(f,[]IRBlockID{failure},0)
	if err!=nil{return nil,err}
	if !returns||r.failure[retire]||r.failure[construct]||r.failure[success]{return fail("failure branch enters live owner path")}
	r.success,returns,err=typedIRManualResourceReach(f,[]IRBlockID{success},retire)
	if err!=nil{return nil,err}
	if returns||!r.success[retire]||r.success[construct]||r.success[failure]{return fail("normal successful path can reopen or return before retirement")}
	r.after,returns,err=typedIRManualResourceReach(f,f.Blocks[retire].Term.Targets,0)
	if err!=nil{return nil,err}
	if f.Blocks[retire].Term.Kind==IRReturn{returns=true}
	if !returns||r.after[retire]||r.after[construct]||r.after[success]||r.after[failure]{
		return fail("retirement path can repeat or reenter acquisition")
	}
	return r,nil
}

// Only a real normal success interval before the actual retirement
// receiver sample; the separate sole retire site is allowed exactly
// once. Same-block ordering is intentionally not collapsed.
func(r *typedIRManualOrdinaryGuardedRoot) live(block IRBlockID,index int)bool{
	return r!=nil&&r.retire!=nil&&r.success[block]&&!r.before[block]&&!r.failure[block]&&!r.after[block]&&
		(block!=r.retire.block||index<r.retire.receiverIndex)
}
