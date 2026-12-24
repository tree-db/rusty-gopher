package compiler

import (
	"strings"
	"testing"
)

func TestTypedIRDiagnosticCheckedDeclarations(t *testing.T) {
	const pkg = "example.invalid/diagnostic"
	const source = `package sample
type Gauge struct{ N uint32 }
func Fold(x uint32) uint32 { return x }
func main(x uint32) uint32 { return x }
func NoResult(x uint32) {}
func Generic[T any](x T) T { return x }
func (g Gauge) Read() uint32 { return g.N }
func (g *Gauge) Set(value uint32) { g.N = value }
func (g Gauge) _() uint32 { return g.N }
func init() {}
func init() {}
`
	p, fold := typedIRMaintenanceTestProgram(t, pkg, "one.go", source, "")
	rows, err := typedIRDiagnosticDeclarations(p)
	if err != nil {
		t.Fatal(err)
	}
	byID := map[string]typedIRDiagnosticDeclaration{}
	initCount, blankCount := 0, 0
	for _, row := range rows {
		byID[row.ID] = row
		if row.Line < 1 || row.Column < 1 || row.DeclarationSHA256 == "" || row.BodySHA256 == "" ||
			row.GoFileVersion != p.Packages[1].Source.Info.FileVersions[p.Files[1].AST] {
			t.Fatalf("missing actual checked diagnostic source identity: %+v", row)
		}
		if row.Role == "blank" {
			blankCount++
			if row.Function != "_" || row.ReceiverType != "Gauge" || row.ProbeEligible || row.ManualContract != nil ||
				!strings.HasPrefix(row.ID, "go.source-region/v1:"+pkg+"#one.go:") {
				t.Fatal("blank method is not an original nonprobeable source region")
			}
		}
		if row.Role == "init" {
			initCount++
			if row.ProbeEligible || row.ManualContract != nil {
				t.Fatal("init region reported as an ordinary manual override")
			}
		}
	}
	if len(rows) != 9 || len(byID) != 9 || initCount != 2 || blankCount != 1 {
		t.Fatalf("different actual selected checked declaration census: %+v", rows)
	}
	ordinary := byID["go.func/v1:"+pkg+"#Fold"]
	if ordinary.origin != fold || !ordinary.ProbeEligible || ordinary.ManualContract == nil ||
		ordinary.ManualContract.ID != ordinary.ID {
		t.Fatal("different original ordinary declaration/possible override identity")
	}
	reserved := byID["go.func/v1:"+pkg+"#main"]
	if reserved.Role != "function" || reserved.origin == nil || !reserved.ProbeEligible || reserved.ManualContract != nil {
		t.Fatal("reserved non-entry name conflated diagnostic probe and maintenance eligibility")
	}
	if _, err := typedIRManualMaintenanceContractForOrigin(p, reserved.origin, []typedIRManualArgMode{typedIRManualValueArg}); err == nil {
		t.Fatal("reserved name unexpectedly admitted by the actual maintenance selector")
	}
	void := byID["go.func/v1:"+pkg+"#NoResult"]
	if !void.ProbeEligible || void.ManualContract != nil {
		t.Fatal("body probing and existing override ABI eligibility conflated")
	}
	generic := byID["go.func/v1:"+pkg+"#Generic"]
	if !generic.Generic || generic.ProbeEligible || generic.ManualContract != nil {
		t.Fatal("generic template incorrectly treated as a concrete body probe")
	}
	valueMethod := byID["go.method/v1:"+pkg+"#Gauge.Read"]
	pointerMethod := byID["go.method/v1:"+pkg+"#Gauge.Set"]
	if valueMethod.ReceiverType != "Gauge" || valueMethod.Pointer ||
		pointerMethod.ReceiverType != "Gauge" || !pointerMethod.Pointer ||
		valueMethod.ProbeEligible || pointerMethod.ProbeEligible ||
		valueMethod.ManualContract != nil || pointerMethod.ManualContract != nil {
		t.Fatal("method identity broadened ordinary manual/probe eligibility")
	}
}

// Pure classification over example evidence records only. Missing and
// unresolved edges do not acquire inferred targets; a known path to an
// independent failure is evidence of blocking, not a new direct failure.
func TestTypedIRDiagnosticKnownBlocked(t *testing.T) {
	edge := func(kind, id string, eligible bool) typedIRDiagnosticDependency {
		return typedIRDiagnosticDependency{
			Kind: kind, Target: typedIRDiagnosticInstance{DeclarationID: id, ProbeEligible: eligible},
		}
	}
	graph := map[string]typedIRDiagnosticDependencies{
		"caller": {
			Known: []typedIRDiagnosticDependency{
				edge("direct_call", "middle", true), edge("function_reference", "second", true),
				edge("direct_call", "generic", false), edge("method_reference", "unknown", true),
			},
			Unresolved: []typedIRDiagnosticUnresolved{{Kind: "indirect_call"}},
		},
		"middle": {
			Known: []typedIRDiagnosticDependency{
				edge("direct_call", "caller", true), edge("direct_call", "first", true),
			},
		},
	}
	failed := map[string]bool{"first": true, "second": true, "generic": true, "unknown": true}
	got := typedIRDiagnosticKnownBlocked("caller", graph, failed)
	if len(got) != 2 || got[0].FailedDeclarationID != "first" || len(got[0].Path) != 3 ||
		got[0].Path[0] != "caller" || got[0].Path[1] != "middle" || got[0].Path[2] != "first" ||
		got[1].FailedDeclarationID != "second" || len(got[1].Path) != 2 ||
		got[1].Path[0] != "caller" || got[1].Path[1] != "second" {
		t.Fatalf("different known blocking evidence: %+v", got)
	}
	if len(typedIRDiagnosticKnownBlocked("first", graph, failed)) != 0 ||
		len(typedIRDiagnosticKnownBlocked("unprobed", graph, failed)) != 0 {
		t.Fatal("direct failure or unprobed declaration misclassified as blocked")
	}
}
