package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A finite initializer value is an owned literal construction, not an
// assertion that later uses of its pointers or map header are immutable.
// Keep the actual typed source node and every allocation site available for
// the ordinary runtime emitter. In particular, do not flatten references,
// intern equal nodes, or merge allocated empty slices into nil.
type eagerLiteralKind uint8

const (
	eagerLiteralConstant eagerLiteralKind = iota
	eagerLiteralNil
	eagerLiteralPointer
	eagerLiteralRecord
	eagerLiteralSlice
	eagerLiteralStringMap
)

type eagerLiteralField struct {
	field *types.Var
	value *eagerLiteralValue
}

type eagerLiteralMapEntry struct {
	key   *eagerLiteralValue
	value *eagerLiteralValue
}

type eagerLiteralValue struct {
	kind    eagerLiteralKind
	typ     types.Type
	source  ast.Expr
	record  *types.Named
	fields  []eagerLiteralField
	elems   []*eagerLiteralValue
	pointee *eagerLiteralValue
	entries []eagerLiteralMapEntry
}

type eagerLiteralAssignment struct {
	destination *types.Var
	root        *eagerLiteralValue
	// Discovery order follows typed fields from the actual root, not a map
	// order, and breaks nominal cycles separately from walking literal nodes.
	records []*types.Named
}

type eagerLiteralPlanner struct {
	p      *Package
	record map[*types.Named]bool
	order  []*types.Named
	nodes  int
}

func planEagerLiteralAssignment(p *Package, d *ast.FuncDecl) *eagerLiteralAssignment {
	if p == nil || p.Type == nil || p.Info == nil || d == nil || d.Recv != nil ||
		d.Name.Name != "init" || d.Body == nil || len(d.Body.List) != 1 {
		return nil
	}
	a, _ := d.Body.List[0].(*ast.AssignStmt)
	if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil
	}
	id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
	if id == nil {
		return nil
	}
	slot, _ := p.Info.ObjectOf(id).(*types.Var)
	return planEagerLiteralStore(p, slot, a.Rhs[0])
}

// The caller proves the original owner and phase (an explicit assignment or
// a go/types InitOrder row). The reusable value lowerer only proves storage
// and construction for the same private typed map family.
func planEagerLiteralStore(p *Package, slot *types.Var, rhs ast.Expr) *eagerLiteralAssignment {
	if p == nil || p.Type == nil || p.Info == nil || rhs == nil ||
		slot == nil || slot.Pkg() != p.Type || slot.Parent() != p.Type.Scope() || slot.Exported() {
		return nil
	}
	m, _ := types.Unalias(slot.Type()).(*types.Map)
	if m == nil || !types.Identical(m.Key(), types.Typ[types.String]) {
		return nil
	}
	planner := &eagerLiteralPlanner{p: p, record: map[*types.Named]bool{}}
	if !planner.layout(slot.Type(), 0) {
		return nil
	}
	got := planner.value(rhs, slot.Type(), 0)
	if got == nil || got.kind != eagerLiteralStringMap {
		return nil
	}
	return &eagerLiteralAssignment{destination: slot, root: got, records: planner.order}
}

func eagerLiteralScalar(t types.Type) *types.Basic {
	if t == nil {
		return nil
	}
	b, _ := types.Unalias(t).Underlying().(*types.Basic)
	if b == nil || b.Info()&(types.IsBoolean|types.IsInteger|types.IsString) == 0 {
		return nil
	}
	return b
}

func (w *eagerLiteralPlanner) namedRecord(t types.Type) (*types.Named, *types.Struct) {
	n, _ := types.Unalias(t).(*types.Named)
	if n == nil || n.Obj().Pkg() != w.p.Type || n.Obj().Parent() != w.p.Type.Scope() ||
		n.TypeArgs().Len() != 0 || n.TypeParams().Len() != 0 {
		return nil, nil
	}
	s, _ := n.Underlying().(*types.Struct)
	if s == nil || types.SizesFor("gc", "amd64").Sizeof(n) == 0 {
		// The pinned Go implementation may coalesce distinct zero-sized
		// allocations, which a fresh Rc cannot promise to reproduce.
		return nil, nil
	}
	return n, s
}

