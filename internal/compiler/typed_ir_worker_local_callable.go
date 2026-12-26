package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
)

// Separate source custody for actual generated worker-local bound
// method values. The existing external-native method receipt retains
// its original authority and is never reused for a local target.
func (b *typedIRInstanceBindings) rememberWorkerLocalBoundMethodSite(f *IRFunction,block IRBlockID,index int,expression ast.Expr,ref typedIRCallableRef,result IRValueID){
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||result==0||expression==nil||
        ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||
        (ref.ReceiverMode!=typedIRCopyReceiver&&ref.ReceiverMode!=typedIRPointerReceiver){return}
    target:=b.Graph.Instance(ref.Instance)
    if target==nil||target.External{return}
    if b.workerLocalMethodSites==nil{b.workerLocalMethodSites=map[*IRFunction]map[IRValueID]*typedIRCheckedMethodSite{}}
    sites:=b.workerLocalMethodSites[f]
    if sites==nil{sites=map[IRValueID]*typedIRCheckedMethodSite{};b.workerLocalMethodSites[f]=sites}
    if _,exists:=sites[result];exists{sites[result]=nil;return}
    if block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block||index<0||index>=len(f.Blocks[block].Instrs){sites[result]=nil;return}
    selector,_:=ast.Unparen(expression).(*ast.SelectorExpr)
    i:=f.Blocks[block].Instrs[index]
    if selector==nil||!typedIRCheckedMethodInstructionShape(i)||i.Results[0]!=result{sites[result]=nil;return}
    sites[result]=&typedIRCheckedMethodSite{program:b.Program,bindings:b,function:f,instance:f.Instance,
        parent:b.Graph.Instance(f.Instance),target:target,source:b.Program.SourcePackage(f.Package),
        expression:expression,selector:selector,ref:typedIRMethodSiteCloneRef(ref),block:block,
        instructionIndex:index,instruction:typedIRMethodSiteCloneInstruction(i)}
}

func typedIRWorkerLocalSource(b *typedIRInstanceBindings,f *IRFunction,span IRSpan,accept func(ast.Expr)bool)(ast.Expr,*Package,*typedIRInstance,bool){
    return typedIRWorkerLocalSourceWithFileIndex(b,f,span,accept,nil)
}

// The optional file index changes only candidate enumeration. In
// particular it does not use an ordinary function's frame as a proxy
// for a synthetic initializer or a lifted closure: every exact-span
// candidate is still rejoined to its original checked source owner.
func typedIRWorkerLocalSourceWithFileIndex(b *typedIRInstanceBindings,f *IRFunction,span IRSpan,accept func(ast.Expr)bool,files *typedIRRecursiveMethodFileIndex)(ast.Expr,*Package,*typedIRInstance,bool){
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||span.File==0||int(span.File)>=len(b.Program.Files){return nil,nil,nil,false}
    p:=b.Program
    file:=p.Files[span.File]
    if file.AST==nil||file.Source==nil||file.Package!=f.Package||p.fileIDs[file.AST]!=span.File{return nil,nil,nil,false}
    var found ast.Expr
    var source *Package
    var parent *typedIRInstance
    count:=0
    observe:=func(e ast.Expr){
        if p.SpanNode(e)!=span||!accept(e){return}
        s,inst:=typedIRMethodSiteSourceOwner(b,f,e)
        if s!=nil&&inst!=nil{count++;found,source,parent=e,s,inst}
    }
    if indexed:=files.expressions(p,span.File);indexed!=nil{
        for _,e:=range indexed[span]{observe(e)}
    }else{
        ast.Inspect(file.AST,func(n ast.Node)bool{
            if e,ok:=n.(ast.Expr);ok{observe(e)}
            return true
        })
    }
    return found,source,parent,count==1
}

func typedIRWorkerLocalValueSignature(p *IRProgram,f *IRFunction,id IRValueID)*types.Signature{
    t:=typedIRMethodSiteValueType(p,f,id)
    if t==nil{return nil}
    sig,_:=t.Underlying().(*types.Signature)
    return sig
}

func typedIRWorkerLocalResult(p *IRProgram,f *IRFunction,i IRInstr,sig *types.Signature)bool{
    if p==nil||f==nil||sig==nil||len(i.Results)!=1||i.Results[0]==0||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.Type),sig){return false}
    resultSig:=typedIRWorkerLocalValueSignature(p,f,i.Results[0])
    if resultSig==nil||!types.Identical(resultSig,sig){return false}
    count:=0
    for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,v:=range op.Results{
        if v==i.Results[0]{
            if op.Op!=i.Op||op.Symbol!=i.Symbol||op.Instance!=i.Instance||op.Closure!=i.Closure||op.Span!=i.Span{return false}
            count++
        }
    }}}
    return count==1
}

