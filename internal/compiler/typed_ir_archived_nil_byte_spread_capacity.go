package compiler

// Physical default Go nil-byte-spread capacity profile for a private
// checked lower-provider boundary. Uses the already captured stock
// toolchain profile and existing pinned allocator/walk source inventory;
// never sets a heap flag, appendProfile, or a global capacity policy.
// A separate actual source/IR proof must establish nil old storage and
// the original byte-spread operation before any caller uses this table.
import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "regexp"
    "sort"
    "strconv"
    "strings"
)

type typedIRArchivedNilByteSpreadCapacity struct{
    Status string
    GoVersion string
    GoOS string
    GoArch string
    GoAMD64 string
    GoFlags string
    GoExperiment string
    SourceSHA256 map[string]string
    SizeClasses []int
    CheckedPGODirs []string
    Maximum int
    CapacityAuthority bool
    source *IRProgram
    stock *typedIRStockProfile
    classes []int
    pgoDirs []string
    maximum int
}

func typedIRArchivedNilByteSpreadCapacityFor(source *IRProgram,maximum int)(*typedIRArchivedNilByteSpreadCapacity,error){
    fail:=func(detail string)(*typedIRArchivedNilByteSpreadCapacity,error){return nil,fmt.Errorf("unproved pinned default nil-byte spread capacity source: %s",detail)}
    if source==nil||source.Compiler==nil||source.StockProfile==nil||len(source.Files)<2||source.Compiler.heapClasses!=""||
        os.Getenv("GOCOMPILEDEBUG")!=""||maximum<=0||maximum>64<<20||!source.Compiler.literalNumericProfile(){return fail("actual captured source stock profile and compiler metadata without broad heap configuration")}
    stock:=source.StockProfile
    if stock.GoVersion!="go1.26.3"||stock.GoOS!="linux"||stock.GoArch!="amd64"||stock.GoAMD64!="v1"||
        stock.GoFlags!=""||stock.GoExperiment!=""||!filepath.IsAbs(stock.GoRoot)||filepath.Clean(stock.GoRoot)!=stock.GoRoot{
        return fail("exact default Go1.26.3 linux/amd64 v1 source profile")
    }
    root,e:=filepath.EvalSymlinks(stock.GoRoot)
    if e!=nil||root!=stock.GoRoot{return fail("actual canonical captured SDK directory")}
    effective,e:=source.Compiler.literalNumericDriver("env","GOROOT").Output()
    if e!=nil{return fail("actual selected metadata driver SDK directory")}
    currentRoot,e:=filepath.EvalSymlinks(strings.TrimSpace(string(effective)))
    if e!=nil||currentRoot!=root{return fail("same actual captured stock and compiler SDK directory")}
    // As in the existing default global append profile, do not let
    // automatic per-package default.pgo inputs change this exact compiler
    // selection. Rejoin the actual selected source file directories.
    pgoDirs:=[]string{}
    seenDirs:=map[string]bool{}
    for _,f:=range source.Files[1:]{
        if f.AST==nil||f.Source==nil||!filepath.IsAbs(f.Physical){return fail("actual selected source physical directory for PGO exclusion")}
        dir:=filepath.Dir(f.Physical)
        if seenDirs[dir]{continue}
        seenDirs[dir]=true
        if _,e:=os.Lstat(filepath.Join(dir,"default.pgo"));!os.IsNotExist(e){return fail("automatic PGO input outside default nil-spread profile")}
        pgoDirs=append(pgoDirs,dir)
    }
    if len(pgoDirs)==0{return fail("actual selected source directory roster")}
    sort.Strings(pgoDirs)
    pins:=map[string]string{}
    for _,set:=range []map[string]string{heapSources,defaultByteSpreadSources}{
        for rel,digest:=range set{
            if filepath.IsAbs(rel)||filepath.ToSlash(filepath.Clean(rel))!=rel||!typedIRManualCanonicalDigest(digest)||
                pins[rel]!=""&&pins[rel]!=digest{return fail("exact existing pinned allocator and spread source roster")}
            pins[rel]=digest
        }
    }
    if len(pins)!=len(heapSources)+len(defaultByteSpreadSources){return fail("complete distinct pinned allocator and spread source roster")}
    paths:=make([]string,0,len(pins))
    for rel:=range pins{paths=append(paths,rel)}
    sort.Strings(paths)
    var classes []int
    for _,rel:=range paths{
        filename:=filepath.Join(root,"src",filepath.FromSlash(rel))
        st,e:=os.Lstat(filename)
        if e!=nil||!st.Mode().IsRegular()||st.Size()<=0||st.Size()>8<<20{return fail("actual bounded regular SDK source file "+rel)}
        resolved,e:=filepath.EvalSymlinks(filename)
        if e!=nil||resolved!=filename{return fail("actual canonical SDK source file "+rel)}
        raw,e:=os.ReadFile(filename)
        if e!=nil||int64(len(raw))!=st.Size()||externalSHA(raw)!=pins[rel]{return fail("different pinned actual SDK source "+rel)}
        if rel=="internal/runtime/gc/sizeclasses.go"{
            m:=regexp.MustCompile("var SizeClassToSize = [^{]+\\{([0-9, ]+)\\}").FindSubmatch(raw)
            if len(m)!=2{return fail("actual pinned runtime size class table")}
            for _,part:=range strings.Split(string(m[1]),","){
                part=strings.TrimSpace(part)
                if part==""{continue}
                value,e:=strconv.Atoi(part)
                if e!=nil||value<0||len(classes)>0&&value<=classes[len(classes)-1]{return fail("actual monotone size class table")}
                classes=append(classes,value)
            }
        }
    }
    if len(classes)<2||classes[0]!=0||classes[len(classes)-1]<32760{return fail("complete actual small-allocation class table")}
    return &typedIRArchivedNilByteSpreadCapacity{
        Status:"checked_pinned_default_nil_byte_spread_allocator_source_only_no_lower_or_runtime_authority",
        GoVersion:stock.GoVersion,GoOS:stock.GoOS,GoArch:stock.GoArch,GoAMD64:stock.GoAMD64,GoFlags:stock.GoFlags,GoExperiment:stock.GoExperiment,
        SourceSHA256:pins,SizeClasses:append([]int{},classes...),CheckedPGODirs:append([]string{},pgoDirs...),Maximum:maximum,source:source,stock:stock,classes:classes,pgoDirs:pgoDirs,maximum:maximum},nil
}

