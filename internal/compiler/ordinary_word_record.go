package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// A private discriminant and payload remain two independent Go fields.
// In particular a write to an unrelated control tag need not clear the
// previous payload. The checker proves only reads guarded by a tracked tag.
type ordinaryWordRecordPlan struct {
	pkg          *Package
	owner        *types.Named
	discriminant *types.Var
	payload      *types.Var
	boxes        map[ast.Expr]int
	asserts      map[*ast.TypeAssertExpr]int
}

type ordinaryControlCase struct {
	arm      *ast.CaseClause
	receiver ast.Expr
	tags     []int64
}

func ordinaryWordArraySize(t types.Type) int {
	if t != nil {
		if a, _ := types.Unalias(t).(*types.Array); a != nil &&
			(a.Len() == 2 || a.Len() == 3) && types.Identical(a.Elem(), types.Typ[types.Int]) {
			return int(a.Len())
		}
	}
	return 0
}

// The coordinator gives the two actual checked field identities, not an
// import name or the names of the enum constants. Protected tag numbers are
// derived from real checked reads; their constructors and all field writes
// are then censused before a single assertion or box can be committed.
func (c *Compiler) prepareOrdinaryWordRecord(p *Package, record *types.Named, discriminant, payload *types.Var) *ordinaryWordRecordPlan {
	if !c.eligibleOrdinaryAnyDataPackage(p) || p.Info == nil || record == nil || record.Obj().Pkg() != p.Type ||
		record.Obj().Exported() || record.TypeArgs().Len() != 0 || discriminant == nil || payload == nil ||
		discriminant == payload || discriminant.Exported() || payload.Exported() ||
		!exactRecursiveEmptyInterface(payload.Type()) {
		return nil
	}
	st, _ := record.Underlying().(*types.Struct)
	if st == nil || st.NumFields() != 2 ||
		st.Field(0) != payload && st.Field(1) != payload ||
		st.Field(0) != discriminant && st.Field(1) != discriminant {
		return nil
	}
	b, _ := discriminant.Type().Underlying().(*types.Basic)
	if b == nil || b.Kind() != types.Int {
		return nil
	}

	info := p.Info
	parents := map[ast.Node]ast.Node{}
	funcs := map[*types.Func]*ast.FuncDecl{}
	for _, file := range p.Files {
		for n, parent := range closedCallableParents(file) {
			parents[n] = parent
		}
		for _, d := range file.Decls {
			if x, ok := d.(*ast.FuncDecl); ok && x.Body != nil {
				if f, _ := info.Defs[x.Name].(*types.Func); f != nil {
					funcs[f] = x
				}
			}
		}
	}
	filter := &ordinaryWordRecordScan{
		info: info, record: record, tag: discriminant, value: payload, funcs: funcs,
		parents: parents, readonly: map[*types.Func]uint8{}, types: map[int64]int{},
		plan: &ordinaryWordRecordPlan{pkg: p, owner: record, discriminant: discriminant, payload: payload, boxes: map[ast.Expr]int{}, asserts: map[*ast.TypeAssertExpr]int{}},
	}
	for _, instance := range info.Instances {
		for i := 0; i < instance.TypeArgs.Len(); i++ {
			if filter.containsFrameValue(instance.TypeArgs.At(i)) {
				return nil // do not hide whole-record comparable constraints
			}
		}
	}
	good := true
	for _, file := range p.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			if !good {
				return false
			}
			x, _ := n.(*ast.TypeAssertExpr)
			if x == nil || x.Type == nil {
				return true
			}
			size := ordinaryWordArraySize(info.TypeOf(x.Type))
			sel := filter.field(x.X, payload)
			if size == 0 || sel == nil {
				return true
			}
			if !types.Identical(info.TypeOf(x), info.TypeOf(x.Type)) {
				return true // a comma-ok site does not need a dominance proof
			}
			guard := filter.guardedCase(x, sel.X)
			if guard == nil || !filter.stableBefore(guard, x, false) {
				good = false
				return false
			}
			for _, tag := range guard.tags {
				if tag == 0 || filter.types[tag] != 0 && filter.types[tag] != size {
					good = false
					return false
				}
				filter.types[tag] = size
			}
			filter.plan.asserts[x] = size
			return true
		})
	}
	if !good || len(filter.plan.asserts) == 0 {
		return nil
	}
	constructs := map[int64]bool{}
	for _, file := range p.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			if !good {
				return false
			}
			switch x := n.(type) {
			case *ast.BinaryExpr:
				if (x.Op == token.EQL || x.Op == token.NEQ) &&
					(filter.containsFrameValue(info.TypeOf(x.X)) || filter.containsFrameValue(info.TypeOf(x.Y))) {
					good = false // only existing pointer identity, never Any-field Eq
				}
			case *ast.StructType:
				for _, field := range x.Fields.List {
					if filter.containsFrameValue(info.TypeOf(field.Type)) {
						good = false // no enclosing Rust derive on the private value
					}
				}
			case *ast.MapType:
				if filter.containsFrameValue(info.TypeOf(x.Key)) {
					good = false // do not hide comparable map-key uses
				}
			case *ast.SelectorExpr:
				if m := info.Selections[x]; m != nil && (m.Obj() == discriminant || m.Obj() == payload) &&
					(m.Kind() != types.FieldVal || len(m.Index()) != 1) {
					good = false
				}
			case *ast.UnaryExpr:
				if x.Op == token.AND && (filter.field(x.X, discriminant) != nil || filter.field(x.X, payload) != nil) {
					good = false
				}
			case *ast.IncDecStmt:
				if filter.field(x.X, discriminant) != nil {
					good = false
				}
			case *ast.CompositeLit:
				if types.Identical(info.TypeOf(x), record) {
					good = filter.constructor(x, constructs)
				}
			case *ast.AssignStmt:
				for _, dest := range x.Lhs {
					if s := filter.field(dest, discriminant); s != nil {
						if len(x.Lhs) != 1 || len(x.Rhs) != 1 || x.Tok != token.ASSIGN ||
							!filter.unprotectedConstant(x.Rhs[0]) {
							good = false
							break
						}
					}
					if s := filter.field(dest, payload); s != nil {
						guard := filter.guardedCase(x, s.X)
						if len(x.Lhs) != 1 || len(x.Rhs) != 1 || x.Tok != token.ASSIGN ||
							guard == nil || !filter.stableBefore(guard, x, true) {
							good = false
							break
						}
						for _, tag := range guard.tags {
							if filter.types[tag] != 0 {
								good = false
								break
							}
						}
						if size := ordinaryWordArraySize(info.TypeOf(x.Rhs[0])); size != 0 {
							filter.plan.boxes[x.Rhs[0]] = size
						}
					}
				}
			}
			return good
		})
	}
	if !good || len(constructs) != len(filter.types) {
		return nil
	}
	return filter.plan
}

