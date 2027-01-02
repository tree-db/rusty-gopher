package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

// The pinned non-generic sort.Ints, sort.Strings, and sort.Float64s wrappers
// call the canonical ordered slices.Sort. Startup is a separate receipt: the
// selected dependency closure may introduce only the existing modeled
// iter allocation plus inert selected declarations outside the ordinary
// mandatory runtime closure. No other sort operation is authorized.
func typedIRStockSortIntsSpecs() []typedIRStockInventorySpec {
    return []typedIRStockInventorySpec{
{path:"cmp",name:"cmp",selected:[]string{"cmp.go"},sources:map[string]string{"cmp.go":"9d8e18366a1a20d2a1981b7f6a0fe53362e801d9ca20eeee56d65536124dd91b"}},
{path:"internal/reflectlite",name:"reflectlite",selected:[]string{"swapper.go","type.go","value.go"},sources:map[string]string{"swapper.go":"9e94a5d672db8bf6e0b3a4dba575e0345e069a0d2fefafc7c98ac9a93e126f64","type.go":"5ce048cf76070f0c0734694bc5c15e96886bd44f726c32f5f72ca33a1c5f94dd","value.go":"37526f8c1c775bf455060cd93c6cfcc2518ba0de38f63d78cdd1def75b597212"}},
{path:"internal/unsafeheader",name:"unsafeheader",selected:[]string{"unsafeheader.go"},sources:map[string]string{"unsafeheader.go":"aeb2bf9d6c18b361ef4d2830dd63675960268432a4c5dd6131a374d654094da4"}},
{path:"iter",name:"iter",selected:[]string{"iter.go"},sources:map[string]string{"iter.go":"ae73fb7933353c001ce3f85095ce248848a724e24490444918b467f725082019"}},
{path:"slices",name:"slices",selected:[]string{"iter.go","slices.go","sort.go","zsortanyfunc.go","zsortordered.go"},sources:map[string]string{"iter.go":"986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc","slices.go":"8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf","sort.go":"e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df","zsortanyfunc.go":"50398783e085ac9cc1d7c6249ebe75a5cc4425dcdc6a4cc448ea6e7179126492","zsortordered.go":"f6d8d5df558075ca8299a89f9b5beda3ca7d1ddc7858dc2e52eee44e4dfdd7a9"}},
{path:"sort",name:"sort",selected:[]string{"search.go","slice.go","sort.go","zsortfunc.go","zsortinterface.go"},sources:map[string]string{"search.go":"78418580ae0329bd5e5b33e91223f62c42010a3d16c17f37ff953ac094611686","slice.go":"842b1095d5a97a239e0d88726de1e7a7bbcf5bb7417e2d6a4dd7706dd6645ae9","sort.go":"100e49103d23dd6b8335a50b17ae6e9db2b056cb1217d964dcf58852c3c6f8a1","zsortfunc.go":"35cdbcbc3a63372e12eebc815c249adfd420e9d783a99b0405998a7ccb00ac1a","zsortinterface.go":"8978a49cc4174b0c35a84a2ddf73175d41254eb340ebeda29f21d3e546088a3b","gen_sort_variants.go":"0c2986c0c298521ccace8efceb71d6d3703f58b1b2aaefea1c335b87054dc207"}},
    }
}

func typedIRStockSortIntsRuntimePaths() []string {
    return []string{"internal/abi","internal/asan","internal/bytealg","internal/byteorder","internal/chacha8rand","internal/coverage/rtcov","internal/cpu","internal/goarch","internal/godebugs","internal/goexperiment","internal/goos","internal/msan","internal/profilerecord","internal/race","internal/runtime/atomic","internal/runtime/cgroup","internal/runtime/exithook","internal/runtime/gc","internal/runtime/gc/scan","internal/runtime/maps","internal/runtime/math","internal/runtime/pprof/label","internal/runtime/sys","internal/runtime/syscall/linux","internal/strconv","internal/stringslite","internal/trace/tracev2","math/bits","runtime","unsafe"}
}
func typedIRStockSortIntsClosure(profile *typedIRStockProfile,root string)(map[string]bool,error){
    found,active:=map[string]bool{},map[string]bool{}
    var visit func(string)error
    visit=func(path string)error{
        if active[path]{return fmt.Errorf("cyclic actual stock sort dependency")}
        if found[path]{return nil}
        if len(found)>=64{return fmt.Errorf("stock sort dependency closure exceeds exact ordinary scope")}
        found[path]=true
        if path=="unsafe"{return nil}
        pkg,ok:=profile.packages[path]
        if !ok||!pkg.Standard||!pkg.Goroot||pkg.ImportPath!=path||pkg.ForTest!=""||pkg.Export==""{
            return fmt.Errorf("missing actual selected stock sort dependency %s",path)
        }
        active[path]=true
        for _,dep:=range pkg.Imports{
            if mapped:=pkg.ImportMap[dep];mapped!=""&&mapped!=dep{return fmt.Errorf("different actual stock sort import mapping")}
            if err:=visit(dep);err!=nil{return err}
        }
        delete(active,path)
        return nil
    }
    return found,visit(root)
}

func typedIRStockSortIntsField(name string, f *ast.Field)bool{
    if f==nil||len(f.Names)!=1||f.Tag!=nil||f.Names[0].Name!=name{return false}
    ident,ok:=f.Type.(*ast.Ident)
    want:="bool";if name=="x"{want="any"}
    return ok&&ident.Name==want
}
func typedIRStockSortIntsWrapper(d *ast.FuncDecl)bool{return typedIRStockSortOrderedWrapper(d,types.Int)}
func typedIRStockSortOrderedWrapper(d *ast.FuncDecl,kind types.BasicKind)bool{
    if kind!=types.Int&&kind!=types.String&&kind!=types.Float64{return false}
    if d==nil||d.Recv!=nil||d.Type==nil||d.Type.TypeParams!=nil||
        d.Type.Params==nil||len(d.Type.Params.List)!=1||
        d.Type.Results!=nil&&len(d.Type.Results.List)!=0||d.Body==nil||len(d.Body.List)!=1{return false}
    param:=d.Type.Params.List[0]
    if len(param.Names)!=1||param.Names[0].Name!="x"{return false}
    slice,ok:=param.Type.(*ast.ArrayType);if !ok||slice.Len!=nil{return false}
    elem,ok:=slice.Elt.(*ast.Ident);if !ok||elem==nil||elem.Name!=types.Typ[kind].Name(){return false}
    stmt,ok:=d.Body.List[0].(*ast.ExprStmt);if !ok{return false}
    call,ok:=stmt.X.(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)!=1{return false}
    sel,ok:=call.Fun.(*ast.SelectorExpr);if !ok||sel.Sel.Name!="Sort"{return false}
    pkg,ok:=sel.X.(*ast.Ident);if !ok||pkg.Name!="slices"{return false}
    arg,ok:=call.Args[0].(*ast.Ident);return ok&&arg.Name=="x"
}

