package compiler

import (
 "bytes"
 "go/ast"
 "go/types"
 "os"
 "testing"
)

// Distinct neutral: ordinary nonnil callable values passed by checked
// direct calls, with the existing literal defer observing only the
// actual invocation's string panic. The third target returns normally.
func TestTypedIRRecoverFiniteCallableFormalOwnership(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
func observe(task func()){
 spare:=quiet
 if spare!=nil{println("ready")}
 defer func(){
  if recover()==nil{println("normal")}else{println("caught")}
 }()
 task()
}
func alpha(){panic("alpha")}
func beta(){panic("beta")}
func quiet(){println("quiet")}
func main(){observe(alpha);observe(beta);observe(quiet);println("done")}
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/recover-finite-callable-formal",func(*testing.T)string{return source},"","ready\ncaught\nready\ncaught\nready\nquiet\nnormal\ndone\n")

 p:=readableStraightActualSource(t,source)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary callable-formal source preparation",e)}
 formal,ok:=prepareTypedIRRecoverFormal(p,q)
 if !ok||formal==nil||len(formal.owners)!=1||len(formal.calls)!=1||len(formal.incoming)!=3||len(formal.formations)!=3||
    len(formal.loads)!=1||!formal.current(p,q){t.Fatal("different exact live formal transfer roster")}
 recovery:=prepareTypedIRRecover(p,q)
 if recovery==nil||recovery.formals==nil||len(recovery.nilCalls)!=0{t.Fatal("actual formal acquired no checked recovery owner or became nil signal")}
 main:=readableStraightActualFunction(t,p,"main")
 observe:=readableStraightActualFunction(t,p,"observe")
 owner,ok:=formal.owners[observe]
 if !ok||len(formal.targets[observe])!=3{t.Fatal("different actual target edge roster")}
 var first,second typedIRRecoverSite
 for _,block:=range main.Blocks[1:]{for j:=range block.Instrs{
    k:=typedIRRecoverSite{main,block.ID,j};if _,ok:=formal.incoming[k];!ok{continue}
    if first.owner==nil{first=k}else if second.owner==nil{second=k}
 }}
 if first.owner==nil||second.owner==nil||first.block!=second.block||first.index>=second.index{t.Fatal("different actual direct transfer chronology")}
 f1,f2:=main.Blocks[first.block].Instrs[first.index],main.Blocks[second.block].Instrs[second.index]
 d1,k1:=typedIRRecoverFormalUniqueDef(main,f1.Inputs[owner.ordinal])
 d2,k2:=typedIRRecoverFormalUniqueDef(main,f2.Inputs[owner.ordinal])
 if !k1||!k2||d1.block!=d2.block||d1.index>=d2.index{t.Fatal("different actual paired callable formations")}
 check:=func(label string,restore func()){
    t.Helper()
    ordinary:=verifyTypedIR(p)
    copy,admitted:=prepareTypedIRRecoverFormal(p,q)
    stale:=formal.current(p,q)
    restoredRecovery:=prepareTypedIRRecover(p,q)
    restore()
    if ordinary!=nil||admitted||copy!=nil||stale||restoredRecovery!=nil||
       verifyTypedIR(p)!=nil||!formal.current(p,q)||prepareTypedIRRecover(p,q)==nil{
       t.Fatalf("%s: incorrect copied/restored formal custody ordinary=%v copied=%v stale=%v",label,ordinary,admitted,stale)
    }
 }
 firstFormation:=main.Blocks[d1.block].Instrs[d1.index]
 secondFormation:=main.Blocks[d2.block].Instrs[d2.index]
 if firstFormation.Op!=IRFuncRef||secondFormation.Op!=IRFuncRef||firstFormation.Symbol==secondFormation.Symbol{t.Fatal("different actual distinct callable targets")}
 wrong:=typedIRRecoverCopiedInstruction(firstFormation)
 wrong.Symbol,wrong.Instance,wrong.Type=secondFormation.Symbol,secondFormation.Instance,secondFormation.Type
 main.Blocks[d1.block].Instrs[d1.index]=wrong
 check("same-type callable formation target",func(){main.Blocks[d1.block].Instrs[d1.index]=firstFormation})
 wrong=typedIRRecoverCopiedInstruction(f2)
 wrong.Inputs[owner.ordinal]=f1.Inputs[owner.ordinal]
 main.Blocks[second.block].Instrs[second.index]=wrong
 check("same-type earlier direct argument",func(){main.Blocks[second.block].Instrs[second.index]=f2})
 // Move the entire independently sampled direct-call pairs as units.
 // Every target and argument remains exact, but the source statements
 // execute in reversed order. Ordinary SSA permits this copied shape.
 if d1.index+1!=first.index||first.index+1!=d2.index||d2.index+1!=second.index{
    t.Fatal("different actual direct argument sample/call pair chronology")
 }
 rows:=main.Blocks[first.block].Instrs
 rows[d1.index],rows[first.index],rows[d2.index],rows[second.index]=secondFormation,f2,firstFormation,f1
 check("same exact callable transfer pairs reversed",func(){
    rows[d1.index],rows[first.index],rows[d2.index],rows[second.index]=firstFormation,f1,secondFormation,f2
 })
 var spare IRSymbolID
 for _,id:=range observe.Locals{if p.Symbols[id].Name=="spare"{spare=id}}
 if spare==0||p.Symbols[spare].Type!=p.Symbols[owner.slot].Type{t.Fatal("missing actual private same-type adjacent callable slot")}
 var place IRPlaceID
 for site,op:=range formal.loads{if site.owner==observe{place=op.Places[0]}}
 if place==0{t.Fatal("missing actual formal load place")}
 oldPlace:=observe.Places[place];copiedPlace:=oldPlace;copiedPlace.Symbol=spare
 observe.Places[place]=copiedPlace
 check("same-type ordinary local substituted formal load",func(){observe.Places[place]=oldPlace})

 for _,adjacent:=range []string{
 `package main
func run(task func()){defer func(){recover()}();task()}
func main(){run(nil)}`,
 `package main
func run(task func()){defer func(){recover()}();copy:=task;copy()}
func alpha(){panic("alpha")}
func main(){run(alpha)}`,
 `package main
func run(task func()){defer func(){recover()}();defer task()}
func alpha(){panic("alpha")}
func main(){run(alpha)}`,
 `package main
var saved func()
func run(task func()){defer func(){recover()}();saved=task;task()}
func alpha(){panic("alpha")}
func main(){run(alpha)}`,
 }{
    candidate:=readableStraightActualSource(t,adjacent)
    aq,_,err:=typedIRErrorsJoinPrepareOrdinary(candidate)
    if err==nil&&aq!=nil{
       if verifyTypedIR(candidate)!=nil{t.Fatal("adjacent actual ordinary checked fixture invalid")}
       if fp,admitted:=prepareTypedIRRecoverFormal(candidate,aq);admitted||fp!=nil||prepareTypedIRRecover(candidate,aq)!=nil{
          t.Fatal("unproved nil/alias/deferred/escaped formal gained recovery authority",adjacent)
       }
    }
 }
}

