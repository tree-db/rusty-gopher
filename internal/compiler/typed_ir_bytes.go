package compiler

// Canonical stock bytes comparisons, boundary checks, and ordinary search. Operands are
// already sampled Go slice descriptors from the common typed IR. This
// independent provider does not admit Buffer, Reader, other bytes
// calls/state, retained functions, or any application-specific source.

import (
    "crypto/sha256"
    "fmt"
    "go/types"
    "os"
    "path/filepath"
)

type typedIRBytesSourceProfile struct {
    root,dir,bytealgDir string
}

func typedIRBytesPinnedFile(dir,name,digest string)error{
    path:=filepath.Join(dir,name)
    info,err:=os.Lstat(path)
    if err!=nil{return err}
    if !info.Mode().IsRegular(){return fmt.Errorf("bytes provider source is not a regular file: %s",name)}
    data,err:=os.ReadFile(path)
    if err!=nil{return err}
    if fmt.Sprintf("%x",sha256.Sum256(data))!=digest{return fmt.Errorf("bytes provider source digest mismatch: %s",name)}
    return nil
}

func typedIRBytesContainsOnce(files []string,name string)bool{
    n:=0
    for _,x:=range files{if x==name{n++}}
    return n==1
}

// Authenticate the same stock source profile captured with the actual
// Go export metadata. The full bytes source selection is pinned,
// including its private error/constant initialization. Also bind the
// selected actual Linux/amd64 bytealg comparison implementation. The
// Base receipt implements four documented total operations; a separate
// lazy receipts authenticate five ordinary search roots. Neither emits
// the Go assembler or a general bytealg API.
func authenticateTypedIRBytesSource(profile *typedIRStockProfile)(*typedIRBytesSourceProfile,error){
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        !filepath.IsAbs(profile.GoRoot){
        return nil,fmt.Errorf("bytes comparison requires the selected stock Go 1.26.3 linux/amd64 source")
    }
    root,err:=filepath.EvalSymlinks(profile.GoRoot)
    if err!=nil{return nil,err}
    pkg,ok:=profile.packages["bytes"]
    if !ok||!pkg.Standard||!pkg.Goroot||pkg.ImportPath!="bytes"||!filepath.IsAbs(pkg.Dir){
        return nil,fmt.Errorf("missing actual stock bytes metadata")
    }
    dir:=filepath.Join(root,"src","bytes")
    selected,err:=filepath.EvalSymlinks(pkg.Dir)
    if err!=nil{return nil,err}
    if selected!=dir||len(pkg.GoFiles)!=4||
        len(pkg.CgoFiles)+len(pkg.SFiles)+len(pkg.CFiles)+len(pkg.CXXFiles)+len(pkg.MFiles)+len(pkg.FFiles)+
        len(pkg.SwigFiles)+len(pkg.SwigCXXFiles)+len(pkg.SysoFiles)+len(pkg.EmbedFiles)+len(pkg.EmbedPatterns)!=0{
        return nil,fmt.Errorf("bytes selected source layout differs from pinned stock")
    }
    pins:=map[string]string{
        "bytes.go":"2228844174e0f9b5e751bade463cb9ad5f0cd8ef209f5cabcb3cc18d8844438c",
        "buffer.go":"4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119",
        "reader.go":"5b42a3100971836c10b1e0d3699b46cffd41c8be23d09e1642ee42ff795dc6ab",
        "iter.go":"628f8dc51af2c70325050c0125340ec01c6a7da84c53f2f5ae3ec040c7e5fc6f",
    }
    for _,name:=range pkg.GoFiles{
        digest,ok:=pins[name]
        if !ok{return nil,fmt.Errorf("unexpected selected stock bytes file: %s",name)}
        if err=typedIRBytesPinnedFile(dir,name,digest);err!=nil{return nil,err}
        delete(pins,name)
    }
    if len(pins)!=0{return nil,fmt.Errorf("incomplete selected stock bytes source")}
    dep,ok:=profile.packages["internal/bytealg"]
    if !ok||!dep.Standard||!dep.Goroot||dep.ImportPath!="internal/bytealg"||!filepath.IsAbs(dep.Dir)||
        !typedIRBytesContainsOnce(pkg.Imports,"internal/bytealg")||
        !typedIRBytesContainsOnce(dep.GoFiles,"compare_native.go")||
        !typedIRBytesContainsOnce(dep.SFiles,"compare_amd64.s"){
        return nil,fmt.Errorf("missing actual selected stock bytealg comparison source")
    }
    depDir:=filepath.Join(root,"src","internal","bytealg")
    selectedDep,err:=filepath.EvalSymlinks(dep.Dir)
    if err!=nil{return nil,err}
    if selectedDep!=depDir{return nil,fmt.Errorf("different stock bytealg source directory")}
    for _,p:=range []struct{name,digest string}{
        {"compare_native.go","a5de9fede104ba03d3c627fbb837ff870896d8a730359056c5e870147ea47023"},
        {"compare_amd64.s","9e9482d340d3ff9a4b2aae6350fe02e80938d2cffea2ddf7f209d9c77ea93c15"},
    }{
        if err=typedIRBytesPinnedFile(depDir,p.name,p.digest);err!=nil{return nil,err}
    }
    return &typedIRBytesSourceProfile{root:root,dir:dir,bytealgDir:depDir},nil
}