// Physical source and selected imports are authenticated, including the
// ignored generator. Only a private, zero-only reflectlite annotation is
// omitted. The selected typed sort.Slice route lowers only the checked
// slice descriptor and generated inline callback, never general reflection
// or unsafe calls. The real iter action is
// independently owned by the preexisting prepared startup transaction.
func typedIRStockSortIntsStartup(s *preparedTypedIRStock)([]*typedIRStockInventoryReceipt,error){
    if s==nil||s.profile==nil||s.program==nil||s.iterStartup==nil||
        s.profile.GoAMD64!="v1"||s.profile.GoFlags!=""||s.profile.GoExperiment!=""{
        return nil,fmt.Errorf("stock sort.Ints lacks its exact ordinary target and iter startup")
    }
    if _,err:=typedIRPrivateInitRuntimeBaselineFacts(s.profile);err!=nil{return nil,err}
    baseline,err:=typedIRStockSortIntsClosure(s.profile,"runtime");if err!=nil{return nil,err}
    expected:=typedIRStockSortIntsRuntimePaths()
    if len(baseline)!=len(expected){return nil,fmt.Errorf("different actual ordinary runtime dependency closure")}
    for _,path:=range expected{if !baseline[path]{return nil,fmt.Errorf("different baseline runtime dependency %s",path)}}
    full,err:=typedIRStockSortIntsClosure(s.profile,"sort");if err!=nil{return nil,err}
    specs:=typedIRStockSortIntsSpecs()
    for path:=range baseline{delete(full,path)}
    if len(full)!=len(specs){return nil,fmt.Errorf("different actual stock sort initialization delta")}
    imports:=map[string][]string{
        "cmp":nil,"internal/reflectlite":{"internal/abi","internal/goarch","internal/unsafeheader","runtime","unsafe"},
        "internal/unsafeheader":{"unsafe"},"iter":{"internal/race","runtime","unsafe"},
        "slices":{"cmp","iter","math/bits","unsafe"},"sort":{"internal/reflectlite","math/bits","slices"},
    }
    var receipts []*typedIRStockInventoryReceipt
    wrappers,dummy,search,interfaceSort,sliceSort:=map[types.BasicKind]int{},0,0,0,0
    for _,spec:=range specs{
        if !full[spec.path]||!typedIRStockInventorySameSet(s.profile.packages[spec.path].Imports,imports[spec.path]){
            return nil,fmt.Errorf("different exact stock sort startup member %s",spec.path)
        }
        var commentAssembly map[string]string
        if spec.path=="internal/reflectlite"{
            // The selected physical source contains only ordinary
            // comments. It triggers the Go build mode, but supplies no
            // instruction, symbol, directive or initializer.
            commentAssembly=map[string]string{"asm.s":"f92c821a60f978ed528d1bfe5846212b5047eba1628f7735abcd95e9f444e9e5"}
        }
        receipt,err:=authenticateTypedIRStockInventoryWithCommentAssembly(s.profile,spec,commentAssembly);if err!=nil{return nil,err}
        receipts=append(receipts,receipt)
        _,files,err:=typedIRPrivateInitParseSelected(s.profile,spec,receipt);if err!=nil{return nil,err}
        if spec.path=="iter"{continue} // same existing separately sealed action
        for _,file:=range files{
            for _,group:=range file.Comments{
                for _,comment:=range group.List{
                    text:=comment.Text
                    if len(text)<5||text[:5]!="//go:"{continue}
                    if (spec.path=="sort"&&text=="//go:generate go run gen_sort_variants.go")||
                        (spec.path=="slices"&&text=="//go:generate go run $GOROOT/src/sort/gen_sort_variants.go -generic")||
                        (spec.path=="internal/reflectlite"&&text=="//go:noescape"){continue}
                    return nil,fmt.Errorf("unmodeled selected stock sort directive")
                }
            }
            for _,decl:=range file.Decls{
                switch d:=decl.(type){
                case *ast.GenDecl:
                    if d.Tok!=token.VAR{continue}
                    if spec.path!="internal/reflectlite"||len(d.Specs)!=1{return nil,fmt.Errorf("unmodeled selected stock sort variable")}
                    v,ok:=d.Specs[0].(*ast.ValueSpec)
                    if !ok||len(v.Names)!=1||v.Names[0].Name!="dummy"||len(v.Values)!=0{return nil,fmt.Errorf("different private reflectlite zero-only variable")}
                    shape,ok:=v.Type.(*ast.StructType)
                    if !ok||shape.Fields==nil||len(shape.Fields.List)!=2||
                        !typedIRStockSortIntsField("b",shape.Fields.List[0])||!typedIRStockSortIntsField("x",shape.Fields.List[1]){
                        return nil,fmt.Errorf("different private reflectlite annotation shape")
                    }
                    dummy++
                case *ast.FuncDecl:
                    if d.Recv==nil&&d.Name.Name=="init"{return nil,fmt.Errorf("unmodeled selected stock sort initializer")}
                    if d.Body==nil&&spec.path!="internal/reflectlite"{return nil,fmt.Errorf("unmodeled selected stock sort bodyless declaration")}
                    if spec.path=="sort"&&d.Recv==nil{
                        // search.go is already authenticated by the exact selected
                        // stock source inventory; count its real canonical body.
                        if d.Name.Name=="Search" { if d.Body==nil{return nil,fmt.Errorf("missing canonical sort.Search body")};search++ }
                        if d.Name.Name=="Sort" { if d.Body==nil{return nil,fmt.Errorf("missing canonical sort.Sort body")};interfaceSort++ }
                        if d.Name.Name=="Slice" { if d.Body==nil{return nil,fmt.Errorf("missing canonical sort.Slice body")};sliceSort++ }
                        kind:=types.Invalid
                        switch d.Name.Name{case "Ints":kind=types.Int;case "Strings":kind=types.String;case "Float64s":kind=types.Float64}
                        if kind!=types.Invalid{
                            if !typedIRStockSortOrderedWrapper(d,kind){return nil,fmt.Errorf("different pinned canonical sort ordered wrapper")}
                            wrappers[kind]++
                        }
                    }
                default:return nil,fmt.Errorf("unmodeled selected stock sort declaration")
                }
            }
        }
    }
    if len(wrappers)!=3||wrappers[types.Int]!=1||wrappers[types.String]!=1||wrappers[types.Float64]!=1||dummy!=1||search!=1||interfaceSort!=1||sliceSort!=1{return nil,fmt.Errorf("different exact selected sort wrapper/annotation count")}
    // The pinned generic Sort body and independently instantiated []int,
    // []string, and []float64 ABIs are the same canonical implementation.
    slices,err:=s.owner.actualStockPackage("slices");if err!=nil{return nil,err}
    if slices==nil||!slices.Complete(){
        if s.program.Compiler==nil||s.program.Compiler.ext==nil{return nil,fmt.Errorf("missing checked transitive slices export importer")}
        actual,err:=s.program.Compiler.ext.Import("slices");if err!=nil{return nil,err}
        if slices!=nil&&actual!=slices{return nil,fmt.Errorf("different actual transitive stock slices identity")}
        slices=actual
    }
    if slices==nil||slices.Path()!="slices"||!slices.Complete()||s.program.packageIDs[slices]!=0{return nil,fmt.Errorf("missing actual canonical transitive slices export")}
    fn,ok:=slices.Scope().Lookup("Sort").(*types.Func)
    if !ok||fn.Origin()!=fn||fn.Pkg()!=slices{return nil,fmt.Errorf("different actual canonical slices.Sort declaration")}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()!=nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=2{return nil,fmt.Errorf("different actual generic slices.Sort signature")}
    for _,kind:=range []types.BasicKind{types.Int,types.String,types.Float64}{
        scalar:=types.Typ[kind]
        inst,err:=types.Instantiate(types.NewContext(),sig,[]types.Type{types.NewSlice(scalar),scalar},true)
        if err!=nil||!typedIRStockSortOrderedSignature(inst,kind){return nil,fmt.Errorf("different actual generic slices.Sort ordered instantiation: %v",err)}
    }
    return receipts,nil
}

