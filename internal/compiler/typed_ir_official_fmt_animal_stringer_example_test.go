package compiler

import(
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

// Untouched actual selected Go SDK declarations. Only an executable
// package/import envelope and the main entry call are supplied; this
// does not claim that the entire fmt test package is translatable.
func TestTypedIRUntouchedOfficialFmtAnimalStringerExampleParity(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/official-fmt-example-stringer",func(t *testing.T)string{
        path:=filepath.Join(runtime.GOROOT(),"src","fmt","stringer_example_test.go")
        raw,err:=os.ReadFile(path)
        if err!=nil||len(raw)!=551||fmt.Sprintf("%x",sha256.Sum256(raw))!="efed7e5907f43271ebbada84e3221cc35f4470f6e14de2d9950a12c71f924180"{
            t.Fatal("different actual pinned Go1.26.3 fmt Stringer example source",err)
        }
        fs:=token.NewFileSet();file,err:=parser.ParseFile(fs,path,raw,parser.ParseComments)
        if err!=nil||file==nil||file.Name.Name!="fmt_test"{t.Fatal("different actual official example package",err)}
        selected:=map[string]ast.Decl{}
        for _,d:=range file.Decls{
            var name string
            switch decl:=d.(type){
            case *ast.GenDecl:
                if decl.Tok==token.TYPE&&len(decl.Specs)==1{
                    if spec,ok:=decl.Specs[0].(*ast.TypeSpec);ok&&spec.Name.Name=="Animal"{name="Animal"}
                }
            case *ast.FuncDecl:
                if decl.Name.Name=="String"&&decl.Recv!=nil&&len(decl.Recv.List)==1{
                    if id,ok:=decl.Recv.List[0].Type.(*ast.Ident);ok&&id.Name=="Animal"{name="String"}
                }else if decl.Name.Name=="ExampleStringer"&&decl.Recv==nil{name="ExampleStringer"}
            }
            if name!=""{if selected[name]!=nil{t.Fatal("duplicate exact selected upstream declaration",name)};selected[name]=d}
        }
        out:="package main\nimport \"fmt\"\n"
        for _,row:=range []struct{name string;start,end int}{
            {"Animal",253,299},{"String",356,437},{"ExampleStringer",439,550},
        }{
            d:=selected[row.name];if d==nil{t.Fatal("missing exact selected upstream declaration",row.name)}
            a,b:=fs.PositionFor(d.Pos(),false),fs.PositionFor(d.End(),false)
            if a.Filename!=path||b.Filename!=path||a.Offset!=row.start||b.Offset!=row.end{t.Fatal("different actual upstream source span",row.name,a,b)}
            out+=string(raw[a.Offset:b.Offset])+"\n"
        }
        return out+"func main(){ExampleStringer()}\n"
    },"Gopher (2)\n","")
}
