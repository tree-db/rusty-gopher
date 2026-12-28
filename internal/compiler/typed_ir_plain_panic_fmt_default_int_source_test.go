package compiler

import (
 "fmt"
 "go/types"
 "strings"
 "testing"
)

// The exact ordinary fmt leaf already supports decimal integer formatting.
// A plain default directive on the same checked predeclared int has no
// callback; do not infer unwind authority from other static scalar types.
func TestTypedIRPlainPanicFmtDefaultIntLeafActualSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 sourceFor:=func(typ,directive string)string{
  return "package main\nimport \"fmt\"\ntype Word int\nfunc value(n "+typ+") "+typ+" {return n}\nfunc render(n "+typ+")string{return fmt.Sprintf("+fmt.Sprintf("%q",directive)+",value(n))}\nfunc fail(n "+typ+"){panic(render(n))}\nfunc main(){fail(3)}\n"
 }
 prepare:=func(source string)(*IRProgram,*typedIRInterfacePlanner,*types.Package,*types.Package){
  t.Helper()
  p:=readableStraightActualSource(t,source)
  q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||stock==nil||!stock.matches(p,q){t.Fatal("different actual checked fmt graph",err)}
  entry:=p.Function(p.Entry)
  pkg:=p.SourcePackage(entry.Package)
  if pkg==nil||pkg.Type==nil||len(pkg.Type.Imports())!=1||pkg.Type.Imports()[0].Path()!="fmt"{t.Fatal("different actual checked fmt source owner")}
  return p,q,pkg.Type,pkg.Type.Imports()[0]
 }
 for _,row:=range []struct{typ,directive string;allowed bool}{
  {"int","%v",true},{"int","%d",true},{"int64","%d",true},
  {"int64","%v",false},{"Word","%v",false},{"int","%+v",false},{"int","%4v",false},{"int","%.2v",false},
 }{
  t.Run(row.typ+"/"+row.directive,func(t *testing.T){
   p,q,owner,imported:=prepare(sourceFor(row.typ,row.directive))
   fail:=readableStraightActualFunction(t,p,"fail")
   leaf:=typedIRPlainPanicFmtLeaf(p,q,owner,imported)
   scope:=typedIRPlainStringPanicScope(p,q,fail)
   if leaf!=row.allowed||(scope==nil)!=row.allowed{t.Fatal("different exact checked no-unwind integer leaf",leaf,scope)}
   if row.allowed{
    if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary checked no-unwind source emission",err)}
    render:=readableStraightActualFunction(t,p,"render")
    body:=readableStraightFunctionText(t,p,render)
    marker:=fmt.Sprintf("verb: %du8, flags: 0u8, width: None, precision: None",row.directive[1])
    if strings.Count(body,marker)!=1{t.Fatal("different exact existing formatting piece",body)}
   }else if scope==nil||!strings.Contains(scope.Error(),"opaque imported package fmt requires the unwind owner"){
    t.Fatal("different adjacent no-unwind refusal",scope)
   }
  })
 }
}
