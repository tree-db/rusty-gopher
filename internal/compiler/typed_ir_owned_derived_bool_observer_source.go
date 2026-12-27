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
