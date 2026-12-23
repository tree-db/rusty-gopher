package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

type ordinaryRetainedCaptureKind uint8

const (
	ordinaryRetainedScalar ordinaryRetainedCaptureKind = iota + 1
	ordinaryRetainedCallable
	ordinaryRetainedValue
	ordinaryRetainedHeader
)

type ordinaryRetainedCapture struct {
	object *types.Var
	kind   ordinaryRetainedCaptureKind
}

type ordinaryRetainedLiteral struct {
	lit      *ast.FuncLit
	sig      *types.Signature
	captures []ordinaryRetainedCapture
}

// Named result bindings are assigned by a returning function even when
// its AST has no explicit assignment. A retained snapshot cannot capture
// the live result slot of any containing frame.
func ordinaryRetainedEnclosingResults(info *types.Info, outer *ast.FuncDecl, inner *ast.FuncLit) map[*types.Var]bool {
	out := map[*types.Var]bool{}
	add := func(t *ast.FuncType) {
		if t == nil || t.Results == nil {
			return
		}
		for _, field := range t.Results.List {
			for _, id := range field.Names {
				if v, _ := info.Defs[id].(*types.Var); v != nil {
					out[v] = true
				}
			}
		}
	}
	add(outer.Type)
	ast.Inspect(outer.Body, func(n ast.Node) bool {
		if n == nil || n == inner || n.Pos() > inner.Pos() || n.End() < inner.End() {
			return false
		}
		if lit, _ := n.(*ast.FuncLit); lit != nil {
			add(lit.Type)
		}
		return true
	})
	return out
}

// Prepare owned snapshots of exact immutable *bindings*. Pointer/header
// snapshots still need their independently certified alias-preserving Rust
// representation. A copied binding must not replace a live mutable variable.
func planOrdinaryRetainedLiteral(p *Package, outer *ast.FuncDecl, lit *ast.FuncLit, allowed map[*types.Var]ordinaryRetainedCaptureKind) *ordinaryRetainedLiteral {
	if p == nil || p.Info == nil || p.Type == nil || outer == nil || outer.Body == nil || lit == nil ||
		lit.Pos() <= outer.Body.Pos() || lit.End() > outer.Body.End() {
		return nil
	}
	info := p.Info
	sig, _ := info.TypeOf(lit).(*types.Signature)
	if sig == nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Results().Len() > 1 ||
		sig.Results().Len() == 1 && sig.Results().At(0).Name() != "" {
		return nil
	}
	plan := &ordinaryRetainedLiteral{lit: lit, sig: sig}
	namedResults := ordinaryRetainedEnclosingResults(info, outer, lit)
	seen := map[*types.Var]bool{}
	spellings := map[string]bool{}
	good := true
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if !good {
			return false
		}
		switch x := n.(type) {
		case *ast.GoStmt, *ast.DeferStmt:
			good = false
		case *ast.BranchStmt:
			if x.Tok == token.GOTO {
				good = false
			}
		case *ast.Ident:
			v, _ := info.Uses[x].(*types.Var)
			if v == nil || v.IsField() || v.Pos() >= lit.Pos() && v.Pos() < lit.End() || seen[v] {
				return true
			}
			kind := allowed[v]
			if kind == 0 && ordinaryRetainedBuiltin(v.Type()) {
				kind = ordinaryRetainedScalar
			}
			if kind == 0 && ordinaryRetainedStringHeader(v.Type()) {
				kind = ordinaryRetainedHeader
			}
			if kind == 0 || namedResults[v] || spellings[v.Name()] || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() ||
				v.Pos() < outer.Pos() || v.Pos() >= outer.End() {
				good = false
				break
			}
			seen[v], spellings[v.Name()] = true, true
			plan.captures = append(plan.captures, ordinaryRetainedCapture{v, kind})
		}
		return good
	})
	if !good {
		return nil
	}

	var root func(ast.Expr) *types.Var
	root = func(x ast.Expr) *types.Var {
		switch z := ast.Unparen(x).(type) {
		case *ast.Ident:
			v, _ := info.Uses[z].(*types.Var)
			return v // a new short-declaration identifier is not a store to an older binding
		case *ast.SelectorExpr:
			return root(z.X)
		case *ast.IndexExpr:
			return root(z.X)
		case *ast.StarExpr:
			return root(z.X)
		}
		return nil
	}
	ast.Inspect(outer.Body, func(n ast.Node) bool {
		if !good {
			return false
		}
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, dst := range x.Lhs {
				if seen[root(dst)] {
					good = false
					break
				}
			}
		case *ast.IncDecStmt:
			good = !seen[root(x.X)]
		case *ast.RangeStmt:
			good = x.Tok != token.ASSIGN || !seen[root(x.Key)] && !seen[root(x.Value)]
		case *ast.UnaryExpr:
			good = x.Op != token.AND || !seen[root(x.X)]
		case *ast.SelectorExpr:
			if seen[root(x.X)] {
				m := info.Selections[x]
				if m != nil && m.Kind() == types.MethodVal {
					if f, _ := m.Obj().(*types.Func); f != nil {
						_, nativePtr := types.Unalias(m.Recv()).(*types.Pointer)
						recv := f.Type().(*types.Signature).Recv()
						if recv != nil {
							_, wantsPtr := types.Unalias(recv.Type()).(*types.Pointer)
							good = !wantsPtr || nativePtr // an implicit address could mutate the captured binding
						}
					}
				}
			}
		}
		return good
	})
	if !good {
		return nil
	}
	return plan
}