// Independent source-only current lexical proof, with a real same-type
// alternate callback rather than changing the cached checker/IR rows.
func TestTypedIRRecoverFormalCurrentIncomingSource(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 const source=`package main
func observe(task func()){
 spare:=quiet
 if spare!=nil{println("ready")}
 defer func(){if recover()==nil{println("normal")}else{println("caught")}}()
 task()
}
func alpha(){panic("alpha")}
func beta(){panic("beta")}
func quiet(){println("quiet")}
func main(){observe(alpha);observe(beta);observe(quiet);println("done")}
`
 p:=readableStraightActualSource(t,source)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual direct callable source",err)}
 receipt,ok:=prepareTypedIRRecoverFormal(p,q)
 if !ok||receipt==nil||len(receipt.incoming)!=3||!receipt.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual direct callable receipt")}
 var callee,arg *ast.Ident
 for at,op:=range receipt.incoming{
  call:=typedIRRecoverSourceCall(p,at.owner,op,false)
  if call==nil||len(call.Args)!=1{t.Fatal("actual direct callable transfer")}
  fn,fo:=ast.Unparen(call.Fun).(*ast.Ident);value,vo:=ast.Unparen(call.Args[0]).(*ast.Ident)
  if !fo||!vo||fn.Name!="observe"{t.Fatal("actual direct callable identity")}
  if value.Name=="alpha"{callee,arg=fn,value}
 }
 if callee==nil||arg==nil{t.Fatal("missing exact direct callable source")}
 for _,row:=range []struct{id *ast.Ident;copy string}{{callee,"ignored"},{arg,"quiet"}}{
  original:=row.id.Name;if len(original)!=len(row.copy){t.Fatal("different copied lexical span")}
  row.id.Name=row.copy
  next,admitted:=prepareTypedIRRecoverFormal(p,q)
  if verifyTypedIR(p)!=nil||admitted||next!=nil||receipt.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("same-span stale direct incoming callable admitted")}
  row.id.Name=original
  if verifyTypedIR(p)!=nil||!receipt.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual direct callable restored")}
 }
 t.Log("EXACT_CURRENT_DIRECT_INCOMING_AND_CALLBACK_RESTORED")
}

