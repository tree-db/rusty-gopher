package compiler

import (
	"go/ast"
	"go/importer"
	"go/token"
	"go/types"
	"testing"
)

func readFromStockTypes(t *testing.T) func(path, name string) types.Type {
	std := importer.Default()
	return func(path, name string) types.Type {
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
}

func TestBufioReadFromSinkStaticType(t *testing.T) {
	// Exercise the collector's actual predicate on type objects only.
	stockType := readFromStockTypes(t)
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

func TestBufioReadFromSourceStaticType(t *testing.T) {
	stockType := readFromStockTypes(t)
	str := stockType("strings", "Reader")
	e := Emitter{c: &Compiler{}}
	for _, tc := range []struct {
		name string
		typ  types.Type
		want bool
	}{
		{"concrete string reader", types.NewPointer(str), true},
		{"string reader value", str, false},
		{"reader interface", stockType("io", "Reader"), false},
		{"concrete byte reader", types.NewPointer(stockType("bytes", "Reader")), false},
		{"concrete byte buffer", types.NewPointer(stockType("bytes", "Buffer")), false},
	} {
		if got := e.matchesBufioReadFromEndpointType(tc.typ, stringReader); got != tc.want {
			t.Errorf("%s (%s): exact string reader = %t, want %t", tc.name, tc.typ, got, tc.want)
		}
	}
}

func TestBufioReadFromStableBindingFacts(t *testing.T) {
	// Leaf labels carry provenance only; no user AST or program is built.
	local := types.NewVar(token.NoPos, nil, "local", types.Typ[types.Int])
	shadow := types.NewVar(token.NoPos, nil, "local", types.Typ[types.Int])
	missing := types.NewVar(token.NoPos, nil, "missing", types.Typ[types.Int])
	direct, original, inner := ast.NewIdent("direct"), ast.NewIdent("original"), ast.NewIdent("inner")
	facts := bufioReadFromBindingFacts{
		initializers: map[*types.Var]ast.Expr{local: original, shadow: inner},
		changed:      map[*types.Var]bool{},
	}
	if facts.resolveStableArgument(direct, nil) != direct ||
		facts.resolveStableArgument(direct, local) != original ||
		facts.resolveStableArgument(direct, missing) != nil {
		t.Fatal("a stable or unknown binding resolved incorrectly")
	}
	facts.changed[local] = true
	if facts.resolveStableArgument(direct, local) != nil ||
		facts.resolveStableArgument(direct, shadow) != inner {
		t.Fatal("a write must invalidate exactly the affected typed binding")
	}
}

func TestBufioReadFromCapacityPrivate(t *testing.T) {
	for mask := 0; mask < 8; mask++ {
		c := &Compiler{
			usesByteBufferViews:  mask&1 != 0,
			usesSeededByteBuffer: mask&2 != 0,
			usesOwnedBufferSeed:  mask&4 != 0,
		}
		if got, want := c.bufioReadFromCapacityPrivate(), mask == 0; got != want {
			t.Errorf("buffer capability facts %03b: capacity private = %t, want %t", mask, got, want)
		}
	}
}

func TestBufioReadFromPinnedViewsStorage(t *testing.T) {
	for mask := 0; mask < 32; mask++ {
		c := Compiler{
			usesByteBufferViews: mask&1 != 0,
			usesSeededByteBuffer: mask&2 != 0,
			usesOwnedBufferSeed: mask&4 != 0,
		}
		if mask&8 != 0 {
			c.heapProfileName = heapMode
		}
		if mask&16 != 0 {
			c.heapClasses = "typed profile metadata"
		}
		if got, want := c.bufioReadFromPinnedViews(), mask == 25; got != want {
			t.Fatalf("viewed runtime admission mask %d: got %t, want %t", mask, got, want)
		}
	}
}
