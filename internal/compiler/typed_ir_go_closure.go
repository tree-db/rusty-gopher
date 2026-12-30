package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

const typedIRGoClosureCaptureRefusal="go closure capture is not a checked immutable Send value"

func irGoExprIn(xs []ast.Expr,n ast.Node)bool{
    for _,x:=range xs{if x==n{return true}}
    return false
}

// A source use of a captured lexical variable may read/copy its value or
// operate on a copied channel identity. It may not modify the binding
// or an addressable value field/array element, take an address, slice
// its storage, or form an implicit receiver address. A separate exact
// direct-unused-parameter proof admits only a nonobserving bare address.
// Unknown uses fail closed rather than approximate Go's shared capture cells.
func typedIRGoCaptureRead(pkg *Package,parents map[ast.Node]ast.Node,id *ast.Ident)bool{
    var n ast.Node=id
    for n!=nil{
        switch x:=parents[n].(type){
        case *ast.ParenExpr:
            if x.X!=n{return false};n=x
        case *ast.SelectorExpr:
            if x.X!=n{return false}
            sel:=pkg.Info.Selections[x]
            if sel==nil||sel.Kind()!=types.FieldVal||sel.Indirect(){return false}
            n=x
        case *ast.IndexExpr:
            if x.X==n{n=x;continue}
            return x.Index==n
        case *ast.SliceExpr:
            // An array slice can expose mutable root backing. Bounds
            // that read a captured scalar are ordinary value operands.
            return x.X!=n&&(x.Low==n||x.High==n||x.Max==n)
        case *ast.UnaryExpr:return x.X==n&&x.Op!=token.AND
        case *ast.StarExpr:return false
        case *ast.AssignStmt:return !irGoExprIn(x.Lhs,n)&&irGoExprIn(x.Rhs,n)
        case *ast.IncDecStmt:return false
        case *ast.RangeStmt:return x.X==n
        case *ast.SendStmt:return x.Chan==n||x.Value==n
        case *ast.CallExpr:return x.Fun!=n&&irGoExprIn(x.Args,n)
        case *ast.BinaryExpr:return x.X==n||x.Y==n
        case *ast.ReturnStmt:return irGoExprIn(x.Results,n)
        case *ast.ValueSpec:return irGoExprIn(x.Values,n)
        case *ast.CompositeLit:return irGoExprIn(x.Elts,n)
        case *ast.KeyValueExpr:return x.Key==n||x.Value==n
        case *ast.IfStmt:return x.Cond==n
        case *ast.ForStmt:return x.Cond==n
        case *ast.SwitchStmt:return x.Tag==n
        case *ast.CaseClause:return irGoExprIn(x.List,n)
        case *ast.ExprStmt:return x.X==n
        default:return false
        }
    }
    return false
}

type typedIRImmutableCaptureProof struct{
    declaration ast.Node
    parameter bool
    ignoredAddresses []typedIRIgnoredCaptureAddress
}

