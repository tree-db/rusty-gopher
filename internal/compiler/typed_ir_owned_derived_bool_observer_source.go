package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

// A private source-only projected observer expression. It does not
// authorize a native owner, derived handle, manual body, dynamic
// adapter or renderer. An independently admitted live-owner read can
// later supply the two distinct scalar observations; this proof owns
// the checked composition, not the provenance of a hand snapshot.
type typedIROwnedObserverProjectionKind uint8
const (
    typedIROwnedObserverBoolValue typedIROwnedObserverProjectionKind = iota+1
    typedIROwnedObserverErrorNil
)
type typedIROwnedObserverFieldBinding struct{
    Owner *types.Named
    Field *types.Var
    Ordinal int
    Slot int
    Kind typedIROwnedObserverProjectionKind
}
type typedIROwnedDerivedBoolObserverReceipt struct{
    program *IRProgram
    planner *typedIRInterfacePlanner
    construct,derive,method typedIRDiagnosticDeclaration
    constructorABI,deriveABI,methodABI string
    parentField *types.Var
    projections [2]typedIROwnedObserverFieldBinding
    sites [2]IRSpan
    expression string
    needsIndependentLiveOwnerObservation bool
}

// The initial neutral owner receipt admits only the incoming receiver
// as the direct parent field of every fresh nonnil source return. It
// does not infer pointer identity through writes, aliases or closures.
func typedIROwnedDerivedIncomingParentCapture(p *IRProgram,b *typedIRInstanceBindings,derive *typedIROwnedLifecycleContract,parent *types.Var)error{
    fail:=func(reason string)error{return fmt.Errorf("unproved original incoming parent capture: %s",reason)}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||derive==nil||derive.Owner==nil||derive.Derived==nil||parent==nil{return fail("actual checked derive transaction")}
    pkg,_,decl,e:=typedIROwnedLifecycleSource(p,derive.Origin)
    if e!=nil||pkg==nil||pkg.Info==nil||decl==nil||decl!=derive.Declaration.decl{return fail("actual checked derive source")}
    sig,ok:=derive.Origin.Type().(*types.Signature)
    if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),parent.Type())||sig.Results().Len()!=2{return fail("actual original pointer receiver type")}
    recv:=sig.Recv()
    ids:=b.Graph.byOrigin[derive.Origin]
    if len(ids)!=1{return fail("actual unique derive instance")}
    inst:=b.Graph.Instance(ids[0]);f:=p.Function(b.functions[ids[0]])
    if inst==nil||inst.Signature==nil||inst.Signature.Recv()!=recv||f==nil||f.Body!=decl.Body||f.Receiver==0||
        p.Symbols[f.Receiver].Object!=recv||b.locals[f.Instance][recv]!=f.Receiver{return fail("actual original derive receiver slot")}
    if e:=verifyTypedIRFunction(p,f);e!=nil{return e}
    layout,ok:=derive.Derived.Underlying().(*types.Struct)
    if !ok{return fail("actual concrete derived layout")}
    ordinal:=-1
    for j:=0;j<layout.NumFields();j++{if layout.Field(j)==parent{ordinal=j}}
    if ordinal<0{return fail("actual direct parent field ordinal")}
    type sourceSite struct{receiver,ret IRSpan}
    expected:=map[IRSpan]sourceSite{}
    allowed:=map[*ast.Ident]bool{}
    invalid:=false
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if n==nil||invalid{return false}
        if _,ok:=n.(*ast.FuncLit);ok{return false}
        ret,ok:=n.(*ast.ReturnStmt);if !ok{return true}
        if len(ret.Results)!=2{invalid=true;return false}
        address,ok:=ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
        if !ok||address.Op!=token.AND{invalid=true;return false}
        literal,ok:=ast.Unparen(address.X).(*ast.CompositeLit)
        if !ok||!types.Identical(pkg.Info.TypeOf(address),types.NewPointer(derive.Derived)){invalid=true;return false}
        var id *ast.Ident
        for _,elt:=range literal.Elts{
            kv,ok:=elt.(*ast.KeyValueExpr);if !ok{invalid=true;return false}
            key,ok:=ast.Unparen(kv.Key).(*ast.Ident);if !ok{invalid=true;return false}
            if pkg.Info.Uses[key]!=parent{continue}
            value,ok:=ast.Unparen(kv.Value).(*ast.Ident)
            if !ok||pkg.Info.Uses[value]!=recv||id!=nil{invalid=true;return false}
            id=value
        }
        span:=p.SpanNode(address)
        if id==nil||span.File==0||expected[span].receiver.File!=0{invalid=true;return false}
        allowed[id]=true
        expected[span]=sourceSite{p.SpanNode(id),p.SpanNode(ret)}
        return false
    })
    if invalid||len(expected)==0{return fail("exact nonnil direct parent capture return source roster")}
    ast.Inspect(decl.Body,func(n ast.Node)bool{
        if id,ok:=n.(*ast.Ident);ok&&pkg.Info.Uses[id]==recv&&!allowed[id]{invalid=true}
        return !invalid
    })
    if invalid{return fail("receiver source use outside exact incoming parent initializers")}
    // Rejoin physical incoming receiver loads and the original returned
    // child allocations. Source variable identity alone is not custody.
    rows:=map[IRValueID]typedIRArchivedOwnerProjectionActualInstr{}
    for _,bb:=range f.Blocks[1:]{for at,op:=range bb.Instrs{for _,v:=range op.Results{
        if v==0||rows[v].b!=0{return fail("unique actual derive producer")}
        rows[v]=typedIRArchivedOwnerProjectionActualInstr{bb.ID,at,op}
    }}}
    reached:=map[IRBlockID]bool{}
    todo:=[]IRBlockID{f.Entry}
    for len(todo)!=0{
        id:=todo[len(todo)-1];todo=todo[:len(todo)-1]
        if id==0||int(id)>=len(f.Blocks){return fail("actual derive control-flow target")}
        if reached[id]{continue}
        reached[id]=true;todo=append(todo,f.Blocks[id].Term.Targets...)
    }
    pure:=func(op IRInstr)bool{
        return op.Symbol==0&&op.Callee==0&&op.Instance==0&&op.Closure==0&&op.Receiver==IRReceiverNone&&
            op.DeclaringReceiver==0&&len(op.FieldPath)==0&&!op.Spread&&!op.Ellipsis&&op.BoundMask==0&&
            op.Token==token.ILLEGAL&&op.Constant==nil&&op.Index==0&&len(op.SelectCases)==0&&!op.SelectDefault
    }
    matched:=map[IRSpan]bool{}
    receiverPlaces:=map[IRPlaceID]bool{}
    receiverLoads:=map[typedIRArchivedOwnerProjectionUse]bool{}
    for _,bb:=range f.Blocks[1:]{for at,op:=range bb.Instrs{
        if op.Op!=IRComposite||len(op.Results)!=1||
            !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,op.Results[0]),types.NewPointer(derive.Derived)){continue}
        site,ok:=expected[op.Span]
        if !ok||matched[op.Span]||!reached[bb.ID]||!pure(op)||len(op.Places)!=0||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,op.Type),types.NewPointer(derive.Derived))||
            len(op.Inputs)!=len(op.CompositeKeys){return fail("actual original derived return allocation")}
        found:=-1
        for j,key:=range op.CompositeKeys{
            if len(key)==1&&key[0]==ordinal{if found>=0{return fail("duplicate actual parent initializer")};found=j}
        }
        if found<0{return fail("actual derived allocation parent input")}
        v:=op.Inputs[found];load:=rows[v]
        if load.b!=bb.ID||load.i>=at||load.op.Op!=IRLoad||!pure(load.op)||len(load.op.CompositeKeys)!=0||len(load.op.Inputs)!=0||len(load.op.Places)!=1||
            len(load.op.Results)!=1||load.op.Results[0]!=v||load.op.Span!=site.receiver||
            !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,load.op.Type),parent.Type())||
            !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,v),parent.Type())||
            !typedIRArchivedOwnerProjectionOneUse(f,v,typedIRArchivedOwnerProjectionUse{bb.ID,at,"input",0}){
            return fail("actual original parent receiver load into exact source initializer")
        }
        place:=f.Places[load.op.Places[0]]
        if place.Kind!=IRPlaceSymbol||place.Symbol!=f.Receiver||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
            place.Span!=site.receiver||!typedIRMethodSiteIdentical(typedIRMethodSiteType(p,place.Type),parent.Type()){
            return fail("actual original parent receiver slot provenance")
        }
        if receiverPlaces[place.ID]{return fail("actual distinct incoming parent source place")}
        receiverPlaces[place.ID]=true
        receiverLoads[typedIRArchivedOwnerProjectionUse{load.b,load.i,"input",0}]=true
        childUses:=typedIRArchivedOwnerProjectionUses(f,op.Results[0])
        if len(childUses)!=1||childUses[0].kind!="input"||childUses[0].b!=bb.ID||childUses[0].i<=at{return fail("actual fresh derived result box path")}
        box:=f.Blocks[bb.ID].Instrs[childUses[0].i]
        if box.Op!=IRBox||!pure(box)||len(box.Places)!=0||len(box.CompositeKeys)!=0||len(box.Inputs)!=1||box.Inputs[0]!=op.Results[0]||len(box.Results)!=1||
            !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,box.Type),sig.Results().At(0).Type())||
            !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,box.Results[0]),sig.Results().At(0).Type()){
            return fail("actual original fresh derived interface box")
        }
        term:=bb.Term
        if term.Kind!=IRReturn||term.UseResultSlots||term.Span!=site.ret||len(term.Inputs)!=2||term.Inputs[0]!=box.Results[0]||
            !typedIRArchivedOwnerProjectionOneUse(f,box.Results[0],typedIRArchivedOwnerProjectionUse{bb.ID,len(bb.Instrs),"term",0}){
            return fail("actual direct original derived return")
        }
        matched[op.Span]=true
    }}
    if len(matched)!=len(expected){return fail("complete actual source parent-return allocation roster")}
    for _,frame:=range p.Functions{
        if frame==nil{return fail("actual complete frame roster")}
        if frame!=f&&frame.Receiver==f.Receiver{return fail("parent receiver reused in another frame")}
        for _,roster:=range [][]IRSymbolID{frame.Params,frame.Results,frame.Locals,frame.Captures,frame.CapturedCells}{
            for _,id:=range roster{if id==f.Receiver{return fail("parent receiver has an alternate storage or capture role")}}
        }
        for _,place:=range frame.Places[1:]{
            if place.Symbol==f.Receiver&&(frame!=f||!receiverPlaces[place.ID]){return fail("parent receiver has an alternate physical place")}
            if frame==f&&receiverPlaces[place.Parent]{return fail("parent receiver has an alternate physical place ancestry")}
        }
        for _,bb:=range frame.Blocks[1:]{for at,op:=range bb.Instrs{
            if op.Symbol==f.Receiver{return fail("parent receiver has a physical symbol operation")}
            if frame!=f{continue}
            for _,id:=range op.Places{
                if receiverPlaces[id]&&!receiverLoads[typedIRArchivedOwnerProjectionUse{bb.ID,at,"input",0}]{
                    return fail("parent receiver has an alternate physical load/write/address")
                }
            }
        }}
    }
    return nil
}