// A separate receipt adds only the selected dependencies of Index and
// IndexByte. Ordinary Equal/Compare and boundary-only programs retain
// their previous source gate; no private bytealg function is callable.
type typedIRBytesSearchSourceProfile struct {
    stock *typedIRStockProfile
    bytes *typedIRBytesSourceProfile
}

func authenticateTypedIRBytesSearchSelection(profile *typedIRStockProfile,source *typedIRBytesSourceProfile)error{
    if profile==nil||source==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||
        profile.GoArch!="amd64"||profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||
        os.Getenv("GOCOMPILEDEBUG")!=""||os.Getenv("GOEXPERIMENT")!=""{
        return fmt.Errorf("byte search requires the pinned ordinary Go source profile")
    }
    root,err:=filepath.EvalSymlinks(profile.GoRoot)
    if err!=nil||root!=source.root{return fmt.Errorf("byte search source root differs")}
    // The existing authenticated source profile binds bytes and bytealg
    // directories and all selected public bytes source. Here independently
    // bind the actual compiled selection for both packages.
    for _,row:=range []struct{path,dir string}{{"bytes",source.dir},{"internal/bytealg",source.bytealgDir}}{
        meta,ok:=profile.packages[row.path]
        if !ok||!meta.Goroot||!meta.Standard||meta.ImportPath!=row.path{return fmt.Errorf("missing actual byte search source metadata: %s",row.path)}
        selected,err:=filepath.EvalSymlinks(meta.Dir)
        if err!=nil||selected!=row.dir{return fmt.Errorf("byte search selected source directory differs: %s",row.path)}
        goFiles,err:=typedIRStockInventoryNames(row.dir,meta.GoFiles,false);if err!=nil{return err}
        compiled,err:=typedIRStockInventoryNames(row.dir,profile.compiledGoFiles[row.path],true);if err!=nil{return err}
        if !typedIRStockInventorySameSet(goFiles,compiled){return fmt.Errorf("byte search compiled source selection differs: %s",row.path)}
    }
    dep:=profile.packages["internal/bytealg"]
    // CPU features choose different search kernels/cutoffs, but not the
    // public result. Bind their actual package identity, without exposing
    // CPU feature state or emitting any private dependency.
    cpu,ok:=profile.packages["internal/cpu"]
    if !ok||!cpu.Standard||!cpu.Goroot||cpu.ImportPath!="internal/cpu"||!typedIRBytesContainsOnce(dep.Imports,"internal/cpu"){
        return fmt.Errorf("missing actual byte search CPU dependency")
    }
    cpuDir,err:=filepath.EvalSymlinks(cpu.Dir)
    if err!=nil||cpuDir!=filepath.Join(source.root,"src","internal","cpu"){return fmt.Errorf("byte search CPU dependency directory differs")}
    return nil
}

