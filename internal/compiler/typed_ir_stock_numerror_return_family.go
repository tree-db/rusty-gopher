package compiler

import (
    "fmt"
    "go/types"
)

// The actual ParseUint, Atoi, ParseInt and ParseFloat providers return a fresh *NumError on every
// fault, with immutable input bytes and a built-in nonnil cause. Go's
// exported fields can subsequently be changed, which makes pointer
// nonnilness alone insufficient for implicit fmt (which catches panic).
// This first contract is the closed ordinary program profile where no
// selected concrete NumError access can mutate or expose that result.
type typedIRNumErrorReturnFamily struct{
    owner *typedIRNumErrorOwner
    origin *types.Func // exact selected declaration; candidates never grant ownership
    printf *typedIRNumErrorPrintfEffects // complete retained canonical ParseUint-only effect receipt
    unit *typedIRNumErrorUnitEffects // separate actual original unit effect receipt
}

func typedIRNumErrorReturnFamilyCandidate(fn *types.Func,ordinal int)bool{
    if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="strconv"||ordinal!=1{return false}
    switch fn.Name(){case "ParseUint","Atoi","ParseInt","ParseFloat":return true}
    return false
}
func typedIRNumErrorReturnFamilyOrigin(o *typedIRNumErrorOwner,fn *types.Func)bool{
    return o!=nil&&fn!=nil&&fn.Pkg()==o.stock&&fn.Origin()==fn&&
        (fn==o.parse||fn==o.atoi||fn==o.parseInt||fn==o.parseFloat)
}
func prepareTypedIRNumErrorReturnFamily(q *typedIRInterfacePlanner,fn *types.Func)(*typedIRNumErrorReturnFamily,error){
    if q==nil||!typedIRNativeReturnedOrdinaryProfile(q.program){return nil,fmt.Errorf("native returned family is outside ordinary generated ownership scope")}
    canonical,err:=q.actualStockPackage("strconv");if err!=nil{return nil,err}
    owner,err:=checkedTypedIRNumError(q,q.program.StockProfile,canonical);if err!=nil{return nil,err}
    if !typedIRNumErrorReturnFamilyOrigin(owner,fn){return nil,fmt.Errorf("different actual strconv NumError return-family declaration")}
    if fn!=owner.parse{
        // The signed parser's existing checked sampler requires the
        // actual concrete binding transaction. At this early interface
        // proof phase retain only that identity, never install q.stock
        // or confer a prepared provider/startup/emission authority.
        b:=q.familyBindings
        if q.stock!=nil||!q.inventoryPending||!q.nativeReturnBuilding||b==nil||b.Program!=q.program||b.Graph==nil{
            return nil,fmt.Errorf("missing actual provisional signed NumError source binding")
        }
        owner.stockTxn=&preparedTypedIRStock{program:q.program,owner:q,bindings:b,profile:owner.profile}
    }
    if err:=owner.closedFactoryResultProfile();err!=nil{return nil,err}
    var printf *typedIRNumErrorPrintfEffects
    var unit *typedIRNumErrorUnitEffects
    if strictErr:=typedIRNativeReturnedClosedEffects(q);strictErr!=nil{
        // Existing factories retain the exact strict effect domain. Only
        // canonical ParseUint may nominate a complete source-bound set
        // of selected direct Printf effects; that set must rejoin the
        // actual independent final formatter and stock transaction.
        if fn!=owner.parse{return nil,strictErr}
        if len(q.program.TestRoots)!=0{
            unit,err=prepareTypedIRNumErrorUnitEffects(q,fn)
            if err!=nil||unit==nil{return nil,strictErr}
        }else{
            printf,err=prepareTypedIRNumErrorPrintfEffects(q,fn)
            if err!=nil||printf==nil{return nil,strictErr}
        }
    }
    owner.source,err=authenticateTypedIRNumErrorSource(owner.profile);if err!=nil{return nil,err}
    return &typedIRNumErrorReturnFamily{owner:owner,origin:fn,printf:printf,unit:unit},nil
}
func(r *typedIRNumErrorReturnFamily) dynamicID()IRTypeID{return r.owner.pointerID}
func(r *typedIRNumErrorReturnFamily) mayReturnNil()bool{return true}
func(r *typedIRNumErrorReturnFamily) checkProducer(f *IRFunction,i IRInstr,ordinal int)error{
    return r.checkedProducer(r.owner,f,i,ordinal)
}
func(r *typedIRNumErrorReturnFamily) checkedProducer(o *typedIRNumErrorOwner,f *IRFunction,i IRInstr,ordinal int)error{
    if r==nil||!typedIRNumErrorReturnFamilyOrigin(o,r.origin)||ordinal!=1||len(i.Results)!=2||o.symbol(i.Symbol)!=r.origin{
        return irUnsupported(i.Span,"invalid actual strconv NumError return-family producer or error result ordinal")
    }
    if r.origin==o.parse{return o.checkCall(f,i)}
    return o.checkSignedParse(f,i)
}
func(r *typedIRNumErrorReturnFamily) revalidate(s *preparedTypedIRStock)error{
    a,b:=r.owner,s.owner.nativeNumError
    if a==nil||b==nil||a.q!=s.owner||b.q!=s.owner||b.stockTxn!=s||
        a.profile!=s.profile||b.profile!=s.profile||a.stock!=b.stock||
        a.parse!=b.parse||a.atoi!=b.atoi||a.parseInt!=b.parseInt||a.parseFloat!=b.parseFloat||
        !typedIRNumErrorReturnFamilyOrigin(a,r.origin)||!typedIRNumErrorReturnFamilyOrigin(b,r.origin)||
        a.errorMethod!=b.errorMethod||a.unwrapMethod!=b.unwrapMethod||
        a.rangeVar!=b.rangeVar||a.syntaxVar!=b.syntaxVar||a.fields!=b.fields||
        a.errorKey!=b.errorKey||a.unwrapKey!=b.unwrapKey||a.recordID!=b.recordID||
        a.pointerID!=b.pointerID||!types.Identical(a.ptr,b.ptr)||!a.source.same(b.source)||
        b.box==nil||b.box.Dynamic==nil||b.box.Dynamic.ID!=a.pointerID||
        !types.Identical(b.box.Dynamic.Go,a.ptr){
        return fmt.Errorf("native returned family differs from actual prepared NumError provider")
    }
    if r.origin!=a.parse&&(a.stockTxn==nil||a.stockTxn==s||a.stockTxn.program!=s.program||
        a.stockTxn.owner!=s.owner||a.stockTxn.bindings!=s.bindings||a.stockTxn.profile!=s.profile){
        return fmt.Errorf("different final signed NumError provisional binding receipt")
    }
    if err:=a.closedFactoryResultProfile();err!=nil{return err}
    if r.unit!=nil{
        if r.printf!=nil||r.origin!=a.parse{return fmt.Errorf("mixed or non-ParseUint native unit effect receipt")}
        if err:=r.unit.revalidate(s,r);err!=nil{return err}
    }else if r.printf==nil{
        if err:=typedIRNativeReturnedClosedEffects(s.owner);err!=nil{return err}
    }else{
        if r.origin!=a.parse{return fmt.Errorf("non-ParseUint native family retained Printf effects")}
        if err:=r.printf.revalidate(s,r);err!=nil{return err}
    }
    return b.revalidatePrepared(s)
}

