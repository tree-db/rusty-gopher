package compiler

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"slices"
	"strings"
)

//go:embed runtime/go_native_string_trimspace.rs
var typedIRStringTrimSpaceRust string

type typedIRStringTrimSpaceSource struct {
	origin                        *types.Func
	strings, unicode, utf8        typedIRStockInventoryReceipt
	decoder                       typedIRUTF8SDKSnapshot
	predicate                     string
	asset, runeAsset, bodyReceipt [32]byte
}

func typedIRStringTrimSpaceSignature(fn *types.Func) bool {
	if fn == nil || fn.Origin() != fn || fn.Name() != "TrimSpace" || fn.Pkg() == nil ||
		fn.Pkg().Path() != "strings" || fn.Pkg().Scope().Lookup("TrimSpace") != fn {
		return false
	}
	sig, ok := fn.Type().(*types.Signature)
	str := types.Typ[types.String]
	return ok && sig.Recv() == nil && typedIRParamLen(sig.TypeParams()) == 0 &&
		typedIRParamLen(sig.RecvTypeParams()) == 0 && irStdSignature(sig, false, []types.Type{str}, []types.Type{str})
}

// The ordinary strings owner already proves the selected source and its
// private initializer, along with the existing one-package startup boundary.
// Rejoin TrimSpace's exact delegates and the two selected no-import table
// owners without authorizing their identities as callable local imports.
func authenticateTypedIRStringTrimSpaceSource(p *IRProgram, origin *types.Func, actual, checked *types.Package,
	fs *token.FileSet, files []*ast.File, info *types.Info, unicode, utf8 *types.Package, root string) (typedIRStringTrimSpaceSource, error) {
	var out typedIRStringTrimSpaceSource
	profile := p.StockProfile
	fail := func(reason string) (typedIRStringTrimSpaceSource, error) {
		return typedIRStringTrimSpaceSource{}, fmt.Errorf("stock strings.TrimSpace source: %s", reason)
	}
	selected, _ := checked.Scope().Lookup("TrimSpace").(*types.Func)
	if !typedIRStringTrimSpaceSignature(origin) || origin.Pkg() != actual || !typedIRStringTrimSpaceSignature(selected) ||
		!types.Identical(origin.Type(), selected.Type()) || !typedIRStringReplaceClosure(profile, root) {
		return fail("different canonical declaration or complete selected dependency closure")
	}
	if unicode == nil || unicode.Path() != "unicode" || utf8 == nil || utf8.Path() != typedIRUTF8Path {
		return fail("different selected Unicode dependency owners")
	}
	if err := typedIRUnicodeClients(p, unicode); err != nil {
		return out, err
	}
	strSpec := typedIRStockInventorySpec{path: "strings", name: "strings", sources: typedIRStringIndexPins()}
	for name := range strSpec.sources {
		strSpec.selected = append(strSpec.selected, name)
	}
	slices.Sort(strSpec.selected)
	strReceipt, err := authenticateTypedIRStockInventory(profile, strSpec)
	if err != nil {
		return out, err
	}
	decoder, utfReceipt, err := typedIRReadUTF8Profile(profile)
	if err != nil {
		return out, err
	}
	if strReceipt.root != root || utfReceipt.root != root {
		return fail("different actual selected SDK source root")
	}
	strSource := &typedIRCheckedStockStartupSource{
		node:  &typedIRStockStartupSourceNode{owner: actual, spec: strSpec, inventory: strReceipt},
		owner: actual, checked: checked, fs: fs, files: files, info: info,
	}
	// Use source-node checks only for the two no-import dependencies.
	// This graph supplies no startup or import authority.
	g := &typedIRStockDependencyGraph{program: p, profile: profile,
		owners: map[string]*types.Package{"unicode": unicode, typedIRUTF8Path: utf8},
		nodes:  map[string]*typedIRStockStartupSourceNode{},
	}
	utfSpec := typedIRStockInventorySpec{path: typedIRUTF8Path, name: "utf8", selected: []string{"utf8.go"},
		sources: map[string]string{"utf8.go": typedIRUTF8SDKSource}}
	for _, spec := range []typedIRStockInventorySpec{unicodeSpaceInventory(), utfSpec} {
		if meta := profile.packages[spec.path]; len(meta.Imports)+len(meta.ImportMap) != 0 {
			return fail("different selected Unicode or UTF-8 dependency imports")
		}
		owner := g.owners[spec.path]
		if !owner.Complete() || len(owner.Imports()) != 0 {
			return fail("different checked Unicode or UTF-8 dependency imports")
		}
		node, err := g.sourceNode(owner, spec)
		if err != nil {
			return out, err
		}
		if node.inventory.root != root || len(node.imports)+len(node.blockers) != 0 {
			return fail("different selected Unicode or UTF-8 private startup")
		}
		for _, site := range node.local {
			if site.kind != "variable" {
				return fail("different selected Unicode or UTF-8 initialization")
			}
		}
		g.nodes[spec.path] = node
	}
	if !utfReceipt.same(g.nodes[typedIRUTF8Path].inventory) {
		return fail("different selected UTF-8 initialization receipt")
	}
	u, err := checkTypedIRStockStartupSource(g, unicode)
	if err != nil {
		return out, err
	}
	utf, err := checkTypedIRStockStartupSource(g, utf8)
	if err != nil {
		return out, err
	}
	proof, err := typedIRSelectedTrimSpaceSource(strSource, u, utf, strSource.declaration(selected))
	if err != nil {
		return out, err
	}
	predicate, err := typedIRUnicodeSpacePredicate(proof.spaces)
	if err != nil {
		return out, err
	}
	return typedIRStringTrimSpaceSource{origin: origin, strings: *strReceipt, unicode: *u.node.inventory,
		utf8: *utfReceipt, decoder: decoder, predicate: predicate,
		asset:       sha256.Sum256([]byte(predicate + typedIRStringTrimSpaceRust)),
		runeAsset:   sha256.Sum256([]byte(genericStringRangeRuntime())),
		bodyReceipt: sha256.Sum256(fmt.Appendf(nil, "%#v", proof.pins)),
	}, nil
}

