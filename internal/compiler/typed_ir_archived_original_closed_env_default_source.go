package compiler

// Exact source-only proof of the bounded closed process profile
// environment default loader. No environment setting is changed.
// Original native and current Rust profile must exclude the key; the
// actual checked source returns its constant default before parsing.
// All earlier original effect owners remain independently dispositioned.
import (
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
)

type typedIROwnedArchivedClosedEnvDefaultSource struct{
    Root typedIROwnedArchivedRetainedRootRequest `json:"original_source_root"`
    Global string `json:"actual_original_global"`
    Helper string `json:"actual_checked_source_helper"`
    HelperSpan IRSpan `json:"actual_original_helper_span"`
    HelperSHA string `json:"actual_original_helper_sha256"`
    Key string `json:"actual_checked_constant_environment_key"`
    Default uint64 `json:"actual_checked_constant_uint64_default"`
    NativeProcessReceiptSHA string `json:"actual_closed_native_process_receipt_sha256"`
    RustEnvironmentPolicy string `json:"actual_bounded_current_process_environment_policy"`
    SourcePins map[string]string `json:"actual_selected_environment_provider_source_pins"`
    PriorCheckedSourceRoots int `json:"actual_prior_original_checked_source_roots_scanned"`
    RequiresAllPriorStartupEffectsSealed bool `json:"requires_all_prior_original_startup_effects_separately_sealed_no_external_environment_mutation"`
    Status string `json:"status_no_runtime_environment_operation_authority"`
}
func typedIROwnedArchivedClosedEnvDefaultSourceFor(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation,
    root typedIROwnedArchivedRetainedRoot,profile *typedIROwnedArchivedLanguageRuntimeBootstrapContract)(*typedIROwnedArchivedClosedEnvDefaultSource,error){
    fail:=func(reason string)(*typedIROwnedArchivedClosedEnvDefaultSource,error){return nil,fmt.Errorf("unproved actual closed process source environment default: %s",reason)}
    pkg,init:=root.pkg,root.initializer
    if source==nil||source.Compiler==nil||source.Compiler.ext==nil||source.archiveSource==nil||source.archiveSource.graph==nil||source.archiveSource.graph.ownedSource==nil||observed==nil||observed.OpaqueSource==nil||profile==nil||
        !profile.ScopeRequiresActualRuntimeAcceptance||profile.RustProcessEnvironmentPolicy!="closed-go-free-path-empty-isolated-home-tmp-c-utc/v1"||
        len(profile.NativeProcessEnvironment)!=5||pkg==nil||pkg.Type==nil||pkg.Info==nil||init==nil||len(init.Lhs)!=1||
        init.Rhs==nil||root.Request.Kind!="variable_initializer"||root.Request.Ordinal<0||root.Request.Ordinal>=len(pkg.Info.InitOrder)||
        pkg.Info.InitOrder[root.Request.Ordinal]!=init||root.Request.Package!=pkg.Type.Path(){return fail("actual exact source initializer and retained closed native/current profile")}
    v:=init.Lhs[0];if v==nil||v.Name()=="_"||v.Pkg()!=pkg.Type||v.Parent()!=pkg.Type.Scope()||typedIRArchiveDiagnosticGlobalID(v)==""{return fail("actual original source global destination")}
    rootSpan:=source.SpanNode(init.Rhs)
    if rootSpan.File==0||int(rootSpan.File)>=len(source.Files){return fail("actual physical original environment RHS source")}
    rootFile:=source.Files[rootSpan.File]
    if rootFile.Path!=root.Request.GoFile||rootSpan.Start<0||rootSpan.End<=rootSpan.Start||rootSpan.End>len(rootFile.Source)||
        typedIRManualDigest(rootFile.Source)!=root.Request.GoSHA256||typedIRManualDigest(rootFile.Source[rootSpan.Start:rootSpan.End])!=root.Request.RootSHA256{
        return fail("exact original physical environment source root")
    }
    uintType:=types.Typ[types.Uint64]
    if !types.Identical(v.Type(),uintType){return fail("exact checked uint64 default destination")}
    call,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr)
    if !ok||call.Ellipsis.IsValid()||len(call.Args)!=2{return fail("actual two-argument direct source loader")}
    id,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok{return fail("actual checked source local function")}
    fn,ok:=pkg.Info.Uses[id].(*types.Func);if !ok||fn.Pkg()!=pkg.Type||fn.Origin()!=fn||pkg.Type.Scope().Lookup(fn.Name())!=fn{return fail("actual checked receiverless source function identity")}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||sig.Params().Len()!=2||sig.Results().Len()!=1||
        !types.Identical(sig.Params().At(0).Type(),types.Typ[types.String])||!types.Identical(sig.Params().At(1).Type(),uintType)||
        !types.Identical(sig.Results().At(0).Type(),uintType){return fail("exact checked source loader ABI")}
    keyInfo:=pkg.Info.Types[call.Args[0]];defInfo:=pkg.Info.Types[call.Args[1]]
    if keyInfo.Value==nil||keyInfo.Value.Kind()!=constant.String||defInfo.Value==nil||defInfo.Value.Kind()!=constant.Int{return fail("actual checked constant key/default")}
    key:=constant.StringVal(keyInfo.Value);def,ok:=constant.Uint64Val(defInfo.Value)
    if !ok||key==""{return fail("actual checked bounded default")}
    if _,present:=profile.NativeProcessEnvironment[key];present{return fail("key present in actual closed native environment")}
    var decl *ast.FuncDecl
    for _,file:=range pkg.Files{for _,raw:=range file.Decls{if d,ok:=raw.(*ast.FuncDecl);ok&&pkg.Info.Defs[d.Name]==fn{
        if decl!=nil{return fail("unique actual checked helper declaration")};decl=d
    }}}
    if decl==nil||decl.Body==nil||len(decl.Body.List)!=5{return fail("actual exact bounded loader source body")}
    keyVar,defVar:=sig.Params().At(0),sig.Params().At(1)
    isUse:=func(e ast.Expr,obj types.Object)bool{id,ok:=ast.Unparen(e).(*ast.Ident);return ok&&pkg.Info.Uses[id]==obj}
    isConst:=func(e ast.Expr,want constant.Value)bool{tv:=pkg.Info.Types[e];return tv.Value!=nil&&want!=nil&&tv.Value.Kind()==want.Kind()&&constant.Compare(tv.Value,token.EQL,want)}
    direct:=func(e ast.Expr,owner,name string,n int)(*ast.CallExpr,bool){
        c,ok:=ast.Unparen(e).(*ast.CallExpr);if !ok||c.Ellipsis.IsValid()||len(c.Args)!=n{return nil,false}
        sel,ok:=ast.Unparen(c.Fun).(*ast.SelectorExpr);if !ok{return nil,false}
        id,ok:=sel.X.(*ast.Ident);if !ok{return nil,false}
        p,ok:=pkg.Info.Uses[id].(*types.PkgName);if !ok||p.Imported()==nil||p.Imported().Path()!=owner||!source.StockPaths[owner]{return nil,false}
        canonical,importErr:=source.Compiler.ext.Import(owner);if importErr!=nil||canonical!=p.Imported(){return nil,false}
        obj:=pkg.Info.Uses[sel.Sel]
        f,ok:=obj.(*types.Func);if !ok||f.Pkg()!=canonical||f.Origin()!=f||canonical.Scope().Lookup(name)!=f{return nil,false}
        return c,true
    }
    first,ok:=decl.Body.List[0].(*ast.AssignStmt);if !ok||first.Tok!=token.DEFINE||len(first.Lhs)!=1||len(first.Rhs)!=1{return fail("actual local empty environment text assignment")}
    rawID,ok:=first.Lhs[0].(*ast.Ident);if !ok{return fail("actual local environment text declaration")}
    rawVar,ok:=pkg.Info.Defs[rawID].(*types.Var);if !ok||!types.Identical(rawVar.Type(),types.Typ[types.String]){return fail("actual checked environment text variable")}
    trim,ok:=direct(first.Rhs[0],"strings","TrimSpace",1);if !ok{return fail("actual canonical TrimSpace call")}
    getenv,ok:=direct(trim.Args[0],"os","Getenv",1);if !ok||!isUse(getenv.Args[0],keyVar){return fail("actual canonical closed key Getenv call")}
    onlyReturn:=func(s ast.Stmt,obj types.Object)bool{
        r,ok:=s.(*ast.ReturnStmt);return ok&&len(r.Results)==1&&isUse(r.Results[0],obj)
    }
    guard,ok:=decl.Body.List[1].(*ast.IfStmt)
    if !ok||guard.Init!=nil||guard.Else!=nil||guard.Body==nil||len(guard.Body.List)!=1||!onlyReturn(guard.Body.List[0],defVar){return fail("exact empty environment immediate default return")}
    cond,ok:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
    if !ok||cond.Op!=token.EQL||!isUse(cond.X,rawVar)||!isConst(cond.Y,constant.MakeString("")){return fail("exact checked empty-string guard")}
    second,ok:=decl.Body.List[2].(*ast.AssignStmt)
    if !ok||second.Tok!=token.DEFINE||len(second.Lhs)!=2||len(second.Rhs)!=1{return fail("actual dormant parse branch source")}
    parsedID,a:=second.Lhs[0].(*ast.Ident);errID,b:=second.Lhs[1].(*ast.Ident);if !a||!b{return fail("actual dormant parse destinations")}
    parsed,ok:=pkg.Info.Defs[parsedID].(*types.Var);if !ok||!types.Identical(parsed.Type(),uintType){return fail("actual checked dormant parse value")}
    errVar,ok:=pkg.Info.Defs[errID].(*types.Var);if !ok||types.Universe.Lookup("error")==nil||!types.Identical(errVar.Type(),types.Universe.Lookup("error").Type()){return fail("actual checked dormant parse error")}
    parse,ok:=direct(second.Rhs[0],"strconv","ParseUint",3)
    if !ok||!isUse(parse.Args[0],rawVar)||!isConst(parse.Args[1],constant.MakeUint64(10))||!isConst(parse.Args[2],constant.MakeUint64(64)){return fail("exact dormant canonical parse branch")}
    bad,ok:=decl.Body.List[3].(*ast.IfStmt)
    if !ok||bad.Init!=nil||bad.Else!=nil||bad.Body==nil||len(bad.Body.List)!=1||!onlyReturn(bad.Body.List[0],defVar){return fail("exact dormant parse-error default")}
    ne,ok:=ast.Unparen(bad.Cond).(*ast.BinaryExpr)
    if !ok||ne.Op!=token.NEQ||!isUse(ne.X,errVar)||!isUse(ne.Y,types.Universe.Lookup("nil"))||!onlyReturn(decl.Body.List[4],parsed){return fail("exact dormant parse-result return")}
    expected:=map[string]map[string]string{
        "os":{"env.go":"e7eb15de93fccf8c0706285c350f32eab6c4a1f752bb8594ce7da3a0215ee92b"},
        "strings":{"strings.go":"ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef"},
        "syscall":{"env_unix.go":"7a75aaf2e881a7d48cdb449c5854925dd81dabe45cee6c54e508727b85c7dab2"},
        "internal/testlog":{"log.go":"116a76747970a636a8888c7419486a3466385145a229cc5db7ca0b9ac7272348"},
    }
    pins:=map[string]string{}
    for _,owner:=range observed.OpaqueSource.Rows{need,ok:=expected[owner.Original.Package];if !ok{continue};if !owner.PhysicalSourceAuthenticated{return fail("actual physical Go environment provider source")}
        for _,file:=range owner.PhysicalSourceFiles{if sha,ok:=need[file.Name];ok{
            if file.Role!="go"||file.SHA!=sha{return fail("actual exact pinned selected Go environment provider implementation")}
            pins[owner.Original.Package+"/"+file.Name]=sha
        }}
    }
    if len(pins)!=4{return fail("complete exact selected environment provider source implementation")}
    span:=source.SpanNode(decl);if span.File==0||int(span.File)>=len(source.Files){return fail("actual physical source helper extent")}
    raw:=source.Files[span.File].Source
    if span.Start<0||span.End<=span.Start||span.End>len(raw){return fail("actual physical source helper range")}
    helper,e:=typedIRDiagnosticDeclarationFor(source,span.File,decl);if e!=nil{return nil,e}
    // Actual prior selected original source startup closure must
    // contain no direct/read source reference to an environment
    // mutation hook or the test-logging installer. Unknown earlier
    // opaque/indirect effects are NOT discharged here: final all-root
    // ownership must separately seal them before runtime emission.
    report:=source.archiveSource.graph.ownedSource.report
    if report==nil||report.SourceCalls==nil||report.SourceReferences==nil||!report.SourceCalls.Complete||!report.SourceReferences.Complete{
        return fail("actual complete preceding original checked source effects")
    }
    projected,e:=typedIRArchivedOwnedStartupCandidateCensus(report,nil);if e!=nil{return nil,e}
    mutator:=func(pkg,name string)bool{
        if pkg=="internal/testlog"&&name=="SetLogger"{return true}
        if pkg=="os"||pkg=="syscall"||pkg=="runtime"{switch name{case "Setenv","Unsetenv","Clearenv","setenv","unsetenv","runtimeSetenv","runtimeUnsetenv":return true}}
        return false
    }
    prior:=0
    for _,r:=range projected.Roots{
        if r.PackageIndex>root.NativePackageIndex||r.PackageIndex==root.NativePackageIndex&&(r.Kind!="variable_initializer"||r.Index>=root.Request.Ordinal){continue}
        prior++
        for _,ix:=range r.All.Opaque{
            if ix<0||ix>=len(report.SourceCalls.Sites){return fail("actual prior source call index")}
            c:=report.SourceCalls.Sites[ix]
            if mutator(c.Package,c.Name){return fail("actual prior source environment or logging mutation call")}
        }
        for _,ix:=range r.All.References{
            if ix<0||ix>=len(report.SourceReferences.Sites){return fail("actual prior source reference index")}
            c:=report.SourceReferences.Sites[ix]
            if mutator(c.Package,c.Name){return fail("actual prior source environment or logging mutation callable reference")}
        }
    }
    return &typedIROwnedArchivedClosedEnvDefaultSource{Root:root.Request,Global:typedIRArchiveDiagnosticGlobalID(v),Helper:helper.ID,
        HelperSpan:span,HelperSHA:typedIRManualDigest(raw[span.Start:span.End]),Key:key,Default:def,
        NativeProcessReceiptSHA:profile.NativeProcessReceiptSHA,RustEnvironmentPolicy:profile.RustProcessEnvironmentPolicy,SourcePins:pins,PriorCheckedSourceRoots:prior,RequiresAllPriorStartupEffectsSealed:true,
        Status:"actual_checked_closed_process_absent_environment_key_returns_constant_default_before_parse_candidate_no_runtime_provider"},nil
}
