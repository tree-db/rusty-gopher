package compiler

import (
 "bytes"
 "os"
 "path/filepath"
 "strings"
 "testing"
)

// A value record with ordinary generated methods, two independently
// initialized live backings and an alias of the first. The format is
// executed only through an actual fatal source path; the other source
// separately observes the same live backing mutations normally.
const typedIRPlainPanicSnapshotProgram = `package main
import "fmt"
type Ledger[K comparable] struct{ Counts map[K]int; Trail []int }
func(l Ledger[K]) Revise(k K,n,head int){l.Counts[k]=n;l.Trail[0]=head}
func(l Ledger[K]) Count(k K)int{return l.Counts[k]}
func inspect(fail bool,first,second,mirror Ledger[string],total int){
 if fail{
  mirror.Revise("a",2,9)
  panic(fmt.Sprintf("%v|%v|%d",first,second,total))
 }
 mirror.Revise("a",2,9)
 if first.Count("a")!=2||first.Trail[0]!=9||second.Count("x")!=8||second.Trail[0]!=3{panic("different aliases")}
 println(first.Count("a"),first.Trail[0],second.Count("x"),second.Trail[0])
}
func main(){
 first:=Ledger[string]{map[string]int{"b":4,"a":1},[]int{1,7}}
 second:=Ledger[string]{map[string]int{"x":8},[]int{3,5}}
 inspect(false,first,second,first,6)
}
`

// Independent generic source owner: the complete boxed map/slice
// record type remains lexical Ledger[K] until the particular checked
// function instance resolves it. The prior alias mutation is in the
// caller, so the selected panic block is only the direct snapshot.
const typedIRPlainPanicGenericSnapshotProgram = `package main
import "fmt"
type Ledger[K comparable] struct{ Counts map[K]int; Trail []int }
func(l Ledger[K]) Revise(k K,n,head int){l.Counts[k]=n;l.Trail[0]=head}
func(l Ledger[K]) Count(k K)int{return l.Counts[k]}
func inspect[K comparable](fail bool,first,second Ledger[K],total int){
 if fail{panic(fmt.Sprintf("%v|%v|%d",first,second,total))}
 println("snapshot not requested",total)
}
func main(){
 first:=Ledger[string]{map[string]int{"b":4,"a":1},[]int{1,7}}
 second:=Ledger[string]{map[string]int{"x":8},[]int{3,5}}
 mirror:=first
 mirror.Revise("a",2,9)
 if first.Count("a")!=2||first.Trail[0]!=9||second.Count("x")!=8||second.Trail[0]!=3{panic("different aliases")}
 inspect(false,first,second,6)
}
`

func TestTypedIRPlainPanicSnapshotAggregateBothLayouts(t *testing.T){
 const module="example.test/plain-panic-snapshot"
 for _,row:=range []struct{name,source,stderr string;status int}{
  {"normal",typedIRPlainPanicSnapshotProgram,"2 9 8 3\n",0},
  {"fatal",strings.Replace(typedIRPlainPanicSnapshotProgram,"inspect(false,","inspect(true,",1),"panic: {map[a:2 b:4] [9 7]}|{map[x:8] [3 5]}|6\n",2},
  {"generic-normal",typedIRPlainPanicGenericSnapshotProgram,"snapshot not requested 6\n",0},
  {"generic-fatal",strings.Replace(typedIRPlainPanicGenericSnapshotProgram,"inspect(false,","inspect(true,",1),"panic: {map[a:2 b:4] [9 7]}|{map[x:8] [3 5]}|6\n",2},
 }{
  t.Run(row.name,func(t *testing.T){
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalStockFmt:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":row.source},
    aliases:map[string]string{module:"plain_panic_snapshot"},packages:map[string]string{"main.go":module},
    expectedStderr:row.stderr,expectedExit:row.status,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     t.Helper()
     marker:=[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)")
     for _,dir:=range []string{plain,readable}{
      if bytes.Count(readFile(dir,"src/go/main.rs"),marker)!=2{t.Fatal("different actual no-unwind snapshot and alias-check panic markers",dir)}
     }
    },
   })
  })
 }
}

