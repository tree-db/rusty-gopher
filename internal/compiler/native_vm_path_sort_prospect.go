package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"strconv"
)

// The original pure map range fills one fresh private row per key. This
// lexical proof binds the stock comparator's two exact string assertions
// to those rows. It does not itself prove an external input cannot mutate
// the same Go map between length read and range.
type nativeVMMapKeySort struct {
	call, makeCall *ast.CallExpr
	fill           *ast.RangeStmt
	data, m, key   *types.Var
	row            *types.Named
	idx            [2]*types.Var
	keys           [2]*ast.TypeAssertExpr
}

type nativeVMSortProspect struct {
	c       *Compiler
	root    string
	pkg     *Package
	file    *ast.File
	spec    *ast.ImportSpec
	binding *types.PkgName
	arm     *ast.CaseClause
	site    *nativeVMMapKeySort
}

func (q *nativeVMSortProspect) owns(c *Compiler, p *Package, f *ast.File, spec *ast.ImportSpec) bool {
	return q != nil && c != nil && p != nil && p.Info != nil && spec != nil &&
		q.c == c && q.pkg == p && q.file == f && q.spec == spec && q.root == c.heapGoRoot &&
		q.binding == checkedInitImport(p, spec) && c.heapProfileName == heapMode && c.heapClasses != "" &&
		c.pkgs["sort"] == nil
}

func (c *Compiler) prepareNativeVMSortProspect(p *Package) *nativeVMSortProspect {
	if c == nil || p == nil || p.Info == nil || p.Type == nil || p.ForTest != "" ||
		c.pkgs[p.ImportPath] != p || c.testOnly[p.ImportPath] || c.pkgs["sort"] != nil ||
		c.rustLayout != nil || c.stdlibCallAudit != nil || !filepath.IsAbs(c.heapGoRoot) ||
		c.heapProfileName != heapMode || c.heapClasses == "" {
		return nil
	}
	q := c.selectNativeVMSortProspect(p, func(i int, f *ast.File) bool {
		return c.explicitInitSelectedFile(p, i, f)
	})
	if q == nil || !pinnedStartupLexicalSort(c.heapGoRoot) {
		return nil
	}
	q.c, q.root = c, c.heapGoRoot
	return q
}

func (c *Compiler) selectNativeVMSortProspect(p *Package, selected func(int, *ast.File) bool) *nativeVMSortProspect {
	var found *nativeVMSortProspect
	for i, f := range p.Files {
		if !selected(i, f) {
			continue
		}
		for _, im := range f.Imports {
			if im.Path == nil {
				continue
			}
			path, err := strconv.Unquote(im.Path.Value)
			if err != nil || path != "sort" {
				continue
			}
			q := c.nativeVMSortUses(p, f, im)
			if q == nil {
				continue // another actual file/program still requires its own stock contract
			}
			if found != nil {
				return nil
			}
			found = q
		}
	}
	return found
}

