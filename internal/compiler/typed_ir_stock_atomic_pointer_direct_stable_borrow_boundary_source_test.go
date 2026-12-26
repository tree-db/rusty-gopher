package compiler

import (
    "errors"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

// Independent ordinary source-only admission of the sealed direct-call
// stable-container borrow. The two actual fresh caller roots are both
// authenticated before the checked literal bound of the borrowed helper.
// This test emits the ordinary checked Rust source; it never runs the
// Go or Rust command.
func TestTypedIRSequentialAtomicPointerDirectStableBorrowSource(t *testing.T){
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
    // The selected index is the actual evaluated source literal 1,
    // not merely a nonzero value ID in the IR.
    literal,ok:=ast.Unparen(indexSource.Index).(*ast.BasicLit)
    if !ok||literal.Kind!=token.INT{t.Fatal("actual checked literal source index")}
    indexConstant:=target.Package.Info.Types[literal].Value
    if indexConstant==nil||indexConstant.Kind()!=constant.Int{t.Fatal("actual original checked integer index constant")}
    n,ok:=constant.Int64Val(indexConstant)
    if !ok||n!=1{t.Fatal("actual original checked literal index is not one")}
    indexValue:=lookup.Places[indexed].Index
    var indexBlock IRBlockID
    indexAt,indexProducers:=-1,0
    for _,block:=range lookup.Blocks[1:]{for j,i:=range block.Instrs{
        if len(i.Results)!=1||i.Results[0]!=indexValue{continue}
        if i.Op!=IRConst||i.Span!=p.SpanNode(literal)||i.Constant==nil||i.Constant.Kind()!=constant.Int||
            !constant.Compare(i.Constant,token.EQL,indexConstant)||len(i.Inputs)!=0||len(i.Places)!=0{
            t.Fatal("actual indexed place lacks its original checked literal-one IR producer")
        }
        indexBlock,indexAt=block.ID,j;indexProducers++
    }}
    if indexProducers!=1{t.Fatal("actual unique selected literal index producer")}
    var loadCall *ast.CallExpr
    var loadSelector *ast.SelectorExpr
    var sourceReturn *ast.ReturnStmt
    returns:=0
    ast.Inspect(lookup.Body,func(n ast.Node)bool{
        ret,ok:=n.(*ast.ReturnStmt)
        if !ok{return true}
        if len(ret.Results)!=1{t.Fatal("actual checked helper result arity")}
        call,ok:=ret.Results[0].(*ast.CallExpr)
        if !ok||len(call.Args)!=0||call.Ellipsis.IsValid(){t.Fatal("actual checked helper return call")}
        selector,ok:=call.Fun.(*ast.SelectorExpr)
        if !ok||selector.X!=indexSource{t.Fatal("actual checked selected indexed method call")}
        selection:=target.Package.Info.Selections[selector]
        if selection==nil||selection.Kind()!=types.MethodVal||selection.Obj().Pkg()!=owner.Origin().Obj().Pkg()||
            selection.Obj().Name()!="Load"{t.Fatal("actual checked canonical indexed Load call")}
        loadCall,loadSelector,sourceReturn=call,selector,ret;returns++
        return true
    })
    if returns!=1||loadCall==nil||loadSelector==nil||sourceReturn==nil{t.Fatal("actual unique checked returned indexed Load")}
    addresses:=0
    for _,block:=range lookup.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Op!=IRAddress||len(i.Places)!=1||i.Places[0]!=indexed{continue}
        if len(i.Results)!=1||j+2>=len(block.Instrs)||block.ID!=indexBlock||j<=indexAt||
            i.Span!=p.SpanNode(loadSelector){t.Fatal("actual evaluated owner receiver address")}
        method:=block.Instrs[j+1]
        if method.Op!=IRMethodRef||method.Span!=p.SpanNode(loadSelector)||len(method.Inputs)!=1||method.Inputs[0]!=i.Results[0]||
            len(method.Results)!=1||method.Symbol==0||int(method.Symbol)>=len(p.Symbols){
            t.Fatal("actual immediately bound sampled owner receiver")
        }
        object,ok:=p.Symbols[method.Symbol].Object.(*types.Func)
        selected,ok2:=target.Package.Info.Selections[loadSelector].Obj().(*types.Func)
        if !ok||!ok2||object!=selected.Origin()||object.Name()!="Load"||object.Pkg()!=owner.Origin().Obj().Pkg(){
            t.Fatal("actual checked canonical stock load")
        }
        call:=block.Instrs[j+2]
        if call.Op!=IRCall||call.Span!=p.SpanNode(loadCall)||call.Callee!=method.Results[0]||
            call.Symbol!=0||call.Instance!=0||len(call.Inputs)!=0||len(call.Results)!=1{
            t.Fatal("actual selected sampled method is not the invoked Load")
        }
        if block.Term.Kind!=IRReturn||block.Term.Span!=p.SpanNode(sourceReturn)||block.Term.UseResultSlots||
            len(block.Term.Inputs)!=1||block.Term.Inputs[0]!=call.Results[0]{
            t.Fatal("actual helper does not return the exact invoked Load result")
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
    rootDecls:=map[*types.Var]*ast.AssignStmt{}
    ast.Inspect(main.Body,func(n ast.Node)bool{
        assign,ok:=n.(*ast.AssignStmt)
        if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return true}
        id,ok:=assign.Lhs[0].(*ast.Ident)
        if !ok{return true}
        object,ok:=info.Defs[id].(*types.Var)
        if !ok||!types.Identical(object.Type(),formal.Type()){return true}
        if rootDecls[object]!=nil{t.Fatal("actual duplicate original caller root declaration")}
        rootDecls[object]=assign
        return true
    })
    if len(rootDecls)!=2{t.Fatal("actual distinct original caller root declarations")}
    rootLiterals:=map[*ast.UnaryExpr]bool{}
    rootMakes:=map[*ast.CallExpr]bool{}
    rootPointers,rootBackings:=map[IRValueID]bool{},map[IRValueID]bool{}
    usedSites:=map[IRSpan]bool{}
    callerSlots:=map[IRSymbolID]bool{}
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
        // Rejoin each caller's source-authenticated independent
        // allocation before the sampled direct argument load. The
        // later stock refusal is not evidence of initialization.
        decl:=rootDecls[obj]
        if decl==nil{t.Fatal("actual original caller root lacks source initializer")}
        lhs,ok:=decl.Lhs[0].(*ast.Ident)
        literal,ok2:=decl.Rhs[0].(*ast.UnaryExpr)
        if !ok||!ok2||info.Defs[lhs]!=obj||literal.Op!=token.AND||rootLiterals[literal]||
            !types.Identical(info.TypeOf(literal),formal.Type()){
            t.Fatal("actual exact independent caller pointer composite source")
        }
        composite,ok:=literal.X.(*ast.CompositeLit)
        if !ok||!types.Identical(info.TypeOf(composite),record)||len(composite.Elts)!=1{
            t.Fatal("actual original nominal caller root composite")
        }
        keyed,ok:=composite.Elts[0].(*ast.KeyValueExpr)
        if !ok{t.Fatal("actual keyed original caller owner-slice initializer")}
        key,ok:=keyed.Key.(*ast.Ident)
        makeCall,ok2:=keyed.Value.(*ast.CallExpr)
        if !ok||!ok2||info.Uses[key]!=field||rootMakes[makeCall]||len(makeCall.Args)!=2||
            makeCall.Ellipsis.IsValid()||!types.Identical(info.TypeOf(makeCall),header)||
            !info.Types[makeCall.Args[0]].IsType()||!types.Identical(info.TypeOf(makeCall.Args[0]),header){
            t.Fatal("actual checked caller owner-slice make initializer")
        }
        makeFun,ok:=makeCall.Fun.(*ast.Ident)
        length:=info.Types[makeCall.Args[1]].Value
        if !ok||info.Uses[makeFun]!=types.Universe.Lookup("make")||length==nil||length.Kind()!=constant.Int{
            t.Fatal("actual canonical caller slice allocation and checked length")
        }
        count,ok:=constant.Int64Val(length)
        if !ok||count!=2{t.Fatal("actual independently initialized caller backing length")}
        storeAt,stores,declares:=-1,0,0
        for _,allBlock:=range main.Blocks[1:]{for k,op:=range allBlock.Instrs{
            if op.Op==IRDeclare&&op.Symbol==rootSlot{declares++}
            for _,id:=range op.Places{
                if id==0||int(id)>=len(main.Places){t.Fatal("invalid actual caller place")}
                pl:=main.Places[id]
                if pl.Kind!=IRPlaceSymbol||pl.Symbol!=rootSlot{continue}
                if op.Op==IRLoad{continue}
                if op.Op!=IRStore||allBlock.ID!=block.ID||k>=j||len(op.Places)!=1||len(op.Inputs)!=1||
                    op.Span!=p.SpanNode(decl)||pl.Span!=p.SpanNode(lhs)||pl.Parent!=0||pl.Base!=0||pl.Index!=0{
                    t.Fatal("caller root has a later rewrite or unproved actual use")
                }
                stores++;storeAt=k
            }
        }}
        if stores!=1||declares!=1||storeAt<4{t.Fatal("actual unique original caller root initialization")}
        initStore,declare,actualComposite:=block.Instrs[storeAt],block.Instrs[storeAt-1],block.Instrs[storeAt-2]
        actualMake,actualLength:=block.Instrs[storeAt-3],block.Instrs[storeAt-4]
        if declare.Op!=IRDeclare||declare.Symbol!=rootSlot||declare.Type!=p.Symbols[rootSlot].Type||declare.Span!=initStore.Span||
            actualComposite.Op!=IRComposite||actualComposite.Span!=p.SpanNode(literal)||actualComposite.Type!=declare.Type||
            len(actualComposite.Results)!=1||len(actualComposite.Inputs)!=1||len(actualComposite.CompositeKeys)!=1||
            len(actualComposite.CompositeKeys[0])!=1||actualComposite.CompositeKeys[0][0]!=0||
            initStore.Inputs[0]!=actualComposite.Results[0]||rootPointers[actualComposite.Results[0]]{
            t.Fatal("actual distinct pointer composite initializes its own caller slot")
        }
        if actualMake.Op!=IRMake||actualMake.Span!=p.SpanNode(makeCall)||actualMake.Symbol==0||
            int(actualMake.Symbol)>=len(p.Symbols)||p.Symbols[actualMake.Symbol].Object!=types.Universe.Lookup("make")||
            actualMake.Type==0||int(actualMake.Type)>=len(p.Types)||!types.Identical(p.Types[actualMake.Type].Go,header)||
            len(actualMake.Inputs)!=1||len(actualMake.Results)!=1||actualMake.Spread||
            actualComposite.Inputs[0]!=actualMake.Results[0]||rootBackings[actualMake.Results[0]]{
            t.Fatal("actual distinct original backing allocation feeds the exact pointer composite")
        }
        if actualLength.Op!=IRConst||actualLength.Span!=p.SpanNode(makeCall.Args[1])||
            actualLength.Constant==nil||actualLength.Constant.Kind()!=constant.Int||
            !constant.Compare(actualLength.Constant,token.EQL,length)||len(actualLength.Results)!=1||
            actualMake.Inputs[0]!=actualLength.Results[0]{
            t.Fatal("actual original checked fixed backing length")
        }
        rootLiterals[literal]=true;rootMakes[makeCall]=true
        rootPointers[actualComposite.Results[0]]=true;rootBackings[actualMake.Results[0]]=true
        producers:=0
        for k,op:=range block.Instrs{
            if op.Op!=IRLoad||len(op.Results)!=1||op.Results[0]!=i.Inputs[0]{continue}
            if k<=storeAt||k>=j||op.Span!=p.SpanNode(arg)||len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(main.Places){
                t.Fatal("actual sampled caller root before direct call")
            }
            pl:=main.Places[op.Places[0]]
            if pl.Kind!=IRPlaceSymbol||pl.Symbol!=rootSlot||pl.Span!=op.Span||pl.Parent!=0||pl.Base!=0{
                t.Fatal("actual exact original root load place")
            }
            producers++
        }
        if producers!=1{t.Fatal("actual unique caller argument load")}
        usedSites[i.Span]=true;callerSlots[rootSlot]=true;callCount++
    }}
    if callCount!=2||len(usedSites)!=2||len(callerSlots)!=2||len(rootLiterals)!=2||len(rootMakes)!=2||
        len(rootPointers)!=2||len(rootBackings)!=2{t.Fatal("actual complete direct-call and distinct backing census")}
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
    stock,e:=prepareTypedIRStock(q,b)
    if e!=nil||stock==nil||stock.atomics==nil{t.Fatal("actual complete sealed stable borrow stock preparation",e)}
    plan,e:=stock.atomics.pointerDirectBorrowPlan()
    if e!=nil||plan==nil{t.Fatal("actual complete independently rejoined direct borrow plan",e)}
    admitted:=plan.formal(lookup)
    callerFrame:=plan.frame(main)
    if admitted==nil||!admitted.sealed||admitted.object!=formal||admitted.slot!=slot||
        admitted.edges!=2||admitted.minLength!=2||callerFrame==nil||len(callerFrame.calls)!=2{
        t.Fatal("actual sealed incoming formal and two independent caller backings")
    }
    // Replacing a checked direct argument by a same-typed dominating
    // SSA value from the other root is structurally valid local IR,
    // but may not borrow that other root at this source call.
    var directCalls []*IRInstr
    for _,block:=range main.Blocks[1:]{for j:=range block.Instrs{
        i:=&block.Instrs[j]
        if i.Op==IRCall&&i.Instance==lookup.Instance{directCalls=append(directCalls,i)}
    }}
    if len(directCalls)!=2||directCalls[0].Inputs[0]==directCalls[1].Inputs[0]{
        t.Fatal("actual two distinct direct argument SSA samples")
    }
    original:=directCalls[1].Inputs[0]
    directCalls[1].Inputs[0]=directCalls[0].Inputs[0]
    structural:=verifyTypedIRFunction(p,main)
    _,mismatch:=stock.atomics.pointerDirectBorrowPlan()
    directCalls[1].Inputs[0]=original
    if structural!=nil||mismatch==nil{
        t.Fatal("valid-IR substituted caller pointer must fail original source/IR borrow proof",structural,mismatch)
    }
    if restored,e:=stock.atomics.pointerDirectBorrowPlan();e!=nil||restored==nil{
        t.Fatal("restored exact caller ownership proof",e)
    }
    roots,e=q.dynamicMethodRoots()
    if e!=nil||len(roots)!=0{t.Fatal("unexpected dynamic borrow target roots",e)}
    if e=b.Graph.AddRoots(roots);e!=nil{t.Fatal(e)}
    if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
    if e=q.bindDynamicMethods(b);e!=nil{t.Fatal(e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual verified sealed ordinary borrow program",e)}
    if e=emitTypedIR(p,q);e!=nil||len(p.Compiler.files["src/main.rs"])==0{
        t.Fatal("actual ordinary sealed direct borrow source emission",e)
    }
}

// Keep type inspection safe for a malformed checker result.
func typedIRDirectBorrowHeaderElementNamed(slice *types.Slice)(*types.Named,bool){
    if slice==nil{return nil,false}
    named,ok:=slice.Elem().(*types.Named)
    return named,ok
}

// Supported direct borrowing must not admit an unknown root, an
// unrelated function-value call, a shorter actual backing at another
// incoming edge, or a writable/escaping borrowed formal. These
// independent valid Go source shapes are checked only, never executed.
func TestTypedIRSequentialAtomicPointerDirectStableBorrowAdjacentRefusals(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    prefix:="package main\nimport \"sync/atomic\"\ntype Item struct{n int}\ntype Rack struct{entries []atomic.Pointer[Item]}\n"
    lookup:="func lookup(r *Rack)*Item{return r.entries[1].Load()}\n"
    init:="left:=&Rack{entries:make([]atomic.Pointer[Item],2)};"
    for _,row:=range []struct{name,helper,body string}{
        {"shorter_second_caller",lookup,init+"right:=&Rack{entries:make([]atomic.Pointer[Item],1)};println(lookup(left)==nil,lookup(right)==nil)"},
        {"unproved_nil_argument",lookup,init+"println(lookup(left)==nil,lookup(nil)==nil)"},
        {"indirect_callable",lookup,init+"f:=lookup;println(f(left)==nil)"},
        {"borrowed_header_rebind","func lookup(r *Rack)*Item{r.entries=make([]atomic.Pointer[Item],2);return r.entries[1].Load()}\n",init+"println(lookup(left)==nil)"},
        {"return_owner_carrier","func lookup(r *Rack)*Rack{return r}\n",init+"println(lookup(left)==left)"},
        {"caller_owner_escape",lookup,init+"var box any=left;println(box!=nil,lookup(left)==nil)"},
    }{
        t.Run(row.name,func(t *testing.T){
            root:=t.TempDir()
            source:=prefix+row.helper+"func main(){"+row.body+"}\n"
            if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/sealeddirectborrownegative\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
            p,_,q,_,e:=typedIRRecursiveAcyclicSourcePrepare(root)
            var located *irRustError
            if p!=nil||q!=nil||e==nil||!errors.As(e,&located)||located==nil||
                located.Error()!=typedIRAtomicPointerFieldSliceSourceRefusal||located.span.File==0||
                located.span.Start<0||located.span.End<=located.span.Start||located.span.End>len(source){
                t.Fatal("expected checked located adjacent direct borrow source refusal before emission",e)
            }
        })
    }
}