// Prove the original checked object, its unique lexical declaration,
// known iteration kind, and every actual checker use throughout the
// declaring owner and all its nested bodies. A single post-spawn store
// or any observable address use makes an immutable snapshot illegitimate.
// A bare direct-unused parameter address has its own exact private proof.
func typedIRGoImmutableCapture(pkg *Package,capture typedIRCapture)(typedIRImmutableCaptureProof,bool){
    var bad typedIRImmutableCaptureProof
    if pkg==nil||pkg.Info==nil||pkg.Type==nil||capture.Var==nil||capture.Var.IsField()||
        capture.Var.Pkg()!=pkg.Type||capture.Var.Parent()==pkg.Type.Scope()||
        capture.Owner==nil||capture.Declaration==nil||!capture.SharedCell||
        capture.Iteration!=typedIRCaptureOrdinary||!typedIRSharedCaptureCandidate(capture.Type){
        return bad,false
    }
    id,ok:=capture.Declaration.(*ast.Ident)
    if !ok||pkg.Info.Defs[id]!=capture.Var{return bad,false}
    var parents map[ast.Node]ast.Node
    for _,file:=range pkg.Files{
        if file.Pos()<=id.Pos()&&id.End()<=file.End(){
            if parents!=nil{return bad,false}
            parents=parentNodes(file)
        }
    }
    if parents==nil||typedIRNearestOwner(parents,id)!=capture.Owner{return bad,false}
    proof:=typedIRImmutableCaptureProof{}
    switch declaration:=parents[id].(type){
    case *ast.AssignStmt:
        if declaration.Tok!=token.DEFINE||!irGoExprIn(declaration.Lhs,id){return bad,false}
        if loop,ok:=parents[declaration].(*ast.ForStmt);ok&&loop.Init==declaration{return bad,false}
        proof.declaration=declaration
    case *ast.ValueSpec:
        found:=false
        for _,name:=range declaration.Names{if name==id{found=true}}
        g,_:=parents[declaration].(*ast.GenDecl)
        if !found||g==nil||g.Tok!=token.VAR{return bad,false}
        proof.declaration=declaration
    case *ast.Field:
        list,_:=parents[declaration].(*ast.FieldList)
        var fnType *ast.FuncType
        switch owner:=capture.Owner.(type){
        case *ast.FuncDecl:fnType=owner.Type
        case *ast.FuncLit:fnType=owner.Type
        }
        // Only an actual parameter binding, not a named result or
        // implicit receiver slot that can acquire an unseen store.
        if fnType==nil||list==nil||fnType.Params!=list{return bad,false}
        found:=false
        for _,name:=range declaration.Names{if name==id{found=true}}
        if !found{return bad,false}
        proof.declaration=declaration
        proof.parameter=true
    default:return bad,false
    }
    definitions:=0
    for n,obj:=range pkg.Info.Defs{
        if obj!=capture.Var{continue}
        if n!=id{return bad,false}
        definitions++
    }
    if definitions!=1{return bad,false}
    for n,obj:=range pkg.Info.Uses{
        if obj!=capture.Var{continue}
        inside:=false
        for x:=ast.Node(n);x!=nil;x=parents[x]{if x==capture.Owner{inside=true;break}}
        if !inside{return bad,false}
        if typedIRGoCaptureRead(pkg,parents,n){continue}
        ignored,ok:=typedIRGoIgnoredCaptureAddress(pkg,parents,capture,n)
        if !ok{return bad,false}
        proof.ignoredAddresses=append(proof.ignoredAddresses,ignored)
    }
    return proof,true
}

