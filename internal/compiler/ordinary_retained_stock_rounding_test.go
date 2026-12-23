package compiler

import (
	"bytes"
	"go/importer"
	"go/types"
	"strings"
	"testing"
)

func TestOrdinaryRetainedRoundingUsesOnlyItsCommittedRuntime(t *testing.T) {
	stock, err := importer.Default().Import("math")
	if err != nil {
		t.Fatal(err)
	}
	c := &Compiler{heapGoRoot: "/probe-go", heapProfileName: heapMode, standardMathPredicates: true,
		files: map[string][]byte{}}
	round := &preparedNativeStockRounding{compiler: c, goRoot: c.heapGoRoot, stock: stock}
	cases := []struct {
		name, rust string
		args       []string
		prepare    func(*Compiler, *types.Func, int) *ordinaryRetainedNativeFloat
	}{
		{"Ceil", "go_native_rounding::ceil(x)", []string{"x"}, round.retainedFloat},
		{"Trunc", "go_native_rounding::trunc(x)", []string{"x"}, round.retainedFloat},
		{"Round", "go_native_rounding::round(x)", []string{"x"}, round.retainedFloat},
		{"RoundToEven", "go_native_rounding::round_to_even(x)", []string{"x"}, round.retainedFloat},
	}
	copiedRound := *round
	c.nativeStockRound = &copiedRound
	e := Emitter{c: c, test: true}
	var caps []*ordinaryRetainedNativeFloat
	for _, item := range cases {
		f := stock.Scope().Lookup(item.name).(*types.Func)
		cap := item.prepare(c, f, len(item.args))
		if cap.preview(f, item.args) != "crate::"+item.rust ||
			item.prepare(c, f, len(item.args)+1) != nil ||
			item.prepare(&Compiler{}, f, len(item.args)) != nil ||
			cap.emit(e, f, item.args) != "" {
			t.Fatalf("%s accepted a nonidentical provider or lost its pure preview", item.name)
		}
		caps = append(caps, cap)
	}
	if c.usesFloat || round.used || len(c.exactFloatMath) != 0 {
		t.Fatal("mere preparation or rejected emission changed runtime flags")
	}
	c.nativeStockRound = round
	for i, item := range cases {
		f := stock.Scope().Lookup(item.name).(*types.Func)
		if out := caps[i].emit(e, f, item.args); out != "crate::"+item.rust || !c.exactFloatMath[item.name] {
			t.Fatalf("%s incorrectly emitted as %q", item.name, out)
		}
	}
	var top strings.Builder
	c.emitNativeStockRounding(&top)
	if !c.usesFloat || c.floatProduction || round.production ||
		top.String() != "#[cfg(test)] mod go_native_rounding;\n" ||
		!bytes.Equal(c.files["src/go_native_rounding.rs"], nativeStockRoundingRuntime) {
		t.Fatal("the retained-only values did not link the exact rounding runtime module")
	}
}
