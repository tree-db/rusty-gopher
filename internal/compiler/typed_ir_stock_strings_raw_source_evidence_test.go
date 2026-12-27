package compiler

import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/importer"
    "go/parser"
    "go/token"
    "go/types"
    "io"
    "os"
    "path/filepath"
    "sort"
    "strings"
    "testing"
)

// This test is source evidence only. It does not prepare a provider,
// record an import owner, admit a startup action, or run a Go/Rust program.
func TestTypedIRStringsRawSelectedSourceEvidence(t *testing.T){
    typedIRMathPureTestProfile(t)
    dir:=t.TempDir()
    for name,source:=range map[string]string{
        "go.mod":"module example.invalid/strings-source-evidence\n\ngo 1.23\n",
        "main.go":`package main
import "strings"
func observe(s,t string,c byte){
    println(strings.HasPrefix(s,t),strings.HasSuffix(s,t),strings.IndexByte(s,c),strings.LastIndexByte(s,c))
}
func main(){observe("a\\x00b\\xff","b",0xff)}
`,
    }{
        if err:=os.WriteFile(filepath.Join(dir,name),[]byte(source),0600);err!=nil{t.Fatal(err)}
    }
    p,err:=loadTypedIR(dir,".","omit")
    if err!=nil{t.Fatal(err)}
    profile:=p.StockProfile
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||os.Getenv("GOCOMPILEDEBUG")!=""||
        p.GoSizes==nil||p.IntBits!=64||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||p.GoSizes.Sizeof(types.Typ[types.Uint8])!=1{
        t.Fatal("different actual pinned source profile")
    }
    var actual *types.Package
    for _,dep:=range p.SourcePackage(1).Type.Imports(){if dep.Path()=="strings"{actual=dep}}
    if actual==nil||!actual.Complete()||!p.StockPaths["strings"]||p.packageIDs[actual]!=0{t.Fatal("missing actual ordinary stock strings import")}

    // The generic file-selection utility is used solely for physical
    // source custody; no Math or other provider receipt is constructed.
    pins:=map[string]map[string]string{
        "strings":{
            "builder.go":"02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b",
            "clone.go":"5c18eb3b45b7d9ae63d0cc43f9e337c077de05dd47fd5a1ea49dafeb7e1b862b",
            "compare.go":"af4e0fa7dfe63018d9808f89a4c511eeb8d773bd6f3b030f1c9592a1e0de7a85",
            "iter.go":"067603fe06f2cec8ec607f9c9d469493901820f76af7f9e3e51136824fe8b04a",
            "reader.go":"cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
            "replace.go":"fbe8467c532ea7e5cdb848577423c4f218cbe2776907fb5c8c091006c786cdba",
            "search.go":"4fdef1f79f6e854789d9140b17ce2c2bbdbf0d4067a801e42607cf7877698cd1",
            "strings.go":"ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef",
        },
        "internal/stringslite":{"strings.go":"764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"},
        "internal/cpu":typedIRMathPurePins()["internal/cpu"],
    }
    fs:=token.NewFileSet()
    files:=map[string][]*ast.File{}
    for path,set:=range pins{
        source,selection,err:=typedIRMathPureSelected(profile,path,set,fs)
        if err!=nil{t.Fatal(err)}
        files[path]=source
        t.Logf("selected source %s: Go=%q compiled=%q assembly=%q",path,selection.goOrder,selection.compiledOrder,selection.asmOrder)
    }
    // Bytealg has a real explicit CPU-dependent init. Independently
    // pin and parse the complete selected inventory instead of passing
    // it through the no-explicit-init source helper.
    bytealg:=map[string]string{
        "bytealg.go":"d13371f1998de1505505052cfdf98f27e7bd8840ce5aa4736235ec3f629a9ba1",
        "compare_native.go":"a5de9fede104ba03d3c627fbb837ff870896d8a730359056c5e870147ea47023",
        "compare_amd64.s":"9e9482d340d3ff9a4b2aae6350fe02e80938d2cffea2ddf7f209d9c77ea93c15",
        "count_native.go":"d3eff88a61aafe415c85c0e9856bf1a22a3a0806ac116569cbc3451e8e01826f",
        "count_amd64.s":"c8a0ddfc1cc2c278d3076003a2b4fc7c7786669cdcee9f782bd9ecfaa0bb07cc",
        "equal_generic.go":"d6c5c106505c972fab2400024c14e04aa7eee1f972826e3b56787ee09f169247",
        "equal_native.go":"1db4aa0b4f804a208dbe4e8894fe05949d72e9b4492ef9fcac517e00571fe02f",
        "equal_amd64.s":"d5c88b17e90ab21582c77774684d90ca244f3224f09d05625de4d9c2d56b2b21",
        "index_amd64.go":"77d0b48b8915657b09447ba36b163134a0e3fd08a776668dbf2dadfda6915bb4",
        "index_native.go":"885de0c47293c3e4d7083972be04e365e66cc4e9411a59393b2b835fba3e3105",
        "index_amd64.s":"f475516c44e8a0bcffbef3a08daec4842d42f0f5eb211857e8af0a81d2bdad8e",
        "indexbyte_native.go":"3f9ee9987e6f71d2e7729feece762016488547d3762db2aa20030fe449898331",
        "indexbyte_amd64.s":"362335dc6a582b92f6def9f118dbdbb492194862b322b94dcedde6d90717549f",
        "lastindexbyte_generic.go":"632273eb2537352d9c14c6f37bf531bf95ff98431e212a24ce3777f436331c2d",
    }
    root,err:=filepath.EvalSymlinks(profile.GoRoot)
    if err!=nil{t.Fatal(err)}
    if err=authenticateTypedIRBytesSearchSDKHeaders(root);err!=nil{t.Fatal(err)}
    bytealgDir:=filepath.Join(root,"src","internal","bytealg")
    meta,ok:=profile.packages["internal/bytealg"]
    if !ok||!meta.Standard||!meta.Goroot||meta.ImportPath!="internal/bytealg"||meta.Name!="bytealg"||meta.ForTest!=""||meta.Export==""{t.Fatal("missing selected bytealg metadata")}
    canonical,err:=filepath.EvalSymlinks(meta.Dir)
    if err!=nil||canonical!=bytealgDir{t.Fatal("different selected bytealg directory",err)}
    physical,err:=filepath.EvalSymlinks(bytealgDir)
    if err!=nil||physical!=bytealgDir{t.Fatal("noncanonical selected bytealg directory",err)}
    if len(meta.CgoFiles)+len(meta.CFiles)+len(meta.CXXFiles)+len(meta.MFiles)+len(meta.HFiles)+len(meta.FFiles)+
        len(meta.SwigFiles)+len(meta.SwigCXXFiles)+len(meta.SysoFiles)+len(meta.EmbedFiles)+len(meta.EmbedPatterns)!=0{t.Fatal("unexpected bytealg selection category")}
    var expectedGo,expectedAsm []string
    for name,digest:=range bytealg{
        if err:=typedIRBytesPinnedFile(bytealgDir,name,digest);err!=nil{t.Fatal(err)}
        if strings.HasSuffix(name,".go"){expectedGo=append(expectedGo,name)}else{expectedAsm=append(expectedAsm,name)}
    }
    goFiles,err:=typedIRStockInventoryNames(bytealgDir,meta.GoFiles,false)
    if err!=nil{t.Fatal(err)}
    compiled,err:=typedIRStockInventoryNames(bytealgDir,profile.compiledGoFiles["internal/bytealg"],true)
    if err!=nil||!typedIRStockInventorySameSet(goFiles,expectedGo)||!typedIRStockInventorySameSet(compiled,expectedGo)||
        !typedIRStockInventorySameSet(meta.SFiles,expectedAsm){t.Fatal("different actual bytealg source inventory",err,goFiles,compiled,meta.SFiles)}
    for _,name:=range goFiles{
        raw,err:=os.ReadFile(filepath.Join(bytealgDir,name))
        if err!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!=bytealg[name]{t.Fatal("different selected bytealg source bytes",name,err)}
        file,err:=parser.ParseFile(fs,filepath.Join(bytealgDir,name),raw,parser.SkipObjectResolution)
        if err!=nil{t.Fatal(err)}
        files["internal/bytealg"]=append(files["internal/bytealg"],file)
    }
    asm,err:=os.ReadFile(filepath.Join(bytealgDir,"indexbyte_amd64.s"))
    if err!=nil||fmt.Sprintf("%x",sha256.Sum256(asm))!=bytealg["indexbyte_amd64.s"]{t.Fatal("different selected IndexByteString assembly bytes",err)}
    var indexByteStringSymbol int
    for _,line:=range strings.Split(string(asm),"\n"){
        fields:=strings.Fields(line)
        if len(fields)>=2&&fields[0]=="TEXT"&&fields[1]=="·IndexByteString(SB),"{indexByteStringSymbol++}
    }
    if indexByteStringSymbol!=1{t.Fatal("different selected IndexByteString assembly symbol census",indexByteStringSymbol)}
    t.Logf("selected bytealg Go=%q compiled=%q assembly=%q",goFiles,compiled,meta.SFiles)

    // Type-check the exact four source packages. Other direct strings
    // imports are read from their actual selected SDK export metadata,
    // not newly admitted provider roots. Their startup closure is
    // deliberately still only a census, not an effect receipt.
    checked:=map[string]*types.Package{"unsafe":types.Unsafe}
    infos:=map[string]*types.Info{}
    exported:=importer.ForCompiler(fs,"gc",func(path string)(io.ReadCloser,error){
        row,ok:=profile.packages[path]
        if !ok||!row.Standard||!row.Goroot||row.ImportPath!=path||row.Export==""{return nil,fmt.Errorf("missing selected dependency export: %s",path)}
        return os.Open(row.Export)
    })
    imports:=map[string][]string{
        "internal/cpu":{"unsafe"},
        "internal/bytealg":{"internal/cpu","unsafe"},
        "internal/stringslite":{"internal/bytealg","unsafe"},
        "strings":{"errors","internal/abi","internal/bytealg","internal/stringslite","io","iter","math/bits","sync","unicode","unicode/utf8","unsafe"},
    }
    for _,path:=range []string{"internal/cpu","internal/bytealg","internal/stringslite","strings"}{
        info:=typedIRMathPureInfo()
        conf:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes,Importer:typedIRMathPureImporter(func(dep string)(*types.Package,error){
            if pkg:=checked[dep];pkg!=nil{return pkg,nil}
            return exported.Import(dep)
        })}
        pkg,err:=conf.Check(path,fs,files[path],info)
        if err!=nil{t.Fatalf("actual selected %s source type check: %v",path,err)}
        checked[path]=pkg
        infos[path]=info
        row:=profile.packages[path]
        if !typedIRStockInventorySameSet(row.Imports,imports[path]){t.Fatal("different selected import metadata",path,row.Imports)}
        for from,to:=range row.ImportMap{if from!=to{t.Fatal("unexpected remapped import",path,from,to)}}
        var observed []string
        for _,dep:=range pkg.Imports(){
            if expected:=checked[dep.Path()];expected!=nil&&expected!=dep{t.Fatal("different checked dependency object",path,dep.Path())}
            observed=append(observed,dep.Path())
        }
        if !typedIRStockInventorySameSet(observed,imports[path]){t.Fatal("different source-checked import census",path,observed)}
    }

    lookup:=func(path,name string)*types.Func{
        fn,ok:=checked[path].Scope().Lookup(name).(*types.Func)
        if !ok||fn.Pkg()!=checked[path]||fn.Parent()!=checked[path].Scope()||fn.Origin()!=fn{t.Fatal("missing actual source function",path,name)}
        return fn
    }
    decl:=func(path,name string)*ast.FuncDecl{
        fn:=lookup(path,name)
        for _,file:=range files[path]{
            for _,d:=range file.Decls{
                if f,ok:=d.(*ast.FuncDecl);ok&&infos[path].Defs[f.Name]==fn{return f}
            }
        }
        t.Fatal("missing actual selected source declaration",path,name)
        return nil
    }
    checkSignature:=func(fn *types.Func,second,result types.BasicKind){
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
            sig.Params().Len()!=2||sig.Results().Len()!=1||!types.Identical(sig.Params().At(0).Type(),types.Typ[types.String])||
            !types.Identical(sig.Params().At(1).Type(),types.Typ[second])||!types.Identical(sig.Results().At(0).Type(),types.Typ[result]){
            t.Fatal("different checked two-argument string function signature",fn)
        }
    }
    forwards:=func(path,name,toPath,toName string){
        f:=decl(path,name)
        if f.Body==nil||len(f.Body.List)!=1{t.Fatal("different selected forwarding body",path,name)}
        ret,ok:=f.Body.List[0].(*ast.ReturnStmt)
        if !ok||len(ret.Results)!=1{t.Fatal("different selected return",path,name)}
        call,ok:=ret.Results[0].(*ast.CallExpr)
        if !ok||len(call.Args)!=2||call.Ellipsis.IsValid(){t.Fatal("different selected forward call",path,name)}
        target,ok:=call.Fun.(*ast.SelectorExpr)
        if !ok||infos[path].Uses[target.Sel]!=lookup(toPath,toName){t.Fatal("different checked forward target",path,name)}
        sig:=lookup(path,name).Type().(*types.Signature)
        for j,arg:=range call.Args{
            id,ok:=arg.(*ast.Ident)
            if !ok||infos[path].Uses[id]!=sig.Params().At(j){t.Fatal("different forwarded argument",path,name,j)}
        }
    }
    for _,name:=range []string{"HasPrefix","HasSuffix","IndexByte","LastIndexByte"}{
        second,result:=types.String,types.Bool
        if name=="IndexByte"||name=="LastIndexByte"{second,result=types.Uint8,types.Int}
        from:=lookup("strings",name)
        exported,ok:=actual.Scope().Lookup(name).(*types.Func)
        if !ok||exported.Pkg()!=actual||!types.Identical(from.Type(),exported.Type()){t.Fatal("different actual loaded public signature",name)}
        checkSignature(from,second,result)
        checkSignature(exported,second,result)
        if name=="LastIndexByte"{
            forwards("strings",name,"internal/bytealg","LastIndexByteString")
        }else{
            checkSignature(lookup("internal/stringslite",name),second,result)
            forwards("strings",name,"internal/stringslite",name)
        }
    }
    forwards("internal/stringslite","IndexByte","internal/bytealg","IndexByteString")
    checkSignature(lookup("internal/bytealg","IndexByteString"),types.Uint8,types.Int)
    checkSignature(lookup("internal/bytealg","LastIndexByteString"),types.Uint8,types.Int)
    native:=decl("internal/bytealg","IndexByteString")
    reverse:=decl("internal/bytealg","LastIndexByteString")
    if native.Body!=nil||fs.Position(native.Pos()).Filename!=filepath.Join(bytealgDir,"indexbyte_native.go")||
        reverse.Body==nil||fs.Position(reverse.Pos()).Filename!=filepath.Join(bytealgDir,"lastindexbyte_generic.go"){t.Fatal("different selected byte-search source/bodyless declarations")}

    ascii:=checked["strings"].Scope().Lookup("asciiSpace")
    initOrder:=infos["strings"].InitOrder
    if len(initOrder)!=1||len(initOrder[0].Lhs)!=1||initOrder[0].Lhs[0]!=ascii||!typedIRMathPureConstantInit(infos["strings"],initOrder[0].Rhs)||
        len(infos["internal/stringslite"].InitOrder)!=0{t.Fatal("different selected strings or stringslite package initializer census")}
    explicit:=0
    for _,file:=range files["internal/bytealg"]{
        for _,d:=range file.Decls{
            f,ok:=d.(*ast.FuncDecl)
            if !ok||f.Recv!=nil||f.Name.Name!="init"{continue}
            explicit++
            if fs.Position(f.Pos()).Filename!=filepath.Join(bytealgDir,"index_amd64.go")||f.Body==nil{t.Fatal("different selected bytealg init declaration")}
            var maxLen,x86,hasAVX2 int
            ast.Inspect(f.Body,func(node ast.Node)bool{
                id,ok:=node.(*ast.Ident);if !ok{return true}
                obj:=infos["internal/bytealg"].Uses[id]
                if obj==checked["internal/bytealg"].Scope().Lookup("MaxLen"){maxLen++}
                if obj==checked["internal/cpu"].Scope().Lookup("X86"){x86++}
                if v,ok:=obj.(*types.Var);ok&&v.Name()=="HasAVX2"&&types.Identical(v.Type(),types.Typ[types.Bool]){hasAVX2++}
                return true
            })
            if maxLen!=2||x86!=1||hasAVX2!=1{t.Fatal("different actual CPU-dependent bytealg init references",maxLen,x86,hasAVX2)}
        }
    }
    if explicit!=1||len(infos["internal/bytealg"].InitOrder)!=0{t.Fatal("different bytealg explicit/init-order census",explicit)}
    t.Log("actual four public signatures and forwarding chain checked; strings asciiSpace literal; stringslite no init; bytealg explicit CPU-dependent init retained as an unowned source effect")

    // Report the full actual selected transitive metadata roster.
    // This is a diagnostic census, not proof that any omitted init is safe.
    visited:=map[string]bool{}
    var census []string
    var visit func(string)
    visit=func(path string){
        if visited[path]{return}
        visited[path]=true
        if path=="unsafe"{census=append(census,"unsafe (compiler intrinsic package)");return}
        row,ok:=profile.packages[path]
        if !ok||!row.Standard||!row.Goroot||row.ImportPath!=path{t.Fatal("missing actual selected stock dependency metadata",path)}
        deps:=append([]string(nil),row.Imports...)
        sort.Strings(deps)
        census=append(census,fmt.Sprintf("%s Go=%d compiled=%d asm=%d deps=%s",path,len(row.GoFiles),len(profile.compiledGoFiles[path]),len(row.SFiles),strings.Join(deps,",")))
        for _,dep:=range deps{visit(dep)}
    }
    visit("strings")
    sort.Strings(census)
    t.Logf("actual selected strings dependency metadata (%d packages):\n%s",len(census),strings.Join(census,"\n"))
}
