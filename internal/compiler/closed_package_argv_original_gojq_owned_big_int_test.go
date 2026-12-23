//go:build gojq_original_argv_qualification

package compiler

import (
	"encoding/json"
	"go/ast"
	"go/types"
	"path/filepath"
	"strings"
	"testing"
)

// The already authenticated original command load supplies every object
// below. Ownership evidence alone never installs a native runtime.
func auditOriginalGoJQOwnedBigIntFrontier(t *testing.T, c *Compiler, root string) {
	t.Helper()
	const module = "github.com/itchyny/gojq"
	core, cli, command := c.pkgs[module], c.pkgs[module+"/cli"], c.pkgs[module+"/cmd/gojq"]
	if core == nil || cli == nil || command == nil || command.Name != "main" {
		t.Fatal("the original core, CLI and actual command must all be checked")
	}
	order := c.closedInitPackageOrder(command)
	deps := nativeBigIntOwners{
		payloads: map[*Package]*ordinaryAnyPayloadInstall{},
		binary:   map[*types.Func]*ordinaryBinaryAnyPlan{},
	}
	for _, p := range order {
		for _, imported := range p.Type.Imports() {
			if ptr := stockBigIntPointer(imported); ptr != nil {
				if deps.payloads[p] != nil {
					t.Fatal("duplicate original nominal BigInt origin")
				}
				deps.payloads[p] = c.prepareOrdinaryAnyPayloads(p, ptr, p == core)
				if deps.payloads[p] == nil {
					t.Fatalf("missing exact prepared carrier for %s", p.ImportPath)
				}
			}
		}
	}
	if deps.payloads[core] == nil || deps.payloads[cli] == nil {
		t.Fatal("original core/CLI BigInt carrier scopes are missing")
	}
	var compare, dispatch *ast.FuncDecl
	for _, file := range core.Files {
		for _, d := range file.Decls {
			f, _ := d.(*ast.FuncDecl)
			if f == nil || f.Recv != nil {
				continue
			}
			switch f.Name.Name {
			case "Compare":
				compare = f
			case "binopTypeSwitch":
				dispatch = f
			}
		}
	}
	if compare == nil || dispatch == nil {
		t.Fatal("original Compare and heterogeneous dispatch are missing")
	}
	f, _ := core.Info.Defs[dispatch.Name].(*types.Func)
	binary := c.prepareOrdinaryBinaryAny(core, dispatch, deps.payloads[core].roles)
	if f == nil || binary == nil {
		t.Fatal("original callback's typed arguments are not proved")
	}
	binary = c.prepareOrdinaryAnySortedKeyAssertions(binary, compare)
	if binary == nil {
		t.Fatal("original Compare producer ownership is unproved")
	}
	deps.binary[f] = binary
	encoder := core.Type.Scope().Lookup("encoder")
	if encoder == nil {
		t.Fatal("original private encoder declaration is missing")
	}
	owner, _ := encoder.Type().(*types.Named)
	deps.writer = planClosedEncoderWriter(core, owner)
	if deps.writer == nil {
		t.Fatal("original encoder Writer families are not proved")
	}
	ledger, denied := c.proveNativeBigIntOwnedCalls(order, deps)
	report := map[string]any{"runtime_installed": false}
	source := func(n ast.Node) (string, int, int) {
		at := c.fs.PositionFor(n.Pos(), false)
		name, err := filepath.Rel(root, at.Filename)
		if err != nil || filepath.IsAbs(name) || name == ".." ||
			strings.HasPrefix(name, ".."+string(filepath.Separator)) || at.Line <= 0 || at.Column <= 0 {
			t.Fatal("typed operator is not located inside the verified original app")
		}
		return filepath.ToSlash(name), at.Line, at.Column
	}
	if denied != nil {
		report["state"], report["detail"] = "unproved-typed-owner", denied.detail
		if denied.where != nil {
			report["source"], report["line"], report["column"] = source(denied.where)
		}
	} else {
		if ledger == nil || len(ledger.calls) == 0 || len(ledger.sinks) != 2 {
			t.Fatal("true original owned ledger must include both scratch consumers")
		}
		expected := map[string]int{"encoder.go": 64, "cli/encoder.go": 58}
		for call := range ledger.sinks {
			name, line, _ := source(call)
			if expected[name] != line {
				t.Fatalf("unproved physical scratch consumer: %s:%d", name, line)
			}
			delete(expected, name)
		}
		if len(expected) != 0 {
			t.Fatal("the compiler omitted an actual original scratch consumer")
		}
		report["state"], report["calls"], report["scratch_sinks"] = "typed-owner-ledger", len(ledger.calls), len(ledger.sinks)
	}
	if c.nativeBigInt != nil || c.closedEncoderWriterEmission != nil {
		t.Fatal("original owner proof must not activate native code")
	}
	raw, err := json.Marshal(report)
	if err != nil {
		t.Fatal(err)
	}
	t.Log("ORIGINAL_GOJQ_MATH_BIG_OWNED_FRONTIER=" + string(raw))
}