func typedIRWorkerLocalGeneratedTarget(b *typedIRInstanceBindings,i IRInstr,origin *types.Func)(*IRFunction,*typedIRInstance,bool){
    if b==nil||b.Program==nil||b.Graph==nil||origin==nil||i.Symbol==0||int(i.Symbol)>=len(b.Program.Symbols)||i.Instance==0{return nil,nil,false}
    p:=b.Program
    target:=b.Graph.Instance(i.Instance);fn:=p.Function(i.Symbol);row:=p.Symbols[i.Symbol]
    if target==nil||target.External||target.InitOwner||target.Origin!=origin||target.Decl==nil||target.Signature==nil||
        fn==nil||fn.Instance!=i.Instance||fn.Decl!=target.Decl||fn.Body==nil||fn.Body!=target.Decl.Body||
        fn.InitOwner||fn.Closure!=0||b.functions[i.Instance]!=i.Symbol||row.External||row.Kind!=IRSymbolFunc||
        row.Object!=origin||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,row.Type),target.Signature){return nil,nil,false}
    return fn,target,true
}

func typedIRWorkerLocalMethod(b *typedIRInstanceBindings,f *IRFunction,i IRInstr)(*IRFunction,*types.Signature,error){
    return typedIRWorkerLocalMethodWithLookups(b,f,i,
        func(span IRSpan,accept func(ast.Expr)bool)(ast.Expr,*Package,*typedIRInstance,bool){
            return typedIRWorkerLocalSource(b,f,span,accept)
        },
        func(i IRInstr,sig *types.Signature)bool{
            return b!=nil&&typedIRWorkerLocalResult(b.Program,f,i,sig)
        })
}

// The normal worker proof retains its existing exact lookup path.
// A transaction-local ordinary proof can provide the same indexed
// source and producer census without rescanning a frozen frame.
func typedIRWorkerLocalMethodWithLookups(b *typedIRInstanceBindings,f *IRFunction,i IRInstr,
    sourceLookup func(IRSpan,func(ast.Expr)bool)(ast.Expr,*Package,*typedIRInstance,bool),
    resultLookup func(IRInstr,*types.Signature)bool)(*IRFunction,*types.Signature,error){
    fail:=func()(*IRFunction,*types.Signature,error){return nil,nil,irUnsupported(i.Span,"unproved actual worker-local bound method formation")}
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||sourceLookup==nil||resultLookup==nil||!typedIRCheckedMethodInstructionShape(i){return fail()}
    p:=b.Program
    saved:=b.workerLocalMethodSites[f][i.Results[0]]
    if saved==nil||saved.program!=p||saved.bindings!=b||saved.function!=f||saved.instance!=f.Instance||
        !typedIRSameCheckedMethodInstruction(saved.instruction,i)||saved.block==0||int(saved.block)>=len(f.Blocks)||
        saved.instructionIndex<0||saved.instructionIndex>=len(f.Blocks[saved.block].Instrs)||
        !typedIRSameCheckedMethodInstruction(f.Blocks[saved.block].Instrs[saved.instructionIndex],i){return fail()}
    expr,source,parent,ok:=sourceLookup(i.Span,func(e ast.Expr)bool{return e==saved.expression})
    if !ok||expr==nil||source!=saved.source||parent!=saved.parent{return fail()}
    selector,_:=ast.Unparen(expr).(*ast.SelectorExpr)
    if selector==nil||selector!=saved.selector{return fail()}
    ref,ok:=b.Graph.Resolve(f.Instance,selector)
    if !ok||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Origin==nil||ref.Selection==nil||
        ref.Selection!=source.Info.Selections[selector]||ref.Selection.Kind()!=types.MethodVal||ref.ReceiverBase!=selector.X||
        ref.ReceiverMode!=typedIRPointerReceiver&&ref.ReceiverMode!=typedIRCopyReceiver||
        ref.Signature==nil||ref.Instance!=i.Instance||!typedIRSameBoundMethodRef(ref,saved.ref)||
        irCallableReceiverMode(ref.ReceiverMode)!=i.Receiver||len(ref.ReceiverPath)!=0||len(i.FieldPath)!=0||!typedIRSameMethodSitePath(ref.ReceiverPath,i.FieldPath){return fail()}
    receiver:=source.Info.TypeOf(selector.X)
    if receiver==nil{return fail()}
    actual,err:=b.Graph.ActualType(f.Instance,receiver)
    if err!=nil||!typedIRMethodSiteIdentical(actual,ref.ReceiverType){return fail()}
    target,instance,ok:=typedIRWorkerLocalGeneratedTarget(b,i,ref.Origin)
    if !ok||instance!=saved.target||target.Receiver==0||int(target.Receiver)>=len(p.Symbols)||
        instance.Signature.Recv()==nil||!typedIRMethodSiteIdentical(instance.Signature.Recv().Type(),ref.DeclaredReceiver)||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,p.Symbols[target.Receiver].Type),ref.DeclaredReceiver)||
        !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,i.Inputs[0]),ref.DeclaredReceiver)||
        !resultLookup(i,ref.Signature){return fail()}
    callable:=typedIRSignatureWithoutReceiver(instance.Signature)
    if callable==nil||!types.Identical(callable,ref.Signature){return fail()}
    return target,ref.Signature,nil
}

