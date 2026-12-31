package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

const typedIRFmtMixedImmutableRangeNeutral = `package main
import "fmt"
type Entry struct { Bits uint64; Other uint64; Datum any; Label string; Extra any }
var rows=[]Entry{{17,18,float32(1.25),"oak",true},{29,30,float64(2.5),"elm","fir"}}
func main(){ for _,entry:=range rows{fmt.Printf("%d|%d|%v|%q|%v\n",entry.Bits,entry.Other,entry.Datum,entry.Label,entry.Extra)} }
`

func typedIRFmtMixedImmutableRangeBound(rows,cols int)string{
 fields:="Datum any"
 for i:=1;i<cols;i++{fields+=fmt.Sprintf("; F%d uint64",i)}
 row:="{7"
 for i:=1;i<cols;i++{row+=fmt.Sprintf(",%d",i)}
 row+="},"
 return "package main\nimport \"fmt\"\ntype Entry struct{"+fields+"}\nvar rows=[]Entry{"+strings.Repeat(row,rows)+"}\nfunc main(){for _,e:=range rows{fmt.Printf(\"%v\\n\",e.Datum)}}\n"
}

func TestTypedIRFmtMixedImmutableRangeFieldSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 base:=typedIRFmtMixedImmutableRangeNeutral
 cases:=[]struct{name,source,why string}{
  {"mixed",base,""},
  {"old-all-interface",typedIRFmtImmutableRangeNeutralSource,""},
  {"bounded64x8",typedIRFmtMixedImmutableRangeBound(64,8),""},
  {"too-many-rows",typedIRFmtMixedImmutableRangeBound(65,8),"different bounded checked initializer"},
  {"too-many-columns",typedIRFmtMixedImmutableRangeBound(2,9),"different bounded record"},
  {"mixed-write",strings.Replace(base,"{fmt.Printf","{entry.Bits=91; fmt.Printf",1),"different range record writer"},
  {"mixed-extra-global",strings.Replace(base,"for _,entry","_ = len(rows); for _,entry",1),"global descriptor has another checked source use"},
  {"mixed-global-write",strings.Replace(base,"for _,entry","rows[0].Bits=91; for _,entry",1),"global descriptor has another checked source use"},
  {"old-all-interface-write",strings.Replace(typedIRFmtImmutableRangeNeutralSource,"{fmt.Printf","{entry.Datum=91; fmt.Printf",1),"different range record writer"},
  {"mixed-alias",strings.Replace(base,"for _,entry:=range rows","alias:=rows; for _,entry:=range alias",1),"different private package global"},
  {"mixed-keyed",strings.Replace(base,"{17,18,float32(1.25),\"oak\",true}","{Other:18,Bits:17,Datum:float32(1.25),Label:\"oak\",Extra:true}",1),"different actual ordered field initializer"},
  {"mixed-nonconstant",strings.Replace(strings.Replace(base,"var rows=","var sampled uint64=17\nvar rows=",1),"{17,18","{sampled,18",1),"different checked regular scalar constant producer"},
  {"mixed-named",strings.Replace(strings.Replace(base,"type Entry","type Distinct uint64\ntype Entry",1),"Bits uint64","Bits Distinct",1),"record has a non-scalar regular field"},
  {"mixed-complex",strings.Replace(strings.Replace(base,"Bits uint64","Bits complex64",1),"%d|%d|","%v|%d|",1),"main.go:5:14: typed IR: typed complex values require the checked ordinary finite-storage and scalar-map ownership profile"},
 }
 for _,tc:=range cases{for _,layout:=range []string{"default","readable"}{t.Run(tc.name+"/"+layout,func(t *testing.T){
  p:=readableStraightActualSource(t,tc.source)
  p.Compiler.typedIRReadableLocals=layout=="readable";p.Compiler.typedIRReadableModules=layout=="readable"
  q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if tc.name=="mixed-complex"{
   // Complex storage is refused earlier than the mixed range proof.
   // This is an independent profile boundary, not a successful
   // completed IR or a rejection by the mixed-range classifier.
   if err==nil||!strings.HasSuffix(err.Error(),tc.why)||q!=nil||stock!=nil{t.Fatal("different earlier complex profile refusal",err)}
   if er:=verifyTypedIR(p);er==nil||er.Error()!="invalid typed IR: missing terminator"{t.Fatal("different incomplete ordinary IR after earlier complex refusal",er)}
   t.Log("actual earlier complex profile refusal (not mixed range proof)",err)
   return
  }
  if er:=verifyTypedIR(p);er!=nil{t.Fatal("actual ordinary verify",er)}
  if tc.why!=""{
   if err==nil||!strings.Contains(err.Error(),"native fmt immutable range field")||!strings.Contains(err.Error(),tc.why){t.Fatal("different actual source refusal",err)}
   t.Log("actual source refusal",err);return
  }
  if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("actual checked mixed range inventory",err)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary mixed range emission",err)}
  t.Log("actual ordinary mixed range emission")
 })}}
}