func TestTypedIRPlainPanicSnapshotAggregateCopiedOrder(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRPlainPanicSnapshotProgram)
 q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||stock==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual snapshot source",e)}
 f:=readableStraightActualFunction(t,p,"inspect")
 src:=p.SourcePackage(f.Package)
 imported,e:=q.actualStockPackage("fmt")
 if e!=nil||src==nil||!typedIRPlainPanicSimpleSprintfLeaf(p,q,src.Type,imported){t.Fatal("missing actual snapshot proof",e)}
 var block IRBlockID
 var fmtRow,mutateRow,packRow int
 var left,right IRPlaceID
 for _,b:=range f.Blocks[1:]{
  for j,op:=range b.Instrs{
   if op.Op!=IRCall||op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
   obj:=p.Symbols[op.Symbol].Object
   if obj==nil||obj.Pkg()!=imported||obj.Name()!="Sprintf"{continue}
   d,e:=q.nativeFmtDomainCensus(f);if e!=nil{t.Fatal(e)}
   pack:=d.defs[op.Inputs[1]]
   if len(pack.Inputs)!=3{t.Fatal("different actual snapshot pack")}
   a,c:=d.defs[pack.Inputs[0]],d.defs[pack.Inputs[1]]
   if a.Op!=IRBox||c.Op!=IRBox{t.Fatal("different actual record boxes")}
   aLoad,cLoad:=d.defs[a.Inputs[0]],d.defs[c.Inputs[0]]
   if aLoad.Op!=IRLoad||cLoad.Op!=IRLoad||len(aLoad.Places)!=1||len(cLoad.Places)!=1{t.Fatal("different actual record loads")}
   left,right=aLoad.Places[0],cLoad.Places[0]
   block=b.ID;fmtRow=j;packRow=-1;mutateRow=-1
   for k,row:=range b.Instrs{
    if len(row.Results)==1&&row.Results[0]==op.Inputs[1]{packRow=k}
    if row.Op==IRCall&&row.Callee!=0&&len(row.Results)==0{
     edge,e:=typedIRCheckedStaticCallableEdge(q.familyBindings,f,row)
     if e==nil&&edge!=nil&&edge.ref.Origin!=nil&&edge.ref.Origin.Pkg()==src.Type&&edge.ref.Origin.Name()=="Revise"{mutateRow=k}
    }
   }
   break
  }
  if block!=0{break}
 }
 if block==0||left==0||right==0||left==right||mutateRow<0||packRow<=mutateRow||fmtRow<=packRow{t.Fatal("missing actual ordered snapshot fixture")}
 check:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  fresh:=typedIRPlainPanicSimpleSprintfLeaf(p,q,src.Type,imported)
  restore()
  if ordinary!=nil||fresh||verifyTypedIR(p)!=nil||!typedIRPlainPanicSimpleSprintfLeaf(p,q,src.Type,imported){t.Fatal(label,ordinary,fresh)}
 }
 rows:=f.Blocks[block].Instrs
 original:=rows[packRow]
 changed:=typedIRRecoverCopiedInstruction(original)
 changed.Inputs[0],changed.Inputs[1]=changed.Inputs[1],changed.Inputs[0]
 rows[packRow]=changed
 check("copied reversed same-typed live record boxes",func(){rows[packRow]=original})
 oldPlace:=f.Places[left]
 f.Places[left].Symbol=f.Places[right].Symbol
 check("copied wrong same-type canonical source slot",func(){f.Places[left]=oldPlace})
 // Keep the genuine declared method, actual receiver and operands,
 // move just the void mutating invocation after the snapshot but
 // before panic; every ordinary SSA producer still dominates each use.
 copied:=append([]IRInstr(nil),rows...)
 mutation:=copied[mutateRow]
 copy(copied[mutateRow:fmtRow],copied[mutateRow+1:fmtRow+1])
 copied[fmtRow]=mutation
 f.Blocks[block].Instrs=copied
 check("copied mutation after live formatter consumption",func(){f.Blocks[block].Instrs=rows})
 // The lexical source contains this prior statement even when the
 // copied physical call is absent. Its argument producers may be dead
 // but the ordinary source-ordered snapshot must not accept that loss.
 removed:=append(append([]IRInstr(nil),rows[:mutateRow]...),rows[mutateRow+1:]...)
 f.Blocks[block].Instrs=removed
 check("copied missing earlier source mutation",func(){f.Blocks[block].Instrs=rows})
}

