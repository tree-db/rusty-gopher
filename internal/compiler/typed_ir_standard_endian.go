package compiler

// Canonical standard-library endian operations for the generic typed IR.
// The receiver is the real Go nominal value (an empty record), not a
// special source spelling. Ordinary slice views retain their backing and
// offset. No assembly, unsafe reinterpretation or native Go calls survive
// in the generated program.

import (
    "crypto/sha256"
    "fmt"
    "go/types"
    "os"
    "path/filepath"
    "strings"
)

type typedIREndianOwner struct {
    variable *types.Var
    receiver *types.Named
    little bool
}

func typedIREndianVariable(p *IRProgram, v *types.Var) (*typedIREndianOwner,error) {
    if p==nil||v==nil||v.Pkg()==nil||v.Pkg().Path()!="encoding/binary"||
        !p.StockPaths[v.Pkg().Path()]||p.packageIDs[v.Pkg()]!=0||
        v.Pkg().Scope().Lookup(v.Name())!=v{return nil,nil}
    var little bool
    var name string
    switch v.Name(){
    case "LittleEndian":little,name=true,"littleEndian"
    case "BigEndian":name="bigEndian"
    default:return nil,nil
    }
    recv,ok:=types.Unalias(v.Type()).(*types.Named)
    if !ok||recv.Obj()==nil||recv.Obj().Pkg()!=v.Pkg()||recv.Obj().Name()!=name||
        typedIRParamLen(recv.TypeParams())!=0||(recv.TypeArgs()!=nil&&recv.TypeArgs().Len()!=0){
        return nil,fmt.Errorf("canonical binary.%s receiver identity differs",v.Name())
    }
    shape,ok:=recv.Underlying().(*types.Struct)
    if !ok||shape.NumFields()!=0{return nil,fmt.Errorf("canonical binary.%s is not the stateless record",v.Name())}
    return &typedIREndianOwner{variable:v,receiver:recv,little:little},nil
}

type typedIREndianMethod struct {
    owner *typedIREndianOwner
    method *types.Func
    signature *types.Signature
    width int
    put bool
}

// Resolve the actual declaring receiver from the checked method set. A
// user-defined method, NativeEndian, pointer-only method or unrelated
// external package with the same names is not the stock ABI.
func typedIREndianMethodPlan(p *IRProgram, method *types.Func) (*typedIREndianMethod,error) {
    if p==nil||method==nil||method.Pkg()==nil||method.Pkg().Path()!="encoding/binary"||
        !p.StockPaths[method.Pkg().Path()]||p.packageIDs[method.Pkg()]!=0{return nil,nil}
    sig,ok:=method.Type().(*types.Signature)
    if !ok||sig.Recv()==nil{return nil,nil}
    for _,name:=range []string{"LittleEndian","BigEndian"}{
        v,_:=method.Pkg().Scope().Lookup(name).(*types.Var)
        owner,err:=typedIREndianVariable(p,v);if err!=nil{return nil,err}
        if owner==nil||!types.Identical(sig.Recv().Type(),owner.receiver){continue}
        sel:=types.NewMethodSet(owner.receiver).Lookup(method.Pkg(),method.Name())
        if sel==nil{return nil,fmt.Errorf("canonical binary receiver has no selected method %s",method.Name())}
        actual,_:=sel.Obj().(*types.Func)
        if actual==nil||actual.Origin()!=method.Origin(){return nil,fmt.Errorf("binary method differs from checked method-set object")}
        if sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return nil,fmt.Errorf("unexpected variadic or generic binary endian method")}
        plan:=&typedIREndianMethod{owner:owner,method:actual,signature:sig}
        var kind types.BasicKind
        switch method.Name(){
        case "Uint16":plan.width,kind=2,types.Uint16
        case "Uint32":plan.width,kind=4,types.Uint32
        case "Uint64":plan.width,kind=8,types.Uint64
        case "PutUint16":plan.width,plan.put,kind=2,true,types.Uint16
        case "PutUint32":plan.width,plan.put,kind=4,true,types.Uint32
        case "PutUint64":plan.width,plan.put,kind=8,true,types.Uint64
        default:return nil,fmt.Errorf("canonical binary endian method %s not yet lowered",method.Name())
        }
        byteSlice:=types.NewSlice(types.Typ[types.Uint8])
        if plan.put{
            if sig.Params().Len()!=2||!types.Identical(sig.Params().At(0).Type(),byteSlice)||
                !types.Identical(sig.Params().At(1).Type(),types.Typ[kind])||sig.Results().Len()!=0{
                return nil,fmt.Errorf("canonical binary put signature differs")
            }
        }else if sig.Params().Len()!=1||!types.Identical(sig.Params().At(0).Type(),byteSlice)||
            sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),types.Typ[kind]){
            return nil,fmt.Errorf("canonical binary read signature differs")
        }
        return plan,nil
    }
    return nil,nil
}

