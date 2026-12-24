package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
)

// The provider has already authenticated its exact native method and
// declaring Go type (value or pointer). The late constraint receipt
// owns the actual original TypeParam selection, concrete instance and
// sampled T. Its projection cannot be inferred from a Rust value layout,
// and even a stateless value receiver must be evaluated on invocation.
func typedIRCheckNativeConstraintMethodRef(b *typedIRInstanceBindings,f *IRFunction,i IRInstr,fn *types.Func,declared types.Type,sig *types.Signature)error{
    fail:=func()error{return irUnsupported(i.Span,"different checked native constraint method receiver")}
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||fn==nil||declared==nil||sig==nil||
        i.Receiver!=IRReceiverConstraint{return fail()}
    p:=b.Program
    valueMatches:=func(f *IRFunction,id IRValueID,want types.Type)bool{
        actual,err:=irInterfaceValueType(p,f,id)
        return err==nil&&types.Identical(actual,want)
    }
    // The original checker selection and the precise sampled T
    // producer are owned by the actual immutable late-site receipt.
    // Do not use or weaken the ordinary factory MethodVal receipt.
    site,err:=b.checkedConstraintMethodSite(f,i);if err!=nil{return err}
    if site==nil||site.target==nil||site.target.Origin!=fn||!site.target.External||
        site.target.Signature==nil||site.target.Signature.Recv()==nil||
        !types.Identical(site.target.Signature.Recv().Type(),declared)||
        !typedIRStockBoundSignatureMatches(site.target.Signature,sig)||
        site.ref.Origin!=fn||site.ref.Instance!=i.Instance||
        site.ref.ReceiverType==nil||site.ref.DeclaredReceiver==nil||
        !types.Identical(site.ref.DeclaredReceiver,declared)||
        !typedIRStockBoundSignatureMatches(site.ref.Signature,sig)||
        len(i.Inputs)!=1||len(i.Results)!=1||i.DeclaringReceiver==0||int(i.DeclaringReceiver)>=len(p.Types)||
        p.Types[i.DeclaringReceiver].Go==nil||!types.Identical(p.Types[i.DeclaringReceiver].Go,declared)||
        !valueMatches(f,i.Inputs[0],site.ref.ReceiverType)||
        !typedIRSameMethodSitePath(site.ref.ReceiverPath,i.FieldPath)||
        (len(i.FieldPath)==0&&types.Identical(site.ref.ReceiverType,declared)){
        return fail()
    }
    return nil
}

