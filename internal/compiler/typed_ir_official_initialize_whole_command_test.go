package compiler

import (
 "go/ast"
 "go/parser"
 "go/token"
 "regexp"
 "testing"
)

// First actual ordinary whole-command attempt for unchanged package
// initialization and alias preservation. Its reflect.DeepEqual checks
// are part of the original, not replaced or bypassed by this witness.
// Any production source refusal remains a distinct frozen red result.
func TestTypedIRUntouchedOfficialInitializeWholeCommandParity(t *testing.T) {
 const module="example.test/official_initialize"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"initialize.go","bbf73d9464e96154baa8e7a3ef802b2b50b73ae1")
   f,err:=parser.ParseFile(token.NewFileSet(),"initialize.go",raw,0)
   if err!=nil{t.Fatal("actual original initialize source parse",err)}
   functions:=[]string{}
   rows:=-1
   ast.Inspect(f,func(n ast.Node)bool{
    switch x:=n.(type){
    case *ast.FuncDecl:
     functions=append(functions,x.Name.Name)
    case *ast.ValueSpec:
     if len(x.Names)==1&&x.Names[0].Name=="same"&&len(x.Values)==1{
      lit,ok:=x.Values[0].(*ast.CompositeLit)
      if !ok||rows!=-1{t.Fatal("different original initialization assertion table")}
      rows=len(lit.Elts)
     }
    }
    return true
   })
   expected:=[]string{"f7","f8","m8","f10","f12","f15","main"}
   if len(functions)!=len(expected)||rows!=16{t.Fatal("different exact original initialization source census",functions,rows)}
   for i,name:=range expected{if functions[i]!=name{t.Fatal("different original initialization declaration",functions)}}
   t.Logf("exact untouched initialize.go: %d global boxed assertion rows, helper declarations=%v; source census only",rows,functions)
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","initialize.go":string(raw)}
  },
  aliases:map[string]string{module:"official_initialize"},
  packages:map[string]string{"initialize.go":module},
  expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/initialize.rs")
    for _,name:=range []string{"f7","f8","m8","f10","f12","f15","main"}{
     pattern:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
     if len(pattern.FindAllIndex(raw,-1))!=1{t.Fatal("missing exact ordinary source initialization declaration",name)}
    }
   }
  },
 })
}
