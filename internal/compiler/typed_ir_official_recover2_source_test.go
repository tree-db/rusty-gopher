package compiler

import (
    "bytes"
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "go/ast"
    "go/constant"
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
// bounds, slice, assertion, dynamic equality/key and divide failures
// remain unchanged; neither original command nor generated Rust is run.
func TestTypedIRUntouchedOfficialRecover2SourceAfterGlobalSliceCapacity(t *testing.T) {
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    // Bind the source fixture to the same actual Go driver SDK selected
    // by the ordinary compiler, not only the test binary version.
    driverRaw,err:=typedIRGoOutput(t.TempDir(),"env","GOROOT")
    if err!=nil{t.Fatal("missing actual driver SDK root",err)}
    driverRoot,err:=filepath.EvalSymlinks(strings.TrimSpace(string(driverRaw)))
    if err!=nil||!filepath.IsAbs(driverRoot){t.Fatal("missing actual canonical driver SDK root",err)}
    sdk,err:=filepath.EvalSymlinks(runtime.GOROOT())
    if err!=nil||!filepath.IsAbs(sdk)||sdk!=driverRoot{t.Fatal("different actual driver/test binary SDK root",driverRoot,sdk,err)}
    source:=typedIRReadablePinnedOfficialSource(t,"recover2.go","31c06ba2dc1449a0dd51bef2b446461fcba93d67")
    official:=filepath.Join(sdk,"test","recover2.go")
    info,err:=os.Lstat(official)
    physical,physicalErr:=filepath.EvalSymlinks(official)
    if err!=nil||physicalErr!=nil||!info.Mode().IsRegular()||physical!=official{t.Fatal("different actual canonical official source",err,physicalErr)}
    if current,err:=os.ReadFile(official);err!=nil||!bytes.Equal(current,source){t.Fatal("different actual physical official source bytes",err)}
    if len(source)!=1251||!bytes.HasPrefix(source,[]byte("// run\n\n")) {t.Fatal("different actual official recover2 source")}
    const mod="example.test/official-recover2"
    fixture:=t.TempDir()
    filename:=filepath.Join(fixture,"recover2.go")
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
                actual,e:=typedIRRecover2BoundExportPath(cache,row.Export)
                if e!=nil{t.Fatal("different actual physical selected stock export",row.ImportPath,e)}
                exports[row.ImportPath]=actual
            }
            continue
        }
        if selected!=nil||row.ImportPath!=mod||row.Name!="main"||row.DepOnly||row.Module==nil||!row.Module.Main||
            row.Module.Path!=mod||len(row.GoFiles)!=1||row.GoFiles[0]!="recover2.go"||len(row.CompiledGoFiles)!=1||
            len(row.Imports)!=1||row.Imports[0]!="strings"{
            t.Fatal("different exact selected original main source",row.ImportPath)
        }
        actual,e:=filepath.EvalSymlinks(row.Dir)
        expected,ee:=filepath.EvalSymlinks(fixture)
        if e!=nil||ee!=nil||actual!=expected{t.Fatal("different actual selected original directory",e,ee)}
        compiled:=row.CompiledGoFiles[0]
        if !filepath.IsAbs(compiled){compiled=filepath.Join(actual,compiled)}
        if compiled!=filepath.Join(expected,"recover2.go"){t.Fatal("different actual selected compiled original source",compiled)}
        meta:=row.GoPackage;selected=&meta
    }
    if selected==nil||exports["strings"]==""{t.Fatal("missing actual source and strings export receipt")}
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
        len(checked.Imports())!=1||checked.Imports()[0].Path()!="strings"{t.Fatal("actual independent checked original source",err)}
    stringsPkg:=checked.Imports()[0]
    indexFn,ok:=stringsPkg.Scope().Lookup("Index").(*types.Func)
    if !ok||indexFn==nil{t.Fatal("missing canonical checked strings.Index")}
    indexSig,ok:=indexFn.Type().(*types.Signature)
    if !ok||indexSig.Params().Len()!=2||indexSig.Results().Len()!=1||
        !types.Identical(indexSig.Params().At(0).Type(),types.Typ[types.String])||
        !types.Identical(indexSig.Params().At(1).Type(),types.Typ[types.String])||
        !types.Identical(indexSig.Results().At(0).Type(),types.Typ[types.Int]){t.Fatal("different actual stock Index signature")}
    errType:=types.Universe.Lookup("error").Type()
    errMethod:=types.NewMethodSet(errType).Lookup(nil,"Error")
    if errMethod==nil{t.Fatal("missing actual predeclared error method")}
    namedObj,ok:=checked.Scope().Lookup("T").(*types.TypeName)
    if !ok||namedObj==nil||types.Comparable(namedObj.Type()){t.Fatal("different actual original uncomparable record")}
    record,ok:=namedObj.Type().Underlying().(*types.Struct)
    if !ok||record.NumFields()!=3||!types.Identical(record.Field(2).Type(),types.NewSlice(types.Typ[types.Int])){t.Fatal("different actual noncomparable source field")}
    global,ok:=checked.Scope().Lookup("x").(*types.Var)
    if !ok||global==nil||!types.Identical(global.Type(),types.NewSlice(types.Typ[types.Byte])){t.Fatal("different actual original global byte slice")}
    funcs:=map[string]*types.Func{}
    for _,d:=range file.Decls{if f,ok:=d.(*ast.FuncDecl);ok{
        row,ok:=owner.Info.Defs[f.Name].(*types.Func)
        if !ok||row==nil||row.Pkg()!=checked||checked.Scope().Lookup(f.Name.Name)!=row||funcs[f.Name.Name]!=nil{t.Fatal("different checked function",f.Name.Name)}
        funcs[f.Name.Name]=row
    }}
    deferNames:=map[string]string{"test1":"index","test2":"slice","test3":"slice","test4":"interface",
        "test5":"uncomparable","test6":"unhashable type main.T","test7":"divide by zero"}
    if len(funcs)!=9||funcs["main"]==nil||funcs["mustRecover"]==nil{t.Fatal("different checked original function census")}
    for name:=range deferNames{if funcs[name]==nil{t.Fatal("missing actual original failure owner",name)}}
    objectOf:=func(expr ast.Expr)types.Object{
        id,ok:=ast.Unparen(expr).(*ast.Ident);if !ok{return nil}
        return owner.Info.Uses[id]
    }
    emptyIface:=func(t types.Type)bool{
        if t==nil{return false}
        iface,ok:=t.Underlying().(*types.Interface)
        return ok&&iface.NumMethods()==0
    }
    literalInt:=func(expr ast.Expr,want int64)bool{
        v:=owner.Info.Types[ast.Unparen(expr)].Value
        if v==nil||v.Kind()!=constant.Int{return false};n,ok:=constant.Int64Val(v);return ok&&n==want
    }
    faults:=map[string]int{}
    defers:=map[string]int{}
    panicCalls,recoverCalls,indexCalls,errorCalls:=0,0,0,0
    boxes:=map[string]int{}
    for _,d:=range file.Decls{
        f,ok:=d.(*ast.FuncDecl);if !ok{continue};name:=f.Name.Name
        ast.Inspect(f.Body,func(n ast.Node)bool{
            switch v:=n.(type){
            case *ast.DeferStmt:
                if objectOf(v.Call.Fun)!=funcs["mustRecover"]||len(v.Call.Args)!=1||v.Call.Ellipsis.IsValid(){t.Fatal("different actual checked direct recovery registration",name)}
                arg:=owner.Info.Types[ast.Unparen(v.Call.Args[0])].Value
                if arg==nil||arg.Kind()!=constant.String||constant.StringVal(arg)!=deferNames[name]{t.Fatal("different exact actual checked fault expectation",name)}
                defers[name]++
            case *ast.CallExpr:
                if objectOf(v.Fun)==types.Universe.Lookup("panic"){if name!="mustRecover"{t.Fatal("different explicit panic owner")};panicCalls++}
                if objectOf(v.Fun)==types.Universe.Lookup("recover"){if name!="mustRecover"||len(v.Args)!=0{t.Fatal("different actual recover owner")};recoverCalls++}
                if sel,ok:=ast.Unparen(v.Fun).(*ast.SelectorExpr);ok{
                    actual:=owner.Info.Uses[sel.Sel]
                    if actual==indexFn{
                        imported,ok:=objectOf(sel.X).(*types.PkgName)
                        if !ok||imported.Imported()!=stringsPkg||name!="mustRecover"||len(v.Args)!=2{t.Fatal("different checked stock Index call")}
                        indexCalls++
                    }else if selection:=owner.Info.Selections[sel];selection!=nil&&selection.Obj()==errMethod.Obj()&&
                        selection.Kind()==types.MethodVal&&types.Identical(selection.Recv(),errType)&&name=="mustRecover"&&len(v.Args)==0{errorCalls++
                    }else{t.Fatal("different actual checked selector call",sel.Sel.Name)}
                }
            case *ast.IndexExpr:
                if name=="test1"&&objectOf(v.X)==global&&literalInt(v.Index,123)&&types.Identical(owner.Info.TypeOf(v),types.Typ[types.Byte]){faults[name]++}
                if name=="test6"{
                    m,ok:=owner.Info.TypeOf(v.X).Underlying().(*types.Map)
                    if ok&&emptyIface(m.Key())&&types.Identical(m.Elem(),types.Typ[types.Int])&&emptyIface(owner.Info.TypeOf(v.Index)){faults[name]++}
                }
            case *ast.SliceExpr:
                if objectOf(v.X)!=global||v.Slice3||!types.Identical(owner.Info.TypeOf(v),global.Type()){break}
                if name=="test2"&&literalInt(v.Low,5)&&literalInt(v.High,15){faults[name]++}
                if name=="test3"{
                    lo,loOK:=objectOf(v.Low).(*types.Var);hi,hiOK:=objectOf(v.High).(*types.Var)
                    if loOK&&hiOK&&lo!=hi&&lo.Name()=="lo"&&hi.Name()=="hi"&&types.Identical(lo.Type(),types.Typ[types.Int])&&types.Identical(hi.Type(),types.Typ[types.Int]){faults[name]++}
                }
            case *ast.TypeAssertExpr:
                if name=="test4"&&emptyIface(owner.Info.TypeOf(v.X))&&types.Identical(owner.Info.TypeOf(v.Type),types.Typ[types.Float32]){faults[name]++}
            case *ast.BinaryExpr:
                if name=="test5"&&v.Op==token.NEQ&&objectOf(v.X)!=nil&&objectOf(v.X)==objectOf(v.Y)&&emptyIface(owner.Info.TypeOf(v.X)){faults[name]++}
                if name=="test7"&&v.Op==token.QUO&&types.Identical(owner.Info.TypeOf(v.X),types.Typ[types.Int])&&types.Identical(owner.Info.TypeOf(v.Y),types.Typ[types.Int]){faults[name]++}
            case *ast.ValueSpec:
                if (name=="test5"||name=="test6")&&len(v.Names)==1&&len(v.Values)==1&&emptyIface(owner.Info.Defs[v.Names[0]].Type())&&
                    types.Identical(owner.Info.TypeOf(v.Values[0]),namedObj.Type()){boxes[name]++}
            }
            return true
        })
    }
    if panicCalls!=2||recoverCalls!=1||indexCalls!=1||errorCalls!=1||len(defers)!=7||len(faults)!=7||boxes["test5"]!=1||boxes["test6"]!=1{
        t.Fatal("different actual checked original recovery/fault census",panicCalls,recoverCalls,indexCalls,errorCalls,defers,faults,boxes)
    }
    for name:=range deferNames{if faults[name]!=1||defers[name]!=1{t.Fatal("missing unique actual original failure and recovery registration",name)}}
    t.Logf("actual untouched recover2 independent checked source sha256=%x declarations=9 defer=7 recover=1 explicit_panic=2 canonical strings.Index=1 and error.Error=1; seven checked failure-class source sites (never executed)",sha256.Sum256(source))

    p,err:=loadTypedIR(fixture,".","omit")
    if err!=nil||p==nil{t.Fatalf("unexpected actual original recover2 boundary stage=ordinary_load: %v",err)}
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil{
        if len(p.Compiler.files["go2rust-manifest.json"])!=0{t.Fatal("refused original unexpectedly emitted a source manifest")}
        if got,e:=os.ReadFile(filename);e!=nil||!bytes.Equal(got,source){t.Fatal("changed original source bytes",e)}
        t.Logf("ACTUAL newly checked original recover2 source-only refusal stage=ordinary_prepare: %v; no application",err)
        return
    }
    if q==nil||stock==nil{t.Fatal("missing successful ordinary preparation receipt")}
    entryFn:=p.Function(p.Entry)
    if entryFn==nil{t.Fatal("missing actual ordinary original main function")}
    actualOwner:=p.SourcePackage(entryFn.Package)
    if actualOwner==nil||actualOwner.Type==nil||len(actualOwner.Type.Imports())!=1||actualOwner.Type.Imports()[0].Path()!="strings"{t.Fatal("different actual production original checked package")}
    imported:=actualOwner.Type.Imports()[0]
    ownsStrings:=q.ownsStandardImport(actualOwner.Type,imported)
    if !ownsStrings||stock.stringIndex==nil||len(stock.stringIndex.sites)!=1{t.Fatal("different actual original production Index provider ownership")}
    actualGlobal,ok:=actualOwner.Type.Scope().Lookup("x").(*types.Var)
    if !ok||p.symbolIDs[actualGlobal]==0{t.Fatal("missing actual original production global slice object")}
    views,proved:=0,0
    for _,f:=range p.Functions{
        if f==nil||f.Package!=entryFn.Package||f.Decl==nil{continue}
        name:=f.Decl.Name.Name
        if name!="test2"&&name!="test3"{continue}
        original:=actualOwner.Info.Defs[f.Decl.Name]
        if original==nil||actualOwner.Type.Scope().Lookup(name)!=original{t.Fatal("different actual original view owner")}
        localViews:=0
        for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
            if op.Op!=IRSliceView{continue}
            if len(op.Inputs)==0||len(op.Places)!=0||len(op.Results)!=1{t.Fatal("different actual original slice-backed view")}
            e:=irRustEmitter{p:p,fn:f}
            proof:=newTypedIRSliceDiagnosticCapacityProof(e)
            load:=proof.defs[op.Inputs[0]]
            if proof.counts[op.Inputs[0]]!=1||load.Op!=IRLoad||len(load.Places)!=1||load.Places[0]==0||int(load.Places[0])>=len(f.Places)||
                f.Places[load.Places[0]].Symbol!=p.symbolIDs[actualGlobal]{t.Fatal("different actual original loaded global descriptor")}
            views++;localViews++
            equal:=e.sliceDiagnosticCapacity(op.Results[0])
            if equal{proved++}
            t.Logf("ACTUAL original checked global slice capacity owner=%s value=%d descriptor_equivalent=%t; original bounds never executed",name,op.Results[0],equal)
        }}
        if localViews!=1{t.Fatal("different original source view count",name,localViews)}
    }
    if views!=2{t.Fatal("different exact original source view roster",views)}
    recoverQualified:=prepareTypedIRRecover(p,q)!=nil
    t.Logf("actual original recover2 production source-only ownership strings=%t global_descriptor_capacity=%d/%d bounded_recover=%t",ownsStrings,proved,views,recoverQualified)
    // Record the actual next source boundary after the separately
    // qualified direct Index and immutable global slice descriptor proofs. Never infer recovery admission
    // merely from startup ownership; the original seven failures are
    // still unexecuted. A successful output is source-only evidence.
    err=emitTypedIR(p,q)
    if err!=nil{
        if len(p.Compiler.files["go2rust-manifest.json"])!=0{t.Fatal("refused original unexpectedly emitted a source manifest")}
        if got,e:=os.ReadFile(filename);e!=nil||!bytes.Equal(got,source){t.Fatal("changed original source bytes",e)}
        t.Logf("ACTUAL newly checked original recover2 source-only refusal stage=ordinary_emit: %v; no source emission or application",err)
        return
    }
    var manifest struct{Schema,Backend string;Files []Entry}
    if raw:=p.Compiler.files["go2rust-manifest.json"];len(raw)==0||json.Unmarshal(raw,&manifest)!=nil||
        manifest.Schema!="go2rust-manifest/v1"||manifest.Backend!="typed-ir"||len(manifest.Files)!=1{
        t.Fatal("different actual source-only original manifest")
    }
    entry:=manifest.Files[0]
    if filepath.Base(entry.Go)!="recover2.go"||entry.Rust!="src/go/recover2.rs"||entry.Package!=mod||entry.Role!="production"||
        entry.SHA256!=fmt.Sprintf("%x",sha256.Sum256(source))||!strings.Contains(string(p.Compiler.files[entry.Rust]),"pub fn "){
        t.Fatal("different actual original physical source mapping",entry)
    }
    if got,e:=os.ReadFile(filename);e!=nil||!bytes.Equal(got,source){t.Fatal("changed original source bytes",e)}
    t.Log("ACTUAL unexpected fresh original recover2 source-only emission completed; application never built or executed")
}