func TestTypedIRFmtMixedImmutableRangeFieldCopiedSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,true)
 for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
  p:=readableStraightActualSource(t,typedIRFmtMixedImmutableRangeNeutral)
  p.Compiler.typedIRReadableLocals=layout=="readable";p.Compiler.typedIRReadableModules=layout=="readable"
  q,stock,e:=typedIRErrorsJoinPrepareOrdinary(p);if e!=nil||q==nil||stock==nil{t.Fatal("actual ordinary source",e)}
  f:=readableStraightActualFunction(t,p,"main")
  var chosen IRValueID
  var regularPlace IRPlaceID
  for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{if op.Op==IRLoad&&len(op.Places)==1&&len(op.Results)==1{
   pl:=f.Places[op.Places[0]]
   if pl.Kind==IRPlaceField&&len(pl.Field)==1{
    if pl.Field[0]==2{if chosen!=0{t.Fatal("duplicate selected field")};chosen=op.Results[0]}
    if pl.Field[0]==0{if regularPlace!=0{t.Fatal("duplicate regular field")};regularPlace=op.Places[0]}
   }
  }}}
  if chosen==0||regularPlace==0{t.Fatal("missing actual selected/regular field")}
  check:=func()error{
   d,e:=q.nativeFmtDomainCensus(f);if e!=nil{return e}
   d.plan=&typedIRStdCallPlan{kind:typedIRStdPrintf}
   return d.immutableRangeInterfaceField(chosen,d.defs[chosen])
  }
  if e=check();e!=nil{t.Fatal("actual independent field proof",e)}
  original:=f.Places[regularPlace].Field
  f.Places[regularPlace].Field=[]int{1}
  if e=verifyTypedIR(p);e!=nil{t.Fatal("copied same-type regular retarget not ordinary valid",e)}
  if e=check();e==nil{t.Fatal("admitted copied regular source ordinal")}
  f.Places[regularPlace].Field=original
  if e=verifyTypedIR(p);e!=nil{t.Fatal("restored regular source",e)}
  if e=check();e!=nil{t.Fatal("restored regular proof",e)}
  info:=p.SourcePackage(f.Package).Info
  var regularSelector *ast.SelectorExpr
  ast.Inspect(f.Body,func(n ast.Node)bool{
   if x,ok:=n.(*ast.SelectorExpr);ok&&p.SpanNode(x)==f.Places[regularPlace].Span{
    if regularSelector!=nil{t.Fatal("duplicate checked regular selector")};regularSelector=x
   }
   return true
  })
  if regularSelector==nil{t.Fatal("missing checked regular selector")}
  tv,ok:=info.Types[regularSelector]
  if !ok||tv.Type==nil{t.Fatal("missing actual checked regular selector type")}
  delete(info.Types,regularSelector)
  if e=check();e==nil{t.Fatal("admitted copied absent checked selector type")}
  info.Types[regularSelector]=tv
  if e=verifyTypedIR(p);e!=nil{t.Fatal("restored checked selector type",e)}
  if e=check();e!=nil{t.Fatal("restored checked selector proof",e)}
  var producer *IRInstr
  for _,fn:=range p.Functions{if fn==nil||!fn.InitOwner{continue}
   for i:=1;i<len(fn.Blocks);i++{for j:=range fn.Blocks[i].Instrs{
    op:=&fn.Blocks[i].Instrs[j]
    if op.Op==IRConst&&op.Constant!=nil&&op.Constant.Kind()==constant.Int&&constant.Compare(op.Constant,token.EQL,constant.MakeInt64(17))&&types.Identical(p.Types[op.Type].Go,types.Typ[types.Uint64]){
     if producer!=nil{t.Fatal("duplicate actual scalar constant")};producer=op
    }
   }}
  }
  if producer==nil{t.Fatal("missing actual regular scalar const")}
  old:=producer.Constant
  producer.Constant=constant.MakeUint64(19)
  if e=verifyTypedIR(p);e!=nil{t.Fatal("copied constant not ordinary valid",e)}
  if e=check();e==nil||!strings.Contains(e.Error(),"different checked regular scalar constant producer"){t.Fatal("different copied regular scalar refusal",e)}
  producer.Constant=old
  if e=verifyTypedIR(p);e!=nil{t.Fatal("restored scalar constant",e)}
  if e=check();e!=nil{t.Fatal("restored scalar proof",e)}
  t.Log("ordinary-valid copied regular source ordinal and constant rejected and restored")
 })}
}
