package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestPrivatePackageStringPlanActivatesFrontendChecks(t *testing.T) {
	const input = `package main
var message string
func decorate() { message += "ok" }
func main() { decorate() }
`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "main.go", input, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	pkg, err := (&types.Config{}).Check("main", fs, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: "main", Name: "main"}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{"main": p}}
	e := Emitter{c: c, p: p}
	if e.needsNativeOrderFence() {
		t.Fatal("empty compiler must not activate the native operand-order fence")
	}
	checks := [...]plannedFrontendCheck{plannedBuiltinFallback, plannedNativeOrder, plannedByteCapacity}
	for _, check := range checks {
		if f := c.plannedFrontendFeatureFor(check, p); f != nil {
			t.Fatalf("unplanned compiler selected %q for %d", f.label, check)
		}
	}
	c.collectPrivatePackageStrings()
	slot, _ := pkg.Scope().Lookup("message").(*types.Var)
	if slot == nil || !c.privatePackageStrings[slot] || !c.closedInitGlobal(slot) || !e.needsNativeOrderFence() {
		t.Fatal("typed private string-slot proof must activate its storage and operand-order fence")
	}
	builtin := c.plannedFrontendFeatureFor(plannedBuiltinFallback, p)
	order := c.plannedFrontendFeatureFor(plannedNativeOrder, nil)
	capacity := c.plannedFrontendFeatureFor(plannedByteCapacity, nil)
	if builtin == nil || order != builtin || capacity != builtin ||
		builtin.diagnostic(plannedBuiltinFallback) != privatePackageStringFeature ||
		capacity.diagnostic(plannedByteCapacity) != privatePackageStringFeature || !capacity.allowLocalByteLengthOnly {
		t.Fatal("typed private string plan lost a shared guard or its capacity proof")
	}
}

