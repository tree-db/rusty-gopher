package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
)

// Separate exact source/physical receipt for one receiverless local
// variadic helper. The underlying sampled argument is still the ordinary
// Go slice header. No general slice forwarding or callback authority.
type typedIRForwardedSprintPosition struct{f *IRFunction; block,index int}
type typedIRForwardedSprintSource struct{
    calls map[*ast.CallExpr]bool // true only for the exact DeferStmt
    invalid bool
}
type typedIRForwardedSprintPackage struct{
    functions map[*types.Func]*typedIRForwardedSprintSource
    variables map[*types.Var][]*ast.Ident
}
type typedIRForwardedSprintFrame struct{
    definitions map[IRValueID]typedIRForwardedSprintPosition
    uses map[IRValueID]int
    invalid bool
}
type typedIRForwardedSprintSourceSite struct{f *IRFunction; call *ast.CallExpr}
type typedIRForwardedSprintSlotPlace struct{f *IRFunction; id IRPlaceID}
type typedIRForwardedSprintIndex struct{
    program *IRProgram
    symbols map[IRSymbolID][]typedIRForwardedSprintPosition
    instances map[IRInstanceID][]typedIRForwardedSprintPosition
    frames map[*IRFunction]*typedIRForwardedSprintFrame
    packages map[*Package]*typedIRForwardedSprintPackage
    accepted map[*IRFunction]IRInstr
    slotRoles map[IRSymbolID]int
    slotPlaces map[IRSymbolID][]typedIRForwardedSprintSlotPlace
    expected map[*types.Func]map[typedIRForwardedSprintSourceSite]int
}
func newTypedIRForwardedSprintIndex(phase *typedIRDirectSprintPhase)*typedIRForwardedSprintIndex{
    if phase==nil{return nil};p:=phase.program
    x:=&typedIRForwardedSprintIndex{program:p,symbols:map[IRSymbolID][]typedIRForwardedSprintPosition{},
        instances:map[IRInstanceID][]typedIRForwardedSprintPosition{},frames:map[*IRFunction]*typedIRForwardedSprintFrame{},
        packages:map[*Package]*typedIRForwardedSprintPackage{},accepted:map[*IRFunction]IRInstr{},
        slotRoles:map[IRSymbolID]int{},slotPlaces:map[IRSymbolID][]typedIRForwardedSprintSlotPlace{},expected:map[*types.Func]map[typedIRForwardedSprintSourceSite]int{}}
    if p==nil{return nil}
    for _,f:=range p.Functions{
        if f==nil{return nil}
        for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{
            for _,id:=range ids{x.slotRoles[id]++}
        }
        if f.Receiver!=0{x.slotRoles[f.Receiver]++}
        // Process each actual source-owner frame once. Independent
        // checked caller membership must agree with the physical census,
        // not merely authenticate whichever physical call survived.
        if row:=phase.frame(phase.q,f);row!=nil&&row.source!=nil&&row.source.Info!=nil{
            for expr,count:=range row.membership{
                call,ok:=expr.(*ast.CallExpr);if !ok{continue}
                name,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok{continue}
                origin,ok:=row.source.Info.Uses[name].(*types.Func);if !ok{continue}
                if x.expected[origin]==nil{x.expected[origin]=map[typedIRForwardedSprintSourceSite]int{}}
                x.expected[origin][typedIRForwardedSprintSourceSite{f,call}]=count
            }
        }
        for j,place:=range f.Places{
            if place.Symbol!=0{x.slotPlaces[place.Symbol]=append(x.slotPlaces[place.Symbol],typedIRForwardedSprintSlotPlace{f,IRPlaceID(j)})}
        }
        for bi,block:=range f.Blocks{for oi,i:=range block.Instrs{
            // Initial forwarding scope has no concurrent worker route,
            // even through an otherwise direct ordinary helper caller.
            switch i.Op{case IRGo,IRGoMethod,IRGoClosure,IRGoIndirect:return nil}
            pos:=typedIRForwardedSprintPosition{f,bi,oi}
            if i.Symbol!=0{x.symbols[i.Symbol]=append(x.symbols[i.Symbol],pos)}
            if i.Instance!=0{x.instances[i.Instance]=append(x.instances[i.Instance],pos)}
        }}
    }
    return x
}
func(x *typedIRForwardedSprintIndex) instruction(pos typedIRForwardedSprintPosition)(IRInstr,bool){
    f:=pos.f
    if x==nil||x.program==nil||f==nil||x.program.Function(f.Symbol)!=f||pos.block<=0||
        pos.block>=len(f.Blocks)||f.Blocks[pos.block].ID!=IRBlockID(pos.block)||pos.index<0||pos.index>=len(f.Blocks[pos.block].Instrs){
        return IRInstr{},false
    }
    return f.Blocks[pos.block].Instrs[pos.index],true
}
func(x *typedIRForwardedSprintIndex) frame(f *IRFunction)*typedIRForwardedSprintFrame{
    if x==nil||f==nil||x.program.Function(f.Symbol)!=f{return nil}
    if r,ok:=x.frames[f];ok{return r}
    r:=&typedIRForwardedSprintFrame{definitions:map[IRValueID]typedIRForwardedSprintPosition{},uses:map[IRValueID]int{}}
    use:=func(v IRValueID){if v!=0{r.uses[v]++}}
    for _,place:=range f.Places{use(place.Base);use(place.Index)}
    for bi,block:=range f.Blocks{
        for _,v:=range block.Term.Inputs{use(v)}
        for oi,i:=range block.Instrs{
            for _,v:=range i.Inputs{use(v)}
            use(i.Callee)
            for _,selection:=range i.SelectCases{use(selection.Channel);use(selection.Send)}
            for _,v:=range i.Results{
                if v==0||r.definitions[v].f!=nil{r.invalid=true}
                r.definitions[v]=typedIRForwardedSprintPosition{f,bi,oi}
            }
        }
    }
    x.frames[f]=r
    return r
}
// All checked function-object uses in the owning package must be direct
// source calls (possibly deferred). Unselected source can only deny a
// receipt, never grant a physical caller or retained callable.
func(x *typedIRForwardedSprintIndex) source(source *Package)*typedIRForwardedSprintPackage{
    if x==nil||source==nil||source.Info==nil{return nil}
    if row,ok:=x.packages[source];ok{return row}
    row:=&typedIRForwardedSprintPackage{functions:map[*types.Func]*typedIRForwardedSprintSource{},variables:map[*types.Var][]*ast.Ident{}}
    function:=func(fn *types.Func)*typedIRForwardedSprintSource{
        r:=row.functions[fn];if r==nil{r=&typedIRForwardedSprintSource{calls:map[*ast.CallExpr]bool{}};row.functions[fn]=r};return r
    }
    seen:=map[*ast.Ident]bool{}
    for _,file:=range source.Files{
        var stack []ast.Node
        ast.Inspect(file,func(n ast.Node)bool{
            if n==nil{stack=stack[:len(stack)-1];return true}
            if call,ok:=n.(*ast.CallExpr);ok{
                if id,ok:=ast.Unparen(call.Fun).(*ast.Ident);ok{
                    if fn,ok:=source.Info.Uses[id].(*types.Func);ok{
                        r:=function(fn);deferred:=false
                        if len(stack)>0{switch parent:=stack[len(stack)-1].(type){
                        case *ast.DeferStmt:deferred=parent.Call==call
                        case *ast.GoStmt:r.invalid=true
                        }}
                        r.calls[call]=deferred;seen[id]=true
                    }
                }
            }
            stack=append(stack,n);return true
        })
    }
    for id,obj:=range source.Info.Uses{
        switch v:=obj.(type){
        case *types.Func:if !seen[id]{function(v).invalid=true}
        case *types.Var:row.variables[v]=append(row.variables[v],id)
        }
    }
    x.packages[source]=row;return row
}