func TestTypedIRPlainPanicSnapshotAggregateAdjacentHook(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const needle="func(l Ledger[K]) Count(k K)int{return l.Counts[k]}"
 for _,row:=range []struct{name,extra string}{
  {"value-hook","func(l Ledger[K]) String()string{return \"hook\"}"},
  {"pointer-hook","func(l *Ledger[K]) String()string{return \"hook\"}"},
 }{
  t.Run(row.name,func(t *testing.T){
   source:=strings.Replace(typedIRPlainPanicSnapshotProgram,needle,needle+"\n"+row.extra,1)
   if source==typedIRPlainPanicSnapshotProgram{t.Fatal("missing exact nearby record")}
   p:=readableStraightActualSource(t,source)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err==nil&&q!=nil{
    imported,e:=q.actualStockPackage("fmt");if e!=nil{t.Fatal(e)}
    src:=p.SourcePackage(readableStraightActualFunction(t,p,"inspect").Package)
    if src==nil||typedIRPlainPanicSimpleSprintfLeaf(p,q,src.Type,imported){t.Fatal("formatter callback obtained callback-free snapshot authority")}
    err=emitTypedIR(p,q)
   }
   if err==nil{t.Fatal("unproved snapshot formatter hook admitted")}
  })
 }
}


// Independent ordinary slice traversal, not the map-backed SDK set.
// The callback cell is live until the method returns and is sampled
// only after the actual direct invocation has completed.
const typedIRPlainPanicCapturedSnapshotProgram = `package main
import "fmt"
type Packet struct{ Counts map[string]int; Trail []int }
type Batch struct{ Readings []int }
func(b Batch) Each(apply func(int)){for _,n:=range b.Readings{apply(n)}}
func inspect(packet Packet,batch Batch){
 spare:=9
 println(spare)
 total:=0
 batch.Each(func(n int){total+=n})
 if total!=6{panic(fmt.Sprintf("%v|%d",packet,total))}
 println("ok")
}
func main(){
 packet:=Packet{map[string]int{"x":2},[]int{4,8}}
 inspect(packet,Batch{[]int{1,2,3}})
}
`

func TestTypedIRPlainPanicCapturedSnapshotBothLayouts(t *testing.T){
 const module="example.test/plain-panic-captured-snapshot"
 for _,row:=range []struct{name,source,stderr string;status int}{
  {"normal",typedIRPlainPanicCapturedSnapshotProgram,"9\nok\n",0},
  {"fatal",strings.Replace(typedIRPlainPanicCapturedSnapshotProgram,"total!=6","total!=7",1),"9\npanic: {map[x:2] [4 8]}|6\n",2},
 }{
  t.Run(row.name,func(t *testing.T){
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalStockFmt:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":row.source},
    aliases:map[string]string{module:"plain_panic_captured_snapshot"},packages:map[string]string{"main.go":module},
    expectedStderr:row.stderr,expectedExit:row.status,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     t.Helper()
     marker:=[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)")
     for _,dir:=range []string{plain,readable}{
      if bytes.Count(readFile(dir,"src/go/main.rs"),marker)!=1{t.Fatal("different actual no-unwind captured snapshot panic marker",dir)}
     }
    },
   })
  })
 }
}

