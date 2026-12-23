package compiler

import (
    _ "embed"
    "fmt"
    "go/types"
    "strings"
)

// Stock ABI mapping is a table of checked canonical Go package objects
// and parameter/result signatures. It is not keyed by caller, module,
// function-body shape or fixture. Unknown external call semantics remain
// explicit unsupported operations of the generic backend.

//go:embed runtime/go_interface_std.rs
var typedIRInterfaceStdRuntime []byte

type typedIRStdCallKind uint8
const (
    typedIRStdErrorNew typedIRStdCallKind = iota+1
    typedIRStdPrint
    typedIRStdPrintln
    typedIRStdIOCopy
    typedIRStdIOReadAtLeast
    typedIRStdIOReadFull
)
type typedIRStdCallPlan struct{
    kind typedIRStdCallKind
    errorMethod,stringer,formatter typedIRMethodID
    read,write,writeTo,readFrom typedIRMethodID
}

func (q *typedIRInterfacePlanner) nativeErrorMethod()(typedIRMethodID,error){
    keys,err:=q.required(types.Universe.Lookup("error").Type())
    if err!=nil{return 0,err}
    if len(keys)!=1{return 0,fmt.Errorf("checked builtin Go error method set is not canonical")}
    return keys[0],nil
}
func (q *typedIRInterfacePlanner) nativeInterfaceMethod(pkg *types.Package,name string)(types.Type,typedIRMethodID,error){
    if pkg==nil{return nil,0,fmt.Errorf("missing native interface package")}
    obj,_:=pkg.Scope().Lookup(name).(*types.TypeName)
    if obj==nil||obj.Pkg()!=pkg{return nil,0,fmt.Errorf("missing checked native interface %s.%s",pkg.Path(),name)}
    keys,err:=q.required(obj.Type());if err!=nil{return nil,0,err}
    if len(keys)!=1{return nil,0,fmt.Errorf("unexpected native method set %s.%s",pkg.Path(),name)}
    return obj.Type(),keys[0],nil
}
func irStdSignature(sig *types.Signature,variadic bool,params,results []types.Type)bool{
    if sig==nil||sig.Recv()!=nil||sig.Variadic()!=variadic||sig.Params().Len()!=len(params)||sig.Results().Len()!=len(results){return false}
    for i,t:=range params{if t==nil||!types.Identical(sig.Params().At(i).Type(),t){return false}}
    for i,t:=range results{if t==nil||!types.Identical(sig.Results().At(i).Type(),t){return false}}
    return true
}

