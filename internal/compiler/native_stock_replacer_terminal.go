package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
)

// Original terminal test effects. Every reported failure and continuation
// is kept; these tickets do not decide whether an assertion passes.
type nativeOriginalStringsEffects struct {
	init    *nativeOriginalStringsInit
	root    *types.Func
	handle  *types.Var
	row    *types.Struct
	report map[*ast.CallExpr]*types.Func
	writer *nativeReplacerBufferSite
	index  *types.Var
}

func (c *Compiler) prepareNativeOriginalStringsEffects(init *nativeOriginalStringsInit) (*nativeOriginalStringsEffects, error) {
	if c == nil || init == nil || init.original == nil || init.original.pkg == nil || init.values == nil ||
		init.values.table == nil || init.values.pkg != init.original.pkg {
		return nil, fmt.Errorf("requires checked original strings startup and Replacer table")
	}
	original := init.original
	p, root, rows := original.pkg, original.root, init.values.table
	if root == nil || root.Body == nil || len(root.Body.List) == 0 ||
		!goTestSyntax(root, "T") || !testingParam(p, root, "T") {
		return nil, fmt.Errorf("requires one genuine testing.T unit")
	}
	f, _ := p.Info.Defs[root.Name].(*types.Func)
	if f == nil || f.Pkg() != p.Type || len(init.kept) == 0 || rows.rangeUse == nil ||
		root.Body.List[len(root.Body.List)-1] != rows.rangeUse || rows.rangeUse.Body == nil ||
		rows.writer == nil || rows.replace == nil {
		return nil, externalMathError(root, "unproved original terminal strings unit")
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Params().Len() != 1 || sig.Results().Len() != 0 {
		return nil, externalMathError(root, "unproved original unit signature")
	}
	t := sig.Params().At(0)
	if !standardTestT(t.Type()) || !types.Identical(t.Type(), p.Info.TypeOf(root.Type.Params.List[0].Type)) {
		return nil, externalMathError(root, "unproved selected testing handle")
	}
	record, _ := rows.record.Underlying().(*types.Struct)
	key, _ := ast.Unparen(rows.rangeUse.Key).(*ast.Ident)
	if record == nil || record.NumFields() != 3 || key == nil ||
		types.NewMethodSet(types.NewPointer(rows.record)).Len() != 0 {
		return nil, externalMathError(rows.rangeUse, "unproved direct Replacer result row")
	}
	for i := 0; i < record.NumFields(); i++ {
		if record.Field(i).Embedded() || record.Field(i).Name() == "_" || record.Tag(i) != "" {
			return nil, externalMathError(rows.rangeUse, "unproved Replacer row field")
		}
	}
	index, _ := p.Info.Defs[key].(*types.Var)
	if index == nil || !types.Identical(index.Type(), types.Typ[types.Int]) {
		return nil, externalMathError(key, "unproved original test row index")
	}
	body := rows.rangeUse.Body.List
	if len(body) != 7 {
		return nil, externalMathError(rows.rangeUse, "unexpected terminal Replacer effect order")
	}
	w := rows.writer
	out := &nativeOriginalStringsEffects{init: init, root: f, handle: t, row: record,
		report: make(map[*ast.CallExpr]*types.Func), writer: w, index: index}
	if init.values.maxOutput < 0 || init.values.maxOutput > 32<<20 {
		return nil, externalMathError(w.call, "unproved concrete Buffer growth domain")
	}

	// Each predicate still observes its actual result: returned bytes,
	// the paired Writer error, the same Buffer's readback, and the count.
	source := func(x ast.Expr) bool { return rows.fieldOf(p, x, rows.values[0]) }
	expected := func(x ast.Expr) bool { return rows.fieldOf(p, x, rows.values[1]) }
	isIndex := func(x ast.Expr) bool { return nativeReplacerFixtureReads(p, x, index) }
	wantLen := func(x ast.Expr) bool {
		n := nativeReplacerFixtureBuiltin(p, x, "len", 1)
		return n != nil && expected(n.Args[0])
	}
	check := func(st ast.Stmt, init ast.Stmt, left, right func(ast.Expr) bool, again bool,
		verbs string, operands ...func(ast.Expr) bool) bool {
		steps := 1
		if again {
			steps++
		}
		b, _ := st.(*ast.IfStmt)
		if b == nil || b.Else != nil || b.Init != init || b.Body == nil || len(b.Body.List) != steps {
			return false
		}
		n, _ := ast.Unparen(b.Cond).(*ast.BinaryExpr)
		if n == nil || n.Op != token.NEQ || !left(n.X) || !right(n.Y) {
			return false
		}
		line, _ := b.Body.List[0].(*ast.ExprStmt)
		if line == nil {
			return false
		}
		if again {
			branch, _ := b.Body.List[1].(*ast.BranchStmt)
			if branch == nil || branch.Tok != token.CONTINUE || branch.Label != nil {
				return false
			}
		}
		call, _ := ast.Unparen(line.X).(*ast.CallExpr)
		if call == nil || len(call.Args) != len(operands)+1 ||
			!externalMathLocalCall(p, call, nil, t) || len(verbs) != len(operands) {
			return false
		}
		s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if s == nil || s.Sel.Name != "Errorf" || out.report[call] != nil ||
			!nativeOriginalStringsFormatOperands(p, call, verbs) {
			return false
		}
		for i, role := range operands {
			if !role(call.Args[i+1]) {
				return false
			}
		}
		out.report[call] = p.Info.Selections[s].Obj().(*types.Func)
		return true
	}
	first, _ := body[0].(*ast.IfStmt)
	if first == nil {
		return nil, externalMathError(body[0], "missing original Replace result branch")
	}
	replaced, replacedBy := nativeReplacerFixtureDefinition(p, first.Init)
	if replaced == nil || ast.Unparen(replacedBy) != rows.replace {
		return nil, externalMathError(body[0], "original Replace comparison lost its returned value")
	}
	replacedValue := func(x ast.Expr) bool { return nativeReplacerFixtureReads(p, x, replaced) }
	if !check(first, first.Init, replacedValue, expected, false, "dqqq", isIndex, source, replacedValue, expected) {
		return nil, externalMathError(first, "unproved original Replace Errorf")
	}
	zero, _ := body[1].(*ast.DeclStmt)
	assign, _ := body[2].(*ast.AssignStmt)
	if zero == nil || assign == nil || assign.Tok != token.DEFINE || len(assign.Lhs) != 2 ||
		len(assign.Rhs) != 1 || ast.Unparen(assign.Rhs[0]) != w.call ||
		p.Info.Defs[nativeOriginalStringsIdent(assign.Lhs[0])] != w.written ||
		p.Info.Defs[nativeOriginalStringsIdent(assign.Lhs[1])] != w.failure {
		return nil, externalMathError(body[2], "unproved actual Buffer WriteString tuple")
	}
	g, _ := zero.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil, externalMathError(zero, "unproved zero local Buffer declaration")
	}
	spec, _ := g.Specs[0].(*ast.ValueSpec)
	if spec == nil || len(spec.Names) != 1 || len(spec.Values) != 0 || p.Info.Defs[spec.Names[0]] != w.buffer {
		return nil, externalMathError(zero, "unproved concrete Buffer owner")
	}
	failure := func(x ast.Expr) bool { return nativeReplacerFixtureReads(p, x, w.failure) }
	nilValue := func(x ast.Expr) bool {
		n := nativeOriginalStringsIdent(x)
		return n != nil && p.Info.Uses[n] == types.Universe.Lookup("nil")
	}
	if !check(body[3], nil, failure, nilValue, true, "dv", isIndex, failure) {
		return nil, externalMathError(body[3], "unproved actual WriteString error and continuation")
	}
	got, read := nativeReplacerFixtureDefinition(p, body[4])
	if got == nil || ast.Unparen(read) != w.readback {
		return nil, externalMathError(body[4], "unproved same Buffer.String readback")
	}
	gotValue := func(x ast.Expr) bool { return nativeReplacerFixtureReads(p, x, got) }
	if !check(body[5], nil, gotValue, expected, true, "dqqq", isIndex, source, gotValue, expected) {
		return nil, externalMathError(body[5], "unproved actual Buffer readback comparison")
	}
	written := func(x ast.Expr) bool { return nativeReplacerFixtureReads(p, x, w.written) }
	if !check(body[6], nil, written, wantLen, false, "dqddq", isIndex, source, written, wantLen, expected) {
		return nil, externalMathError(body[6], "unproved actual returned byte-count comparison")
	}
	for id, o := range p.Info.Uses {
		if o != t {
			continue
		}
		valid := false
		for call := range out.report {
			s := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			valid = valid || id == nativeOriginalStringsIdent(s.X)
		}
		if !valid {
			return nil, externalMathError(id, "original testing.T escapes the closed report calls")
		}
	}
	if !pinnedNativeStockMathFiles(filepath.Join(c.heapGoRoot, "src"), nativeOriginalStringsEffectPins) {
		return nil, fmt.Errorf("original strings Buffer and diagnostic provider files differ from stock")
	}
	return out, nil
}

