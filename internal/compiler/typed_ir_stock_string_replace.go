package compiler

import (
	"crypto/sha256"
	_ "embed"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
)

type typedIRStringReplaceOrigins struct {
	replace, replaceAll *types.Func
}

func (r typedIRStringReplaceOrigins) active() bool {
	return r.replace != nil || r.replaceAll != nil
}

func (r typedIRStringReplaceOrigins) owns(fn *types.Func) bool {
	return fn != nil && (fn == r.replace || fn == r.replaceAll)
}

func typedIRStringReplaceSignature(fn *types.Func) *types.Signature {
	if fn == nil || fn.Origin() != fn || fn.Pkg() == nil || fn.Pkg().Path() != "strings" ||
		fn.Pkg().Scope().Lookup(fn.Name()) != fn {
		return nil
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() != nil || typedIRParamLen(sig.TypeParams()) != 0 || typedIRParamLen(sig.RecvTypeParams()) != 0 {
		return nil
	}
	str := types.Typ[types.String]
	params := []types.Type{str, str, str}
	switch fn.Name() {
	case "Replace":
		params = append(params, types.Typ[types.Int])
	case "ReplaceAll":
	default:
		return nil
	}
	if !irStdSignature(sig, false, params, []types.Type{str}) {
		return nil
	}
	return sig
}

type typedIRStringReplaceSource struct {
	origins   typedIRStringReplaceOrigins
	utf8      typedIRUTF8SDKSnapshot
	inventory typedIRStockInventoryReceipt
	asset     [32]byte
	runeAsset [32]byte
}

//go:embed runtime/go_native_string_replace.rs
var typedIRStringReplaceRust string

func typedIRStringReplaceAsset() string {
	return byteWindowIndexRuntime + typedIRStringReplaceRust
}

// Pin the complete standard-package edge roster reported by the selected
// Go 1.26.3 linux/amd64 v1 "go list -deps -json strings". Every line is a
// package path followed by its sorted direct imports. This checks the
// import selection separately from the projected callable/source proof.
const typedIRStringReplaceClosureSHA = "b356d77b2b5ac0a9721ceb268b171c78d99fb978dd0331a67f475de7a3ffca6b"

func typedIRStringReplaceClosure(profile *typedIRStockProfile, root string) bool {
	rows := map[string]string{}
	pending := []string{"strings"}
	for len(pending) > 0 {
		path := pending[len(pending)-1]
		pending = pending[:len(pending)-1]
		if _, seen := rows[path]; seen {
			continue
		}
		meta, ok := profile.packages[path]
		source := filepath.Join("src", filepath.FromSlash(path))
		if !ok || !meta.Standard || !meta.Goroot || meta.ImportPath != path ||
			meta.ForTest != "" || meta.Name == "" || path != "unsafe" && meta.Export == "" ||
			len(meta.ImportMap) != 0 ||
			meta.Dir != filepath.Join(profile.GoRoot, source) && meta.Dir != filepath.Join(root, source) {
			return false
		}
		imports := append([]string(nil), meta.Imports...)
		sort.Strings(imports)
		rows[path] = path + ":" + strings.Join(imports, ",") + "\n"
		pending = append(pending, imports...)
	}
	paths := make([]string, 0, len(rows))
	for path := range rows {
		paths = append(paths, path)
	}
	sort.Strings(paths)
	var digest strings.Builder
	for _, path := range paths {
		digest.WriteString(rows[path])
	}
	return fmt.Sprintf("%x", sha256.Sum256([]byte(digest.String()))) == typedIRStringReplaceClosureSHA
}

// The parent checked every selected file in strings and stringslite,
// the private bytealg chain and private startup. Rejoin the precise
// operations reached by Replace and its wrapper to those selected
// declarations and to the frozen, independently selected UTF-8 package.
func authenticateTypedIRStringReplaceSource(profile *typedIRStockProfile, actual, checked, alg, utf8 *types.Package,
	files []*ast.File, info *types.Info, root string, origins typedIRStringReplaceOrigins) (typedIRStringReplaceSource, error) {
	fail := func(reason string) (typedIRStringReplaceSource, error) {
		return typedIRStringReplaceSource{}, fmt.Errorf("stock strings replacement source: %s", reason)
	}
	if !typedIRStringReplaceClosure(profile, root) {
		return fail("different complete selected strings dependency closure")
	}
	replacement, _ := checked.Scope().Lookup("Replace").(*types.Func)
	wrapper, _ := checked.Scope().Lookup("ReplaceAll").(*types.Func)
	external, _ := actual.Scope().Lookup("Replace").(*types.Func)
	externalAll, _ := actual.Scope().Lookup("ReplaceAll").(*types.Func)
	if typedIRStringReplaceSignature(replacement) == nil || typedIRStringReplaceSignature(wrapper) == nil ||
		typedIRStringReplaceSignature(external) == nil || typedIRStringReplaceSignature(externalAll) == nil ||
		!types.Identical(external.Type(), replacement.Type()) || !types.Identical(externalAll.Type(), wrapper.Type()) ||
		origins.replace != nil && origins.replace != external || origins.replaceAll != nil && origins.replaceAll != externalAll {
		return fail("different canonical Replace or ReplaceAll declarations")
	}
	bodies := map[*types.Func]*ast.BlockStmt{}
	for _, file := range files {
		for _, decl := range file.Decls {
			if f, ok := decl.(*ast.FuncDecl); ok {
				if fn, ok := info.Defs[f.Name].(*types.Func); ok {
					bodies[fn] = f.Body
				}
			}
		}
	}
	if !typedIRStringReplaceWrapper(bodies[wrapper], info, replacement, wrapper) {
		return fail("different exact ReplaceAll delegation")
	}
	badCensus := func(fn *types.Func, want map[types.Object]int) bool {
		if fn == nil || bodies[fn] == nil {
			return true
		}
		seen := map[types.Object]int{}
		valid := true
		ast.Inspect(bodies[fn], func(n ast.Node) bool {
			if !valid {
				return false
			}
			switch n.(type) {
			case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit:
				valid = false
				return false
			}
			id, ok := n.(*ast.Ident)
			if !ok {
				return true
			}
			obj := info.Uses[id]
			if obj == nil || obj.Pkg() == nil {
				return true
			}
			if _, isImport := obj.(*types.PkgName); isImport {
				return true
			}
			if want[obj] > 0 {
				seen[obj]++
			} else if obj.Pkg() != checked || obj.Parent() == checked.Scope() {
				valid = false
			} else if f, callable := obj.(*types.Func); callable && f.Type().(*types.Signature).Recv() != nil {
				valid = false
			}
			return valid
		})
		for obj, count := range want {
			if obj == nil || seen[obj] != count {
				return true
			}
		}
		return !valid
	}
	count, _ := checked.Scope().Lookup("Count").(*types.Func)
	index := checked.Scope().Lookup("Index")
	builder, ok := checked.Scope().Lookup("Builder").(*types.TypeName)
	if !ok || utf8 == nil || utf8.Path() != "unicode/utf8" || alg == nil || alg.Path() != "internal/bytealg" {
		return fail("different checked replacement dependency owners")
	}
	method := func(name string) *types.Func {
		obj, _, _ := types.LookupFieldOrMethod(types.NewPointer(builder.Type()), false, checked, name)
		fn, _ := obj.(*types.Func)
		if fn == nil || fn.Pkg() != checked || fn.Origin() != fn || bodies[fn] == nil {
			return nil
		}
		return fn
	}
	str := types.Typ[types.String]
	num := types.Typ[types.Int]
	decode, _ := utf8.Scope().Lookup("DecodeRuneInString").(*types.Func)
	if decode == nil || !irStdSignature(typedIRStockCallableSignature(decode.Type()), false,
		[]types.Type{str}, []types.Type{types.Typ[types.Int32], num}) {
		return fail("different checked UTF-8 decoder")
	}
	if badCensus(replacement, map[types.Object]int{
		count: 1, index: 1, builder: 1, decode: 1,
		method("Grow"): 1, method("String"): 1, method("WriteString"): 6,
	}) || badCensus(count, map[types.Object]int{
		index: 1, utf8.Scope().Lookup("RuneCountInString"): 1, alg.Scope().Lookup("CountString"): 1,
	}) {
		return fail("different checked replacement body dependencies")
	}
	sdk, inventory, err := typedIRReadUTF8Profile(profile)
	if err != nil || inventory == nil || inventory.profile != profile || inventory.root != root {
		return fail("different checked UTF-8 dependency source inventory")
	}
	return typedIRStringReplaceSource{origins: origins, utf8: sdk, inventory: *inventory,
		asset: sha256.Sum256([]byte(typedIRStringReplaceAsset())), runeAsset: sha256.Sum256([]byte(genericStringRangeRuntime()))}, nil
}

func typedIRStringReplaceWrapper(body *ast.BlockStmt, info *types.Info, target, wrapper *types.Func) bool {
	if body == nil || len(body.List) != 1 {
		return false
	}
	ret, ok := body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return false
	}
	call, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() || len(call.Args) != 4 {
		return false
	}
	fn, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || info.Uses[fn] != target {
		return false
	}
	params := wrapper.Type().(*types.Signature).Params()
	for j, arg := range call.Args[:3] {
		id, ok := ast.Unparen(arg).(*ast.Ident)
		if !ok || info.Uses[id] != params.At(j) {
			return false
		}
	}
	n := info.Types[call.Args[3]].Value
	return n != nil && n.Kind() == constant.Int && constant.Compare(n, token.EQL, constant.MakeInt64(-1))
}

