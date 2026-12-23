package compiler

import (
	_ "embed"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

//go:embed runtime/retained_indexed_value_stack.rs
var nativeVMWireStackRuntime []byte

const nativeVMWireStackRustModule = "crate::go_retained_indexed_value_stack"

type nativeVMWireStorage struct {
	wire       *nativeVMFloat64Wire
	stack      *nativeVMWireStackShape
	stackField *types.Var
	alloc      *ast.CallExpr
	stackCalls map[*ast.CallExpr]*types.Func
	values     map[*ast.SelectorExpr]bool
	cellRust   string
}

// Own the whole Cell representation for these original fields, not just
// Float64. Values and stack have additional live uses in this interpreter
// (e.g. scope copy, opappend, saved forks). These callbacks are distinct
// final graph proofs; the raw wire may not authorize them itself.
type nativeVMWireStorageAuthorities struct {
	cellRust string
	stack    func(*Package, *types.Var, *ast.CallExpr, map[*ast.CallExpr]*types.Func) bool
	values   func(*Package, *types.Var, map[*ast.SelectorExpr]bool) bool
}

func prepareNativeVMWireStorage(wire *nativeVMFloat64Wire, a nativeVMWireStorageAuthorities) *nativeVMWireStorage {
	if wire == nil || wire.pkg == nil || wire.pkg.Info == nil || wire.env == nil || wire.values == nil ||
		wire.push == nil || wire.pop == nil || wire.slotGet == nil || wire.slotPut == nil || wire.dup == nil ||
		a.cellRust == "" || a.stack == nil || a.values == nil {
		return nil
	}
	p := wire.pkg
	q := &nativeVMWireStorage{
		wire: wire, cellRust: a.cellRust, stackCalls: map[*ast.CallExpr]*types.Func{}, values: map[*ast.SelectorExpr]bool{},
	}
	push, f, ps := nativeVMWireStackRelay(p, wire.push, false)
	pop, other, ts := nativeVMWireStackRelay(p, wire.pop, true)
	if push == nil || pop == nil || f == nil || f != other ||
		!types.Identical(f.Type(), ps.Recv()) || !types.Identical(f.Type(), ts.Recv()) {
		return nil
	}
	ptr, _ := types.Unalias(f.Type()).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	named, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if named == nil {
		return nil
	}
	q.stackField = f
	if !q.scanFields() {
		return nil
	}
	id, _ := ast.Unparen(q.alloc.Fun).(*ast.Ident)
	if id == nil {
		return nil
	}
	ctor, _ := p.Info.Uses[id].(*types.Func)
	q.stack = prepareNativeVMWireStackShape(p, named, ctor)
	if q.stack == nil || q.stack.methods[q.stackCalls[push]] != "push" ||
		q.stack.methods[q.stackCalls[pop]] != "pop" || !exactRecursiveEmptyInterface(q.stack.value.Type()) {
		return nil
	}
	for _, m := range q.stackCalls {
		if q.stack.methods[m] == "" {
			return nil
		}
	}
	if !a.stack(p, q.stackField, q.alloc, q.stackCalls) || !a.values(p, wire.values, q.values) {
		return nil
	}
	return q
}

func nativeVMWireStackRelay(p *Package, f *types.Func, pop bool) (*ast.CallExpr, *types.Var, *types.Selection) {
	d := logicalDecl(p, f)
	sig, _ := f.Type().(*types.Signature)
	if d == nil || d.Body == nil || len(d.Body.List) != 1 || sig == nil || sig.Recv() == nil {
		return nil, nil, nil
	}
	var e ast.Expr
	if pop {
		e = nativeVMWireStackReturn(d.Body.List[0])
		if sig.Params().Len() != 0 || sig.Results().Len() != 1 || !exactRecursiveEmptyInterface(sig.Results().At(0).Type()) {
			return nil, nil, nil
		}
	} else {
		x, _ := d.Body.List[0].(*ast.ExprStmt)
		if x == nil || sig.Params().Len() != 1 || sig.Results().Len() != 0 ||
			!exactRecursiveEmptyInterface(sig.Params().At(0).Type()) {
			return nil, nil, nil
		}
		e = x.X
	}
	c, _ := ast.Unparen(e).(*ast.CallExpr)
	if c == nil || c.Ellipsis.IsValid() ||
		pop && len(c.Args) != 0 || !pop && (len(c.Args) != 1 || !nativeVMWireStackRef(p, c.Args[0], sig.Params().At(0))) {
		return nil, nil, nil
	}
	s, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if s == nil {
		return nil, nil, nil
	}
	field, _ := ast.Unparen(s.X).(*ast.SelectorExpr)
	if field == nil || !nativeVMWireStackRef(p, field.X, sig.Recv()) {
		return nil, nil, nil
	}
	slot, selection := p.Info.Selections[field], p.Info.Selections[s]
	if slot == nil || slot.Kind() != types.FieldVal || len(slot.Index()) != 1 ||
		selection == nil || selection.Kind() != types.MethodVal || len(selection.Index()) != 1 {
		return nil, nil, nil
	}
	v, _ := slot.Obj().(*types.Var)
	return c, v, selection
}

func (q *nativeVMWireStorage) scanFields() bool {
	p := q.wire.pkg
	for _, file := range p.Files {
		parents := parentNodes(file)
		for node := range ast.Preorder(file) {
			id, _ := node.(*ast.Ident)
			if id == nil {
				continue
			}
			obj := p.Info.Uses[id]
			if obj != q.stackField && obj != q.wire.values {
				continue
			}
			parent := closedCallableParent(parents, id)
			if field, _ := parent.(*ast.SelectorExpr); field != nil && field.Sel == id {
				pick := p.Info.Selections[field]
				if pick == nil || pick.Kind() != types.FieldVal || pick.Obj() != obj || len(pick.Index()) != 1 {
					return false
				}
				if obj == q.wire.values {
					q.values[field] = true
					continue
				}
				method, _ := closedCallableParent(parents, field).(*ast.SelectorExpr)
				if method == nil || ast.Unparen(method.X) != field {
					return false
				}
				selection := p.Info.Selections[method]
				call, _ := closedCallableParent(parents, method).(*ast.CallExpr)
				if selection == nil || selection.Kind() != types.MethodVal || len(selection.Index()) != 1 ||
					!types.Identical(selection.Recv(), q.stackField.Type()) ||
					call == nil || ast.Unparen(call.Fun) != method || call.Ellipsis.IsValid() {
					return false
				}
				f, _ := selection.Obj().(*types.Func)
				if f == nil {
					return false
				}
				q.stackCalls[call] = f
				continue
			}
			kv, _ := parent.(*ast.KeyValueExpr)
			if obj != q.stackField || kv == nil || ast.Unparen(kv.Key) != id || q.alloc != nil {
				return false
			}
			rec, _ := parents[kv].(*ast.CompositeLit)
			call, _ := ast.Unparen(kv.Value).(*ast.CallExpr)
			if rec == nil || q.wire.scratch == nil || q.wire.scratch.owner == nil ||
				!types.Identical(p.Info.TypeOf(rec), q.wire.scratch.owner) ||
				call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() ||
				!types.Identical(p.Info.TypeOf(call), q.stackField.Type()) {
				return false
			}
			q.alloc = call
		}
	}
	get, _ := ast.Unparen(q.wire.slotGet.X).(*ast.SelectorExpr)
	put, _ := ast.Unparen(q.wire.slotPut.X).(*ast.SelectorExpr)
	return q.alloc != nil && q.values[get] && q.values[put]
}

// Atomic startup may check this before enabling any of the participating
// runtimes. At emit the wire also checks the identical installed packet,
// scratch, and ordinary data owner. The callbacks are not rerun per use.
func (q *nativeVMWireStorage) ownsStackAndSlots(p *Package, values *types.Var, push, pop *types.Func,
	get, put *ast.IndexExpr, dup *ast.CaseClause,
) bool {
	return q != nil && q.wire != nil && q.stack != nil && q.cellRust != "" && p == q.wire.pkg &&
		values == q.wire.values && push == q.wire.push && pop == q.wire.pop &&
		get == q.wire.slotGet && put == q.wire.slotPut && dup == q.wire.dup
}

// The final emitter may register exactly this source once and mark
// the existing Ptr/Slice runtime uses. Construction above is read-only.
func (q *nativeVMWireStorage) runtimeLeaf() (path, declaration string, contents []byte) {
	if q == nil || q.wire == nil || q.stack == nil {
		return "", "", nil
	}
	return "src/go_retained_indexed_value_stack.rs", "pub(crate) mod go_retained_indexed_value_stack;\n", nativeVMWireStackRuntime
}

func (q *nativeVMWireStorage) fieldTypes(p *Package, field *types.Var) string {
	if q == nil || q.wire == nil || q.stack == nil || q.wire.pkg != p || q.cellRust == "" {
		return ""
	}
	switch field {
	case q.stackField:
		return "crate::go_ptr::Ptr<" + nativeVMWireStackRustModule + "::RetainedStack<" + q.cellRust + ">>"
	case q.wire.values:
		return "crate::go_slice::Slice<" + q.cellRust + ">"
	}
	return ""
}

func (q *nativeVMWireStorage) allocation(p *Package, n *ast.CallExpr) string {
	if q == nil || q.wire == nil || q.wire.pkg != p || n != q.alloc || q.stack == nil {
		return ""
	}
	return "crate::go_ptr::Ptr::new(" + nativeVMWireStackRustModule + "::RetainedStack::new())"
}

func (q *nativeVMWireStorage) stackCall(p *Package, site *ast.CallExpr, recv string, args []string) string {
	if q == nil || q.wire == nil || q.wire.pkg != p || q.stack == nil ||
		site == nil || recv == "" || len(args) != len(site.Args) {
		return ""
	}
	switch op := q.stack.methods[q.stackCalls[site]]; op {
	case "push":
		if len(args) == 1 && args[0] != "" {
			return "{ let (_g_stack, _g_value) = (" + recv + ", " + args[0] +
				"); _g_stack.with_mut(|s| s.push(_g_value)) }"
		}
	case "pop", "save":
		if len(args) == 0 {
			return "(" + recv + ").with_mut(|s| s." + op + "())"
		}
	case "empty", "top":
		if len(args) == 0 {
			return "(" + recv + ").with(|s| s." + op + "())"
		}
	case "restore":
		if len(args) == 2 && args[0] != "" && args[1] != "" {
			return "{ let (_g_stack, _g_index, _g_limit) = (" + recv + ", " + args[0] + ", " + args[1] +
				"); _g_stack.with_mut(|s| s.restore(_g_index, _g_limit)) }"
		}
	}
	return ""
}

// Stage the checked original index before reading the passive header.
func (q *nativeVMWireStorage) scopeRead(p *Package, x *ast.IndexExpr, recv, index string) string {
	if q == nil || q.wire == nil || p != q.wire.pkg || x != q.wire.slotGet || recv == "" || index == "" {
		return ""
	}
	return fmt.Sprintf("{ let _g_owner = %s; let _g_index = %s; "+
		"let _g_values = _g_owner.with(|env| env.%s.clone()); "+
		"_g_values.get(usize::try_from(_g_index).expect(\"slice index out of range\")) }",
		recv, index, name(q.wire.values.Name()))
}

// Original opstore evaluates the index call then the actual pop. Only
// then read the current field header and do the final store/bounds.
func (q *nativeVMWireStorage) scopeWrite(p *Package, stmt *ast.AssignStmt, recv, index string) string {
	if q == nil || q.wire == nil || p != q.wire.pkg || q.stackField == nil || stmt == nil ||
		stmt.Tok != token.ASSIGN || len(stmt.Lhs) != 1 || len(stmt.Rhs) != 1 ||
		ast.Unparen(stmt.Lhs[0]) != q.wire.slotPut || recv == "" || index == "" {
		return ""
	}
	call, pop := q.wire.method(stmt.Rhs[0], 0)
	if call == nil || pop != q.wire.pop {
		return ""
	}
	return fmt.Sprintf("{ let _g_owner = %s; let _g_index = %s; "+
		"let _g_cell = _g_owner.with(|env| env.%s.clone()).with_mut(|s| s.pop()); "+
		"let _g_values = _g_owner.with(|env| env.%s.clone()); "+
		"_g_values.set(usize::try_from(_g_index).expect(\"slice index out of range\"), _g_cell); }",
		recv, index, name(q.stackField.Name()), name(q.wire.values.Name()))
}

func (q *nativeVMWireStorage) duplicate(p *Package, arm *ast.CaseClause, recv string) string {
	if q == nil || q.wire == nil || p != q.wire.pkg || arm != q.wire.dup || recv == "" {
		return ""
	}
	f := name(q.stackField.Name())
	return fmt.Sprintf("{ let _g_owner = %s; "+
		"let _g_cell = _g_owner.with(|env| env.%s.clone()).with_mut(|s| s.pop()); "+
		"_g_owner.with(|env| env.%s.clone()).with_mut(|s| s.push(_g_cell.clone())); "+
		"_g_owner.with(|env| env.%s.clone()).with_mut(|s| s.push(_g_cell)); }", recv, f, f, f)
}