// Prove the exact selected ASCII, Unicode and malformed UTF-8 paths.
// Callers must independently authenticate their source and startup
// inventories. This proof supplies neither import nor callable authority.
func typedIRSelectedTrimSpaceSource(source, u, utf *typedIRCheckedStockStartupSource, decl *ast.FuncDecl) (typedIRByteLexicalSourceProof, error) {
	var proof typedIRByteLexicalSourceProof
	fail := func(name string) (typedIRByteLexicalSourceProof, error) {
		return typedIRByteLexicalSourceProof{}, fmt.Errorf("unproved actual selected TrimSpace source: %s", name)
	}
	if source == nil || u == nil || utf == nil || decl == nil {
		return fail("missing checked decoder or declaration")
	}
	known := map[string]typedIRByteLexicalSourcePin{}
	for _, pin := range typedIRByteLexicalKnownPins() {
		known[pin.pkg+"\x00"+pin.name] = pin
	}
	pinSet := func(s *typedIRCheckedStockStartupSource, names ...string) (map[string]ast.Node, error) {
		nodes := map[string]ast.Node{}
		for _, name := range names {
			pin := known[s.owner.Path()+"\x00"+name]
			if pin.name == "" {
				return nil, fmt.Errorf("missing actual lexical region: %s", name)
			}
			node, _, err := typedIRByteLexicalSourceMember(s, name, pin.start)
			if err != nil {
				return nil, err
			}
			if err = typedIRByteLexicalCheckRegion(s, node, pin); err != nil {
				return nil, err
			}
			proof.pins = append(proof.pins, pin)
			nodes[name] = node
		}
		return nodes, nil
	}
	trim, err := pinSet(source, "TrimSpace")
	if err != nil {
		return proof, err
	}
	if trim["TrimSpace"] != decl {
		return fail("canonical public declaration")
	}
	str, truth, integer, byteType, runeType := types.Typ[types.String], types.Typ[types.Bool], types.Typ[types.Int], types.Typ[types.Uint8], types.Typ[types.Int32]
	sn, err := pinSet(source, "asciiSpace", "TrimFunc", "TrimLeftFunc", "TrimRightFunc", "indexFunc", "lastIndexFunc")
	if err != nil {
		return proof, err
	}
	un, err := pinSet(u, "IsSpace", "MaxLatin1", "linearMax", "is16", "is32", "isExcludingLatin", "_White_Space", "White_Space")
	if err != nil {
		return proof, err
	}
	fn, _, err := typedIRByteLexicalFunc(u, "IsSpace", []types.Type{runeType}, []types.Type{truth})
	if err != nil {
		return proof, err
	}
	if un["IsSpace"] != fn {
		return fail("Unicode IsSpace declaration")
	}
	tn, err := pinSet(utf, "RuneError", "RuneSelf", "UTFMax", "xx", "as", "s1", "s2", "s3", "s4", "s5", "s6", "s7", "first", "acceptRanges", "DecodeRuneInString", "DecodeLastRuneInString")
	if err != nil {
		return proof, err
	}
	decode, decodeFn, err := typedIRByteLexicalFunc(utf, "DecodeRuneInString", []types.Type{str}, []types.Type{runeType, integer})
	if err != nil {
		return proof, err
	}
	last, lastFn, err := typedIRByteLexicalFunc(utf, "DecodeLastRuneInString", []types.Type{str}, []types.Type{runeType, integer})
	if err != nil {
		return proof, err
	}
	slow, slowFn, err := typedIRByteLexicalFunc(utf, "decodeRuneInStringSlow", []types.Type{str}, []types.Type{runeType, integer})
	if err != nil {
		return proof, err
	}
	start, startFn, err := typedIRByteLexicalFunc(utf, "RuneStart", []types.Type{byteType}, []types.Type{truth})
	if err != nil {
		return proof, err
	}
	acceptNode, acceptObj, err := typedIRByteLexicalSourceMember(utf, "acceptRange", -1)
	if err != nil {
		return proof, err
	}
	acceptType, _ := acceptObj.(*types.TypeName)
	if acceptType == nil || acceptType.IsAlias() {
		return fail("UTF-8 accept range type")
	}
	shape, _ := acceptType.Type().Underlying().(*types.Struct)
	if shape == nil || shape.NumFields() != 2 {
		return fail("UTF-8 accept range shape")
	}
	for j, name := range []string{"lo", "hi"} {
		if shape.Field(j).Name() != name || !types.Identical(shape.Field(j).Type(), byteType) {
			return fail("UTF-8 accept range field")
		}
	}
	acceptVar, _ := utf.checked.Scope().Lookup("acceptRanges").(*types.Var)
	if acceptVar == nil {
		return fail("UTF-8 accept range table")
	}
	acceptArray, _ := acceptVar.Type().Underlying().(*types.Array)
	if acceptArray == nil || !types.Identical(acceptArray.Elem(), acceptType.Type()) || acceptArray.Len() != 16 {
		return fail("UTF-8 accept range table type")
	}
	canonicalSpace, _ := u.owner.Scope().Lookup("IsSpace").(*types.Func)
	canonicalDecode, _ := utf.owner.Scope().Lookup("DecodeRuneInString").(*types.Func)
	canonicalLast, _ := utf.owner.Scope().Lookup("DecodeLastRuneInString").(*types.Func)
	failed := []string{}
	check := func(name string, ok bool) {
		if !ok {
			failed = append(failed, name)
		}
	}
	check("decode-source-regions", tn["DecodeRuneInString"] == decode && tn["DecodeLastRuneInString"] == last)
	check("unicode-is-space-abi", canonicalSpace != nil && types.Identical(canonicalSpace.Type(), u.checked.Scope().Lookup("IsSpace").Type()))
	check("utf8-forward-abi", canonicalDecode != nil && types.Identical(canonicalDecode.Type(), decodeFn.Type()))
	check("utf8-backward-abi", canonicalLast != nil && types.Identical(canonicalLast.Type(), lastFn.Type()))
	check("utf8-rune-error", typedIRByteLexicalConst(utf, "RuneError", 0xfffd))
	check("utf8-rune-self", typedIRByteLexicalConst(utf, "RuneSelf", 128))
	check("utf8-max", typedIRByteLexicalConst(utf, "UTFMax", 4))
	check("trim-space-source-observers", typedIRByteLexicalUses(source, decl.Body, canonicalSpace, utf.owner.Scope().Lookup("RuneSelf"),
		source.checked.Scope().Lookup("asciiSpace"), source.checked.Scope().Lookup("TrimFunc"), source.checked.Scope().Lookup("TrimRightFunc")))
	check("trim-func-delegates", typedIRByteLexicalUses(source, sn["TrimFunc"], source.checked.Scope().Lookup("TrimLeftFunc"), source.checked.Scope().Lookup("TrimRightFunc")))
	check("trim-left-delegate", typedIRByteLexicalUses(source, sn["TrimLeftFunc"], source.checked.Scope().Lookup("indexFunc")))
	check("trim-right-delegates", typedIRByteLexicalUses(source, sn["TrimRightFunc"], source.checked.Scope().Lookup("lastIndexFunc"), canonicalDecode))
	check("last-index-delegate", typedIRByteLexicalUses(source, sn["lastIndexFunc"], canonicalLast))
	check("unicode-space-delegate", typedIRByteLexicalUses(u, un["IsSpace"], u.checked.Scope().Lookup("isExcludingLatin")))
	check("unicode-range-delegates", typedIRByteLexicalUses(u, un["isExcludingLatin"], u.checked.Scope().Lookup("is16"), u.checked.Scope().Lookup("is32")))
	check("utf8-forward-slow-delegate", typedIRByteLexicalUses(utf, decode.Body, slowFn))
	check("utf8-backward-delegates", typedIRByteLexicalUses(utf, last.Body, startFn, decodeFn))
	check("utf8-private-table-no-writes", typedIRByteLexicalNoRootWrites(utf, utf.checked.Scope().Lookup("first"), acceptVar))
	check("utf8-rune-start-source", typedIRByteLexicalRuneStart(utf, start, startFn))
	check("utf8-slow-decoder-source", typedIRByteLexicalSlowDecoder(utf, slow, slowFn))
	if len(failed) != 0 {
		return fail("actual typed private Unicode/UTF-8 delegate: " + strings.Join(failed, ","))
	}
	for _, row := range []struct {
		name string
		node ast.Node
	}{
		{"decodeRuneInStringSlow", slow}, {"RuneStart", start}, {"acceptRange", acceptNode},
	} {
		pin, err := typedIRByteLexicalActualPrivatePin(utf, row.node, row.name, "utf8.go", typedIRUTF8SDKSource)
		if err != nil {
			return proof, err
		}
		proof.pins = append(proof.pins, pin)
	}
	proof.spaces, err = typedIRByteLexicalWhitespace(u, source, fn, un["_White_Space"], un["White_Space"], sn["asciiSpace"])
	if err != nil {
		return proof, err
	}
	return proof, nil
}

