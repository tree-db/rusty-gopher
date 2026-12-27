package compiler

import (
    "bytes"
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/importer"
    "go/parser"
    "go/token"
    "go/types"
    "io"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

// This is an independent untouched-source diagnosis. The original
// failure sentinel runtime.Breakpoint and all panic/recover paths remain
// unchanged; neither the original command nor generated Rust is run.
func TestTypedIRUntouchedOfficialRecover1SourceBoundary(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    source:=typedIRReadablePinnedOfficialSource(t,"recover1.go","c14a607c6ba4a876f8deab30dc0aa4a407edd40d")
    sdk,err:=filepath.EvalSymlinks(runtime.GOROOT())
    if err!=nil||!filepath.IsAbs(sdk){t.Fatal("missing actual physical SDK root",err)}
    official:=filepath.Join(sdk,"test","recover1.go")
    info,err:=os.Lstat(official)
    physical,physicalErr:=filepath.EvalSymlinks(official)
    if err!=nil||physicalErr!=nil||!info.Mode().IsRegular()||physical!=official{t.Fatal("different actual canonical official source",err,physicalErr)}
    if current,err:=os.ReadFile(official);err!=nil||!bytes.Equal(current,source){t.Fatal("different actual physical official source bytes",err)}
    if len(source)!=2555||!bytes.HasPrefix(source,[]byte("// run\n\n")) {t.Fatal("different actual official recover1 source")}
    const mod="example.test/official-recover1"
    fixture:=t.TempDir()
    filename:=filepath.Join(fixture,"recover1.go")
    if err:=os.WriteFile(filepath.Join(fixture,"go.mod"),[]byte("module "+mod+"\n\ngo 1.23\n"),0600);err!=nil{t.Fatal(err)}
    if err:=os.WriteFile(filename,source,0600);err!=nil{t.Fatal(err)}

    // Independently check the exact selected Go package and actual
    // stock export data using the compiler's existing source checker.
    // This source-only receipt exists even if ordinary lowering refuses.
    raw,err:=typedIRGoOutput(fixture,"list","-mod=readonly","-deps","-export","-compiled","-json",".")
    if err!=nil{t.Fatal("actual source-only Go selection",err)}
    cacheRaw,err:=typedIRGoOutput(fixture,"env","GOCACHE")
    if err!=nil{t.Fatal("missing actual selected Go export cache",err)}
    cache,err:=filepath.EvalSymlinks(strings.TrimSpace(string(cacheRaw)))
    if err!=nil||!filepath.IsAbs(cache){t.Fatal("different actual selected export cache",err)}
    exports:=map[string]string{}
    seen:=map[string]bool{}
    var selected *GoPackage
    dec:=json.NewDecoder(bytes.NewReader(raw))
    for {
        var row typedIRSelectedListPackage
        if e:=dec.Decode(&row);e==io.EOF{break}else if e!=nil{t.Fatal(e)}
        if row.ImportPath==""||seen[row.ImportPath]{t.Fatal("invalid exact selected package row")}
        seen[row.ImportPath]=true
        if row.Standard&&row.Goroot {
            if row.Export!=""{
                actual,e:=filepath.EvalSymlinks(row.Export)
                info,se:=os.Lstat(row.Export)
                rel,re:=filepath.Rel(cache,row.Export)
                if e!=nil||se!=nil||re!=nil||actual!=row.Export||!info.Mode().IsRegular()||
                    rel=="."||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator))||filepath.IsAbs(rel){
                    t.Fatal("different actual physical selected stock export",row.ImportPath,e,se,re)
                }
                exports[row.ImportPath]=row.Export
            }
            continue
        }
        if selected!=nil||row.ImportPath!=mod||row.Name!="main"||row.DepOnly||row.Module==nil||!row.Module.Main||
            row.Module.Path!=mod||len(row.GoFiles)!=1||row.GoFiles[0]!="recover1.go"||len(row.CompiledGoFiles)!=1||
            len(row.Imports)!=1||row.Imports[0]!="runtime"{
            t.Fatal("different exact selected original main source",row.ImportPath)
        }
        actual,e:=filepath.EvalSymlinks(row.Dir)
        expected,ee:=filepath.EvalSymlinks(fixture)
        if e!=nil||ee!=nil||actual!=expected{t.Fatal("different actual selected original directory",e,ee)}
        compiled:=row.CompiledGoFiles[0]
        if !filepath.IsAbs(compiled){compiled=filepath.Join(actual,compiled)}
        if compiled!=filepath.Join(expected,"recover1.go"){t.Fatal("different actual selected compiled original source",compiled)}
        meta:=row.GoPackage;selected=&meta
    }
    if selected==nil||exports["runtime"]==""{t.Fatal("missing actual source and runtime export receipt")}
    c:=&Compiler{root:fixture,workspaceOff:true,fs:token.NewFileSet(),pkgs:map[string]*Package{},files:map[string][]byte{}}
    file,err:=parser.ParseFile(c.fs,filename,source,parser.ParseComments|parser.SkipObjectResolution)
    if err!=nil{t.Fatal(err)}
    owner:=&Package{GoPackage:*selected,Files:[]*ast.File{file}}
    c.pkgs[mod]=owner
    l:=&typedIRLoader{c:c,sizes:types.SizesFor("gc","amd64"),captured:map[*ast.File][]byte{file:source}}
    l.external=importer.ForCompiler(c.fs,"gc",func(path string)(io.ReadCloser,error){
        if exports[path]==""{return nil,fmt.Errorf("missing actual selected stock export: %s",path)}
        return os.Open(exports[path])
    })
    c.ext=l.external
    checked,err:=l.check(mod)
    if err!=nil||checked==nil||!checked.Complete()||owner.Type!=checked||owner.Info==nil||
        len(checked.Imports())!=1||checked.Imports()[0].Path()!="runtime"{t.Fatal("actual independent checked original source",err)}
    runtimePkg:=checked.Imports()[0]
    breakpoint,ok:=runtimePkg.Scope().Lookup("Breakpoint").(*types.Func)
    if !ok||breakpoint==nil{t.Fatal("actual canonical runtime failure sentinel missing")}
    signature,ok:=breakpoint.Type().(*types.Signature)
    if !ok||signature.Params().Len()!=0||signature.Results().Len()!=0{t.Fatal("different checked runtime failure sentinel signature")}
    names:=map[string]types.Object{}
    for _,d:=range file.Decls{
        if f,ok:=d.(*ast.FuncDecl);ok{
            row,ok:=owner.Info.Defs[f.Name].(*types.Func)
            if !ok||row==nil||row.Pkg()!=checked||checked.Scope().Lookup(f.Name.Name)!=row||names[f.Name.Name]!=nil{
                t.Fatal("different checked original function identity",f.Name.Name)
            }
            names[f.Name.Name]=row
        }
    }
    expectedNames:=[]string{"main","die","mustRecover","mustNotRecover","withoutRecover","test1","test2","test3","test4","test5","test6","test7"}
    if len(names)!=len(expectedNames){t.Fatal("different original checked function census",len(names))}
    for _,name:=range expectedNames{if names[name]==nil{t.Fatal("missing original checked function",name)}}

    panicCalls,recoverCalls,defers,deferredRecover,deferredLiteral,directDeferred,sentinel:=0,0,0,0,0,0,0
    for _,d:=range file.Decls{
        f,ok:=d.(*ast.FuncDecl);if !ok{continue}
        ast.Inspect(f.Body,func(n ast.Node)bool{
            switch v:=n.(type){
            case *ast.DeferStmt:
                defers++
                switch target:=ast.Unparen(v.Call.Fun).(type){
                case *ast.FuncLit:deferredLiteral++
                case *ast.Ident:
                    obj:=owner.Info.Uses[target]
                    if obj==types.Universe.Lookup("recover"){deferredRecover++
                    }else if obj==names["mustRecover"]||obj==names["mustNotRecover"]{directDeferred++
                    }else{t.Fatal("different checked deferred target",target.Name)}
                default:t.Fatal("different original deferred call form")
                }
            case *ast.CallExpr:
                switch target:=ast.Unparen(v.Fun).(type){
                case *ast.Ident:
                    obj:=owner.Info.Uses[target]
                    if obj==types.Universe.Lookup("panic"){panicCalls++}
                    if obj==types.Universe.Lookup("recover"){recoverCalls++}
                case *ast.SelectorExpr:
                    if owner.Info.Uses[target.Sel]!=breakpoint||f.Name.Name!="die"||len(v.Args)!=0{
                        t.Fatal("different checked original opaque runtime call",target.Sel.Name)
                    }
                    ident,ok:=ast.Unparen(target.X).(*ast.Ident)
                    if !ok{t.Fatal("different actual runtime package selector")}
                    imported,ok:=owner.Info.Uses[ident].(*types.PkgName)
                    if !ok||imported.Imported()!=runtimePkg{t.Fatal("different checked runtime import owner")}
                    sentinel++
                }
            }
            return true
        })
    }
    if panicCalls!=12||recoverCalls!=9||defers!=22||deferredRecover!=3||deferredLiteral!=7||directDeferred!=12||sentinel!=1{
        t.Fatal("different exact original checked recursive recovery census",panicCalls,recoverCalls,defers,deferredRecover,deferredLiteral,directDeferred,sentinel)
    }
    t.Logf("actual untouched recover1 independent checked source sha256=%x declarations=12 panic=12 recover=9 defer=22 deferred_recover=3 deferred_literal=7 direct_deferred=12 opaque runtime.Breakpoint=1 (failure sentinel only; never invoked)",sha256.Sum256(source))
    // The real ordinary pipeline must now independently admit its
    // normalized source and IR. A refusal is retained as a measured
    // source boundary, not evidence of program runtime or a unique
    // causal blocker. Do not fabricate replacement runtime behavior.
    p,err:=loadTypedIR(fixture,".","omit")
    if err!=nil||p==nil{t.Fatalf("actual original recover1 boundary stage=ordinary_load: %v",err)}
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil{t.Fatalf("actual original recover1 boundary stage=ordinary_prepare: %v",err)}
    if err=emitTypedIR(p,q);err!=nil{t.Fatalf("actual original recover1 boundary stage=ordinary_emit: %v",err)}
    var manifest struct{Schema,Backend string;Files []Entry}
    if raw:=p.Compiler.files["go2rust-manifest.json"];len(raw)==0||json.Unmarshal(raw,&manifest)!=nil||
        manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=1{
        t.Fatal("different actual source-only original manifest")
    }
    entry:=manifest.Files[0]
    if filepath.Base(entry.Go)!="recover1.go"||entry.Rust!="src/go/recover1.rs"||entry.Package!=mod||entry.Role!="production"||
        entry.SHA256!=fmt.Sprintf("%x",sha256.Sum256(source))||!strings.Contains(string(p.Compiler.files[entry.Rust]),"pub fn "){
        t.Fatal("different actual original physical source mapping",entry)
    }
    if got,err:=os.ReadFile(filename);err!=nil||!bytes.Equal(got,source){t.Fatal("changed original source bytes",err)}
    t.Log("actual original recover1 source-only emission completed; application never built or executed")
}
