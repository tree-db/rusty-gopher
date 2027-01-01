package compiler

import (
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// This is a source/physical geometry test only. The actual ordinary
// translator must still refuse the inherited stream before stock
// preparation; the privately observed geometry does not make it emit.
func typedIRInheritedCarrierTestGraph(t *testing.T, root string, archive bool) (*IRProgram, *typedIRInstanceBindings, *typedIRDiagnosticPreInventoryProcessReport) {
	t.Helper()
	// loadTypedIRWithOrdinaryArchiveIntent is the source-only loader.
	// Reproduce the actual ordinary graph preparation, initial lowering
	// and first inventory call explicitly; do not fabricate a graph or
	// expect the source-only loader to reach the ordinary interface gate.
	privateOut, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	tx, err := prepareTypedIRDiagnostics(root, filepath.Join(privateOut, "generated"), typedIRDiagnosticOptions{
		Path: filepath.Join(privateOut, "report.json"), Scope: "selected", StartupObligations: true,
	})
	if err != nil || tx == nil {
		t.Fatalf("different actual ordinary diagnostic transaction: %v", err)
	}
	p, err := loadTypedIRWithOrdinaryArchiveIntent(root, ".", "omit", "", "", "", false, nil, "", "", archive, tx)
	if err != nil || p == nil || p.Entry == 0 || (p.archiveSource != nil) != archive {
		t.Fatalf("different actual ordinary checked source root: %v", err)
	}
	tx.program = p
	tx.manualReady = true
	tx.stage = "graph"
	b, err := prepareTypedIRReachableFunctions(p)
	if err != nil || b == nil || b.Program != p || b.Graph == nil || b.Graph.expanded != len(b.Graph.instances) {
		t.Fatalf("different actual ordinary concrete graph: %v", err)
	}
	tx.graphReady(b)
	tx.stage = "lower"
	if err = lowerTypedIRInstances(p, b); err != nil {
		t.Fatal(err)
	}
	tx.stage = "interface"
	inventory, err := collectTypedIRInterfaceInventory(p, b)
	// This is the exact production opt-in observation hook on the
	// same actual refusal; it cannot modify or retry the transaction.
	tx.observeStartupPreInventoryResult(b, err)
	want := "ordinary inherited stream cannot escape its direct discarded fmt.Fprintf source use"
	if archive {
		want = typedIRDiagnosticPreInventoryProcessGate
	}
	if err == nil || err.Error() != want || inventory != nil || tx.stage != "interface" || tx.program != p || tx.bindings != b || !tx.graphCurrent {
		t.Fatalf("different actual preinventory ordinary refusal: %v", err)
	}
	// This in-memory observation has not invoked the ordinary publication
	// or diagnostic report writers. Both actual destinations stay absent.
	for _, path := range []string{tx.out, tx.opts.Path} {
		if _, e := os.Lstat(path); !os.IsNotExist(e) {
			t.Fatal("unexpected diagnostic/body emission")
		}
	}
	var initial *typedIRDiagnosticPreInventoryProcessReport
	if tx.startup != nil {
		initial = tx.startup.preInventory
	}
	return tx.program, tx.bindings, initial
}
func typedIRInheritedCarrierLocalFixture(t *testing.T, body string) string {
	t.Helper()
	typedIRMathPureTestProfile(t)
	for k, v := range map[string]string{"CGO_ENABLED": "0", "GODEBUG": "", "GOFIPS140": "off", "GOCACHEPROG": "", "GOPROXY": "off", "GONOPROXY": "none", "GOSUMDB": "off", "GOVCS": "*:off", "GOTELEMETRY": "off"} {
		t.Setenv(k, v)
	}
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	for k, v := range map[string]string{"go.mod": "module example.invalid/carrier-source-check\n\ngo 1.26.3\n", "main.go": body} {
		if err = os.WriteFile(filepath.Join(root, k), []byte(v), 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

const typedIRInheritedCarrierLocalSource = `package main
import ("io"; proc "os"; "fmt")
type relay struct { sink io.Writer; feed io.Reader; fault io.Writer }
func useReader(v io.Reader) { _=v }
func useWriter(v io.Writer) { _=v }
func (r *relay) run(v int) int {
 useReader(r.feed)
 useWriter(r.sink)
 func(){useWriter(r.fault)}()
 return v+1
}
func main(){fmt.Println((&relay{feed:proc.Stdin,fault:proc.Stderr,sink:proc.Stdout}).run(7))}
`
const typedIRInheritedCarrierArchiveSource = `package main
import ("io"; process "os"; "fmt"; "example.test/middle")
type endpoint struct { receive io.Reader; warnings io.Writer; send io.Writer }
func readPort(v io.Reader) { _=v }
func writePort(v io.Writer) { _=v }
func (p *endpoint) accept(n int) int {
 readPort(p.receive)
 func(){writePort(p.send)}()
 writePort(p.warnings)
 return n+middle.Value()
}
func main(){fmt.Println((&endpoint{send:process.Stdout,receive:process.Stdin,warnings:process.Stderr}).accept(9))}
`

func TestTypedIRInheritedCarrierGeometrySourceAndPhysicalInverse(t *testing.T) {
	for _, row := range []struct {
		name, source string
		archive      bool
	}{
		{"local-reordered-private-fields", typedIRInheritedCarrierLocalSource, false},
		{"locked-archive-distinct-private-fields", typedIRInheritedCarrierArchiveSource, true},
	} {
		t.Run(row.name, func(t *testing.T) {
			var root string
			if row.archive {
				typedIRErrorsJoinRequireOrdinaryProfile(t, false)
				archiveTestProfile(t)
				root = archiveTestMakeFixture(t, archiveTestVariation{base: archiveVersionBaseValue, middle: archiveVersionMiddleValue, main: row.source})
			} else {
				root = typedIRInheritedCarrierLocalFixture(t, row.source)
			}
			p, b, observed := typedIRInheritedCarrierTestGraph(t, root, row.archive)
			r, err := typedIRInheritedCarrierGeometry(p, b)
			if err != nil || r == nil {
				t.Fatalf("different actual checked retained carrier geometry: %v", err)
			}
			if r.program != p || r.bindings != b || (r.archive != nil) != row.archive || len(r.roles) != 3 || len(r.uses) != 3 || len(r.captures) != 1 ||
				r.caller.Symbol != p.Entry || r.target.Receiver != r.receiverSymbol || r.receiverSymbol == 0 || r.captures[0].closure == nil ||
				!r.captures[0].closure.Captures[r.captures[0].ordinal].SharedCell {
				t.Fatal("different actual source/frame/receiver/capture cohort")
			}
			if err = r.revalidate(); err != nil {
				t.Fatal(err)
			}
			// The old ordinary refusal and underlying initial DTO remain
			// independently owned; only the actual archive refusal attaches
			// the new optional geometry, not the default/local path.
			if row.archive {
				if observed == nil || !observed.Complete || observed.CarrierGeometry == nil {
					t.Fatal("missing actual opted-in initial carrier geometry")
				}
				d := observed.CarrierGeometry
				if !d.Complete || d.Failure != "" || d.ProviderAuthority || d.DynamicFixedPoint || d.StockPrepared ||
					d.StartupActionsPrepared || d.EmissionAuthority || d.Entry != p.Entry || d.Target != r.target.Symbol ||
					d.Receiver != r.receiverSymbol || len(d.Roles) != 3 || len(d.Uses) != 3 || len(d.Captures) != 1 ||
					!reflect.DeepEqual(d, captureTypedIRDiagnosticInheritedCarrierGeometry(p, b)) {
					t.Fatalf("different actual detached initial carrier geometry: %+v", d)
				}
			} else if observed != nil {
				t.Fatal("new geometry observed outside the exact archive refusal")
			}
			opposite, first := -1, -1
			// Select the two actual writer fields by their checked role, not spelling.
			var writers []*types.Var
			for _, role := range r.roles {
				if role.role != borrowedProcessStdin {
					writers = append(writers, role.field)
				}
			}
			if len(writers) != 2 {
				t.Fatal("missing actual two writer fields")
			}
			for j, u := range r.uses {
				if r.source.Info.Uses[u.source.Sel] == writers[0] {
					first = j
				} else if r.source.Info.Uses[u.source.Sel] == writers[1] {
					opposite = j
				}
			}
			if first < 0 || opposite < 0 || first == opposite {
				t.Fatal("missing two independently sampled writers")
			}
			u, v := r.uses[first], r.uses[opposite]
			// Copied checked same-type source field object: lexical original field
			// and physical selection remain the other ordinal.
			prior := r.source.Info.Uses[u.source.Sel]
			r.source.Info.Uses[u.source.Sel] = r.source.Info.Uses[v.source.Sel]
			if r.revalidate() == nil {
				t.Fatal("accepted copied same-type source field binding")
			}
			r.source.Info.Uses[u.source.Sel] = prior
			if err = r.revalidate(); err != nil {
				t.Fatal(err)
			}
			old := append([]int(nil), u.frame.Places[u.fieldPlace].Field...)
			u.frame.Places[u.fieldPlace].Field = []int{v.ordinal}
			if r.revalidate() == nil {
				t.Fatal("accepted copied same-type physical field ordinal")
			}
			u.frame.Places[u.fieldPlace].Field = old
			if err = r.revalidate(); err != nil {
				t.Fatal(err)
			}
			// Corrupt the sampled receiver MethodRef independent of source locator.
			i := &r.caller.Blocks[r.formation.block].Instrs[r.formation.index]
			oldInput := append([]IRValueID(nil), i.Inputs...)
			i.Inputs = []IRValueID{r.roles[0].root}
			if r.revalidate() == nil {
				t.Fatal("accepted different actual pointer receiver sample")
			}
			i.Inputs = oldInput
			if err = r.revalidate(); err != nil {
				t.Fatal(err)
			}
			// Corrupt the shared capture layout independent of source use pointer.
			cap := r.captures[0]
			oldCapture := append([]IRSymbolID(nil), cap.frame.Captures...)
			cap.frame.Captures[cap.ordinal] = 0
			if r.revalidate() == nil {
				t.Fatal("accepted different physical captured receiver cell")
			}
			cap.frame.Captures = oldCapture
			restored, err := typedIRInheritedCarrierGeometry(p, b)
			if err != nil || !reflect.DeepEqual(r, restored) {
				t.Fatalf("different restored exact geometry: %v", err)
			}
		})
	}
}

func TestTypedIRInheritedCarrierGeometrySourceRefusals(t *testing.T) {
	for _, row := range []struct{ name, old, new string }{
		{"receiver-assignment-alias", "useReader(r.feed)", "alias:=r; useReader(alias.feed)"},
		{"writer-field-store", "useWriter(r.sink)", "r.sink=r.fault; useWriter(r.sink)"},
		{"nonconsumer-field-retention", "useWriter(r.sink)", "x:=r.sink; useWriter(x)"},
		{"second-private-construction", "fmt.Println((&relay{feed:proc.Stdin,fault:proc.Stderr,sink:proc.Stdout}).run(7))", "fmt.Println((&relay{feed:proc.Stdin,fault:proc.Stderr,sink:proc.Stdout}).run(7));fmt.Println((&relay{feed:proc.Stdin,fault:proc.Stderr,sink:proc.Stdout}).run(8))"},
	} {
		t.Run(row.name, func(t *testing.T) {
			if strings.Count(typedIRInheritedCarrierLocalSource, row.old) != 1 {
				t.Fatal("different exact authored neutral control")
			}
			root := typedIRInheritedCarrierLocalFixture(t, strings.Replace(typedIRInheritedCarrierLocalSource, row.old, row.new, 1))
			p, b, _ := typedIRInheritedCarrierTestGraph(t, root, false)
			if r, err := typedIRInheritedCarrierGeometry(p, b); err == nil || r != nil {
				t.Fatal("accepted adjacent source-retention/alias shape")
			}
		})
	}
}
