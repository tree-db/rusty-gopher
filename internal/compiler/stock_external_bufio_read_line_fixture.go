package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type stockBufioLineFixtureItem struct {
	bytes  ast.Expr
	prefix ast.Expr
	err    ast.Expr
}

type stockBufioLineFixtureRow struct {
	input ast.Expr
	items []stockBufioLineFixtureItem
}

// This private fixed input/expectation table is retained, not copied
// from a replacement source. Only its original closed helper may see
// the same readonly inner Slice headers.
type stockBufioLineFixture struct {
	binding   *types.Var
	value     *ast.ValueSpec
	decl      *ast.GenDecl
	projected *ast.TypeSpec
	helper    *ast.FuncDecl
	outer     *ast.RangeStmt
	inner     *ast.RangeStmt
	table     *types.Slice
	wants     *types.Slice
	entry     *types.Struct
	item      *types.Named
	rows      []stockBufioLineFixtureRow
	sites     int
}

func stockBufioLineFixtureField(info *types.Info, x ast.Expr, owner, member *types.Var) bool {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || stockCopyIdent(info, s.X, false) != owner {
		return false
	}
	chosen := info.Selections[s]
	return chosen != nil && chosen.Kind() == types.FieldVal && chosen.Obj() == member &&
		!chosen.Indirect() && len(chosen.Index()) == 1
}

func stockBufioLineFixtureRaw(info *types.Info, x ast.Expr) bool {
	if stockCopyIdent(info, x, false) == types.Universe.Lookup("nil") {
		return true
	}
	call := stockCopyCall(x)
	return call != nil && !call.Ellipsis.IsValid() && len(call.Args) == 1 &&
		info.Types[call.Fun].IsType() && goBytes(info.TypeOf(call)) &&
		stockBufioBoundedString(info, call.Args[0], 4096)
}

func (q *stockBufioLineFixture) readInitializer(p *Package) bool {
	info := p.Info
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			gen, _ := raw.(*ast.GenDecl)
			if gen == nil {
				continue
			}
			for _, spec := range gen.Specs {
				switch x := spec.(type) {
				case *ast.TypeSpec:
					if info.Defs[x.Name] == q.item.Obj() {
						if q.projected != nil || x.Assign.IsValid() {
							return false
						}
						q.projected = x
					}
				case *ast.ValueSpec:
					if len(x.Names) == 1 && info.Defs[x.Names[0]] == q.binding {
						if q.value != nil || gen.Tok != token.VAR || len(gen.Specs) != 1 || len(x.Values) != 1 {
							return false
						}
						q.value, q.decl = x, gen
					}
				}
			}
		}
	}
	if q.projected == nil || q.value == nil {
		return false
	}
	literal, _ := ast.Unparen(q.value.Values[0]).(*ast.CompositeLit)
	if literal == nil || !types.Identical(info.TypeOf(literal), q.table) ||
		len(literal.Elts) == 0 || len(literal.Elts) > 16 {
		return false
	}
	for _, el := range literal.Elts {
		row, _ := ast.Unparen(el).(*ast.CompositeLit)
		if row == nil || !types.Identical(info.TypeOf(row), q.entry) || len(row.Elts) != 2 ||
			!stockBufioBoundedString(info, row.Elts[0], 4096) {
			return false
		}
		data, _ := ast.Unparen(row.Elts[1]).(*ast.CompositeLit)
		if data == nil || !types.Identical(info.TypeOf(data), q.wants) ||
			len(data.Elts) == 0 || len(data.Elts) > 64 || q.sites+len(data.Elts) > 96 {
			return false
		}
		x := stockBufioLineFixtureRow{input: row.Elts[0]}
		for _, elt := range data.Elts {
			item, _ := ast.Unparen(elt).(*ast.CompositeLit)
			if item == nil || !types.Identical(info.TypeOf(item), q.item) || len(item.Elts) != 3 {
				return false
			}
			bytes, prefix, err := item.Elts[0], item.Elts[1], item.Elts[2]
			value := info.Types[ast.Unparen(prefix)].Value
			if !stockBufioLineFixtureRaw(info, bytes) || value == nil || value.Kind() != constant.Bool ||
				(stockCopyIdent(info, err, false) != types.Universe.Lookup("nil") && !stockBufioLineEOF(info, err)) {
				return false
			}
			x.items = append(x.items, stockBufioLineFixtureItem{bytes, prefix, err})
			q.sites++
		}
		q.rows = append(q.rows, x)
	}
	return true
}

