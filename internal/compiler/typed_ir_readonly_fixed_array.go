package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

// This is an input representation and sampling receipt, not a stable
// root/immutability proof, provider authorization, import/startup receipt,
// or authority to return a pointer. The selected source owner must
// independently establish the actual root, every observer/write/escape
// and the semantics of this operation before using a readonly view.
type typedIRReadOnlyFixedArrayABI struct {
	pointer, array, element IRTypeID
	length int64
	scalar string // the checked ordinary scalar carrier, never a pointer
}

func typedIRReadOnlyArrayRow(p *IRProgram, id IRTypeID, want types.Type) (IRType, bool) {
	if p == nil || id == 0 || int(id) >= len(p.Types) || want == nil {
		return IRType{}, false
	}
	row := p.Types[id]
	if row.ID != id || row.Go == nil || !types.Identical(row.Go, want) {
		return IRType{}, false
	}
	return row, true
}

// Named array and element TypeIDs remain distinct from their shapes.
// Alias identity is Go's types.Identical, never an equal Rust carrier
// string or a same-length array. Defined pointer types, zero-sized
// arrays and reference-bearing elements are outside this first ABI.
func typedIRReadOnlyArrayShape(p *IRProgram, id IRTypeID, want types.Type) (typedIRReadOnlyFixedArrayABI, bool) {
	bad := typedIRReadOnlyFixedArrayABI{}
	pointer, ok := typedIRReadOnlyArrayRow(p, id, want)
	if !ok || pointer.Kind != IRTypePointer {
		return bad, false
	}
	ptr, ok := types.Unalias(want).(*types.Pointer)
	if !ok {
		return bad, false
	}
	array, ok := typedIRReadOnlyArrayRow(p, pointer.Elem, ptr.Elem())
	if !ok {
		return bad, false
	}
	arr, ok := ptr.Elem().Underlying().(*types.Array)
	if !ok || arr.Len() <= 0 || (p.IntBits != 32 && p.IntBits != 64) ||
		p.IntBits == 32 && arr.Len() > 1<<31-1 {
		return bad, false
	}
	shape := array
	if array.Kind == IRTypeNamed {
		shape, ok = typedIRReadOnlyArrayRow(p, array.Underlying, arr)
	}
	if !ok || shape.Kind != IRTypeArray || shape.Len != arr.Len() {
		return bad, false
	}
	elem, ok := typedIRReadOnlyArrayRow(p, shape.Elem, arr.Elem())
	if !ok {
		return bad, false
	}
	basic, ok := arr.Elem().Underlying().(*types.Basic)
	if !ok {
		return bad, false
	}
	leaf := elem
	if elem.Kind == IRTypeNamed {
		leaf, ok = typedIRReadOnlyArrayRow(p, elem.Underlying, basic)
	}
	if !ok || leaf.Kind != IRTypeBasic || leaf.Basic != basic.Kind() {
		return bad, false
	}
	var scalar string
	switch basic.Kind() {
	case types.Bool:
		scalar = "bool"
	case types.Int8:
		scalar = "i8"
	case types.Int16:
		scalar = "i16"
	case types.Int32:
		scalar = "i32"
	case types.Int64:
		scalar = "i64"
	case types.Uint8:
		scalar = "u8"
	case types.Uint16:
		scalar = "u16"
	case types.Uint32:
		scalar = "u32"
	case types.Uint64:
		scalar = "u64"
	case types.Float32:
		scalar = "f32"
	case types.Float64:
		scalar = "f64"
	case types.Int:
		scalar = fmt.Sprintf("i%d", p.IntBits)
	case types.Uint:
		scalar = fmt.Sprintf("u%d", p.IntBits)
	default:
		return bad, false
	}
	return typedIRReadOnlyFixedArrayABI{
		pointer: id, array: pointer.Elem, element: shape.Elem,
		length: arr.Len(), scalar: scalar,
	}, true
}