func (s *typedIRStringIndexProvider) checkTrimSpaceArguments(site *typedIRCheckedExternalFunctionSite) error {
	op := site.instruction
	str := types.Typ[types.String]
	if s.trimSpace != site.origin || !typedIRStringTrimSpaceSignature(site.origin) || len(op.SelectCases) != 0 || op.SelectDefault ||
		len(site.expression.Args) != 1 || len(op.Inputs) != 1 ||
		!types.Identical(site.source.Info.TypeOf(site.expression), str) {
		return irUnsupported(op.Span, "different checked strings.TrimSpace call")
	}
	f := site.caller
	frame := typedIRStockScalarProducerFrame(s.program, f, nil)
	at := typedIRFormatFloatPoint{block: site.block, row: site.index}
	expr := ast.Unparen(site.expression.Args[0])
	budget, last := 256, -1
	if frame != nil {
		if call, ok := expr.(*ast.CallExpr); ok && site.source.Info.Types[ast.Unparen(call.Fun)].IsType() {
			if s.checkTrimSpaceByteConversion(site, frame, at, call, &budget, &last) {
				return nil
			}
		} else if s.checkStringOperand(f, frame, op, at, expr, op.Inputs[0], str, 0, &budget, &last) {
			return nil
		}
	}
	return irUnsupported(s.program.SpanNode(expr), "different checked strings.TrimSpace operand provenance or evaluation order")
}

