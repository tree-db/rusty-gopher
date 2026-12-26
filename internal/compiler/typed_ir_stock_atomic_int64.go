package compiler

import (
	"fmt"
	"go/types"
)

// The public atomic.Int64 value keeps its actual ordinary checked Go record
// storage. Only the three sequential operations below have a native adapter.
// The two marker fields have zero size, and Go's actual target layout checker
// retains their alignment facts independently of Rust layout.
type typedIRAtomicInt64Owner struct {
	value *types.Named
	ptr *types.Pointer
	markers [2]*types.Named
	field *types.Var
}

func typedIRAtomicInt64CheckedOwner(pkg *types.Package) (*typedIRAtomicInt64Owner, error) {
	o, _ := pkg.Scope().Lookup("Int64").(*types.TypeName)
	if o == nil || o.Pkg() != pkg || o.IsAlias() {
		return nil, fmt.Errorf("typed sequential atomic: missing actual stock Int64 declaration")
	}
	n, ok := o.Type().(*types.Named)
	if !ok || n.Obj() != o || typedIRParamLen(n.TypeParams()) != 0 {
		return nil, fmt.Errorf("typed sequential atomic: different stock Int64 nominal type")
	}
	s, ok := n.Underlying().(*types.Struct)
	if !ok || s.NumFields() != 3 {
		return nil, fmt.Errorf("typed sequential atomic: different stock Int64 layout")
	}
	owner := &typedIRAtomicInt64Owner{value: n, ptr: types.NewPointer(n), field: s.Field(2)}
	for j, expected := range []string{"noCopy", "align64"} {
		f := s.Field(j)
		m, ok := types.Unalias(f.Type()).(*types.Named)
		if f.Pkg() != pkg || f.Name() != "_" || f.Embedded() || s.Tag(j) != "" ||
			!ok || m.Obj() == nil || m.Obj().Pkg() != pkg || m.Obj().Name() != expected ||
			typedIRParamLen(m.TypeParams()) != 0 {
			return nil, fmt.Errorf("typed sequential atomic: different stock Int64 marker field %d", j)
		}
		shape, ok := m.Underlying().(*types.Struct)
		if !ok || shape.NumFields() != 0 {
			return nil, fmt.Errorf("typed sequential atomic: nonempty marker field %d", j)
		}
		owner.markers[j] = m
	}
	f := owner.field
	if f.Pkg() != pkg || f.Name() != "v" || f.Embedded() || s.Tag(2) != "" ||
		!types.Identical(f.Type(), types.Typ[types.Int64]) {
		return nil, fmt.Errorf("typed sequential atomic: different actual Int64 value field")
	}
	return owner, nil
}

func (o *typedIRAtomicInt64Owner) ownsRecordType(t types.Type) bool {
	if o == nil || t == nil {
		return false
	}
	t = types.Unalias(t)
	return types.Identical(t, o.value) || types.Identical(t, o.markers[0]) ||
		types.Identical(t, o.markers[1])
}

type typedIRAtomicInt64Plan struct {
	op string
	sig *types.Signature
}

