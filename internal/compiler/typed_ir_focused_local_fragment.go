package compiler

// Private rooted fragment proof: one verified receiverless function,
// its canonical stock fixed-array PutUvarint operation, and the ordinary
// function renderer. No project, startup, registry or runtime authority
// escapes this report. The public ordinary route remains unchanged.
import (
    "bytes"
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
    "strings"
)

type typedIRFocusedLocalFragmentReceipt struct{
    Declaration typedIRArchiveDiagnosticSourceDeclaration `json:"declaration"`
    RustSymbol string `json:"rust_symbol"`
    Rust string `json:"rust_fragment"`
    RustSHA256 string `json:"rust_sha256"`
    StockFunction string `json:"stock_function"`
    StockSignature string `json:"stock_signature"`
    StockCallSpan IRSpan `json:"stock_call_span"`
    SourceCallSHA256 string `json:"source_call_sha256"`
    RuntimeMemorySHA256 string `json:"compiler_memory_runtime_sha256"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
}

type typedIRFocusedLocalFragment struct{
    program *IRProgram
    bindings *typedIRInstanceBindings
    function *IRFunction
    root *typedIRArchiveFocusDecl
    formal *types.Var
    scalar *ast.Ident
    provider *typedIRVarintProvider
    block IRBlockID
    index int
    call IRInstr
    rendered bool
}

func(c *typedIRFocusedLocalFragment) matches(p *IRProgram,f *IRFunction,block IRBlockID,index int,i IRInstr)bool{
    return c!=nil&&p!=nil&&c.program==p&&c.bindings!=nil&&c.bindings.Program==p&&c.bindings.Graph!=nil&&
        c.function==f&&f!=nil&&c.root!=nil&&c.root.owner!=nil&&c.root.owner.Info!=nil&&c.root.origin!=nil&&
        c.root.decl!=nil&&f.Decl==c.root.decl&&f.Body==c.root.decl.Body&&
        c.root.owner.Info.Defs[c.root.decl.Name]==c.root.origin&&c.formal!=nil&&c.scalar!=nil&&
        c.root.owner.Info.Uses[c.scalar]==c.formal&&p.SourcePackage(f.Package)==c.root.owner&&
        p.Entry==0&&len(p.InitPackages)==0&&len(p.TestRoots)==0&&len(p.Functions)==1&&p.Functions[0]==f&&
        block==c.block&&index==c.index&&block!=0&&int(block)<len(f.Blocks)&&index>=0&&index<len(f.Blocks[block].Instrs)&&
        reflect.DeepEqual(i,c.call)&&reflect.DeepEqual(f.Blocks[block].Instrs[index],c.call)
}

func(c *typedIRFocusedLocalFragment) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if c==nil{return "",false,nil}
    if i.Op!=IRCall{return "",false,nil}
    fail:=func(reason string)(string,bool,error){return "",true,irUnsupported(i.Span,"different actual focused fragment call: %s",reason)}
    if c.rendered||e.focusedLocalFragment!=c||e.interfaces!=nil||!c.matches(e.p,e.fn,e.block,e.instructionIndex,i)||
        c.provider==nil||c.provider.program!=e.p||c.provider.focusedFragment!=c{return fail("private physical credential")}
    if err:=checkTypedIRStockExternalInstance(c.program,c.bindings,i);err!=nil{return "",true,err}
    raw,handled,err:=c.provider.instruction(e,i)
    if err!=nil{return "",true,err}
    if !handled||raw==""{return fail("existing canonical varint provider did not render")}
    c.rendered=true
    return raw,true,nil
}

// The caller supplies an independently observed actual stock profile,
// not fabricated startup. The same concrete stock signature, pinned
// physical SDK source, checked local array/SSA and final sealed source
// inventory used by ordinary PutUvarint must authenticate this fragment.
func emitTypedIRFocusedLocalFragment(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    root *typedIRArchiveFocusDecl,profile *typedIRStockProfile)(*typedIRFocusedLocalFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedLocalFragmentReceipt,error){return nil,fmt.Errorf("unproved private focused local fragment: %s",reason)}
    if p==nil||p.Compiler==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||root==nil||
        root.owner==nil||root.owner.Info==nil||root.owner.Type==nil||root.file==nil||root.decl==nil||root.decl.Body==nil||
        root.origin==nil||root.owner.Info.Defs[root.decl.Name]!=root.origin||root.origin.Origin()!=root.origin||
        p.Entry!=0||len(p.InitPackages)!=0||len(p.TestRoots)!=0||len(p.Packages)!=2||len(p.Files)!=2||
        p.SourcePackage(1)!=root.owner||p.fileIDs[root.file]!=1||p.Files[1].AST!=root.file||
        p.Packages[1].InitFunction!=0||len(p.Packages[1].InitFuncs)!=0||
        p.manualPlan!=nil||p.archiveSource!=nil||p.externalPlan!=nil||p.StockProfile!=nil||
        p.IntBits!=64||profile==nil||len(p.StockPaths)!=1||!p.StockPaths["encoding/binary"]||
        len(p.Functions)!=1||p.Functions[0]!=f||f.Package!=1||f.File!=1||f.Decl!=root.decl||f.Body!=root.decl.Body||
        f.Receiver!=0||f.InitOwner||len(f.Captures)!=0||len(f.CapturedCells)!=0||
        len(b.Graph.initOwners)!=0||len(b.Graph.closures)!=0||len(b.Graph.Instances())!=2{
        return fail("exact private one-body source and graph")
    }
    inst:=b.Graph.Instance(f.Instance)
    if inst==nil||inst.External||inst.Origin!=root.origin||inst.Decl!=root.decl||b.functions[f.Instance]!=f.Symbol{
        return fail("exact private root graph instance")
    }
    sig,ok:=root.origin.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||sig.Params().Len()!=1||sig.Results().Len()!=1||
        !types.Identical(sig.Params().At(0).Type(),types.Typ[types.Uint64])||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int])||
        len(f.Params)!=1||len(f.Results)!=1{return fail("exact checked scalar boundary ABI")}
    if root.row.Role!="function"||root.row.Generic||root.row.Status!="source_checked_unprobed"||
        p.Files[1].Path!=root.raw.logical||!bytes.Equal(p.Files[1].Source,root.raw.raw)||
        len(root.raw.raw)>8<<20||externalSHA(root.raw.raw)!=root.fileSHA{return fail("exact original physical source")}
    row,err:=typedIRArchiveDiagnosticSourceDeclarationFor(&typedIRLoader{c:p.Compiler},root.owner,root.file,root.raw,root.decl,root.owner.ImportPath)
    if err!=nil||row!=root.row{return fail("same complete original checked declaration")}
    if err=verifyTypedIRFunction(p,f);err!=nil{return nil,err}
    if len(f.Blocks)!=2||f.Entry!=1||len(f.Blocks[1].Instrs)!=6||len(f.Values)!=5||len(f.Places)!=5{
        return fail("exact bounded single-block fixed-array fragment")
    }
    block:=f.Blocks[1]
    expected:=[]IROp{IRDeclare,IRZero,IRStore,IRSliceView,IRLoad,IRCall}
    for j,want:=range expected{if block.Instrs[j].Op!=want{return fail("exact physical fixed-array operations")}}
    call:=block.Instrs[5]
    if call.Symbol==0||int(call.Symbol)>=len(p.Symbols){return fail("exact canonical stock symbol")}
    fn,_:=p.Symbols[call.Symbol].Object.(*types.Func)
    operation,matched,err:=typedIRVarintSignature(fn)
    if err!=nil||!matched||!operation.put||len(call.Results)!=1||len(call.Inputs)!=2||
        block.Term.Kind!=IRReturn||block.Term.UseResultSlots||len(block.Term.Inputs)!=1||block.Term.Inputs[0]!=call.Results[0]||
        call.Span.File!=1||call.Span.Start<root.row.Start||call.Span.End<=call.Span.Start||call.Span.End>root.row.End{
        return fail("exact canonical Put result and physical source call")
    }
    if err=checkTypedIRStockExternalInstance(p,b,call);err!=nil{return nil,err}
    // Match the actual source argument identity to its unique checked
    // private formal and load, rather than inferring the argument from
    // a same-type SSA value.
    param:=sig.Params().At(0)
    symbol:=f.Params[0]
    if symbol==0||int(symbol)>=len(p.Symbols)||p.Symbols[symbol].Object!=param||p.Symbols[symbol].Kind!=IRSymbolVar||
        p.Symbols[symbol].Global||p.Symbols[symbol].Type==0||int(p.Symbols[symbol].Type)>=len(p.Types)||
        p.Types[p.Symbols[symbol].Type].Go==nil||!types.Identical(p.Types[p.Symbols[symbol].Type].Go,param.Type()){return fail("actual checked formal slot")}
    var sourceCall *ast.CallExpr
    ast.Inspect(root.decl.Body,func(node ast.Node)bool{
        if x,ok:=node.(*ast.CallExpr);ok&&p.Span(f.File,x)==call.Span{sourceCall=x}
        return true
    })
    if sourceCall==nil||len(sourceCall.Args)!=2||!typedIRPutUvarintSuffixCanonicalSelector(root.owner,sourceCall,fn){
        return fail("actual exact checked fragment source call")
    }
    scalar,ok:=ast.Unparen(sourceCall.Args[1]).(*ast.Ident)
    load:=block.Instrs[4]
    if !ok||root.owner.Info.Uses[scalar]!=param||load.Span!=p.Span(f.File,scalar)||len(load.Results)!=1||
        load.Results[0]!=call.Inputs[1]||len(load.Places)!=1||load.Places[0]==0||int(load.Places[0])>=len(f.Places)||
        f.Places[load.Places[0]].Kind!=IRPlaceSymbol||f.Places[load.Places[0]].Symbol!=symbol||
        f.Places[load.Places[0]].Type!=p.Symbols[symbol].Type{return fail("actual checked formal load and stock argument")}
    capability:=&typedIRFocusedLocalFragment{program:p,bindings:b,function:f,root:root,formal:param,scalar:scalar,block:1,index:5,call:call}
    if !capability.matches(p,f,1,5,call){return fail("actual exact private fragment call owner")}
    // Profile is temporary in this private disposable program only.
    // It cannot grant ordinary startup or a partial prepared registry.
    p.StockProfile=profile
    defer func(){p.StockProfile=nil}()
    provider,err:=prepareTypedIRVarintProviderWithFocusedFragment(p,profile,capability)
    if err!=nil{return nil,err}
    if provider==nil||provider.program!=p||provider.profile==nil||len(provider.owners)!=1||
        len(provider.putIndexes)!=1||provider.putIndexes[f]==nil||len(provider.putIndexes[f].sites)!=1{
        return fail("same exact authenticated stock array operation")
    }
    if err=provider.recheckPutIndexes();err!=nil{return nil,err}
    capability.provider=provider
    emitter:=irRustEmitter{p:p,focusedLocalFragment:capability}
    raw,err:=emitter.function(f)
    if err!=nil{return nil,err}
    if !capability.rendered||len(raw)==0||len(raw)>64<<10||!strings.HasPrefix(raw,"pub fn "+emitter.unqualified(f.Symbol)+"("){
        return fail("complete bounded ordinary function renderer")
    }
    if err=provider.recheckPutIndexes();err!=nil{return nil,err}
    again,err:=typedIRArchiveDiagnosticSourceDeclarationFor(&typedIRLoader{c:p.Compiler},root.owner,root.file,root.raw,root.decl,root.owner.ImportPath)
    if err!=nil||again!=row||externalSHA(root.raw.raw)!=root.fileSHA{return fail("same final physical checked declaration")}
    return &typedIRFocusedLocalFragmentReceipt{Declaration:row,RustSymbol:emitter.unqualified(f.Symbol),Rust:raw,
        RustSHA256:externalSHA([]byte(raw)),StockFunction:"encoding/binary.PutUvarint",
        StockSignature:typedIRDiagnosticTypeDisplay(fn.Type()),StockCallSpan:call.Span,
        SourceCallSHA256:externalSHA(root.raw.raw[call.Span.Start:call.Span.End]),
        RuntimeMemorySHA256:externalSHA([]byte(genericMemoryRuntime))},nil
}

// This is built solely from the actual selected archive Go environment
// and original selected standard metadata already owned by the source
// graph. No import or initialization authority follows from the profile.
func typedIRFocusedLocalFragmentProfile(env typedIRGoEnvironment,rows map[string]typedIRSelectedListPackage)*typedIRStockProfile{
    row,ok:=rows["encoding/binary"]
    if !typedIRDependencyCapsuleProfile(env)||!ok||!row.Standard||!row.Goroot||row.ImportPath!="encoding/binary"{
        return nil
    }
    profile:= &typedIRStockProfile{GoRoot:env.GOROOT,GoVersion:env.GOVERSION,GoOS:env.GOOS,GoArch:env.GOARCH,
        GoFlags:env.GOFLAGS,GoAMD64:env.GOAMD64,GoExperiment:env.GOEXPERIMENT,
        packages:map[string]GoPackage{"encoding/binary":row.GoPackage},
        compiledGoFiles:map[string][]string{"encoding/binary":append([]string(nil),row.CompiledGoFiles...)}}
    // The private scalar stock path can also consume the ordinary,
    // independently authenticated bytes provider. Do not synthesize
    // package metadata for absent dependencies or require these rows
    // for the preexisting endian-only fragments.
    for _,name:=range []string{"bytes","internal/bytealg"}{
        if actual,ok:=rows[name];ok&&actual.Standard&&actual.Goroot&&actual.ImportPath==name{
            profile.packages[name]=actual.GoPackage
            profile.compiledGoFiles[name]=append([]string(nil),actual.CompiledGoFiles...)
        }
    }
    return profile
}

// A renderer refusal never replaces already verified private local IR.
// An explicit positive fragment remains bounded report text only.
func typedIRObserveFocusedLocalFragment(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    root *typedIRArchiveFocusDecl,profile *typedIRStockProfile,budget *typedIRArchiveFocusBudget)(out *typedIRArchiveLocalFragmentObservation){
    refusal:=func(reason string)*typedIRArchiveLocalFragmentObservation{
        return &typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:reason}
    }
    defer func(){if recover()!=nil{out=refusal("private focused local fragment renderer interrupted")}}()
    if profile==nil||budget==nil{return refusal("missing actual pinned stock fragment profile")}
    receipt,err:=emitTypedIRFocusedLocalFragment(p,b,f,root,profile)
    if err!=nil{return refusal(err.Error())}
    if receipt==nil{return refusal("missing actual private local fragment receipt")}
    if err=budget.spendReceipt(0,receipt.Rust,receipt.RustSymbol,receipt.RustSHA256,receipt.StockFunction,
        receipt.StockSignature,receipt.SourceCallSHA256,receipt.RuntimeMemorySHA256);err!=nil{return refusal(err.Error())}
    return &typedIRArchiveLocalFragmentObservation{Status:"fragment_rendered",Receipt:receipt}
}