// The blank scalar signature ordinal still owns the actual checked tuple
// Var and physical slot, but Go intentionally does not insert "_" in scope.
// Independent whole source, not a special compiler branch or source rewrite.
const typedIRRecoverBlankScalarFormalSource=`package main
func observe(task func(), _ int){
 defer func(){if recover()==nil{println("normal")}else{println("caught")}}()
 task()
}
func alpha(){panic("alpha")}
func quiet(){println("quiet")}
func main(){observe(alpha,7);observe(quiet,11);println("done")}
`
// Both source-only focus and fresh hosted ordinary execution use the
// exact same generated recovery source contract. The parity fixture
// must not omit its mandatory source verifier.
func typedIRRecoverBlankScalarFormalCheckMapped(t *testing.T,body []byte){
 t.Helper()
 for _,want:=range []string{
  "crate::go_recover::RecoveryLiteral::formed()",
  "crate::go_recover::observe_recovery(go_recovery)",
  "crate::go_recover::recover_string_panic(",
 }{if bytes.Count(body,[]byte(want))!=1{t.Fatal("different actual blank formal recovery source",want)}}
 if bytes.Contains(body,[]byte("recover_nil_call")){t.Fatal("unexpected blank formal nil-call recovery")}
}
func TestTypedIRRecoverBlankScalarFormalSource(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
  p:=readableStraightActualSource(t,typedIRRecoverBlankScalarFormalSource)
  p.Compiler.typedIRReadableModules=layout=="readable";p.Compiler.typedIRReadableLocals=layout=="readable"
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary blank scalar formal source",err)}
  receipt,ok:=prepareTypedIRRecoverFormal(p,q)
  if !ok||receipt==nil||len(receipt.incoming)!=2||!receipt.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("ordinary checked blank formal refused")}
  helper:=readableStraightActualFunction(t,p,"observe")
  pkg:=p.SourcePackage(helper.Package)
  origin,ok:=pkg.Type.Scope().Lookup("observe").(*types.Func)
  if !ok||origin==nil||helper.Decl==nil||len(helper.Decl.Type.Params.List)!=2{t.Fatal("actual checked helper signature")}
  sig,ok:=origin.Type().(*types.Signature)
  id:=helper.Decl.Type.Params.List[1].Names[0]
  if !ok||sig==nil||sig.Params().Len()!=2||id.Name!="_"||pkg.Info.Defs[id]!=sig.Params().At(1)||!typedIRRecoverCurrentSignatureSource(p,pkg,helper.Decl,origin,sig){t.Fatal("actual blank tuple Def identity")}
  if layout=="default"{
   variable:=sig.Params().At(1)
   refuse:=func(){t.Helper();if verifyTypedIR(p)!=nil||typedIRRecoverCurrentSignatureSource(p,pkg,helper.Decl,origin,sig)||receipt.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("copied blank scalar declaration admitted")}}
   restore:=func(){t.Helper();if verifyTypedIR(p)!=nil||!typedIRRecoverCurrentSignatureSource(p,pkg,helper.Decl,origin,sig)||!receipt.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual blank scalar declaration inverse failed")}}
   pkg.Info.Defs[id]=types.NewVar(id.Pos(),pkg.Type,"_",variable.Type())
   refuse();pkg.Info.Defs[id]=variable;restore()
   id.Name="x";refuse();id.Name="_";restore()
   t.Log("EXACT_CURRENT_BLANK_SCALAR_FORMAL_DEF_RESTORED")
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal("ordinary blank scalar formal source emit",err)}
  if len(p.Compiler.files["src/main.rs"])==0||len(p.Compiler.files["src/go_recover.rs"])==0{t.Fatal("actual ordinary blank formal source output missing")}
  typedIRRecoverBlankScalarFormalCheckMapped(t,p.Compiler.files["src/go/main.rs"])
  t.Log("EXACT_CURRENT_BLANK_SCALAR_FORMAL_SOURCE",layout)
 })}
}
func TestTypedIRRecoverBlankScalarFormalProductionParity(t *testing.T){
 const module="example.test/blank-scalar-formal"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",canonicalRecover:true,
  source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":typedIRRecoverBlankScalarFormalSource},
  aliases:map[string]string{module:"blank_scalar_formal"},packages:map[string]string{"main.go":module},
  expectedExit:0,expectedStderr:"caught\nquiet\nnormal\ndone\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   for _,dir:=range []string{plain,readable}{typedIRRecoverBlankScalarFormalCheckMapped(t,readFile(dir,"src/go/main.rs"))}
  },
 })
}