func TestTypedIRPlainPanicCapturedSnapshotCopiedChronology(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRPlainPanicCapturedSnapshotProgram)
 q,_,e:=typedIRErrorsJoinPrepareOrdinary(p)
 if e!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual captured snapshot fixture",e)}
 f:=readableStraightActualFunction(t,p,"inspect")
 src:=p.SourcePackage(f.Package);imported,e:=q.actualStockPackage("fmt")
 if e!=nil||src==nil||!typedIRPlainPanicSimpleSprintfLeaf(p,q,src.Type,imported){t.Fatal("missing actual captured snapshot proof",e)}
 var slot,spare IRSymbolID
 for _,id:=range f.Locals{
  if p.Symbols[id].Name=="total"{slot=id}
  if p.Symbols[id].Name=="spare"{spare=id}
 }
 if slot==0||spare==0||slot==spare||p.Symbols[slot].Type!=p.Symbols[spare].Type{t.Fatal("missing independent actual integer slots")}
 var formationBlock,formatBlock IRBlockID
 formationRow,callRow,formatLoad:=-1,-1,-1
 var method *IRFunction
 for _,b:=range f.Blocks[1:]{for j,op:=range b.Instrs{
  if op.Op==IRMakeClosure&&len(op.Places)==1&&f.Places[op.Places[0]].Symbol==slot{formationBlock=b.ID;formationRow=j}
  if op.Op==IRCall&&op.Callee!=0&&len(op.Inputs)==1&&len(op.Results)==0{
   edge,e:=typedIRCheckedStaticCallableEdge(q.familyBindings,f,op)
   if e==nil&&edge!=nil&&edge.ref.Origin!=nil&&edge.ref.Origin.Name()=="Each"{method=edge.target;callRow=j}
  }
  if op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object!=nil&&p.Symbols[op.Symbol].Object.Pkg()==imported&&p.Symbols[op.Symbol].Object.Name()=="Sprintf"{
   formatBlock=b.ID
   for k,load:=range b.Instrs{if load.Op==IRLoad&&len(load.Places)==1&&f.Places[load.Places[0]].Symbol==slot{formatLoad=k}}
  }
 }}
 if formationBlock==0||formationRow<0||callRow!=formationRow+1||formatBlock==0||formatBlock==formationBlock||formatLoad<0||method==nil{t.Fatal("missing actual captured chronology")}
 check:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  fresh:=typedIRPlainPanicSimpleSprintfLeaf(p,q,src.Type,imported)
  restore()
  if ordinary!=nil||fresh||verifyTypedIR(p)!=nil||!typedIRPlainPanicSimpleSprintfLeaf(p,q,src.Type,imported){t.Fatal(label,ordinary,fresh)}
 }
 entry:=f.Blocks[formationBlock].Instrs
 panicRows:=f.Blocks[formatBlock].Instrs
 // The source capture and the later source Identifier still name the
 // captured cell, not another actual same-typed private local.
 sampledPlace:=panicRows[formatLoad].Places[0]
 originalPlace:=f.Places[sampledPlace]
 f.Places[sampledPlace].Symbol=spare
 check("copied same-type unrelated capture sample",func(){f.Places[sampledPlace]=originalPlace})
 // Move the actual snapshot load into the dominating owner entry before
 // callback formation. The scalar value still dominates its pack use.
 before:=append(append([]IRInstr(nil),entry[:formationRow]...),panicRows[formatLoad])
 before=append(before,entry[formationRow:]...)
 after:=append(append([]IRInstr(nil),panicRows[:formatLoad]...),panicRows[formatLoad+1:]...)
 f.Blocks[formationBlock].Instrs=before;f.Blocks[formatBlock].Instrs=after
 check("copied captured scalar sampled before synchronous callback",func(){f.Blocks[formationBlock].Instrs=entry;f.Blocks[formatBlock].Instrs=panicRows})
 // Keep the sampled bound method and closure valid but move the actual
 // void invocation after the already evaluated comparison.
 copyRows:=append([]IRInstr(nil),entry...)
 transfer:=copyRows[callRow]
 copy(copyRows[callRow:],copyRows[callRow+1:])
 copyRows[len(copyRows)-1]=transfer
 f.Blocks[formationBlock].Instrs=copyRows
 check("copied callback completion after source condition",func(){f.Blocks[formationBlock].Instrs=entry})
 // A complete actual formal-use census must also refuse a missing
 // source terminal call, even when its producers remain ordinary-valid.
 var terminalBlock IRBlockID;terminalRow:=-1
 for _,b:=range method.Blocks[1:]{for j,op:=range b.Instrs{
  if op.Op==IRCall&&op.Callee!=0&&len(op.Results)==0{if terminalRow>=0{t.Fatal("different actual terminal roster")};terminalBlock=b.ID;terminalRow=j}
 }}
 if terminalBlock==0||terminalRow<0{t.Fatal("missing actual synchronous terminal")}
 terminalRows:=method.Blocks[terminalBlock].Instrs
 method.Blocks[terminalBlock].Instrs=append(append([]IRInstr(nil),terminalRows[:terminalRow]...),terminalRows[terminalRow+1:]...)
 check("copied absent actual synchronous formal invocation",func(){method.Blocks[terminalBlock].Instrs=terminalRows})
}