// C lowers ordinary nonopaque bound methods using selectedReceiver and
// IRMethodRef even for immediate source calls. In particular an addressable
// Int64 field is implicitly addressed with the original Place, never loaded
// into an independent value. Accept that checked sampled pointer. The
// retained Func invokes the same storage when its arguments are ready.
// Method expressions, interface dynamic method roots, and unmodelled
// stock methods are not admitted by this direct concrete provider.
func (q *typedIRAtomicUint64Provider) checkInt64Ref(f *IRFunction, i IRInstr) (*typedIRAtomicInt64Plan, error) {
	o := q.int64Owner
	fn, _ := q.symbol(i.Symbol).(*types.Func)
	if o == nil || fn == nil || fn.Pkg() != q.stock || fn.Origin() != fn ||
		i.Op != IRMethodRef || i.Instance == 0 || i.Callee != 0 || i.Closure != 0 ||
		(i.Receiver != IRReceiverPointer && i.Receiver != IRReceiverConstraint) ||
		(i.Receiver == IRReceiverPointer && i.DeclaringReceiver != 0) || i.Spread || i.Ellipsis ||
		len(i.Places) != 0 ||
		len(i.Inputs) != 1 || len(i.Results) != 1 ||
		i.Type == 0 || int(i.Type) >= len(q.program.Types) {
		return nil, irUnsupported(i.Span, "typed sequential atomic: expected sampled canonical Int64 pointer method")
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), o.ptr) ||
		typedIRParamLen(sig.TypeParams()) != 0 || typedIRParamLen(sig.RecvTypeParams()) != 0 {
		return nil, irUnsupported(i.Span, "typed sequential atomic: different Int64 method receiver")
	}
	sel := types.NewMethodSet(o.ptr).Lookup(q.stock, fn.Name())
	if sel == nil || len(sel.Index()) != 1 || sel.Obj() != fn {
		return nil, irUnsupported(i.Span, "typed sequential atomic: different actual Int64 method identity")
	}
	p := &typedIRAtomicInt64Plan{op: fn.Name(), sig: typedIRSignatureWithoutReceiver(sig)}
	var params, results []types.Type
	switch p.op {
	case "Load":
		results = []types.Type{types.Typ[types.Int64]}
	case "Store":
		params = []types.Type{types.Typ[types.Int64]}
	case "Add":
		params = []types.Type{types.Typ[types.Int64]}
		results = []types.Type{types.Typ[types.Int64]}
	case "CompareAndSwap":
		params = []types.Type{types.Typ[types.Int64], types.Typ[types.Int64]}
		results = []types.Type{types.Typ[types.Bool]}
	default:
		return nil, irUnsupported(i.Span, "typed sequential atomic: unsupported Int64 method %s", fn.Name())
	}
	if !irStdSignature(p.sig, false, params, results) ||
		!typedIRStockBoundSignatureMatches(q.program.Types[i.Type].Go, p.sig) ||
		(i.Receiver == IRReceiverPointer && !q.valueMatches(f, i.Inputs[0], o.ptr)) {
		return nil, irUnsupported(i.Span, "typed sequential atomic: different checked Int64 callable types")
	}
	resultType, err := irInterfaceValueType(q.program, f, i.Results[0])
	if err != nil || !typedIRStockBoundSignatureMatches(resultType, p.sig) {
		return nil, irUnsupported(i.Span, "typed sequential atomic: different retained callable type")
	}
	if err := q.checkPromotedSampledRef(f, i, fn, o.ptr, p.sig); err != nil {
		return nil, err
	}
	return p, nil
}

// Keep the ordinary Rust record and the same Ptr's field projection. No
// native sidecar, Rust layout cast, separate allocation or atomic memory
// model is substituted. The current provider admits only the sequential
// typed route; valid stock Int64 usage must not copy its value after use.
func (q *typedIRAtomicUint64Provider) int64Instruction(e irRustEmitter, i IRInstr) (string, bool, error) {
	p, err := q.checkInt64Ref(e.fn, i)
	if err != nil {
		return "", true, err
	}
	recv, capture, callReceiver, err := q.atomicMethodReceiver(e, i)
	if err != nil {
		return "", true, err
	}
	ptr, ok := e.memoryShape(recv)
	if !ok || ptr.Kind != IRTypePointer || ptr.Elem == 0 || int(ptr.Elem) >= len(e.p.Types) ||
		!types.Identical(e.p.Types[ptr.Elem].Go, q.int64Owner.value) {
		return "", true, irUnsupported(i.Span, "typed sequential atomic: different actual pointer record")
	}
	shape, ok := e.memoryShape(ptr.Elem)
	if !ok || shape.Kind != IRTypeStruct || len(shape.Fields) != 3 ||
		shape.Fields[2].Name != q.int64Owner.field.Name() {
		return "", true, irUnsupported(i.Span, "typed sequential atomic: different typed record field projection")
	}
	fieldType, err := e.rustType(shape.Fields[2].Type)
	if err != nil {
		return "", true, err
	}
	receiverType, err := e.rustType(recv)
	if err != nil {
		return "", true, err
	}
	if fieldType != "i64" || receiverType != "crate::go_memory::Ptr<crate::go_memory_types::" + e.memoryRecordName(ptr.Elem) + ">" {
		return "", true, irUnsupported(i.Span, "typed sequential atomic: different ordinary Int64 carrier")
	}
	field := e.memoryFieldName(2, q.int64Owner.field.Name())
	a, r, err := e.interfaceMethodTypes(p.sig)
	if err != nil {
		return "", true, err
	}
	body := callReceiver + fmt.Sprintf("let slot = receiver.deref_place().field(2, |v| &v.%s, |v| &mut v.%s); ", field, field)
	switch p.op {
	case "Load":
		body += "slot.load()"
	case "Store":
		body += "slot.store(arguments.0); ()"
	case "Add":
		body += "let next = slot.load().wrapping_add(arguments.0); slot.store(next); next"
	case "CompareAndSwap":
		// Compare the actual signed i64 carrier and mutate the same
		// sampled slot only when expected equals its current value.
		body += "let matched = slot.load() == arguments.0; if matched { slot.store(arguments.1); } matched"
	default:
		return "", true, irUnsupported(i.Span, "typed sequential atomic: missing prepared Int64 operation")
	}
	expr := fmt.Sprintf("{ %scrate::go_callable::Func::<%s,%s>::new(move |arguments: %s| -> %s { %s }) }",
		capture, a, r, a, r, body)
	return e.value(i.Results[0]) + " = " + expr + ";\n", true, nil
}
