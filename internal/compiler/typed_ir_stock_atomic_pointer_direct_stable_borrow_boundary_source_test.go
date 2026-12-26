package compiler

import (
    "errors"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

// Independent ordinary source-only observation of the present sealed
// direct-call stable-container borrow boundary. The helper and its two
// callers' distinct local roots are real checked Go and typed IR. This
// deliberately does not run the Go command, emit Rust, or grant provider
// authority merely because the ordinary local function bodies lower.
func TestTypedIRSequentialAtomicPointerDirectStableBorrowCurrentBoundary(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    root:=t.TempDir()
    source:="package main\nimport \"sync/atomic\"\ntype Item struct{n int}\ntype Rack struct{entries []atomic.Pointer[Item]}\n"+
        "func lookup(r *Rack)*Item{return r.entries[1].Load()}\n"+
        "func main(){left:=&Rack{entries:make([]atomic.Pointer[Item],2)};right:=&Rack{entries:make([]atomic.Pointer[Item],2)};"+
        "a:=&Item{n:5};b:=&Item{n:9};left.entries[1].Store(a);right.entries[1].Store(b);"+
        "println(lookup(left)==a,lookup(right)==b)}\n"
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/sealeddirectborrow\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil{
        t.Fatal("actual ordinary source only",e)
    }
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil||b.Graph.archiveCutObservation!=nil||b.Graph.manualPlan!=nil{
        t.Fatal("actual independent ordinary graph",e)
    }
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual ordinary local bodies",e)}
    functions:=map[string]*IRFunction{}
    for _,f:=range p.Functions{
        if f==nil||f.Decl==nil||f.Decl.Name==nil{continue}
        name:=f.Decl.Name.Name
        if name!="main"&&name!="lookup"{continue}
        if functions[name]!=nil{t.Fatal("multiple actual ordinary source frames",name)}
        functions[name]=f
    }
    main,lookup:=functions["main"],functions["lookup"]
    if main==nil||lookup==nil||main==lookup||main.Closure!=0||lookup.Closure!=0||len(lookup.Params)!=1||
        lookup.Receiver!=0||len(lookup.Captures)!=0||main.Instance==lookup.Instance{
        t.Fatal("actual distinct ordinary caller and sealed direct target")
    }
    caller,target:=b.Graph.Instance(main.Instance),b.Graph.Instance(lookup.Instance)
    if caller==nil||target==nil||caller.Decl!=main.Decl||target.Decl!=lookup.Decl||target.External||
        target.Signature==nil||target.Signature.Recv()!=nil||target.Signature.Params().Len()!=1||
        target.Signature.Results().Len()!=1||caller.Package==nil||caller.Package.Info==nil||
        target.Package!=caller.Package||target.Package.Info==nil{
        t.Fatal("actual original checked direct caller and function")
    }
    formal:=target.Signature.Params().At(0)
    slot:=lookup.Params[0]
    if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=formal||
        b.locals[lookup.Instance][formal]!=slot||lookup.Decl.Type.Params.NumFields()!=1||
        len(lookup.Decl.Type.Params.List[0].Names)!=1||
        target.Package.Info.Defs[lookup.Decl.Type.Params.List[0].Names[0]]!=formal{
        t.Fatal("actual checked source formal object and generated ordered slot")
    }
    ptr,ok:=formal.Type().(*types.Pointer)
    if !ok{t.Fatal("actual distinct ordinary pointer formal type")}
    record,ok:=ptr.Elem().(*types.Named)
    if !ok||record.Obj()==nil||record.Obj().Pkg()!=caller.Package.Type{
        t.Fatal("actual original nominal borrowed container")
    }
    shape,ok:=record.Underlying().(*types.Struct)
    if !ok||shape.NumFields()!=1{t.Fatal("actual one checked owner field")}
    field:=shape.Field(0)
    header,ok:=field.Type().(*types.Slice)
    owner,ok2:=typedIRDirectBorrowHeaderElementNamed(header)
    if !ok||!ok2||owner.Obj()==nil||owner.Origin().Obj().Pkg()==nil||
        owner.Origin().Obj().Pkg().Path()!="sync/atomic"||owner.Origin().Obj().Name()!="Pointer"||
        owner.TypeArgs().Len()!=1||types.Identical(owner.TypeArgs().At(0),record)||
        !types.Identical(target.Signature.Results().At(0).Type(),types.NewPointer(owner.TypeArgs().At(0))){
        t.Fatal("actual nonrecursive stock owner-slice field and ordinary returned pointee")
    }
    var fieldSource *ast.SelectorExpr
    fieldCount:=0
    ast.Inspect(lookup.Body,func(n ast.Node)bool{
        selector,ok:=n.(*ast.SelectorExpr)
        if !ok{return true}
        selection:=target.Package.Info.Selections[selector]
        if selection==nil||selection.Kind()!=types.FieldVal||selection.Obj()!=field{return true}
        base,ok:=selector.X.(*ast.Ident)
        if !ok||target.Package.Info.Uses[base]!=formal||len(selection.Index())!=1||selection.Index()[0]!=0{
            t.Fatal("actual selected field from original borrowed formal")
        }
        fieldSource=selector;fieldCount++
        return true
    })
    if fieldCount!=1||fieldSource==nil{t.Fatal("actual unique checked borrow selected field")}
    // Observe the actual evaluated formal pointer, field and owner
    // index places before any later stock provider decision.
    formalIdent:=fieldSource.X.(*ast.Ident)
    var formalValue,headerValue IRValueID
    formalLoads,headerLoads:=0,0
    for _,block:=range lookup.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Op==IRLoad&&i.Span==p.SpanNode(formalIdent){
            if len(i.Results)!=1||len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(lookup.Places){
                t.Fatal("actual original borrowed formal load")
            }
            pl:=lookup.Places[i.Places[0]]
            if pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Parent!=0||pl.Base!=0||pl.Span!=i.Span{
                t.Fatal("actual original borrowed formal place")
            }
            formalValue=i.Results[0];formalLoads++
        }
    }}
    if formalLoads!=1||formalValue==0{t.Fatal("actual unique sampled borrowed formal pointer")}
    for _,block:=range lookup.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Op!=IRLoad||i.Span!=p.SpanNode(fieldSource){continue}
        if len(i.Results)!=1||len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(lookup.Places){
            t.Fatal("actual borrowed field header load")
        }
        pl:=lookup.Places[i.Places[0]]
        if pl.Kind!=IRPlaceField||pl.Span!=i.Span||pl.Base!=0||pl.Index!=0||len(pl.Field)!=1||pl.Field[0]!=0||
            pl.Parent==0||int(pl.Parent)>=len(lookup.Places){t.Fatal("actual borrowed selected field place")}
        deref:=lookup.Places[pl.Parent]
        if deref.Kind!=IRPlaceDeref||deref.Base!=formalValue||deref.Parent!=0||deref.Span!=pl.Span{
            t.Fatal("actual borrowed field projected from original sampled pointer")
        }
        headerValue=i.Results[0];headerLoads++
    }}
    if headerLoads!=1||headerValue==0{t.Fatal("actual unique borrowed header observation")}
    var indexSource *ast.IndexExpr
    indexCount:=0
    ast.Inspect(lookup.Body,func(n ast.Node)bool{
        ix,ok:=n.(*ast.IndexExpr)
        if ok&&ix.X==fieldSource{indexSource=ix;indexCount++}
        return true
    })
    if indexCount!=1||indexSource==nil{t.Fatal("actual one selected source owner index")}
    var indexed IRPlaceID
    indexedCount:=0
    for _,pl:=range lookup.Places[1:]{
        if pl.Kind==IRPlaceIndex&&pl.Span==p.SpanNode(indexSource){
            if pl.Base!=headerValue||pl.Parent!=0||pl.Index==0{t.Fatal("actual borrowed field header sampled for index")}
            indexed=pl.ID;indexedCount++
        }
    }
    if indexedCount!=1||indexed==0{t.Fatal("actual one addressable borrowed indexed place")}
    addresses:=0
    for _,block:=range lookup.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Op!=IRAddress||len(i.Places)!=1||i.Places[0]!=indexed{continue}
        if len(i.Results)!=1||j+1>=len(block.Instrs){t.Fatal("actual evaluated owner receiver address")}
        method:=block.Instrs[j+1]
        if method.Op!=IRMethodRef||len(method.Inputs)!=1||method.Inputs[0]!=i.Results[0]||
            method.Symbol==0||int(method.Symbol)>=len(p.Symbols){t.Fatal("actual immediately bound sampled owner receiver")}
        object,ok:=p.Symbols[method.Symbol].Object.(*types.Func)
        if !ok||object.Name()!="Load"||object.Pkg()!=owner.Origin().Obj().Pkg(){
            t.Fatal("actual checked canonical stock load")
        }
        addresses++
    }}
    if addresses!=1{t.Fatal("actual unique selected borrowed method address")}
    if e=verifyTypedIRFunction(p,main);e!=nil{t.Fatal("actual caller local IR",e)}
    if e=verifyTypedIRFunction(p,lookup);e!=nil{t.Fatal("actual helper local IR",e)}
    info:=caller.Package.Info
    sourceCalls:=map[IRSpan]*ast.CallExpr{}
    ast.Inspect(main.Body,func(n ast.Node)bool{
        call,ok:=n.(*ast.CallExpr)
        if !ok{return true}
        ident,ok:=call.Fun.(*ast.Ident)
        if !ok||info.Uses[ident]!=target.Origin{return true}
        if len(call.Args)!=1||sourceCalls[p.SpanNode(call)]!=nil{t.Fatal("actual selected direct source caller")}
        sourceCalls[p.SpanNode(call)]=call
        return true
    })
    if len(sourceCalls)!=2{t.Fatal("actual two distinct direct source call sites")}
    usedSites:=map[IRSpan]bool{}
    callerSlots:=map[IRSymbolID]bool{}
    candidateFailureSpans:=map[IRSpan]bool{p.SpanNode(lookup.Decl):true}
    callCount:=0
    for _,block:=range main.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Op!=IRCall||i.Instance!=lookup.Instance{continue}
        call:=sourceCalls[i.Span]
        if call==nil||usedSites[i.Span]||i.Symbol!=lookup.Symbol||i.Callee!=0||
            !typedIRDiagnosticDirectCallSource(b,main,i,target)||len(i.Inputs)!=1||len(i.Results)!=1{
            t.Fatal("actual exact source and typed direct call binding")
        }
        arg,ok:=call.Args[0].(*ast.Ident)
        if !ok{t.Fatal("actual single direct caller source argument")}
        obj,ok:=info.Uses[arg].(*types.Var)
        if !ok||!types.Identical(obj.Type(),formal.Type()){t.Fatal("actual typed caller root object")}
        rootSlot:=b.locals[main.Instance][obj]
        if rootSlot==0||int(rootSlot)>=len(p.Symbols)||p.Symbols[rootSlot].Object!=obj||callerSlots[rootSlot]{
            t.Fatal("actual distinct checked caller local root slots")
        }
        producers:=0
        for k,op:=range block.Instrs{
            if op.Op!=IRLoad||len(op.Results)!=1||op.Results[0]!=i.Inputs[0]{continue}
            if k>=j||op.Span!=p.SpanNode(arg)||len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(main.Places){
                t.Fatal("actual sampled caller root before direct call")
            }
            pl:=main.Places[op.Places[0]]
            if pl.Kind!=IRPlaceSymbol||pl.Symbol!=rootSlot||pl.Span!=op.Span||pl.Parent!=0||pl.Base!=0{
                t.Fatal("actual exact original root load place")
            }
            producers++
        }
        if producers!=1{t.Fatal("actual unique caller argument load")}
        candidateFailureSpans[p.SpanNode(arg)]=true
        usedSites[i.Span]=true;callerSlots[rootSlot]=true;callCount++
    }}
    if callCount!=2||len(usedSites)!=2||len(callerSlots)!=2{t.Fatal("actual complete direct-call/caller-root census")}
    refs:=0
    for ident,obj:=range info.Uses{if obj==target.Origin{
        matched:=false
        for _,call:=range sourceCalls{if call.Fun==ident{matched=true;break}}
        if !matched{t.Fatal("actual checked target has a non-direct source reference")};refs++
    }}
    if refs!=2{t.Fatal("actual checked target original source reference census")}
    for _,f:=range p.Functions{if f!=main{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
        if i.Instance==lookup.Instance{t.Fatal("unexpected actual other-frame target route")}
    }}}}
    deps,e:=typedIRDiagnosticDirectDependencies(b,main)
    if e!=nil{t.Fatal("actual compile-body direct dependency identities",e)}
    known:=0
    for _,edge:=range deps.Known{
        if edge.Kind=="direct_call"&&edge.Target.Instance==lookup.Instance&&usedSites[edge.Span]{known++}
    }
    if known!=2{t.Fatal("actual known source direct-call edges",known)}
    inventory,e:=collectTypedIRInterfaceInventory(p,b)
    if e!=nil{t.Fatal("actual ordinary interface inventory",e)}
    roots,e:=inventory.localRoots()
    if e!=nil||len(roots)!=0{t.Fatal("unexpected dynamic or extra source roots",e)}
    q,e:=inventory.finish()
    if e!=nil{t.Fatal("actual ordinary interface plan",e)}
    _,e=prepareTypedIRStock(q,b)
    var located *irRustError
    if e==nil||!errors.As(e,&located)||located==nil||len(p.Compiler.files["src/main.rs"])!=0||
        located.Error()!=typedIRAtomicPointerFieldSliceSourceRefusal||!candidateFailureSpans[located.span]{
        t.Fatal("expected actual stock borrow refusal at exact original caller argument or helper declaration",e)
    }
}

// Keep type inspection safe for a malformed checker result.
func typedIRDirectBorrowHeaderElementNamed(slice *types.Slice)(*types.Named,bool){
    if slice==nil{return nil,false}
    named,ok:=slice.Elem().(*types.Named)
    return named,ok
}
