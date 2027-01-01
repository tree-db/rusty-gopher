package compiler

import (
	"encoding/json"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func typedIRStartupDiagnosticFixture(t *testing.T) string {
	t.Helper()
	typedIRMathPureTestProfile(t)
	for k, v := range map[string]string{"CGO_ENABLED": "0", "GODEBUG": "", "GOFIPS140": "off", "GOCACHEPROG": "", "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off", "GOVCS": "*:off", "GOTELEMETRY": "off"} {
		t.Setenv(k, v)
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err = os.Mkdir(filepath.Join(root, "value"), 0700); err != nil {
		t.Fatal(err)
	}
	for name, src := range map[string]string{
		"go.mod": "module example.invalid/startup-observation\n\ngo 1.26.3\n",
		"main.go": `package main
import("fmt";"example.invalid/startup-observation/value")
func main(){fmt.Println(value.Read());go println()}
`,
		"value/value.go": `package value
import alias "fmt"
func Read()string{return "value"}
func dormant(v int)string{return alias.Sprint(v)}
`,
	} {
		if err = os.WriteFile(filepath.Join(root, name), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func TestTypedIRSelectedStartupObligationsPreserveActualFailure(t *testing.T) {
	root := typedIRStartupDiagnosticFixture(t)
	out, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	oldArgs, oldStderr := os.Args, os.Stderr
	defer func() { os.Args, os.Stderr = oldArgs, oldStderr }()
	run := func(name, scope string, observe bool) Reject {
		t.Helper()
		dest := filepath.Join(out, name)
		stderr := filepath.Join(out, name+".stderr")
		log, err := os.Create(stderr)
		if err != nil {
			t.Fatal(err)
		}
		os.Args = []string{"go2rust", "translate", "--backend", "typed-ir", "--source", root, "--package", ".", "--tests", "omit", "--postprocess", "none", "--out", dest}
		if scope != "" {
			os.Args = append(os.Args, "--diagnostics", filepath.Join(out, name+".json"), "--diagnostic-scope", scope)
		}
		if observe {
			os.Args = append(os.Args, "--diagnostic-startup-obligations")
		}
		os.Stderr = log
		status := Run()
		os.Stderr = oldStderr
		if err = log.Close(); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(stderr)
		if err != nil {
			t.Fatal(err)
		}
		var reject Reject
		if status != 2 || json.Unmarshal(raw, &reject) != nil || reject.Code != "typed-ir-unsupported" ||
			!strings.Contains(reject.Detail, "go invocation requires a direct checked generated function") {
			t.Fatalf("different actual first ordinary rejection: %d %s", status, raw)
		}
		if _, err = os.Lstat(dest); !os.IsNotExist(err) {
			t.Fatal("diagnostic or normal rejection created a crate")
		}
		return reject
	}
	normal := run("normal", "", false)
	var baseline map[string]json.RawMessage
	for _, row := range []struct {
		name, scope string
		observe     bool
	}{{"reachable", "reachable", false}, {"selected", "selected", false}, {"startup-selected", "selected", true}} {
		if got := run(row.name, row.scope, row.observe); got != normal {
			t.Fatalf("diagnostic changed exact normal reject: %v %v", got, normal)
		}
		raw, err := os.ReadFile(filepath.Join(out, row.name+".json"))
		if err != nil {
			t.Fatal(err)
		}
		var report typedIRDiagnosticReport
		if err = json.Unmarshal(raw, &report); err != nil {
			t.Fatal(err)
		}
		if report.NormalFailure != normal {
			t.Fatal("different report original normal rejection")
		}
		var fields map[string]json.RawMessage
		if err = json.Unmarshal(raw, &fields); err != nil {
			t.Fatal(err)
		}
		r := report.StartupObligations
		if !row.observe {
			if r != nil {
				t.Fatal("existing diagnostic report gained startup table without explicit opt-in")
			}
			if _, exists := fields["startup_obligations"]; exists {
				t.Fatal("legacy report field set changed")
			}
			if row.scope == "selected" {
				baseline = fields
			}
			continue
		}
		delete(fields, "startup_obligations")
		if baseline == nil || !reflect.DeepEqual(fields, baseline) {
			t.Fatal("opt-in changed prior selected diagnostic fields")
		}
		if r == nil || r.Schema != "go2rust-typed-ir-selected-startup-obligations/v1" || !r.DiagnosticOnly ||
			r.ProviderAuthority || r.EmissionAuthority || r.NormalFailure != normal || r.CheckedGraphState != "checked_source_only" ||
			r.ActionState != "not_observed" || len(r.Actions) != 0 || len(r.Contacts) != 0 || r.SelectedSHA256 == "" {
			t.Fatalf("different source-only startup report: %+v", r)
		}
		fmtEdges := map[string]string{}
		fmtNodes := 0
		for _, e := range r.Edges {
			if e.Target == "fmt" {
				if e.Kind != "stock" || e.Ledger != "not_observed" || e.Span.End <= e.Span.Start {
					t.Fatalf("invented call/startup authority: %+v", e)
				}
				fmtEdges[e.Source] = e.Alias
			}
		}
		for _, n := range r.Nodes {
			if n.Package == "fmt" {
				fmtNodes++
				if n.Inventory != "metadata_only" {
					t.Fatal("invented stock inventory grant")
				}
			}
		}
		if fmtNodes != 1 || !reflect.DeepEqual(fmtEdges, map[string]string{"example.invalid/startup-observation": "", "example.invalid/startup-observation/value": "alias"}) {
			t.Fatalf("missing independently retained source edges: %+v", r.Edges)
		}
	}
}

func TestTypedIRSelectedStartupObligationsCopiedSelectionRefusals(t *testing.T) {
	root := typedIRStartupDiagnosticFixture(t)
	tx := &typedIRDiagnosticTxn{opts: typedIRDiagnosticOptions{Scope: "selected", StartupObligations: true}, root: root}
	p, err := loadTypedIRWithOrdinaryArchiveIntent(root, ".", "omit", "", "", "", false, nil, "", "", false, tx)
	if err != nil {
		t.Fatal(err)
	}
	tx.program = p
	if err = p.checkSourceSnapshot(); err != nil {
		t.Fatal(err)
	}
	if tx.startup == nil || len(tx.startup.raw) == 0 {
		t.Fatal("actual selected driver capture absent")
	}
	original := append([]byte(nil), tx.startup.raw...)
	reject := Reject{Code: "typed-ir-unsupported", Detail: "private copied source observation control"}
	yes, err := tx.startupObligationReport(reject)
	if err != nil || yes == nil || len(yes.Edges) != 3 || yes.ProviderAuthority || len(yes.Actions) != 0 {
		t.Fatalf("different actual selected source observation: %+v %v", yes, err)
	}
	rows, err := typedIRDiagnosticStartupRows(original)
	if err != nil {
		t.Fatal(err)
	}
	// Copied selection must not erase a selected stock dependency.
	delete(rows, "fmt")
	tx.startup.raw = nil
	for _, row := range rows {
		r, e := json.Marshal(row)
		if e != nil {
			t.Fatal(e)
		}
		tx.startup.raw = append(tx.startup.raw, r...)
		tx.startup.raw = append(tx.startup.raw, '\n')
	}
	if _, err = tx.startupObligationReport(reject); err == nil {
		t.Fatal("accepted missing actual selected stock row")
	}
	tx.startup.raw = append(append([]byte(nil), original...), original...)
	if _, err = tx.startupObligationReport(reject); err == nil {
		t.Fatal("accepted duplicate selected rows")
	}
	rows, err = typedIRDiagnosticStartupRows(original)
	if err != nil {
		t.Fatal(err)
	}
	main := rows["example.invalid/startup-observation"]
	if rows["os"].ImportPath != "os" {
		t.Fatal("missing actual fmt transitive stock os node")
	}
	main.Imports = append(main.Imports, "os")
	rows[main.ImportPath] = main
	tx.startup.raw = nil
	for _, row := range rows {
		data, e := json.Marshal(row)
		if e != nil {
			t.Fatal(e)
		}
		tx.startup.raw = append(tx.startup.raw, data...)
		tx.startup.raw = append(tx.startup.raw, '\n')
	}
	if _, err = tx.startupObligationReport(reject); err == nil {
		t.Fatal("accepted extra unobserved source direct metadata edge")
	}
	tx.startup.raw = original
	// An observation must not survive the actual graph-pending transition.
	tx.startup.planner = &typedIRInterfacePlanner{program: p}
	tx.startup.final = true
	tx.startup.preInventorySeen = true
	tx.startup.preInventoryBindings = &typedIRInstanceBindings{Program: p}
	tx.startup.preInventory = &typedIRDiagnosticPreInventoryProcessReport{Complete: true}
	tx.graphPending()
	if tx.startup.planner != nil || tx.startup.bindings != nil || tx.startup.final || tx.startup.preInventoryBindings != nil || tx.startup.preInventory != nil || !tx.startup.preInventorySeen {
		t.Fatal("retained stale planner")
	}
	restored, err := tx.startupObligationReport(reject)
	if err != nil || !reflect.DeepEqual(yes, restored) {
		t.Fatalf("different restored checked source report: %v", err)
	}
	if err = p.checkSourceSnapshot(); err != nil {
		t.Fatal(err)
	}
}

func TestTypedIRSelectedStartupObligationOptionRefusals(t *testing.T) {
	root := t.TempDir()
	for _, opts := range []typedIRDiagnosticOptions{
		{StartupObligations: true, Scope: "selected"},
		{StartupObligations: true, Scope: "reachable", Path: filepath.Join(root, "report.json")},
		{StartupObligations: true, Scope: "selected", Path: filepath.Join(root, "report.json"), ArchiveModuleLimit: 24},
	} {
		if _, err := prepareTypedIRDiagnostics(root, filepath.Join(root, "crate"), opts); err == nil {
			t.Fatal("accepted nonordinary explicit startup diagnostic profile")
		}
	}
}

func TestTypedIRSelectedStartupObligationsInheritedStreamSourceOnly(t *testing.T) {
	root := typedIRStartupDiagnosticFixture(t)
	name := filepath.Join(root, "main.go")
	if err := os.WriteFile(name, []byte(`package main
import("fmt";proc "os";"example.invalid/startup-observation/value")
func main(){fmt.Println(value.Read());go println()}
func dormantStreams()(*proc.File,*proc.File,*proc.File){return proc.Stdin,proc.Stdout,proc.Stderr}
func shadow(){proc:=struct{Stdout int}{1};_=proc.Stdout}
`), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "dot.go"), []byte(`package main
import . "os"
func dormantDotStream()*File{return Stdout}
`), 0600); err != nil {
		t.Fatal(err)
	}
	tx := &typedIRDiagnosticTxn{opts: typedIRDiagnosticOptions{Scope: "selected", StartupObligations: true}, root: root}
	p, err := loadTypedIRWithOrdinaryArchiveIntent(root, ".", "omit", "", "", "", false, nil, "", "", false, tx)
	if err != nil {
		t.Fatal(err)
	}
	tx.program = p
	if err = p.checkSourceSnapshot(); err != nil {
		t.Fatal(err)
	}
	reject := Reject{Code: "typed-ir-unsupported", Detail: "private source-only inherited-stream observation"}
	got, err := tx.startupObligationReport(reject)
	if err != nil || got == nil || got.CheckedGraphState != "checked_source_only" ||
		got.ProviderAuthority || got.EmissionAuthority || len(got.Contacts) != 0 || len(got.Actions) != 0 || len(got.SourceStreamContacts) != 4 {
		t.Fatalf("different checked source-only stream observation: %+v %v", got, err)
	}
	counts := map[string]int{}
	for _, c := range got.SourceStreamContacts {
		counts[c.Name]++
		if c.Source != "example.invalid/startup-observation" || c.Target != "os" ||
			c.Kind != "checked_source_identifier_only" || c.Span.File == 0 || c.Span.End <= c.Span.Start {
			t.Fatalf("different canonical checked source contact: %+v", c)
		}
	}
	if !reflect.DeepEqual(counts, map[string]int{"Stdin": 1, "Stdout": 2, "Stderr": 1}) {
		t.Fatalf("different qualified/dot stream census: %v", counts)
	}
	var src *Package
	var variable types.Object
	for _, pkg := range p.Packages[1:] {
		if pkg.Path == "example.invalid/startup-observation" {
			src = pkg.Source
			for _, obj := range src.Info.Uses {
				if v := typedIRDiagnosticInheritedStreamVariable(p, obj); v != nil && v.Name() == "Stdout" {
					variable = v
				}
			}
		}
	}
	if src == nil || variable == nil {
		t.Fatal("missing actual source and canonical stream object")
	}
	copied := ast.NewIdent("Stdout")
	src.Info.Uses[copied] = variable
	if _, err = tx.startupObligationReport(reject); err == nil {
		t.Fatal("accepted copied source-contact registry entry without a physical identifier")
	}
	delete(src.Info.Uses, copied)
	var shadow *ast.Ident
	for sel := range src.Info.Selections {
		if sel.Sel.Name == "Stdout" {
			if shadow != nil {
				t.Fatal("duplicate actual local shadow field")
			}
			shadow = sel.Sel
		}
	}
	if shadow == nil || src.Info.Uses[shadow] == nil {
		t.Fatal("missing actual checked local shadow field")
	}
	prior := src.Info.Uses[shadow]
	src.Info.Uses[shadow] = variable
	if _, err = tx.startupObligationReport(reject); err == nil {
		t.Fatal("accepted same-name copied shadow selector as canonical inherited stream")
	}
	src.Info.Uses[shadow] = prior
	restored, err := tx.startupObligationReport(reject)
	if err != nil || !reflect.DeepEqual(got, restored) {
		t.Fatalf("different restored checked stream observation: %v", err)
	}
}

func TestTypedIRSelectedStartupObligationsArchivePreInventoryProcess(t *testing.T) {
	const entered = `package main
import("io";proc "os";"example.test/middle")
type carrier struct { input io.Reader; output io.Writer; errors io.Writer }
func use(h *carrier) int { _,_,_=h.input,h.output,h.errors; return middle.Value() }
func main(){h:=&carrier{input:proc.Stdin,output:proc.Stdout,errors:proc.Stderr};println(use(h))}
`
	const dormantBase = `package base
import proc "os"
func Value() int { return 7 }
func Dormant()*proc.File{return proc.Stdout}
`
	const dormantMain = `package main
import "example.test/middle"
func main(){println(middle.Value())}
`
	for _, row := range []struct {
		name, base, main string
		carrier          bool
	}{
		{"entered-keyed-carrier", archiveVersionBaseValue, entered, true},
		{"checked-donor-not-in-initial-physical-graph", dormantBase, dormantMain, false},
	} {
		t.Run(row.name, func(t *testing.T) {
			typedIRErrorsJoinRequireOrdinaryProfile(t, false)
			archiveTestProfile(t)
			app := archiveTestMakeFixture(t, archiveTestVariation{base: row.base, middle: archiveVersionMiddleValue, main: row.main})
			out, err := filepath.EvalSymlinks(t.TempDir())
			if err != nil {
				t.Fatal(err)
			}
			oldArgs, oldStderr := os.Args, os.Stderr
			defer func() { os.Args, os.Stderr = oldArgs, oldStderr }()
			run := func(name string, diagnostic, opt bool) (Reject, map[string]json.RawMessage, *typedIRDiagnosticStartupObligationReport) {
				t.Helper()
				dest := filepath.Join(out, name)
				log, err := os.Create(filepath.Join(out, name+".stderr"))
				if err != nil {
					t.Fatal(err)
				}
				os.Args = []string{"go2rust", "translate", "--backend", "typed-ir", "--source", app, "--package", ".", "--tests", "omit", "--postprocess", "none", "--out", dest}
				if diagnostic {
					os.Args = append(os.Args, "--diagnostics", filepath.Join(out, name+".json"), "--diagnostic-scope", "selected")
				}
				if opt {
					os.Args = append(os.Args, "--diagnostic-startup-obligations")
				}
				os.Stderr = log
				status := Run()
				os.Stderr = oldStderr
				if err = log.Close(); err != nil {
					t.Fatal(err)
				}
				raw, err := os.ReadFile(filepath.Join(out, name+".stderr"))
				var reject Reject
				if err != nil || status != 2 || json.Unmarshal(raw, &reject) != nil || reject.Code != "typed-ir-unsupported" || reject.Detail != typedIRDiagnosticPreInventoryProcessGate {
					t.Fatalf("different actual initial inherited-stream refusal %d %s %v", status, raw, err)
				}
				if _, err = os.Lstat(dest); !os.IsNotExist(err) {
					t.Fatal("ordinary refusal created a crate")
				}
				if !diagnostic {
					return reject, nil, nil
				}
				raw, err = os.ReadFile(filepath.Join(out, name+".json"))
				if err != nil {
					t.Fatal(err)
				}
				var fields map[string]json.RawMessage
				var report typedIRDiagnosticReport
				if json.Unmarshal(raw, &fields) != nil || json.Unmarshal(raw, &report) != nil || report.NormalFailure != reject || report.Stage != "interface" {
					t.Fatal("different actual failed interface report")
				}
				return reject, fields, report.StartupObligations
			}
			normal, _, _ := run("normal", false, false)
			ordinary, baseline, old := run("selected", true, false)
			opted, fields, r := run("selected-opt-in", true, true)
			if normal != ordinary || normal != opted || old != nil || baseline["startup_obligations"] != nil {
				t.Fatal("diagnostic changed original rejection or default report schema")
			}
			delete(fields, "startup_obligations")
			if !reflect.DeepEqual(fields, baseline) {
				t.Fatal("opt-in changed old selected diagnostic fields")
			}
			if r == nil || r.PreInventoryProcess == nil || r.CheckedGraphState != "checked_source_only" || r.ActionState != "not_observed" ||
				r.ProviderAuthority || r.EmissionAuthority || len(r.Actions) != 0 || len(r.Contacts) != 0 {
				t.Fatalf("different checked source-only boundary: %+v", r)
			}
			d := r.PreInventoryProcess
			if !d.Complete || d.Failure != "" || d.Schema != "go2rust-typed-ir-preinventory-process/v1" || d.Stage != "lowered_pre_inventory" ||
				d.DynamicFixedPoint || d.StockPrepared || d.StartupActionsPrepared || d.EmissionAuthority || !d.ArchiveSource || d.Entry == 0 || len(d.Frames) == 0 {
				t.Fatalf("different actual initial graph observation: %+v", d)
			}
			want := map[string]string{"Stdout": ""}
			if row.carrier {
				want = map[string]string{"Stdin": "input", "Stdout": "output", "Stderr": "errors"}
			}
			if len(r.SourceStreamContacts) != len(want) || len(d.SourceContacts) != len(want) {
				t.Fatal("different independent source contact census")
			}
			seen := map[string]bool{}
			for _, c := range r.SourceStreamContacts {
				key, ok := want[c.Name]
				context, owner, sourcefile := "return_operand", "example.test/base", "@modules/example.test/base@v1.0.0/same.go"
				if row.carrier {
					context, owner, sourcefile = "keyed_value", "example.test/command", "same.go"
				}
				if !ok || seen[c.Name] || c.Target != "os" || c.Source != owner || c.SourceFile != sourcefile || c.SourceContext != context ||
					c.SourceKeySpelling != key || c.ContextSpan == nil || c.ContextSpan.File != c.Span.File || c.ContextSpan.Start > c.Span.Start || c.ContextSpan.End < c.Span.End {
					t.Fatalf("different actual source context: %+v", c)
				}
				seen[c.Name] = true
				count := 0
				for _, other := range d.SourceContacts {
					if other.Object.Package == "os" && other.Object.Name == c.Name && other.File == c.Span.File && other.Identifier == c.Span {
						count++
					}
				}
				if count != 1 {
					t.Fatal("different original lexical contact from bounded physical source")
				}
			}
			physical := map[string]bool{}
			for _, c := range d.PhysicalContacts {
				if c.Object.Package != "os" {
					continue
				}
				if !row.carrier || physical[c.Object.Name] || c.Place == 0 || c.Operand < 0 {
					t.Fatalf("different actual initial stream contact: %+v", c)
				}
				if _, ok := want[c.Object.Name]; !ok {
					t.Fatal("unknown actual process source")
				}
				frameCount, loadCount, boxCount, compositeCount := 0, 0, 0, 0
				for _, f := range d.Frames {
					if f.Identity.Symbol != c.Frame {
						continue
					}
					frameCount++
					placeCount := 0
					for _, p := range f.Places {
						if p.ID == c.Place && p.Kind == IRPlaceSymbol && p.Symbol == c.Symbol {
							placeCount++
						}
					}
					if placeCount != 1 {
						t.Fatal("different actual process root place")
					}
					for _, block := range f.Blocks {
						if block.ID != c.Block || c.Instruction < 0 || c.Instruction >= len(block.Instructions) {
							continue
						}
						load := block.Instructions[c.Instruction]
						if load.Op != IRLoad || len(load.Results) != 1 || c.Operand >= len(load.Places) || load.Places[c.Operand] != c.Place {
							t.Fatal("different actual process load")
						}
						loadCount++
						for j, box := range block.Instructions {
							if j <= c.Instruction || box.Op != IRBox || len(box.Inputs) != 1 || box.Inputs[0] != load.Results[0] || len(box.Results) != 1 {
								continue
							}
							boxCount++
							for k, composite := range block.Instructions {
								if k <= j || composite.Op != IRComposite {
									continue
								}
								for ordinal, value := range composite.Inputs {
									if value != box.Results[0] {
										continue
									}
									index := map[string]int{"Stdin": 0, "Stdout": 1, "Stderr": 2}[c.Object.Name]
									if ordinal >= len(composite.CompositeKeys) || !reflect.DeepEqual(composite.CompositeKeys[ordinal], []int{index}) {
										t.Fatal("different actual source-nominated composite field ordinal")
									}
									compositeCount++
								}
							}
						}
					}
				}
				if frameCount != 1 || loadCount != 1 || boxCount != 1 || compositeCount != 1 {
					t.Fatalf("different initial load/box/composite evidence: %s %d %d %d %d", c.Object.Name, frameCount, loadCount, boxCount, compositeCount)
				}
				physical[c.Object.Name] = true
			}
			if row.carrier && len(physical) != 3 || !row.carrier && len(physical) != 0 {
				t.Fatal("different actual initial physical graph observation; absence is not final dormancy")
			}
		})
	}
}
