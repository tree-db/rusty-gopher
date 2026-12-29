package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"path/filepath"
	"reflect"
)

type typedIRStringJoinSource struct {
	origin *types.Func
	asset  [32]byte
}

func typedIRStringJoinSignature(fn *types.Func) bool {
	if fn == nil || fn.Name() != "Join" || fn.Pkg() == nil || fn.Pkg().Path() != "strings" ||
		fn.Origin() != fn || fn.Pkg().Scope().Lookup("Join") != fn {
		return false
	}
	sig, ok := fn.Type().(*types.Signature)
	str := types.Typ[types.String]
	return ok && sig.Recv() == nil && typedIRParamLen(sig.TypeParams()) == 0 &&
		typedIRParamLen(sig.RecvTypeParams()) == 0 &&
		irStdSignature(sig, false, []types.Type{types.NewSlice(str), str}, []types.Type{str})
}

func authenticateTypedIRStringJoinSource(p *IRProgram, origin *types.Func, actual, checked *types.Package,
	info *types.Info, files []*ast.File, root string) (typedIRStringJoinSource, error) {
	fail := func(reason string) (typedIRStringJoinSource, error) {
		return typedIRStringJoinSource{}, fmt.Errorf("stock strings.Join source: %s", reason)
	}
	selected, _ := checked.Scope().Lookup("Join").(*types.Func)
	if !typedIRStringJoinSignature(origin) || origin.Pkg() != actual || !typedIRStringJoinSignature(selected) ||
		!types.Identical(origin.Type(), selected.Type()) || !typedIRStringReplaceClosure(p.StockProfile, root) {
		return fail("different canonical declaration or complete selected dependency closure")
	}
	// The strings owner pins strings.go and builder.go, and the byte
	// search proof pins bytealg. Authenticate the selected files behind
	// Builder's no-escape and allocation links as well.
	for _, pin := range []struct{ path, name, file, digest string }{
		{"internal/abi", "abi", "escape.go", "494d85e5231a20cd88b56fbcf02028e927a56e62c8d4f7212c08156bbed58457"},
		{"runtime", "runtime", "slice.go", "90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0"},
	} {
		meta, err := typedIRPrivateInitActualStockMetadata(p.StockProfile, pin.path, pin.name)
		dir := filepath.Join(root, "src", filepath.FromSlash(pin.path))
		if err != nil {
			return fail(err.Error())
		}
		compiled, err := typedIRStockInventoryNames(dir, p.StockProfile.compiledGoFiles[pin.path], true)
		if err != nil || !typedIRProcessExitContainsOnce(meta.GoFiles, pin.file) ||
			!typedIRProcessExitContainsOnce(compiled, pin.file) {
			return fail("missing actual selected Builder dependency: " + pin.path + "/" + pin.file)
		}
		if _, err := typedIRPrivateInitReadPinned(dir, pin.file, pin.digest); err != nil {
			return fail(err.Error())
		}
	}

	builder, ok := checked.Scope().Lookup("Builder").(*types.TypeName)
	limit, limitOK := checked.Scope().Lookup("maxInt").(*types.Const)
	if !ok || !limitOK || !types.Identical(limit.Type(), types.Typ[types.Int]) ||
		limit.Val().ExactString() != "9223372036854775807" {
		return fail("different checked Builder or Go integer limit")
	}
	methods := types.NewMethodSet(types.NewPointer(builder.Type()))
	calls := map[types.Object]int{types.Universe.Lookup("len"): 8, types.Universe.Lookup("panic"): 2}
	for _, row := range []struct {
		name string
		n    int
	}{{"Grow", 1}, {"WriteString", 3}, {"String", 1}} {
		method := methods.Lookup(checked, row.name)
		if method == nil || method.Obj().Pkg() != checked || len(method.Index()) != 1 {
			return fail("missing checked Builder." + row.name)
		}
		calls[method.Obj()] = row.n
	}
	var body *ast.BlockStmt
	bodies := 0
	for _, file := range files {
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if ok && info.Defs[fn.Name] == selected {
				body = fn.Body
				bodies++
			}
		}
	}
	if bodies != 1 || body == nil || !typedIRStringJoinCalls(info, body, calls) {
		return fail("different checked Join length or Builder call roster")
	}
	return typedIRStringJoinSource{origin: origin, asset: typedIRStringJoinAsset()}, nil
}