func authenticateTypedIRBytesSearchSource(profile *typedIRStockProfile,source *typedIRBytesSourceProfile)(*typedIRBytesSearchSourceProfile,error){
    if err:=authenticateTypedIRBytesSearchSelection(profile,source);err!=nil{return nil,err}
    dep:=profile.packages["internal/bytealg"]
    for _,pin:=range []struct{name,digest string;assembly bool}{
        {"index_native.go","885de0c47293c3e4d7083972be04e365e66cc4e9411a59393b2b835fba3e3105",false},
        {"index_amd64.go","77d0b48b8915657b09447ba36b163134a0e3fd08a776668dbf2dadfda6915bb4",false},
        {"index_amd64.s","f475516c44e8a0bcffbef3a08daec4842d42f0f5eb211857e8af0a81d2bdad8e",true},
        {"indexbyte_native.go","3f9ee9987e6f71d2e7729feece762016488547d3762db2aa20030fe449898331",false},
        {"indexbyte_amd64.s","362335dc6a582b92f6def9f118dbdbb492194862b322b94dcedde6d90717549f",true},
        {"bytealg.go","d13371f1998de1505505052cfdf98f27e7bd8840ce5aa4736235ec3f629a9ba1",false},
        {"equal_native.go","1db4aa0b4f804a208dbe4e8894fe05949d72e9b4492ef9fcac517e00571fe02f",false},
        {"equal_amd64.s","d5c88b17e90ab21582c77774684d90ca244f3224f09d05625de4d9c2d56b2b21",true},
    }{
        files:=dep.GoFiles;if pin.assembly{files=dep.SFiles}
        if !typedIRBytesContainsOnce(files,pin.name){return nil,fmt.Errorf("missing selected byte search dependency: %s",pin.name)}
        if err:=typedIRBytesPinnedFile(source.bytealgDir,pin.name,pin.digest);err!=nil{return nil,err}
    }
    return &typedIRBytesSearchSourceProfile{stock:profile,bytes:source},nil
}

// Reverse search needs its own selected dependencies. Forward search
// receipts do not confer reverse API authority, and reverse-only programs
// do not require the forward assembly source.
type typedIRBytesReverseSearchSourceProfile struct {
    stock *typedIRStockProfile
    bytes *typedIRBytesSourceProfile
}

func authenticateTypedIRBytesReverseSearchSource(profile *typedIRStockProfile,source *typedIRBytesSourceProfile)(*typedIRBytesReverseSearchSourceProfile,error){
    if err:=authenticateTypedIRBytesSearchSelection(profile,source);err!=nil{return nil,err}
    dep:=profile.packages["internal/bytealg"]
    for _,pin:=range []struct{name,digest string;assembly bool}{
        {"lastindexbyte_generic.go","632273eb2537352d9c14c6f37bf531bf95ff98431e212a24ce3777f436331c2d",false},
        {"bytealg.go","d13371f1998de1505505052cfdf98f27e7bd8840ce5aa4736235ec3f629a9ba1",false},
        {"equal_native.go","1db4aa0b4f804a208dbe4e8894fe05949d72e9b4492ef9fcac517e00571fe02f",false},
        {"equal_amd64.s","d5c88b17e90ab21582c77774684d90ca244f3224f09d05625de4d9c2d56b2b21",true},
    }{
        files:=dep.GoFiles;if pin.assembly{files=dep.SFiles}
        if !typedIRBytesContainsOnce(files,pin.name){return nil,fmt.Errorf("missing selected reverse byte search dependency: %s",pin.name)}
        if err:=typedIRBytesPinnedFile(source.bytealgDir,pin.name,pin.digest);err!=nil{return nil,err}
    }
    return &typedIRBytesReverseSearchSourceProfile{stock:profile,bytes:source},nil
}

func typedIRBytesReverseSearchName(name string)bool{
    return name=="LastIndex"||name=="LastIndexByte"
}

