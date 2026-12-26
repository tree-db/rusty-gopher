package compiler

import (
	"fmt"
	"go/types"
)

// The canonical public atomic.Bool is its actual ordinary checked record.
// This bounded adapter applies only to valid sequential calls on the real
// storage. The stock marker and uint32 backing field remain those of the
// original Go value; no hidden Rust Bool or atomic object is introduced.
type typedIRAtomicBoolOwner struct {
	value *types.Named
	ptr *types.Pointer
	field *types.Var
}

func typedIRAtomicBoolCheckedOwner(pkg *types.Package, int64Owner *typedIRAtomicInt64Owner) (*typedIRAtomicBoolOwner, error) {
	o, _ := pkg.Scope().Lookup("Bool").(*types.TypeName)
	if o == nil || o.Pkg() != pkg || o.IsAlias() || int64Owner == nil {
		return nil, fmt.Errorf("typed sequential atomic: missing actual stock Bool declaration")
	}
	n, ok := o.Type().(*types.Named)
	if !ok || n.Obj() != o || typedIRParamLen(n.TypeParams()) != 0 {
		return nil, fmt.Errorf("typed sequential atomic: different stock Bool nominal type")
	}
	s, ok := n.Underlying().(*types.Struct)
	if !ok || s.NumFields() != 2 {
		return nil, fmt.Errorf("typed sequential atomic: different stock Bool layout")
	}
	marker, field := s.Field(0), s.Field(1)
	// The actual stock noCopy marker is shared with the already checked
	// Int64 contract. Require that exact named type, not just its spelling.
	if marker.Pkg() != pkg || marker.Name() != "_" || marker.Embedded() || s.Tag(0) != "" ||
		!types.Identical(types.Unalias(marker.Type()), int64Owner.markers[0]) ||
		field.Pkg() != pkg || field.Name() != "v" || field.Embedded() || s.Tag(1) != "" ||
		!types.Identical(field.Type(), types.Typ[types.Uint32]) {
		return nil, fmt.Errorf("typed sequential atomic: different stock Bool marker or value field")
	}
	return &typedIRAtomicBoolOwner{value: n, ptr: types.NewPointer(n), field: field}, nil
}

func (o *typedIRAtomicBoolOwner) ownsRecordType(t types.Type) bool {
	return o != nil && t != nil && types.Identical(types.Unalias(t), o.value)
}

func (o *typedIRAtomicBoolOwner) methodCandidate(obj types.Object) bool {
	if o == nil {
		return false
	}
	fn, ok := obj.(*types.Func)
	if !ok || fn == nil || fn.Pkg() != o.value.Obj().Pkg() {
		return false
	}
	sig, ok := fn.Type().(*types.Signature)
	return ok && sig.Recv() != nil && types.Identical(sig.Recv().Type(), o.ptr)
}

type typedIRAtomicBoolPlan struct {
	op string
	sig *types.Signature
}

func (q *typedIRAtomicUint64Provider) checkBoolRef(f *IRFunction, i IRInstr) (*typedIRAtomicBoolPlan, error) {
	o := q.boolOwner
	fn, _ := q.symbol(i.Symbol).(*types.Func)
	if o == nil || !o.methodCandidate(fn) || fn.Origin() != fn ||
		i.Op != IRMethodRef || i.Instance == 0 || i.Callee != 0 || i.Closure != 0 ||
		(i.Receiver != IRReceiverPointer && i.Receiver != IRReceiverConstraint) ||
		(i.Receiver == IRReceiverPointer && i.DeclaringReceiver != 0) || i.Spread || i.Ellipsis ||
		len(i.Places) != 0 ||
		len(i.Inputs) != 1 || len(i.Results) != 1 ||
		i.Type == 0 || int(i.Type) >= len(q.program.Types) {
		return nil, irUnsupported(i.Span, "typed sequential atomic: expected sampled canonical Bool pointer method")
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), o.ptr) ||
		typedIRParamLen(sig.TypeParams()) != 0 || typedIRParamLen(sig.RecvTypeParams()) != 0 {
		return nil, irUnsupported(i.Span, "typed sequential atomic: different Bool method receiver")
	}
	sel := types.NewMethodSet(o.ptr).Lookup(q.stock, fn.Name())
	if sel == nil || len(sel.Index()) != 1 || sel.Obj() != fn {
		return nil, irUnsupported(i.Span, "typed sequential atomic: different actual Bool method identity")
	}
	p := &typedIRAtomicBoolPlan{op: fn.Name(), sig: typedIRSignatureWithoutReceiver(sig)}
	var params, results []types.Type
	b := types.Typ[types.Bool]
	switch p.op {
	case "Load":
		results = []types.Type{b}
	case "Store":
		params = []types.Type{b}
	case "Swap":
		params, results = []types.Type{b}, []types.Type{b}
	case "CompareAndSwap":
		params, results = []types.Type{b, b}, []types.Type{b}
	default:
		return nil, irUnsupported(i.Span, "typed sequential atomic: unsupported Bool method %s", fn.Name())
	}
	if !irStdSignature(p.sig, false, params, results) ||
		!typedIRStockBoundSignatureMatches(q.program.Types[i.Type].Go, p.sig) ||
		(i.Receiver == IRReceiverPointer && !q.valueMatches(f, i.Inputs[0], o.ptr)) {
		return nil, irUnsupported(i.Span, "typed sequential atomic: different checked Bool callable types")
	}
	resultType, err := irInterfaceValueType(q.program, f, i.Results[0])
	if err != nil || !typedIRStockBoundSignatureMatches(resultType, p.sig) {
		return nil, irUnsupported(i.Span, "typed sequential atomic: different retained Bool callable type")
	}
	if err := q.checkPromotedSampledRef(f, i, fn, o.ptr, p.sig); err != nil {
		return nil, err
	}
	return p, nil
}

