package compiler

import (
	"go/importer"
	"go/types"
	"runtime"
	"testing"
)

func TestStockLogVariantsUseExactMathItemsAndSharedRuntime(t *testing.T) {
	pkg, err := importer.Default().Import("math")
	if err != nil {
		t.Fatal(err)
	}
	c := &Compiler{standardMathPredicates: true, heapProfileName: heapMode, heapGoRoot: runtime.GOROOT()}
	q := &preparedNativeStockIEEE{compiler:c, goRoot:c.heapGoRoot, stock:pkg, logReady:true}
	for _, row := range []struct{ goName, rustName string }{
		{"Log10","log10"}, {"Log2","log2"}, {"Logb","logb"},
	} {
		fn := pkg.Scope().Lookup(row.goName).(*types.Func)
		fake := types.NewFunc(fn.Pos(), pkg, row.goName, fn.Type().(*types.Signature))
		q.logVariantsReady = false
		if q.operation(c,fn) != "" {
			t.Fatal("extra stock source leaves were not required")
		}
		q.logVariantsReady = true
		if q.operation(c,fake) != "" || q.operation(c,fn) != row.rustName {
			t.Fatal("retained value does not identify the direct typed stock function")
		}
		if got:=q.renderFunction(Emitter{c:c,test:true},fn); got!="crate::go_native_log_variants::"+row.rustName {
			t.Fatalf("wrong adapter path %q",got)
		}
	}
	if !q.used || !q.logUsed || !q.logVariantsUsed || q.production || q.logProd || q.logVariantsProd {
		t.Fatal("new test functions do not widen production adapter ownership")
	}
}
