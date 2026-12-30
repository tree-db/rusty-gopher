package compiler

import(
    "bytes"
    "go/types"
    "strings"
    "testing"
)

// Independent neutral combines all three separately proved total
// formatting domains. Both nil and actual returned stock errors are
// formatted, the nested total value method takes known and fallback
// paths, and a distinct selected branch panics with the same values.
const typedIRPlainPanicTotalFmtProgram=`package main
import("errors";"fmt")
type Grade int
func(g Grade)String()string{
 table:=map[Grade]string{-3:"minus",0:"zero"}
 if text,ok:=table[g];ok{return text}
 return fmt.Sprintf("grade %d",g)
}
func maybe[T any](fail bool)error{
 if fail{return errors.New("lost")}
 return nil
}
func main(){
 err:=maybe[int](true)
 empty:=maybe[string](false)
 left:=[]Grade{-3,0}
 right:=[]Grade{9}
 if err!=nil{println(fmt.Sprintf("%v",err))}
 if empty==nil{println(fmt.Sprintf("%v",empty))}
 if left[0]==-3{println(fmt.Sprintf("%v %v",left,right))}
 if left[0]!=-3{panic(fmt.Sprintf("%v %v",left,right))}
}
`
func TestTypedIRPlainPanicTotalFmtBothLayouts(t *testing.T){
 const module="example.test/plain-panic-total-fmt"
 for _,row:=range []struct{name,source,stderr string;status int}{
  {"normal",typedIRPlainPanicTotalFmtProgram,"lost\n<nil>\n[minus zero] [grade 9]\n",0},
  {"fatal",strings.Replace(typedIRPlainPanicTotalFmtProgram,"left[0]!=-3","left[0]==-3",1),"lost\n<nil>\n[minus zero] [grade 9]\npanic: [minus zero] [grade 9]\n",2},
 }{
  t.Run(row.name,func(t *testing.T){
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalStockFmt:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":row.source},
    aliases:map[string]string{module:"plain_panic_total_fmt"},packages:map[string]string{"main.go":module},
    expectedStderr:row.stderr,expectedExit:row.status,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     t.Helper()
     marker:=[]byte("crate::typed_ir_runtime::write_bytes(&go_panic_message)")
     for _,dir:=range []string{plain,readable}{
      raw:=readFile(dir,"src/go/main.rs")
      if bytes.Count(raw,marker)!=1||!bytes.Contains(raw,[]byte("crate::go_fmt_scalar::aggregate_text(")){
       t.Fatal("different actual total nested formatter/panic roster",dir)
      }
     }
    },
   })
  })
 }
}
func TestTypedIRPlainPanicTotalFmtCopiedReceipt(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRPlainPanicTotalFmtProgram)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual total fmt source",err)}
 f:=p.Function(p.Entry);src:=p.SourcePackage(f.Package)
 imported,e:=q.actualStockPackage("fmt")
 if e!=nil||src==nil||imported==nil||!typedIRPlainPanicTotalFmtLeaf(p,q,src.Type,imported){t.Fatal("missing actual total fmt import receipt",e)}
 check:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  fresh:=typedIRPlainPanicTotalFmtLeaf(p,q,src.Type,imported)
  restore()
  if ordinary!=nil||fresh||verifyTypedIR(p)!=nil||!typedIRPlainPanicTotalFmtLeaf(p,q,src.Type,imported){
   t.Fatal(label,ordinary,fresh)
  }
 }
 origin:=imported.Scope().Lookup("Sprintf")
 defs:=map[IRValueID]*IRInstr{}
 for j:=1;j<len(f.Blocks);j++{
  for k:=range f.Blocks[j].Instrs{
   i:=&f.Blocks[j].Instrs[k];for _,id:=range i.Results{defs[id]=i}
  }
 }
 var errorsPlaces []IRPlaceID
 var packedPair *IRInstr
 for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
  if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].Object!=origin||len(i.Inputs)!=2{continue}
  pack:=defs[i.Inputs[1]]
  if pack==nil||pack.Op!=IRComposite{t.Fatal("different actual fmt pack")}
  if len(pack.Inputs)==2&&packedPair==nil{packedPair=pack}
  if len(pack.Inputs)!=1{continue}
  box:=defs[pack.Inputs[0]]
  if box==nil||len(box.Inputs)!=1{t.Fatal("different actual fmt interface sample")}
  typ,e:=irInterfaceValueType(p,f,box.Inputs[0])
  if e!=nil||!types.Identical(typ,types.Universe.Lookup("error").Type()){continue}
  load:=defs[box.Inputs[0]]
  if load==nil||load.Op!=IRLoad||len(load.Places)!=1{t.Fatal("different actual error source load")}
  errorsPlaces=append(errorsPlaces,load.Places[0])
 }}
 if len(errorsPlaces)!=2||packedPair==nil{t.Fatal("different actual error/nested fmt roster")}
 a,b:=errorsPlaces[0],errorsPlaces[1]
 prior,other:=f.Places[a],f.Places[b]
 if a==b||prior.Symbol==other.Symbol||prior.Type!=other.Type||prior.Kind!=IRPlaceSymbol||other.Kind!=IRPlaceSymbol{
  t.Fatal("different actual same-type error source slots")
 }
 retarget:=prior;retarget.Symbol=other.Symbol
 f.Places[a]=retarget
 check("copied error sample reads different same-typed local",func(){f.Places[a]=prior})
 priorPack:=*packedPair
 if len(priorPack.Inputs)!=2||priorPack.Inputs[0]==priorPack.Inputs[1]||
  f.Values[priorPack.Inputs[0]].Type!=f.Values[priorPack.Inputs[1]].Type{t.Fatal("different actual same-type nested pack")}
 changedPack:=typedIRRecoverCopiedInstruction(priorPack)
 changedPack.Inputs[0],changedPack.Inputs[1]=changedPack.Inputs[1],changedPack.Inputs[0]
 *packedPair=changedPack
 check("copied nested formatter argument order",func(){*packedPair=priorPack})
 var method *IRFunction
 for _,actual:=range q.dynamic{
  if actual==nil{continue}
  named,ok:=types.Unalias(actual.Go).(*types.Named)
  if !ok||named.Obj().Name()!="Grade"{continue}
  key:=q.fmtNestedMethods[actual.ID]
  for _,m:=range actual.Methods{if key!=0&&m.ID==key{method=p.Function(q.methodSymbols[m.Selection])}}
 }
 if method==nil||method.Entry==0{t.Fatal("missing actual nested method frame")}
 term:=method.Blocks[method.Entry].Term
 if term.Kind!=IRBranch||len(term.Targets)!=2{t.Fatal("different actual nested branch")}
 changed:=term;changed.Targets=[]IRBlockID{term.Targets[1],term.Targets[0]}
 method.Blocks[method.Entry].Term=changed
 check("copied selected total nested method branch",func(){method.Blocks[method.Entry].Term=term})
}
func TestTypedIRPlainPanicTotalFmtAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
  {"dynamic-user-error",strings.Replace(strings.Replace(typedIRPlainPanicTotalFmtProgram,"func main(){","type custom struct{};func(custom)Error()string{return \"custom\"};func main(){",1),"err:=maybe[int](true)","var err error=custom{}",1)},
  {"different-directive",strings.Replace(typedIRPlainPanicTotalFmtProgram,"Sprintf(\"%v\",err)","Sprintf(\"%s\",err)",1)},
  {"same-block-write",strings.Replace(typedIRPlainPanicTotalFmtProgram,"if err!=nil{println","if err!=nil{err=empty;println",1)},
  {"defer",strings.Replace(typedIRPlainPanicTotalFmtProgram,"func main(){","func main(){defer func(){}()",1)},
 }{
  t.Run(row.name,func(t *testing.T){
   if row.source==typedIRPlainPanicTotalFmtProgram{t.Fatal("different adjacent source")}
   p:=readableStraightActualSource(t,row.source)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil{return}
   f:=p.Function(p.Entry);src:=p.SourcePackage(f.Package)
   imported,e:=q.actualStockPackage("fmt")
   if e!=nil||src==nil||imported==nil{t.Fatal("different adjacent fmt import",e)}
   if typedIRPlainPanicTotalFmtLeaf(p,q,src.Type,imported){t.Fatal("adjacent source received total formatting authority")}
  })
 }
}

