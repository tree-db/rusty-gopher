package compiler

import(
 "go/constant"
 "runtime"
 "strings"
 "testing"
)

// The first bounded slice index recovery admits an immutable checked
// global descriptor and its read-only sampled signed index, not an
// arbitrary bounds trap or hidden dynamic Go interface payload.
func TestTypedIRRecoverSliceIndexSource(t *testing.T){
 for _,row:=range []struct{name,source string;qualified bool}{
 {"checked-global-slice",`package main
var samples=make([]byte,10)
func ordinary(){println(recover()==nil)}
func observe(label string){ordinary();first:=recover();println(label,first!=nil,recover()==nil)}
func indexed(i,other int){defer observe("first");defer observe("last");println(other);println(samples[i])}
func main(){indexed(0,9);indexed(123,8);println("continued")}
`,true},
 {"header-reassignment",`package main
var samples=make([]byte,10)
func observe(){println(recover()==nil)}
func indexed(i int){defer observe();samples=make([]byte,10);println(samples[i])}
func main(){indexed(4)}
`,false},
 {"header-alias",`package main
var samples=make([]byte,10)
func observe(){println(recover()==nil)}
func indexed(i int){defer observe();other:=samples;println(other[i])}
func main(){indexed(4)}
`,false},
 {"element-write",`package main
var samples=make([]byte,10)
func observe(){println(recover()==nil)}
func indexed(i int){defer observe();samples[0]=2;println(samples[i])}
func main(){indexed(4)}
`,false},
 {"unsigned-index",`package main
var samples=make([]byte,10)
func observe(){println(recover()==nil)}
func indexed(i uint){defer observe();println(samples[i])}
func main(){indexed(4)}
`,false},
 {"explicit-init",`package main
var samples=make([]byte,10)
func init(){println("startup")}
func observe(){println(recover()==nil)}
func indexed(i int){defer observe();println(samples[i])}
func main(){indexed(4)}
`,false},
 {"deferred-own-trap",`package main
var samples=make([]byte,10)
func observe(i int){println(recover()==nil);println(samples[i])}
func main(){defer observe(4)}
`,false},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=diagnosticCheckedCommand(t,row.source)
   p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
   b,err:=prepareTypedIRReachableFunctions(p);if err!=nil{t.Fatal(err)}
   if err=lowerTypedIRInstances(p,b);err!=nil{t.Fatal(err)}
   inventory,err:=collectTypedIRInterfaceInventory(p,b);if err!=nil{t.Fatal(err)}
   roots,err:=inventory.localRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected local dynamic roots: %v",err)}
   q,err:=inventory.finish();if err!=nil{t.Fatal(err)}
   if _,err=prepareTypedIRStock(q,b);err!=nil{t.Fatal(err)}
   roots,err=q.dynamicMethodRoots();if err!=nil||len(roots)!=0{t.Fatalf("unexpected dynamic roots: %v",err)}
   if err=b.Graph.AddRoots(roots);err!=nil{t.Fatal(err)}
   if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
   if err=q.bindDynamicMethods(b);err!=nil{t.Fatal(err)}
   if err=verifyTypedIR(p);err!=nil{t.Fatal(err)}
   plan:=prepareTypedIRRecover(p,q)
   if (plan!=nil)!=row.qualified{t.Fatalf("different actual checked slice index recovery admission %t",plan!=nil)}
   if !row.qualified{return}
   s:=plan.sliceIndexes
   if s==nil||len(s.sites)!=1||len(s.headerSites)!=1||len(plan.named)!=1||len(plan.namedRegistrations)!=2||
      len(plan.recoverCalls)!=3||len(plan.divisions)!=0||len(plan.literals)!=0{t.Fatal("different exact source-only slice and recovery context roster")}
   for site,old:=range s.sites{
    f:=site.owner
    e:=irRustEmitter{p:p,fn:f,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
    code,handled,err:=e.recoverInstruction(old.instruction)
    if err!=nil||!handled||!strings.Contains(code,"go_recover_index < 0 || go_recover_index >= go_recover_len")||
       !strings.Contains(code,"recover_slice_index_out_of_range(go_recover_index, go_recover_len)")||
       !strings.Contains(code,".index_place(")||!strings.Contains(code,".len()"){t.Fatal("different actual guarded index/ordinary load expression",err)}
    // A verifier-valid substitution of the other same-typed sampled
    // scalar must not acquire authority from the original index span.
    alternate:=IRValueID(0)
    otherSymbol:=IRSymbolID(0)
    for _,i:=range f.Blocks[site.block].Instrs[:site.index]{
       if i.Op==IRLoad&&len(i.Places)==1&&len(i.Results)==1&&i.Results[0]!=old.place.Index&&
          f.Values[i.Results[0]].Type==f.Values[old.place.Index].Type&&f.Places[i.Places[0]].Symbol!=0&&p.Symbols[f.Places[i.Places[0]].Symbol].Name=="other"{alternate=i.Results[0];otherSymbol=f.Places[i.Places[0]].Symbol}
    }
    if alternate==0{t.Fatal("missing independently sampled other scalar")}
    physical:=&f.Places[old.place.ID]
    physical.Index=alternate
    changedErr:=verifyTypedIR(p)
    accepted:=prepareTypedIRRecover(p,q)!=nil
    _,_,atUseErr:=e.recoverInstruction(old.instruction)
    *physical=old.place
    if changedErr!=nil||accepted||atUseErr==nil||prepareTypedIRRecover(p,q)==nil{t.Fatal("changed physical index operand not refused and restored",changedErr)}
    // Keep the original contiguous producer and every use exactly
    // unchanged, but substitute only the sampled storage object. This
    // isolates actual checked identifier identity from SSA geometry.
    indexOp:=f.Blocks[site.block].Instrs[site.index-1]
    if indexOp.Op!=IRLoad||len(indexOp.Places)!=1||otherSymbol==0{t.Fatal("missing exact sampled index source place")}
    indexPlace:=&f.Places[indexOp.Places[0]];originalPlace:=*indexPlace
    if originalPlace.Symbol==otherSymbol||originalPlace.Symbol==0||p.Symbols[originalPlace.Symbol].Name!="i"{t.Fatal("different actual index source object")}
    indexPlace.Symbol=otherSymbol
    changedErr=verifyTypedIR(p);accepted=prepareTypedIRRecover(p,q)!=nil
    _,_,atUseErr=e.recoverInstruction(old.instruction)
    *indexPlace=originalPlace
    if changedErr!=nil||accepted||atUseErr==nil||prepareTypedIRRecover(p,q)==nil{t.Fatal("same type index source object substitution not refused and restored",changedErr)}
    init:=s.makeSite.owner
    makeOp:=init.Blocks[s.makeSite.block].Instrs[s.makeSite.index]
    at:=-1
    for j,i:=range init.Blocks[s.makeSite.block].Instrs[:s.makeSite.index]{
       if i.Op==IRConst&&len(i.Results)==1&&i.Results[0]==makeOp.Inputs[0]{at=j}
    }
    if at<0{t.Fatal("missing actual initializer constant")}
    constantOp:=&init.Blocks[s.makeSite.block].Instrs[at]
    original:=constantOp.Constant;constantOp.Constant=constant.MakeInt64(11)
    changedErr=verifyTypedIR(p);accepted=prepareTypedIRRecover(p,q)!=nil
    _,_,atUseErr=e.recoverInstruction(old.instruction)
    constantOp.Constant=original
    if changedErr!=nil||accepted||atUseErr==nil||prepareTypedIRRecover(p,q)==nil{t.Fatal("changed source-inconsistent initializer constant not refused and restored",changedErr)}
    // Move the complete actual initializer body to a new unreachable
    // block. Source, operands, make/store order and all SSA IDs stay
    // unchanged. The real startup entry still returns normally.
    originalBlocks:=init.Blocks
    start:=init.Entry
    if start==0||int(start)>=len(originalBlocks)||len(originalBlocks)!=2||originalBlocks[start].Term.Kind!=IRReturn||
       len(originalBlocks[start].Term.Inputs)!=0||len(originalBlocks[start].Term.Targets)!=0||
       !typedIRDiagnosticInitializerGuaranteedPair(init,s.makeSite.block,s.makeSite.index,s.storeSite.index){t.Fatal("different actual simple initializer entry custody")}
    shifted:=append([]IRBlock(nil),originalBlocks...)
    unreachable:=originalBlocks[start];unreachable.ID=IRBlockID(len(shifted))
    shifted[start].Instrs=nil
    shifted=append(shifted,unreachable);init.Blocks=shifted
    changedErr=verifyTypedIR(p);accepted=prepareTypedIRRecover(p,q)!=nil
    _,_,atUseErr=e.recoverInstruction(old.instruction)
    entryAccepted:=typedIRDiagnosticInitializerGuaranteedPair(init,unreachable.ID,s.makeSite.index,s.storeSite.index)
    owner:=irRustEmitter{p:p,fn:init};capacity:=newTypedIRSliceDiagnosticCapacityProof(owner)
    commonAccepted:=capacity.globalDescriptor(p.Symbols[s.global],s.typ)
    init.Blocks=originalBlocks
    restored:=newTypedIRSliceDiagnosticCapacityProof(owner).globalDescriptor(p.Symbols[s.global],s.typ)
    if changedErr!=nil||accepted||atUseErr==nil||entryAccepted||commonAccepted||!restored||prepareTypedIRRecover(p,q)==nil{
       t.Fatal("unreachable actual initializer pair not independently refused and restored",changedErr)
    }
   }
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   mapped:=string(p.Compiler.files["src/go/program.rs"])
   if strings.Count(mapped,"recover_slice_index_out_of_range(")!=1||
      !strings.Contains(mapped,"observe_recovery(go_recovery)")||
      string(p.Compiler.files["src/go_recover.rs"])!=typedIRRecoverRuntime||
      !strings.Contains(typedIRRecoverRuntime,"GoLanguagePanicKind::SliceIndexOutOfRange"){
    t.Fatal("different actual source-only private checked slice index recovery counterpart")
   }
  })
 }
}
