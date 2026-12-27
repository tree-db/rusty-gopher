package compiler

import (
 "go/ast"
 "go/parser"
 "go/token"
 "regexp"
 "testing"
)

// First untouched original recursive pointer-arithmetic command.
// Exact SDK input and ordinary production layouts must admit the
// source before native execution. No recursion, pointer or runtime
// provider authority is created by this acceptance test.
func TestTypedIRUntouchedOfficialPeanoWholeCommandParity(t *testing.T){
 const module="example.test/official_peano"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"peano.go","1102a972444b8f6e1dd39795d93c35ff13a99f78")
   f,err:=parser.ParseFile(token.NewFileSet(),"peano.go",raw,0)
   if err!=nil{t.Fatal("actual original peano source parse",err)}
   funcs:=[]string{}
   recursiveType,arch,newNumber,results:=0,0,0,0
   ast.Inspect(f,func(n ast.Node)bool{
    switch x:=n.(type){
    case *ast.FuncDecl:funcs=append(funcs,x.Name.Name)
    case *ast.TypeSpec:
     if x.Name.Name=="Number"{if p,ok:=x.Type.(*ast.StarExpr);ok{if id,ok:=p.X.(*ast.Ident);ok&&id.Name=="Number"{recursiveType++}}}
    case *ast.SelectorExpr:
     if id,ok:=x.X.(*ast.Ident);ok&&id.Name=="runtime"&&x.Sel.Name=="GOARCH"{arch++}
    case *ast.CallExpr:
     if id,ok:=x.Fun.(*ast.Ident);ok&&id.Name=="new"&&len(x.Args)==1{if a,ok:=x.Args[0].(*ast.Ident);ok&&a.Name=="Number"{newNumber++}}
    case *ast.ValueSpec:
     if len(x.Names)==1&&x.Names[0].Name=="results"&&len(x.Values)==1{
      if lit,ok:=x.Values[0].(*ast.CompositeLit);ok{results=len(lit.Elts)}
     }
    }
    return true
   })
   want:=[]string{"zero","is_zero","add1","sub1","add","mul","fact","gen","count","check","init","main"}
   if len(funcs)!=len(want)||recursiveType!=1||arch!=1||newNumber!=1||results!=13{t.Fatal("different original recursive pointer census",funcs,recursiveType,arch,newNumber,results)}
   for i,n:=range want{if funcs[i]!=n{t.Fatal("different actual original declaration order",funcs)}}
   t.Log("exact untouched peano.go: recursive named pointer, original init and factorial main, actual runtime.GOARCH source and thirteen expected factorial rows; no execution inferred from census")
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","main.go":string(raw)}
  },
  aliases:map[string]string{module:"official_peano"},
  packages:map[string]string{"main.go":module},
  expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/main.rs")
    for _,name:=range []string{"zero","is_zero","add1","sub1","add","mul","fact","gen","count","check","main"}{
     pattern:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
     if len(pattern.FindAllIndex(raw,-1))!=1{t.Fatal("missing exact ordinary emitted peano declaration",name)}
    }
   }
  },
 })
}
