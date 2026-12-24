package compiler

import (
    "fmt"
    "go/token"
    "go/types"
    "strings"
)

// The Rust interface backend uses the same single carrier for all Go
// runtime interfaces (including error). No interface's static spelling
// changes its representation. Concrete nominal identity lives in the
// checked TypeKey and methods in typed semantic MethodKeys.
func (e *irRustEmitter) interfaceType(id IRTypeID) (string,bool,error) {
    if id==0 || int(id)>=len(e.p.Types) { return "",false,nil }
    t:=e.p.Types[id].Go
    if t==nil{return "",false,nil} // synthetic IR state is not a Go runtime value
    if _,ok:=typedIRRuntimeInterface(t);ok {return "crate::go_interface::InterfaceValue",true,nil}
    if types.Identical(t,types.Typ[types.UntypedNil]) {
        // This temporary is never a boxed concrete value. Its typed
        // conversion produces the actual carrier or pointer zero.
        return "()",true,nil
    }
    return "",false,nil
}

func (e *irRustEmitter) interfaceZero(id IRTypeID) (string,bool,error) {
    if id==0 || int(id)>=len(e.p.Types) {return "",false,nil}
    t:=e.p.Types[id].Go
    if t==nil{return "",false,nil} // synthetic IR state is not a Go runtime value
    if _,ok:=typedIRRuntimeInterface(t);ok {return "crate::go_interface::InterfaceValue::nil()",true,nil}
    if types.Identical(t,types.Typ[types.UntypedNil]) { return "()",true,nil }
    return "",false,nil
}

func irInterfaceValueType(p *IRProgram,f *IRFunction,id IRValueID) (types.Type,error) {
    if p==nil||f==nil||id==0||int(id)>=len(f.Values){return nil,fmt.Errorf("invalid typed IR interface operand")}
    tid:=f.Values[id].Type
    if tid==0||int(tid)>=len(p.Types)||p.Types[tid].Go==nil{return nil,fmt.Errorf("invalid typed IR interface operand type")}
    return p.Types[tid].Go,nil
}

func irInterfaceMethodObject(p *IRProgram,id IRSymbolID) (*types.Func,error) {
    if id==0 || int(id)>=len(p.Symbols){return nil,fmt.Errorf("missing checked interface method symbol")}
    fn,_:=p.Symbols[id].Object.(*types.Func)
    if fn==nil{return nil,fmt.Errorf("interface call symbol is not a checked Go method")}
    return fn,nil
}

// Validate the real concrete T projection and the reached runtime
// interface using the shared checked callable receiver metadata. The
// actual required method key/signature belongs to that interface, not T.
func(q *typedIRInterfacePlanner) constraintInterfaceMethod(f *IRFunction,i IRInstr)(*typedIRInterfaceInvocation,error){
    if q==nil||q.program==nil{return nil,fmt.Errorf("missing actual constraint interface method owner")}
    _,decl,method,err:=typedIRConstraintInterfaceProjection(q.program,f,i);if err!=nil{return nil,err}
    plan,err:=q.MethodFor(q.program.Types[decl].Go,method);if err!=nil{return nil,err}
    result,err:=irInterfaceValueType(q.program,f,i.Results[0]);if err!=nil{return nil,err}
    if plan==nil||!typedIRStockBoundSignatureMatches(result,plan.Signature){
        return nil,irUnsupported(i.Span,"different checked constraint interface bound signature")
    }
    return plan,nil
}

