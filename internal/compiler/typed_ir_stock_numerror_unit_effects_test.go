package compiler

import (
 "fmt"
 "go/ast"
 "os"
 "path/filepath"
 "strings"
 "reflect"
 "go/types"
 "testing"
)

// Independent, neutral same-package original Test surface. The selected
// stock parser and scalar formatter helpers are ordinary source, not
// supplied adapters. The actual external Test root receiver and its
// ordered error pack must be proved from the complete lowered graph.
const typedIRNumErrorNeutralUnitProd = `package radix
import ("strconv";"fmt")
func Read(s string)(uint64,error){return strconv.ParseUint(s,7,64)}
func Render(n uint64)string{return fmt.Sprintf("%X",n)}
`
const typedIRNumErrorNeutralUnitTests = `package radix
import "testing"
func TestDigits(t *testing.T){
 cases:=[]struct{raw string;want uint64;bad bool}{
  {"10",7,false},{"6",6,false},{"123",66,false},{"8",0,true},
  {"66666666666666666666666666666666666666666666",0,true},
 }
 for _,row:=range cases{
  value,err:=Read(row.raw)
  if row.bad {
   if err==nil {t.Errorf("wanted failure for %s",row.raw)}
  }else{
   if err!=nil {t.Errorf("unexpected failure for %s: %v",row.raw,err)}
   if value!=row.want {t.Errorf("%s got %d want %d",row.raw,value,row.want)}
  }
 }
}
func TestRender(t *testing.T){
 for _,row:=range []struct{number uint64;want string}{{0,"0"},{7,"7"},{26,"1A"}}{
  value:=Render(row.number)
  if value!=row.want {t.Errorf("%d got %s want %s",row.number,value,row.want)}
 }
}
`

func TestTypedIRNumErrorOrdinaryUnitCompositionProductionParity(t *testing.T){
 typedIRMathPureOriginalUnitParity(t,func(t *testing.T)typedIRMathUnitFixture{
  const module="example.invalid/returned-unit-radix"
  return typedIRMathUnitFixture{
   source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","radix.go":typedIRNumErrorNeutralUnitProd,"cases_test.go":typedIRNumErrorNeutralUnitTests},
   roots:map[string]typedIRMathUnitTestRoot{
    "TestDigits":{Name:"TestDigits",Package:module,Go:"cases_test.go"},
    "TestRender":{Name:"TestRender",Package:module,Go:"cases_test.go"},
   },
   nativePackage:module,stockIter:true,
  }
 })
}