// Layout can revisit a declared record through an indirection. Values below
// are separate finite ASTs, so proving this cycle never admits a cyclic
// literal or a reference to an existing package/local object.
func (w *eagerLiteralPlanner) layout(t types.Type, depth int) bool {
	if t == nil || depth > 64 {
		return false
	}
	if n, ok := types.Unalias(t).(*types.Named); ok {
		if n.Obj().Pkg() != w.p.Type || n.Obj().Parent() != w.p.Type.Scope() ||
			n.TypeArgs().Len() != 0 || n.TypeParams().Len() != 0 {
			return false
		}
		if eagerLiteralScalar(n) != nil {
			return true
		}
		record, st := w.namedRecord(n)
		if st == nil {
			return false
		}
		if w.record[record] {
			return true
		}
		if len(w.order) == 64 || st.NumFields() > 128 {
			return false
		}
		if shape, _ := checkedRecursiveRecordLayout(record); shape != nil {
			// The separate RecursivePtr/Edge ABI remains authoritative
			// for its exact existing self-recursive shape.
			return false
		}
		w.record[record] = true
		w.order = append(w.order, record)
		for i := 0; i < st.NumFields(); i++ {
			field := st.Field(i)
			if field.Embedded() || field.Name() == "_" || st.Tag(i) != "" {
				return false
			}
			// The first slice contains plain scalars and actual pointer
			// handles. Do not silently give a Rust value struct different
			// copy, embedded-field, or addressability semantics.
			switch types.Unalias(field.Type()).(type) {
			case *types.Pointer, *types.Slice:
				if !w.layout(field.Type(), depth+1) {
					return false
				}
			default:
				if eagerLiteralScalar(field.Type()) == nil || !w.layout(field.Type(), depth+1) {
					return false
				}
			}
		}
		return true
	}
	if eagerLiteralScalar(t) != nil {
		return true
	}
	switch a := types.Unalias(t).(type) {
	case *types.Pointer:
		n, s := w.namedRecord(a.Elem())
		return s != nil && w.layout(n, depth+1)
	case *types.Slice:
		switch types.Unalias(a.Elem()).(type) {
		case *types.Pointer:
			return w.layout(a.Elem(), depth+1)
		}
		return eagerLiteralScalar(a.Elem()) != nil && w.layout(a.Elem(), depth+1)
	case *types.Map:
		return depth == 0 && types.Identical(a.Key(), types.Typ[types.String]) && w.layout(a.Elem(), depth+1)
	default:
		return false
	}
}

func (w *eagerLiteralPlanner) value(x ast.Expr, want types.Type, depth int) *eagerLiteralValue {
	if x == nil || want == nil || depth > 64 || w.nodes == 20000 {
		return nil
	}
	w.nodes++
	expr := ast.Unparen(x)
	tv := w.p.Info.Types[expr]
	ordinary := &eagerLiteralValue{typ: want, source: x}
	if id, _ := expr.(*ast.Ident); id != nil && w.p.Info.ObjectOf(id) == types.Universe.Lookup("nil") {
		switch types.Unalias(want).(type) {
		case *types.Pointer, *types.Slice:
			ordinary.kind = eagerLiteralNil
			return ordinary
		}
		return nil
	}
	if b := eagerLiteralScalar(want); b != nil && tv.Value != nil && tv.Type != nil && types.AssignableTo(tv.Type, want) {
		valid := (tv.Value.Kind() == constant.Bool && b.Info()&types.IsBoolean != 0) ||
			(tv.Value.Kind() == constant.String && b.Info()&types.IsString != 0) ||
			(tv.Value.Kind() == constant.Int && b.Info()&types.IsInteger != 0)
		if valid {
			ordinary.kind = eagerLiteralConstant
			return ordinary
		}
		return nil
	}
	if tv.Type == nil || !types.Identical(tv.Type, want) {
		return nil
	}
	if a, ok := types.Unalias(want).(*types.Pointer); ok {
		var lit *ast.CompositeLit
		switch f := expr.(type) {
		case *ast.UnaryExpr:
			if f.Op != token.AND {
				return nil
			}
			lit, _ = ast.Unparen(f.X).(*ast.CompositeLit)
			if lit == nil || !types.Identical(w.p.Info.TypeOf(lit), a.Elem()) {
				return nil
			}
		case *ast.CompositeLit:
			// Go's element-type hint gives the elided literal *T even
			// though it constructs the pointed-to record rather than a
			// stored copy of a reference.
			if f.Type != nil {
				return nil
			}
			lit = f
		default:
			return nil
		}
		// The pointer and its record are one logical constructor at this
		// position, whether &T{...} is explicit or the element type elides
		// it. Only the record's actual child values descend a level.
		ordinary.pointee = w.recordValue(lit, a.Elem(), depth)
		if ordinary.pointee == nil {
			return nil
		}
		ordinary.kind = eagerLiteralPointer
		return ordinary
	}
	lit, _ := expr.(*ast.CompositeLit)
	if lit == nil {
		return nil
	}
	switch a := types.Unalias(want).(type) {
	case *types.Slice:
		ordinary.kind = eagerLiteralSlice
		for _, e := range lit.Elts {
			part := w.value(e, a.Elem(), depth+1)
			if part == nil {
				return nil
			}
			ordinary.elems = append(ordinary.elems, part)
		}
	case *types.Map:
		if depth != 0 || !types.Identical(a.Key(), types.Typ[types.String]) {
			return nil
		}
		ordinary.kind = eagerLiteralStringMap
		for _, e := range lit.Elts {
			pair, _ := e.(*ast.KeyValueExpr)
			if pair == nil {
				return nil
			}
			k := w.value(pair.Key, a.Key(), depth+1)
			v := w.value(pair.Value, a.Elem(), depth+1)
			if k == nil || k.kind != eagerLiteralConstant || v == nil {
				return nil
			}
			ordinary.entries = append(ordinary.entries, eagerLiteralMapEntry{k, v})
		}
	default:
		return nil
	}
	return ordinary
}