func nativeOriginalStringsFormatOperands(p *Package, call *ast.CallExpr, want string) bool {
	fmtToken := p.Info.Types[ast.Unparen(call.Args[0])].Value
	if fmtToken == nil || fmtToken.Kind() != constant.String {
		return false
	}
	format := constant.StringVal(fmtToken)
	k := 0
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i == len(format) {
			return false
		}
		if format[i] == '%' {
			continue
		}
		if k == len(want) || format[i] != want[k] {
			return false
		}
		typ := p.Info.TypeOf(call.Args[k+1])
		k++
		switch format[i] {
		case 'd':
			if !types.Identical(typ, types.Typ[types.Int]) {
				return false
			}
		case 'q':
			if !types.Identical(typ, types.Typ[types.String]) {
				return false
			}
		case 'v':
			if !types.Identical(typ, types.Universe.Lookup("error").Type()) {
				return false
			}
		default:
			return false
		}
	}
	return k == len(want)
}

func nativeOriginalStringsIdent(x ast.Expr) *ast.Ident {
	n, _ := ast.Unparen(x).(*ast.Ident)
	return n
}

var nativeOriginalStringsEffectPins = map[string]nativeStockMathSourcePin{
	"bytes/buffer.go":   {16922, "4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119"},
	"fmt/format.go":     {14069, "a668c0d6bb23f6ac929b73ef661a65be2225a9f665052a2ce02c4c58339c3335"},
	"fmt/print.go":      {32546, "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1"},
	"io/io.go":         {23003, "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274"},
	"strings/replace.go": {14875, "fbe8467c532ea7e5cdb848577423c4f218cbe2776907fb5c8c091006c786cdba"},
	"testing/testing.go": {90780, "bb48f8fd36ad46a7d67dfe720dd367a25cdac91739f568830d1b0863ae0255ce"},
}