// Rejoin the ordinary slice view and string snapshot without moving or
// re-emitting either operation. Integer bound producers retain their
// original effects and run before the Go bounds check and byte copy.
func (s *typedIRStringIndexProvider) checkTrimSpaceByteConversion(site *typedIRCheckedExternalFunctionSite,
	frame *typedIRFormatFloatFrame, at typedIRFormatFloatPoint, call *ast.CallExpr, budget, last *int) bool {
	p, f, info := s.program, site.caller, site.source.Info
	str := types.Typ[types.String]
	bytes := types.NewSlice(types.Typ[types.Uint8])
	if len(call.Args) != 1 || call.Ellipsis.IsValid() || typedIRStockRootExprObject(call.Fun, info) != types.Universe.Lookup("string") ||
		!types.Identical(info.TypeOf(call), str) {
		return false
	}
	view, ok := ast.Unparen(call.Args[0]).(*ast.SliceExpr)
	if !ok || view.Slice3 || view.Max != nil || !types.Identical(info.TypeOf(view), bytes) {
		return false
	}
	v := site.instruction.Inputs[0]
	convert, convertAt, ok := frame.producer(f, v, at)
	if !ok || convert.Span != p.SpanNode(call) || !typedIRStockSampledIntegerOp(convert, v, f.Values[v].Type, IRConvert, 0, 1) {
		return false
	}
	if got, err := irInterfaceValueType(p, f, v); err != nil || !types.Identical(got, str) {
		return false
	}
	v = convert.Inputs[0]
	slice, sliceAt, ok := frame.producer(f, v, convertAt)
	if !ok {
		return false
	}
	if got, err := irInterfaceValueType(p, f, v); err != nil || !types.Identical(got, bytes) {
		return false
	}
	bounds := make([]ast.Expr, 0, 2)
	var mask uint8
	for j, bound := range []ast.Expr{view.Low, view.High} {
		if bound != nil {
			bounds = append(bounds, bound)
			mask |= 1 << j
		}
	}
	shape := IRInstr{Op: IRSliceView, Inputs: slice.Inputs, Results: []IRValueID{v},
		Type: f.Values[v].Type, BoundMask: mask, Span: p.SpanNode(view)}
	if len(slice.Inputs) != 1+len(bounds) || !reflect.DeepEqual(slice, shape) ||
		!s.checkTrimSpaceByteLoad(site, frame, sliceAt, view.X, slice.Inputs[0], bytes, last) {
		return false
	}
	for j, bound := range bounds {
		id := slice.Inputs[j+1]
		typ, err := irInterfaceValueType(p, f, id)
		basic, isBasic := typ.(*types.Basic)
		if err != nil || !typedIRStockSampledIntegerType(typ) && (!isBasic || basic.Kind() != types.UntypedInt) {
			return false
		}
		_, sampled, ok := typedIRStockSampledScalarArgument(p, f, frame, slice, sliceAt, bound, id, typ, false)
		if !ok || !typedIRStockSampledScalarDynamicArgument(p, s.bindings, f, frame, sliceAt, sampled, bound, id, typ, 0, budget, last) {
			return false
		}
	}
	return *last < sliceAt.row && sliceAt.row < convertAt.row
}

