package compiler

// A restricted stock math projection: these exact selected physical
// sources have no externally visible initialization effects needed by
// the admitted pure IEEE roots. This is not general Math startup or
// unsafe/assembly authority; only the provider's complete checked
// direct-call census can consume the resulting receipt.
import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/constant"
    "go/parser"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "strings"
)

type typedIRMathPureImporter func(string)(*types.Package,error)
func (i typedIRMathPureImporter) Import(path string)(*types.Package,error){return i(path)}

func typedIRMathPurePins()map[string]map[string]string{
    return map[string]map[string]string{
    "math":{
        "abs.go":"9608d0f0e20d941025c2bf268e8541dbecaf7e9b1524e030c390166384a7da96",
        "acosh.go":"e1b20885bef3ccb7763ae868d23120194cf38faef70f1af45d2870ccb1a00140",
        "asin.go":"846e55289485807288cf67f40a20c7f16c246dd831a784fec3e88e7af9c96a4c",
        "asinh.go":"7bd3753d8bb94eb86682c9215c6266efccd75a66701aad16fc94d9fbfb89ccb1",
        "atan.go":"777b61ebf72d42b754004fe6a5e9a4ac7fb85fb95cd5e6fef396540ce6c42ee1",
        "atan2.go":"5a928623ed08c894f79463e5941671cf889b925c1d44eb69842f4cb5fa65406e",
        "atanh.go":"2afbcd791957596e7af481c3d23640f15e2d1149d8ed70fc108ddd1d5ab79430",
        "bits.go":"eaf5a27831d55da48238beb6a86b08e8ce209cd36a535a24a457f7546ca031f7",
        "cbrt.go":"de08f8225477bd143bd5318c5f46b7e26bdb008db8e4d174c6130e751e66e335",
        "const.go":"859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c",
        "copysign.go":"9d7e6179f8bf2df156b1bd054de7ef12afe26205c1b786e3ec059b1a80284bda",
        "dim_amd64.s":"5569939ae83d71a6edd1503908f46b4480d7cca4069a59a9eb620ded1d724e90",
        "dim_asm.go":"15b346a46f5926bb90b54de6c6c3de73c55b4ad462ab69ed168f23ae1c1470f0",
        "dim.go":"d9861a32bf027b42a280c161ef764794c8437ec028706e8db316bcf56cd023e0",
        "erf.go":"31cba8a8f66d6081eb393b85e6a0d2a3737ebb3fc3fb192867e393a2907c0c8c",
        "erfinv.go":"becf9ccd6869b7035b79d8f4902286134b8a55e73747cca78bf787a66512e6da",
        "exp_amd64.go":"4c01fe9e09324bf28d617f81ace0ad03f3bf1cbd72930a772d18762fbffb32a5",
        "exp_amd64.s":"6b0b9ca5b73d27e457fa3ce283dec9fdbc8411ac3b28afe262059330c32e9980",
        "exp_asm.go":"152874757ad993e65449015bcc5e7a494c8b5139e6774f89b9c6c43a15414cda",
        "exp.go":"75d415ac8eca1afc796cd621b393153ff82d342c24f5b391dfdd6a6e70303f2b",
        "exp2_noasm.go":"199345cbae2f94fed9a9a2160d8e1a15389daa958ae92621c6adab22208e114a",
        "expm1.go":"b05c184f92e2e4bdfb09eb34e6d2474fe4570a4eaf5eb1e128d2b6904908d63c",
        "floor_amd64.s":"73cbaf1ac9f05bb7989a50fc82cce01f6ab20162ba03c8862819416cb2a270fe",
        "floor_asm.go":"8f537d2f130c98357554f7b7aca14c5dfa89614e76c8a10cfdf0bdfba8056afd",
        "floor.go":"86315519ca54caa22134e79c02126704a67c00f68dd25ea8289e958278060033",
        "fma.go":"e73845c65d1cfc98669fe58d2af47269727d41b554475056f66c41a4f21d0669",
        "frexp.go":"5f11ebcb154799d67e2d15c13673c8812557994be6141500edf0358550cffab7",
        "gamma.go":"627e52bb7a984ab2da61da481729f317eae7a320a2980c72aa6077ca9e6bd03b",
        "hypot_amd64.s":"47046a6828e174a9b0d6fa4607d64602215123f2304b1592fd28635722ae5bf6",
        "hypot_asm.go":"bb10755f29d0625ee52cbe056320a5fbc9a819f5b6e6f9462259cc9cd28bb96e",
        "hypot.go":"0118c2cfefb7f3085b6267439fff271843a06eed5445289c260b504c4954d6ed",
        "j0.go":"8d226442c38eeb79e5273980fc5d94f0ba9d4c4407d0e9a7e8db45838fc128f8",
        "j1.go":"599ddf54522dd0cf19e3cdcee1298a5ca98eaa529e6e647fb8311373f5bef1fa",
        "jn.go":"b588c5389aa3ac04eeb72b29a610bef4af02b8ee7faf3d50717d2da2219bc144",
        "ldexp.go":"d928bbad23be48527ee0c7255fd9ce5f35b60dc958d60289b5fcdfa8066524b4",
        "lgamma.go":"c07c6b7b6d57e97f47531abca86accbd23e0a0d49d8d5cb60c226e87df9c6804",
        "log_amd64.s":"5764160fdc45d72cc258a67034fefda930857a34d68d667dbb0bf73fd0e0e88b",
        "log_asm.go":"92751cae986507de5d497b53d6d5459e84b4afc22e83cdd504e13d99997dfb74",
        "log.go":"d8675d3d9c665ec0db5cc15478c03efb244301bfa1268d02ae1861bf6f2812ab",
        "log10.go":"936bbdfbe82a5b8028bd55b92666792954f3b8908a8e4e27008ec23935c96e37",
        "log1p.go":"10cb153951ada1c8c5ed3897caded00d90a7314c0640812847c3064a0c5f4b06",
        "logb.go":"9cd63343d6d38130520af9e1a107b5bce1e670357a6292e157fcab90c7b82365",
        "mod.go":"2ee912a367bbaeab29dbcf76f1112804b7eb543e8838e76bf869aab7eb5157d2",
        "modf.go":"03f1cdef8c6a368d60a88a90edf5e0b1720f3789a068a6b74b840c28c9bb037d",
        "nextafter.go":"f52cd1442fadfca48ff5f3ea8620293655180486e3ad1f88288568c797f29e15",
        "pow.go":"848a205994a0a507046a91a02ad4a95172af2fa5f6f11847acb8cb634471b670",
        "pow10.go":"75c48d71fbe5930b75f736688145efa2f6373938ce988b7bd659d5ee273378d3",
        "remainder.go":"b86740c9a71e4144feec5e728c13f18b157744151d55eeaada90c9c9f26cefef",
        "signbit.go":"4680ea79d079fdf40773678c72027558ba6af61d649fe51e73d1214bb905783f",
        "sin.go":"913640c10f5093e8cdaafa1ebebbf5175b5a156bdc0fa89d77350dd4dad3be9b",
        "sincos.go":"d1a9614979455110d808aa194fa6e2451cbfe837b11584311fbb356a664a52e5",
        "sinh.go":"325a233cb3a9f01b214a82a47ad438795122cf88f2f9e04e9fdf6819f394acda",
        "sqrt.go":"c7e036d1511bea94992014f9b8c9259e5737c385cdd5135db9092369250d4a94",
        "stubs.go":"191ed067c7368ec75c25d1f7298720e14bbe7280230aa4d6ae5f791a77452015",
        "tan.go":"b1a549f6d267acf37399b29827ecc4cc152cfb655d8a2ed6dfe56a67e58f8e60",
        "tanh.go":"a80f128fa85ddc9e94983b53f4a928f6811b96174e7920032e3e1a4367b96591",
        "trig_reduce.go":"fa54b4e9e792707630cd402f19e742ba23c574dc6255867a395e737494a61595",
        "unsafe.go":"dfe6fe17844c02c370d06d7d7ca824ce167f8dc010ef79b692f4a14fa1ffa896",
    },
    "internal/cpu":{
        "cpu_x86_other.go":"5dbc5514cdc68188286ff08c377f83c27f45a15644de8e036423309a1350f047",
        "cpu_x86.go":"d1071bde37c203929b294beb870c7a3d6d6cb0f3ee2ae45eba3a2b15beb84a50",
        "cpu_x86.s":"ee4dca9916b29475e600d85f71f0dfd134496d153c77d20a643b139cc6e18fed",
        "cpu.go":"926a074453853ebcd5a16754d716a1a2fa3af30906ae32198cf06b13a8dd911b",
        "cpu.s":"39594514f3cb069cecfc6782f81385cbb3570a2ca1b0f3028db1dfa75fd5837e",
        "datacache_x86.go":"bbd50f64070d9497f062de27710a17d1aead867054d7dd9143bf063cdcd4fbea",
    },
    "math/bits":{
        "bits_errors.go":"1341283973609b16798176456337e3a0cbff9bfb32f79673a45197223471d7c6",
        "bits_tables.go":"c4cb4a05dab6d395d9d51720893a42f0a9d1cdf8a0c2383d87268e49acb73f7f",
        "bits.go":"694e0114bda396589e8c993a3d7880a0b461da23ee64c272929a3a5b69c2acf2",
    },
    }
}


