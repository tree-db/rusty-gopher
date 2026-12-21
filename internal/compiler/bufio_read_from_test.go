package compiler

import (
	"go/importer"
	"go/token"
	"go/types"
	"testing"
)

func TestBufioReadFromSinkStaticType(t *testing.T) {
	// Exercise the collector's actual predicate on type objects only. There
	// is no user program, adapter execution, or unsupported call here.
	std := importer.Default()
	stockType := func(path, name string) types.Type {
		t.Helper()
		pkg, err := std.Import(path)
		if err != nil {
			t.Fatal(err)
		}
		obj, ok := pkg.Scope().Lookup(name).(*types.TypeName)
		if !ok {
			t.Fatalf("missing stock type %s.%s", path, name)
		}
		return obj.Type()
	}
	buffer := stockType("bytes", "Buffer")
	pointer := types.NewPointer(buffer)
	writer := stockType("io", "Writer")
	alias := func(name string, typ types.Type) types.Type {
		obj := types.NewTypeName(token.NoPos, nil, name, nil)
		return types.NewAlias(obj, typ)
	}
	e := Emitter{c: &Compiler{}}
	for _, tc := range []struct {
		name string
		typ  types.Type
		want bool
	}{
		{"concrete pointer", pointer, true},
		{"concrete pointer alias", alias("BufferPointer", pointer), true},
		{"buffer value", buffer, false},
		{"writer interface", writer, false},
		{"writer interface alias", alias("WriterAlias", writer), false},
	} {
		if got := e.isConcreteBufioReadFromSink(tc.typ); got != tc.want {
			t.Errorf("%s (%s): concrete sink = %t, want %t", tc.name, tc.typ, got, tc.want)
		}
	}
}