func TestTypedIRRecoverFormalCheckedScalarAndConditionalTransfers(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
func observe(task func(), enabled, other bool){
 defer func(){if recover()==nil{println("normal")}else{println("caught")}}()
 if enabled{task()}
 println(other)
}
func alpha(){panic("alpha")}
func forward(flag bool){
 if flag{observe(alpha,true,false)}else{observe(alpha,false,true)}
}
func main(){forward(true);forward(false);println("done")}
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/recover-formal-checked-conditional",func(*testing.T)string{return source},"","caught\ntrue\nnormal\ndone\n")
 p:=readableStraightActualSource(t,source)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual conditional formal source",e)}
 receipt,ok:=prepareTypedIRRecoverFormal(p,q)
 if !ok||receipt==nil||!receipt.current(p,q)||prepareTypedIRRecover(p,q)==nil||
    len(receipt.incoming)!=2||len(receipt.calls)!=1||len(receipt.cfg)!=2{t.Fatal("different actual conditional/scalar transfer roster")}
 f:=readableStraightActualFunction(t,p,"forward")
 owner:=readableStraightActualFunction(t,p,"observe")
 check:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  copied,admitted:=prepareTypedIRRecoverFormal(p,q)
  current:=receipt.current(p,q)
  recovered:=prepareTypedIRRecover(p,q)
  restore()
  if ordinary!=nil||admitted||copied!=nil||current||recovered!=nil||
     verifyTypedIR(p)!=nil||!receipt.current(p,q)||prepareTypedIRRecover(p,q)==nil{
   t.Fatal(label,ordinary,admitted,current)
  }
 }
 for _,row:=range []*IRFunction{f,owner}{
  var branch *IRBlock
  for j:=range row.Blocks[1:]{b:=&row.Blocks[j+1];if b.Term.Kind==IRBranch{
   if branch!=nil{t.Fatal("different actual single conditional branch",row.Symbol)}
   branch=b
  }}
  if branch==nil||len(branch.Term.Targets)!=2||branch.Term.Targets[0]==branch.Term.Targets[1]{t.Fatal("missing actual conditional transfer branch")}
  previous:=append([]IRBlockID(nil),branch.Term.Targets...)
  branch.Term.Targets=[]IRBlockID{previous[1],previous[0]}
  check("ordinary-valid copied true/false successor swap changes exact conditional transfer",func(){branch.Term.Targets=previous})
 }
 var call typedIRRecoverSite
 for site:=range receipt.incoming{if site.owner==f&&(call.owner==nil||site.block<call.block){call=site}}
 if call.owner==nil{t.Fatal("missing actual conditional incoming call")}
 actual:=f.Blocks[call.block].Instrs[call.index]
 formal:=receipt.owners[owner]
 if formal.ordinal!=0||len(actual.Inputs)!=3||actual.Inputs[1]==actual.Inputs[2]||
    !typedIRRecoverSame(p,f.Values[actual.Inputs[1]].Type,f.Values[actual.Inputs[2]].Type){t.Fatal("different actual distinct same-type scalar input roster")}
 copied:=typedIRRecoverCopiedInstruction(actual)
 copied.Inputs[1],copied.Inputs[2]=copied.Inputs[2],copied.Inputs[1]
 f.Blocks[call.block].Instrs[call.index]=copied
 check("ordinary-valid copied same-type scalar source operand swap",func(){f.Blocks[call.block].Instrs[call.index]=actual})
}