func(l *irASTLower) goClosureStmt(x *ast.GoStmt,ref typedIRCallableRef){
    reject:="go closure invocation requires an actual checked literal and immutable Send captures"
    literal,_:=ast.Unparen(x.Call.Fun).(*ast.FuncLit)
    closure:=l.binding.Graph.Closure(ref.Closure)
    if ref.Kind!=typedIRClosureValue||literal==nil||closure==nil||closure.Literal!=literal||
        closure.Range!=nil||closure.Instance!=l.fn.Instance||closure.Package!=l.p||
        ref.Signature==nil||closure.Signature==nil||!types.Identical(ref.Signature,closure.Signature)||
        ref.Signature.Variadic()||x.Call.Ellipsis.IsValid()||closure.Signature.Recv()!=nil{
        l.bad(x,reject)
    }
    symbol,err:=l.binding.ClosureSymbol(closure.ID)
    if err!=nil||symbol==0{l.bad(x,reject)}
    sourceSlots,err:=l.binding.closureSourceCaptures(closure.ID)
    if err!=nil||len(sourceSlots)!=len(closure.Captures){l.bad(x,reject)}
    slots,err:=l.binding.ClosureCaptures(closure.ID)
    target:=l.program.Function(symbol)
    if err!=nil||target==nil||l.binding.actualRangeReturnShell(closure)!=target||
        !typedIRRangeReturnIDsSame(slots,sourceSlots)||!typedIRRangeReturnIDsSame(slots,target.Captures)||
        l.binding.RangeReturnClosure(closure.ID)!=nil||l.binding.RangeBranchClosure(closure.ID)!=nil||
        target.RangeDeferOwner!=0||!typedIRWorkerLocalCells(l.binding,target){l.bad(x,reject)}
    l.current()
    captureBlock:=l.cur
    var places []IRPlaceID
    var values []IRValueID
    for k,capture:=range closure.Captures{
        if typedIRLiteralWaitGroupType(capture.Type)!=nil{
            if !typedIRLiteralWaitGroupCapture(l.p,capture){l.bad(x,typedIRGoClosureCaptureRefusal)}
        }else if typedIRStablePointerRecord(capture.Type)!=nil{
            if len(closure.Captures)!=1{l.bad(x,typedIRGoClosureCaptureRefusal)}
            if _,ok:=typedIRStablePointerCapture(l.p,capture,literal);!ok{l.bad(x,typedIRGoClosureCaptureRefusal)}
        }else if _,ok:=typedIRGoImmutableCapture(l.p,capture);!ok{l.bad(x,typedIRGoClosureCaptureRefusal)}
        slot:=slots[k]
        if slot==0||int(slot)>=len(l.program.Symbols){l.bad(x,reject)}
        s:=l.program.Symbols[slot]
        if s.Object!=capture.Var||s.Type==0||int(s.Type)>=len(l.program.Types)||
            !types.Identical(l.program.Types[s.Type].Go,capture.Type){l.bad(x,reject)}
        place:=l.variablePlace(slot,capture.Type,literal)
        places=append(places,place)
        values=append(values,l.load(literal,place))
    }
    // Actual immutable source reads may be sampled before ordinary args
    // because the complete source proof excludes every root mutation
    // or address observation. These are values, never caller Rc cells.
    values=append(values,l.callArguments(x.Call,closure.Signature)...)
    if len(places)!=0&&l.cur!=captureBlock{
        l.bad(x,"go closure capture argument control flow needs an ordered sampling proof")
    }
    l.emit(x.Call,IRInstr{Op:IRGoClosure,Symbol:symbol,Instance:closure.Instance,Closure:closure.ID,
        Places:places,Inputs:values,Index:len(places),Type:l.typeID(closure.Signature,x.Call)})
}

// Independently rejoin the exact owner instruction and the unique
// definitions of every sampled capture and actual argument. In this
// initial captured-call scope, all sampled loads are contiguous in the
// same CFG block and precede all ordinary argument producers.
func verifyTypedIRGoClosureSamples(owner *IRFunction,i IRInstr)bool{
    if i.Index<0||i.Index!=len(i.Places)||i.Index>len(i.Inputs){return false}
    if i.Index==0{return true}
    same:=func(x IRInstr)bool{
        if x.Op!=IRGoClosure||x.Symbol!=i.Symbol||x.Instance!=i.Instance||x.Closure!=i.Closure||x.Span!=i.Span||
            x.Index!=i.Index||len(x.Inputs)!=len(i.Inputs)||len(x.Places)!=len(i.Places){return false}
        for k,v:=range x.Inputs{if v!=i.Inputs[k]{return false}}
        for k,p:=range x.Places{if p!=i.Places[k]{return false}}
        return true
    }
    var block IRBlockID
    index,count:=0,0
    type definition struct{block IRBlockID;index int;instr IRInstr;count int}
    defs:=map[IRValueID]definition{}
    for _,b:=range owner.Blocks[1:]{
        for j,x:=range b.Instrs{
            if same(x){block=b.ID;index=j;count++}
            for _,v:=range x.Results{
                d:=defs[v];d.block=b.ID;d.index=j;d.instr=x;d.count++;defs[v]=d
            }
        }
    }
    if count!=1{return false}
    first:=defs[i.Inputs[0]].index
    for k,p:=range i.Places{
        v:=i.Inputs[k]
        d:=defs[v]
        if d.count!=1||d.block!=block||d.index!=first+k||d.index>=index||
            d.instr.Op!=IRLoad||len(d.instr.Places)!=1||d.instr.Places[0]!=p||
            len(d.instr.Results)!=1||d.instr.Results[0]!=v{return false}
    }
    for _,v:=range i.Inputs[i.Index:]{
        d:=defs[v]
        if d.count!=1||d.block!=block||d.index<first+i.Index||d.index>=index{return false}
    }
    return true
}

