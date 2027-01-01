package compiler

import (
    "go/ast"
    "go/constant"
    "go/types"
    "reflect"
)

// A bounded no-unwind leaf profile.
// Keep every existing general panic/defer/recover rule. The newly
// admitted external composition requires no actual defer/recover or
// goroutine registration anywhere in the selected generated graph.
func typedIRPlainPanicCallbackFreeComposition(p *IRProgram,q *typedIRInterfacePlanner)bool{
    if p==nil||q==nil||q.program!=p||q.stock==nil||!q.stock.matches(p,q){return false}
    for _,f:=range p.Functions{
        if f==nil||len(f.Blocks)==0||f.RangeDeferOwner!=0||f.ManualAdapter!=0||f.localResource!=nil{return false}
        for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
            switch i.Op{case IRDefer,IRGo,IRGoMethod,IRGoClosure,IRGoIndirect:return false}
            if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols)&&p.Symbols[i.Symbol].Object==types.Universe.Lookup("recover"){return false}
        }}
    }
    return true
}

// The new operations carry no user callback. Named types, interfaces,
// pointers, maps, aggregate fields containing dynamic payloads, and
// arbitrary native fmt operations receive no authority.
func typedIRPlainPanicSimpleFmtType(t types.Type)(types.BasicKind,bool,bool){
    if t==nil{return types.Invalid,false,false}
    t=types.Unalias(t);slice:=false
    if s,ok:=t.(*types.Slice);ok{slice=true;t=types.Unalias(s.Elem())}
    basic,ok:=t.(*types.Basic)
    if !ok||basic.Info()&types.IsUntyped!=0||basic.Kind()==types.Uintptr||
        basic.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString)==0{return types.Invalid,false,false}
    return basic.Kind(),slice,true
}

// A new value aggregate cannot carry a dynamic formatter callback,
// pointee or live slice/map backing. Use the existing ordinary renderer
// domain after bounding the recursive shape and checking every method set.
func typedIRPlainPanicValueAggregate(t types.Type)bool{
    if t==nil{return false}
    switch t.Underlying().(type){case *types.Struct,*types.Array:default:return false}
    remaining:=256
    active:=map[types.Type]bool{}
    var visit func(types.Type,int)bool
    visit=func(t types.Type,depth int)bool{
        if t==nil||remaining<=0||depth>16{return false}
        remaining--
        t=types.Unalias(t)
        if active[t]||types.NewMethodSet(t).Len()!=0||types.NewMethodSet(types.NewPointer(t)).Len()!=0{return false}
        active[t]=true;defer delete(active,t)
        switch u:=t.Underlying().(type){
        case *types.Basic:
            return typedIRFmtDefaultScalar(t)&&u.Info()&types.IsUntyped==0
        case *types.Struct:
            for j:=0;j<u.NumFields();j++{if !visit(u.Field(j).Type(),depth+1){return false}}
            return true
        case *types.Array:return visit(u.Elem(),depth+1)
        }
        return false
    }
    return visit(t,0)&&typedIRFmtOrdinaryAggregateSupported(t)
}