const typedIRTotalFmtOfficialGraphModule="example.test/official-graph"

func typedIRTotalFmtOfficialGraphSource(t *testing.T)string{
 t.Helper()
 raw:=typedIRReadablePinnedOfficialSource(t,"typeparam/graph.go","544318647b9e449f167e78b41ebcbbe5e62d4920")
 if len(raw)!=5864{t.Fatal("different exact unchanged Go SDK graph.go size")}
 return string(raw)
}

// Unchanged complete generic shortest-path command. Its growing
// append observations are qualified only under the authentic Go heap
// profile in default naming; source-first precedes native Go with the
// matching allocator flag and Go-free generated Rust Debug/Release.
func TestTypedIRUntouchedOfficialTypeparamGraphExactHeapSourceFirst(t *testing.T){
 typedIRNumericProductionParityExactHeapSourceFirst(t,typedIRTotalFmtOfficialGraphModule,typedIRTotalFmtOfficialGraphSource,"","")
}

// Preserve the measured ordinary empty-profile boundary in both
// public naming layouts. No runtime or readable heap claim here.
func TestTypedIRUntouchedOfficialTypeparamGraphDefaultSourceRefusal(t *testing.T){
 const module=typedIRTotalFmtOfficialGraphModule
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  sourceLoader:func(t *testing.T)map[string]string{
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":typedIRTotalFmtOfficialGraphSource(t)}
  },
  aliases:map[string]string{module:"official_graph"},packages:map[string]string{"main.go":module},
  expectedSourceRefusal:&typedIRReadableNamingSourceRefusal{
   Code:"typed-ir-unsupported",Path:"main.go",Line:212,Column:11,
   Detail:"typed memory: append needs the authenticated Go target heap-growth profile",
  },
 })
}
