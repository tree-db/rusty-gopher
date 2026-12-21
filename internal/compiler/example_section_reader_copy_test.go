package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

type sectionReaderAdmissionFacts struct {
	compiler *Compiler
	p        *Package
	body     *ast.BlockStmt
	source   *types.Var
	section  *types.Var
	init     *ast.CallExpr
	copy     *ast.CallExpr
	backing  int64
}

// The sole input is the unchanged stock Go example file. None of its
// functions or the metadata variations below are compiled as a program,
// transpiled, or executed.
func newSectionReaderAdmissionFacts(t *testing.T, raw []byte, stock types.Importer, root string) sectionReaderAdmissionFacts {
	t.Helper()
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "example_test.go", raw, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("stock SectionReader example input did not parse: %v", err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	files := []*ast.File{file}
	cfg := types.Config{Importer: stock, GoVersion: "go1.26"}
	typ, err := cfg.Check("example.invalid/typed-section-reader-admission", fs, files, info)
	if err != nil {
		t.Fatalf("stock SectionReader example input did not type-check: %v", err)
	}
	var fn *ast.FuncDecl
	for _, d := range file.Decls {
		if f, ok := d.(*ast.FuncDecl); ok && f.Name.Name == root {
			fn = f
			break
		}
	}
	if fn == nil {
		t.Fatalf("exact stock %s missing", root)
	}
	body := fn.Body
	src := body.List[0].(*ast.AssignStmt)
	section := body.List[1].(*ast.AssignStmt)
	copy := body.List[len(body.List)-1].(*ast.IfStmt).Init.(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
	p := &Package{
		GoPackage: GoPackage{ImportPath: typ.Path(), Name: typ.Name()},
		Type:      typ, Info: info, Files: files,
	}
	backing, known := workerConstString(p, src.Rhs[0].(*ast.CallExpr).Args[0])
	if !known {
		t.Fatal("exact ordinary source string missing")
	}
	c := &Compiler{
		root: ".", fs: fs, pkgs: map[string]*Package{typ.Path(): p},
		stdoutExampleSelection: true, stockProcessOS: true,
		stockRegularReadIO: true, stockStringByte: true,
		testExamples: map[*types.Func]testExample{info.Defs[fn.Name].(*types.Func): {}},
	}
	return sectionReaderAdmissionFacts{
		compiler: c, p: p, body: body,
		source:  info.Defs[src.Lhs[0].(*ast.Ident)].(*types.Var),
		section: info.Defs[section.Lhs[0].(*ast.Ident)].(*types.Var),
		init:    section.Rhs[0].(*ast.CallExpr), copy: copy, backing: int64(len(backing)),
	}
}

func (f *sectionReaderAdmissionFacts) setBoundValue(i int, value constant.Value) {
	arg := ast.Unparen(f.init.Args[i])
	fact := f.p.Info.Types[arg]
	fact.Value = value
	f.p.Info.Types[arg] = fact
}

func (f *sectionReaderAdmissionFacts) localWrite(dst, src *types.Var) {
	left, right := ast.NewIdent(dst.Name()), ast.NewIdent(src.Name())
	f.p.Info.Uses[left], f.p.Info.Uses[right] = dst, src
	f.body.List = append(f.body.List, &ast.AssignStmt{
		Tok: token.ASSIGN, Lhs: []ast.Expr{left}, Rhs: []ast.Expr{right},
	})
}

func sectionReaderAdmissionSource(t *testing.T) []byte {
	t.Helper()
	if runtime.Version() != "go1.26.3" {
		t.Skip("the stock source for this planner test is pinned to Go 1.26.3")
	}
	raw, err := os.ReadFile(filepath.Join(runtime.GOROOT(), "src", "io", "example_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "9699c87bc2a292f5fe70a3e864a769846d686a1a11dfb7adf7f6a9d726e551bf" {
		t.Fatal("the bundled io example file differs from the pinned source")
	}
	return raw
}

func TestExampleSectionReaderCopyTypedAdmission(t *testing.T) {
	raw := sectionReaderAdmissionSource(t)
	stock := importer.Default()
	for _, tc := range []struct {
		name string
		fact func(*sectionReaderAdmissionFacts)
	}{
		{"unchanged stock example", nil},
		{"negative offset metadata", func(f *sectionReaderAdmissionFacts) {
			f.setBoundValue(1, constant.MakeInt64(-1))
		}},
		{"negative size metadata", func(f *sectionReaderAdmissionFacts) {
			f.setBoundValue(2, constant.MakeInt64(-1))
		}},
		{"known offset outside backing text", func(f *sectionReaderAdmissionFacts) {
			f.setBoundValue(1, constant.MakeInt64(f.backing+1))
			f.setBoundValue(2, constant.MakeInt64(0))
		}},
		{"known window extends beyond backing text", func(f *sectionReaderAdmissionFacts) {
			f.setBoundValue(2, constant.MakeInt64(f.backing+1))
		}},
		{"nonconstant offset metadata", func(f *sectionReaderAdmissionFacts) {
			f.setBoundValue(1, nil)
		}},
		{"nonconstant size metadata", func(f *sectionReaderAdmissionFacts) {
			f.setBoundValue(2, nil)
		}},
		{"source reader rebinding", func(f *sectionReaderAdmissionFacts) {
			f.localWrite(f.source, f.source)
		}},
		{"section reader escaping to another local", func(f *sectionReaderAdmissionFacts) {
			other := types.NewVar(token.NoPos, f.section.Pkg(), "other", f.section.Type())
			f.localWrite(other, f.section)
		}},
		{"deferred copy", func(f *sectionReaderAdmissionFacts) {
			f.body.List[2] = &ast.DeferStmt{Call: f.copy}
		}},
		{"copy in a nested literal", func(f *sectionReaderAdmissionFacts) {
			before := f.body.List[2]
			f.body.List[2] = &ast.ExprStmt{X: &ast.CallExpr{Fun: &ast.FuncLit{
				Type: &ast.FuncType{Params: &ast.FieldList{}},
				Body: &ast.BlockStmt{List: []ast.Stmt{before}},
			}}}
		}},
		{"typed noncapture destination", func(f *sectionReaderAdmissionFacts) {
			ioName := f.copy.Fun.(*ast.SelectorExpr).X.(*ast.Ident)
			pkg := f.p.Info.Uses[ioName].(*types.PkgName)
			discard := pkg.Imported().Scope().Lookup("Discard").(*types.Var)
			name, value := ast.NewIdent(ioName.Name), ast.NewIdent(discard.Name())
			dest := &ast.SelectorExpr{X: name, Sel: value}
			f.p.Info.Uses[name], f.p.Info.Uses[value] = pkg, discard
			f.p.Info.Types[dest] = types.TypeAndValue{Type: discard.Type()}
			f.copy.Args[0] = dest
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newSectionReaderAdmissionFacts(t, raw, stock, "ExampleSectionReader")
			e := Emitter{c: f.compiler, p: f.p}
			sink := f.copy.Args[0].(*ast.SelectorExpr)
			plan := e.planExampleSectionReaders(f.body).copies
			if len(plan) != 1 || plan[f.copy] != sink {
				t.Fatal("the exact original must have a direct Copy plan before varying any guard")
			}
			if tc.fact != nil {
				tc.fact(&f)
			}
			f.compiler.collectExampleSectionReaderCopies()
			if tc.fact != nil {
				if len(f.compiler.exampleSectionReaderCopies) != 0 || len(f.compiler.exampleStdoutUses) != 0 {
					t.Fatal("unproved facts registered SectionReader Copy or a stdout capture")
				}
				return
			}
			if len(f.compiler.exampleSectionReaderCopies) != 1 || !f.compiler.exampleSectionReaderCopies[f.copy] ||
				len(f.compiler.exampleStdoutUses) != 1 || !f.compiler.exampleStdoutUses[sink.X.(*ast.Ident)] {
				t.Fatal("the unchanged example's exact Copy and captured sink were not registered together")
			}
		})
	}
}

func TestExampleSectionReaderSeekTypedAdmission(t *testing.T) {
	raw := sectionReaderAdmissionSource(t)
	stock := importer.Default()
	for _, tc := range []struct {
		name        string
		change      bool
		off, origin constant.Value
		want        int64
		admitted    bool
	}{
		{name: "unchanged stock relative start", want: 10, admitted: true},
		{"constant end-relative rewind", true, constant.MakeInt64(-4), constant.MakeInt64(2), 13, true},
		{"constant end reached exactly", true, constant.MakeInt64(0), constant.MakeInt64(2), 17, true},
		{"ordinary go current-relative origin is not admitted", true, constant.MakeInt64(0), constant.MakeInt64(1), 0, false},
		{"ordinary go position beyond the section is not proved", true, constant.MakeInt64(18), constant.MakeInt64(0), 0, false},
		{"nonconstant offset metadata", true, nil, constant.MakeInt64(0), 0, false},
		{"nonconstant origin metadata", true, constant.MakeInt64(0), nil, 0, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newSectionReaderAdmissionFacts(t, raw, stock, "ExampleSectionReader_Seek")
			seek := f.body.List[2].(*ast.IfStmt).Init.(*ast.AssignStmt).Rhs[0].(*ast.CallExpr)
			if tc.change {
				for i, value := range []constant.Value{tc.off, tc.origin} {
					arg := ast.Unparen(seek.Args[i])
					fact := f.p.Info.Types[arg]
					fact.Value = value
					f.p.Info.Types[arg] = fact
				}
			}
			// Exercise the real collector only. No modified Go or Rust program
			// is compiled or run, including for naturally unsupported origins.
			f.compiler.collectExampleSectionReaderCopies()
			relative, registered := f.compiler.exampleSectionReaderSeeks[seek]
			if registered != tc.admitted || registered && relative != tc.want {
				t.Fatalf("typed Seek offset = %d, registered = %t; want %d, %t", relative, registered, tc.want, tc.admitted)
			}
			sink := f.copy.Args[0].(*ast.SelectorExpr)
			if f.compiler.exampleSectionReaderCopies[f.copy] != tc.admitted ||
				f.compiler.exampleStdoutUses[sink.X.(*ast.Ident)] != tc.admitted {
				t.Fatal("ordinary closed Copy/Stdout must follow the same proof as the Seek receiver")
			}
		})
	}
}