// Resolve ancestor cache aliases, but never a symlink as the actual
// reported export file. Containment and opening use the same physical
// path; the reported and resolved regular file identities must agree.
func typedIRRecover2BoundExportPath(cache,reported string)(string,error){
    fail:=func()(string,error){return "",fmt.Errorf("stock export is not the actual selected regular cache file")}
    if !filepath.IsAbs(cache)||!filepath.IsAbs(reported){return fail()}
    root,err:=filepath.EvalSymlinks(cache)
    if err!=nil||root!=cache{return fail()}
    info,err:=os.Lstat(reported)
    if err!=nil||!info.Mode().IsRegular(){return fail()}
    actual,err:=filepath.EvalSymlinks(reported)
    if err!=nil||!filepath.IsAbs(actual){return fail()}
    physical,err:=os.Lstat(actual)
    if err!=nil||!physical.Mode().IsRegular()||!os.SameFile(info,physical){return fail()}
    rel,err:=filepath.Rel(root,actual)
    if err!=nil||rel=="."||rel==".."||strings.HasPrefix(rel,".."+string(os.PathSeparator))||filepath.IsAbs(rel){return fail()}
    return actual,nil
}

func TestTypedIROfficialRecover2ExportPathCustody(t *testing.T){
    // The mandatory Linux Core runs this actual filesystem control.
    // Use the same supported Unix profile as the source diagnosis.
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    cache:=filepath.Join(root,"cache");if err=os.Mkdir(cache,0700);err!=nil{t.Fatal(err)}
    file:=filepath.Join(cache,"actual.a");if err=os.WriteFile(file,[]byte("neutral export path control"),0600);err!=nil{t.Fatal(err)}
    alias:=filepath.Join(root,"cache-alias");if err=os.Symlink(cache,alias);err!=nil{t.Fatal(err)}
    reported:=filepath.Join(alias,"actual.a")
    if got,err:=typedIRRecover2BoundExportPath(cache,reported);err!=nil||got!=file{t.Fatal("regular export under alias cache root refused",got,err)}
    if err=os.Symlink(file,filepath.Join(cache,"final-link.a"));err!=nil{t.Fatal(err)}
    if got,err:=typedIRRecover2BoundExportPath(cache,filepath.Join(alias,"final-link.a"));err==nil||got!=""{t.Fatal("symlinked final export accepted",got,err)}
    outside:=filepath.Join(root,"outside.a");if err=os.WriteFile(outside,[]byte("outside"),0600);err!=nil{t.Fatal(err)}
    if got,err:=typedIRRecover2BoundExportPath(cache,outside);err==nil||got!=""{t.Fatal("outside cache export accepted",got,err)}
}