type typedIRReadOnlyFixedArrayArg struct {
	bindings *typedIRInstanceBindings
	caller *IRFunction
	source *Package
	expression *ast.CallExpr
	origin *types.Func
	instance *typedIRInstance
	block IRBlockID
	index, ordinal int
	sample IRValueID
	producer typedIRStaticCallablePosition
	abi typedIRReadOnlyFixedArrayABI
	call, definition IRInstr
}

// Initial scope: an actual receiverless, nongeneric, nonvariadic direct
// external call (stock or separately selected canonical external source).
// The supplied origin is the real object of that separately authorized
// provider. This helper does not select a provider from a package/name,
// add a graph root or grant an operation. It independently rechecks the
// physical call and the already evaluated argument's exact typed sample.
func typedIRCheckedReadOnlyFixedArrayArg(b *typedIRInstanceBindings, f *IRFunction, block IRBlockID,
	index, ordinal int, origin *types.Func) (*typedIRReadOnlyFixedArrayArg, error) {
	fail := func() (*typedIRReadOnlyFixedArrayArg, error) {
		return nil, fmt.Errorf("unproved actual readonly fixed-array pointer input")
	}
	if b == nil || b.Program == nil || b.Graph == nil || f == nil ||
		b.Program.Function(f.Symbol) != f || f.Instance == 0 || f.ManualAdapter != 0 ||
		block == 0 || int(block) >= len(f.Blocks) || f.Blocks[block].ID != block ||
		index < 0 || index >= len(f.Blocks[block].Instrs) ||
		origin == nil || origin.Origin() != origin || origin.Pkg() == nil ||
		!origin.Pkg().Complete() || !origin.Exported() ||
		origin.Parent() != origin.Pkg().Scope() ||
		origin.Pkg().Scope().Lookup(origin.Name()) != origin {
		return fail()
	}
	p, g := b.Program, b.Graph
	i := f.Blocks[block].Instrs[index]
	sig, _ := origin.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() ||
		typedIRParamLen(sig.TypeParams()) != 0 || typedIRParamLen(sig.RecvTypeParams()) != 0 ||
		ordinal < 0 || ordinal >= sig.Params().Len() ||
		len(i.Inputs) != sig.Params().Len() ||
		len(i.Results) != 0 && len(i.Results) != sig.Results().Len() {
		return fail()
	}
	if p.Compiler == nil || p.Compiler.fs == nil || p.packageIDs[origin.Pkg()] != 0 ||
		g.packages[origin.Pkg()] != nil || i.Op != IRCall ||
		i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) || i.Instance == 0 ||
		i.Callee != 0 || i.Closure != 0 || i.Receiver != IRReceiverNone ||
		i.DeclaringReceiver != 0 || len(i.FieldPath) != 0 || len(i.Places) != 0 ||
		i.Spread || i.Ellipsis || i.BoundMask != 0 || len(i.CompositeKeys) != 0 ||
		i.Token != token.ILLEGAL || i.Constant != nil || i.Index != 0 ||
		i.Span.File == 0 || int(i.Span.File) >= len(p.Files) {
		return fail()
	}
	symbol := p.Symbols[i.Symbol]
	inst := g.Instance(i.Instance)
	if symbol.ID != i.Symbol || symbol.Object != origin || symbol.Kind != IRSymbolFunc ||
		!symbol.External || !symbol.Global || symbol.Package != 0 ||
		p.symbolIDs[origin] != i.Symbol || p.Function(i.Symbol) != nil ||
		inst == nil || inst.ID != i.Instance || inst.Origin != origin || !inst.External ||
		inst.InitOwner || inst.Package != nil || inst.Decl != nil || inst.Manual != nil ||
		len(inst.Args) != 0 || inst.Signature == nil || inst.Signature.Recv() != nil ||
		!types.Identical(inst.Signature, sig) || b.functions[inst.ID] != i.Symbol ||
		symbol.Type != i.Type {
		return fail()
	}
	actual, ok := g.concreteOrigin(origin, nil)
	if !ok || actual != inst.ID || i.Type == 0 || int(i.Type) >= len(p.Types) {
		return fail()
	}
	sigRow := p.Types[i.Type]
	if sigRow.Go == nil {
		return fail()
	}
	normalized := typedIRSignatureWithoutReceiver(sigRow.Go.Underlying())
	if sigRow.ID != i.Type || sigRow.Kind != IRTypeSignature || sigRow.Variadic ||
		normalized == nil || !types.Identical(normalized, sig) ||
		len(sigRow.Params) != sig.Params().Len() || len(sigRow.Results) != sig.Results().Len() {
		return fail()
	}
	for _, group := range []struct {
		ids []IRTypeID
		tuple *types.Tuple
	}{{sigRow.Params, sig.Params()}, {sigRow.Results, sig.Results()}} {
		for j, tid := range group.ids {
			if _, ok := typedIRReadOnlyArrayRow(p, tid, group.tuple.At(j).Type()); !ok {
				return fail()
			}
		}
	}

	file := p.Files[i.Span.File]
	if file.ID != i.Span.File || file.Package != f.Package || file.AST == nil ||
		file.Source == nil || p.fileIDs[file.AST] != i.Span.File {
		return fail()
	}
	var expression *ast.CallExpr
	count := 0
	ast.Inspect(file.AST, func(n ast.Node) bool {
		x, ok := n.(*ast.CallExpr)
		if ok && p.SpanNode(x) == i.Span {
			source, _ := typedIRMethodSiteSourceOwner(b, f, x)
			if source != nil {
				expression = x
				count++
			}
		}
		return true
	})
	if count != 1 || expression == nil || expression.Ellipsis.IsValid() {
		return fail()
	}
	source, parent := typedIRMethodSiteSourceOwner(b, f, expression)
	if source == nil || source.Info == nil || source.Type == nil || parent == nil ||
		source.Type == origin.Pkg() || p.SourcePackage(f.Package) != source {
		return fail()
	}
	imports := 0
	for _, dep := range source.Type.Imports() {
		if dep == origin.Pkg() {
			imports++
		}
	}
	if imports != 1 {
		return fail()
	}
	var use *ast.Ident
	switch x := ast.Unparen(expression.Fun).(type) {
	case *ast.Ident:
		use = x
	case *ast.SelectorExpr:
		qualifier, _ := ast.Unparen(x.X).(*ast.Ident)
		if qualifier == nil || source.Info.Selections[x] != nil {
			return fail()
		}
		pkg, _ := source.Info.Uses[qualifier].(*types.PkgName)
		if pkg == nil || pkg.Imported() != origin.Pkg() {
			return fail()
		}
		use = x.Sel
	default:
		return fail()
	}
	if use == nil || source.Info.Uses[use] != origin {
		return fail()
	}
	if _, generic := source.Info.Instances[use]; generic {
		return fail()
	}
	ref, ok := g.Resolve(f.Instance, expression.Fun)
	if !ok || ref.Kind != typedIRDirectFunction || ref.Origin != origin ||
		ref.Instance != inst.ID || ref.Closure != 0 || ref.Selection != nil ||
		ref.ReceiverMode != typedIRNoReceiver || ref.ReceiverBase != nil ||
		ref.ReceiverType != nil || ref.DeclaredReceiver != nil || len(ref.ReceiverPath) != 0 ||
		ref.Indirect || ref.DynamicInterface || ref.Signature == nil ||
		!types.Identical(ref.Signature, sig) {
		return fail()
	}

	positions := map[IRValueID]typedIRStaticCallablePosition{}
	definitions := map[IRValueID]int{}
	calls := 0
	for j := 1; j < len(f.Blocks); j++ {
		body := f.Blocks[j]
		if body.ID != IRBlockID(j) {
			return fail()
		}
		for k, op := range body.Instrs {
			if op.Op == IRCall && reflect.DeepEqual(op, i) {
				calls++
			}
			for _, id := range op.Results {
				definitions[id]++
				positions[id] = typedIRStaticCallablePosition{body.ID, k}
			}
		}
	}
	if calls != 1 {
		return fail()
	}
	callPos := typedIRStaticCallablePosition{block, index}
	for j, id := range i.Inputs {
		if id == 0 || int(id) >= len(f.Values) || f.Values[id].ID != id ||
			f.Values[id].Type != sigRow.Params[j] || definitions[id] != 1 ||
			!typedIRStaticCallableDominates(f, positions[id], callPos) {
			return fail()
		}
	}
	for j, id := range i.Results {
		if id == 0 || int(id) >= len(f.Values) || f.Values[id].ID != id ||
			f.Values[id].Type != sigRow.Results[j] || f.Values[id].Span != i.Span ||
			definitions[id] != 1 || positions[id] != callPos {
			return fail()
		}
	}
	sample := i.Inputs[ordinal]
	abi, ok := typedIRReadOnlyArrayShape(p, sigRow.Params[ordinal], sig.Params().At(ordinal).Type())
	if !ok {
		return fail()
	}
	pos := positions[sample]
	return &typedIRReadOnlyFixedArrayArg{
		bindings: b, caller: f, source: source, expression: expression,
		origin: origin, instance: inst, block: block, index: index, ordinal: ordinal,
		sample: sample, producer: pos, abi: abi,
		call: typedIRMethodSiteCloneInstruction(i),
		definition: typedIRMethodSiteCloneInstruction(f.Blocks[pos.block].Instrs[pos.index]),
	}, nil
}

