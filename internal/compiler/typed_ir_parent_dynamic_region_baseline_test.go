package compiler

import (
 "go/ast"
 "go/types"
 "runtime"
 "strings"
 "testing"
)

// Build the actual ordinary checked source and interface-demand graph
// exactly to its finite fixed point. This test does not run a Go command
// or build/run generated Rust; the current emitter refusal is the measured
// starting point of a new generic parent dynamic-effect scope.
func typedIRCheckedParentDynamicRegionCommand(t *testing.T,source string)(*IRProgram,*typedIRInstanceBindings,*typedIRInterfacePlanner){
 t.Helper()
 p:=frozenArrayCheckedPhysicalCommand(t,source)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
 for attempt:=0;attempt<16;attempt++{
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil{t.Fatal(err)}
  ni,nc:=len(b.Graph.Instances()),len(b.Graph.Closures())
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if len(b.Graph.Instances())!=ni||len(b.Graph.Closures())!=nc{
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   continue
  }
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil{t.Fatal(err)}
  ni,nc=len(b.Graph.Instances()),len(b.Graph.Closures())
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if len(b.Graph.Instances())!=ni||len(b.Graph.Closures())!=nc{continue}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  return p,b,q
 }
 t.Fatal("actual dynamic source graph did not converge")
 return nil,nil,nil
}