func typedIRWorkerLocalFuncRef(b *typedIRInstanceBindings,f *IRFunction,i IRInstr)(*IRFunction,*types.Signature,error){
    return typedIRWorkerLocalFuncRefWithLookups(b,f,i,
        func(span IRSpan,accept func(ast.Expr)bool)(ast.Expr,*Package,*typedIRInstance,bool){
            return typedIRWorkerLocalSource(b,f,span,accept)
        },
        func(i IRInstr,sig *types.Signature)bool{
            return b!=nil&&typedIRWorkerLocalResult(b.Program,f,i,sig)
        })
}

// Keep the existing worker lookup path, with the same checked
// constructor evidence reusable from one immutable ordinary frame.
func typedIRWorkerLocalFuncRefWithLookups(b *typedIRInstanceBindings,f *IRFunction,i IRInstr,
    sourceLookup func(IRSpan,func(ast.Expr)bool)(ast.Expr,*Package,*typedIRInstance,bool),
    resultLookup func(IRInstr,*types.Signature)bool)(*IRFunction,*types.Signature,error){
    fail:=func()(*IRFunction,*types.Signature,error){return nil,nil,irUnsupported(i.Span,"unproved actual worker-local function formation")}
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||sourceLookup==nil||resultLookup==nil||i.Op!=IRFuncRef||i.Callee!=0||i.Closure!=0||
        i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.Inputs)!=0||len(i.Places)!=0||
        i.Spread||i.Ellipsis||i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index!=0{return fail()}
    expr,_,_,ok:=sourceLookup(i.Span,func(e ast.Expr)bool{
        ref,valid:=b.Graph.Resolve(f.Instance,e);return valid&&ref.Kind==typedIRDirectFunction&&ref.Instance==i.Instance
    })
    if !ok{return fail()}
    ref,ok:=b.Graph.Resolve(f.Instance,expr)
    if !ok||ref.Origin==nil||ref.Signature==nil||ref.DynamicInterface||ref.Closure!=0{return fail()}
    target,inst,ok:=typedIRWorkerLocalGeneratedTarget(b,i,ref.Origin)
    if !ok||target.Receiver!=0||inst.Signature.Recv()!=nil||
        !types.Identical(inst.Signature,ref.Signature)||!resultLookup(i,ref.Signature){return fail()}
    return target,ref.Signature,nil
}

// Proof lookup must not allocate an absent lexical symbol after lowering.
func typedIRWorkerLocalCaptureSlots(b *typedIRInstanceBindings,c *typedIRClosure)([]IRSymbolID,bool){
    if b==nil||b.Program==nil||b.Graph==nil||c==nil||c.Instance==0{return nil,false}
    slots:=make([]IRSymbolID,0,len(c.Captures))
    for _,capture:=range c.Captures{
        if capture.Var==nil{return nil,false}
        id:=b.locals[c.Instance][capture.Var]
        if id==0||int(id)>=len(b.Program.Symbols)||b.Program.Symbols[id].Object!=capture.Var{return nil,false}
        slots=append(slots,id)
    }
    return slots,true
}

