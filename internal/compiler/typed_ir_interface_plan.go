package compiler

import (
	_ "embed"
	"fmt"
	"go/types"
)

// General typed-IR interface planning. This is based exclusively on the
// Go checker's canonical types, assignability, method sets and selections;
// no module, test, function name or source-body shape admits an interface.

//go:embed runtime/go_interface.rs
var typedIRInterfaceRuntime []byte

type typedIRMethodID uint32

// The top four dynamic TypeKeys are reserved for genuine private Go
// standard-library types whose concrete type objects are not exposed by
// checked export data. These are allocations, not blanket provider grants.
// The same numeric range is declared in the Rust TypeKey associated constants.
const typedIRNativePrivateTypeKeyFloor uint32 = ^uint32(0)-3

type typedIRDynamicType struct {
	ID IRTypeID
	Go types.Type
	Name string
	Comparable bool
	Methods []typedIRMethodBinding
}

type typedIRMethodIdentity struct {
	ID typedIRMethodID
	IDName string // go/types.Id: package-qualified for unexported methods
	Signature *types.Signature // exact instantiated signature, without receiver
	SignatureID IRTypeID
}

// Selection.Index includes all embedded field projections and the
// final method index. Retain the actual declarer's receiver separately.
// A value method promoted through a pointer still receives a copy;
// a pointer method receives the same actual address. The place/receiver
// renderer uses the selection, never reconstructs it from names.
type typedIRMethodBinding struct {
	ID typedIRMethodID
	Method *types.Func
	Signature *types.Signature
	SignatureID IRTypeID
	Selection *types.Selection
	Receiver types.Type
	Index []int
	Indirect bool
}

type typedIRInterfaceBox struct {
	Source, Target types.Type
	Dynamic *typedIRDynamicType // present ONLY for a concrete source
	Required []typedIRMethodID
	Nil bool // nil interface, not a boxed typed nil pointer
	ReuseDynamic bool // assigning an interface retains its actual value
}

type typedIRInterfaceAssertion struct {
	Source, Target types.Type
	Concrete *typedIRDynamicType
	Required []typedIRMethodID
	InterfaceTarget bool
}

type typedIRInterfaceInvocation struct {
	Method typedIRMethodID
	Receiver types.Type
	Signature *types.Signature
	SignatureID IRTypeID
	Selection *types.Selection
	MethodExpression bool
}

type typedIRInterfacePlanner struct {
	program *IRProgram
    inventoryPending bool // demand-only or unfinished final proof; no full stock or method authority
	dynamic []*typedIRDynamicType
	methods []typedIRMethodIdentity
	standardUses map[*types.Package]map[*types.Package]bool
    boxed map[IRTypeID]bool
    demanded map[typedIRMethodID]bool
    methodSymbols map[*types.Selection]IRSymbolID
    nativeStringReader *typedIRStringReaderOwner
    nativeStringReaderError typedIRMethodID
    nativeStringReaderMethods map[*types.Selection]*typedIRStringReaderMethod
    nativeNumError *typedIRNumErrorOwner
    nativeNumErrorMethods map[*types.Selection]typedIRNumErrorMethod
    stock *preparedTypedIRStock
    processStreams *typedIRProcessStreams // exact nonescaping inherited stream physical owner
    inheritedFile *typedIRInheritedFileProvider // distinct checked retained File neutral owner
    ordinaryLog *typedIROrdinaryLog // actual independently checked sole canonical logger owner
    nativeReturned *typedIRNativeReturnProof // exact provisional native return producers, rejoined to final stock
    nativeReturnBuilding bool // private complete final interface proof only
    directFamilies *typedIRDirectFamilies
    familyBindings *typedIRInstanceBindings // same actual lowered graph, optional only for legacy direct proof
    fmtPieces map[typedIRFmtSite][]typedIRFmtPiece
    errorfWraps map[typedIRFmtSite]int // -1 fresh text error; one actual wrap operand otherwise
    ordinaryErrorWraps map[typedIRFmtSite]*typedIROrdinaryImmutableErrorWrap // exact provisional direct ordinary %w receipt
    guardedResourceWrap *typedIRGuardedResourceErrorWrapProof // explicit v5 same actual checked graph; no arbitrary wrapping grant
    fmtRecoveryCandidates map[typedIRFmtRecoveryKey]typedIRFmtRecoveryCandidate // provisional direct implicit callback only
    fmtRecoverySealed bool // final closed ordinary source and marker census completed
    fmtNestedMethods map[IRTypeID]typedIRMethodID // actual selected static child callback only
    fmtNestedRoots map[IRTypeID]bool // actual proved ordinary aggregate formatting use
    fmtPlainPointerScanned bool // one actual selected ordinary function graph census
    fmtPlainPointerOrdinary bool // worker-free ordinary pointer carrier
    fmtPlainPointerRoots map[IRTypeID]types.Type // exact default/%v demanded concrete pointer and pointee
    testingShort *typedIRTestingShortPlan // exact final default original Test profile
    deferredFmt map[typedIRDeferredFmtSite]*typedIRDeferredFmtReceipt
    deferredTesting map[typedIRDeferredTestingSite]*typedIRDeferredTestingReceipt
}