type typedIREndianSite struct {
    symbol IRSymbolID
    global *typedIREndianOwner
    method *typedIREndianMethod
}

// Check the ordinary IR contract. Ordinary bound methods hold the
// sampled canonical value. A real constraint method may instead hold T
// and project that same declaring value only on invocation, including
// a pointer-to-value adaptation. Both use the same checked Func ABI.
func typedIREndianPlanSite(p *IRProgram,bindings *typedIRInstanceBindings,f *IRFunction,i IRInstr)(*typedIREndianSite,error){
    switch i.Op{
    case IRLoad,IRStore,IRAddress:
        for _,id:=range i.Places{
            if id==0||int(id)>=len(f.Places){continue}
            place:=f.Places[id]
            if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols){continue}
            symbol:=p.Symbols[place.Symbol]
            v,_:=symbol.Object.(*types.Var)
            owner,err:=typedIREndianVariable(p,v);if err!=nil{return nil,err};if owner==nil{continue}
            if i.Op!=IRLoad{return nil,fmt.Errorf("address or store of canonical binary endian global is not yet lowered")}
            if !symbol.External||!symbol.Global||len(i.Places)!=1||len(i.Results)!=1||len(i.Inputs)!=0||
                place.Type==0||int(place.Type)>=len(p.Types)||p.Types[place.Type].Go==nil||
                !types.Identical(p.Types[place.Type].Go,owner.receiver){
                return nil,fmt.Errorf("invalid checked binary endian global load")
            }
            actual,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil{return nil,err}
            if !types.Identical(actual,owner.receiver){return nil,fmt.Errorf("binary endian global has a different result type")}
            return &typedIREndianSite{symbol:place.Symbol,global:owner},nil
        }
    case IRMethodRef:
        if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return nil,nil}
        sym:=p.Symbols[i.Symbol]
        method,_:=sym.Object.(*types.Func)
        plan,err:=typedIREndianMethodPlan(p,method);if err!=nil{return nil,err};if plan==nil{return nil,nil}
        // Only the existing genuine canonical value-receiver method.
        // Interface dispatch, method expressions and other native
        // operations do not gain permission from receiver adaptation.
        if !sym.External||i.Instance==0||(i.Receiver!=IRReceiverCopy&&i.Receiver!=IRReceiverConstraint)||
            len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0{
            return nil,fmt.Errorf("binary endian adapter requires an actual sampled concrete value receiver")
        }
        if i.Receiver==IRReceiverConstraint{
            if bindings==nil||bindings.Program!=p||i.Type==0||int(i.Type)>=len(p.Types)||
                !typedIRStockBoundSignatureMatches(p.Types[i.Type].Go,plan.signature){
                return nil,fmt.Errorf("binary endian adapter requires an actual checked constraint callable")
            }
            if err=typedIRCheckNativeConstraintMethodRef(bindings,f,i,plan.method.Origin(),plan.owner.receiver,plan.signature);err!=nil{return nil,err}
        }else{
            recv,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil{return nil,err}
            if i.DeclaringReceiver!=0||!types.Identical(recv,plan.owner.receiver){return nil,fmt.Errorf("binary endian receiver projection differs from the declared owner")}
        }
        result,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil{return nil,err}
        if !typedIRStockBoundSignatureMatches(result,plan.signature){
            return nil,fmt.Errorf("binary endian bound callable differs from actual selected method signature")
        }
        return &typedIREndianSite{symbol:i.Symbol,method:plan},nil
    }
    return nil,nil
}

// The adapter serves the stateless value subset of the real package.
// Authenticate the complete stock binary source files for the same local
// Go driver used by this generic compiler. No arbitrary package with a
// path/name collision qualifies. No claim about the other binary APIs.
func typedIREndianSourceFiles()[]struct{file,sum string}{
    return []struct{file,sum string}{
        {"binary.go","fc4fab16ee184c5eaafb75c2e2b8728c9dd04228f96ec8d394c9d3110f9c91df"},
        {"native_endian_big.go","cc0412aa902ef8de399d5ba772663cc8a3eed50716584fbec004d1259eceabf8"},
        {"native_endian_little.go","b031ac2a0198ad9091aba55eaea935b258fac69e2025502aa3d50f194c12918f"},
        {"varint.go","8dfcb2f0eb8b854d275a0f8facff7ce68b206a56e7d3a3bde0a379c2433f5726"},
    }
}
func typedIREndianStockProfile(profile *typedIRStockProfile)error{
    if profile==nil||profile.GoVersion!="go1.26.3"||!filepath.IsAbs(profile.GoRoot){return fmt.Errorf("typed binary endian requires the selected pinned Go 1.26.3 stock package")}
    dir:=filepath.Join(profile.GoRoot,"src","encoding","binary")
    files,err:=os.ReadDir(dir);if err!=nil{return err}
    expected:=map[string]bool{"binary.go":true,"native_endian_big.go":true,"native_endian_little.go":true,"varint.go":true}
    for _,file:=range files{
        name:=file.Name()
        if strings.HasSuffix(name,".go")&&!strings.HasSuffix(name,"_test.go")&&!expected[name]{
            return fmt.Errorf("unexpected stock binary production source: %s",name)
        }
    }
    for _,source:=range typedIREndianSourceFiles(){
        data,err:=os.ReadFile(filepath.Join(dir,source.file))
        if err!=nil||fmt.Sprintf("%x",sha256.Sum256(data))!=source.sum{return fmt.Errorf("typed binary stock source differs: %s",source.file)}
    }
    return nil
}

