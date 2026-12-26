package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

func testRuneMatrix(t types.Type) bool {
	return t != nil && types.Identical(t, types.NewSlice(types.NewSlice(types.Typ[types.Int32])))
}

// Read-only test fixtures may contain an anonymous flat row of
// exact scalar values including binary64. Thread-local Rust storage is
// observationally sound only for the same checked read/range subset
// as other table fixtures. Keep reference-bearing types out.
func floatScalarTestTable(t types.Type) *types.Struct {
	s, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return nil
	}
	row, ok := types.Unalias(s.Elem()).(*types.Struct)
	if !ok {
		return nil
	}
	floats := false
	for i := 0; i < row.NumFields(); i++ {
		f := row.Field(i)
		if f.Embedded() || f.Name() == "_" || row.Tag(i) != "" {
			return nil
		}
		if types.Identical(f.Type(), types.Typ[types.Float64]) {
			floats = true
		} else if testPrintScalar(f.Type()) == nil {
			return nil
		}
	}
	if !floats {
		return nil
	}
	return row
}

func runeTableType(t types.Type) *types.Struct {
	s, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return nil
	}
	row, ok := types.Unalias(s.Elem()).(*types.Struct)
	if !ok {
		return nil
	}
	matrix := false
	for i := 0; i < row.NumFields(); i++ {
		f := row.Field(i)
		if f.Embedded() || f.Name() == "_" || row.Tag(i) != "" {
			return nil
		}
		if testRuneMatrix(f.Type()) {
			matrix = true
			continue
		}
		scalar, ok := types.Unalias(f.Type()).(*types.Basic)
		if !ok || scalar.Kind() == types.Uintptr || scalar.Info()&(types.IsString|types.IsInteger|types.IsBoolean) == 0 {
			return nil
		}
	}
	if !matrix {
		return nil
	}
	return row
}

// A nested string table can use a named row (as regular scalar test
// tables do), but its string-slice fields may never escape mutable aliases.
func stringTableType(t types.Type) *types.Struct {
	s, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return nil
	}
	r, ok := s.Elem().Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	nested := false
	for i := 0; i < r.NumFields(); i++ {
		f := r.Field(i)
		if f.Embedded() || f.Name() == "_" || r.Tag(i) != "" {
			return nil
		}
		if testStringSlice(f.Type()) {
			nested = true
		} else if testPrintScalar(f.Type()) == nil {
			return nil
		}
	}
	if !nested {
		return nil
	}
	return r
}

// Nested byte tables are private test data. Both their construction
// and each use are checked before emitting the per-thread Rust fixture.
func byteTestTableType(t types.Type) *types.Struct {
	q, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return nil
	}
	row, ok := q.Elem().Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	hasBytes := false
	for i := 0; i < row.NumFields(); i++ {
		f := row.Field(i)
		if f.Embedded() || f.Name() == "_" || row.Tag(i) != "" {
			return nil
		}
		if goBytes(f.Type()) {
			hasBytes = true
		} else if testPrintScalar(f.Type()) == nil || goFloat32(f.Type()) || goFloat64(f.Type()) {
			return nil
		}
	}
	if !hasBytes {
		return nil
	}
	return row
}

// Exact test fixture errors are nil, existing read-only singleton errors,
// or a recognized comparable scalar Error value. No constructor or
// arbitrary out-of-package value may run while a lazy fixture is built.
func testErrorRowType(r *types.Struct) bool {
	hasError := false
	for i := 0; i < r.NumFields(); i++ {
		f := r.Field(i)
		if f.Embedded() || f.Name() == "_" || r.Tag(i) != "" {
			return false
		}
		if goError(f.Type()) {
			hasError = true
		} else if testPrintScalar(f.Type()) == nil {
			return false
		}
	}
	return hasError
}

func testErrorTableType(t types.Type) *types.Struct {
	q, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return nil
	}
	r, ok := q.Elem().Underlying().(*types.Struct)
	if !ok || !testErrorRowType(r) {
		return nil
	}
	return r
}

