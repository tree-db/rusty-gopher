package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// A privately owned stock decoder reads a checked string only once. Its
// first complete value and the subsequent Token/EOF decision must share the
// retained read window: rebuilding a reader here loses buffered lookahead.
type nativeStringJSONPlan struct {
	pkg *Package
	file *ast.File
	fn *ast.FuncDecl
	value, decoder, tailError *types.Var
	declaration, tail *ast.AssignStmt
	address *ast.UnaryExpr
	source ast.Expr
	reader, constructor, useNumber, decode, nextToken *ast.CallExpr
	numberCast *ast.CallExpr
	eof *ast.SelectorExpr
	normalize, normalizeNumber *types.Func
	rejections [3]*ast.ReturnStmt
	bindings map[*ast.ImportSpec]*types.PkgName
}

func planNativeStringJSON(p *Package, file *ast.File, fn *ast.FuncDecl,
	normalize, normalizeNumber *types.Func,
) *nativeStringJSONPlan {
	if p == nil || p.Info == nil || p.Type == nil || file == nil ||
		!slices.Contains(p.Files, file) || fn == nil || fn.Recv != nil ||
		fn.Body == nil || len(fn.Body.List) != 8 ||
		normalize == nil || normalizeNumber == nil ||
		normalize.Pkg() != p.Type || normalizeNumber.Pkg() != p.Type {
		return nil
	}
	found := false
	for _, decl := range file.Decls {
		if decl == fn {
			found = true
		}
	}
	if !found || fn.Name == nil {
		return nil
	}
	info := p.Info
	f, _ := info.Defs[fn.Name].(*types.Func)
	if f == nil || f.Pkg() != p.Type || f == normalize || f == normalizeNumber {
		return nil
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.TypeParams().Len() != 0 || sig.Variadic() ||
		sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!exactRecursiveEmptyInterface(sig.Params().At(0).Type()) ||
		!exactRecursiveEmptyInterface(sig.Results().At(0).Type()) {
		return nil
	}
	b := fn.Body.List
	bind, _ := b[0].(*ast.AssignStmt)
	if bind == nil || bind.Tok != token.DEFINE || len(bind.Lhs) != 2 || len(bind.Rhs) != 1 {
		return nil
	}
	src, _ := logicalID(info, bind.Lhs[0], true).(*types.Var)
	okVar, _ := logicalID(info, bind.Lhs[1], true).(*types.Var)
	assert, _ := ast.Unparen(bind.Rhs[0]).(*ast.TypeAssertExpr)
	if src == nil || !types.Identical(src.Type(), types.Typ[types.String]) ||
		okVar == nil || !types.Identical(okVar.Type(), types.Typ[types.Bool]) ||
		assert == nil || assert.Type == nil ||
		!types.Identical(info.TypeOf(assert.Type), src.Type()) ||
		logicalID(info, assert.X, false) != sig.Params().At(0) {
		return nil
	}
	failInput, first := nativeStringJSONRejection(b[1])
	if first == nil || failInput.Init != nil {
		return nil
	}
	neg, _ := ast.Unparen(failInput.Cond).(*ast.UnaryExpr)
	if neg == nil || neg.Op != token.NOT || logicalID(info, neg.X, false) != okVar {
		return nil
	}

	valueStmt, _ := b[2].(*ast.DeclStmt)
	if valueStmt == nil {
		return nil
	}
	valueDecl, _ := valueStmt.Decl.(*ast.GenDecl)
	if valueDecl == nil || valueDecl.Tok != token.VAR || len(valueDecl.Specs) != 1 {
		return nil
	}
	varSpec, _ := valueDecl.Specs[0].(*ast.ValueSpec)
	if varSpec == nil || len(varSpec.Names) != 1 || len(varSpec.Values) != 0 {
		return nil
	}
	value, _ := info.Defs[varSpec.Names[0]].(*types.Var)
	if value == nil || !exactRecursiveEmptyInterface(value.Type()) {
		return nil
	}

	declaration, _ := b[3].(*ast.AssignStmt)
	decoder, constructor := logicalInitCall(info, b[3])
	if decoder == nil || constructor == nil || len(constructor.Args) != 1 {
		return nil
	}
	ctor := logicalStockFunc(info, constructor, "encoding/json", "NewDecoder")
	stock := jsonV1NumberedType(decoder.Type())
	if ctor == nil || stock == nil || ctor.Pkg() != stock.Obj().Pkg() ||
		!types.Identical(info.TypeOf(constructor), decoder.Type()) {
		return nil
	}
	ctorSig, _ := ctor.Type().(*types.Signature)
	if ctorSig == nil || ctorSig.Params().Len() != 1 ||
		logicalNominal(ctorSig.Params().At(0).Type(), "io", "Reader") == nil {
		return nil
	}
	reader := logicalCall(constructor.Args[0])
	if reader == nil || len(reader.Args) != 1 || logicalID(info, reader.Args[0], false) != src ||
		logicalStockFunc(info, reader, "strings", "NewReader") == nil ||
		!liveFileStockPtr(info.TypeOf(reader), "strings", "Reader") {
		return nil
	}
	use, _ := b[4].(*ast.ExprStmt)
	if use == nil {
		return nil
	}
	mode := logicalCall(use.X)
	modeID, modeFn := jsonV1NumberedMethod(info, mode, decoder)
	if modeFn == nil || modeFn.Name() != "UseNumber" {
		return nil
	}

	failDecode, second := nativeStringJSONRejection(b[5])
	if second == nil {
		return nil
	}
	errValue, decode := logicalInitCall(info, failDecode.Init)
	decodeID, decodeFn := jsonV1NumberedMethod(info, decode, decoder)
	if decodeFn == nil || decodeFn.Name() != "Decode" || errValue == nil {
		return nil
	}
	nilOperand := nativeStringJSONErrorTest(info, failDecode.Cond, errValue)
	if nilOperand == nil || logicalID(info, nilOperand, false) != types.Universe.Lookup("nil") {
		return nil
	}
	address, _ := ast.Unparen(decode.Args[0]).(*ast.UnaryExpr)
	if address == nil || address.Op != token.AND || logicalID(info, address.X, false) != value ||
		!types.Identical(info.TypeOf(address), types.NewPointer(value.Type())) {
		return nil
	}

	failTail, third := nativeStringJSONRejection(b[6])
	if third == nil {
		return nil
	}
	tail, _ := failTail.Init.(*ast.AssignStmt)
	if tail == nil || tail.Tok != token.DEFINE || len(tail.Lhs) != 2 || len(tail.Rhs) != 1 {
		return nil
	}
	blank, _ := ast.Unparen(tail.Lhs[0]).(*ast.Ident)
	tailError, _ := logicalID(info, tail.Lhs[1], true).(*types.Var)
	nextToken := logicalCall(tail.Rhs[0])
	if blank == nil || blank.Name != "_" || tailError == nil || nextToken == nil ||
		nextToken.Ellipsis.IsValid() || len(nextToken.Args) != 0 {
		return nil
	}
	tokenSel, tokenMethod := logicalSelector(info, nextToken.Fun, types.MethodVal, decoder)
	if tokenSel == nil || tokenMethod.Obj().Name() != "Token" ||
		tokenMethod.Obj().Pkg() != stock.Obj().Pkg() {
		return nil
	}
	tokenSig, _ := tokenMethod.Obj().Type().(*types.Signature)
	if tokenSig == nil || tokenSig.Recv() == nil || !types.Identical(tokenSig.Recv().Type(), decoder.Type()) ||
		tokenSig.Variadic() || tokenSig.Params().Len() != 0 || tokenSig.Results().Len() != 2 ||
		logicalNominal(tokenSig.Results().At(0).Type(), "encoding/json", "Token") == nil ||
		!types.Identical(tokenSig.Results().At(1).Type(), types.Universe.Lookup("error").Type()) {
		return nil
	}
	operand := nativeStringJSONErrorTest(info, failTail.Cond, tailError)
	if operand == nil {
		return nil
	}
	eof, _ := ast.Unparen(operand).(*ast.SelectorExpr)
	if !nativeStringJSONEOF(info, eof) {
		return nil
	}

	ret, _ := b[7].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return nil
	}
	run := logicalCall(ret.Results[0])
	if run == nil || run.Ellipsis.IsValid() || len(run.Args) != 1 ||
		logicalID(info, run.Fun, false) != normalize || logicalID(info, run.Args[0], false) != value {
		return nil
	}
	tokenID, _ := ast.Unparen(tokenSel.X).(*ast.Ident)
	srcID, _ := ast.Unparen(reader.Args[0]).(*ast.Ident)
	addressID, _ := ast.Unparen(address.X).(*ast.Ident)
	runID, _ := ast.Unparen(run.Args[0]).(*ast.Ident)
	accepted := map[*types.Var]map[*ast.Ident]bool{
		src: {srcID: true},
		decoder: {modeID: true, decodeID: true, tokenID: true},
		value: {addressID: true, runID: true},
	}
	for id, o := range info.Uses {
		if v, ok := o.(*types.Var); ok {
			if all := accepted[v]; all != nil && !all[id] {
				return nil
			}
		}
	}

	out := &nativeStringJSONPlan{
		pkg: p, file: file, fn: fn, value: value, decoder: decoder, tailError: tailError,
		declaration: declaration, tail: tail,
		address: address, source: reader.Args[0], reader: reader, constructor: constructor,
		useNumber: mode, decode: decode, nextToken: nextToken, eof: eof,
		normalize: normalize, normalizeNumber: normalizeNumber,
		rejections: [3]*ast.ReturnStmt{first, second, third},
		bindings: make(map[*ast.ImportSpec]*types.PkgName),
	}
	if !out.sealPhysicalImports() {
		return nil
	}
	return out
}

