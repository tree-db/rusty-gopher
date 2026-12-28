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

// Unchanged Go1.26.3 array command. The original checks local and global
// float32 arrays using int16 and int indices, then a heap int array
// reached via a pointer and a local name shadowing the global array.
// All three sums and panic paths are the original assertions.
func TestTypedIRUntouchedOfficialKenSimparrayWholeCommandParity(t *testing.T){
 const module="example.test/official_ken_simparray"
 typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
  layout:"readable",
  sourceLoader:func(t *testing.T)map[string]string{
   t.Helper()
   raw:=typedIRReadablePinnedOfficialSource(t,"ken/simparray.go","0e81a341b8563d3506731199a7e128f57c583444")
   if len(raw)!=730||fmt.Sprintf("%x",sha256.Sum256(raw))!="4a532af91400bf2f48cca852ae2ad20d5ab8c7e29abe72e6d44e9c8b6b12b3d9"{
    t.Fatal("different pinned original ken/simparray source")
   }
   f,err:=parser.ParseFile(token.NewFileSet(),"simparray.go",raw,0)
   if err!=nil||len(f.Imports)!=0{t.Fatal("different actual original no-import array source",err)}
   funcs:=[]string{}
   calls:=map[string]int{}
   loops:=0
   ast.Inspect(f,func(n ast.Node)bool{
    switch x:=n.(type){
    case *ast.FuncDecl:funcs=append(funcs,x.Name.Name)
    case *ast.CallExpr:
     if id,ok:=x.Fun.(*ast.Ident);ok{calls[id.Name]++}
    case *ast.ForStmt:loops++
    }
    return true
   })
   if !reflect.DeepEqual(funcs,[]string{"main"})||calls["panic"]!=3||calls["float32"]!=4||calls["int16"]!=2||calls["new"]!=1||len(calls)!=4||loops!=6{
    t.Fatal("different actual array arithmetic/conversion source census",funcs,calls,loops)
   }
   return map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.0\n","simparray.go":string(raw)}
  },
  aliases:map[string]string{module:"official_ken_simparray"},
  packages:map[string]string{"simparray.go":module},
  expectedStderr:"",
  verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
   t.Helper()
   for _,dir:=range []string{plain,readable}{
    raw:=readFile(dir,"src/go/simparray.rs")
    pattern:=regexp.MustCompile("(?m)^pub fn s_[0-9]+_g_main\\(")
    if len(pattern.FindAllIndex(raw,-1))!=1{t.Fatal("missing actual ordinary emitted simparray main declaration")}
   }
  },
 })
}