func typedIRStockSortPresent(t types.Type)bool{
    if t==nil{return false}
    v:=reflect.ValueOf(t)
    return v.Kind()==reflect.Ptr&&!v.IsNil()
}
func typedIRStockSortIntsSignature(t types.Type)bool{return typedIRStockSortOrderedSignature(t,types.Int)}
func typedIRStockSortOrderedSignature(t types.Type,kind types.BasicKind)bool{
    sig,ok:=t.(*types.Signature)
    return (kind==types.Int||kind==types.String||kind==types.Float64)&&ok&&sig!=nil&&sig.Recv()==nil&&!sig.Variadic()&&
        typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0&&sig.Params().Len()==1&&sig.Results().Len()==0&&
        typedIRStockSortPresent(sig.Params().At(0).Type())&&types.Identical(sig.Params().At(0).Type(),types.NewSlice(types.Typ[kind]))
}
type typedIRStockSortIntsProvider struct{
    stock *preparedTypedIRStock
    dormant *typedIRDormantSortEffects // startup-only: never a callable origin
    origin *types.Func
    owners map[*types.Package]bool
    receipts []*typedIRStockInventoryReceipt
    sites map[*IRFunction][]*typedIRCheckedExternalFunctionSite
    operands map[*IRFunction][]typedIRStockSortOperandReceipt
    references map[*IRFunction][]*typedIRExternalCallableValueFormation
    searchOrigin *types.Func
    searchSites map[*IRFunction][]typedIRStockSearchReceipt
    interfaceOrigin *types.Func
    interfaceSites map[*IRFunction][]typedIRStockSortInterfaceReceipt
    sliceOrigin *types.Func
    sliceSites map[*IRFunction][]typedIRStockSortSliceReceipt
}

// A direct identifier's original checked variable and sampled physical symbol
// must survive final validation independently of the mutable source and IR.
// Contextual nil is separately sealed; legacy nonidentifier Ints stays outside
// this identifier-specific receipt.
type typedIRStockSortOperandReceipt struct {
    identifier *ast.Ident
    object types.Object
    slot IRSymbolID
}