func ordinaryRetainedBuiltin(t types.Type) bool {
	if t == nil {
		return false
	}
	return types.Identical(t, types.Typ[types.Int]) ||
		types.Identical(t, types.Typ[types.Bool]) ||
		types.Identical(t, types.Typ[types.String])
}

// A selected record slot can compose a newer callback with an earlier
// snapshot. This proof never replaces the original Go function literal,
// elides either branch, or reads through the new map entry at invocation.
type ordinaryRetainedCallbackMerge struct {
	dispatch   *ordinaryRetainedLiteral
	newBinding *types.Var
	previous   *types.Var
	mask       *types.Var
	member     *types.Var
	newCall    *ast.CallExpr
	oldCall    *ast.CallExpr
}

func planOrdinaryRetainedCallbackMerge(p *Package, outer *ast.FuncDecl, wrapper *ast.FuncLit, member *types.Var, newer, earlier, mask *types.Var) *ordinaryRetainedCallbackMerge {
	if p == nil || p.Info == nil || outer == nil || wrapper == nil || len(wrapper.Body.List) != 2 ||
		member == nil || !member.IsField() || member.Exported() || newer == nil || earlier == nil || mask == nil ||
		newer == earlier || earlier == mask || newer == mask || !types.Identical(mask.Type(), types.Typ[types.Int]) ||
		!ordinaryRetainedAnyCallback(member.Type()) || !types.Identical(newer.Type(), member.Type()) {
		return nil
	}
	record, _ := types.Unalias(earlier.Type()).(*types.Named)
	if record == nil || record.Obj().Pkg() != p.Type || record.Obj().Exported() ||
		record.TypeArgs().Len() != 0 || record.TypeParams().Len() != 0 {
		return nil
	}
	owner, _ := record.Underlying().(*types.Struct)
	if owner == nil || owner.NumFields() != 3 {
		return nil
	}
	numerics, booleans, callbacks := 0, 0, 0
	for i := 0; i < owner.NumFields(); i++ {
		f := owner.Field(i)
		switch {
		case f == member:
			callbacks++
		case types.Identical(f.Type(), types.Typ[types.Int]):
			numerics++
		case types.Identical(f.Type(), types.Typ[types.Bool]):
			booleans++
		}
	}
	if numerics != 1 || booleans != 1 || callbacks != 1 {
		return nil
	}
	info := p.Info
	if !ordinaryRetainedAnyCallback(info.TypeOf(wrapper)) || !types.Identical(info.TypeOf(wrapper), member.Type()) {
		return nil
	}
	r := info.TypeOf(wrapper).(*types.Signature)
	dispatch := planOrdinaryRetainedLiteral(p, outer, wrapper, map[*types.Var]ordinaryRetainedCaptureKind{
		earlier: ordinaryRetainedValue, newer: ordinaryRetainedCallable,
	})
	if dispatch == nil || len(dispatch.captures) != 3 {
		return nil
	}
	for _, c := range dispatch.captures {
		if c.object != newer && c.object != earlier && c.object != mask {
			return nil
		}
	}
	b, _ := wrapper.Body.List[0].(*ast.IfStmt)
	if b == nil || b.Init != nil || b.Else != nil || len(b.Body.List) != 1 {
		return nil
	}
	if !ordinaryRetainedCallbackMask(info, b.Cond, mask, r.Params().At(1)) {
		return nil
	}
	first := ordinaryRetainedReturnCall(b.Body.List[0])
	second := ordinaryRetainedReturnCall(wrapper.Body.List[1])
	if first == nil || second == nil {
		return nil
	}
	id, _ := ast.Unparen(first.Fun).(*ast.Ident)
	sel, _ := ast.Unparen(second.Fun).(*ast.SelectorExpr)
	if id == nil || info.Uses[id] != newer || sel == nil ||
		!ordinaryRetainedBinding(info, sel.X, earlier) {
		return nil
	}
	selection := info.Selections[sel]
	if selection == nil || selection.Kind() != types.FieldVal || len(selection.Index()) != 1 ||
		selection.Obj() != member || !types.Identical(selection.Recv(), earlier.Type()) {
		return nil
	}
	for _, call := range []*ast.CallExpr{first, second} {
		if call.Ellipsis.IsValid() || len(call.Args) != 2 ||
			!ordinaryRetainedBinding(info, call.Args[0], r.Params().At(0)) ||
			!ordinaryRetainedBinding(info, call.Args[1], r.Params().At(1)) {
			return nil
		}
	}
	return &ordinaryRetainedCallbackMerge{dispatch, newer, earlier, mask, member, first, second}
}