type typedIRMathPureSelection struct{
    path,root,dir,goOrder,compiledOrder,asmOrder string
}
type typedIRMathPureConstantFact struct{
    object *types.Const
    kind types.BasicKind
    valueKind constant.Kind
    value string
}
type typedIRMathPureSourceReceipt struct{
    program *IRProgram
    profile *typedIRStockProfile
    stock *types.Package
    selections [3]typedIRMathPureSelection
    constants map[string]typedIRMathPureConstantFact
}
func(a *typedIRMathPureSourceReceipt) same(b *typedIRMathPureSourceReceipt)bool{
    if a==nil||b==nil||a.program!=b.program||a.profile!=b.profile||a.stock!=b.stock||a.selections!=b.selections||len(a.constants)!=len(b.constants){return false}
    for name,fact:=range a.constants{if other,ok:=b.constants[name];!ok||other!=fact{return false}}
    return true
}

// Authenticate the fixed SDK's actual independent selected and compiled
// Go sources, and the exact selected assembly. Other profiles are refused.
func typedIRMathPureSelected(profile *typedIRStockProfile,path string,pins map[string]string,fs *token.FileSet)([]*ast.File,typedIRMathPureSelection,error){
    bad:=func(reason string)([]*ast.File,typedIRMathPureSelection,error){
        return nil,typedIRMathPureSelection{},fmt.Errorf("stock math source %s: %s",path,reason)
    }
    meta,ok:=profile.packages[path]
    if !ok||!meta.Standard||!meta.Goroot||meta.ImportPath!=path||meta.Name!=filepath.Base(path)||meta.ForTest!=""||meta.Export==""{return bad("missing actual selected metadata")}
    root,err:=filepath.EvalSymlinks(profile.GoRoot);if err!=nil{return bad(err.Error())}
    dir:=filepath.Join(root,"src",filepath.FromSlash(path))
    actual,err:=filepath.EvalSymlinks(meta.Dir);if err!=nil||actual!=dir{return bad("different actual selected source directory")}
    if canonical,err:=filepath.EvalSymlinks(dir);err!=nil||canonical!=dir{return bad("noncanonical selected source directory")}
    if len(meta.CgoFiles)+len(meta.CFiles)+len(meta.CXXFiles)+len(meta.MFiles)+len(meta.HFiles)+len(meta.FFiles)+len(meta.SwigFiles)+len(meta.SwigCXXFiles)+len(meta.SysoFiles)+len(meta.EmbedFiles)+len(meta.EmbedPatterns)!=0{
        return bad("unexpected selected source category")
    }
    expectedGo,expectedAsm:=[]string{},[]string{}
    for name:=range pins{
        if strings.HasSuffix(name,".go"){expectedGo=append(expectedGo,name)}else if strings.HasSuffix(name,".s"){expectedAsm=append(expectedAsm,name)}else{return bad("different pin category")}
    }
    goFiles,err:=typedIRStockInventoryNames(dir,meta.GoFiles,false);if err!=nil{return bad(err.Error())}
    compiled,err:=typedIRStockInventoryNames(dir,profile.compiledGoFiles[path],true);if err!=nil{return bad(err.Error())}
    if !typedIRStockInventorySameSet(goFiles,expectedGo)||!typedIRStockInventorySameSet(compiled,expectedGo)||!typedIRStockInventorySameSet(meta.SFiles,expectedAsm){return bad("different actual Go/compiled/asm selection")}
    var files []*ast.File
    for _,name:=range append(append([]string(nil),goFiles...),meta.SFiles...){
        filename:=filepath.Join(dir,name)
        if info,err:=os.Lstat(filename);err!=nil||!info.Mode().IsRegular(){return bad("nonregular selected source: "+name)}
        if canonical,err:=filepath.EvalSymlinks(filename);err!=nil||canonical!=filename{return bad("noncanonical selected source: "+name)}
        raw,err:=os.ReadFile(filename);if err!=nil{return bad(err.Error())}
        if fmt.Sprintf("%x",sha256.Sum256(raw))!=pins[name]{return bad("different selected source bytes: "+name)}
        if strings.HasSuffix(name,".go"){
            file,err:=parser.ParseFile(fs,filename,raw,parser.SkipObjectResolution)
            if err!=nil{return bad(err.Error())}
            files=append(files,file)
            for _,rawDecl:=range file.Decls{
                if fn,ok:=rawDecl.(*ast.FuncDecl);ok&&fn.Recv==nil&&fn.Name.Name=="init"{return bad("unexpected selected Go init: "+name)}
            }
        }else{
            // Exact selected native assembly bytes are pinned. The
            // two specific private Min/Max dependencies are recognized
            // only as source custody for their safe scalar mappings;
            // no native assembly is emitted or generally admitted.
            var dimSymbols map[string]bool
            if path=="math"&&name=="dim_amd64.s"{
                dimSymbols=map[string]bool{"TEXT ·archMax(SB),NOSPLIT,$0":true,"TEXT ·archMin(SB),NOSPLIT,$0":true}
            }
            if path=="math"&&name=="log_amd64.s"{
                dimSymbols=map[string]bool{"TEXT ·archLog(SB),NOSPLIT,$0":true}
            }
            for _,line:=range strings.Split(string(raw),"\n"){
                trimmed:=strings.TrimSpace(line)
                if strings.HasPrefix(trimmed,"TEXT ")&&strings.Contains(trimmed,"·init"){return bad("unexpected assembly init: "+name)}
                if dimSymbols!=nil&&strings.HasPrefix(trimmed,"TEXT "){
                    if !dimSymbols[trimmed]{return bad("different exact private math assembly symbol: "+trimmed)}
                    delete(dimSymbols,trimmed)
                }
            }
            if len(dimSymbols)!=0{return bad("missing exact private math assembly symbols")}
        }
    }
    return files,typedIRMathPureSelection{path:path,root:root,dir:dir,goOrder:strings.Join(goFiles,"\x00"),compiledOrder:strings.Join(compiled,"\x00"),asmOrder:strings.Join(meta.SFiles,"\x00")},nil
}