func (q *typedIRInterfacePlanner) standardInterfaceCall(id IRSymbolID)(*typedIRStdCallPlan,error){
    if id==0||int(id)>=len(q.program.Symbols){return nil,nil}
    s:=q.program.Symbols[id]
    fn,_:=s.Object.(*types.Func)
    if fn==nil||fn.Pkg()==nil||fn.Pkg().Scope().Lookup(fn.Name())!=fn{return nil,nil}
    pkg:=fn.Pkg()
    if q.program.packageIDs[pkg]!=0||!q.program.StockPaths[pkg.Path()]{return nil,nil} // an actual translated package owns its original body
    sig,_:=fn.Type().(*types.Signature)
    errType:=types.Universe.Lookup("error").Type()
    intType:=types.Typ[types.Int]
    bytesType:=types.NewSlice(types.Typ[types.Byte])
    p:=&typedIRStdCallPlan{}
    switch pkg.Path(){
    case "errors":
        if fn.Name()!="New"{return nil,nil}
        if !irStdSignature(sig,false,[]types.Type{types.Typ[types.String]},[]types.Type{errType}){
            return nil,fmt.Errorf("unexpected canonical errors.New signature")
        }
        p.kind=typedIRStdErrorNew
    case "fmt":
        switch fn.Name(){
        case "Print":p.kind=typedIRStdPrint
        case "Println":p.kind=typedIRStdPrintln
        default:return nil,nil
        }
        if !irStdSignature(sig,true,[]types.Type{types.NewSlice(types.Universe.Lookup("any").Type())},[]types.Type{intType,errType}){
            return nil,fmt.Errorf("unexpected canonical fmt print signature")
        }
        _,key,err:=q.nativeInterfaceMethod(pkg,"Stringer");if err!=nil{return nil,err}
        p.stringer=key
        _,key,err=q.nativeInterfaceMethod(pkg,"Formatter");if err!=nil{return nil,err}
        p.formatter=key
    case "io":
        switch fn.Name(){
        case "Copy":p.kind=typedIRStdIOCopy
        case "ReadAtLeast":p.kind=typedIRStdIOReadAtLeast
        case "ReadFull":p.kind=typedIRStdIOReadFull
        default:return nil,nil
        }
        reader,key,err:=q.nativeInterfaceMethod(pkg,"Reader");if err!=nil{return nil,err};p.read=key
        writer,key,err:=q.nativeInterfaceMethod(pkg,"Writer");if err!=nil{return nil,err};p.write=key
        _,key,err=q.nativeInterfaceMethod(pkg,"WriterTo");if err!=nil{return nil,err};p.writeTo=key
        _,key,err=q.nativeInterfaceMethod(pkg,"ReaderFrom");if err!=nil{return nil,err};p.readFrom=key
        params:=[]types.Type{reader,bytesType};result:=intType
        if p.kind==typedIRStdIOCopy{params=[]types.Type{writer,reader};result=types.Typ[types.Int64]}
        if p.kind==typedIRStdIOReadAtLeast{params=append(params,intType)}
        if !irStdSignature(sig,false,params,[]types.Type{result,errType}){return nil,fmt.Errorf("unexpected canonical %s signature",fn.FullName())}
    default:return nil,nil
    }
    key,err:=q.nativeErrorMethod();if err!=nil{return nil,err}
    p.errorMethod=key
    return p,nil
}

// Record a real checked native operation in the original source package.
// The final package startup coordinator can substitute only a directly
// imported stock package whose native provider is actually used; an
// unused blank import or unsupported type-only dependency is not
// silently turned into a no-op startup.
func (q *typedIRInterfacePlanner) recordStandardUse(pk IRPackageID,symbol IRSymbolID) error{
    if pk==0||int(pk)>=len(q.program.Packages)||symbol==0||int(symbol)>=len(q.program.Symbols){return fmt.Errorf("invalid native import owner")}
    src:=q.program.Packages[pk].Source
    obj:=q.program.Symbols[symbol].Object
    if src==nil||src.Type==nil||obj==nil||obj.Pkg()==nil{return fmt.Errorf("missing checked native import package")}
    dep:=obj.Pkg();source:=src.Type
    found:=false
    for _,d:=range source.Imports(){if d==dep{found=true;break}}
    if !found||!q.program.StockPaths[dep.Path()]||q.program.packageIDs[dep]!=0{
        return fmt.Errorf("native operation is not from the same checked direct stock import")
    }
    if q.standardUses[source]==nil{q.standardUses[source]=make(map[*types.Package]bool)}
    q.standardUses[source][dep]=true
    return nil
}

func (q *typedIRInterfacePlanner) ownsStandardImport(source,dep *types.Package)bool{
    if q==nil||q.program==nil||source==nil||dep==nil||q.program.packageIDs[source]==0||
        q.program.packageIDs[dep]!=0||!q.program.StockPaths[dep.Path()]||!q.standardUses[source][dep]{
        return false
    }
    for _,d:=range source.Imports(){
        if d==dep{return true}
    }
    return false
}

