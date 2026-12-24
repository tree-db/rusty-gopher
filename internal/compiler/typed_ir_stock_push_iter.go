package compiler

import (
    _ "embed"
    "fmt"
    "go/types"
)

// Canonical stock push-only iterator producers/consumers. The ordinary
// Go Seq value is the actual checked named Func type. This provider
// does not own any iter private startup action, Pull/coroutines or
// package-wide import authorization. F must consume the same real
// E iter initialization/effect receipt before recording imports or
// installing the module and final operation dispatcher.
//go:embed runtime/go_push_iter.rs
var typedIRPushIterRust []byte

type typedIRPushIterKind uint8
const (
    typedIRPushSplitSeq typedIRPushIterKind=iota+1
    typedIRPushCollect
)

type typedIRPushIterSite struct {
    function *IRFunction
    block IRBlockID
    index int
    original IRInstr
    kind typedIRPushIterKind
    owner *types.Package
    elem,signature IRTypeID
    grow string // existing heap implementation; exact-cap or proved capacity-blind mode
    capacity *typedIRCollectCapacityPlan // nonnil only for default capacity-blind mode
}
type typedIRPushIterSource struct {
    owner *types.Package
    spec typedIRStockInventorySpec
    inventory *typedIRStockInventoryReceipt
}
type preparedTypedIRPushIter struct {
    stock *preparedTypedIRStock
    iter *types.Package
    source map[string]typedIRPushIterSource
    sites []typedIRPushIterSite
}
type typedIRPushDirectUse struct {
    pkg IRPackageID
    symbol IRSymbolID
}

// Full physical normal production inventories from the same Go
// 1.26.3 source as the existing equality and Reader providers. Unlike
// a source-only pin, use the actual selected and compiled lists from
// the frozen loader as well. No other function is authorized.
func typedIRPushIterSpec(path string) (typedIRStockInventorySpec,bool){
    switch path{
    case "slices":
        return typedIRStockInventorySpec{path:"slices",name:"slices",
            selected:[]string{"slices.go","iter.go","sort.go","zsortanyfunc.go","zsortordered.go"},
            sources:map[string]string{
                "slices.go":"8f2f5990f2189d57e530ddb8bf8224bab3e28e12d5da9f44e6d082c94228adcf",
                "iter.go":"986cce7d58c65e6f87987544908ec138ae664c4bf5c8868d2177a425f6fa2bbc",
                "sort.go":"e6cd273b637e7dd2f547596c22e6236b92ae9b376f31ceb7b3c3269dd60a38df",
                "zsortanyfunc.go":"50398783e085ac9cc1d7c6249ebe75a5cc4425dcdc6a4cc448ea6e7179126492",
                "zsortordered.go":"f6d8d5df558075ca8299a89f9b5beda3ca7d1ddc7858dc2e52eee44e4dfdd7a9",
            }},true
    case "strings":
        return typedIRStockInventorySpec{path:"strings",name:"strings",
            selected:[]string{"builder.go","clone.go","compare.go","iter.go","reader.go","replace.go","search.go","strings.go"},
            sources:map[string]string{
                "builder.go":"02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b",
                "clone.go":"5c18eb3b45b7d9ae63d0cc43f9e337c077de05dd47fd5a1ea49dafeb7e1b862b",
                "compare.go":"af4e0fa7dfe63018d9808f89a4c511eeb8d773bd6f3b030f1c9592a1e0de7a85",
                "iter.go":"067603fe06f2cec8ec607f9c9d469493901820f76af7f9e3e51136824fe8b04a",
                "reader.go":"cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
                "replace.go":"fbe8467c532ea7e5cdb848577423c4f218cbe2776907fb5c8c091006c786cdba",
                "search.go":"4fdef1f79f6e854789d9140b17ce2c2bbdbf0d4067a801e42607cf7877698cd1",
                "strings.go":"ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef",
            }},true
    }
    return typedIRStockInventorySpec{},false
}

func typedIRPushCandidate(p *IRProgram,id IRSymbolID)(typedIRPushIterKind,*types.Func){
    if p==nil||id==0||int(id)>=len(p.Symbols){return 0,nil}
    fn,_:=p.Symbols[id].Object.(*types.Func)
    if fn==nil||fn.Pkg()==nil||!p.StockPaths[fn.Pkg().Path()]||p.packageIDs[fn.Pkg()]!=0{return 0,nil}
    switch {
    case fn.Pkg().Path()=="strings"&&fn.Name()=="SplitSeq":return typedIRPushSplitSeq,fn
    case fn.Pkg().Path()=="slices"&&fn.Name()=="Collect":return typedIRPushCollect,fn
    default:return 0,nil
    }
}