type ordinaryWordRecordScan struct {
	info      *types.Info
	record    *types.Named
	tag       *types.Var
	value     *types.Var
	funcs     map[*types.Func]*ast.FuncDecl
	parents   map[ast.Node]ast.Node
	readonly  map[*types.Func]uint8
	types     map[int64]int
	plan      *ordinaryWordRecordPlan
}

func (q *ordinaryWordRecordScan) field(x ast.Expr, v *types.Var) *ast.SelectorExpr {
	sel, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if sel != nil {
		if m := q.info.Selections[sel]; m != nil && m.Kind() == types.FieldVal && m.Obj() == v && len(m.Index()) == 1 {
			return sel
		}
	}
	return nil
}

func (q *ordinaryWordRecordScan) constant(x ast.Expr) (int64, bool) {
	if value := q.info.Types[x].Value; value != nil && value.Kind() == constant.Int {
		return constant.Int64Val(value)
	}
	return 0, false
}

func (q *ordinaryWordRecordScan) unprotectedConstant(x ast.Expr) bool {
	id, ok := q.constant(x)
	return ok && q.types[id] == 0
}

func (q *ordinaryWordRecordScan) constructor(n *ast.CompositeLit, constructs map[int64]bool) bool {
	var frame, payload ast.Expr
	for _, raw := range n.Elts {
		entry, _ := raw.(*ast.KeyValueExpr)
		if entry == nil {
			return false
		}
		id, _ := entry.Key.(*ast.Ident)
		if id == nil {
			return false
		}
		switch q.info.Uses[id] {
		case q.tag:
			frame = entry.Value
		case q.value:
			payload = entry.Value
		default:
			return false
		}
	}
	if frame != nil {
		tag, ok := q.constant(frame)
		if !ok {
			return false
		}
		if size := q.types[tag]; size != 0 {
			if payload == nil || ordinaryWordArraySize(q.info.TypeOf(payload)) != size {
				return false
			}
			constructs[tag] = true
		}
	}
	if payload != nil {
		if size := ordinaryWordArraySize(q.info.TypeOf(payload)); size != 0 {
			q.plan.boxes[payload] = size
		}
	}
	return true
}

