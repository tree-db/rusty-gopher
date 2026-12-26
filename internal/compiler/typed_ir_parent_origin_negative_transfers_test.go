package compiler

import("go/token";"go/types";"runtime";"testing")

func TestTypedIRParentOriginNegativeTransfers(t *testing.T){
 rows:=[]struct{name,source string;assertion bool}{
 {"incomparable-tag-survives-checked-formal-return",`package main
func echo(v any)any{return v}
func answer(n int)int{var a any=[]int{n};got:=echo(a);var other any=[]int{n+1};if n<0{if got==other{return 1}};return n}
func worker(c chan any){c<-uint16(5)}
func main(){c:=make(chan any,1);go worker(c);println(answer(7),(<-c).(uint16))}
`,false},
 {"incomparable-nominal-tag-survives-interface-assertion",`package main
type Marker interface{Mark()}
type Stream []int
func(Stream)Mark(){}
func answer(n int)int{var a any=Stream{n};m,ok:=a.(Marker);var other Marker=Stream{n+1};if n<0{if ok{if m==other{return 1}}};return n}
func worker(c chan any){c<-uint8(4)}
func main(){c:=make(chan any,1);go worker(c);println(answer(8),(<-c).(uint8))}
`,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected local callable roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("membership is not invocation",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  pkg:=p.SourcePackage(1);obj,ok:=pkg.Type.Scope().Lookup("answer").(*types.Func);if !ok{t.Fatal("missing checked answer")}
  var fn *IRFunction
  for _,f:=range p.Functions{if p.Symbols[f.Symbol].Object==obj{if fn!=nil{t.Fatal("duplicate actual function")};fn=f}}
  if fn==nil{t.Fatal("missing actual function")}
  o:=prepareTypedIRParentDynamicOrigins(p,q);if o==nil{t.Fatal("missing complete checked origin graph")}
  var want types.Type=types.NewSlice(types.Typ[types.Int])
  if row.assertion{
   named,ok:=pkg.Type.Scope().Lookup("Stream").(*types.TypeName);if !ok{t.Fatal("missing actual named slice")}
   want=named.Type()
  }
  var wantTag IRTypeID
  for id,d:=range o.boxed{if d!=nil&&types.Identical(d.Go,want){if wantTag!=0{t.Fatal("duplicate actual boxed tag")};wantTag=id}}
  if wantTag==0{t.Fatal("expected incomparable tag absent from checked inventory")}
  // The intersection alone is not enough: an unknown left row could
  // intersect the known right row in exactly this tag. Prove the actual
  // transfer result and comparison-left use remain finite and precise.
  known:=func(v IRValueID)bool{
   actual:=o.rows[o.node(fn,v)]
   if actual==nil||actual.top||!actual.tags[wantTag]{return false}
   for id,set:=range actual.tags{if set&&id!=0&&id!=wantTag{return false}}
   return true
  }
  foundTransfer,foundEq:=false,false
  for _,block:=range fn.Blocks[1:]{for _,i:=range block.Instrs{
   if row.assertion&&i.Op==IRTypeAssert&&len(i.Results)==2{
    x,e:=irInterfaceValueType(p,fn,i.Results[0]);if e==nil{if a,ok:=typedIRRuntimeInterface(x);ok&&a.NumMethods()==1{
     if foundTransfer||!known(i.Results[0]){t.Fatal("actual assertion result lost precise incomparable origin")};foundTransfer=true
    }}
   }
   if !row.assertion&&i.Op==IRCall{
    if called,ok:=typedIRParentDirectTarget(b,fn,i);ok{
     if source,ok:=p.Symbols[called.Symbol].Object.(*types.Func);ok&&source.Name()=="echo"{
      if foundTransfer||len(i.Results)!=1||!known(i.Results[0]){t.Fatal("actual call result lost precise incomparable origin")};foundTransfer=true
     }
    }
   }
   if i.Op!=IRBinary||i.Token!=token.EQL||len(i.Inputs)!=2{continue}
   if foundEq||!known(i.Inputs[0])||!known(i.Inputs[1]){t.Fatal("actual comparison operand lost precise incomparable origin")}
   common,ok:=o.common(fn,i)
   if !ok||len(common)!=1||!types.Identical(common[0],want)||types.Comparable(common[0]){t.Fatal("same actual incomparable type vanished through transfer")}
   foundEq=true
  }}
  if !foundTransfer||!foundEq{t.Fatal("different actual checked transfer/comparison")}
  if typedIRParentEqualityProof(p,q,fn){t.Fatal("same incomparable tag incorrectly granted ordinary equality")}
  if shared,err:=prepareTypedIRSharedPointers(p,q);err==nil||shared!=nil{t.Fatal("same incomparable tag ignored by actual shared pointer planning")}
  if err=emitTypedIR(p,q);err==nil{t.Fatal("unsupported actual dynamic comparison emitted")}
 })}
}