func(s *preparedTypedIRStock) pushIterSite(f *IRFunction,block IRBlockID,index int,i IRInstr,iter *types.Package)(*typedIRPushIterSite,error){
    p:=s.program
    kind,fn:=typedIRPushCandidate(p,i.Symbol)
    if kind==0{return nil,nil}
    fail:=func(reason string)(*typedIRPushIterSite,error){return nil,irUnsupported(i.Span,"canonical stock push iterator: %s",reason)}
    if f==nil||p.Function(f.Symbol)!=f||iter==nil||fn.Origin()!=fn||fn.Pkg().Scope().Lookup(fn.Name())!=fn||
        i.Op!=IRCall||i.Instance==0||i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||
        i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.Places)!=0||i.Ellipsis||i.Spread||
        i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index!=0||
        i.Type==0||int(i.Type)>=len(p.Types)||len(i.Results)>1||
        block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block||index<0||index>=len(f.Blocks[block].Instrs)||
        !typedIRSamePushCall(f.Blocks[block].Instrs[index],i){
        return fail("expected actual direct checked stock function call")
    }
    sym:=p.Symbols[i.Symbol]
    if sym.Kind!=IRSymbolFunc||!sym.External||sym.Type==0||int(sym.Type)>=len(p.Types){return fail("missing checked callable symbol")}
    actualPkg,err:=s.owner.actualStockPackage(fn.Pkg().Path());if err!=nil{return nil,err}
    if actualPkg!=fn.Pkg(){return fail("different canonical stock package")}
    if err=s.checkExternalInstance(i);err!=nil{return nil,err}
    instance:=s.bindings.Graph.Instance(i.Instance)
    if instance==nil||instance.Origin!=fn||instance.Signature==nil{return fail("different checked generic instance")}
    origin,sig:=typedIRStockFunctionSignatures(fn,p.Types[sym.Type].Go)
    if origin==nil||sig==nil||origin.Variadic()||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||
        sig.Results().Len()!=1||!typedIRStockBoundSignatureMatches(p.Types[i.Type].Go,sig)||
        !typedIRStockBoundSignatureMatches(instance.Signature,sig){return fail("different actual callable signature")}
    var elem types.Type
    var grow string
    var capacity *typedIRCollectCapacityPlan
    switch kind{
    case typedIRPushSplitSeq:
        if typedIRParamLen(origin.TypeParams())!=0||len(instance.Args)!=0||sig.Params().Len()!=2||
            !types.Identical(sig.Params().At(0).Type(),types.Typ[types.String])||
            !types.Identical(sig.Params().At(1).Type(),types.Typ[types.String]){return fail("different SplitSeq signature")}
        args,err:=typedIRStockPushSeqArgs(iter,sig.Results().At(0).Type(),1);if err!=nil{return nil,err}
        if len(args)!=1||!types.Identical(args[0],types.Typ[types.String]){return fail("different SplitSeq result Seq")}
        elem=args[0]
    case typedIRPushCollect:
        if typedIRParamLen(origin.TypeParams())!=1||len(instance.Args)!=1||sig.Params().Len()!=1{return fail("different Collect type argument arity")}
        args,err:=typedIRStockPushSeqArgs(iter,sig.Params().At(0).Type(),1);if err!=nil{return nil,err}
        if len(args)!=1||!types.Identical(args[0],instance.Args[0])||
            !types.Identical(sig.Results().At(0).Type(),types.NewSlice(args[0])){return fail("different Collect element or result")}
        elem=args[0]
        // Reconstruct the real instantiated declaration, rather than
        // selecting by the Rust representation or a matching signature.
        actual,err:=types.Instantiate(types.NewContext(),origin,[]types.Type{elem},true);if err!=nil{return nil,err}
        if !types.Identical(actual,sig){return fail("different checked Collect instantiation")}
    default:return fail("unsupported actual operation")
    }
    if len(i.Inputs)!=sig.Params().Len(){return fail("actual argument arity")}
    for j,id:=range i.Inputs{
        t,err:=irInterfaceValueType(p,f,id);if err!=nil{return nil,err}
        if !types.Identical(t,sig.Params().At(j).Type()){return fail("different checked operand type")}
    }
    if len(i.Results)==1{
        t,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil{return nil,err}
        if !types.Identical(t,sig.Results().At(0).Type()){return fail("different checked result type")}
    }
    elemID,err:=typedIRSlicesExistingType(p,elem);if err!=nil{return nil,err}
    source:=p.SourcePackage(f.Package)
    if source==nil||source.Type==nil{return fail("missing actual source use")}
    direct:=false;for _,dep:=range source.Type.Imports(){if dep==fn.Pkg(){direct=true;break}}
    if !direct{return fail("missing actual direct stock import")}
    if kind==typedIRPushCollect{
        if p.Compiler==nil||p.IntBits!=64{return fail("Collect requires authenticated Go target growth")}
        layout,ok:=concreteGoMemoryLayout(elem,types.SizesFor("gc","amd64"));if !ok{return fail("unresolved actual Collect element layout")}
        classes:=p.Compiler.heapClasses
        if classes==""{
            // Default Go may use a stack-backed append strategy even
            // through inlined iterator calls. Prove capacity and spare
            // tail unobservable instead of claiming native default cap.
            capacity,classes,err=s.collectCapacityPlan(f,block,index,i)
            if err!=nil{return fail("Collect requires authenticated Go target heap-growth profile or capacity-blind use: "+err.Error())}
        }
        grow=fmt.Sprintf("|old, new_len| crate::go_memory::qualified_heap_capacity(old, new_len, %d, %t, &[%s])",layout.Width,layout.Scan,classes)
    }
    // Retain the exact actual instruction and all evaluated operands.
    original:=i;original.Inputs=append([]IRValueID(nil),i.Inputs...);original.Results=append([]IRValueID(nil),i.Results...)
    return &typedIRPushIterSite{function:f,block:block,index:index,original:original,kind:kind,owner:fn.Pkg(),
        elem:elemID,signature:sym.Type,grow:grow,capacity:capacity},nil
}