func (s *typedIRStringIndexProvider) checkTrimSpaceByteLoad(site *typedIRCheckedExternalFunctionSite,
	frame *typedIRFormatFloatFrame, at typedIRFormatFloatPoint, expr ast.Expr, v IRValueID, want types.Type, last *int) bool {
	p, f := s.program, site.caller
	id, ok := ast.Unparen(expr).(*ast.Ident)
	if !ok {
		return false
	}
	obj, ok := site.source.Info.Uses[id].(*types.Var)
	if !ok || obj.Pkg() != site.source.Type || obj.Parent() == obj.Pkg().Scope() || !types.Identical(obj.Type(), want) {
		return false
	}
	symbol := s.bindings.locals[f.Instance][obj]
	if symbol == 0 || int(symbol) >= len(p.Symbols) ||
		!slices.Contains(f.Params, symbol) && !slices.Contains(f.Locals, symbol) ||
		slices.Contains(f.Captures, symbol) || slices.Contains(f.CapturedCells, symbol) {
		return false
	}
	load, point, ok := frame.producer(f, v, at)
	if !ok || len(load.Places) != 1 || point.row <= *last {
		return false
	}
	if got, err := irInterfaceValueType(p, f, v); err != nil || !types.Identical(got, want) {
		return false
	}
	typ, span := f.Values[v].Type, p.SpanNode(id)
	sym := p.Symbols[symbol]
	if sym.ID != symbol || sym.Type != typ || sym.Object != obj || sym.Kind != IRSymbolVar ||
		sym.Package != f.Package || sym.External || sym.Global {
		return false
	}
	place := load.Places[0]
	if place == 0 || int(place) >= len(f.Places) ||
		!reflect.DeepEqual(f.Places[place], IRPlace{ID: place, Kind: IRPlaceSymbol, Symbol: symbol, Type: typ, Span: span}) ||
		!reflect.DeepEqual(load, IRInstr{Op: IRLoad, Places: []IRPlaceID{place}, Results: []IRValueID{v}, Type: typ, Span: span}) {
		return false
	}
	*last = point.row
	return true
}

