package compiler

import (
	"fmt"
	"go/types"
	"strconv"
)

// Bind concrete function instances and lexical Go objects to the shared
// IR symbol/type tables. A source object may occur in several generic
// instances; its original object pointer is still provenance, not a
// unique Rust storage slot across specializations.
type typedIRInstanceBindings struct {
	Program *IRProgram
	Graph *typedIRInstanceGraph
	functions map[IRInstanceID]IRSymbolID
	locals map[IRInstanceID]map[types.Object]IRSymbolID
	closures map[IRClosureID]IRSymbolID
	interfaceMethods []typedIRInterfaceMethodSymbol
	methodSites map[*IRFunction]map[IRValueID]*typedIRCheckedMethodSite
	workerLocalMethodSites map[*IRFunction]map[IRValueID]*typedIRCheckedMethodSite // distinct generated worker-local source custody
	receiverChronology map[*IRFunction]*typedIRLoweredReceiverChronology // original immutable selected bound-method lowering custody
	rangeReturnOwners map[*IRFunction]*typedIRRangeReturnPlan
	rangeReturnFrames map[IRClosureID]*typedIRRangeReturnFrame
	rangeDeferOwners map[*IRFunction]*typedIRRangeDeferPlan
	rangeDeferFrames map[IRClosureID]*typedIRRangeDeferFrame
	rangeBranchOwners map[*IRFunction]*typedIRRangeBranchPlan
	rangeBranchFrames map[IRClosureID]*typedIRRangeBranchFrame
}
func newTypedIRInstanceBindings(p *IRProgram,q *typedIRInstanceGraph)(*typedIRInstanceBindings,error) {
	if p==nil || q==nil || len(p.Packages)==0 || len(p.Types)==0 || len(p.Symbols)==0 {
		return nil,fmt.Errorf("typed instance bindings: missing shared IR tables")
	}
	for _,pack:=range q.order {
		id:=p.packageIDs[pack.Type]
		if id==0 || p.SourcePackage(id)!=pack {
			return nil,fmt.Errorf("typed instance bindings: package identity mismatch for %s",pack.ImportPath)
		}
	}
	return &typedIRInstanceBindings{Program:p,Graph:q,
		functions:map[IRInstanceID]IRSymbolID{},locals:map[IRInstanceID]map[types.Object]IRSymbolID{},
		closures:map[IRClosureID]IRSymbolID{},methodSites:map[*IRFunction]map[IRValueID]*typedIRCheckedMethodSite{}},nil
}
func (b *typedIRInstanceBindings) TypeID(instance IRInstanceID,t types.Type)(IRTypeID,error) {
	if b==nil {return 0,fmt.Errorf("missing instance bindings")}
	if t==nil {return 0,nil}
	actual,err:=b.Graph.ActualType(instance,t)
	if err!=nil {return 0,err}
	return b.Program.TypeID(actual),nil
}
func(b *typedIRInstanceBindings) span(o types.Object)IRSpan {
	if b.Program.Compiler==nil {return IRSpan{}}
	return b.Program.objectSpan(o)
}
func(b *typedIRInstanceBindings) addSymbol(symbol IRSymbol)IRSymbolID {
	id:=IRSymbolID(len(b.Program.Symbols))
	symbol.ID=id
	b.Program.Symbols=append(b.Program.Symbols,symbol)
	return id
}
func(b *typedIRInstanceBindings) FunctionSymbol(id IRInstanceID)(IRSymbolID,error) {
	if b==nil {return 0,fmt.Errorf("missing instance bindings")}
	if v:=b.functions[id];v!=0 {return v,nil}
	x:=b.Graph.Instance(id)
	if x==nil {return 0,fmt.Errorf("invalid callable instance %d",id)}
	var result IRSymbolID
	if x.InitOwner {
		pkg:=b.Program.packageIDs[x.Package.Type]
		zero:=types.NewSignatureType(nil,nil,nil,types.NewTuple(),types.NewTuple(),false)
		result=b.addSymbol(IRSymbol{Name:"init_vars_"+strconv.Itoa(int(pkg)),
			Type:b.Program.TypeID(zero),Package:pkg,Kind:IRSymbolFunc})
	} else {
		if x.Origin==nil || x.Signature==nil {return 0,fmt.Errorf("invalid declared callable instance")}
		// Keep the existing root/global direct symbol for an ordinary
		// non-generic function. A generic instance always gets its
		// own actual concrete signature and deterministic distinct ID.
		if len(x.Args)==0 {
			result=b.Program.SymbolID(x.Origin)
		} else {
			pkg:=b.Program.packageIDs[x.Origin.Pkg()]
			result=b.addSymbol(IRSymbol{Name:x.Origin.Name()+"__inst_"+strconv.Itoa(int(id)),
				Object:x.Origin,Type:b.Program.TypeID(x.Signature),Package:pkg,Kind:IRSymbolFunc,
				Span:b.span(x.Origin),External:x.External,Global:x.Origin.Pkg()!=nil && x.Origin.Parent()==x.Origin.Pkg().Scope()})
		}
	}
	b.functions[id]=result
	return result,nil
}
func(b *typedIRInstanceBindings) LocalSymbol(instance IRInstanceID,o types.Object)(IRSymbolID,error) {
	if b==nil || o==nil {return 0,fmt.Errorf("missing local Go object")}
	x:=b.Graph.Instance(instance)
	if x==nil || x.Package==nil {return 0,fmt.Errorf("invalid local instance %d",instance)}
	if fn,ok:=o.(*types.Func);ok {
		// A generic function reference belongs to its physical
		// checker instance, not a fresh specialization by spelling.
		for _,id:=range b.Graph.byOrigin[fn.Origin()] {
			if len(b.Graph.Instance(id).Args)==0 {return b.FunctionSymbol(id)}
		}
		return 0,fmt.Errorf("function %s needs its physical callable descriptor",fn.FullName())
	}
	if o.Pkg()==nil && o.Parent()==types.Universe ||
		o.Pkg()!=nil && (o.Parent()==o.Pkg().Scope() || o.Pkg()!=x.Package.Type) {
		return b.Program.SymbolID(o),nil
	}
	slots:=b.locals[instance]
	if slots==nil {slots=map[types.Object]IRSymbolID{};b.locals[instance]=slots}
	if id:=slots[o];id!=0 {return id,nil}
	var kind IRSymbolKind
	switch o.(type) {
	case *types.Var:kind=IRSymbolVar
	case *types.Const:kind=IRSymbolConst
	case *types.TypeName:kind=IRSymbolType
	case *types.Label:kind=IRSymbolLabel
	case *types.Builtin:return b.Program.SymbolID(o),nil
	default:return b.Program.SymbolID(o),nil
	}
	typ,err:=b.TypeID(instance,o.Type())
	if err!=nil {return 0,fmt.Errorf("concrete local %s: %w",o.Name(),err)}
	id:=b.addSymbol(IRSymbol{Name:o.Name(),Object:o,Type:typ,
		Package:b.Program.packageIDs[x.Package.Type],Kind:kind,Span:b.span(o)})
	slots[o]=id
	return id,nil
}
func(b *typedIRInstanceBindings) ClosureSymbol(id IRClosureID)(IRSymbolID,error) {
	if b==nil {return 0,fmt.Errorf("missing closure bindings")}
	if s:=b.closures[id];s!=0 {return s,nil}
	c:=b.Graph.Closure(id)
	if c==nil || c.Package==nil || c.Signature==nil {return 0,fmt.Errorf("invalid closure %d",id)}
	s:=b.addSymbol(IRSymbol{Name:"closure_"+strconv.Itoa(int(id)),Kind:IRSymbolFunc,
		Type:b.Program.TypeID(c.Signature),Package:b.Program.packageIDs[c.Package.Type]})
	b.closures[id]=s
	return s,nil
}