func newTypedIRInterfacePlanner(p *IRProgram) *typedIRInterfacePlanner {
	if p == nil || len(p.Types) == 0 { return nil }
	return &typedIRInterfacePlanner{program:p,standardUses:make(map[*types.Package]map[*types.Package]bool),boxed:make(map[IRTypeID]bool),demanded:make(map[typedIRMethodID]bool)}
}

// Canonical Go identity, not Rust storage type and not a spelling-only
// package-name key. types.Identical recognizes alias-equivalent and
// nameless structural types including instantiated generic types.
func typedIRRuntimeInterface(t types.Type) (*types.Interface, bool) {
	if t == nil { return nil,false }
	t = types.Unalias(t)
	// Type parameters are compile-time types, never dynamic runtime
	// concrete values. Instantiate the selected IR function first.
	if _, param := t.(*types.TypeParam); param { return nil,false }
    if named,ok:=t.(*types.Named);ok&&named.TypeParams().Len()!=0&&named.TypeArgs().Len()!=named.TypeParams().Len(){
        return nil,false
    }
	i, _ := t.Underlying().(*types.Interface)
	if i == nil { return nil,false }
	i.Complete()
	return i,i.IsMethodSet()
}

func typedIRSignatureWithoutReceiver(t types.Type) *types.Signature {
	s, _ := t.(*types.Signature)
	if s == nil || s.TypeParams().Len()!=0 { return nil }
	return types.NewSignatureType(nil,nil,nil,s.Params(),s.Results(),s.Variadic())
}

func (q *typedIRInterfacePlanner) methodID(fn *types.Func, signature *types.Signature) (typedIRMethodID,error) {
	if q == nil || q.program == nil || fn == nil || signature == nil {
		return 0,fmt.Errorf("missing checked typed method signature")
	}
	// types.Id implements the exact unexported package identity.
	// For exported methods it omits the declaring package so structurally
	// matching interfaces share one method key across package boundaries.
	name := types.Id(fn.Pkg(),fn.Name())
	signatureID := q.program.TypeID(signature)
	for _, known := range q.methods {
		if name == known.IDName && signatureID == known.SignatureID && types.Identical(signature,known.Signature) {
			return known.ID,nil
		}
	}
	id := typedIRMethodID(len(q.methods)+1)
	if id == 0 { return 0,fmt.Errorf("typed IR method identity capacity exceeded") }
	q.methods = append(q.methods,typedIRMethodIdentity{ID:id,IDName:name,Signature:signature,SignatureID:signatureID})
	return id,nil
}

func (q *typedIRInterfacePlanner) required(t types.Type) ([]typedIRMethodID,error) {
	i, ok := typedIRRuntimeInterface(t)
	if !ok { return nil,fmt.Errorf("not a runtime Go method-set interface") }
    // The actual selected method set carries instantiated parameter
    // and result types even when a generic interface declaration's
    // original method object contains a type parameter.
    set:=types.NewMethodSet(t)
    if set.Len()!=i.NumMethods(){return nil,fmt.Errorf("checked interface method-set size differs")}
    keys:=make([]typedIRMethodID,0,set.Len())
    for k:=0;k<set.Len();k++{
        selection:=set.At(k)
        method,_:=selection.Obj().(*types.Func)
        id,err:=q.methodID(method,typedIRSignatureWithoutReceiver(selection.Type()))
        if err!=nil{return nil,err}
        keys=append(keys,id)
    }
    return keys,nil
}

func typedIRRuntimeConcrete(t types.Type) (types.Type,error) {
	if t==nil {return nil,fmt.Errorf("missing dynamic concrete type")}
	t=types.Unalias(t)
	if _, parameter:=t.(*types.TypeParam);parameter {
		return nil,fmt.Errorf("dynamic concrete type requires an instantiated Go type parameter")
	}
	if _, iface:=t.Underlying().(*types.Interface);iface {
		return nil,fmt.Errorf("a Go interface is not itself a dynamic concrete type")
	}
	base:=t
	if ptr,ok:=base.(*types.Pointer);ok {base=types.Unalias(ptr.Elem())}
	if named,ok:=base.(*types.Named);ok && named.TypeParams().Len()!=0 &&
		named.TypeArgs().Len()!=named.TypeParams().Len() {
		return nil,fmt.Errorf("dynamic Go named type is not instantiated")
	}
	return t,nil
}