// Trace the actual selected declaration. A stable package error gives
// the same identity to the test table and the function returning it;
// rebinds are independently rejected by the ordinary emitter.
func (e Emitter) fixtureErrorSingleton(v *types.Var) bool {
	p := e.c.pkgs[v.Pkg().Path()]
	if p == nil {
		return false
	}
	for _, file := range p.Files {
		for _, decl := range file.Decls {
			d, ok := decl.(*ast.GenDecl)
			if !ok || d.Tok != token.VAR {
				continue
			}
			for _, item := range d.Specs {
				s := item.(*ast.ValueSpec)
				if len(s.Names) != 1 || p.Info.Defs[s.Names[0]] != v || len(s.Values) != 1 {
					continue
				}
				n, ok := ast.Unparen(s.Values[0]).(*ast.CallExpr)
				if !ok || len(n.Args) != 1 || n.Ellipsis.IsValid() || p.Info.Types[n.Args[0]].Value == nil {
					return false
				}
				f := e.c.standardImportedFunc(p, n)
				return f != nil && f.Pkg().Path() == "errors" && f.Name() == "New"
			}
		}
	}
	return false
}

func (e Emitter) constantErrorRows(s *ast.ValueSpec, row *types.Struct) bool {
	if len(s.Values) != 1 {
		return false
	}
	l, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
	if !ok {
		return false
	}
	info := e.p.Info
	for _, v := range l.Elts {
		rec, ok := ast.Unparen(v).(*ast.CompositeLit)
		if !ok || !types.Identical(info.TypeOf(rec).Underlying(), row) {
			return false
		}
		for i, item := range rec.Elts {
			var field *types.Var
			if kv, ok := item.(*ast.KeyValueExpr); ok {
				id, _ := kv.Key.(*ast.Ident)
				field, _ = info.ObjectOf(id).(*types.Var)
				item = kv.Value
			} else if i < row.NumFields() {
				field = row.Field(i)
			}
			if field == nil {
				return false
			}
			if !goError(field.Type()) {
				if !e.constantTestString(item) && info.Types[item].Value == nil {
					return false
				}
			} else {
				if e.nilLiteral(item) {
					continue
				}
				if global := e.globalVar(item); global != nil && goError(global.Type()) && e.fixtureErrorSingleton(global) {
					continue // emitter only admits stable package error values
				}
				if info.Types[item].Value == nil || e.taggedErrorPlan(info.TypeOf(item)) == nil {
					return false
				}
			}
		}
	}
	return true
}

// Static string slices of constant text (raw literals commonly drop their
// opening newline). A proof of both integer bounds avoids lazy panicking
// initializers in the emitted thread-local table.
func (e Emitter) constantTestString(x ast.Expr) bool {
	info := e.p.Info
	if v := info.Types[x].Value; v != nil {
		return v.Kind() == constant.String
	}
	s, ok := ast.Unparen(x).(*ast.SliceExpr)
	if !ok || s.Slice3 {
		return false
	}
	v := info.Types[s.X].Value
	if v == nil || v.Kind() != constant.String {
		return false
	}
	size := int64(len(constant.StringVal(v)))
	bound := func(x ast.Expr, def int64) (int64, bool) {
		if x == nil {
			return def, true
		}
		v := info.Types[x].Value
		if v == nil || v.Kind() != constant.Int {
			return 0, false
		}
		return constant.Int64Val(v)
	}
	lo, lok := bound(s.Low, 0)
	hi, hik := bound(s.High, size)
	return lok && hik && lo >= 0 && lo <= hi && hi <= size
}

func (e Emitter) constantRuneRows(s *ast.ValueSpec, row *types.Struct) bool {
	if len(s.Values) != 1 {
		return false
	}
	l, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
	if !ok {
		return false
	}
	info := e.p.Info
	byteTable := byteTestTableType(info.TypeOf(l)) != nil
	for _, item := range l.Elts {
		rec, ok := ast.Unparen(item).(*ast.CompositeLit)
		if !ok || !types.Identical(info.TypeOf(rec).Underlying(), row) {
			return false
		}
		for _, elt := range rec.Elts {
			if kv, ok := elt.(*ast.KeyValueExpr); ok {
				elt = kv.Value
			}
			if info.Types[elt].Value != nil || e.constantTestString(elt) {
				continue
			}
			if byteTable && e.nilLiteral(elt) {
				continue
			}
			mat, ok := ast.Unparen(elt).(*ast.CompositeLit)
			if ok && byteTable && goBytes(info.TypeOf(mat)) {
				for _, item := range mat.Elts {
					v := info.Types[item].Value
					if v == nil || v.Kind() != constant.Int {
						return false
					}
				}
				continue
			}
			if ok && testStringSlice(info.TypeOf(mat)) {
				for _, item := range mat.Elts {
					v := item
					if kv, ok := item.(*ast.KeyValueExpr); ok {
						v = kv.Value
					}
					if !e.constantTestString(v) {
						return false
					}
				}
				continue
			}
			if !ok || !testRuneMatrix(info.TypeOf(mat)) {
				return false
			}
			for _, item := range mat.Elts {
				sl, ok := ast.Unparen(item).(*ast.CompositeLit)
				if !ok || !testRuneSlice(info.TypeOf(sl)) {
					return false
				}
				for _, r := range sl.Elts {
					if info.Types[r].Value == nil {
						return false
					}
				}
			}
		}
	}
	return true
}

