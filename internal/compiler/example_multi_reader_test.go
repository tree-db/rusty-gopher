package compiler

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

// Parse and type-check only one ordinary positive body. The subtests
// alter isolated compiler AST/identity metadata from that body and invoke
// the admission collector, never a Go or generated Rust command.
const multiReaderAdmissionBase = `package admission

import (
	stream "io"
	console "os"
	text "strings"
)

func example() {
	first := text.NewReader("one")
	second := text.NewReader("two")
	combined := stream.MultiReader(first, second, first)
	_, _ = first.Read(make([]byte, 1))
	_, _ = stream.Copy(console.Stdout, combined)
}
`

type multiReaderAdmissionFacts struct {
	compiler *Compiler
	p        *Package
	body     *ast.BlockStmt
	first    *types.Var
	second   *types.Var
	reader   *types.Var
	read     *ast.CallExpr
	copy     *ast.CallExpr
}

func newMultiReaderAdmissionFacts(t *testing.T, stock types.Importer) multiReaderAdmissionFacts {
	t.Helper()
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "admission_test.go", multiReaderAdmissionBase, parser.SkipObjectResolution)
	if err != nil {
		t.Fatalf("positive compiler metadata input did not parse: %v", err)
	}
	info := &types.Info{
		Types:      map[ast.Expr]types.TypeAndValue{},
		Defs:       map[*ast.Ident]types.Object{},
		Uses:       map[*ast.Ident]types.Object{},
		Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	files := []*ast.File{file}
	cfg := types.Config{Importer: stock}
	typ, err := cfg.Check("example.invalid/typed-multi-reader", fs, files, info)
	if err != nil {
		t.Fatalf("positive compiler metadata input did not type-check: %v", err)
	}
	fn := file.Decls[1].(*ast.FuncDecl)
	body := fn.Body
	def := func(i int) *types.Var {
		id := body.List[i].(*ast.AssignStmt).Lhs[0].(*ast.Ident)
		return info.Defs[id].(*types.Var)
	}
	p := &Package{
		GoPackage: GoPackage{ImportPath: typ.Path(), Name: typ.Name()},
		Type: typ, Info: info, Files: files,
	}
	c := &Compiler{
		root: ".", fs: fs, pkgs: map[string]*Package{typ.Path(): p},
		stdoutExampleSelection: true, stockProcessOS: true,
		stockRegularReadIO: true, stockStringByte: true,
		testExamples: map[*types.Func]testExample{info.Defs[fn.Name].(*types.Func): {}},
	}
	return multiReaderAdmissionFacts{
		compiler: c, p: p, body: body, first: def(0), second: def(1), reader: def(2),
		read: body.List[3].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr),
		copy: body.List[4].(*ast.AssignStmt).Rhs[0].(*ast.CallExpr),
	}
}

func (f *multiReaderAdmissionFacts) use(v *types.Var) *ast.Ident {
	id := ast.NewIdent(v.Name())
	f.p.Info.Uses[id] = v
	return id
}

func (f *multiReaderAdmissionFacts) addLocalWrite(dst, value *types.Var) {
	f.body.List = append(f.body.List, &ast.AssignStmt{
		Tok: token.ASSIGN, Lhs: []ast.Expr{f.use(dst)}, Rhs: []ast.Expr{f.use(value)},
	})
}

func TestExampleMultiReaderTypedAdmission(t *testing.T) {
	stock := importer.Default()
	for _, tc := range []struct {
		name  string
		fact  func(*multiReaderAdmissionFacts)
		admit bool
	}{
		{"direct owned reader and captured stdout", nil, true},
		{"same spelling is not the same typed variable", func(f *multiReaderAdmissionFacts) {
			shadow := types.NewVar(token.NoPos, f.first.Pkg(), f.first.Name(), f.first.Type())
			f.addLocalWrite(shadow, shadow)
		}, true},
		{"component rebinding", func(f *multiReaderAdmissionFacts) {
			f.addLocalWrite(f.first, f.second)
		}, false},
		{"component value escapes its direct graph", func(f *multiReaderAdmissionFacts) {
			untracked := types.NewVar(token.NoPos, f.first.Pkg(), "other", f.first.Type())
			f.addLocalWrite(untracked, f.first)
		}, false},
		{"composite value escapes its direct graph", func(f *multiReaderAdmissionFacts) {
			untracked := types.NewVar(token.NoPos, f.reader.Pkg(), "other", f.reader.Type())
			f.addLocalWrite(untracked, f.reader)
		}, false},
		{"deferred direct component read", func(f *multiReaderAdmissionFacts) {
			f.body.List[3] = &ast.DeferStmt{Call: f.read}
		}, false},
		{"reader use inside nested function scope", func(f *multiReaderAdmissionFacts) {
			copyStatement := f.body.List[4]
			f.body.List[4] = &ast.ExprStmt{X: &ast.CallExpr{Fun: &ast.FuncLit{
				Type: &ast.FuncType{Params: &ast.FieldList{}},
				Body: &ast.BlockStmt{List: []ast.Stmt{copyStatement}},
			}}}
		}, false},
		{"typed noncapture destination", func(f *multiReaderAdmissionFacts) {
			ioAlias := f.copy.Fun.(*ast.SelectorExpr).X.(*ast.Ident)
			pkg := f.p.Info.Uses[ioAlias].(*types.PkgName)
			obj := pkg.Imported().Scope().Lookup("Discard").(*types.Var)
			ident := ast.NewIdent("Discard")
			f.p.Info.Uses[ident] = obj
			dest := &ast.SelectorExpr{X: ast.NewIdent(ioAlias.Name), Sel: ident}
			f.p.Info.Uses[dest.X.(*ast.Ident)] = pkg
			f.p.Info.Types[dest] = types.TypeAndValue{Type: obj.Type()}
			f.copy.Args[0] = dest
		}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := newMultiReaderAdmissionFacts(t, stock)
			if tc.fact != nil {
				tc.fact(&f)
			}
			f.compiler.collectExampleMultiReaders()
			if !tc.admit {
				if len(f.compiler.exampleMultiReaderDecls) != 0 ||
					len(f.compiler.exampleMultiReaderCopies) != 0 || len(f.compiler.exampleStdoutUses) != 0 {
					t.Fatal("non-admitted typed metadata acquired a MultiReader or capture plan")
				}
				e := Emitter{c: f.compiler, p: f.p}
				if e.exampleMultiReaderCopy(f.copy) != "" {
					t.Fatal("unplanned Copy displaced the existing ordinary dispatch guard")
				}
				return
			}
			if len(f.compiler.exampleMultiReaderDecls) != 1 ||
				len(f.compiler.exampleMultiReaderCopies) != 1 || !f.compiler.exampleMultiReaderCopies[f.copy] ||
				len(f.compiler.exampleStdoutUses) != 1 {
				t.Fatal("typed direct constructor, Copy, and stdout capture were not planned together")
			}
			bind := f.body.List[2].(*ast.AssignStmt)
			plan := f.compiler.exampleMultiReaderDecls[bind]
			if plan == nil || plan.local != f.reader || len(plan.sources) != 3 ||
				plan.sources[0] != f.first || plan.sources[1] != f.second || plan.sources[2] != f.first {
				t.Fatal("plan did not retain exact ordered local bindings and repeat identity")
			}
		})
	}
}
