package compiler

import(
 "go/ast"
 "go/parser"
 "go/token"
 "reflect"
 "testing"
)

// Unchanged Go1.26.3 generic type-switch command. The original invokes
// f[int] and f[float64] with both concrete method owners, matching the
// interface whose method returns the actual type argument. The SDK
// output fixture, not a rewritten expected computation, is checked.
func TestTypedIRUntouchedOfficialTypeparamTypeswitch5CurrentCLIParity(t *testing.T){
 const module="example.test/official_typeparam_typeswitch5"
 const expected="fooer 6\nother\nother\nfooer 9\n"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  sourceLoader:func(t *testing.T)map[string]string{
   t.Helper()
   raw:=typedIRReadablePinnedOfficialSource(t,"typeparam/typeswitch5.go","ac52adbdd0709f71c78d598495d8bfddeadce293")
   out:=typedIRReadablePinnedOfficialSource(t,"typeparam/typeswitch5.out","64aa940516e12cf0ed5e450d0658af8e06d2a26c")
   if len(raw)!=559||string(out)!=expected{t.Fatal("different pinned original generic type-switch source/output")}
   f,err:=parser.ParseFile(token.NewFileSet(),"typeswitch5.go",raw,0)
   if err!=nil||len(f.Imports)!=0{t.Fatal("different actual original no-import generic type-switch source",err)}
   funcs:=[]string{}
   instances:=map[string]int{}
   switches,methodReturns,prints:=0,0,0
   ast.Inspect(f,func(n ast.Node)bool{
    switch x:=n.(type){
    case *ast.FuncDecl:
     funcs=append(funcs,x.Name.Name)
     if x.Recv!=nil&&x.Name.Name=="foo"{methodReturns++}
    case *ast.TypeSwitchStmt:switches++
    case *ast.CallExpr:
     if id,ok:=x.Fun.(*ast.Ident);ok&&id.Name=="println"{prints++}
     if idx,ok:=x.Fun.(*ast.IndexExpr);ok{
      id,fn:=idx.X.(*ast.Ident);arg,typ:=idx.Index.(*ast.Ident)
      if fn&&typ&&id.Name=="f"{instances[arg.Name]++}
     }
    }
    return true
   })
   if !reflect.DeepEqual(funcs,[]string{"foo","foo","f","main"})||!reflect.DeepEqual(instances,map[string]int{"int":2,"float64":2})||
    switches!=1||methodReturns!=2||prints!=2{
    t.Fatal("different actual generic type-switch source census",funcs,instances,switches,methodReturns,prints)
   }
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","typeswitch5.go":string(raw)}
  },
  aliases:map[string]string{module:"official_typeparam_typeswitch5"},
  packages:map[string]string{"typeswitch5.go":module},
  expectedStderr:expected,
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    if len(readFile(dir,"src/go/typeswitch5.rs"))==0{t.Fatal("empty actual mapped typeswitch5 Rust source")}
   }
  },
 })
}