func (w *eagerLiteralPlanner) recordValue(lit *ast.CompositeLit, typ types.Type, depth int) *eagerLiteralValue {
	r, st := w.namedRecord(typ)
	if st == nil || !w.record[r] || depth > 64 || w.nodes == 20000 {
		return nil
	}
	w.nodes++
	out := &eagerLiteralValue{kind: eagerLiteralRecord, typ: typ, source: lit, record: r}
	if len(lit.Elts) == 0 {
		return out
	}
	_, keyed := lit.Elts[0].(*ast.KeyValueExpr)
	if !keyed && len(lit.Elts) != st.NumFields() {
		return nil
	}
	seen := map[*types.Var]bool{}
	for i, raw := range lit.Elts {
		expr := raw
		var f *types.Var
		if pair, yes := raw.(*ast.KeyValueExpr); yes {
			if !keyed {
				return nil
			}
			id, _ := pair.Key.(*ast.Ident)
			if id == nil {
				return nil
			}
			obj, _ := w.p.Info.Uses[id].(*types.Var)
			for j := 0; j < st.NumFields(); j++ {
				if st.Field(j) == obj {
					f = obj
					break
				}
			}
			expr = pair.Value
		} else if !keyed {
			f = st.Field(i)
		}
		if f == nil || seen[f] {
			return nil
		}
		part := w.value(expr, f.Type(), depth+1)
		if part == nil {
			return nil
		}
		seen[f] = true
		out.fields = append(out.fields, eagerLiteralField{f, part})
	}
	return out
}

// Type spelling used only with a checked constructor/layout. This does not
// broaden type acceptance in the general Emitter. The three indirections
// deliberately reuse the runtime's existing Go nil/header/identity ABI.
func (e Emitter) eagerLiteralStorageType(t types.Type, source ast.Node) string {
	if eagerLiteralScalar(t) != nil {
		return e.valueType(t, source)
	}
	switch x := types.Unalias(t).(type) {
	case *types.Named:
		return e.object(x.Obj(), x.Obj().Name())
	case *types.Pointer:
		e.c.usesPtr = true
		return "crate::go_ptr::Ptr<" + e.eagerLiteralStorageType(x.Elem(), source) + ">"
	case *types.Slice:
		e.c.usesSlice = true
		return "crate::go_slice::Slice<" + e.eagerLiteralStorageType(x.Elem(), source) + ">"
	case *types.Map:
		e.c.usesMap = true
		return "crate::go_map::Map<" + e.eagerLiteralStorageType(x.Key(), source) + ", " +
			e.eagerLiteralStorageType(x.Elem(), source) + ">"
	}
	e.reject(source, "lost typed eager aggregate representation")
	return ""
}

// The literal and its construction are kept in the original Go file's
// physical Rust leaf. No compiler-side map or record instance is evaluated
// and carried past translation. The enclosing startup plan owns when this
// expression runs and which already-zeroed package slot receives it.
func (e Emitter) emitEagerLiteralValue(v *eagerLiteralValue) string {
	switch v.kind {
	case eagerLiteralConstant:
		return e.eval(v.source, v.typ)
	case eagerLiteralNil:
		return "<" + e.eagerLiteralStorageType(v.typ, v.source) + ">::default()"
	case eagerLiteralPointer:
		return "<" + e.eagerLiteralStorageType(v.typ, v.source) + ">::new(" +
			e.emitEagerLiteralValue(v.pointee) + ")"
	case eagerLiteralRecord:
		var b strings.Builder
		b.WriteString(e.object(v.record.Obj(), v.record.Obj().Name()) + " {")
		for _, field := range v.fields {
			fmt.Fprintf(&b, "%s: %s, ", name(field.field.Name()), e.emitEagerLiteralValue(field.value))
		}
		b.WriteString("..Default::default()}")
		return b.String()
	case eagerLiteralSlice:
		elems := make([]string, len(v.elems))
		for i, elem := range v.elems {
			elems[i] = e.emitEagerLiteralValue(elem)
		}
		return "<" + e.eagerLiteralStorageType(v.typ, v.source) + ">::literal(vec![" +
			strings.Join(elems, ", ") + "])"
	case eagerLiteralStringMap:
		entries := make([]string, len(v.entries))
		for i, row := range v.entries {
			entries[i] = "(" + e.emitEagerLiteralValue(row.key) + ", " + e.emitEagerLiteralValue(row.value) + ")"
		}
		return "<" + e.eagerLiteralStorageType(v.typ, v.source) + ">::literal(vec![" +
			strings.Join(entries, ", ") + "])"
	}
	e.reject(v.source, "lost typed eager aggregate literal")
	return ""
}

