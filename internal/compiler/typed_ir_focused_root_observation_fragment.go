package compiler

// Explicit private receiverless root observation fragment. Ordinary IR
// controls the emitted function. All deliberately unexpanded bodies
// are typed caller cuts; only the authenticated per-site SDK endian
// value/method preparation uses the existing standard renderer.
import (
    "bytes"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "regexp"
    "slices"
    "sort"
    "strings"
)

type typedIRFocusedRootObservationCut struct {
    Key string `json:"stable_cut_key"`
    Source typedIRArchiveDiagnosticSourceCall `json:"source"`
    Declaration *typedIRArchiveDiagnosticSourceDeclaration `json:"declaration,omitempty"`
    ABI typedIRFocusedRootCutABI `json:"-"`
    RustName string `json:"rust_name"`
    Instance IRInstanceID `json:"instance"`
    Symbol IRSymbolID `json:"symbol"`
    Receiver *typedIRFocusedMethodFragmentABI `json:"receiver,omitempty"`
    Params []typedIRFocusedMethodFragmentABI `json:"params"`
    Results []typedIRFocusedMethodFragmentABI `json:"results"`
    Calls int `json:"calls"`
    NeedsIndependentImplementation bool `json:"needs_independent_implementation"`
}
type typedIRFocusedRootObservationEndianSite struct{
    Call typedIRArchiveRootObservationIRCall `json:"call"`
    Width int `json:"width"`
    Little bool `json:"little_endian"`
}
type typedIRFocusedRootObservationBuiltinMetadata struct{
    Type IRTypeID `json:"type_id"`
    Symbols []IRSymbolID `json:"canonical_builtin_symbols"`
    Counts map[string]int `json:"canonical_builtin_use_counts"`
}
type typedIRFocusedRootObservationRuntimeSource struct{
    Path string `json:"path"`
    SHA256 string `json:"sha256"`
    Source string `json:"source"`
}
type typedIRFocusedRootObservationFragmentReceipt struct{
    Schema string `json:"schema"`
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    RustSymbol string `json:"rust_symbol"`
    Rust string `json:"rust_fragment"`
    RustSHA256 string `json:"rust_sha256"`
    TypesRust string `json:"rust_types"`
    TypesRustSHA256 string `json:"rust_types_sha256"`
    CutTraitRust string `json:"cut_trait_rust"`
    CutTraitSHA256 string `json:"cut_trait_sha256"`
    Params []typedIRFocusedMethodFragmentABI `json:"params"`
    Results []typedIRFocusedMethodFragmentABI `json:"results"`
    MutableFormalIndex int `json:"mutable_formal_index"`
    ReadOnlyTuple *typedIRArchiveReadOnlyTupleReceipt `json:"read_only_tuple,omitempty"`
    ReadOnlyScalar *typedIRArchiveReadOnlyScalarReceipt `json:"read_only_scalar,omitempty"`
    ReadOnlyLexical *typedIRArchiveReadOnlyLexicalReceipt `json:"read_only_lexical,omitempty"`
    ReadOnlyScalarSwitch *typedIRFocusedScalarSwitchProof `json:"read_only_scalar_switch,omitempty"`
    LexicalBounds []typedIRLexicalSafeAccess `json:"lexical_bounds,omitempty"`
    LexicalContracts []typedIRLexicalCallerContract `json:"lexical_contracts,omitempty"`
    ScalarMethods []typedIRFocusedRootCutScalarABI `json:"scalar_methods,omitempty"`
    CallerErrorSDKSourceSHA256 string `json:"caller_error_sdk_source_sha256,omitempty"`
    CallerError typedIRFocusedMethodFragmentABI `json:"caller_error_abi"`
    CallerErrorParameter string `json:"caller_error_parameter"`
    CallerErrorSource string `json:"caller_error_source"`
    CallerErrorLoads int `json:"caller_error_loads"`
    Cuts []typedIRFocusedRootObservationCut `json:"cuts"`
    EndianSites []typedIRFocusedRootObservationEndianSite `json:"endian_sites"`
    Records []typedIRFocusedMethodFragmentRecord `json:"records"`
    Metadata []typedIRFocusedRootObservationBuiltinMetadata `json:"metadata_only_types"`
    StockSourceSHA256 map[string]string `json:"stock_source_sha256"`
    StockSelectedGoFiles []string `json:"stock_selected_go_files"`
    StockCompiledGoFiles []string `json:"stock_compiled_go_files"`
    RuntimeSources []typedIRFocusedRootObservationRuntimeSource `json:"runtime_sources"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
    ProviderAuthority bool `json:"provider_authority"`
    CutImplementationAuthority bool `json:"cut_implementation_authority"`
    ExecutionAuthority bool `json:"execution_authority"`
}
type typedIRFocusedRootObservationFragmentObservation struct{
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    Receipt *typedIRFocusedRootObservationFragmentReceipt `json:"receipt,omitempty"`
    Callback *typedIRFocusedRootCallbackFragmentReceipt `json:"callback,omitempty"`
    BroadCallback *typedIRFocusedBroadCallbackFragmentReceipt `json:"broad_callback,omitempty"`
}
const typedIRRootObservationCallerError="_g_observed_caller_error"

type typedIRFocusedRootObservationSite struct{
    instruction IRInstr
    kind uint8 // 1 endian receiver, 2 endian method, 3 endian call, 4 caller error load, 5 direct/indirect cut, 6 cut method
    endian *typedIREndianOwner
    method *types.Func
    cut *typedIRFocusedRootObservationCut
    scalar *typedIRFocusedRootObservationScalarSite // exact reached caller-owned scalar load only
}
type typedIRFocusedRootObservationFragment struct{
    p *IRProgram
    b *typedIRInstanceBindings
    f *IRFunction
    source *typedIRArchiveFocusRootObservationPlan
    proof *typedIRArchiveRootObservationIRReport
    sites map[typedIRFocusedRootCutSite]typedIRFocusedRootObservationSite
    seen map[typedIRFocusedRootCutSite]bool
    errorObject *types.Var
    parameterAdded bool
}
func(c *typedIRFocusedRootObservationFragment)matches(e irRustEmitter)bool{
    if c!=nil&&c.source!=nil&&c.source.readOnlyScalarSwitch!=nil{return c.matchesScalarSwitch(e)}
    if c!=nil&&c.source!=nil&&c.source.readOnlyLexical!=nil{return c.matchesLexical(e)}
    if c!=nil&&c.source!=nil&&c.source.readOnlyScalar!=nil{return c.matchesScalar(e)}
    return c!=nil&&c.p!=nil&&c.f!=nil&&c.b!=nil&&c.b.Program==c.p&&c.b.Graph!=nil&&e.p==c.p&&e.fn==c.f&&
        e.focusedRootObservation==c&&e.focusedRootCutFragment==nil&&e.interfaces==nil&&
        c.source!=nil&&c.source.matchesRoot(c.source.root)&&c.source.matchesGraph(c.b.Graph,c.source.root)&&
        c.proof!=nil&&c.proof.Status=="local_ir_observed"&&!c.proof.StartupExpanded&&!c.proof.EmissionAuthority&&!c.proof.ProviderAuthority&&
        c.errorObject!=nil&&c.source.globals[c.errorObject].kind=="caller_owned_error_source_cut"&&
        c.p.Entry==0&&len(c.p.InitPackages)==0&&len(c.p.TestRoots)==0&&len(c.p.Functions)==1&&c.p.Functions[0]==c.f&&
        c.f.Decl==c.source.root.decl&&c.f.Body==c.source.root.decl.Body&&c.f.Receiver==0&&!c.f.InitOwner&&
        c.p.StockProfile==nil&&((c.source.readOnlyTuple==nil&&c.proof.ReadOnlyTuple==nil&&len(c.p.StockPaths)==1&&c.p.StockPaths["encoding/binary"])||
            (c.source.readOnlyTuple!=nil&&c.proof.ReadOnlyTuple!=nil&&len(c.p.StockPaths)==0))
}
func(c *typedIRFocusedRootObservationFragment)parameter(e irRustEmitter)(string,error){
    if !c.matches(e)||c.parameterAdded{return "",fmt.Errorf("different exact root observation caller error parameter")}
    c.parameterAdded=true
    if c.source.readOnlyScalar!=nil||c.source.readOnlyLexical!=nil||c.source.readOnlyScalarSwitch!=nil{return "",nil}
    return typedIRRootObservationCallerError+": crate::go_interface::InterfaceValue",nil
}
func(c *typedIRFocusedRootObservationFragment)instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    fail:=func(reason string)(string,bool,error){return "",true,fmt.Errorf("different private root observation render site: %s",reason)}
    if !c.matches(e)||!c.parameterAdded{return fail("different actual private renderer owner")}
    at:=typedIRFocusedRootCutSite{e.block,e.instructionIndex};row,ok:=c.sites[at]
    if !ok{
        if i.Op==IRCall||i.Op==IRMethodRef||i.Op==IRCallInterface||i.Op==IRFuncRef||i.Op==IRMakeClosure{return fail("unproved call or method site")}
        if i.Op==IRLoad{for _,id:=range i.Places{
            if id==0||int(id)>=len(c.f.Places){return fail("invalid actual load place")}
            pl:=c.f.Places[id]
            if pl.Symbol!=0&&int(pl.Symbol)<len(c.p.Symbols)&&(c.p.Symbols[pl.Symbol].Global||c.p.Symbols[pl.Symbol].External){return fail("unproved global load")}
        }}
        return "",false,nil
    }
    if c.seen[at]||at.block==0||int(at.block)>=len(c.f.Blocks)||at.index<0||at.index>=len(c.f.Blocks[at.block].Instrs)||
        !reflect.DeepEqual(i,row.instruction)||!reflect.DeepEqual(c.f.Blocks[at.block].Instrs[at.index],row.instruction){return fail("different actual sealed instruction")}
    c.seen[at]=true
    if row.kind==7{return c.scalarInstruction(e,i,row)}
    if row.kind==4{
        if i.Op!=IRLoad||len(i.Places)!=1||len(i.Results)!=1||len(i.Inputs)!=0{return fail("different actual caller error load")}
        pl:=c.f.Places[i.Places[0]]
        if pl.Kind!=IRPlaceSymbol||pl.Symbol==0||int(pl.Symbol)>=len(c.p.Symbols)||c.p.Symbols[pl.Symbol].Object!=c.errorObject||
            !c.p.Symbols[pl.Symbol].Global||c.p.Symbols[pl.Symbol].External||!types.Identical(c.p.Types[pl.Type].Go,types.Universe.Lookup("error").Type()){
            return fail("different actual caller error source cut")
        }
        return e.value(i.Results[0])+" = "+typedIRRootObservationCallerError+".clone();\n",true,nil
    }
    if row.kind==1||row.kind==2{
        actual,err:=typedIREndianPlanSite(e.p,c.b,e.fn,i);if err!=nil{return "",true,err}
        if actual==nil||row.endian==nil||row.kind==1&&(actual.global==nil||actual.global.variable!=row.endian.variable)||
            row.kind==2&&(actual.method==nil||actual.method.owner.variable!=row.endian.variable||actual.method.method!=row.method||actual.method.put){
            return fail("different actual canonical SDK preparation")
        }
        raw,handled,err:=e.standardEndianInstructionWithBindings(i,c.b)
        if err!=nil{return "",true,err};if !handled||raw==""{return fail("ordinary canonical endian renderer refused")}
        return raw,true,nil
    }
    if row.kind==3{
        if i.Op!=IRCall||i.Callee==0||row.endian==nil||row.method==nil{return fail("different actual sampled SDK invocation")}
        raw,err:=e.callableIndirect(i);return raw,true,err
    }
    if row.cut==nil||(row.kind!=5&&row.kind!=6){return fail("different typed caller-owned cut")}
    return typedIRRenderVerifiedCutBinding(e,i,row.cut.ABI,row.kind==6)
}

func typedIRRootObservationStockInventory(profile *typedIRStockProfile)(*typedIRStockInventoryReceipt,map[string]string,error){
    sources:=map[string]string{}
    for _,row:=range typedIREndianSourceFiles(){sources[row.file]=row.sum}
    spec:=typedIRStockInventorySpec{path:"encoding/binary",name:"binary",sources:sources,selected:[]string{"binary.go","native_endian_little.go","varint.go"}}
    if err:=typedIREndianStockProfile(profile);err!=nil{return nil,nil,err}
    receipt,err:=authenticateTypedIRStockInventory(profile,spec);if err!=nil{return nil,nil,err}
    errorFile:=filepath.Join(receipt.root,"src","errors","errors.go")
    physical,err:=filepath.EvalSymlinks(errorFile);if err!=nil||physical!=errorFile{return nil,nil,fmt.Errorf("different physical selected error factory source")}
    info,err:=os.Lstat(errorFile);if err!=nil||!info.Mode().IsRegular()||info.Size()<=0||info.Size()>1<<20{return nil,nil,fmt.Errorf("different bounded selected error factory source")}
    data,err:=os.ReadFile(errorFile);if err!=nil{return nil,nil,err}
    const errorHash="865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e"
    if externalSHA(data)!=errorHash{return nil,nil,fmt.Errorf("different canonical selected error factory source")}
    named:=map[string]string{"errors/errors.go":errorHash}
    for key,digest:=range sources{named["encoding/binary/"+key]=digest}
    return receipt,named,nil
}

// The explicit root observation may need canonical binary stock source
// (the existing mutable profile) or only the checked errors factory
// source (the read-only tuple). Do not fabricate an encoding/binary
// import or install an ordinary provider when the latter is selected.
func typedIRFocusedRootObservationSourceProfile(env typedIRGoEnvironment,rows map[string]typedIRSelectedListPackage)*typedIRStockProfile{
    if !typedIRDependencyCapsuleProfile(env){return nil}
    profile:=typedIRFocusedLocalFragmentProfile(env,rows)
    row,ok:=rows["errors"]
    if !ok||!row.Standard||!row.Goroot||row.ImportPath!="errors"{return profile}
    if profile==nil{
        profile=&typedIRStockProfile{GoRoot:env.GOROOT,GoVersion:env.GOVERSION,GoOS:env.GOOS,GoArch:env.GOARCH,
            GoFlags:env.GOFLAGS,GoAMD64:env.GOAMD64,GoExperiment:env.GOEXPERIMENT,
            packages:map[string]GoPackage{},compiledGoFiles:map[string][]string{}}
    }
    profile.packages["errors"]=row.GoPackage
    profile.compiledGoFiles["errors"]=append([]string(nil),row.CompiledGoFiles...)
    return profile
}

// The read-only tuple has no stock invocation. The caller-owned error
// identity is supplied explicitly, never initialized here. Reauthenticate
// only its actual canonical checked SDK source, not an endian provider.
func typedIRRootObservationTupleErrorSource(profile *typedIRStockProfile,rows map[string]typedIRSelectedListPackage)(string,error){
    fail:=func()(string,error){return "",fmt.Errorf("different exact selected read-only tuple caller error source")}
    row,ok:=rows["errors"]
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||
        profile.GoFlags!=""||profile.GoExperiment!=""||!filepath.IsAbs(profile.GoRoot)||
        !ok||row.ImportPath!="errors"||!row.Standard||!row.Goroot{return fail()}
    root,err:=filepath.EvalSymlinks(profile.GoRoot);if err!=nil||root!=profile.GoRoot{return fail()}
    dir:=filepath.Join(root,"src","errors")
    actualDir,err:=filepath.EvalSymlinks(row.Dir);if err!=nil||actualDir!=dir{return fail()}
    pkg,ok:=profile.packages["errors"];if !ok||!pkg.Standard||!pkg.Goroot||pkg.ImportPath!="errors"||pkg.Name!="errors"||pkg.ForTest!=""||pkg.Export==""||!filepath.IsAbs(pkg.Dir){return fail()}
    profileDir,err:=filepath.EvalSymlinks(pkg.Dir);if err!=nil||profileDir!=dir{return fail()}
    selected,err:=typedIRStockInventoryNames(dir,row.GoFiles,false);if err!=nil{return "",err}
    profileSelected,err:=typedIRStockInventoryNames(dir,pkg.GoFiles,false);if err!=nil{return "",err}
    compiled,err:=typedIRStockInventoryNames(dir,profile.compiledGoFiles["errors"],true);if err!=nil{return "",err}
    if !typedIRStockInventorySameSet(selected,profileSelected)||!typedIRStockInventorySameSet(profileSelected,compiled)||!slices.Contains(selected,"errors.go"){return fail()}
    path:=filepath.Join(dir,"errors.go")
    physical,err:=filepath.EvalSymlinks(path);if err!=nil||physical!=path{return fail()}
    info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular()||info.Size()<=0||info.Size()>1<<20{return fail()}
    raw,err:=os.ReadFile(path);if err!=nil{return "",err}
    const expected="865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e"
    if externalSHA(raw)!=expected{return fail()}
    return expected,nil
}

func typedIRRootObservationDataTypes(l *typedIRLoader,entries map[string]*typedIRArchiveDiagnosticSourcePackage,p *IRProgram,f *IRFunction,source *typedIRArchiveFocusRootObservationPlan,
    stockOwners []types.Type)([]typedIRFocusedRootObservationBuiltinMetadata,error){
    fail:=func(reason string)([]typedIRFocusedRootObservationBuiltinMetadata,error){return nil,fmt.Errorf("unproved private root observation ABI/data types: %s",reason)}
    if l==nil||p==nil||f==nil||source==nil||p.IntBits!=64||len(p.Types)>256{return fail("different bounded checked concrete type roster")}
    tuple:=source.readOnlyTuple!=nil
    if tuple&&(source.formal!=nil||len(stockOwners)!=0)||!tuple&&source.formal==nil{return fail("different bounded checked concrete type roster")}
    var rootPtr types.Type;if source.formal!=nil{rootPtr=source.formal.Type()};errorType:=types.Universe.Lookup("error").Type()
    owners:=map[*types.Package]bool{};seen:=map[types.Type]uint8{};work:=0
    stock:=func(t types.Type)bool{
        for _,allowed:=range stockOwners{if types.Identical(t,allowed)||types.Identical(t,allowed.Underlying()){return true}}
        return false
    }
    var visit func(types.Type,int)bool
    visit=func(t types.Type,depth int)bool{
        work++;if t==nil||work>4096||depth>48{return false}
        t=types.Unalias(t)
        if types.Identical(t,errorType)||types.Identical(t,errorType.Underlying())||stock(t){return true}
        if tuple{
            if types.Identical(t,types.NewSlice(types.Typ[types.Uint8])){return true}
            if results,ok:=t.(*types.Tuple);ok{return types.Identical(results,source.readOnlyTuple.signature.Results())}
            if b,ok:=t.(*types.Basic);ok{switch b.Kind(){case types.Bool,types.UntypedBool,types.Int,types.UntypedInt,types.Uint8,types.UntypedNil:return true}}
            return false
        }
        if ptr,ok:=t.(*types.Pointer);ok{return types.Identical(t,rootPtr)&&visit(ptr.Elem(),depth+1)}
        if seen[t]!=0{return seen[t]==2};seen[t]=1
        switch x:=t.(type){
        case *types.Basic:
            if x.Info()&(types.IsBoolean|types.IsInteger|types.IsString)==0&&x.Kind()!=types.UntypedNil{return false}
        case *types.Named:
            obj:=x.Obj()
            if obj==nil||obj.Pkg()==nil||x.Origin()!=x||typedIRParamLen(x.TypeParams())!=0||(x.TypeArgs()!=nil&&x.TypeArgs().Len()!=0)||
                obj.Parent()!=obj.Pkg().Scope()||obj.Pkg().Scope().Lookup(obj.Name())!=obj{return false}
            pkg:=obj.Pkg()
            if !owners[pkg]{
                row:=entries[pkg.Path()]
                if row==nil||row.Package!=pkg.Path()||row.Status!="source_typechecked"{return false}
                actual,e:=l.check(pkg.Path());if e!=nil||actual!=pkg||!pkg.Complete(){return false};owners[pkg]=true
            }
            if !visit(x.Underlying(),depth+1){return false}
        case *types.Slice:if !visit(x.Elem(),depth+1){return false}
        case *types.Array:if x.Len()<0||x.Len()>4096||!visit(x.Elem(),depth+1){return false}
        case *types.Struct:
            if x.NumFields()>128{return false}
            for j:=0;j<x.NumFields();j++{if x.Field(j).Embedded()||!visit(x.Field(j).Type(),depth+1){return false}}
        default:return false
        }
        seen[t]=2;return true
    }
    if !tuple&&!visit(rootPtr,0){return fail("different complete nominal pointer formal")}
    allowedSig:=[]types.Type{source.root.origin.Type()}
    for fn:=range source.targets{allowedSig=append(allowedSig,fn.Type())}
    builtins:=map[string]IROp{"len":IRLen,"cap":IRCap,"make":IRMake}
    if tuple{builtins=map[string]IROp{"len":IRLen}}
    metadata:=[]typedIRFocusedRootObservationBuiltinMetadata{}
    sourceSites:=map[IRSpan]typedIRArchiveRootObservationCall{}
    for call,row:=range source.calls{if row.edge.Site.Kind=="builtin"{sourceSites[p.SpanNode(call)]=row}}
    used:=map[IRSpan]bool{}
    counts:=map[string]int{}
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
        if op.Op!=IRLen&&op.Op!=IRCap&&op.Op!=IRMake{continue}
        site,ok:=sourceSites[op.Span]
        if !ok||used[op.Span]||op.Symbol==0||int(op.Symbol)>=len(p.Symbols)||len(op.Results)!=1{return fail("different actual builtin source site")}
        builtin:=p.Symbols[op.Symbol]
        if builtin.Object!=types.Universe.Lookup(site.edge.Site.Name)||builtin.Kind!=IRSymbolBuiltin||builtins[builtin.Name]!=op.Op||
            builtin.Name!=site.edge.Site.Name||builtin.Global||builtin.External||op.Type==0||int(op.Type)>=len(p.Types)||
            !types.Identical(p.Types[op.Type].Go,source.root.owner.Info.TypeOf(site.source))||
            !types.Identical(p.Types[f.Values[op.Results[0]].Type].Go,p.Types[op.Type].Go){return fail("different actual canonical builtin ABI")}
        if op.Op==IRLen||op.Op==IRCap{
            if len(op.Inputs)!=1||!types.Identical(p.Types[op.Type].Go,types.Typ[types.Int]){return fail("different actual slice length/capacity ABI")}
            t:=p.Types[f.Values[op.Inputs[0]].Type].Go;if _,ok:=t.Underlying().(*types.Slice);!ok{return fail("different actual slice descriptor length/capacity")}
        }else{
            if len(op.Inputs)<1||len(op.Inputs)>2{return fail("different actual slice make ABI")}
            if _,ok:=p.Types[op.Type].Go.Underlying().(*types.Slice);!ok{return fail("different actual made slice type")}
            for _,id:=range op.Inputs{if !types.Identical(p.Types[f.Values[id].Type].Go,types.Typ[types.Int]){return fail("different actual checked make bound")}}
        }
        used[op.Span]=true;counts[builtin.Name]++
    }}
    if len(used)!=len(sourceSites){return fail("incomplete exact canonical builtin source/physical census")}
    for j:=1;j<len(p.Types);j++{
        t:=p.Types[j];if t.ID!=IRTypeID(j)||t.Go==nil{return fail("different actual concrete IR type")}
        if t.Go==types.Typ[types.Invalid]{
            symbols,e:=typedIRFocusedInvalidMetadataDemand(p,f,t.ID,builtins);if e!=nil{return nil,e}
            metadata=append(metadata,typedIRFocusedRootObservationBuiltinMetadata{Type:t.ID,Symbols:symbols,Counts:counts})
            continue
        }
        if sig,ok:=t.Go.(*types.Signature);ok{
            matched:=false;for _,allowed:=range allowedSig{if types.Identical(sig,allowed){matched=true;break}}
            if !matched{return fail("different actual root or exact checked callable signature")}
            continue
        }
        if !visit(t.Go,0){return fail("different authenticated concrete root or stock data type")}
    }
    return metadata,nil
}

// The ordinary lowering is authoritative for arithmetic and nested
// expression evaluation. Explicit cut operands additionally rejoin to
// their checked source observation and sampled physical producer here.
func typedIRRootObservationCutArguments(p *IRProgram,f *IRFunction,info *types.Info,source *ast.CallExpr,op IRInstr,
    block IRBlockID,index,after int,points map[IRValueID]typedIRArchiveRootCutProducer)bool{
    if len(source.Args)!=len(op.Inputs){return false}
    for j,arg:=range source.Args{
        id:=op.Inputs[j];point,ok:=points[id];x:=ast.Unparen(arg)
        if !ok||point.block!=block||point.index<=after||point.index>=index||len(point.op.Results)!=1||point.op.Results[0]!=id||
            (point.op.Span!=p.SpanNode(arg)&&point.op.Span!=p.SpanNode(x)){return false}
        switch node:=x.(type){
        case *ast.Ident:
            obj,ok:=info.Uses[node].(*types.Var)
            if !ok||point.op.Op!=IRLoad||len(point.op.Places)!=1{return false}
            pl:=f.Places[point.op.Places[0]]
            if pl.Kind!=IRPlaceSymbol||pl.Symbol==0||p.Symbols[pl.Symbol].Object!=obj{return false}
        case *ast.SliceExpr:
            mask:=uint8(0);if node.Low!=nil{mask|=1};if node.High!=nil{mask|=2};if node.Max!=nil{mask|=4}
            if point.op.Op!=IRSliceView||point.op.BoundMask!=mask||len(point.op.Places)!=0||len(point.op.Inputs)==0{return false}
        case *ast.BasicLit:
            tv,ok:=info.Types[node];if !ok||tv.Value==nil{return false}
            producer:=point.op
            if producer.Op==IRConvert&&len(producer.Inputs)==1{
                input,ok:=points[producer.Inputs[0]]
                if !ok||input.block!=block||input.index<=after||input.index>=point.index||input.op.Span!=p.SpanNode(node){return false}
                producer=input.op
            }
            if producer.Op!=IRConst||producer.Constant==nil||producer.Constant.Kind()!=tv.Value.Kind()||
                !constant.Compare(producer.Constant,token.EQL,tv.Value){return false}
        default:return false
        }
        after=point.index
    }
    return true
}

func typedIRNewFocusedRootObservationRenderScope(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    source *typedIRArchiveFocusRootObservationPlan,proof *typedIRArchiveRootObservationIRReport,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootObservationFragment,[]typedIRFocusedRootObservationCut,[]typedIRFocusedRootObservationEndianSite,[]types.Type,int,error){
    fail:=func(reason string)(*typedIRFocusedRootObservationFragment,[]typedIRFocusedRootObservationCut,[]typedIRFocusedRootObservationEndianSite,[]types.Type,int,error){
        return nil,nil,nil,nil,0,fmt.Errorf("unproved private root observation cut roster: %s",reason)}
    if p==nil||b==nil||b.Program!=p||f==nil||source==nil||proof==nil||budget==nil||!source.matchesGraph(b.Graph,source.root){return fail("different exact root graph")}
    cap:=&typedIRFocusedRootObservationFragment{p:p,b:b,f:f,source:source,proof:proof,sites:map[typedIRFocusedRootCutSite]typedIRFocusedRootObservationSite{},seen:map[typedIRFocusedRootCutSite]bool{}}
    for obj,g:=range source.globals{if g.kind=="caller_owned_error_source_cut"{
        v,ok:=obj.(*types.Var);if !ok||cap.errorObject!=nil{return fail("one exact caller-owned error source")};cap.errorObject=v
    }}
    if cap.errorObject==nil{return fail("one exact caller-owned error source")}
    points:=map[IRValueID]typedIRArchiveRootCutProducer{}
    for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,id:=range op.Results{points[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}}}}
    sourceCalls:=map[IRSpan]typedIRArchiveRootObservationCall{}
    for call,row:=range source.calls{sourceCalls[p.SpanNode(call)]=row}
    track:=func(block IRBlockID,index int,row typedIRFocusedRootObservationSite)bool{
        key:=typedIRFocusedRootCutSite{block,index};if _,exists:=cap.sites[key];exists||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return false}
        op:=f.Blocks[block].Instrs[index];snapshot:=op
        snapshot.Inputs,snapshot.Results,snapshot.Places=slices.Clone(op.Inputs),slices.Clone(op.Results),slices.Clone(op.Places)
        snapshot.FieldPath=slices.Clone(op.FieldPath);snapshot.SelectCases=slices.Clone(op.SelectCases)
        snapshot.CompositeKeys=slices.Clone(op.CompositeKeys);for j:=range snapshot.CompositeKeys{snapshot.CompositeKeys[j]=slices.Clone(snapshot.CompositeKeys[j])}
        row.instruction=snapshot;cap.sites[key]=row;return true
    }
    emitter:=irRustEmitter{p:p,fn:f,focusedRootObservation:cap}
    abi:=func(t types.Type)(typedIRFocusedMethodFragmentABI,error){
        for j:=1;j<len(p.Types);j++{if p.Types[j].Go!=nil&&types.Identical(p.Types[j].Go,t){
            goText,e:=budget.typeText(t);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
            rust,e:=emitter.rustType(IRTypeID(j));if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
            return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rust},nil
        }}
        return typedIRFocusedMethodFragmentABI{},fmt.Errorf("different actual checked cut concrete type")
    }
    cuts:=map[*types.Func]*typedIRFocusedRootObservationCut{}
    endian:=[]typedIRFocusedRootObservationEndianSite{}
    stockOwners:=[]types.Type{}
    errorLoads:=0
    errorSites:=map[IRSpan]bool{};usedErrorSites:=map[IRSpan]bool{}
    ast.Inspect(source.root.decl.Body,func(n ast.Node)bool{if id,ok:=n.(*ast.Ident);ok&&source.root.owner.Info.Uses[id]==cap.errorObject{errorSites[p.SpanNode(id)]=true};return true})
    for _,call:=range proof.Calls{
        if call.Block==0||int(call.Block)>=len(f.Blocks)||call.Instruction<0||call.Instruction>=len(f.Blocks[call.Block].Instrs){return fail("missing exact physical call")}
        op:=f.Blocks[call.Block].Instrs[call.Instruction]
        row,ok:=sourceCalls[op.Span];if !ok||row.origin==nil||!reflect.DeepEqual(row.edge.Site,call.Source){return fail("different exact call source")}
        fn:=row.origin
        after:=-1
        if call.MethodValue!=0{method,ok:=points[call.MethodValue];if !ok||method.block!=call.Block{return fail("different sampled callable before argument evaluation")};after=method.index}
        if !typedIRRootObservationCutArguments(p,f,source.root.owner.Info,row.source,op,call.Block,call.Instruction,after,points){return fail("different sampled direct/SDK argument source order")}
        if fn.Pkg().Path()=="encoding/binary"&&source.targets[fn]==nil{
            method,e:=typedIREndianMethodPlan(p,fn);if e!=nil||method==nil||method.put{return fail("different exact checked canonical endian method")}
            receiver,ok:=points[call.ReceiverValue];sample,found:=points[call.MethodValue]
            if !ok||!found||!track(receiver.block,receiver.index,typedIRFocusedRootObservationSite{kind:1,endian:method.owner,method:fn})||
                !track(sample.block,sample.index,typedIRFocusedRootObservationSite{kind:2,endian:method.owner,method:fn})||
                !track(call.Block,call.Instruction,typedIRFocusedRootObservationSite{kind:3,endian:method.owner,method:fn}){
                return fail("different unique canonical endian receiver/method/call site")}
            stockOwners=append(stockOwners,method.owner.receiver)
            endian=append(endian,typedIRFocusedRootObservationEndianSite{Call:call,Width:method.width,Little:method.owner.little});continue
        }
        cut:=cuts[fn]
        if cut==nil{
            key:="";var declaration *typedIRArchiveDiagnosticSourceDeclaration
            if target:=source.targets[fn];target!=nil{d:=target.row;declaration=&d;key=d.ID}else if fn.Pkg().Path()=="errors"&&fn.Name()=="New"&&call.Source.Kind=="opaque_callable"{key="go.func/v1:errors#New"}else{return fail("different actual typed caller cut")}
            sig:=fn.Type().(*types.Signature)
            cut=&typedIRFocusedRootObservationCut{Key:key,Source:row.edge.Site,Declaration:declaration,RustName:"cut_"+name(fn.Name())+"_"+externalSHA([]byte(key))[:16],
                Instance:call.Instance,Symbol:call.Symbol,Params:[]typedIRFocusedMethodFragmentABI{},Results:[]typedIRFocusedMethodFragmentABI{},NeedsIndependentImplementation:true}
            if sig.Recv()!=nil{receiver,e:=abi(sig.Recv().Type());if e!=nil{return nil,nil,nil,nil,0,e};cut.Receiver=&receiver}
            for i:=0;i<sig.Params().Len();i++{x,e:=abi(sig.Params().At(i).Type());if e!=nil{return nil,nil,nil,nil,0,e};cut.Params=append(cut.Params,x)}
            for i:=0;i<sig.Results().Len();i++{x,e:=abi(sig.Results().At(i).Type());if e!=nil{return nil,nil,nil,nil,0,e};cut.Results=append(cut.Results,x)}
            cut.ABI=typedIRFocusedRootCutABI{Instance:cut.Instance,Symbol:cut.Symbol,RustName:cut.RustName,Receiver:cut.Receiver,Params:cut.Params,Results:cut.Results,NeedsIndependentImplementation:true}
            if declaration!=nil{cut.ABI.Declaration=*declaration}
            cuts[fn]=cut
        }
        if cut.Instance!=call.Instance||cut.Symbol!=call.Symbol{return fail("different repeated checked cut instance")}
        cut.Calls++;cut.ABI.Calls=cut.Calls
        if cut.Receiver!=nil{
            method,ok:=points[call.MethodValue]
            if !ok||!track(method.block,method.index,typedIRFocusedRootObservationSite{kind:6,cut:cut}){return fail("different actual sampled selected method cut")}
        }
        if !track(call.Block,call.Instruction,typedIRFocusedRootObservationSite{kind:5,cut:cut}){return fail("different actual caller-owned cut invocation")}
    }
    for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
        if op.Op==IRBox{return fail("unproved concrete interface boxing in root fragment")}
        if op.Op==IRIsNil&&len(op.Inputs)==1&&types.Identical(p.Types[f.Values[op.Inputs[0]].Type].Go,types.Universe.Lookup("error").Type()){
            return fail("unproved canonical error predicate in root fragment")
        }
        if op.Op==IRLoad&&len(op.Places)==1{
            pl:=f.Places[op.Places[0]]
            if pl.Kind==IRPlaceSymbol&&pl.Symbol!=0&&p.Symbols[pl.Symbol].Object==cap.errorObject{
                if source.readOnlyTuple!=nil&&(proof.ReadOnlyTuple==nil||block.ID!=proof.ReadOnlyTuple.InvalidReturn||op.Span!=p.SpanNode(source.readOnlyTuple.invalid.Results[2])){return fail("different read-only invalid-path caller error source load")}
                if !errorSites[op.Span]||usedErrorSites[op.Span]||pl.Span!=op.Span||!track(block.ID,i,typedIRFocusedRootObservationSite{kind:4}){return fail("different exact caller error source load")};usedErrorSites[op.Span]=true;errorLoads++
            }
        }
    }}
    if source.readOnlyTuple!=nil{
        if proof.ReadOnlyTuple==nil||len(endian)!=0||len(stockOwners)!=0||len(cuts)!=1||errorLoads!=1||len(errorSites)!=1{return fail("complete exact read-only tuple direct cut and caller error roster")}
    }else if len(endian)==0{return fail("complete exact site/stock/cut/caller error roster")}
    if len(cuts)==0||errorLoads==0||len(usedErrorSites)!=len(errorSites)||!cap.matches(emitter){return fail("complete exact site/stock/cut/caller error roster")}
    sortedCuts:=[]typedIRFocusedRootObservationCut{}
    keys,names:=map[string]bool{},map[string]bool{}
    for _,cut:=range cuts{if keys[cut.Key]||names[cut.RustName]{return fail("duplicate stable caller cut identity")};keys[cut.Key]=true;names[cut.RustName]=true;sortedCuts=append(sortedCuts,*cut)}
    sort.Slice(sortedCuts,func(i,j int)bool{return sortedCuts[i].Key<sortedCuts[j].Key})
    return cap,sortedCuts,endian,stockOwners,errorLoads,nil
}

func typedIREmitFocusedRootObservationFragment(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    source *typedIRArchiveFocusRootObservationPlan,focus *typedIRArchiveDiagnosticFocusedCalls,cutRefs map[string]*typedIRArchiveFocusDecl,
    proof *typedIRArchiveRootObservationIRReport,profile *typedIRStockProfile,budget *typedIRArchiveFocusBudget)(*typedIRFocusedRootObservationFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedRootObservationFragmentReceipt,error){return nil,fmt.Errorf("unproved private receiverless root observation fragment: %s",reason)}
    lexical:=source!=nil&&source.readOnlyLexical!=nil
    scalar:=source!=nil&&source.readOnlyScalar!=nil
    scalarSwitch:=source!=nil&&source.readOnlyScalarSwitch!=nil
    if l==nil||p==nil||p.Compiler==nil||l.c!=p.Compiler||b==nil||b.Program!=p||b.Graph==nil||f==nil||source==nil||source.root==nil||
        focus==nil||!focus.RootObservationRequested||!focus.RootObservationFragmentRequested||focus.RootCutLocalIRRequested||focus.RootCutFragmentRequested||
        proof==nil||proof.Status!="local_ir_observed"||proof.Fragment!=nil||proof.StartupExpanded||proof.EmissionAuthority||proof.ProviderAuthority||proof.CutImplementationAuthority||
        profile==nil&&!scalar&&!lexical&&!scalarSwitch||budget==nil||p.Entry!=0||len(p.TestRoots)!=0||len(p.InitPackages)!=0||len(p.Packages)!=2||len(p.Files)!=2||
        len(p.Functions)!=1||p.Functions[0]!=f||f.Package!=1||f.File!=1||f.Receiver!=0||f.InitOwner||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||p.StockProfile!=nil||len(p.StockPaths)!=0||p.IntBits!=64||
        p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||len(p.Packages[1].Globals)!=0||
        p.Compiler.heapClasses!=""||p.Compiler.heapGoRoot!=""||p.Compiler.heapProfileName!=""||p.Compiler.heapNoInline{
        return fail("different exact receiverless report-only private root")
    }
    if scalarSwitch{return typedIREmitFocusedReadOnlyScalarSwitchFragment(l,rows,entries,physical,p,b,f,source,focus,cutRefs,proof,budget)}
    if lexical{return typedIREmitFocusedReadOnlyLexicalFragment(l,rows,entries,physical,p,b,f,source,focus,cutRefs,proof,budget)}
    if scalar{return typedIREmitFocusedReadOnlyScalarFragment(l,rows,entries,physical,p,b,f,source,focus,cutRefs,proof,budget)}
    root:=source.root
    if root.owner==nil||root.owner.Info==nil||root.decl==nil||root.file==nil||root.origin==nil||
        p.SourcePackage(f.Package)!=root.owner||p.fileIDs[root.file]!=f.File||p.Files[f.File].AST!=root.file||p.Files[f.File].Path!=root.raw.logical||
        len(root.raw.raw)>8<<20||!bytes.Equal(p.Files[f.File].Source,root.raw.raw)||externalSHA(root.raw.raw)!=root.fileSHA{return fail("different actual checked root source")}
    instance:=b.Graph.Instance(f.Instance)
    if instance==nil||instance.External||instance.Origin!=root.origin||instance.Decl!=root.decl||b.functions[f.Instance]!=f.Symbol{return fail("different actual checked root instance")}
    tuple:=source.readOnlyTuple!=nil
    if tuple!=(proof.ReadOnlyTuple!=nil){return fail("different actual read-only tuple proof mode")}
    if proof.ReadOnlyScalar!=nil{return fail("different actual read-only scalar proof mode")}
    var inventory *typedIRStockInventoryReceipt;stockSHA:=map[string]string{};tupleErrorSHA:=""
    var err error
    if tuple{tupleErrorSHA,err=typedIRRootObservationTupleErrorSource(profile,rows)}else{inventory,stockSHA,err=typedIRRootObservationStockInventory(profile)}
    if err!=nil{return nil,err}
    if err=typedIRFocusedLocalExtent(f);err!=nil{return nil,err}
    if err=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    fresh,err:=typedIRArchiveFocusRootObservationSource(l,rows,entries,physical,root,focus,cutRefs,budget)
    if err!=nil{return nil,err}
    if !reflect.DeepEqual(fresh,source){return fail("different reauthenticated checked root/cut/source objects")}
    actual,err:=fresh.verifiedIR(p,b,f,budget);if err!=nil{return nil,err}
    if !reflect.DeepEqual(actual,proof){return fail("different exact existing verified root observation")}
    for _,call:=range actual.Calls{
        if call.DiscardedResults||call.CrossBlockMethod{return fail("observed discarded result or cross-block bound call is diagnostic-only")}
    }
    // This disposable private receiver/call adapter uses the canonical
    // endian object matcher only at sealed sites. It never installs
    // an ordinary provider or starts the original package.
    originalStockPaths:=p.StockPaths
    if !tuple{p.StockPaths=map[string]bool{"encoding/binary":true}}
    defer func(){p.StockPaths=originalStockPaths}()
    cap,cuts,endian,stockOwners,errorLoads,err:=typedIRNewFocusedRootObservationRenderScope(p,b,f,fresh,proof,budget)
    if err!=nil{return nil,err}
    metadata,err:=typedIRRootObservationDataTypes(l,entries,p,f,fresh,stockOwners);if err!=nil{return nil,err}
    emitter:=irRustEmitter{p:p,fn:f,focusedRootObservation:cap}
    records:=[]typedIRFocusedMethodFragmentRecord{};typesRust:=""
    if tuple{
        for j:=1;j<len(p.Types);j++{if shape,ok:=emitter.memoryShape(IRTypeID(j));ok&&shape.Kind==IRTypeStruct{return fail("read-only tuple has unexpected concrete record demand")}}
    }else{records,typesRust,err=typedIRRenderFocusedNominalRecords(emitter,p,budget);if err!=nil{return nil,err}}
    abi:=func(id IRSymbolID)(typedIRFocusedMethodFragmentABI,error){
        if id==0||int(id)>=len(p.Symbols){return typedIRFocusedMethodFragmentABI{},fmt.Errorf("different root ABI symbol")}
        t:=p.Symbols[id].Type
        if t==0||int(t)>=len(p.Types)||p.Types[t].Go==nil{return typedIRFocusedMethodFragmentABI{},fmt.Errorf("different root ABI type")}
        goText,e:=budget.typeText(p.Types[t].Go);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
        rust,e:=emitter.rustType(t);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
        return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rust},nil
    }
    params,results:=[]typedIRFocusedMethodFragmentABI{},[]typedIRFocusedMethodFragmentABI{}
    for _,id:=range f.Params{x,e:=abi(id);if e!=nil{return nil,e};params=append(params,x)}
    for _,id:=range f.Results{x,e:=abi(id);if e!=nil{return nil,e};results=append(results,x)}
    if tuple{
        if fresh.formalIndex!=-1||proof.MutableFormal!=0||len(params)!=3||len(results)!=3||len(cuts)!=1||len(cuts[0].Params)!=2||len(cuts[0].Results)!=3||cuts[0].Receiver!=nil||
            params[0].RustType!="crate::go_memory::Slice<u8>"||params[1].RustType!="i64"||params[2].RustType!="u8"||
            results[0].RustType!="crate::go_memory::Slice<u8>"||results[1].RustType!="crate::go_memory::Slice<u8>"||results[2].GoType!="error"||results[2].RustType!="crate::go_interface::InterfaceValue"||
            cuts[0].Params[0].RustType!=params[0].RustType||cuts[0].Params[1].RustType!=params[2].RustType||!reflect.DeepEqual(cuts[0].Results,results){return fail("different actual ordered read-only tuple/caller cut runtime ABI")}
    }else if fresh.formalIndex<0||fresh.formalIndex>=len(params)||f.Params[fresh.formalIndex]!=proof.MutableFormal||
        !strings.HasPrefix(params[fresh.formalIndex].RustType,"crate::go_memory::Ptr<")||len(results)!=1||
        results[0].GoType!="error"||results[0].RustType!="crate::go_interface::InterfaceValue"{return fail("different actual mutable formal/canonical error runtime ABI")}
    var trait strings.Builder
    trait.WriteString("pub trait RootCuts: 'static {\n")
    for _,cut:=range cuts{
        arg:=[]string{}
        if cut.Receiver!=nil{arg=append(arg,"receiver: "+cut.Receiver.RustType)}
        for j,x:=range cut.Params{arg=append(arg,fmt.Sprintf("arg%d: %s",j,x.RustType))}
        rets:=[]string{};for _,x:=range cut.Results{rets=append(rets,x.RustType)}
        fmt.Fprintf(&trait,"    fn %s(%s) -> %s;\n",cut.RustName,strings.Join(arg,", "),irResultType(rets))
    }
    trait.WriteString("}\n")
    typeCount:=len(p.Types);symbol:=emitter.unqualified(f.Symbol)
    raw,err:=emitter.function(f);if err!=nil{return nil,err}
    code,codeTypes,codeTrait:=raw,typesRust,trait.String()
    if tuple{
        code,err=typedIRRustCodeOnly(raw);if err!=nil{return nil,err}
        codeTypes,err=typedIRRustCodeOnly(typesRust);if err!=nil{return nil,err}
        codeTrait,err=typedIRRustCodeOnly(trait.String());if err!=nil{return nil,err}
    }
    if !cap.parameterAdded||len(cap.seen)!=len(cap.sites)||len(p.Types)!=typeCount||len(raw)==0||len(raw)>128<<10||trait.Len()>16<<10||
        !strings.HasPrefix(raw,"pub fn "+symbol+"<Cut: crate::go_root_observation_abi::RootCuts>(")||
        strings.Count(code,typedIRRootObservationCallerError+".clone()")!=errorLoads{return fail("different complete ordinary root renderer and exact site census")}
    for _,cut:=range cuts{if strings.Count(code,"Cut::"+cut.RustName+"(")!=cut.Calls{return fail("different exact emitted unexpanded cut invocation count")}}
    endianCounts:=map[string]int{}
    for _,site:=range endian{order:="be";if site.Little{order="le"};marker:=fmt.Sprintf("u%d::from_%s_bytes(",site.Width*8,order);endianCounts[marker]++}
    for marker,count:=range endianCounts{if strings.Count(code,marker)!=count{return fail("different complete emitted canonical endian site count")}}
    primitive:=false;required:=map[string]bool{}
    for _,m:=range regexp.MustCompile(`crate::([a-zA-Z_][a-zA-Z0-9_]*)::`).FindAllStringSubmatch(code+codeTypes+codeTrait,-1){
        switch m[1]{
        case "go_memory","go_memory_types","go_callable","go_interface","go_root_observation_abi":required[m[1]]=true
        case "typed_ir_runtime":primitive=true
        default:return fail("unexpected private ordinary renderer module "+m[1])
        }
    }
    if tuple{
        for _,name:=range []string{"go_memory","go_interface","go_root_observation_abi"}{if !required[name]{return fail("missing actual read-only tuple runtime or cut module "+name)}}
        if required["go_memory_types"]||required["go_callable"]{return fail("unexpected read-only tuple direct record/callback runtime demand")}
    }else{for _,name:=range []string{"go_memory","go_memory_types","go_callable","go_interface","go_root_observation_abi"}{if !required[name]{return fail("missing actual private runtime or cut module "+name)}}}
    formatter,err:=typedIRFmtRuntimeAssets(l.c);if err!=nil{return nil,err}
    assets:=[]struct{path string;raw []byte}{{"go_memory.rs",[]byte(genericMemoryRuntime)},{"go_callable.rs",typedIRCallableRuntime()},
        {"go_interface.rs",typedIRInterfaceRuntime},{"go_interface_std.rs",typedIRInterfaceStdRuntime},{"go_fmt_scalar.rs",formatter}}
    if primitive{assets=append(assets,struct{path string;raw []byte}{"typed_ir_runtime.rs",[]byte(typedIRRustRuntime)})}
    runtime:=[]typedIRFocusedRootObservationRuntimeSource{}
    for _,item:=range assets{
        hash:=externalSHA(item.raw)
        if err=budget.spendReceipt(1,item.path,hash,string(item.raw));err!=nil{return nil,err}
        runtime=append(runtime,typedIRFocusedRootObservationRuntimeSource{Path:item.path,SHA256:hash,Source:string(item.raw)})
    }
    if tuple{
        again,e:=typedIRRootObservationTupleErrorSource(profile,rows);if e!=nil{return nil,e};if again!=tupleErrorSHA{return fail("different final actual read-only tuple error SDK source")}
    }else{
        again,stockAgain,e:=typedIRRootObservationStockInventory(profile);if e!=nil{return nil,e}
        if !inventory.same(again)||!reflect.DeepEqual(stockSHA,stockAgain){return fail("different final actual pinned SDK source inventory")}
    }
    if err=typedIRFocusedLocalExtent(f);err!=nil{return nil,err}
    if err=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    if err=budget.spendHash(len(root.raw.raw));err!=nil{return nil,err}
    if externalSHA(root.raw.raw)!=root.fileSHA||!bytes.Equal(p.Files[f.File].Source,root.raw.raw){return fail("different final actual checked root source")}
    finalSource,e:=typedIRArchiveFocusRootObservationSource(l,rows,entries,physical,root,focus,cutRefs,budget);if e!=nil{return nil,e}
    if !reflect.DeepEqual(finalSource,fresh){return fail("different final actual checked root/cut source")}
    finalProof,e:=finalSource.verifiedIR(p,b,f,budget);if e!=nil{return nil,e}
    if !reflect.DeepEqual(finalProof,proof){return fail("different final actual verified physical root")}
    selected,compiled:=[]string{},[]string{}
    goOrder,compiledOrder:="",""
    if inventory!=nil{goOrder,compiledOrder=inventory.goOrder,inventory.compiledOrder;selected=strings.Split(goOrder,"\x00");compiled=strings.Split(compiledOrder,"\x00")}
    if err=budget.spendReceipt(0,raw,typesRust,trait.String(),symbol,goOrder,compiledOrder);err!=nil{return nil,err}
    if tuple{if err=budget.spendReceipt(0,tupleErrorSHA);err!=nil{return nil,err}}
    return &typedIRFocusedRootObservationFragmentReceipt{Schema:"go2rust-focused-root-observation-fragment/v1",Declaration:root.row,
        RustSymbol:symbol,Rust:raw,RustSHA256:externalSHA([]byte(raw)),TypesRust:typesRust,TypesRustSHA256:externalSHA([]byte(typesRust)),
        CutTraitRust:trait.String(),CutTraitSHA256:externalSHA([]byte(trait.String())),Params:params,Results:results,MutableFormalIndex:fresh.formalIndex,
        CallerError:typedIRFocusedMethodFragmentABI{GoType:"error",RustType:"crate::go_interface::InterfaceValue"},CallerErrorParameter:typedIRRootObservationCallerError,
        CallerErrorSource:cap.errorObject.Name(),CallerErrorLoads:errorLoads,Cuts:cuts,EndianSites:endian,Records:records,Metadata:metadata,StockSourceSHA256:stockSHA,
        ReadOnlyTuple:proof.ReadOnlyTuple,CallerErrorSDKSourceSHA256:tupleErrorSHA,StockSelectedGoFiles:selected,StockCompiledGoFiles:compiled,RuntimeSources:runtime},nil
}
func typedIRObserveFocusedRootObservationFragment(l *typedIRLoader,rows map[string]typedIRSelectedListPackage,entries map[string]*typedIRArchiveDiagnosticSourcePackage,
    physical map[string]map[*ast.File]typedIRArchiveDiagnosticPhysicalFile,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    source *typedIRArchiveFocusRootObservationPlan,focus *typedIRArchiveDiagnosticFocusedCalls,cutRefs map[string]*typedIRArchiveFocusDecl,
    proof *typedIRArchiveRootObservationIRReport,profile *typedIRStockProfile,budget *typedIRArchiveFocusBudget)(out *typedIRFocusedRootObservationFragmentObservation){
    fail:=func(reason string)*typedIRFocusedRootObservationFragmentObservation{return &typedIRFocusedRootObservationFragmentObservation{Status:"refused",Failure:reason}}
    defer func(){if recover()!=nil{out=fail("private receiverless root observation fragment renderer interrupted")}}()
    receipt,err:=typedIREmitFocusedRootObservationFragment(l,rows,entries,physical,p,b,f,source,focus,cutRefs,proof,profile,budget)
    if err!=nil{return fail(err.Error())}
    if receipt==nil{return fail("missing actual root observation source fragment receipt")}
    return &typedIRFocusedRootObservationFragmentObservation{Status:"fragment_rendered",Receipt:receipt}
}