func typedIRWorkerLocalCaptureOwner(b *typedIRInstanceBindings,f *IRFunction,capture typedIRCapture,slot IRSymbolID)bool{
    p:=b.Program
    if slot==0||int(slot)>=len(p.Symbols)||capture.Var==nil||capture.Owner==nil||!capture.SharedCell{return false}
    row:=p.Symbols[slot]
    if row.Global||row.External||row.Kind!=IRSymbolVar||row.Object!=capture.Var||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,row.Type),capture.Type){return false}
    if irGoCaptureOwnsSlot(f,capture,slot){return true}
    // A local nested closure may retain a caller closure's actual Place,
    // including a fresh worker-root cell reconstructed from a Send
    // capture. Rejoin the caller's own ordered lexical descriptor.
    if f.Closure==0{return false}
    parent:=b.Graph.Closure(f.Closure)
    if parent==nil||parent.Literal==nil||parent.Range!=nil{return false}
    slots,ok:=typedIRWorkerLocalCaptureSlots(b,parent)
    if !ok||!typedIRRangeReturnIDsSame(slots,f.Captures){return false}
    for k,s:=range slots{if s==slot{
        other:=parent.Captures[k]
        return other.Var==capture.Var&&other.Owner==capture.Owner&&other.SharedCell&&
            typedIRMethodSiteIdentical(other.Type,capture.Type)
    }}
    return false
}

func typedIRWorkerLocalClosure(b *typedIRInstanceBindings,f *IRFunction,i IRInstr)(*IRFunction,*types.Signature,error){
    fail:=func()(*IRFunction,*types.Signature,error){return nil,nil,irUnsupported(i.Span,"unproved actual worker-local lexical closure formation")}
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||i.Op!=IRMakeClosure||i.Symbol==0||
        i.Closure==0||i.Instance!=f.Instance||i.Callee!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
        len(i.FieldPath)!=0||len(i.Inputs)!=0||i.Spread||i.Ellipsis||i.BoundMask!=0||
        len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index!=0{return fail()}
    p:=b.Program
    expr,source,_,ok:=typedIRWorkerLocalSource(b,f,i.Span,func(e ast.Expr)bool{
        lit,yes:=ast.Unparen(e).(*ast.FuncLit);if !yes{return false}
        c:=b.Graph.Closure(i.Closure);return c!=nil&&c.Literal==lit
    })
    if !ok{return fail()}
    ref,ok:=b.Graph.Resolve(f.Instance,expr)
    closure:=b.Graph.Closure(i.Closure)
    target:=p.Function(i.Symbol)
    if !ok||ref.Kind!=typedIRClosureValue||ref.Closure!=i.Closure||ref.Signature==nil||closure==nil||
        closure.Literal==nil||closure.Range!=nil||closure.Instance!=f.Instance||closure.Package!=source||
        closure.Signature==nil||!types.Identical(closure.Signature,ref.Signature)||
        target==nil||target.Closure!=closure.ID||target.Instance!=closure.Instance||target.Decl!=nil||
        target.Body!=closure.Literal.Body||target.Receiver!=0||target.InitOwner||target.RangeDeferOwner!=0||
        b.closures[closure.ID]!=i.Symbol||b.actualRangeReturnShell(closure)!=target||
        b.RangeReturnClosure(closure.ID)!=nil||b.RangeBranchClosure(closure.ID)!=nil||
        !typedIRWorkerLocalResult(p,f,i,closure.Signature){return fail()}
    slots,ok:=typedIRWorkerLocalCaptureSlots(b,closure)
    if !ok||!typedIRRangeReturnIDsSame(slots,target.Captures)||len(i.Places)!=len(slots){return fail()}
    for k,slot:=range slots{
        place:=i.Places[k]
        if place==0||int(place)>=len(f.Places)||!typedIRWorkerLocalCaptureOwner(b,f,closure.Captures[k],slot){return fail()}
        pl:=f.Places[place]
        if pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot||pl.Parent!=0||pl.Base!=0||pl.Index!=0||
            !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,pl.Type),closure.Captures[k].Type){return fail()}
    }
    return target,closure.Signature,nil
}