func typedIRStringJoinCalls(info *types.Info, body *ast.BlockStmt, calls map[types.Object]int) bool {
	valid := true
	ast.Inspect(body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			valid = false
		case *ast.CallExpr:
			var obj types.Object
			switch target := ast.Unparen(x.Fun).(type) {
			case *ast.Ident:
				obj = info.Uses[target]
			case *ast.SelectorExpr:
				if sel := info.Selections[target]; sel != nil && sel.Kind() == types.MethodVal {
					obj = sel.Obj()
				}
			}
			if x.Ellipsis.IsValid() || calls[obj] <= 0 {
				valid = false
				return false
			}
			calls[obj]--
		}
		return valid
	})
	for _, n := range calls {
		if n != 0 {
			return false
		}
	}
	return valid
}

func typedIRStringJoinSliceExpression(info *types.Info, expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	if id, ok := expr.(*ast.Ident); ok && info.Uses[id] == types.Universe.Lookup("nil") {
		return true
	}
	t := info.TypeOf(expr)
	return t != nil && types.Identical(t, types.NewSlice(types.Typ[types.String]))
}

func (s *typedIRStringIndexProvider) checkJoinArguments(site *typedIRCheckedExternalFunctionSite) error {
	op, call := site.instruction, site.expression
	if site.origin != s.join || !typedIRStringJoinSignature(site.origin) ||
		len(call.Args) != 2 || len(op.Inputs) != 2 ||
		!types.Identical(site.source.Info.TypeOf(call), types.Typ[types.String]) {
		return irUnsupported(op.Span, "different checked strings.Join call")
	}
	frame := typedIRStockScalarProducerFrame(s.program, site.caller, nil)
	at := typedIRFormatFloatPoint{block: site.block, row: site.index}
	budget, last := 256, -1
	if !s.checkJoinSlice(site.caller, frame, at, call.Args[0], op.Inputs[0], 0, &budget, &last) ||
		!s.checkStringOperand(site.caller, frame, op, at, call.Args[1], op.Inputs[1],
			types.Typ[types.String], 0, &budget, &last) {
		return irUnsupported(op.Span, "different checked strings.Join sampled argument source/order")
	}
	return nil
}