// Repeat the complete closed-effects check after the existing global
// producer/ordinal rejoin. The default remains strict; the first narrow
// extension belongs only to one exact canonical ParseUint contract.
// This deliberately does not call provider factories or synthesize a
// formatter, standard-use edge, or final stock transaction.
func typedIRRevalidateNativeReturnedClosedEffects(p *typedIRNativeReturnProof,s *preparedTypedIRStock)error{
    if p==nil||s==nil||p.q!=s.owner||p.bindings!=s.bindings{return fmt.Errorf("different final native returned effect transaction")}
    var owner *typedIRNumErrorReturnFamily
    for _,contract:=range p.contracts{
        if contract==nil||contract.provider==nil{return fmt.Errorf("missing actual native return effect contract")}
        if r,ok:=contract.provider.(*typedIRNumErrorReturnFamily);ok&&r!=nil&&(r.printf!=nil||r.unit!=nil){
            if owner!=nil||r.owner==nil||r.origin!=r.owner.parse||r.printf!=nil&&r.unit!=nil{return fmt.Errorf("different retained ParseUint effect owner")}
            owner=r
        }
    }
    if owner==nil{return typedIRNativeReturnedClosedEffects(p.q)}
    if len(p.contracts)!=1||len(p.byDeclaration)!=1||p.byDeclaration[typedIRNativeReturnDeclaration{fn:owner.origin,ordinal:1}]!=p.contracts[0]||p.contracts[0].provider!=owner{
        return fmt.Errorf("mixed native return contracts cannot retain ParseUint Printf effects")
    }
    if owner.unit!=nil{return owner.unit.revalidate(s,owner)}
    return owner.printf.revalidate(s,owner)
}

