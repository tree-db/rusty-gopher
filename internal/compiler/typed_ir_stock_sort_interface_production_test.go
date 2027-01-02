package compiler

import (
 "bytes"
 "testing"
)

const typedIRStockSortInterfaceParityProgram = "package main\n\nimport \"sort\"\n\ntype pair struct { key int; id int }\ntype indexed []pair\nvar calls int\n\nfunc (v indexed) Len() int { calls++; println(\"L\",len(v)); return len(v) }\nfunc (v indexed) Less(i,j int) bool { calls++; println(\"C\",i,j); return v[i].key<v[j].key }\nfunc (v indexed) Swap(i,j int){ calls++; println(\"S\",i,j); v[i],v[j]=v[j],v[i] }\n\ntype track struct { v []pair; lenCalls int; lessCalls int; swapCalls int }\nfunc (r *track) Len() int { r.lenCalls++; println(\"PL\",len(r.v)); return len(r.v) }\nfunc (r *track) Less(i,j int) bool { r.lessCalls++; println(\"PC\",i,j); return r.v[i].key<r.v[j].key }\nfunc (r *track) Swap(i,j int){ r.swapCalls++; println(\"PS\",i,j); r.v[i],r.v[j]=r.v[j],r.v[i] }\n\nfunc run(v indexed){\n    alias:=v\n    sort.Sort(v)\n    println(\"A\",len(alias),calls)\n    for i:=0;i<len(alias);i++ { println(alias[i].key,alias[i].id) }\n}\nfunc runPointer(v []pair){\n    r:=track{v:v}\n    sort.Sort(&r)\n    println(\"P\",len(v),r.lenCalls,r.lessCalls,r.swapCalls)\n    for i:=0;i<len(v);i++ { println(v[i].key,v[i].id) }\n}\nfunc main(){\n    run(nil)\n    run(indexed{{7,0}})\n    run(indexed{{3,0},{1,1},{1,2},{2,3}})\n    run(indexed{{2,0},{5,1},{1,2},{4,3},{0,4},{3,5},{6,6},{2,7},{5,8},{1,9},{4,10},{0,11},{3,12}})\n    run(indexed{{0,0},{1,1},{2,2},{3,3},{4,4},{5,5},{6,6},{7,7},{8,8},{9,9},{10,10},{0,11},{1,12},{2,13},{3,14},{4,15},{5,16},{6,17},{7,18},{8,19},{9,20},{10,21},{0,22},{1,23},{2,24},{3,25},{4,26},{5,27},{6,28},{7,29},{8,30},{9,31},{10,32},{0,33},{1,34},{2,35},{3,36},{4,37},{5,38},{6,39},{7,40},{8,41},{9,42},{10,43},{0,44},{1,45},{2,46},{3,47},{4,48},{5,49},{6,50},{7,51},{8,52},{9,53},{10,54},{0,55},{1,56},{2,57},{3,58},{4,59},{5,60},{6,61},{7,62},{8,63}})\n    run(indexed{{64,0},{63,1},{62,2},{61,3},{60,4},{59,5},{58,6},{57,7},{56,8},{55,9},{54,10},{53,11},{52,12},{51,13},{50,14},{49,15},{48,16},{47,17},{46,18},{45,19},{44,20},{43,21},{42,22},{41,23},{40,24},{39,25},{38,26},{37,27},{36,28},{35,29},{34,30},{33,31},{32,32},{31,33},{30,34},{29,35},{28,36},{27,37},{26,38},{25,39},{24,40},{23,41},{22,42},{21,43},{20,44},{19,45},{18,46},{17,47},{16,48},{15,49},{14,50},{13,51},{12,52},{11,53},{10,54},{9,55},{8,56},{7,57},{6,58},{5,59},{4,60},{3,61},{2,62},{1,63}})\n    runPointer([]pair{{1,0},{2,1},{3,2},{4,3},{5,4},{6,5},{7,6},{8,7},{0,8},{1,9},{2,10},{3,11},{4,12},{5,13},{6,14},{7,15},{8,16},{0,17},{1,18},{2,19},{3,20},{4,21},{5,22},{6,23},{7,24},{8,25},{0,26},{1,27},{2,28},{3,29},{4,30},{5,31},{6,32},{7,33},{8,34},{0,35},{1,36},{2,37},{3,38},{4,39},{5,40},{6,41},{7,42},{8,43},{0,44},{1,45},{2,46},{3,47},{4,48},{5,49},{6,50},{7,51},{8,52},{0,53},{1,54},{2,55},{3,56},{4,57},{5,58},{6,59},{7,60},{8,61},{0,62},{1,63}})\n    runPointer([]pair{{0,0},{1,1},{2,2},{3,3},{4,4},{0,5},{1,6},{2,7},{3,8},{4,9},{0,10},{1,11},{2,12},{3,13},{4,14},{0,15},{1,16},{2,17},{3,18},{4,19},{0,20},{1,21},{2,22},{3,23},{4,24},{0,25},{1,26},{2,27},{3,28},{4,29},{0,30},{1,31},{2,32},{3,33},{4,34},{0,35},{1,36},{2,37},{3,38},{4,39},{0,40},{1,41},{2,42},{3,43},{4,44},{0,45},{1,46},{2,47},{3,48},{4,49},{0,50},{1,51},{2,52},{3,53},{4,54},{0,55},{1,56},{2,57},{3,58},{4,59},{0,60},{1,61},{2,62},{3,63}})\n}\n"