func (q *typedIRInterfacePlanner) demandStandardMethods(p *typedIRStdCallPlan){
    switch p.kind{
    case typedIRStdPrint,typedIRStdPrintln:
        q.demanded[p.errorMethod]=true
        q.demanded[p.stringer]=true
    case typedIRStdIOCopy:
        q.demanded[p.read]=true
        q.demanded[p.write]=true
        q.demanded[p.writeTo]=true
        q.demanded[p.readFrom]=true
    case typedIRStdIOReadAtLeast,typedIRStdIOReadFull:
        q.demanded[p.read]=true
    }
}

func irStdMethod(key typedIRMethodID)string{return fmt.Sprintf("crate::go_interface::MethodKey(%d)",key)}
func (e *irRustEmitter) interfaceStandardCall(i IRInstr)(string,bool,error){
    plan,err:=e.interfaces.standardInterfaceCall(i.Symbol);if err!=nil{return "",true,err}
    if plan==nil{return "",false,nil}
    args:=make([]string,len(i.Inputs));for j,v:=range i.Inputs{args[j]="("+e.value(v)+").clone()"}
    var call string
    switch plan.kind{
    case typedIRStdErrorNew:
        if len(args)!=1||len(i.Results)>1{return "",true,fmt.Errorf("malformed errors.New IR call")}
        call=fmt.Sprintf("crate::go_interface_std::new_text_error(%s,%s)",args[0],irStdMethod(plan.errorMethod))
    case typedIRStdPrint,typedIRStdPrintln:
        if len(i.Results)!=0{return "",true,fmt.Errorf("typed-ir fmt print return/error transport is not yet implemented")}
        if len(i.Inputs)!=1{return "",true,fmt.Errorf("native fmt print requires the actual packed variadic slice")}
        t,err:=irInterfaceValueType(e.p,e.fn,i.Inputs[0]);if err!=nil{return "",true,err}
        if !types.Identical(t,types.NewSlice(types.Universe.Lookup("any").Type())){
            return "",true,fmt.Errorf("native fmt print requires the checked []any argument")
        }
        call=fmt.Sprintf("crate::go_interface_std::print_discard(&(%s).to_vec(),%t,crate::go_interface_std::FormatKeys { error: %s, stringer: %s, formatter: %s }).expect(\"unsupported Go default formatter\")",args[0],plan.kind==typedIRStdPrintln,irStdMethod(plan.errorMethod),irStdMethod(plan.stringer),irStdMethod(plan.formatter))
    case typedIRStdIOCopy,typedIRStdIOReadAtLeast,typedIRStdIOReadFull:
        function:="copy";count:=2
        if plan.kind==typedIRStdIOReadAtLeast{function="read_at_least";count=3}
        if plan.kind==typedIRStdIOReadFull{function="read_full"}
        if len(args)!=count||(len(i.Results)!=0&&len(i.Results)!=2){return "",true,fmt.Errorf("malformed typed io native call")}
        keys:=fmt.Sprintf("crate::go_interface_std::IoKeys { error: %s, read: %s, write: %s, write_to: %s, read_from: %s }",irStdMethod(plan.errorMethod),irStdMethod(plan.read),irStdMethod(plan.write),irStdMethod(plan.writeTo),irStdMethod(plan.readFrom))
        call="crate::go_interface_std::"+function+"("+strings.Join(append(args,keys),", ")+")"
    default:return "",true,fmt.Errorf("invalid typed standard interface call")
    }
    switch len(i.Results){
    case 0:return call+";",true,nil
    case 1:return e.value(i.Results[0])+" = "+call+";",true,nil
    case 2:
        tmp:=fmt.Sprintf("native_result_%d",i.Results[0])
        return fmt.Sprintf("{ let %s = %s; %s = %s.0; %s = %s.1; }",tmp,call,e.value(i.Results[0]),tmp,e.value(i.Results[1]),tmp),true,nil
    }
    return "",true,fmt.Errorf("unexpected typed native call result tuple")
}