func ordinaryRetainedAnyCallback(t types.Type) bool {
	if t == nil {
		return false
	}
	q, _ := types.Unalias(t).(*types.Signature)
	if q == nil || q.Variadic() || q.TypeParams().Len() != 0 || q.Params().Len() != 2 ||
		q.Results().Len() != 1 || !exactRecursiveEmptyInterface(q.Params().At(0).Type()) ||
		!exactRecursiveEmptyInterface(q.Results().At(0).Type()) {
		return false
	}
	s, _ := types.Unalias(q.Params().At(1).Type()).(*types.Slice)
	return s != nil && exactRecursiveEmptyInterface(s.Elem())
}

func ordinaryRetainedBinding(info *types.Info, x ast.Expr, v *types.Var) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id != nil && v != nil && info.Uses[id] == v
}

func ordinaryRetainedReturnCall(s ast.Stmt) *ast.CallExpr {
	if ret, ok := s.(*ast.ReturnStmt); ok && len(ret.Results) == 1 {
		call, _ := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
		return call
	}
	return nil
}

func ordinaryRetainedCallbackMask(info *types.Info, cond ast.Expr, mask, args *types.Var) bool {
	eq, _ := ast.Unparen(cond).(*ast.BinaryExpr)
	if eq == nil || eq.Op != token.NEQ || !ordinaryRetainedIntConstant(info, eq.Y, 0) {
		return false
	}
	bits, _ := ast.Unparen(eq.X).(*ast.BinaryExpr)
	if bits == nil || bits.Op != token.AND || !ordinaryRetainedBinding(info, bits.X, mask) {
		return false
	}
	shift, _ := ast.Unparen(bits.Y).(*ast.BinaryExpr)
	if shift == nil || shift.Op != token.SHL || !ordinaryRetainedIntConstant(info, shift.X, 1) {
		return false
	}
	length, _ := ast.Unparen(shift.Y).(*ast.CallExpr)
	if length == nil || length.Ellipsis.IsValid() || len(length.Args) != 1 ||
		!ordinaryRetainedBinding(info, length.Args[0], args) {
		return false
	}
	id, _ := ast.Unparen(length.Fun).(*ast.Ident)
	return id != nil && info.Uses[id] == types.Universe.Lookup("len")
}

