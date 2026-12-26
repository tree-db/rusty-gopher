package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

// A fresh private value-record snapshot of an ordinary string-keyed map.
// The source writer retains the original make, fill, indexed sort and range;
// this proof does not synthesize the JSON object or bypass its output loop.
type closedEncoderMapSnapshot struct {
	function *types.Func
	record   *types.Named
	fields   *types.Struct
	makeCall *ast.CallExpr
	fill     *ast.RangeStmt
	out      *ast.RangeStmt
	store    *ast.IndexExpr
	read     [2]*ast.IndexExpr
	sortCall *ast.CallExpr
	sortRole *indexedSortSliceSite
	// Numeric make failure precedes every fill/comparison. Host OOM remains
	// outside the recoverable domain, as in the pinned Go runtime.
	goMaxElements int64
}

func encoderOrdinaryObject(t types.Type) *types.Map {
	if t == nil {
		return nil
	}
	m, _ := types.Unalias(t).(*types.Map)
	if m == nil || !types.Identical(m.Key(), types.Typ[types.String]) || !exactRecursiveEmptyInterface(m.Elem()) {
		return nil
	}
	return m
}

func encoderSnapshotDecl(s ast.Stmt, keyword token.Token) ast.Spec {
	decl, _ := s.(*ast.DeclStmt)
	if decl == nil {
		return nil
	}
	g, _ := decl.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != keyword || len(g.Specs) != 1 {
		return nil
	}
	return g.Specs[0]
}

func encoderSnapshotVar(info *types.Info, x ast.Expr, def bool) *types.Var {
	v, _ := logicalID(info, x, def).(*types.Var)
	return v
}

