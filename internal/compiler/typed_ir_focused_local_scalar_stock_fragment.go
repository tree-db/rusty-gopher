package compiler

import (
    "bytes"
    "fmt"
    "go/types"
    "reflect"
    "regexp"
    "sort"
    "strings"
)

type typedIRFocusedLocalScalarStockFragmentReceipt struct {
    Schema string `json:"schema"`
    Status string `json:"status"`
    Root string `json:"root"`
    RustSymbol string `json:"rust_symbol"`
    Rust string `json:"rust_fragment"`
    RustSHA256 string `json:"rust_sha256"`
    TypesRust string `json:"rust_types"`
    TypesRustSHA256 string `json:"rust_types_sha256"`
    Params []typedIRFocusedMethodFragmentABI `json:"params"`
    Results []typedIRFocusedMethodFragmentABI `json:"results"`
    StockRecords []string `json:"stock_records"`
    StockSourceSHA256 map[string]string `json:"stock_source_sha256"`
    Physical typedIRArchiveLocalScalarStockReceipt `json:"physical"`
    RuntimeAssets []typedIRFocusedMethodFragmentAsset `json:"runtime_assets"`
    RuntimeSources []typedIRFocusedEndianReadRuntimeSource `json:"runtime_sources"`
    StartupAuthority bool `json:"startup_authority"`
    ApplicationAuthority bool `json:"application_authority"`
}
type typedIRFocusedLocalScalarStock struct{
    p *IRProgram
    b *typedIRInstanceBindings
    f *IRFunction
    physical *typedIRArchiveScalarStockPhysical
    lexical *typedIRBytesProvider
    rendered map[typedIRFocusedScalarStockSite]bool
}
func(c *typedIRFocusedLocalScalarStock) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    fail:=func(reason string)(string,bool,error){return "",true,irUnsupported(i.Span,"different exact private scalar stock site: %s",reason)}
    if c==nil{return "",false,nil}
    if c.p!=e.p||c.f!=e.fn||c.b==nil||c.b.Program!=e.p||c.physical==nil||c.lexical==nil||e.focusedScalarStock!=c||
        e.interfaces!=nil||e.p.Entry!=0||len(e.p.InitPackages)!=0{return fail("different actual private scalar frame")}
    key:=typedIRFocusedScalarStockSite{e.block,e.instructionIndex}
    known,endian:=c.physical.endian[key]
    if !endian{known,_=c.physical.lexical[key]}
    if indexed,ok:=c.physical.indexes[key];ok{
        if endian||known.Op!=IRInvalid||c.rendered[key]||i.Op!=IRLoad||
            !reflect.DeepEqual(i,indexed)||!reflect.DeepEqual(e.fn.Blocks[key.block].Instrs[key.index],indexed){return fail("different exact checked counted index read")}
        raw,handled,err:=e.memoryInstruction(i)
        if err!=nil{return "",true,err}
        if !handled||raw==""{return fail("ordinary memory instruction did not render checked read")}
        c.rendered[key]=true;return raw,true,nil
    }
    if view,ok:=c.physical.views[key];ok{
        if endian||known.Op!=IRInvalid||c.rendered[key]||i.Op!=IRSliceView||
            !reflect.DeepEqual(i,view)||!reflect.DeepEqual(e.fn.Blocks[key.block].Instrs[key.index],view){return fail("different exact checked affine view")}
        // The proof only authenticates its original safe source
        // bounds. The actual rendering is the ordinary slice view.
        raw,handled,err:=e.memoryInstruction(i)
        if err!=nil{return "",true,err}
        if !handled||raw==""{return fail("ordinary slice view did not render checked site")}
        c.rendered[key]=true;return raw,true,nil
    }
    if !endian&&known.Op==IRInvalid{
        if i.Op==IRSliceView{return fail("unproved affine byte view")}
        if i.Op==IRMethodRef{return fail("unproved sampled method")}
        if i.Op==IRLoad{for _,id:=range i.Places{
            if id==0||int(id)>=len(e.fn.Places){return fail("different actual load place")}
            pl:=e.fn.Places[id]
            if pl.Symbol==0||int(pl.Symbol)>=len(e.p.Symbols)||e.p.Symbols[pl.Symbol].Global||e.p.Symbols[pl.Symbol].External{return fail("unproved external load")}
        }}
        if i.Op==IRCall&&i.Callee==0{return fail("unproved direct stock call")}
        return "",false,nil
    }
    if c.rendered[key]||!reflect.DeepEqual(i,known)||!reflect.DeepEqual(e.fn.Blocks[key.block].Instrs[key.index],known){return fail("different exact checked physical instruction")}
    var raw string;var handled bool;var err error
    if endian{
        site,e2:=typedIREndianPlanSite(e.p,c.b,e.fn,i);if e2!=nil||site==nil{return fail("different exact canonical endian provider site")}
        raw,handled,err=e.standardEndianInstruction(i)
    }else{raw,handled,err=c.lexical.instruction(e,i)}
    if err!=nil{return "",true,err}
    if !handled||raw==""{return fail("existing ordinary provider did not render exact checked site")}
    c.rendered[key]=true;return raw,true,nil
}

