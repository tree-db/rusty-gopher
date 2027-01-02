package compiler

// Test-only selected source and typed Writer/callback geometry. The source
// is typechecked/lowered but never emitted, linked, or executed.
import(
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)
func TestTypedIRSelectedStockLoggerWriterCallbackGeometry(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 dir:=t.TempDir()
 files:=map[string]string{"go.mod":"module example.test/ordinary_log_writer_geometry\n\ngo 1.26.3\n","main.go":`package main
import "log"
func main(){
 log.SetFlags(0)
 log.SetPrefix("before: ")
 log.Printf("count=%d",3)
 log.SetPrefix("after: ")
 log.Printf("%s","line\n")
 log.Fatalf("terminal %q","done")
}
`}
 for name,raw:=range files{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}}
 before:=typedIRFlagOrdinaryTree(t,dir)
 defer func(){if !reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){t.Fatal("different exact untouched source")}}()
 p,e:=loadTypedIR(dir,".","omit");if e!=nil{t.Fatal(e)}
 b,e:=prepareTypedIRReachableFunctions(p);if e!=nil||b==nil||b.Graph==nil{t.Fatal("missing actual ordinary logger graph",e)}
 if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("missing actual ordinary logger lowered graph",e)}
 entry:=p.Function(p.Entry);if entry==nil{t.Fatal("missing ordinary source entry")}
 user:=p.SourcePackage(entry.Package);if user==nil||user.Type==nil{t.Fatal("missing actual checked local package")}
 var canonical *types.Package
 for _,dep:=range user.Type.Imports(){if dep.Path()=="log"{if canonical!=nil{t.Fatal("duplicate actual checked log import")};canonical=dep}}
 selected,e:=prepareTypedIRLogSelectedSource(p,canonical)
 if e!=nil||selected.checkedSource==nil||selected.checkedSource==canonical||selected.checkedInfo==nil||selected.selectedFile==nil||selected.geometry.write==nil||len(selected.imports)!=8{t.Fatal("different actual selected logger source/callback geometry",e)}
 original:=selected.geometry
 fresh,e:=observeTypedIRLogSelectedOutputGeometry(selected.checkedSource,selected.checkedInfo,selected.selectedFile,selected.imports)
 if e!=nil||fresh!=original{t.Fatal("different exact actual source geometry rejoin",e)}
 var writeSelector *ast.SelectorExpr
 for expr,s:=range selected.checkedInfo.Selections{if s!=nil&&s.Kind()==types.MethodVal&&s.Obj()==original.write{if writeSelector!=nil{t.Fatal("different actual selected Writer.Write roster")};writeSelector=expr}}
 // There may be additional SDK routines selecting the same interface method
 // in future selected editions; this exact source has one actual final Write.
 if writeSelector==nil{t.Fatal("missing selected Writer.Write selector")}
 copyInfo:=*selected.checkedInfo
 copyInfo.Selections=map[*ast.SelectorExpr]*types.Selection{}
 for id,s:=range selected.checkedInfo.Selections{if id!=writeSelector{copyInfo.Selections[id]=s}}
 _,e=observeTypedIRLogSelectedOutputGeometry(selected.checkedSource,&copyInfo,selected.selectedFile,selected.imports)
 if e==nil||!strings.Contains(e.Error(),"actual canonical io.Writer.Write object"){t.Fatal("different copied selected Writer method refusal",e)}
 // Independently remove the actual output callback operand provenance from a
 // copied checked use map; the original source and checker maps stay untouched.
 osig:=original.output.Type().(*types.Signature);param:=osig.Params().At(2)
 var callback *ast.Ident
 for id,obj:=range selected.checkedInfo.Uses{if obj==param{if callback!=nil{t.Fatal("different selected output callback references")};callback=id}}
 if callback==nil{t.Fatal("missing actual selected output callback")}
 copyInfo=*selected.checkedInfo
 copyInfo.Uses=map[*ast.Ident]types.Object{}
 for id,obj:=range selected.checkedInfo.Uses{if id!=callback{copyInfo.Uses[id]=obj}}
 _,e=observeTypedIRLogSelectedOutputGeometry(selected.checkedSource,&copyInfo,selected.selectedFile,selected.imports)
 if e==nil||!strings.Contains(e.Error(),"actual same-buffer formatter callback and newline append"){t.Fatal("different copied actual formatter callback refusal",e)}
 fresh,e=observeTypedIRLogSelectedOutputGeometry(selected.checkedSource,selected.checkedInfo,selected.selectedFile,selected.imports)
 if e!=nil||fresh!=original||len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0{t.Fatal("different original exact restored geometry or unexpected output",e)}
 t.Logf("ACTUAL_SELECTED_LOG_TYPED_WRITER_CALLBACK imports=8 constructors=1 writer_calls=1 callback=1 newline=1 copied=2 no provider/renderer/runtime")
}
