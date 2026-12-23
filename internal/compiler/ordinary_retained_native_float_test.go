package compiler

import (
	"bytes"
	"go/importer"
	"go/types"
	"strings"
	"testing"
)

func TestOrdinaryRetainedTrigMarksItsExactCommittedRuntime(t *testing.T) {
	stock, err := importer.Default().Import("math")
	if err != nil {
		t.Fatal(err)
	}
	sin := stock.Scope().Lookup("Sin").(*types.Func)
	c := &Compiler{heapGoRoot: "/probe-go", heapProfileName: heapMode, standardMathPredicates: true,
		files: map[string][]byte{}}
	q := &preparedNativeStockTrig{compiler: c, root: c.heapGoRoot, stock: stock, used: map[string]bool{}}
	f := q.retainedFloat(c, sin, 1)
	args := []string{"x"}
	want := "crate::go_native_trig::sin(x)"
	if f.preview(sin, args) != want || c.usesFloat || len(q.used) != 0 {
		t.Fatal("the retained provider's exact pure description marked runtime use")
	}
	if q.retainedFloat(c, sin, 2) != nil {
		t.Fatal("a unary original stock function acquired binary arity")
	}
	sincos := stock.Scope().Lookup("Sincos").(*types.Func)
	if q.retainedFloat(c, sincos, 1) != nil {
		t.Fatal("a two-result function got a scalar retained carrier")
	}
	e := Emitter{c: c, test: true}
	if f.emit(e, sin, args) != "" || c.usesFloat || len(q.used) != 0 {
		t.Fatal("retained emission before the exact provider commit is forbidden")
	}
	c.nativeStockTrig = q
	if f.emit(e, sin, args) != want || !c.usesFloat || !q.used["Sin"] || q.production {
		t.Fatal("the retained stock function failed to mark its test-only runtime")
	}
	var top strings.Builder
	q.emitRuntime(c, &top)
	if top.String() != "#[cfg(test)]\nmod go_native_trig;\n" ||
		!bytes.Equal(c.files["src/go_native_trig.rs"], nativeStockTrigRuntime) ||
		!bytes.Equal(c.files["licenses/GO-STOCK-TRIG.txt"], nativeStockTrigNotice) {
		t.Fatal("retained-only stock trig was not physically linked to its exact runtime")
	}
}