func typedIRObserveFocusedLocalScalarStockFragment(l *typedIRLoader,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    source *typedIRArchiveFocusScalarStockSource,physical *typedIRArchiveScalarStockPhysical,profile *typedIRStockProfile,
    focus *typedIRArchiveDiagnosticFocusedCalls,checkStock func(*types.Package)bool,budget *typedIRArchiveFocusBudget)(out *typedIRArchiveLocalFragmentObservation){
    refuse:=func(reason string)*typedIRArchiveLocalFragmentObservation{return &typedIRArchiveLocalFragmentObservation{Status:"refused",Failure:reason}}
    defer func(){if recover()!=nil{out=refuse("independent private scalar stock renderer interrupted")}}()
    receipt,err:=typedIREmitFocusedLocalScalarStockFragment(l,p,b,f,source,physical,profile,focus,checkStock,budget)
    if err!=nil{return refuse(err.Error())}
    return &typedIRArchiveLocalFragmentObservation{Status:"fragment_rendered",ScalarStockReceipt:receipt}
}
func typedIREmitFocusedLocalScalarStockFragment(l *typedIRLoader,p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
    source *typedIRArchiveFocusScalarStockSource,physical *typedIRArchiveScalarStockPhysical,profile *typedIRStockProfile,
    focus *typedIRArchiveDiagnosticFocusedCalls,checkStock func(*types.Package)bool,budget *typedIRArchiveFocusBudget)(*typedIRFocusedLocalScalarStockFragmentReceipt,error){
    fail:=func(reason string)(*typedIRFocusedLocalScalarStockFragmentReceipt,error){return nil,fmt.Errorf("unproved private scalar stock Rust fragment: %s",reason)}
    if l==nil||p==nil||l.c!=p.Compiler||b==nil||b.Program!=p||b.Graph==nil||f==nil||source==nil||source.root==nil||physical==nil||
        physical.receipt==nil||physical.receipt.StartupAuthority||physical.receipt.EmissionAuthority||profile==nil||budget==nil||focus==nil||
        p.IntBits!=64||p.Entry!=0||len(p.InitPackages)!=0||len(p.Functions)!=1||p.Functions[0]!=f||len(p.Packages)!=2||len(p.Files)!=2||
        p.manualPlan!=nil||p.externalPlan!=nil||p.archiveSource!=nil||p.StockProfile!=nil||len(b.Graph.initOwners)!=0||len(b.Graph.closures)!=0||
        p.fileIDs[source.root.file]!=f.File||p.Files[f.File].AST!=source.root.file||!bytes.Equal(p.Files[f.File].Source,source.root.raw.raw){
        return fail("different disposable verified scalar frame")
    }
    if e:=verifyTypedIRFunction(p,f);e!=nil{return nil,e}
    fresh,e:=typedIRArchiveFocusScalarStockSourceFor(l,source.root,focus,source.signature,checkStock,budget)
    if e!=nil{return nil,e}
    if !reflect.DeepEqual(fresh,source){return fail("different exact independently rejoined scalar source")}
    exact,e:=fresh.checkedIR(p,b,f,budget);if e!=nil{return nil,e}
    if !reflect.DeepEqual(exact,physical){return fail("different exact independently rejoined physical stock sites")}
    endianInventory,endianSpec,e:=typedIRFocusedEndianAppendInventory(profile);if e!=nil{return nil,e}
    bytesSource,e:=authenticateTypedIRBytesSource(profile);if e!=nil{return nil,e}
    provider,e:=prepareTypedIRBytesProvider(p,bytesSource);if e!=nil{return nil,e}
    if provider==nil||provider.stock==nil||!provider.ownsStandardImport(source.root.owner.Type,provider.stock){return fail("missing actual canonical lexical source owner")}
    capability:=&typedIRFocusedLocalScalarStock{p:p,b:b,f:f,physical:exact,lexical:provider,rendered:map[typedIRFocusedScalarStockSite]bool{}}
    emitter:=irRustEmitter{p:p,focusedScalarStock:capability}
    // All runtime records are the exact checked, stateless stock
    // endian values. The input and result types are ordinary carriers.
    recordTypes:=map[IRTypeID]bool{}
    allowedTypes:=[]types.Type{source.signature}
    for _,row:=range source.calls{
        allowedTypes=append(allowedTypes,row.signature,row.fn.Type())
        if row.variable!=nil{allowedTypes=append(allowedTypes,row.variable.Type(),row.variable.Type().Underlying())}
    }
    for id:=range exact.globals{
        pl:=f.Places[id];shape,ok:=emitter.memoryShape(pl.Type)
        if !ok||shape.Kind!=IRTypeStruct||len(shape.Fields)!=0{return fail("different exact stock stateless record")}
        recordTypes[pl.Type]=true
    }
    byts:=types.NewSlice(types.Typ[types.Uint8])
    if len(p.Types)>256||len(recordTypes)==0||len(recordTypes)>2{return fail("different bounded actual stock scalar type roster")}
    for j,t:=range p.Types[1:]{
        if t.ID!=IRTypeID(j+1)||t.Go==nil{return fail("different actual checked scalar type")}
        if t.Go==types.Typ[types.Invalid]{
            if _,e:=typedIRFocusedMethodInvalidLenMetadata(p,f,source.root,t.ID);e!=nil{return nil,e};continue
        }
        if typedIRArchiveScalarStockType(t.Go)||types.Identical(t.Go,byts){continue}
        allowed:=false
        for _,want:=range allowedTypes{if types.Identical(t.Go,want){allowed=true;break}}
        if !allowed{return fail("unproved actual scalar concrete or stock metadata type")}
    }
    for _,v:=range f.Values[1:]{if sh,ok:=emitter.memoryShape(v.Type);ok&&sh.Kind==IRTypeStruct&&!recordTypes[v.Type]{return fail("unproved runtime value record")}}
    for _,pl:=range f.Places[1:]{if sh,ok:=emitter.memoryShape(pl.Type);ok&&sh.Kind==IRTypeStruct&&!recordTypes[pl.Type]{return fail("unproved runtime place record")}}
    ids:=[]IRTypeID{};for id:=range recordTypes{ids=append(ids,id)};sort.Slice(ids,func(i,j int)bool{return ids[i]<ids[j]})
    var typesRust strings.Builder
    recordNames:=[]string{}
    for _,id:=range ids{
        decl,handled,e:=emitter.memoryRecordDecl(id);if e!=nil{return nil,e};if !handled||decl==""{return fail("missing ordinary stateless stock record")}
        typesRust.WriteString(decl);typesRust.WriteByte('\n');recordNames=append(recordNames,emitter.memoryRecordName(id))
    }
    abi:=func(id IRSymbolID)(typedIRFocusedMethodFragmentABI,error){
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Type==0||int(p.Symbols[id].Type)>=len(p.Types){return typedIRFocusedMethodFragmentABI{},fmt.Errorf("different actual private scalar ABI")}
        typ:=p.Symbols[id].Type;goText,e:=budget.typeText(p.Types[typ].Go);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
        rt,e:=emitter.rustType(typ);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
        if e=budget.spendReceipt(0,goText,rt);e!=nil{return typedIRFocusedMethodFragmentABI{},e}
        return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rt},nil
    }
    params,results:=[]typedIRFocusedMethodFragmentABI{},[]typedIRFocusedMethodFragmentABI{}
    for _,id:=range f.Params{item,e:=abi(id);if e!=nil{return nil,e};params=append(params,item)}
    for _,id:=range f.Results{item,e:=abi(id);if e!=nil{return nil,e};results=append(results,item)}
    if len(params)!=source.signature.Params().Len()||len(results)!=1{return fail("different actual scalar ABI arity")}
    typeCount:=len(p.Types);raw,e:=emitter.function(f);if e!=nil{return nil,e}
    symbol:=emitter.unqualified(f.Symbol)
    if len(raw)==0||len(raw)>128<<10||len(typesRust.String())>16<<10||len(p.Types)!=typeCount||
        len(capability.rendered)!=len(exact.endian)+len(exact.lexical)+len(exact.views)+len(exact.indexes)||!strings.HasPrefix(raw,"pub fn "+symbol+"("){return fail("different complete emitted scalar stock body")}
    // The selector source and actual SDK hashes are rechecked after
    // emission. No ordinary startup or import grant is retained.
    again,specAgain,e:=typedIRFocusedEndianAppendInventory(profile);if e!=nil{return nil,e}
    if !endianInventory.same(again)||!reflect.DeepEqual(endianSpec,specAgain){return fail("different final canonical endian source inventory")}
    lexicalAgain,e:=authenticateTypedIRBytesSource(profile);if e!=nil{return nil,e}
    if !reflect.DeepEqual(lexicalAgain,bytesSource){return fail("different final actual lexical source inventory")}
    if e=typedIRFocusedRootCutFinalDeclaration(l,source.root,budget);e!=nil{return nil,e}
    assets:=[]typedIRFocusedMethodFragmentAsset{}
    runtimeSources:=[]typedIRFocusedEndianReadRuntimeSource{}
    needed:=map[string]bool{}
    for _,match:=range regexp.MustCompile(`crate::([a-zA-Z_][a-zA-Z0-9_]*)::`).FindAllStringSubmatch(raw+typesRust.String(),-1){
        switch match[1]{case "go_memory_types":case "go_memory","go_callable","typed_ir_runtime":needed[match[1]]=true
        default:return fail("unproved private scalar Rust runtime module")}
    }
    if !needed["go_memory"]||!needed["go_callable"]{return fail("missing existing actual slice/callable runtime")}
    asset:=func(path string,raw []byte)error{
        digest:=externalSHA(raw);if e:=budget.spendReceipt(1,path,digest,string(raw));e!=nil{return e}
        assets=append(assets,typedIRFocusedMethodFragmentAsset{Path:path,SHA256:digest})
        runtimeSources=append(runtimeSources,typedIRFocusedEndianReadRuntimeSource{Path:path,SHA256:digest,Source:string(raw)});return nil
    }
    if e=asset("go_memory.rs",[]byte(genericMemoryRuntime));e!=nil{return nil,e}
    if e=asset("go_callable.rs",typedIRCallableRuntime());e!=nil{return nil,e}
    if needed["typed_ir_runtime"]{if e=asset("typed_ir_runtime.rs",[]byte(typedIRRustRuntime));e!=nil{return nil,e}}
    module:=typesRust.String()
    if e=budget.spendReceipt(len(recordNames),raw,module);e!=nil{return nil,e}
    return &typedIRFocusedLocalScalarStockFragmentReceipt{Schema:"go2rust-focused-local-scalar-stock-rust-fragment/v1",Status:"fragment_rendered",
        Root:source.root.row.ID,RustSymbol:symbol,Rust:raw,RustSHA256:externalSHA([]byte(raw)),TypesRust:module,TypesRustSHA256:externalSHA([]byte(module)),
        Params:params,Results:results,StockRecords:recordNames,StockSourceSHA256:endianSpec.sources,Physical:*exact.receipt,RuntimeAssets:assets,RuntimeSources:runtimeSources},nil
}
