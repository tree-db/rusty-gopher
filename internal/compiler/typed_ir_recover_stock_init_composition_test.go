package compiler

import(
 "go/constant"
 "strings"
 "testing"
)

func TestTypedIRRecoverStockAndDescriptorInitializerComposition(t *testing.T){
 prefix:=`package main
import "strings"
func observed(s string){first:=recover();println(strings.Index(s,"x"),first!=nil,recover()==nil)}
`
 for _,tc:=range []struct{name,body string;admit bool}{
   {"index",`var data=make([]byte,3)
func guarded(i int){defer observed("xx");println(data[i])}
func main(){guarded(1);guarded(10);println(strings.Index("y","x"))}
`,true},
   {"view",`var data=make([]byte,3,5)
func guarded(lo,hi int){defer observed("xx");println(len(data[lo:hi]))}
func main(){guarded(0,4);guarded(-1,3);println(strings.Index("y","x"))}
`,true},
   {"extra_startup_effect",`var data=make([]byte,3)
func init(){println("extra")}
func guarded(i int){defer observed("xx");println(data[i])}
func main(){guarded(4);println(strings.Index("y","x"))}
`,false},
   {"extra_zero_global",`var data=make([]byte,3)
var n int
func guarded(i int){defer observed("xx");println(data[i],n)}
func main(){guarded(4);println(strings.Index("y","x"))}
`,false},
   {"extra_initializer",`var data=make([]byte,3)
var n=4
func guarded(i int){defer observed("xx");println(data[i],n)}
func main(){guarded(4);println(strings.Index("y","x"))}
`,false},
   {"mixed_observations",`var data=make([]byte,3)
func guarded(i int){defer observed("xx");println(data[i],len(data[:i]))}
func main(){guarded(4);println(strings.Index("y","x"))}
`,true},
   {"mixed_three_argument",`var data=make([]byte,3,5)
func guarded(i int){defer observed("xx");println(data[i],len(data[:i]))}
func main(){guarded(4);println(strings.Index("y","x"))}
`,false},
   {"direct_descriptor_print",`var data=make([]byte,3)
func guarded(i int){defer observed("xx");println(data[i],data)}
func main(){guarded(4);println(strings.Index("y","x"))}
`,false},
 }{
   t.Run(tc.name,func(t *testing.T){
     p:=typedIRStringIndexTestProgram(t,prefix+tc.body)
     q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
     if err!=nil||q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatalf("different verified ordinary stock graph: %v",err)}
     if _,ok:=typedIRRecoverIndexSites(p,q);ok{t.Fatal("default stock-only recovery admitted nonempty initializer")}
     if _,ok:=typedIRRecoverSliceIndexes(p);ok{t.Fatal("default descriptor-only recovery admitted stock import")}
     composed:=typedIRPrepareRecoverComposedInit(p,q)
     plan:=prepareTypedIRRecover(p,q)
     if !tc.admit{
       if plan!=nil{t.Fatal("combined recovery unexpectedly admitted adjacent unsupported shape")}
       return
     }
     if composed==nil||!composed.matches(p,q)||plan==nil||plan.combinedInit==nil||plan.sliceIndexes==nil||
        !plan.combinedInit.matches(p,q)||plan.sliceIndexes.combinedInit!=plan.combinedInit||plan.sliceIndexes.global!=composed.global{
       t.Fatal("actual verified combined initializer/stock/recovery proof refused")
     }
     sites,ok:=typedIRRecoverIndexSitesWithInit(p,q,composed)
     if !ok||len(sites)!=2{t.Fatal("different exact checked stock invocation roster")}
     if tc.name=="index"{
       if len(plan.sliceIndexes.sites)!=1||len(plan.sliceIndexes.views)!=0{t.Fatal("different exact checked index-only recovery receipt")}
     }else if tc.name=="view"{
       if len(plan.sliceIndexes.sites)!=0||len(plan.sliceIndexes.views)!=1||len(plan.sliceIndexes.observations)!=1{t.Fatal("different exact checked view-only recovery receipt")}
     }else{
       if tc.name!="mixed_observations"||len(plan.sliceIndexes.sites)!=1||len(plan.sliceIndexes.views)!=1||len(plan.sliceIndexes.observations)!=1||
          len(plan.sliceIndexes.headerSites)!=2{t.Fatal("different exact checked mixed descriptor receipt")}
       var indexSite,viewSite typedIRRecoverSite
       var indexed IRPlace
       for k,row:=range plan.sliceIndexes.sites{indexSite=k;indexed=row.place}
       for k:=range plan.sliceIndexes.views{viewSite=k}
       if indexSite.owner==nil||viewSite.owner!=indexSite.owner||viewSite.block!=indexSite.block||indexSite.index>=viewSite.index||
          indexed.Base==0{t.Fatal("different sampled index-before-view source order")}
       f:=viewSite.owner;physical:=&f.Blocks[viewSite.block].Instrs[viewSite.index];old:=*physical
       if len(old.Inputs)!=2||old.Inputs[0]==indexed.Base||f.Values[old.Inputs[0]].Type!=f.Values[indexed.Base].Type{
         t.Fatal("missing distinct actual same-type descriptor samples")}
       // The earlier same-typed sampled header dominates the view and
       // is a valid ordinary SSA value, but it is not the actual checked
       // second source occurrence; it also breaks the unique-use census.
       physical.Inputs=[]IRValueID{indexed.Base,old.Inputs[1]}
       changedErr:=verifyTypedIR(p)
       fresh:=prepareTypedIRRecover(p,q)
       emitter:=irRustEmitter{p:p,fn:f,interfaces:q,recoverPlan:plan,block:viewSite.block,instructionIndex:viewSite.index}
       _,_,atUseErr:=emitter.recoverInstruction(*physical)
       *physical=old
       if changedErr!=nil||fresh!=nil||atUseErr==nil||prepareTypedIRRecover(p,q)==nil{
         t.Fatal("same-typed ordinary mixed descriptor sample substitution not refused/restored",changedErr)}
     }
     // A source-consistent IR initializer constant is mandatory even when
     // the changed value has the same physical type and remains valid IR.
     // The already prepared plan must also refuse the actual emitter
     // dispatcher, before handling a real checked recovery operation.
     selected:=typedIRRecoverSite{};marker:=""
     for k:=range plan.sliceIndexes.sites{selected=k;marker="recover_slice_index_out_of_range"}
     if selected.owner==nil{for k:=range plan.sliceIndexes.views{selected=k;marker="recover_slice_high_out_of_range"}}
     if selected.owner==nil{t.Fatal("missing actual recovery lowering site")}
     emitter:=irRustEmitter{p:p,fn:selected.owner,interfaces:q,recoverPlan:plan,block:selected.block,instructionIndex:selected.index}
     physical:=selected.owner.Blocks[selected.block].Instrs[selected.index]
     f:=composed.frame
     old:=f.Blocks[f.Entry].Instrs[0]
     changed:=old;changed.Constant=constant.MakeInt64(2)
     f.Blocks[f.Entry].Instrs[0]=changed
     if verifyTypedIR(p)!=nil{t.Fatal("same-type actual initializer mutant not ordinary verifier-valid")}
     if composed.matches(p,q)||typedIRPrepareRecoverComposedInit(p,q)!=nil{t.Fatal("source-inconsistent same-type initializer accepted")}
     stale,handled,err:=emitter.recoverInstruction(physical)
     if err==nil||!handled||stale!=""{t.Fatal("actual stale recovery emitter site was not refused")}
     f.Blocks[f.Entry].Instrs[0]=old
     if !composed.matches(p,q){t.Fatal("restored exact initializer and provider no longer admitted")}
     restored,handled,err:=emitter.recoverInstruction(physical)
     if err!=nil||!handled||!strings.Contains(restored,marker){t.Fatalf("restored checked recovery site did not emit: %v %s",err,restored)}
   })
 }
}
