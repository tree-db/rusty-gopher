package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

type intSliceExtremeTestSite struct {
	t       *testing.T
	info    *types.Info
	body    *ast.BlockStmt
	literal *ast.CompositeLit
	header  *types.Var
	operand *ast.Ident
	call    *ast.CallExpr
}

func (s intSliceExtremeTestSite) headerUse(v *types.Var) *ast.Ident {
	ref := &ast.Ident{NamePos: s.operand.Pos(), Name: v.Name()}
	s.info.Uses[ref] = v
	s.info.Types[ref] = s.info.Types[s.operand]
	return ref
}

func (s intSliceExtremeTestSite) namedTypeFact(name string, underlying types.Type) *types.Named {
	return types.NewNamed(types.NewTypeName(s.operand.Pos(), s.header.Pkg(), name, nil), underlying, nil)
}

func (s intSliceExtremeTestSite) extremaTypeFact(slice, elem types.Type) {
	s.t.Helper()
	id := s.call.Fun.(*ast.SelectorExpr).Sel
	goFunc := s.info.Uses[id].(*types.Func)
	args := []types.Type{slice, elem}
	instance, err := types.Instantiate(nil, goFunc.Type(), args, true)
	if err != nil {
		s.t.Fatalf("stock %s must accept these ordinary Go types: %v", id.Name, err)
	}
	sig := instance.(*types.Signature)
	// A generic named carrier obtains the public TypeList for the actual
	// argument pair; the real stock signature above validates that pair.
	anyConstraint := types.Universe.Lookup("any").Type()
	carrier := s.namedTypeFact("extremaTypeArguments", types.NewStruct(nil, nil))
	carrier.SetTypeParams([]*types.TypeParam{
		types.NewTypeParam(types.NewTypeName(token.NoPos, s.header.Pkg(), "S", nil), anyConstraint),
		types.NewTypeParam(types.NewTypeName(token.NoPos, s.header.Pkg(), "E", nil), anyConstraint),
	})
	pair, err := types.Instantiate(nil, carrier, args, true)
	if err != nil {
		s.t.Fatalf("record stock %s type arguments: %v", id.Name, err)
	}
	s.info.Instances[id] = types.Instance{TypeArgs: pair.(*types.Named).TypeArgs(), Type: sig}
	for expr, ty := range map[ast.Expr]types.Type{
		s.operand: slice, s.call.Fun: sig, s.call: sig.Results().At(0).Type(),
	} {
		value := s.info.Types[expr]
		value.Type = ty
		s.info.Types[expr] = value
	}
}

func (s intSliceExtremeTestSite) emptyLiteralFact() *ast.CompositeLit {
	empty := *s.literal
	empty.Elts = nil
	s.info.Types[&empty] = s.info.Types[s.literal]
	return &empty
}

func (s intSliceExtremeTestSite) headerWrite(v *types.Var) *ast.AssignStmt {
	return &ast.AssignStmt{
		Tok: token.ASSIGN, Lhs: []ast.Expr{s.headerUse(v)}, Rhs: []ast.Expr{s.emptyLiteralFact()},
	}
}

func (s intSliceExtremeTestSite) beforeUse(facts ...ast.Stmt) {
	body := s.body
	body.List = append(append([]ast.Stmt{body.List[0]}, facts...), body.List[1:]...)
}

