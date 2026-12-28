package compiler

import(
 "go/ast"
 "go/parser"
 "go/token"
 "regexp"
 "testing"
)

// Unchanged original key-only and key/value ranges over initialized
// array, slice and map storage. Both actual production source layouts
// must admit before native execution; no new startup/range authority.
func TestTypedIRUntouchedOfficialKenRangeWholeCommandParity(t *testing.T){
 const module="example.test/official_ken_range"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  sourceLoader:func(t *testing.T)map[string]string{
   raw:=typedIRReadablePinnedOfficialSource(t,"ken/range.go","89c14e5c35b56076df5c4a6bb83e29e33d8ad0e1")
   f,err:=parser.ParseFile(token.NewFileSet(),"range.go",raw,0)
   if err!=nil{t.Fatal("actual original range source",err)}
   funcs:=[]string{};vars,forCount,keys,pairs,panicCount:=0,0,0,0,0
   ast.Inspect(f,func(n ast.Node)bool{
    switch x:=n.(type){
    case *ast.FuncDecl:funcs=append(funcs,x.Name.Name)
    case *ast.GenDecl:if x.Tok==token.VAR{vars+=len(x.Specs)}
    case *ast.ForStmt:forCount++
    case *ast.RangeStmt:
     if x.Key!=nil&&x.Value==nil{keys++}else if x.Key!=nil&&x.Value!=nil{pairs++}
    case *ast.CallExpr:
     if id,ok:=x.Fun.(*ast.Ident);ok&&id.Name=="panic"{panicCount++}
    }
    return true
   })
   if len(funcs)!=3||funcs[0]!="f"||funcs[1]!="init"||funcs[2]!="main"||vars!=4||forCount!=1||keys!=3||pairs!=3||panicCount!=12{
    t.Fatal("different exact original range source census",funcs,vars,forCount,keys,pairs,panicCount)
   }
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","main.go":string(raw)}
  },
  aliases:map[string]string{module:"official_ken_range"},
  packages:map[string]string{"main.go":module},
  expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   for _,dir:=range []string{plain,readable}{
    src:=readFile(dir,"src/go/main.rs")
    for _,name:=range []string{"f","main"}{
     pattern:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
     if len(pattern.FindAllIndex(src,-1))!=1{t.Fatal("missing actual ordinary emitted range declaration",name)}
    }
   }
  },
 })
}
