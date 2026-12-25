package compiler

// Neutral actual checked-source/IR qualification for the no-growth
// source theorem. This unit lowers ordinary Go with the actual generic
// graph/planner/verifier, never emits or runs an application, and does
// not create a fictional readonly resource, capsule or provider grant.
import (
	"encoding/json"
	"runtime"
	"strings"
	"testing"
)

// Exact original neutral source vectors from the independent checked-source
// donor. This test-only fixture is self-contained in the selected normal;
// the source-only helper and additional source test are not imported here.
const typedIRBoundedSpreadNeutralDirect = `package collector

func collect(src []byte, sizes []uint32, total uint64) ([]byte, bool) {
	dst := make([]byte, 0, int(total))
	for i := 0; i < len(sizes); i++ {
		n := sizes[i]
		remaining := total - uint64(len(dst))
		want := uint64(5)
		if remaining < want {
			want = remaining
		}
		if uint64(n) != want {
			return nil, false
		}
		dst = append(dst, src[2:2+int(n)]...)
	}
	return dst, true
}
`

const typedIRBoundedSpreadNeutralField = `package collector

type extent struct {
	label uint32
	total uint64
}

func collect(src []byte, sizes []uint32, bound extent) ([]byte, bool) {
	dst := make([]byte, 0, int(bound.total))
	for i := 0; i < len(sizes); i++ {
		n := sizes[i]
		remaining := bound.total - uint64(len(dst))
		want := uint64(5)
		if remaining < want {
			want = remaining
		}
		if uint64(n) != want {
			return nil, false
		}
		dst = append(dst, src[2:2+int(n)]...)
	}
	return dst, true
}
`

// Reuse the independent B actual source vectors, then give the
// ordinary checked command a real local caller. No source theorem
// is tested from a fabricated IR block or mock Go binding.
func typedIRBoundedSpreadNeutralCommand(t *testing.T, source string, field bool) string {
	t.Helper()
	if !strings.HasPrefix(source, "package collector\n") {
		t.Fatal("different neutral original checked package source")
	}
	source = strings.Replace(source, "package collector\n", "package main\n", 1)
	arg := "uint64(5)"
	if field {
		arg = "extent{label: 4, total: 5}"
	}
	return source + "\nfunc main() {\n" +
		"\tdst, ok := collect([]byte{0,1,2,3,4,5,6}, []uint32{5}, " + arg + ")\n" +
		"\tprintln(len(dst), ok)\n}\n"
}

func typedIRBoundedSpreadActualNeutralIR(t *testing.T, source string, field bool) (*IRProgram, *typedIRInstanceBindings, *typedIRInterfacePlanner) {
	t.Helper()
	p := diagnosticCheckedCommand(t, typedIRBoundedSpreadNeutralCommand(t, source, field))
	// Same real dependency-free profile and actual graph path as the
	// protected ordinary Rust source-map compiler unit. No stock import
	// or synthetic source package is introduced.
	p.StockProfile = &typedIRStockProfile{
		GoRoot: runtime.GOROOT(), GoVersion: runtime.Version(),
		GoOS: runtime.GOOS, GoArch: runtime.GOARCH, GoFlags: "",
	}
	b, err := prepareTypedIRReachableFunctions(p)
	if err != nil {
		t.Fatal(err)
	}
	if err = lowerTypedIRInstances(p, b); err != nil {
		t.Fatal(err)
	}
	inventory, err := collectTypedIRInterfaceInventory(p, b)
	if err != nil {
		t.Fatal(err)
	}
	roots, err := inventory.localRoots()
	if err != nil || len(roots) != 0 {
		t.Fatalf("unexpected neutral local interface roots: %v %v", roots, err)
	}
	q, err := inventory.finish()
	if err != nil {
		t.Fatal(err)
	}
	if _, err = prepareTypedIRStock(q, b); err != nil {
		t.Fatal(err)
	}
	roots, err = q.dynamicMethodRoots()
	if err != nil || len(roots) != 0 {
		t.Fatalf("unexpected neutral dynamic interface roots: %v %v", roots, err)
	}
	if err = b.Graph.AddRoots(roots); err != nil {
		t.Fatal(err)
	}
	if err = b.AddConcreteBodies(); err != nil {
		t.Fatal(err)
	}
	if err = q.bindDynamicMethods(b); err != nil {
		t.Fatal(err)
	}
	if err = verifyTypedIR(p); err != nil {
		t.Fatal(err)
	}
	if q.inventoryPending || q.program != p ||
		q.familyBindings != b || b.Program != p || b.Graph.expanded != len(b.Graph.instances) {
		t.Fatal("different actual completed ordinary neutral checked graph")
	}
	return p, b, q
}