// Rejoin exactly the evaluated slice descriptor, never a fresh read of the
// source variable at invocation. A later separator may mutate its backing
// even when rebinding that variable would no longer select the same slice.
func (s *typedIRStringIndexProvider) checkJoinSlice(f *IRFunction, frame *typedIRFormatFloatFrame,
	at typedIRFormatFloatPoint, expr ast.Expr, value IRValueID, depth int, budget, last *int) bool {
	if depth > 32 || *budget <= 0 {
		return false
	}
	(*budget)--
	expr = ast.Unparen(expr)
	p := s.program
	source := p.SourcePackage(f.Package)
	op, point, ok := frame.producer(f, value, at)
	want := types.NewSlice(types.Typ[types.String])
	actual, err := irInterfaceValueType(p, f, value)
	if source == nil || source.Info == nil || !ok || err != nil || !types.Identical(actual, want) ||
		!typedIRStringJoinSliceExpression(source.Info, expr) ||
		op.Span != p.SpanNode(expr) || op.Span != f.Values[value].Span || op.Type != f.Values[value].Type {
		return false
	}
	shape := IRInstr{Results: []IRValueID{value}, Type: op.Type, Span: op.Span}
	switch x := expr.(type) {
	case *ast.Ident:
		if source.Info.Uses[x] == types.Universe.Lookup("nil") {
			shape.Op = IRZero
		} else {
			obj, ok := source.Info.Uses[x].(*types.Var)
			if !ok || !s.joinSliceLoad(f, source, obj, op) {
				return false
			}
			shape.Op, shape.Places = IRLoad, op.Places
		}
	case *ast.SliceExpr:
		if len(op.Places) != 0 || len(op.Inputs) == 0 ||
			!s.checkJoinSlice(f, frame, point, x.X, op.Inputs[0], depth+1, budget, last) {
			return false
		}
		n := 1
		for i, bound := range []ast.Expr{x.Low, x.High, x.Max} {
			if bound == nil {
				continue
			}
			shape.BoundMask |= 1 << i
			if n >= len(op.Inputs) || !s.checkJoinBound(f, frame, op, point, bound, op.Inputs[n], depth+1, budget, last) {
				return false
			}
			n++
		}
		if n != len(op.Inputs) || x.Slice3 != (shape.BoundMask&4 != 0) {
			return false
		}
		shape.Op, shape.Inputs = IRSliceView, op.Inputs
	case *ast.CompositeLit:
		if len(op.Inputs) != len(x.Elts) {
			return false
		}
		next := 0
		for j, elem := range x.Elts {
			index := next
			if keyed, ok := elem.(*ast.KeyValueExpr); ok {
				key := source.Info.Types[ast.Unparen(keyed.Key)].Value
				if key == nil || key.Kind() != constant.Int {
					return false
				}
				n, exact := constant.Int64Val(key)
				if !exact || n < 0 || n == int64(^uint64(0)>>1) {
					return false
				}
				index, elem = int(n), keyed.Value
			}
			if !s.checkStringOperand(f, frame, op, point, elem, op.Inputs[j], types.Typ[types.String], depth+1, budget, last) {
				return false
			}
			shape.CompositeKeys = append(shape.CompositeKeys, []int{index})
			next = index + 1
			shape.Index = max(shape.Index, next)
		}
		shape.Op, shape.Inputs = IRComposite, op.Inputs
	default:
		return false
	}
	if point.row <= *last || !reflect.DeepEqual(op, shape) {
		return false
	}
	*last = point.row
	return true
}

func (s *typedIRStringIndexProvider) joinSliceLoad(f *IRFunction, source *Package, obj *types.Var, op IRInstr) bool {
	if obj.Pkg() != source.Type || len(op.Places) != 1 {
		return false
	}
	p := s.program
	slot := s.bindings.locals[f.Instance][obj]
	global := obj.Parent() == obj.Pkg().Scope()
	if global {
		slot = p.symbolIDs[obj]
	}
	if slot == 0 || int(slot) >= len(p.Symbols) {
		return false
	}
	symbol := p.Symbols[slot]
	id := op.Places[0]
	if id == 0 || int(id) >= len(f.Places) || symbol.ID != slot || symbol.Object != obj ||
		symbol.Kind != IRSymbolVar || symbol.Package != f.Package || symbol.External ||
		symbol.Global != global || symbol.Type != op.Type {
		return false
	}
	return reflect.DeepEqual(f.Places[id], IRPlace{
		ID: id, Kind: IRPlaceSymbol, Symbol: slot, Type: op.Type, Span: op.Span,
	})
}

func (s *typedIRStringIndexProvider) checkJoinBound(f *IRFunction, frame *typedIRFormatFloatFrame,
	op IRInstr, at typedIRFormatFloatPoint, expr ast.Expr, value IRValueID, depth int, budget, last *int) bool {
	want, err := irInterfaceValueType(s.program, f, value)
	if err != nil {
		return false
	}
	if basic, ok := want.(*types.Basic); !ok || basic.Info()&types.IsInteger == 0 {
		return false
	}
	_, sample, ok := typedIRStockSampledScalarArgument(s.program, f, frame, op, at, expr, value, want, false)
	return ok && typedIRStockSampledScalarDynamicArgument(s.program, s.bindings, f, frame, at, sample, expr,
		value, want, depth, budget, last)
}

