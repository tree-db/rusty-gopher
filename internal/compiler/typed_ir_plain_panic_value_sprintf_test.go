package compiler

import (
 "bytes"
 "strings"
 "testing"
)

const typedIRPlainPanicValueSprintfProgram = `package main
import "fmt"
type Pair[A,B any] struct{ A A; B B }
func report(fail bool,p Pair[int,string],ok bool,n float64,left,right string){
 if fail{panic(fmt.Sprintf("%v %v %f %s %s",p,ok,n,left,right))}
 println(fmt.Sprintf("%v %v %f %s %s",p,ok,n,left,right))
}
func main(){report(false,Pair[int,string]{3,"y"},true,1.25,"oak","elm")}
`

func TestTypedIRPlainPanicValueSprintfBothLayouts(t *testing.T){
 const module="example.test/plain-panic-value-sprintf"
 const row="{3 y} true 1.250000 oak elm"
 for _,test:=range []struct{name,source,stderr string;status int}{
  {"normal",typedIRPlainPanicValueSprintfProgram,row+"\n",0},
  {"fatal",strings.Replace(typedIRPlainPanicValueSprintfProgram,"report(false,","report(true,",1),"panic: "+row+"\n",2},
 }{
  t.Run(test.name,func(t *testing.T){
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalStockFmt:true,source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":test.source},
    aliases:map[string]string{module:"plain_panic_value_sprintf"},packages:map[string]string{"main.go":module},
    expectedStderr:test.stderr,expectedExit:test.status,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     t.Helper()
     for _,dir:=range []string{plain,readable}{
      if !strings.Contains(string(readFile(dir,"src/go/main.rs")),"crate::typed_ir_runtime::write_bytes(&go_panic_message)"){
       t.Fatal("different actual no-unwind panic marker",dir)
      }
     }
    },
   })
  })
 }
}

func TestTypedIRPlainPanicValueSprintfCopiedSourceSamples(t *testing.T){
 p:=readableStraightActualSource(t,typedIRPlainPanicValueSprintfProgram)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual checked ordinary source",err)}
 f:=readableStraightActualFunction(t,p,"report")
 src:=p.SourcePackage(f.Package)
 imported,err:=q.actualStockPackage("fmt")
 if err!=nil||src==nil||!typedIRPlainPanicSimpleSprintfLeaf(p,q,src.Type,imported){t.Fatal("missing actual callback-free value formatter proof",err)}
 var packSite typedIRRecoverSite
 var loadSite typedIRRecoverSite
 var left,right IRPlaceID
 for _,b:=range f.Blocks[1:]{
  for _,op:=range b.Instrs{
   if op.Op!=IRCall||op.Symbol==0||int(op.Symbol)>=len(p.Symbols){continue}
   obj:=p.Symbols[op.Symbol].Object
   if obj==nil||obj.Pkg()!=imported||obj.Name()!="Sprintf"{continue}
   d,e:=q.nativeFmtDomainCensus(f)
   if e!=nil{t.Fatal(e)}
   pack:=d.defs[op.Inputs[1]]
   if len(pack.Inputs)!=5{t.Fatal("different actual formatter pack")}
   a,c:=d.defs[pack.Inputs[3]],d.defs[pack.Inputs[4]]
   if a.Op!=IRBox||c.Op!=IRBox{t.Fatal("different actual string boxes")}
   al,cl:=d.defs[a.Inputs[0]],d.defs[c.Inputs[0]]
   if al.Op!=IRLoad||cl.Op!=IRLoad||len(al.Places)!=1||len(cl.Places)!=1{t.Fatal("different actual scalar samples")}
   left,right=al.Places[0],cl.Places[0]
   for k,row:=range b.Instrs{
    if len(row.Results)!=1{continue}
    if row.Results[0]==op.Inputs[1]{packSite=typedIRRecoverSite{owner:f,block:b.ID,index:k}}
    if row.Results[0]==a.Inputs[0]{loadSite=typedIRRecoverSite{owner:f,block:b.ID,index:k}}
   }
   break
  }
  if packSite.block!=0{break}
 }
 if packSite.block==0||loadSite.block==0||left==0||right==0||left==right{t.Fatal("missing actual separate local string samples")}
 check:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  proof:=typedIRPlainPanicSimpleSprintfLeaf(p,q,src.Type,imported)
  restore()
  if ordinary!=nil||proof||verifyTypedIR(p)!=nil||!typedIRPlainPanicSimpleSprintfLeaf(p,q,src.Type,imported){t.Fatal(label,ordinary,proof)}
 }
 rows:=f.Blocks[packSite.block].Instrs
 original:=rows[packSite.index]
 swapped:=typedIRRecoverCopiedInstruction(original)
 swapped.Inputs[3],swapped.Inputs[4]=swapped.Inputs[4],swapped.Inputs[3]
 rows[packSite.index]=swapped
 check("copied same-typed private boxes reversed",func(){rows[packSite.index]=original})
 originalPlace:=f.Places[left]
 f.Places[left].Symbol=f.Places[right].Symbol
 check("copied same-typed exact source slot retarget",func(){f.Places[left]=originalPlace})
}

