package compiler

import (
 "reflect"
 "runtime"
 "testing"
)

// The indexed path must rejoin precisely the existing checked static
// edge and worker-local method/indirect receipts. No program execution
// or performance conclusion is obtained from these source witnesses.
func TestTypedIRIndexedParentMethodEvidence(t *testing.T){
 rows:=[]struct{name,source string;calls int;cross,fallback bool}{
  {"two-distinct-same-block-method-receivers",`package main
type Sum struct{ N int }
func(s Sum) Plus(n int)int{return s.N+n}
func main(){left:=Sum{N:3};right:=Sum{N:9};println(left.Plus(2),right.Plus(5))}
`,2,false,false},
  {"checked-static-edge-crosses-short-circuit-blocks",`package main
type Holder struct{ N int }
func(h Holder) Value(ok bool)int{if ok{return h.N};return 0}
func flag(n int)bool{return n>1}
func main(){h:=Holder{N:8};yes:=flag(3);println(h.Value(yes&&flag(2)))}
`,1,true,false},
  {"lexical-closure-method-uses-original-static-proof",`package main
type Row struct{ N int }
func(r Row) Read(delta int)int{return r.N+delta}
func main(){func(){r:=Row{N:6};println(r.Read(4))}()}
`,1,false,true},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  p:=frozenArrayCheckedPhysicalCommand(t,row.source)
  p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
  b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
  roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic local roots",err)}
  q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
  if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
  roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatal("unexpected dynamic method roots",err)}
  if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
  if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
  if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
  if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
  files:=newTypedIRRecursiveMethodFileIndex(p)
  tested:=0
  var first *typedIRStaticCallableEdge
  for _,f:=range p.Functions{
   index:=newTypedIRStaticCallableIndex(b,f,files)
   for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
    if i.Op!=IRCall||i.Callee==0{continue}
    var ctor IRInstr
    for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{for _,v:=range op.Results{if v==i.Callee{ctor=op}}}}
    if ctor.Op!=IRMethodRef{continue}
    original,err:=typedIRCheckedStaticCallableEdge(b,f,i)
    if err!=nil||original==nil{t.Fatal("actual old static edge absent",err)}
    if (index==nil)!=row.fallback{t.Fatal("exact indexed frame/fallback differs")}
    indexed,err:=typedIRCheckedStaticCallableEdgeWithIndex(b,f,i,index)
    if err!=nil||indexed==nil||!reflect.DeepEqual(original,indexed){t.Fatal("indexed static checked edge differs",err)}
    if (original.constructorBlock!=original.callBlock)!=row.cross||original.callBlock!=block.ID||original.callIndex!=j{t.Fatal("actual checked cross/same-block source shape differs")}
    if index!=nil{
     oldTarget,oldSig,err:=typedIRWorkerLocalMethod(b,f,ctor);if err!=nil{t.Fatal(err)}
     newTarget,newSig,err:=typedIRWorkerLocalMethodWithLookups(b,f,ctor,index.base.sourceLookup,index.base.resultLookup)
     if err!=nil||newTarget!=oldTarget||!typedIRMethodSiteIdentical(newSig,oldSig){t.Fatal("indexed frozen method receipt differs",err)}
     oldCall,err:=typedIRWorkerLocalIndirect(b,f,i);if err!=nil{t.Fatal(err)}
     newCall,err:=typedIRWorkerLocalIndirectWithLookups(b,f,i,index.base.sourceLookup,index.producer)
     if err!=nil||!typedIRMethodSiteIdentical(newCall,oldCall){t.Fatal("indexed checked indirect receipt differs",err)}
    }
    if first==nil{first=original}
    tested++
   }}
  }
  if tested!=row.calls||first==nil{t.Fatal("actual method-call census differs",tested)}
  cache:=&typedIRRegionMethodEvidence{}
  edges,targets,ok:=cache.resolve(b)
  if ok!=(!row.cross&&!row.fallback){t.Fatal("region immediate/fallback effect scope changed",ok)}
  if ok{
   again,againTargets,second:=cache.resolve(b)
   if !second||!reflect.DeepEqual(edges,again)||!reflect.DeepEqual(targets,againTargets)||len(edges)!=2*row.calls{
    t.Fatal("one transaction changed exact method effect evidence")
   }
  }
  if row.cross||row.fallback{return}
  // Deliberately malformed additional physical use of the actual sampled
  // callable; build a NEW index after mutation, not a stale transaction.
  // Restore before verification. Neither source command nor Rust runs.
  f:=first.caller
  block:=&f.Blocks[first.callBlock]
  call:=block.Instrs[first.callIndex]
  original:=block.Instrs
  block.Instrs=append(append([]IRInstr(nil),original...),call)
  changed:=newTypedIRStaticCallableIndex(b,f,newTypedIRRecursiveMethodFileIndex(p))
  if changed==nil{block.Instrs=original;t.Fatal("malformed extra-use control did not exercise indexed proof")}
  _,oldErr:=typedIRCheckedStaticCallableEdge(b,f,call)
  _,newErr:=typedIRCheckedStaticCallableEdgeWithIndex(b,f,call,changed)
  _,_,accepted:=typedIRRegionImmediateMethods(b)
  block.Instrs=original
  if oldErr==nil||newErr==nil||accepted{t.Fatal("additional actual callable use passed old/indexed/region boundary")}
  if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
 })}
}
