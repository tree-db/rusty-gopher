package compiler

import (
    "fmt"
    "go/types"
)

func typedIRFmtIsAggregate(t types.Type)bool{
    if t==nil{return false}
    switch t.Underlying().(type){case *types.Struct,*types.Array,*types.Slice,*types.Map:return true}
    return false
}

// This is not a relaxation of the existing strict aggregate predicate
// or arbitrary dynamic value formatting. An actual ordinary v/+v sink
// may additionally demand a specifically selected direct concrete
// value-receiver Error/Stringer on an actual visible child type.
func(d *typedIRFmtDomain) proveNestedOrdinaryAggregate(root *typedIRDynamicType)error{
    if root==nil||!typedIRFmtOrdinaryAggregateSpec(d.spec)||!typedIRFmtIsAggregate(root.Go){
        return fmt.Errorf("missing checked ordinary aggregate formatter")
    }
    q:=d.q
    pending:=map[IRTypeID]typedIRMethodID{}
    active:=map[types.Type]bool{}
    var visit func(types.Type,bool,bool)error
    visit=func(t types.Type,child,visible bool)error{
        if t==nil{return fmt.Errorf("missing actual nested formatter type")}
        t=types.Unalias(t)
        if child&&typedIRFmtChildMethods(t){
            // Reflection does not generally expose a private field as
            // an interface. First scope requires an entirely visible
            // field path for a callback, not a guessed private-value
            // method or a visibility inheritance approximation.
            if !visible{return fmt.Errorf("typed fmt hidden child callback of %s is not yet proved",t)}
            if _,pointer:=t.Underlying().(*types.Pointer);pointer{
                return fmt.Errorf("typed fmt nested pointer callback of %s is not yet proved nonnil",t)
            }
            if _,iface:=typedIRRuntimeInterface(t);iface{
                return fmt.Errorf("typed fmt nested dynamic interface callback is not yet proved")
            }
            actual,err:=q.concrete(t);if err!=nil{return err}
            var chosen *typedIRMethodBinding
            for j:=range actual.Methods{
                m:=&actual.Methods[j]
                // A possible custom Formatter must never be treated
                // as a Stringer or ordinary scalar.
                if m.Method==nil||m.Method.Name()=="Format"{return fmt.Errorf("typed fmt nested custom Formatter of %s is not yet proved",t)}
                if m.ID==d.plan.errorMethod{chosen=m}
            }
            if chosen==nil{
                for j:=range actual.Methods{
                    m:=&actual.Methods[j]
                    if m.ID==d.plan.stringer{chosen=m;break}
                }
            }
            if chosen==nil||chosen.ID==0||chosen.Selection==nil||len(chosen.Index)!=1{
                return fmt.Errorf("unproved actual selected nested Error/Stringer of %s",t)
            }
            // Reuse the same exact source-body total-return predicate
            // that already controls implicit root formatting callbacks.
            if err=d.proveFormatterCallback(actual);err!=nil{
                // A separately checked total local lookup body may be
                // provisionally selected as a direct nested value method.
                // It cannot register a generic fmt recovery/catcher grant.
                if typedIRFmtNestedLookupSource(q.program,q,actual,chosen)==nil{return err}
            }
            owner,declaring,fields,dynamic,err:=typedIRRootForSelection(chosen.Selection)
            if err!=nil{return err}
            if dynamic||len(fields)!=0||declaring==nil||!types.Identical(declaring,actual.Go)||
                owner.Func==nil||owner.Func.Pkg()==nil||q.program.packageIDs[owner.Func.Pkg()]==0{
                return fmt.Errorf("typed fmt nested callback requires actual direct local value receiver")
            }
            if old:=pending[actual.ID];old!=0&&old!=chosen.ID{return fmt.Errorf("conflicting actual nested formatter method")}
            pending[actual.ID]=chosen.ID
            // Go's handleMethods consumes the whole value here. We do
            // not inspect its otherwise unused underlying aggregate.
            return nil
        }
        if typedIRFmtDefaultScalar(t){return nil}
        if active[t]{return fmt.Errorf("recursive ordinary nested aggregate format is not yet proved")}
        active[t]=true;defer delete(active,t)
        switch a:=t.Underlying().(type){
        case *types.Array:return visit(a.Elem(),true,visible)
        case *types.Slice:return visit(a.Elem(),true,visible)
        case *types.Map:
            if !typedIRFmtSortedKey(a.Key()){return fmt.Errorf("typed fmt nested map key order is not yet proved")}
            if err:=visit(a.Key(),true,visible);err!=nil{return err}
            return visit(a.Elem(),true,visible)
        case *types.Struct:
            for j:=0;j<a.NumFields();j++{
                f:=a.Field(j)
                if err:=visit(f.Type(),true,visible&&f.Exported());err!=nil{return err}
            }
            return nil
        }
        return fmt.Errorf("typed fmt ordinary nested child %s is not yet proved",t)
    }
    if err:=visit(root.Go,false,true);err!=nil{return err}
    if len(pending)==0{return fmt.Errorf("typed fmt aggregate %s lacks a proved nested method route",root.Go)}
    // Commit only a complete root proof. These are actual selected
    // child method bodies, independent of whether the program also
    // boxes such a value elsewhere. Do not mark arbitrary types boxed
    // or demand other methods from a child's method set.
    for id,key:=range pending{
        if old:=q.fmtNestedMethods[id];old!=0&&old!=key{return fmt.Errorf("different proved nested formatter method")}
    }
    if q.fmtNestedMethods==nil{q.fmtNestedMethods=map[IRTypeID]typedIRMethodID{}}
    if q.fmtNestedRoots==nil{q.fmtNestedRoots=map[IRTypeID]bool{}}
    for id,key:=range pending{q.fmtNestedMethods[id]=key}
    q.fmtNestedRoots[root.ID]=true
    return nil
}