func nativeStringJSONRejection(stmt ast.Stmt) (*ast.IfStmt, *ast.ReturnStmt) {
	i, _ := stmt.(*ast.IfStmt)
	if i == nil || i.Else != nil || i.Body == nil || len(i.Body.List) != 1 {
		return nil, nil
	}
	r, _ := i.Body.List[0].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return nil, nil
	}
	result, _ := ast.Unparen(r.Results[0]).(*ast.UnaryExpr)
	if result == nil || result.Op != token.AND {
		return nil, nil
	}
	if _, ok := ast.Unparen(result.X).(*ast.CompositeLit); !ok {
		return nil, nil
	}
	return i, r
}

func nativeStringJSONErrorTest(info *types.Info, cond ast.Expr, err *types.Var) ast.Expr {
	if err == nil || !types.Identical(err.Type(), types.Universe.Lookup("error").Type()) {
		return nil
	}
	test, _ := ast.Unparen(cond).(*ast.BinaryExpr)
	if test == nil || test.Op != token.NEQ || logicalID(info, test.X, false) != err {
		return nil
	}
	return test.Y
}

func nativeStringJSONEOF(info *types.Info, s *ast.SelectorExpr) bool {
	if s == nil || info.Selections[s] != nil {
		return false
	}
	binding, _ := logicalID(info, s.X, false).(*types.PkgName)
	actual, _ := info.Uses[s.Sel].(*types.Var)
	return binding != nil && binding.Imported() != nil && binding.Imported().Path() == "io" &&
		actual != nil && binding.Imported().Scope().Lookup("EOF") == actual &&
		types.Identical(actual.Type(), types.Universe.Lookup("error").Type())
}

