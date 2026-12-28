package compiler

import (
 "crypto/sha256"
 "fmt"
 "go/ast"
 "go/parser"
 "go/token"
 "os"
 "path/filepath"
 "runtime"
 "testing"
)

// The two selected official example functions are copied byte-for-byte
// from the pinned SDK example file. Only the executable package/import
// envelope and entry call are supplied; this is not a package-suite claim.
func TestTypedIRUntouchedOfficialStrconvRadixFormatExamplesParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,module,expected string}{
  {"ExampleFormatInt","example.invalid/official-strconv-example-format-int","string, -42\nstring, -2a\n"},
  {"ExampleFormatUint","example.invalid/official-strconv-example-format-uint","string, 42\nstring, 2a\n"},
 }{
  t.Run(row.name,func(t *testing.T){
   typedIRNumericProductionParityExactSourceFirst(t,row.module,func(t *testing.T)string{
    path:=filepath.Join(runtime.GOROOT(),"src","strconv","example_test.go")
    raw,err:=os.ReadFile(path)
    if err!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!="fe5f44f9ef37e00f67331812c16acb194e64bc35eeee4a14b24e9058645ccac1"{
     t.Fatal("different actual pinned Go 1.26.3 strconv example source",err)
    }
    set:=token.NewFileSet()
    file,err:=parser.ParseFile(set,path,raw,parser.ParseComments)
    if err!=nil||file==nil||file.Name.Name!="strconv_test"{t.Fatal("different actual official example source package",err)}
    var found *ast.FuncDecl
    for _,d:=range file.Decls{
     f,ok:=d.(*ast.FuncDecl)
     if !ok||f.Name.Name!=row.name{continue}
     if found!=nil||f.Recv!=nil||f.Body==nil||f.Type.Params==nil||len(f.Type.Params.List)!=0||f.Type.Results!=nil||f.Type.TypeParams!=nil{
      t.Fatal("different exact selected official example declaration")
     }
     found=f
    }
    if found==nil{t.Fatal("missing exact selected official example")}
    first,last:=set.PositionFor(found.Pos(),false),set.PositionFor(found.End(),false)
    if first.Filename!=path||last.Filename!=path||first.Offset<0||last.Offset>len(raw)||first.Offset>=last.Offset{
     t.Fatal("different exact official source byte span")
    }
    selected:=raw[first.Offset:last.Offset]
    t.Logf("exact original selected Go 1.26.3 %s byte span [%d,%d) SHA256=%x; only package/import envelope and main call added",row.name,first.Offset,last.Offset,sha256.Sum256(selected))
    return "package main\nimport (\"fmt\"; \"strconv\")\n"+string(selected)+"\nfunc main(){"+row.name+"()}\n"
   },row.expected,"")
  })
 }
}
