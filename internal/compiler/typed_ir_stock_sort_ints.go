package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "reflect"
)

// The pinned non-generic sort.Ints wrapper uses the same ordered int
// slice kernel as slices.Sort. Startup is a separate receipt: the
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
func typedIRStockSortIntsWrapper(d *ast.FuncDecl)bool{
    if d==nil||d.Recv!=nil||d.Type==nil||d.Type.TypeParams!=nil||
        d.Type.Params==nil||len(d.Type.Params.List)!=1||
        d.Type.Results!=nil&&len(d.Type.Results.List)!=0||d.Body==nil||len(d.Body.List)!=1{return false}
    param:=d.Type.Params.List[0]
    if len(param.Names)!=1||param.Names[0].Name!="x"{return false}
    slice,ok:=param.Type.(*ast.ArrayType);if !ok||slice.Len!=nil{return false}
    elem,ok:=slice.Elt.(*ast.Ident);if !ok||elem.Name!="int"{return false}
    stmt,ok:=d.Body.List[0].(*ast.ExprStmt);if !ok{return false}
    call,ok:=stmt.X.(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)!=1{return false}
    sel,ok:=call.Fun.(*ast.SelectorExpr);if !ok||sel.Sel.Name!="Sort"{return false}
    pkg,ok:=sel.X.(*ast.Ident);if !ok||pkg.Name!="slices"{return false}
    arg,ok:=call.Args[0].(*ast.Ident);return ok&&arg.Name=="x"
}

// Physical source and selected imports are authenticated, including the
// ignored generator. Only a private, zero-only reflectlite annotation is
// omitted; no initializer RHS, ordinary reflection or unsafe operations
// are reachable from the admitted wrapper. The real iter action is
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
    wrappers,dummy:=0,0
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
                    if spec.path=="sort"&&d.Recv==nil&&d.Name.Name=="Ints"{
                        if !typedIRStockSortIntsWrapper(d){return nil,fmt.Errorf("different pinned canonical sort.Ints wrapper")}
                        wrappers++
                    }
                default:return nil,fmt.Errorf("unmodeled selected stock sort declaration")
                }
            }
        }
    }
    if wrappers!=1||dummy!=1{return nil,fmt.Errorf("different exact selected sort wrapper/annotation count")}
    // The pinned selected generic Sort body and instantiated []int ABI
    // are the canonical underlying implementation, not a spelling match.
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
    intSlice:=types.NewSlice(types.Typ[types.Int])
    inst,err:=types.Instantiate(types.NewContext(),sig,[]types.Type{intSlice,types.Typ[types.Int]},true)
    if err!=nil||!typedIRStockSortIntsSignature(inst){return nil,fmt.Errorf("different actual generic slices.Sort []int instantiation: %v",err)}
    return receipts,nil
}