func typedIRMathPureInfo()*types.Info{
    return &types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{}}
}
func typedIRMathPureConstantInit(info *types.Info,e ast.Expr)bool{
    e=ast.Unparen(e)
    if info.Types[e].Value!=nil{return true}
    lit,ok:=e.(*ast.CompositeLit)
    if !ok{return false}
    typ:=info.TypeOf(lit)
    if typ==nil{return false}
    a,ok:=typ.Underlying().(*types.Array)
    if !ok{return false}
    base,ok:=a.Elem().Underlying().(*types.Basic)
    if !ok||base.Info()&(types.IsInteger|types.IsFloat)==0{return false}
    for _,elt:=range lit.Elts{
        if kv,ok:=elt.(*ast.KeyValueExpr);ok{
            if info.Types[kv.Key].Value==nil{return false}
            elt=kv.Value
        }
        if info.Types[elt].Value==nil{return false}
    }
    return true
}

// Exact closed descriptors for the selected constant-false architecture
// wrappers. Frexp is a source-only transitive dependency of Mod; the
// operation registry deliberately does not grant external Frexp calls.
type typedIRMathPureFalseWrapperSpec struct{
    public,entered,arch,flag,file string
    params,results []types.BasicKind
}
func typedIRMathPureFalseWrapperSpecFor(name string)(typedIRMathPureFalseWrapperSpec,bool){
    f,i:=types.Float64,types.Int
    switch name{
    case "Ldexp":return typedIRMathPureFalseWrapperSpec{"Ldexp","ldexp","archLdexp","haveArchLdexp","ldexp.go",[]types.BasicKind{f,i},[]types.BasicKind{f}},true
    case "Mod":return typedIRMathPureFalseWrapperSpec{"Mod","mod","archMod","haveArchMod","mod.go",[]types.BasicKind{f,f},[]types.BasicKind{f}},true
    case "Log2":return typedIRMathPureFalseWrapperSpec{"Log2","log2","archLog2","haveArchLog2","log10.go",[]types.BasicKind{f},[]types.BasicKind{f}},true
    case "Frexp":return typedIRMathPureFalseWrapperSpec{"Frexp","frexp","archFrexp","haveArchFrexp","frexp.go",[]types.BasicKind{f},[]types.BasicKind{f,i}},true
    }
    return typedIRMathPureFalseWrapperSpec{},false
}

