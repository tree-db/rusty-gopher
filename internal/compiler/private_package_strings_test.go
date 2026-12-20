package compiler

import (
	"encoding/json"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestPrivatePackageStringPlanActivatesOrderFence(t *testing.T) {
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
	c.collectPrivatePackageStrings()
	slot, _ := pkg.Scope().Lookup("message").(*types.Var)
	if slot == nil || !c.privatePackageStrings[slot] || !c.closedInitGlobal(slot) || !e.needsNativeOrderFence() {
		t.Fatal("typed private string-slot proof must activate its storage and operand-order fence")
	}
}

func TestPrivatePackageStringOrderRefusalCode(t *testing.T) {
	const input = `package main
var message string
func count() int { return 1 }
func main() {
	message = "ok"
	_, _ = message, count()
}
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
	defer func() {
		refusal, ok := recover().(Reject)
		if !ok || refusal.Detail != "separate mutable package or pointer reads from sibling calls" {
			t.Fatalf("expected typed package-state refusal, got %#v", refusal)
		}
		wire, err := json.Marshal(refusal)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]any
		if err := json.Unmarshal(wire, &fields); err != nil {
			t.Fatal(err)
		}
		if fields["code"] != "unsupported" {
			t.Fatalf("wrong JSON refusal code: %s", wire)
		}
	}()
	c.collectPrivatePackageStrings()
}