// User-defined effects are not evaluated when checking a place. This
// identity supports either one local frame pointer or indexed access via
// unchanged checked field/lexical-index objects.
func (q *ordinaryWordRecordScan) samePlace(a, b ast.Expr) bool {
	switch x := ast.Unparen(a).(type) {
	case *ast.Ident:
		y, _ := ast.Unparen(b).(*ast.Ident)
		v, _ := q.info.ObjectOf(x).(*types.Var)
		return y != nil && v != nil && q.info.ObjectOf(y) == v
	case *ast.SelectorExpr:
		y, _ := ast.Unparen(b).(*ast.SelectorExpr)
		if y != nil {
			l, r := q.info.Selections[x], q.info.Selections[y]
			return l != nil && r != nil && l.Kind() == types.FieldVal && r.Kind() == types.FieldVal &&
				l.Obj() == r.Obj() && len(l.Index()) == 1 && len(r.Index()) == 1 && q.samePlace(x.X, y.X)
		}
	case *ast.IndexExpr:
		y, _ := ast.Unparen(b).(*ast.IndexExpr)
		return y != nil && q.samePlace(x.X, y.X) && q.samePlace(x.Index, y.Index)
	}
	return false
}

func (q *ordinaryWordRecordScan) guardedCase(at ast.Node, receiver ast.Expr) *ordinaryControlCase {
	for parent := q.parents[at]; parent != nil; parent = q.parents[parent] {
		switch x := parent.(type) {
		case *ast.FuncLit, *ast.FuncDecl:
			return nil
		case *ast.CaseClause:
			sw, _ := q.parents[q.parents[x]].(*ast.SwitchStmt)
			if sw == nil || sw.Init != nil {
				continue
			}
			tag := q.field(sw.Tag, q.tag)
			if tag == nil || !q.samePlace(tag.X, receiver) {
				continue
			}
			good := true
			ast.Inspect(sw.Body, func(n ast.Node) bool {
				if b, ok := n.(*ast.BranchStmt); ok && b.Tok == token.FALLTHROUGH {
					good = false
				}
				return good
			})
			if !good || len(x.List) == 0 {
				return nil
			}
			frame := &ordinaryControlCase{arm: x, receiver: receiver}
			for _, expr := range x.List {
				id, ok := q.constant(expr)
				if !ok {
					return nil
				}
				frame.tags = append(frame.tags, id)
			}
			return frame
		}
	}
	return nil
}

