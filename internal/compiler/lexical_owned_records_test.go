package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func typedLexicalOwnedRecords(t *testing.T, source string) (Emitter, *ast.FuncDecl) {
	t.Helper()
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "main.go", source, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{},
		Types: map[ast.Expr]types.TypeAndValue{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
	}
	const pkgPath = "example.invalid/lexical-owned-record"
	pkg, err := (&types.Config{}).Check(pkgPath, fset, []*ast.File{f}, info)
	if err != nil {
		t.Fatal(err)
	}
	p := &Package{GoPackage: GoPackage{ImportPath: pkgPath, Name: pkg.Name()}, Type: pkg, Info: info, Files: []*ast.File{f}}
	c := &Compiler{fs: fset, pkgs: map[string]*Package{pkgPath: p}}
	decl := f.Decls[len(f.Decls)-1].(*ast.FuncDecl)
	c.collectLexicalOwnedRecords()
	c.collectImmediateScalarVoidOrder()
	return Emitter{c: c, p: p, ownedLexicalRecords: c.lexicalOwnedRecords[decl]}, decl
}

func TestLexicalOwnedRecordImmediatePlaces(t *testing.T) {
	e, f := typedLexicalOwnedRecords(t, `package main
func main() {
	type Direct struct { v int }
	var x Direct
	func() { x.v++ }()
	type Promoted struct { Direct }
	var y Promoted
	func() { y.v = 7 }()
	type WithArray struct { a [3]byte }
	var z WithArray
	func() {
		i := 0
		for z.a[1] = 1; i < 10; i++ {}
	}()
	_ = x.v
	_ = y.v
	_ = z.a[1]
}
`)
	p := e.ownedLexicalRecords
	if p == nil || len(p.types) != 3 || len(p.owners) != 3 || len(p.promote) != 2 || !e.c.immediateScalarVoidOrder {
		t.Fatal("actual typed local record places did not reach the existing immediate order fence")
	}
	code := e.seq(f.Body.List, nil)
	for _, x := range []string{"g_x.g_v = ", "g_y.g_Direct.g_v = ", "crate::go_slice::ArrayField<u8, 3>",
		"let _g_af_view = g_z.g_a.shared_view()", "_g_af_view.set(_g_af_index, _g_af_item)"} {
		if !strings.Contains(code, x) {
			t.Fatalf("missing existing typed place %q in emitted local Rust:\n%s", x, code)
		}
	}
	if strings.Count(code, "#[derive(Default, Clone)]") != 3 ||
		strings.Count(code, "_g_af_view.set(_g_af_index, _g_af_item)") != 1 {
		t.Fatalf("record ownership or array store count changed: %s", code)
	}
}

func TestLexicalOwnedByteFieldsUseGoTypeIdentity(t *testing.T) {
	byteType := types.Universe.Lookup("byte").Type()
	uint8Type := types.Typ[types.Uint8]
	for _, scalar := range []types.Type{byteType, uint8Type} {
		if !lexicalOwnedScalar(scalar) || lexicalOwnedByteArray(types.NewArray(scalar, 3)) == nil {
			t.Fatalf("exact Go byte type was not admitted: %v", scalar)
		}
	}
	distinct := types.NewNamed(types.NewTypeName(token.NoPos, nil, "DistinctByte", nil), uint8Type, nil)
	if lexicalOwnedScalar(distinct) || lexicalOwnedByteArray(types.NewArray(distinct, 3)) != nil {
		t.Fatal("a distinct defined byte-shaped type changed admission")
	}
}

func TestLexicalOwnedRecordPreservesUnrelatedRefusals(t *testing.T) {
	const head = "package main\nfunc main(){ type T struct { v int }; var x T; "
	for n, tail := range map[string]string{
		"address": "func(){ x.v++ }(); _=&x.v }",
		"copy": "func(){ x.v++ }(); _=x }",
		"stored_capture": "f:=func(){ x.v++ }; f() }",
		"no_new_capture": "x.v=2; _=x.v }",
	} {
		t.Run(n, func(t *testing.T) {
			e, _ := typedLexicalOwnedRecords(t, head+tail)
			if e.ownedLexicalRecords != nil {
				t.Fatal("unsupported record address, value, escaping capture or unrelated syntax changed route")
			}
		})
	}
}