func TestTypedIRPlainPanicValueSprintfAdjacentRefusal(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
  {"modifier",strings.ReplaceAll(typedIRPlainPanicValueSprintfProgram,"%v %v %f %s %s","%+v %v %f %s %s")},
  {"pointer",`package main
import "fmt"
type Pair struct{ A int; B string }
func main(){p:=&Pair{3,"y"};panic(fmt.Sprintf("%v",p))}
`},
  {"nested-hook",`package main
import "fmt"
type Word int
func(Word)String()string{return "hook"}
type Pair struct{ A Word; B string }
func main(){p:=Pair{3,"y"};panic(fmt.Sprintf("%v",p))}
`},
  {"dynamic",`package main
import "fmt"
func main(){var x any=3;panic(fmt.Sprintf("%v",x))}
`},
  {"defer",strings.Replace(typedIRPlainPanicValueSprintfProgram,"if fail{","defer func(){println(\"pending\")}();if fail{",1)},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=readableStraightActualSource(t,row.source)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err==nil&&q!=nil{
    if imported,e:=q.actualStockPackage("fmt");e==nil{
     for _,owner:=range p.Packages[1:]{
      if owner.Source!=nil&&typedIRPlainPanicSimpleSprintfLeaf(p,q,owner.Source.Type,imported){t.Fatal("unproved neighbor received new no-unwind authority")}
     }
    }
    err=emitTypedIR(p,q)
   }
   if err==nil||!strings.Contains(err.Error(),"requires the unwind owner"){t.Fatal("different adjacent refusal",err)}
  })
 }
}

// Pinned complete Go commands, not selected declarations or rewritten
// successful paths. The original failure branches must still emit the
// actual non-unwinding panic calls; native and Rust are run only after
// source-first admission has succeeded for each public naming layout.
func TestTypedIRUntouchedOfficialGenericSprintfPanicCommands(t *testing.T){
 for _,row:=range []struct{name,path,blob string;length,panicSites int}{
  {"list","typeparam/list.go","34ad71c4999a3fb9cc44e35140ddfea74ca6d1d4",2477,6},
  {"combine","typeparam/combine.go","361708f1ebb1df0ea3a1678de8b3f7b32be24aca",1494,4},
 }{
  t.Run(row.name,func(t *testing.T){
   module:="example.invalid/official-typeparam-"+row.name
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalStockFmt:true,
    sourceLoader:func(t *testing.T)map[string]string{
     t.Helper()
     raw:=typedIRReadablePinnedOfficialSource(t,row.path,row.blob)
     if len(raw)!=row.length{t.Fatal("different untouched Go SDK source")}
     return map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":string(raw)}
    },
    aliases:map[string]string{module:"official_typeparam_"+row.name},packages:map[string]string{"main.go":module},
    expectedStderr:"",
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     t.Helper()
     marker:=[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)")
     for _,dir:=range []string{plain,readable}{
      if bytes.Count(readFile(dir,"src/go/main.rs"),marker)!=row.panicSites{t.Fatal("different exact original diagnostic branches",dir)}
     }
    },
   })
  })
 }
}