// The added directives/value aggregate route is deliberately limited to
// source literal formats and canonical whole private local/formal samples.
// Neither an arbitrary expression nor a callback proof is invented here.
// The ordinary formatter and ordinary IR verifier remain responsible
// for the value-producing graph outside this exact call.
func typedIRPlainPanicCheckedNewSprintfArguments(p *IRProgram,q *typedIRInterfacePlanner,d *typedIRFmtDomain,f *IRFunction,call IRInstr,src *Package,source *ast.CallExpr,values []IRValueID,format string)bool{
    if p==nil||q==nil||d==nil||f==nil||src==nil||src.Info==nil||source==nil||
        q.familyBindings==nil||q.familyBindings.Graph==nil||len(source.Args)!=len(values)+1||len(call.Inputs)!=2{return false}
    lit,ok:=ast.Unparen(source.Args[0]).(*ast.BasicLit)
    if !ok{return false}
    tv,ok:=src.Info.Types[lit]
    if !ok||tv.Type==nil||tv.Value==nil||tv.Value.Kind()!=constant.String||constant.StringVal(tv.Value)!=format{return false}
    type point struct{block IRBlockID;row int}
    defs:=map[IRValueID]point{};var consumer point
    for _,b:=range f.Blocks[1:]{
        for j,op:=range b.Instrs{
            for _,id:=range op.Results{
                if id==0||int(id)>=len(f.Values)||defs[id].block!=0{return false}
                defs[id]=point{b.ID,j}
            }
            if op.Op==IRCall&&op.Span==call.Span&&op.Symbol==call.Symbol&&op.Instance==call.Instance&&
                typedIRRecoverExactInstruction(p,typedIRRecoverSite{owner:f,block:b.ID,index:j},call){
                if consumer.block!=0{return false};consumer=point{b.ID,j}
            }
        }
    }
    formatID,packID:=call.Inputs[0],call.Inputs[1]
    formatAt,packAt:=defs[formatID],defs[packID]
    formatOp,ok:=d.defs[formatID]
    if !ok||consumer.block==0||int(consumer.block)>=len(f.Blocks)||formatAt.block!=consumer.block||
        packAt.block!=consumer.block||formatAt.row>=packAt.row||packAt.row>=consumer.row||
        formatOp.Op!=IRConst||formatOp.Span!=p.SpanNode(lit)||formatOp.Constant==nil||
        formatOp.Constant.Kind()!=constant.String||constant.StringVal(formatOp.Constant)!=format||
        len(formatOp.Results)!=1||formatOp.Results[0]!=formatID||d.uses[formatID]!=1{return false}
    firstBox:=packAt.row
    if len(values)>0{firstBox=defs[values[0]].row}
    lastSample,lastBox:=formatAt.row,-1
    slots:=map[IRSymbolID]bool{}
    captured:=map[IRSymbolID]*typedIRPlainPanicCapturedReadReceipt{}
    for j,id:=range values{
        arg,ok:=ast.Unparen(source.Args[j+1]).(*ast.Ident);if !ok{return false}
        variable,ok:=src.Info.Uses[arg].(*types.Var)
        if !ok||variable.Pkg()!=src.Type||variable.Parent()==src.Type.Scope(){return false}
        box,ok:=d.defs[id]
        if !ok||box.Op!=IRBox||len(box.Inputs)!=1||d.uses[id]!=1{return false}
        sample:=box.Inputs[0]
        op,ok:=d.defs[sample]
        if !ok||sample==0||int(sample)>=len(f.Values)||op.Op!=IRLoad||len(op.Inputs)!=0||
            len(op.Results)!=1||op.Results[0]!=sample||len(op.Places)!=1||op.Symbol!=0||
            op.Type!=f.Values[sample].Type||f.Values[sample].ID!=sample||
            op.Span!=p.SpanNode(arg)||f.Values[sample].Span!=op.Span||d.uses[sample]!=1{return false}
        a,b:=defs[sample],defs[id]
        if a.block!=consumer.block||b.block!=consumer.block||a.row<=lastSample||a.row>=firstBox||
            b.row<=lastBox||b.row>=packAt.row{return false}
        actual,err:=irInterfaceValueType(p,f,sample)
        checkedType:=src.Info.TypeOf(arg)
        if err!=nil||actual==nil||checkedType==nil{return false}
        instantiated,err:=q.familyBindings.Graph.ActualType(f.Instance,checkedType)
        if err!=nil||instantiated==nil||!types.Identical(actual,instantiated){return false}
        slot:=q.familyBindings.locals[f.Instance][variable];pid:=op.Places[0]
        if slot==0||int(slot)>=len(p.Symbols)||pid==0||int(pid)>=len(f.Places){return false}
        symbol,place:=p.Symbols[slot],f.Places[pid]
        if symbol.ID!=slot||symbol.Object!=variable||symbol.Kind!=IRSymbolVar||symbol.Package!=f.Package||
            symbol.External||symbol.Global||symbol.Type!=op.Type||place.ID!=pid||place.Kind!=IRPlaceSymbol||
            place.Symbol!=slot||place.Type!=symbol.Type||place.Parent!=0||place.Base!=0||place.Index!=0||
            len(place.Field)!=0||place.Span!=p.SpanNode(arg){return false}
        // No mutable/addressed/captured slot path is newly admitted.
        // A formal is allowed only when not a captured/addressed cell.
        formal:=false
        for _,param:=range f.Params{if param==slot{formal=true}}
        if !d.locals[slot]&&!formal{return false}
        isCapture:=false
        for _,capture:=range append(append([]IRSymbolID{},f.Captures...),f.CapturedCells...){if capture==slot{isCapture=true}}
        if d.escaped[slot]&&!formal||isCapture{
            if formal||!d.escaped[slot]||!isCapture{return false}
            receipt:=typedIRPlainPanicCapturedRead(p,q,f,src,source,arg,variable,slot,sample,typedIRStaticCallablePosition{a.block,a.row})
            if receipt==nil{return false}
            captured[slot]=receipt
        }
        slots[slot]=true
        lastSample,lastBox=a.row,b.row
    }
    // In this first new profile the formatter's block itself cannot
    // write/address these slots. Follow inline parent places; a source
    // field addressed elsewhere makes the slot escaped above.
    for _,b:=range f.Blocks[1:]{
        for row,op:=range b.Instrs{
            switch op.Op{case IRAddress,IRMakeClosure,IRDefer:default:if b.ID!=consumer.block{continue}}
            switch op.Op{case IRAddress,IRMakeClosure,IRDefer,IRStore,IRDeclare,IRZero:default:continue}
            if slots[op.Symbol]{return false}
            for _,pid:=range op.Places{
                seen:=map[IRPlaceID]bool{}
                for pid!=0&&int(pid)<len(f.Places)&&!seen[pid]{
                    seen[pid]=true
                    place:=f.Places[pid]
                    if slots[place.Symbol]{
                        receipt:=captured[place.Symbol]
                        if op.Op!=IRMakeClosure||receipt==nil||receipt.formation!=(typedIRStaticCallablePosition{b.ID,row})||pid!=op.Places[0]{return false}
                    }
                    pid=place.Parent
                }
            }
        }
    }
    return true
}