func TestTypedIRPlainPanicCapturedSnapshotAdjacentBoundary(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,old,new string}{
  {"formal-copy","for _,n:=range b.Readings{apply(n)}","saved:=apply;for _,n:=range b.Readings{saved(n)}"},
  {"multiple-cells","func(n int){total+=n}","func(n int){total+=n;spare+=n}"},
 }{
  t.Run(row.name,func(t *testing.T){
   text:=strings.Replace(typedIRPlainPanicCapturedSnapshotProgram,row.old,row.new,1)
   if text==typedIRPlainPanicCapturedSnapshotProgram{t.Fatal("missing adjacent checked source change")}
   p:=readableStraightActualSource(t,text)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil{return} // independent ordinary proof already refused
   f:=readableStraightActualFunction(t,p,"inspect")
   src:=p.SourcePackage(f.Package);imported,e:=q.actualStockPackage("fmt")
   if e!=nil||src==nil{t.Fatal("different actual adjacent formatter source",e)}
   if typedIRPlainPanicSimpleSprintfLeaf(p,q,src.Type,imported){t.Fatal("unproved escaped scalar obtained synchronous captured-read authority")}
  })
 }
}


// Independent ordinary aliasing slice sort before a direct plain panic.
// Canonical provider, including its actual nil/source/startup custody,
// is not replaced by a new sort runtime or a custom comparator.
const typedIRPlainPanicSortIntsProgram = `package main
import("fmt";"sort")
func main(){
 spare:=[]int{9,1}
 sort.Ints(spare)
 values:=[]int{3,-1,3,0}
 alias:=values
 sort.Ints(values)
 sort.Ints(nil)
 if spare[0]!=1{panic("different spare")}
 if alias[0]!=-1{panic(fmt.Sprintf("%v",alias))}
 println(alias[0],alias[1],alias[2],alias[3])
}
`

func TestTypedIRPlainPanicSortIntsBothLayouts(t *testing.T){
 const module="example.test/plain-panic-sort-ints"
 for _,row:=range []struct{name,source,stderr string;status int}{
  {"normal",typedIRPlainPanicSortIntsProgram,"-1 0 3 3\n",0},
  {"fatal",strings.Replace(typedIRPlainPanicSortIntsProgram,"alias[0]!=-1","alias[0]!=-2",1),"panic: [-1 0 3 3]\n",2},
 }{
  t.Run(row.name,func(t *testing.T){
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalStockFmt:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":row.source},
    aliases:map[string]string{module:"plain_panic_sort_ints"},packages:map[string]string{"main.go":module},
    expectedStderr:row.stderr,expectedExit:row.status,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     t.Helper()
     marker:=[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)")
     for _,dir:=range []string{plain,readable}{if bytes.Count(readFile(dir,"src/go/main.rs"),marker)!=2{t.Fatal("different actual plain panic marker count in canonical scalar sort source",dir)}}
    },
   })
  })
 }
}

