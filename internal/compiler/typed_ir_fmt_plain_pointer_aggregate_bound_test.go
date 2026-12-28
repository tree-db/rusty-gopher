package compiler

import (
 "fmt"
 "go/types"
 "strings"
 "testing"
)

// A boxed pointer used only for its checked type name must not grow
// any pointee formatter. Identical shared field types still count at
// each expanded formatter occurrence when default format is demanded.
func TestTypedIRFmtPlainPointerDemandAndBoundedExpansion(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 source:=func(levels int,shared bool,verb string)string{
  var b strings.Builder
  b.WriteString("package main\nimport \"fmt\"\ntype L0 struct{N int}\n")
  for j:=1;j<=levels;j++{
   if shared{fmt.Fprintf(&b,"type L%d struct{A,B []L%d}\n",j,j-1)
   }else{fmt.Fprintf(&b,"type L%d struct{A L%d}\n",j,j-1)}
  }
  fmt.Fprintf(&b,"func main(){var p *L%d;println(fmt.Sprintf(%q,p))}\n",levels,verb)
  return b.String()
 }
 for _,row:=range []struct{name string;levels int;shared bool;verb string;admit,demand bool}{
  {"small-shared-demand",3,true,"%v",true,true},
  {"large-shared-type-only",6,true,"%T",true,false},
  {"large-shared-demand",6,true,"%v",false,false},
  {"deep-type-only",17,false,"%T",true,false},
  {"deep-demand",17,false,"%v",false,false},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=readableStraightActualSource(t,source(row.levels,row.shared,row.verb))
   q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if !row.admit{
    if err==nil{t.Fatal("expanded ordinary pointer formatter exceeded its proof bound")}
    if !strings.Contains(err.Error(),"typed-ir native fmt directive for dynamic"){t.Fatal("different actual excessive pointer formatting refusal",err)}
    return
   }
   if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("actual bounded pointer formatting source",err)}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual bounded pointer formatting emission",err)}
   main:=readableStraightActualFunction(t,p,"main")
   checked:=p.SourcePackage(main.Package)
   name:=fmt.Sprintf("L%d",row.levels)
   if checked==nil||checked.Type==nil||checked.Type.Scope().Lookup(name)==nil{t.Fatal("missing actual checked aggregate type",name)}
   typ:=types.NewPointer(checked.Type.Scope().Lookup(name).Type())
   elem,proved:=q.fmtPlainPointerAggregateProved(p,typ)
   if proved!=row.demand||q.fmtPlainPointerScanned!=row.demand||
      row.demand&&(elem==nil||!types.Identical(elem,typ.Elem())||len(q.fmtPlainPointerRoots)!=1)||
      !row.demand&&len(q.fmtPlainPointerRoots)!=0{t.Fatal("different exact pointer demand and whole-graph census")}
   body:=readableStraightFunctionText(t,p,main)
   got:=strings.Count(body,"let fmt_pointee = (value).deref_place().load();")
   want:=0;if row.demand{want=1}
   if got!=want{t.Fatal("different exact demanded pointer callback count",got,want)}
  })
 }
}

// The fixed dependency capsule owns a separate exact provider census.
// New ordinary formatter planner fields may be recognized only inert;
// no combination, including an isolated flag, can cross this boundary.
func TestTypedIRImportOnlyOrdinaryPointerFormatterMustBeInactive(t *testing.T){
 p:=&IRProgram{}
 q:=&typedIRInterfacePlanner{program:p}
 stock:=&preparedTypedIRStock{program:p,owner:q}
 q.stock=stock
 checkInert:=func(){
  t.Helper()
  rows,err:=typedIRImportOnlyKnownProviders(p,q)
  if err!=nil||len(rows)!=2||rows[0].role!="interface"||rows[0].owner!=q||rows[1].role!="stock"||rows[1].owner!=stock{
   t.Fatal("different fixed capsule inert ordinary pointer formatter census",rows,err)
  }
 }
 checkInert()
 for _,row:=range []struct{name string;scanned,ordinary bool;roots map[IRTypeID]types.Type}{
  {"scanned",true,false,nil},
  {"ordinary",false,true,nil},
  {"demand",false,false,map[IRTypeID]types.Type{1:types.NewStruct(nil,nil)}},
 }{
  t.Run(row.name,func(t *testing.T){
   q.fmtPlainPointerScanned,q.fmtPlainPointerOrdinary,q.fmtPlainPointerRoots=row.scanned,row.ordinary,row.roots
   defer func(){q.fmtPlainPointerScanned,q.fmtPlainPointerOrdinary,q.fmtPlainPointerRoots=false,false,nil}()
   rows,err:=typedIRImportOnlyKnownProviders(p,q)
   if rows!=nil||err==nil||!strings.Contains(err.Error(),"ordinary pointer formatting proof is outside dependency capsule scope"){
    t.Fatal("active ordinary pointer formatter entered fixed capsule",rows,err)
   }
  })
  checkInert()
 }
}
