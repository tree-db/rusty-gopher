package compiler

// A bounded native implementation of the canonical public strings.Reader
// type. The actual Go record remains in the common typed memory layout;
// native operations receive the real projected Ptr and checked field
// accessors. Do not infer methods from application or fixture identity.

import (
    _ "embed"
    "crypto/sha256"
    "fmt"
    "go/types"
    "os"
    "path/filepath"
    "strings"
)

//go:embed runtime/go_native_string_reader.rs
var typedIRStringReaderRust []byte

type typedIRStringReaderOwner struct {
    pkg *types.Package
    value *types.Named
    ptr *types.Pointer
    fields [3]*types.Var
    newReader *types.Func
}

func(q *typedIRInterfacePlanner) stringReaderOwner(pkg *types.Package)(*typedIRStringReaderOwner,error){
    if q==nil||q.program==nil||pkg==nil||pkg.Path()!="strings"||
        !q.program.StockPaths[pkg.Path()]||q.program.packageIDs[pkg]!=0{return nil,nil}
    actual,err:=q.actualStockPackage("strings");if err!=nil{return nil,err}
    if actual!=pkg{return nil,fmt.Errorf("typed strings.Reader: different canonical stock package")}
    if q.nativeStringReader!=nil{
        if q.nativeStringReader.pkg!=pkg{return nil,fmt.Errorf("typed strings.Reader: different prepared stock package")}
        return q.nativeStringReader,nil
    }
    object,_:=pkg.Scope().Lookup("Reader").(*types.TypeName)
    if object==nil||object.Pkg()!=pkg{return nil,fmt.Errorf("typed strings.Reader: missing actual exported type")}
    value,ok:=types.Unalias(object.Type()).(*types.Named)
    if !ok||value.Obj()!=object||typedIRParamLen(value.TypeParams())!=0{
        return nil,fmt.Errorf("typed strings.Reader: different nominal type")
    }
    shape,ok:=value.Underlying().(*types.Struct)
    if !ok||shape.NumFields()!=3{return nil,fmt.Errorf("typed strings.Reader: different canonical record")}
    o:=&typedIRStringReaderOwner{pkg:pkg,value:value,ptr:types.NewPointer(value)}
    names:=[]string{"s","i","prevRune"}
    fieldTypes:=[]types.Type{types.Typ[types.String],types.Typ[types.Int64],types.Typ[types.Int]}
    for i:=range names{
        f:=shape.Field(i)
        if f.Name()!=names[i]||f.Pkg()!=pkg||f.Embedded()||!types.Identical(f.Type(),fieldTypes[i]){
            return nil,fmt.Errorf("typed strings.Reader: different checked field %d",i)
        }
        o.fields[i]=f
    }
    o.newReader,_=pkg.Scope().Lookup("NewReader").(*types.Func)
    if o.newReader==nil||o.newReader.Pkg()!=pkg||
        !irStdSignature(typedIRSignatureWithoutReceiver(o.newReader.Type()),false,[]types.Type{types.Typ[types.String]},[]types.Type{o.ptr}){
        return nil,fmt.Errorf("typed strings.Reader: different constructor")
    }
    if sig,ok:=o.newReader.Type().(*types.Signature);!ok||sig.Recv()!=nil{return nil,fmt.Errorf("typed strings.Reader: not a package constructor")}
    return o,nil
}

func(q *typedIRInterfacePlanner) stringReaderType(t types.Type)(*typedIRStringReaderOwner,error){
    if t==nil{return nil,nil}
    t=types.Unalias(t)
    if pointer,ok:=t.(*types.Pointer);ok{t=types.Unalias(pointer.Elem())}
    named,ok:=t.(*types.Named)
    if !ok||named.Obj()==nil||named.Obj().Name()!="Reader"{return nil,nil}
    o,err:=q.stringReaderOwner(named.Obj().Pkg())
    if err!=nil||o==nil{return o,err}
    if !types.Identical(named,o.value){return nil,fmt.Errorf("typed strings.Reader: different actual named type")}
    return o,nil
}

type typedIRStringReaderMethod struct {
    owner *typedIRStringReaderOwner
    method *types.Func
    sig *types.Signature
    // The label is selected ONLY by the exact canonical checked method.
    operation string
}