func typedIRForwardedSprintFormal(q *typedIRInterfacePlanner,f *IRFunction)(IRSymbolID,*types.Var,*Package,*typedIRInstance,bool){
    if q==nil||q.program==nil||q.familyBindings==nil||q.familyBindings.Program!=q.program||
        q.familyBindings.Graph==nil||f==nil{return 0,nil,nil,nil,false}
    p,b:=q.program,q.familyBindings
    if f.Decl==nil||f.Body==nil||f.Body!=f.Decl.Body||f.Decl.Recv!=nil||f.Decl.Type==nil||f.Decl.Type.TypeParams!=nil||
        f.Receiver!=0||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||f.localResource!=nil||
        len(f.Params)!=1||len(f.Results)!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0{return 0,nil,nil,nil,false}
    inst:=b.Graph.Instance(f.Instance);source:=p.SourcePackage(f.Package)
    if inst==nil||source==nil||source.Info==nil||source.Type==nil||inst.Package!=source||inst.Decl!=f.Decl||
        inst.Origin==nil||inst.Origin.Origin()!=inst.Origin||inst.Origin.Exported()||inst.External||
        len(inst.Args)!=0||b.functions[f.Instance]!=f.Symbol||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||
        p.Symbols[f.Symbol].Object!=inst.Origin||f.Decl.Name==nil||source.Info.Defs[f.Decl.Name]!=inst.Origin{return 0,nil,nil,nil,false}
    sig:=inst.Signature
    original,ok:=inst.Origin.Type().(*types.Signature)
    pack:=types.NewSlice(types.Universe.Lookup("any").Type())
    if !ok||original==nil||original.Recv()!=nil||!original.Variadic()||original.Params().Len()!=1||original.Results().Len()!=0||
        sig==nil||sig.Recv()!=nil||!sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=0||
        !types.Identical(original.Params().At(0).Type(),pack)||!types.Identical(sig.Params().At(0).Type(),pack)||
        !types.Identical(original,sig)||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,f.Signature),sig){return 0,nil,nil,nil,false}
    fields:=f.Decl.Type.Params
    if fields==nil||len(fields.List)!=1||len(fields.List[0].Names)!=1{return 0,nil,nil,nil,false}
    if _,ok:=fields.List[0].Type.(*ast.Ellipsis);!ok{return 0,nil,nil,nil,false}
    // Reachable-function fillParams binds the original checked Var.
    // Alias normalization (including any) may reconstruct the concrete
    // signature's Var, whose Type is identical but whose object is not.
    v:=original.Params().At(0);slot:=f.Params[0]
    if source.Info.Defs[fields.List[0].Names[0]]!=v||slot==0||int(slot)>=len(p.Symbols)||p.Symbols[slot].Object!=v||
        b.locals[f.Instance][v]!=slot||p.Symbols[slot].Global||p.Symbols[slot].External||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,p.Symbols[slot].Type),pack){return 0,nil,nil,nil,false}
    return slot,v,source,inst,true
}
func typedIRForwardedSprintPlain(i IRInstr)bool{
    return i.Symbol==0&&i.Instance==0&&i.Callee==0&&i.Closure==0&&i.Receiver==IRReceiverNone&&
        i.DeclaringReceiver==0&&len(i.FieldPath)==0&&!i.Ellipsis&&!i.Spread&&i.Token==0&&i.Constant==nil&&
        i.Index==0&&i.BoundMask==0&&len(i.CompositeKeys)==0&&len(i.SelectCases)==0&&!i.SelectDefault
}
func(x *typedIRForwardedSprintIndex) formalLoad(q *typedIRInterfacePlanner,f *IRFunction,slot IRSymbolID,identifier *ast.Ident,call IRInstr)bool{
    p:=q.program
    fr:=x.frame(f);if fr==nil||fr.invalid||len(call.Inputs)!=1{return false}
    v:=call.Inputs[0];pos:=fr.definitions[v];load,ok:=x.instruction(pos)
    if !ok||load.Op!=IRLoad||!typedIRForwardedSprintPlain(load)||len(load.Inputs)!=0||len(load.Results)!=1||
        load.Results[0]!=v||len(load.Places)!=1||fr.uses[v]!=1||
        load.Span!=p.SpanNode(identifier)||load.Type!=p.Symbols[slot].Type||
        !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),types.NewSlice(types.Universe.Lookup("any").Type())){return false}
    placeID:=load.Places[0]
    if placeID==0||int(placeID)>=len(f.Places){return false}
    selected:=f.Places[placeID]
    if selected.ID!=placeID||selected.Kind!=IRPlaceSymbol||selected.Symbol!=slot||selected.Type!=p.Symbols[slot].Type||
        selected.Parent!=0||selected.Base!=0||selected.Index!=0||len(selected.Field)!=0||selected.Span!=p.SpanNode(identifier){return false}
    // Complete actual physical custody, including symbol-only operations
    // and other frame rosters. No alias, capture, reset or second load.
    if x.slotRoles[slot]!=1||len(x.symbols[slot])!=0||
        len(x.slotPlaces[slot])!=1||x.slotPlaces[slot][0]!=(typedIRForwardedSprintSlotPlace{f,placeID}){return false}
    for _,place:=range f.Places{if place.Parent==placeID{return false}}
    calls:=0
    for bi,block:=range f.Blocks{for oi,op:=range block.Instrs{
        for _,place:=range op.Places{if place==placeID&&(bi!=pos.block||oi!=pos.index){return false}}
        if reflect.DeepEqual(op,call){
            if bi!=pos.block||oi<=pos.index{return false}
            calls++
        }
    }}
    return calls==1
}