func (c *Compiler) nativeVMSortUses(p *Package, f *ast.File, im *ast.ImportSpec) *nativeVMSortProspect {
	if p == nil || p.Info == nil || p.Type == nil || f == nil || im == nil ||
		im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return nil
	}
	bind := checkedInitImport(p, im)
	if bind == nil || bind.Pkg() != p.Type || bind.Imported() == nil || bind.Imported().Path() != "sort" {
		return nil
	}
	member := false
	for _, x := range f.Imports {
		member = member || x == im
	}
	if !member {
		return nil
	}
	parents := parentNodes(f)
	var found *nativeVMSortProspect
	var use *ast.Ident
	for id, object := range p.Info.Uses {
		if object != bind {
			continue
		}
		if found != nil {
			return nil
		}
		sel, _ := parents[id].(*ast.SelectorExpr)
		if sel == nil || sel.X != id || p.Info.Selections[sel] != nil {
			return nil
		}
		call, _ := parents[sel].(*ast.CallExpr)
		if call == nil || call.Fun != sel || !c.exactIndexedSortSlice(p, call) {
			return nil
		}
		stmt, _ := parents[call].(*ast.ExprStmt)
		clause, _ := parents[stmt].(*ast.CaseClause)
		if stmt == nil || clause == nil || len(clause.Body) < 4 || clause.Body[len(clause.Body)-1] != stmt ||
			len(clause.List) != 1 || !p.Info.Types[clause.List[0]].IsType() ||
			ordinaryAnyCollectionTag(p.Info.TypeOf(clause.List[0])) != "Object" {
			return nil
		}
		m, _ := p.Info.Implicits[clause].(*types.Var)
		if m == nil || !types.Identical(m.Type(), p.Info.TypeOf(clause.List[0])) {
			return nil
		}
		block, _ := parents[clause].(*ast.BlockStmt)
		sw, _ := parents[block].(*ast.TypeSwitchStmt)
		if sw == nil || sw.Init != nil {
			return nil
		}
		first, _ := clause.Body[len(clause.Body)-4].(*ast.AssignStmt)
		if first == nil || len(first.Lhs) != 1 {
			return nil
		}
		dataID, _ := ast.Unparen(first.Lhs[0]).(*ast.Ident)
		data, _ := p.Info.Uses[dataID].(*types.Var)
		if data == nil || data.Pkg() != p.Type || data.Parent() == nil || data.Parent() == p.Type.Scope() {
			return nil
		}
		batch, _ := data.Type().(*types.Slice)
		if batch == nil {
			return nil
		}
		row, _ := batch.Elem().(*types.Named)
		if row == nil || row.Obj().Pkg() != p.Type || row.Obj().Parent() != p.Type.Scope() ||
			row.Obj().Exported() || row.NumMethods() != 0 || row.TypeParams().Len() != 0 {
			return nil
		}
		record, _ := row.Underlying().(*types.Struct)
		if record == nil || record.NumFields() != 2 {
			return nil
		}
		for i := 0; i < record.NumFields(); i++ {
			field := record.Field(i)
			if field.Embedded() || field.Exported() || record.Tag(i) != "" || !exactRecursiveEmptyInterface(field.Type()) {
				return nil
			}
		}
		site := c.nativeVMPathSortTail(p, m, data, row, batch, clause.Body[len(clause.Body)-4:])
		if site == nil || site.call != call {
			return nil
		}
		// The only callback uses the original owned local synchronously.
		// Reject an independent enclosing literal, mutable carrier or a
		// second capture of this exact local in the same function.
		var owner *ast.FuncDecl
		for n := ast.Node(sw); n != nil; n = parents[n] {
			switch d := n.(type) {
			case *ast.FuncLit:
				return nil
			case *ast.FuncDecl:
				owner = d
			}
		}
		if owner == nil || owner.Recv == nil || owner.Type.TypeParams != nil {
			return nil
		}
		less, _ := ast.Unparen(call.Args[1]).(*ast.FuncLit)
		stock := &indexedSortSliceSite{data: data, less: less, index: site.idx}
		if blockedIndexedSortData(p, owner.Body, map[*ast.CallExpr]*indexedSortSliceSite{call: stock}, map[*ast.FuncLit]bool{less: true})[data] {
			return nil
		}
		found = &nativeVMSortProspect{pkg: p, file: f, spec: im, binding: bind, arm: clause, site: site}
		use = id
	}
	if found == nil || use == nil {
		return nil
	}
	return found
}

func vmPathSortRef(p *Package, x ast.Expr, obj types.Object) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id != nil && obj != nil && p.Info.ObjectOf(id) == obj
}

func vmPathSortBuiltin(info *types.Info, call *ast.CallExpr, name string) bool {
	if call == nil || call.Ellipsis.IsValid() {
		return false
	}
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	return id != nil && info.ObjectOf(id) == types.Universe.Lookup(name)
}

func vmPathSortDefined(info *types.Info, x ast.Expr) *types.Var {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil || id.Name == "_" {
		return nil
	}
	v, _ := info.Defs[id].(*types.Var)
	return v
}

func vmPathSortZero(info *types.Info, s ast.Stmt) *types.Var {
	d, _ := s.(*ast.DeclStmt)
	if d == nil {
		return nil
	}
	g, _ := d.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil
	}
	v, _ := g.Specs[0].(*ast.ValueSpec)
	if v == nil || len(v.Names) != 1 || len(v.Values) > 1 {
		return nil
	}
	if len(v.Values) == 1 {
		value := info.Types[v.Values[0]].Value
		if value == nil || value.Kind() != constant.Int || constant.Sign(value) != 0 {
			return nil
		}
	}
	x := vmPathSortDefined(info, v.Names[0])
	if x == nil || !types.Identical(x.Type(), types.Typ[types.Int]) {
		return nil
	}
	return x
}

