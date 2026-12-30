package compiler

import(
 "bytes"
 "go/constant"
 "strings"
 "testing"
)

const typedIRCapturedInterfaceA=`package main
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func read[T any](v any) T { return v.(T) }
func main() {
    var v any = 17
    invoke(func(){ x:=read[int](v); println(x) })
    println("after")
}
`
const typedIRCapturedInterfaceB=`package main
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func read[T any](v any) T { return v.(T) }
func main() {
    var v any = false
    invoke(func(){ x:=read[int](v); println(x) })
    println("after")
}
`
const typedIRCapturedInterfaceC=`package main
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func read[T any](v any) T { return v.(T) }
func main() {
    var v any = true
    invoke(func(){ x:=read[bool](v); println(x) })
    println("after")
}
`
const typedIRCapturedInterfaceD=`package main
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func read[T any](v any) T { return v.(T) }
func main() {
    var v any = 17
    invoke(func(){ read[bool](v) })
    println("after")
}
`

type typedIRCapturedInterfaceFixture struct{name,source,stderr string}
func typedIRCapturedInterfaceFixtures()[]typedIRCapturedInterfaceFixture{
 return []typedIRCapturedInterfaceFixture{
  {"int-match",typedIRCapturedInterfaceA,"17\ncaught false\nafter\n"},
  {"int-mismatch",typedIRCapturedInterfaceB,"caught true\nafter\n"},
  {"bool-match",typedIRCapturedInterfaceC,"true\ncaught false\nafter\n"},
  {"bool-discard-mismatch",typedIRCapturedInterfaceD,"caught true\nafter\n"},
 }
}
func typedIRCapturedInterfaceCheckMapped(t *testing.T,body []byte){
 t.Helper()
 for _,want:=range []string{"crate::go_callable::Func::new(move","_g_capture_0.clone()",".call_or((), crate::go_callable::nil_call)","crate::go_recover::RecoveryLiteral::formed()","crate::go_recover::observe_recovery(go_recovery)","go_deferred.push(",".assert_concrete::<","crate::go_recover::recover_interface_assertion("}{
  if bytes.Count(body,[]byte(want))!=1{t.Fatal("different actual ordinary carrier source marker",want)}
 }
 if bytes.Contains(body,[]byte("recover_nil_call")){t.Fatal("ordinary carrier borrowed nil-call marker")}
}
func TestTypedIRCapturedInterfaceCarrierSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range typedIRCapturedInterfaceFixtures(){
  for _,layout:=range []string{"default","readable"}{
   t.Run(row.name+"-"+layout,func(t *testing.T){
    p:=readableStraightActualSource(t,row.source)
    p.Compiler.typedIRReadableModules=layout=="readable"
    p.Compiler.typedIRReadableLocals=layout=="readable"
    q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary carrier source",err)}
    var stage string
    plan:=prepareTypedIRRecoverObserved(p,q,func(note string){stage=note})
    if plan==nil||plan.formals==nil||plan.transparent==nil||plan.transparent.carrier==nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||
       len(plan.formals.captured)!=1||len(plan.transparent.callers)!=2||len(plan.transparent.leaves)!=1||len(plan.transparent.transfers)!=1||len(plan.literals)!=1{
       t.Fatal("actual captured interface carrier refused",stage)
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary captured interface source refused",err)}
    if len(p.Files)!=2||!bytes.Equal(p.Files[1].Source,[]byte(row.source)){t.Fatal("different complete carrier source")}
    body:=p.Compiler.files["src/go/"+strings.TrimSuffix(p.Files[1].Path,".go")+".rs"]
    if len(body)==0{t.Fatal("missing actual mapped source")}
    typedIRCapturedInterfaceCheckMapped(t,body)
   })
  }
 }
}
func TestTypedIRCapturedInterfaceCopiedCarrier(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRCapturedInterfaceA)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary carrier source",err)}
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil||plan.formals==nil||plan.transparent==nil||plan.transparent.carrier==nil{t.Fatal("actual original carrier refused")}
 var proof *typedIRRecoverCapturedFormalReceipt
 for _,v:=range plan.formals.captured{proof=v}
 if proof==nil||proof.carrier==nil{t.Fatal("missing exact carrier")}
 e:=irRustEmitter{p:p,fn:proof.owner,interfaces:q,recoverPlan:plan,block:proof.formation.block,instructionIndex:proof.formation.index}
 check:=func(){
  t.Helper()
  if verifyTypedIR(p)!=nil{t.Fatal("copied ordinary carrier mutation invalid")}
  if fresh,yes:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);yes||fresh!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("different ordinary carrier retained custody")}
  if _,handled,err:=e.recoverInstruction(typedIRRecoverFormalAt(proof.owner,proof.formation));!handled||err==nil{t.Fatal("stale emitter accepted different carrier")}
 }
 restore:=func(){t.Helper();if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual carrier not restored")}}
 var input *IRInstr
 for at,i:=range proof.effects{if at.owner==proof.owner&&i.Op==IRConst&&i.Constant!=nil&&i.Constant.Kind()==constant.Int&&i.Constant.ExactString()=="17"{
  if input!=nil{t.Fatal("duplicate actual box sample")};input=&at.owner.Blocks[at.block].Instrs[at.index]
 }}
 if input==nil{t.Fatal("missing actual boxed scalar")}
 old:=input.Constant;input.Constant=constant.MakeInt64(19);check();input.Constant=old;restore()
 var capture *IRPlace
 for at,pl:=range proof.places{if at.owner==proof.target&&pl.Symbol==proof.slot{
  if capture!=nil{t.Fatal("duplicate actual captured slot sample")};capture=&at.owner.Places[pl.ID]
 }}
 if capture==nil{t.Fatal("missing actual captured Place")}
 span:=capture.Span;capture.Span=p.SpanNode(proof.target.Body);check();capture.Span=span;restore()
 call:=proof.carrier.transfer.site
 op:=&call.owner.Blocks[call.block].Instrs[call.index]
 span=op.Span;op.Span=p.SpanNode(call.owner.Body);check();op.Span=span;restore()
 leaf:=proof.carrier.leaf.site
 op=&leaf.owner.Blocks[leaf.block].Instrs[leaf.index];span=op.Span;op.Span=p.SpanNode(leaf.owner.Body);check();op.Span=span;restore()
}
func TestTypedIRCapturedInterfaceCopiedTrapOrder(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 source:=strings.Replace(typedIRCapturedInterfaceB,"x:=read[int](v); println(x)","println(\"before assertion\"); x:=read[int](v); println(x)",1)
 p:=readableStraightActualSource(t,source)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary trap order source",err)}
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil||plan.formals==nil||plan.transparent==nil||plan.transparent.carrier==nil{t.Fatal("actual trap order carrier refused")}
 var proof *typedIRRecoverCapturedFormalReceipt
 for _,v:=range plan.formals.captured{proof=v}
 if proof==nil||proof.carrier==nil{t.Fatal("missing exact trap order receipt")}
 target:=proof.target
 original:=target.Blocks[1].Instrs
 at:=-1
 for j,i:=range original{if i.Op==IRConst&&i.Constant!=nil&&i.Constant.Kind()==constant.String&&constant.StringVal(i.Constant)=="before assertion"{
  if at!=-1{t.Fatal("duplicate original ordered sample")};at=j
 }}
 call:=proof.carrier.transfer.site
 if at<0||at+1>=call.index||call.index+2>=len(original)||original[at+1].Op!=IRCall||original[call.index+2].Op!=IRStore{t.Fatal("different actual independent print/trapping call geometry")}
 // Move only the independent constant/print pair after the actual
 // trapping call and its scalar result store, preserving its identity.
 copied:=append([]IRInstr(nil),original[:at]...)
 copied=append(copied,original[at+2:call.index+3]...)
 copied=append(copied,original[at:at+2]...)
 copied=append(copied,original[call.index+3:]...)
 target.Blocks[1].Instrs=copied
 if verifyTypedIR(p)!=nil{t.Fatal("copied independent print motion not ordinary-verifier-valid")}
 if fresh,yes:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);yes||fresh!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("moved print retained captured assertion custody")}
 e:=irRustEmitter{p:p,fn:proof.owner,interfaces:q,recoverPlan:plan,block:proof.formation.block,instructionIndex:proof.formation.index}
 if _,handled,err:=e.recoverInstruction(typedIRRecoverFormalAt(proof.owner,proof.formation));!handled||err==nil{t.Fatal("stale emitter accepted reordered trap/print")}
 target.Blocks[1].Instrs=original
 if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual original source order not restored")}
}
func TestTypedIRCapturedInterfaceAdjacentRefusal(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
  {"mutable",strings.Replace(typedIRCapturedInterfaceA,"x:=read[int](v)","v=false; x:=read[int](v)",1)},
  {"extra-use",strings.Replace(typedIRCapturedInterfaceA,"println(x)","println(x); read[int](v)",1)},
  {"second-capture",strings.Replace(strings.Replace(typedIRCapturedInterfaceA,"var v any = 17","var v any = 17; var x int=1",1),"x:=read[int](v); println(x)","println(x); y:=read[int](v); println(y)",1)},
  {"nil",strings.Replace(typedIRCapturedInterfaceA,"var v any = 17","var v any = nil",1)},
  {"retained",strings.Replace(typedIRCapturedInterfaceA,"invoke(func(){ x:=read[int](v); println(x) })","saved:=func(){ x:=read[int](v); println(x) }; invoke(saved)",1)},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=readableStraightActualSource(t,row.source)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual adjacent ordinary carrier source",err)}
   if plan:=prepareTypedIRRecover(p,q);plan!=nil&&plan.transparent!=nil&&plan.transparent.carrier!=nil{t.Fatal("unproved adjacent carrier selected")}
  })
 }
}
func TestTypedIRCapturedInterfaceCarrierProductionParity(t *testing.T){
 for _,row:=range typedIRCapturedInterfaceFixtures(){
  t.Run(row.name,func(t *testing.T){
   module:="example.test/captured-interface-"+row.name
   alias:="captured_interface_"+strings.ReplaceAll(row.name,"-","_")
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalRecover:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.3\n","main.go":row.source},
    aliases:map[string]string{module:alias},packages:map[string]string{"main.go":module},expectedExit:0,expectedStderr:row.stderr,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     for _,dir:=range []string{plain,readable}{typedIRCapturedInterfaceCheckMapped(t,readFile(dir,"src/go/main.rs"))}
    },
   })
  })
 }
}