// This distinct live-backing profile reuses only the existing ordinary
// default formatter, including its independently proved sorted map keys.
// Unrelated ordinary methods do not become formatting callbacks. Check
// both value and pointer method sets conservatively at every descendant.
func typedIRPlainPanicSnapshotAggregate(t types.Type)bool{
    if t==nil{return false}
    switch t.Underlying().(type){case *types.Struct,*types.Array,*types.Map,*types.Slice:default:return false}
    remaining:=256;live:=false
    active:=map[types.Type]bool{}
    var visit func(types.Type,int)bool
    visit=func(t types.Type,depth int)bool{
        if t==nil||remaining<=0||depth>16{return false}
        remaining--
        t=types.Unalias(t)
        if active[t]||typedIRFmtChildMethods(t)||typedIRFmtChildMethods(types.NewPointer(t)){return false}
        active[t]=true;defer delete(active,t)
        switch u:=t.Underlying().(type){
        case *types.Basic:
            return typedIRFmtDefaultScalar(t)&&u.Info()&types.IsUntyped==0
        case *types.Struct:
            for j:=0;j<u.NumFields();j++{if !visit(u.Field(j).Type(),depth+1){return false}}
            return true
        case *types.Array:return visit(u.Elem(),depth+1)
        case *types.Slice:
            live=true
            return visit(u.Elem(),depth+1)
        case *types.Map:
            live=true
            return typedIRFmtSortedKey(u.Key())&&visit(u.Key(),depth+1)&&visit(u.Elem(),depth+1)
        }
        return false
    }
    return visit(t,0)&&live&&typedIRFmtOrdinaryAggregateSupported(t)
}