// These tables are per-thread in emitted Rust. Permit only fresh
// iteration-local row copies and typed readonly uses of their nested slices:
// no alias can escape or mutate the table. This is not general global slices.
func (c *Compiler) collectTestRuneRows() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p, test: true}
		for _, file := range p.Files {
			if !strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				d, ok := decl.(*ast.GenDecl)
				if !ok || d.Tok != token.VAR {
					continue
				}
				for _, raw := range d.Specs {
					s := raw.(*ast.ValueSpec)
					if len(s.Names) != 1 {
						continue
					}
					v, ok := p.Info.Defs[s.Names[0]].(*types.Var)
					if !ok {
						continue
					}
					// An original selected FMA table is owned by the
					// more precise external-math loader and renderer.
					// Its checked eager math calls are not literal-only.
					if c.stockExternalMath.ownsOriginalFMATable(p, v, s) {
						continue
					}
					// The exact original split unit has already proved the
					// ordered immutable input snapshots, row declaration and
					// sole live range. Its table includes typed nil and reads
					// of earlier checked global strings, not only literals.
					if c.stockExternalStrings.ownsOriginalSplitTable(c, p, v, s) {
						continue
					}
					row, label := runeTableType(v.Type()), "nested rune"
					if row == nil {
						row, label = stringTableType(v.Type()), "nested string"
					}
					if row == nil {
						row, label = floatScalarTestTable(v.Type()), "flat binary64"
					}
					if row == nil {
						row, label = testErrorTableType(v.Type()), "flat error"
					}
					if row == nil && len(s.Values) == 1 {
						if lit, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit); ok && len(lit.Elts) != 0 {
							row, label = byteTestTableType(v.Type()), "nested byte"
						}
					}
					if row == nil {
						continue
					}
					literal := e.constantRuneRows
					if label == "flat error" {
						literal = e.constantErrorRows
					}
					if ast.IsExported(v.Name()) || !literal(s, row) {
						c.bad(s.Pos(), "test-rune-table", label+" table requires one private constant-literal test binding")
					}
					if c.testRuneTables == nil {
						c.testRuneTables = map[*types.Var]bool{}
					}
					c.testRuneTables[v] = true
					if label == "nested byte" {
						c.testFixtureReadOrder = true
					}
					if label == "flat error" {
						if c.testErrorRows == nil {
							c.testErrorRows = map[*types.Struct]bool{}
						}
						c.testErrorRows[row] = true
					}
					if label == "flat binary64" {
						c.floatTestRows = true
					}
				}
			}
		}
	}
	if len(c.testRuneTables) == 0 {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			e.verifyTestRuneRowUses(file)
		}
	}
}
func outerRuneRowExpr(x ast.Expr, parents map[ast.Node]ast.Node) ast.Expr {
	for {
		p, ok := parents[x].(*ast.ParenExpr)
		if !ok {
			return x
		}
		x = p
	}
}
func (e Emitter) verifyTestRuneRowUses(file *ast.File) {
	parents := map[ast.Node]ast.Node{}
	var stack []ast.Node
	rows := map[*types.Var]bool{}
	extendedRows := map[*types.Var]bool{}
	info := e.p.Info
	ast.Inspect(file, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return false
		}
		if len(stack) > 0 {
			parents[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	noteRange := func(r *ast.RangeStmt, extended bool) {
		if r.Value == nil {
			return
		}
		dst, ok := r.Value.(*ast.Ident)
		if !ok {
			e.c.bad(r.Value.Pos(), "test-rune-table", "nested rune table needs a fresh row name")
		}
		if dst.Name == "_" {
			return
		}
		row, ok := info.Defs[dst].(*types.Var)
		if !ok {
			e.c.bad(dst.Pos(), "test-rune-table", "nested rune table needs a fresh row variable")
		}
		rows[row] = true
		if extended {
			extendedRows[row] = true
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := info.Uses[id].(*types.Var)
		if !ok || !e.c.testRuneTables[v] {
			return true
		}
		expression := outerRuneRowExpr(id, parents)
		if r, ok := parents[expression].(*ast.RangeStmt); ok && r.X == expression && r.Tok == token.DEFINE {
			noteRange(r, false)
			return true
		}
		if ranges, ok := e.extendedTestByteRows(file, expression, v, parents); ok {
			for _, r := range ranges {
				noteRange(r, true)
			}
			return true
		}
		e.c.bad(id.Pos(), "test-rune-table", "nested rune table may only be ranged with fresh local variables or safely extended for a fresh range")
		return false
	})
	ast.Inspect(file, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		v, ok := info.Uses[id].(*types.Var)
		if !ok || !rows[v] {
			return true
		}
		x := outerRuneRowExpr(id, parents)
		sel, ok := parents[x].(*ast.SelectorExpr)
		if !ok || sel.X != x || info.Selections[sel] == nil || info.Selections[sel].Kind() != types.FieldVal {
			e.c.bad(id.Pos(), "test-rune-table", "nested rune test rows must not escape as values")
		}
		x = outerRuneRowExpr(sel, parents)
		for {
			ix, ok := parents[x].(*ast.IndexExpr)
			if !ok || ix.X != x {
				break
			}
			x = outerRuneRowExpr(ix, parents)
		}
		if e.runeRowRead(x, parents[x]) || extendedRows[v] && e.readonlyExtendedByteSnapshot(x, parents[x]) {
			return true
		}
		if goBytes(e.p.Info.TypeOf(sel)) {
			e.c.bad(x.Pos(), "test-rune-table", "nested byte test row permits only value reads, len/cap, typed bytes.Equal, and direct test diagnostics")
		}
		if testStringSlice(e.p.Info.TypeOf(x)) {
			e.c.bad(x.Pos(), "test-rune-table", "nested string test row permits only value reads, len/cap, and range of string fields")
		}
		e.c.bad(x.Pos(), "test-rune-table", "nested rune test row permits only value reads, len/cap, and direct test diagnostics")
		return false
	})
}

// A direct variadic consumer of immutable strings may observe a nested
// test slice only when its exact typed declaration never retains the slice
// or writes its backing slots. An ordinary string copied by range is safe.
func (e Emitter) readonlyTestStringSpread(x ast.Expr, call *ast.CallExpr) bool {
	if len(call.Args) == 0 || call.Args[len(call.Args)-1] != x || !testStringSlice(e.p.Info.TypeOf(x)) {
		return false
	}
	var callee *types.Func
	switch target := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		callee, _ = e.p.Info.ObjectOf(target).(*types.Func)
	case *ast.SelectorExpr:
		if e.p.Info.Selections[target] == nil {
			callee, _ = e.p.Info.ObjectOf(target.Sel).(*types.Func)
		}
	}
	if callee == nil || callee.Pkg() == nil {
		return false
	}
	sig := callee.Type().(*types.Signature)
	if !sig.Variadic() || sig.Recv() != nil || sig.TypeParams().Len() != 0 {
		return false
	}
	slot := sig.Params().At(sig.Params().Len() - 1)
	p := e.c.pkgs[callee.Pkg().Path()]
	if p == nil || !testStringSlice(slot.Type()) {
		return false
	}
	for _, file := range p.Files {
		for _, item := range file.Decls {
			decl, ok := item.(*ast.FuncDecl)
			if !ok || decl.Body == nil || p.Info.ObjectOf(decl.Name) != callee {
				continue
			}
			safe := true
			var ancestors []ast.Node
			ast.Inspect(decl.Body, func(n ast.Node) bool {
				if n == nil {
					ancestors = ancestors[:len(ancestors)-1]
					return true
				}
				if id, ok := n.(*ast.Ident); ok && p.Info.Uses[id] == slot {
					i := len(ancestors) - 1
					var selected ast.Expr = id
					for i >= 0 {
						a, ok := ancestors[i].(*ast.ParenExpr)
						if !ok {
							break
						}
						selected, i = a, i-1
					}
					if i < 0 {
						safe = false
					} else {
						switch a := ancestors[i].(type) {
						case *ast.RangeStmt:
							safe = safe && a.X == selected && a.Tok != token.ASSIGN
						case *ast.CallExpr:
							f, ok := ast.Unparen(a.Fun).(*ast.Ident)
							safe = safe && ok && len(a.Args) == 1 && a.Args[0] == selected &&
								(p.Info.ObjectOf(f) == types.Universe.Lookup("len") || p.Info.ObjectOf(f) == types.Universe.Lookup("cap"))
						default:
							safe = false
						}
						for _, at := range ancestors[:i+1] {
							if _, nested := at.(*ast.FuncLit); nested {
								safe = false
							}
						}
					}
				}
				ancestors = append(ancestors, n)
				return true
			})
			return safe
		}
	}
	return false
}
func (e Emitter) runeRowRead(x ast.Expr, parent ast.Node) bool {
	t := e.p.Info.TypeOf(x)
	switch n := parent.(type) {
	case *ast.AssignStmt:
		for _, lhs := range n.Lhs {
			if lhs == x {
				return false
			}
		}
	case *ast.IncDecStmt:
		if n.X == x {
			return false
		}
	case *ast.RangeStmt:
		if n.Key == x || n.Value == x {
			return false
		}
		if n.X == x && testStringSlice(t) {
			return true // each ranged element is a copied immutable string
		}
	case *ast.UnaryExpr:
		if n.Op == token.AND {
			return false
		}
	}
	if _, ok := types.Unalias(t).(*types.Basic); ok {
		return true
	}
	if goError(t) {
		// An error interface is copied by value into a fresh local slot.
		// The admitted fixture values cannot expose a mutable record;
		// rebinding the new slot therefore cannot change the row.
		if a, ok := parent.(*ast.AssignStmt); ok && a.Tok == token.DEFINE && len(a.Rhs) == 1 && a.Rhs[0] == x && len(a.Lhs) == 1 {
			id, ok := a.Lhs[0].(*ast.Ident)
			if ok {
				local, _ := e.p.Info.Defs[id].(*types.Var)
				if local != nil && id.Name != "_" && goError(local.Type()) {
					e.c.testFixtureReadOrder = true
					return true
				}
			}
		}
		if op, ok := parent.(*ast.BinaryExpr); ok {
			return op.Op == token.EQL || op.Op == token.NEQ
		}
	}
	call, ok := parent.(*ast.CallExpr)
	if !ok {
		return false
	}
	if call.Ellipsis.IsValid() {
		return e.readonlyTestStringSpread(x, call)
	}
	info := e.p.Info
	if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok {
		if fn, ok := info.Uses[id].(*types.Builtin); ok && (fn.Name() == "len" || fn.Name() == "cap") {
			return len(call.Args) == 1 && call.Args[0] == x
		}
	}
	if exactFixtureBytes(t) && len(call.Args) == 2 && call.Args[0] == x &&
		types.Identical(types.Default(info.TypeOf(call.Args[1])), types.Typ[types.Int]) &&
		exactFixtureBytes(info.TypeOf(call)) {
		if f := e.c.standardImportedFunc(e.p, call); f != nil && f.Pkg().Path() == "bytes" &&
			f.Name() == "Repeat" && f.Pkg().Scope().Lookup(f.Name()) == f {
			// bytes.Repeat consumes contents and allocates an independent
			// result; it cannot mutate or retain the frozen input header.
			e.c.testFixtureReadOrder = true
			return true
		}
	}
	if exactFixtureBytes(t) && e.readonlyTestByteArgument(x, call) {
		return true
	}
	if goBytes(t) && e.c.pkgs["bytes"] == nil {
		f := e.c.standardImportedFunc(e.p, call)
		if f != nil && f.Pkg().Path() == "bytes" && f.Name() == "Equal" {
			return len(call.Args) == 2 && (call.Args[0] == x || call.Args[1] == x)
		}
	}
	if !testRuneSlice(t) && !testStringSlice(t) && !goError(t) && !goBytes(t) {
		return false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || e.c.pkgs["testing"] != nil {
		return false
	}
	m := info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || m.Obj().Pkg() == nil || m.Obj().Pkg().Path() != "testing" ||
		(m.Obj().Name() != "Errorf" && m.Obj().Name() != "Fatalf") {
		return false
	}
	pt, ok := types.Unalias(m.Recv()).(*types.Pointer)
	if !ok {
		return false
	}
	st, ok := types.Unalias(pt.Elem()).(*types.Named)
	if !ok || st.Obj().Pkg() == nil || st.Obj().Pkg().Path() != "testing" || st.Obj().Name() != "T" {
		return false
	}
	for i, a := range call.Args {
		if i > 0 && a == x {
			return true
		}
	}
	return false
}
