package compiler

import (
	"fmt"
	"go/types"
	"strings"
)

// concreteSharedScalarSliceValue keeps integer metadata by value and the
// single scalar slice as a Go header. Cloning this record copies metadata
// and the header; its mutable backing remains shared. Allocation or copying
// of backing storage is still the original function body's responsibility.
//
// This is a layout and direct-field proof, not permission to compile a
// generic family. A caller still has to close the original bodies/signatures
// and the selected use/escape graph before linking this representation.
type concreteSharedScalarSliceValue struct {
	named     *types.Named
	record    *types.Struct
	sliceSlot int
	element   *types.Basic
}

func checkedConcreteSharedScalarSliceValue(t types.Type) *concreteSharedScalarSliceValue {
	n, ok := t.(*types.Named)
	if !ok || n == nil || n == n.Origin() || n.TypeArgs().Len() != 1 {
		return nil
	}
	origin := n.Origin()
	obj := origin.Obj()
	if obj == nil || obj.Pkg() == nil || obj.Parent() != obj.Pkg().Scope() ||
		obj.IsAlias() || origin.TypeParams().Len() != 1 || !unconstrainedParam(origin.TypeParams().At(0)) {
		return nil
	}
	arg, _ := types.Unalias(n.TypeArgs().At(0)).(*types.Basic)
	// The first consumers use exact Go int and byte/uint8. Named numeric
	// types need their own conversion/formatting decisions.
	if arg == nil || arg.Kind() != types.Int && arg.Kind() != types.Uint8 {
		return nil
	}
	generic, _ := origin.Underlying().(*types.Struct)
	row, _ := n.Underlying().(*types.Struct)
	if generic == nil || row == nil || row.NumFields() < 2 || row.NumFields() != generic.NumFields() {
		return nil
	}
	out := &concreteSharedScalarSliceValue{named: n, record: row, sliceSlot: -1, element: types.Typ[arg.Kind()]}
	for i := range row.NumFields() {
		f, src := row.Field(i), generic.Field(i)
		if f.Origin() != src.Origin() || f.Pkg() != obj.Pkg() || f.Name() == "_" ||
			f.Exported() || f.Embedded() || row.Tag(i) != "" || generic.Tag(i) != "" {
			return nil
		}
		if types.Identical(src.Type(), types.Typ[types.Int]) && types.Identical(f.Type(), src.Type()) {
			continue
		}
		formerSlice, ok := src.Type().(*types.Slice)
		slice, live := f.Type().(*types.Slice)
		if !ok || !live || out.sliceSlot >= 0 ||
			!types.Identical(formerSlice.Elem(), origin.TypeParams().At(0)) ||
			!types.Identical(slice.Elem(), out.element) {
			return nil
		}
		out.sliceSlot = i
	}
	if out.sliceSlot < 0 {
		return nil
	}
	return out
}

// Direct value selections only. This does not extend to implicit pointer
// dereference, a structurally similar family, or a different specialization.
func (l *concreteSharedScalarSliceValue) directField(s *types.Selection) (*types.Var, bool) {
	if l == nil || s == nil || s.Kind() != types.FieldVal || s.Indirect() ||
		len(s.Index()) != 1 || !types.Identical(s.Recv(), l.named) {
		return nil, false
	}
	i := s.Index()[0]
	v, ok := s.Obj().(*types.Var)
	if !ok || i < 0 || i >= l.record.NumFields() {
		return nil, false
	}
	f := l.record.Field(i)
	if f.Origin() != v.Origin() || !types.Identical(f.Type(), s.Type()) {
		return nil, false
	}
	return f, i == l.sliceSlot
}

func (l *concreteSharedScalarSliceValue) rustDecl(symbol string) string {
	if l == nil || symbol == "" {
		return ""
	}
	elem := "i64"
	if l.element.Kind() == types.Uint8 {
		elem = "u8"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "#[allow(non_camel_case_types)]\n#[derive(Clone, Debug, Default)]\npub struct %s {\n", symbol)
	for i := range l.record.NumFields() {
		typ := "i64"
		if i == l.sliceSlot {
			typ = "crate::go_slice::Slice<" + elem + ">"
		}
		fmt.Fprintf(&b, "pub(crate) %s: %s,\n", name(l.record.Field(i).Name()), typ)
	}
	b.WriteString("}\n")
	return b.String()
}