// Prove each use of the physical imports, not all package paths. The other
// Number conversion in this file remains a nominal string cast into its own
// checked normalization leaf, not part of the JSON scanner. The mixed
// strings binding must still be jointly sealed by its separate owners.
func (q *nativeStringJSONPlan) sealPhysicalImports() bool {
	info := q.pkg.Info
	parents := parentNodes(q.file)
	fresh, _ := ast.Unparen(q.constructor.Fun).(*ast.SelectorExpr)
	for _, spec := range q.file.Imports {
		binding := checkedInitImport(q.pkg, spec)
		if binding == nil || binding.Imported() == nil {
			continue
		}
		path := binding.Imported().Path()
		if path != "encoding/json" && path != "io" {
			continue
		}
		if spec.Name != nil && (spec.Name.Name == "_" || spec.Name.Name == ".") {
			return false
		}
		count := 0
		for id, o := range info.Uses {
			if o != binding {
				continue
			}
			s, _ := parents[fixtureOuter(id, parents)].(*ast.SelectorExpr)
			if s == nil || ast.Unparen(s.X) != id || info.Selections[s] != nil {
				return false
			}
			count++
			if path == "io" {
				if s != q.eof {
					return false
				}
				continue
			}
			if s == fresh {
				continue
			}
			t := info.Types[s]
			o, _ := info.Uses[s.Sel].(*types.TypeName)
			if o == nil || binding.Imported().Scope().Lookup("Number") != o ||
				!t.IsType() || !exactOrdinaryJSONNumber(t.Type) || q.numberCast != nil {
				return false
			}
			cast, _ := parents[fixtureOuter(s, parents)].(*ast.CallExpr)
			if cast == nil || cast.Ellipsis.IsValid() || len(cast.Args) != 1 ||
				ast.Unparen(cast.Fun) != s || !types.Identical(info.TypeOf(cast), t.Type) ||
				!types.Identical(types.Default(info.TypeOf(cast.Args[0])), types.Typ[types.String]) {
				return false
			}
			outer, _ := parents[fixtureOuter(cast, parents)].(*ast.CallExpr)
			if outer == nil || outer.Ellipsis.IsValid() || len(outer.Args) != 1 ||
				ast.Unparen(outer.Args[0]) != cast || logicalID(info, outer.Fun, false) != q.normalizeNumber {
				return false
			}
			q.numberCast = cast
		}
		if path == "io" && count != 1 || path == "encoding/json" && count != 2 {
			return false
		}
		q.bindings[spec] = binding
	}
	return len(q.bindings) == 2 && q.numberCast != nil
}

func (q *nativeStringJSONPlan) ownsImport(p *Package, file *ast.File, spec *ast.ImportSpec) bool {
	return q != nil && q.pkg == p && q.file == file && q.bindings[spec] != nil &&
		checkedInitImport(p, spec) == q.bindings[spec]
}