func typedIRBytesSearchName(name string)bool{
    switch name{case "Contains","Index","IndexByte":return true}
    return false
}

type typedIRBytesOperation struct {
    name string
    equal bool // retained exact Equal-only discriminator for existing callers
    result types.Type
    second types.Type
}

func typedIRBytesSignature(fn *types.Func)(typedIRBytesOperation,bool,error){
    if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="bytes"||
        fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn{
        return typedIRBytesOperation{},false,nil
    }
    byts:=types.NewSlice(types.Typ[types.Uint8])
    var op typedIRBytesOperation
    switch fn.Name(){
    case "Equal":op=typedIRBytesOperation{name:fn.Name(),equal:true,result:types.Typ[types.Bool],second:byts}
    case "HasPrefix","HasSuffix","Contains":op=typedIRBytesOperation{name:fn.Name(),result:types.Typ[types.Bool],second:byts}
    case "Compare","Index","LastIndex":op=typedIRBytesOperation{name:fn.Name(),result:types.Typ[types.Int],second:byts}
    case "IndexByte","LastIndexByte":op=typedIRBytesOperation{name:fn.Name(),result:types.Typ[types.Int],second:types.Typ[types.Uint8]}
    default:return op,false,nil
    }
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=2||sig.Results().Len()!=1||
        sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0||
        !types.Identical(sig.Params().At(0).Type(),byts)||!types.Identical(sig.Params().At(1).Type(),op.second)||
        !types.Identical(sig.Results().At(0).Type(),op.result){
        return op,true,fmt.Errorf("canonical bytes comparison signature differs: %s",fn.Name())
    }
    return op,true,nil
}

type typedIRBytesProvider struct {
    program *IRProgram
    stock *types.Package
    owners map[*types.Package]bool
    profile *typedIRBytesSourceProfile
    searchSource *typedIRBytesSearchSourceProfile
    reverseSource *typedIRBytesReverseSearchSourceProfile
}

func(q *typedIRBytesProvider) symbol(id IRSymbolID)types.Object{
    if id==0||int(id)>=len(q.program.Symbols){return nil}
    return q.program.Symbols[id].Object
}

func(q *typedIRBytesProvider) valueMatches(f *IRFunction,id IRValueID,expected types.Type)bool{
    if f==nil||id==0||int(id)>=len(f.Values){return false}
    t:=f.Values[id].Type
    return t!=0&&int(t)<len(q.program.Types)&&q.program.Types[t].Go!=nil&&types.Identical(q.program.Types[t].Go,expected)
}