func(q *typedIRInterfacePlanner) stringReaderMethod(fn *types.Func)(*typedIRStringReaderMethod,error){
    if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="strings"{return nil,nil}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()==nil{return nil,nil}
    o,err:=q.stringReaderType(sig.Recv().Type());if err!=nil||o==nil{return nil,err}
    if fn.Pkg()!=o.pkg||!types.Identical(sig.Recv().Type(),o.ptr){return nil,fmt.Errorf("typed strings.Reader: method has different receiver")}
    sel:=types.NewMethodSet(o.ptr).Lookup(o.pkg,fn.Name())
    if sel==nil{return nil,fmt.Errorf("typed strings.Reader: no actual checked method")}
    actual,_:=sel.Obj().(*types.Func)
    if actual==nil||actual.Origin()!=fn.Origin(){return nil,fmt.Errorf("typed strings.Reader: different actual method-set object")}
    plan:=&typedIRStringReaderMethod{owner:o,method:actual,sig:typedIRSignatureWithoutReceiver(sig)}
    var params,results []types.Type
    switch fn.Name(){
    case "Read":
        plan.operation="read"
        params=[]types.Type{types.NewSlice(types.Typ[types.Uint8])}
        results=[]types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()}
    case "ReadAt":
        if !typedIRStringReaderAtOrdinary(q.program){return nil,fmt.Errorf("typed strings.Reader.ReadAt requires ordinary source owner")}
        plan.operation="read_at"
        params=[]types.Type{types.NewSlice(types.Typ[types.Uint8]),types.Typ[types.Int64]}
        results=[]types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()}
    case "Len":plan.operation="len";results=[]types.Type{types.Typ[types.Int]}
    case "Size":plan.operation="size";results=[]types.Type{types.Typ[types.Int64]}
    case "Reset":plan.operation="reset";params=[]types.Type{types.Typ[types.String]}
    default:
        // The full Go method set is still declared on a boxed Reader.
        // In particular, do not silently omit WriterTo in order to make
        // io.Copy choose a different path.
        return nil,fmt.Errorf("typed strings.Reader.%s is not yet lowered",fn.Name())
    }
    if !irStdSignature(plan.sig,false,params,results){return nil,fmt.Errorf("typed strings.Reader.%s signature differs",fn.Name())}
    return plan,nil
}

type typedIRStringReaderSite struct {
    owner *typedIRStringReaderOwner
    method *typedIRStringReaderMethod
    symbol IRSymbolID
    bound bool
}

