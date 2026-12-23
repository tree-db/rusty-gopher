package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestClosedEmbeddedBuilderHelperBorrowsExistingOwner(t *testing.T) {
	const input = `package sample
import "strings"
type holder struct { strings.Builder }
func (h *holder) write(s string) { h.WriteString(s) }
func report() string {
	var lhs, rhs holder
	lhs.write("left")
	rhs.write("right")
	return lhs.String() + ":" + rhs.String()
}
`
	const path = "example.invalid/embedded-builder-borrow"
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "embedded_builder_test.go", input, parser.SkipObjectResolution)
	if err != nil { t.Fatal(err) }
	info := &types.Info{Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{}}
	config := types.Config{Importer: importer.ForCompiler(fs, "source", nil)}
	pkg, err := config.Check(path, fs, []*ast.File{file}, info)
	if err != nil { t.Fatal(err) }
	p := &Package{GoPackage: GoPackage{ImportPath: path, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{file}}
	c := &Compiler{fs: fs, pkgs: map[string]*Package{path: p}, testOnly: map[string]bool{path: true}}
	e := Emitter{c: c, p: p, test: true}
	decl := file.Decls[1].(*ast.GenDecl).Specs[0].(*ast.TypeSpec)
	fn := file.Decls[3].(*ast.FuncDecl)
	sig := info.Defs[fn.Name].(*types.Func).Type().(*types.Signature)
	plan := c.inspectClosedEmbeddedBuilder(p, file, decl)
	if plan == nil || len(plan.locals) != 2 { t.Fatal("original typed owners were not certified") }
	for owner := range plan.locals {
		if !e.findSlots(fn, sig)[owner] { t.Fatal("ordinary receiver should keep the inherited slot without the proof") }
	}
	c.closedEmbeddedBuilders = []*closedEmbeddedBuilder{plan}
	e.slots = e.findSlots(fn, sig)
	for owner := range plan.locals {
		if e.slots[owner] { t.Fatal("proved Builder owner incorrectly acquired a second generic slot") }
	}
	for _, stmt := range fn.Body.List[1:3] {
		call := stmt.(*ast.ExprStmt).X.(*ast.CallExpr)
		if !e.closedEmbeddedBuilderBorrow(call) || !strings.Contains(e.embeddedBuilderCall(call), "let _rg_builder_receiver = &") {
			t.Fatal("the exact helper no longer borrows its original zero Builder owner")
		}
	}
}