// Canonical stock I/O error variables are actual process singletons.
// Their mutable replacement by a Go program is not yet implemented;
// the backend must refuse assignments rather than silently keep the old
// sentinel. Access through the qualified object, never matching a local
// variable named EOF.
func (q *typedIRInterfacePlanner) standardIOError(id IRSymbolID)(string,typedIRMethodID,error){
    if id==0||int(id)>=len(q.program.Symbols){return "",0,nil}
    v,_:=q.program.Symbols[id].Object.(*types.Var)
    if v==nil||v.Pkg()==nil||v.Pkg().Path()!="io"||q.program.packageIDs[v.Pkg()]!=0||!q.program.StockPaths[v.Pkg().Path()]||v.Pkg().Scope().Lookup(v.Name())!=v{return "",0,nil}
    var variant string
    switch v.Name(){
    case "EOF":variant="Eof"
    case "ErrUnexpectedEOF":variant="UnexpectedEof"
    case "ErrShortWrite":variant="ShortWrite"
    case "ErrShortBuffer":variant="ShortBuffer"
    default:return "",0,nil
    }
    if !types.Identical(v.Type(),types.Universe.Lookup("error").Type()){return "",0,fmt.Errorf("unexpected canonical io error variable type")}
    key,err:=q.nativeErrorMethod();return variant,key,err
}
func (e *irRustEmitter) interfaceStandardLoad(i IRInstr)(string,bool,error){
    if len(i.Places)!=1||len(i.Results)!=1{return "",false,nil}
    id:=i.Places[0];if id==0||int(id)>=len(e.fn.Places){return "",false,nil}
    slot:=e.fn.Places[id]
    if slot.Kind!=IRPlaceSymbol{return "",false,nil}
    variant,key,err:=e.interfaces.standardIOError(slot.Symbol);if err!=nil{return "",true,err}
    if variant==""{return "",false,nil}
    return fmt.Sprintf("%s = crate::go_interface_std::io_error(crate::go_interface_std::IoError::%s,%s);",e.value(i.Results[0]),variant,irStdMethod(key)),true,nil
}
func (e *irRustEmitter) interfaceStandardStore(i IRInstr)(string,bool,error){
    for _,id:=range i.Places{
        if id==0||int(id)>=len(e.fn.Places){continue}
        slot:=e.fn.Places[id];if slot.Kind!=IRPlaceSymbol{continue}
        variant,_,err:=e.interfaces.standardIOError(slot.Symbol);if err!=nil{return "",true,err}
        if variant!=""{return "",true,fmt.Errorf("assignment to stock io error variable is not yet implemented")}
    }
    return "",false,nil
}