func (s *typedIRStringIndexProvider) checkReplaceArguments(site *typedIRCheckedExternalFunctionSite) error {
	op := site.instruction
	sig := typedIRStringReplaceSignature(site.origin)
	if sig == nil || !s.replacement.owns(site.origin) || len(op.SelectCases) != 0 || op.SelectDefault ||
		len(site.expression.Args) != sig.Params().Len() || len(op.Inputs) != sig.Params().Len() ||
		!types.Identical(site.source.Info.TypeOf(site.expression), sig.Results().At(0).Type()) {
		return irUnsupported(op.Span, "different checked strings replacement call")
	}
	frame := typedIRStockScalarProducerFrame(s.program, site.caller, nil)
	if frame == nil {
		return irUnsupported(op.Span, "missing strings replacement operand producer census")
	}
	at := typedIRFormatFloatPoint{block: site.block, row: site.index}
	budget, last := 256, -1
	for j, expr := range site.expression.Args {
		if !s.checkReplaceOperand(site.caller, frame, op, at, expr, op.Inputs[j], sig.Params().At(j).Type(), 0, &budget, &last) {
			return irUnsupported(s.program.SpanNode(expr), "different checked strings replacement operand provenance or evaluation order")
		}
	}
	return nil
}

func (s *typedIRStringIndexProvider) checkReplaceOperand(f *IRFunction, frame *typedIRFormatFloatFrame,
	consumer IRInstr, at typedIRFormatFloatPoint, expr ast.Expr, value IRValueID,
	want types.Type, depth int, budget, last *int) bool {
	if *budget <= 0 || depth > 32 {
		return false
	}
	_, sample, ok := typedIRStockSampledScalarArgument(s.program, f, frame, consumer, at, expr, value, want, false)
	if !ok {
		return false
	}
	// Keep the existing scalar proof for loads, exact constants and
	// direct local calls. Extend only this provider's proof with the
	// checked string addition needed for a dynamic replacement prefix.
	source := s.program.SourcePackage(f.Package)
	expr = ast.Unparen(expr)
	bin, isBin := expr.(*ast.BinaryExpr)
	if !isBin || !types.Identical(want, types.Typ[types.String]) || source.Info.Types[expr].Value != nil {
		return typedIRStockSampledScalarDynamicArgument(s.program, s.bindings, f, frame, at, sample, expr, value, want, depth, budget, last)
	}
	if bin.Op != token.ADD {
		return false
	}
	op, point, ok := frame.producer(f, value, at)
	shape := IRInstr{Op: IRBinary, Inputs: op.Inputs, Results: []IRValueID{value},
		Type: f.Values[value].Type, Token: token.ADD, Span: s.program.SpanNode(expr)}
	if !ok || sample != point || len(op.Inputs) != 2 || !reflect.DeepEqual(op, shape) {
		return false
	}
	(*budget)--
	if !s.checkReplaceOperand(f, frame, op, point, bin.X, op.Inputs[0], want, depth+1, budget, last) ||
		!s.checkReplaceOperand(f, frame, op, point, bin.Y, op.Inputs[1], want, depth+1, budget, last) ||
		point.row <= *last {
		return false
	}
	*last = point.row
	return true
}