func verifyTypedIRGoClosureInstruction(p *IRProgram,owner *IRFunction,i IRInstr)error{
    bad:=func()error{return fmt.Errorf("go closure invocation differs from its actual checked capture descriptor")}
    if i.Op!=IRGoClosure||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||i.Closure==0||
        i.Instance==0||i.Instance!=owner.Instance||i.Callee!=0||i.Receiver!=IRReceiverNone||
        i.DeclaringReceiver!=0||len(i.FieldPath)!=0||len(i.Results)!=0||i.Spread||i.Ellipsis||
        i.BoundMask!=0||len(i.CompositeKeys)!=0||i.Token!=0||i.Constant!=nil||i.Index<0||
        i.Index!=len(i.Places)||i.Index>len(i.Inputs){return bad()}
    target:=p.Function(i.Symbol)
    if target==nil||target.Symbol!=i.Symbol||target.Closure!=i.Closure||target.Instance!=i.Instance||
        target.Decl!=nil||target.Body==nil||target.InitOwner||target.Receiver!=0||
        target.Package!=owner.Package||target.ManualAdapter!=0||target.localResource!=nil||
        len(target.Captures)!=i.Index||target.RangeDeferOwner!=0{return bad()}
    // Own cells are allocated by the invoked body inside its worker;
    // they are not the outer capture Places sampled and moved by GoStmt.
    // The concrete binding separately authenticates their lexical owner.
    own:=map[IRSymbolID]bool{}
    outer:=map[IRSymbolID]bool{}
    for _,slot:=range target.Captures{outer[slot]=true}
    for _,slot:=range target.CapturedCells{
        if slot==0||int(slot)>=len(p.Symbols)||own[slot]||outer[slot]{return bad()}
        v:=p.Symbols[slot]
        if v.Global||v.External||v.Kind!=IRSymbolVar||v.Package!=target.Package{return bad()}
        own[slot]=true
    }
    typ:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types){return nil}
        return p.Types[id].Go
    }
    valueType:=func(id IRValueID)types.Type{
        if id==0||int(id)>=len(owner.Values){return nil}
        return typ(owner.Values[id].Type)
    }
    t:=typ(i.Type)
    if t==nil||!types.Identical(t,typ(target.Signature)){return bad()}
    sig,ok:=t.Underlying().(*types.Signature)
    if !ok||sig.Variadic()||len(i.Inputs)-i.Index!=sig.Params().Len()||len(target.Params)!=sig.Params().Len(){return bad()}
    for k,place:=range i.Places{
        slot:=target.Captures[k]
        if place==0||int(place)>=len(owner.Places)||slot==0||int(slot)>=len(p.Symbols){return bad()}
        actual:=owner.Places[place]
        v:=p.Symbols[slot]
        if actual.Kind!=IRPlaceSymbol||actual.Symbol!=slot||actual.Parent!=0||actual.Base!=0||actual.Index!=0||
            len(actual.Field)!=0||v.Global||v.External||v.Kind!=IRSymbolVar||
            !types.Identical(typ(actual.Type),typ(v.Type))||!types.Identical(valueType(i.Inputs[k]),typ(v.Type)){return bad()}
    }
    for k,value:=range i.Inputs[i.Index:]{
        slot:=target.Params[k]
        if slot==0||int(slot)>=len(p.Symbols){return bad()}
        parameter:=sig.Params().At(k).Type()
        if !types.Identical(valueType(value),parameter)||!types.Identical(typ(p.Symbols[slot].Type),parameter){return bad()}
    }
    return nil
}

// A Place is rooted at the captured lexical slot only through its
// actual addressable parent chain. A pointer alias would require a
// source address observation/IRAddress, which this proof forbids.
func irGoCaptureRoot(f *IRFunction,id IRPlaceID,slot IRSymbolID)bool{
    for steps:=0;id!=0&&int(id)<len(f.Places)&&steps<len(f.Places);steps++{
        p:=f.Places[id]
        if p.Kind==IRPlaceSymbol&&p.Symbol==slot{return true}
        id=p.Parent
    }
    return false
}