// Verify both actual checked target objects and arguments, but grant
// only the entered private source dependency. The false architecture
// stub is not a projected source root and its body is never admitted.
func typedIRMathPureCheckedFalseWrapper(pkg *types.Package,info *types.Info,d *ast.FuncDecl,name string)bool{
    spec,ok:=typedIRMathPureFalseWrapperSpecFor(name)
    if !ok||pkg==nil||info==nil||d==nil||d.Body==nil||len(d.Body.List)!=2{return false}
    wrapper,ok:=pkg.Scope().Lookup(spec.public).(*types.Func)
    if !ok||info.Defs[d.Name]!=wrapper||wrapper.Pkg()!=pkg||d.Recv!=nil{return false}
    selected,ok:=pkg.Scope().Lookup(spec.entered).(*types.Func)
    if !ok||selected.Pkg()!=pkg||!types.Identical(wrapper.Type(),selected.Type()){return false}
    arch,ok:=pkg.Scope().Lookup(spec.arch).(*types.Func)
    if !ok||arch.Pkg()!=pkg||!types.Identical(wrapper.Type(),arch.Type()){return false}
    flag,ok:=pkg.Scope().Lookup(spec.flag).(*types.Const)
    if !ok||flag.Pkg()!=pkg||flag.Val().ExactString()!="false"{return false}
    branch,ok:=d.Body.List[0].(*ast.IfStmt)
    if !ok||branch.Init!=nil||branch.Else!=nil||len(branch.Body.List)!=1{return false}
    cond,ok:=branch.Cond.(*ast.Ident)
    if !ok||info.Uses[cond]!=flag||info.Types[cond].Value==nil||info.Types[cond].Value.ExactString()!="false"{return false}
    sig,ok:=wrapper.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        sig.Params().Len()!=len(spec.params)||sig.Results().Len()!=len(spec.results){return false}
    for j,kind:=range spec.params{if !types.Identical(sig.Params().At(j).Type(),types.Typ[kind]){return false}}
    for j,kind:=range spec.results{if !types.Identical(sig.Results().At(j).Type(),types.Typ[kind]){return false}}
    returns:=func(stmt ast.Stmt,target *types.Func)bool{
        ret,ok:=stmt.(*ast.ReturnStmt)
        if !ok||len(ret.Results)!=1{return false}
        call,ok:=ret.Results[0].(*ast.CallExpr)
        if !ok||len(call.Args)!=len(spec.params)||call.Ellipsis.IsValid(){return false}
        callee,ok:=call.Fun.(*ast.Ident)
        if !ok||info.Uses[callee]!=target{return false}
        for j,arg:=range call.Args{
            id,ok:=arg.(*ast.Ident)
            if !ok||info.Uses[id]!=sig.Params().At(j){return false}
        }
        return true
    }
    return returns(branch.Body.List[0],arch)&&returns(d.Body.List[1],selected)
}
// Log is only the selected transitive Log2 dependency, not an API grant.
// Validate both checked targets, but only archLog enters the source closure.
func typedIRMathPureCheckedLogWrapper(pkg *types.Package, info *types.Info, d *ast.FuncDecl) bool {
    if pkg==nil||info==nil||d==nil||d.Body==nil||d.Recv!=nil||len(d.Body.List)!=2{return false}
    wrapper,ok:=pkg.Scope().Lookup("Log").(*types.Func);if !ok||wrapper.Pkg()!=pkg||info.Defs[d.Name]!=wrapper{return false}
    sig,ok:=wrapper.Type().(*types.Signature);if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||sig.Params().Len()!=1||sig.Results().Len()!=1||!types.Identical(sig.Params().At(0).Type(),types.Typ[types.Float64])||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Float64]){return false}
    arch,ok:=pkg.Scope().Lookup("archLog").(*types.Func);if !ok||arch.Pkg()!=pkg||!types.Identical(wrapper.Type(),arch.Type()){return false}
    fallback,ok:=pkg.Scope().Lookup("log").(*types.Func);if !ok||fallback.Pkg()!=pkg||!types.Identical(wrapper.Type(),fallback.Type()){return false}
    flag,ok:=pkg.Scope().Lookup("haveArchLog").(*types.Const);if !ok||flag.Pkg()!=pkg||flag.Val().ExactString()!="true"{return false}
    branch,ok:=d.Body.List[0].(*ast.IfStmt);if !ok||branch.Init!=nil||branch.Else!=nil||len(branch.Body.List)!=1{return false}
    cond,ok:=branch.Cond.(*ast.Ident);if !ok||info.Uses[cond]!=flag||info.Types[cond].Value==nil||info.Types[cond].Value.ExactString()!="true"{return false}
    returns:=func(stmt ast.Stmt,target *types.Func)bool{
        ret,ok:=stmt.(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return false}
        call,ok:=ret.Results[0].(*ast.CallExpr);if !ok||len(call.Args)!=1||call.Ellipsis.IsValid(){return false}
        callee,ok:=call.Fun.(*ast.Ident);if !ok||info.Uses[callee]!=target{return false}
        arg,ok:=call.Args[0].(*ast.Ident);return ok&&info.Uses[arg]==sig.Params().At(0)
    }
    return returns(branch.Body.List[0],arch)&&returns(d.Body.List[1],fallback)
}
func typedIRMathPureLdexpFalseWrapper(pkg *types.Package,info *types.Info,d *ast.FuncDecl)bool{
    return typedIRMathPureCheckedFalseWrapper(pkg,info,d,"Ldexp")
}

