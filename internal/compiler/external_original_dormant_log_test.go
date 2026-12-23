package compiler

import "testing"

func TestExternalNamedUnitDormantLogRequiresCompleteUnobservedBridge(t *testing.T) {
	ext := "example.invalid/root_test [example.invalid/root.test]"
	goLog := GoPackage{ImportPath: "log", Standard: true, Goroot: true,
		Imports: []string{"fmt", "io", "log/internal", "os", "runtime", "sync", "sync/atomic", "time"}}
	goBridge := GoPackage{ImportPath: "log/internal", Standard: true, Goroot: true}
	listed := map[string]GoPackage{
		"log": goLog, "log/internal": goBridge,
		ext: {ImportPath: ext, Imports: []string{"log"}, ForTest: "example.invalid/root"},
	}
	harness := map[string]bool{"fmt": true, "io": true, "os": true, "runtime": true, "sync": true, "sync/atomic": true, "time": true}
	if !externalUnitDormantLogGraph(listed, harness, ext) {
		t.Fatal("only the checked external test owns the log import, with its dependencies already in the harness")
	}
	delete(harness, "time")
	if externalUnitDormantLogGraph(listed, harness, ext) {
		t.Fatal("a new stock dependency cannot be dismissed as dormant logging")
	}
	harness["time"] = true
	listed["log/slog"] = GoPackage{ImportPath: "log/slog", Standard: true, Goroot: true,
		Imports: []string{"log", "log/internal"}}
	if externalUnitDormantLogGraph(listed, harness, ext) {
		t.Fatal("the actual structured log bridge observer prevents an inert startup proof")
	}
	delete(listed, "log/slog")
	listed["example.invalid/other"] = GoPackage{ImportPath: "example.invalid/other",
		Imports: []string{"mapped"}, ImportMap: map[string]string{"mapped": "log/internal"}}
	if externalUnitDormantLogGraph(listed, harness, ext) {
		t.Fatal("reverse use of the exact package through the Go import map must not bypass the observer check")
	}
}