// Only call this after checkSite has proved the current operand's dominating
// physical load (or contextual nil), lexical identity and descriptor ABI.
func typedIRStockSortCheckedOperandReceipt(p *IRProgram,f *IRFunction,site *typedIRCheckedExternalFunctionSite)(typedIRStockSortOperandReceipt,error){
    var seal typedIRStockSortOperandReceipt
    id,ok:=ast.Unparen(site.expression.Args[0]).(*ast.Ident)
    if !ok{return seal,nil}
    obj:=site.source.Info.Uses[id]
    seal.identifier,seal.object=id,obj
    if obj==types.Universe.Lookup("nil"){return seal,nil}
    variable,ok:=obj.(*types.Var)
    if !ok||variable==nil||variable.Pkg()==nil{return seal,fmt.Errorf("missing checked sort operand owner")}
    seal.slot=site.bindings.locals[f.Instance][variable]
    if variable.Parent()==variable.Pkg().Scope(){seal.slot=p.symbolIDs[variable]}
    if seal.slot==0||int(seal.slot)>=len(p.Symbols)||p.Symbols[seal.slot].Object!=variable{return seal,fmt.Errorf("missing checked sort operand physical symbol")}
    return seal,nil
}
func(q *typedIRStockSortIntsProvider) symbol(id IRSymbolID)types.Object{
    if q==nil||q.stock==nil||id==0||int(id)>=len(q.stock.program.Symbols){return nil}
    return q.stock.program.Symbols[id].Object
}
// The legacy Ints origin remains the exact package anchor for the
// old Ints-only terminal composition. Additional operations are freshly
// authenticated in that same actual package; no new provider field or
// cached source authority is introduced.
func(q *typedIRStockSortIntsProvider) operation(obj types.Object)(*types.Func,types.BasicKind){
    fn,ok:=obj.(*types.Func)
    if q==nil||q.origin==nil||!ok||fn==nil{return nil,types.Invalid}
    dep:=q.origin.Pkg()
    if dep==nil||fn.Pkg()!=dep||fn.Origin()!=fn||fn.Parent()!=dep.Scope(){return nil,types.Invalid}
    kind:=types.Invalid
    switch fn.Name(){case "Ints":if fn==q.origin{kind=types.Int}
    case "Strings":kind=types.String;case "Float64s":kind=types.Float64}
    if kind==types.Invalid||dep.Scope().Lookup(fn.Name())!=fn||!typedIRStockSortOrderedSignature(fn.Type(),kind){return nil,types.Invalid}
    return fn,kind
}
func typedIRStockSortLiveBinding(source *Package,id *ast.Ident,obj types.Object)bool{
    return typedIRExternalCallableLexicalBinding(source,id,obj)
}
func(q *typedIRStockSortIntsProvider) checkReference(f *IRFunction,block IRBlockID,index int)(*typedIRExternalCallableValueFormation,error){
    if q==nil||q.stock==nil||q.stock.program==nil||q.stock.bindings==nil||f==nil||
        block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){
        return nil,fmt.Errorf("missing actual ordinary stock sort reference")
    }
    i:=f.Blocks[block].Instrs[index]
    origin,kind:=q.operation(q.symbol(i.Symbol))
    if origin==nil||i.Op!=IRFuncRef{return nil,irUnsupported(i.Span,"different actual retained stock ordered sort origin")}
    site,err:=typedIRCheckedExternalCallableValueFormation(q.stock.bindings,f,block,index,origin)
    if err!=nil{return nil,err}
    ref:=site.reference
    if !typedIRStockSortOrderedSignature(ref.signature,kind)||len(ref.params)!=1||len(ref.results)!=0{
        return nil,irUnsupported(i.Span,"different retained stock ordered sort ABI")
    }
    return site,nil
}
func(q *typedIRStockSortIntsProvider) checkSite(f *IRFunction,block IRBlockID,index int)(*typedIRCheckedExternalFunctionSite,error){
    if q==nil||q.stock==nil||q.stock.program==nil||q.stock.bindings==nil||q.stock.bindings.Graph==nil||
        f==nil||block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){
        return nil,fmt.Errorf("missing actual ordinary stock sort site")}
    i:=f.Blocks[block].Instrs[index]
    origin,kind:=q.operation(q.symbol(i.Symbol))
    if origin==nil{return nil,irUnsupported(i.Span,"different actual direct stock ordered sort origin")}
    // Reject copied missing or typed-nil physical callable/slot types
    // before entering the shared exact dependency receipt.
    p:=q.stock.program
    for _,tid:=range []IRTypeID{i.Type,p.Symbols[i.Symbol].Type}{
        if tid==0||int(tid)>=len(p.Types)||!typedIRStockSortPresent(p.Types[tid].Go){return nil,irUnsupported(i.Span,"different current physical stock sort callable type")}
        row:=p.Types[tid]
        for _,valueType:=range append(append([]IRTypeID(nil),row.Params...),row.Results...){
            if valueType==0||int(valueType)>=len(p.Types)||!typedIRStockSortPresent(p.Types[valueType].Go){return nil,irUnsupported(i.Span,"different current physical stock sort parameter type")}
        }
    }
    // The direct dependency receipt authenticates the exact external
    // instance, canonical callable, source call and physical inputs.
    site,err:=typedIRCheckedDirectDependencyFunctionCall(q.stock.bindings,f,block,index,origin)
    if err!=nil{return nil,err}
    if !typedIRStockSortOrderedSignature(site.signature,kind)||len(site.expression.Args)!=1||len(site.params)!=1{
        return nil,irUnsupported(i.Span,"different checked direct sort ordered source or signature")
    }
    switch fun:=ast.Unparen(site.expression.Fun).(type){
    case *ast.Ident:
        if !typedIRStockSortLiveBinding(site.source,fun,origin){return nil,irUnsupported(i.Span,"different checked sort lexical callee")}
    case *ast.SelectorExpr:
        ident,_:=ast.Unparen(fun.X).(*ast.Ident)
        if ident==nil||fun.Sel==nil||fun.Sel.Name!=origin.Name()||site.source.Info.Uses[fun.Sel]!=origin{return nil,irUnsupported(i.Span,"different checked sort lexical selector")}
        qualified,_:=site.source.Info.Uses[ident].(*types.PkgName)
        if qualified==nil||qualified.Imported()!=origin.Pkg()||!typedIRStockSortLiveBinding(site.source,ident,qualified){return nil,irUnsupported(i.Span,"different checked sort lexical package")}
    default:return nil,irUnsupported(i.Span,"different checked sort lexical callable")}
    // Strings and Float64s admission takes a lexical slice identifier
    // (including exact contextual nil). The existing Ints expression
    // route is untouched; a nonidentifier argument needs its
    // own source/physical operand proof rather than span alone.
    if kind==types.String||kind==types.Float64{
        if id,ok:=ast.Unparen(site.expression.Args[0]).(*ast.Ident);!ok||id==nil{
            return nil,irUnsupported(i.Span,fmt.Sprintf("stock sort.%s requires a checked direct slice identifier",origin.Name()))
        }
    }
    sourceType:=site.source.Info.TypeOf(site.expression.Args[0])
    if !typedIRStockSortPresent(sourceType){return nil,irUnsupported(i.Span,"missing current checked sort argument")}
    actual,err:=q.stock.bindings.Graph.ActualType(f.Instance,sourceType)
    if err!=nil||!typedIRStockSortPresent(actual)||!types.AssignableTo(actual,site.signature.Params().At(0).Type()){
        return nil,irUnsupported(i.Span,"different checked sort ordered actual argument type")
    }
    // The actual argument descriptor may be the original source
    // sample, canonical contextual nil, or a checked one-input
    // assignment conversion from a named slice to the actual ordered []T.
    if !typedIRStockSortIntsSample(q.stock.program,f,site,actual){
        return nil,irUnsupported(i.Span,"different checked sort ordered sampled descriptor source")
    }
    c:=typedIRSlicesSortCall{params:[2]IRTypeID{site.params[0]},scalarSort:true,basic:kind}
    if err:=typedIRSlicesScalarSortSite(q.stock.program,f,i,c);err!=nil{return nil,err}
    return site,nil
}
// Each selected logical argument has one real dominating physical
// producer. Keep the actual source descriptor separate from an implicit
// assignment conversion: the lowerer attributes that conversion to the
// whole call, while contextual nil is emitted at its original argument.
func typedIRStockSortIntsSample(p *IRProgram,f *IRFunction,site *typedIRCheckedExternalFunctionSite,actual types.Type)bool{
    if p==nil||f==nil||site==nil||site.expression==nil||site.source==nil||site.source.Info==nil||site.source.Type==nil||
        site.signature==nil||site.signature.Params().Len()!=1||len(site.expression.Args)!=1||len(site.params)!=1||
        len(site.instruction.Inputs)!=1||!typedIRStockSortPresent(actual){return false}
    raw:=site.expression.Args[0]
    expr:=ast.Unparen(raw)
    target:=site.signature.Params().At(0).Type()
    id:=site.instruction.Inputs[0]
    callAt:=typedIRStaticCallablePosition{site.block,site.index}
    producer:=func(v IRValueID)(IRInstr,typedIRStaticCallablePosition,bool){
        var found IRInstr
        var at typedIRStaticCallablePosition
        count:=0
        if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return found,at,false}
        for j:=1;j<len(f.Blocks);j++{
            b:=f.Blocks[j]
            if b.ID!=IRBlockID(j){return found,at,false}
            for k,row:=range b.Instrs{
                for _,result:=range row.Results{
                    if result==v{count++;found=row;at=typedIRStaticCallablePosition{b.ID,k}}
                }
            }
        }
        return found,at,count==1&&found.Span==f.Values[v].Span
    }
    op,at,ok:=producer(id)
    if !ok||f.Values[id].Type!=site.params[0]||!typedIRStaticCallableDominates(f,at,callAt){return false}
    if literal,ok:=expr.(*ast.Ident);ok&&site.source.Info.Uses[literal]==types.Universe.Lookup("nil"){
        tv,known:=site.source.Info.Types[literal]
        if !known||!tv.IsNil()||!typedIRStockSortLiveBinding(site.source,literal,types.Universe.Lookup("nil")){return false}
        return reflect.DeepEqual(op,IRInstr{Op:IRZero,Type:site.params[0],Span:p.SpanNode(raw),Results:[]IRValueID{id}})
    }
    // Identifier arguments are physical reads of checked source variables,
    // not merely values with a matching span. In the named assignment
    // conversion case the original read, rather than the conversion
    // result, has this source-variable identity.
    checkedIdentifier:=func(v IRValueID,load IRInstr)bool{
        ident,isIdent:=expr.(*ast.Ident)
        if !isIdent{return true}
        if site.source==nil||site.source.Info==nil||site.bindings==nil||site.bindings.Graph==nil{return false}
        variable,ok:=site.source.Info.Uses[ident].(*types.Var)
        if !ok||variable==nil||variable.Pkg()==nil||!typedIRStockSortLiveBinding(site.source,ident,variable)||!typedIRStockSortPresent(variable.Type()){return false}
        concrete,err:=site.bindings.Graph.ActualType(f.Instance,variable.Type())
        if err!=nil||!typedIRStockSortPresent(concrete)||!types.Identical(concrete,actual){return false}
        if v==0||int(v)>=len(f.Values)||len(load.Places)!=1{return false}
        typ:=f.Values[v].Type
        physical,err:=irInterfaceValueType(p,f,v)
        if err!=nil||!typedIRStockSortPresent(physical)||!types.Identical(physical,concrete){return false}
        pid:=load.Places[0]
        if !reflect.DeepEqual(load,IRInstr{Op:IRLoad,Type:typ,Span:p.SpanNode(ident),Results:[]IRValueID{v},Places:[]IRPlaceID{pid}})||
            pid==0||int(pid)>=len(f.Places){return false}
        global:=variable.Parent()==variable.Pkg().Scope()
        slot:=site.bindings.locals[f.Instance][variable]
        owner:=f.Package
        if global{slot=p.symbolIDs[variable];owner=p.packageIDs[variable.Pkg()]}else if variable.Pkg()!=site.source.Type{return false}
        if slot==0||int(slot)>=len(p.Symbols)||owner==0{return false}
        symbol,place:=p.Symbols[slot],f.Places[pid]
        return symbol.ID==slot&&symbol.Object==variable&&symbol.Kind==IRSymbolVar&&symbol.Package==owner&&
            !symbol.External&&symbol.Global==global&&symbol.Type==typ&&place.ID==pid&&
            place.Kind==IRPlaceSymbol&&place.Symbol==slot&&place.Type==typ&&place.Parent==0&&
            place.Base==0&&place.Index==0&&len(place.Field)==0&&place.Span==p.SpanNode(ident)
    }
    if types.Identical(actual,target){return f.Values[id].Span==p.SpanNode(expr)&&checkedIdentifier(id,op)}
    // A named slice can be assigned to the unnamed parameter only when
    // their underlying slice types are identical. No unrelated
    // conversion, interface box or generic conversion rule is granted.
    named,ok:=types.Unalias(actual).(*types.Named)
    if !ok||named==nil||!typedIRStockSortPresent(named.Underlying())||!types.Identical(named.Underlying(),target)||!types.AssignableTo(actual,target)||
        op.Op!=IRConvert||len(op.Inputs)!=1{return false}
    src:=op.Inputs[0]
    if !reflect.DeepEqual(op,IRInstr{Op:IRConvert,Type:site.params[0],Span:site.instruction.Span,Inputs:[]IRValueID{src},Results:[]IRValueID{id}}){return false}
    input,inputAt,ok:=producer(src)
    if !ok||input.Span!=p.SpanNode(expr)||!typedIRStaticCallableDominates(f,inputAt,at){return false}
    sourceType,err:=irInterfaceValueType(p,f,src)
    return err==nil&&typedIRStockSortPresent(sourceType)&&types.Identical(sourceType,actual)&&checkedIdentifier(src,input)
}