func typedIRWorkerLocalCells(b *typedIRInstanceBindings,f *IRFunction)bool{
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||f.Instance==0{return false}
    p:=b.Program
    var owner ast.Node
    if f.Closure!=0{
        c:=b.Graph.Closure(f.Closure)
        if c==nil||c.Literal==nil||c.Range!=nil||c.Instance!=f.Instance||c.Literal.Body!=f.Body||
            b.closures[c.ID]!=f.Symbol{return false}
        owner=c.Literal
    }else{
        inst:=b.Graph.Instance(f.Instance)
        if inst==nil||inst.External||inst.Decl==nil||inst.Decl!=f.Decl||f.Body!=f.Decl.Body||b.functions[f.Instance]!=f.Symbol{return false}
        owner=f.Decl
    }
    var expected []IRSymbolID
    seen:=map[*types.Var]bool{}
    // Same actual ordered source ownership census as shell formation,
    // lookup only: never intern a symbol while validating effects.
    for _,c:=range b.Graph.closures{
        if c.Instance!=f.Instance{continue}
        for _,capture:=range c.Captures{
            if b.Graph.captureFrame(f.Instance,capture)!=owner||seen[capture.Var]{continue}
            if capture.Var==nil{return false}
            seen[capture.Var]=true
            slot:=b.locals[f.Instance][capture.Var]
            if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=capture.Var{return false}
            expected=append(expected,slot)
        }
    }
    if !typedIRRangeReturnIDsSame(expected,f.CapturedCells){return false}
    for _,slot:=range expected{
        if slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Global||p.Symbols[slot].External||p.Symbols[slot].Kind!=IRSymbolVar{return false}
    }
    return true
}

// The actual indirect call's source and typed tuple are authenticated.
// Its effect targets come from the closed synchronous graph's complete
// checked formations, not from a guessed callee or another worker.
func typedIRWorkerLocalIndirect(b *typedIRInstanceBindings,f *IRFunction,i IRInstr)(*types.Signature,error){
    return typedIRWorkerLocalIndirectWithLookups(b,f,i,
        func(span IRSpan,accept func(ast.Expr)bool)(ast.Expr,*Package,*typedIRInstance,bool){
            return typedIRWorkerLocalSource(b,f,span,accept)
        },
        func(id IRValueID)(IRInstr,bool){
            if f==nil{return IRInstr{},false}
            var producer IRInstr
            count:=0
            for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{for _,v:=range op.Results{
                if v==id{producer=op;count++}
            }}}
            return producer,count==1
        })
}
func typedIRWorkerLocalIndirectWithLookups(b *typedIRInstanceBindings,f *IRFunction,i IRInstr,
    sourceLookup func(IRSpan,func(ast.Expr)bool)(ast.Expr,*Package,*typedIRInstance,bool),
    producerLookup func(IRValueID)(IRInstr,bool))(*types.Signature,error){
    fail:=func()(*types.Signature,error){return nil,irUnsupported(i.Span,"unproved actual worker-local indirect invocation")}
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||sourceLookup==nil||producerLookup==nil||i.Op!=IRCall||i.Symbol!=0||i.Callee==0||
        i.Instance!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.Places)!=0||
        i.Spread||i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index!=0{return fail()}
    p:=b.Program
    expr,_,_,ok:=sourceLookup(i.Span,func(e ast.Expr)bool{_,yes:=e.(*ast.CallExpr);return yes})
    if !ok{return fail()}
    call,ok:=expr.(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()!=i.Ellipsis{return fail()}
    ref,ok:=b.Graph.Resolve(f.Instance,call.Fun)
    if !ok||ref.Signature==nil||ref.DynamicInterface{return fail()}
    switch ref.Kind{
    case typedIRIndirectFunction:
    case typedIRBoundMethod,typedIRClosureValue:
        // A directly invoked literal/method samples its own actual
        // constructor. It cannot borrow another matching local value.
        op,ok:=producerLookup(i.Callee)
        if !ok||op.Span!=p.SpanNode(call.Fun){return fail()}
        if ref.Kind==typedIRBoundMethod{
            if op.Op!=IRMethodRef||op.Instance!=ref.Instance{return fail()}
        }else if op.Op!=IRMakeClosure||op.Closure!=ref.Closure{return fail()}
    default:return fail()
    }
    sig:=typedIRWorkerLocalValueSignature(p,f,i.Callee)
    if sig==nil||!types.Identical(sig,ref.Signature)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.Type),ref.Signature)||
        len(i.Inputs)!=sig.Params().Len()||(len(i.Results)!=0&&len(i.Results)!=sig.Results().Len()){return fail()}
    for k,v:=range i.Inputs{if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),sig.Params().At(k).Type()){return fail()}}
    for k,v:=range i.Results{if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),sig.Results().At(k).Type()){return fail()}}
    return sig,nil
}

func typedIRWorkerLocalOriginClosed(formations,indirect []*types.Signature)error{
    for _,sig:=range indirect{
        found:=false
        for _,actual:=range formations{if types.Identical(sig,actual){found=true;break}}
        if !found{return fmt.Errorf("go worker indirect invocation lacks a checked local callable origin")}
    }
    return nil
}
