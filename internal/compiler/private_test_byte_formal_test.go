package compiler

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

type privateByteFormalImporter map[string]*types.Package

func (i privateByteFormalImporter) Import(path string) (*types.Package, error) {
	if pkg := i[path]; pkg != nil {
		return pkg, nil
	}
	return nil, fmt.Errorf("unexpected import: %s", path)
}

func TestPrivateTestByteCompiledFormal(t *testing.T) {
	const targetPath = "example.invalid/readbytes"
	typed := func(t *testing.T, fs *token.FileSet, path, text string, imports types.Importer) *Package {
		t.Helper()
		f, err := parser.ParseFile(fs, path+".go", text, 0)
		if err != nil {
			t.Fatal(err)
		}
		info := &types.Info{
			Types: map[ast.Expr]types.TypeAndValue{}, Uses: map[*ast.Ident]types.Object{},
			Defs: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		}
		cfg := types.Config{Importer: imports}
		pkg, err := cfg.Check(path, fs, []*ast.File{f}, info)
		if err != nil {
			t.Fatal(err)
		}
		return &Package{Type: pkg, Info: info, Files: []*ast.File{f}}
	}
	for _, tc := range []struct {
		name, body string
		dot        bool
		compiled   bool
		want       bool
	}{
		{"dot import with transitive byte reads", "if len(p) > 0 { return int(p[0]) }; return 0", true, true, true},
		{"qualified with scalar range", "for _, v := range p { return int(v) }; return 0", false, true, true},
		{"length is distinct from capacity", "return cap(p)", true, true, false},
		{"out of length window", "return len(p[:len(p)+1])", false, true, false},
		{"byte mutation", "p[0] = 1; return 1", true, true, false},
		{"escaped backing", "saved = p; return 0", true, true, false},
		{"indexed element escape", "ptr = &p[0]; return 0", false, true, false},
		{"same function not compiled", "return len(p)", true, false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			fs := token.NewFileSet()
			production := typed(t, fs, targetPath, "package readbytes\n"+
				"var saved []byte; var ptr *byte\n"+
				"func Decode(p []byte) int { return read(p) }\n"+
				"func read(p []byte) int { "+tc.body+" }", nil)
			testingPkg := typed(t, fs, "testing", "package testing\ntype T struct{}", nil)
			imports := privateByteFormalImporter{targetPath: production.Type, "testing": testingPkg.Type}
			qualifier, decode := "", "readbytes.Decode"
			if tc.dot {
				qualifier, decode = ". ", "Decode"
			}
			consumer := typed(t, fs, "example.invalid/readbytes_test", "package reader_test\n"+
				"import \"testing\"\nimport "+qualifier+"\""+targetPath+"\"\n"+
				"func input() string { return \"abc\" }\n"+
				"func TestFixture(t *testing.T) { b := []byte(input()); _ = "+decode+"(b) }", imports)
			c := &Compiler{fs: fs, pkgs: map[string]*Package{consumer.Type.Path(): consumer}}
			if tc.compiled {
				c.pkgs[targetPath] = production
			}
			f := consumer.Files[0]
			fn := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
			handle := consumer.Info.Defs[fn.Name].Type().(*types.Signature).Params().At(0)
			c.planPrivateReadOnlyTestBytes(consumer, fn.Body, handle)
			assignment := fn.Body.List[0].(*ast.AssignStmt)
			site := assignment.Rhs[0].(*ast.CallExpr)
			if got := c.privateReadOnlyTestBytes[site]; got != tc.want {
				t.Fatalf("contents-only authorization = %v, want %v", got, tc.want)
			}
		})
	}
}