func (s *typedIRStringIndexProvider) replaceAsset() ([]byte, error) {
	if s == nil || !s.sealed || s.source == nil || !s.replacement.active() ||
		s.source.replacement.origins != s.replacement {
		return nil, fmt.Errorf("missing sealed stock strings replacement owner")
	}
	data := []byte(typedIRStringReplaceAsset())
	if sha256.Sum256(data) != s.source.replacement.asset ||
		sha256.Sum256([]byte(genericStringRangeRuntime())) != s.source.replacement.runeAsset {
		return nil, fmt.Errorf("changed prepared strings replacement runtime asset")
	}
	return data, nil
}

func typedIRStringReplaceInstruction(e irRustEmitter, op IRInstr, origin *types.Func) (string, bool, error) {
	sig := typedIRStringReplaceSignature(origin)
	if sig == nil || len(op.Inputs) != sig.Params().Len() || len(op.Results) > 1 {
		return "", true, irUnsupported(op.Span, "different strings replacement ABI")
	}
	values := append(append([]IRValueID(nil), op.Inputs...), op.Results...)
	for j, value := range values {
		id, err := e.valueType(value)
		if err != nil {
			return "", true, err
		}
		rust, err := e.rustType(id)
		if err != nil {
			return "", true, err
		}
		want := "Vec<u8>"
		if j == 3 && len(op.Inputs) == 4 {
			want = "i64"
		}
		if rust != want {
			return "", true, irUnsupported(op.Span, "different strings replacement byte or count carrier")
		}
	}
	count := "-1_i64"
	if len(op.Inputs) == 4 {
		count = e.value(op.Inputs[3])
	}
	lhs := "let _"
	if len(op.Results) == 1 {
		lhs = e.value(op.Results[0])
	}
	return fmt.Sprintf("%s = crate::go_native_string_replace::replace(&%s, &%s, &%s, %s);\n",
		lhs, e.value(op.Inputs[0]), e.value(op.Inputs[1]), e.value(op.Inputs[2]), count), true, nil
}