// Use the actual IR representation (direct package constructor or
// sampled bound concrete method value). The same method code also works
// for an ordinary typed direct call supplied by a native receiver hook.
func(q *typedIRInterfacePlanner) stringReaderSite(bindings *typedIRInstanceBindings,f *IRFunction,i IRInstr)(*typedIRStringReaderSite,error){
    p:=q.program
    if i.Op!=IRCall&&i.Op!=IRMethodRef{return nil,nil}
    if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return nil,nil}
    symbol:=p.Symbols[i.Symbol]
    fn,_:=symbol.Object.(*types.Func)
    if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="strings"||!symbol.External{return nil,nil}
    // No authority over another strings function merely because it has
    // the same package path. Restrict this route before checking layout.
    sig,ok:=fn.Type().(*types.Signature)
    if !ok{return nil,nil}
    if sig.Recv()==nil&&(fn.Name()!="NewReader"||fn.Pkg().Scope().Lookup(fn.Name())!=fn){return nil,nil}
    if sig.Recv()!=nil{
        o,err:=q.stringReaderType(sig.Recv().Type());if err!=nil||o==nil{return nil,err}
    }
    o,err:=q.stringReaderOwner(fn.Pkg());if err!=nil||o==nil{return nil,err}
    var params,results []types.Type
    site:=&typedIRStringReaderSite{owner:o,symbol:i.Symbol}
    if fn==o.newReader{
        if i.Op!=IRCall{return nil,fmt.Errorf("typed strings.Reader: constructor reference not yet lowered")}
        params=[]types.Type{types.Typ[types.String]}
        results=[]types.Type{o.ptr}
    }else{
        plan,err:=q.stringReaderMethod(fn);if err!=nil||plan==nil{return nil,err}
        site.method=plan
        if plan.operation=="read_at"{
            if err:=q.checkedStringReaderAtOccurrence(bindings,f,i,plan);err!=nil{return nil,err}
        }
        if i.Op==IRMethodRef{
            if i.Instance==0||(i.Receiver!=IRReceiverPointer&&i.Receiver!=IRReceiverConstraint)||
                len(i.Inputs)!=1||len(i.Places)!=0||len(i.Results)!=1{
                return nil,fmt.Errorf("typed strings.Reader: expected sampled bound pointer receiver")
            }
            if i.Receiver==IRReceiverConstraint{
                if bindings==nil||bindings.Program!=p||i.Type==0||int(i.Type)>=len(p.Types)||
                    !typedIRStockBoundSignatureMatches(p.Types[i.Type].Go,plan.sig){
                    return nil,fmt.Errorf("typed strings.Reader: different checked constraint callable")
                }
                if err:=typedIRCheckNativePointerMethodRef(bindings,f,i,plan.method.Origin(),o.ptr,plan.sig);err!=nil{return nil,err}
            }else{
                recv,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil{return nil,err}
                if i.DeclaringReceiver!=0||!types.Identical(recv,o.ptr){return nil,fmt.Errorf("typed strings.Reader: different sampled receiver")}
            }
            result,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil{return nil,err}
            if !typedIRStockBoundSignatureMatches(result,plan.sig){
                return nil,fmt.Errorf("typed strings.Reader: different actual bound method signature")
            }
            site.bound=true
            return site,nil
        }
        params=append(params,o.ptr)
        for j:=0;j<plan.sig.Params().Len();j++{params=append(params,plan.sig.Params().At(j).Type())}
        for j:=0;j<plan.sig.Results().Len();j++{results=append(results,plan.sig.Results().At(j).Type())}
    }
    if i.Callee!=0||len(i.Places)!=0||i.Spread||i.Ellipsis||len(i.Inputs)!=len(params)||
        (len(i.Results)!=0&&len(i.Results)!=len(results)){
        return nil,fmt.Errorf("typed strings.Reader: different checked call arity")
    }
    for j,want:=range params{
        value,err:=irInterfaceValueType(p,f,i.Inputs[j]);if err!=nil{return nil,err}
        if !types.Identical(value,want){return nil,fmt.Errorf("typed strings.Reader: different checked argument type")}
    }
    for j,id:=range i.Results{
        value,err:=irInterfaceValueType(p,f,id);if err!=nil{return nil,err}
        if !types.Identical(value,results[j]){return nil,fmt.Errorf("typed strings.Reader: different checked result type")}
    }
    return site,nil
}

func(q *typedIRInterfacePlanner) admitStringReader(o *typedIRStringReaderOwner)error{
    if o==nil{return fmt.Errorf("typed strings.Reader: missing owner")}
    if q.nativeStringReader!=nil&&q.nativeStringReader.pkg!=o.pkg{return fmt.Errorf("typed strings.Reader: different provider owner")}
    if q.nativeStringReader==nil{q.nativeStringReader=o}
    if q.nativeStringReaderError==0{
        key,err:=q.nativeErrorMethod();if err!=nil{return err};q.nativeStringReaderError=key
    }
    return nil
}

// Only an actual checked operation/type on the selected nominal Reader
// can give startup authority to a direct original stock import. A
// returned Reader in another source package doesn't synthesize an import.
func(q *typedIRInterfacePlanner) recordStringReaderUse(f *IRFunction,o *typedIRStringReaderOwner,symbol IRSymbolID)error{
    if err:=q.admitStringReader(o);err!=nil{return err}
    source:=q.program.SourcePackage(f.Package)
    if source==nil||source.Type==nil{return fmt.Errorf("typed strings.Reader: missing source package")}
    for _,dep:=range source.Type.Imports(){if dep==o.pkg{return q.recordStandardUse(f.Package,symbol)}}
    return nil
}