func(q *typedIRBytesProvider) checkCall(f *IRFunction,i IRInstr)(typedIRBytesOperation,error){
    obj,_:=q.symbol(i.Symbol).(*types.Func)
    op,ok,err:=typedIRBytesSignature(obj)
    if err!=nil{return op,err}
    byts:=types.NewSlice(types.Typ[types.Uint8])
    if !ok||obj.Pkg()!=q.stock||i.Op!=IRCall||i.Callee!=0||i.Receiver!=IRReceiverNone||
        i.Closure!=0||i.Spread||i.Ellipsis||len(i.Places)!=0||len(i.FieldPath)!=0||
        len(i.Inputs)!=2||len(i.Results)>1||i.Type==0||int(i.Type)>=len(q.program.Types)||
        q.program.Types[i.Type].Go==nil||
        !q.valueMatches(f,i.Inputs[0],byts)||!q.valueMatches(f,i.Inputs[1],op.second){
        return op,irUnsupported(i.Span,"unsupported or mismatched canonical bytes comparison")
    }
    // The shared checked ordinary-command predicate excludes nonordinary
    // profiles; no new operation extends the existing Equal/Compare scope.
    if (op.name=="HasPrefix"||op.name=="HasSuffix")&&!typedIRMathPureOrdinaryCommand(q.program,q.program.StockProfile){
        return op,irUnsupported(i.Span,"byte boundary comparison requires an ordinary checked stock command profile")
    }
    if typedIRBytesSearchName(op.name){
        if !typedIRMathPureOrdinaryCommand(q.program,q.program.StockProfile)||
            q.searchSource==nil||q.searchSource.stock!=q.program.StockProfile||q.searchSource.bytes!=q.profile||
            q.program.GoSizes==nil||q.program.GoSizes.Sizeof(types.Typ[types.Int])!=8||q.program.GoSizes.Sizeof(types.Typ[types.Uint8])!=1{
            return op,irUnsupported(i.Span,"byte search requires an ordinary checked stock command and selected source receipt")
        }
    }
    if typedIRBytesReverseSearchName(op.name){
        if !typedIRMathPureOrdinaryCommand(q.program,q.program.StockProfile)||
            q.reverseSource==nil||q.reverseSource.stock!=q.program.StockProfile||q.reverseSource.bytes!=q.profile||
            q.program.GoSizes==nil||q.program.GoSizes.Sizeof(types.Typ[types.Int])!=8||q.program.GoSizes.Sizeof(types.Typ[types.Uint8])!=1{
            return op,irUnsupported(i.Span,"reverse byte search requires an ordinary checked stock command and selected source receipt")
        }
    }
    declaration,callable:=typedIRStockFunctionSignatures(obj,q.program.Types[i.Type].Go)
    if declaration==nil||callable==nil||!types.Identical(declaration,callable){
        return op,irUnsupported(i.Span,"canonical bytes callable signature differs")
    }
    if len(i.Results)==1&&!q.valueMatches(f,i.Results[0],op.result){
        return op,irUnsupported(i.Span,"canonical bytes comparison result type differs")
    }
    return op,nil
}

// Do not borrow permissions from any unproved bytes package operation
// or materialize opaque stock Buffer/Reader state by ordinary Go
// aggregate lowering. The concrete type table already recursively
// registers child types, so an actual stock named type is visible even
// inside a pointer, slice or record.
func(q *typedIRBytesProvider) rejectsStockType(t types.Type)bool{
    switch x:=t.(type){
    case *types.Named:return x.Obj()!=nil&&x.Obj().Pkg()==q.stock
    case *types.Alias:return x.Obj()!=nil&&x.Obj().Pkg()==q.stock
    }
    return false
}

func prepareTypedIRBytesProvider(p *IRProgram,profile *typedIRBytesSourceProfile)(*typedIRBytesProvider,error){
    if p==nil||len(p.Packages)==0{return nil,fmt.Errorf("missing typed IR program")}
    q:=&typedIRBytesProvider{program:p,profile:profile,owners:map[*types.Package]bool{}}
    imported:=map[*types.Package]bool{}
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil{return nil,fmt.Errorf("missing bytes comparison source package")}
        for _,dep:=range pkg.Source.Type.Imports(){
            if dep.Path()!="bytes"||!p.StockPaths[dep.Path()]||p.packageIDs[dep]!=0{continue}
            if q.stock!=nil&&q.stock!=dep{return nil,fmt.Errorf("duplicate actual stock bytes identities")}
            q.stock=dep
            imported[pkg.Source.Type]=true
        }
    }
    if q.stock==nil{return q,nil}
    if profile==nil||profile.dir==""||profile.bytealgDir==""||p.IntBits!=64{
        return nil,fmt.Errorf("bytes comparison needs the verified Go source and linux/amd64 int width")
    }
    for _,t:=range p.Types[1:]{
        if q.rejectsStockType(t.Go){return nil,fmt.Errorf("native bytes comparison does not own stock named storage type")}
    }
    for _,f:=range p.Functions{
        source:=p.SourcePackage(f.Package)
        if source==nil||source.Type==nil{return nil,fmt.Errorf("bytes comparison use lacks actual source owner")}
        for _,place:=range f.Places[1:]{
            if obj:=q.symbol(place.Symbol);obj!=nil&&obj.Pkg()==q.stock{
                return nil,irUnsupported(place.Span,"bytes stock state use is not an approved comparison")
            }
        }
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            obj:=q.symbol(i.Symbol)
            if obj==nil||obj.Pkg()!=q.stock{continue}
            if !imported[source.Type]{return nil,irUnsupported(i.Span,"bytes comparison lacks actual caller import")}
            if typedIRBytesSearchName(obj.Name())&&i.Op==IRCall&&q.searchSource==nil{
                if !typedIRMathPureOrdinaryCommand(p,p.StockProfile){
                    return nil,irUnsupported(i.Span,"byte search requires an ordinary checked stock command")
                }
                receipt,err:=authenticateTypedIRBytesSearchSource(p.StockProfile,profile)
                if err!=nil{return nil,err}
                q.searchSource=receipt
            }
            if typedIRBytesReverseSearchName(obj.Name())&&i.Op==IRCall&&q.reverseSource==nil{
                if !typedIRMathPureOrdinaryCommand(p,p.StockProfile){
                    return nil,irUnsupported(i.Span,"reverse byte search requires an ordinary checked stock command")
                }
                receipt,err:=authenticateTypedIRBytesReverseSearchSource(p.StockProfile,profile)
                if err!=nil{return nil,err}
                q.reverseSource=receipt
            }
            if _,err:=q.checkCall(f,i);err!=nil{return nil,err}
            q.owners[source.Type]=true
        }}
    }
    return q,nil
}

