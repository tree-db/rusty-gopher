package compiler

import (
	"bytes"
	"go/importer"
	"go/types"
	"strings"
	"testing"
)

func TestOrdinaryRetainedLogUsesOnlyTheCommittedStatelessStockProvider(t *testing.T) {
	stock, err := importer.Default().Import("math")
	if err != nil {
		t.Fatal(err)
	}
	c := &Compiler{heapProfileName: heapMode, heapGoRoot: "/probe-go",
		standardMathPredicates: true, files: map[string][]byte{}}
	q := &preparedNativeStockIEEE{compiler: c, goRoot: c.heapGoRoot, stock: stock, logReady: true}
	f := stock.Scope().Lookup("Log").(*types.Func)
	const call = "crate::go_native_log::log_amd64(v)"
	cap := q.retainedLog(c, f, 1)
	if cap == nil || cap.preview(f, []string{"v"}) != call || q.logUsed ||
		q.retainedLog(c, f, 2) != nil ||
		q.retainedLog(c, stock.Scope().Lookup("Exp").(*types.Func), 1) != nil ||
		q.retainedLog(c, stock.Scope().Lookup("Pow").(*types.Func), 2) != nil {
		t.Fatal("wrong numerical scope or prematurely marked a runtime")
	}
	e := Emitter{c: c, test: true}
	copy := *q
	c.nativeStockIEEE = &copy
	if cap.emit(e, f, []string{"v"}) != "" || q.logUsed || copy.logUsed || c.usesFloat {
		t.Fatal("uninstalled Log provider emitted")
	}
	c.nativeStockIEEE = q
	if cap.emit(e, f, []string{"v"}) != call || !q.logUsed || q.logProd ||
		!c.exactFloatMath["Log"] || q.used {
		t.Fatal("Log did not mark only its own installed runtime")
	}
	var top strings.Builder
	q.emitRuntime(c, &top)
	if top.String() != "#[cfg(test)]\nmod go_native_log;\n" ||
		!bytes.Equal(c.files["src/go_native_log.rs"], nativeStockLogRuntime) {
		t.Fatal("missing exact retained-only Go Log implementation")
	}
}
