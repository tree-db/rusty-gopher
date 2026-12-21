package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

type teeReaderAdmissionFacts struct {
	c      *Compiler
	p      *Package
	body   *ast.BlockStmt
	owner  *types.Var
	seed   *ast.CallExpr
	tee    *ast.CallExpr
}

func newTeeReaderAdmissionFacts(t *testing.T, raw []byte, stock types.Importer) teeReaderAdmissionFacts {
	t.Helper()
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "example_test.go", raw, parser.SkipObjectResolution)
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
	pkg, err := cfg.Check("example.invalid/typed-tee-reader-admission", fs, files, info)
	if err != nil {
		t.Fatal(err)
	}
	for _, d := range file.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok || fn.Name.Name != "ExampleTeeReader" {
			continue
		}
		spec := fn.Body.List[0].(*ast.DeclStmt).Decl.(*ast.GenDecl).Specs[0].(*ast.ValueSpec)
		assign := fn.Body.List[1].(*ast.AssignStmt)
		p := &Package{
			GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()},
			Type:      pkg, Info: info, Files: files,
		}
		c := &Compiler{
			root: ".", fs: fs, pkgs: map[string]*Package{pkg.Path(): p},
			stdoutExampleSelection: true, stockProcessOS: true,
			stockRegularReadIO: true, stockStringByte: true,
			testExamples: map[*types.Func]testExample{info.Defs[fn.Name].(*types.Func): {}},
		}
		return teeReaderAdmissionFacts{
			c: c, p: p, body: fn.Body, owner: info.Defs[spec.Names[0]].(*types.Var),
			seed: spec.Values[0].(*ast.CallExpr), tee: assign.Rhs[0].(*ast.CallExpr),
		}
	}
	t.Fatal("the exact stock ExampleTeeReader is missing")
	return teeReaderAdmissionFacts{}
}

func TestExampleTeeReaderTypedAdmission(t *testing.T) {
	raw := sectionReaderAdmissionSource(t)
	stock := importer.Default()
	for _, tc := range []struct {
		name string
		edit func(*teeReaderAdmissionFacts)
	}{
		{"unchanged original", nil},
		{"nonconstant seed metadata", func(f *teeReaderAdmissionFacts) {
			seed := f.seed.Args[0]
			m := f.p.Info.Types[seed]
			m.Value = nil
			f.p.Info.Types[seed] = m
		}},
		{"ordinary reader value used outside admitted calls", func(f *teeReaderAdmissionFacts) {
			blank, owner := ast.NewIdent("_"), ast.NewIdent(f.owner.Name())
			f.p.Info.Uses[owner] = f.owner
			f.body.List = append(f.body.List, &ast.AssignStmt{
				Tok: token.ASSIGN, Lhs: []ast.Expr{blank}, Rhs: []ast.Expr{owner},
			})
		}},
		{"second ordinary rebind", func(f *teeReaderAdmissionFacts) {
			left, right := ast.NewIdent(f.owner.Name()), ast.NewIdent(f.owner.Name())
			f.p.Info.Uses[left], f.p.Info.Uses[right] = f.owner, f.owner
			f.body.List = append(f.body.List, &ast.AssignStmt{
				Tok: token.ASSIGN, Lhs: []ast.Expr{left}, Rhs: []ast.Expr{right},
			})
		}},
		{"typed io.Discard is not the selected stdout capture", func(f *teeReaderAdmissionFacts) {
			ioName := f.tee.Fun.(*ast.SelectorExpr).X.(*ast.Ident)
			pkg := f.p.Info.Uses[ioName].(*types.PkgName)
			v := pkg.Imported().Scope().Lookup("Discard").(*types.Var)
			alias, name := ast.NewIdent(ioName.Name), ast.NewIdent(v.Name())
			dest := &ast.SelectorExpr{X: alias, Sel: name}
			f.p.Info.Uses[alias], f.p.Info.Uses[name] = pkg, v
			f.p.Info.Types[dest] = types.TypeAndValue{Type: v.Type()}
			f.tee.Args[1] = dest
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newTeeReaderAdmissionFacts(t, raw, stock)
			e := Emitter{c: f.c, p: f.p}
			originalSink := f.tee.Args[1].(*ast.SelectorExpr)
			if e.planExampleTeeReaders(f.body)[f.tee] != originalSink {
				t.Fatal("the exact valid original must be admitted before varying ordinary typed facts")
			}
			if tc.edit != nil {
				tc.edit(&f)
			}
			f.c.collectExampleTeeReaders()
			if tc.edit != nil {
				if len(f.c.exampleTeeReaders) != 0 || len(f.c.exampleStdoutUses) != 0 {
					t.Fatal("unproved rebind admitted a TeeReader or stdout capability")
				}
				return
			}
			if len(f.c.exampleTeeReaders) != 1 || !f.c.exampleTeeReaders[f.tee] ||
				len(f.c.exampleStdoutUses) != 1 || !f.c.exampleStdoutUses[originalSink.X.(*ast.Ident)] {
				t.Fatal("the unchanged reader and exact stdout capture must register together")
			}
		})
	}
}
