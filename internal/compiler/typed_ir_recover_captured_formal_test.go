package compiler

import(
 "bytes"
 "go/constant"
 "go/token"
 "strings"
 "testing"
)

// These are the exact two measured native source controls for a
// successful shared-cell mutation and a genuine caught string panic.
// The original independent formal receipt and actual recovery owner
// are exercised separately, with fresh Go/Rust parity below.
const typedIRCapturedFormalGoodSource=`package main
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func main() {
    n:=1
    invoke(func(){ n+=3; println(n) })
    println("after",n)
}
`
const typedIRCapturedFormalPanicSource=`package main
func apply(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func main() {
    value:=5
    apply(func(){ value=8; println(value); panic("actual failure") })
    println("after",value)
}
`
func TestTypedIRPrivateCapturedFormalSourceProof(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
   {"success-mutation",typedIRCapturedFormalGoodSource},
   {"reachable-panic-mutation",typedIRCapturedFormalPanicSource},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=readableStraightActualSource(t,row.source)
   q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual private ordinary source",err)}
   old,ok:=prepareTypedIRRecoverFormal(p,q)
   if ok||old!=nil{t.Fatal("old exact named callable proof acquired captured literal")}
   r,ok:=prepareTypedIRRecoverFormalWithCaptured(p,q,true)
   if !ok||r==nil||len(r.captured)!=1||len(r.capturedOwners)!=1||len(r.calls)!=1||
      len(r.incoming)!=1||len(r.formations)!=1||!r.current(p,q){t.Fatal("actual finite captured formal receipt refused")}
   for _,proof:=range r.captured{
    if proof==nil||proof.owner.Symbol!=p.Entry||len(proof.target.Captures)!=1||proof.slot!=proof.target.Captures[0]||
       proof.slot!=proof.owner.CapturedCells[0]||len(proof.effects)<6{t.Fatal("different actual shared-cell receipt")}
   }
   // The old named-formal wrapper remains exact; distinct recovery
   // activation must independently rejoin this same receipt.
   plan:=prepareTypedIRRecover(p,q)
   if plan==nil||plan.formals==nil||len(plan.formals.captured)!=1||!plan.formals.current(p,q){
    t.Fatal("actual recovery owner refused complete private ordinary transfer")
   }
  })
 }
}
func TestTypedIRPrivateCapturedFormalCopiedProof(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRCapturedFormalGoodSource)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary copy source",err)}
 r,ok:=prepareTypedIRRecoverFormalWithCaptured(p,q,true)
 if !ok||r==nil||len(r.captured)!=1{t.Fatal("missing original exact receipt")}
 var proof *typedIRRecoverCapturedFormalReceipt
 for _,v:=range r.captured{proof=v}
 var sample *IRInstr
 for at,i:=range proof.effects{
  if at.owner==proof.owner&&i.Op==IRConst&&i.Constant!=nil&&i.Constant.Kind()==constant.Int&&i.Constant.ExactString()=="1"{
   if sample!=nil{t.Fatal("multiple original scalar initializer")}
   sample=&at.owner.Blocks[at.block].Instrs[at.index]
  }
 }
 if sample==nil{t.Fatal("actual scalar cell initializer absent")}
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil||plan.formals==nil{t.Fatal("missing actual complete captured recovery plan")}
 e:=irRustEmitter{p:p,fn:proof.owner,interfaces:q,recoverPlan:plan,block:proof.formation.block,instructionIndex:proof.formation.index}
 check:=func(){
   t.Helper()
   if err:=verifyTypedIR(p);err!=nil{t.Fatal("copied ordinary source mutation not verifier-valid",err)}
   if fresh,yes:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);yes||fresh!=nil||r.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("different actual shared-cell source retained stale custody")}
   if _,handled,err:=e.recoverInstruction(typedIRRecoverFormalAt(proof.owner,proof.formation));!handled||err==nil{
    t.Fatal("stale recovered ordinary Func formation borrowed old capture proof")
   }
 }
 original:=sample.Constant;sample.Constant=constant.MakeInt64(2);check();sample.Constant=original
 ctor:=typedIRRecoverFormalAt(proof.owner,proof.formation)
 place:=&proof.owner.Places[ctor.Places[0]]
 span:=place.Span;place.Span=p.SpanNode(proof.owner.Body.List[0]);check();place.Span=span
 if verifyTypedIR(p)!=nil||!r.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("original exact captured source not restored")}
}
func TestTypedIRPrivateCapturedFormalCopiedPanic(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRCapturedFormalPanicSource)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary copied panic source",err)}
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil||plan.formals==nil||len(plan.formals.captured)!=1||len(plan.panicCalls)!=1{t.Fatal("missing actual captured panic plan")}
 var proof *typedIRRecoverCapturedFormalReceipt
 for _,v:=range plan.formals.captured{proof=v}
 var site typedIRRecoverSite
 for at:=range plan.panicCalls{site=at}
 if proof==nil||site.owner!=proof.target||site.index<0{t.Fatal("missing actual captured target panic")}
 original:=site.owner.Blocks[site.block].Instrs
 if site.index>=len(original)||original[site.index].Op!=IRCall||len(original[site.index].Results)!=0{t.Fatal("different actual resultless panic call")}
 e:=irRustEmitter{p:p,fn:proof.owner,interfaces:q,recoverPlan:plan,block:proof.formation.block,instructionIndex:proof.formation.index}
 check:=func(){
    t.Helper()
    if err:=verifyTypedIR(p);err!=nil{t.Fatal("copied ordinary effect change not verifier-valid",err)}
    if fresh,yes:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);yes||fresh!=nil||plan.formals.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("different source effect retained recovery custody")}
    if _,handled,err:=e.recoverInstruction(typedIRRecoverFormalAt(proof.owner,proof.formation));!handled||err==nil{t.Fatal("stale emitter accepted different source effect")}
 }
 restore:=func(){
    t.Helper()
    if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual original effect not restored")}
 }
 if len(original[site.index].Inputs)!=1{t.Fatal("different actual panic payload")}
 payload,ok:=typedIRRecoverFormalUniqueDef(site.owner,original[site.index].Inputs[0])
 if !ok||payload.block!=site.block||payload.index!=site.index-1{t.Fatal("different actual panic producer")}
 input:=&original[payload.index]
 if input.Op!=IRConst||input.Constant==nil||input.Constant.Kind()!=constant.String||constant.StringVal(input.Constant)!="actual failure"{t.Fatal("different actual source panic constant")}
 oldConstant:=input.Constant
 input.Constant=constant.MakeString("different failure");check();input.Constant=oldConstant;restore()
 copied:=append([]IRInstr(nil),original[:site.index]...)
 copied=append(copied,original[site.index+1:]...)
 site.owner.Blocks[site.block].Instrs=copied
 check()
 site.owner.Blocks[site.block].Instrs=original;restore()
 var observer *IRFunction
 for f:=range plan.literals{observer=f}
 if observer==nil||len(observer.Blocks)!=2||len(observer.Blocks[1].Instrs)!=4{t.Fatal("different actual recovery observer")}
 obs:=observer.Blocks[1].Instrs
 if obs[2].Op!=IRIsNil||obs[2].Token!=token.NEQ||obs[0].Op!=IRConst||obs[3].Op!=IRCall||len(obs[3].Results)!=0{t.Fatal("different actual observer effects")}
 obs[2].Token=token.EQL;check();obs[2].Token=token.NEQ;restore()
 oldLabel:=obs[0].Constant
 obs[0].Constant=constant.MakeString("different label");check();obs[0].Constant=oldLabel;restore()
 observer.Blocks[1].Instrs=append([]IRInstr(nil),obs[:3]...);check();observer.Blocks[1].Instrs=obs;restore()
}
func TestTypedIRPrivateCapturedFormalCopiedConstantPrint(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 source:=strings.Replace(typedIRCapturedFormalGoodSource,"n+=3; println(n)","n+=3; println(\"extra\"); println(n)",1)
 p:=readableStraightActualSource(t,source)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual constant print source",err)}
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil||plan.formals==nil||len(plan.formals.captured)!=1{t.Fatal("actual constant print refused")}
 var proof *typedIRRecoverCapturedFormalReceipt
 for _,v:=range plan.formals.captured{proof=v}
 if proof==nil{t.Fatal("missing actual captured proof")}
 var site typedIRRecoverSite
 found:=0
 for at,i:=range proof.effects{
    if at.owner!=proof.target||i.Op!=IRConst||i.Constant==nil||i.Constant.Kind()!=constant.String||constant.StringVal(i.Constant)!="extra"{continue}
    site=at;found++
 }
 if found!=1{t.Fatal("missing exact constant-only print argument")}
 original:=site.owner.Blocks[site.block].Instrs
 if site.index+1>=len(original)||original[site.index+1].Op!=IRCall||len(original[site.index+1].Results)!=0{t.Fatal("missing actual constant-only print")}
 e:=irRustEmitter{p:p,fn:proof.owner,interfaces:q,recoverPlan:plan,block:proof.formation.block,instructionIndex:proof.formation.index}
 check:=func(){
    t.Helper()
    if verifyTypedIR(p)!=nil{t.Fatal("ordinary copied constant print invalid")}
    if fresh,yes:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);yes||fresh!=nil||plan.formals.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("different constant-only print retained capture custody")}
    if _,handled,err:=e.recoverInstruction(typedIRRecoverFormalAt(proof.owner,proof.formation));!handled||err==nil{t.Fatal("stale emitter accepted different print")}
 }
 c:=original[site.index].Constant
 original[site.index].Constant=constant.MakeString("changed");check();original[site.index].Constant=c
 if verifyTypedIR(p)!=nil||!plan.formals.current(p,q){t.Fatal("actual print constant not restored")}
 copied:=append([]IRInstr(nil),original[:site.index+1]...)
 copied=append(copied,original[site.index+2:]...)
 site.owner.Blocks[site.block].Instrs=copied;check();site.owner.Blocks[site.block].Instrs=original
 if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual print not restored")}
}
func TestTypedIRPrivateCapturedFormalAdjacentProof(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
  {"formal-reassigned",strings.Replace(typedIRCapturedFormalGoodSource,"    f()","    f=func(){}\n    f()",1)},
  {"formal-repeated",strings.Replace(typedIRCapturedFormalGoodSource,"    f()","    f()\n    f()",1)},
  {"cell-address",strings.Replace(typedIRCapturedFormalGoodSource,"    n:=1","    n:=1\n    p:=&n\n    println(*p)",1)},
  {"extra-capture",strings.Replace(strings.Replace(typedIRCapturedFormalGoodSource,"    n:=1","    n:=1\n    m:=2",1),"println(n)","println(n,m)",1)},
  {"ordinary-target-recover",strings.Replace(typedIRCapturedFormalGoodSource,"n+=3;","recover(); n+=3;",1)},
  {"dynamic-panic-payload",strings.Replace(typedIRCapturedFormalPanicSource,"panic(\"actual failure\")","text:=\"actual failure\"; panic(text)",1)},
   {"unproved-dynamic-print",strings.Replace(typedIRCapturedFormalGoodSource,"n+=3; println(n)","n+=3; text:=\"other\"; println(n,text)",1)},
   {"other-observer",strings.Replace(typedIRCapturedFormalGoodSource,"recover()!=nil)","recover()!=nil); println(\"extra\")",1)},
   {"retained",strings.Replace(typedIRCapturedFormalGoodSource,"invoke(func(){ n+=3; println(n) })","saved:=func(){ n+=3; println(n) }\n    invoke(saved)",1)},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=readableStraightActualSource(t,row.source)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("independent ordinary adjacent source/physical control",err)}
   if r,ok:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);ok||r!=nil{t.Fatal("unproved adjacent transfer acquired private capture receipt")}
  })
 }
}