// Proof of the specific projected pure stock roots. The math package's
// only nonconstant initializer is the private read of CPU flags useFMA;
// it is not a generic no-work package. That feature state and all
// private tables are unreachable from the complete admitted root set.
// A different call/import/effect profile cannot use this receipt.
func authenticateTypedIRMathPureSource(p *IRProgram,actual *types.Package)(*typedIRMathPureSourceReceipt,error){
    bad:=func(reason string)(*typedIRMathPureSourceReceipt,error){return nil,fmt.Errorf("stock math pure-source proof: %s",reason)}
    if p==nil||p.StockProfile==nil||actual==nil||actual.Path()!="math"||actual.Name()!="math"||!actual.Complete()||
        p.packageIDs[actual]!=0||!p.StockPaths["math"]||p.GoSizes==nil||p.IntBits!=64{return bad("missing actual checked stock owner/width")}
    profile:=p.StockProfile
    if profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||
        profile.GoFlags!=""||profile.GoExperiment!=""||os.Getenv("GOCOMPILEDEBUG")!=""||os.Getenv("GOEXPERIMENT")!=""||
        p.GoSizes.Sizeof(types.Typ[types.Int])!=8||p.GoSizes.Sizeof(types.Typ[types.Uint])!=8{return bad("different actual selected default Go profile")}
    result:=&typedIRMathPureSourceReceipt{program:p,profile:profile,stock:actual}
    fs:=token.NewFileSet()
    selected:=typedIRMathPurePins()
    checked:=map[string]*types.Package{"unsafe":types.Unsafe}
    infos:=map[string]*types.Info{}
    files:=map[string][]*ast.File{}
    for n,path:=range []string{"internal/cpu","math/bits","math"}{
        var err error
        files[path],result.selections[n],err=typedIRMathPureSelected(profile,path,selected[path],fs)
        if err!=nil{return nil,err}
        info:=typedIRMathPureInfo()
        conf:=types.Config{GoVersion:"go1.26",Sizes:p.GoSizes,Importer:typedIRMathPureImporter(func(path string)(*types.Package,error){
            if pkg:=checked[path];pkg!=nil{return pkg,nil}
            return nil,fmt.Errorf("unexpected selected math dependency %q",path)
        })}
        pkg,err:=conf.Check(path,fs,files[path],info)
        if err!=nil{return bad(err.Error())}
        checked[path]=pkg
        infos[path]=info
    }
    for path,expected:=range map[string][]string{"math":{"internal/cpu","math/bits","unsafe"},"internal/cpu":{"unsafe"},"math/bits":{"unsafe"}}{
        meta:=profile.packages[path]
        if !typedIRStockInventorySameSet(meta.Imports,expected){return bad("different actual selected Go-list dependencies: "+path)}
        for from,to:=range meta.ImportMap{if from!=to{return bad("different remapped stock dependency: "+path)}}
        observed:=[]string{}
        for _,dep:=range checked[path].Imports(){
            if checked[dep.Path()]!=dep{return bad("different source-checked dependency object: "+path)}
            observed=append(observed,dep.Path())
        }
        if !typedIRStockInventorySameSet(observed,expected){return bad("different actual source-checked imports: "+path)}
    }
    mathPkg,cpu:=checked["math"],checked["internal/cpu"]
    useFMA:=0
    for path,info:=range infos{
        for _,init:=range info.InitOrder{
            if typedIRMathPureConstantInit(info,init.Rhs){continue}
            if path!="math"||len(init.Lhs)!=1||init.Lhs[0]!=mathPkg.Scope().Lookup("useFMA"){return bad("unproved selected startup RHS: "+path)}
            expr,ok:=ast.Unparen(init.Rhs).(*ast.BinaryExpr)
            if !ok||expr.Op!=token.LAND{return bad("different checked private math initializer")}
            field:=func(e ast.Expr,name string)bool{
                s,ok:=ast.Unparen(e).(*ast.SelectorExpr);if !ok||s.Sel.Name!=name{return false}
                x,ok:=ast.Unparen(s.X).(*ast.SelectorExpr);if !ok{return false}
                if info.Uses[x.Sel]!=cpu.Scope().Lookup("X86"){return false}
                selected:=info.Selections[s];if selected==nil||selected.Kind()!=types.FieldVal{return false}
                v,ok:=selected.Obj().(*types.Var)
                return ok&&v.Name()==name&&types.Identical(v.Type(),types.Typ[types.Bool])
            }
            if !field(expr.X,"HasAVX")||!field(expr.Y,"HasFMA"){return bad("different actual CPU feature read")}
            useFMA++
        }
    }
    if useFMA!=1{return bad("different private nonconstant initializer census")}
    for _,pkg:=range []*types.Package{mathPkg,actual}{
        for _,name:=range pkg.Scope().Names(){
            if v,ok:=pkg.Scope().Lookup(name).(*types.Var);ok&&v.Exported(){return bad("unexpected exported math state: "+name)}
        }
    }
    // Canonical exported constants have independent exact selected
    // source values and carry no operation or state authority. Bind
    // the actual export object to the separately checked SDK declaration.
    result.constants=map[string]typedIRMathPureConstantFact{}
    for _,name:=range mathPkg.Scope().Names(){
        selected,ok:=mathPkg.Scope().Lookup(name).(*types.Const)
        if !ok||!selected.Exported(){continue}
        exported,ok:=actual.Scope().Lookup(name).(*types.Const)
        basic,bok:=selected.Type().(*types.Basic)
        if !ok||!bok||selected.Pkg()!=mathPkg||exported.Pkg()!=actual||
            !types.Identical(selected.Type(),exported.Type())||selected.Val()==nil||exported.Val()==nil||
            selected.Val().Kind()!=exported.Val().Kind()||selected.Val().ExactString()!=exported.Val().ExactString(){
            return bad("different selected math constant: "+name)
        }
        result.constants[name]=typedIRMathPureConstantFact{exported,basic.Kind(),selected.Val().Kind(),selected.Val().ExactString()}
    }
    for _,name:=range actual.Scope().Names(){
        if c,ok:=actual.Scope().Lookup(name).(*types.Const);ok&&c.Exported(){
            if result.constants[name].object!=c{return bad("different exported math constant census: "+name)}
        }
    }
    if len(result.constants)==0{return bad("missing exact selected exported math constants")}
    // The admitted roots only call one another and use local scalars
    // and constants. The four exact bit conversion functions have a
    // known internal unsafe.Pointer type conversion, with no permission
    // to lower other unsafe source; Rust maps those four safely.
    roots:=typedIRMathPureRootNames()
    // These exact private dependencies are checked transitively
    // from the public scalar API roots. They are not callable provider
    // roots or export/admission authority.
    privateArity:=map[string]int{"sqrt":1,"min":2,"max":2,"archMin":2,"archMax":2,"ilogb":1,"normalize":1,"ldexp":2,"mod":2,"frexp":1,"log2":1,"archLog":1}
    sourceRoots:=map[string]bool{}
    for name:=range roots{sourceRoots[name]=true}
    for name:=range privateArity{sourceRoots[name]=true}
    // Exact source-only wrapper dependency; not an operation root.
    sourceRoots["Frexp"]=true
    sourceRoots["Log"]=true
    for _,name:=range []string{"haveArchMin","haveArchMax"}{
        selected,ok:=mathPkg.Scope().Lookup(name).(*types.Const)
        if !ok||selected.Val().ExactString()!="true"{return bad("different pinned Min/Max implementation selection: "+name)}
    }
    seen:=map[string]bool{}
    info:=infos["math"]
    for _,file:=range files["math"]{
        for _,d:=range file.Decls{
            fn,ok:=d.(*ast.FuncDecl)
            if !ok||!sourceRoots[fn.Name.Name]{continue}
            name:=fn.Name.Name
            if fn.Recv!=nil||info.Defs[fn.Name]!=mathPkg.Scope().Lookup(name)||seen[name]{return bad("different actual root declaration: "+name)}
            if arity,private:=privateArity[name];private{
                helper,ok:=info.Defs[fn.Name].(*types.Func)
                if !ok||helper.Exported(){return bad("different private math dependency declaration: "+name)}
                sig,ok:=helper.Type().(*types.Signature)
                results:=[]types.BasicKind{types.Float64}
                switch name{
                case "ilogb":results=[]types.BasicKind{types.Int}
                case "normalize","frexp":results=[]types.BasicKind{types.Float64,types.Int}
                }
                if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.RecvTypeParams())!=0||
                    typedIRParamLen(sig.TypeParams())!=0||sig.Params().Len()!=arity||sig.Results().Len()!=len(results){
                    return bad("different checked private math dependency signature: "+name)
                }
                for n,kind:=range results{
                    if !types.Identical(sig.Results().At(n).Type(),types.Typ[kind]){
                        return bad("different checked private math dependency result: "+name)
                    }
                }
                for n:=0;n<arity;n++{
                    kind:=types.Float64
                    if name=="ldexp"&&n==1{kind=types.Int}
                    if !types.Identical(sig.Params().At(n).Type(),types.Typ[kind]){
                        return bad("different checked private math dependency parameter: "+name)
                    }
                }
            }
            seen[name]=true
            if spec,selectedWrapper:=typedIRMathPureFalseWrapperSpecFor(name);selectedWrapper{
                flag:=mathPkg.Scope().Lookup(spec.flag)
                sourceExport,actualExport:=mathPkg.Scope().Lookup(name),actual.Scope().Lookup(name)
                if flag==nil||fs.Position(flag.Pos()).Filename!=filepath.Join(result.selections[2].dir,"stubs.go")||
                    fs.Position(fn.Name.Pos()).Filename!=filepath.Join(result.selections[2].dir,spec.file)||
                    sourceExport==nil||actualExport==nil||!types.Identical(sourceExport.Type(),actualExport.Type())||
                    !typedIRMathPureCheckedFalseWrapper(mathPkg,info,fn,name){return bad("different selected false architecture wrapper: "+name)}
                continue // entered private root is checked independently
            }
            if name=="Log"{
                flag:=mathPkg.Scope().Lookup("haveArchLog")
                sourceExport,actualExport:=mathPkg.Scope().Lookup(name),actual.Scope().Lookup(name)
                if flag==nil||fs.Position(flag.Pos()).Filename!=filepath.Join(result.selections[2].dir,"log_asm.go")||
                    fs.Position(fn.Name.Pos()).Filename!=filepath.Join(result.selections[2].dir,"log.go")||
                    sourceExport==nil||actualExport==nil||!types.Identical(sourceExport.Type(),actualExport.Type())||
                    !typedIRMathPureCheckedLogWrapper(mathPkg,info,fn){return bad("different exact selected Log architecture wrapper")}
                continue
            }
            if name=="archLog"{
                if fn.Body!=nil||fs.Position(fn.Name.Pos()).Filename!=filepath.Join(result.selections[2].dir,"log_asm.go"){return bad("different exact selected private Log assembly declaration")}
                continue
            }
            if source,ok:=map[string]string{"ldexp":"ldexp.go","mod":"mod.go","frexp":"frexp.go","log2":"log10.go"}[name];ok&&
                fs.Position(fn.Name.Pos()).Filename!=filepath.Join(result.selections[2].dir,source){return bad("different selected private source: "+name)}
            if name=="archMin"||name=="archMax"{
                // These exact private bodyless declarations are bound
                // to the pinned selected dim_amd64.s symbols above.
                // They remain source-only and are never provider roots.
                if fn.Body!=nil||fs.Position(fn.Name.Pos()).Filename!=filepath.Join(result.selections[2].dir,"dim_asm.go"){
                    return bad("different exact private Min/Max assembly declaration: "+name)
                }
                continue
            }
            if fn.Body==nil{return bad("unproved bodyless math dependency: "+name)}
            var rootErr error
            ast.Inspect(fn.Body,func(n ast.Node)bool{
                if rootErr!=nil{return false}
                ident,ok:=n.(*ast.Ident);if !ok{return true}
                obj:=info.Uses[ident];if obj==nil||obj.Pkg()==nil{return true}
                if obj.Pkg()==types.Unsafe{
                    if obj!=types.Unsafe.Scope().Lookup("Pointer")||!typedIRMathPureBitName(name){rootErr=fmt.Errorf("unproved external operation: %s",obj)}
                    return rootErr==nil
                }
                if obj.Pkg()!=mathPkg{rootErr=fmt.Errorf("unsupported external root dependency: %s",obj);return false}
                switch obj:=obj.(type){
                case *types.Var:
                    if obj.Parent()==mathPkg.Scope(){rootErr=fmt.Errorf("root reaches package state: %s",obj)}
                case *types.Func:
                    if obj.Parent()==mathPkg.Scope()&&!sourceRoots[obj.Name()]{rootErr=fmt.Errorf("unproved transitive root: %s",obj)}
                }
                return rootErr==nil
            })
            if rootErr!=nil{return bad(rootErr.Error())}
        }
    }
    if len(seen)!=len(sourceRoots){return bad("different canonical math source closure census")}
    for name:=range roots{
        a,b:=actual.Scope().Lookup(name),mathPkg.Scope().Lookup(name)
        if a==nil||b==nil||!types.Identical(a.Type(),b.Type()){return bad("different actual selected export signature: "+name)}
        fn,_:=a.(*types.Func)
        if _,ok,err:=typedIRMathPureSignature(fn);err!=nil||!ok{return bad("different actual canonical API descriptor: "+name)}
    }
    return result,nil
}