func (q *ordinaryWordRecordScan) stableBefore(frame *ordinaryControlCase, at ast.Node, allowRetag bool) bool {
	local, _ := ast.Unparen(frame.receiver).(*ast.Ident)
	deps := map[*types.Var]bool{}
	ast.Inspect(frame.receiver, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v, ok := q.info.ObjectOf(id).(*types.Var); ok {
				deps[v] = true
			}
		}
		return true
	})
	if len(deps) == 0 {
		return false
	}
	for v := range deps {
		if !v.IsField() && (v.Pkg() != q.record.Obj().Pkg() || v.Parent() == nil || v.Parent() == v.Pkg().Scope()) {
			return false // not a stable function-local receiver/index
		}
	}
	changing := func(expr ast.Expr) bool {
		if sel := q.field(expr, q.tag); sel != nil {
			return !allowRetag
		}
		t := q.info.TypeOf(expr)
		if q.field(expr, q.value) != nil || q.containsFrameValue(t) {
			return true
		}
		if local == nil && t != nil {
			if ptr, _ := types.Unalias(t).(*types.Pointer); ptr != nil && types.Identical(ptr.Elem(), q.record) {
				return true // another slice view could replace this indexed frame
			}
		}
		matches := false
		ast.Inspect(expr, func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok {
				if v, ok := q.info.ObjectOf(id).(*types.Var); ok && deps[v] {
					matches = true
				}
			}
			return !matches
		})
		return matches
	}
	// A local frame pointer is a snapshot even if a helper edits the
	// ancestors' code slice. An indexed place instead retains that slice
	// and index as dependencies until the checked read.
	good := true
	ast.Inspect(frame.arm, func(n ast.Node) bool {
		if !good || n == nil || n == at || n.Pos() >= at.Pos() {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			good = false
		case *ast.AssignStmt:
			// If the target read is inside this assignment, Go has not
			// performed its stores yet. Its evaluated child calls are still
			// visited separately below.
			if x.End() <= at.Pos() {
				for _, d := range x.Lhs {
					if changing(d) {
						good = false
					}
				}
			}
		case *ast.IncDecStmt:
			good = !changing(x.X)
		case *ast.UnaryExpr:
			good = x.Op != token.AND || !changing(x.X)
		case *ast.CallExpr:
			if x.End() <= at.Pos() {
				if q.pureBuiltin(x) {
					if local == nil && q.isAppend(x) {
						good = false
						if t := q.info.TypeOf(x.Args[0]); t != nil {
							v, _ := t.Underlying().(*types.Slice)
							good = v != nil && types.Identical(v.Elem(), types.Typ[types.Int])
						}
					}
				} else {
					f := q.concreteFunction(x)
					good = local != nil && f != nil && q.noFrameMutation(f)
				}
			}
		}
		return good
	})
	if !good || local == nil {
		return good
	}
	// A previous address escape or closure capture of the lexical pointer
	// would let an otherwise read-only callee rebind the receiver itself.
	var body *ast.BlockStmt
	for parent := q.parents[frame.arm]; parent != nil; parent = q.parents[parent] {
		if f, ok := parent.(*ast.FuncDecl); ok {
			body = f.Body
			break
		}
	}
	if body == nil {
		return false
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if !good {
			return false
		}
		switch x := n.(type) {
		case *ast.UnaryExpr:
			if x.Op == token.AND && q.samePlace(x.X, local) {
				good = false
			}
		case *ast.GoStmt:
			good = false
		case *ast.FuncLit:
			ast.Inspect(x.Body, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && q.samePlace(id, local) {
					good = false
				}
				return good
			})
			return false
		}
		return good
	})
	return good
}

// Only by-value containment matters: changing a pointer or collection
// header is not a write through an existing pointer into a record value.
func (q *ordinaryWordRecordScan) containsFrameValue(t types.Type) bool {
	if t == nil {
		return false
	}
	if types.Identical(t, q.record) {
		return true
	}
	switch x := t.Underlying().(type) {
	case *types.Struct:
		for i := 0; i < x.NumFields(); i++ {
			if q.containsFrameValue(x.Field(i).Type()) {
				return true
			}
		}
	case *types.Array:
		return q.containsFrameValue(x.Elem())
	}
	return false
}

func (q *ordinaryWordRecordScan) isAppend(call *ast.CallExpr) bool {
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	return id != nil && q.info.Uses[id] == types.Universe.Lookup("append")
}

func (q *ordinaryWordRecordScan) pureBuiltin(call *ast.CallExpr) bool {
	if q.info.Types[call.Fun].IsType() {
		return true
	}
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	if id == nil {
		return false
	}
	fn, _ := q.info.Uses[id].(*types.Builtin)
	if fn == nil {
		return false
	}
	switch fn.Name() {
	case "cap", "len", "make", "max", "min", "new":
		return true
	case "append":
		if len(call.Args) > 0 {
			if t := q.info.TypeOf(call.Args[0]); t != nil {
				x, _ := t.Underlying().(*types.Slice)
				return x != nil && !q.containsFrameValue(x.Elem())
			}
		}
	}
	return false
}

