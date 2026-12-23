package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

type terminalTestImport struct{ terminal *types.Package }

func (i terminalTestImport) Import(path string) (*types.Package, error) {
	if path != i.terminal.Path() {
		panic("unexpected unit-test import")
	}
	return i.terminal, nil
}

func TestPlanInheritedTerminalAssertionUsesCanonicalIntrinsicAndOpenWriter(t *testing.T) {
	// Ordinary Go typed fixture only. Native original package and real
	// inherited pipe/File/PTY evidence belong to the independent replay.
	const src = `package sample
import term "github.com/mattn/go-isatty"
type writer interface { Write([]byte) (int, error) }
type cli struct { outStream writer; other writer }
func observe(c *cli) bool {
	var noColor bool
	{
		f, ok := c.outStream.(interface{ Fd() uintptr })
		noColor = !(ok && (term.IsTerminal(f.Fd()) || term.IsCygwinTerminal(f.Fd())))
	}
	return noColor
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "ordinary.go", src, 0)
	if err != nil {
		t.Fatal(err)
	}
	terminal := types.NewPackage("github.com/mattn/go-isatty", "isatty")
	for _, name := range []string{"IsTerminal", "IsCygwinTerminal"} {
		fd := types.NewVar(token.NoPos, terminal, "fd", types.Typ[types.Uintptr])
		result := types.NewVar(token.NoPos, terminal, "", types.Typ[types.Bool])
		sig := types.NewSignatureType(nil, nil, nil, types.NewTuple(fd), types.NewTuple(result), false)
		terminal.Scope().Insert(types.NewFunc(token.NoPos, terminal, name, sig))
	}
	terminal.MarkComplete()
	info := &types.Info{
		Defs:       make(map[*ast.Ident]types.Object),
		Uses:       make(map[*ast.Ident]types.Object),
		Types:      make(map[ast.Expr]types.TypeAndValue),
		Implicits:  make(map[ast.Node]types.Object),
		Selections: make(map[*ast.SelectorExpr]*types.Selection),
	}
	cfg := types.Config{Importer: terminalTestImport{terminal}}
	typed, err := cfg.Check("example.test/observed", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{Type: typed, Files: []*ast.File{file}, Info: info}
	owner := typed.Scope().Lookup("cli").Type().Underlying().(*types.Struct)
	block := file.Decls[3].(*ast.FuncDecl).Body.List[1].(*ast.BlockStmt)
	r := planInheritedTerminalAssertion(p, file, block, 0, terminal, owner.Field(0))
	if r == nil || r.binding.Imported() != terminal || r.spec != file.Imports[0] || r.result.Name() != "noColor" ||
		r.terminal != terminal.Scope().Lookup("IsTerminal") ||
		r.cygwin != terminal.Scope().Lookup("IsCygwinTerminal") || r.field != owner.Field(0) {
		t.Fatalf("missing typed admission: %+v", r)
	}
	if planInheritedTerminalAssertion(p, file, block, 0, terminal, owner.Field(1)) != nil {
		t.Fatal("admitted a type-identical but physically different writer field")
	}
	other := types.NewPackage(terminal.Path(), terminal.Name())
	if planInheritedTerminalAssertion(p, file, block, 0, other, owner.Field(0)) != nil {
		t.Fatal("admitted package path spelling without the canonical typed origin")
	}
	// Metadata-only controls: the underlying source stays Go-valid; an
	// unproved live receiver/ok/package use must defeat this exact census.
	for _, obj := range []types.Object{
		info.Defs[r.declaration.Lhs[0].(*ast.Ident)],
		info.Defs[r.declaration.Lhs[1].(*ast.Ident)],
		r.binding,
	} {
		extra := ast.NewIdent(obj.Name())
		info.Uses[extra] = obj
		if planInheritedTerminalAssertion(p, file, block, 0, terminal, owner.Field(0)) != nil {
			t.Fatalf("admitted unclaimed use of %s", extra.Name)
		}
		delete(info.Uses, extra)
	}
}