// Parse and type-check only the complete, unmodified stock example file.
// The variations below are in-memory planner inputs, not new Go or Rust
// programs. This test never invokes the translator, emitter, or a sample body.
func TestOrderedIntSliceExtremaHeaderAdmission(t *testing.T) {
	if runtime.Version() != "go1.26.3" {
		t.Skip("the stock source for this planner test is pinned to Go 1.26.3")
	}
	raw, err := os.ReadFile(filepath.Join(runtime.GOROOT(), "src", "slices", "example_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprintf("%x", sha256.Sum256(raw)) != "8eb8bbd5ea66aa8c63fcfbb9ca4c1f961a30f4f202f36c175fad993adc7cc3d2" {
		t.Fatal("the bundled slices example file differs from the pinned source")
	}
	imp := importer.Default()
	for _, tc := range []struct {
		name   string
		header bool
		admit  bool
		fact   func(intSliceExtremeTestSite)
	}{
		{"unchanged stock local", true, true, nil},
		{"empty local initializer", false, false, func(s intSliceExtremeTestSite) {
			s.literal.Elts = nil
		}},
		{"empty literal operand", true, false, func(s intSliceExtremeTestSite) {
			s.call.Args[0] = s.emptyLiteralFact()
		}},
		{"unknown formal operand", true, false, func(s intSliceExtremeTestSite) {
			formal := types.NewParam(s.operand.Pos(), s.header.Pkg(), "formal", s.header.Type())
			s.call.Args[0] = s.headerUse(formal)
		}},
		{"named slice rejected despite proved local", true, false, func(s intSliceExtremeTestSite) {
			named := s.namedTypeFact("NamedSlice", s.header.Type())
			s.extremaTypeFact(named, types.Typ[types.Int])
		}},
		{"named element rejected despite proved local", true, false, func(s intSliceExtremeTestSite) {
			named := s.namedTypeFact("NamedInt", types.Typ[types.Int])
			s.extremaTypeFact(types.NewSlice(named), named)
		}},
		{"header assignment", false, false, func(s intSliceExtremeTestSite) {
			s.beforeUse(s.headerWrite(s.header))
		}},
		{"header address taken", false, false, func(s intSliceExtremeTestSite) {
			addr := &ast.UnaryExpr{Op: token.AND, X: s.headerUse(s.header)}
			s.info.Types[addr] = types.TypeAndValue{Type: types.NewPointer(s.header.Type())}
			s.beforeUse(&ast.AssignStmt{
				Tok: token.ASSIGN, Lhs: []ast.Expr{ast.NewIdent("_")}, Rhs: []ast.Expr{addr},
			})
		}},
		{"closure writes captured header", false, false, func(s intSliceExtremeTestSite) {
			closure := &ast.FuncLit{
				Type: &ast.FuncType{Params: &ast.FieldList{}},
				Body: &ast.BlockStmt{List: []ast.Stmt{s.headerWrite(s.header)}},
			}
			s.beforeUse(&ast.AssignStmt{
				Tok: token.ASSIGN, Lhs: []ast.Expr{ast.NewIdent("_")}, Rhs: []ast.Expr{closure},
			})
		}},
		{"copied header assignment keeps original proved", true, true, func(s intSliceExtremeTestSite) {
			copyVar := types.NewVar(s.operand.Pos(), s.header.Pkg(), "copyHeader", s.header.Type())
			copyDef := ast.NewIdent(copyVar.Name())
			s.info.Defs[copyDef] = copyVar
			copyDecl := &ast.AssignStmt{
				Tok: token.DEFINE, Lhs: []ast.Expr{copyDef}, Rhs: []ast.Expr{s.headerUse(s.header)},
			}
			s.beforeUse(copyDecl, s.headerWrite(copyVar))
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			file, err := parser.ParseFile(fs, "example_test.go", raw, parser.SkipObjectResolution)
			if err != nil {
				t.Fatalf("stock slices examples did not parse: %v", err)
			}
			info := &types.Info{
				Types:      map[ast.Expr]types.TypeAndValue{},
				Defs:       map[*ast.Ident]types.Object{},
				Uses:       map[*ast.Ident]types.Object{},
				Instances:  map[*ast.Ident]types.Instance{},
				Selections: map[*ast.SelectorExpr]*types.Selection{},
			}
			files := []*ast.File{file}
			cfg := types.Config{Importer: imp, GoVersion: "go1.26"}
			pkg, err := cfg.Check("example.invalid/stock-scalar-slice-extrema", fs, files, info)
			if err != nil {
				t.Fatalf("stock slices examples did not type-check: %v", err)
			}
			p := &Package{GoPackage: GoPackage{ImportPath: pkg.Path(), Name: pkg.Name()}, Type: pkg, Info: info, Files: files}
			c := &Compiler{
				fs: fs, pkgs: map[string]*Package{pkg.Path(): p}, standardOrderedSlices: true,
				testExamples: map[*types.Func]testExample{},
			}
			sites := map[string]intSliceExtremeTestSite{}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Name.Name != "ExampleMax" && fn.Name.Name != "ExampleMin" {
					continue
				}
				init := fn.Body.List[0].(*ast.AssignStmt)
				print := fn.Body.List[1].(*ast.ExprStmt).X.(*ast.CallExpr)
				call := print.Args[0].(*ast.CallExpr)
				op := call.Fun.(*ast.SelectorExpr).Sel.Name
				site := intSliceExtremeTestSite{
					t:       t,
					info:    info,
					body:    fn.Body,
					literal: init.Rhs[0].(*ast.CompositeLit),
					header:  info.Defs[init.Lhs[0].(*ast.Ident)].(*types.Var),
					operand: call.Args[0].(*ast.Ident),
					call:    call,
				}
				c.testExamples[info.Defs[fn.Name].(*types.Func)] = testExample{}
				sites[op] = site
			}
			for _, op := range []string{"Max", "Min"} {
				s, found := sites[op]
				if !found {
					t.Fatalf("missing stock %s call", op)
				}
				initial := nonemptyIntSliceLocals(p, s.body)
				if !initial[s.header] || c.admittedIntSliceExtreme(p, s.call, initial) == nil {
					t.Fatalf("stock %s must have a nonempty proof before varying facts", op)
				}
				if tc.fact != nil {
					tc.fact(s)
				}
				locals := nonemptyIntSliceLocals(p, s.body)
				if locals[s.header] != tc.header {
					t.Errorf("%s original header proof = %t, want %t", op, locals[s.header], tc.header)
				}
				if plan := c.admittedIntSliceExtreme(p, s.call, locals); (plan != nil) != tc.admit {
					t.Errorf("%s direct admission = %t, want %t", op, plan != nil, tc.admit)
				}
			}
			c.collectOrderedIntSliceExtremeCalls()
			count := 0
			if tc.admit {
				count = 2
			}
			if len(c.orderedIntSliceExtremeCalls) != count || c.orderedSliceReadOrder != tc.admit {
				t.Errorf("collector registered %d calls and ordered=%t, want %d and %t",
					len(c.orderedIntSliceExtremeCalls), c.orderedSliceReadOrder, count, tc.admit)
			}
			for op, s := range sites {
				plan := c.orderedIntSliceExtremeCalls[s.call]
				if (plan != nil) != tc.admit ||
					plan != nil && (plan.selector != s.call.Fun.(*ast.SelectorExpr).Sel ||
						!types.Identical(plan.seq, s.header.Type())) {
					t.Errorf("collector did not keep the exact planned %s identity (admit = %t)", op, tc.admit)
				}
			}
		})
	}
}
