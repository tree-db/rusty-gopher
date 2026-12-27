package compiler

import (
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// Actual checked source, private one-root graph and ordinary Rust
// function renderer. Neither the authored Go command nor Rust executes;
// the independently scoped later fragment harness will qualify parity.
func TestTypedIRFocusedLocalFragmentSource(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned binary provider")}
    for _,test:=range []struct{name,array string;accept bool}{
        {"positive","binary.MaxVarintLen64",true},
        {"short","9",false},
    }{t.Run(test.name,func(t *testing.T){
        dir,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
        source:=`package main
import "encoding/binary"
func width(v uint64) int { var local [`+test.array+`]byte; return binary.PutUvarint(local[:],v) }
func main(){println(width(300))}
`
        for path,raw:=range map[string]string{"go.mod":"module example.test/focusedfragment\n\ngo 1.23\n","main.go":source}{
            if err=os.WriteFile(filepath.Join(dir,path),[]byte(raw),0600);err!=nil{t.Fatal(err)}
        }
        actual,err:=loadTypedIR(dir,".","omit")
        if err!=nil||actual==nil||actual.StockProfile==nil||!actual.StockPaths["encoding/binary"]{t.Fatal("actual checked source profile",err)}
        owner:=actual.SourcePackage(1)
        if owner==nil||owner.Info==nil||owner.Type==nil||len(owner.Files)!=1||len(actual.Files)!=2{
            t.Fatal("actual selected source owner")
        }
        file:=owner.Files[0]
        origin,_:=owner.Type.Scope().Lookup("width").(*types.Func)
        var decl *ast.FuncDecl
        for _,node:=range file.Decls{if d,ok:=node.(*ast.FuncDecl);ok&&owner.Info.Defs[d.Name]==origin{decl=d}}
        if origin==nil||decl==nil{t.Fatal("actual checked root declaration")}
        raw:=typedIRArchiveDiagnosticPhysicalFile{actual.Files[1].Path,actual.Files[1].Source}
        row,err:=typedIRArchiveDiagnosticSourceDeclarationFor(&typedIRLoader{c:actual.Compiler},owner,file,raw,decl,owner.ImportPath)
        if err!=nil||row.Role!="function"||row.GoSHA256!=externalSHA([]byte(source)){t.Fatal("actual checked source row",err)}
        root:=&typedIRArchiveFocusDecl{owner:owner,file:file,decl:decl,origin:origin,raw:raw,fileSHA:row.GoSHA256,row:row}
        p:=&IRProgram{Compiler:actual.Compiler,Packages:make([]IRPackage,2),Files:make([]IRFile,1),Types:make([]IRType,1),
            Symbols:make([]IRSymbol,1),IntBits:actual.IntBits,GoSizes:actual.GoSizes,StockPaths:map[string]bool{"encoding/binary":true},
            packageIDs:map[*types.Package]IRPackageID{owner.Type:1},fileIDs:map[*ast.File]IRFileID{file:1},
            symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
        p.Packages[1]=IRPackage{ID:1,Path:owner.ImportPath,Name:owner.Name,Source:owner,Files:[]IRFileID{1},
            InitOrder:append([]*types.Initializer(nil),owner.Info.InitOrder...)}
        p.Files=append(p.Files,actual.Files[1])
        p.Files[1].Source=append([]byte(nil),actual.Files[1].Source...)
        scope:=&typedIRArchiveFocusLocalScope{program:p,root:root}
        graph,err:=buildTypedIRInstanceGraphWithFocusedLocal([]*Package{owner},[]typedIRRoot{{Func:origin}},nil,nil,nil,nil,scope)
        if err!=nil||graph==nil{t.Fatal("actual private root graph",err)}
        b,err:=newTypedIRInstanceBindings(p,graph)
        if err!=nil{t.Fatal(err)}
        if err=b.AddConcreteBodies();err!=nil{t.Fatal(err)}
        scratch:=&typedIRBodyDiagnosticScratch{p:p,b:b}
        got,err:=scratch.probe(origin)
        if err!=nil||got.failure!=nil||got.stage!="local_ir_checked"||len(got.frames)!=1||got.function!=p.Functions[0]{
            t.Fatal("actual private verified root",got.failure,err)
        }
        f:=got.function
        // Ordinary nil-capability provider still refuses this exact
        // entryless private graph; no startup exception leaks.
        p.StockProfile=actual.StockProfile
        ordinary,e:=prepareTypedIRVarintProvider(p,actual.StockProfile)
        p.StockProfile=nil
        if e==nil||ordinary!=nil{t.Fatal("ordinary provider unexpectedly admitted entryless fixed-array fragment")}
        fragment,err:=emitTypedIRFocusedLocalFragment(p,b,f,root,actual.StockProfile)
        if !test.accept{
            if err==nil||fragment!=nil||!strings.Contains(err.Error(),"proved sufficient byte slice view"){
                t.Fatalf("actual too-short array fragment accepted: %+v %v",fragment,err)
            }
        }else{
            if err!=nil||fragment==nil||fragment.Declaration!=row||fragment.StartupAuthority||fragment.ApplicationAuthority||
                fragment.StockFunction!="encoding/binary.PutUvarint"||fragment.RustSHA256!=externalSHA([]byte(fragment.Rust))||
                fragment.RuntimeMemorySHA256!=externalSHA([]byte(genericMemoryRuntime)){
                t.Fatalf("different exact private emitted function receipt: %+v %v",fragment,err)
            }
            body:=fragment.Rust
            if strings.Count(body,"pub fn ")!=1||!strings.HasPrefix(body,"pub fn "+fragment.RustSymbol+"(")||
                strings.Count(body,"Slice::from_array(&(")!=1||strings.Count(body,"let mut __rg_put_x =")!=1||
                strings.Count(body,"__rg_put_buf.set(__rg_put_i,")!=2||strings.Contains(body,"fn main(")||
                fragment.SourceCallSHA256!=externalSHA([]byte("binary.PutUvarint(local[:],v)")){
                t.Fatal("different actual ordinary fixed-array function fragment",body)
            }
            // A physically changed source-bound call cannot use the
            // old exact credential, even though its scalar ABI agrees.
            call:=f.Blocks[1].Instrs[5]
            f.Blocks[1].Instrs[5].Span.Start++
            rejected,e:=emitTypedIRFocusedLocalFragment(p,b,f,root,actual.StockProfile)
            f.Blocks[1].Instrs[5]=call
            if e==nil||rejected!=nil{t.Fatal("changed actual source call fragment accepted")}
            // Same spelling/type is not the existing checked formal.
            var argument *ast.Ident
            ast.Inspect(decl.Body,func(node ast.Node)bool{
                if x,ok:=node.(*ast.CallExpr);ok&&p.Span(f.File,x)==call.Span{argument,_=ast.Unparen(x.Args[1]).(*ast.Ident)}
                return true
            })
            if argument==nil||owner.Info.Uses[argument]==nil{t.Fatal("actual checked scalar argument")}
            original:=owner.Info.Uses[argument]
            owner.Info.Uses[argument]=types.NewVar(original.Pos(),original.Pkg(),original.Name(),original.Type())
            rejected,e=emitTypedIRFocusedLocalFragment(p,b,f,root,actual.StockProfile)
            owner.Info.Uses[argument]=original
            if e==nil||rejected!=nil{t.Fatal("different checked formal identity accepted")}
            restored,e:=emitTypedIRFocusedLocalFragment(p,b,f,root,actual.StockProfile)
            if e!=nil||restored==nil||restored.Rust!=body{t.Fatal("restored exact fragment differs",e)}
        }
        if p.Entry!=0||len(p.InitPackages)!=0||p.StockProfile!=nil||p.Compiler.files["Cargo.toml"]!=nil||p.Compiler.files["src/go/main.rs"]!=nil{
            t.Fatal("private fragment granted ordinary project or startup authority")
        }
    })}
}
