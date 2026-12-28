package compiler

import(
 "go/types"
 "strings"
 "testing"
)

// First direct canonical Sprintln scope: ordinary private scalar pack,
// returned raw bytes with a real final newline, and discarded calls
// that still evaluate their arguments once. Existing Sprint unchanged.
func TestTypedIRDirectSprintlnActualParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import "fmt"
var trace int
func mark(n int)int{trace=trace*10+n;return n}
func render(s string,n int)string{return fmt.Sprintln(s,n)}
func main(){
 print(fmt.Sprintln())
 print(render("λ",7))
 print(fmt.Sprintln("a","b",true))
 print(fmt.Sprintln(1,"",2))
 print(fmt.Sprintln("raw\xff\x00"))
 fmt.Sprintln(mark(1),mark(2))
 println(trace)
 print(fmt.Sprint("x",9));println("!")
}
`
 p:=readableStraightActualSource(t,source)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual canonical direct Sprintln preparation",e)}
 imported,e:=q.actualStockPackage("fmt")
 if e!=nil||imported==nil{t.Fatal("actual canonical fmt owner",e)}
 target,ok:=imported.Scope().Lookup("Sprintln").(*types.Func)
 if !ok||target==nil{t.Fatal("missing exact stock Sprintln identity")}
 phase:=newTypedIRDirectSprintPhase(q)
 if phase==nil{t.Fatal("missing actual direct source phase")}
 live,discard,empty:=0,0,0
 for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
  if i.Symbol==0||p.Symbols[i.Symbol].Object!=target{continue}
  plan,e:=q.standardInterfaceCall(i.Symbol)
  if e!=nil||plan==nil||plan.kind!=typedIRStdSprintln||!q.directSprintlnSiteWithPhase(f,i,phase){
   t.Fatal("different actual canonical direct Sprintln source receipt",e)
  }
  if e=q.proveNativeFmtDomainWithSprintPhase(f,i,plan,phase);e!=nil{t.Fatal("actual direct Sprintln checked pack",e)}
  if _,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:0,pack:i.Inputs[0],symbol:i.Symbol}];!ok{t.Fatal("missing actual direct Sprintln pack receipt")}
  census,e:=phase.domain(q,f,plan)
  if e!=nil{t.Fatal("actual direct Sprintln indexed physical owner",e)}
  pack:=census.defs[i.Inputs[0]]
  if pack.Op==IRZero{empty++}else if pack.Op!=IRComposite{t.Fatal("different actual sequential Sprintln pack")}
  if len(i.Results)==0{discard++}else if len(i.Results)==1{live++}else{t.Fatal("different actual Sprintln result shape")}
  changed:=i;changed.Ellipsis=true
  if q.directSprintlnSiteWithPhase(f,changed,phase)||q.directSprintSiteWithPhaseMode(f,changed,phase,true){t.Fatal("copied Sprintln call acquired forwarding authority")}
 }}}
 if live!=5||discard!=1||empty!=1{t.Fatal("different actual Sprintln call roster",live,discard,empty)}
 if e=emitTypedIR(p,q);e!=nil{t.Fatal("actual direct Sprintln emission",e)}
 var bodies strings.Builder
 for _,name:=range []string{"render","main"}{bodies.WriteString(readableStraightFunctionText(t,p,readableStraightActualFunction(t,p,name)))}
 if strings.Count(bodies.String(),"checked direct Go fmt.Sprintln domain")!=6||strings.Count(bodies.String(),"checked direct Go fmt.Sprint domain")!=1{
  t.Fatal("different actual no-I/O Sprintln/Sprint byte projections")
 }
 for _,row:=range []struct{name,source string}{
  {"forward",`func forward(v ...any)string{return fmt.Sprintln(v...)};func main(){print(forward(3))}`},
  {"named",`type N int;func main(){print(fmt.Sprintln(N(3)))}`},
  {"stored",`func main(){var x any=3;print(fmt.Sprintln(x))}`},
  {"retained",`func main(){f:=fmt.Sprintln;print(f(3))}`},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,"package main\nimport \"fmt\"\n"+row.source+"\n")
  q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
  if e==nil&&q!=nil{e=emitTypedIR(p,q)}
  if e==nil{t.Fatal("adjacent non-direct or broader Sprintln operation acquired authority")}
 })}
 const stderr="\nλ 7\na b true\n1  2\nraw\xff\x00\n12\nx9!\n"
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-direct-sprintln",func(t *testing.T)string{return source},"",stderr)
}
