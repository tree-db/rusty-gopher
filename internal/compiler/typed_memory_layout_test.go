package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestConcreteGoMemoryLayoutKeepsTargetWidthAndPointerData(t *testing.T) {
	sizes := types.SizesFor("gc", "amd64")
	i := types.Typ[types.Int]
	b := types.Typ[types.Byte]
	p := types.NewPointer(i)
	s := types.NewSlice(b)
	pair := types.NewStruct([]*types.Var{
		types.NewField(token.NoPos, nil, "a", i, false),
		types.NewField(token.NoPos, nil, "b", s, false),
	}, nil)
	for _, row := range []struct {
		ty types.Type
		width int64
		scan bool
	}{
		{i, 8, false},
		{types.Typ[types.Uintptr], 8, false},
		{types.Typ[types.String], 16, true},
		{p, 8, true},
		{s, 24, true},
		{types.NewArray(p, 0), 0, false},
		{types.NewArray(p, 3), 24, true},
		{types.NewArray(b, 7), 7, false},
		{pair, 32, true},
	} {
		got, ok := concreteGoMemoryLayout(row.ty, sizes)
		if !ok || got.Width != row.width || got.Scan != row.scan || got.Alignment != sizes.Alignof(row.ty) {
			t.Fatalf("%s: layout %+v, ok=%v", row.ty, got, ok)
		}
	}
	tp := types.NewTypeParam(types.NewTypeName(token.NoPos, nil, "T", nil), types.Universe.Lookup("any").Type())
	if _, ok := concreteGoMemoryLayout(types.NewSlice(tp), sizes); ok {
		t.Fatal("unsubstituted generic element must not produce target growth facts")
	}
	fs := token.NewFileSet()
	file, err := parser.ParseFile(fs, "node.go", "package ordinary; type Node struct { next *Node; value int }", 0)
	if err != nil {
		t.Fatal(err)
	}
	pkg, err := new(types.Config).Check("example.test/ordinary", fs, []*ast.File{file}, nil)
	if err != nil {
		t.Fatal(err)
	}
	node := pkg.Scope().Lookup("Node").Type()
	got, ok := concreteGoMemoryLayout(node, sizes)
	if !ok || got.Width != 16 || !got.Scan {
		t.Fatalf("recursive nominal pointer header: %+v, ok=%v", got, ok)
	}
}