// The original sampled Ptr and field projection stay the same across all
// aliases, including the old-value result of Swap. The current single-thread
// typed runtime cannot have interleaving observers; this is not a concurrent
// atomic memory model and does not model copying stock Bool after first use.
func (q *typedIRAtomicUint64Provider) boolInstruction(e irRustEmitter, i IRInstr) (string, bool, error) {
	p, err := q.checkBoolRef(e.fn, i)
	if err != nil {
		return "", true, err
	}
	recv, capture, callReceiver, err := q.atomicMethodReceiver(e, i)
	if err != nil {
		return "", true, err
	}
	ptr, ok := e.memoryShape(recv)
	if !ok || ptr.Kind != IRTypePointer || ptr.Elem == 0 || int(ptr.Elem) >= len(e.p.Types) ||
		!types.Identical(e.p.Types[ptr.Elem].Go, q.boolOwner.value) {
		return "", true, irUnsupported(i.Span, "typed sequential atomic: different actual Bool pointer record")
	}
	shape, ok := e.memoryShape(ptr.Elem)
	if !ok || shape.Kind != IRTypeStruct || len(shape.Fields) != 2 ||
		shape.Fields[1].Name != q.boolOwner.field.Name() {
		return "", true, irUnsupported(i.Span, "typed sequential atomic: different typed Bool field projection")
	}
	fieldType, err := e.rustType(shape.Fields[1].Type)
	if err != nil {
		return "", true, err
	}
	receiverType, err := e.rustType(recv)
	if err != nil {
		return "", true, err
	}
	if fieldType != "u32" || receiverType != "crate::go_memory::Ptr<crate::go_memory_types::" + e.memoryRecordName(ptr.Elem) + ">" {
		return "", true, irUnsupported(i.Span, "typed sequential atomic: different ordinary Bool carrier")
	}
	field := e.memoryFieldName(1, q.boolOwner.field.Name())
	a, r, err := e.interfaceMethodTypes(p.sig)
	if err != nil {
		return "", true, err
	}
	body := callReceiver + fmt.Sprintf("let slot = receiver.deref_place().field(1, |v| &v.%s, |v| &mut v.%s); ", field, field)
	switch p.op {
	case "Load":
		body += "slot.load() != 0"
	case "Store":
		body += "slot.store(if arguments.0 { 1u32 } else { 0u32 }); ()"
	case "Swap":
		body += "let previous = slot.load() != 0; slot.store(if arguments.0 { 1u32 } else { 0u32 }); previous"
	case "CompareAndSwap":
		// Match the stock Bool uint32 representation, not a truthiness
		// conversion of the loaded field. Only a successful compare writes.
		body += "let expected = if arguments.0 { 1u32 } else { 0u32 }; let matched = slot.load() == expected; if matched { slot.store(if arguments.1 { 1u32 } else { 0u32 }); } matched"
	default:
		return "", true, irUnsupported(i.Span, "typed sequential atomic: missing prepared Bool operation")
	}
	expr := fmt.Sprintf("{ %scrate::go_callable::Func::<%s,%s>::new(move |arguments: %s| -> %s { %s }) }",
		capture, a, r, a, r, body)
	return e.value(i.Results[0]) + " = " + expr + ";\n", true, nil
}
