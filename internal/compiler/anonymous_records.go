package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"sort"
	"strings"
)

const nestedAnonRecordOrder = "nested anonymous test record mixes calls with potentially trapping operands"

// Only the extended anonymous test-row path can embed a recursively plain
// record not already admitted by the older flat named-field representation.
func (e Emitter) nestedAnonTestRecord(t types.Type) bool {
	r, ok := t.(*types.Struct)
	if !e.test || !ok {
		return false
	}
	if e.c.finiteValueTestRows[r] {
		return true
	}
	for i := 0; i < r.NumFields(); i++ {
		ft := r.Field(i).Type()
		if e.testRecordVectorField(ft) != nil {
			return true
		}
		if e.plainNamedValueRecord(ft) && !e.c.checkPlainRecord(ft, false) {
			return true
		}
	}
	return false
}

// Reuse one Rust type for structurally identical Go records. Field names
// include their package identity when unexported, as in Go assignability.
func (e Emitter) anonRecord(r *types.Struct, n ast.Node) string {
	type fieldSig struct{ ID, GoType string }
	keys := make([]fieldSig, 0, r.NumFields())
	var body strings.Builder

	// A module-level anonymous row cannot name a block-local item.
	// Parameterize only those fields and specialize to each actual local
	// record at use sites; the named record itself remains in its block.
	type localParam struct{ formal, actual string }
	indices := map[*types.Named]int{}
	var locals []localParam
	hasSlice := false
	hasError := false
	hasScalarPointer := false
	hasWallTime := false
	for i := 0; i < r.NumFields(); i++ {
		f := r.Field(i)
		if f.Embedded() || f.Name() == "_" || r.Tag(i) != "" {
			e.reject(n, "anonymous records support only plain scalar fields")
		}
		var rt, typeKey string
		ft := f.Type()
		if local, _ := e.localTestRecord(ft); local != nil {
			k, seen := indices[local]
			if !seen {
				k = len(locals)
				indices[local] = k
				locals = append(locals, localParam{fmt.Sprintf("Local%d", k), localTestRecordName(local)})
			}
			rt = locals[k].formal
			// TypeString alone can spell distinct same-named local types
			// identically. Key by the named declaration identity as well.
			typeKey = "@lexical-test:" + locals[k].actual
		} else if e.test && testRuneMatrix(ft) {
			e.c.usesRuneTestValues = true
			hasSlice = true
			rt = e.valueType(ft, n)
			ft = types.NewSlice(types.NewSlice(types.Typ[types.Int32]))
		} else if e.test && e.c.localIntMatrixTestRows[r] && intTestTableMatrixDepth(ft) == 2 {
			hasSlice = true
			rt = e.valueType(ft, n)
		} else if normalized := testPlainScalarSlice(ft); e.test && normalized != nil {
			hasSlice = true
			rt = e.valueType(ft, n)
			ft = normalized
		} else if vector := e.testRecordVectorField(ft); vector != nil {
			// Copy only the slice header; each record keeps its own ordinary value fields.
			hasSlice = true
			rt = e.valueType(vector, n)
		} else if e.wallFixtureRow(r) && e.wallFixtureValueType(ft) == "crate::go_wall_calendar::Wall" {
			hasWallTime = true
			rt = e.valueType(ft, n)
		} else if named, ok := ft.(*types.Named); e.test && ok && e.c.checkPlainRecord(named, false) {
			// Named flat test records keep their exact Go identity.
			rt = e.valueType(named, n)
		} else if e.test && e.c.scalarPointerTestRows[r] && scalarPointerElem(ft) == types.Typ[types.String] {
			hasScalarPointer = true
			rt = e.valueType(ft, n)
		} else if e.test && (e.c.testErrorRows[r] || e.wallFixtureRow(r)) && goError(ft) {
			hasError = true
			rt = e.valueType(ft, n)
		} else if e.test && e.c.finiteValueTestRows[r] && e.c.finiteValueRowField(ft) {
			// The nested value is an ordinary owned Go copy. Do not reuse
			// the row's storage as an address of its payload.
			e.c.usesValueRecordPaths = true
			rt = e.valueType(ft, n)
		} else if e.test && e.plainNamedValueRecord(ft) {
			e.c.usesValueRecordPaths = true
			rt = e.valueType(ft, n)
		} else {
			rt = e.basic(ft, n)
		}
		if typeKey == "" {
			// Go type identity treats byte/uint8 and rune/int32 as identical,
			// including as the element of an admitted anonymous test slice.
			// Never strip a genuinely named record or element type.
			if b, ok := ft.(*types.Basic); ok {
				ft = types.Typ[b.Kind()]
			}
			typeKey = types.TypeString(ft, func(p *types.Package) string { return p.Path() })
		}
		keys = append(keys, fieldSig{types.Id(f.Pkg(), f.Name()), typeKey})
		fmt.Fprintf(&body, "%s %s: %s,\n", e.c.libraryMemberVisibility(f.Name()), name(f.Name()), rt)
	}
	key, err := json.Marshal(keys)
	if err != nil {
		e.reject(n, "cannot encode anonymous record type")
	}
	id := fmt.Sprintf("Anon_%x", sha256.Sum256(key))
	traits := "Clone, Debug, Default, PartialEq"
	if hasSlice || hasError || hasScalarPointer || hasWallTime {
		// Checked pointer rows are only read as fields, never compared as records.
		// Slice rows are not comparable; error rows use Go identity, not Rust derive.
		traits = "Clone, Debug, Default"
	} else if !hasFloatField(r) {
		traits += ", Eq"
	}
	if e.c.anonRecords == nil {
		e.c.anonRecords = map[string]string{}
	}
	if e.production() {
		if e.c.anonProduction == nil {
			e.c.anonProduction = map[string]bool{}
		}
		e.c.anonProduction[id] = true
	}
	var formal, actual string
	if len(locals) != 0 {
		var f, a []string
		for _, local := range locals {
			f = append(f, local.formal)
			a = append(a, local.actual)
		}
		formal = "<" + strings.Join(f, ", ") + ">"
		actual = "<" + strings.Join(a, ", ") + ">"
	}
	e.c.anonRecords[id] = fmt.Sprintf("#[allow(non_camel_case_types)]\n#[derive(%s)]\npub struct %s%s {\n%s}\n", traits, id, formal, body.String())
	return "crate::go_records::" + id + actual
}
func (c *Compiler) emitAnonRecords() string {
	keys := make([]string, 0, len(c.anonRecords))
	for k := range c.anonRecords {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var out strings.Builder
	out.WriteString("// Generated anonymous scalar records. Do not edit.\n")
	for _, k := range keys {
		if !c.anonProduction[k] {
			out.WriteString("#[cfg(test)]\n")
		}
		out.WriteString(c.anonRecords[k])
	}
	return out.String()
}

// Go permits assignment or equality between an unnamed record and a distinct
// named record with the same fields. Our generated Rust records are nominal;
// reject those mixed forms before emitting invalid Rust.
func mixedRecordTypes(a, b types.Type) bool {
	if a == nil || b == nil || types.Identical(a, b) {
		return false
	}
	_, x := a.Underlying().(*types.Struct)
	_, y := b.Underlying().(*types.Struct)
	return x && y
}

// Anonymous test rows can keep a copied slice header for builtin scalars.
// Return its canonical key type, stripping aliases but not named elements.
func testPlainScalarSlice(t types.Type) *types.Slice {
	s, ok := types.Unalias(t).(*types.Slice)
	if !ok {
		return nil
	}
	b, ok := types.Unalias(s.Elem()).(*types.Basic)
	if !ok || b.Kind() == types.Uintptr || b.Kind() != types.Float64 && b.Info()&(types.IsBoolean|types.IsInteger|types.IsString) == 0 {
		return nil
	}
	return types.NewSlice(types.Typ[b.Kind()])
}