// All newly admitted live map/slice values are read at the actual
// invocation, not frozen by Go's copied value descriptor. This first
// receipt requires the exact direct panic(Sprintf(...)) source and an
// uninterrupted physical sequence: literal, private whole Var loads,
// boxes, pack, Sprintf, and the sole builtin panic consumer. No moving
// a preceding source effect into/through this sequence, no general
// alias analysis or permission to move an independently checked call.
func typedIRPlainPanicSnapshotConsumer(p *IRProgram,q *typedIRInterfacePlanner,d *typedIRFmtDomain,phase *typedIRDirectSprintPhase,f *IRFunction,call IRInstr,src *Package,source *ast.CallExpr,values []IRValueID)bool{
    if p==nil||q==nil||d==nil||phase==nil||f==nil||src==nil||src.Info==nil||source==nil||
        len(call.Inputs)!=2||len(call.Results)!=1||d.uses[call.Results[0]]!=1{return false}
    for _,b:=range f.Blocks[1:]{
        for j,op:=range b.Instrs{
            if op.Op!=IRCall||op.Span!=call.Span||op.Symbol!=call.Symbol||op.Instance!=call.Instance||
                !typedIRRecoverExactInstruction(p,typedIRRecoverSite{owner:f,block:b.ID,index:j},call){continue}
            first:=j-2*len(values)-2
            if first<0||j+1!=len(b.Instrs)-1{return false}
            panicOp:=b.Instrs[j+1]
            if panicOp.Op!=IRCall||panicOp.Symbol==0||int(panicOp.Symbol)>=len(p.Symbols)||
                p.Symbols[panicOp.Symbol].Kind!=IRSymbolBuiltin||p.Symbols[panicOp.Symbol].Object!=types.Universe.Lookup("panic")||
                panicOp.Callee!=0||panicOp.Instance!=0||panicOp.Closure!=0||panicOp.Receiver!=IRReceiverNone||
                panicOp.DeclaringReceiver!=0||len(panicOp.Places)!=0||len(panicOp.FieldPath)!=0||panicOp.Spread||panicOp.Ellipsis||
                len(panicOp.Inputs)!=1||panicOp.Inputs[0]!=call.Results[0]||len(panicOp.Results)!=0{return false}
            _,actualSource,_,ok:=phase.sourceLookup(q,f,panicOp.Span,func(expr ast.Expr)bool{
                outer,ok:=ast.Unparen(expr).(*ast.CallExpr)
                if !ok||outer.Ellipsis.IsValid()||len(outer.Args)!=1||ast.Unparen(outer.Args[0])!=source{return false}
                ident,ok:=ast.Unparen(outer.Fun).(*ast.Ident)
                return ok&&src.Info.Uses[ident]==types.Universe.Lookup("panic")
            })
            if !ok||actualSource!=src{return false}
            matches:=func(row int,opcode IROp,result IRValueID)bool{
                if row<0||row>=len(b.Instrs)||result==0{return false}
                got:=b.Instrs[row]
                return got.Op==opcode&&len(got.Results)==1&&got.Results[0]==result
            }
            if !matches(first,IRConst,call.Inputs[0])||!matches(j-1,IRComposite,call.Inputs[1]){return false}
            for k,id:=range values{
                box,ok:=d.defs[id]
                if !ok||box.Op!=IRBox||len(box.Inputs)!=1||
                    !matches(first+1+k,IRLoad,box.Inputs[0])||
                    !matches(first+1+len(values)+k,IRBox,id){return false}
            }
            // Rejoin the exact lexical panic block, not just effects
            // that happen to remain physically present. No preceding
            // effect is allowed to disappear, move or be synthesized.
            sourceOwner,_,roots:=typedIRMethodSiteSourceRoots(q.familyBindings,f)
            if sourceOwner!=src{return false}
            var previous []*ast.CallExpr
            owners:=0;invalid:=false
            for _,root:=range roots{
                if root==nil{continue}
                ast.Inspect(root,func(node ast.Node)bool{
                    if node==nil{return false}
                    if _,literal:=node.(*ast.FuncLit);literal{return false}
                    block,ok:=node.(*ast.BlockStmt);if !ok||len(block.List)==0{return true}
                    last,ok:=block.List[len(block.List)-1].(*ast.ExprStmt)
                    if !ok{return true}
                    outer,ok:=ast.Unparen(last.X).(*ast.CallExpr)
                    if !ok||p.SpanNode(outer)!=panicOp.Span||len(outer.Args)!=1||ast.Unparen(outer.Args[0])!=source{return true}
                    owners++
                    prior:=make([]*ast.CallExpr,0,len(block.List)-1)
                    for _,stmt:=range block.List[:len(block.List)-1]{
                        expr,ok:=stmt.(*ast.ExprStmt);if !ok{invalid=true;return false}
                        c,ok:=ast.Unparen(expr.X).(*ast.CallExpr);if !ok||c.Ellipsis.IsValid(){invalid=true;return false}
                        prior=append(prior,c)
                    }
                    previous=prior
                    return false
                })
            }
            if invalid||owners!=1{return false}
            if len(previous)==0{return first==0}
            // The first live snapshot profile allows only preceding
            // direct generated void value-method statements. Reuse
            // the actual sole-use static callable edge (IRMethodRef
            // plus indirect IRCall), whose receiver proof authenticates
            // the checked source storage, and require actual sampled
            // literal scalar operands in order. The entire physical
            // prefix is consumed, including receiver and constructor.
            index:=newTypedIRStaticCallableIndex(q.familyBindings,f,phase.files)
            if index==nil{return false}
            cursor:=0
            for _,prior:=range previous{
                if prior==nil||cursor+2+len(prior.Args)>=first{return false}
                callAt:=cursor+2+len(prior.Args)
                priorOp:=b.Instrs[callAt]
                edge,e:=typedIRCheckedStaticCallableEdgeWithIndex(q.familyBindings,f,priorOp,index)
                if e!=nil||edge==nil||edge.sourceCall!=prior||edge.target==nil||
                    edge.ref.Kind!=typedIRBoundMethod||edge.ref.ReceiverMode!=typedIRCopyReceiver||
                    edge.ref.Signature==nil||edge.ref.Signature.Variadic()||edge.ref.Signature.Results().Len()!=0||
                    edge.ref.Signature.Params().Len()!=len(prior.Args)||len(priorOp.Results)!=0||
                    edge.constructorBlock!=b.ID||edge.callBlock!=b.ID||edge.constructorIndex!=cursor+1||
                    edge.callIndex!=callAt{return false}
                ctor:=b.Instrs[edge.constructorIndex]
                if ctor.Op!=IRMethodRef||ctor.Receiver!=IRReceiverCopy||len(ctor.Inputs)!=1||
                    !matches(cursor,IRLoad,ctor.Inputs[0])||d.uses[ctor.Inputs[0]]!=1{return false}
                expected:=make([]types.Type,len(prior.Args))
                for k,arg:=range prior.Args{
                    tv,ok:=src.Info.Types[ast.Unparen(arg)]
                    if !ok||tv.Value==nil{return false}
                    expected[k]=edge.ref.Signature.Params().At(k).Type()
                }
                key:=typedIRRecoverSite{owner:f,block:b.ID,index:callAt}
                if !typedIRRecoverSampledScalarValues(p,f,key,priorOp.Inputs,prior.Args,expected){return false}
                cursor=callAt+1
            }
            if cursor!=first{return false}
            return true
        }
    }
    return false
}

