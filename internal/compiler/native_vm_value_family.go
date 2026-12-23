package compiler

import (
	_ "embed"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

//go:embed runtime/retained_vm_cell.rs
var nativeVMValueCellRuntime []byte

type nativeVMValueAppend struct {
	index   *types.Var
	bind    *ast.AssignStmt
	store   *ast.AssignStmt
	read    *ast.SelectorExpr
	write   *ast.SelectorExpr
	assert  *ast.TypeAssertExpr
	pop     *ast.CallExpr
	append  *ast.CallExpr
}

type nativeVMValueLabel struct {
	store  *ast.AssignStmt
	label  *types.Var
	field  *ast.SelectorExpr
	index  *ast.CallExpr
	bump   *ast.IncDecStmt
}

type nativeVMValueGrow struct {
	guard        *ast.IfStmt
	offset       *types.Var
	length       *ast.SelectorExpr
	copyFrom     *ast.SelectorExpr
	replace      *ast.SelectorExpr
	make         *ast.CallExpr
	copy         *ast.CallExpr
}

type nativeVMValueFamily struct {
	wire   *nativeVMFloat64Wire
	append *nativeVMValueAppend
	label  *nativeVMValueLabel
	grow   *nativeVMValueGrow
	sites  map[*ast.SelectorExpr]bool
}

// Bind the original whole env.values field. A bit transport proof for
// load/store cannot silently ignore appending or initializing this same
// field. This proof has no effect on which data/opcodes can be emitted.
func prepareNativeVMValueFamily(wire *nativeVMFloat64Wire) *nativeVMValueFamily {
	if wire == nil || wire.pkg == nil || wire.pkg.Info == nil || wire.dup == nil ||
		wire.slotGet == nil || wire.slotPut == nil || wire.values == nil {
		return nil
	}
	p := wire.pkg
	var owner *ast.SwitchStmt
	for _, f := range p.Files {
		par := parentNodes(f)
		block, _ := par[wire.dup].(*ast.BlockStmt)
		sw, _ := par[block].(*ast.SwitchStmt)
		if sw != nil && sw.Body == block {
			if owner != nil {
				return nil
			}
			owner = sw
		}
	}
	if owner == nil {
		return nil
	}
	q := &nativeVMValueFamily{wire: wire, sites: map[*ast.SelectorExpr]bool{}}
	for _, raw := range owner.Body.List {
		arm, _ := raw.(*ast.CaseClause)
		if arm == nil {
			return nil
		}
		if take := q.arrayAppend(arm); take != nil {
			if q.append != nil {
				return nil
			}
			q.append = take
		}
		for i, s := range arm.Body {
			if i+1 < len(arm.Body) {
				if take := q.labelStore(s, arm.Body[i+1]); take != nil {
					if q.label != nil {
						return nil
					}
					q.label = take
				}
			}
			if take := q.growSlots(s); take != nil {
				if q.grow != nil {
					return nil
				}
				q.grow = take
			}
		}
	}
	if q.append == nil || q.label == nil || q.grow == nil {
		return nil
	}
	input := []*ast.SelectorExpr{
		q.field(wire.slotGet.X, wire.values), q.field(wire.slotPut.X, wire.values),
		q.append.read, q.append.write, q.label.field, q.grow.length, q.grow.copyFrom, q.grow.replace,
	}
	for _, s := range input {
		if s == nil || q.sites[s] {
			return nil
		}
		q.sites[s] = true
	}
	count := 0
	for _, f := range p.Files {
		par := parentNodes(f)
		for node := range ast.Preorder(f) {
			id, _ := node.(*ast.Ident)
			if id != nil && p.Info.Uses[id] == wire.values {
				s, _ := par[id].(*ast.SelectorExpr)
				if !q.sites[s] || s.Sel != id {
					return nil
				}
				count++
			}
		}
	}
	if count != len(q.sites) {
		return nil
	}
	return q
}

func (q *nativeVMValueFamily) field(e ast.Expr, field *types.Var) *ast.SelectorExpr {
	p := q.wire.pkg
	s, _ := ast.Unparen(e).(*ast.SelectorExpr)
	if s == nil || !q.wire.reference(s.X, q.wire.env) {
		return nil
	}
	pick := p.Info.Selections[s]
	if pick == nil || pick.Kind() != types.FieldVal || len(pick.Index()) != 1 ||
		field != nil && pick.Obj() != field {
		return nil
	}
	f, _ := pick.Obj().(*types.Var)
	if f == nil || f.Exported() || f.Embedded() {
		return nil
	}
	return s
}

func (q *nativeVMValueFamily) builtin(e ast.Expr, name string, args int) *ast.CallExpr {
	c, _ := ast.Unparen(e).(*ast.CallExpr)
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != args {
		return nil
	}
	i, _ := ast.Unparen(c.Fun).(*ast.Ident)
	if i == nil || q.wire.pkg.Info.Uses[i] != types.Universe.Lookup(name) {
		return nil
	}
	return c
}

func (q *nativeVMValueFamily) arrayAppend(arm *ast.CaseClause) *nativeVMValueAppend {
	if len(arm.Body) != 2 {
		return nil
	}
	w, p := q.wire, q.wire.pkg
	bind := nativeVMF64Assignment(arm.Body[0], token.DEFINE, 1, 1)
	store := nativeVMF64Assignment(arm.Body[1], token.ASSIGN, 1, 1)
	if bind == nil || store == nil {
		return nil
	}
	index := ordinaryKeysDefined(p.Info, bind.Lhs[0])
	idx, fn := w.method(bind.Rhs[0], 1)
	_, old := w.method(w.slotPut.Index, 1)
	if index == nil || !types.Identical(index.Type(), types.Typ[types.Int]) || idx == nil || fn != old {
		return nil
	}
	lhs, _ := ast.Unparen(store.Lhs[0]).(*ast.IndexExpr)
	append := q.builtin(store.Rhs[0], "append", 2)
	if lhs == nil || !w.reference(lhs.Index, index) || append == nil {
		return nil
	}
	assert, _ := ast.Unparen(append.Args[0]).(*ast.TypeAssertExpr)
	if assert == nil || assert.Type == nil || p.Info.TypeOf(assert.Type) == nil ||
		ordinaryAnyCollectionTag(types.Unalias(p.Info.TypeOf(assert.Type))) != "Array" ||
		!types.Identical(p.Info.TypeOf(append), p.Info.TypeOf(assert.Type)) {
		return nil
	}
	rhs, _ := ast.Unparen(assert.X).(*ast.IndexExpr)
	pop, take := w.method(append.Args[1], 0)
	if rhs == nil || !w.reference(rhs.Index, index) || pop == nil || take != w.pop {
		return nil
	}
	rf, wf := q.field(rhs.X, w.values), q.field(lhs.X, w.values)
	if rf == nil || wf == nil {
		return nil
	}
	return &nativeVMValueAppend{index, bind, store, rf, wf, assert, pop, append}
}

func (q *nativeVMValueFamily) labelStore(stmt ast.Stmt, next ast.Stmt) *nativeVMValueLabel {
	w, p := q.wire, q.wire.pkg
	s := nativeVMF64Assignment(stmt, token.ASSIGN, 1, 1)
	bump, _ := next.(*ast.IncDecStmt)
	if s == nil || bump == nil || bump.Tok != token.INC {
		return nil
	}
	i, _ := ast.Unparen(s.Lhs[0]).(*ast.IndexExpr)
	label, inc := q.field(s.Rhs[0], nil), q.field(bump.X, nil)
	if i == nil || label == nil || inc == nil ||
		!types.Identical(p.Info.TypeOf(label), types.Typ[types.Int]) ||
		p.Info.Selections[label].Obj() != p.Info.Selections[inc].Obj() {
		return nil
	}
	f := q.field(i.X, w.values)
	c, current := w.method(i.Index, 1)
	_, target := w.method(w.slotPut.Index, 1)
	labelField, _ := p.Info.Selections[label].Obj().(*types.Var)
	if f == nil || c == nil || current != target || labelField == nil {
		return nil
	}
	return &nativeVMValueLabel{s, labelField, f, c, bump}
}

func (q *nativeVMValueFamily) growSlots(stmt ast.Stmt) *nativeVMValueGrow {
	w, p := q.wire, q.wire.pkg
	g, _ := stmt.(*ast.IfStmt)
	if g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 3 {
		return nil
	}
	test, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if test == nil || test.Op != token.GTR {
		return nil
	}
	o := q.field(test.X, nil)
	l := q.builtin(test.Y, "len", 1)
	if o == nil || !types.Identical(p.Info.TypeOf(o), types.Typ[types.Int]) || l == nil {
		return nil
	}
	offset, _ := p.Info.Selections[o].Obj().(*types.Var)
	length := q.field(l.Args[0], w.values)
	b := nativeVMF64Assignment(g.Body.List[0], token.DEFINE, 1, 1)
	e, _ := g.Body.List[1].(*ast.ExprStmt)
	a := nativeVMF64Assignment(g.Body.List[2], token.ASSIGN, 1, 1)
	if offset == nil || length == nil || b == nil || e == nil || a == nil {
		return nil
	}
	repl := q.field(a.Lhs[0], w.values)
	alloc := q.builtin(b.Rhs[0], "make", 2)
	copy := q.builtin(e.X, "copy", 2)
	slot := ordinaryKeysDefined(p.Info, b.Lhs[0])
	if slot == nil || !types.Identical(slot.Type(), w.values.Type()) || repl == nil || alloc == nil || copy == nil ||
		!types.Identical(p.Info.TypeOf(alloc.Args[0]), w.values.Type()) ||
		!w.reference(copy.Args[0], slot) || !w.reference(a.Rhs[0], slot) {
		return nil
	}
	m, _ := ast.Unparen(alloc.Args[1]).(*ast.BinaryExpr)
	old := q.field(copy.Args[1], w.values)
	if m == nil || m.Op != token.MUL || q.field(m.X, offset) == nil || old == nil {
		return nil
	}
	factor := p.Info.Types[ast.Unparen(m.Y)].Value
	if factor == nil || factor.Kind() != constant.Int {
		return nil
	}
	n, ok := constant.Int64Val(factor)
	if !ok || n != 2 {
		return nil
	}
	return &nativeVMValueGrow{g, offset, length, old, repl, alloc, copy}
}

func (q *nativeVMValueFamily) ownsSource(p *Package, field *types.Var, sites map[*ast.SelectorExpr]bool) bool {
	if q == nil || q.wire == nil || p != q.wire.pkg || field != q.wire.values || len(sites) != len(q.sites) {
		return false
	}
	for s := range q.sites {
		if !sites[s] {
			return false
		}
	}
	return true
}

type nativeVMValueRender struct {
	family  *nativeVMValueFamily
	storage *nativeVMWireStorage
}

// The append producer's data/array proof must include the exact original
// compileArray and compileModify origins and the observed tagged stack
// pop. A Slot named Any or the exact stock type assertion isn't that proof.
func (q *nativeVMValueFamily) prepareRender(c *Compiler, storage *nativeVMWireStorage,
	ownsDataAppend func(*Package, *ast.TypeAssertExpr, *ast.CallExpr, *ast.CallExpr) bool,
	ownsCellZero func(*Package, *ast.CallExpr, *ast.CallExpr, string) bool,
) *nativeVMValueRender {
	if q == nil || c == nil || c.heapProfileName != heapMode || c.heapClasses == "" ||
		storage == nil || storage.wire != q.wire || !q.ownsSource(q.wire.pkg, q.wire.values, storage.values) ||
		ownsDataAppend == nil || ownsCellZero == nil ||
		!ownsDataAppend(q.wire.pkg, q.append.assert, q.append.pop, q.append.append) ||
		!strings.HasPrefix(storage.cellRust, "crate::go_retained_vm_cell::Cell<") ||
		!ownsCellZero(q.wire.pkg, q.grow.make, q.grow.copy, storage.cellRust) {
		return nil
	}
	return &nativeVMValueRender{q, storage}
}

// Go 1.26.3 orders the non-direct []any assertion into a temp as the
// first append operand, before the actual pop. Append does one original
// []any growth/store, followed by the final current VM header store.
func (q *nativeVMValueRender) appendCell(p *Package, node *ast.AssignStmt, recv, localIndex string) string {
	if q == nil || p != q.family.wire.pkg || node != q.family.append.store || recv == "" || localIndex == "" {
		return ""
	}
	v, s := name(q.family.wire.values.Name()), name(q.storage.stackField.Name())
	return fmt.Sprintf("{ let _g_owner = %s; "+
		"let _g_i = usize::try_from(%s).expect(\"slice index out of range\"); "+
		"let _g_old = _g_owner.with(|env| env.%s.clone()).get(_g_i); "+
		"let Ok(%s::Array(_g_array)) = _g_old.take_data() else { unreachable!(\"checked accumulator must be a Go []any\") }; "+
		"let _g_value = _g_owner.with(|env| env.%s.clone()).with_mut(|s| s.pop()); "+
		"let Ok(_g_data) = _g_value.take_data() else { unreachable!(\"checked append operand must be Go data\") }; "+
		"let _g_new = _g_array.append_values(vec![_g_data], 16, true); "+
		"_g_owner.with(|env| env.%s.clone()).set(_g_i, crate::go_retained_vm_cell::Cell::Data(%s::Array(_g_new))); }",
		recv, localIndex, v, ordinaryAnyRustType, s, v, ordinaryAnyRustType)
}

func (q *nativeVMValueRender) storeLabel(p *Package, node *ast.AssignStmt, recv, index string) string {
	if q == nil || p != q.family.wire.pkg || node != q.family.label.store || recv == "" || index == "" {
		return ""
	}
	return fmt.Sprintf("{ let _g_owner = %s; let _g_index = %s; "+
		"let _g_label = _g_owner.with(|env| env.%s); "+
		"let _g_slots = _g_owner.with(|env| env.%s.clone()); "+
		"_g_slots.set(usize::try_from(_g_index).expect(\"slice index out of range\"), "+
		"crate::go_retained_vm_cell::Cell::Data(%s::Int(_g_label))); }",
		recv, index, name(q.family.label.label.Name()), name(q.family.wire.values.Name()), ordinaryAnyRustType)
}

func (q *nativeVMValueRender) growSlots(p *Package, node *ast.IfStmt, recv string) string {
	if q == nil || p != q.family.wire.pkg || node != q.family.grow.guard || recv == "" {
		return ""
	}
	off, v := name(q.family.grow.offset.Name()), name(q.family.wire.values.Name())
	return fmt.Sprintf("{ let _g_owner = %s; "+
		"if _g_owner.with(|env| env.%s > env.%s.len()) { "+
		"let _g_n = _g_owner.with(|env| env.%s).wrapping_mul(2); "+
		"let _g_slots = crate::go_slice::Slice::<%s>::make(usize::try_from(_g_n).expect(\"slice length out of range\"), None); "+
		"let _g_old = _g_owner.with(|env| env.%s.clone()); "+
		"let _ = _g_slots.copy_from(_g_old); "+
		"_g_owner.with_mut(|env| env.%s = _g_slots); }}",
		recv, off, v, off, q.storage.cellRust, v, v)
}

func (q *nativeVMValueRender) ownsStackAndSlots(p *Package, values *types.Var, push, pop *types.Func,
	get, put *ast.IndexExpr, dup *ast.CaseClause,
) bool {
	return q != nil && q.storage != nil && q.family != nil && q.storage.wire == q.family.wire &&
		q.storage.ownsStackAndSlots(p, values, push, pop, get, put, dup)
}

func (q *nativeVMValueRender) cellLeaf() (path, declaration string, contents []byte) {
	if q == nil || q.storage == nil || q.family == nil || q.storage.wire != q.family.wire {
		return "", "", nil
	}
	return "src/go_retained_vm_cell.rs", "pub(crate) mod go_retained_vm_cell;\n", nativeVMValueCellRuntime
}
