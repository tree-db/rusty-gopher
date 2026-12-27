package compiler

import(
 "go/constant"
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
     }else if len(plan.sliceIndexes.sites)!=0||len(plan.sliceIndexes.views)!=1||len(plan.sliceIndexes.observations)!=1{t.Fatal("different exact checked view-only recovery receipt")}
     // A source-consistent IR initializer constant is mandatory even when
     // the changed value has the same physical type and remains valid IR.
     f:=composed.frame
     old:=f.Blocks[f.Entry].Instrs[0]
     changed:=old;changed.Constant=constant.MakeInt64(2)
     f.Blocks[f.Entry].Instrs[0]=changed
     if verifyTypedIR(p)!=nil{t.Fatal("same-type actual initializer mutant not ordinary verifier-valid")}
     if composed.matches(p,q)||typedIRPrepareRecoverComposedInit(p,q)!=nil{t.Fatal("source-inconsistent same-type initializer accepted")}
     f.Blocks[f.Entry].Instrs[0]=old
     if !composed.matches(p,q){t.Fatal("restored exact initializer and provider no longer admitted")}
   })
 }
}
