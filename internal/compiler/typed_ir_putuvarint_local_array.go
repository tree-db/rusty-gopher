package compiler

import (
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "reflect"
)

// A fixed local array is not a copied aggregate and is not a slice
// descriptor of unknown length. This receipt owns the actual checked
// source declaration and initialized physical storage. The omitted
// high bound is the fixed Go array extent; no bounds fault is admitted.
type typedIRPutLocalArray struct {
    spec *ast.ValueSpec
    object *types.Var
    slot IRSymbolID
    extent int64
    typeID IRTypeID
    decl,zero,init typedIRPutUvarintPoint
    uses map[IRSpan]*ast.Ident
    parents map[IRSpan]ast.Expr
    whole map[IRPlaceID]bool
    unusedDeclaredPlace IRPlaceID // lowerer allocates this before the no-init branch
    element map[IRPlaceID]bool
    refused bool
}

type typedIRPutLocalArrayInventory struct {
    slots map[IRSymbolID]*typedIRPutLocalArray
    objects map[*types.Var]*typedIRPutLocalArray
    valueUses map[IRValueID]int
}

type typedIRPutLocalArraySite struct {
    call *ast.CallExpr
    base *ast.Ident
    slot IRSymbolID
    low int64
    scalarValue constant.Value
    points []typedIRPutUvarintPoint
    viewPlace IRPlaceID
}

func typedIRPutLocalArrayWhole(p *IRProgram,f *IRFunction,id IRPlaceID,row *typedIRPutLocalArray)bool{
    if p==nil||f==nil||row==nil||id==0||int(id)>=len(f.Places){return false}
    place:=f.Places[id]
    return place.ID==id&&place.Kind==IRPlaceSymbol&&place.Symbol==row.slot&&place.Type==row.typeID&&
        place.Parent==0&&place.Base==0&&place.Index==0&&len(place.Field)==0
}