func ordinaryRetainedIntConstant(info *types.Info, expr ast.Expr, want int64) bool {
	v := info.Types[expr].Value
	if v == nil || v.Kind() != constant.Int {
		return false
	}
	i, ok := constant.Int64Val(v)
	return ok && i == want
}

// Prepared installation ties the previous value to the exact map/key read
// performed before the overwrite. It does not permit the compiler to
// rewrite callers, ignore the producer of the newest slot or assume that
// the iterator-kind guard is dead.
type ordinaryRetainedCallbackTable struct {
	oldRead *ast.IndexExpr
	install *ast.AssignStmt
	replace *ast.AssignStmt
	field   *types.Var
	key     *types.Var
	setup   *ordinaryRetainedLiteral
	merge   *ordinaryRetainedCallbackMerge
}

func planOrdinaryRetainedCallbackTable(p *Package, outer *ast.FuncDecl, installer *ast.FuncLit, branch *ast.IfStmt, field, cb *types.Var) *ordinaryRetainedCallbackTable {
	if p == nil || p.Info == nil || installer == nil || branch == nil || field == nil || cb == nil ||
		!field.IsField() || field.Exported() || !cb.IsField() || cb.Exported() || !ordinaryRetainedAnyCallback(cb.Type()) {
		return nil
	}
	info := p.Info
	params, _ := info.TypeOf(installer).(*types.Signature)
	if params == nil || params.Variadic() || params.Params().Len() != 1 || params.Results().Len() != 0 ||
		branch.Pos() <= installer.Body.Pos() || branch.End() > installer.Body.End() {
		return nil
	}
	receiver := params.Params().At(0)
	pt, _ := types.Unalias(receiver.Type()).(*types.Pointer)
	q, _ := types.Unalias(field.Type()).(*types.Map)
	if pt == nil || q == nil || !types.Identical(q.Key(), types.Typ[types.String]) {
		return nil
	}
	record, _ := types.Unalias(q.Elem()).(*types.Named)
	if record == nil || record.Obj().Pkg() != p.Type {
		return nil
	}
	rec, _ := record.Underlying().(*types.Struct)
	if rec == nil || rec.NumFields() != 3 {
		return nil
	}
	var intField, boolField *types.Var
	for i := 0; i < rec.NumFields(); i++ {
		f := rec.Field(i)
		switch {
		case types.Identical(f.Type(), types.Typ[types.Int]):
			intField = f
		case types.Identical(f.Type(), types.Typ[types.Bool]):
			boolField = f
		}
	}
	if intField == nil || boolField == nil {
		return nil
	}

	init, _ := branch.Init.(*ast.AssignStmt)
	if init == nil || init.Tok != token.DEFINE || len(init.Lhs) != 2 || len(init.Rhs) != 1 {
		return nil
	}
	previous := ordinaryRetainedDef(info, init.Lhs[0])
	ok := ordinaryRetainedDef(info, init.Lhs[1])
	if previous == nil || !types.Identical(previous.Type(), record) ||
		!ordinaryRetainedBinding(info, branch.Cond, ok) {
		return nil
	}
	read := ordinaryRetainedTableIndex(info, init.Rhs[0], receiver, field)
	if read == nil {
		return nil
	}
	k, _ := ast.Unparen(read.Index).(*ast.Ident)
	if k == nil {
		return nil
	}
	key, _ := info.Uses[k].(*types.Var)
	if key == nil || !types.Identical(key.Type(), types.Typ[types.String]) {
		return nil
	}

	alt, _ := branch.Else.(*ast.BlockStmt)
	if len(branch.Body.List) != 2 || alt == nil || len(alt.List) != 1 {
		return nil
	}
	replace, swapped := ordinaryRetainedTableWrite(info, branch.Body.List[1], receiver, field, key, record)
	install, inserted := ordinaryRetainedTableWrite(info, alt.List[0], receiver, field, key, record)
	if replace == nil || install == nil {
		return nil
	}
	insertFields := ordinaryRetainedTableFields(info, rec, inserted)
	replaceFields := ordinaryRetainedTableFields(info, rec, swapped)
	if len(insertFields) != 3 || len(replaceFields) != 3 {
		return nil
	}
	next, _ := ast.Unparen(insertFields[cb]).(*ast.Ident)
	mask, _ := ast.Unparen(insertFields[intField]).(*ast.Ident)
	mode, _ := ast.Unparen(insertFields[boolField]).(*ast.Ident)
	if next == nil || mask == nil || mode == nil {
		return nil
	}
	newValue, _ := info.Uses[next].(*types.Var)
	newMask, _ := info.Uses[mask].(*types.Var)
	newMode, _ := info.Uses[mode].(*types.Var)
	if !ordinaryRetainedBinding(info, replaceFields[boolField], newMode) {
		return nil
	}
	union, _ := ast.Unparen(replaceFields[intField]).(*ast.BinaryExpr)
	if union == nil || union.Op != token.OR || !ordinaryRetainedBinding(info, union.X, newMask) ||
		!ordinaryRetainedField(info, union.Y, previous, intField) {
		return nil
	}
	check, _ := branch.Body.List[0].(*ast.IfStmt)
	if check == nil || check.Init != nil || check.Else != nil {
		return nil
	}
	mismatch, _ := ast.Unparen(check.Cond).(*ast.BinaryExpr)
	if mismatch == nil || mismatch.Op != token.NEQ || !ordinaryRetainedField(info, mismatch.X, previous, boolField) ||
		!ordinaryRetainedBinding(info, mismatch.Y, newMode) {
		return nil
	}
	wrapper, _ := ast.Unparen(replaceFields[cb]).(*ast.FuncLit)
	merge := planOrdinaryRetainedCallbackMerge(p, outer, wrapper, cb, newValue, previous, newMask)
	if merge == nil {
		return nil
	}
	setup := planOrdinaryRetainedLiteral(p, outer, installer, map[*types.Var]ordinaryRetainedCaptureKind{
		newValue: ordinaryRetainedCallable,
	})
	if setup == nil || len(setup.captures) != 4 {
		return nil
	}
	for _, use := range setup.captures {
		if use.object != key && use.object != newMask && use.object != newMode && use.object != newValue {
			return nil
		}
	}
	return &ordinaryRetainedCallbackTable{read, install, replace, field, key, setup, merge}
}