func irGoCaptureOwnsSlot(f *IRFunction,capture typedIRCapture,slot IRSymbolID)bool{
    source:=false
    switch owner:=capture.Owner.(type){
    case *ast.FuncDecl:source=f.Decl==owner
    case *ast.FuncLit:source=f.Decl==nil&&f.Body==owner.Body
    }
    if !source{return false}
    for _,ids:=range [][]IRSymbolID{f.Params,f.Locals,f.CapturedCells}{
        for _,id:=range ids{if id==slot{return true}}
    }
    return false
}

// Independently census final actual IR accesses to the lexical slot
// across all entered source functions. Only its authenticated original
// declaration can create/store the root; reads and proved captures
// may observe the immutable value. In particular no rooted IRAddress,
// subfield store or unknown place effect can enter this snapshot proof.
func typedIRGoCaptureIRCensus(b *typedIRInstanceBindings,p *IRProgram,capture typedIRCapture,slot IRSymbolID,proof typedIRImmutableCaptureProof)bool{
    declaration:=p.SpanNode(proof.declaration)
    if declaration.File==0{return false}
    owners,declares,stores:=0,0,0
    ignored:=map[*ast.UnaryExpr]bool{}
    for _,f:=range p.Functions{
        if f==nil||len(f.Blocks)<2||f.Entry==0||int(f.Entry)>=len(f.Blocks){return false}
        owns:=irGoCaptureOwnsSlot(f,capture,slot)
        if owns{owners++}
        binding:=func(i IRInstr)bool{return owns&&!proof.parameter&&i.Span==declaration}
        for _,block:=range f.Blocks[1:]{
            for _,i:=range block.Instrs{
                if i.Symbol==slot{
                    if i.Op!=IRDeclare||!binding(i){return false}
                    declares++
                }
                for _,place:=range i.Places{
                    if !irGoCaptureRoot(f,place,slot){continue}
                    root:=f.Places[place].Kind==IRPlaceSymbol&&f.Places[place].Symbol==slot
                    switch i.Op{
                    case IRLoad:
                        // Read from root or its value field/array element.
                    case IRStore:
                        if !root||!binding(i){return false}
                        stores++
                    case IRMakeClosure,IRGoClosure:
                        if !root{return false}
                    case IRAddress:
                        if !root||!owns{return false}
                        matches:=0
                        for _,borrow:=range proof.ignoredAddresses{
                            if p.SpanNode(borrow.address)!=i.Span{continue}
                            if ignored[borrow.address]||!typedIRVerifyIgnoredCaptureAddress(b,p,f,slot,i,borrow){return false}
                            ignored[borrow.address]=true
                            matches++
                        }
                        if matches!=1{return false}
                    default:return false
                    }
                }
            }
        }
    }
    if owners!=1||len(ignored)!=len(proof.ignoredAddresses){return false}
    if proof.parameter{return declares==0&&stores==0}
    return declares==1&&stores<=1
}

func typedIRGoClosureSource(p *IRProgram,owner *IRFunction,i IRInstr)*ast.CallExpr{
    if i.Span.File==0||int(i.Span.File)>=len(p.Files){return nil}
    file:=p.Files[i.Span.File]
    if file.AST==nil||file.Package!=owner.Package{return nil}
    target:=p.Function(i.Symbol)
    if target==nil{return nil}
    var call *ast.CallExpr
    count:=0
    ast.Inspect(file.AST,func(n ast.Node)bool{
        g,ok:=n.(*ast.GoStmt)
        if !ok||g.Call==nil||p.SpanNode(g.Call)!=i.Span{return true}
        literal,_:=ast.Unparen(g.Call.Fun).(*ast.FuncLit)
        if literal!=nil&&literal.Body==target.Body{call=g.Call;count++}
        return true
    })
    if count!=1{return nil}
    return call
}