// Intern all dynamic descriptor/method signatures before Rust emission
// allocates memory type layouts. This prepass walks ordinary IR order
// and uses only types/IDs, never a source file, fixture or function name.
func prepareTypedIRInterfaces(p *IRProgram,bindings ...*typedIRInstanceBindings) (*typedIRInterfacePlanner,error) {
    q:=newTypedIRInterfacePlanner(p)
    if q==nil {return nil,fmt.Errorf("missing typed interface program")}
    if len(bindings)>1{return nil,fmt.Errorf("multiple actual interface binding graphs")}
    if len(bindings)==1{
        b:=bindings[0]
        if b==nil||b.Program!=p||b.Graph==nil{return nil,fmt.Errorf("missing matching checked interface binding graph")}
        // Native fmt may solve direct families in this prepass, before
        // the stock transaction is prepared. Retain the same actual
        // already-lowered source graph; never reconstruct a receipt.
        q.familyBindings=b
    }
    for _,f:=range p.Functions{
        for _,b:=range f.Blocks{
            for _,i:=range b.Instrs{
                switch i.Op{
                case IRBox,IRTypeAssert:
                    if len(i.Inputs)!=1 || i.Type==0 || int(i.Type)>=len(p.Types) {
                        return nil,fmt.Errorf("malformed typed interface conversion or assertion")
                    }
                    src,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil{return nil,err}
                    dst:=p.Types[i.Type].Go
                    if i.Op==IRBox {
                        if _,err=q.Box(src,dst);err!=nil{return nil,err}
                    }else{
                        if _,err=q.Assert(src,dst);err!=nil{return nil,err}
                    }
                case IRCall:
                    plan,err:=q.standardInterfaceCall(i.Symbol);if err!=nil{return nil,err}
                    if plan!=nil{
                        q.demandStandardMethods(plan)
                        if err:=q.proveNativeFmtDomain(f,i,plan);err!=nil{return nil,err}
                        if err:=q.recordStandardUse(f.Package,i.Symbol);err!=nil{return nil,err}
                    }
                case IRDefer:
                    if err:=q.planDeferredFmt(f,i);err!=nil{return nil,err}
                case IRLoad,IRStore:
                    for _,id:=range i.Places{
                        if id==0||int(id)>=len(f.Places){continue}
                        slot:=f.Places[id];if slot.Kind!=IRPlaceSymbol{continue}
                        variant,_,err:=q.standardIOError(slot.Symbol);if err!=nil{return nil,err}
                        if variant!=""{if err:=q.recordStandardUse(f.Package,slot.Symbol);err!=nil{return nil,err}}
                    }
                case IRCallInterface,IRMethodRef:
                    if i.Receiver==IRReceiverConstraintInterface{
                        // T was sampled at method-value creation. The
                        // actual promoted runtime interface is reached
                        // only at invocation, so demand its checked
                        // method before dynamic root expansion.
                        method,err:=q.constraintInterfaceMethod(f,i);if err!=nil{return nil,err}
                        q.demanded[method.Method]=true
                        continue
                    }
                    if len(i.Inputs)==0 {
                        if i.Op!=IRMethodRef||len(i.Results)!=1{continue}
                        src,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil{return nil,err}
                        sig,_:=src.Underlying().(*types.Signature)
                        if sig==nil||sig.Params().Len()==0{continue}
                        root:=sig.Params().At(0).Type()
                        reached,err:=typedIRSelectedReceiver(root,i.FieldPath);if err!=nil{return nil,err}
                        if _,iface:=typedIRRuntimeInterface(reached);!iface{continue}
                        // A promoted interface method expression has an
                        // explicit outer record/pointer argument. Its
                        // dynamic receiver is the checked embedded
                        // interface reached at invocation, not the outer
                        // static function parameter's method set.
                        p.TypeID(root);p.TypeID(reached)
                        fn,err:=irInterfaceMethodObject(p,i.Symbol);if err!=nil{return nil,err}
                        method,err:=q.MethodFor(reached,fn);if err!=nil{return nil,err};q.demanded[method.Method]=true
                        continue
                    }
                    src,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil{return nil,err}
                    if _,ok:=typedIRRuntimeInterface(src);!ok {
                        if i.Op==IRCallInterface{return nil,fmt.Errorf("interface call has non-interface receiver")}
                        continue
                    }
                    fn,err:=irInterfaceMethodObject(p,i.Symbol);if err!=nil{return nil,err}
                    method,err:=q.MethodFor(src,fn);if err!=nil{return nil,err};q.demanded[method.Method]=true
                }
            }
        }
    }
    return q,nil
}