func (q *typedIRInterfacePlanner) concrete(t types.Type) (*typedIRDynamicType,error) {
	if q==nil || q.program==nil {return nil,fmt.Errorf("missing typed IR interface planner")}
	t,err:=typedIRRuntimeConcrete(t)
	if err!=nil {return nil,err}
	id:=q.program.TypeID(t)
	if id==0 || uint32(id)>=typedIRNativePrivateTypeKeyFloor {return nil,fmt.Errorf("typed IR dynamic type identity is missing or reserved for native private type")}
	for _, d:=range q.dynamic {
		if d.ID==id {
			if !types.Identical(d.Go,t) { return nil,fmt.Errorf("inconsistent shared typed IR type identity") }
			return d,nil
		}
	}
	// For the current %T domain use its canonical runtime type spelling,
	// not the source spelling of nested aliases. Other shapes retain their
	// diagnostic name and are still refused by the formatter's domain.
	display,ok:=typedIRFmtTypeSpelling(t)
	if !ok {display=types.TypeString(t,func(p *types.Package)string{return p.Name()})}
	d:=&typedIRDynamicType{
		ID:id,Go:t,
		Name:display,
		Comparable:types.Comparable(t),
	}
	set:=types.NewMethodSet(t)
	d.Methods=make([]typedIRMethodBinding,0,set.Len())
	for i:=0;i<set.Len();i++ {
		sel:=set.At(i)
		fn,_:=sel.Obj().(*types.Func)
		if fn==nil || sel.Kind()!=types.MethodVal {
			return nil,fmt.Errorf("missing checked concrete method-set selection")
		}
		declared,_:=fn.Type().(*types.Signature)
		if declared==nil || declared.Recv()==nil {
			return nil,fmt.Errorf("missing actual method receiver")
		}
		// Selection.Type is instantiated for the actual receiver, so its
		// arguments/results carry the selected concrete type arguments.
		signature:=typedIRSignatureWithoutReceiver(sel.Type())
		key,err:=q.methodID(fn,signature)
		if err!=nil {return nil,err}
		d.Methods=append(d.Methods,typedIRMethodBinding{
			ID:key,Method:fn,Signature:signature,SignatureID:q.program.TypeID(signature),Selection:sel,
			Receiver:declared.Recv().Type(),Index:append([]int(nil),sel.Index()...),Indirect:sel.Indirect(),
		})
	}
	q.dynamic=append(q.dynamic,d)
	return d,nil
}

// Box is invoked for a real checked interface assignment/conversion.
// For an untyped constant Go defaults its concrete type; the IR also
// materializes that value under the same type. Untyped nil is the sole
// assignment that creates a nil interface directly. A *T value that
// happens to be nil is boxed with its actual concrete type and methods.
func (q *typedIRInterfacePlanner) Box(source,target types.Type) (*typedIRInterfaceBox,error) {
	if q==nil || source==nil || target==nil {return nil,fmt.Errorf("missing checked box operand/target")}
	if _,ok:=typedIRRuntimeInterface(target);!ok {return nil,fmt.Errorf("box target is not a runtime interface")}
	if !types.AssignableTo(source,target) {
		return nil,fmt.Errorf("Go type %s is not assignable to %s",source,target)
	}
	keys,err:=q.required(target)
	if err!=nil {return nil,err}
	out:=&typedIRInterfaceBox{Source:source,Target:target,Required:keys}
	if types.Identical(source,types.Typ[types.UntypedNil]) {
		out.Nil=true
		return out,nil
	}
	if _,ok:=typedIRRuntimeInterface(source);ok {
		out.ReuseDynamic=true
		return out,nil
	}
	out.Source=types.Default(source)
	d,err:=q.concrete(out.Source)
	if err!=nil {return nil,err}
	available:=make(map[typedIRMethodID]bool,len(d.Methods))
	for _,m:=range d.Methods {available[m.ID]=true}
	for _,key:=range keys {
		if !available[key] {
			return nil,fmt.Errorf("checked concrete method identity was lost while boxing")
		}
	}
	out.Dynamic=d
    q.boxed[d.ID]=true
	return out,nil
}