func prepareTypedIRPushIter(s *preparedTypedIRStock)(*preparedTypedIRPushIter,error){
    if s==nil||s.program==nil||s.owner==nil||s.owner.program!=s.program||s.bindings==nil||
        s.bindings.Program!=s.program||s.bindings.Graph==nil||s.profile==nil||s.program.StockProfile!=s.profile{
        return nil,fmt.Errorf("missing actual stock push iterator transaction")
    }
    p:=&preparedTypedIRPushIter{stock:s,source:map[string]typedIRPushIterSource{}}
    for _,f:=range s.program.Functions{
        if f==nil||len(f.Blocks)==0{return nil,fmt.Errorf("missing actual push iterator function blocks")}
        for _,b:=range f.Blocks[1:]{for index,i:=range b.Instrs{
        kind,_:=typedIRPushCandidate(s.program,i.Symbol);if kind==0{continue}
        if p.iter==nil{
            iter,err:=typedIRStockPushIteratorPackage(s.owner);if err!=nil{return nil,err}
            if iter==nil||iter.Path()!="iter"||!s.program.StockPaths["iter"]||s.program.packageIDs[iter]!=0{return nil,fmt.Errorf("missing actual canonical stock iter package")}
            p.iter=iter
        }
        site,err:=s.pushIterSite(f,b.ID,index,i,p.iter);if err!=nil{return nil,err}
        if site==nil{return nil,fmt.Errorf("lost actual checked push iterator site")}
        path:=site.owner.Path()
        if prior,ok:=p.source[path];ok{
            if prior.owner!=site.owner{return nil,fmt.Errorf("different selected push iterator source owner")}
        }else{
            spec,ok:=typedIRPushIterSpec(path);if !ok{return nil,fmt.Errorf("missing actual stock push source spec")}
            inventory,err:=authenticateTypedIRStockInventory(s.profile,spec);if err!=nil{return nil,err}
            p.source[path]=typedIRPushIterSource{owner:site.owner,spec:spec,inventory:inventory}
        }
        p.sites=append(p.sites,*site)
    }}}
    return p,nil
}

func(p *preparedTypedIRPushIter) used()bool{return p!=nil&&len(p.sites)!=0}

// Real used source packages and their independently authenticated
// inventories are handed to E's same-transaction private iter startup
// proof. Neither a bool nor a manufactured direct iter import suffices.
func(p *preparedTypedIRPushIter) iterDependencies() []typedIRStockIterDependency{
    if !p.used(){return nil}
    var out []typedIRStockIterDependency
    for _,path:=range []string{"slices","strings"}{
        if src,ok:=p.source[path];ok{out=append(out,typedIRStockIterDependency{owner:src.owner,spec:src.spec,inventory:src.inventory})}
    }
    return out
}

// F records these actual direct imports only after actual iter startup
// authority has been established. The provider itself does not call
// recordStandardUse, mutate q, or own package initialization.
func(p *preparedTypedIRPushIter) directUses() []typedIRPushDirectUse{
    if !p.used(){return nil}
    out:=make([]typedIRPushDirectUse,0,len(p.sites))
    for _,site:=range p.sites{out=append(out,typedIRPushDirectUse{pkg:site.function.Package,symbol:site.original.Symbol})}
    return out
}