type typedIRCapturedFormalRuntimeFixture struct{
 name,source,stderr string
 panic bool
}
func typedIRCapturedFormalRuntimeFixtures()[]typedIRCapturedFormalRuntimeFixture{
 return []typedIRCapturedFormalRuntimeFixture{
  {"success-mutation",typedIRCapturedFormalGoodSource,"4\ncaught false\nafter 4\n",false},
  {"reachable-panic-mutation",typedIRCapturedFormalPanicSource,"8\ncaught true\nafter 8\n",true},
 }
}
func typedIRCapturedFormalCheckMapped(t *testing.T,body []byte,row typedIRCapturedFormalRuntimeFixture){
 t.Helper()
 // The captured Func is a real ordinary callable with its actual
 // shared Place. Only the distinct directly deferred observer is a
 // special RecoveryLiteral; there is no ambient recover permission
 // or nil-call simulation in the transferred target.
 for _,want:=range []string{
  "crate::go_callable::Func::new(move",
  "_g_capture_0.clone()",
  ".call_or((), crate::go_callable::nil_call)",
  "crate::go_recover::RecoveryLiteral::formed()",
  "crate::go_recover::observe_recovery(go_recovery)",
  "go_deferred.push(",
 }{
  if bytes.Count(body,[]byte(want))!=1{t.Fatal("different actual captured formal/recovery source marker",row.name,want)}
 }
 want:=0;if row.panic{want=1}
 if bytes.Count(body,[]byte("crate::go_recover::recover_string_panic("))!=want||
    bytes.Contains(body,[]byte("recover_nil_call")){t.Fatal("different checked ordinary target panic route",row.name)}
}
func TestTypedIRCapturedFormalOrdinaryRecoverySource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range typedIRCapturedFormalRuntimeFixtures(){
  for _,layout:=range []string{"default","readable"}{
   t.Run(row.name+"-"+layout,func(t *testing.T){
    p:=readableStraightActualSource(t,row.source)
    p.Compiler.typedIRReadableModules=layout=="readable"
    p.Compiler.typedIRReadableLocals=layout=="readable"
    q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||s==nil||!s.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary captured formal source",err)}
    var stage string
    plan:=prepareTypedIRRecoverObserved(p,q,func(note string){stage=note})
    if plan==nil||plan.formals==nil||len(plan.formals.captured)!=1||len(plan.literals)!=1||
       !plan.formals.current(p,q){t.Fatal("actual captured recovery source plan refused",stage)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary captured recovery Rust source refused",err)}
    if len(p.Files)!=2||p.Files[1].ID!=1||!bytes.Equal(p.Files[1].Source,[]byte(row.source))||!strings.HasSuffix(p.Files[1].Path,".go"){
     t.Fatal("different complete actual source")
    }
    main:=p.Compiler.files["src/go/"+strings.TrimSuffix(p.Files[1].Path,".go")+".rs"]
    if len(main)==0{t.Fatal("missing actual mapped source")}
    typedIRCapturedFormalCheckMapped(t,main,row)
   })
  }
 }
}
// Fresh actual source-first native Go and independent Go-free Rust
// debug/release on both physical naming layouts. Independent native
// oracles were measured on the exact original A/B bytes, not inferred
// from generated code or retained native output. No dottype coverage.
func TestTypedIRCapturedFormalOrdinaryRecoveryProductionParity(t *testing.T){
 for _,row:=range typedIRCapturedFormalRuntimeFixtures(){
  t.Run(row.name,func(t *testing.T){
   module:="example.test/ordinary-captured-formal-"+row.name
   alias:="ordinary_captured_formal_"+strings.ReplaceAll(row.name,"-","_")
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalRecover:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.3\n","main.go":row.source},
    aliases:map[string]string{module:alias},packages:map[string]string{"main.go":module},
    expectedExit:0,expectedStderr:row.stderr,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     for _,dir:=range []string{plain,readable}{typedIRCapturedFormalCheckMapped(t,readFile(dir,"src/go/main.rs"),row)}
    },
   })
  })
 }
}