func typedIROwnedDerivedBoolObserverSource(p *IRProgram,q *typedIRInterfacePlanner,
    constructor,derive,observer *typedIROwnedLifecycleContract,methods []*typedIROwnedLifecycleContract,
    bindings []typedIROwnedObserverFieldBinding)(*typedIROwnedDerivedBoolObserverReceipt,error){
    fail:=func(detail string)(*typedIROwnedDerivedBoolObserverReceipt,error){
        return nil,fmt.Errorf("unproved neutral owned bool observer: %s",detail)
    }
    if p==nil||q==nil||q.program!=p||q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||
        constructor==nil||derive==nil||observer==nil||len(bindings)!=2{
        return fail("actual checked source transaction, contracts and distinct field bindings")
    }
    if e:=p.checkSourceSnapshot();e!=nil{return nil,e}
    b:=q.familyBindings
    // Reconstruct from actual checked source, not saved ABI labels.
    // The existing lifecycle shapes admit no hand/runtime operation.
    actual:=func(c *typedIROwnedLifecycleContract)(*typedIROwnedLifecycleContract,error){
        if c==nil||c.Origin==nil||c.Owner==nil{return nil,fmt.Errorf("missing original checked lifecycle contract")}
        fresh,e:=typedIROwnedLifecycleContractFor(p,c.Owner,c.Origin,c.Mode,c.Derived)
        if e!=nil{return nil,e}
        if fresh==nil||fresh.ABI!=c.ABI||fresh.Mode!=c.Mode||fresh.Owner!=c.Owner||fresh.Origin!=c.Origin||
            fresh.Derived!=c.Derived||fresh.Interface!=c.Interface||fresh.Declaration.ID!=c.Declaration.ID||
            fresh.Declaration.BodySHA256!=c.Declaration.BodySHA256||fresh.Declaration.origin!=c.Declaration.origin||
            fresh.Declaration.decl!=c.Declaration.decl{
            return nil,fmt.Errorf("different exact checked lifecycle declaration/body/ABI")
        }
        ids:=b.Graph.byOrigin[c.Origin]
        if len(ids)!=1{return nil,fmt.Errorf("missing unique actual selected ordinary source declaration")}
        inst:=b.Graph.Instance(ids[0]);f:=p.Function(b.functions[ids[0]])
        if inst==nil||inst.Origin!=c.Origin||inst.External||f==nil||f.Instance!=inst.ID||
            f.Decl!=fresh.Declaration.decl||f.Body!=f.Decl.Body||f.ManualAdapter!=0||f.Closure!=0||f.InitOwner{
            return nil,fmt.Errorf("different actual ordinary checked source declaration frame")
        }
        return fresh,nil
    }
    ac,e:=actual(constructor);if e!=nil{return nil,e}
    ad,e:=actual(derive);if e!=nil{return nil,e}
    ao,e:=actual(observer);if e!=nil{return nil,e}
    if ac.Mode!="construct_owned"||ad.Mode!="derive_owned_interface"||ao.Mode!="generated_method"||
        ac.Owner!=ad.Owner||ad.Derived==nil||ad.Derived!=ao.Owner||ad.Owner==ad.Derived||ao.Derived!=nil{
        return fail("exact construct, derive and generated concrete observer owner identities")
    }
    verified:=make([]*typedIROwnedLifecycleContract,0,len(methods))
    selected:=0
    for _,member:=range methods{
        fresh,e:=actual(member);if e!=nil{return nil,e}
        verified=append(verified,fresh)
        if fresh.Origin==ao.Origin{
            if fresh.Mode!=ao.Mode||fresh.ABI!=ao.ABI||fresh.Declaration.ID!=ao.Declaration.ID{return fail("different selected generated observer member")}
            selected++
        }
    }
    if selected!=1{return fail("exact one selected checked generated member")}
    if e:=typedIROwnedLifecycleDerivedMethods(ad,verified);e!=nil{return nil,e}
    if e:=typedIROwnedLifecycleDirectFreshReturns(p,ac);e!=nil{return nil,e}
    parentField,e:=typedIROwnedLifecycleDirectParentCapture(p,ad)
    if e!=nil||parentField==nil{return fail("exact checked source parent capture")}
    if e:=typedIROwnedDerivedIncomingParentCapture(p,b,ad,parentField);e!=nil{return nil,e}
    record,ok:=ao.Owner.Underlying().(*types.Struct)
    if !ok{return fail("actual concrete derived record")}
    for j,field:=range bindings{
        if field.Owner!=ao.Owner||field.Field==nil||field.Field==parentField||field.Field.Embedded()||
            field.Slot!=j||field.Ordinal<0||field.Ordinal>=record.NumFields()||record.Field(field.Ordinal)!=field.Field{
            return fail("separate checked derived field bindings and slots")
        }
    }
    if bindings[0].Field==bindings[1].Field||bindings[0].Ordinal==bindings[1].Ordinal||
        bindings[0].Kind!=typedIROwnedObserverBoolValue||bindings[1].Kind!=typedIROwnedObserverErrorNil||
        !types.Identical(bindings[0].Field.Type(),types.Typ[types.Bool])||
        !types.Identical(bindings[1].Field.Type(),types.Universe.Lookup("error").Type()){
        return fail("distinct exact bool value and error nil observation kinds")
    }

    pkg,file,decl,e:=typedIROwnedLifecycleSource(p,ao.Origin)
    if e!=nil||pkg==nil||pkg.Info==nil||decl==nil||decl!=ao.Declaration.decl||decl.Body==nil||len(decl.Body.List)!=1{
        return fail("actual selected original observer source")
    }
    sig,ok:=ao.Origin.Type().(*types.Signature)
    ptr:=types.NewPointer(ao.Owner)
    if !ok||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),ptr)||sig.Params().Len()!=0||
        sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool])||
        decl.Recv==nil||len(decl.Recv.List)!=1||len(decl.Recv.List[0].Names)!=1||
        pkg.Info.Defs[decl.Recv.List[0].Names[0]]!=sig.Recv(){
        return fail("actual original no-argument bool observer receiver")
    }
    ret,ok:=decl.Body.List[0].(*ast.ReturnStmt)
    if !ok||len(ret.Results)!=1{return fail("actual original observer return")}
    and,ok:=ast.Unparen(ret.Results[0]).(*ast.BinaryExpr)
    if !ok||and.Op!=token.LAND||!types.Identical(types.Default(pkg.Info.TypeOf(and)),types.Typ[types.Bool]){
        return fail("actual checked short-circuit bool expression")
    }
    equal,ok:=ast.Unparen(and.Y).(*ast.BinaryExpr)
    if !ok||equal.Op!=token.EQL||!types.Identical(types.Default(pkg.Info.TypeOf(equal)),types.Typ[types.Bool]){
        return fail("actual checked nil comparison")
    }
    nilID,ok:=ast.Unparen(equal.Y).(*ast.Ident)
    if !ok||pkg.Info.Uses[nilID]!=types.Universe.Lookup("nil"){
        return fail("actual predeclared nil observation")
    }
    var sites [2]IRSpan
    for j,expr:=range []ast.Expr{and.X,equal.X}{
        field,ok:=ast.Unparen(expr).(*ast.SelectorExpr)
        if !ok{return fail("actual direct checked receiver field")}
        base,ok:=ast.Unparen(field.X).(*ast.Ident)
        sel:=pkg.Info.Selections[field]
        binding:=bindings[j]
        if !ok||pkg.Info.Uses[base]!=sig.Recv()||sel==nil||sel.Kind()!=types.FieldVal||
            sel.Obj()!=binding.Field||len(sel.Index())!=1||sel.Index()[0]!=binding.Ordinal||
            !types.Identical(sel.Recv(),ptr)||!types.Identical(pkg.Info.TypeOf(field),binding.Field.Type()){
            return fail("actual checked source field must match its independently bound observation")
        }
        sites[j]=p.SpanNode(field)
        if sites[j].File!=file||sites[j].File==0{return fail("actual original observer field source span")}
    }
    if sites[0]==sites[1]{return fail("distinct original field observations")}
    // A fixed internal tuple has typed projection roles, not arbitrary
    // user-provided Rust identifier strings. The checked LAND operation
    // composes its two independently bound bool values in source order.
    expression:=fmt.Sprintf("(observer_snapshot.%d && observer_snapshot.%d)",bindings[0].Slot,bindings[1].Slot)
    if e:=p.checkSourceSnapshot();e!=nil{return nil,e}
    return &typedIROwnedDerivedBoolObserverReceipt{
        program:p,planner:q,construct:ac.Declaration,derive:ad.Declaration,method:ao.Declaration,
        constructorABI:ac.ABI,deriveABI:ad.ABI,methodABI:ao.ABI,parentField:parentField,
        projections:[2]typedIROwnedObserverFieldBinding{bindings[0],bindings[1]},sites:sites,
        expression:expression,needsIndependentLiveOwnerObservation:true,
    },nil
}