func typedIRBoundedSpreadOnlyNeutralSite(t *testing.T, p *IRProgram, b *typedIRInstanceBindings, q *typedIRInterfacePlanner) (*typedIRBoundedSpreadAppendProof, *typedIRBoundedSpreadAppendSite) {
	t.Helper()
	proof, err := prepareTypedIRBoundedSpreadAppend(p, b, q)
	if err != nil || proof == nil {
		t.Fatalf("actual neutral checked bounded spread IR proof refused: %v", err)
	}
	if len(proof.sites) != 1 || proof.program != p || proof.bindings != b || proof.planner != q {
		t.Fatal("different actual neutral bounded append proof roster")
	}
	var site *typedIRBoundedSpreadAppendSite
	for key, actual := range proof.sites {
		site = actual
		if site == nil || site.function == nil || site.function.Decl == nil ||
			site.function.Decl.Name.Name != "collect" || site.function.Symbol != key.symbol ||
			site.block != key.block || site.index != key.index ||
			site.actual != &site.function.Blocks[key.block].Instrs[key.index] ||
			site.actual.Op != IRAppend || !site.actual.Spread ||
			len(site.actual.Inputs) != 2 || len(site.actual.Results) != 1 ||
			site.destination != site.actual.Inputs[0] || site.suffix != site.actual.Inputs[1] ||
			site.result != site.actual.Results[0] || site.destinationSymbol == 0 {
			t.Fatal("different actual ordinary lowered bounded append instruction")
		}
		if again, ok := proof.site(site.function, site.block, site.index); !ok || again != site {
			t.Fatal("missing actual same-current-site proof")
		}
	}
	if err = proof.revalidate(); err != nil {
		t.Fatal(err)
	}
	return proof, site
}

func TestTypedIRNeutralBoundedSpreadAppendActualIR(t *testing.T) {
	for _, tc := range []struct {
		name, source string
		field bool
		ordinal int
	}{
		{"direct-capacity", typedIRBoundedSpreadNeutralDirect, false, -1},
		{"immediate-value-field-capacity", typedIRBoundedSpreadNeutralField, true, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, b, q := typedIRBoundedSpreadActualNeutralIR(t, tc.source, tc.field)
			proof, site := typedIRBoundedSpreadOnlyNeutralSite(t, p, b, q)
			if site.source == nil || site.source.capacity.ordinal != tc.ordinal {
				t.Fatal("different actual original direct/field capacity proof")
			}
			value, err := proof.receipt()
			if err != nil {
				t.Fatal(err)
			}
			raw, err := json.Marshal(value)
			if err != nil {
				t.Fatal(err)
			}
			var receipt struct {
				Schema string `json:"schema"`
				NoGrowthOnly bool `json:"no_growth_only"`
				Sites []typedIRBoundedSpreadAppendReceiptRow `json:"sites"`
			}
			if err = json.Unmarshal(raw, &receipt); err != nil {
				t.Fatal(err)
			}
			if receipt.Schema != "go2rust-bounded-spread-append/receipt-v1" ||
				!receipt.NoGrowthOnly || len(receipt.Sites) != 1 {
				t.Fatal("different actual emitted-source theorem receipt schema")
			}
			row := receipt.Sites[0]
			span := row.Append.Span
			if row.Function != site.function.Symbol || row.Instance != site.function.Instance ||
				row.Block != site.block || row.Instruction != site.index ||
				row.Destination != site.destination || row.Suffix != site.suffix || row.Result != site.result ||
				row.DestinationSymbol != site.destinationSymbol || row.CapacityFieldOrdinal != tc.ordinal ||
				!row.CopyOutNoGrowth || span != site.actual.Span || span.File == 0 ||
				int(span.File) >= len(p.Files) || span.Start < 0 ||
				span.End <= span.Start || span.End > len(p.Files[span.File].Source) {
				t.Fatal("different actual original bounded append receipt identity")
			}
			file := p.Files[span.File]
			if row.GoFile != file.Path || row.GoSHA256 != typedIRManualDigest(file.Source) ||
				row.Append.SHA256 != typedIRManualDigest(file.Source[span.Start:span.End]) ||
				string(file.Source[span.Start:span.End]) != "append(dst, src[2:2+int(n)]...)" {
				t.Fatal("different original neutral bounded append captured source bytes")
			}
		})
	}
}