func typedIRPlainPanicSimpleSprintfLeaf(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package)bool{
    if !typedIRPlainPanicCallbackFreeComposition(p,q)||source==nil||imported==nil||
        imported.Path()!="fmt"||!imported.Complete()||!q.ownsStandardImport(source,imported){return false}
    actual,err:=q.actualStockPackage("fmt");if err!=nil||actual!=imported{return false}
    origin,_:=imported.Scope().Lookup("Sprintf").(*types.Func)
    if origin==nil||origin.Origin()!=origin||origin.Pkg()!=imported{return false}
    sig,_:=origin.Type().(*types.Signature)
    if !irStdSignature(sig,true,[]types.Type{types.Typ[types.String],types.NewSlice(types.Universe.Lookup("any").Type())},[]types.Type{types.Typ[types.String]}){return false}
    phase:=newTypedIRDirectSprintPhase(q)
    active:=false
    for _,f:=range p.Functions{
        var proof *typedIRFmtDomain
        for _,place:=range f.Places[1:]{
            if place.Symbol!=0&&int(place.Symbol)<len(p.Symbols){
                obj:=p.Symbols[place.Symbol].Object;if obj!=nil&&obj.Pkg()==imported{return false}
            }
        }
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
            obj:=p.Symbols[i.Symbol].Object
            if obj==nil||obj.Pkg()!=imported{continue}
            if obj!=origin||i.Op!=IRCall||i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
                i.Spread||i.Ellipsis||len(i.Places)!=0||len(i.FieldPath)!=0||len(i.Inputs)!=2||len(i.Results)>1||
                q.stock.checkExternalInstance(i)!=nil{return false}
            if q.familyBindings==nil||q.familyBindings.Graph==nil{return false}
            node,src,_,ok:=phase.sourceLookup(q,f,i.Span,func(expr ast.Expr)bool{
                call,yes:=ast.Unparen(expr).(*ast.CallExpr);if !yes||call.Ellipsis.IsValid(){return false}
                ref,yes:=q.familyBindings.Graph.Resolve(f.Instance,call.Fun)
                return yes&&ref.Kind==typedIRDirectFunction&&ref.Origin==origin&&ref.Instance==i.Instance&&
                    ref.Signature!=nil&&types.Identical(ref.Signature,sig)
            })
            if !ok||src==nil||src.Type==nil||!q.ownsStandardImport(src.Type,imported){return false}
            plan,err:=q.standardInterfaceCall(i.Symbol);if err!=nil||plan==nil||plan.kind!=typedIRStdSprintf{return false}
            if proof==nil{proof,err=q.nativeFmtDomainCensus(f);if err!=nil||proof==nil{return false}}
            proof.plan=plan
            format,err:=proof.formatLiteral(i.Inputs[0],map[IRValueID]bool{});if err!=nil{return false}
            values,err:=proof.packedValues(i.Inputs[1]);if err!=nil{return false}
            pieces,err:=parseTypedIRFmtMode(format,len(values),false);if err!=nil{return false}
            prepared,ok:=q.fmtPieces[typedIRFmtSite{fn:f,format:i.Inputs[0],pack:i.Inputs[1],symbol:i.Symbol}]
            if !ok||!reflect.DeepEqual(prepared,pieces){return false}
            kinds:=make([]types.BasicKind,len(values));slices:=make([]bool,len(values));aggregates:=make([]bool,len(values));newCall:=false;liveCall:=false
            for j,value:=range values{
                box,ok:=proof.defs[value]
                if !ok||box.Op!=IRBox||len(box.Inputs)!=1||len(box.Results)!=1||box.Results[0]!=value{return false}
                t,err:=irInterfaceValueType(p,f,box.Inputs[0]);if err!=nil{return false}
                kind,slice,yes:=typedIRPlainPanicSimpleFmtType(t);if !yes{
                    if !typedIRPlainPanicValueAggregate(t){if !typedIRPlainPanicSnapshotAggregate(t){return false};liveCall=true}
                    aggregates[j]=true;newCall=true
                }
                kinds[j],slices[j]=kind,slice
                target,err:=irInterfaceValueType(p,f,value);if err!=nil{return false}
                checked,err:=q.Box(t,target)
                if err!=nil||checked.Nil||checked.Dynamic==nil||!types.Identical(checked.Dynamic.Go,t){return false}
            }
            for _,piece:=range pieces{
                if piece.index<0{continue}
                j:=piece.index
                if j>=len(values)||piece.spec.flags!=0||piece.spec.width!=-1||piece.spec.precision!=-1{return false}
                switch piece.spec.verb{
                case 'v': // prior scalar/slice or new finite value aggregate
                case 'q':if aggregates[j]||kinds[j]!=types.String{return false}
                case 'd':
                    if aggregates[j]||slices[j]||types.Typ[kinds[j]].Info()&types.IsInteger==0{return false}
                case 'f':
                    if aggregates[j]||slices[j]||kinds[j]!=types.Float32&&kinds[j]!=types.Float64{return false};newCall=true
                case 's':
                    if aggregates[j]||slices[j]||kinds[j]!=types.String{return false};newCall=true
                default:return false
                }
                spec:=piece.spec;proof.spec=&spec
                if err:=proof.value(values[j]);err!=nil{return false}
            }
            proof.spec=nil
            if newCall{
                sourceCall,ok:=ast.Unparen(node).(*ast.CallExpr)
                if !ok||!typedIRPlainPanicCheckedNewSprintfArguments(p,q,proof,f,i,src,sourceCall,values,format){return false}
                if liveCall&&!typedIRPlainPanicSnapshotConsumer(p,q,proof,phase,f,i,src,sourceCall,values){return false}
            }
            active=true
        }}
    }
    return active
}