// The Go 1.26.3 check is deliberately >= for the separator product and
// > for each addition. Keep the checks before allocation and before
// copying any bytes, with the target Go int limit.
const typedIRStringJoinInitialSize = `|count: usize, sep: usize| -> Option<usize> {
    let gaps = count.saturating_sub(1);
    if gaps != 0 && sep != 0 && sep >= (i64::MAX as usize) / gaps { return None; }
    Some(sep * gaps)
}`

const typedIRStringJoinAddSize = `|len: usize, elem: usize| -> Option<usize> {
    if elem > (i64::MAX as usize) - len { None } else { Some(len + elem) }
}`

const typedIRStringJoinBody = `match __rg_elems.len() {
    0 => Vec::new(),
    1 => {
        let mut __rg_out = Vec::new();
        __rg_elems.visit(|__rg_elem| __rg_out.clone_from(__rg_elem));
        __rg_out
    },
    __rg_count => {
        let __rg_fail = || {
            crate::typed_ir_runtime::write_bytes(b"panic: strings: Join output length overflow\n");
            std::process::exit(2);
        };
        let mut __rg_len = (` + typedIRStringJoinInitialSize + `)(__rg_count as usize, __rg_sep.len())
            .unwrap_or_else(__rg_fail);
        let __rg_add = ` + typedIRStringJoinAddSize + `;
        __rg_elems.visit(|__rg_elem| {
            __rg_len = __rg_add(__rg_len, __rg_elem.len()).unwrap_or_else(__rg_fail);
        });
        let mut __rg_out = Vec::with_capacity(__rg_len);
        let mut __rg_first = true;
        __rg_elems.visit(|__rg_elem| {
            if !__rg_first { __rg_out.extend_from_slice(__rg_sep); }
            __rg_first = false;
            __rg_out.extend_from_slice(__rg_elem);
        });
        __rg_out
    }
}`

func typedIRStringJoinAsset() [32]byte {
	h := sha256.New()
	h.Write([]byte(typedIRStringJoinBody))
	h.Write([]byte(genericMemoryRuntime))
	var digest [32]byte
	copy(digest[:], h.Sum(nil))
	return digest
}

func typedIRStringJoinInstruction(e irRustEmitter, op IRInstr) (string, bool, error) {
	if len(op.Inputs) != 2 || len(op.Results) > 1 {
		return "", true, irUnsupported(op.Span, "different actual strings.Join arity")
	}
	for j, v := range op.Inputs {
		t, err := e.valueType(v)
		if err != nil {
			return "", true, err
		}
		rust, err := e.rustType(t)
		if err != nil {
			return "", true, err
		}
		want := "Vec<u8>"
		if j == 0 {
			want = "crate::go_memory::Slice<Vec<u8>>"
		}
		if rust != want {
			return "", true, irUnsupported(op.Span, "different actual strings.Join argument carrier")
		}
	}
	expr := fmt.Sprintf("{ let __rg_elems = &(%s); let __rg_sep = &(%s); %s }",
		e.value(op.Inputs[0]), e.value(op.Inputs[1]), typedIRStringJoinBody)
	if len(op.Results) == 0 {
		return "let _ = " + expr + ";\n", true, nil
	}
	t, err := e.valueType(op.Results[0])
	if err != nil {
		return "", true, err
	}
	rust, err := e.rustType(t)
	if err != nil {
		return "", true, err
	}
	if rust != "Vec<u8>" {
		return "", true, irUnsupported(op.Span, "different actual strings.Join result carrier")
	}
	return e.value(op.Results[0]) + " = " + expr + ";\n", true, nil
}