// Build once per sealed concrete frame, independently from the
// existing slice/header guards. Candidate array slots are verified
// individually; an unrelated different local does not grant or deny
// another candidate. No per-call frame traversal.
func(q *typedIRVarintProvider) putLocalArrayInventory(x *typedIRPutUvarintFrameIndex)*typedIRPutLocalArrayInventory{
    if q==nil||x==nil||!x.matches(q,x.function)||x.function.Body==nil||x.owner.Info==nil{return nil}
    p,f,info:=q.program,x.function,x.owner.Info
    if len(f.Places)==0||len(f.Values)==0||f.Entry==0||int(f.Entry)>=len(f.Blocks)||p.IntBits!=64{return nil}
    if q.putGuardOwners==nil{q.putGuardOwners=typedIRPutUvarintGuardOwners(p)}
    if q.putGuardOwners==nil{return nil}
    out:=&typedIRPutLocalArrayInventory{slots:map[IRSymbolID]*typedIRPutLocalArray{},objects:map[*types.Var]*typedIRPutLocalArray{},valueUses:map[IRValueID]int{}}
    localCounts:=map[IRSymbolID]int{}
    localByObject:=map[*types.Var]IRSymbolID{}
    for _,id:=range f.Locals{
        if id==0||int(id)>=len(p.Symbols){return nil}
        localCounts[id]++
        s:=p.Symbols[id]
        if v,ok:=s.Object.(*types.Var);ok{
            if previous,exists:=localByObject[v];exists&&previous!=id{localByObject[v]=0}else if !exists{localByObject[v]=id}
        }
    }
    bySpec:=map[IRSpan]*typedIRPutLocalArray{}
    for _,statement:=range f.Body.List{
        ds,ok:=statement.(*ast.DeclStmt);if !ok{continue}
        gd,ok:=ds.Decl.(*ast.GenDecl);if !ok||gd.Tok!=token.VAR||len(gd.Specs)!=1{continue}
        spec,ok:=gd.Specs[0].(*ast.ValueSpec);if !ok||len(spec.Names)!=1||len(spec.Values)!=0||spec.Type==nil{continue}
        syntax,ok:=ast.Unparen(spec.Type).(*ast.ArrayType);if !ok||syntax.Len==nil{continue}
        variable,ok:=info.Defs[spec.Names[0]].(*types.Var);if !ok||variable==nil||variable.IsField()||
            variable.Pkg()!=x.owner.Type||variable.Parent()==nil||variable.Parent()==x.owner.Type.Scope(){continue}
        array,ok:=variable.Type().(*types.Array);if !ok||array.Len()<0||!types.Identical(array.Elem(),types.Typ[types.Uint8])||
            info.TypeOf(spec.Type)==nil||!types.Identical(info.TypeOf(spec.Type),array){continue}
        tv:=info.Types[ast.Unparen(syntax.Len)]
        if tv.Value==nil||tv.Value.Kind()!=constant.Int||tv.Type==nil{continue}
        basic,ok:=tv.Type.Underlying().(*types.Basic);if !ok||basic.Info()&types.IsInteger==0{continue}
        n,ok:=constant.Int64Val(tv.Value);if !ok||n!=array.Len(){continue}
        id:=localByObject[variable];if id==0||localCounts[id]!=1{continue}
        s:=p.Symbols[id]
        custody,ok:=q.putGuardOwners[id]
        if s.ID!=id||s.Kind!=IRSymbolVar||s.Global||s.External||s.Package!=f.Package||s.Type==0||
            int(s.Type)>=len(p.Types)||p.Types[s.Type].Go==nil||!types.Identical(p.Types[s.Type].Go,array)||
            !ok||custody.frame!=f||custody.multiple{continue}
        renderer:=irRustEmitter{p:p}
        shape,valid:=renderer.memoryShape(s.Type)
        if !valid||shape.Kind!=IRTypeArray||shape.Len!=n||shape.Elem==0||int(shape.Elem)>=len(p.Types)||
            p.Types[shape.Elem].Go==nil||!types.Identical(p.Types[shape.Elem].Go,types.Typ[types.Uint8]){continue}
        elem,valid:=renderer.memoryShape(shape.Elem)
        if !valid||elem.Kind!=IRTypeBasic||elem.Basic!=types.Uint8{continue}
        if _,exists:=out.slots[id];exists{return nil}
        span:=p.Span(f.File,spec);if _,exists:=bySpec[span];exists{return nil}
        row:=&typedIRPutLocalArray{spec:spec,object:variable,slot:id,extent:n,typeID:s.Type,
            uses:map[IRSpan]*ast.Ident{},parents:map[IRSpan]ast.Expr{},whole:map[IRPlaceID]bool{},element:map[IRPlaceID]bool{}}
        out.slots[id]=row;out.objects[variable]=row;bySpec[span]=row
    }
    if len(out.slots)==0{return out}
    for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{
        for _,id:=range ids{if row:=out.slots[id];row!=nil{row.refused=true}}
    }
    // Exact checked array object uses are only local array index/slice
    // base expressions. No whole-value copies, rebinding, address
    // escape or captured owner is introduced by this adapter.
    var stack []ast.Node
    closureDepth:=0
    ast.Inspect(f.Body,func(node ast.Node)bool{
        if node==nil{
            if _,ok:=stack[len(stack)-1].(*ast.FuncLit);ok{closureDepth--}
            stack=stack[:len(stack)-1];return true
        }
        if _,ok:=node.(*ast.FuncLit);ok{closureDepth++}
        if id,ok:=node.(*ast.Ident);ok{
            variable,_:=info.Uses[id].(*types.Var)
            if row:=out.objects[variable];row!=nil{
                var use ast.Expr
                for j:=len(stack)-1;j>=0;j--{
                    if _,ok:=stack[j].(*ast.ParenExpr);ok{continue}
                    switch parent:=stack[j].(type){
                    case *ast.SliceExpr: if ast.Unparen(parent.X)==id{use=parent}
                    case *ast.IndexExpr: if ast.Unparen(parent.X)==id{use=parent}
                    }
                    break
                }
                span:=p.Span(f.File,id)
                if use==nil||closureDepth!=0||row.uses[span]!=nil||!info.Types[id].Addressable()||
                    info.TypeOf(id)==nil||!types.Identical(info.TypeOf(id),row.object.Type()){row.refused=true}else{row.uses[span]=id;row.parents[span]=use}
            }
        }
        stack=append(stack,node);return true
    })
    wholeRows:=map[IRPlaceID]*typedIRPutLocalArray{}
    elementRows:=map[IRPlaceID]*typedIRPutLocalArray{}
    sourcePlaces:=map[IRSpan]IRPlaceID{}
    wholeUses:=map[IRPlaceID]int{}
    elementUses:=map[IRPlaceID]int{}
    valueUse:=func(v IRValueID){if v!=0{out.valueUses[v]++}}
    for _,place:=range f.Places[1:]{valueUse(place.Base);valueUse(place.Index)}
    for j,place:=range f.Places[1:]{
        row:=out.slots[place.Symbol];if row==nil{continue}
        id:=IRPlaceID(j+1)
        if !typedIRPutLocalArrayWhole(p,f,id,row){row.refused=true;continue}
        // declarations() allocates the declaration identifier's place
        // before discovering there are no values; declare() allocates
        // a separate ValueSpec place for the actual zero store. The
        // first must remain a physically unused place, never an alias.
        if place.Span==p.Span(f.File,row.spec.Names[0]){
            if row.unusedDeclaredPlace!=0{row.refused=true;continue}
            row.unusedDeclaredPlace=id
        }else if place.Span!=p.Span(f.File,row.spec)&&row.uses[place.Span]==nil{row.refused=true;continue}
        if _,exists:=sourcePlaces[place.Span];exists{row.refused=true;continue}
        sourcePlaces[place.Span]=id;wholeRows[id]=row;row.whole[id]=true
    }
    // Only actual direct array element places may derive from a
    // selected whole array slot. Reject any malformed or other kind.
    for j,place:=range f.Places[1:]{
        row:=wholeRows[place.Parent];if row==nil{continue}
        id:=IRPlaceID(j+1)
        wholeUses[place.Parent]++
        source,ok:=row.parents[f.Places[place.Parent].Span].(*ast.IndexExpr)
        if !ok||place.Span!=p.Span(f.File,source){row.refused=true;continue}
        if place.ID!=id||place.Kind!=IRPlaceIndex||place.Symbol!=0||place.Base!=0||place.Index==0||
            int(place.Index)>=len(f.Values)||f.Values[place.Index].ID!=place.Index||len(place.Field)!=0||
            place.Type==0||int(place.Type)>=len(p.Types)||p.Types[place.Type].Go==nil||
            !types.Identical(p.Types[place.Type].Go,types.Typ[types.Uint8]){row.refused=true;continue}
        producer,ok:=x.producer(place.Index)
        checked:=info.TypeOf(ast.Unparen(source.Index))
        if !ok||producer.op.Span!=p.Span(f.File,ast.Unparen(source.Index))||
            !typedIRPutUvarintIntegerBound(p,f.Values[place.Index].Type,checked){row.refused=true;continue}
        elementRows[id]=row;row.element[id]=true
    }
    for _,place:=range f.Places[1:]{if row:=elementRows[place.Parent];row!=nil{row.refused=true}}
    for _,row:=range out.slots{
        for span:=range row.uses{if !row.whole[sourcePlaces[span]]{row.refused=true}}
    }
    for _,block:=range x.actual.Blocks[1:]{
        for _,v:=range block.Term.Inputs{valueUse(v)}
        for index,i:=range block.Instrs{
            for _,v:=range i.Inputs{valueUse(v)}
            valueUse(i.Callee)
            for _,selection:=range i.SelectCases{valueUse(selection.Channel);valueUse(selection.Send)}
            pt:=typedIRPutUvarintPoint{block.ID,index,i}
            // The declaration/zero/store are the actual lowerer
            // initialization of this original local object.
            if row:=out.slots[i.Symbol];row!=nil{
                plain:=i;plain.Symbol=0
                if !typedIRPutUvarintPlain(plain)||i.BoundMask!=0||i.Constant!=nil||i.Op!=IRDeclare||i.Span!=p.Span(f.File,row.spec)||row.decl.block!=0||i.Type!=row.typeID||
                    len(i.Places)!=0||len(i.Inputs)!=0||len(i.Results)!=0{row.refused=true}else{row.decl=pt}
            }
            if row:=bySpec[i.Span];row!=nil&&i.Op==IRZero{
                if row.zero.block!=0||i.Type!=row.typeID||!typedIRPutUvarintPlain(i)||i.BoundMask!=0||i.Constant!=nil||
                    len(i.Places)!=0||len(i.Inputs)!=0||len(i.Results)!=1||
                    !q.valueMatches(f,i.Results[0],row.object.Type()){row.refused=true}else{row.zero=pt}
            }
            for _,id:=range i.Places{
                if row:=wholeRows[id];row!=nil{
                    wholeUses[id]++
                    switch i.Op{
                    case IRStore:
                        if i.Span!=p.Span(f.File,row.spec)||f.Places[id].Span!=i.Span||row.init.block!=0||len(i.Places)!=1||len(i.Inputs)!=1||
                            len(i.Results)!=0||!typedIRPutUvarintPlain(i)||i.BoundMask!=0||i.Constant!=nil{row.refused=true}else{row.init=pt}
                    case IRSliceView:
                        source,ok:=row.parents[f.Places[id].Span].(*ast.SliceExpr)
                        if !ok||i.Span!=p.Span(f.File,source)||len(i.Places)!=1{row.refused=true}
                    default: row.refused=true
                    }
                }
                if row:=elementRows[id];row!=nil{
                    elementUses[id]++
                    if len(i.Places)!=1{row.refused=true;continue}
                    switch i.Op{
                    case IRLoad: if len(i.Inputs)!=0||len(i.Results)!=1||!q.valueMatches(f,i.Results[0],types.Typ[types.Uint8]){row.refused=true}
                    case IRStore: if len(i.Inputs)!=1||len(i.Results)!=0||!q.valueMatches(f,i.Inputs[0],types.Typ[types.Uint8]){row.refused=true}
                    default: row.refused=true
                    }
                }
            }
        }
    }
    for _,row:=range out.slots{
        if row.unusedDeclaredPlace==0{row.refused=true}
        for id:=range row.whole{
            expected:=1;if id==row.unusedDeclaredPlace{expected=0}
            if wholeUses[id]!=expected{row.refused=true}
        }
        for id:=range row.element{if elementUses[id]==0{row.refused=true}}
        if row.decl.block!=f.Entry||row.zero.block!=f.Entry||row.init.block!=f.Entry||
            row.decl.index>=row.zero.index||row.zero.index>=row.init.index||
            len(row.zero.op.Results)!=1||len(row.init.op.Inputs)!=1||row.init.op.Inputs[0]!=row.zero.op.Results[0]||
            out.valueUses[row.zero.op.Results[0]]!=1{
            row.refused=true
        }
    }
    return out
}