func planStockBufioReadLineFixture(p *Package, tester *types.Var, root *ast.FuncDecl,
	f stockBufioConstructionFamily, out *stockBufioConstructionUnit,
) bool {
	if root == nil || root.Body == nil ||
		len(root.Body.List) != 1 || f.kind != "Reader" || f.typ == nil {
		return false
	}
	info := p.Info
	outer, _ := root.Body.List[0].(*ast.RangeStmt)
	if outer == nil || outer.Tok != token.DEFINE || outer.Body == nil || len(outer.Body.List) != 1 ||
		outer.Key == nil || outer.Value == nil {
		return false
	}
	blank, _ := ast.Unparen(outer.Key).(*ast.Ident)
	entryVar, _ := stockCopyIdent(info, outer.Value, true).(*types.Var)
	table, _ := stockCopyIdent(info, outer.X, false).(*types.Var)
	if blank == nil || blank.Name != "_" || entryVar == nil || table == nil || table.Exported() ||
		table.Pkg() != p.Type || table.Parent() != p.Type.Scope() {
		return false
	}
	vector, _ := table.Type().(*types.Slice)
	record, _ := entryVar.Type().(*types.Struct)
	if vector == nil || record == nil || record.NumFields() != 2 || !types.Identical(vector.Elem(), record) ||
		!types.Identical(record.Field(0).Type(), types.Typ[types.String]) {
		return false
	}
	wants, _ := record.Field(1).Type().(*types.Slice)
	if wants == nil {
		return false
	}
	itemType, _ := wants.Elem().(*types.Named)
	if itemType == nil || itemType.Obj().Pkg() != p.Type || itemType.Obj().Exported() ||
		itemType.Obj().Parent() != p.Type.Scope() || types.NewMethodSet(types.NewPointer(itemType)).Len() != 0 {
		return false
	}
	item, _ := itemType.Underlying().(*types.Struct)
	if item == nil || item.NumFields() != 3 || !goBytes(item.Field(0).Type()) ||
		!types.Identical(item.Field(1).Type(), types.Typ[types.Bool]) || !goError(item.Field(2).Type()) {
		return false
	}
	// The retained Rust records have a fixed field ABI. Check the names
	// actually emitted for these typed fields, not any test/helper name.
	fieldNames := [][]string{{"g_input", "g_expect"}, {"g_line", "g_isPrefix", "g_err"}}
	for j, fields := range []*types.Struct{record, item} {
		for i := 0; i < fields.NumFields(); i++ {
			if name(fields.Field(i).Name()) != fieldNames[j][i] ||
				fields.Field(i).Exported() || fields.Field(i).Embedded() || fields.Tag(i) != "" {
				return false
			}
		}
	}
	call := stockCopyExpression(outer.Body.List[0])
	if call == nil || len(call.Args) != 3 || call.Ellipsis.IsValid() ||
		stockCopyIdent(info, call.Args[0], false) != tester ||
		!stockBufioLineFixtureField(info, call.Args[1], entryVar, record.Field(0)) ||
		!stockBufioLineFixtureField(info, call.Args[2], entryVar, record.Field(1)) {
		return false
	}
	fn, _ := stockCopyIdent(info, call.Fun, false).(*types.Func)
	if fn == nil || fn.Pkg() != p.Type || fn.Exported() {
		return false
	}
	var helper *ast.FuncDecl
	for _, file := range p.Files {
		for _, node := range file.Decls {
			if d, ok := node.(*ast.FuncDecl); ok && info.Defs[d.Name] == fn {
				if helper != nil {
					return false
				}
				helper = d
			}
		}
	}
	sig, _ := fn.Type().(*types.Signature)
	if helper == nil || helper.Recv != nil || helper.Body == nil || len(helper.Body.List) != 2 ||
		sig == nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 3 ||
		sig.Results().Len() != 0 || !standardTestT(sig.Params().At(0).Type()) ||
		!types.Identical(sig.Params().At(1).Type(), types.Typ[types.String]) ||
		!types.Identical(sig.Params().At(2).Type(), wants) {
		return false
	}
	source, expect := sig.Params().At(1), sig.Params().At(2)
	b := helper.Body.List
	host, new := stockCopyInit(info, b[0])
	mk := f.ctor(info, new, true)
	if host == nil || mk == nil || !stockBufioLineInt(info, new.Args[1], 16) {
		return false
	}
	text := stockCopyCall(new.Args[0])
	if text == nil || text.Ellipsis.IsValid() || len(text.Args) != 1 ||
		!stockSectionQualified(info, text, "strings", "NewReader") ||
		stockCopyIdent(info, text.Args[0], false) != source {
		return false
	}
	inner, _ := b[1].(*ast.RangeStmt)
	if inner == nil || inner.Tok != token.DEFINE || inner.Body == nil || len(inner.Body.List) != 4 ||
		inner.Value == nil || inner.Key == nil || stockCopyIdent(info, inner.X, false) != expect {
		return false
	}
	index, _ := stockCopyIdent(info, inner.Key, true).(*types.Var)
	itemVar, _ := stockCopyIdent(info, inner.Value, true).(*types.Var)
	if index == nil || !types.Identical(index.Type(), types.Typ[types.Int]) ||
		itemVar == nil || !types.Identical(itemVar.Type(), itemType) {
		return false
	}
	line, vars := stockBufioReadLineStep(p, inner.Body.List[0], host, f)
	if line == nil || vars[1] == nil {
		return false
	}
	messages := [...]string{
		"%q call %d, line == %q, want %q",
		"%q call %d, isPrefix == %v, want %v",
		"%q call %d, err == %v, want %v",
	}
	for i, stmt := range inner.Body.List[1:] {
		guard, _ := stmt.(*ast.IfStmt)
		if guard == nil || guard.Init != nil || guard.Else != nil || guard.Body == nil || len(guard.Body.List) != 2 {
			return false
		}
		ret, _ := guard.Body.List[1].(*ast.ReturnStmt)
		if ret == nil || len(ret.Results) != 0 {
			return false
		}
		copyGuard, copyBody := *guard, *guard.Body
		copyBody.List, copyGuard.Body = copyBody.List[:1], &copyBody
		report := stockSectionTestReport(info, &copyGuard, sig.Params().At(0), "Errorf", messages[i])
		if report == nil || len(report.Args) != 5 || stockCopyIdent(info, report.Args[1], false) != source ||
			stockCopyIdent(info, report.Args[2], false) != index || stockCopyIdent(info, report.Args[3], false) != vars[i] ||
			!stockBufioLineFixtureField(info, report.Args[4], itemVar, item.Field(i)) {
			return false
		}
		if i == 0 {
			not, _ := ast.Unparen(guard.Cond).(*ast.UnaryExpr)
			if not == nil || not.Op != token.NOT {
				return false
			}
			eq := stockCopyCall(not.X)
			if eq == nil || eq.Ellipsis.IsValid() || len(eq.Args) != 2 || !stockSectionQualified(info, eq, "bytes", "Equal") ||
				stockCopyIdent(info, eq.Args[0], false) != vars[i] ||
				!stockBufioLineFixtureField(info, eq.Args[1], itemVar, item.Field(i)) {
				return false
			}
		} else if !stockBufioLineFixtureField(info, stockSectionNE(info, guard.Cond, vars[i]), itemVar, item.Field(i)) {
			return false
		}
	}
	// Whole corpus, before pruning: only this specific range/forwarder
	// can load the shared table or keep a reference to its nested rows.
	access := map[types.Object]ast.Expr{table: outer.X, fn: call.Fun, expect: inner.X, host: line.recv}
	for id, obj := range info.Uses {
		if use := access[obj]; use != nil && ast.Unparen(use) != id {
			return false
		}
	}
	q := &stockBufioLineFixture{
		binding: table, helper: helper, outer: outer, inner: inner, table: vector,
		wants: wants, entry: record, item: itemType,
	}
	if !q.readInitializer(p) {
		return false
	}
	out.ctors[new], out.readLine, out.lineFixture = mk, line, q
	return true
}