// Native fmt default formatting currently has exact typed scalar and
// Error/Stringer adapters. Prove those actual dynamic arguments at the
// typed-IR boundary; do not translate unknown valid Go values into a
// Rust program that fails at runtime merely because its formatter is
// missing. This is a local def/use proof of the real packed variadic
// Slice and its element values, independent of unrelated interface
// boxes, program names, or source-body patterns.
type typedIRFmtDomain struct {
    q *typedIRInterfacePlanner
    fn *IRFunction
    plan *typedIRStdCallPlan
    defs map[IRValueID]IRInstr
    uses map[IRValueID]int
    locals map[IRSymbolID]bool
    escaped map[IRSymbolID]bool
    writes map[IRSymbolID][]IRValueID
    active map[IRValueID]bool
    definite map[IRValueID]bool
}
func (q *typedIRInterfacePlanner) proveNativeFmtDomain(fn *IRFunction,i IRInstr,plan *typedIRStdCallPlan)error{
    if plan.kind!=typedIRStdPrint&&plan.kind!=typedIRStdPrintln{return nil}
    if len(i.Inputs)!=1||len(i.Results)!=0{
        return fmt.Errorf("native fmt print requires the actual packed variadic slice and discarded return")
    }
    proof:=&typedIRFmtDomain{q:q,fn:fn,plan:plan,defs:map[IRValueID]IRInstr{},uses:map[IRValueID]int{},
        locals:map[IRSymbolID]bool{},escaped:map[IRSymbolID]bool{},writes:map[IRSymbolID][]IRValueID{},active:map[IRValueID]bool{},definite:map[IRValueID]bool{}}
    for _,local:=range fn.Locals{proof.locals[local]=true}
    for _,id:=range append(append(append([]IRSymbolID{},fn.Params...),fn.Results...),fn.Captures...){
        proof.escaped[id]=true
    }
    if fn.Receiver!=0{proof.escaped[fn.Receiver]=true}
    for _,id:=range fn.CapturedCells{proof.escaped[id]=true}
    // Count actual place operand uses too: a slice referenced by a
    // saved indexed/field place must not masquerade as fresh private
    // argument packing.
    for _,place:=range fn.Places{
        if place.Base!=0{proof.uses[place.Base]++}
        if place.Index!=0{proof.uses[place.Index]++}
    }
    for _,b:=range fn.Blocks{
        assigned:=map[IRSymbolID]bool{}
        for _,v:=range b.Term.Inputs{proof.uses[v]++}
        for _,op:=range b.Instrs{
            for _,v:=range op.Inputs{proof.uses[v]++}
            if op.Callee!=0{proof.uses[op.Callee]++}
            for _,v:=range op.Results{
                if _,exists:=proof.defs[v];exists{return fmt.Errorf("native fmt proof found nonunique typed value producer")}
                proof.defs[v]=op
            }
            if op.Op==IRStore{
                if len(op.Places)!=len(op.Inputs){return fmt.Errorf("native fmt proof found malformed typed store")}
                for j,id:=range op.Places{
                    if id==0||int(id)>=len(fn.Places){return fmt.Errorf("native fmt proof found invalid store place")}
                    place:=fn.Places[id]
                    if place.Kind==IRPlaceSymbol{proof.writes[place.Symbol]=append(proof.writes[place.Symbol],op.Inputs[j]);assigned[place.Symbol]=true}
                }
            }
            if op.Op==IRDeclare||op.Op==IRZero{
                if op.Symbol!=0{delete(assigned,op.Symbol)}
                for _,id:=range op.Places{if id!=0&&int(id)<len(fn.Places){place:=fn.Places[id];if place.Kind==IRPlaceSymbol{delete(assigned,place.Symbol)}}}
            }
            if op.Op==IRLoad&&len(op.Places)==1&&len(op.Results)==1{
                id:=op.Places[0]
                if id!=0&&int(id)<len(fn.Places){place:=fn.Places[id];if place.Kind==IRPlaceSymbol{proof.definite[op.Results[0]]=assigned[place.Symbol]}}
            }
            if op.Op==IRAddress||op.Op==IRMakeClosure||op.Op==IRDefer{
                for _,id:=range op.Places{
                    if id==0||int(id)>=len(fn.Places){return fmt.Errorf("native fmt proof found invalid escaped place")}
                    place:=fn.Places[id]
                    if place.Kind==IRPlaceSymbol{proof.escaped[place.Symbol]=true}
                }
            }
            // Any other direct symbol initialization with an operand is
            // not the ordinary explicit Store contract. Fail closed if
            // that local is later used by the formatter proof.
            if op.Op==IRDeclare&&len(op.Inputs)!=0{
                if op.Symbol!=0{proof.escaped[op.Symbol]=true}
                for _,id:=range op.Places{
                    if id!=0&&int(id)<len(fn.Places){place:=fn.Places[id];if place.Kind==IRPlaceSymbol{proof.escaped[place.Symbol]=true}}
                }
            }
        }
    }
    return proof.packed(i.Inputs[0])
}

