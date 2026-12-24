package compiler

import (
	"fmt"
	"go/types"
	"strings"
)

// Ordinary Go struct value conversion can change the nominal type (or
// ignored struct tags) while leaving the value of every actual field the
// same. Generated records with different nominal IR IDs are different
// Rust types: a Rust cast or cloning the whole source record is not a
// value conversion. Build the target record by copying actual fields.
// This initial bounded case requires identical component Go types and
// identical Rust carriers; it does not reinterpret pointers or convert
// nested components whose representation has not been proved.
func (e irRustEmitter) memoryRecordValueConvert(i IRInstr, from, to IRTypeID, a, b IRType) (string, bool, error) {
	if a.Kind != IRTypeStruct || b.Kind != IRTypeStruct {
		return "", false, nil
	}
	fail := func(message string) (string, bool, error) {
		return "", true, irUnsupported(i.Span, "%s", message)
	}
	if i.Op != IRConvert || from == 0 || to == 0 ||
		int(from) >= len(e.p.Types) || int(to) >= len(e.p.Types) ||
		i.Type == 0 || int(i.Type) >= len(e.p.Types) ||
		len(i.Inputs) != 1 || len(i.Results) != 1 || len(i.Places) != 0 {
		return fail("typed record conversion lacks its checked source and result")
	}
	srcGo, dstGo := e.p.Types[from].Go, e.p.Types[to].Go
	if srcGo == nil || dstGo == nil || e.p.Types[i.Type].Go == nil ||
		!types.Identical(dstGo, e.p.Types[i.Type].Go) {
		return fail("typed record conversion target metadata differs")
	}
	// Identical Go types use the ordinary existing whole-value Clone.
	if types.Identical(srcGo, dstGo) {
		return "", false, nil
	}
	src, ok := types.Unalias(srcGo).Underlying().(*types.Struct)
	dst, valid := types.Unalias(dstGo).Underlying().(*types.Struct)
	if !ok || !valid || !types.ConvertibleTo(srcGo, dstGo) ||
		!types.IdenticalIgnoreTags(src, dst) || src.NumFields() != dst.NumFields() ||
		len(a.Fields) != src.NumFields() || len(b.Fields) != dst.NumFields() {
		return fail("typed record conversion requires the actual checked identical underlying record")
	}
	// Reject any special native or opaque record carrier before
	// selecting fields. Ordinary record declarations are owned by
	// memoryRecordDecl, which supplies these same checked ordinals.
	srcCarrier, err := e.rustType(from)
	if err != nil {
		return "", true, err
	}
	dstCarrier, err := e.rustType(to)
	if err != nil {
		return "", true, err
	}
	if srcCarrier != "crate::go_memory_types::"+e.memoryRecordName(from) ||
		dstCarrier != "crate::go_memory_types::"+e.memoryRecordName(to) {
		return fail("typed record conversion requires ordinary generated record carriers")
	}
	fieldMatches := func(row IRField, f *types.Var, tag string) bool {
		if row.Go == nil || f == nil || row.Type == 0 || int(row.Type) >= len(e.p.Types) {
			return false
		}
		actual := e.p.Types[row.Type].Go
		// The interner can retain the actual structurally identical
		// field object of a different Go record declaration. Require
		// its canonical field identity, type, embedding, tag and
		// ordinal, not pointer equality of interned checker objects.
		return row.Name == f.Name() && row.Go.Id() == f.Id() &&
			row.Embedded == f.Embedded() && row.Go.Embedded() == f.Embedded() &&
			row.Tag == tag && actual != nil && types.Identical(actual, f.Type()) &&
			types.Identical(row.Go.Type(), f.Type())
	}
	var fields []string
	source := "(" + e.value(i.Inputs[0]) + ")"
	for j := 0; j < src.NumFields(); j++ {
		sf, df := src.Field(j), dst.Field(j)
		af, bf := a.Fields[j], b.Fields[j]
		if sf.Id() != df.Id() || sf.Embedded() != df.Embedded() ||
			!fieldMatches(af, sf, src.Tag(j)) || !fieldMatches(bf, df, dst.Tag(j)) {
			return fail("typed record conversion field identity differs")
		}
		// Ignoring tags can also allow conversions involving nested
		// different structs or pointers to those structs. Do not
		// silently substitute a copied/new referent in that case.
		if !types.Identical(sf.Type(), df.Type()) {
			return fail("typed record conversion changes a nested component type")
		}
		left, err := e.rustType(af.Type)
		if err != nil {
			return "", true, err
		}
		right, err := e.rustType(bf.Type)
		if err != nil {
			return "", true, err
		}
		if left != right {
			return fail("typed record conversion changes a nested component representation")
		}
		// Ordinary generated Clone copies fixed arrays/record values
		// and only the descriptors of slices, maps, pointers and
		// callable/interface values. There is no user code or
		// second evaluation of the original source expression.
		fields = append(fields, fmt.Sprintf("%s: %s.%s.clone()", e.memoryFieldName(j, bf.Name), source, e.memoryFieldName(j, af.Name)))
	}
	return dstCarrier + " { " + strings.Join(fields, ", ") + " }", true, nil
}