func TestTypedIRParentDynamicRegionBaseline(t *testing.T){
 rows:=[]struct{name,source string;named []string;top,nilTag bool}{
  {"chooser-two-private-reference-bearing-value-strategies",`package main
type Measure interface{ Eval(int)int }
type Table struct{ Values map[int]int }
func(t Table) Eval(k int)int{t.Values[k]++;return t.Values[k]}
type Window struct{ Values []int }
func(w Window) Eval(k int)int{w.Values[1]+=k;return w.Values[1]}
func choose(flag bool)Measure{if flag{return Table{Values:map[int]int{2:7}}};return Window{Values:[]int{1,9}}}
func worker(out chan any){out<-int16(2)}
func main(){out:=make(chan any,1);go worker(out);k:=int((<-out).(int16));println(choose(k>0).Eval(k))}
`,[]string{"Table","Window"},false,false},
  {"unknown-actual-shared-received-header",`package main
type Measure interface{ Eval(int)int }
type Mark int
func(m Mark) Eval(k int)int{return int(m)+k}
func worker(out chan any){out<-Mark(7)}
func main(){out:=make(chan any,1);go worker(out);received:=<-out;m,ok:=received.(Measure);if ok{println(m.Eval(2))}}
`,[]string{"Mark"},true,true},
  {"finite-chooser-includes-nil-header",`package main
type Measure interface{ Eval(int)int }
type Scale int
func(s Scale) Eval(k int)int{return int(s)*k}
func choose(flag bool)Measure{if flag{return Scale(5)};return nil}
func worker(out chan any){out<-int16(3)}
func main(){out:=make(chan any,1);go worker(out);k:=int((<-out).(int16));println(choose(k>0).Eval(k))}
`,[]string{"Scale"},false,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p,b,q:=typedIRCheckedParentDynamicRegionCommand(t,row.source)
  src:=p.SourcePackage(1);if src==nil||src.Type==nil||src.Info==nil{t.Fatal("missing actual checked package")}
  entry:=p.Function(p.Entry)
  var key typedIRMethodID
  calls,spawns:=0,0
  var call IRInstr
  for _,block:=range entry.Blocks[1:]{for _,i:=range block.Instrs{
   if i.Op==IRGo{spawns++}
   if i.Op!=IRCallInterface{continue}
   calls++;call=i
   if i.Receiver!=IRReceiverInterface||i.Callee!=0||len(i.Inputs)!=2||len(i.Results)!=1||len(i.FieldPath)!=0{t.Fatal("unproved actual interface call shape")}
   expr,owner,_,ok:=typedIRWorkerLocalSource(b,entry,i.Span,func(e ast.Expr)bool{_,ok:=e.(*ast.CallExpr);return ok})
   if !ok||owner!=src{t.Fatal("actual interface call source missing")}
   c:=expr.(*ast.CallExpr);sel,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr)
   if !ok{t.Fatal("actual direct selector missing")}
   checked:=src.Info.Selections[sel]
   if checked==nil||checked.Kind()!=types.MethodVal{t.Fatal("actual checked interface selector missing")}
   ref,ok:=b.Graph.Resolve(entry.Instance,c.Fun)
   if !ok||!ref.DynamicInterface||ref.Selection!=checked||len(ref.ReceiverPath)!=0{t.Fatal("actual interface callable descriptor differs")}
   receiver,e:=irInterfaceValueType(p,entry,i.Inputs[0]);if e!=nil||!types.Identical(receiver,src.Info.TypeOf(sel.X)){t.Fatal("actual receiver SSA type differs",e)}
   method,e:=irInterfaceMethodObject(p,i.Symbol);if e!=nil||method==nil||method!=ref.Origin{t.Fatal("actual selected method differs",e)}
   sig:=typedIRSignatureWithoutReceiver(checked.Type())
   for _,m:=range q.methods{
    if m.IDName==types.Id(method.Pkg(),method.Name())&&types.Identical(m.Signature,sig){
     if key!=0{t.Fatal("duplicate exact demanded key")};key=m.ID
    }
   }
  }}
  if calls!=1||spawns!=1||key==0||!q.demanded[key]{t.Fatal("actual selected call, worker or demanded key missing")}
  countDemand:=0;for _,v:=range q.demanded{if v{countDemand++}}
  if countDemand!=1{t.Fatal("unexpected actual demanded method roster",countDemand)}
  expected:=map[string]bool{};for _,name:=range row.named{expected[name]=true}
  descriptor:=map[IRTypeID]string{};targets:=map[string]bool{}
  for _,d:=range q.dynamic{
   if d==nil||!q.boxed[d.ID]{continue}
   for _,m:=range d.Methods{
    if m.ID!=key{continue}
    n,ok:=types.Unalias(d.Go).(*types.Named)
    if !ok||n.Obj()==nil||!expected[n.Obj().Name()]||targets[n.Obj().Name()]{t.Fatal("unexpected actual concrete dynamic receiver")}
    name:=n.Obj().Name()
    if m.Selection==nil||len(m.Index)!=1||!types.Identical(m.Receiver,d.Go)||!types.Identical(m.Selection.Recv(),d.Go){t.Fatal("not an exact direct concrete value receiver",name)}
    f:=p.Function(q.methodSymbols[m.Selection])
    if f==nil||f.Receiver==0||f.Package!=entry.Package||!typedIRStaticCallableFamilyBody(b,f)||
       !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,p.Symbols[f.Receiver].Type),d.Go){t.Fatal("missing actual lowered method target",name)}
    targets[name]=true;descriptor[d.ID]=name
   }
  }
  if len(targets)!=len(expected){t.Fatal("actual complete demanded concrete target count differs",len(targets))}
  o:=prepareTypedIRParentDynamicOrigins(p,q)
  if o==nil{t.Fatal("actual checked dynamic origin graph missing")}
  receiverNode:=o.node(entry,call.Inputs[0]);origin:=o.rows[receiverNode]
  if origin==nil||origin.top!=row.top{t.Fatal("actual receiver origin top differs",origin)}
  possible:=o.possible(receiverNode)
  if possible==nil||possible[0]!=row.nilTag{t.Fatal("actual receiver nil origin differs",possible)}
  got:=map[string]bool{};for id:=range possible{if id!=0{
   name:=descriptor[id];if !expected[name]{t.Fatal("noncandidate actual dynamic tag",id)}
   got[name]=true
  }}
  if len(got)!=len(expected){t.Fatal("actual receiver possible-tag count differs",got)}
  if r:=prepareTypedIRParentRegion(p,q,true);r!=nil{t.Fatal("baseline changed: ordinary dynamic demand already admitted")}
  plan,e:=prepareTypedIRSharedPointers(p,q)
  if e==nil||plan!=nil||!strings.Contains(e.Error(),"shared pointer worker requires closed ordinary generated storage"){t.Fatalf("baseline not a precise current mixed-carrier refusal: %v",e)}
  if e=emitTypedIR(p,q);e==nil||!strings.Contains(e.Error(),"shared pointer worker requires closed ordinary generated storage"){t.Fatalf("baseline unexpected emission result: %v",e)}
 })}
}