// Join this additional physical source only after the same-package data owner
// proves the real normalizer, byte-preserving Number cast and all original
// error-return sites. This preparation allocates no runtime object and does
// not grant the mixed strings binding. The ordinary data install, startup,
// CLI live holder and this plan are committed by the same transaction.
func (r *liveLogicalInputRuntime) withNativeStringJSON(c *Compiler, q *nativeStringJSONPlan, data *ordinaryAnyPayloadInstall,
	normalizeReady func(*nativeStringJSONPlan) bool,
	errorReady func(*Package, *ast.ReturnStmt, types.Type) bool,
) *liveLogicalInputRuntime {
	if c == nil || r == nil || r.init != nil || r.stringJSON != nil || r.argv == nil || r.argv.compiler != c ||
		q == nil || q.pkg == r.pkg || data == nil || data.pkg != q.pkg ||
		!c.eligibleOrdinaryAnyDataPackage(q.pkg) || c.pkgs["strings"] != nil || c.pkgs["io"] != nil ||
		c.pkgs["encoding/json"] != nil || normalizeReady == nil || errorReady == nil ||
		!normalizeReady(q) || !q.bindingsStillExact() {
		return nil
	}
	for _, failure := range q.rejections {
		t := q.pkg.Info.TypeOf(failure.Results[0])
		if t == nil || !types.Implements(t, types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) ||
			!errorReady(q.pkg, failure, t) {
			return nil
		}
	}
	next := *r
	next.stringJSON = q
	return &next
}

func (q *nativeStringJSONPlan) bindingsStillExact() bool {
	if q == nil || len(q.bindings) != 2 || q.numberCast == nil ||
		q.pkg == nil || !slices.Contains(q.pkg.Files, q.file) {
		return false
	}
	for spec, b := range q.bindings {
		if b == nil || b != checkedInitImport(q.pkg, spec) || !slices.Contains(q.file.Imports, spec) {
			return false
		}
	}
	return true
}

func (e Emitter) nativeStringJSONFrontend() *nativeStringJSONPlan {
	if e.c == nil || !e.production() || e.genericName != "" {
		return nil
	}
	r := e.c.liveLogicalInput
	if r == nil || r.init == nil || e.c.closedPackageInit != r.init ||
		r.stringJSON == nil || e.p != r.stringJSON.pkg {
		return nil
	}
	return r.stringJSON
}

func (e Emitter) emitNativeStringJSONValue(x ast.Expr) string {
	q := e.nativeStringJSONFrontend()
	if q == nil {
		return ""
	}
	if sel, ok := ast.Unparen(x).(*ast.SelectorExpr); ok && sel == q.eof {
		return "crate::go_io::eof()"
	}
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	switch call {
	case q.constructor:
		// The source expression is the exact sole original NewReader input.
		// Retain the concrete stock reader, not a byte vector pretending to
		// be a freshly constructed decoder for the next operation.
		s := e.eval(q.source, types.Typ[types.String])
		return liveLogicalDecoderRustType + "::new(crate::go_io::new_string_reader(" + s + ").as_reader())"
	case q.useNumber:
		return e.object(q.decoder, q.decoder.Name()) + ".set_use_number()"
	case q.decode:
		if e.slots[q.value] || !e.ordinaryAnyType(q.value.Type()) || !e.ordinaryAnyCollections() {
			e.reject(call, "owned string JSON Decode needs the checked local data slot")
		}
		return e.object(q.decoder, q.decoder.Name()) + ".decode_top_numbered_into(&mut " +
			e.object(q.value, q.value.Name()) + ")"
	case q.nextToken:
		return e.object(q.decoder, q.decoder.Name()) + ".token()"
	}
	return ""
}

func (e Emitter) emitNativeStringJSONBind(n *ast.AssignStmt) string {
	q := e.nativeStringJSONFrontend()
	if q == nil {
		return ""
	}
	if n == q.declaration {
		return "let " + e.object(q.decoder, q.decoder.Name()) + " = " +
			e.emitNativeStringJSONValue(q.constructor) + ";\n"
	}
	if n == q.tail {
		// The token payload is discarded in the original tuple. Retain the
		// real status and leave its existing inequality and return intact.
		return "let (_, " + e.object(q.tailError, q.tailError.Name()) + ") = " +
			e.emitNativeStringJSONValue(q.nextToken) + ";\n"
	}
	return ""
}

const nativeStringJSONRuntime = `
impl LiveLogicalDecoder {
    pub(crate) fn decode_top_numbered_into(&self, slot: &mut crate::go_closed_any::ScalarAny) -> GError {
        let (value, error) = self.0.as_ref().expect("nil proved local JSON decoder").owned_whole_value();
        if error.is_none() {
            *slot = value;
        }
        error
    }
}
`
