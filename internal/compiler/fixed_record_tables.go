package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Go's named value records and fixed-array literal emitter already supply
// field coercions, zero values for missing fields/slots, and the running
// index after an explicit key. Extend only the package initializer proof.
// No runtime field expressions, record globals, mutable referents, or new
// address/slice escape rules. Record the actual typed binding before any
// file emits so both cross-file and cross-package reads get the same route.
func (c *Compiler) collectFixedRecordTables() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			for _, raw := range f.Decls {
				decl, ok := raw.(*ast.GenDecl)
				if !ok || decl.Tok != token.VAR {
					continue
				}
				for _, raw := range decl.Specs {
					s := raw.(*ast.ValueSpec)
					if len(s.Names) != 1 || s.Names[0].Name == "_" || len(s.Values) != 1 {
						continue
					}
					v := p.Info.Defs[s.Names[0]].(*types.Var)
					a, ok := v.Type().(*types.Array)
					if !ok || !e.plainNamedValueRecord(a.Elem()) {
						continue
					}
					lit, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
					if !ok || !types.Identical(p.Info.TypeOf(lit), a) || len(lit.Elts) == 0 {
						// Empty zero arrays have their existing lowering.
						continue
					}
					if e.constantRecordArrayRows(lit, a.Elem()) {
						if !fixedRecordTableFitsStack(a) {
							e.reject(s, "populated fixed record table exceeds the 64 KiB native value storage bound")
						}
						if c.fixedRecordTables == nil {
							c.fixedRecordTables = make(map[*types.Var]bool)
						}
						c.fixedRecordTables[v] = true
					}
				}
			}
		}
	}
}

func (e Emitter) constantRecordArrayRows(lit *ast.CompositeLit, row types.Type) bool {
	for _, x := range lit.Elts {
		if pair, ok := x.(*ast.KeyValueExpr); ok {
			if e.p.Info.Types[pair.Key].Value == nil {
				return false
			}
			x = pair.Value
		}
		if !types.Identical(e.p.Info.TypeOf(x), row) || !e.literalRecordRow(x) {
			return false
		}
	}
	return true
}

// The existing Rust array literal, thread-local initialization and any
// whole-value reads can carry several stack temporaries in debug builds.
// Bound the inline storage of newly populated tables, not Go's ABI size:
// the shared Rust string runtime can store three pointer-width words.
const fixedRecordTableMaxStorage int64 = 64 * 1024

func fixedRecordFieldStorage(t types.Type) (size, alignment int64) {
	b, ok := types.Unalias(t).(*types.Basic)
	if !ok {
		return 0, 0
	}
	switch b.Kind() {
	case types.Bool, types.Int8, types.Uint8:
		return 1, 1
	case types.Int16, types.Uint16:
		return 2, 2
	case types.Int32, types.Uint32:
		return 4, 4
	case types.Int, types.Uint, types.Int64, types.Uint64, types.Float64:
		return 8, 8
	case types.String:
		return 24, 8
	}
	return 0, 0
}

func fixedRecordTableFitsStack(a *types.Array) bool {
	row, ok := types.Unalias(a.Elem()).Underlying().(*types.Struct)
	if !ok {
		return false
	}
	rowAlign := int64(1)
	for i := 0; i < row.NumFields(); i++ {
		_, align := fixedRecordFieldStorage(row.Field(i).Type())
		if align == 0 {
			return false
		}
		rowAlign = max(rowAlign, align)
	}
	var rowSize int64
	for i := 0; i < row.NumFields(); i++ {
		size, _ := fixedRecordFieldStorage(row.Field(i).Type())
		// Charge each field a row-aligned stride, which bounds the
		// padding for any Rust field order. Use the widest string ABI
		// even if the smaller representation is selected during emit.
		rowSize += (size + rowAlign - 1) / rowAlign * rowAlign
		if rowSize > fixedRecordTableMaxStorage {
			return false
		}
	}
	// Charge at least one byte for empty records so their array
	// initialization work is bounded too. Avoid a size multiplication.
	return a.Len() <= fixedRecordTableMaxStorage/max(rowSize, 1)
}

// The checked constant initializer has no effects to move across index
// evaluation. Evaluate the index before the read, and clone just the
// selected Go value (a separate copy, never a mutable reference).
func (e Emitter) fixedRecordTableRead(x *ast.IndexExpr, v *types.Var) string {
	return "{ let _g_fixed_index = usize::try_from(" + e.eval(x.Index, nil) +
		").expect(\"array index out of range\"); " + e.fixedRecordTableRow(v, "_g_fixed_index") + " }"
}

func (e Emitter) fixedRecordTableRow(v *types.Var, index string) string {
	return e.object(v, v.Name()) +
		".with(|_g_table| _g_table.get(" + index + ").expect(\"array index out of range\").clone())"
}