func (c *Compiler) nativeVMPathSortTail(p *Package, mapValue, data *types.Var, row *types.Named,
	batch *types.Slice, list []ast.Stmt) *nativeVMMapKeySort {
	info := p.Info
	init, _ := list[0].(*ast.AssignStmt)
	if init == nil || init.Tok != token.ASSIGN || len(init.Lhs) != 1 || len(init.Rhs) != 1 ||
		!vmPathSortRef(p, init.Lhs[0], data) {
		return nil
	}
	mk, _ := ast.Unparen(init.Rhs[0]).(*ast.CallExpr)
	if mk == nil || len(mk.Args) != 2 || !vmPathSortBuiltin(info, mk, "make") ||
		!info.Types[mk.Args[0]].IsType() || !types.Identical(info.TypeOf(mk.Args[0]), batch) {
		return nil
	}
	lenCall, _ := ast.Unparen(mk.Args[1]).(*ast.CallExpr)
	if lenCall == nil || len(lenCall.Args) != 1 || !vmPathSortBuiltin(info, lenCall, "len") ||
		!vmPathSortRef(p, lenCall.Args[0], mapValue) {
		return nil
	}
	i := vmPathSortZero(info, list[1])
	loop, _ := list[2].(*ast.RangeStmt)
	if i == nil || loop == nil || loop.Tok != token.DEFINE || !vmPathSortRef(p, loop.X, mapValue) ||
		len(loop.Body.List) != 2 {
		return nil
	}
	key, value := vmPathSortDefined(info, loop.Key), vmPathSortDefined(info, loop.Value)
	if key == nil || !types.Identical(key.Type(), types.Typ[types.String]) ||
		value == nil || !exactRecursiveEmptyInterface(value.Type()) {
		return nil
	}
	store, _ := loop.Body.List[0].(*ast.AssignStmt)
	step, _ := loop.Body.List[1].(*ast.IncDecStmt)
	if store == nil || store.Tok != token.ASSIGN || len(store.Lhs) != 1 || len(store.Rhs) != 1 ||
		step == nil || step.Tok != token.INC || !vmPathSortRef(p, step.X, i) {
		return nil
	}
	dst, _ := ast.Unparen(store.Lhs[0]).(*ast.IndexExpr)
	lit, _ := ast.Unparen(store.Rhs[0]).(*ast.CompositeLit)
	if dst == nil || !vmPathSortRef(p, dst.X, data) || !vmPathSortRef(p, dst.Index, i) ||
		lit == nil || !types.Identical(info.TypeOf(lit), row) || len(lit.Elts) != 2 {
		return nil
	}
	record := row.Underlying().(*types.Struct)
	fields := map[*types.Var]*types.Var{}
	for _, elt := range lit.Elts {
		pair, _ := elt.(*ast.KeyValueExpr)
		if pair == nil {
			return nil
		}
		field, _ := pair.Key.(*ast.Ident)
		if field == nil {
			return nil
		}
		obj, _ := info.Uses[field].(*types.Var)
		if obj == nil || fields[obj] != nil || obj != record.Field(0) && obj != record.Field(1) {
			return nil
		}
		if vmPathSortRef(p, pair.Value, key) {
			fields[obj] = key
		} else if vmPathSortRef(p, pair.Value, value) {
			fields[obj] = value
		} else {
			return nil
		}
	}
	var keyField *types.Var
	for f, w := range fields {
		if w == key {
			if keyField != nil {
				return nil
			}
			keyField = f
		}
	}
	if keyField == nil {
		return nil
	}
	s, _ := list[3].(*ast.ExprStmt)
	if s == nil {
		return nil
	}
	call, _ := ast.Unparen(s.X).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		!vmPathSortRef(p, call.Args[0], data) || !c.exactIndexedSortSlice(p, call) {
		return nil
	}
	less, _ := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	if less == nil || len(less.Body.List) != 1 {
		return nil
	}
	sig, _ := info.TypeOf(less).(*types.Signature)
	if sig == nil || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		sig.Results().At(0).Name() != "" || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) {
		return nil
	}
	ret, _ := less.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return nil
	}
	cmp, _ := ast.Unparen(ret.Results[0]).(*ast.BinaryExpr)
	if cmp == nil || cmp.Op != token.LSS {
		return nil
	}
	out := &nativeVMMapKeySort{call: call, data: data, m: mapValue, fill: loop, makeCall: mk, key: keyField, row: row}
	for k, arg := range []ast.Expr{cmp.X, cmp.Y} {
		slot := sig.Params().At(k)
		if slot.Name() == "" || slot.Name() == "_" || !types.Identical(slot.Type(), types.Typ[types.Int]) {
			return nil
		}
		a, _ := ast.Unparen(arg).(*ast.TypeAssertExpr)
		if a == nil || a.Type == nil || !types.Identical(info.TypeOf(a.Type), types.Typ[types.String]) {
			return nil
		}
		field, _ := ast.Unparen(a.X).(*ast.SelectorExpr)
		if field == nil {
			return nil
		}
		sel := info.Selections[field]
		index, _ := ast.Unparen(field.X).(*ast.IndexExpr)
		if sel == nil || sel.Kind() != types.FieldVal || sel.Indirect() ||
			len(sel.Index()) != 1 || sel.Obj() != keyField || index == nil ||
			!vmPathSortRef(p, index.X, data) || !vmPathSortRef(p, index.Index, slot) {
			return nil
		}
		out.idx[k], out.keys[k] = slot, a
	}
	return out
}

