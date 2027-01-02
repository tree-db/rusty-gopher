package compiler

import("bytes";"strings";"testing")

// Source-only adaptation of the existing ordinary Sort interface trace
// input. Equal keys retain IDs and both pointer/slice aliases have actual
// Less/Swap effects. The only source change is the selected ordinary API.
// No native or linked runtime is invoked by either focus test.
func TestTypedIRStockStableInterfaceActualSource(t *testing.T){
 typedIRSortStringsRequiredProfile(t)
 source:=strings.ReplaceAll(typedIRStockSortInterfaceParityProgram,"sort.Sort(","sort.Stable(")
 if strings.Count(source,"sort.Stable(")!=2{t.Fatal("different ordinary Stable fixture contacts")}
 for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(layout.name,func(t *testing.T){
   p:=readableStraightActualSource(t,source)
   p.Compiler.typedIRReadableLocals=layout.readable;p.Compiler.typedIRReadableModules=layout.readable
   q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||stock==nil||stock.sortInts==nil||verifyTypedIR(p)!=nil{t.Fatal("actual Stable interface source",err)}
   owner:=stock.sortInts
   if owner.interfaceOrigin==nil||!owner.needsStableInterface()||owner.needsUnstableInterface()||len(owner.owners)!=1||stock.iterStartup==nil||owner.revalidate(stock)!=nil{t.Fatal("different actual Stable interface ownership")}
   direct,methodCount,controls:=0,0,0
   for f,sites:=range owner.interfaceSites{for _,site:=range sites{
    origin:=site.call.origin
    if origin==nil||origin.Name()!="Stable"||owner.interfaceCallOrigin(origin)!=origin||!site.finalMethods(q){t.Fatal("missing actual final Stable dynamic method demand")}
    direct++;methodCount+=len(site.keys)
    code,handled,err:=owner.instruction(irRustEmitter{p:p,fn:f,interfaces:q,block:site.call.block,instructionIndex:site.call.index},site.call.instruction)
    if err!=nil||!handled||!strings.Contains(code,"go_sort_stable_interface::stable_interface")||strings.Contains(code,"go_sort_interface::sort_interface")||strings.Count(code,"bind_method")!=3{t.Fatal("different direct Stable callback dispatch",code,err)}
    original:=f.Blocks[site.boxAt.block].Instrs[site.boxAt.index]
    for _,bad:=range []IROp{IRConvert,IRLoad}{
     f.Blocks[site.boxAt.block].Instrs[site.boxAt.index].Op=bad
     if _,err:=typedIRStockSortInterfaceSite(stock,f,site.call.block,site.call.index,origin);err==nil{t.Fatal("different actual physical receiver conversion granted Stable")}
     f.Blocks[site.boxAt.block].Instrs[site.boxAt.index]=original
     restored,err:=typedIRStockSortInterfaceSite(stock,f,site.call.block,site.call.index,origin)
     if err!=nil||!site.same(restored)||!restored.finalMethods(q){t.Fatal("restored actual Stable receiver lost ownership",err)}
     controls++
    }
   }}
   if direct!=2||methodCount!=6||controls!=4{t.Fatal("different exact Stable direct physical roster",direct,methodCount,controls)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary Stable source emission",err)}
   if !bytes.Equal(p.Compiler.files["src/go_sort_stable_interface.rs"],typedIRStockSortStableRuntime)||len(p.Compiler.files["src/go_sort_interface.rs"])!=0||len(p.Compiler.files["LICENSE-Go"])==0{t.Fatal("different exact conditional Stable asset/license or unnecessary old sort asset")}
   t.Logf("ACTUAL_ORDINARY_STABLE_INTERFACE_SOURCE layout=%s direct=%d methods=%d copied=%d no_runtime",layout.name,direct,methodCount,controls)
  })
 }
}

func TestTypedIRStockStableInterfaceRetainedRefusal(t *testing.T){
 typedIRSortStringsRequiredProfile(t)
 const source=`package main
import "sort"
type values []int
func (v values) Len()int{return len(v)}
func (v values) Less(i,j int)bool{return v[i]<v[j]}
func (v values) Swap(i,j int){v[i],v[j]=v[j],v[i]}
func main(){v:=values{2,1,2}; f:=sort.Stable; f(v);println(v[0])}
`
 for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(layout.name,func(t *testing.T){
   p:=readableStraightActualSource(t,source)
   p.Compiler.typedIRReadableLocals=layout.readable;p.Compiler.typedIRReadableModules=layout.readable
   _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err==nil||len(p.Compiler.files)!=0{t.Fatal("retained Stable function acquired a direct owner",err)}
   t.Logf("ACTUAL_ORDINARY_STABLE_INTERFACE_RETAINED_REFUSAL layout=%s error=%v",layout.name,err)
  })
 }
}


// The first Stable owner has an independent exact stock-operation census;
// mixing different sort operations receives no new grant from this route.
func TestTypedIRStockStableInterfaceMixedRefusal(t *testing.T){
 typedIRSortStringsRequiredProfile(t)
 const source=`package main
import "sort"
type values []int
func (v values) Len()int{return len(v)}
func (v values) Less(i,j int)bool{return v[i]<v[j]}
func (v values) Swap(i,j int){v[i],v[j]=v[j],v[i]}
func main(){v:=values{2,1,2}; sort.Stable(v);sort.Sort(v);println(v[0])}
`
 for _,layout:=range []struct{name string;readable bool}{{"default",false},{"readable",true}}{
  t.Run(layout.name,func(t *testing.T){
   p:=readableStraightActualSource(t,source)
   p.Compiler.typedIRReadableLocals=layout.readable;p.Compiler.typedIRReadableModules=layout.readable
   _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err==nil||!strings.Contains(err.Error(),"unproved mixed Stable and existing stock sort operations")||len(p.Compiler.files)!=0{t.Fatal("different mixed Stable source boundary",err)}
   t.Logf("ACTUAL_ORDINARY_STABLE_INTERFACE_MIXED_REFUSAL layout=%s",layout.name)
  })
 }
}