func typedIRPlainPanicCaseStringLeaf(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package)bool{
    if !typedIRPlainPanicCallbackFreeComposition(p,q)||source==nil||imported==nil||imported.Path()!="strings"{return false}
    s:=q.stock.stringIndex
    if s==nil||s.program!=p||!s.sealed||s.source==nil||s.source.stock!=imported||
        s.indexActive||s.cut!=nil||s.splitN!=nil||s.equalFold==nil&&s.toLower==nil||
        !s.owns(source,imported)||s.revalidate()!=nil{return false}
    return len(s.sites)+len(s.references)>0
}

func typedIRPlainPanicNaNLeaf(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package)bool{
    if !typedIRPlainPanicCallbackFreeComposition(p,q)||source==nil||imported==nil||imported.Path()!="math"{return false}
    m:=q.stock.mathPure
    if m==nil||m.program!=p||m.stock!=imported||!m.ownsStandardImport(source,imported)||m.revalidate()!=nil{return false}
    active:=false
    for _,f:=range p.Functions{
        for _,place:=range f.Places[1:]{if obj:=m.symbol(place.Symbol);obj!=nil&&obj.Pkg()==imported{return false}}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            obj:=m.symbol(i.Symbol);if obj==nil||obj.Pkg()!=imported{continue}
            op,err:=m.checkCall(f,i);if err!=nil||op.name!="NaN"{return false}
            if q.stock.checkExternalInstance(i)!=nil{return false}
            active=true
        }}
    }
    return active
}


