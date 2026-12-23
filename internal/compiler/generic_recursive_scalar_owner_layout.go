package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// A generic owner outside the node arena must retain strong handles. Using an
// Edge here would let a list become dangling when its last temporary node
// handle leaves scope. This layout is not permission to copy the owner or to
// admit calls: the context still has to close their original Go uses.
type concreteRecursiveScalarOwnerLayout struct {
	named   *types.Named
	targets map[*types.Var]bool
}

func checkedConcreteRecursiveScalarOwnerLayout(owner *types.Named, node *concreteRecursiveScalarLayout) *concreteRecursiveScalarOwnerLayout {
	if owner == nil || node == nil || owner.TypeArgs().Len() != 1 ||
		!types.Identical(owner.TypeArgs().At(0), node.runtime.named.TypeArgs().At(0)) {
		return nil
	}
	origin := owner.Origin()
	obj := origin.Obj()
	if origin == owner || origin == node.runtime.named.Origin() || obj == nil || obj.Pkg() == nil ||
		obj.Parent() != obj.Pkg().Scope() || origin.TypeParams().Len() != 1 {
		return nil
	}
	formal := origin.TypeParams().At(0)
	if !unconstrainedParam(formal) {
		return nil
	}
	before, ok := origin.Underlying().(*types.Struct)
	after, actualOK := owner.Underlying().(*types.Struct)
	if !ok || !actualOK || before.NumFields() != after.NumFields() {
		return nil
	}
	r := &concreteRecursiveScalarOwnerLayout{named: owner, targets: map[*types.Var]bool{}}
	for i := 0; i < before.NumFields(); i++ {
		from, to := before.Field(i), after.Field(i)
		if from.Embedded() || from.Name() == "_" || before.Tag(i) != "" ||
			from.Origin() != to.Origin() {
			return nil
		}
		if ptr, ok := from.Type().(*types.Pointer); ok {
			target, ok := ptr.Elem().(*types.Named)
			concrete, resolved := to.Type().(*types.Pointer)
			if !ok || !resolved || target.Origin() != node.runtime.named.Origin() ||
				target.TypeArgs().Len() != 1 || !types.Identical(target.TypeArgs().At(0), formal) ||
				!types.Identical(concrete.Elem(), node.runtime.named) {
				return nil
			}
			r.targets[to] = true
			continue
		}
		if !genericScalar(from.Type()) || !types.Identical(from.Type(), to.Type()) {
			return nil
		}
	}
	if len(r.targets) == 0 {
		return nil
	}
	return r
}

// The symbol names come from the certified concrete inventory, not from the
// names or positions of any particular package's declarations.
func (e Emitter) recursiveScalarOwnerDecl(at ast.Node, layout *concreteRecursiveScalarOwnerLayout, symbol, nodeSymbol string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "#[derive(Debug, Default)]\npub struct %s {\n", symbol)
	record := layout.named.Underlying().(*types.Struct)
	for i := 0; i < record.NumFields(); i++ {
		f := record.Field(i)
		visibility := "pub(crate)"
		if f.Exported() {
			visibility = "pub"
		}
		var carrier string
		if layout.targets[f] {
			carrier = "crate::go_recursive_record::RecursivePtr<" + nodeSymbol + ">"
		} else {
			carrier = e.valueType(f.Type(), at)
		}
		fmt.Fprintf(&out, "%s %s: %s,\n", visibility, name(f.Name()), carrier)
	}
	out.WriteString("}\n")
	return out.String()
}
