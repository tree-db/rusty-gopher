package compiler

import(
 "go/ast"
 "go/parser"
 "go/token"
 "reflect"
 "testing"
)

// Unchanged Go1.26.3 constrained generic type-switch command. Its
// multitype case uses the original interface value for method dispatch,
// including concrete/interface type arguments and an instantiated duplicate.
// The SDK output fixture is the unchanged oracle.
func TestTypedIRUntouchedOfficialTypeparamTypeswitch4CurrentCLIParity(t *testing.T){
 const module="example.test/official_typeparam_typeswitch4"
 const expected="other 6\nT/myint32 7\nT/myint32 8\nT/myint32 9\nT/myint32 10\nother 42\nT/myint32 10\nother 11\nT/myint32 12\n"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  sourceLoader:func(t *testing.T)map[string]string{
   t.Helper()
   raw:=typedIRReadablePinnedOfficialSource(t,"typeparam/typeswitch4.go","3fdf5527202ef3c75808e90ab68252b032621a1d")
   out:=typedIRReadablePinnedOfficialSource(t,"typeparam/typeswitch4.out","b98f0743c2ea18ed2cae5be0bbbb094ca2453ea4")
   if len(raw)!=813||string(out)!=expected{t.Fatal("different pinned original constrained generic type-switch source/output")}
   f,err:=parser.ParseFile(token.NewFileSet(),"typeswitch4.go",raw,0)
   if err!=nil||len(f.Imports)!=0{t.Fatal("different actual original no-import generic type-switch source",err)}
   funcs:=[]string{}
   instances:=map[string]int{}
   switches,typedCases,dispatches,prints:=0,0,0,0
   ast.Inspect(f,func(n ast.Node)bool{
    switch x:=n.(type){
    case *ast.FuncDecl:funcs=append(funcs,x.Name.Name)
    case *ast.TypeSwitchStmt:switches++
    case *ast.CaseClause:
     if len(x.List)==2{typedCases++}
    case *ast.CallExpr:
     if id,ok:=x.Fun.(*ast.Ident);ok&&id.Name=="println"{prints++}
     if sel,ok:=x.Fun.(*ast.SelectorExpr);ok&&sel.Sel.Name=="foo"{dispatches++}
     if idx,ok:=x.Fun.(*ast.IndexExpr);ok{
      id,fn:=idx.X.(*ast.Ident);arg,typ:=idx.Index.(*ast.Ident)
      if fn&&typ&&id.Name=="f"{instances[arg.Name]++}
     }
    }
    return true
   })
   if !reflect.DeepEqual(funcs,[]string{"foo","foo","foo","bar","f","main"})||
    !reflect.DeepEqual(instances,map[string]int{"myfloat":3,"myint32":1,"myint":2,"I":1,"J":2})||
    switches!=1||typedCases!=1||dispatches!=2||prints!=2{
    t.Fatal("different actual constrained generic type-switch source census",funcs,instances,switches,typedCases,dispatches,prints)
   }
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","typeswitch4.go":string(raw)}
  },
  aliases:map[string]string{module:"official_typeparam_typeswitch4"},
  packages:map[string]string{"typeswitch4.go":module},
  expectedStderr:expected,
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    if len(readFile(dir,"src/go/typeswitch4.rs"))==0{t.Fatal("empty actual mapped typeswitch4 Rust source")}
   }
  },
 })
}