func (q *nativeOriginalStringsEffects) globalDecl(e Emitter, v *types.Var, spec *ast.ValueSpec) (string, string) {
	if q == nil || q.init == nil || v == nil || spec == nil || len(spec.Values) != 1 ||
		!q.init.values.ordinaryTestEmitter(e) || q.init.kept[v] != spec || !q.init.values.ownsReplacerType(e, v.Type()) {
		return "", ""
	}
	call, _ := ast.Unparen(spec.Values[0]).(*ast.CallExpr)
	code := q.init.values.renderConstructor(e, call)
	if code == "" {
		e.reject(spec, "checked original Replacer global lost its native constructor")
	}
	leaf := "_g_stock_external_replacer_" + name(v.Name())
	return fmt.Sprintf("std::thread_local! { pub(crate) static %s: crate::go_native_replacer_general::ReplacerHandle = %s; }\n",
		leaf, code), leaf + " as " + name(v.Name())
}

func (q *nativeOriginalStringsEffects) testPrelude(e Emitter, f *types.Func) string {
	if q == nil || q.init == nil || q.root != f || !q.init.values.ordinaryTestEmitter(e) {
		return ""
	}
	var out strings.Builder
	for _, row := range q.init.order {
		if row.keep {
			fmt.Fprintf(&out, "%s.with(|_| ());\n", e.object(row.value, row.value.Name()))
		}
	}
	return out.String()
}