func(q *typedIRBytesProvider) ownsStandardImport(source,dep *types.Package)bool{
    return q!=nil&&q.profile!=nil&&q.stock!=nil&&dep==q.stock&&q.owners[source]
}

// Inline a value-semantic byte-only loop over the two already evaluated
// descriptors. Never copy the backing bytes or observe capacity. No
// callback, UTF-8 interpretation, pointer conversion, or native host
// locale ordering. Equal checks lengths first; Compare compares the
// common bytes in unsigned order and then lengths. Prefix and suffix
// compare only the candidate boundary after checking its length. A nil
// slice has length zero, so nil/empty compare equal and empty candidates
// match every slice.
func(q *typedIRBytesProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if q==nil||q.program!=e.p||q.stock==nil||e.fn==nil{return "",false,nil}
    obj:=q.symbol(i.Symbol)
    if obj==nil||obj.Pkg()!=q.stock{return "",false,nil}
    source:=q.program.SourcePackage(e.fn.Package)
    if source==nil||!q.ownsStandardImport(source.Type,obj.Pkg()){
        return "",true,irUnsupported(i.Span,"bytes comparison has no actual initialized provider owner")
    }
    op,err:=q.checkCall(e.fn,i)
    if err!=nil{return "",true,err}
    for operand,v:=range i.Inputs{
        t,err:=e.valueType(v);if err!=nil{return "",true,err}
        rust,err:=e.rustType(t);if err!=nil{return "",true,err}
        want:="crate::go_memory::Slice<u8>"
        if operand==1&&(op.name=="IndexByte"||op.name=="LastIndexByte"){want="u8"}
        if rust!=want{return "",true,irUnsupported(i.Span,"bytes comparison input differs from actual byte slice representation")}
    }
    if len(i.Results)==1{
        t,err:=e.valueType(i.Results[0]);if err!=nil{return "",true,err}
        rust,err:=e.rustType(t);if err!=nil{return "",true,err}
        want:="i64";if types.Identical(op.result,types.Typ[types.Bool]){want="bool"}
        if rust!=want{return "",true,irUnsupported(i.Span,"bytes comparison result Rust representation differs")}
    }
    prefix:=fmt.Sprintf("{ let __rg_a = (%s).clone(); let __rg_b = (%s).clone(); let __rg_na = __rg_a.len(); let __rg_nb = __rg_b.len(); ",e.value(i.Inputs[0]),e.value(i.Inputs[1]))
    var expression string
    switch op.name{
    case "Equal":
        expression=prefix+"if __rg_na != __rg_nb { false } else { let mut __rg_eq = true; for __rg_i in 0..__rg_na { if __rg_a.get(__rg_i) != __rg_b.get(__rg_i) { __rg_eq = false; break; } } __rg_eq } }"
    case "Compare":
        expression=prefix+"let mut __rg_ord: i64 = 0; for __rg_i in 0..__rg_na.min(__rg_nb) { let __rg_x = __rg_a.get(__rg_i); let __rg_y = __rg_b.get(__rg_i); if __rg_x < __rg_y { __rg_ord = -1; break; } if __rg_x > __rg_y { __rg_ord = 1; break; } } if __rg_ord != 0 { __rg_ord } else if __rg_na < __rg_nb { -1i64 } else if __rg_na > __rg_nb { 1i64 } else { 0i64 } }"
    case "HasPrefix":
        expression=prefix+"if __rg_na < __rg_nb { false } else { let mut __rg_eq = true; for __rg_i in 0..__rg_nb { if __rg_a.get(__rg_i) != __rg_b.get(__rg_i) { __rg_eq = false; break; } } __rg_eq } }"
    case "HasSuffix":
        // Compute the descriptor-relative start only after the exact
        // length guard. Every following read is in its sampled range.
        expression=prefix+"if __rg_na < __rg_nb { false } else { let __rg_offset = __rg_na - __rg_nb; let mut __rg_eq = true; for __rg_i in 0..__rg_nb { if __rg_a.get(__rg_offset + __rg_i) != __rg_b.get(__rg_i) { __rg_eq = false; break; } } __rg_eq } }"
    case "Index","Contains":
        search:="if __rg_nb == 0 { 0i64 } else if __rg_na < __rg_nb { -1i64 } else { let mut __rg_found = -1i64; for __rg_start in 0..=(__rg_na - __rg_nb) { let mut __rg_match = true; for __rg_i in 0..__rg_nb { if __rg_a.get(__rg_start + __rg_i) != __rg_b.get(__rg_i) { __rg_match = false; break; } } if __rg_match { __rg_found = __rg_start as i64; break; } } __rg_found }"
        if op.name=="Index"{expression=prefix+search+" }"}else{expression=prefix+"("+search+") >= 0i64 }"}
    case "IndexByte":
        // The actual second operand is a sampled byte, not a slice.
        // Empty input naturally returns the not-found sentinel. The
        // Go int carrier is checked at the source boundary.
        expression=fmt.Sprintf("{ let __rg_a = (%s).clone(); let __rg_c: u8 = %s; let mut __rg_found = -1i64; for __rg_i in 0..__rg_a.len() { if __rg_a.get(__rg_i) == __rg_c { __rg_found = __rg_i as i64; break; } } __rg_found }",e.value(i.Inputs[0]),e.value(i.Inputs[1]))
    case "LastIndex":
        // Descending starts are relative to the sampled view; the empty
        // pattern matches at the view length rather than the first byte.
        expression=prefix+"if __rg_nb == 0 { __rg_na } else if __rg_na < __rg_nb { -1i64 } else { let mut __rg_found = -1i64; for __rg_start in (0..=(__rg_na - __rg_nb)).rev() { let mut __rg_match = true; for __rg_i in 0..__rg_nb { if __rg_a.get(__rg_start + __rg_i) != __rg_b.get(__rg_i) { __rg_match = false; break; } } if __rg_match { __rg_found = __rg_start as i64; break; } } __rg_found } }"
    case "LastIndexByte":
        expression=fmt.Sprintf("{ let __rg_a = (%s).clone(); let __rg_c: u8 = %s; let mut __rg_found = -1i64; for __rg_i in (0..__rg_a.len()).rev() { if __rg_a.get(__rg_i) == __rg_c { __rg_found = __rg_i as i64; break; } } __rg_found }",e.value(i.Inputs[0]),e.value(i.Inputs[1]))
    default:return "",true,irUnsupported(i.Span,"unsupported canonical bytes operation")
    }
    if len(i.Results)==0{return "let _ = "+expression+";\n",true,nil}
    return e.value(i.Results[0])+" = "+expression+";\n",true,nil
}