// A native provider must first authenticate its own exact method, pointer
// receiver and signature. This shared check proves the actual sampled
// source/IR receiver path. Ordinary promoted bound values have already
// sampled the declaring pointer; real constraint-bound values retain T
// and project the actual declaring pointer at invocation.
func typedIRCheckNativePointerMethodRef(b *typedIRInstanceBindings,f *IRFunction,i IRInstr,fn *types.Func,ptr *types.Pointer,sig *types.Signature) error {
    constraint:=i.Receiver==IRReceiverConstraint
    if !constraint&&len(i.FieldPath)==0{return nil}
    fail:=func()error{return irUnsupported(i.Span,"different checked native pointer method receiver")}
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||fn==nil||ptr==nil||sig==nil{return fail()}
    p:=b.Program
    valueMatches:=func(f *IRFunction,id IRValueID,want types.Type)bool{
        actual,err:=irInterfaceValueType(p,f,id)
        return err==nil&&types.Identical(actual,want)
    }
    if constraint{
        return typedIRCheckNativeConstraintMethodRef(b,f,i,fn,ptr,sig)
    }
	if b == nil || b.Program != p || b.Graph == nil ||
		p.Compiler == nil || f == nil || fn == nil || ptr == nil || sig == nil ||
		i.Op != IRMethodRef || i.Receiver != IRReceiverPointer || len(i.Inputs) != 1 ||
		len(i.Results) != 1 || i.Span.File == 0 || int(i.Span.File) >= len(p.Files) {
		return fail()
	}
	graph := b.Graph
	owner := graph.Instance(f.Instance)
	method := graph.Instance(i.Instance)
	source := p.SourcePackage(f.Package)
	file := p.Files[i.Span.File]
	if source == nil || source.Info == nil || owner == nil || owner.Package != source ||
		file.Package != f.Package || file.AST == nil || method == nil || !method.External ||
		method.Origin != fn || method.Signature == nil || method.Signature.Recv() == nil ||
		!types.Identical(method.Signature.Recv().Type(), ptr) ||
		b.functions[i.Instance] != i.Symbol ||
		!typedIRStockBoundSignatureMatches(method.Signature, sig) {
		return fail()
	}
	// Source intervals here identify the already checked expression object,
	// not a spelling or a source-body admission rule. A parenthesized
	// selector is still the exact original graph selection.
	var selected *ast.SelectorExpr
	ast.Inspect(file.AST, func(n ast.Node) bool {
		if n == nil || selected != nil {
			return false
		}
		span := p.Span(file.ID, n)
		if span.Start > i.Span.Start || span.End < i.Span.End {
			return false
		}
		if span != i.Span {
			return true
		}
		if expr, ok := n.(ast.Expr); ok {
			selected, _ = ast.Unparen(expr).(*ast.SelectorExpr)
		}
		return selected == nil
	})
	if selected == nil {
		return fail()
	}
	ref, ok := graph.Resolve(f.Instance, selected)
	if !ok || ref.Kind != typedIRBoundMethod || ref.DynamicInterface ||
		ref.Selection == nil || ref.Selection != source.Info.Selections[selected] ||
		ref.Selection.Kind() != types.MethodVal ||
		ref.ReceiverMode != typedIRPointerReceiver ||
		ref.ReceiverBase != selected.X || ref.ReceiverType == nil || ref.DeclaredReceiver == nil ||
		ref.Origin != fn || ref.Instance != i.Instance ||
		!types.Identical(ref.DeclaredReceiver, ptr) ||
		!typedIRStockBoundSignatureMatches(ref.Signature, sig) {
		return fail()
	}
	_, isTypeParameter := types.Unalias(ref.Selection.Recv()).(*types.TypeParam)
	if isTypeParameter {
		return fail()
	}
	actualReceiver, err := graph.ActualType(f.Instance, source.Info.TypeOf(selected.X))
	if err != nil || actualReceiver == nil || !types.Identical(actualReceiver, ref.ReceiverType) {
		return fail()
	}
	// Keep the original source selection above for identity. Monomorphized
	// constraint methods use exactly the graph's actual chosen concrete
	// selection, not the interface declaration's field/method path.
	chosen, concreteMethod, concreteReceiver, err := typedIRConcreteMethodSelection(owner, ref.Selection)
	if err != nil || chosen == nil || concreteMethod == nil || concreteMethod.Origin() != fn ||
		concreteReceiver == nil || !types.Identical(concreteReceiver, ref.ReceiverType) ||
		chosen.Indirect() != ref.Indirect {
		return fail()
	}
	root, declaring, fields, dynamic, err := typedIRRootForConcreteSelection(chosen, concreteReceiver)
	if err != nil || dynamic || root.Func != fn || len(root.TypeArgs) != 0 ||
		!types.Identical(declaring, ptr) || len(fields) != len(i.FieldPath) ||
		len(ref.ReceiverPath) != len(fields) {
		return fail()
	}
	for j, field := range fields {
		if i.FieldPath[j] != field || ref.ReceiverPath[j] != field {
			return fail()
		}
	}
	if i.DeclaringReceiver != 0 {
		return fail()
	}
	reached, err := typedIRSelectedReceiver(ref.ReceiverType, fields)
	if err != nil || !valueMatches(f, i.Inputs[0], ptr) {
		return fail()
	}
	// The final source projection is either the load of an embedded
	// pointer or the address of an embedded value. Both are already
	// captured by the ordinary frontend immediately before MethodRef.
	// Check this exact SSA producer and typed field place, rather than
	// replaying the embedding path in the native adapter.
	op := IRLoad
	if !types.Identical(reached, ptr) {
		if !types.Identical(reached, ptr.Elem()) {
			return fail()
		}
		op = IRAddress
	}
	for _, block := range f.Blocks[1:] {
		for j, instr := range block.Instrs {
			if instr.Op != IRMethodRef || len(instr.Results) != 1 || instr.Results[0] != i.Results[0] {
				continue
			}
			if j == 0 {
				return fail()
			}
			sample := block.Instrs[j-1]
			if sample.Op != op || sample.Span != i.Span ||
				len(sample.Results) != 1 || sample.Results[0] != i.Inputs[0] ||
				len(sample.Places) != 1 || sample.Places[0] == 0 ||
				int(sample.Places[0]) >= len(f.Places) {
				return fail()
			}
			place := f.Places[sample.Places[0]]
			if place.Kind != IRPlaceField || place.Span != i.Span ||
				len(place.Field) != 1 || place.Field[0] != fields[len(fields)-1] ||
				place.Type == 0 || int(place.Type) >= len(p.Types) ||
				p.Types[place.Type].Go == nil ||
				!types.Identical(p.Types[place.Type].Go, reached) {
				return fail()
			}
			return nil
		}
	}
	return fail()
}


// Capture the actual Go receiver value/header now. A true constraint
// MethodVal curries T and computes its real declaring value or pointer
// only inside the callable body, after the invocation arguments.
func(e irRustEmitter) nativeBoundMethodReceiver(i IRInstr,direct IRReceiverMode)(IRTypeID,string,string,error){
    if direct!=IRReceiverPointer&&direct!=IRReceiverCopy||len(i.Inputs)!=1{
        return 0,"","",irUnsupported(i.Span,"missing sampled native method receiver")
    }
    sampled,ok:=e.memoryValueType(i.Inputs[0])
    if !ok{return 0,"","",irUnsupported(i.Span,"missing sampled native method receiver")}
    switch i.Receiver{
    case direct:
        if i.DeclaringReceiver!=0{return 0,"","",irUnsupported(i.Span,"unexpected declaring receiver on concrete native method")}
        return sampled,fmt.Sprintf("let receiver = (%s).clone(); ",e.value(i.Inputs[0])),"",nil
    case IRReceiverConstraint:
        projected,err:=e.callableConstraintReceiver(i,"submitted");if err!=nil{return 0,"","",err}
        return i.DeclaringReceiver,fmt.Sprintf("let submitted = (%s).clone(); ",e.value(i.Inputs[0])),
            "let receiver = "+projected+"; ",nil
    default:
        return 0,"","",irUnsupported(i.Span,"unsupported native method receiver mode")
    }
}

func(e irRustEmitter) nativePointerMethodReceiver(i IRInstr)(IRTypeID,string,string,error){
    return e.nativeBoundMethodReceiver(i,IRReceiverPointer)
}