// This representation is for the separately checked record group, not every
// Go record. Clone copies Go fields (header copy for slices and handles),
// Default produces Go zero fields. Keep ordinary Debug for containing Rust
// value records. For comparable records, pointer fields must compare
// Go slot identity instead of Rust structural equality.
func (e Emitter) emitEagerLiteralRecordType(n *types.Named, decl *ast.TypeSpec) string {
	r := n.Underlying().(*types.Struct)
	vis := "pub"
	if !n.Obj().Exported() {
		vis = "pub(crate)"
	}
	var b strings.Builder
	traits := "Clone, Debug, Default"
	comparable := types.Comparable(n)
	var equal []string
	hasPointer := false
	if comparable {
		for i := 0; i < r.NumFields(); i++ {
			f := r.Field(i)
			owner := name(f.Name())
			switch {
			case eagerLiteralScalar(f.Type()) != nil:
				equal = append(equal, "self."+owner+" == other."+owner)
			default:
				p, _ := types.Unalias(f.Type()).(*types.Pointer)
				if p == nil || e.c.eagerStartupRecord(p.Elem()) == nil {
					e.reject(decl, "comparable eager record lost its scalar or owned pointer field")
				}
				hasPointer = true
				equal = append(equal, "self."+owner+".same_scalar_slot(&other."+owner+")")
			}
		}
		if !hasPointer {
			traits += ", PartialEq, Eq"
		}
	}
	typeName := name(n.Obj().Name())
	fmt.Fprintf(&b, "#[derive(%s)]\n%s struct %s {\n", traits, vis, typeName)
	for i := 0; i < r.NumFields(); i++ {
		field := r.Field(i)
		vis := "pub(crate)"
		if field.Exported() {
			vis = "pub"
		}
		fmt.Fprintf(&b, "%s %s: %s,\n", vis, name(field.Name()), e.eagerLiteralStorageType(field.Type(), decl))
	}
	b.WriteString("}\n")
	if hasPointer {
		e.c.usesPtr, e.c.usesScalarPointerIdentity = true, true
		fmt.Fprintf(&b, "impl PartialEq for %s {\n    fn eq(&self, other: &Self) -> bool { %s }\n}\n",
			typeName, strings.Join(equal, " && "))
		fmt.Fprintf(&b, "impl Eq for %s {}\n", typeName)
	}
	return b.String()
}

// The normal package initializer owns this slot's phase and validates every
// retained use. The literal lowerer supplies only its typed zero header and
// the one original eager store: not a lazy runtime or a new alias policy.
func (e Emitter) emitEagerLiteralSlot(plan *eagerLiteralAssignment) (string, string) {
	slot := plan.destination
	sym := "_rg_init_global_" + name(slot.Name())
	typ := e.eagerLiteralStorageType(slot.Type(), plan.root.source)
	return fmt.Sprintf("std::thread_local! { pub(crate) static %s: std::cell::RefCell<%s> = std::cell::RefCell::new(Default::default()); }\n",
		sym, typ), sym + " as " + name(slot.Name())
}

func (e Emitter) emitEagerLiteralStore(plan *eagerLiteralAssignment) string {
	if e.c.closedPackageInit == nil || !e.c.closedInitGlobal(plan.destination) || plan.destination.Pkg() != e.p.Type {
		e.reject(plan.root.source, "eager aggregate construction requires a checked package startup slot")
	}
	// Evaluate all fresh allocations first. Storing the new Go map header
	// must not hold a borrow over user-visible earlier initialization.
	return "{ let _rg_pkg_rhs = " + e.emitEagerLiteralValue(plan.root) + ";\n" +
		e.closedInitStore(plan.destination, "_rg_pkg_rhs") + "}\n"
}
