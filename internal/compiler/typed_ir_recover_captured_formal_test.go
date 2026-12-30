package compiler

import(
 "bytes"
 "go/constant"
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
 copied:=append([]IRInstr(nil),original[:site.index]...)
 copied=append(copied,original[site.index+1:]...)
 site.owner.Blocks[site.block].Instrs=copied
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("copied ordinary panic removal not verifier-valid",err)}
 if fresh,yes:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);yes||fresh!=nil||plan.formals.current(p,q)||prepareTypedIRRecover(p,q)!=nil{
    t.Fatal("source panic disappeared without losing recovery custody")
 }
 e:=irRustEmitter{p:p,fn:proof.owner,interfaces:q,recoverPlan:plan,block:proof.formation.block,instructionIndex:proof.formation.index}
 if _,handled,err:=e.recoverInstruction(typedIRRecoverFormalAt(proof.owner,proof.formation));!handled||err==nil{t.Fatal("stale emitter accepted missing source panic")}
 site.owner.Blocks[site.block].Instrs=original
 restored:=prepareTypedIRRecover(p,q)
 if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||restored==nil||len(restored.panicCalls)!=1{t.Fatal("actual original panic not restored")}
}
func TestTypedIRPrivateCapturedFormalAdjacentProof(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
  {"formal-reassigned",strings.Replace(typedIRCapturedFormalGoodSource,"    f()","    f=func(){}\n    f()",1)},
  {"formal-repeated",strings.Replace(typedIRCapturedFormalGoodSource,"    f()","    f()\n    f()",1)},
  {"cell-address",strings.Replace(typedIRCapturedFormalGoodSource,"    n:=1","    n:=1\n    p:=&n\n    println(*p)",1)},
  {"extra-capture",strings.Replace(strings.Replace(typedIRCapturedFormalGoodSource,"    n:=1","    n:=1\n    m:=2",1),"println(n)","println(n,m)",1)},
  {"ordinary-target-recover",strings.Replace(typedIRCapturedFormalGoodSource,"n+=3;","recover(); n+=3;",1)},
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
