package compiler

import (
	"go/ast"
	"go/types"
)

// The already-implemented addressable Go Value adapter holds the actual
// options record. This is a join, not a second flag parser or reflection
// runtime. It is kept separate from the source-only argv/wire census.
type preparedNativeCLIPositionalReflect struct {
	c *Compiler
	source *nativeCLIPositionalFlagSources
	binding *joinedReflectRecordBinding
	faults *addressableReflectFaultPlan
}

func prepareNativeCLIPositionalReflect(c *Compiler, source *nativeCLIPositionalFlagSources,
	binding *joinedReflectRecordBinding, faults *addressableReflectFaultPlan,
) *preparedNativeCLIPositionalReflect {
	if c == nil || c.rustLayout != nil || c.heapProfileName != heapMode ||
		source == nil || source.stores == nil || binding == nil || binding.pkg != source.pkg ||
		binding.metadata == nil || binding.writable == nil || faults == nil || binding.writable != faults.values {
		return nil
	}
	v := binding.writable
	root := v.root
	if root == nil || root.pkg != source.pkg || root.fn != source.parse ||
		!types.Identical(root.typ, source.options.Type()) || len(root.fields) != len(v.metadata) ||
		checkedInitImport(source.pkg, binding.imported) == nil ||
		faults.origins[source.stores.active] != reflectOriginOption ||
		faults.origins[source.stores.positional] != reflectOriginSliceCopy {
		return nil
	}
	input, ok := root.inputs[source.call]
	if !ok || input.address != source.address || input.local != source.options {
		return nil
	}
	found := 0
	for i, field := range root.fields {
		name := ""
		switch field.field {
		case source.argsField:
			name = "args"
		case source.jsonField:
			name = "jsonargs"
		}
		if name == "" {
			continue
		}
		if field.kind != reflectSlotAnys {
			return nil
		}
		long, positional, short := false, false, false
		for _, tag := range v.metadata[i] {
			switch tag.key {
			case "long":
				long = tag.value == name
			case "positional":
				positional = tag.value == ""
			case "short":
				short = true
			}
		}
		if !long || !positional || short {
			return nil
		}
		found++
	}
	if found != 2 {
		return nil
	}
	for _, write := range []*ast.CallExpr{source.stores.raw[0], source.stores.raw[1], source.stores.pad, source.stores.regular} {
		if write == nil || v.calls[write] != reflectValueSet || !faults.checked[write] || len(write.Args) != 1 {
			return nil
		}
		app, _ := ast.Unparen(write.Args[0]).(*ast.CallExpr)
		if app == nil || v.calls[app] != reflectAppendOne || !faults.checked[app] || len(app.Args) != 2 {
			return nil
		}
		inner, _ := ast.Unparen(app.Args[1]).(*ast.CallExpr)
		if inner == nil || !faults.checked[inner] {
			return nil
		}
		op := reflectValueString
		if write == source.stores.pad {
			op = reflectZeroElem
		}
		if v.calls[inner] != op {
			return nil
		}
	}
	return &preparedNativeCLIPositionalReflect{c, source, binding, faults}
}

func (q *preparedNativeCLIPositionalReflect) ownsCheckedFields(c *Compiler, p *Package, fn *types.Func,
	call *ast.CallExpr, address *ast.UnaryExpr, args, jsonArgs *types.Var, stores *nativeCLIPositionalFlagStores,
) bool {
	return q != nil && q.c == c && q.source != nil && q.binding != nil && q.faults != nil &&
		p == q.source.pkg && fn == q.source.parse && call == q.source.call && address == q.source.address &&
		args == q.source.argsField && jsonArgs == q.source.jsonField && stores == q.source.stores
}

func (q *preparedNativeCLIPositionalReflect) afterStartup(c *Compiler, init *closedPackageInitPlan,
	installed *joinedReflectRecordBinding, faults *addressableReflectFaultPlan,
) bool {
	return q != nil && c != nil && q.c == c && init != nil && c.closedPackageInit == init && !init.stockTestOnly &&
		installed != nil && q.binding == installed && q.faults == faults && installed.writable == faults.values &&
		q.source != nil && c.hasOrdinaryAnyDataRole(q.source.pkg)
}