func(q *typedIRInterfacePlanner) prepareNativeStringReader(bindings *typedIRInstanceBindings)error{
    p:=q.program
    if !p.StockPaths["strings"]{
        if err:=q.prepareStockIOReaderContract();err!=nil{return err}
        return q.prepareStockIOReaderAtContract(bindings)
    }
    for _,f:=range p.Functions{
        for _,b:=range f.Blocks{
            for _,i:=range b.Instrs{
                site,err:=q.stringReaderSite(bindings,f,i)
                if err!=nil{return irUnsupported(i.Span,"%s",err)}
                if site!=nil{
                    if err=q.recordStringReaderUse(f,site.owner,site.symbol);err!=nil{return err}
                }
                // Reader is a real public nominal value; zero/new/empty
                // composite and an actual boxing of its pointer use the
                // same ordinary generic memory record. No blanket stock
                // type-only/import admission.
                var candidates []types.Type
                switch i.Op{
                case IRDeclare,IRZero,IRNew,IRComposite:
                    if i.Type!=0&&int(i.Type)<len(p.Types){candidates=append(candidates,p.Types[i.Type].Go)}
                case IRBox:
                    if len(i.Inputs)==1{
                        t,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil{return err}
                        candidates=append(candidates,t)
                    }
                }
                for _,t:=range candidates{
                    owner,err:=q.stringReaderType(t);if err!=nil{return err};if owner==nil{continue}
                    id:=p.SymbolID(owner.value.Obj())
                    if err=q.recordStringReaderUse(f,owner,id);err!=nil{return err}
                }
            }
        }
    }
    // A real boxed outer record can acquire a demanded native method
    // solely through an embedded Reader; reserve that actual provider
    // before the stock IO startup inventory, not later during binding.
    if err:=q.prepareStringReaderDynamicUses();err!=nil{return err}
    if err:=q.prepareStockIOReaderContract();err!=nil{return err}
    return q.prepareStockIOReaderAtContract(bindings)
}

// Own only demanded, actual native selections on boxed concrete types.
// The same selection and receiver proof is reused during the shared
// dynamic-method root/bind pass. A box in another source package never
// fabricates a direct import of strings there.
func(q *typedIRInterfacePlanner) prepareStringReaderDynamicUses()error{
    p:=q.program
    byType:=map[IRTypeID]*typedIRStringReaderMethod{}
    for _,d:=range q.dynamic{
        if !q.boxed[d.ID]{continue}
        for _,m:=range d.Methods{
            if !q.demanded[m.ID]{continue}
            plan,err:=q.stringReaderMethod(m.Method);if err!=nil{return err}
            if plan==nil{continue}
            _,declaring,_,dynamic,err:=typedIRRootForSelection(m.Selection)
            if err!=nil{return err}
            if dynamic{return fmt.Errorf("typed strings.Reader: unexpected interface native receiver")}
            actual,err:=q.stringReaderDynamicMethod(d,m,declaring);if err!=nil{return err}
            if actual==nil{return fmt.Errorf("typed strings.Reader: missing demanded native selection")}
            byType[d.ID]=actual
        }
    }
    if len(byType)==0{return nil}
    for _,f:=range p.Functions{
        for _,b:=range f.Blocks{
            for _,i:=range b.Instrs{
                if i.Op!=IRBox||len(i.Inputs)!=1{continue}
                input:=i.Inputs[0]
                if input==0||int(input)>=len(f.Values){return irUnsupported(i.Span,"invalid native Reader box source")}
                method:=byType[f.Values[input].Type]
                if method==nil{continue}
                // This is an actual use of the checked embedded receiver
                // route, not admission of all structs containing Reader.
                if err:=q.recordStringReaderUse(f,method.owner,p.SymbolID(method.method));err!=nil{return err}
            }
        }
    }
    return nil
}