func TestTypedIRRecoverFormalParticipatingStorageAndDeferOrder(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
func observe(task func(), enabled, other bool){
 defer func(){if recover()==nil{println("normal")}else{println("caught")}}()
 if enabled{task()}
 println(other)
}
func alpha(){panic("alpha")}
func send(){
 enabled:=false
 enabled=true
 observe(alpha,enabled,false)
}
func main(){send();println("done")}
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/recover-formal-storage-and-defer",func(*testing.T)string{return source},"","caught\ndone\n")
 p:=readableStraightActualSource(t,source)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual storage/defer formal source",e)}
 receipt,ok:=prepareTypedIRRecoverFormal(p,q)
 if !ok||receipt==nil||!receipt.current(p,q)||prepareTypedIRRecover(p,q)==nil||len(receipt.incoming)!=1||len(receipt.calls)!=1{
  t.Fatal("different actual storage/defer receipt")
 }
 f:=readableStraightActualFunction(t,p,"send")
 owner:=readableStraightActualFunction(t,p,"observe")
 check:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  copied,admitted:=prepareTypedIRRecoverFormal(p,q)
  current:=receipt.current(p,q)
  recovered:=prepareTypedIRRecover(p,q)
  restore()
  if ordinary!=nil||admitted||copied!=nil||current||recovered!=nil||
     verifyTypedIR(p)!=nil||!receipt.current(p,q)||prepareTypedIRRecover(p,q)==nil{
   t.Fatal(label,ordinary,admitted,current)
  }
 }
 // Signature types stay identical and the checked guard load still
 // refers to its original slot; only the ordinal assignment changes.
 oldParams:=append([]IRSymbolID(nil),owner.Params...)
 if len(oldParams)!=3||oldParams[1]==oldParams[2]||p.Symbols[oldParams[1]].Type!=p.Symbols[oldParams[2]].Type{t.Fatal("different actual same-type parameter slots")}
 owner.Params[1],owner.Params[2]=owner.Params[2],owner.Params[1]
 check("ordinary-valid copied same-type parameter ordinal swap",func(){owner.Params=oldParams})

 // Move the actual closure formation and deferred registration together
 // to the conditional's join. Source and local def/use identity remain.
 var reg,form,invocation typedIRRecoverSite
 for site:=range receipt.calls{if site.owner==owner{invocation=site}}
 for _,b:=range owner.Blocks[1:]{for j,i:=range b.Instrs{
  if i.Op==IRDefer{if reg.owner!=nil{t.Fatal("different actual defer count")};reg=typedIRRecoverSite{owner,b.ID,j}}
 }}
 if reg.owner==nil||invocation.owner==nil{t.Fatal("missing actual defer/invocation")}
 deferOp:=owner.Blocks[reg.block].Instrs[reg.index]
 form,ok=typedIRRecoverFormalUniqueDef(owner,deferOp.Callee)
 if !ok||form.block!=reg.block||form.index+1!=reg.index||invocation.block==reg.block{t.Fatal("different actual defer/conditional geometry")}
 // The invocation arm exits directly to the shared join where
 // println(other) occurs; no copied or invented branch is introduced.
 arm:=owner.Blocks[invocation.block]
 if arm.Term.Kind!=IRJump||len(arm.Term.Targets)!=1{t.Fatal("different actual conditional join")}
 joinID:=arm.Term.Targets[0]
 if joinID==reg.block||joinID==invocation.block||joinID==0||int(joinID)>=len(owner.Blocks){t.Fatal("missing distinct actual join")}
 priorReg:=owner.Blocks[reg.block].Instrs
 priorJoin:=owner.Blocks[joinID].Instrs
 moved:=append([]IRInstr(nil),priorReg[:form.index]...)
 moved=append(moved,priorReg[reg.index+1:]...)
 owner.Blocks[reg.block].Instrs=moved
 owner.Blocks[joinID].Instrs=append(append([]IRInstr(nil),priorReg[form.index:reg.index+1]...),priorJoin...)
 check("ordinary-valid actual defer pair displaced after guarded invocation",func(){owner.Blocks[reg.block].Instrs=priorReg;owner.Blocks[joinID].Instrs=priorJoin})

 var call typedIRRecoverSite
 for site:=range receipt.incoming{if site.owner==f{call=site}}
 if call.owner==nil{t.Fatal("missing actual transfer")}
 rows:=f.Blocks[call.block].Instrs
 actual:=rows[call.index]
 if len(actual.Inputs)!=3||call.index<3{t.Fatal("different actual sampled call group")}
 sample,ok:=typedIRRecoverFormalUniqueDef(f,actual.Inputs[1])
 if !ok||sample.block!=call.block||sample.index!=call.index-2||rows[sample.index].Op!=IRLoad{t.Fatal("missing actual private scalar sample")}
 local:=f.Places[rows[sample.index].Places[0]].Symbol
 lastStore:=-1;stores:=0
 for j,i:=range rows[:call.index-3]{if i.Op==IRStore&&len(i.Places)==1&&f.Places[i.Places[0]].Symbol==local{lastStore=j;stores++}}
 if stores!=2||lastStore<0{t.Fatal("different actual mutable scalar write roster")}
 movedRows:=append([]IRInstr(nil),rows[:lastStore]...)
 movedRows=append(movedRows,rows[call.index-3:call.index+1]...)
 movedRows=append(movedRows,rows[lastStore:call.index-3]...)
 movedRows=append(movedRows,rows[call.index+1:]...)
 f.Blocks[call.block].Instrs=movedRows
 check("ordinary-valid intact argument/call group moved before latest scalar write",func(){f.Blocks[call.block].Instrs=rows})
}

