package compiler

import (
 "bytes"
 "path/filepath"
 "os"
 "testing"
)

const typedIRFmtCrossBlockLocalProgram=`package main
import "fmt"
type Label interface{}
func box[T any](v T) any{return v}
func named[T any](v T) Label{return v}
func main(){
 gate:=0
 if gate==0 {gate=1}
 if first,second:=box[int](31),box[int](47);gate==1 {
  println(fmt.Sprintf("%d/%d",first,second))
 }
 if number,label:=6,named[string]("word");number>0 {
  println(fmt.Sprintf("%s:%d",label,number))
 }
}
`

func TestTypedIRFmtCrossBlockInterfaceLocalBothLayouts(t *testing.T){
 const module="example.test/cross-block-interface-local"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",canonicalStockFmt:true,
  source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":typedIRFmtCrossBlockLocalProgram},
  aliases:map[string]string{module:"cross_block_interface_local"},packages:map[string]string{"main.go":module},
  expectedStderr:"31/47\nword:6\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/main.rs")
    if !bytes.Contains(raw,[]byte("crate::go_fmt_scalar::")){t.Fatal("missing actual ordinary interface formatter",dir)}
   }
  },
 })
}

func TestTypedIRFmtCrossBlockInterfaceLocalCopiedProof(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRFmtCrossBlockLocalProgram)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual cross-block interface fixture",err)}
 f:=p.Function(p.Entry)
 if f==nil{t.Fatal("actual entry frame")}
 var plan *typedIRStdCallPlan
 for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Op!=IRCall||i.Symbol==0{continue}
  candidate,e:=q.standardInterfaceCall(i.Symbol)
  if e!=nil{t.Fatal(e)}
  if candidate!=nil&&candidate.kind==typedIRStdSprintf{plan=candidate}
 }}
 if plan==nil{t.Fatal("missing actual Sprintf plan")}
 type sample struct{slot IRSymbolID;place IRPlaceID;value IRValueID;block IRBlockID;row int}
 found:=map[string]sample{}
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRLoad||len(i.Results)!=1||len(i.Places)!=1{continue}
  pid:=i.Places[0]
  place:=f.Places[pid]
  if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols){continue}
  name:=p.Symbols[place.Symbol].Name
  if name!="first"&&name!="second"&&name!="label"{continue}
  if found[name].value!=0{t.Fatal("different source-specific sample roster",name)}
  found[name]=sample{place.Symbol,pid,i.Results[0],block.ID,j}
 }}
 first,second,label:=found["first"],found["second"],found["label"]
 if first.value==0||second.value==0||label.value==0||first.slot==second.slot||first.block!=second.block{t.Fatal("missing actual first/second and named interface samples")}
 prove:=func(v sample,verb byte)(bool,error){
  d,e:=q.nativeFmtDomainCensus(f)
  if e!=nil{return false,e}
  if d.definite[v.value]{return false,nil}
  d.plan=plan
  d.spec=&typedIRFmtSpec{verb:verb,width:-1,precision:-1}
  return d.checkedInterfaceLocalAssignment(v.value,v.slot),d.value(v.value)
 }
 for _,c:=range []struct{s sample;verb byte}{{first,'d'},{second,'d'},{label,'s'}}{
  yes,e:=prove(c.s,c.verb);if !yes||e!=nil{t.Fatal("actual distinct cross-block interface sample not proved",c.s,yes,e)}
 }
 // Mutate an ordinary-verifier-valid same-typed whole Place. The
 // alternate physical symbol has the same type and prior assignment,
 // but is not the checked source identifier at that exact span.
 p1,p2:=&f.Places[first.place],&f.Places[second.place]
 if p1.Type!=p2.Type{t.Fatal("not actual same-type source slots")}
 oldPlace:=*p1;p1.Symbol=p2.Symbol
 ordinary:=verifyTypedIR(p)
 d,e:=q.nativeFmtDomainCensus(f)
 if e!=nil{t.Fatal(e)}
 d.plan=plan
 d.spec=&typedIRFmtSpec{verb:'d',width:-1,precision:-1}
 copied:=d.checkedInterfaceLocalAssignment(first.value,second.slot)
 copiedErr:=d.value(first.value)
 *p1=oldPlace
 if ordinary!=nil||copied||copiedErr==nil{t.Fatal("copied alternate canonical-slot sample admitted",ordinary,copied,copiedErr)}
 if yes,e:=prove(first,'d');!yes||e!=nil{t.Fatal("restored canonical source load",yes,e)}
 // A single actual initialization of each source slot exists in the
 // same declaration group, but the two direct result values differ.
 type position struct{block IRBlockID;row int}
 writes:=map[IRSymbolID]position{}
 for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
  if i.Op!=IRStore||len(i.Places)!=1{continue}
  slot:=f.Places[i.Places[0]].Symbol
  if slot!=first.slot&&slot!=second.slot{continue}
  if writes[slot].block!=0{t.Fatal("different actual short declaration write count")}
  writes[slot]=position{block.ID,j}
 }}
 a,b:=writes[first.slot],writes[second.slot]
 if a.block==0||a.block!=b.block||a.row>=b.row{t.Fatal("missing actual parallel-declaration write group")}
 rows:=f.Blocks[a.block].Instrs
 original:=rows[a.row]
 wrong:=typedIRMethodSiteCloneInstruction(original)
 wrong.Inputs[0]=rows[b.row].Inputs[0]
 rows[a.row]=wrong
 ordinary=verifyTypedIR(p)
 yes,e:=prove(first,'d')
 rows[a.row]=original
 if ordinary!=nil||yes||e==nil{t.Fatal("same-type result substitution admitted",ordinary,yes,e)}
 if yes,e:=prove(first,'d');!yes||e!=nil{t.Fatal("restored exact assigned result",yes,e)}
 // The direct producer dominates both successors, so moving only the
 // typed Store to the untaken arm preserves ordinary SSA structure.
 // This specifically violates the checked declaration/store geometry;
 // the separate edge-bypass control below isolates all-path assignment.
 term:=f.Blocks[a.block].Term
 if term.Kind!=IRBranch||len(term.Targets)!=2||term.Targets[0]!=first.block{t.Fatal("different actual source branch geometry")}
 other:=term.Targets[1]
 oldOther:=f.Blocks[other].Instrs
 moved:=append([]IRInstr(nil),rows[:a.row]...)
 moved=append(moved,rows[a.row+1:]...)
 f.Blocks[a.block].Instrs=moved
 f.Blocks[other].Instrs=append([]IRInstr{original},oldOther...)
 ordinary=verifyTypedIR(p)
 yes,e=prove(first,'d')
 f.Blocks[a.block].Instrs=rows
 f.Blocks[other].Instrs=oldOther
 if ordinary!=nil||yes||e==nil{t.Fatal("assignment on another branch admitted",ordinary,yes,e)}
 if yes,e:=prove(first,'d');!yes||e!=nil||verifyTypedIR(p)!=nil{t.Fatal("restored all-path assignment",yes,e)}
 // Keep the original short-declaration producers, Declare/Store group,
 // and actual formatter Load completely unchanged. In the preceding
 // ordinary If, both arms normally jump to the declaration block.
 // Redirect only its false-arm jump to the existing formatter block:
 // the true arm still reaches the authenticated assignment and then
 // the formatter, while the copied false path bypasses assignment.
 entry:=f.Blocks[f.Entry].Term
 if entry.Kind!=IRBranch||len(entry.Targets)!=2||
  entry.Targets[0]==0||int(entry.Targets[0])>=len(f.Blocks)||
  entry.Targets[1]==0||int(entry.Targets[1])>=len(f.Blocks)||
  entry.Targets[0]==entry.Targets[1]{t.Fatal("different actual earlier branch geometry")}
 assignedArm,bypassArm:=entry.Targets[0],entry.Targets[1]
 assignedJump,originalJump:=f.Blocks[assignedArm].Term,f.Blocks[bypassArm].Term
 if assignedJump.Kind!=IRJump||len(assignedJump.Targets)!=1||assignedJump.Targets[0]!=a.block||
  originalJump.Kind!=IRJump||len(originalJump.Targets)!=1||originalJump.Targets[0]!=a.block||
  assignedArm==a.block||bypassArm==a.block||first.block==a.block||
  first.block==assignedArm||first.block==bypassArm{
  t.Fatal("different actual preceding join and checked formatter branch")
 }
 bypass:=originalJump
 bypass.Targets=[]IRBlockID{first.block}
 f.Blocks[bypassArm].Term=bypass
 ordinary=verifyTypedIR(p)
 yes,e=prove(first,'d')
 f.Blocks[bypassArm].Term=originalJump
 if ordinary!=nil||yes||e==nil||e.Error()!="typed fmt possibly nil local argument is not yet proved"{
  t.Fatal("copied edge bypassing unchanged assignment admitted or invalid",ordinary,yes,e)
 }
 if yes,e:=prove(first,'d');!yes||e!=nil||verifyTypedIR(p)!=nil{t.Fatal("restored assigned-only CFG",yes,e)}
}