// Only an explicit ordinary hand-owned source import may defer the
// preliminary Reader metadata intern. This is not a host-use grant:
// the same actual operation loop below still interns/records any
// reached Reader use, and the final ordinary host proof will reject
// generated observers of its hand-only canonical package.
func(p *IRProgram) deferOrdinaryHandOnlyReaderMetadata(pkg *types.Package)(bool,error){
    if p==nil||pkg==nil||pkg.Path()!="io"||p.manualOrdinaryResources==nil{return false,nil}
    input:=p.manualOrdinaryResources
    if p.dependencyCapsuleInput!=nil||input.program!=p||input.compiler!=p.Compiler{
        return false,fmt.Errorf("different actual ordinary hand-only io metadata candidate")
    }
    direct:=0
    for _,row:=range p.Packages[1:]{
        owner:=row.Source
        if owner==nil||owner.Type==nil{continue}
        found:=false
        for _,dep:=range owner.Type.Imports(){if dep==pkg{found=true;break}}
        if !found{continue}
        direct++
        if row.ID==0||p.packageIDs[owner.Type]!=row.ID||p.SourcePackage(row.ID)!=owner{
            return false,fmt.Errorf("different actual ordinary io import owner")
        }
        spec:=input.rows[owner]
        if spec==nil{return false,nil} // retain the previous eager route
        var selected *typedIRManualLocalResourceSource
        for _,source:=range input.sources{
            if source==nil||source.owner!=owner{continue}
            if selected!=nil||source.ordinaryInput!=input||!input.containsSource(source)||!source.matchesProgram(p){
                return false,fmt.Errorf("different actual ordinary checked io source owner")
            }
            selected=source
        }
        if selected==nil{return false,fmt.Errorf("missing actual ordinary checked io source owner")}
        count:=0
        for _,host:=range spec.HostImports{
            if host.ImportPath!=pkg.Path(){continue}
            if host.Mode!=typedIRManualOrdinaryHostImportMode{return false,nil}
            count++
        }
        if count!=1{return false,nil} // no explicit unique hand-only candidate
        files,err:=input.checkedFiles(owner);if err!=nil{return false,err}
        if err=input.checkSourceRows(owner,files);err!=nil{return false,err}
    }
    return direct!=0,nil
}

// Exact canonical io.Reader type operations need only the common typed
// interface runtime, even if no native strings.Reader is used. Only an
// actual directly imported Reader used in a checked box, assertion or
// selected method may record this semantic startup use; the stock IO
// inventory and source identity are checked separately by the registry.
func(q *typedIRInterfacePlanner) prepareStockIOReaderContract()error{
    p:=q.program
    pkg,err:=q.actualStockPackage("io");if err!=nil||pkg==nil{return err}
    hasDirect:=false
    for _,source:=range p.Packages[1:]{
        if source.Source==nil||source.Source.Type==nil{continue}
        for _,dep:=range source.Source.Type.Imports(){if dep==pkg{hasDirect=true;break}}
    }
    if !hasDirect{return nil}
    obj,_:=pkg.Scope().Lookup("Reader").(*types.TypeName)
    if obj==nil||obj.Pkg()!=pkg{return fmt.Errorf("typed strings.Reader: missing actual io.Reader type")}
    set:=types.NewMethodSet(obj.Type())
    if set.Len()!=1{return fmt.Errorf("typed strings.Reader: different io.Reader method set")}
    method,_:=set.At(0).Obj().(*types.Func)
    sig:=typedIRSignatureWithoutReceiver(set.At(0).Type())
    if method==nil||method.Name()!="Read"||method.Pkg()!=pkg||
        !irStdSignature(sig,false,[]types.Type{types.NewSlice(types.Typ[types.Uint8])},
            []types.Type{types.Typ[types.Int],types.Universe.Lookup("error").Type()}){
        return fmt.Errorf("typed strings.Reader: different actual io.Reader signature")
    }
    // Keep previous routes byte-for-byte. The explicit v3 and selected
    // ordinary hand-only owner censuses distinguish a physical import
    // from an actual Reader operation.
    var id IRSymbolID
    in:=p.dependencyCapsuleInput
    deferred:=in!=nil&&in.plan!=nil&&in.plan.localV3()
    if !deferred&&p.manualOrdinaryResources!=nil{
        deferred,err=p.deferOrdinaryHandOnlyReaderMetadata(pkg);if err!=nil{return err}
    }
    if !deferred{id=p.SymbolID(obj)}
    for _,f:=range p.Functions{
        source:=p.SourcePackage(f.Package)
        if source==nil||source.Type==nil{continue}
        direct:=false
        for _,dep:=range source.Type.Imports(){if dep==pkg{direct=true;break}}
        if !direct{continue}
        for _,b:=range f.Blocks{
            for _,i:=range b.Instrs{
                var actual types.Type
                switch i.Op{
                case IRBox:
                    if i.Type!=0&&int(i.Type)<len(p.Types){actual=p.Types[i.Type].Go}
                case IRTypeAssert:
                    if i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].Go==nil||!types.Identical(p.Types[i.Type].Go,obj.Type()){continue}
                    if len(i.Inputs)!=1||(len(i.Results)!=1&&len(i.Results)!=2){return irUnsupported(i.Span,"invalid checked io.Reader assertion")}
                    src,err:=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil{return err}
                    proof,err:=q.Assert(src,obj.Type());if err!=nil{return err}
                    result,err:=irInterfaceValueType(p,f,i.Results[0]);if err!=nil{return err}
                    if !proof.InterfaceTarget||!types.Identical(result,obj.Type()){return irUnsupported(i.Span,"different checked io.Reader assertion result")}
                    if len(i.Results)==2{
                        okType,err:=irInterfaceValueType(p,f,i.Results[1]);if err!=nil{return err}
                        basic,_:=okType.Underlying().(*types.Basic)
                        if basic==nil||basic.Kind()!=types.Bool{return irUnsupported(i.Span,"different checked io.Reader assertion status")}
                    }
                    actual=obj.Type()
                case IRCallInterface,IRMethodRef:
                    if len(i.Inputs)==0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
                    selected,_:=p.Symbols[i.Symbol].Object.(*types.Func)
                    if selected==nil||selected.Origin()!=method.Origin(){continue}
                    if i.Receiver==IRReceiverConstraintInterface{
                        // The existing direct io import owner applies to
                        // the actual reached canonical io.Reader, not the
                        // concrete T captured for its late projection.
                        _,decl,_,err:=typedIRConstraintInterfaceProjection(p,f,i);if err!=nil{return err}
                        actual=p.Types[decl].Go
                    }else{
                        actual,err=irInterfaceValueType(p,f,i.Inputs[0]);if err!=nil{return err}
                    }
                default:continue
                }
                if actual!=nil&&types.Identical(actual,obj.Type()){
                    if id==0{id=p.SymbolID(obj)}
                    if err=q.recordStandardUse(f.Package,id);err!=nil{return err}
                }
            }
        }
    }
    return nil
}