func (d *typedIRFmtDomain) packed(v IRValueID)error{
    t,err:=irInterfaceValueType(d.q.program,d.fn,v);if err!=nil{return err}
    if !types.Identical(t,types.NewSlice(types.Universe.Lookup("any").Type())){
        return fmt.Errorf("native fmt domain requires actual checked []any")
    }
    op,ok:=d.defs[v];if !ok{return fmt.Errorf("native fmt variadic input producer is unknown")}
    if op.Op==IRZero{return nil} // nil variadic slice has no dynamic arguments
    if op.Op!=IRComposite||d.uses[v]!=1||op.Index!=len(op.Inputs)||len(op.CompositeKeys)!=len(op.Inputs){
        return fmt.Errorf("typed-ir native fmt spread/shared variadic argument domain is not yet implemented")
    }
    for j,arg:=range op.Inputs{
        if len(op.CompositeKeys[j])!=1||op.CompositeKeys[j][0]!=j{
            return fmt.Errorf("native fmt variadic composite is not a checked sequential pack")
        }
        if err:=d.value(arg);err!=nil{return err}
    }
    return nil
}
func (d *typedIRFmtDomain) concrete(t types.Type,origin IRValueID)error{
    actual,err:=d.q.concrete(t);if err!=nil{return err}
    methods:=map[typedIRMethodID]bool{}
    for _,m:=range actual.Methods{methods[m.ID]=true}
    if methods[d.plan.formatter]{
        return fmt.Errorf("typed-ir native fmt custom Formatter of %s is not yet implemented",t)
    }
    if methods[d.plan.errorMethod]||methods[d.plan.stringer]{
        // Go fmt catches a nil-pointer method panic (including the
        // implicit value-receiver dereference wrapper) and writes
        // <nil> instead of propagating it. Generic panic/recover and
        // that formatter-specific boundary are not installed here.
        // A possible nil dynamic pointer must therefore refuse at
        // compile time, not produce a Rust panic from ordinary fmt.
        if _,pointer:=actual.Go.Underlying().(*types.Pointer);pointer&&
            !d.pointerNonNil(origin,map[IRValueID]bool{}){
            return fmt.Errorf("typed-ir native fmt possibly nil dynamic pointer method receiver %s is not yet proved",actual.Go)
        }
        return d.proveFormatterCallback(actual)
    }
    if b,ok:=actual.Go.Underlying().(*types.Basic);ok{
        switch b.Kind(){
        case types.Bool,types.String,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Uintptr:
            return nil
        }
    }
    return fmt.Errorf("typed-ir native fmt default formatter for dynamic %s is not yet implemented",t)
}
func (d *typedIRFmtDomain) value(v IRValueID)error{
    if d.active[v]{return fmt.Errorf("native fmt cyclic dynamic argument producer is not yet proved")}
    d.active[v]=true;defer delete(d.active,v)
    t,err:=irInterfaceValueType(d.q.program,d.fn,v);if err!=nil{return err}
    if _,iface:=typedIRRuntimeInterface(t);!iface{return fmt.Errorf("native fmt element is not a checked runtime interface")}
    op,ok:=d.defs[v];if !ok{return fmt.Errorf("native fmt dynamic argument producer is unknown")}
    switch op.Op{
    case IRZero:
        return nil
    case IRBox,IRConvert:
        if len(op.Inputs)!=1{return fmt.Errorf("malformed native fmt typed conversion")}
        src,err:=irInterfaceValueType(d.q.program,d.fn,op.Inputs[0]);if err!=nil{return err}
        if _,iface:=typedIRRuntimeInterface(src);iface{return d.value(op.Inputs[0])}
        if op.Op!=IRBox{return fmt.Errorf("native fmt dynamic argument requires an actual interface box")}
        box,err:=d.q.Box(src,t);if err!=nil{return err}
        if box.Nil{return nil}
        if box.Dynamic==nil{return fmt.Errorf("native fmt concrete dynamic box was not checked")}
        return d.concrete(box.Dynamic.Go,op.Inputs[0])
    case IRTypeAssert:
        // A successful asserted interface retains the dynamic source;
        // comma-ok failure yields a true nil interface. Either case
        // has the same supported default-format family or nil.
        if len(op.Inputs)!=1{return fmt.Errorf("malformed native fmt interface assertion")}
        return d.value(op.Inputs[0])
    case IRCall:
        plan,err:=d.q.standardInterfaceCall(op.Symbol);if err!=nil{return err}
        if plan!=nil&&plan.kind==typedIRStdErrorNew{return nil}
        return fmt.Errorf("native fmt returned dynamic value has no formatter-family proof")
    case IRLoad:
        if len(op.Places)!=1{return fmt.Errorf("malformed native fmt load")}
        id:=op.Places[0]
        if id==0||int(id)>=len(d.fn.Places){return fmt.Errorf("native fmt load place is invalid")}
        place:=d.fn.Places[id]
        if place.Kind!=IRPlaceSymbol{return fmt.Errorf("native fmt dynamic nonlocal storage is not yet proved")}
        variant,_,err:=d.q.standardIOError(place.Symbol);if err!=nil{return err}
        if variant!=""{return nil} // actual stock errorString sentinel
        if place.Symbol==0||int(place.Symbol)>=len(d.q.program.Symbols)||!d.locals[place.Symbol]||d.escaped[place.Symbol]||d.q.program.Symbols[place.Symbol].Global{
            return fmt.Errorf("native fmt dynamic value from escaped/nonlocal storage is not yet proved")
        }
        // A nonescaping local is initially nil. Every typed Store to
        // that exact slot must belong to the supported dynamic family.
        for _,source:=range d.writes[place.Symbol]{
            if err:=d.value(source);err!=nil{return err}
        }
        return nil
    }
    return fmt.Errorf("typed-ir native fmt dynamic producer operation %d is not yet proved",op.Op)
}