func (s *typedIRStringIndexProvider) trimSpaceAsset() ([]byte, error) {
	if s == nil || !s.sealed || s.source == nil || s.trimSpace == nil || s.source.trimSpace.origin != s.trimSpace {
		return nil, fmt.Errorf("missing sealed stock strings.TrimSpace owner")
	}
	data := []byte(s.source.trimSpace.predicate + typedIRStringTrimSpaceRust)
	if sha256.Sum256(data) != s.source.trimSpace.asset ||
		sha256.Sum256([]byte(genericStringRangeRuntime())) != s.source.trimSpace.runeAsset {
		return nil, fmt.Errorf("changed prepared strings.TrimSpace runtime asset")
	}
	return data, nil
}

func typedIRStringTrimSpaceInstruction(e irRustEmitter, op IRInstr) (string, bool, error) {
	if len(op.Inputs) != 1 || len(op.Results) > 1 {
		return "", true, irUnsupported(op.Span, "different strings.TrimSpace ABI")
	}
	for _, values := range [][]IRValueID{op.Inputs, op.Results} {
		for _, id := range values {
			typ, err := e.valueType(id)
			if err != nil {
				return "", true, err
			}
			rust, err := e.rustType(typ)
			if err != nil {
				return "", true, err
			}
			if rust != "Vec<u8>" {
				return "", true, irUnsupported(op.Span, "different strings.TrimSpace byte carrier")
			}
		}
	}
	lhs := "let _"
	if len(op.Results) == 1 {
		lhs = e.value(op.Results[0])
	}
	return fmt.Sprintf("%s = crate::go_native_string_trimspace::trim_space(&%s);\n", lhs, e.value(op.Inputs[0])), true, nil
}