// The ordinary dynamic method planner and final binder call the same
// canonical classifier for one actually demanded selection. It is not
// a new interface carrier. A genuine missing native method stays an
// explicit compiler barrier.
func(q *typedIRInterfacePlanner) stringReaderDynamicMethod(d *typedIRDynamicType,m typedIRMethodBinding,declaring types.Type)(*typedIRStringReaderMethod,error){
    plan,err:=q.stringReaderMethod(m.Method);if err!=nil||plan==nil{return plan,err}
    if plan.operation=="read_at"{
        if d==nil||len(m.Index)!=1{return nil,fmt.Errorf("typed strings.Reader.ReadAt requires exact concrete pointer selection")}
        ptr,ok:=d.Go.(*types.Pointer)
        if !ok||ptr==nil||!typedIRReaderAtIdentical(ptr,plan.owner.ptr)||!typedIRReaderAtTypeOK(declaring,0)||!typedIRReaderAtTypeOK(m.Signature,0){return nil,fmt.Errorf("typed strings.Reader.ReadAt requires exact concrete pointer selection")}
    }
    if d==nil||m.Selection==nil||m.Selection.Kind()!=types.MethodVal||len(m.Index)==0||
        !types.Identical(d.Go,m.Selection.Recv())||!types.Identical(declaring,plan.owner.ptr)||
        !types.Identical(m.Signature,plan.sig){
        return nil,fmt.Errorf("typed strings.Reader: unproved native dynamic receiver projection")
    }
    // Authenticate the actual method set on the boxed outer type, then
    // the checked promotion route to the real declaring Reader pointer.
    // The common interfaceReceiver emits that same route and preserves
    // pointer identity, including embedded value addressability.
    selected:=types.NewMethodSet(d.Go).Lookup(plan.owner.pkg,plan.method.Name())
    if selected==nil||len(selected.Index())!=len(m.Index)||len(m.Selection.Index())!=len(m.Index){
        return nil,fmt.Errorf("typed strings.Reader: different actual native method selection")
    }
    fn,_:=selected.Obj().(*types.Func)
    chosen,_:=m.Selection.Obj().(*types.Func)
    if fn==nil||chosen==nil||fn.Origin()!=plan.method.Origin()||chosen.Origin()!=plan.method.Origin()||
        !types.Identical(typedIRSignatureWithoutReceiver(selected.Type()),plan.sig){
        return nil,fmt.Errorf("typed strings.Reader: different actual native method declaration")
    }
    for i,index:=range m.Index{
        if selected.Index()[i]!=index||m.Selection.Index()[i]!=index{
            return nil,fmt.Errorf("typed strings.Reader: different actual native receiver path")
        }
    }
    root,receiver,fields,dynamic,err:=typedIRRootForSelection(m.Selection)
    if err!=nil{return nil,err}
    if dynamic||root.Func!=plan.method.Origin()||len(root.TypeArgs)!=0||
        !types.Identical(receiver,plan.owner.ptr)||len(fields)+1!=len(m.Index){
        return nil,fmt.Errorf("typed strings.Reader: different actual promoted declaring receiver")
    }
    for j,index:=range fields{if m.Index[j]!=index{return nil,fmt.Errorf("typed strings.Reader: different checked promotion path")}}
    if err=q.admitStringReader(plan.owner);err!=nil{return nil,err}
    return plan,nil
}