// All handle/header/coordinate uses in this method are independently
// enumerated. In particular, the first range cannot change the map, let the
// fresh data header escape, break early, or hold a row borrow across Compare.
func proveClosedEncoderMapSnapshot(p *Package, fn *types.Func, body *ast.BlockStmt) *closedEncoderMapSnapshot {
	if p == nil || p.Type == nil || p.Info == nil || fn == nil || fn.Pkg() != p.Type ||
		body == nil || len(body.List) != 8 {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 {
		return nil
	}
	return proveClosedEncoderMapSnapshotWindow(p,fn,body,1,nil)
}

// Both encoders can retain the same typed six-statement snapshot window
// but their real surrounding effects and result signatures are different.
// Only the caller's independently checked window and the exact additional
// immutable len read are allowed; all source map/header uses in the
// *entire* original method remain subject to the census below.
func proveClosedEncoderMapSnapshotWindow(p *Package, fn *types.Func, body *ast.BlockStmt,
	start int, additionalLength *ast.CallExpr) *closedEncoderMapSnapshot {
	if p == nil || p.Type == nil || p.Info == nil || fn == nil || fn.Pkg() != p.Type ||
		body == nil || start < 0 || start > len(body.List)-6 {
		return nil
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || sig.Variadic() || sig.Params().Len() != 1 {
		return nil
	}
	m := sig.Params().At(0)
	if encoderOrdinaryObject(m.Type()) == nil {
		return nil
	}
	b, info := body.List[start:start+6], p.Info
	declaration, _ := encoderSnapshotDecl(b[0], token.TYPE).(*ast.TypeSpec)
	if declaration == nil || declaration.Assign.IsValid() || declaration.TypeParams != nil {
		return nil
	}
	if _, direct := declaration.Type.(*ast.StructType); !direct {
		return nil
	}
	o, _ := info.Defs[declaration.Name].(*types.TypeName)
	if o == nil || o.Pkg() != p.Type || o.Parent() == p.Type.Scope() {
		return nil
	}
	record, _ := types.Unalias(o.Type()).(*types.Named)
	if record == nil || record.TypeParams().Len() != 0 || types.NewMethodSet(types.NewPointer(record)).Len() != 0 {
		return nil
	}
	fields, _ := record.Underlying().(*types.Struct)
	if fields == nil || fields.NumFields() != 2 ||
		!types.Identical(fields.Field(0).Type(), types.Typ[types.String]) ||
		!exactRecursiveEmptyInterface(fields.Field(1).Type()) {
		return nil
	}
	for i := 0; i < fields.NumFields(); i++ {
		f := fields.Field(i)
		if f.Embedded() || f.Name() == "_" || fields.Tag(i) != "" {
			return nil
		}
	}
	data, makeCall := logicalInitCall(info, b[1])
	if data == nil || makeCall == nil || makeCall.Ellipsis.IsValid() || len(makeCall.Args) != 2 ||
		logicalID(info, makeCall.Fun, false) != types.Universe.Lookup("make") ||
		!info.Types[makeCall.Args[0]].IsType() || logicalSliceElement(data.Type()) != record ||
		!types.Identical(info.TypeOf(makeCall), data.Type()) {
		return nil
	}
	length := logicalCall(makeCall.Args[1])
	if length == nil || len(length.Args) != 1 || logicalID(info, length.Fun, false) != types.Universe.Lookup("len") ||
		logicalID(info, length.Args[0], false) != m {
		return nil
	}
	init, _ := encoderSnapshotDecl(b[2], token.VAR).(*ast.ValueSpec)
	if init == nil || init.Type == nil || len(init.Names) != 1 || len(init.Values) != 0 {
		return nil
	}
	cursor, _ := info.Defs[init.Names[0]].(*types.Var)
	if cursor == nil || !types.Identical(cursor.Type(), types.Typ[types.Int]) {
		return nil
	}
	fill, _ := b[3].(*ast.RangeStmt)
	if fill == nil || fill.Tok != token.DEFINE || len(fill.Body.List) != 2 || logicalID(info, fill.X, false) != m {
		return nil
	}
	key, value := encoderSnapshotVar(info, fill.Key, true), encoderSnapshotVar(info, fill.Value, true)
	save, _ := fill.Body.List[0].(*ast.AssignStmt)
	advance, _ := fill.Body.List[1].(*ast.IncDecStmt)
	if key == nil || value == nil || save == nil || save.Tok != token.ASSIGN ||
		len(save.Lhs) != 1 || len(save.Rhs) != 1 || advance == nil || advance.Tok != token.INC ||
		logicalID(info, advance.X, false) != cursor {
		return nil
	}
	store, _ := ast.Unparen(save.Lhs[0]).(*ast.IndexExpr)
	lit, _ := ast.Unparen(save.Rhs[0]).(*ast.CompositeLit)
	if store == nil || logicalID(info, store.X, false) != data || logicalID(info, store.Index, false) != cursor ||
		lit == nil || info.TypeOf(lit) != record || len(lit.Elts) != 2 ||
		logicalID(info, lit.Elts[0], false) != key || logicalID(info, lit.Elts[1], false) != value {
		return nil
	}
	sortStmt, _ := b[4].(*ast.ExprStmt)
	if sortStmt == nil {
		return nil
	}
	sortCall := logicalCall(sortStmt.X)
	if exactEncoderForeignFunc(info, sortCall, "sort", "Slice") == nil || len(sortCall.Args) != 2 ||
		logicalID(info, sortCall.Args[0], false) != data {
		return nil
	}
	less, _ := ast.Unparen(sortCall.Args[1]).(*ast.FuncLit)
	if less == nil || less.Body == nil || len(less.Body.List) != 1 {
		return nil
	}
	cb, _ := info.TypeOf(less).(*types.Signature)
	ret, _ := less.Body.List[0].(*ast.ReturnStmt)
	if cb == nil || cb.Variadic() || cb.Params().Len() != 2 || cb.Results().Len() != 1 ||
		!types.Identical(cb.Results().At(0).Type(), types.Typ[types.Bool]) ||
		ret == nil || len(ret.Results) != 1 {
		return nil
	}
	cmp, _ := ast.Unparen(ret.Results[0]).(*ast.BinaryExpr)
	if cmp == nil || cmp.Op != token.LSS {
		return nil
	}
	role := &indexedSortSliceSite{data: data, less: less}
	var reads [2]*ast.IndexExpr
	for at, x := range [2]ast.Expr{cmp.X, cmp.Y} {
		index := cb.Params().At(at)
		if !types.Identical(index.Type(), types.Typ[types.Int]) {
			return nil
		}
		selected, field := logicalSelector(info, x, types.FieldVal, nil)
		if selected == nil || field.Indirect() || field.Obj() != fields.Field(0) || field.Recv() != record {
			return nil
		}
		row, _ := ast.Unparen(selected.X).(*ast.IndexExpr)
		if row == nil || logicalID(info, row.X, false) != data || logicalID(info, row.Index, false) != index {
			return nil
		}
		role.index[at], reads[at] = index, row
	}
	out, _ := b[5].(*ast.RangeStmt)
	if out == nil || out.Tok != token.DEFINE || logicalID(info, out.X, false) != data ||
		encoderSnapshotVar(info, out.Key, true) == nil || encoderSnapshotVar(info, out.Value, true) == nil {
		return nil
	}
	uses := make(map[*ast.Ident]bool)
	for _, x := range []ast.Expr{
		store.X, store.Index, advance.X, length.Args[0], fill.X, sortCall.Args[0], out.X, reads[0].X, reads[1].X,
	} {
		id, _ := ast.Unparen(x).(*ast.Ident)
		if id == nil {
			return nil
		}
		uses[id] = true
	}
	if additionalLength != nil {
		if additionalLength == length || additionalLength.Ellipsis.IsValid() ||
			len(additionalLength.Args)!=1 || logicalID(info,additionalLength.Fun,false)!=types.Universe.Lookup("len") ||
			logicalID(info,additionalLength.Args[0],false)!=m {
			return nil
		}
		id,_:=ast.Unparen(additionalLength.Args[0]).(*ast.Ident)
		inBody:=false
		for n:=range ast.Preorder(body) { inBody=inBody||n==additionalLength }
		if id==nil || !inBody || uses[id] { return nil }
		uses[id]=true
	}
	valid := true
	ast.Inspect(body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		if id, ok := n.(*ast.Ident); ok {
			switch info.Uses[id] {
			case data, cursor, m:
				valid = uses[id]
			}
		}
		return valid
	})
	if !valid || !logicalCloseTypeUses(p, record, []ast.Expr{makeCall.Args[0], lit.Type}) {
		return nil
	}
	// This arithmetic is qualified only by the existing pinned Go linux/amd64
	// phase. Go's makeslice checks element storage against maxAlloc, which is
	// 1<<48 on that profile. Same-type interface value widths are Go sizes,
	// never Rust's layout. Allocation failure is not an index proof.
	sizes := types.SizesFor("gc", "amd64")
	if sizes == nil || sizes.Sizeof(record) != 32 {
		return nil
	}
	return &closedEncoderMapSnapshot{
		function: fn, record: record, fields: fields, makeCall: makeCall, fill: fill, out: out,
		store: store, read: reads, sortCall: sortCall, sortRole: role, goMaxElements: (1 << 48) / 32,
	}
}

func (s *closedEncoderMapSnapshot) provesIndex(n *ast.IndexExpr) bool {
	// Only with the source map in the proven ordinary single-owner data
	// domain: no shared mutation between len and the pure range. The range
	// writes each of n rows once; the exact sorter supplies two in-range
	// indices for every Less invocation. No other indices are certified.
	return s != nil && (n == s.store || n == s.read[0] || n == s.read[1])
}

// This is deliberately called only by the prepared writer phase at its exact
// make site. The runtime tag is the same one its Preview catches and its
// terminal path understands; no generic make, allocation or recover change.
func (e Emitter) renderClosedEncoderMapMake(n *ast.CallExpr, s *closedEncoderMapSnapshot) string {
	if s == nil || n != s.makeCall {
		return ""
	}
	e.c.usesTerminalTextPanic = true
	size := e.eval(n.Args[1], types.Typ[types.Int])
	ty := e.valueType(e.p.Info.TypeOf(n), n)
	return fmt.Sprintf("{ let _g_enc_len = %s; if _g_enc_len < 0 || _g_enc_len > %d { crate::go_terminal_text_panic::raise(b\"runtime error: makeslice: len out of range\"); } <%s>::make(_g_enc_len as usize, None) }",
		size, s.goMaxElements, ty)
}

func (e Emitter) renderClosedEncoderMapSort(n *ast.CallExpr, s *closedEncoderMapSnapshot) string {
	if s == nil || n != s.sortCall {
		return ""
	}
	// Use the existing exact Go pdqsort and sorter provenance path. This
	// local record's scalar key is the original predicate, not a rewrite or
	// an ownership wide grant to other local records or arbitrary callbacks.
	return e.emitIndexedSortSlice(n, s.sortRole)
}

func (e Emitter) closedEncoderSnapshotRecord(t *types.Named) *closedEncoderMapSnapshot {
	if t != nil && e.c != nil {
		if w := e.closedEncoderWriterPlan(); w != nil && w.panics != nil && w.panics.mapSnapshot != nil && w.panics.mapSnapshot.record == t {
			return w.panics.mapSnapshot
		}
		if r:=e.nativeCLIEncoderMapInstalled(); r!=nil && r.source.snapshot.record==t {
			return r.source.snapshot
		}
	}
	return nil
}

func (e Emitter) closedEncoderSnapshotDecl(g *ast.GenDecl) bool {
	if e.p == nil || e.p.Info == nil || g == nil || g.Tok != token.TYPE || len(g.Specs) != 1 {
		return false
	}
	d, _ := g.Specs[0].(*ast.TypeSpec)
	if d == nil || e.p.Info.Defs[d.Name] == nil {
		return false
	}
	t, _ := e.p.Info.Defs[d.Name].Type().(*types.Named)
	return e.closedEncoderSnapshotRecord(t) != nil
}

func (e Emitter) emitClosedEncoderSnapshot(n *ast.CallExpr) string {
	if e.c == nil {
		return ""
	}
	w := e.closedEncoderWriterPlan()
	if w == nil || w.panics == nil || w.panics.mapSnapshot == nil {
		if r:=e.nativeCLIEncoderMapInstalled(); r!=nil {
			s:=r.source.snapshot
			if n==s.makeCall { return e.renderClosedEncoderMapMake(n,s) }
			if n==s.sortCall { return e.renderClosedEncoderMapSort(n,s) }
		}
		return ""
	}
	s := w.panics.mapSnapshot
	if r := w.panics.mapRender; r != nil && (n == s.makeCall || n == s.sortCall) {
		if w.encoderSortBinding != r.source || !r.source.matchesRenderedDomain(e.c,w.init,w.panics) {
			e.reject(n,"closed encoder map snapshot lost the actual stable native sort window")
		}
	}
	if n == s.makeCall {
		return e.renderClosedEncoderMapMake(n, s)
	}
	return e.renderClosedEncoderMapSort(n, s)
}

var encoderMapSnapshotRuntimeSources = map[string]string{
	"src/runtime/error.go": "138957e6d2a126af0d6b2d032466fbe2bc3c95bb57b058a00987e814b2385e1f",
	"src/runtime/malloc.go": "67e74184452cc6cb5bedee04fbbd6f395822e1cffbb4f91ad4a484796d7f021f",
	"src/runtime/slice.go": "90e3cf05f3c055780fe5b8b9b1cdda27dbc5a4956c49c152fd8935b0c96375e0",
}
