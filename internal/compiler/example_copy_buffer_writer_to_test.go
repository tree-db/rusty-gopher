package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

type exampleCopyBufferFacts struct {
	emitter Emitter
	body    *ast.BlockStmt
	scratch *ast.AssignStmt
}

func newExampleCopyBufferFacts(t *testing.T, source []byte, stock types.Importer, root string) exampleCopyBufferFacts {
	t.Helper()
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "example_test.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	files := []*ast.File{file}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	cfg := types.Config{Importer: stock, GoVersion: "go1.26"}
	pkg, err := cfg.Check("example.invalid/typed-example-copy-buffer", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Name.Name != root {
			continue
		}
		p := &Package{
			GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()},
			Type:      pkg, Info: info, Files: files,
		}
		c := &Compiler{
			root: ".", fs: fs, pkgs: map[string]*Package{pkg.Path(): p},
			stdoutExampleSelection: true, stockProcessOS: true,
			stockRegularReadIO: true, stockStringByte: true,
		}
		var scratch *ast.AssignStmt
		if root == "ExampleCopyBuffer" {
			scratch, ok = fn.Body.List[2].(*ast.AssignStmt)
			if !ok {
				t.Fatal("unchanged stock scratch declaration missing")
			}
		}
		return exampleCopyBufferFacts{Emitter{c: c, p: p}, fn.Body, scratch}
	}
	t.Fatalf("unchanged stock %s missing", root)
	return exampleCopyBufferFacts{}
}

func TestExampleCopyBufferWriterToTypedAdmission(t *testing.T) {
	source := sectionReaderAdmissionSource(t)
	stock := importer.Default()
	for _, tc := range []struct {
		name string
		root string
		edit func(exampleCopyBufferFacts)
		want int
	}{
		{name: "original reuses the same scratch", root: "ExampleCopyBuffer", want: 2},
		{name: "existing plain Copy", root: "ExampleCopy", want: 1},
		{
			name: "lost length proof", root: "ExampleCopyBuffer",
			edit: func(f exampleCopyBufferFacts) {
				x := ast.Unparen(f.scratch.Rhs[0].(*ast.CallExpr).Args[1])
				fact := f.emitter.p.Info.Types[x]
				fact.Value = nil
				f.emitter.p.Info.Types[x] = fact
			},
		},
		{
			name: "ordinary scratch header rebind", root: "ExampleCopyBuffer",
			edit: func(f exampleCopyBufferFacts) {
				original := f.scratch.Lhs[0].(*ast.Ident)
				info := f.emitter.p.Info
				v := info.Defs[original]
				left, right := ast.NewIdent(original.Name), ast.NewIdent(original.Name)
				info.Uses[left], info.Uses[right] = v, v
				f.body.List = append(f.body.List, &ast.AssignStmt{
					Tok: token.ASSIGN, Lhs: []ast.Expr{left}, Rhs: []ast.Expr{right},
				})
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			// This is only stock type metadata and an optional in-memory fact
			// change. No edited Go fixture is emitted or executed.
			f := newExampleCopyBufferFacts(t, source, stock, tc.root)
			if tc.edit != nil {
				tc.edit(f)
			}
			calls := f.emitter.planExampleCopyStringReaders(f.body)
			if len(calls) != tc.want {
				t.Fatalf("captured calls: got %d, want %d", len(calls), tc.want)
			}
			for site := range calls {
				fn := f.emitter.c.standardImportedFunc(f.emitter.p, site)
				want := "CopyBuffer"
				if tc.root == "ExampleCopy" {
					want = "Copy"
				}
				if fn == nil || fn.Name() != want {
					t.Fatalf("captured unexpected function: %v", fn)
				}
			}
		})
	}
}
