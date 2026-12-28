package compiler

import(
 "crypto/sha256"
 "fmt"
 "go/ast"
 "go/parser"
 "go/token"
 "reflect"
 "regexp"
 "testing"
)

// Unchanged Go1.26.3 floating-point literal command. The original
// itself compares 45 decimal literals to the evaluated rational
// conversion and recursive decimal scaling, with its own relative
// error bound. No extra output, changed tolerance or input source.
func TestTypedIRUntouchedOfficialFloatLitWholeCommandParity(t *testing.T){
 const module="example.test/official_float_lit"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  sourceLoader:func(t *testing.T)map[string]string{
   t.Helper()
   raw:=typedIRReadablePinnedOfficialSource(t,"float_lit.go","4efae2362da98b9ddbf0e3da70c55f698cbd58bf")
   if len(raw)!=4046||fmt.Sprintf("%x",sha256.Sum256(raw))!="b9f9cbb151e55b2dec656625c48ff9110050a7e8e174b881fa06b440feae62eb"{
    t.Fatal("different pinned original float_lit source")
   }
   f,err:=parser.ParseFile(token.NewFileSet(),"float_lit.go",raw,0)
   if err!=nil||len(f.Imports)!=0{t.Fatal("different actual original no-import float literal source",err)}
   funcs:=[]string{}
   calls:=map[string]int{}
   thresholds:=0
   ast.Inspect(f,func(n ast.Node)bool{
    switch x:=n.(type){
    case *ast.FuncDecl:funcs=append(funcs,x.Name.Name)
    case *ast.CallExpr:
     if id,ok:=x.Fun.(*ast.Ident);ok{calls[id.Name]++}
    case *ast.BinaryExpr:
     if x.Op==token.LSS{
      a,ok:=x.X.(*ast.Ident);b,literal:=x.Y.(*ast.BasicLit)
      if ok&&literal&&a.Name=="de"&&b.Kind==token.FLOAT&&b.Value=="1e-14"{thresholds++}
     }
    }
    return true
   })
   if !reflect.DeepEqual(funcs,[]string{"pow10","close","main"})||calls["close"]!=45||calls["float64"]!=2||calls["pow10"]!=3||calls["panic"]!=1||thresholds!=1{
    t.Fatal("different actual float conversion/literal source census",funcs,calls,thresholds)
   }
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","float_lit.go":string(raw)}
  },
  aliases:map[string]string{module:"official_float_lit"},
  packages:map[string]string{"float_lit.go":module},
  expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/float_lit.rs")
    for _,name:=range []string{"pow10","close","main"}{
     pattern:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_"+regexp.QuoteMeta(name)+"\\(")
     if len(pattern.FindAllIndex(raw,-1))!=1{t.Fatal("missing actual ordinary emitted float literal declaration",name)}
    }
   }
  },
 })
}