func(q *typedIRInterfacePlanner) fmtConcreteAlready(t types.Type)*typedIRDynamicType{
    if q==nil||t==nil{return nil}
    for _,actual:=range q.dynamic{
        if actual!=nil&&types.Identical(actual.Go,t){return actual}
    }
    return nil
}
func(q *typedIRInterfacePlanner) fmtNestedAggregateProved(t types.Type)bool{
    actual:=q.fmtConcreteAlready(t)
    return actual!=nil&&q.fmtNestedRoots[actual.ID]
}

// The actual selected direct local value method is bound by the same
// converged dynamic-method graph. We render its Go value-receiver copy,
// rather than inventing an interface box or source-spelled callback.
func(e *irRustEmitter) fmtNestedMethodExpression(t types.Type,ref string)(string,error){
    q:=e.interfaces
    actual:=q.fmtConcreteAlready(t)
    if actual==nil{return "",fmt.Errorf("missing final actual nested formatter type")}
    key:=q.fmtNestedMethods[actual.ID]
    if key==0{return "",fmt.Errorf("missing final proved nested formatter method")}
    for _,m:=range actual.Methods{
        if m.ID!=key{continue}
        if m.Selection==nil||len(m.Index)!=1||m.Receiver==nil||!types.Identical(m.Receiver,actual.Go)||
            m.Signature==nil||m.Signature.Params().Len()!=0||m.Signature.Results().Len()!=1||
            !types.Identical(m.Signature.Results().At(0).Type(),types.Typ[types.String]){
            return "",fmt.Errorf("different final actual nested value method selection")
        }
        if _,pointer:=actual.Go.Underlying().(*types.Pointer);pointer{return "",fmt.Errorf("unexpected final nested pointer formatter")}
        local:=q.methodSymbols[m.Selection]
        f:=e.p.Function(local)
        if f==nil||f.Receiver==0||f.Instance==0||len(f.Params)!=0||len(f.Results)!=1{
            return "",fmt.Errorf("missing final actual nested formatter method body")
        }
        // New nested total lookup admission is only provisional until
        // its complete live method frame is rejoined at final emission.
        // Keep the original simple total method contract unchanged.
        if !typedIRTotalStringMethod(e.p,m.Method)&&!typedIRFmtNestedLookupPhysical(e.p,q,actual,&m,f){
            return "",fmt.Errorf("typed fmt nested total lookup method lacks exact source and physical proof")
        }
        call:=e.symbol(local)+"((*("+ref+")).clone())"
        return "crate::go_fmt_scalar::aggregate_text("+call+", spec)",nil
    }
    return "",fmt.Errorf("different final actual nested formatter method")
}