func(r *typedIRNumErrorReturnFamily) revalidateProducer(s *preparedTypedIRStock,source *types.Package,f *IRFunction,i IRInstr,ordinal int)error{
    if err:=r.checkProducer(f,i,ordinal);err!=nil{return err}
    owner:=s.owner.nativeNumError
    if owner==nil||!owner.owns(s.program,source,owner.stock){
        return irUnsupported(i.Span,"native returned family lacks final prepared producer source owner")
    }
    if r.origin==owner.parseFloat&&!owner.matchesParseFloatSite(f,i){return irUnsupported(i.Span,"different final returned ParseFloat site")}
    return r.checkedProducer(owner,f,i,ordinal)
}
func(r *typedIRNumErrorReturnFamily) proveFormatter(d *typedIRFmtDomain)error{
    o:=r.owner
    if o==nil||d==nil||d.q!=o.q||d.plan==nil||d.plan.errorMethod!=o.errorKey||
        typedIRFmtGoSyntaxSpec(d.spec)||!d.methodTextFmt()||!d.textFmtSupported(){
        return fmt.Errorf("typed fmt directive for native returned NumError is not yet implemented")
    }
    actual,err:=d.q.concrete(o.ptr);if err!=nil{return err}
    if actual.ID!=o.pointerID||len(actual.Methods)!=2||!types.Identical(actual.Go,o.ptr){
        return fmt.Errorf("different actual native returned NumError type")
    }
    matches:=0
    for _,m:=range actual.Methods{
        if m.Method==nil||m.ID==d.plan.formatter||m.ID==d.plan.stringer||m.Method.Name()=="Format"{
            return fmt.Errorf("unexpected native returned NumError formatter callback")
        }
        if m.ID!=o.errorKey{continue}
        matches++
        if m.Method!=o.errorMethod||m.Selection==nil||len(m.Index)!=1||
            len(m.Selection.Index())!=1||!types.Identical(m.Signature,o.methodSignature(typedIRNumErrorText)){
            return fmt.Errorf("different actual native returned NumError Error method")
        }
    }
    if matches!=1{return fmt.Errorf("missing native returned NumError Error method")}
    // The stock proof above authenticates the exact native Error
    // provider, not an arbitrary local callback. No explicit method
    // body is synthesized; existing final method dispatch is demanded.
    d.q.demanded[o.errorKey]=true
    return nil
}