func TestTypedIRPlainPanicSortIntsCopiedRoster(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRPlainPanicSortIntsProgram)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual scalar sort fixture",err)}
 f:=p.Function(p.Entry);if f==nil{t.Fatal("missing actual entry")}
 src:=p.SourcePackage(f.Package);imported,e:=q.actualStockPackage("sort")
 if e!=nil||src==nil||!typedIRPlainPanicSortIntsLeaf(p,q,src.Type,imported){t.Fatal("missing actual sort no-unwind proof",e)}
 provider:=q.stock.sortInts
 if provider==nil||len(provider.sites[f])!=3{t.Fatal("different actual sort site roster")}
 first,second:=provider.sites[f][0],provider.sites[f][1]
 if first==nil||second==nil||len(first.instruction.Inputs)!=1||len(second.instruction.Inputs)!=1||
  first.instruction.Inputs[0]==second.instruction.Inputs[0]||
  f.Values[first.instruction.Inputs[0]].Type!=f.Values[second.instruction.Inputs[0]].Type{t.Fatal("different same-typed actual sampled descriptors")}
 check:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  fresh:=typedIRPlainPanicSortIntsLeaf(p,q,src.Type,imported)
  restore()
  if ordinary!=nil||fresh||verifyTypedIR(p)!=nil||!typedIRPlainPanicSortIntsLeaf(p,q,src.Type,imported){t.Fatal(label,ordinary,fresh)}
 }
 rows:=f.Blocks[second.block].Instrs
 original:=rows[second.index]
 copied:=typedIRRecoverCopiedInstruction(original)
 copied.Inputs[0]=first.instruction.Inputs[0]
 rows[second.index]=copied
 check("copied canonical sort wrong prior same-typed source descriptor",func(){rows[second.index]=original})
 // Keep the original call, load, value identity and source spans;
 // retarget only the sampled whole Place to a distinct same-typed slot.
 loadPlace:=func(v IRValueID)IRPlaceID{
  t.Helper()
  var found IRPlaceID
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   if len(i.Results)==1&&i.Results[0]==v{
    if found!=0||i.Op!=IRLoad||len(i.Places)!=1{t.Fatal("different actual sort identifier producer")}
    found=i.Places[0]
   }
  }}
  if found==0||int(found)>=len(f.Places){t.Fatal("missing actual sampled Place")}
  return found
 }
 firstPlace,secondPlace:=loadPlace(first.instruction.Inputs[0]),loadPlace(second.instruction.Inputs[0])
 priorPlace:=f.Places[secondPlace]
 sparePlace:=f.Places[firstPlace]
 if firstPlace==secondPlace||priorPlace.Kind!=IRPlaceSymbol||sparePlace.Kind!=IRPlaceSymbol||
  priorPlace.Symbol==sparePlace.Symbol||priorPlace.Type!=sparePlace.Type{t.Fatal("different exact same-type local Place controls")}
 retargeted:=priorPlace
 retargeted.Symbol=sparePlace.Symbol
 f.Places[secondPlace]=retargeted
 check("copied canonical sort load Place retarget",func(){f.Places[secondPlace]=priorPlace})
 // The source still contains the second direct call; merely deleting a
 // void physical invocation must not satisfy the live provider roster.
 f.Blocks[second.block].Instrs=append(append([]IRInstr(nil),rows[:second.index]...),rows[second.index+1:]...)
 check("copied missing actual sort source use",func(){f.Blocks[second.block].Instrs=rows})
}

func TestTypedIRPlainPanicSortIntsAdjacentUnwind(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 changed:=strings.Replace(typedIRPlainPanicSortIntsProgram,"func main(){","func main(){\n defer func(){}()",1)
 if changed==typedIRPlainPanicSortIntsProgram{t.Fatal("missing actual adjacent defer")}
 p:=readableStraightActualSource(t,changed)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil{return} // independent ordinary proof already refused
 f:=p.Function(p.Entry);src:=p.SourcePackage(f.Package);imported,e:=q.actualStockPackage("sort")
 if e!=nil||src==nil{t.Fatal("different actual sort source",e)}
 if typedIRPlainPanicSortIntsLeaf(p,q,src.Type,imported){t.Fatal("actual defer obtained callback-free scalar sort no-unwind authority")}
}