func typedIRStockSortIntsSignature(t types.Type)bool{
    sig,ok:=t.(*types.Signature)
    return ok&&sig.Recv()==nil&&!sig.Variadic()&&typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0&&
        sig.Params().Len()==1&&sig.Results().Len()==0&&types.Identical(sig.Params().At(0).Type(),types.NewSlice(types.Typ[types.Int]))
}
type typedIRStockSortIntsProvider struct{
    stock *preparedTypedIRStock
    origin *types.Func
    owners map[*types.Package]bool
    receipts []*typedIRStockInventoryReceipt
    sites map[*IRFunction][]*typedIRCheckedExternalFunctionSite
}
func(q *typedIRStockSortIntsProvider) symbol(id IRSymbolID)types.Object{
    if q==nil||q.stock==nil||id==0||int(id)>=len(q.stock.program.Symbols){return nil}
    return q.stock.program.Symbols[id].Object
}
func(q *typedIRStockSortIntsProvider) checkSite(f *IRFunction,block IRBlockID,index int)(*typedIRCheckedExternalFunctionSite,error){
    site,err:=typedIRCheckedDirectDependencyFunctionCall(q.stock.bindings,f,block,index,q.origin)
    if err!=nil{return nil,err}
    i:=f.Blocks[block].Instrs[index]
    if !typedIRStockSortIntsSignature(site.signature)||len(site.expression.Args)!=1||len(site.params)!=1{
        return nil,irUnsupported(i.Span,"different checked direct sort.Ints source or signature")
    }
    actual,err:=q.stock.bindings.Graph.ActualType(f.Instance,site.source.Info.TypeOf(site.expression.Args[0]))
    if err!=nil||actual==nil||!types.AssignableTo(actual,site.signature.Params().At(0).Type()){
        return nil,irUnsupported(i.Span,"different checked sort.Ints actual argument type")
    }
    // The actual argument descriptor may be the original source
    // sample, canonical contextual nil, or a checked one-input
    // assignment conversion from a named slice to []int.
    if !typedIRStockSortIntsSample(q.stock.program,f,site,actual){
        return nil,irUnsupported(i.Span,"different checked sort.Ints sampled descriptor source")
    }
    c:=typedIRSlicesSortCall{params:[2]IRTypeID{site.params[0]},scalarSort:true,basic:types.Int}
    if err:=typedIRSlicesScalarSortSite(q.stock.program,f,i,c);err!=nil{return nil,err}
    return site,nil
}
// Each selected logical argument has one real dominating physical
// producer. Keep the actual source descriptor separate from an implicit
// assignment conversion: the lowerer attributes that conversion to the
// whole call, while contextual nil is emitted at its original argument.
func typedIRStockSortIntsSample(p *IRProgram,f *IRFunction,site *typedIRCheckedExternalFunctionSite,actual types.Type)bool{
    if p==nil||f==nil||site==nil||site.expression==nil||len(site.expression.Args)!=1||len(site.params)!=1||
        len(site.instruction.Inputs)!=1||actual==nil{return false}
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
        if !ok||variable.Pkg()==nil{return false}
        concrete,err:=site.bindings.Graph.ActualType(f.Instance,variable.Type())
        if err!=nil||concrete==nil||!types.Identical(concrete,actual){return false}
        if v==0||int(v)>=len(f.Values)||len(load.Places)!=1{return false}
        typ:=f.Values[v].Type
        physical,err:=irInterfaceValueType(p,f,v)
        if err!=nil||physical==nil||!types.Identical(physical,concrete){return false}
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
    if !ok||!types.Identical(named.Underlying(),target)||!types.AssignableTo(actual,target)||
        op.Op!=IRConvert||len(op.Inputs)!=1{return false}
    src:=op.Inputs[0]
    if !reflect.DeepEqual(op,IRInstr{Op:IRConvert,Type:site.params[0],Span:site.instruction.Span,Inputs:[]IRValueID{src},Results:[]IRValueID{id}}){return false}
    input,inputAt,ok:=producer(src)
    if !ok||input.Span!=p.SpanNode(expr)||!typedIRStaticCallableDominates(f,inputAt,at){return false}
    sourceType,err:=irInterfaceValueType(p,f,src)
    return err==nil&&types.Identical(sourceType,actual)&&checkedIdentifier(src,input)
}