func irInterfaceKeys(keys []typedIRMethodID) string {
    out:=make([]string,0,len(keys))
    for _,key:=range keys{out=append(out,fmt.Sprintf("crate::go_interface::MethodKey(%d)",key))}
    return "&["+strings.Join(out,", ")+"]"
}
func irInterfaceRustText(s string)string{
    var out strings.Builder
    out.WriteByte('"')
    for _,r:=range s{
        switch{
        case r=='"'||r=='\\':out.WriteByte('\\');out.WriteRune(r)
        case r>=32&&r<=126:out.WriteRune(r)
        default:fmt.Fprintf(&out,"\\u{%x}",r)
        }
    }
    out.WriteByte('"')
    return out.String()
}
func irInterfaceTuple(items []string) string {
    if len(items)==0{return "()"}
    // The trailing comma is essential for the one-argument tuple.
    return "("+strings.Join(items,", ")+",)"
}
func (e *irRustEmitter) interfaceTupleTypes(t *types.Tuple) ([]string,error) {
    out:=make([]string,t.Len())
    for i:=range out{
        r,err:=e.rustType(e.p.TypeID(t.At(i).Type()));if err!=nil{return nil,err}
        out[i]=r
    }
    return out,nil
}
func (e *irRustEmitter) interfaceMethodTypes(s *types.Signature)(string,string,error){
    a,err:=e.interfaceTupleTypes(s.Params());if err!=nil{return "","",err}
    r,err:=e.interfaceTupleTypes(s.Results());if err!=nil{return "","",err}
    result:=irInterfaceTuple(r);if len(r)==1{result=r[0]}
    return irInterfaceTuple(a),result,nil
}

// The Rust record declaration uses this common layout name for the
// checked field index. Do not infer a field route from textual selectors.
func irInterfaceField(i int,f *types.Var)string{return fmt.Sprintf("f_%d_%s",i,name(f.Name()))}

// Construct the exact receiver represented by a go/types.Selection.
// A value receiver gets a Go copy, pointer receiver gets the same
// allocation/header. Promoted field routes are Places, not reread
// arbitrary raw Rust addresses. No user callback runs during a borrow.
func (e *irRustEmitter) interfaceReceiver(dynamic types.Type,m typedIRMethodBinding)(string,error){
    current:=types.Unalias(dynamic)
    place:="crate::go_memory::Place::new((*receiver).clone())"
    if len(m.Index)==0{return "",fmt.Errorf("missing actual method selection path")}
    for _,index:=range m.Index[:len(m.Index)-1]{
        if ptr,ok:=current.Underlying().(*types.Pointer);ok{
            place="("+place+").load().deref_place()"
            current=types.Unalias(ptr.Elem())
        }
        record,ok:=current.Underlying().(*types.Struct)
        if !ok||index<0||index>=record.NumFields(){return "",fmt.Errorf("invalid checked promoted method field projection")}
        f:=record.Field(index);field:=irInterfaceField(index,f)
        place=fmt.Sprintf("(%s).field(%d, |v| &v.%s, |v| &mut v.%s)",place,index,field,field)
        current=types.Unalias(f.Type())
    }
    target:=types.Unalias(m.Receiver)
    if types.Identical(current,target){return "("+place+").load()",nil}
    if ptr,ok:=current.Underlying().(*types.Pointer);ok&&types.Identical(ptr.Elem(),target){
        return "("+place+").load().deref_place().load()",nil
    }
    if ptr,ok:=target.(*types.Pointer);ok&&types.Identical(ptr.Elem(),current){
        // The actual concrete method set proved that this promoted
        // pointer receiver exists. The projected Place retains identity.
        return "("+place+").address()",nil
    }
    return "",fmt.Errorf("checked method receiver projection %s to %s is not implemented",current,target)
}