func (q *ordinaryWordRecordScan) concreteFunction(n *ast.CallExpr) *types.Func {
	switch x := ast.Unparen(n.Fun).(type) {
	case *ast.Ident:
		f, _ := q.info.Uses[x].(*types.Func)
		return f
	case *ast.SelectorExpr:
		s := q.info.Selections[x]
		if s != nil && s.Kind() == types.MethodVal && len(s.Index()) == 1 {
			if _, iface := s.Recv().Underlying().(*types.Interface); !iface {
				f, _ := s.Obj().(*types.Func)
				return f
			}
		}
	}
	return nil
}

func (q *ordinaryWordRecordScan) noFrameMutation(f *types.Func) bool {
	if f == nil || q.funcs[f] == nil || q.readonly[f] == 1 || q.readonly[f] == 3 {
		return false
	}
	if q.readonly[f] == 2 {
		return true
	}
	q.readonly[f] = 1
	ok := true
	ast.Inspect(q.funcs[f].Body, func(n ast.Node) bool {
		if !ok {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit, *ast.DeferStmt, *ast.GoStmt:
			ok = false
		case *ast.AssignStmt:
			for _, a := range x.Lhs {
				if q.field(a, q.tag) != nil || q.field(a, q.value) != nil || q.containsFrameValue(q.info.TypeOf(a)) {
					ok = false
				}
			}
		case *ast.CallExpr:
			ok = q.pureBuiltin(x) || q.noFrameMutation(q.concreteFunction(x))
		}
		return ok
	})
	if ok {
		q.readonly[f] = 2
	} else {
		q.readonly[f] = 3
	}
	return ok
}

func (c *Compiler) commitOrdinaryWordRecord(plan *ordinaryWordRecordPlan) {
	if c.ordinaryWordRecords == nil {
		c.ordinaryWordRecords = make(map[*types.Package]*ordinaryWordRecordPlan)
	}
	c.ordinaryWordRecords[plan.pkg.Type] = plan
}

// The whole-value census permits ordinary copies and pointer identity,
// not Rust Eq on a tagged payload which may carry an uncomparable value.
func (e Emitter) ordinaryWordRecordOwner(t types.Type) bool {
	p := e.c.ordinaryWordRecords[e.p.Type]
	return p != nil && e.ordinaryAnyCollections() && e.production() && types.Identical(t, p.owner)
}

// A field declaration alone never authorizes arbitrary concrete payloads.
// Unapproved producer types still use ordinaryAnyBox's existing rejection.
func (e Emitter) ordinaryWordRecordField(f *ast.Field) bool {
	p := e.c.ordinaryWordRecords[e.p.Type]
	return p != nil && f != nil && len(f.Names) == 1 && e.ordinaryAnyCollections() && e.production() &&
		e.p.Info.Defs[f.Names[0]] == p.payload
}

func (e Emitter) ordinaryWordRecordBox(x ast.Expr, source types.Type) string {
	p := e.c.ordinaryWordRecords[e.p.Type]
	if p == nil || !e.ordinaryAnyCollections() || !e.production() {
		return ""
	}
	size := p.boxes[x]
	if size == 0 || size != ordinaryWordArraySize(source) {
		return ""
	}
	e.markOrdinaryWordRecord(size)
	return fmt.Sprintf("%s::WordPacket%d(%s)", ordinaryAnyRustType, size, e.eval(x, source))
}

func (e Emitter) ordinaryWordRecordAssert(x *ast.TypeAssertExpr) string {
	p := e.c.ordinaryWordRecords[e.p.Type]
	if p == nil || !e.ordinaryAnyCollections() || !e.production() {
		return ""
	}
	size := p.asserts[x]
	if size == 0 {
		return ""
	}
	e.markOrdinaryWordRecord(size)
	return fmt.Sprintf("match %s { %s::WordPacket%d(_g_fixed_words) => _g_fixed_words, _ => unreachable!(\"checked private control record packet\") }",
		e.eval(x.X, nil), ordinaryAnyRustType, size)
}

func (e Emitter) markOrdinaryWordRecord(size int) {
	e.c.ordinaryWordRecordWidths |= 1 << size
}