func TestTypedIRRecoverFormalPrecedingBranchAndDeferredOrder(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
func log(a,b int){println(a,b)}
func observe(task func()){
 defer log(1,2)
 defer func(){if recover()==nil{println("normal")}else{println("caught")}}()
 task()
}
func alpha(){panic("alpha")}
func forward(flag bool){
 if flag{println("before")}
 observe(alpha)
}
func main(){forward(true);println("done")}
`
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/recover-formal-preceding-branch-defer-order",func(*testing.T)string{return source},"","before\ncaught\n1 2\ndone\n")
 p:=readableStraightActualSource(t,source)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual preceding-branch/defer source",e)}
 receipt,ok:=prepareTypedIRRecoverFormal(p,q)
 if !ok||receipt==nil||!receipt.current(p,q)||prepareTypedIRRecover(p,q)==nil||len(receipt.calls)!=1||len(receipt.incoming)!=1{
  t.Fatal("different actual preceding-branch/defer receipt")
 }
 forward:=readableStraightActualFunction(t,p,"forward")
 owner:=readableStraightActualFunction(t,p,"observe")
 check:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  copied,admitted:=prepareTypedIRRecoverFormal(p,q)
  current:=receipt.current(p,q)
  recovered:=prepareTypedIRRecover(p,q)
  restore()
  if ordinary!=nil||admitted||copied!=nil||current||recovered!=nil||
     verifyTypedIR(p)!=nil||!receipt.current(p,q)||prepareTypedIRRecover(p,q)==nil{
   t.Fatal(label,ordinary,admitted,current)
  }
 }
 var incoming typedIRRecoverSite
 for site:=range receipt.incoming{if site.owner==forward{incoming=site}}
 var branch *IRBlock
 for j:=range forward.Blocks[1:]{b:=&forward.Blocks[j+1];if b.Term.Kind==IRBranch{
  if branch!=nil{t.Fatal("different actual preceding branch")};branch=b
 }}
 if incoming.owner==nil||branch==nil||branch.ID==incoming.block||incoming.index<1{t.Fatal("missing actual branch/join transfer")}
 join:=&forward.Blocks[incoming.block]
 originalJoin:=join.Instrs
 originalBranch:=branch.Instrs
 if originalJoin[incoming.index-1].Op!=IRFuncRef||originalJoin[incoming.index].Op!=IRCall{t.Fatal("different actual intact transfer group")}
 branch.Instrs=append(append([]IRInstr(nil),originalBranch...),originalJoin[incoming.index-1:incoming.index+1]...)
 join.Instrs=append(append([]IRInstr(nil),originalJoin[:incoming.index-1]...),originalJoin[incoming.index+1:]...)
 check("ordinary-valid transfer moved ahead of preceding source branch",func(){branch.Instrs=originalBranch;join.Instrs=originalJoin})
 var direct,literal typedIRRecoverSite
 for _,b:=range owner.Blocks[1:]{for j,op:=range b.Instrs{
  if op.Op!=IRDefer{continue}
  site:=typedIRRecoverSite{owner,b.ID,j}
  if op.Callee==0{if direct.owner!=nil{t.Fatal("duplicate direct defer")};direct=site}else{if literal.owner!=nil{t.Fatal("duplicate literal defer")};literal=site}
 }}
 if direct.owner==nil||literal.owner==nil||direct.block!=literal.block||direct.index<2||literal.index!=direct.index+2{t.Fatal("different actual defer group geometry")}
 b:=&owner.Blocks[direct.block]
 original:=b.Instrs
 first,last:=direct.index-2,literal.index
 if original[first].Op!=IRConst||original[first+1].Op!=IRConst||original[literal.index-1].Op!=IRMakeClosure{t.Fatal("different actual intact deferred sample/registration groups")}
 swapped:=append([]IRInstr(nil),original[:first]...)
 swapped=append(swapped,original[literal.index-1:last+1]...)
 swapped=append(swapped,original[first:direct.index+1]...)
 swapped=append(swapped,original[last+1:]...)
 b.Instrs=swapped
 check("ordinary-valid intact defer groups reversed",func(){b.Instrs=original})
 old:=original[direct.index]
 if len(old.Inputs)!=2||old.Inputs[0]==old.Inputs[1]||
    !typedIRRecoverSame(p,owner.Values[old.Inputs[0]].Type,owner.Values[old.Inputs[1]].Type){t.Fatal("different actual named defer scalar samples")}
 copy:=typedIRRecoverCopiedInstruction(old)
 copy.Inputs[0],copy.Inputs[1]=copy.Inputs[1],copy.Inputs[0]
 b.Instrs[direct.index]=copy
 check("ordinary-valid same-type direct defer argument swap",func(){b.Instrs[direct.index]=old})
}