// Capture symbols are the actual outer instance storage IDs in
// deterministic environment order. A backend must clone the cell
// handle, not read and copy a mutable captured value into a new slot.
func(b *typedIRInstanceBindings) closureSourceCaptures(id IRClosureID)([]IRSymbolID,error) {
	if b==nil {return nil,fmt.Errorf("missing closure bindings")}
	c:=b.Graph.Closure(id)
	if c==nil {return nil,fmt.Errorf("invalid closure")}
	out:=make([]IRSymbolID,len(c.Captures))
	for i,v:=range c.Captures {
		id,err:=b.LocalSymbol(c.Instance,v.Var)
		if err!=nil {return nil,err}
		out[i]=id
	}
	return out,nil
}

// Closure constructors and shells consume the same actual source captures
// followed by any separately proved hidden lexical-return handles.
func(b *typedIRInstanceBindings) ClosureCaptures(id IRClosureID)([]IRSymbolID,error) {
	out,err:=b.closureSourceCaptures(id)
	if err!=nil{return nil,err}
	if frame:=b.rangeReturnFrames[id];frame!=nil {
		out=append(out,frame.hidden...)
	}
	return b.rangeBranchAppendCapture(id,out)
}

// Dynamic method symbols retain the canonical original method object
// as provenance but intern the selected concrete method's receiver-free
// signature. Never inject an abstract generic interface's template type
// parameters into the concrete codegen table.
type typedIRInterfaceMethodSymbol struct {
	origin *types.Func
	receiver types.Type
	signature *types.Signature
	symbol IRSymbolID
}
func(b *typedIRInstanceBindings) InterfaceMethodSymbol(ref typedIRCallableRef)(IRSymbolID,error) {
	if b==nil||b.Program==nil||b.Graph==nil||!ref.DynamicInterface||ref.Origin==nil||ref.Signature==nil||
		!typedIRReceiverIsInterface(ref.DeclaredReceiver) {
		return 0,fmt.Errorf("invalid checked dynamic method descriptor")
	}
	origin:=b.Graph.interfaceMethodOrigin(ref.Origin)
	sel:=types.NewMethodSet(ref.DeclaredReceiver).Lookup(origin.Pkg(),origin.Name())
	if sel==nil{return 0,fmt.Errorf("actual dynamic receiver does not contain selected method")}
	obj,_:=sel.Obj().(*types.Func)
	if obj==nil||b.Graph.interfaceMethodOrigin(obj)!=origin||
		obj.Pkg()!=origin.Pkg()||obj.Name()!=origin.Name()||
		sel.Kind()!=types.MethodVal||!types.Identical(sel.Recv(),ref.DeclaredReceiver){
		return 0,fmt.Errorf("actual selected dynamic method identity differs from original")
	}
	selected,_:=obj.Type().(*types.Signature)
	if selected==nil||typedIRParamLen(selected.TypeParams())!=0{return 0,fmt.Errorf("dynamic method has no concrete selected signature")}
	sig:=types.NewSignatureType(nil,nil,nil,selected.Params(),selected.Results(),selected.Variadic())
	call:=ref.Signature
	if ref.Kind==typedIRMethodExpression {
		if call.Params().Len()==0||!types.Identical(call.Params().At(0).Type(),ref.ReceiverType){
			return 0,fmt.Errorf("dynamic method expression lacks exact explicit receiver")
		}
		params:=make([]*types.Var,call.Params().Len()-1)
		for i:=range params {params[i]=call.Params().At(i+1)}
		call=types.NewSignatureType(nil,nil,nil,types.NewTuple(params...),call.Results(),call.Variadic())
	} else if ref.Kind!=typedIRBoundMethod {
		return 0,fmt.Errorf("invalid dynamic method callable kind")
	}
	if !types.Identical(call,sig){return 0,fmt.Errorf("actual dynamic method and source invocation signatures differ")}
	for _,v:=range b.interfaceMethods {
		if v.origin==origin&&types.Identical(v.receiver,ref.DeclaredReceiver)&&types.Identical(v.signature,sig){
			return v.symbol,nil
		}
	}
	pkg:=b.Program.packageIDs[origin.Pkg()]
	id:=b.addSymbol(IRSymbol{Name:origin.Name(),Object:origin,Type:b.Program.TypeID(sig),
		Package:pkg,Kind:IRSymbolFunc,Span:b.span(origin),External:origin.Pkg()!=nil&&pkg==0})
	b.interfaceMethods=append(b.interfaceMethods,typedIRInterfaceMethodSymbol{origin:origin,
		receiver:ref.DeclaredReceiver,signature:sig,symbol:id})
	return id,nil
}