func ordinaryRetainedDef(info *types.Info, x ast.Expr) *types.Var {
	id, _ := x.(*ast.Ident)
	if id != nil {
		v, _ := info.Defs[id].(*types.Var)
		return v
	}
	return nil
}

func ordinaryRetainedField(info *types.Info, x ast.Expr, host, field *types.Var) bool {
	sel, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if sel == nil || !ordinaryRetainedBinding(info, sel.X, host) {
		return false
	}
	m := info.Selections[sel]
	return m != nil && m.Kind() == types.FieldVal && m.Obj() == field && len(m.Index()) == 1
}

func ordinaryRetainedTableIndex(info *types.Info, x ast.Expr, host, field *types.Var) *ast.IndexExpr {
	a, _ := ast.Unparen(x).(*ast.IndexExpr)
	if a == nil || !ordinaryRetainedField(info, a.X, host, field) {
		return nil
	}
	return a
}

func ordinaryRetainedTableWrite(info *types.Info, s ast.Stmt, host, field, key *types.Var, record *types.Named) (*ast.AssignStmt, *ast.CompositeLit) {
	write, _ := s.(*ast.AssignStmt)
	if write == nil || write.Tok != token.ASSIGN || len(write.Lhs) != 1 || len(write.Rhs) != 1 {
		return nil, nil
	}
	slot := ordinaryRetainedTableIndex(info, write.Lhs[0], host, field)
	next, _ := ast.Unparen(write.Rhs[0]).(*ast.CompositeLit)
	if slot == nil || !ordinaryRetainedBinding(info, slot.Index, key) ||
		next == nil || !types.Identical(info.TypeOf(next), record) {
		return nil, nil
	}
	return write, next
}