func typedIRNumErrorNeutralUnitInventory(t *testing.T,prod,tests string)(*IRProgram,*typedIRInstanceBindings,*typedIRInterfacePlanner,error){
 t.Helper()
 dir:=t.TempDir()
 const module="example.invalid/returned-unit-source"
 for n,v:=range map[string]string{"go.mod":"module "+module+"\n\ngo 1.23\n","radix.go":prod,"cases_test.go":tests}{
  if e:=os.WriteFile(filepath.Join(dir,n),[]byte(v),0600);e!=nil{t.Fatal(e)}
 }
 p,e:=loadTypedIR(dir,".","unit");if e!=nil{return nil,nil,nil,e}
 roots:=[]typedIRRoot{};for _,r:=range p.TestRoots{roots=append(roots,typedIRRoot{Func:r.Object})}
 b,e:=prepareTypedIRReachableFunctions(p,roots...);if e!=nil{return nil,nil,nil,e}
 if e=lowerTypedIRInstances(p,b);e!=nil{return nil,nil,nil,e}
 inventory,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{return nil,nil,nil,e}
 return p,b,inventory.q,nil
}
func TestTypedIRNumErrorOrdinaryUnitProvisionalSourceAndAdjacentRefusals(t *testing.T){
 typedIRMathPureTestProfile(t)
 const call=`t.Errorf("unexpected failure for %s: %v",row.raw,err)`
 changed:=func(old,new string)string{if strings.Count(typedIRNumErrorNeutralUnitTests,old)!=1{t.Fatal("missing neutral control source")};return strings.Replace(typedIRNumErrorNeutralUnitTests,old,new,1)}
 for _,row:=range []struct{name,prod,source string;want bool}{
  {"actual unit source",typedIRNumErrorNeutralUnitProd,changed(" cases:=[]struct"," var spare error;_ = spare\n cases:=[]struct"),true},
  {"distinct lexical sample",typedIRNumErrorNeutralUnitProd,changed("value,err:=Read(row.raw)","raw:=row.raw;value,err:=Read(raw)"),true},
  {"private unrelated nil error",typedIRNumErrorNeutralUnitProd,changed(call,`var unrelated error;t.Errorf("unexpected failure for %s: %v",row.raw,unrelated)`),false},
  {"retained explicit spread",typedIRNumErrorNeutralUnitProd,changed(call,`args:=[]any{row.raw,err};t.Errorf("unexpected failure for %s: %v",args...)`),false},
  {"unnominated formatted directive",typedIRNumErrorNeutralUnitProd,changed(call,`t.Errorf("unexpected failure for %s: %+v",row.raw,err)`),false},
  {"mixed discarded parser factory",strings.Replace(typedIRNumErrorNeutralUnitProd,"return strconv.ParseUint(s,7,64)","_,_=strconv.Atoi(s);return strconv.ParseUint(s,7,64)",1),typedIRNumErrorNeutralUnitTests,false},
 }{
  t.Run(row.name,func(t *testing.T){
   p,b,q,e:=typedIRNumErrorNeutralUnitInventory(t,row.prod,row.source)
   if e!=nil||p==nil||b==nil||q==nil{t.Fatal("actual Go-valid selected original unit graph",e)}
   // Test root source objects are already authenticated by the loader.
   // Deliberately preserve the pre-bind phase used by inventory.finish.
   before:=append([]IRTestRoot(nil),p.TestRoots...)
   e=q.withNativeReturnFamilyProof(func()error{
    stock,e:=q.actualStockPackage("strconv");if e!=nil{return e}
    origin,_:=stock.Scope().Lookup("ParseUint").(*types.Func)
    got,e:=prepareTypedIRNumErrorUnitEffects(q,origin)
    if row.want{
     if e!=nil||got==nil||len(got.producers)!=1||len(got.sites)!=5{return fmt.Errorf("different actual source effect census: %v",e)}
     count:=0;for _,s:=range got.sites{if s.errorf!=nil{count+=len(s.errorf.tuples)}}
     if count!=1{return fmt.Errorf("different actual unit returned-error source count")}
     if row.name=="actual unit source"{
      var receipt *typedIRNumErrorUnitErrorfReceipt
      for _,site:=range got.sites{if site.errorf!=nil&&len(site.errorf.tuples)!=0{receipt=site.errorf}}
      if receipt==nil{return fmt.Errorf("missing source copy control error receipt")}
      var id *ast.Ident
      for j:=range receipt.tuples{id,_=ast.Unparen(receipt.sourceCall.Args[j+1]).(*ast.Ident)}
      if id==nil{return fmt.Errorf("missing actual lexical error contact")}
      var spare *types.Var
      ast.Inspect(receipt.f.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.Ident);ok{if v,ok:=receipt.source.Info.Defs[x].(*types.Var);ok&&v.Name()=="spare"{spare=v}};return true})
      old:=receipt.source.Info.Uses[id]
      if old==nil||spare==nil||old==spare||!types.Identical(old.Type(),spare.Type()){return fmt.Errorf("missing distinct actual same-type lexical copy control")}
      receipt.source.Info.Uses[id]=spare
      rejected:=receipt.revalidateSource()
      receipt.source.Info.Uses[id]=old
      if rejected==nil||receipt.revalidateSource()!=nil{return fmt.Errorf("copied source lexical error retarget acquired authority")}
     }
    }else if e==nil||got!=nil{return fmt.Errorf("adjacent source incorrectly acquired unit returned effects")}
    return nil
   })
   if e!=nil{t.Fatal(e)}
   if q.stock!=nil||q.nativeReturned!=nil||len(q.fmtPieces)!=0||!reflect.DeepEqual(before,p.TestRoots){
    t.Fatal("report-only source observation mutated stock/family/formatter/root ownership")
   }
   if e=bindTypedIRTestRoots(p,b);e!=nil{t.Fatal("actual normal Test root bind",e)}
   if e=verifyTypedIR(p);e!=nil{t.Fatal("invalid actual bound lowered source",e)}
  })
 }
}
