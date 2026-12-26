package compiler

import ("go/types";"runtime";"strings";"testing")

func TestTypedIRParentBlankAndStartupOrder(t *testing.T){
 rows:=[]struct{name,source string;typeOnly bool}{
  {"type-only-blank-keeps-independent-global-header",`package main
type Shade uint16
var seed Shade=12
var stored any=seed
var _ struct{Never map[int][]int}
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);var copied any=stored;v,ok:=copied.(Shade);println(ok,v==Shade(12),(<-c).(Shade))}
`,true},
  {"noncommutative-blank-rhs-before-explicit-init",`package main
type Token interface{Tag()}
type Stamp uint16
func(Stamp)Tag(){}
var seed uint16=13
var base Stamp=7
var tag Token=base
var state uint16=2
var _=record()
func record()uint16{state=state*3+1;return state}
func init(){state=state*5+4}
func result(n uint16)uint16{var v any=tag;x,ok:=v.(Stamp);if !ok{return 0};if tag!=Stamp(n){return 0};return state+uint16(base)*2+uint16(x)}
func worker(c chan any){c<-seed}
func main(){c:=make(chan any,1);go worker(c);println(result(7),(<-c).(uint16))}
`,false},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected callable root",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("membership is not invocation",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  pkg:=&p.Packages[1]
  var blank,seed IRSymbolID
  for _,id:=range pkg.Globals{v,ok:=p.Symbols[id].Object.(*types.Var);if !ok{t.Fatal("missing checked package variable")}
   if v.Name()=="_"{if blank!=0{t.Fatal("duplicate blank fixture root")};blank=id}
   if v.Name()=="seed"{seed=id}
  }
  if blank==0||seed==0{t.Fatal("actual package roots missing")}
  noStorage,ok:=typedIRTypeOnlyPackageBlanks(p,pkg,p.SourcePackage(1))
  if !ok||noStorage[blank]!=row.typeOnly{t.Fatal("type-only blank classification disagrees with actual initializer")}
  if row.typeOnly{
   // A malformed actual physical reference cannot inherit the blank
   // exception. Restore the clone before ordinary verification/emission.
   entry:=p.Function(p.Entry);found:=false
   for j:=1;j<len(entry.Places);j++{if entry.Places[j].Kind!=IRPlaceSymbol{continue}
    before:=entry.Places[j];entry.Places[j].Symbol=blank
    _,valid:=typedIRTypeOnlyPackageBlanks(p,pkg,p.SourcePackage(1));entry.Places[j]=before
    if valid{t.Fatal("type-only blank with physical storage reference passed")}
    found=true;break
   }
   if !found{t.Fatal("missing actual physical place mutation fixture")}
  }
  plan,err:=prepareTypedIRSharedPointers(p,q)
  if err!=nil||plan==nil||plan.workerGlobals==nil||!plan.workerGlobals.allows(seed)||plan.workerGlobals.allows(blank)||!plan.blankGlobal(blank){t.Fatalf("different blank/global ownership: %v",err)}
  if row.typeOnly{
   h:=plan.headers();if h==nil||h.global==nil||!h.blankGlobal(blank)||len(h.global.globals)!=1{t.Fatal("independent actual package header lost")}
  }else{
   if !plan.parentCalls.blankGlobal(blank)||!plan.parentCalls.owns(p.Function(pkg.InitFunction))||len(pkg.InitFuncs)!=1{t.Fatal("initialized blank RHS/explicit init owner not certified")}
  }
  if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
  em:=irRustEmitter{p:p};rs:=string(p.Compiler.files["src/go/program.rs"])
  if strings.Contains(rs,"pub static "+em.unqualified(blank)+":"){t.Fatal("blank declaration acquired Rust storage")}
  if !row.typeOnly{
   // The actual checked blank RHS must still execute as part of the
   // synthetic package initializer, before explicit init and main.
   src:=p.SourcePackage(1)
   recordObj,ok:=src.Type.Scope().Lookup("record").(*types.Func)
   if !ok{t.Fatal("missing actual startup RHS function")}
   var record IRSymbolID
   for _,f:=range p.Functions{if p.Symbols[f.Symbol].Object==recordObj{
    if record!=0{t.Fatal("duplicate actual startup RHS function")};record=f.Symbol
   }}
   if record==0{t.Fatal("actual retained startup RHS function not lowered")}
   var rhs IRSpan
   matched:=0
   for _,init:=range src.Info.InitOrder{if len(init.Lhs)==1&&init.Lhs[0]==p.Symbols[blank].Object{rhs=p.SpanNode(init.Rhs);matched++}}
   if matched!=1{t.Fatal("actual checked blank initializer RHS missing")}
   calls:=0
   init:=p.Function(pkg.InitFunction)
   for _,block:=range init.Blocks[1:]{for _,i:=range block.Instrs{
    if i.Op==IRCall&&i.Symbol==record&&i.Callee==0&&len(i.Inputs)==0&&i.Span==rhs{calls++}
   }}
   if calls!=1{t.Fatal("actual blank RHS call missing from synthetic initializer")}
   marker:="pub fn "+em.unqualified(init.Symbol)+"("
   start:=strings.Index(rs,marker)
   if start<0{t.Fatal("missing emitted synthetic initializer")}
   body:=rs[start+len(marker):]
   if next:=strings.Index(body,"\npub fn ");next>=0{body=body[:next]}
   if strings.Count(body,em.symbol(record)+"()")!=1{t.Fatal("actual blank RHS call did not emit once inside synthetic initializer")}
   root:=string(p.Compiler.files["src/main.rs"])
   first,second,last:="    "+em.symbol(pkg.InitFunction)+"();\n","    "+em.symbol(pkg.InitFuncs[0])+"();\n","    "+em.symbol(p.Entry)+"();\n"
   want:=first+second+last
   if !strings.Contains(root,want)||strings.Count(root,first)!=1||strings.Count(root,second)!=1||strings.Count(root,last)!=1{t.Fatal("emitted package initialization order is not synthetic, explicit init, main")}
  }
  if row.typeOnly&&strings.Contains(string(p.Compiler.files["src/go_memory_types.rs"]),"struct "+em.memoryRecordName(p.Symbols[blank].Type)+" "){t.Fatal("type-only blank became a physical layout root")}
 })}
}
