package compiler

import (
 "go/ast"
 "go/parser"
 "go/token"
 "regexp"
 "testing"
)

// First untouched whole ordinary Go command with buffered named
// channel values returned in a tuple, stored in slices, and passed
// to a detached worker. This is a bounded actual-first acceptance,
// not a general scheduler or unbounded worker-lifetime proof.
func TestTypedIRUntouchedOfficial235WholeCommandParity(t *testing.T){
 const module="example.test/official_235"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",canonicalChannel:true,
  sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"235.go","6745dde41ab7d8560f32e1ee526c1d6efd63f611")
   f,err:=parser.ParseFile(token.NewFileSet(),"235.go",raw,0)
   if err!=nil{t.Fatal("actual original 235 source parse",err)}
   functions:=[]string{}
   workers,sends,receives,expected:=0,0,0,0
   ast.Inspect(f,func(n ast.Node)bool{
    switch x:=n.(type){
    case *ast.FuncDecl:functions=append(functions,x.Name.Name)
    case *ast.GoStmt:
     workers++
     if _,ok:=x.Call.Fun.(*ast.FuncLit);!ok||len(x.Call.Args)!=3{t.Fatal("different exact original channel worker closure")}
    case *ast.SendStmt:sends++
    case *ast.UnaryExpr:if x.Op==token.ARROW{receives++}
    case *ast.AssignStmt:
     if len(x.Lhs)==1&&len(x.Rhs)==1{
      if id,ok:=x.Lhs[0].(*ast.Ident);ok&&id.Name=="OUT"{
       lit,ok:=x.Rhs[0].(*ast.CompositeLit)
       if !ok||expected!=0{t.Fatal("different exact original finite expected sequence")}
       expected=len(lit.Elts)
      }
     }
    }
    return true
   })
   if len(functions)!=3||functions[0]!="M"||functions[1]!="min"||functions[2]!="main"||
    workers!=1||sends!=2||receives!=2||expected!=100{
    t.Fatal("different actual original 235 source census",functions,workers,sends,receives,expected)
   }
   t.Log("exact untouched 235.go: one detached worker formation source, two send and receive source operations, original 100-element self-check; no execution inferred from census")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","main.go":string(raw)}
  },
  aliases:map[string]string{module:"official_235"},
  packages:map[string]string{"main.go":module},
  expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/main.rs")
    for _,name:=range []string{"M","min","main"}{
     pattern:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
     if len(pattern.FindAllIndex(raw,-1))!=1{t.Fatal("missing exact ordinary emitted 235 declaration",name)}
    }
   }
  },
 })
}