func typedIRSamePushCall(a,b IRInstr)bool{
    if a.Op!=b.Op||a.Symbol!=b.Symbol||a.Instance!=b.Instance||a.Type!=b.Type||a.Span!=b.Span||
        a.Callee!=b.Callee||a.Closure!=b.Closure||a.Receiver!=b.Receiver||a.DeclaringReceiver!=b.DeclaringReceiver||
        a.Spread!=b.Spread||a.Ellipsis!=b.Ellipsis||a.Token!=b.Token||a.Index!=b.Index||
        a.BoundMask!=b.BoundMask||a.Constant!=nil||b.Constant!=nil||len(a.CompositeKeys)!=0||len(b.CompositeKeys)!=0||
        len(a.Places)!=0||len(b.Places)!=0||
        len(a.FieldPath)!=0||len(b.FieldPath)!=0||len(a.Inputs)!=len(b.Inputs)||len(a.Results)!=len(b.Results){return false}
    for j,v:=range a.Inputs{if b.Inputs[j]!=v{return false}}
    for j,v:=range a.Results{if b.Results[j]!=v{return false}}
    return true
}

func(p *preparedTypedIRPushIter) revalidate(s *preparedTypedIRStock)error{
    if p==nil||p.stock!=s{return fmt.Errorf("different prepared stock push iterator owner")}
    next,err:=prepareTypedIRPushIter(s);if err!=nil{return err}
    if next.iter!=p.iter||len(next.source)!=len(p.source)||len(next.sites)!=len(p.sites){return fmt.Errorf("different final push iterator scope")}
    for path,src:=range p.source{
        now,ok:=next.source[path]
        if !ok||now.owner!=src.owner||!src.inventory.same(now.inventory){return fmt.Errorf("different final push iterator source inventory")}
    }
    for j,site:=range p.sites{
        x:=next.sites[j]
        if x.function!=site.function||x.block!=site.block||x.index!=site.index||x.kind!=site.kind||x.owner!=site.owner||
            x.elem!=site.elem||x.signature!=site.signature||x.grow!=site.grow||!site.capacity.same(x.capacity)||!typedIRSamePushCall(x.original,site.original){
            return fmt.Errorf("different final checked push iterator site")
        }
    }
    return nil
}

// F invokes this only from the final actual stock transaction after
// the E private iter startup action is owned. Recheck the same actual
// graph/site. No generic fallback or source-shaped body expansion.
func(p *preparedTypedIRPushIter) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
    kind,_:=typedIRPushCandidate(e.p,i.Symbol)
    if kind==0{return "",false,nil}
    if p==nil||p.stock==nil||e.interfaces==nil||!p.stock.matches(e.p,e.interfaces){return "",true,fmt.Errorf("different final push iterator transaction")}
    var plan *typedIRPushIterSite
    for j:=range p.sites{
        site:=&p.sites[j]
        if site.function==e.fn&&typedIRSamePushCall(site.original,i){
            if plan!=nil{return "",true,fmt.Errorf("ambiguous actual push iterator site")};plan=site
        }
    }
    if plan==nil{return "",true,irUnsupported(i.Span,"missing prepared push iterator site")}
    now,err:=p.stock.pushIterSite(e.fn,plan.block,plan.index,i,p.iter);if err!=nil{return "",true,err}
    if now==nil||now.kind!=plan.kind||now.owner!=plan.owner||now.elem!=plan.elem||now.signature!=plan.signature||now.grow!=plan.grow||!plan.capacity.same(now.capacity){
        return "",true,irUnsupported(i.Span,"different final push iterator operation")
    }
    var expression string
    switch plan.kind{
    case typedIRPushSplitSeq:
        expression=fmt.Sprintf("crate::go_push_iter::split_seq((%s).clone(), (%s).clone())",e.value(i.Inputs[0]),e.value(i.Inputs[1]))
    case typedIRPushCollect:
        t,err:=e.rustType(plan.elem);if err!=nil{return "",true,err}
        expression=fmt.Sprintf("crate::go_push_iter::collect::<%s>((%s).clone(), %s)",t,e.value(i.Inputs[0]),plan.grow)
    default:return "",true,fmt.Errorf("missing actual push iterator adapter")
    }
    if len(i.Results)==0{return expression+";\n",true,nil}
    return e.value(i.Results[0])+" = "+expression+";\n",true,nil
}

// Emit the real runtime only after F/E verify the same startup receipt,
// and revalidate every selected physical source and actual operation.
func(p *preparedTypedIRPushIter) runtimeAsset(s *preparedTypedIRStock)([]byte,error){
    if !p.used(){return nil,nil}
    if err:=p.revalidate(s);err!=nil{return nil,err}
    return typedIRPushIterRust,nil
}