func(q *typedIRInterfacePlanner) prepareStandardEndian(profile *typedIRStockProfile,bindings *typedIRInstanceBindings)error{
    p:=q.program
    used:=false
    for _,f:=range p.Functions{
        for _,block:=range f.Blocks{
            for _,i:=range block.Instrs{
                site,err:=typedIREndianPlanSite(p,bindings,f,i);if err!=nil{return irUnsupported(i.Span,"%s",err)}
                if site==nil{continue}
                used=true
                if f.Package==0||int(f.Package)>=len(p.Packages){return fmt.Errorf("missing binary endian source owner")}
                source:=p.Packages[f.Package].Source
                if source==nil||source.Type==nil{return fmt.Errorf("missing binary endian checked package")}
                dep:=p.Symbols[site.symbol].Object.Pkg()
                // A method on a value received from another source package
                // need not have a direct import; it cannot grant one.
                for _,actual:=range source.Type.Imports(){
                    if actual==dep{if err=q.recordStandardUse(f.Package,site.symbol);err!=nil{return err};break}
                }
            }
        }
    }
    if used{return typedIREndianStockProfile(profile)}
    return nil
}

func (e *irRustEmitter) standardEndianInstruction(i IRInstr)(string,bool,error){
    var bindings *typedIRInstanceBindings
    if e.interfaces!=nil&&e.interfaces.stock!=nil{bindings=e.interfaces.stock.bindings}
    return e.standardEndianInstructionWithBindings(i,bindings)
}

func (e *irRustEmitter) standardEndianInstructionWithBindings(i IRInstr,bindings *typedIRInstanceBindings)(string,bool,error){
    site,err:=typedIREndianPlanSite(e.p,bindings,e.fn,i)
    if err!=nil{return "",true,err}
    if site==nil{return "",false,nil}
    out:=e.value(i.Results[0])
    if site.global!=nil{
        // The actual stock values are empty initialized nominal records.
        // A Go value load is a copy; addresses/stores are refused by the
        // same planner, so this does not manufacture storage identity.
        zero,err:=e.zero(e.fn.Values[i.Results[0]].Type);if err!=nil{return "",true,err}
        return out+" = "+zero+";\n",true,nil
    }
    m:=site.method
    recv,capture,project,err:=e.nativeBoundMethodReceiver(i,IRReceiverCopy);if err!=nil{return "",true,err}
    if recv==0||int(recv)>=len(e.p.Types)||e.p.Types[recv].Go==nil||!types.Identical(e.p.Types[recv].Go,m.owner.receiver){
        return "",true,fmt.Errorf("different emitted binary endian declaring receiver")
    }
    args,result,err:=e.interfaceMethodTypes(m.signature);if err!=nil{return "",true,err}
    order:="be";if m.owner.little{order="le"}
    var body strings.Builder
    // Go's original methods all begin with the last required index
    // check, before even the first write. Preserve that order and the
    // original live byte slice, including any offset in its shared
    // backing. No host-endian aligned pointer cast or copied full slice.
    fmt.Fprintf(&body,"let _ = &receiver; let _ = args.0.get(%d); ",m.width-1)
    if m.put{
        fmt.Fprintf(&body,"let bytes = args.1.to_%s_bytes(); ",order)
        fmt.Fprint(&body,"for (i, byte) in bytes.into_iter().enumerate() { args.0.set(i as i64, byte); }")
    }else{
        elems:=make([]string,m.width)
        for j:=range elems{elems[j]=fmt.Sprintf("args.0.get(%d)",j)}
        fmt.Fprintf(&body,"u%d::from_%s_bytes([%s])",m.width*8,order,strings.Join(elems,", "))
    }
    // Evaluate the actual late declaring projection before the stock
    // last-byte check. Even the stateless zero-sized receiver must be
    // reached; the value's unused contents do not erase that evaluation.
    expr:=fmt.Sprintf("{ %scrate::go_callable::Func::<%s,%s>::new(move |args: %s| -> %s { %s%s }) }",capture,args,result,args,result,project,body.String())
    return out+" = "+expr+";\n",true,nil
}
