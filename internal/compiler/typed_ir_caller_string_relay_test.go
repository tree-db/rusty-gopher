package compiler

import (
	"bytes"
	"encoding/json"
	"go/types"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// Source-distinct authored controls. The real original Hexdec caller
// remains a separate causal product gate; these neutral controls do
// not substitute for that source or for the shared native provider.
const rgCallerRelayModule = "example.invalid/caller-string-relay"
const rgCallerRelayLibrary = `package sample
func Carry(raw string)string{return raw}
func Both(xs []string)string{
 {x:=xs[1];_ = x}
 x:=xs[0]
 return Carry(x)
}
func Keep(xs []string)string{
 x:=xs[0]
 y:=Carry(x)
 return y+x
}
func Nested(xs []string)string{
 x:=xs[0]
 if len(Carry(x))>0{return x}
 return ""
}
func Loop(xs []string)string{
 x:=xs[0]
 for i:=0;i<1;i++{x=Carry(x)}
 return x
}
func Multi(xs []string)string{
 x:=xs[0]
 a:=Carry(x)
 y:=xs[1]
 b:=Carry(y)
 return a+b
}
`
const rgCallerRelayMain = `package main
import("fmt";"example.invalid/caller-string-relay/sample")
func Cross(xs []string)string{
 x:=xs[0]
 return sample.Carry(x)
}
func main(){
 xs:=[]string{"\xff\x00A","B"}
 fmt.Printf("both=[%s]\n",sample.Both(xs))
 fmt.Printf("keep=[%s]\n",sample.Keep(xs))
 fmt.Printf("nested=[%s]\n",sample.Nested(xs))
 fmt.Printf("loop=[%s]\n",sample.Loop(xs))
 fmt.Printf("multi=[%s]\n",sample.Multi(xs))
 fmt.Printf("cross=[%s]\n",Cross(xs))
 empty:=[]string{"","tail"}
 fmt.Printf("empty=[%s]\n",sample.Both(empty))
 fmt.Printf("alias=[%s|%s]\n",xs[0],xs[1])
}
`
const rgCallerRelayMarker = "// Private caller relay: no escaped local string storage.\n\n"

func rgCallerRelayInputs(t *testing.T) (string, map[string][]byte, map[string]string) {
	t.Helper()
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil || !filepath.IsAbs(root) {
		t.Fatal("actual canonical caller relay fixture root", err)
	}
	files := map[string]string{"main.go": rgCallerRelayMain, "sample/relay.go": rgCallerRelayLibrary}
	inputs := map[string][]byte{filepath.Join(root, "go.mod"): []byte("module " + rgCallerRelayModule + "\n\ngo 1.26.0\n")}
	for name, source := range files {
		path := filepath.Join(root, filepath.FromSlash(name))
		if err = os.MkdirAll(filepath.Dir(path), 0700); err != nil {
			t.Fatal(err)
		}
		inputs[path] = []byte(source)
	}
	for path, raw := range inputs {
		if err = os.WriteFile(path, raw, 0600); err != nil {
			t.Fatal(err)
		}
	}
	return root, inputs, files
}
func rgCallerRelayPrepare(t *testing.T) (*IRProgram, *typedIRInterfacePlanner) {
	t.Helper()
	root, _, _ := rgCallerRelayInputs(t)
	p, err := loadTypedIR(root, ".", "omit")
	if err != nil || p == nil || p.Entry == 0 || p.archiveSource != nil {
		t.Fatal("actual current ordinary caller source", err)
	}
	q, stock, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || q == nil || stock == nil || !stock.matches(p, q) || verifyTypedIR(p) != nil || q.processStreams != nil || len(p.Compiler.files) != 0 {
		t.Fatal("actual ordinary finalized caller relay graph", err)
	}
	return p, q
}
func rgCallerRelayEmitter(p *IRProgram, q *typedIRInterfacePlanner, f *IRFunction, stage typedIRCallerStringRelayStage) irRustEmitter {
	e := irRustEmitter{p: p, interfaces: q, fn: f, callerStringRelayStage: stage}
	e.plainScalarEnabled = typedIRPlainScalarCommand(e)
	e.plainScalarSlots = prepareTypedIRPlainScalarSlots(e)
	e.plainByteHeaderSlots = prepareTypedIRPlainByteHeaderSlots(e)
	return e
}

type rgCallerRelayAt struct {
	e  irRustEmitter
	op *IRInstr
}

func rgCallerRelayContacts(t *testing.T, p *IRProgram, e irRustEmitter) []rgCallerRelayAt {
	t.Helper()
	var result []rgCallerRelayAt
	for bi := range e.fn.Blocks[1:] {
		b := &e.fn.Blocks[bi+1]
		for j := range b.Instrs {
			i := &b.Instrs[j]
			if i.Op != IRCall || i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) {
				continue
			}
			callee := p.Function(i.Symbol)
			if callee == nil || callee.Decl == nil || callee.Decl.Name.Name != "Carry" {
				continue
			}
			x := e
			x.block = b.ID
			x.instructionIndex = j
			result = append(result, rgCallerRelayAt{x, i})
		}
	}
	if len(result) == 0 {
		t.Fatal("missing actual local string consumer contact")
	}
	return result
}
func TestTypedIRCallerStringRelayExactSourceAndPhysicalRows(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p, q := rgCallerRelayPrepare(t)
	f := readableStraightActualFunction(t, p, "Both")
	e := rgCallerRelayEmitter(p, q, f, typedIRCallerStringRelayBoth)
	at := rgCallerRelayContacts(t, p, e)
	if len(at) != 1 || !e.memoryUsesPlaces() {
		t.Fatal("actual single Place-backed relay contact")
	}
	a := typedIRCallerStringRelayProof(at[0].e, *at[0].op)
	if a == nil || a.relay == nil || a.callee == nil || a.callee.Decl.Name.Name != "Carry" || a.src.Info.Uses[a.argument] != a.object ||
		a.place.Symbol != a.slot || a.load.Results[0] != a.value || a.relay.store.Inputs[0] != a.relay.value || a.relay.sample.Results[0] != a.relay.value ||
		a.relay.declare.Symbol != a.slot || a.relay.storePlace.Symbol != a.slot || a.relay.declarePos.index+1 != a.relay.storePos.index ||
		a.relay.storePos.index+1 != a.producer.index || a.producer.index+1 != a.consumer.index {
		t.Fatal("different actual source and ordered physical caller relay")
	}
	check := func() {
		t.Helper()
		now := typedIRCallerStringRelayProof(at[0].e, *at[0].op)
		if now == nil || !reflect.DeepEqual(now, a) || verifyTypedIR(p) != nil || len(p.Compiler.files) != 0 {
			t.Fatal("original caller graph did not restore")
		}
	}
	var other *types.Var
	var alt IRSymbolID
	for obj, id := range q.familyBindings.locals[f.Instance] {
		v, ok := obj.(*types.Var)
		if ok && v != a.object && v.Name() == a.object.Name() && v.Type() == types.Typ[types.String] {
			if other != nil {
				t.Fatal("different two lexical strings")
			}
			other, alt = v, id
		}
	}
	if other == nil || alt == 0 || alt == a.slot {
		t.Fatal("actual same-named non-enclosing lexical control")
	}
	pl := &f.Places[a.place.ID]
	old := pl.Symbol
	pl.Symbol = alt
	ordinary := verifyTypedIR(p)
	refused := typedIRCallerStringRelayProof(at[0].e, *at[0].op)
	pl.Symbol = old
	if ordinary != nil || refused != nil {
		t.Fatal("same-typed physical retarget accepted", ordinary)
	}
	check()
	a.src.Info.Uses[a.argument] = other
	pl.Symbol = alt
	ordinary = verifyTypedIR(p)
	refused = typedIRCallerStringRelayProof(at[0].e, *at[0].op)
	pl.Symbol = old
	a.src.Info.Uses[a.argument] = a.object
	if ordinary != nil || refused != nil {
		t.Fatal("copied same-named lexical and physical slot accepted", ordinary)
	}
	check()
	// B independently owns the transient Store/Load relay. A's sole
	// sampled consumer remains a valid source/physical observation if
	// the copied store targets a different same-typed local.
	storeSlot := &f.Places[a.relay.storePlace.ID]
	savedStore := storeSlot.Symbol
	storeSlot.Symbol = alt
	ordinary = verifyTypedIR(p)
	onlyA := typedIRCallerStringRelayProof(at[0].e, *at[0].op)
	storeSlot.Symbol = savedStore
	if ordinary != nil || onlyA == nil || onlyA.relay != nil {
		t.Fatal("copied store retarget must refuse only B", ordinary)
	}
	check()
	savedDefinition := a.src.Info.Defs[a.relay.definition]
	a.src.Info.Defs[a.relay.definition] = other
	ordinary = verifyTypedIR(p)
	onlyA = typedIRCallerStringRelayProof(at[0].e, *at[0].op)
	a.src.Info.Defs[a.relay.definition] = savedDefinition
	if ordinary != nil || onlyA == nil || onlyA.relay != nil {
		t.Fatal("copied same-type source declaration must refuse only B", ordinary)
	}
	check()
	// Only whole exact emitted rows may enter the reversible splice.
	plan := prepareTypedIRCallerStringRelayEmission(e, nil)
	if plan == nil || plan.site.relay == nil {
		t.Fatal("actual private two-stage receipt")
	}
	var raw strings.Builder
	for _, block := range f.Blocks[1:] {
		for j, i := range block.Instrs {
			x := e
			x.block = block.ID
			x.instructionIndex = j
			row, err := x.instruction(i)
			if err != nil {
				t.Fatal("actual old renderer", err)
			}
			pos := typedIRStaticCallablePosition{block.ID, j}
			if pos == a.relay.storePos {
				if err = plan.record(x, i, raw.Len(), row+"\n"); err == nil || plan.store.start != -1 {
					t.Fatal("copied physical store row accepted or partially committed")
				}
			}
			if pos == a.consumer {
				if err = plan.record(x, i, raw.Len(), strings.TrimSuffix(row, "\n")); err == nil || plan.call.start != -1 {
					t.Fatal("copied physical call row accepted or partially committed")
				}
			}
			if err = plan.record(x, i, raw.Len(), row); err != nil {
				t.Fatal("actual old emitted caller row", j, err)
			}
			raw.WriteString(row)
		}
	}
	rewritten, err := plan.finish(e, raw.String())
	if err != nil || strings.Count(rewritten, "std::mem::take(&mut ") != 2 || strings.Count(rewritten, rgCallerRelayMarker) != 1 {
		t.Fatal("actual two-stage exact physical splice", err)
	}
	legacy := e
	legacy.callerStringRelayStage = 0
	oldBody, err := legacy.function(f)
	if err != nil {
		t.Fatal(err)
	}
	callOnly := e
	callOnly.callerStringRelayStage = typedIRCallerStringRelayCall
	callBody, err := callOnly.function(f)
	if err != nil {
		t.Fatal(err)
	}
	bothBody, err := e.function(f)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Count(oldBody, "std::mem::take(&mut ") != 0 || strings.Count(callBody, "std::mem::take(&mut ") != 1 ||
		strings.Count(callBody, rgCallerRelayMarker) != 0 || strings.Count(bothBody, "std::mem::take(&mut ") != 2 ||
		strings.Count(bothBody, rgCallerRelayMarker) != 1 || strings.Count(bothBody, plan.declare.old) != 1 {
		t.Fatal("actual independent A/B emission, including retained local reset")
	}
	inverse := func(body string, rows ...typedIRLastUseStringPhysicalRow) string {
		t.Helper()
		for _, r := range rows {
			if r.old == r.new || strings.Count(body, r.new) != 1 {
				t.Fatal("different exact inverse row")
			}
			body = strings.Replace(body, r.new, r.old, 1)
		}
		return body
	}
	if inverse(callBody, plan.call) != oldBody || inverse(bothBody, plan.call, plan.load, plan.store) != oldBody || len(p.Compiler.files) != 0 {
		t.Fatal("different complete original function inverse")
	}
}
func TestTypedIRCallerStringRelayIndependentFallbacks(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p, q := rgCallerRelayPrepare(t)
	for _, name := range []string{"Keep", "Nested", "Loop", "Multi", "Cross"} {
		f := readableStraightActualFunction(t, p, name)
		e := rgCallerRelayEmitter(p, q, f, typedIRCallerStringRelayBoth)
		at := rgCallerRelayContacts(t, p, e)
		plan := prepareTypedIRCallerStringRelayEmission(e, nil)
		switch name {
		case "Keep":
			a := typedIRCallerStringRelayProof(at[0].e, *at[0].op)
			if len(at) != 1 || a == nil || a.relay != nil || plan == nil || plan.site.relay != nil {
				t.Fatal("actual later lexical read must preserve old Place and allow independent A")
			}
		case "Cross":
			a := typedIRCallerStringRelayProof(at[0].e, *at[0].op)
			if len(at) != 1 || a == nil || a.relay == nil || plan == nil || a.src == a.target.Package {
				t.Fatal("actual independently selected same-module qualified local function")
			}
		case "Nested", "Loop":
			if len(at) != 1 || typedIRCallerStringRelayProof(at[0].e, *at[0].op) != nil || plan != nil {
				t.Fatal("unexpected nested or loop source grant", name)
			}
		case "Multi":
			if len(at) != 2 || plan != nil {
				t.Fatal("multiple physical candidates must not get one-frame arbitrary choice")
			}
			for _, site := range at {
				if typedIRCallerStringRelayProof(site.e, *site.op) == nil {
					t.Fatal("fixture has no independent second contact")
				}
			}
		}
		legacy := e
		legacy.callerStringRelayStage = 0
		prior, err := legacy.function(f)
		if err != nil {
			t.Fatal(err)
		}
		actual, err := e.function(f)
		if err != nil {
			t.Fatal(err)
		}
		want := map[string]int{"Keep": 1, "Nested": 0, "Loop": 0, "Multi": 0, "Cross": 2}[name]
		if strings.Count(actual, "std::mem::take(&mut ") != want || strings.Count(actual, rgCallerRelayMarker) != map[string]int{"Cross": 1}[name] ||
			want == 0 && actual != prior || len(p.Compiler.files) != 0 {
			t.Fatal("different actual source fallback or independent activation", name)
		}
	}
}
func rgCallerRelayExpected(name string) (int, int, bool) {
	want := map[string][2]int{"Carry": {0, 0}, "Both": {2, 1}, "Keep": {1, 0}, "Nested": {0, 0}, "Loop": {0, 0}, "Multi": {0, 0}, "Cross": {2, 1}, "main": {0, 0}}
	v, ok := want[name]
	return v[0], v[1], ok
}
func TestTypedIRCallerStringRelayOrdinaryLinkedParity(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	const a = "\xff\x00A"
	stdout := "both=[" + a + "]\nkeep=[" + a + a + "]\nnested=[" + a + "]\nloop=[" + a + "]\nmulti=[" + a + "B]\ncross=[" + a + "]\nempty=[]\nalias=[" + a + "|B]\n"
	stderr := ""
	typedIRNumericProductionParityCheckedFixtureMode(t, "", "", nil, 0, stdout, &stderr, true, func(t *testing.T) typedIRNumericParityArchiveFixture {
		root, inputs, files := rgCallerRelayInputs(t)
		return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/main.rs", linkedRust: []string{"src/go/main.rs", "src/go/sample/relay.rs"},
			verifyEmission: func(t *testing.T, out string) {
				raw, err := os.ReadFile(filepath.Join(out, "go2rust-manifest.json"))
				var manifest struct {
					Schema, Backend string
					Files           []Entry
				}
				if err != nil || json.Unmarshal(raw, &manifest) != nil || manifest.Schema != "go2rust-manifest/v1" || manifest.Backend != "typed-ir" || len(manifest.Files) != 2 {
					t.Fatal("actual linked relay source manifest", err)
				}
				seen := map[string]bool{}
				for _, row := range manifest.Files {
					source, ok := files[row.Go]
					pkg := rgCallerRelayModule
					if row.Go == "sample/relay.go" {
						pkg += "/sample"
					}
					if !ok || seen[row.Go] || row.Package != pkg || row.Role != "production" || row.SHA256 != typedIRManualDigest([]byte(source)) || row.Rust != "src/go/"+strings.TrimSuffix(row.Go, ".go")+".rs" {
						t.Fatal("different actual linked source counterpart", row)
					}
					seen[row.Go] = true
				}
				for _, row := range []struct {
					path           string
					moves, markers int
				}{{"src/go/main.rs", 2, 1}, {"src/go/sample/relay.rs", 3, 1}} {
					body, err := os.ReadFile(filepath.Join(out, row.path))
					if err != nil || bytes.Count(body, []byte("std::mem::take(&mut ")) != row.moves || bytes.Count(body, []byte(rgCallerRelayMarker)) != row.markers {
						t.Fatal("actual linked A/B and unchanged contacts", row.path, err)
					}
				}
				memory, err := os.ReadFile(filepath.Join(out, "src/go_memory.rs"))
				if err != nil || !bytes.Equal(memory, []byte(genericMemoryRuntime)) {
					t.Fatal("caller relay changed ordinary memory asset", err)
				}
			},
		}
	})
}
func TestTypedIRCallerStringRelayOrdinaryMappedPlainInverse(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	emit := func(mapped bool) map[string][]byte {
		t.Helper()
		p, q := rgCallerRelayPrepare(t)
		fmtAsset, err := typedIRFmtRuntimeAssets(p.Compiler)
		if err != nil {
			t.Fatal(err)
		}
		if mapped {
			c, err := newTypedIRRustSourceMapCapture(p, q.familyBindings)
			if err != nil {
				t.Fatal(err)
			}
			if err = emitTypedIR(p, q, c); err != nil {
				t.Fatal("actual mapped relay", err)
			}
		} else if err = emitTypedIR(p, q); err != nil {
			t.Fatal("actual plain relay", err)
		}
		result := p.Compiler.files
		if !bytes.Equal(result["src/go_memory.rs"], []byte(genericMemoryRuntime)) || !bytes.Equal(result["src/go_fmt_scalar.rs"], fmtAsset) || !bytes.Equal(result["src/go_interface_std.rs"], typedIRInterfaceStdRuntime) {
			t.Fatal("caller relay changed selected stock/runtime bytes")
		}
		return result
	}
	plain, mapped := emit(false), emit(true)
	raw, ok := mapped[typedIRRustSourceMapPath]
	if !ok || len(raw) == 0 || len(mapped) != len(plain)+1 || plain[typedIRRustSourceMapPath] != nil {
		t.Fatal("different optional relay source map")
	}
	for path, b := range plain {
		if !bytes.Equal(mapped[path], b) {
			t.Fatal("generated crate differs with mapping", path)
		}
	}
	m, err := typedIRRustSourceMapDecode(raw)
	if err != nil || m.Scope != "emitted" || len(m.Ownership.Files) != len(plain) {
		t.Fatal("actual relay map", err)
	}
	owned := map[string]bool{}
	for _, o := range m.Ownership.Files {
		b, ok := plain[o.Path]
		if !ok || owned[o.Path] || o.Bytes != int64(len(b)) || o.SHA256 != typedIRManualDigest(b) {
			t.Fatal("different final emitted map ownership", o.Path)
		}
		owned[o.Path] = true
	}
	seen := map[string]bool{}
	files := map[string]string{"src/go/main.rs": rgCallerRelayMain, "src/go/sample/relay.rs": rgCallerRelayLibrary}
	for _, f := range m.Files {
		source, ok := files[f.Path]
		if !ok {
			continue
		}
		body := mapped[f.Path]
		if len(body) == 0 || f.SHA256 != typedIRManualDigest(body) {
			t.Fatal("different real final caller relay file")
		}
		for _, r := range f.Ranges {
			if r.GoFile != strings.TrimSuffix(strings.TrimPrefix(f.Path, "src/go/"), ".rs")+".go" || r.GoSHA256 != typedIRManualDigest([]byte(source)) ||
				r.Ownership != typedIRRustDiagnosticGeneratedBody || r.GoStart < 0 || r.GoEnd > len(source) || r.GoStart >= r.GoEnd || r.Start < 0 || r.End > len(body) || r.Start >= r.End {
				t.Fatal("different actual physical relay range", r)
			}
			goBody := source[r.GoStart:r.GoEnd]
			name := ""
			for _, candidate := range []string{"Carry", "Both", "Keep", "Nested", "Loop", "Multi", "Cross", "main"} {
				if strings.HasPrefix(goBody, "func "+candidate+"(") {
					name = candidate
					break
				}
			}
			moves, markers, ok := rgCallerRelayExpected(name)
			if !ok || seen[name] || !strings.Contains(r.DeclarationID, "#"+name) || bytes.Count(body[r.Start:r.End], []byte("std::mem::take(&mut ")) != moves || bytes.Count(body[r.Start:r.End], []byte(rgCallerRelayMarker)) != markers {
				t.Fatal("different actual final source-owned activation", name, r)
			}
			seen[name] = true
		}
	}
	if len(seen) != 8 {
		t.Fatal("incomplete actual mapped declaration roster", seen)
	}
}