func TestTypedIRStockSortInterfaceActualSource(t *testing.T){
 typedIRSortStringsRequiredProfile(t)
 for _,readable:=range []bool{false,true}{
  name:="default";if readable{name="readable"}
  t.Run(name,func(t *testing.T){
   p:=readableStraightActualSource(t,typedIRStockSortInterfaceParityProgram)
   p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
   q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||stock==nil||stock.sortInts==nil||verifyTypedIR(p)!=nil{t.Fatal("actual Sort interface source",err)}
   owner:=stock.sortInts
   if owner.interfaceOrigin==nil||len(owner.owners)!=1||stock.iterStartup==nil||owner.revalidate(stock)!=nil{t.Fatal("different final actual Sort interface ownership")}
   direct,methods,controls:=0,0,0
   for f,sites:=range owner.interfaceSites{for _,site:=range sites{
    if !site.finalMethods(q){t.Fatal("missing actual final dynamic Len/Less/Swap bodies")}
    direct++;methods+=len(site.keys)
    code,handled,err:=owner.instruction(irRustEmitter{p:p,fn:f,interfaces:q,block:site.call.block,instructionIndex:site.call.index},site.call.instruction)
    if err!=nil||!handled||!bytes.Contains([]byte(code),[]byte("go_sort_interface::sort_interface"))||bytes.Count([]byte(code),[]byte("bind_method"))!=3{t.Fatal("different exact ordinary interface sort dispatch",code,err)}
    // Two genuine wrong physical box shapes at each actual source site.
    // Restore before the final ordinary method graph/emitter path.
    original:=f.Blocks[site.boxAt.block].Instrs[site.boxAt.index]
    for _,bad:=range []IROp{IRConvert,IRLoad}{
     f.Blocks[site.boxAt.block].Instrs[site.boxAt.index].Op=bad
     if _,err:=typedIRStockSortInterfaceSite(stock,f,site.call.block,site.call.index,owner.interfaceOrigin);err==nil{t.Fatal("different current physical receiver conversion granted Sort")}
     f.Blocks[site.boxAt.block].Instrs[site.boxAt.index]=original
     current,err:=typedIRStockSortInterfaceSite(stock,f,site.call.block,site.call.index,owner.interfaceOrigin)
     if err!=nil||!site.same(current)||!current.finalMethods(q){t.Fatal("restored actual Sort receiver lost method proof",err)}
     controls++
    }
   }}
   if direct!=2||methods!=6||controls!=4{t.Fatal("different actual Sort interface roster",direct,methods,controls)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual Sort interface source emission",err)}
   t.Logf("EXACT_ORDINARY_SORT_INTERFACE_SOURCE readable=%t direct=%d methods=%d copied=%d",readable,direct,methods,controls)
  })
 }
}

// Durable ordinary production parity of the already measured callback
// trace. Native streams are the oracle; the existing harness compares
// complete stdout/stderr and exit status for each Rust debug/release.
func TestTypedIRStockSortInterfaceOrdinaryProductionParity(t *testing.T){
 for _,readable:=range []bool{false,true}{
  name:="default";if readable{name="readable"}
  t.Run(name,func(t *testing.T){
   typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t,"example.invalid/ordinary-stock-sort-interface",typedIRStockSortInterfaceParityProgram,nil,1638,"",nil,false,nil,"",readable)
  })
 }
}