// The comma-ok result and single-result panic are distinct IR effects,
// but both assert the same source dynamic type or actual method set.
func (q *typedIRInterfacePlanner) Assert(source,target types.Type) (*typedIRInterfaceAssertion,error) {
	i,ok:=typedIRRuntimeInterface(source)
	if q==nil || !ok || target==nil || !types.AssertableTo(i,target) {
		return nil,fmt.Errorf("not a checked Go interface type assertion")
	}
	out:=&typedIRInterfaceAssertion{Source:source,Target:target}
	if _,iface:=typedIRRuntimeInterface(target);iface {
		keys,err:=q.required(target)
		if err!=nil {return nil,err}
		out.Required,out.InterfaceTarget=keys,true
	} else {
		d,err:=q.concrete(target)
		if err!=nil {return nil,err}
		out.Concrete=d
	}
	return out,nil
}

// Actual types.Info.Selections row for an interface method value or
// method expression. The IR caller stages receiver/argument evaluation;
// the runtime typed Method<A,R> handles the bound dynamic receiver.
func (q *typedIRInterfacePlanner) MethodFor(receiver types.Type, method *types.Func) (*typedIRInterfaceInvocation,error) {
    if q==nil || method==nil { return nil,fmt.Errorf("missing checked interface method") }
    if _,ok:=typedIRRuntimeInterface(receiver);!ok {
        return nil,fmt.Errorf("method receiver is not a runtime interface")
    }
    // IR carries the selected semantic method object, which can be
    // the original generic interface template object. Recover the
    // actual substituted signature from this checked static receiver's
    // exact method set, not from the template signature.
    selected:=types.NewMethodSet(receiver).Lookup(method.Pkg(),method.Name())
    if selected==nil{return nil,fmt.Errorf("interface method absent from actual receiver method set")}
    actual,_:=selected.Obj().(*types.Func)
    if actual==nil{return nil,fmt.Errorf("missing actual interface method object")}
    signature:=typedIRSignatureWithoutReceiver(selected.Type())
    key,err:=q.methodID(actual,signature)
    if err!=nil {return nil,err}
    required,err:=q.required(receiver)
    if err!=nil {return nil,err}
    found:=false
    for _,id:=range required {if id==key {found=true;break}}
    if !found {return nil,fmt.Errorf("selected method is absent from the checked interface method set")}
    return &typedIRInterfaceInvocation{Method:key,Receiver:receiver,Signature:signature,SignatureID:q.program.TypeID(signature)},nil
}

func (q *typedIRInterfacePlanner) Invoke(selection *types.Selection) (*typedIRInterfaceInvocation,error) {
	if q==nil || selection==nil ||
		selection.Kind()!=types.MethodVal && selection.Kind()!=types.MethodExpr {
		return nil,fmt.Errorf("not a checked Go method selection")
	}
	receiver:=selection.Recv()
	if _,ok:=typedIRRuntimeInterface(receiver);!ok {
		return nil,fmt.Errorf("method selection receiver is not a runtime interface")
	}
	method,_:=selection.Obj().(*types.Func)
	if method==nil { return nil,fmt.Errorf("missing checked interface method object") }
	// Method expression signatures carry an explicit first receiver. The
	// language method key itself uses the original signature without it.
	out,err:=q.MethodFor(receiver,method)
	if err!=nil{return nil,err}
	out.Selection=selection
	out.MethodExpression=selection.Kind()==types.MethodExpr
	return out,nil
}

// Collect actual dynamic method function roots from the typed IR.
// The complete method set is still recorded for assertion. A method
// body is needed only if an actual indirect call, bound callable, or
// native method-dispatch adapter may invoke its key. The ordinary
// source graph coordinator repeatedly lowers newly added function
// roots, then rebuilds this planner to a fixed point.
func (q *typedIRInterfacePlanner) dynamicMethodRoots() ([]typedIRRoot,error){
    if q==nil||q.program==nil{return nil,fmt.Errorf("missing dynamic root plan")}
    if q.inventoryPending{return nil,fmt.Errorf("full dynamic roots require completed interface proofs")}
    roots:=[]typedIRRoot{}
    for _,d:=range q.dynamic{
        if !q.boxed[d.ID]&&q.fmtNestedMethods[d.ID]==0{continue}
        for i:=range d.Methods{
            m:=&d.Methods[i]
            if !(q.boxed[d.ID]&&q.demanded[m.ID]||q.fmtNestedMethods[d.ID]==m.ID){continue}
            root,declaring,fields,dynamic,err:=typedIRRootForSelection(m.Selection)
            if err!=nil{return nil,err}
            if len(m.Index)!=len(fields)+1{
                return nil,fmt.Errorf("dynamic method receiver projection differs from checked selection")
            }
            for j,index:=range fields{
                if index!=m.Index[j]{return nil,fmt.Errorf("dynamic method field route differs from checked selection")}
            }
            // Shared E checker selection carries the actual instantiated
            // declaring receiver, including promoted interface members.
            m.Receiver=declaring
            if dynamic{
                if _,ok:=typedIRRuntimeInterface(declaring);!ok{return nil,fmt.Errorf("dynamic promoted method is not an interface")}
                continue
            }
            if root.Func==nil||root.Func.Pkg()==nil||q.program.packageIDs[root.Func.Pkg()]==0{
                file,err:=q.inheritedFile.method(d,*m,declaring);if err!=nil{return nil,err};if file!=0{continue}
                num,err:=q.numErrorDynamicMethod(*m,declaring)
                if err!=nil{return nil,err}
                if num!=0{continue}
                native,err:=q.stringReaderDynamicMethod(d,*m,declaring)
                if err!=nil{return nil,err}
                if native!=nil{continue}
                return nil,fmt.Errorf("demanded external concrete method %s needs a native typed method adapter",m.Method.FullName())
            }
            seen:=false
            for _,old:=range roots{
                if old.Func==root.Func&&typedIRSameArgs(old.TypeArgs,root.TypeArgs){seen=true;break}
            }
            if !seen{roots=append(roots,root)}
        }
    }
    return roots,nil
}

