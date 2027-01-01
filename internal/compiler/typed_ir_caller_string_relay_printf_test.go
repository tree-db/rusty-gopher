package compiler

import (
	"bytes"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const rgCallerPrintfBothModule = "example.invalid/caller-printf-both"
const rgCallerPrintfBothSource = `package main
import "fmt"
func Carry(s string)string{return s}
func PrintBefore(xs []string,n uint64)string{
 fmt.Printf("before=%d\n",n)
 x:=xs[0]
 return Carry(x)
}
func PrintAfter(xs []string,n uint64)string{
 x:=xs[0]
 y:=Carry(x)
 fmt.Printf("after=%d\n",n)
 return y
}
func main(){
 xs:=[]string{"\xff\x00A"}
 y:=PrintBefore(xs,7)
 fmt.Printf("first=[%s]\n",y)
 z:=PrintAfter(xs,18446744073709551615)
 fmt.Printf("second=[%s]\n",z)
 fmt.Printf("alias=[%s]\n",xs[0])
}
`

func rgCallerPrintfBothInputs(t *testing.T) (string, map[string][]byte) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil || !filepath.IsAbs(root) {
		t.Fatal("actual canonical fixture root", err)
	}
	inputs := map[string][]byte{filepath.Join(root, "go.mod"): []byte("module " + rgCallerPrintfBothModule + "\n\ngo 1.26.0\n"), filepath.Join(root, "main.go"): []byte(rgCallerPrintfBothSource)}
	for path, b := range inputs {
		if err = os.WriteFile(path, b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root, inputs
}
func rgCallerPrintfBothPrepare(t *testing.T) (*IRProgram, *typedIRInterfacePlanner) {
	t.Helper()
	root, _ := rgCallerPrintfBothInputs(t)
	p, err := loadTypedIR(root, ".", "omit")
	if err != nil || p == nil || p.Entry == 0 || p.archiveSource != nil {
		t.Fatal("actual ordinary combined source", err)
	}
	q, stock, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || q == nil || stock == nil || !stock.matches(p, q) || q.processStreams != nil || verifyTypedIR(p) != nil || len(p.Compiler.files) != 0 {
		t.Fatal("actual finalized combined graph", err)
	}
	return p, q
}

// Each frame independently has both owners and opposite physical order.
func TestTypedIRCallerStringRelayDisjointScalarPrintfTransaction(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p, q := rgCallerPrintfBothPrepare(t)
	asset, err := typedIRFmtRuntimeAssets(p.Compiler)
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"PrintBefore", "PrintAfter"} {
		f := readableStraightActualFunction(t, p, name)
		e := rgCallerRelayEmitter(p, q, f, typedIRCallerStringRelayBoth)
		if !e.memoryUsesPlaces() {
			t.Fatal("not actual Place-backed combined frame", name)
		}
		plan := prepareTypedIRDirectUnsignedPrintfEmission(e, typedIRDirectUnsignedPrintfDirect, asset)
		if plan == nil {
			t.Fatal("missing actual formatter owner", name)
		}
		e.directUnsignedPrintf = plan
		fr, err := plan.prepareFrame(e, nil)
		r := prepareTypedIRCallerStringRelayEmission(e, nil)
		if err != nil || fr == nil || len(fr.sites) != 1 || r == nil || r.site.relay == nil || !r.disjointPrintf(fr) {
			t.Fatal("missing real disjoint checked source/IR contacts", name, err)
		}
		legacy := e
		legacy.directUnsignedPrintf = nil
		legacy.callerStringRelayStage = 0
		old, err := legacy.function(f)
		if err != nil {
			t.Fatal("actual legacy renderer", err)
		}
		// Independent exact unique old text only in this test. Production offsets
		// must come from actual recording, not from search.
		at := func(row string) int {
			t.Helper()
			if row == "" || strings.Count(old, row) != 1 {
				t.Fatal("nonunique actual old row", name, row)
			}
			return strings.Index(old, row)
		}
		for _, blk := range f.Blocks[1:] {
			for j, op := range blk.Instrs {
				x := e
				x.block = blk.ID
				x.instructionIndex = j
				pos := typedIRStaticCallablePosition{blk.ID, j}
				if pos != r.site.consumer && pos != r.site.producer && pos != r.site.relay.declarePos && pos != r.site.relay.storePos {
					continue
				}
				row, err := x.instruction(op)
				if err != nil {
					t.Fatal(err)
				}
				if err = r.record(x, op, at(row), row); err != nil {
					t.Fatal("actual old relay row", err)
				}
			}
		}
		s := fr.sites[0]
		if err = fr.recordPrelude(e, s.proof.pack.op.Results[0], at(s.prelude.old), s.prelude.old); err != nil {
			t.Fatal("actual formatter prelude", err)
		}
		for _, pair := range []struct {
			pos typedIRNumErrorTupleSite
			row *typedIRDirectUnsignedPrintfRow
		}{{s.proof.box, &s.box}, {s.proof.pack, &s.pack}, {s.proof.call, &s.call}} {
			x := e
			x.block = pair.pos.block
			x.instructionIndex = pair.pos.row
			actual, err := x.instruction(pair.pos.op)
			if err != nil || actual != pair.row.old {
				t.Fatal("actual exact old formatter row", err)
			}
			if err = fr.record(x, pair.pos.op, at(actual), actual); err != nil {
				t.Fatal(err)
			}
		}
		if name == "PrintBefore" && !(s.call.start < r.declare.start) || name == "PrintAfter" && !(r.call.end <= s.box.start) {
			t.Fatal("different actual opposite chronology", name)
		}
		prior := *s
		copied := *fr
		site := *s
		proof := *site.proof
		proof.place.Symbol = r.site.slot
		site.proof = &proof
		copied.sites = []*typedIRDirectUnsignedPrintfSite{&site}
		if r.disjointPrintf(&copied) {
			t.Fatal("copied common slot accepted", name)
		}
		if got, err := r.finishWithPrintf(e, &copied, old); err == nil || got != "" || len(plan.used) != 0 {
			t.Fatal("overlap source failure published", name, err)
		}
		site = *s
		site.box.start = r.store.start
		copied.sites = []*typedIRDirectUnsignedPrintfSite{&site}
		if got, err := r.finishWithPrintf(e, &copied, old); err == nil || got != "" || len(plan.used) != 0 {
			t.Fatal("overlap physical failure published", name, err)
		}
		if !reflect.DeepEqual(*s, prior) || fr.rendered != "" || fr.bodyStart != -1 || fr.path != "" {
			t.Fatal("original receipt changed on failure", name)
		}
		both, err := r.finishWithPrintf(e, fr, old)
		used := plan.used[f]
		if err != nil || used == nil || used == fr || len(used.sites) != 1 || used.sites[0] == s || used.rendered != both || !reflect.DeepEqual(*s, prior) || fr.rendered != "" || fr.bodyStart != -1 {
			t.Fatal("missing copied final receipt", name, err)
		}
		delta := func(start int) int {
			shift := 0
			for _, row := range []typedIRLastUseStringPhysicalRow{r.declare, r.store, r.load, r.call} {
				if row.end <= start {
					shift += len(row.new) - len(row.old)
				}
			}
			return shift
		}
		u := used.sites[0]
		for _, pair := range [][2]typedIRDirectUnsignedPrintfRow{{s.prelude, u.prelude}, {s.box, u.box}, {s.pack, u.pack}, {s.call, u.call}} {
			if pair[1].start != pair[0].start+delta(pair[0].start) {
				t.Fatal("incorrect exact rebased coordinate", name, pair[0].start, pair[1].start)
			}
		}
		if name == "PrintBefore" && delta(s.call.start) != 0 || name == "PrintAfter" && delta(s.call.start) == 0 {
			t.Fatal("missing opposite-direction offset discriminator", name)
		}
		inverse := both
		for _, pair := range [][2]string{{s.prelude.new, s.prelude.old}, {s.box.new, s.box.old}, {s.pack.new, s.pack.old}, {s.call.new, s.call.old}, {r.store.new, r.store.old}, {r.load.new, r.load.old}, {r.call.new, r.call.old}} {
			if pair[0] == pair[1] || strings.Count(inverse, pair[0]) != 1 {
				t.Fatal("different actual inverse row", name)
			}
			inverse = strings.Replace(inverse, pair[0], pair[1], 1)
		}
		if inverse != old || strings.Count(both, rgCallerRelayMarker) != 1 || strings.Count(both, "std::mem::take(&mut ") != 2 || strings.Count(both, "print_discard_unsigned_decimal(") != 1 || strings.Count(both, r.declare.old) != 1 {
			t.Fatal("combined body did not entirely invert", name)
		}
		x := e
		x.directUnsignedPrintf = prepareTypedIRDirectUnsignedPrintfEmission(x, typedIRDirectUnsignedPrintfDirect, asset)
		got, err := x.function(f)
		if err != nil || got != both {
			t.Fatal("different actual integrated ordinary frame", name, err)
		}
	}
	// Rejoin actual emitted map to the final doubly edited function bytes.
	emit := func(mapped bool) map[string][]byte {
		t.Helper()
		p, q := rgCallerPrintfBothPrepare(t)
		if mapped {
			c, err := newTypedIRRustSourceMapCapture(p, q.familyBindings)
			if err != nil {
				t.Fatal(err)
			}
			if err = emitTypedIR(p, q, c); err != nil {
				t.Fatal("combined mapped emission", err)
			}
		} else if err := emitTypedIR(p, q); err != nil {
			t.Fatal("combined plain emission", err)
		}
		return p.Compiler.files
	}
	plain, mapped := emit(false), emit(true)
	if len(mapped) != len(plain)+1 || len(mapped[typedIRRustSourceMapPath]) == 0 || plain[typedIRRustSourceMapPath] != nil {
		t.Fatal("different optional same-frame map")
	}
	for k, v := range plain {
		if !bytes.Equal(v, mapped[k]) {
			t.Fatal("actual mapped vs plain changed source", k)
		}
	}
	m, err := typedIRRustSourceMapDecode(mapped[typedIRRustSourceMapPath])
	if err != nil || m.Scope != "emitted" || len(m.Ownership.Files) != len(plain) {
		t.Fatal("actual combined source map", err)
	}
	seen := map[string]bool{}
	body := plain["src/go/main.rs"]
	for _, f := range m.Files {
		if f.Path != "src/go/main.rs" {
			continue
		}
		if f.SHA256 != typedIRManualDigest(body) {
			t.Fatal("different actual combined body digest")
		}
		for _, r := range f.Ranges {
			if r.GoFile != "main.go" || r.GoSHA256 != typedIRManualDigest([]byte(rgCallerPrintfBothSource)) || r.Ownership != typedIRRustDiagnosticGeneratedBody || r.Start < 0 || r.End > len(body) || r.Start >= r.End || r.GoStart < 0 || r.GoEnd > len(rgCallerPrintfBothSource) || r.GoStart >= r.GoEnd {
				t.Fatal("different actual same-frame source range", r)
			}
			for _, name := range []string{"PrintBefore", "PrintAfter"} {
				if strings.HasPrefix(rgCallerPrintfBothSource[r.GoStart:r.GoEnd], "func "+name+"(") {
					if seen[name] || !strings.Contains(r.DeclarationID, "#"+name) || bytes.Count(body[r.Start:r.End], []byte(rgCallerRelayMarker)) != 1 || bytes.Count(body[r.Start:r.End], []byte("std::mem::take(&mut ")) != 2 || bytes.Count(body[r.Start:r.End], []byte("print_discard_unsigned_decimal(")) != 1 {
						t.Fatal("different final joint source owner", name)
					}
					seen[name] = true
				}
			}
		}
	}
	if len(seen) != 2 {
		t.Fatal("missing two exact final composed source owners", seen)
	}

}
func TestTypedIRCallerStringRelayDisjointScalarPrintfLinkedParity(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	const a = "\xff\x00A"
	stdout := "before=7\nfirst=[" + a + "]\nafter=18446744073709551615\nsecond=[" + a + "]\nalias=[" + a + "]\n"
	stderr := ""
	typedIRNumericProductionParityCheckedFixtureMode(t, "", "", nil, 0, stdout, &stderr, true, func(t *testing.T) typedIRNumericParityArchiveFixture {
		root, inputs := rgCallerPrintfBothInputs(t)
		return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/main.rs", linkedRust: []string{"src/go/main.rs"}, verifyEmission: func(t *testing.T, out string) {
			body, err := os.ReadFile(filepath.Join(out, "src/go/main.rs"))
			if err != nil || bytes.Count(body, []byte(rgCallerRelayMarker)) != 2 || bytes.Count(body, []byte("std::mem::take(&mut ")) != 4 || bytes.Count(body, []byte("print_discard_unsigned_decimal(")) != 2 {
				t.Fatal("actual linked same-frame pair activation", err)
			}
			a, err := os.ReadFile(filepath.Join(out, "src/go_fmt_scalar.rs"))
			if err != nil || bytes.Count(a, []byte("pub(crate) fn print_discard_unsigned_decimal(")) != 1 {
				t.Fatal("actual direct helper demand", err)
			}
		}}
	})
}