func(q *typedIRVarintProvider) putSufficientLocalArray(f *IRFunction,block IRBlockID,instruction int,call IRInstr,fn *types.Func)bool{
    if q==nil||q.program==nil||f==nil||fn==nil||f.Decl==nil||f.Body==nil||f.Body!=f.Decl.Body||
        f.Receiver!=0||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||len(call.Inputs)!=2{return false}
    p:=q.program
    privateFragment:=q.focusedFragment!=nil&&q.focusedFragment.matches(p,f,block,instruction,call)
    if (p.Entry==0&&!privateFragment)||len(p.TestRoots)!=0||p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||
        p.externalPlan!=nil||p.dependencyCapsuleInput!=nil||p.selectedSourceDispositions!=nil||p.localSourceDisposition!=nil||
        p.manualOrdinaryResources!=nil||p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil{return false}
    frame:=q.putIndexes[f]
    at:=typedIRPutUvarintPoint{block,instruction,call}
    if !frame.matches(q,f)||frame.canonical!=fn||!frame.sites[typedIRPutUvarintSite{block,instruction}]||
        !frame.physical(at)||block!=f.Entry{return false}
    source:=frame.sourceCalls[call.Span]
    if source==nil||p.Span(f.File,source)!=call.Span||len(source.Args)!=2||source.Ellipsis.IsValid()||
        !typedIRPutUvarintSuffixCanonicalSelector(frame.owner,source,fn){return false}
    view,ok:=ast.Unparen(source.Args[0]).(*ast.SliceExpr)
    byts:=types.NewSlice(types.Typ[types.Uint8])
    if !ok||view.Slice3||view.High!=nil||view.Max!=nil||frame.owner.Info.TypeOf(view)==nil||
        !types.Identical(frame.owner.Info.TypeOf(view),byts){return false}
    base,ok:=ast.Unparen(view.X).(*ast.Ident);if !ok||!frame.owner.Info.Types[view.X].Addressable(){return false}
    variable,_:=frame.owner.Info.Uses[base].(*types.Var);if variable==nil{return false}
    if !frame.localArrayChecked{frame.localArrayChecked=true;frame.localArrays=q.putLocalArrayInventory(frame)}
    if frame.localArrays==nil{return false}
    row:=frame.localArrays.objects[variable]
    if frame.localArrays.valueUses[call.Inputs[0]]!=1{return false}
    if row==nil||row.refused||row.uses[p.Span(f.File,base)]!=base||
        frame.owner.Info.TypeOf(base)==nil||!types.Identical(frame.owner.Info.TypeOf(base),variable.Type()){return false}
    vp,ok:=frame.producer(call.Inputs[0]);vi:=vp.op
    if !ok||vp.block!=block||vp.index<=row.init.index||vp.index>=at.index||vi.Op!=IRSliceView||
        !typedIRPutUvarintPlain(vi)||vi.Constant!=nil||len(vi.Places)!=1||len(vi.Results)!=1||
        vi.Results[0]!=call.Inputs[0]||vi.Type!=f.Values[call.Inputs[0]].Type||
        !q.valueMatches(f,call.Inputs[0],byts)||vi.Span!=p.Span(f.File,view)||
        !row.whole[vi.Places[0]]||!typedIRPutLocalArrayWhole(p,f,vi.Places[0],row)||
        f.Places[vi.Places[0]].Span!=p.Span(f.File,base){return false}
    renderer:=irRustEmitter{p:p}
    arr,arrOK:=renderer.memoryShape(row.typeID);slice,sliceOK:=renderer.memoryShape(vi.Type)
    if !arrOK||!sliceOK||arr.Kind!=IRTypeArray||arr.Len!=row.extent||slice.Kind!=IRTypeSlice||arr.Elem!=slice.Elem{return false}
    low:=int64(0)
    points:=[]typedIRPutUvarintPoint{row.decl,row.zero,row.init,vp}
    if view.Low==nil{
        if vi.BoundMask!=0||len(vi.Inputs)!=0{return false}
    }else{
        if vi.BoundMask!=1||len(vi.Inputs)!=1{return false}
        expr:=ast.Unparen(view.Low);tv:=frame.owner.Info.Types[expr]
        lp,ok:=frame.producer(vi.Inputs[0])
        if !ok||lp.block!=block||lp.index<=row.init.index||lp.index>=vp.index||
            tv.Value==nil||tv.Value.Kind()!=constant.Int||!typedIRPutUvarintConst(p,f,lp,vi.Inputs[0],expr)||
            !typedIRPutUvarintIntegerBound(p,lp.op.Type,tv.Type){return false}
        n,ok:=constant.Int64Val(lp.op.Constant);expect,yes:=constant.Int64Val(tv.Value)
        if !ok||!yes||n<0||n!=expect{return false}
        low=n;points=append(points,lp)
    }
    if low>row.extent{return false}
    valueSource:=ast.Unparen(source.Args[1]);scalar,ok:=frame.producer(call.Inputs[1])
    if !ok||scalar.block!=block||scalar.index<=vp.index||scalar.index>=at.index||
        scalar.op.Span!=p.Span(f.File,valueSource)||!q.valueMatches(f,call.Inputs[1],types.Typ[types.Uint64]){return false}
    remaining:=row.extent-low
    var exactScalar constant.Value
    if remaining<10{
        exactScalar=frame.owner.Info.Types[valueSource].Value
        if exactScalar==nil||exactScalar.Kind()!=constant.Int||
            !typedIRPutUvarintConst(p,f,scalar,call.Inputs[1],valueSource){return false}
        v,ok:=constant.Uint64Val(scalar.op.Constant);expected,yes:=constant.Uint64Val(exactScalar)
        if !ok||!yes||v!=expected{return false}
        needed:=int64(1);for v>=0x80{v>>=7;needed++}
        if remaining<needed{return false}
    }
    points=append(points,scalar,at)
    receipt:=typedIRPutLocalArraySite{source,base,row.slot,low,exactScalar,points,vi.Places[0]}
    site:=typedIRPutUvarintSite{block,instruction}
    if frame.localArraySites==nil{frame.localArraySites=map[typedIRPutUvarintSite]typedIRPutLocalArraySite{}}
    if previous,exists:=frame.localArraySites[site];exists{
        if !reflect.DeepEqual(previous,receipt){return false}
    }else{frame.localArraySites[site]=receipt}
    for _,pt:=range points{if !frame.physical(pt){return false}}
    return true
}

// The final transaction recheck independently reconstructs the
// complete local-array source/storage inventory once, and rechecks
// each used site's bindings and producers against the original seal.
func(q *typedIRVarintProvider) recheckPutLocalArrays(frame *typedIRPutUvarintFrameIndex)bool{
    if len(frame.localArraySites)==0{return true}
    live:=q.putLocalArrayInventory(frame)
    if !reflect.DeepEqual(live,frame.localArrays){return false}
    f:=frame.function
    for site,saved:=range frame.localArraySites{
        if site.block==0||int(site.block)>=len(f.Blocks)||site.index<0||site.index>=len(f.Blocks[site.block].Instrs)||
            !q.putSufficientLocalArray(f,site.block,site.index,f.Blocks[site.block].Instrs[site.index],frame.canonical)||
            frame.localArraySites[site].call!=saved.call{return false}
    }
    return true
}