func TestTypedIRNeutralBoundedSpreadAppendRejectsActualWeakGuard(t *testing.T) {
	// Valid ordinary Go, fully lowered by the same genuine compiler.
	// This weaker count check allows growth and cannot earn the
	// explicit no-growth receipt merely because it is source-valid.
	source := strings.Replace(typedIRBoundedSpreadNeutralDirect,
		"if uint64(n) != want", "if uint64(n) < want", 1)
	if source == typedIRBoundedSpreadNeutralDirect {
		t.Fatal("missing neutral checked source guard")
	}
	p, b, q := typedIRBoundedSpreadActualNeutralIR(t, source, false)
	if proof, err := prepareTypedIRBoundedSpreadAppend(p, b, q); err == nil || proof != nil {
		t.Fatal("actual ordinary weak guard incorrectly received no-growth proof")
	}
}

func TestTypedIRNeutralBoundedSpreadAppendRejectsDifferentActualSiteAndGuard(t *testing.T) {
	// Both negatives start with fresh real checked lowered Go, not
	// mock IR; mutate only its disposable actual instruction/CFG
	// after a successful proof to check custody/revalidation. No
	// modified IR is ever emitted or run.
	t.Run("different-actual-sampled-suffix", func(t *testing.T) {
		p, b, q := typedIRBoundedSpreadActualNeutralIR(t, typedIRBoundedSpreadNeutralDirect, false)
		proof, site := typedIRBoundedSpreadOnlyNeutralSite(t, p, b, q)
		site.actual.Inputs[1] = site.destination
		if _, ok := proof.site(site.function, site.block, site.index); ok {
			t.Fatal("stale checked source receipt bound different actual suffix")
		}
		if err := proof.revalidate(); err == nil {
			t.Fatal("stale checked source receipt revalidated different actual suffix")
		}
		if next, err := prepareTypedIRBoundedSpreadAppend(p, b, q); err == nil || next != nil {
			t.Fatal("different actual suffix admitted without its original source")
		}
	})
	t.Run("different-actual-reject-branch", func(t *testing.T) {
		p, b, q := typedIRBoundedSpreadActualNeutralIR(t, typedIRBoundedSpreadNeutralField, true)
		proof, site := typedIRBoundedSpreadOnlyNeutralSite(t, p, b, q)
		id := site.guardBranch.block
		if id == 0 || int(id) >= len(site.function.Blocks) {
			t.Fatal("missing exact actual rejecting guard CFG location")
		}
		term := &site.function.Blocks[id].Term
		if term.Kind != IRBranch || len(term.Targets) != 2 || term.Targets[0] == term.Targets[1] {
			t.Fatal("different exact actual rejecting guard branch")
		}
		term.Targets[0], term.Targets[1] = term.Targets[1], term.Targets[0]
		if err := proof.revalidate(); err == nil {
			t.Fatal("checked source receipt revalidated different actual guard CFG")
		}
		if next, err := prepareTypedIRBoundedSpreadAppend(p, b, q); err == nil || next != nil {
			t.Fatal("different actual guard branch admitted without the source rejection path")
		}
	})
}