func prepareTypedIRStockSortInts(s *preparedTypedIRStock)(*typedIRStockSortIntsProvider,error){return prepareTypedIRStockSortIntsWithDemand(s,true)}
func prepareTypedIRStockSortIntsWithDemand(s *preparedTypedIRStock,nominate bool)(*typedIRStockSortIntsProvider,error){
    q:=&typedIRStockSortIntsProvider{stock:s,owners:map[*types.Package]bool{},sites:map[*IRFunction][]*typedIRCheckedExternalFunctionSite{},operands:map[*IRFunction][]typedIRStockSortOperandReceipt{},references:map[*IRFunction][]*typedIRExternalCallableValueFormation{},searchSites:map[*IRFunction][]typedIRStockSearchReceipt{},interfaceSites:map[*IRFunction][]typedIRStockSortInterfaceReceipt{},sliceSites:map[*IRFunction][]typedIRStockSortSliceReceipt{}}
    p:=s.program
    if !p.StockPaths["sort"]{return q,nil}
    imported:=map[*types.Package]bool{}
    var dep *types.Package
    for _,pkg:=range p.Packages[1:]{
        if pkg.Source==nil||pkg.Source.Type==nil||pkg.Source.Info==nil{return nil,fmt.Errorf("missing actual sort caller source")}
        for _,im:=range pkg.Source.Type.Imports(){
            if im.Path()!="sort"||p.packageIDs[im]!=0{continue}
            if dep!=nil&&im!=dep{return nil,fmt.Errorf("different actual canonical sort import")}
            dep=im;imported[pkg.Source.Type]=true
        }
    }
    if dep==nil{return q,nil}
    // A separate authenticated archived dormant import startup tier.
    // No ordinary sort operation is admitted through this branch.
    if p.archiveSource!=nil{
        if !typedIRDormantSortArchiveProfile(s){return nil,fmt.Errorf("stock sort.Ints requires ordinary checked 64-bit command")}
        var err error
        q.dormant,err=prepareTypedIRDormantSortEffects(s,dep,imported)
        if err!=nil{return nil,err}
        if q.dormant==nil{return nil,fmt.Errorf("missing retained archived dormant sort startup proof")}
        return q,nil
    }
    if !typedIRMathPureOrdinaryCommand(p,s.profile)||p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
        !dep.Complete(){return nil,fmt.Errorf("stock sort.Ints requires ordinary checked 64-bit command")}
    canonical,err:=s.owner.actualStockPackage("sort");if err!=nil{return nil,err}
    if canonical!=dep{return nil,fmt.Errorf("different actual sort package identity")}
    q.origin,_=dep.Scope().Lookup("Ints").(*types.Func)
    if q.origin==nil||q.origin.Origin()!=q.origin||q.origin.Pkg()!=dep||!typedIRStockSortIntsSignature(q.origin.Type()){
        return nil,fmt.Errorf("different actual canonical sort.Ints declaration")
    }
    stringsOrigin,kind:=q.operation(dep.Scope().Lookup("Strings"))
    if stringsOrigin==nil||kind!=types.String{return nil,fmt.Errorf("different actual canonical sort.Strings declaration")}
    floatOrigin,floatKind:=q.operation(dep.Scope().Lookup("Float64s"))
    if floatOrigin==nil||floatKind!=types.Float64{return nil,fmt.Errorf("different actual canonical sort.Float64s declaration")}
    q.searchOrigin,_=dep.Scope().Lookup("Search").(*types.Func)
    if q.searchOrigin==nil||q.searchOrigin.Origin()!=q.searchOrigin||q.searchOrigin.Pkg()!=dep||q.searchOrigin.Parent()!=dep.Scope()||!typedIRStockSearchSignature(q.searchOrigin.Type()){return nil,fmt.Errorf("different actual canonical sort.Search declaration")}
    q.interfaceOrigin,_=dep.Scope().Lookup("Sort").(*types.Func)
    if _,_,ok:=typedIRStockSortInterfaceABI(q.interfaceOrigin);!ok{return nil,fmt.Errorf("different actual canonical sort.Sort interface declaration")}
    q.sliceOrigin,_=dep.Scope().Lookup("Slice").(*types.Func)
    if q.sliceOrigin==nil||q.sliceOrigin.Origin()!=q.sliceOrigin||q.sliceOrigin.Pkg()!=dep||q.sliceOrigin.Parent()!=dep.Scope()||!typedIRStockSortSliceSignature(q.sliceOrigin.Type()){return nil,fmt.Errorf("different actual canonical sort.Slice declaration")}
    uses:=map[*ast.Ident]bool{}
    for _,f:=range p.Functions{
        for _,b:=range f.Blocks[1:]{
            for index,i:=range b.Instrs{
                obj:=q.symbol(i.Symbol)
                if obj==nil{continue}
                current:=reflect.ValueOf(obj)
                if current.Kind()!=reflect.Ptr||current.IsNil(){return nil,fmt.Errorf("different current physical stock sort object")}
                if obj.Pkg()!=dep{continue}
                if obj==q.sliceOrigin{
                    if i.Op!=IRCall{return nil,irUnsupported(i.Span,"stock sort.Slice requires direct ordinary inline callback call")}
                    receipt,err:=typedIRStockSortSliceSite(s,f,b.ID,index,q.sliceOrigin);if err!=nil{return nil,err}
                    site:=receipt.call
                    if !imported[site.source.Type]||s.iterStartup==nil||!s.iterStartup.dueFor(f.Package){return nil,fmt.Errorf("missing actual sort.Slice startup boundary")}
                    q.owners[site.source.Type]=true
                    q.sliceSites[f]=append(q.sliceSites[f],receipt)
                    sel,ok:=ast.Unparen(site.expression.Fun).(*ast.SelectorExpr);if !ok{return nil,fmt.Errorf("different checked sort.Slice callee source")}
                    uses[sel.Sel]=true
                    continue
                }
                if interfaceOrigin:=q.interfaceCallOrigin(obj);interfaceOrigin!=nil{
                    if i.Op!=IRCall{return nil,irUnsupported(i.Span,"stock sort."+interfaceOrigin.Name()+" requires direct ordinary interface call")}
                    receipt,err:=typedIRStockSortInterfaceSite(s,f,b.ID,index,interfaceOrigin);if err!=nil{return nil,err}
                    site:=receipt.call
                    if !imported[site.source.Type]||s.iterStartup==nil||!s.iterStartup.dueFor(f.Package){return nil,fmt.Errorf("missing actual sort.Sort startup boundary")}
                    for _,key:=range receipt.keys{if nominate{s.owner.demanded[key]=true}else if !s.owner.demanded[key]{return nil,fmt.Errorf("missing final actual Sort interface method demand")}}
                    q.owners[site.source.Type]=true
                    q.interfaceSites[f]=append(q.interfaceSites[f],receipt)
                    switch expr:=ast.Unparen(site.expression.Fun).(type){
                    case *ast.Ident:uses[expr]=true
                    case *ast.SelectorExpr:uses[expr.Sel]=true
                    default:return nil,fmt.Errorf("different checked sort.Sort callee source")
                    }
                    continue
                }
                if obj==q.searchOrigin{
                    if i.Op!=IRCall{return nil,irUnsupported(i.Span,"stock sort.Search requires a direct ordinary call")}
                    receipt,err:=typedIRStockSearchSite(s.bindings,f,b.ID,index,q.searchOrigin);if err!=nil{return nil,err}
                    site:=receipt.call
                    if !imported[site.source.Type]||s.iterStartup==nil||!s.iterStartup.dueFor(f.Package){return nil,fmt.Errorf("missing actual sort.Search startup boundary")}
                    q.owners[site.source.Type]=true
                    q.searchSites[f]=append(q.searchSites[f],receipt)
                    switch expr:=ast.Unparen(site.expression.Fun).(type){
                    case *ast.Ident:uses[expr]=true
                    case *ast.SelectorExpr:uses[expr.Sel]=true
                    default:return nil,fmt.Errorf("different checked sort.Search callee source")
                    }
                    continue
                }
                origin,_:=q.operation(obj)
                if origin==nil{return nil,irUnsupported(i.Span,"stock sort use is outside the ordinary ordered sort.Ints/Strings/Float64s component")}
                if i.Op==IRFuncRef{
                    reference,err:=q.checkReference(f,b.ID,index);if err!=nil{return nil,err}
                    site:=reference.reference
                    if !imported[site.source.Type]||s.iterStartup==nil||!s.iterStartup.dueFor(f.Package){
                        return nil,fmt.Errorf("missing actual retained stock sort startup boundary")
                    }
                    q.owners[site.source.Type]=true
                    q.references[f]=append(q.references[f],reference)
                    uses[site.use]=true
                    continue
                }
                if i.Op!=IRCall{return nil,irUnsupported(i.Span,"stock sort use is outside the ordinary ordered sort.Ints/Strings/Float64s component")}
                site,err:=q.checkSite(f,b.ID,index);if err!=nil{return nil,err}
                if !imported[site.source.Type]||s.iterStartup==nil||!s.iterStartup.dueFor(f.Package){return nil,fmt.Errorf("missing actual sort.Ints startup boundary")}
                q.owners[site.source.Type]=true
                operand,err:=typedIRStockSortCheckedOperandReceipt(p,f,site);if err!=nil{return nil,err}
                q.sites[f]=append(q.sites[f],site)
                q.operands[f]=append(q.operands[f],operand)
                switch expr:=ast.Unparen(site.expression.Fun).(type){
                case *ast.Ident:uses[expr]=true
                case *ast.SelectorExpr:uses[expr.Sel]=true
                default:return nil,fmt.Errorf("different checked sort.Ints callee source")
                }
            }
        }
    }
    if q.needsStableInterface()&&(q.needsUnstableInterface()||len(q.sites)!=0||len(q.references)!=0||len(q.searchSites)!=0||len(q.sliceSites)!=0){
        return nil,fmt.Errorf("unproved mixed Stable and existing stock sort operations")
    }
    if (len(q.references)!=0||len(q.searchSites)!=0||len(q.interfaceSites)!=0||len(q.sliceSites)!=0)&&!typedIRExternalCallableValueSynchronousProgram(p){
        return nil,fmt.Errorf("retained stock ordered sort requires ordinary synchronous callable use")
    }
    for source:=range imported{if !q.owners[source]{return nil,fmt.Errorf("stock sort import has no actual direct ordered use")}}
    for _,pkg:=range p.Packages[1:]{
        for ident,obj:=range pkg.Source.Info.Uses{
            if obj==nil{continue}
            v:=reflect.ValueOf(obj)
            if v.Kind()!=reflect.Ptr||v.IsNil(){return nil,fmt.Errorf("different current checked source object")}
            if obj.Pkg()!=dep{continue}
            origin,_:=q.operation(obj)
            if (origin==nil&&obj!=q.searchOrigin&&q.interfaceCallOrigin(obj)==nil&&obj!=q.sliceOrigin)||!uses[ident]{return nil,fmt.Errorf("stock sort source use is outside actual direct ordered sites")}
        }
    }
    q.receipts,err=typedIRStockSortIntsStartup(s);if err!=nil{return nil,err}
    if q.needsStableInterface(){if err:=typedIRStockStableSelectedClosure(s,q.receipts);err!=nil{return nil,err}}
    return q,nil
}
func(q *typedIRStockSortIntsProvider) owns(source,dep *types.Package)bool{
    return q!=nil&&q.origin!=nil&&q.origin.Pkg()==dep&&q.owners[source]&&len(q.receipts)==len(typedIRStockSortIntsSpecs())
}
func(q *typedIRStockSortIntsProvider) revalidate(s *preparedTypedIRStock)error{
    if q==nil||q.stock!=s||!s.matches(s.program,s.owner){return fmt.Errorf("different prepared stock sort transaction")}
    now,err:=prepareTypedIRStockSortIntsWithDemand(s,false);if err!=nil{return err}
    if !q.dormant.same(now.dormant){return fmt.Errorf("different final actual archived dormant sort startup proof")}
    if q.dormant!=nil{
        if q.origin!=nil||len(q.owners)!=0||len(q.receipts)!=0||len(q.sites)!=0||len(q.operands)!=0||len(q.references)!=0||q.searchOrigin!=nil||len(q.searchSites)!=0||q.interfaceOrigin!=nil||len(q.interfaceSites)!=0||q.sliceOrigin!=nil||len(q.sliceSites)!=0{
            return fmt.Errorf("archived dormant sort startup cannot own an operation")
        }
        if err:=q.dormant.finalProjection();err!=nil{return err}
    }
    if now.origin!=q.origin||len(now.owners)!=len(q.owners)||len(now.receipts)!=len(q.receipts)||len(now.sites)!=len(q.sites)||len(now.operands)!=len(q.operands)||len(now.references)!=len(q.references)||now.searchOrigin!=q.searchOrigin||len(now.searchSites)!=len(q.searchSites)||now.interfaceOrigin!=q.interfaceOrigin||len(now.interfaceSites)!=len(q.interfaceSites)||now.sliceOrigin!=q.sliceOrigin||len(now.sliceSites)!=len(q.sliceSites){
        return fmt.Errorf("different final actual sort.Ints source and use receipt")
    }
    for owner:=range q.owners{if !now.owners[owner]{return fmt.Errorf("different final actual sort.Ints owner")}}
    for j,r:=range q.receipts{if !r.same(now.receipts[j]){return fmt.Errorf("different final stock sort source inventory")}}
    for f,sites:=range q.sites{
        current:=now.sites[f]
        originalOperands,currentOperands:=q.operands[f],now.operands[f]
        if len(current)!=len(sites)||len(originalOperands)!=len(sites)||len(currentOperands)!=len(sites){return fmt.Errorf("different final stock sort site roster")}
        for j,site:=range sites{
            if !site.same(current[j]){return fmt.Errorf("different final actual sort.Ints site")}
            if originalOperands[j]!=currentOperands[j]{return fmt.Errorf("different final original ordered sort operand binding")}
        }
    }
    for f,refs:=range q.references{
        current:=now.references[f]
        if len(current)!=len(refs){return fmt.Errorf("different final retained ordered sort reference roster")}
        for j,site:=range refs{if !site.same(current[j]){return fmt.Errorf("different final retained ordered sort reference")}}
    }
    for f,sites:=range q.interfaceSites{
        current:=now.interfaceSites[f]
        if len(current)!=len(sites){return fmt.Errorf("different final stock Sort interface roster")}
        for j,site:=range sites{if !site.same(current[j])||!site.finalMethods(s.owner){return fmt.Errorf("different final actual stock Sort interface site/method catalog")}}
    }
    for f,sites:=range q.sliceSites{
        current:=now.sliceSites[f]
        if len(current)!=len(sites){return fmt.Errorf("different final stock sort.Slice site roster")}
        for j,site:=range sites{if !site.same(current[j]){return fmt.Errorf("different final actual stock sort.Slice site")}}
    }
    for f,sites:=range q.searchSites{
        current:=now.searchSites[f]
        if len(current)!=len(sites){return fmt.Errorf("different final stock Search site roster")}
        for j,site:=range sites{if !site.same(current[j]){return fmt.Errorf("different final stock Search site")}}
    }
    return nil
}
// The canonical Float64s wrapper uses the selected slices.Sort PDQ
// algorithm. Go's ordered and comparator generator variants are the
// same algorithm after substituting cmp.Less for cmp(a,b)<0. Unlike
// naturally ordered identical integers/strings, equal float keys can
// have different observable bits (NaN payload and signed zero). Reuse
// the source-faithful PDQ module, not Rust's unrelated unstable sort.
func typedIRStockOrderedSortExpr(kind types.BasicKind,args []string)(string,error){
    if kind!=types.Float64{return typedIRSlicesScalarSortExpr(args)}
    if len(args)!=1{return "",fmt.Errorf("different actual float64 ordered sort argument")}
    return "crate::go_slices_sort::sort_func("+args[0]+", crate::go_callable::Func::direct(|(a,b): (f64,f64)| if (a.is_nan() && !b.is_nan()) || a < b { -1_i64 } else { 0_i64 }))",nil
}
func(q *typedIRStockSortIntsProvider) needsFloat64Kernel()bool{
    if q==nil{return false}
    for _,sites:=range q.sites{for _,site:=range sites{
        if _,kind:=q.operation(q.symbol(site.instruction.Symbol));kind==types.Float64{return true}
    }}
    for _,sites:=range q.references{for _,site:=range sites{
        if _,kind:=q.operation(site.reference.origin);kind==types.Float64{return true}
    }}
    return false
}
func(q *typedIRStockSortIntsProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if q==nil||q.origin==nil{return "",false,nil}
    if code,handled,err:=q.sliceInstruction(e,i);handled{return code,true,err}
    if code,handled,err:=q.sortInterfaceInstruction(e,i);handled{return code,true,err}
    if code,handled,err:=q.searchInstruction(e,i);handled{return code,true,err}
    origin,kind:=q.operation(q.symbol(i.Symbol))
    if origin==nil{return "",false,nil}
    if !q.stock.matches(e.p,e.interfaces){return "",true,fmt.Errorf("different final stock sort graph")}
    if i.Op==IRFuncRef{
        for _,site:=range q.references[e.fn]{
            if site==nil||site.reference==nil||!reflect.DeepEqual(site.reference.instruction,i){continue}
            current,err:=q.checkReference(e.fn,site.reference.block,site.reference.index)
            if err!=nil{return "",true,err}
            if !site.same(current)||!q.owns(site.reference.source.Type,origin.Pkg())||!typedIRExternalCallableValueSynchronousProgram(e.p){
                return "",true,fmt.Errorf("different final retained ordered sort formation")
            }
            code,err:=typedIRRenderExternalCallableValue(e,i,site,func(args []string)(string,error){
                if len(args)!=1{return "",fmt.Errorf("different retained ordered sort argument roster")}
                return typedIRStockOrderedSortExpr(kind,[]string{"("+args[0]+").clone()"})
            })
            return code,true,err
        }
        return "",true,irUnsupported(i.Span,"missing sealed retained stock ordered sort reference")
    }
    operands:=q.operands[e.fn]
    if len(operands)!=len(q.sites[e.fn]){return "",true,fmt.Errorf("different final stock sort operand roster")}
    for j,site:=range q.sites[e.fn]{
        if !reflect.DeepEqual(site.instruction,i){continue}
        current,err:=q.checkSite(e.fn,site.block,site.index)
        if err!=nil{return "",true,err}
        if !site.same(current){return "",true,fmt.Errorf("different final emitted sort.Ints site")}
        operand,err:=typedIRStockSortCheckedOperandReceipt(e.p,e.fn,current)
        if err!=nil{return "",true,err}
        if operand!=operands[j]{return "",true,fmt.Errorf("different emitted original ordered sort operand binding")}
        expr,err:=typedIRStockOrderedSortExpr(kind,[]string{"("+e.value(i.Inputs[0])+").clone()"})
        if err!=nil{return "",true,err}
        code,err:=e.callableAssign(i,expr)
        return code,true,err
    }
    return "",true,irUnsupported(i.Span,"missing sealed stock sort.Ints source site")
}