func(o *typedIRNumErrorOwner) closedFactoryResultProfile()error{
    const unsupported="native NumError returned family requires no concrete NumError/opaque memory exposure in selected source"
    p:=o.q.program
    if !typedIRNativeReturnedOrdinaryProfile(p){return fmt.Errorf(unsupported)}
    // Canonical checked types, including aliases/recursive records and
    // actual generic instances, not a spelling scan. The provider's
    // private runtime type itself is not an original Go source use.
    seen:=map[types.Type]bool{}
    var contains func(types.Type)bool
    contains=func(t types.Type)bool{
        if t==nil{return false}
        t=types.Unalias(t)
        if seen[t]{return false};seen[t]=true
        switch x:=t.(type){
        case *types.Named:
            if x.Obj()==o.record.Obj(){return true}
            if args:=x.TypeArgs();args!=nil{for j:=0;j<args.Len();j++{if contains(args.At(j)){return true}}}
            return contains(x.Underlying())
        case *types.Pointer:return contains(x.Elem())
        case *types.Slice:return contains(x.Elem())
        case *types.Array:return contains(x.Elem())
        case *types.Chan:return contains(x.Elem())
        case *types.Map:return contains(x.Key())||contains(x.Elem())
        case *types.Struct:
            for j:=0;j<x.NumFields();j++{if contains(x.Field(j).Type()){return true}}
        case *types.Tuple:
            if x!=nil{for j:=0;j<x.Len();j++{if contains(x.At(j).Type()){return true}}}
        case *types.Signature:
            if x.Recv()!=nil&&contains(x.Recv().Type()){return true}
            return contains(x.Params())||contains(x.Results())
        case *types.Interface:
            for j:=0;j<x.NumExplicitMethods();j++{if contains(x.ExplicitMethod(j).Type()){return true}}
            for j:=0;j<x.NumEmbeddeds();j++{if contains(x.EmbeddedType(j)){return true}}
        case *types.TypeParam:return contains(x.Constraint())
        case *types.Union:
            for j:=0;j<x.Len();j++{if contains(x.Term(j).Type()){return true}}
        }
        return false
    }
    for _,pkg:=range p.Packages[1:]{
        src:=pkg.Source
        if src==nil||src.Type==nil||src.Info==nil{return fmt.Errorf(unsupported)}
        for _,dep:=range src.Type.Imports(){
            if dep.Path()=="unsafe"||dep.Path()=="reflect"{return fmt.Errorf(unsupported)}
        }
        for _,tv:=range src.Info.Types{if contains(tv.Type){return fmt.Errorf(unsupported)}}
        for _,obj:=range src.Info.Defs{if obj!=nil&&contains(obj.Type()){return fmt.Errorf(unsupported)}}
        for _,obj:=range src.Info.Uses{if obj!=nil&&contains(obj.Type()){return fmt.Errorf(unsupported)}}
        for _,instance:=range src.Info.Instances{
            if contains(instance.Type){return fmt.Errorf(unsupported)}
            if args:=instance.TypeArgs;args!=nil{for j:=0;j<args.Len();j++{if contains(args.At(j)){return fmt.Errorf(unsupported)}}}
        }
        for _,selection:=range src.Info.Selections{
            if selection==nil||contains(selection.Recv())||contains(selection.Type()){return fmt.Errorf(unsupported)}
        }
    }
    checkType:=func(id IRTypeID)bool{
        return id!=0&&(int(id)>=len(p.Types)||contains(p.Types[id].Go))
    }
    for _,f:=range p.Functions{
        if f==nil||f.ManualAdapter!=0||f.localResource!=nil||checkType(f.Signature){return fmt.Errorf(unsupported)}
        for _,v:=range f.Values{if checkType(v.Type){return fmt.Errorf(unsupported)}}
        for _,place:=range f.Places{if checkType(place.Type){return fmt.Errorf(unsupported)}}
        for _,block:=range f.Blocks{for _,op:=range block.Instrs{
            if checkType(op.Type)||checkType(op.DeclaringReceiver){return fmt.Errorf(unsupported)}
        }}
    }
    return nil
}