// Conservative nonnil proof for the actual pointer source of an
// interface box. A Go allocation or successful addressable place
// yields a nonnil pointer. Pointer conversions retain that identity.
// For a private local require a store in the same executed basic
// block before the actual load, and prove every reaching store source.
// Cycles, parameters, escaped/captured slots, unknown calls and typed
// nil zeros are intentionally unsupported at the fmt boundary.
func (d *typedIRFmtDomain) pointerNonNil(v IRValueID,seen map[IRValueID]bool)bool{
    if seen[v]{return false}
    seen[v]=true;defer delete(seen,v)
    t,err:=irInterfaceValueType(d.q.program,d.fn,v);if err!=nil{return false}
    if _,ptr:=t.Underlying().(*types.Pointer);!ptr{return false}
    op,ok:=d.defs[v];if !ok{return false}
    switch op.Op{
    case IRNew:
        return true
    case IRAddress:
        if len(op.Places)!=1{return false}
        id:=op.Places[0];if id==0||int(id)>=len(d.fn.Places){return false}
        place:=d.fn.Places[id]
        switch place.Kind{
        case IRPlaceSymbol,IRPlaceField,IRPlaceIndex:return true
        case IRPlaceDeref:return d.pointerNonNil(place.Base,seen)
        }
    case IRConvert:
        return len(op.Inputs)==1&&d.pointerNonNil(op.Inputs[0],seen)
    case IRLoad:
        if len(op.Places)!=1||!d.definite[v]{return false}
        id:=op.Places[0];if id==0||int(id)>=len(d.fn.Places){return false}
        place:=d.fn.Places[id]
        if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(d.q.program.Symbols)||
            !d.locals[place.Symbol]||d.escaped[place.Symbol]||d.q.program.Symbols[place.Symbol].Global{return false}
        writes:=d.writes[place.Symbol]
        if len(writes)==0{return false}
        for _,from:=range writes{if !d.pointerNonNil(from,seen){return false}}
        return true
    }
    return false
}
