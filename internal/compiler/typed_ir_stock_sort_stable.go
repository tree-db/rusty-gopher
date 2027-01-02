package compiler

import (
 _ "embed"
 "fmt"
 "go/ast"
 "go/types"
 "reflect"
)

//go:embed runtime/typed_ir_sort_stable_interface.rs
var typedIRStockSortStableRuntime []byte

// Stable uses the same checked concrete receiver and direct one-use box as
// Sort, but not its algorithm. No new provider owner or inactive descriptor.
func(q *typedIRStockSortIntsProvider) interfaceCallOrigin(obj types.Object)*types.Func{
 if q==nil||q.interfaceOrigin==nil||obj==nil{return nil}
 if obj==q.interfaceOrigin{return q.interfaceOrigin}
 f,ok:=obj.(*types.Func)
 if !ok||f==nil||f.Pkg()!=q.interfaceOrigin.Pkg()||f.Name()!="Stable"{return nil}
 if _,_,ok:=typedIRStockSortInterfaceABI(f);!ok{return nil}
 return f
}
func(q *typedIRStockSortIntsProvider) needsStableInterface()bool{
 if q==nil{return false}
 for _,sites:=range q.interfaceSites{for _,r:=range sites{if r.call!=nil&&r.call.origin!=nil&&r.call.origin.Name()=="Stable"{return true}}}
 return false
}
func(q *typedIRStockSortIntsProvider) needsUnstableInterface()bool{
 if q==nil{return false}
 for _,sites:=range q.interfaceSites{for _,r:=range sites{if r.call!=nil&&r.call.origin==q.interfaceOrigin{return true}}}
 return false
}

// Existing selected inventory pins every selected sort source file. Reopen
// those exact authenticated files and additionally match the Stable entry and
// every helper body and ordered lexical callback/call contact in the route.
// This is a source proof only; no other sort operation becomes eligible.
func typedIRStockStableSelectedClosure(s *preparedTypedIRStock,receipts []*typedIRStockInventoryReceipt)error{
 type shape struct{statements int;calls []string}
 expected:=map[string]shape{
  "Stable":{1,[]string{"stable","Len"}},
  "stable":{5,[]string{"insertionSort","insertionSort","symMerge","symMerge"}},
  "insertionSort":{1,[]string{"Less","Swap"}},
  "symMerge":{12,[]string{"int","uint","Less","Swap","int","uint","Less","Swap","int","uint","int","uint","Less","rotate","symMerge","symMerge"}},
  "rotate":{4,[]string{"swapRange","swapRange","swapRange"}},
  "swapRange":{1,[]string{"Swap"}},
 }
 specs:=typedIRStockSortIntsSpecs()
 if s==nil||s.profile==nil||len(receipts)!=len(specs){return fmt.Errorf("missing exact selected Stable inventory")}
 seen:=map[string]bool{}
 for j,spec:=range specs{
  if spec.path!="sort"{continue}
  _,files,err:=typedIRPrivateInitParseSelected(s.profile,spec,receipts[j]);if err!=nil{return err}
  for _,file:=range files{for _,decl:=range file.Decls{
   d,ok:=decl.(*ast.FuncDecl);if !ok||d.Recv!=nil{continue}
   w,ok:=expected[d.Name.Name];if !ok{continue}
   if seen[d.Name.Name]||d.Body==nil||len(d.Body.List)!=w.statements{return fmt.Errorf("different exact selected Stable body %s",d.Name.Name)}
   calls:=[]string{}
   ast.Inspect(d.Body,func(n ast.Node)bool{
    c,ok:=n.(*ast.CallExpr);if !ok{return true}
    switch x:=ast.Unparen(c.Fun).(type){case *ast.Ident:calls=append(calls,x.Name);case *ast.SelectorExpr:calls=append(calls,x.Sel.Name);default:calls=append(calls,"other")};return true
   })
   if !reflect.DeepEqual(calls,w.calls){return fmt.Errorf("different selected Stable callback/helper contact %s",d.Name.Name)}
   seen[d.Name.Name]=true
  }}
 }
 if len(seen)!=len(expected){return fmt.Errorf("different complete selected Stable helper closure")}
 return nil
}