func prepareTypedIRStockSortInts(s *preparedTypedIRStock)(*typedIRStockSortIntsProvider,error){
    q:=&typedIRStockSortIntsProvider{stock:s,owners:map[*types.Package]bool{},sites:map[*IRFunction][]*typedIRCheckedExternalFunctionSite{}}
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
    if !typedIRMathPureOrdinaryCommand(p,s.profile)||p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
        !dep.Complete(){return nil,fmt.Errorf("stock sort.Ints requires ordinary checked 64-bit command")}
    canonical,err:=s.owner.actualStockPackage("sort");if err!=nil{return nil,err}
    if canonical!=dep{return nil,fmt.Errorf("different actual sort package identity")}
    q.origin,_=dep.Scope().Lookup("Ints").(*types.Func)
    if q.origin==nil||q.origin.Origin()!=q.origin||q.origin.Pkg()!=dep||!typedIRStockSortIntsSignature(q.origin.Type()){
        return nil,fmt.Errorf("different actual canonical sort.Ints declaration")
    }
    uses:=map[*ast.Ident]bool{}
    for _,f:=range p.Functions{
        for _,b:=range f.Blocks[1:]{
            for index,i:=range b.Instrs{
                obj:=q.symbol(i.Symbol)
                if obj==nil||obj.Pkg()!=dep{continue}
                if obj!=q.origin||i.Op!=IRCall{return nil,irUnsupported(i.Span,"stock sort use is outside the direct sort.Ints component")}
                site,err:=q.checkSite(f,b.ID,index);if err!=nil{return nil,err}
                if !imported[site.source.Type]||s.iterStartup==nil||!s.iterStartup.dueFor(f.Package){return nil,fmt.Errorf("missing actual sort.Ints startup boundary")}
                q.owners[site.source.Type]=true
                q.sites[f]=append(q.sites[f],site)
                switch expr:=ast.Unparen(site.expression.Fun).(type){
                case *ast.Ident:uses[expr]=true
                case *ast.SelectorExpr:uses[expr.Sel]=true
                default:return nil,fmt.Errorf("different checked sort.Ints callee source")
                }
            }
        }
    }
    for source:=range imported{if !q.owners[source]{return nil,fmt.Errorf("stock sort import has no actual direct Ints use")}}
    for _,pkg:=range p.Packages[1:]{
        for ident,obj:=range pkg.Source.Info.Uses{
            if obj!=nil&&obj.Pkg()==dep&&(obj!=q.origin||!uses[ident]){
                return nil,fmt.Errorf("stock sort source use is outside actual direct Ints sites")
            }
        }
    }
    q.receipts,err=typedIRStockSortIntsStartup(s);if err!=nil{return nil,err}
    return q,nil
}
func(q *typedIRStockSortIntsProvider) owns(source,dep *types.Package)bool{
    return q!=nil&&q.origin!=nil&&q.origin.Pkg()==dep&&q.owners[source]&&len(q.receipts)==len(typedIRStockSortIntsSpecs())
}
func(q *typedIRStockSortIntsProvider) revalidate(s *preparedTypedIRStock)error{
    if q==nil||q.stock!=s||!s.matches(s.program,s.owner){return fmt.Errorf("different prepared stock sort transaction")}
    now,err:=prepareTypedIRStockSortInts(s);if err!=nil{return err}
    if now.origin!=q.origin||len(now.owners)!=len(q.owners)||len(now.receipts)!=len(q.receipts)||len(now.sites)!=len(q.sites){
        return fmt.Errorf("different final actual sort.Ints source and use receipt")
    }
    for owner:=range q.owners{if !now.owners[owner]{return fmt.Errorf("different final actual sort.Ints owner")}}
    for j,r:=range q.receipts{if !r.same(now.receipts[j]){return fmt.Errorf("different final stock sort source inventory")}}
    for f,sites:=range q.sites{
        current:=now.sites[f]
        if len(current)!=len(sites){return fmt.Errorf("different final stock sort site roster")}
        for j,site:=range sites{if !site.same(current[j]){return fmt.Errorf("different final actual sort.Ints site")}}
    }
    return nil
}
func(q *typedIRStockSortIntsProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    if q==nil||q.origin==nil||q.symbol(i.Symbol)!=q.origin{return "",false,nil}
    if !q.stock.matches(e.p,e.interfaces){return "",true,fmt.Errorf("different final stock sort graph")}
    for _,site:=range q.sites[e.fn]{
        if !reflect.DeepEqual(site.instruction,i){continue}
        current,err:=q.checkSite(e.fn,site.block,site.index)
        if err!=nil{return "",true,err}
        if !site.same(current){return "",true,fmt.Errorf("different final emitted sort.Ints site")}
        expr,err:=typedIRSlicesScalarSortExpr([]string{"("+e.value(i.Inputs[0])+").clone()"})
        if err!=nil{return "",true,err}
        code,err:=e.callableAssign(i,expr)
        return code,true,err
    }
    return "",true,irUnsupported(i.Span,"missing sealed stock sort.Ints source site")
}
