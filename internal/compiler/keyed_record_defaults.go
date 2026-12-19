package compiler

import (
	"go/ast"
	"go/types"
)

// directKeyedRecordOmissions selects an alternative constructor for simple
// already admitted named records. Our ordinary emitted struct derives Default
// field-by-field; using a whole struct update also initializes the values that
// the explicit fields then discard. Require an explicit builtin string field,
// whose ordinary Str default is a backing allocation, before changing output.
func directKeyedRecordOmissions(p *Package, n *ast.CompositeLit, rec *types.Named) []*types.Var {
	obj := rec.Obj()
	if obj.Pkg() != p.Type || obj.Parent() != p.Type.Scope() ||
		rec.TypeParams().Len() != 0 || rec.TypeArgs().Len() != 0 {
		return nil
	}
	// Do not infer layout from an elided, aliased, or instantiated Type AST.
	ident, _ := ast.Unparen(n.Type).(*ast.Ident)
	if ident == nil || p.Info.ObjectOf(ident) != obj {
		return nil
	}
	st, ok := rec.Underlying().(*types.Struct)
	if !ok || len(n.Elts) == 0 || len(n.Elts) >= st.NumFields() {
		return nil
	}
	members := make(map[*types.Var]bool, st.NumFields())
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		if f.Embedded() || f.Name() == "_" || st.Tag(i) != "" || !directKeyedRecordField(f.Type()) {
			return nil
		}
		members[f] = false
	}
	hasExplicitString := false
	for _, el := range n.Elts {
		kv, ok := el.(*ast.KeyValueExpr)
		if !ok {
			return nil
		}
		id, _ := kv.Key.(*ast.Ident)
		f, _ := p.Info.Uses[id].(*types.Var)
		if seen, present := members[f]; !present || seen {
			return nil
		}
		members[f] = true
		hasExplicitString = hasExplicitString || f.Type() == types.Typ[types.String]
	}
	if !hasExplicitString {
		return nil
	}
	// Source order of explicit expressions is controlled by the existing
	// emitter. Defaults occur after those expressions, in declaration order,
	// matching the relative order of omitted fields in the derived update.
	missing := make([]*types.Var, 0, st.NumFields()-len(n.Elts))
	for i := 0; i < st.NumFields(); i++ {
		if f := st.Field(i); !members[f] {
			missing = append(missing, f)
		}
	}
	return missing
}

func directKeyedRecordField(t types.Type) bool {
	// Exclude aliases, named wrappers, arrays (including addressable ArrayField
	// storage), records, interfaces and specialty layouts from this first path.
	// The admitted basic type and slice fields use their own Default; a nil
	// slice must not be constructed as a fresh non-nil empty allocation.
	if s, ok := t.(*types.Slice); ok {
		t = s.Elem()
	}
	b, ok := t.(*types.Basic)
	return ok && b.Info()&types.IsUntyped == 0 && b.Kind() != types.Uintptr &&
		b.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsString) != 0
}