// Typed Go equality rather than Rust's blanket trait equality. The
// generated expression works on shared references and returns a Result,
// preserving recursive dynamic comparability. Blank struct fields do
// not participate in Go equality.
func (e *irRustEmitter) interfaceCompare(t types.Type,left,right string,depth int)(string,error){
    t=types.Unalias(t)
    if !types.Comparable(t){return "",fmt.Errorf("uncomparable concrete Go type %s",t)}
    if _,ok:=typedIRRuntimeInterface(t);ok{return fmt.Sprintf("(%s).go_equal(%s)",left,right),nil}
    switch k:=t.Underlying().(type){
    case *types.Basic:
        switch k.Kind(){
        case types.Bool,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Uintptr,types.Float32,types.Float64,types.String:
            return fmt.Sprintf("Ok::<bool,crate::go_interface::EqualityFault>((%s) == (%s))",left,right),nil
        }
    case *types.Pointer:
        return fmt.Sprintf("Ok::<bool,crate::go_interface::EqualityFault>((%s).same(%s))",left,right),nil
    case *types.Struct:
        parts:=[]string{}
        for i:=0;i<k.NumFields();i++{
            f:=k.Field(i);if f.Name()=="_"{continue}
            field:=irInterfaceField(i,f)
            q,err:=e.interfaceCompare(f.Type(),"&("+left+")."+field,"&("+right+")."+field,depth+1)
            if err!=nil{return "",err};parts=append(parts,"("+q+")?")
        }
        if len(parts)==0{return "Ok::<bool,crate::go_interface::EqualityFault>(true)",nil}
        return "Ok::<bool,crate::go_interface::EqualityFault>("+strings.Join(parts," && ")+")",nil
    case *types.Array:
        a,b:=fmt.Sprintf("a_%d",depth),fmt.Sprintf("b_%d",depth)
        item,err:=e.interfaceCompare(k.Elem(),a,b,depth+1);if err!=nil{return "",err}
        return fmt.Sprintf("{ let mut same_%d = true; for (%s,%s) in (%s).0.iter().zip((%s).0.iter()) { if !(%s)? { same_%d = false; break; } } Ok::<bool,crate::go_interface::EqualityFault>(same_%d) }",depth,a,b,left,right,item,depth,depth),nil
    }
    return "",fmt.Errorf("typed interface comparison for %s is not implemented",t)
}

// Map-key validation cannot be implemented by comparing the key with
// itself: e.g. an earlier float NaN could hide an invalid dynamic field.
// Visit every interface-valued comparable aggregate member.
func (e *irRustEmitter) interfaceKeyValidation(t types.Type,ref string,depth int)(string,error){
    t=types.Unalias(t)
    if !types.Comparable(t){return "",fmt.Errorf("uncomparable Go key %s",t)}
    if _,ok:=typedIRRuntimeInterface(t);ok{return fmt.Sprintf("(%s).map_key_validate()",ref),nil}
    switch k:=t.Underlying().(type){
    case *types.Basic,*types.Pointer:
        return "Ok::<(),crate::go_interface::EqualityFault>(())",nil
    case *types.Struct:
        parts:=[]string{}
        for i:=0;i<k.NumFields();i++{
            f:=k.Field(i);if f.Name()=="_"{continue}
            x,err:=e.interfaceKeyValidation(f.Type(),"&("+ref+")."+irInterfaceField(i,f),depth+1)
            if err!=nil{return "",err};parts=append(parts,"("+x+")?;")
        }
        return "{ "+strings.Join(parts," ")+" Ok::<(),crate::go_interface::EqualityFault>(()) }",nil
    case *types.Array:
        a:=fmt.Sprintf("a_%d",depth);x,err:=e.interfaceKeyValidation(k.Elem(),a,depth+1)
        if err!=nil{return "",err}
        return fmt.Sprintf("{ for %s in (%s).0.iter() { (%s)?; } Ok::<(),crate::go_interface::EqualityFault>(()) }",a,ref,x),nil
    }
    return "",fmt.Errorf("typed interface key validation for %s is not implemented",t)
}