// Bind the actual selected concrete instance body after the shared
// function/closure graph reaches its fixed point. No method is resolved
// by a Rust name or an uninstantiated generic declaration.
func (q *typedIRInterfacePlanner) bindDynamicMethods(b *typedIRInstanceBindings) error{
    if q==nil||b==nil||b.Program!=q.program||b.Graph==nil{
        return fmt.Errorf("dynamic method table requires the same actual typed instance graph")
    }
    if _,err:=q.dynamicMethodRoots();err!=nil{return err}
    q.methodSymbols=make(map[*types.Selection]IRSymbolID)
    q.nativeStringReaderMethods=make(map[*types.Selection]*typedIRStringReaderMethod)
    q.nativeNumErrorMethods=make(map[*types.Selection]typedIRNumErrorMethod)
    if q.inheritedFile!=nil{q.inheritedFile.native=make(map[*types.Selection]typedIRInheritedFileNativeMethod)}
    for _,d:=range q.dynamic{
        if !q.boxed[d.ID]&&q.fmtNestedMethods[d.ID]==0{continue}
        for _,m:=range d.Methods{
            if !(q.boxed[d.ID]&&q.demanded[m.ID]||q.fmtNestedMethods[d.ID]==m.ID){continue}
            root,declaring,_,dynamic,err:=typedIRRootForSelection(m.Selection)
            if err!=nil{return err}
            if dynamic{continue}
            if file,err:=q.inheritedFile.method(d,m,declaring);err!=nil{return err}else if file!=0{q.inheritedFile.native[m.Selection]=file;continue}
            if num,err:=q.numErrorDynamicMethod(m,declaring);err!=nil{return err}else if num!=0{
                q.nativeNumErrorMethods[m.Selection]=num
                continue
            }
            if native,err:=q.stringReaderDynamicMethod(d,m,declaring);err!=nil{return err}else if native!=nil{
                q.nativeStringReaderMethods[m.Selection]=native
                continue
            }
            id,ok:=b.Graph.concreteOrigin(root.Func,root.TypeArgs)
            if !ok{return fmt.Errorf("missing demanded concrete method instance %s",m.Method.FullName())}
            instance:=b.Graph.Instance(id)
            if instance==nil||instance.Signature==nil||instance.Signature.Recv()==nil||
                !types.Identical(instance.Signature.Recv().Type(),declaring)||
                !types.Identical(instance.Signature.Params(),m.Signature.Params())||
                !types.Identical(instance.Signature.Results(),m.Signature.Results())||
                instance.Signature.Variadic()!=m.Signature.Variadic(){
                return fmt.Errorf("dynamic method instance has a different checked receiver/signature")
            }
            sym,err:=b.FunctionSymbol(id);if err!=nil{return err}
            fn:=q.program.Function(sym)
            if fn==nil||fn.Receiver==0||fn.Instance!=id||fn.Entry==0{
                return fmt.Errorf("demanded concrete method body was not lowered")
            }
            q.methodSymbols[m.Selection]=sym
        }
    }
    // A discovery-only String Index plan cannot own imports or emit
    // until this actual final no-growth dynamic method table is bound.
    if q.stock!=nil&&q.stock.stringIndex!=nil{
        if err:=q.stock.stringIndex.sealSourceUses();err!=nil{return err}
    }
    return nil
}