// Generate noncapturing, exact field accessors over the ordinary named
// record layout. No source name dispatch, fake heap owner, extra record
// mutation or Rust reflection.
func(e *irRustEmitter) stringReaderAccess(o *typedIRStringReaderOwner)(string,error){
    if o==nil||e.interfaces.nativeStringReader==nil||e.interfaces.nativeStringReader.pkg!=o.pkg{return "",fmt.Errorf("typed strings.Reader: missing prepared provider")}
    ty,err:=e.rustType(e.p.TypeID(o.value));if err!=nil{return "",err}
    s,i,prev:=e.memoryFieldName(0,o.fields[0].Name()),e.memoryFieldName(1,o.fields[1].Name()),e.memoryFieldName(2,o.fields[2].Name())
    return fmt.Sprintf("crate::go_native_string_reader::ReaderAccess::<%s> { bytes: |v| v.%s.as_slice(), offset: |v| v.%s, after_read: |v, i| { v.%s = i; v.%s = -1; }, fresh: |s| %s { %s: s, %s: 0, %s: -1 } }",
        ty,s,i,i,prev,ty,s,i,prev),nil
}

func(e *irRustEmitter) stringReaderMethodCall(plan *typedIRStringReaderMethod,receiver string,args []string)(string,error){
    access,err:=e.stringReaderAccess(plan.owner);if err!=nil{return "",err}
    if len(args)!=plan.sig.Params().Len(){return "",fmt.Errorf("typed strings.Reader: emitted method argument tuple differs")}
    actual:=append([]string{receiver},args...)
    actual=append(actual,access)
    if plan.operation=="read"||plan.operation=="read_at"{
        if e.interfaces.nativeStringReaderError==0{return "",fmt.Errorf("typed strings.Reader: missing canonical EOF key")}
        actual=append(actual,irStdMethod(e.interfaces.nativeStringReaderError))
    }
    return "crate::go_native_string_reader::"+plan.operation+"("+strings.Join(actual,", ")+")",nil
}

func(e *irRustEmitter) stringReaderInstruction(i IRInstr)(string,bool,error){
    if e.interfaces==nil{return "",false,nil}
    var bindings *typedIRInstanceBindings
    if e.interfaces.stock!=nil{bindings=e.interfaces.stock.bindings}
    site,err:=e.interfaces.stringReaderSite(bindings,e.fn,i)
    if err!=nil{return "",true,err}
    if site==nil{return "",false,nil}
    var expr string
    if site.bound{
        plan:=site.method
        a,r,err:=e.interfaceMethodTypes(plan.sig);if err!=nil{return "",true,err}
        args:=make([]string,plan.sig.Params().Len())
        for j:=range args{args[j]=fmt.Sprintf("arguments.%d",j)}
        _,capture,project,err:=e.nativePointerMethodReceiver(i);if err!=nil{return "",true,err}
        body,err:=e.stringReaderMethodCall(plan,"receiver.clone()",args);if err!=nil{return "",true,err}
        expr=fmt.Sprintf("{ %scrate::go_callable::Func::<%s,%s>::new(move |arguments: %s| -> %s { %s%s }) }",capture,a,r,a,r,project,body)
    }else{
        args:=make([]string,len(i.Inputs));for j,id:=range i.Inputs{args[j]="("+e.value(id)+").clone()"}
        if site.method==nil{
            access,err:=e.stringReaderAccess(site.owner);if err!=nil{return "",true,err}
            expr="crate::go_native_string_reader::new_reader("+args[0]+", "+access+")"
        }else{
            expr,err=e.stringReaderMethodCall(site.method,args[0],args[1:]);if err!=nil{return "",true,err}
        }
    }
    switch len(i.Results){
    case 0:return expr+";\n",true,nil
    case 1:return e.value(i.Results[0])+" = "+expr+";\n",true,nil
    case 2:return fmt.Sprintf("{ let (value, read_error) = %s; %s = value; %s = read_error; }\n",expr,e.value(i.Results[0]),e.value(i.Results[1])),true,nil
    }
    return "",true,fmt.Errorf("typed strings.Reader: unimplemented emitted result tuple")
}