// The diagnostic caller-only scratch may authenticate the original
// binding and immutable source uses without a final worker graph; it
// grants no emission. Only final checked codegen additionally accepts
// a complete actual IR access census over every entered body.
func verifyTypedIRGoClosureBinding(b *typedIRInstanceBindings,owner *IRFunction,i IRInstr,final bool)error{
    if b==nil||b.Program==nil||b.Graph==nil{return fmt.Errorf("missing checked Go closure invocation binding")}
    p:=b.Program
    if err:=verifyTypedIRGoClosureInstruction(p,owner,i);err!=nil{return err}
    if !verifyTypedIRGoClosureSamples(owner,i){return fmt.Errorf("go closure capture lacks its exact ordered sampled lexical value")}
    call:=typedIRGoClosureSource(p,owner,i)
    if call==nil{return fmt.Errorf("missing actual GoStmt literal closure")}
    source,parent:=typedIRMethodSiteSourceOwner(b,owner,call)
    ref,ok:=b.Graph.Resolve(owner.Instance,call.Fun)
    closure:=b.Graph.Closure(i.Closure)
    literal,_:=ast.Unparen(call.Fun).(*ast.FuncLit)
    target:=p.Function(i.Symbol)
    if source!=p.SourcePackage(owner.Package)||parent!=b.Graph.Instance(owner.Instance)||
        !ok||ref.Kind!=typedIRClosureValue||ref.Closure!=i.Closure||ref.Signature==nil||
        closure==nil||literal==nil||closure.Literal!=literal||closure.Range!=nil||
        closure.Instance!=owner.Instance||closure.Package!=source||closure.Signature==nil||
        !types.Identical(closure.Signature,ref.Signature)||!types.Identical(closure.Signature,p.Types[i.Type].Go)||
        b.closures[closure.ID]!=i.Symbol||b.actualRangeReturnShell(closure)!=target||
        b.RangeReturnClosure(closure.ID)!=nil||b.RangeBranchClosure(closure.ID)!=nil{
        return fmt.Errorf("different actual checked Go closure literal or caller instance")
    }
    // The body may have checked local cells for synchronous closures
    // created within the new worker. Authenticate those separately;
    // the exact sampled outer slots below remain immutable Send values.
    if !typedIRWorkerLocalCells(b,target){return fmt.Errorf("go closure has unproved worker-local captured cell ownership")}
    slots,err:=b.ClosureCaptures(closure.ID)
    actual,sourceErr:=b.closureSourceCaptures(closure.ID)
    if err!=nil||sourceErr!=nil||!typedIRRangeReturnIDsSame(slots,actual)||
        !typedIRRangeReturnIDsSame(slots,target.Captures)||len(slots)!=len(closure.Captures)||len(slots)!=i.Index{
        return fmt.Errorf("different actual ordered Go closure capture slots")
    }
    for k,capture:=range closure.Captures{
        slot:=slots[k]
        s:=p.Symbols[slot]
        if typedIRLiteralWaitGroupType(capture.Type)!=nil{
            // Provisional source and ordered sample proof alone does not
            // authorize emission. The exact stock batch revalidates all
            // group-related physical rows and lifetime before worker launch.
            if !typedIRLiteralWaitGroupCapture(source,capture)||s.Object!=capture.Var||!types.Identical(p.Types[s.Type].Go,capture.Type)||
                final&&(!typedIRLiteralWaitGroupFrame(owner,true,slot)||!typedIRLiteralWaitGroupFrame(target,false,slot)||!typedIRWorkerLocalCells(b,owner)){
                return fmt.Errorf("%s",typedIRGoClosureCaptureRefusal)
            }
            continue
        }
        if typedIRStablePointerRecord(capture.Type)!=nil{
            // Provisional source/ordered sample alone grants no Send.
            // The ordinary complete pointer carrier revalidates the
            // actual stable slot and every physical field lens.
            proof,ok:=typedIRStablePointerCapture(source,capture,literal)
            if !ok||len(closure.Captures)!=1||s.Object!=capture.Var||!types.Identical(p.Types[s.Type].Go,capture.Type)||
                final&&!typedIRStablePointerCaptureIR(b,owner,target,i,capture,slot,proof){
                return fmt.Errorf("%s",typedIRGoClosureCaptureRefusal)
            }
            continue
        }
        proof,ok:=typedIRGoImmutableCapture(source,capture)
        if !ok||s.Object!=capture.Var||!types.Identical(p.Types[s.Type].Go,capture.Type)||
            (final&&!typedIRGoCaptureIRCensus(b,p,capture,slot,proof)){
            return fmt.Errorf("%s",typedIRGoClosureCaptureRefusal)
        }
    }
    return nil
}