func(phase *typedIRDirectSprintPhase) proveForwardedSprint(q *typedIRInterfacePlanner,f *IRFunction,i IRInstr,plan *typedIRStdCallPlan)error{
    fail:=func()error{return fmt.Errorf("fmt.Sprint requires an exact private forwarded variadic formal and closed scalar caller packs")}
    if phase==nil||q==nil||phase.q!=q||phase.program!=q.program||phase.bindings!=q.familyBindings||
        plan==nil||plan.kind!=typedIRStdSprint||!i.Ellipsis||!q.directSprintSiteWithPhaseMode(f,i,phase,true){return fail()}
    if phase.forwarded==nil{phase.forwarded=newTypedIRForwardedSprintIndex(phase)}
    x:=phase.forwarded;if x==nil{return fail()}
    if old,ok:=x.accepted[f];ok{if reflect.DeepEqual(old,i){return nil};return fail()}
    p,b:=q.program,q.familyBindings
    slot,formal,source,inst,ok:=typedIRForwardedSprintFormal(q,f);if !ok{return fail()}
    expr,owner,_,ok:=phase.sourceLookup(q,f,i.Span,func(e ast.Expr)bool{
        c,yes:=e.(*ast.CallExpr);return yes&&c.Ellipsis.IsValid()&&len(c.Args)==1
    })
    if !ok||owner!=source{return fail()}
    call:=expr.(*ast.CallExpr)
    identifier,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
    if !ok||source.Info.Uses[identifier]!=formal{return fail()}
    src:=x.source(source)
    if src==nil||len(src.variables[formal])!=1||src.variables[formal][0]!=identifier||!x.formalLoad(q,f,slot,identifier,i){return fail()}
    callers:=src.functions[inst.Origin]
    if callers==nil||callers.invalid{return fail()}
    // Independent physical symbol and instance census; any retained
    // callable, other instance, worker, opaque route or conflicting
    // source site refuses the entire closed helper.
    positions:=map[typedIRForwardedSprintPosition]bool{}
    for _,pos:=range x.symbols[f.Symbol]{positions[pos]=true}
    for _,pos:=range x.instances[f.Instance]{positions[pos]=true}
    expected:=x.expected[inst.Origin]
    if len(positions)==0||len(expected)!=len(positions){return fail()}
    observed:=map[typedIRForwardedSprintSourceSite]bool{}
    for pos:=range positions{
        op,ok:=x.instruction(pos)
        if !ok||pos.f==f||op.Symbol!=f.Symbol||op.Instance!=f.Instance||(op.Op!=IRCall&&op.Op!=IRDefer)||
            op.Callee!=0||op.Closure!=0||op.Receiver!=IRReceiverNone||op.DeclaringReceiver!=0||len(op.FieldPath)!=0||
            op.Ellipsis||op.Spread||len(op.Inputs)!=1||len(op.Results)!=0||len(op.Places)!=0||op.Token!=0||op.Constant!=nil||
            op.Index!=0||op.BoundMask!=0||len(op.CompositeKeys)!=0||len(op.SelectCases)!=0||op.SelectDefault||
            !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,op.Type),inst.Signature){return fail()}
        expr,callerOwner,_,ok:=phase.sourceLookup(q,pos.f,op.Span,func(e ast.Expr)bool{
            c,yes:=e.(*ast.CallExpr);if !yes||c.Ellipsis.IsValid(){return false}
            deferred,known:=callers.calls[c]
            if !known||deferred!=(op.Op==IRDefer){return false}
            ref,yes:=b.Graph.Resolve(pos.f.Instance,c.Fun)
            return yes&&ref.Kind==typedIRDirectFunction&&ref.Instance==f.Instance&&ref.Origin==inst.Origin&&
                ref.Signature!=nil&&types.Identical(ref.Signature,inst.Signature)
        })
        if !ok||callerOwner!=source{return fail()}
        c:=expr.(*ast.CallExpr)
        sourceSite:=typedIRForwardedSprintSourceSite{pos.f,c}
        if expected[sourceSite]!=1||observed[sourceSite]{return fail()}
        observed[sourceSite]=true
        fr:=x.frame(pos.f)
        if fr==nil||fr.invalid||fr.uses[op.Inputs[0]]!=1{return fail()}
        packPos:=fr.definitions[op.Inputs[0]];pack,ok:=x.instruction(packPos)
        if !ok||packPos.block!=pos.block||packPos.index>=pos.index||
            (pack.Op==IRZero&&len(c.Args)!=0)||(pack.Op==IRComposite&&len(pack.Inputs)!=len(c.Args)){return fail()}
        proof,err:=phase.domain(q,pos.f,plan)
        if err!=nil||proof.directSprintPack(op)!=nil{return fail()}
        for j,v:=range pack.Inputs{
            boxPos:=fr.definitions[v];box,ok:=x.instruction(boxPos)
            if !ok||boxPos.block!=pos.block||boxPos.index>=packPos.index||fr.uses[v]!=1||len(box.Inputs)!=1{return fail()}
            // No sole tuple or contextual interface producer is inferred:
            // each actual scalar box binds the original source operand.
            arg:=ast.Unparen(c.Args[j]);typ:=callerOwner.Info.TypeOf(arg)
            if typ==nil{return fail()}
            // Already concrete source scalars retain the original proof,
            // including an authenticated closure's independent literal.
            // Only an actual checked type parameter needs specialization
            // and the narrow named caller frame proof below; no closure
            // gains new type-parameter substitution authority.
            if _,needsSpecialization:=types.Unalias(typ).(*types.TypeParam);needsSpecialization{
                callerInstance:=b.Graph.Instance(pos.f.Instance)
                if callerInstance==nil||callerInstance.Package!=callerOwner||len(callerInstance.Args)==0||
                    callerInstance.External||callerInstance.InitOwner||callerInstance.Origin==nil||
                    callerInstance.Decl==nil||pos.f.Decl!=callerInstance.Decl||
                    pos.f.Body!=callerInstance.Decl.Body||pos.f.Closure!=0||
                    b.functions[pos.f.Instance]!=pos.f.Symbol||
                    callerInstance.Decl.Name==nil||callerOwner.Info.Defs[callerInstance.Decl.Name]!=callerInstance.Origin{return fail()}
                var err error
                typ,err=b.Graph.ActualType(pos.f.Instance,typ)
                if err!=nil||typ==nil{return fail()}
            }
            typ=types.Default(typ)
            if !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,pos.f,box.Inputs[0]),typ){return fail()}
            scalarPos:=fr.definitions[box.Inputs[0]];scalar,ok:=x.instruction(scalarPos)
            if !ok||scalarPos.block!=pos.block||scalarPos.index>=boxPos.index||scalar.Span!=p.SpanNode(arg){return fail()}
        }
    }
    x.accepted[f]=i
    return nil
}