func (e *irRustEmitter) interfaceBoxExpression(plan *typedIRInterfaceBox,source string)(string,error){
    if plan.Nil{return "crate::go_interface::InterfaceValue::nil()",nil}
    if plan.ReuseDynamic{return "("+source+").rebox_interface()",nil}
    d:=plan.Dynamic;if d==nil{return "",fmt.Errorf("missing checked concrete dynamic type")}
    repr,err:=e.rustType(e.p.TypeID(d.Go));if err!=nil{return "",err}
    keys:=make([]typedIRMethodID,0,len(d.Methods))
    for _,m:=range d.Methods{keys=append(keys,m.ID)}
    out:=fmt.Sprintf("crate::go_interface::BoxBuilder::<%s>::new(crate::go_interface::TypeInfo { key: crate::go_interface::TypeKey(%d), name: %s, comparable: %t }, (%s).clone(), %s)",repr,d.ID,irInterfaceRustText(d.Name),d.Comparable,source,irInterfaceKeys(keys))
    for _,m:=range d.Methods{
        // Full declared membership is independent of callable coverage.
        // Only the actual converged dynamic demand graph can invoke
        // these adapters. An absent demanded body is an error.
        if !e.interfaces.demanded[m.ID]{continue}
        local:=e.interfaces.methodSymbols[m.Selection]
        native:=e.interfaces.nativeStringReaderMethods[m.Selection]
        num:=e.interfaces.nativeNumErrorMethods[m.Selection]
        _,iface:=typedIRRuntimeInterface(m.Receiver)
        if !iface&&native==nil&&num==0&&e.p.Function(local)==nil{
            return "",fmt.Errorf("demanded Go method %s needs a bound concrete emitted instance",m.Method.FullName())
        }
        arg,result,err:=e.interfaceMethodTypes(m.Signature);if err!=nil{return "",err}
        receiver,err:=e.interfaceReceiver(d.Go,m);if err!=nil{return "",err}
        args:=make([]string,m.Signature.Params().Len())
        for i:=range args{args[i]=fmt.Sprintf("arguments.%d",i)}
        var call string
        if iface{
            call=fmt.Sprintf("(%s).bind_method::<%s,%s>(crate::go_interface::MethodKey(%d)).expect(\"Go interface method dispatch\").call(arguments)",receiver,arg,result,m.ID)
        }else if num!=0{
            call,err=e.numErrorMethodCall(num,receiver)
            if err!=nil{return "",err}
        }else if native!=nil{
            call,err=e.stringReaderMethodCall(native,receiver,args)
            if err!=nil{return "",err}
        }else{
            call=e.symbol(local)+"("+strings.Join(append([]string{receiver},args...),", ")+")"
        }
        out+=fmt.Sprintf(".method::<%s,%s>(crate::go_interface::MethodKey(%d), |receiver: &%s, arguments: %s| -> %s { %s })",arg,result,m.ID,repr,arg,result,call)
    }
    if d.Comparable{
        expr,err:=e.interfaceCompare(d.Go,"left","right",0);if err!=nil{return "",err}
        validate,err:=e.interfaceKeyValidation(d.Go,"key",0);if err!=nil{return "",err}
        out+=fmt.Sprintf(".comparable(|left: &%s, right: &%s| -> Result<bool, crate::go_interface::EqualityFault> { %s }).key_validator(|key: &%s| -> Result<(), crate::go_interface::EqualityFault> { %s })",repr,repr,expr,repr,validate)
    }
    // Default scalar fmt adapters are chosen from the actual underlying
    // checked Go type. Floating shortest output reuses the pinned exact
    // Dragonbox runtime; aggregate/Formatter remain explicit holds.
    if b,ok:=d.Go.Underlying().(*types.Basic);ok{
        switch b.Kind(){
        case types.String:
            out+=".default_format(true, |value| (*value).clone()).scalar_atom(|value| crate::go_interface::ScalarAtom::Text((*value).clone()))"
        case types.Bool:
            out+=".default_format(false, |value| if *value { b\"true\".to_vec() } else { b\"false\".to_vec() }).scalar_atom(|value| crate::go_interface::ScalarAtom::Bool(*value))"
        case types.Int,types.Int8,types.Int16,types.Int32,types.Int64:
            out+=".default_format(false, |value| value.to_string().into_bytes()).scalar_atom(|value| crate::go_interface::ScalarAtom::Signed(*value as i64))"
        case types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Uintptr:
            out+=".default_format(false, |value| value.to_string().into_bytes()).scalar_atom(|value| crate::go_interface::ScalarAtom::Unsigned(*value as u64))"
        case types.Float32:
            out+=".default_format(false, crate::go_fmt_scalar::shortest_f32).scalar_atom(|value| crate::go_interface::ScalarAtom::Float32(*value))"
        case types.Float64:
            out+=".default_format(false, crate::go_fmt_scalar::shortest_f64).scalar_atom(|value| crate::go_interface::ScalarAtom::Float64(*value))"
        }
    }
    branches,err:=e.staticAggregateFmtBranches(d.Go,"value");if err!=nil{return "",err}
    if len(branches)!=0{
        branches=append(branches,"Err(crate::go_fmt_scalar::ScalarFormatFault::Unsupported)")
        out+=fmt.Sprintf(".aggregate_format(|value: &%s, spec: crate::go_fmt_scalar::Spec| -> Result<Vec<u8>,crate::go_fmt_scalar::ScalarFormatFault> { %s })",repr,strings.Join(branches," "))
    }
    return out+".finish()",nil
}

