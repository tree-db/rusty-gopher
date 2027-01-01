package compiler

import(
 "bytes"
 "go/constant"
 "strings"
 "testing"
)

const typedIROrdinaryLiteralQueuePanic=`package main
func check() { println("indirect nil",recover()==nil) }
func cleanup(n int) { println("queue",n); check() }
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func main() {
    invoke(func(){ defer cleanup(7); println("body"); panic("inner") })
    println("after")
}
`
const typedIROrdinaryLiteralQueueNormal=`package main
func check() { println("indirect nil",recover()==nil) }
func cleanup(n int) { println("queue",n); check() }
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func main() {
    invoke(func(){ defer cleanup(7); println("body") })
    println("after")
}
`

type typedIROrdinaryLiteralQueueFixture struct{name,source,stderr string;panic bool}
func typedIROrdinaryLiteralQueueFixtures()[]typedIROrdinaryLiteralQueueFixture{
 return []typedIROrdinaryLiteralQueueFixture{
  {"panic",typedIROrdinaryLiteralQueuePanic,"body\nqueue 7\nindirect nil true\ncaught true\nafter\n",true},
  {"normal",typedIROrdinaryLiteralQueueNormal,"body\nqueue 7\nindirect nil true\ncaught false\nafter\n",false},
 }
}
func typedIROrdinaryLiteralQueueCheckMapped(t *testing.T,body []byte,row typedIROrdinaryLiteralQueueFixture){
 t.Helper()
 for _,want:=range []string{"crate::go_callable::Func::new(move",".call_or((), crate::go_callable::nil_call)","crate::go_recover::RecoveryLiteral::formed()","crate::go_recover::observe_recovery(go_recovery)","crate::go_recover::observe_no_recovery()"}{
  if bytes.Count(body,[]byte(want))!=1{t.Fatal("different actual zero-capture queue marker",row.name,want)}
 }
 if bytes.Count(body,[]byte("go_deferred.push("))!=2||bytes.Contains(body,[]byte("recover_nil_call")){t.Fatal("different actual nested queue markers")}
 want:=0;if row.panic{want=1}
 if bytes.Count(body,[]byte("crate::go_recover::recover_string_panic("))!=want{t.Fatal("different actual target panic marker")}
}
func TestTypedIROrdinaryLiteralNestedQueueSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range typedIROrdinaryLiteralQueueFixtures(){for _,layout:=range []string{"default","readable"}{
  t.Run(row.name+"-"+layout,func(t *testing.T){
   p:=readableStraightActualSource(t,row.source)
   p.Compiler.typedIRReadableModules=layout=="readable"
   p.Compiler.typedIRReadableLocals=layout=="readable"
   q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary nested queue source",err)}
   var stage string
   plan:=prepareTypedIRRecoverObserved(p,q,func(note string){stage=note})
   if plan==nil||plan.formals==nil||len(plan.formals.ordinaryLiterals)!=1||len(plan.formals.captured)!=0||
      !plan.formals.current(p,q)||len(plan.defers)!=2||len(plan.recoverCalls)!=2||len(plan.literals)!=1{
    t.Fatal("actual zero-capture nested queue refused",stage)
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary nested queue Rust source refused",err)}
   if len(p.Files)!=2||!bytes.Equal(p.Files[1].Source,[]byte(row.source)){t.Fatal("different complete nested queue source")}
   body:=p.Compiler.files["src/go/"+strings.TrimSuffix(p.Files[1].Path,".go")+".rs"]
   if len(body)==0{t.Fatal("missing actual mapped queue source")}
   typedIROrdinaryLiteralQueueCheckMapped(t,body,row)
  })
 }}
}
func TestTypedIROrdinaryLiteralNestedQueueCopied(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIROrdinaryLiteralQueuePanic)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual copied nested queue source",err)}
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil||plan.formals==nil||len(plan.formals.ordinaryLiterals)!=1{t.Fatal("missing exact nested queue plan")}
 var proof *typedIRRecoverOrdinaryLiteralReceipt
 for _,v:=range plan.formals.ordinaryLiterals{proof=v}
 if proof==nil||proof.target==nil||proof.callback==nil||proof.indirect==nil{t.Fatal("missing exact ordinary role")}
 e:=irRustEmitter{p:p,fn:proof.owner,interfaces:q,recoverPlan:plan,block:proof.formation.block,instructionIndex:proof.formation.index}
 check:=func(){
  t.Helper()
  if verifyTypedIR(p)!=nil{t.Fatal("ordinary copied nested queue mutation invalid")}
  if fresh,yes:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);yes||fresh!=nil||plan.formals.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("different nested queue effects retained custody")}
  if _,handled,err:=e.recoverInstruction(typedIRRecoverFormalAt(proof.owner,proof.formation));!handled||err==nil{t.Fatal("stale emitter accepted changed nested queue")}
 }
 restore:=func(){t.Helper();if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual original nested queue not restored")}}
 if proof.literal==nil||proof.literal.Type==nil||proof.literal.Type.Params==nil||len(proof.literal.Type.Params.List)!=0{t.Fatal("actual ordinary callback signature")}
 originalType:=proof.literal.Type
 borrowedType:=*originalType;proof.literal.Type=&borrowedType
 check();proof.literal.Type=originalType;restore()
 t.Log("EXACT_ORDINARY_TRANSFERRED_CALLBACK_SIGNATURE_RESTORED")
 reg:=proof.registration
 op:=typedIRRecoverFormalAt(reg.owner,reg)
 if op.Op!=IRDefer||len(op.Inputs)!=1||reg.index==0{t.Fatal("missing actual sampled registration")}
 def,ok:=typedIRRecoverFormalUniqueDef(reg.owner,op.Inputs[0])
 if !ok||def.block!=reg.block||def.index!=reg.index-1{t.Fatal("different actual registration producer")}
 operand:=&def.owner.Blocks[def.block].Instrs[def.index]
 if operand.Op!=IRConst||operand.Constant==nil||operand.Constant.ExactString()!="7"{t.Fatal("different actual registration scalar")}
 old:=operand.Constant;operand.Constant=constant.MakeInt64(8);check();operand.Constant=old;restore()
 call:=proof.ordinaryCall
 ordinary:=&call.owner.Blocks[call.block].Instrs[call.index]
 if ordinary.Op!=IRCall||len(ordinary.Results)+len(ordinary.Inputs)!=0{t.Fatal("different actual indirect recovery edge")}
 ordinary.Op=IRDefer;check();ordinary.Op=IRCall;restore()
 // Move only the independent scalar argument and registration pair
 // past the actual target's panic. Copied ordinary verification must
 // still hold, but registration/source chronology must refuse.
 original:=reg.owner.Blocks[reg.block].Instrs
 panicAt:=-1
 for j,i:=range original{if i.Op==IRCall&&i.Symbol!=0&&p.Symbols[i.Symbol].Name=="panic"{panicAt=j}}
 if panicAt<=reg.index{t.Fatal("missing actual target panic order")}
 moved:=append([]IRInstr(nil),original[:reg.index-1]...)
 moved=append(moved,original[reg.index+1:panicAt+1]...)
 moved=append(moved,original[reg.index-1:reg.index+1]...)
 moved=append(moved,original[panicAt+1:]...)
 reg.owner.Blocks[reg.block].Instrs=moved;check();reg.owner.Blocks[reg.block].Instrs=original;restore()
}
func TestTypedIROrdinaryLiteralNestedQueueAdjacent(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
  {"retained",strings.Replace(typedIROrdinaryLiteralQueueNormal,"invoke(func(){ defer cleanup(7); println(\"body\") })","x:=func(){ defer cleanup(7); println(\"body\") }; invoke(x)",1)},
  {"repeated-queue",strings.Replace(typedIROrdinaryLiteralQueueNormal,"defer cleanup(7);","defer cleanup(7); defer cleanup(8);",1)},
  {"direct-recovery",strings.Replace(typedIROrdinaryLiteralQueueNormal,"println(\"queue\",n); check()","println(\"queue\",n); println(recover()!=nil)",1)},
  {"extra-indirect",strings.Replace(typedIROrdinaryLiteralQueueNormal,"println(\"queue\",n); check()","println(\"queue\",n); check(); check()",1)},
  {"extra-own-recover",strings.Replace(typedIROrdinaryLiteralQueueNormal,"println(\"body\")","println(\"body\"); recover()",1)},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=readableStraightActualSource(t,row.source)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual adjacent ordinary source",err)}
   if plan:=prepareTypedIRRecover(p,q);plan!=nil&&plan.formals!=nil&&len(plan.formals.ordinaryLiterals)!=0{t.Fatal("unproved adjacent ordinary queue selected")}
  })
 }
}
func TestTypedIROrdinaryLiteralNestedQueueProductionParity(t *testing.T){
 for _,row:=range typedIROrdinaryLiteralQueueFixtures(){t.Run(row.name,func(t *testing.T){
  module:="example.test/ordinary-literal-queue-"+row.name
  alias:="ordinary_literal_queue_"+row.name
  typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
   layout:"readable",canonicalRecover:true,
   source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.3\n","main.go":row.source},
   aliases:map[string]string{module:alias},packages:map[string]string{"main.go":module},
   expectedExit:0,expectedStderr:row.stderr,
   verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
    for _,dir:=range []string{plain,readable}{typedIROrdinaryLiteralQueueCheckMapped(t,readFile(dir,"src/go/main.rs"),row)}
   },
  })
 })}
}
