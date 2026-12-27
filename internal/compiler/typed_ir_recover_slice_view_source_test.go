package compiler

import(
 "runtime"
 "strings"
 "testing"
)

// The ordinary descriptor supplies actual length and capacity. Only
// the exact direct checked two-index view followed by canonical len/cap
// is observed. No escaping slice, arbitrary trap or dynamic payload.
func TestTypedIRRecoverSliceViewSource(t *testing.T){
 const prefix=`package main
var samples=make([]byte,3,5)
func ordinary(){println(recover()==nil)}
func observe(label string){ordinary();first:=recover();println(label,first!=nil,recover()==nil)}
`
 for _,row:=range []struct{name,source string;qualified bool}{
 {"checked-capacity-and-omissions",prefix+`func sliced(lo,hi,other int){
 defer observe("first");defer observe("last")
 println(other);println(len(samples[lo:hi]));println(cap(samples[:hi]));println(len(samples[lo:]));println(cap(samples[:]))
}
func main(){sliced(0,4,9);sliced(-1,3,8);println("continued")}
`,true},
 {"full-slice",prefix+`func sliced(lo,hi,max int){defer observe("last");println(len(samples[lo:hi:max]))}
func main(){sliced(0,1,2)}
`,false},
 {"escaping-header-local",prefix+`func sliced(hi int){defer observe("last");other:=samples[:hi];println(len(other))}
func main(){sliced(4)}
`,false},
 {"nested-view",prefix+`func sliced(hi int){defer observe("last");println(len(samples[:hi][:hi]))}
func main(){sliced(4)}
`,false},
 {"unsigned-bound",prefix+`func sliced(hi uint){defer observe("last");println(len(samples[:hi]))}
func main(){sliced(4)}
`,false},
 {"computed-bound",prefix+`func sliced(hi int){defer observe("last");println(len(samples[:hi+1]))}
func main(){sliced(4)}
`,false},
 {"unscoped-header-observation",prefix+`func sliced(hi int){defer observe("last");println(cap(samples));println(len(samples[:hi]))}
func main(){sliced(4)}
`,false},
 {"mixed-index-view",prefix+`func sliced(hi int){defer observe("last");println(samples[0]);println(len(samples[:hi]))}
func main(){sliced(4)}
`,false},
 {"deferred-own-trap",prefix+`func trap(hi int){println(recover()==nil);println(len(samples[:hi]))}
func main(){defer trap(4)}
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
   if (plan!=nil)!=row.qualified{t.Fatalf("different actual checked slice view recovery admission %t",plan!=nil)}
   if !row.qualified{return}
   s:=plan.sliceIndexes
   if s==nil||len(s.sites)!=0||len(s.views)!=4||len(s.observations)!=4||len(s.headerSites)!=4||
      len(plan.named)!=1||len(plan.namedRegistrations)!=2||len(plan.recoverCalls)!=3{
    t.Fatal("different exact checked descriptor-view and recovery roster")
   }
   makeOp:=s.makeSite.owner.Blocks[s.makeSite.block].Instrs[s.makeSite.index]
   if len(makeOp.Inputs)!=2{t.Fatal("missing actual independently checked length+capacity initializer")}
   masks:=map[uint8]int{}
   for site,old:=range s.views{
    masks[old.BoundMask]++
    f:=site.owner;e:=irRustEmitter{p:p,fn:f,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
    code,handled,err:=e.recoverInstruction(old)
    if err!=nil||!handled||!strings.HasSuffix(code,"\n")||strings.HasSuffix(code,"\\n")||!strings.Contains(code,"go_recover_high < 0 || go_recover_high > go_recover_cap")||
       !strings.Contains(code,"go_recover_low < 0 || go_recover_low > go_recover_high")||
       !strings.Contains(code,"recover_slice_high_out_of_range(go_recover_high, go_recover_cap)")||
       !strings.Contains(code,"recover_slice_low_out_of_range(go_recover_low, go_recover_high)")||
       !strings.Contains(code,".view(")||!strings.Contains(code,".cap()")||
       (old.BoundMask&2==0)!=strings.Contains(code,".len()"){
      t.Fatal("different actual guarded view and ordinary descriptor expression",err,code)
    }
    if old.BoundMask!=3{continue}
    physical:=&f.Blocks[site.block].Instrs[site.index];saved:=*physical
    // Both actual bound operands remain structurally valid and their
    // source position/use census unchanged, but low and high are not
    // interchangeable under the exact checked original source.
    physical.Inputs=[]IRValueID{saved.Inputs[0],saved.Inputs[2],saved.Inputs[1]}
    changedErr:=verifyTypedIR(p);accepted:=prepareTypedIRRecover(p,q)!=nil
    _,_,atUseErr:=e.recoverInstruction(*physical)
    *physical=saved
    if changedErr!=nil||accepted||atUseErr==nil||prepareTypedIRRecover(p,q)==nil{
       t.Fatal("swapped source bounds not independently refused and restored",changedErr)
    }
    // Keep the original physical consumption and source spans; only
    // change the checked storage identity of the sampled low bound.
    low:=f.Blocks[site.block].Instrs[site.index-2]
    high:=f.Blocks[site.block].Instrs[site.index-1]
    if low.Op!=IRLoad||high.Op!=IRLoad||len(low.Places)!=1||len(high.Places)!=1{t.Fatal("missing actual sampled low/high source storage")}
    lp:=&f.Places[low.Places[0]];oldPlace:=*lp
    hp:=f.Places[high.Places[0]]
    if oldPlace.Symbol==hp.Symbol||oldPlace.Type!=hp.Type{t.Fatal("missing distinct same-typed actual bound objects")}
    lp.Symbol=hp.Symbol
    changedErr=verifyTypedIR(p);accepted=prepareTypedIRRecover(p,q)!=nil
    _,_,atUseErr=e.recoverInstruction(saved)
    *lp=oldPlace
    if changedErr!=nil||accepted||atUseErr==nil||prepareTypedIRRecover(p,q)==nil{
       t.Fatal("same-typed source bound place substitution not refused and restored",changedErr)
    }
   }
   for _,mask:=range []uint8{0,1,2,3}{if masks[mask]!=1{t.Fatal("missing exact checked source omissions",mask)}}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal(err)}
   mapped:=string(p.Compiler.files["src/go/program.rs"])
   if strings.Count(mapped,"recover_slice_high_out_of_range(")!=4||strings.Count(mapped,"recover_slice_low_out_of_range(")!=4||
      !strings.Contains(mapped,"observe_recovery(go_recovery)")||string(p.Compiler.files["src/go_recover.rs"])!=typedIRRecoverRuntime{
    t.Fatal("different actual emitted bounded two-index view source counterpart")
   }
  })
 }
}