func (a *typedIRReadOnlyFixedArrayArg) same(b *typedIRReadOnlyFixedArrayArg) bool {
	return a != nil && b != nil && a.bindings == b.bindings && a.caller == b.caller &&
		a.source == b.source && a.expression == b.expression && a.origin == b.origin &&
		a.instance == b.instance && a.block == b.block && a.index == b.index &&
		a.ordinal == b.ordinal && a.sample == b.sample && a.producer == b.producer &&
		a.abi == b.abi && reflect.DeepEqual(a.call, b.call) &&
		reflect.DeepEqual(a.definition, b.definition)
}

// Only the compiler's existing sampled value carrier is rendered.
// The caller wraps it in go_readonly_fixed_array::with_readonly_fixed_array
// after separately proving root identity, the source operation and all
// nonmutating/escape/observer restrictions. No Go expression is replayed.
func (a *typedIRReadOnlyFixedArrayArg) rustBorrow(e irRustEmitter) (string, error) {
	if a == nil || a.bindings == nil || e.p != a.bindings.Program || e.fn != a.caller {
		return "", fmt.Errorf("readonly fixed-array input belongs to a different emitter")
	}
	fresh, err := typedIRCheckedReadOnlyFixedArrayArg(a.bindings, a.caller, a.block, a.index, a.ordinal, a.origin)
	if err != nil || !a.same(fresh) {
		return "", fmt.Errorf("readonly fixed-array input changed before emission")
	}
	element, err := e.rustType(a.abi.element)
	if err != nil || element != a.abi.scalar {
		return "", fmt.Errorf("readonly fixed-array scalar carrier changed")
	}
	array, err := e.rustType(a.abi.array)
	if err != nil || array != fmt.Sprintf("crate::go_memory::Array<%s, %d>", element, a.abi.length) {
		return "", fmt.Errorf("readonly fixed-array carrier changed")
	}
	pointer, err := e.rustType(a.abi.pointer)
	if err != nil || pointer != fmt.Sprintf("crate::go_memory::Ptr<%s>", array) {
		return "", fmt.Errorf("readonly fixed-array pointer carrier changed")
	}
	return "&" + e.value(a.sample), nil
}