// This helper is an integer source-profile calculation for the only
// admitted old-capacity-zero, byte-width-one, no-scan allocation case.
// It is not the Rust slice allocation or source caller proof.
func(p *typedIRArchivedNilByteSpreadCapacity)capacity(n int)(int,error){
    fail:=func()(int,error){return 0,fmt.Errorf("unproved nil-byte spread capacity request")}
    if p==nil||p.Status!="checked_pinned_default_nil_byte_spread_allocator_source_only_no_lower_or_runtime_authority"||
        p.CapacityAuthority||p.source==nil||p.stock==nil||p.source.StockProfile!=p.stock||!reflect.DeepEqual(p.SizeClasses,p.classes)||
        p.Maximum!=p.maximum||!reflect.DeepEqual(p.CheckedPGODirs,p.pgoDirs)||n<0||n>p.maximum{
        return fail()
    }
    return typedIRArchivedNilByteSpreadRoundedCapacity(p.classes,n)
}

// Integer policy only. Actual runtime authority always comes from the
// independently authenticated captured source table above.
func typedIRArchivedNilByteSpreadRoundedCapacity(classes []int,n int)(int,error){
    fail:=func()(int,error){return 0,fmt.Errorf("invalid nil-byte spread capacity request")}
    if n<0{return fail()}
    if n==0{return 0,nil}
    if n<=32760{
        idx:=sort.SearchInts(classes,n)
        if idx>=len(classes){return fail()}
        return classes[idx],nil
    }
    if n>int(^uint(0)>>1)-8191{return fail()}
    return (n+8191)&^8191,nil
}