const typedIRPlainPanicOfficialSetsModule="example.test/plain-panic-snapshot"

func typedIRPlainPanicOfficialSetsSource(t *testing.T)string{
 t.Helper()
 raw:=typedIRReadablePinnedOfficialSource(t,"typeparam/sets.go","bd08ad7b4b6f9c945a4ef6c88f8bfcc9a4b9aaf1")
 if len(raw)!=5835{t.Fatal("different exact unchanged SDK sets.go size")}
 return string(raw)
}

// This is an explicitly authenticated growing-append profile, not
// default append behavior or readable naming. Source admission must
// precede the pinned native heap oracle and Go-free Rust D/R.
func TestTypedIRUntouchedOfficialTypeparamSetsExactHeapSourceFirst(t *testing.T){
 typedIRNumericProductionParityExactHeapSourceFirst(t,typedIRPlainPanicOfficialSetsModule,typedIRPlainPanicOfficialSetsSource,"","")
}

// The unchanged original now has an independently checked ordinary
// no-growth map-range append. Require native Go and Go-free Rust D/R in
// both layouts, without the authenticated heap profile. The explicit
// heap-profile qualification and its readable refusal remain separate.
func TestTypedIRUntouchedOfficialTypeparamSetsOrdinaryBothLayouts(t *testing.T){
 const module=typedIRPlainPanicOfficialSetsModule
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",canonicalStockFmt:true,
  sourceLoader:func(t *testing.T)map[string]string{
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":typedIRPlainPanicOfficialSetsSource(t)}
  },
  aliases:map[string]string{module:"plain_panic_snapshot"},packages:map[string]string{"main.go":module},
  expectedStderr:"",expectedExit:0,
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/main.rs")
    if bytes.Count(raw,[]byte("checked ordinary no-growth append proof reached growth"))!=1||
       bytes.Contains(raw,[]byte("qualified_heap_capacity(")){t.Fatal("different actual unchanged sets ordinary append authority",dir)}
   }
  },
 })
}

// The explicit heap profile is currently default naming only. Exercise
// the actual public CLI's internal route rather than constructing a
// diagnostic; verify no output and unchanged original input.
func TestTypedIRUntouchedOfficialTypeparamSetsReadableHeapRefusal(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 work:=t.TempDir()
 src,out:=filepath.Join(work,"source"),filepath.Join(work,"out")
 if err:=os.Mkdir(src,0700);err!=nil{t.Fatal(err)}
 inputs:=map[string]string{
  "go.mod":"module "+typedIRPlainPanicOfficialSetsModule+"\n\ngo 1.23\n",
  "main.go":typedIRPlainPanicOfficialSetsSource(t),
 }
 for name,data:=range inputs{
  if err:=os.WriteFile(filepath.Join(src,name),[]byte(data),0600);err!=nil{t.Fatal(err)}
 }
 var refused any
 func(){
  defer func(){refused=recover()}()
  runTypedIRWithOrdinaryResourcesLayout(src,".",out,"none",heapMode,"omit","","","",typedIRMaintenanceOptions{},typedIRDiagnosticOptions{},false,"","",true,true)
 }()
 want:=Reject{Code:"typed-ir-readable",Detail:"readable requires an ordinary command, tests omit, postprocess none, and no manual/append/diagnostic/source-map profile"}
 got,ok:=refused.(Reject)
 if !ok||got!=want{t.Fatalf("different exact readable heap source refusal: %#v",refused)}
 if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("refused readable heap source created output",err)}
 entries,err:=os.ReadDir(src)
 if err!=nil||len(entries)!=len(inputs){t.Fatal("different refused actual source inventory",err)}
 for _,entry:=range entries{
  want,ok:=inputs[entry.Name()]
  info,e:=entry.Info()
  data,readErr:=os.ReadFile(filepath.Join(src,entry.Name()))
  if !ok||e!=nil||!info.Mode().IsRegular()||readErr!=nil||string(data)!=want{t.Fatal("different unchanged refused input",entry.Name(),e,readErr)}
 }
}