func (e Emitter) stockBufioLineFixture() *stockBufioLineFixture {
	q := e.c.stockExternalUnit
	if q == nil || q.pkg != e.p || q.bufioConstruction == nil || !e.test || e.example || e.genericName != "" {
		return nil
	}
	return q.bufioConstruction.lineFixture
}

func (e Emitter) stockBufioLineFixtureType(t types.Type) string {
	q := e.stockBufioLineFixture()
	if q == nil || t == nil {
		return ""
	}
	switch {
	case types.Identical(t, q.item):
		return "crate::go_native_bufio::StockReadLineWant"
	case types.Identical(t, q.entry):
		return "crate::go_native_bufio::StockReadLineCase"
	case types.Identical(t, q.table):
		e.c.usesSlice = true
		return "crate::go_slice::Slice<crate::go_native_bufio::StockReadLineCase>"
	case types.Identical(t, q.wants):
		e.c.usesSlice = true
		return "crate::go_slice::Slice<crate::go_native_bufio::StockReadLineWant>"
	}
	return ""
}

func (e Emitter) stockBufioLineFixtureGlobal(v *types.Var, decl *ast.ValueSpec) (string, string) {
	q := e.stockBufioLineFixture()
	if q == nil || q.binding != v || q.value != decl {
		return "", ""
	}
	e.markStreamIO(bufferedReader)
	e.c.usesSlice = true
	nameGo := name(v.Name())
	symbol := "_g_stock_bufio_lines_" + nameGo
	var into strings.Builder
	fmt.Fprintf(&into, "std::thread_local! { pub(crate) static %s: crate::go_slice::Slice<crate::go_native_bufio::StockReadLineCase> = crate::go_slice::Slice::literal(vec![\n", symbol)
	for _, row := range q.rows {
		fmt.Fprintf(&into, "crate::go_native_bufio::StockReadLineCase {g_input: %s, g_expect: crate::go_slice::Slice::literal(vec![\n",
			e.eval(row.input, types.Typ[types.String]))
		for _, point := range row.items {
			e.c.noteByteContentsArgument(point.bytes)
			fmt.Fprintf(&into, "crate::go_native_bufio::StockReadLineWant {g_line: %s, g_isPrefix: %s, g_err: %s},\n",
				e.eval(point.bytes, types.NewSlice(types.Typ[types.Byte])), e.eval(point.prefix, types.Typ[types.Bool]),
				e.eval(point.err, types.Universe.Lookup("error").Type()))
		}
		into.WriteString("])},\n")
	}
	into.WriteString("]); }\n")
	return into.String(), symbol + " as " + nameGo
}

const stockBufioLineFixtureNative = `
#[derive(Clone, Debug, Default)]
pub(crate) struct StockReadLineWant {
    pub(crate) g_line: Slice<u8>,
    pub(crate) g_isPrefix: bool,
    pub(crate) g_err: GError,
}
#[derive(Clone, Debug, Default)]
pub(crate) struct StockReadLineCase {
    pub(crate) g_input: Str,
    pub(crate) g_expect: Slice<StockReadLineWant>,
}
`