// These operations write the common SSA-like temporary slots already
// declared by the shared Rust emitter. The possibly panicking checks
// are still actual dynamic operations; exact Go panic/recover text and
// unwinding are a separate generic runtime integration.
func (e *irRustEmitter) interfaceInstruction(i IRInstr)(string,bool,error){
    valueType:=func(v IRValueID)(types.Type,error){return irInterfaceValueType(e.p,e.fn,v)}
    if e.interfaces==nil{return "",false,nil}
    q:=e.interfaces
    switch i.Op{
    case IRCall:
        return e.interfaceStandardCall(i)
    case IRLoad:
        return e.interfaceStandardLoad(i)
    case IRStore:
        return e.interfaceStandardStore(i)
    case IRBox:
        if len(i.Inputs)!=1||len(i.Results)!=1||i.Type==0||int(i.Type)>=len(e.p.Types){return "",true,fmt.Errorf("malformed typed interface box")}
        src,err:=valueType(i.Inputs[0]);if err!=nil{return "",true,err}
        plan,err:=q.Box(src,e.p.Types[i.Type].Go);if err!=nil{return "",true,err}
        expr,err:=e.interfaceBoxExpression(plan,e.value(i.Inputs[0]));if err!=nil{return "",true,err}
        return e.value(i.Results[0])+" = "+expr+";",true,nil
    case IRTypeAssert:
        if len(i.Inputs)!=1||(len(i.Results)!=1&&len(i.Results)!=2)||i.Type==0||int(i.Type)>=len(e.p.Types){return "",true,fmt.Errorf("malformed typed interface assertion")}
        src,err:=valueType(i.Inputs[0]);if err!=nil{return "",true,err}
        a,err:=q.Assert(src,e.p.Types[i.Type].Go);if err!=nil{return "",true,err}
        var extract string
        if a.InterfaceTarget{
            extract="("+e.value(i.Inputs[0]) + ").assert_interface("+irInterfaceKeys(a.Required)+")"
        }else{
            repr,err:=e.rustType(a.Concrete.ID);if err!=nil{return "",true,err}
            extract=fmt.Sprintf("(%s).assert_concrete::<%s>(crate::go_interface::TypeKey(%d))",e.value(i.Inputs[0]),repr,a.Concrete.ID)
        }
        if len(i.Results)==1{
            return e.value(i.Results[0])+" = "+extract+".expect(\"Go interface type assertion failed\");",true,nil
        }
        z,err:=e.zero(i.Type);if err!=nil{return "",true,err}
        tmp:=fmt.Sprintf("assertion_%d",i.Results[0])
        return fmt.Sprintf("{ let %s = %s; %s = %s.is_some(); %s = %s.unwrap_or_else(|| %s); }",tmp,extract,e.value(i.Results[1]),tmp,e.value(i.Results[0]),tmp,z),true,nil
    case IRCallInterface:
        if len(i.Inputs)==0{return "",true,fmt.Errorf("missing checked interface receiver")}
        recv,err:=valueType(i.Inputs[0]);if err!=nil{return "",true,err}
        m,err:=irInterfaceMethodObject(e.p,i.Symbol);if err!=nil{return "",true,err}
        plan,err:=q.MethodFor(recv,m);if err!=nil{return "",true,err}
        params:=plan.Signature.Params().Len()
        actual:=len(i.Inputs)-1
        if actual!=params||(len(i.Results)!=0&&len(i.Results)!=plan.Signature.Results().Len()){
            return "",true,fmt.Errorf("typed interface call argument/result tuple mismatch")
        }
        for j,v:=range i.Results{
            actualType,err:=valueType(v);if err!=nil{return "",true,err}
            if !types.Identical(actualType,plan.Signature.Results().At(j).Type()){
                return "",true,fmt.Errorf("checked interface call result type differs from actual method signature")
            }
        }
        a,r,err:=e.interfaceMethodTypes(plan.Signature);if err!=nil{return "",true,err}
        // The actual front end has already packed or sampled the final
        // variadic slice. Preserve the single real Go header.
        args:=make([]string,0,actual)
        for j,v:=range i.Inputs[1:]{
            actualType,err:=valueType(v);if err!=nil{return "",true,err}
            if !types.Identical(actualType,plan.Signature.Params().At(j).Type()){
                return "",true,fmt.Errorf("checked interface call argument type differs from its actual method signature")
            }
            args=append(args,"("+e.value(v)+").clone()")
        }
        call:=fmt.Sprintf("(%s).bind_method::<%s,%s>(crate::go_interface::MethodKey(%d)).expect(\"Go interface method dispatch\").call(%s)",e.value(i.Inputs[0]),a,r,plan.Method,irInterfaceTuple(args))
        switch len(i.Results){
        case 0:return call+";",true,nil
        case 1:return e.value(i.Results[0])+" = "+call+";",true,nil
        default:
            tmp:=fmt.Sprintf("interface_result_%d",i.Results[0]);out:="{ let "+tmp+" = "+call+";"
            for k,v:=range i.Results{out+=fmt.Sprintf(" %s = %s.%d;",e.value(v),tmp,k)}
            return out+" }",true,nil
        }
    case IRMethodRef:
        if i.Receiver==IRReceiverConstraintInterface{
            plan,err:=q.constraintInterfaceMethod(e.fn,i);if err!=nil{return "",true,err}
            a,r,err:=e.interfaceMethodTypes(plan.Signature);if err!=nil{return "",true,err}
            // The original T value/header is captured now; the real
            // embedded interface and its method are selected afresh
            // only after the caller evaluated its arguments.
            dynamic,err:=e.callableConstraintInterfaceReceiver(i,"submitted");if err!=nil{return "",true,err}
            expr:=fmt.Sprintf("{ let submitted = (%s).clone(); crate::go_callable::Func::<%s,%s>::new(move |args: %s| -> %s { (%s).bind_method::<%s,%s>(crate::go_interface::MethodKey(%d)).expect(\"Go interface method dispatch\").call(args) }) }",
                e.value(i.Inputs[0]),a,r,a,r,dynamic,a,r,plan.Method)
            return e.value(i.Results[0])+" = "+expr+";",true,nil
        }
        if len(i.Inputs)==0&&len(i.Results)==1{
            result,err:=valueType(i.Results[0]);if err!=nil{return "",true,err}
            sig,_:=result.Underlying().(*types.Signature)
            if sig==nil||sig.Params().Len()==0{return "",false,nil}
            receiver:=sig.Params().At(0).Type()
            reached,err:=typedIRSelectedReceiver(receiver,i.FieldPath);if err!=nil{return "",true,err}
            if _,iface:=typedIRRuntimeInterface(reached);!iface{return "",false,nil}
            m,err:=irInterfaceMethodObject(e.p,i.Symbol);if err!=nil{return "",true,err}
            plan,err:=q.MethodFor(reached,m);if err!=nil{return "",true,err}
            if sig.Params().Len()!=plan.Signature.Params().Len()+1||
                !types.Identical(sig.Results(),plan.Signature.Results())||
                sig.Variadic()!=plan.Signature.Variadic(){
                return "",true,fmt.Errorf("malformed checked interface method expression signature")
            }
            args:=make([]string,plan.Signature.Params().Len())
            for k:=range args{
                if !types.Identical(sig.Params().At(k+1).Type(),plan.Signature.Params().At(k).Type()){
                    return "",true,fmt.Errorf("method expression parameter differs from actual checked method")
                }
                args[k]=fmt.Sprintf("args.%d",k+1)
            }
            a,r,err:=e.interfaceMethodTypes(plan.Signature);if err!=nil{return "",true,err}
            input,_,err:=e.interfaceMethodTypes(sig);if err!=nil{return "",true,err}
            // A method expression has no captured receiver. The same
            // generic B projection used by ordinary concrete methods
            // reaches the sampled embedded interface at invocation.
            // For a direct interface expression this path is empty.
            dynamic,err:=e.callableMethodReceiver("args.0",e.p.TypeID(receiver),e.p.TypeID(reached),i.FieldPath);if err!=nil{return "",true,err}
            expr:=fmt.Sprintf("crate::go_callable::Func::<%s,%s>::new(|args: %s| -> %s { (%s).bind_method::<%s,%s>(crate::go_interface::MethodKey(%d)).expect(\"Go interface method dispatch\").call(%s) })",input,r,input,r,dynamic,a,r,plan.Method,irInterfaceTuple(args))
            return e.value(i.Results[0])+" = "+expr+";",true,nil
        }
        if len(i.Inputs)!=1||len(i.Results)!=1{return "",false,nil}
        recv,err:=valueType(i.Inputs[0]);if err!=nil{return "",true,err}
        if _,iface:=typedIRRuntimeInterface(recv);!iface{return "",false,nil}
        m,err:=irInterfaceMethodObject(e.p,i.Symbol);if err!=nil{return "",true,err}
        plan,err:=q.MethodFor(recv,m);if err!=nil{return "",true,err}
        result,err:=valueType(i.Results[0]);if err!=nil{return "",true,err}
        sig,_:=result.Underlying().(*types.Signature)
        if sig==nil||!types.Identical(sig.Params(),plan.Signature.Params())||
            !types.Identical(sig.Results(),plan.Signature.Results())||
            sig.Variadic()!=plan.Signature.Variadic(){
            return "",true,fmt.Errorf("bound interface callable signature differs from actual selected method")
        }
        a,r,err:=e.interfaceMethodTypes(plan.Signature);if err!=nil{return "",true,err}
        // Capture the already evaluated receiver and bind before any
        // later reassignment. Use the shared callable representation.
        expr:=fmt.Sprintf("{ let bound = (%s).bind_method::<%s,%s>(crate::go_interface::MethodKey(%d)).expect(\"Go interface method binding\"); crate::go_callable::Func::<%s,%s>::new(move |args: %s| -> %s { bound.call(args) }) }",e.value(i.Inputs[0]),a,r,plan.Method,a,r,a,r)
        return e.value(i.Results[0])+" = "+expr+";",true,nil
    case IRIsNil:
        if len(i.Inputs)!=1||len(i.Results)!=1{return "",false,nil}
        t,err:=valueType(i.Inputs[0]);if err!=nil{return "",true,err}
        if _,iface:=typedIRRuntimeInterface(t);!iface{return "",false,nil}
        if i.Token!=token.EQL&&i.Token!=token.NEQ{return "",true,fmt.Errorf("malformed typed interface nil comparison")}
        expr:="("+e.value(i.Inputs[0])+").is_nil()"
        if i.Token==token.NEQ{expr="!("+expr+")"}
        return e.value(i.Results[0])+" = "+expr+";",true,nil
    case IRBinary:
        if i.Token!=token.EQL && i.Token!=token.NEQ{return "",false,nil}
        if len(i.Inputs)!=2||len(i.Results)!=1{return "",false,nil}
        a,err:=valueType(i.Inputs[0]);if err!=nil{return "",true,err}
        b,err:=valueType(i.Inputs[1]);if err!=nil{return "",true,err}
        _,ia:=typedIRRuntimeInterface(a);_,ib:=typedIRRuntimeInterface(b)
        if !ia&&!ib{return "",false,nil}
        if !ia||!ib{return "",true,fmt.Errorf("Go interface equality requires checked boxing of both operands")}
        cmp:=fmt.Sprintf("(%s).go_equal(&%s).expect(\"Go interface equality\")",e.value(i.Inputs[0]),e.value(i.Inputs[1]))
        if i.Token==token.NEQ{cmp="!("+cmp+")"}
        return e.value(i.Results[0])+" = "+cmp+";",true,nil
    }
    return "",false,nil
}