// Generic direct source lower profile for the first independently checked
// neutral material. Its bytes may be computed by arbitrary original
// source; the provider must qualify those bytes and error identities
// separately. Only the nil dst header's return/append behavior is proved.
type typedIRArchivedNilAppendDirectLowerSource struct{
    Status string
    Function string
    NilReturnSites int
    SpreadReturnSites int
    SourceAuthority bool
    origin *types.Func
    declaration *ast.FuncDecl
    destination *types.Var
    nilReturns []*ast.ReturnStmt
    spreadReturns []*ast.ReturnStmt
    spreads []*ast.CallExpr
}

func typedIRArchivedNilAppendDirectLowerSourceFor(info *types.Info,decl *ast.FuncDecl,origin *types.Func)(*typedIRArchivedNilAppendDirectLowerSource,error){
    fail:=func(detail string)(*typedIRArchivedNilAppendDirectLowerSource,error){return nil,fmt.Errorf("unproved checked direct nil-byte spread lower source: %s",detail)}
    if info==nil||decl==nil||decl.Name==nil||decl.Body==nil||origin==nil||origin.Origin()!=origin||info.Defs[decl.Name]!=origin{return fail("actual checked source method")}
    sig,ok:=origin.Type().(*types.Signature)
    bytes:=types.NewSlice(types.Typ[types.Uint8])
    errType:=types.Universe.Lookup("error").Type()
    if !ok||sig.Recv()==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0||
        sig.Params().Len()!=2||!types.Identical(sig.Params().At(0).Type(),bytes)||!types.Identical(sig.Params().At(1).Type(),bytes)||
        sig.Results().Len()!=2||!types.Identical(sig.Results().At(0).Type(),bytes)||!types.Identical(sig.Results().At(1).Type(),errType)||
        sig.Results().At(0).Name()!=""||sig.Results().At(1).Name()!=""{return fail("actual two byte arguments and explicit unnamed byte/error return")}
    dst:=sig.Params().At(1)
    allowed:=map[*ast.Ident]bool{}
    out:=&typedIRArchivedNilAppendDirectLowerSource{Status:"checked_actual_direct_nil_spread_lower_source_only_no_provider_authority",
        Function:origin.FullName(),origin:origin,declaration:decl,destination:dst}
    problem:=""
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if problem!=""{return false}
        switch x:=n.(type){
        case *ast.FuncLit,*ast.DeferStmt,*ast.GoStmt:
            problem="unproved deferred, dynamic or escaping destination source domain";return false
        case *ast.BranchStmt:
            if x.Tok==token.GOTO{problem="unproved original return control transfer";return false}
        case *ast.ReturnStmt:
            if len(x.Results)!=2{problem="actual explicit byte/error return";return false}
            if id,ok:=ast.Unparen(x.Results[0]).(*ast.Ident);ok&&info.Uses[id]==dst{
                allowed[id]=true;out.NilReturnSites++;out.nilReturns=append(out.nilReturns,x)
                return true
            }
            call,ok:=ast.Unparen(x.Results[0]).(*ast.CallExpr)
            if !ok||!call.Ellipsis.IsValid()||len(call.Args)!=2||!types.Identical(info.TypeOf(call),bytes)||
                !types.Identical(info.TypeOf(call.Args[1]),bytes)||!typedIROwnedLifecycleNil(info,x.Results[1]){
                problem="return exact unchanged dst or direct checked spread with nil error";return false
            }
            fun,ok:=ast.Unparen(call.Fun).(*ast.Ident)
            id,ido:=ast.Unparen(call.Args[0]).(*ast.Ident)
            if !ok||!ido||info.Uses[fun]!=types.Universe.Lookup("append")||info.Uses[id]!=dst{
                problem="actual canonical builtin with exact dst first operand";return false
            }
            allowed[id]=true;out.SpreadReturnSites++;out.spreadReturns=append(out.spreadReturns,x);out.spreads=append(out.spreads,call)
        }
        return true
    })
    if problem!=""{return fail(problem)}
    if out.SpreadReturnSites==0{return fail("actual direct byte-spread return exists")}
    actualUses:=0
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        id,ok:=n.(*ast.Ident)
        if ok&&info.Uses[id]==dst{
            actualUses++
            if !allowed[id]{problem="additional dst write/read/alias/address/call source";return false}
        }
        return problem==""
    })
    if problem!=""||actualUses!=len(allowed){return fail("complete exact destination reference census: "+problem)}
    return out,nil
}
