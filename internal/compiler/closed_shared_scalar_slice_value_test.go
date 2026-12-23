package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"strings"
	"testing"
)

func TestConcreteSharedScalarSliceValueRetainsDirectHeader(t *testing.T) {
	const src = `package source
type Plane[T any] struct { width int; storage []T; height int }
type Similar[T any] struct { width int; storage []T; height int }
type Duplicated[T any] struct { width int; left, right []T }
type Fixed[T any] struct { width int; storage []int }
type Pointer[T any] struct { width int; storage *[]T }
type Metadata int
type Nominal[T any] struct { width Metadata; storage []T }
type Visible[T any] struct { Width int; storage []T }
type HeaderOnly[T any] struct { storage []T }
type MetadataOnly[T any] struct { width, height int }
type DefinedByte uint8
func selectFields(p Plane[byte], other Similar[byte], pr *Plane[byte], ints Plane[int]) {
    _, _, _, _, _, _ = p.width, p.storage, p.height, other.storage, pr.storage, ints.storage
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "metadata.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Selections: map[*ast.SelectorExpr]*types.Selection{}}
	p, err := (&types.Config{GoVersion: "go1.18"}).Check("example.invalid/metadata", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	inst := func(n string, arg types.Type) types.Type {
		t.Helper()
		typ, err := types.Instantiate(nil, p.Scope().Lookup(n).Type(), []types.Type{arg}, true)
		if err != nil {
			t.Fatal(err)
		}
		return typ
	}
	b := checkedConcreteSharedScalarSliceValue(inst("Plane", types.Universe.Lookup("byte").Type()))
	i := checkedConcreteSharedScalarSliceValue(inst("Plane", types.Typ[types.Int]))
	if b == nil || i == nil || b.sliceSlot != 1 || i.sliceSlot != 1 {
		t.Fatal("expected exact scalar slice between its two copied metadata fields")
	}
	for _, v := range []struct {
		layout *concreteSharedScalarSliceValue
		elem   string
	}{{b, "u8"}, {i, "i64"}} {
		body := v.layout.rustDecl("Plane")
		fields := "pub(crate) g_width: i64,\npub(crate) g_storage: crate::go_slice::Slice<" + v.elem + ">,\npub(crate) g_height: i64,\n"
		if !strings.Contains(body, "#[derive(Clone, Debug, Default)]") || !strings.Contains(body, fields) {
			t.Fatalf("expected value metadata and one shared slice header, got:\n%s", body)
		}
	}
	accepted, rejected := 0, 0
	for sel, pick := range info.Selections {
		field, slice := b.directField(pick)
		switch sel.X.(*ast.Ident).Name {
		case "p":
			if field == nil || field.Name() != sel.Sel.Name || slice != (sel.Sel.Name == "storage") {
				t.Fatal("wrong checked field")
			}
			accepted++
		default:
			if field != nil || slice {
				t.Fatal("foreign, implicit pointer, or other concrete receiver gained value field authority")
			}
			rejected++
		}
	}
	if accepted != 3 || rejected != 3 {
		t.Fatalf("tested %d admitted and %d refused typed selections", accepted, rejected)
	}
	for _, name := range []string{"Duplicated", "Fixed", "Pointer", "Nominal", "Visible", "HeaderOnly", "MetadataOnly"} {
		if checkedConcreteSharedScalarSliceValue(inst(name, types.Typ[types.Int])) != nil {
			t.Fatalf("admitted out-of-scope layout %s", name)
		}
	}
	if checkedConcreteSharedScalarSliceValue(inst("Plane", p.Scope().Lookup("DefinedByte").Type())) != nil ||
		checkedConcreteSharedScalarSliceValue(p.Scope().Lookup("Plane").Type()) != nil {
		t.Fatal("admitted named scalar element or unspecialized family")
	}
}

func TestConcreteSharedScalarSliceCountedLoopKeepsPostOutsideShadow(t *testing.T) {
	const src = `package source
func loop[E any](storage []E, limit, step int) {
	for i := 0; i < limit; i += step {
		i := storage[:]
		step := i[:]
		if len(i) < len(step) {
			return
		}
	}
}
`
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "shadow.go", src, parser.SkipObjectResolution)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{},
		Defs:  map[*ast.Ident]types.Object{},
		Uses:  map[*ast.Ident]types.Object{},
	}
	pkg, err := (&types.Config{GoVersion: "go1.18"}).Check("example.invalid/shadow", fs, []*ast.File{file}, info)
	if err != nil {
		t.Fatal(err)
	}
	f := file.Decls[0].(*ast.FuncDecl)
	loop := f.Body.List[0].(*ast.ForStmt)
	sig := info.Defs[f.Name].(*types.Func).Type().(*types.Signature)
	init := loop.Init.(*ast.AssignStmt)
	post := loop.Post.(*ast.AssignStmt)
	i := info.Defs[init.Lhs[0].(*ast.Ident)]
	if info.Uses[post.Lhs[0].(*ast.Ident)] != i ||
		info.Uses[post.Rhs[0].(*ast.Ident)] != sig.Params().At(2) ||
		info.Defs[loop.Body.List[0].(*ast.AssignStmt).Lhs[0].(*ast.Ident)] == i ||
		info.Defs[loop.Body.List[1].(*ast.AssignStmt).Lhs[0].(*ast.Ident)] == sig.Params().At(2) {
		t.Fatal("the typed control must have distinct inner bindings and original post variables")
	}
	leaf := &sharedValueLeaf{
		e:      Emitter{p: &Package{Type: pkg, Info: info}},
		formal: sig.TypeParams().At(0),
		locals: map[*types.Var]sharedValueKind{
			sig.Params().At(0): sharedValueSlice,
			sig.Params().At(1): sharedValueInt,
			sig.Params().At(2): sharedValueInt,
		},
	}
	out := leaf.countedLoop(loop)
	at := strings.Index(out, "while ")
	if at < 0 {
		t.Fatalf("an ordinary typed counted loop refused: %q", out)
	}
	scope := strings.Index(out[at:], "{")
	if scope < 0 || !strings.HasPrefix(out[at+scope+1:], "\n{\nlet g_i = ") ||
		!strings.Contains(out, "\nlet g_step = ") ||
		!strings.HasSuffix(out, "}\ng_i = g_i.wrapping_add(g_step);\n}\n}\n") {
		t.Fatalf("the iteration post must use the outer bindings after the body block, got:\n%s", out)
	}
}
