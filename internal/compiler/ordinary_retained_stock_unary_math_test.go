package compiler

import (
	"go/importer"
	"go/types"
	"runtime"
	"strings"
	"testing"
)

func TestOrdinaryRetainedUnaryStockUsesSharedRendererAndExactOwner(t *testing.T) {
	stock, err := importer.Default().Import("math")
	if err != nil {
		t.Fatal(err)
	}
	c := &Compiler{heapGoRoot: "/probe-go", heapProfileName: heapMode, standardMathPredicates: true}
	q := &preparedNativeRetainedStockUnaryMath{compiler: c, stock: stock, goRoot: c.heapGoRoot}
	copy := *q
	c.nativeRetainedStockUnaryMath = &copy
	e := Emitter{c: c, test: true}
	for _, r := range []struct{ op, part string }{{"Abs", ".abs()"}, {"Floor", ".floor()"}, {"Sqrt", ".sqrt()"}} {
		f := stock.Scope().Lookup(r.op).(*types.Func)
		if q.retainedFloat(c, f, 2) != nil {
			t.Fatal("wrong Go stock callable arity")
		}
		cap := q.retainedFloat(c, f, 1)
		if cap == nil || !strings.Contains(cap.preview(f, []string{"x"}), r.part) ||
			cap.emit(e, f, []string{"x"}) != "" || c.usesFloat || c.usesFloor {
			t.Fatal("description granted use of an uninstalled stock primitive")
		}
	}
	if q.retainedFloat(c, stock.Scope().Lookup("Sin").(*types.Func), 1) != nil {
		t.Fatal("an unrelated host transcendental was admitted")
	}
	c.nativeRetainedStockUnaryMath = q
	for _, op := range []string{"Abs", "Floor", "Sqrt"} {
		f := stock.Scope().Lookup(op).(*types.Func)
		cap := q.retainedFloat(c, f, 1)
		if out := cap.emit(e, f, []string{"v"}); out != exactStockUnaryFloatValue(op, "v") {
			t.Fatalf("wrong installed %s renderer: %q", op, out)
		}
	}
	if !c.usesFloat || !c.usesFloor || c.floatProduction ||
		!c.exactFloatMath["Abs"] || !c.exactFloatMath["Sqrt"] {
		t.Fatal("incorrect stock markers after emitted retained values")
	}
	if runtime.Version() == "go1.26.3" && runtime.GOOS == "linux" && runtime.GOARCH == "amd64" {
		c.heapGoRoot = runtime.GOROOT()
		if c.prepareNativeRetainedStockUnaryMath(stock) == nil {
			t.Fatal("the actual pinned Go stock sources failed their unary provider proof")
		}
	}
}