func TestTypedIRFmtCrossBlockInterfaceLocalAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,tc:=range []struct{name,source string}{
  {"true-nil",`package main
import "fmt"
func box() any{return nil}
func main(){if got,guard:=box(),true;guard{println(fmt.Sprintf("%d",got))}}
`},
  {"typed-nil-hook",`package main
import "fmt"
type number int
func(n *number)String()string{return fmt.Sprintf("%d",*n)}
func box() any{var x *number;return x}
func main(){if got,guard:=box(),true;guard{println(fmt.Sprintf("%s",got))}}
`},
  {"escaped",`package main
import "fmt"
func box() any{return 7}
func change(p *any){*p=nil}
func main(){if got,guard:=box(),true;guard{change(&got);println(fmt.Sprintf("%d",got))}}
`},
 }{
  t.Run(tc.name,func(t *testing.T){
   dir:=typedIRScalarBinarySearchFixture(t,tc.source)
   out:=filepath.Join(t.TempDir(),"generated")
   var recovered any
   func(){defer func(){recovered=recover()}();_ = runTypedIR(dir,".",out,"none","","omit")}()
   reject,ok:=recovered.(Reject)
   if !ok||reject.Code!="typed-ir-unsupported"{t.Fatalf("adjacent source unexpectedly admitted: %#v",recovered)}
   if _,e:=os.Stat(out);!os.IsNotExist(e){t.Fatal("adjacent refused source generated output",e)}
  })
 }
}
