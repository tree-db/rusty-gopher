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

// Distinct ordinary source-only measurement of the direct method
// receiver borrow boundary. An actual checked bound method and sampled
// receiver lower to ordinary typed IR; that does not itself grant the
// stock provider a borrowed owner-container receiver. No command is
// emitted or executed by this measurement.
func TestTypedIRSequentialAtomicPointerStableMethodBorrowCurrentBoundary(t *testing.T){
    typedIRConstantEarlyReturnRequireAtomicProfile(t,false)
    root:=t.TempDir()
    source:="package main\nimport \"sync/atomic\"\ntype Item struct{v int}\ntype Shelf struct{cells []atomic.Pointer[Item]}\n"+
        "func(s *Shelf) current()*Item{return s.cells[1].Load()}\n"+
        "func main(){first:=&Shelf{cells:make([]atomic.Pointer[Item],2)};second:=&Shelf{cells:make([]atomic.Pointer[Item],3)};"+
        "a:=&Item{v:17};b:=&Item{v:29};first.cells[1].Store(a);second.cells[1].Store(b);"+
        "println(first.current()==a,second.current()==b)}\n"
    if e:=os.WriteFile(filepath.Join(root,"go.mod"),[]byte("module example.test/sealedmethodreceiver\n\ngo 1.26.0\n"),0600);e!=nil{t.Fatal(e)}
    if e:=os.WriteFile(filepath.Join(root,"main.go"),[]byte(source),0600);e!=nil{t.Fatal(e)}
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil{
        t.Fatal("actual ordinary method receiver source",e)
    }
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil||b.Graph.archiveCutObservation!=nil||b.Graph.manualPlan!=nil{
        t.Fatal("actual ordinary method receiver graph",e)
    }
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual ordinary method receiver local bodies",e)}
    var main,method *IRFunction
    for _,f:=range p.Functions{
        if f==nil||f.Decl==nil||f.Decl.Name==nil{continue}
        switch f.Decl.Name.Name{
        case "main":if main!=nil{t.Fatal("ambiguous checked caller")};main=f
        case "current":if method!=nil{t.Fatal("ambiguous checked method")};method=f
        }
    }
    if main==nil||method==nil||main==method||main.Closure!=0||method.Closure!=0||method.Receiver==0||
        len(method.Params)!=0||len(method.Captures)!=0||len(method.CapturedCells)!=0{
        t.Fatal("actual distinct ordinary source caller and local receiver method")
    }
    caller,target:=b.Graph.Instance(main.Instance),b.Graph.Instance(method.Instance)
    if caller==nil||target==nil||caller.Decl!=main.Decl||target.Decl!=method.Decl||target.External||
        target.Origin==nil||target.Signature==nil||target.Signature.Recv()==nil||target.Signature.Params().Len()!=0||
        target.Signature.Results().Len()!=1||caller.Package==nil||caller.Package.Info==nil||target.Package!=caller.Package||
        target.Package.Info.Defs[method.Decl.Name]!=target.Origin{t.Fatal("actual checked ordinary receiver method target")}
    info:=caller.Package.Info
    receiver:=target.Signature.Recv()
    if method.Decl.Recv==nil||len(method.Decl.Recv.List)!=1||len(method.Decl.Recv.List[0].Names)!=1||
        info.Defs[method.Decl.Recv.List[0].Names[0]]!=receiver||int(method.Receiver)>=len(p.Symbols)||
        p.Symbols[method.Receiver].Object!=receiver||b.locals[method.Instance][receiver]!=method.Receiver{
        t.Fatal("actual original checked receiver object and exact IR receiver slot")
    }
    ptr,ok:=receiver.Type().(*types.Pointer)
    if !ok{t.Fatal("actual ordinary receiver pointer")}
    record,ok:=ptr.Elem().(*types.Named)
    if !ok||record.Obj().Pkg()!=caller.Package.Type{t.Fatal("actual original nominal receiver record")}
    shape,ok:=record.Underlying().(*types.Struct)
    if !ok||shape.NumFields()!=1{t.Fatal("actual one selected owner slice field")}
    field:=shape.Field(0)
    header,ok:=field.Type().(*types.Slice)
    if !ok{t.Fatal("actual owner header")}
    element,ok:=header.Elem().(*types.Named)
    if !ok||element.Origin().Obj().Pkg()==nil||element.Origin().Obj().Pkg().Path()!="sync/atomic"||
        element.Origin().Obj().Name()!="Pointer"||element.TypeArgs().Len()!=1||
        types.Identical(element.TypeArgs().At(0),record)||
        !types.Identical(target.Signature.Results().At(0).Type(),types.NewPointer(element.TypeArgs().At(0))){
        t.Fatal("actual nonrecursive stock owner and ordinary pointee")
    }
    if e=verifyTypedIRFunction(p,main);e!=nil{t.Fatal("actual checked caller local IR",e)}
    if e=verifyTypedIRFunction(p,method);e!=nil{t.Fatal("actual checked receiver method local IR",e)}
    // The helper's original checked receiver, exact indexed literal,
    // invoked method value and ordinary returned result are distinct
    // from the later caller-side borrowing admission.
    if len(method.Body.List)!=1{t.Fatal("actual direct returned source load")}
    ret,ok:=method.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{t.Fatal("actual returned source result")}
    loadCall,ok:=ret.Results[0].(*ast.CallExpr)
    if !ok||len(loadCall.Args)!=0||loadCall.Ellipsis.IsValid(){t.Fatal("actual returned canonical source call")}
    loadSelector,ok:=loadCall.Fun.(*ast.SelectorExpr)
    if !ok{t.Fatal("actual selected owner method")}
    loadSelection:=info.Selections[loadSelector]
    if loadSelection==nil||loadSelection.Kind()!=types.MethodVal||loadSelection.Obj().Name()!="Load"||
        loadSelection.Obj().Pkg()!=element.Origin().Obj().Pkg(){t.Fatal("actual canonical source Load")}
    index,ok:=loadSelector.X.(*ast.IndexExpr)
    if !ok||!types.Identical(info.TypeOf(index),element){t.Fatal("actual source owner index")}
    selector,ok:=index.X.(*ast.SelectorExpr)
    if !ok{t.Fatal("actual selected receiver field")}
    base,ok:=selector.X.(*ast.Ident)
    selection:=info.Selections[selector]
    if !ok||info.Uses[base]!=receiver||selection==nil||selection.Kind()!=types.FieldVal||
        len(selection.Index())!=1||selection.Index()[0]!=0||selection.Obj()!=field{
        t.Fatal("actual source field of checked receiver")
    }
    literal,ok:=index.Index.(*ast.BasicLit)
    if !ok||literal.Kind!=token.INT{t.Fatal("actual source literal index")}
    cv:=info.Types[literal].Value
    if cv==nil||cv.Kind()!=constant.Int{t.Fatal("actual checked source integer index")}
    n,ok:=constant.Int64Val(cv)
    if !ok||n!=1{t.Fatal("actual source index one")}
    entry:=method.Blocks[method.Entry]
    if len(entry.Instrs)!=6{t.Fatal("actual one receiver field indexed method invocation",len(entry.Instrs))}
    rload,headerLoad,idx,address,mref,invoke:=entry.Instrs[0],entry.Instrs[1],entry.Instrs[2],
        entry.Instrs[3],entry.Instrs[4],entry.Instrs[5]
    if rload.Op!=IRLoad||rload.Span!=p.SpanNode(base)||len(rload.Results)!=1||len(rload.Places)!=1||
        rload.Places[0]==0||int(rload.Places[0])>=len(method.Places){t.Fatal("actual sampled receiver slot load")}
    rplace:=method.Places[rload.Places[0]]
    if rplace.Kind!=IRPlaceSymbol||rplace.Symbol!=method.Receiver||rplace.Parent!=0||rplace.Base!=0||
        rplace.Span!=rload.Span{t.Fatal("actual original receiver slot place")}
    if headerLoad.Op!=IRLoad||headerLoad.Span!=p.SpanNode(selector)||len(headerLoad.Results)!=1||
        len(headerLoad.Places)!=1||headerLoad.Places[0]==0||int(headerLoad.Places[0])>=len(method.Places){
        t.Fatal("actual selected header load")
    }
    fieldPlace:=method.Places[headerLoad.Places[0]]
    if fieldPlace.Kind!=IRPlaceField||len(fieldPlace.Field)!=1||fieldPlace.Field[0]!=0||
        fieldPlace.Parent==0||int(fieldPlace.Parent)>=len(method.Places)||fieldPlace.Base!=0||
        fieldPlace.Span!=headerLoad.Span{t.Fatal("actual selected owner field place")}
    deref:=method.Places[fieldPlace.Parent]
    if deref.Kind!=IRPlaceDeref||deref.Base!=rload.Results[0]||deref.Parent!=0||
        deref.Span!=fieldPlace.Span{t.Fatal("actual receiver dereference from original slot")}
    if idx.Op!=IRConst||idx.Span!=p.SpanNode(literal)||idx.Constant==nil||idx.Constant.Kind()!=constant.Int||
        !constant.Compare(idx.Constant,token.EQL,cv)||len(idx.Results)!=1{t.Fatal("actual checked literal-one IR constant")}
    if address.Op!=IRAddress||address.Span!=p.SpanNode(loadSelector)||len(address.Results)!=1||len(address.Places)!=1||
        address.Places[0]==0||int(address.Places[0])>=len(method.Places){t.Fatal("actual sampled owner element address")}
    indexed:=method.Places[address.Places[0]]
    if indexed.Kind!=IRPlaceIndex||indexed.Base!=headerLoad.Results[0]||indexed.Index!=idx.Results[0]||
        indexed.Parent!=0||indexed.Span!=p.SpanNode(index){t.Fatal("actual selected same header and literal index")}
    selectedLoad,ok:=loadSelection.Obj().(*types.Func)
    if !ok||mref.Op!=IRMethodRef||mref.Span!=address.Span||len(mref.Results)!=1||len(mref.Inputs)!=1||
        mref.Inputs[0]!=address.Results[0]||mref.Symbol==0||int(mref.Symbol)>=len(p.Symbols)||
        p.Symbols[mref.Symbol].Object!=selectedLoad.Origin(){t.Fatal("actual bound canonical selected Load")}
    if invoke.Op!=IRCall||invoke.Span!=p.SpanNode(loadCall)||invoke.Callee!=mref.Results[0]||
        invoke.Symbol!=0||invoke.Instance!=0||len(invoke.Inputs)!=0||len(invoke.Results)!=1||
        entry.Term.Kind!=IRReturn||entry.Term.UseResultSlots||entry.Term.Span!=p.SpanNode(ret)||
        len(entry.Term.Inputs)!=1||entry.Term.Inputs[0]!=invoke.Results[0]{t.Fatal("actual invoked selected Load is returned")}
    // Both independent callers must sample their actual original typed
    // receiver before forming and invoking the checked local method.
    // Verify the original roots even though the stock provider will
    // deliberately refuse this borrowed-receiver form.
    sourceCalls:=map[IRSpan]*ast.CallExpr{}
    sourceSelectors:=map[IRSpan]*ast.SelectorExpr{}
    definitions:=map[*types.Var]*ast.AssignStmt{}
    ast.Inspect(main.Body,func(node ast.Node)bool{
        switch x:=node.(type){
        case *ast.AssignStmt:
            if x.Tok!=token.DEFINE||len(x.Lhs)!=1||len(x.Rhs)!=1{return true}
            id,ok:=x.Lhs[0].(*ast.Ident)
            if !ok{return true}
            obj,ok:=info.Defs[id].(*types.Var)
            if ok&&types.Identical(obj.Type(),receiver.Type()){
                if definitions[obj]!=nil{t.Fatal("duplicate actual root definition")}
                definitions[obj]=x
            }
        case *ast.CallExpr:
            fun,ok:=x.Fun.(*ast.SelectorExpr)
            if !ok{return true}
            sel:=info.Selections[fun]
            if sel==nil{return true}
            selected,ok:=sel.Obj().(*types.Func)
            if !ok||selected.Origin()!=target.Origin{return true}
            if sel.Kind()!=types.MethodVal||len(x.Args)!=0||x.Ellipsis.IsValid()||sourceCalls[p.SpanNode(x)]!=nil||
                sourceSelectors[p.SpanNode(fun)]!=nil{t.Fatal("actual distinct direct source receiver call")}
            sourceCalls[p.SpanNode(x)]=x;sourceSelectors[p.SpanNode(fun)]=fun
        }
        return true
    })
    if len(sourceCalls)!=2||len(sourceSelectors)!=2||len(definitions)!=2{t.Fatal("actual two direct receiver calls and roots")}
    // Every actual checked graph reference to this original method
    // must be one of the selected direct source receiver sites.
    refs:=0
    for instance,rows:=range b.Graph.refs{for expression,ref:=range rows{
        if ref.Origin!=target.Origin&&ref.Instance!=method.Instance{continue}
        selector,ok:=expression.(*ast.SelectorExpr)
        if instance!=main.Instance||!ok||sourceSelectors[p.SpanNode(selector)]!=selector{
            t.Fatal("unexpected actual source method target expression/owner")
        }
        // The reference's Indirect field is the Go checker's method
        // selection indirection, not a dynamic callable classification.
        // Authenticate it to the original checked selection rather
        // than presuming a pointer receiver selection has false.
        checked:=info.Selections[selector]
        if checked==nil||checked.Kind()!=types.MethodVal||ref.Selection!=checked||
            ref.Origin!=target.Origin||ref.Instance!=method.Instance||ref.Kind!=typedIRBoundMethod||
            ref.DynamicInterface||ref.Indirect!=checked.Indirect()||ref.Closure!=0||
            ref.ReceiverMode!=typedIRPointerReceiver||ref.ReceiverBase!=selector.X||len(ref.ReceiverPath)!=0||
            !types.Identical(ref.ReceiverType,receiver.Type())||!types.Identical(ref.DeclaredReceiver,receiver.Type()){
            t.Fatalf("different actual checked original pointer method selection: kind=%v indirection=%v checker=%v receiver=%v",
                ref.Kind,ref.Indirect,checked,ref.ReceiverMode)
        }
        refs++
    }}
    if refs!=2{t.Fatal("actual complete direct source method reference census",refs)}
    slots:=map[IRSymbolID]bool{}
    roots,backings:=map[IRValueID]bool{},map[IRValueID]bool{}
    literalRoots:=map[*ast.UnaryExpr]bool{}
    makeRoots:=map[*ast.CallExpr]bool{}
    failures:=map[IRSpan]bool{p.SpanNode(method.Decl):true}
    lengthSet:=map[int64]bool{}
    usedCalls:=map[IRSpan]bool{}
    countCalls:=0
    for _,block:=range main.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Op!=IRMethodRef||i.Instance!=method.Instance{continue}
        sourceSelector:=sourceSelectors[i.Span]
        if sourceSelector==nil||i.Symbol!=method.Symbol||len(i.Inputs)!=1||len(i.Results)!=1||j<1||j+1>=len(block.Instrs){
            t.Fatal("actual checked local method reference")
        }
        ref,ok:=b.Graph.Resolve(main.Instance,sourceSelector)
        if !ok||ref.Kind!=typedIRBoundMethod||ref.Origin!=target.Origin||ref.Instance!=method.Instance||
            ref.DynamicInterface||ref.ReceiverMode!=typedIRPointerReceiver||ref.ReceiverBase!=sourceSelector.X||
            len(ref.ReceiverPath)!=0||ref.Selection!=info.Selections[sourceSelector]||ref.Selection==nil||
            ref.Indirect!=ref.Selection.Indirect()||!types.Identical(ref.ReceiverType,receiver.Type())||
            !types.Identical(ref.DeclaredReceiver,receiver.Type()){
            t.Fatal("actual original local receiver method selection")
        }
        id,ok:=sourceSelector.X.(*ast.Ident)
        if !ok{t.Fatal("actual source local pointer receiver")}
        obj,ok:=info.Uses[id].(*types.Var)
        if !ok||!types.Identical(obj.Type(),receiver.Type()){t.Fatal("actual typed caller root")}
        slot:=b.locals[main.Instance][obj]
        if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=obj||slots[slot]{
            t.Fatal("actual distinct caller receiver slots")
        }
        sample:=block.Instrs[j-1]
        if sample.Op!=IRLoad||sample.Span!=i.Span||len(sample.Results)!=1||sample.Results[0]!=i.Inputs[0]||
            len(sample.Places)!=1||sample.Places[0]==0||int(sample.Places[0])>=len(main.Places){
            t.Fatal("actual receiver sampled before bound method")
        }
        samplePlace:=main.Places[sample.Places[0]]
        if samplePlace.Kind!=IRPlaceSymbol||samplePlace.Symbol!=slot||samplePlace.Span!=p.SpanNode(id)||
            samplePlace.Parent!=0||samplePlace.Base!=0{t.Fatal("actual original local receiver sample place")}
        call:=block.Instrs[j+1]
        srcCall:=sourceCalls[call.Span]
        if srcCall==nil||usedCalls[call.Span]||srcCall.Fun!=sourceSelector||call.Op!=IRCall||call.Callee!=i.Results[0]||
            call.Symbol!=0||call.Instance!=0||len(call.Inputs)!=0||len(call.Results)!=1{
            t.Fatal("actual invocation of sampled original local method")
        }
        decl:=definitions[obj]
        if decl==nil{t.Fatal("actual source initialization of sampled receiver")}
        lhs,ok:=decl.Lhs[0].(*ast.Ident)
        lit,ok2:=decl.Rhs[0].(*ast.UnaryExpr)
        if !ok||!ok2||info.Defs[lhs]!=obj||lit.Op!=token.AND||literalRoots[lit]||
            !types.Identical(info.TypeOf(lit),receiver.Type()){t.Fatal("actual independent source pointer composite")}
        composite,ok:=lit.X.(*ast.CompositeLit)
        if !ok||!types.Identical(info.TypeOf(composite),record)||len(composite.Elts)!=1{t.Fatal("actual receiver literal")}
        kv,ok:=composite.Elts[0].(*ast.KeyValueExpr)
        if !ok{t.Fatal("actual keyed receiver field")}
        key,ok:=kv.Key.(*ast.Ident)
        makeCall,ok2:=kv.Value.(*ast.CallExpr)
        if !ok||!ok2||info.Uses[key]!=field||makeRoots[makeCall]||len(makeCall.Args)!=2||
            !types.Identical(info.TypeOf(makeCall),header)||!info.Types[makeCall.Args[0]].IsType()||
            !types.Identical(info.TypeOf(makeCall.Args[0]),header)||makeCall.Ellipsis.IsValid(){
            t.Fatal("actual independent source backing initializer")
        }
        makeFun,ok:=makeCall.Fun.(*ast.Ident)
        length:=info.Types[makeCall.Args[1]].Value
        if !ok||info.Uses[makeFun]!=types.Universe.Lookup("make")||length==nil||length.Kind()!=constant.Int{
            t.Fatal("actual canonical source make and length")
        }
        n,ok:=constant.Int64Val(length)
        if !ok||(n!=2&&n!=3)||lengthSet[n]{t.Fatal("actual distinct expected fixed backing lengths")}
        storeAt,stores,declares:=-1,0,0
        for _,bb:=range main.Blocks[1:]{for k,op:=range bb.Instrs{
            if op.Op==IRDeclare&&op.Symbol==slot{declares++}
            for _,placeID:=range op.Places{
                if placeID==0||int(placeID)>=len(main.Places){t.Fatal("invalid checked caller place")}
                pl:=main.Places[placeID]
                if pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot{continue}
                if op.Op==IRLoad{continue}
                if op.Op!=IRStore||bb.ID!=block.ID||k>=j-1||op.Span!=p.SpanNode(decl)||pl.Span!=p.SpanNode(lhs)||
                    len(op.Places)!=1||len(op.Inputs)!=1{t.Fatal("actual caller receiver slot rewritten or escaped")}
                storeAt=k;stores++
            }
        }}
        if stores!=1||declares!=1||storeAt<4{t.Fatal("actual original caller initializer census")}
        st,d,c,m,l:=block.Instrs[storeAt],block.Instrs[storeAt-1],block.Instrs[storeAt-2],
            block.Instrs[storeAt-3],block.Instrs[storeAt-4]
        if d.Op!=IRDeclare||d.Symbol!=slot||d.Type!=p.Symbols[slot].Type||d.Span!=st.Span||c.Op!=IRComposite||
            c.Span!=p.SpanNode(lit)||c.Type!=d.Type||len(c.Results)!=1||len(c.Inputs)!=1||
            len(c.CompositeKeys)!=1||len(c.CompositeKeys[0])!=1||c.CompositeKeys[0][0]!=0||
            st.Inputs[0]!=c.Results[0]||roots[c.Results[0]]{t.Fatal("actual distinct receiver pointer allocation")}
        if m.Op!=IRMake||m.Span!=p.SpanNode(makeCall)||m.Symbol==0||int(m.Symbol)>=len(p.Symbols)||
            p.Symbols[m.Symbol].Object!=types.Universe.Lookup("make")||m.Type==0||int(m.Type)>=len(p.Types)||
            !types.Identical(p.Types[m.Type].Go,header)||len(m.Inputs)!=1||len(m.Results)!=1||m.Spread||
            c.Inputs[0]!=m.Results[0]||backings[m.Results[0]]{t.Fatal("actual distinct fixed backing allocation")}
        if l.Op!=IRConst||l.Span!=p.SpanNode(makeCall.Args[1])||l.Constant==nil||l.Constant.Kind()!=constant.Int||
            !constant.Compare(l.Constant,token.EQL,length)||len(l.Results)!=1||m.Inputs[0]!=l.Results[0]{
            t.Fatal("actual source checked receiver backing length")
        }
        slots[slot]=true;roots[c.Results[0]]=true;backings[m.Results[0]]=true
        literalRoots[lit]=true;makeRoots[makeCall]=true;failures[p.SpanNode(sourceSelector)]=true
        lengthSet[n]=true;usedCalls[call.Span]=true
        countCalls++
    }}
    if countCalls!=2||len(slots)!=2||len(roots)!=2||len(backings)!=2||len(literalRoots)!=2||len(makeRoots)!=2||
        len(usedCalls)!=2||!lengthSet[2]||!lengthSet[3]{
        t.Fatal("actual complete distinct direct receiver and backing census")
    }
    routeCount:=0
    for _,f:=range p.Functions{for _,bb:=range f.Blocks[1:]{for _,op:=range bb.Instrs{
        if op.Instance!=method.Instance&&op.Symbol!=method.Symbol{continue}
        if f!=main||op.Op!=IRMethodRef||op.Instance!=method.Instance||op.Symbol!=method.Symbol||
            sourceSelectors[op.Span]==nil{t.Fatal("unexpected actual IR method target route")}
        routeCount++
    }}}
    if routeCount!=2{t.Fatal("actual complete IR method target route census")}
    inventory,e:=collectTypedIRInterfaceInventory(p,b)
    if e!=nil{t.Fatal("actual ordinary interface inventory",e)}
    extra,e:=inventory.localRoots()
    if e!=nil||len(extra)!=0{t.Fatal("unexpected extra ordinary receiver roots",e)}
    q,e:=inventory.finish()
    if e!=nil{t.Fatal("actual ordinary checked interface plan",e)}
    _,e=prepareTypedIRStock(q,b)
    var located *irRustError
    if e==nil||!errors.As(e,&located)||located==nil||
        located.Error()!=typedIRAtomicPointerFieldSliceSourceRefusal||!failures[located.span]||
        len(p.Compiler.files["src/main.rs"])!=0{
        t.Fatal("expected actual located stock borrowed receiver refusal, not successful provider qualification",e)
    }
}