// The ordinary canonical sort.Ints provider already owns this direct
// scalar slice action and its actual selected stock startup closure.
// Rejoin that exact live transaction at no-unwind admission; neither
// another sort symbol nor a user callback receives authority here.
func typedIRPlainPanicSortIntsLeaf(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package)bool{
    return typedIRCallbackFreeOrderedSortLeaf(p,q,source,imported,false)
}

// The map-range no-growth proof needs a synchronous, callback-free sort
// import, not authority to compose a terminal panic. Preserve the exact
// Ints-only terminal caller above; only the ordinary map-range owner opts
// into the already independently checked direct Strings operation.
func typedIRCallbackFreeOrderedSortLeaf(p *IRProgram,q *typedIRInterfacePlanner,source,imported *types.Package,allowStrings bool)bool{
    if !typedIRPlainPanicCallbackFreeComposition(p,q)||source==nil||imported==nil||
        imported.Path()!="sort"||!imported.Complete(){return false}
    actual,err:=q.actualStockPackage("sort")
    if err!=nil||actual!=imported{return false}
    s:=q.stock.sortInts
    origin,ok:=imported.Scope().Lookup("Ints").(*types.Func)
    if s==nil||s.stock!=q.stock||!ok||origin==nil||origin.Origin()!=origin||origin.Pkg()!=imported||
        s.origin!=origin||!typedIRStockSortIntsSignature(origin.Type())||
        !s.owns(source,imported)||s.revalidate(q.stock)!=nil{return false}
    active:=false
    // Provider revalidation independently reconstructs every actual
    // source import owner, checked direct operand and selected stock
    // startup receipt. Rejoin its exact physical roster as well,
    // refusing any other imported object even in copied rows/places.
    for _,f:=range p.Functions{
        for _,place:=range f.Places[1:]{
            if obj:=s.symbol(place.Symbol);obj!=nil&&obj.Pkg()==imported{return false}
        }
        rows:=s.sites[f]
        cursor:=0
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            obj:=s.symbol(i.Symbol)
            if obj==nil||obj.Pkg()!=imported{continue}
            operation,kind:=s.operation(obj)
            if operation==nil||(!allowStrings&&operation!=origin)||
                (kind!=types.Int&&kind!=types.String)||i.Op!=IRCall||cursor>=len(rows)||rows[cursor]==nil||
                rows[cursor].block!=block.ID||rows[cursor].index!=j{return false}
            current,e:=s.checkSite(f,block.ID,j)
            if e!=nil||current==nil||current.origin!=operation||!rows[cursor].same(current)||current.source==nil||
                current.source.Type==nil||!s.owns(current.source.Type,imported)||
                q.stock.checkExternalInstance(i)!=nil{return false}
            if current.source.Type==source{active=true}
            cursor++
        }}
        if cursor!=len(rows){return false}
    }
    return active
}