func(q *typedIRInterfacePlanner) nativeStringReaderRuntimeNeeded()bool{
    return q!=nil&&q.nativeStringReader!=nil
}

// Run on the same local pinned Go driver as the typed source loader,
// before file publication. Verify the complete stock strings production
// source inventory; the admitted ordinary Reader state is independent of
// the other package operations. Its unsupported methods remain closed.
func(q *typedIRInterfacePlanner) nativeStringReaderRuntimeAssets(profile *typedIRStockProfile)([]byte,error){
    if !q.nativeStringReaderRuntimeNeeded()||q.program==nil||q.program.Compiler==nil||profile==nil||profile!=q.program.StockProfile{return nil,fmt.Errorf("typed strings.Reader: no same prepared runtime owner and profile")}
    if profile.GoVersion!="go1.26.3"||!filepath.IsAbs(profile.GoRoot){return nil,fmt.Errorf("typed strings.Reader requires selected pinned Go1.26.3 stock source")}
    dir:=filepath.Join(profile.GoRoot,"src","strings")
    pins:=map[string]string{
        "builder.go":"02370c56ffbd50bbe8e8ab02f8cc0a0ecf934f02981aeb9a85b025daffdb428b",
        "clone.go":"5c18eb3b45b7d9ae63d0cc43f9e337c077de05dd47fd5a1ea49dafeb7e1b862b",
        "compare.go":"af4e0fa7dfe63018d9808f89a4c511eeb8d773bd6f3b030f1c9592a1e0de7a85",
        "iter.go":"067603fe06f2cec8ec607f9c9d469493901820f76af7f9e3e51136824fe8b04a",
        "reader.go":"cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d",
        "replace.go":"fbe8467c532ea7e5cdb848577423c4f218cbe2776907fb5c8c091006c786cdba",
        "search.go":"4fdef1f79f6e854789d9140b17ce2c2bbdbf0d4067a801e42607cf7877698cd1",
        "strings.go":"ba9478be775d11b6956c828ebf870a8f8e7b7318ee382834f1e741f02d1336ef",
    }
    files,err:=os.ReadDir(dir);if err!=nil{return nil,err}
    for _,f:=range files{
        n:=f.Name()
        if strings.HasSuffix(n,".go")&&!strings.HasSuffix(n,"_test.go")&&pins[n]==""{
            return nil,fmt.Errorf("unexpected stock strings production source: %s",n)
        }
    }
    for n,expected:=range pins{
        data,err:=os.ReadFile(filepath.Join(dir,n))
        if err!=nil||fmt.Sprintf("%x",sha256.Sum256(data))!=expected{
            return nil,fmt.Errorf("typed strings.Reader stock source differs: %s",n)
        }
    }
    // Reader.Read's EOF and its actual interface method also belong to
    // the selected stock io contract realized by the shared runtime.
    ioSource,err:=os.ReadFile(filepath.Join(profile.GoRoot,"src","io","io.go"))
    if err!=nil||fmt.Sprintf("%x",sha256.Sum256(ioSource))!="3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274"{
        return nil,fmt.Errorf("typed strings.Reader stock io contract differs")
    }
    return typedIRStringReaderRust,nil
}
