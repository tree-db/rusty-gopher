package compiler

import (
 "fmt"
 "go/types"
 "strings"
 "testing"
)

// Exact ordinary pointer aggregate formatting source admission. The
// existing interface box retains the pointer header, not its old
// pointee; the nil branch precedes the live format-time load.
func TestTypedIRFmtPlainPointerAggregateActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
import "fmt"
type Row struct{N int; Flag bool}
func main(){
 var r *Row
 var a *[2]string
 println(fmt.Sprintf("%v|%v",r,a))
 r=&Row{1,true}
 a=&[2]string{"a","b"}
 var rb any=r
 var ab any=a
 r.N=7
 a[1]="z"
 println(fmt.Sprintf("%v|%v",rb,ab))
}
`
 p:=readableStraightActualSource(t,source)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("actual ordinary checked pointer formatter graph",err)}
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary pointer aggregate emission",err)}
 fn:=readableStraightActualFunction(t,p,"main")
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Type==nil||!typedIRFmtPlainPointerProgram(p){t.Fatal("different ordinary pointer owner")}
 for _,typ:=range []types.Type{types.NewPointer(pkg.Type.Scope().Lookup("Row").Type()),types.NewPointer(types.NewArray(types.Typ[types.String],2))}{
  elem,ok:=typedIRFmtPlainPointerAggregate(typ)
  if !ok||elem==nil||!types.Identical(elem,typ.(*types.Pointer).Elem()){t.Fatal("missing exact ordinary static pointer aggregate type")}
 }
 body:=readableStraightFunctionText(t,p,fn)
 for _,marker:=range []string{"if (value).is_nil() { return Ok(b\"<nil>\".to_vec()); }",
  "let fmt_pointee = (value).deref_place().load();","let mut fmt_pointer_out = vec![b'&'];"}{
  if strings.Count(body,marker)!=4{t.Fatal("different exact four lazy ordinary pointer formatter branches",marker,body)}
 }
 if !strings.Contains(body,"vec![b'{']")||!strings.Contains(body,"vec![b'[']"){
  t.Fatal("different existing pointee aggregate formatting",body)
 }
 for _,row:=range []struct{name,directive,typ,extra string}{
  {"plus","%+v","*Row",""},{"width","%4v","*Row",""},{"precision","%.2v","*Row",""},{"syntax","%#v","*Row",""},
  {"named","%v","Named",""},{"scalar","%v","*int",""},{"nested","%v","*Nested",""},
  {"worker","%v","*Row","go worker(); "},
  {"worker-method","%v","*Row","var w Worker;go w.Work(); "},{"worker-indirect","%v","*Row","launch(worker); "},{"unsupported-local-indirect","%v","*Row","f:=worker;go f(); "},
 }{
  t.Run(row.name,func(t *testing.T){
   source:="package main\nimport \"fmt\"\ntype Row struct{N int}\ntype Named *Row\ntype Nested struct{P *int}\ntype Worker struct{}\nfunc (Worker) Work(){}\nfunc worker(){}\nfunc render(p "+row.typ+")string{return fmt.Sprintf("+fmt.Sprintf("%q",row.directive)+",p)}\nfunc main(){"+row.extra+"var p "+row.typ+";println(render(p))}\n"
   if row.name=="worker-indirect"{source=strings.Replace(source,"func worker(){}\n","func worker(){}\nfunc launch(fn func()){go fn()}\n",1)}
   p:=readableStraightActualSource(t,source)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err==nil{err=emitTypedIR(p,q)}
   if err==nil{t.Fatal("adjacent unsupported pointer formatter gained authority",row.name)}
   if strings.HasPrefix(row.name,"worker")&&typedIRFmtPlainPointerProgram(p){t.Fatal("actual worker acquired ordinary pointer receipt")}
   if row.name=="worker-indirect"{
    actual:=false
    for _,fn:=range p.Functions{if fn!=nil{for _,block:=range fn.Blocks{for _,op:=range block.Instrs{if op.Op==IRGoIndirect{actual=true}}}}}
    if !actual{t.Fatal("missing actual lowered immutable-parameter indirect worker",err)}
   }
   if row.name=="unsupported-local-indirect"&&!strings.Contains(err.Error(),"go indirect invocation requires an immutable checked function parameter"){
    t.Fatal("different existing local indirect source refusal",err)
   }
  })
 }
 // A real checked pointer method set must remain outside the new
 // scalar-data receipt (existing independently proved methods own
 // their own formatting behavior).
 methodSource:=`package main
type Row struct{N int}
func (p *Row) String()string{return "custom"}
func main(){}
`
 m:=readableStraightActualSource(t,methodSource)
 mp:=m.SourcePackage(m.Function(m.Entry).Package)
 if mp==nil||mp.Type==nil{t.Fatal("actual checked method source")}
 if _,ok:=typedIRFmtPlainPointerAggregate(types.NewPointer(mp.Type.Scope().Lookup("Row").Type()));ok{
  t.Fatal("custom pointer method acquired static aggregate formatting authority")
 }
}