func ordinaryRetainedTableFields(info *types.Info, rec *types.Struct, lit *ast.CompositeLit) map[*types.Var]ast.Expr {
	if len(lit.Elts) != rec.NumFields() {
		return nil
	}
	fields := make(map[*types.Var]ast.Expr, len(lit.Elts))
	for i, x := range lit.Elts {
		slot := rec.Field(i)
		if kv, ok := x.(*ast.KeyValueExpr); ok {
			id, _ := kv.Key.(*ast.Ident)
			slot, _ = info.Uses[id].(*types.Var)
			if slot == nil {
				return nil
			}
			x = kv.Value
		}
		if fields[slot] != nil {
			return nil
		}
		fields[slot] = x
	}
	return fields
}

// A graph may emit this closure only after checking the concrete parameter,
// result and capture ABIs. The typed physical Go body still goes through the
// normal emitter. Re-cloning inside the Fn invocation keeps the stored
// option callable reusable and does not give it FnOnce move-out semantics.
func (e Emitter) emitOrdinaryRetainedLiteral(plan *ordinaryRetainedLiteral, rustType string, option bool) string {
	constructor, close := "crate::go_retained_callback::callback", ")"
	if option {
		constructor, close = "Some(crate::go_retained_callback::OptionHandle::new", "))"
	}
	return e.emitOrdinaryRetainedLiteralAs(plan, rustType, constructor, close)
}

func (e Emitter) emitOrdinaryRetainedLiteralAs(plan *ordinaryRetainedLiteral, rustType, constructor, close string) string {
	if plan == nil || rustType == "" || e.genericName != "" {
		return ""
	}
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels, child.typedRecover = nil, nil
	child.staticDefers = false
	var outside, inside strings.Builder
	for i, capture := range plan.captures {
		if e.slots[capture.object] || e.arraySlots[capture.object] {
			e.reject(plan.lit, "retained snapshot still has an address-taken binding")
		}
		slot := "_g_retained_capture_" + strconv.Itoa(i)
		id := e.object(capture.object, capture.object.Name())
		outside.WriteString("let " + slot + " = " + id + ".clone(); ")
		inside.WriteString("let " + id + " = " + slot + ".clone();\n")
	}
	sig := plan.sig
	parameters := make([]string, sig.Params().Len())
	for i := range parameters {
		v := sig.Params().At(i)
		name := "_g_retained_unused_" + strconv.Itoa(i)
		if v.Name() != "" && v.Name() != "_" {
			name = "mut " + child.object(v, v.Name())
		}
		parameters[i] = name + ": " + child.valueType(v.Type(), plan.lit)
	}
	var result types.Type
	if sig.Results().Len() == 1 {
		result = sig.Results().At(0).Type()
	}
	inside.WriteString(child.seq(plan.lit.Body.List, result))
	inside.WriteString(terminalSwitchTail(plan.lit.Body, result != nil))
	return "{ " + outside.String() + "let _g_retained_literal: " + rustType +
		" = " + constructor + "(move |" + strings.Join(parameters, ", ") +
		"| {\n" + inside.String() + "}" + close + "; _g_retained_literal }"
}
