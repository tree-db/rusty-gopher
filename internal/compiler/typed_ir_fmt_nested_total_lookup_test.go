package compiler

import(
    "bytes"
    "go/constant"
    "go/types"
    "strings"
    "testing"
)

// This is an ordinary named scalar value method used as a visible
// array/slice child. Both matched table values and numeric fallback
// are reached. No pointer, map escape, recursive callback or recovery.
const typedIRFmtNestedTotalLookupProgram=`package main
import "fmt"
type Grade int
func(g Grade)String()string{
 table:=map[Grade]string{-3:"minus",0:"zero"}
 if text,ok:=table[g];ok{
  return text
 }
 return fmt.Sprintf("grade %d",g)
}
func main(){
 println(fmt.Sprintf("%v",[3]Grade{-3,0,7}))
 println(fmt.Sprintf("%v",[]Grade{4,-3}))
}
`
func TestTypedIRFmtNestedTotalLookupBothLayouts(t *testing.T){
 const module="example.test/nested-total-lookup"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",canonicalStockFmt:true,
  source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","main.go":typedIRFmtNestedTotalLookupProgram},
  aliases:map[string]string{module:"nested_total_lookup"},packages:map[string]string{"main.go":module},
  expectedStderr:"[minus zero grade 7]\n[grade 4 minus]\n",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/main.rs")
    if !bytes.Contains(raw,[]byte("crate::go_fmt_scalar::aggregate_text(")){t.Fatal("missing actual nested value callback",dir)}
   }
  },
 })
}
func TestTypedIRFmtNestedTotalLookupCopiedProof(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRFmtNestedTotalLookupProgram)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("different actual nested total lookup fixture",err)}
 var actual *typedIRDynamicType
 var method *typedIRMethodBinding
 for _,d:=range q.dynamic{
  if d==nil{continue}
  named,ok:=types.Unalias(d.Go).(*types.Named)
  if !ok||named.Obj().Name()!="Grade"{continue}
  key:=q.fmtNestedMethods[d.ID]
  for j:=range d.Methods{
   if d.Methods[j].ID==key&&key!=0{
    if actual!=nil{t.Fatal("different actual selected nested method roster")}
    actual,method=d,&d.Methods[j]
   }
  }
 }
 if actual==nil||method==nil{t.Fatal("missing actual selected nested method")}
 f:=p.Function(q.methodSymbols[method.Selection])
 if f==nil||!typedIRFmtNestedLookupPhysical(p,q,actual,method,f){t.Fatal("missing actual nested total frame proof")}
 check:=func(label string,restore func()){
  t.Helper()
  ordinary:=verifyTypedIR(p)
  fresh:=typedIRFmtNestedLookupPhysical(p,q,actual,method,f)
  restore()
  if ordinary!=nil||fresh||verifyTypedIR(p)!=nil||!typedIRFmtNestedLookupPhysical(p,q,actual,method,f){
   t.Fatal(label,ordinary,fresh)
  }
 }
 var mapKey IRValueID
 var lookupPlace IRPlaceID
 var fallbackBox *IRInstr
 var tableText *IRInstr
 for j:=1;j<len(f.Blocks);j++{
  for k:=range f.Blocks[j].Instrs{
   i:=&f.Blocks[j].Instrs[k]
   switch i.Op{
   case IRComposite:
    if len(i.Inputs)==4&&len(i.CompositeKeys)==0&&i.Index==0{mapKey=i.Inputs[0]}
   case IRMapLookup:
    if len(i.Results)==2&&len(i.Places)==1{lookupPlace=i.Places[0]}
   case IRBox:
    if len(i.Inputs)==1{fallbackBox=i}
   case IRConst:
    if i.Constant!=nil&&i.Constant.Kind()==constant.String&&constant.StringVal(i.Constant)=="minus"{tableText=i}
   }
  }
 }
 if mapKey==0||lookupPlace==0||int(lookupPlace)>=len(f.Places)||fallbackBox==nil||tableText==nil{
  t.Fatal("different actual nested total copied geometry")
 }
 before:=f.Places[lookupPlace]
 if before.Kind!=IRPlaceIndex||before.Index==mapKey||f.Values[before.Index].Type!=f.Values[mapKey].Type{
  t.Fatal("different actual same-type key sample")
 }
 copiedPlace:=before;copiedPlace.Index=mapKey
 f.Places[lookupPlace]=copiedPlace
 check("copied nested map read key",func(){f.Places[lookupPlace]=before})
 term:=f.Blocks[f.Entry].Term
 if term.Kind!=IRBranch||len(term.Targets)!=2{t.Fatal("different actual checked branch")}
 changed:=term
 changed.Targets=[]IRBlockID{term.Targets[1],term.Targets[0]}
 f.Blocks[f.Entry].Term=changed
 check("copied nested lookup branch polarity",func(){f.Blocks[f.Entry].Term=term})
 textOp:=*tableText
 tableText.Constant=constant.MakeString("other")
 check("copied nested table literal value",func(){*tableText=textOp})
 boxOp:=*fallbackBox
 if len(boxOp.Inputs)!=1||boxOp.Inputs[0]==mapKey||f.Values[boxOp.Inputs[0]].Type!=f.Values[mapKey].Type{
  t.Fatal("different actual numeric fallback sample")
 }
 copyBox:=typedIRRecoverCopiedInstruction(boxOp)
 copyBox.Inputs[0]=mapKey
 *fallbackBox=copyBox
 check("copied nested numeric fallback receiver",func(){*fallbackBox=boxOp})
}
func TestTypedIRFmtNestedTotalLookupAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,old,new string}{
  {"mutable-table","if text,ok:=table[g];ok{","table[g]=\"changed\";if text,ok:=table[g];ok{"},
  {"dynamic-key","map[Grade]string","map[any]string"},
  {"recursive-format","grade %d","grade %v"},
  {"panic","return text","panic(\"neighbor\");return text"},
 }{
  t.Run(row.name,func(t *testing.T){
   input:=strings.Replace(typedIRFmtNestedTotalLookupProgram,row.old,row.new,1)
   if input==typedIRFmtNestedTotalLookupProgram{t.Fatal("different adjacent control source")}
   p:=readableStraightActualSource(t,input)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil{return} // another independent ordinary gate may refuse first
   for _,d:=range q.dynamic{
    if d==nil{continue}
    named,ok:=types.Unalias(d.Go).(*types.Named)
    if !ok||named.Obj().Name()!="Grade"{continue}
    for j:=range d.Methods{
     if d.Methods[j].Method!=nil&&d.Methods[j].Method.Name()=="String"&&
      typedIRFmtNestedLookupSource(p,q,d,&d.Methods[j])!=nil{t.Fatal("adjacent source gained total lookup authority")}
    }
   }
  })
 }
}
