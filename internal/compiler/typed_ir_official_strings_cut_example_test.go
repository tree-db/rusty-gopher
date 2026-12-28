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

// The selected official example function is copied byte-for-byte
// from the pinned SDK example file. Only the executable package/import
// envelope and entry call are supplied; this is not a package-suite claim.
func TestTypedIRUntouchedOfficialStringsCutExampleParity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,module,expected string}{
  {"ExampleCut","example.invalid/official-strings-example-cut","Cut(\"Gopher\", \"Go\") = \"\", \"pher\", true\nCut(\"Gopher\", \"ph\") = \"Go\", \"er\", true\nCut(\"Gopher\", \"er\") = \"Goph\", \"\", true\nCut(\"Gopher\", \"Badger\") = \"Gopher\", \"\", false\n"},
 }{
  t.Run(row.name,func(t *testing.T){
   typedIRNumericProductionParityExactSourceFirst(t,row.module,func(t *testing.T)string{
    path:=filepath.Join(runtime.GOROOT(),"src","strings","example_test.go")
    raw,err:=os.ReadFile(path)
    if err!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!="75d45bef64d130ec3a784997b8cfbb641a6e59724a62ab5a1cde98ee578419d5"{
     t.Fatal("different actual pinned Go 1.26.3 strings example source",err)
    }
    set:=token.NewFileSet()
    file,err:=parser.ParseFile(set,path,raw,parser.ParseComments)
    if err!=nil||file==nil||file.Name.Name!="strings_test"{t.Fatal("different actual official example source package",err)}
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
    return "package main\nimport (\"fmt\"; \"strings\")\n"+string(selected)+"\nfunc main(){"+row.name+"()}\n"
   },row.expected,"")
  })
 }
}
