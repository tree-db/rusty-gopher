package compiler

import (
 "bytes"
 "strings"
 "testing"
)

const typedIRStockSortSliceSourceWitness = `package main
import "sort"
type record struct{ key, id int }
func main(){
 data:=[]int{4,2,3,1}
 alias:=data
 replacement:=[]int{9,8,7}
 calls:=0
 sort.Slice(data,func(i,j int)bool{
  if calls==0 {data=replacement}
  calls++
  println("compare",i,j)
  return alias[i]<alias[j]
 })
 println("alias",alias[0],alias[1],alias[2],alias[3])
 println("replacement",data[0],len(data),calls)
 records:=[]record{{2,0},{1,1},{2,2},{0,3}}
 sort.Slice(records,func(i,j int)bool{return records[i].key<records[j].key})
 for _,r:=range records{println("record",r.key,r.id)}
 nested:=[][]byte{{3},{1},{2}}
 sort.Slice(nested,func(i,j int)bool{return nested[i][0]<nested[j][0]})
 for _,r:=range nested{println("nested",r[0])}
}
`

func TestTypedIRStockSortSliceActualSource(t *testing.T){
 typedIRSortStringsRequiredProfile(t)
 for _,readable:=range []bool{false,true}{
  layout:="default";if readable{layout="readable"}
  t.Run(layout,func(t *testing.T){
   p:=readableStraightActualSource(t,typedIRStockSortSliceSourceWitness)
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||stock==nil||stock.sortInts==nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary sort.Slice source",err)}
   owner:=stock.sortInts
   if owner.sliceOrigin==nil||len(owner.owners)!=1||stock.iterStartup==nil||owner.revalidate(stock)!=nil{t.Fatal("different final actual Slice ownership")}
   direct,copied:=0,0
   for f,sites:=range owner.sliceSites{for _,site:=range sites{
    direct++
    if !q.standardUses[site.call.source.Type][owner.sliceOrigin.Pkg()]||!q.ownsStandardImport(site.call.source.Type,owner.sliceOrigin.Pkg()){t.Fatal("missing actual recorded sort.Slice direct startup owner")}
    code,handled,err:=owner.instruction(irRustEmitter{p:p,fn:f,interfaces:q,block:site.call.block,instructionIndex:site.call.index},site.call.instruction)
    if err!=nil||!handled||!strings.Contains(code,"go_sort_interface::sort_interface")||!strings.Contains(code,"_g_sort_slice.index_place(a).store(y)")||!strings.Contains(code,"_g_sort_less.call_or((a,b)")||!strings.Contains(code,"("+ (irRustEmitter{}).value(site.sample)+").clone()"){t.Fatal("different emitted sampled sort.Slice",code,err)}
    // Copy three distinct physical source/producer boundaries and restore.
    for _,control:=range []struct{ at typedIRStaticCallablePosition; alter func(IRInstr)IRInstr}{
     {site.sampleAt,func(i IRInstr)IRInstr{i.Op=IRZero;return i}},
     {site.boxAt,func(i IRInstr)IRInstr{i.Op=IRConvert;return i}},
     {site.fnAt,func(i IRInstr)IRInstr{i.Closure=0;return i}},
    }{
     bb:=&f.Blocks[control.at.block];old:=bb.Instrs[control.at.index]
     bb.Instrs[control.at.index]=control.alter(old)
     if _,err:=typedIRStockSortSliceSite(stock,f,site.call.block,site.call.index,owner.sliceOrigin);err==nil{t.Fatal("different copied sampled sort.Slice geometry admitted")}
     bb.Instrs[control.at.index]=old
     restored,err:=typedIRStockSortSliceSite(stock,f,site.call.block,site.call.index,owner.sliceOrigin)
     if err!=nil||!site.same(restored){t.Fatal("restored actual sort.Slice geometry lost receipt",err)}
     copied++
    }
    // Exact copied lexical place and captured-cell identity controls.
    pid:=site.load.Places[0]
    originalPlace:=f.Places[pid]
    f.Places[pid].Symbol=0
    if _,err:=typedIRStockSortSliceSite(stock,f,site.call.block,site.call.index,owner.sliceOrigin);err==nil{t.Fatal("different sampled slice lexical place admitted")}
    f.Places[pid]=originalPlace
    current,err:=typedIRStockSortSliceSite(stock,f,site.call.block,site.call.index,owner.sliceOrigin)
    if err!=nil||!site.same(current){t.Fatal("restored slice place lost receipt",err)}
    copied++
    if len(site.captureSlots)==0{t.Fatal("missing actual source capture")}
    cid:=site.captureSlots[0];originalCapture:=f.Places[cid]
    f.Places[cid].Symbol=0
    if _,err:=typedIRStockSortSliceSite(stock,f,site.call.block,site.call.index,owner.sliceOrigin);err==nil{t.Fatal("different callback capture place admitted")}
    f.Places[cid]=originalCapture
    current,err=typedIRStockSortSliceSite(stock,f,site.call.block,site.call.index,owner.sliceOrigin)
    if err!=nil||!site.same(current){t.Fatal("restored capture lost receipt",err)}
    copied++
    originalUse:=site.call.source.Info.Uses[site.ident]
    delete(site.call.source.Info.Uses,site.ident)
    if _,err:=typedIRStockSortSliceSite(stock,f,site.call.block,site.call.index,owner.sliceOrigin);err==nil{t.Fatal("different checked lexical slice owner admitted")}
    site.call.source.Info.Uses[site.ident]=originalUse
    current,err=typedIRStockSortSliceSite(stock,f,site.call.block,site.call.index,owner.sliceOrigin)
    if err!=nil||!site.same(current){t.Fatal("restored original source receipt lost",err)}
    copied++
   }}
   if direct!=3||copied!=18{t.Fatal("different actual Slice roster",direct,copied)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual Slice source emission",err)}
   if len(p.Compiler.files["src/go_sort_interface.rs"])==0||!bytes.Equal(p.Compiler.files["src/go_sort_interface.rs"],typedIRStockSortInterfaceRuntime){t.Fatal("missing existing exact source-faithful sort runtime")}
   t.Logf("EXACT_ORDINARY_SORT_SLICE_SOURCE layout=%s direct=%d copied=%d",layout,direct,copied)
  })
  t.Run(layout+"-stored-refusal",func(t *testing.T){
   p:=readableStraightActualSource(t,`package main
import "sort"
func main(){a:=[]int{2,1}; less:=func(i,j int)bool{return a[i]<a[j]};sort.Slice(a,less);println(a[0])}
`)
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   _,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err==nil||!strings.Contains(err.Error(),"unproved original sort.Slice sampled slice/inline callback geometry"){t.Fatal("stored callback unexpectedly acquired source ownership",err)}
   t.Logf("EXACT_ORDINARY_SORT_SLICE_STORED_REFUSAL layout=%s",layout)
  })
 }
}

// Durable ordinary production parity of the separately measured native
// compare trace and sampled descriptor/captured-variable distinction.
const typedIRStockSortSliceParityProgram = `package main
import "sort"

type pair struct { key, id int }

func run(input []pair, replace bool) {
 backing:=input
 alternate:=[]pair{{91,-1},{92,-2}}
 calls:=0
 sort.Slice(input,func(i,j int)bool{
  if calls==0 && replace { input=alternate }
  calls++
  println("less",i,j,backing[i].key,backing[i].id,backing[j].key,backing[j].id)
  return backing[i].key<backing[j].key
 })
 println("end",len(backing),len(input),calls)
 for i:=0;i<len(backing);i++ {println("pair",i,backing[i].key,backing[i].id)}
 for i:=0;i<len(alternate);i++ {println("alternate",i,alternate[i].key,alternate[i].id)}
}
func nested(input [][]byte){
 old:=input
 sort.Slice(input,func(i,j int)bool{
  println("nested-less",i,j,old[i][0],old[j][0])
  return old[i][0]<old[j][0]
 })
 for i,r:=range old {println("nested",i,r[0],r[1])}
}
func main(){
 run(nil,false)
 run([]pair{},false)
 run([]pair{{3,0}},true)
 run([]pair{{3,0},{1,1},{1,2},{0,3}},true)
 run([]pair{{2,0},{5,1},{1,2},{4,3},{0,4},{3,5},{6,6},{2,7},{5,8},{1,9},{4,10},{0,11},{3,12}},false)
 base:=make([]pair,70)
 for i:=0;i<len(base);i++ {base[i]=pair{(i*17+7)%11,i}}
 run(base[3:67],true)
 println("outside",base[2].key,base[2].id,base[67].key,base[67].id)
 descending:=make([]pair,64)
 for i:=0;i<len(descending);i++ {descending[i]=pair{64-i,i}}
 run(descending,false)
 nested([][]byte{{2,0},{1,1},{2,2},{0,3},{1,4}})
}
`

func TestTypedIRStockSortSliceOrdinaryProductionParity(t *testing.T){
 for _,readable:=range []bool{false,true}{
  layout:="default";if readable{layout="readable"}
  t.Run(layout,func(t *testing.T){
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"example.org/ordinary-sort-slice-inline",typedIRStockSortSliceParityProgram,nil,628,"",nil,false,nil,"",readable)
  })
 }
}
