package compiler

import (
	"go/token"
	"go/types"
	"testing"
)

// This test checks pointer custody only. It neither supplies a pinned
// standard library nor executes a floating-point provider.
func TestNativeCommandMathScalarOwnerIdentity(t *testing.T) {
	c := &Compiler{heapProfileName: heapMode, standardMathPredicates: true, heapGoRoot: "/pinned-go"}
	stock := types.NewPackage("math", "math")
	exp := &preparedNativeCommandExpSource{
		compiler: c, stock: stock, goRoot: c.heapGoRoot,
		origin: &preparedNativeEarlyCPUOrigin{compiler: c, goRoot: c.heapGoRoot},
	}
	q := &preparedNativeCommandMathScalarOwners{
		compiler: c, exp: exp,
		ieee: &preparedNativeStockIEEE{compiler: c, stock: stock, goRoot: c.heapGoRoot},
		trig: &preparedNativeStockTrig{compiler: c, stock: stock, root: c.heapGoRoot},
		round: &preparedNativeStockRounding{compiler: c, stock: stock, goRoot: c.heapGoRoot},
		unary: &preparedNativeRetainedStockUnaryMath{compiler: c, stock: stock, goRoot: c.heapGoRoot},
		mod: &preparedNativeStockModFMA{compiler: c, stock: stock, goRoot: c.heapGoRoot},
	}
	q.binary = &preparedNativeRetainedStockBinaryMath{ieee: q.ieee}
	if !q.canInstall(c) || q.installed(c) {
		t.Fatal("fresh source pointer family must be staged, not installed")
	}
	if c.installedNativeCommandMathScalars() != nil {
		t.Fatal("ordinary emission has no command scalar family")
	}
	q.install(c)
	if !q.installed(c) {
		t.Fatal("the exact prepared owners were not retained")
	}
	peer := *q.ieee
	c.nativeStockIEEE = &peer
	if q.canInstall(c) || q.installed(c) {
		t.Fatal("copying a source descriptor must not replace its installed identity")
	}
	c.nativeStockIEEE = q.ieee
	for _, row := range []struct {
		name string
		n int
	}{{"FMA", 3}, {"Dim", 2}} {
		params := make([]*types.Var, row.n)
		for i := range params {
			params[i] = types.NewVar(token.NoPos, stock, "", types.Typ[types.Float64])
		}
		out := types.NewTuple(types.NewVar(token.NoPos, stock, "", types.Typ[types.Float64]))
		fn := types.NewFunc(token.NoPos, stock, row.name,
			types.NewSignatureType(nil, nil, nil, types.NewTuple(params...), out, false))
		stock.Scope().Insert(fn)
		if q.retainedFloat(c, fn, row.n) != nil {
			t.Fatalf("%s source signature is not a retained raw-result authority", row.name)
		}
	}
}
