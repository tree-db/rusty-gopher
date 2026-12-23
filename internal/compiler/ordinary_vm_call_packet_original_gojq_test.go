//go:build gojq_original_argv_qualification

package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"path/filepath"
	"testing"
)

// Both incoming tickets were checked from this same loaded package and
// authenticated physical code.go, compiler.go, env.go and execute.go. This
// census must not activate or claim an unowned callback result/runtime.
func auditOriginalGoJQCallPackets(t *testing.T, c *Compiler, words *ordinaryWordRecordPlan, scratch *ordinaryAnyScratchPlan) {
	t.Helper()
	p := c.prepareOrdinaryVMCallPackets(words, scratch)
	if p == nil || len(p.literals) != 16 || len(p.factories) != 1 || len(p.fields) != 1 || len(p.fieldCalls) != 1 {
		t.Fatalf("unchanged VM packet producer and consumer census is incomplete: %#v", p)
	}
	site := func(node ast.Node) string {
		pt := c.fs.PositionFor(node.Pos(), false)
		return fmt.Sprintf("%s:%d", filepath.Base(pt.Filename), pt.Line)
	}
	typesAtSite := map[string]string{
		"compiler.go:503": "field", "compiler.go:631": "field", "compiler.go:806": "factory",
		"compiler.go:978": "method", "compiler.go:988": "method", "compiler.go:995": "method",
		"compiler.go:1022": "field", "compiler.go:1063": "named", "compiler.go:1079": "named",
		"compiler.go:1104": "named", "compiler.go:1121": "field", "compiler.go:1126": "named",
		"compiler.go:1132": "factory", "compiler.go:1140": "named", "compiler.go:1370": "field",
		"compiler.go:1558": "field",
	}
	for lit, callback := range p.literals {
		kind := ""
		switch x := ast.Unparen(callback).(type) {
		case *ast.Ident:
			if fn, _ := p.pkg.Info.Uses[x].(*types.Func); fn != nil {
				kind = "named"
			}
		case *ast.CallExpr:
			id, _ := ast.Unparen(x.Fun).(*ast.Ident)
			if fn, _ := p.pkg.Info.Uses[id].(*types.Func); p.factories[fn] != nil {
				factory := p.factories[fn]
				if len(factory.captured) == 1 && site(factory.literal) == "compiler.go:811" &&
					factory.captured[0].Name() == "label" && types.Identical(factory.captured[0].Type(), types.Typ[types.String]) {
					kind = "factory"
				}
			}
		case *ast.SelectorExpr:
			if sel := p.pkg.Info.Selections[x]; sel != nil && sel.Kind() == types.MethodVal {
				if _, ok := ordinaryVMCheckedProvider(p.pkg, callback); ok {
					kind = "method"
				}
			} else if sel != nil {
				if f, _ := sel.Obj().(*types.Var); p.fields[f][x] {
					kind = "field"
				}
			}
		}
		point := site(lit)
		if kind == "" || typesAtSite[point] != kind {
			t.Fatalf("unexpected unchanged packet producer at %s: %s, want %s", point, kind, typesAtSite[point])
		}
		delete(typesAtSite, point)
	}
	if len(typesAtSite) != 0 || site(p.arm) != "execute.go:180" ||
		site(p.arity) != "execute.go:181" || site(p.invoke) != "execute.go:186" ||
		site(p.label) != "execute.go:193" {
		t.Fatalf("original call branch, arity/handle/name or producer census changed: %v", typesAtSite)
	}
	for call := range p.fieldCalls {
		if site(call) != "func.go:864" {
			t.Fatalf("unexpected direct retained callback read: %s", site(call))
		}
	}
	if c.prepareOrdinaryVMCallEmission(p) != nil || len(c.ordinaryVMCalls) != 0 {
		t.Fatal("shape census cannot activate the nominal error/registry callback production domain")
	}
	t.Log("checked unchanged GoJQ opcall: sixteen producers, actual immutable label capture and pointer methods, separate field call and PC, original scratch alias; registry and nominal error emission held")
}
