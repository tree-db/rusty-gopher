package compiler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Authored unrelated role/name/signature; the same table entry is
// sampled once per original iteration and the active callback can
// replace and clear that very entry before the next iteration.
const typedIRPrivateCallableLocalSource = `package main
type Action func(*Vault, []byte, int)(int,int)
type Vault struct { slots [128]Action; alternate [128]Action; trail int }
func (v *Vault) sum(data []byte) int {
 n:=0
 for j:=0;j<len(data);j++ {
  selected:=v.slots[data[j]]
  if selected!=nil {
   x,y:=selected(v,data,j)
   n+=x*10+y
  } else { n++ }
 }
 return n
}
func a(v *Vault,data []byte,i int)(int,int) {
 v.trail=v.trail*10+1; v.slots['!']=b; return 2,4
}
func b(v *Vault,data []byte,i int)(int,int) {
 v.trail=v.trail*10+2; v.slots['!']=nil; return 1,7
}
func main() {
 v:=&Vault{}; v.slots['!']=a
 one:=v.sum([]byte{'!','!','!'})
 two:=v.sum([]byte{'!'})
 trail:=v.trail
 println(one,two,trail)
}
`

func typedIRPrivateCallableLocalTestPlan(t *testing.T, source string) (*IRProgram, *typedIRInterfacePlanner, irRustEmitter, *typedIRPrivateCallableLocalPlan) {
	t.Helper()
	p, q, e, _ := typedIRReadonlyPointerTestPlan(t, source)
	return p, q, e, prepareTypedIRPrivateCallableLocals(e)
}
func typedIRPrivateCallableLocalTestSlot(t *testing.T, plan *typedIRPrivateCallableLocalPlan) (*IRFunction, *typedIRPrivateCallableLocal) {
	t.Helper()
	if plan == nil || len(plan.frames) != 1 {
		t.Fatal("actual private callable demand absent")
	}
	for f, cs := range plan.frames {
		if f.Decl == nil || f.Decl.Name.Name != "sum" || len(cs) != 1 {
			t.Fatal("different actual callable frame roster")
		}
		for _, c := range cs {
			if c.obj.Name() != "selected" || len(c.loads) != 2 || c.store.place.ID == 0 || len(c.witness) != 12 || c.branch.Kind != IRBranch {
				t.Fatal("different original callable local rows")
			}
			return f, c
		}
	}
	t.Fatal("missing actual callable local")
	return nil, nil
}
func typedIRPrivateCallableLocalLines(t *testing.T, e irRustEmitter, c *typedIRPrivateCallableLocal) []string {
	t.Helper()
	e.fn = c.f
	name := e.local(c.id)
	rt, err := e.rustType(c.typ)
	if err != nil || !strings.HasPrefix(rt, "crate::go_callable::Func<") {
		t.Fatal("exact actual Func type", err)
	}
	z, err := e.zero(c.typ)
	if err != nil || z != "crate::go_callable::Func::default()" {
		t.Fatal("different actual zero Func", z, err)
	}
	out := []string{fmt.Sprintf("let mut %s: %s = %s;\n", name, rt, z), name + " = " + z + ";\n", name + " = (" + e.value(c.store.op.Inputs[0]) + ").clone();\n"}
	for _, x := range c.loads {
		out = append(out, e.value(x.op.Results[0])+" = "+name+".clone();\n")
	}
	return out
}
func typedIRPrivateCallableLocalAssertEmission(t *testing.T, e irRustEmitter, c *typedIRPrivateCallableLocal, raw []byte) {
	t.Helper()
	e.fn = c.f
	marker := "pub fn " + e.unqualified(c.f.Symbol) + "("
	s := string(raw)
	if strings.Count(s, marker) != 1 {
		t.Fatal("actual ordinary callable function absent")
	}
	s = s[strings.Index(s, marker):]
	if n := strings.Index(s[len(marker):], "\npub fn "); n >= 0 {
		s = s[:len(marker)+n]
	}
	for _, line := range typedIRPrivateCallableLocalLines(t, e, c) {
		if strings.Count(s, line) != 1 {
			t.Fatal("active actual callable row absent", line)
		}
	}
	name := e.local(c.id)
	for _, line := range []string{"(" + name + ").load()", "(" + name + ").store(", "let mut " + name + ": crate::go_memory::Place<", name + " = crate::go_memory::Place::new("} {
		if strings.Contains(s, line) {
			t.Fatal("old private Func carrier escaped exact ownership", line)
		}
	}
}
func TestTypedIRPrivateCallableLocalActualRowsAndEmission(t *testing.T) {
	p, q, e, plan := typedIRPrivateCallableLocalTestPlan(t, typedIRPrivateCallableLocalSource)
	f, c := typedIRPrivateCallableLocalTestSlot(t, plan)
	e.fn = f
	e.privateCallableLocals = plan
	if e.privateCallableLocals.slot(e, c.id) != c || e.privateCallableLocals.recheckFrame(e) != nil {
		t.Fatal("actual selected callable rejoin")
	}
	name := e.local(c.id)
	e.block = c.decl.block
	e.instructionIndex = c.decl.row
	if got, h, err := e.memoryInstruction(c.decl.op); !h || err != nil || got != name+" = crate::go_callable::Func::default();\n" {
		t.Fatal("different original reset", got, err)
	}
	e.block = c.store.block
	e.instructionIndex = c.store.row
	if got, h, err := e.memoryInstruction(c.store.op); !h || err != nil || got != name+" = ("+e.value(c.store.op.Inputs[0])+").clone();\n" {
		t.Fatal("different original sampled assignment", got, err)
	}
	for pid, r := range c.loads {
		e.block = r.block
		e.instructionIndex = r.row
		if got, h, err := e.memoryPlaceLoad(pid); !h || err != nil || got != name+".clone()" {
			t.Fatal("different original Func sample", got, err)
		}
		if _, h, err := e.memoryPlace(pid); !h || err == nil {
			t.Fatal("private callable slot unexpectedly addressable")
		}
	}
	if err := emitTypedIR(p, q); err != nil {
		t.Fatal("actual ordinary callable source", err)
	}
	typedIRPrivateCallableLocalAssertEmission(t, e, c, p.Compiler.files["src/go/main.rs"])
}

func TestTypedIRPrivateCallableLocalSourceBeforeLinkedNativeParity(t *testing.T) {
	p, q, e, plan := typedIRPrivateCallableLocalTestPlan(t, typedIRPrivateCallableLocalSource)
	_, c := typedIRPrivateCallableLocalTestSlot(t, plan)
	if err := emitTypedIR(p, q); err != nil {
		t.Fatal("actual ordinary callable source", err)
	}
	body := p.Compiler.files["src/go/main.rs"]
	typedIRPrivateCallableLocalAssertEmission(t, e, c, body)
	want := map[string][]byte{}
	for _, path := range []string{"src/go/main.rs", "src/go_memory.rs", "src/go_callable.rs"} {
		want[path] = append([]byte(nil), p.Compiler.files[path]...)
		if len(want[path]) == 0 {
			t.Fatal("missing actual linked counterpart", path)
		}
	}
	const module = "example.invalid/ordinary-raw-string-index"
	expected := "42 1 12\n"
	checks := 0
	typedIRNumericProductionParityCheckedFixtureMode(t, "", "", nil, 1, "", &expected, true, func(t *testing.T) typedIRNumericParityArchiveFixture {
		root, err := filepath.EvalSymlinks(t.TempDir())
		if err != nil || !filepath.IsAbs(root) {
			t.Fatal("different actual new ordinary fixture", err)
		}
		inputs := map[string][]byte{filepath.Join(root, "go.mod"): []byte("module " + module + "\n\ngo 1.23\n"), filepath.Join(root, "main.go"): []byte(typedIRPrivateCallableLocalSource)}
		for name, data := range inputs {
			if err := os.WriteFile(name, data, 0600); err != nil {
				t.Fatal(err)
			}
		}
		return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/main.rs", linkedRust: []string{"src/go/main.rs"}, verifyEmission: func(t *testing.T, generated string) {
			raw, err := os.ReadFile(filepath.Join(generated, "go2rust-manifest.json"))
			var m struct {
				Schema, Backend string
				Files           []Entry
			}
			if err != nil || json.Unmarshal(raw, &m) != nil || m.Schema != "go2rust-manifest/v1" || m.Backend != "typed-ir" || len(m.Files) != 1 {
				t.Fatal("different actual ordinary linked manifest", err)
			}
			row := m.Files[0]
			if row.Go != "main.go" || row.Rust != "src/go/main.rs" || row.Package != module || row.Role != "production" || row.SHA256 != typedIRManualDigest([]byte(typedIRPrivateCallableLocalSource)) {
				t.Fatal("different actual linked source owner", row)
			}
			for rel, b := range want {
				file := filepath.Join(generated, filepath.FromSlash(rel))
				info, err := os.Lstat(file)
				if err != nil || !info.Mode().IsRegular() {
					t.Fatal("missing actual linked source", rel, err)
				}
				got, err := os.ReadFile(file)
				if err != nil || !bytes.Equal(got, b) {
					t.Fatal("changed actual active linked output", rel, err)
				}
			}
			checks++
		}}
	})
	if checks != 2 {
		t.Fatal("actual active emission not rechecked before and after parity")
	}
}

func TestTypedIRPrivateCallableLocalAdverseSourceAndCopiedSlots(t *testing.T) {
	const needle = "selected:=v.slots[data[j]]"
	for _, add := range []string{"; _ = &selected", "; selected=v.alternate[data[j]]", "; _ = selected", "; _ = selected!=nil"} {
		t.Run(add, func(t *testing.T) {
			source := strings.Replace(typedIRPrivateCallableLocalSource, needle, needle+add, 1)
			p, _, _, plan := typedIRPrivateCallableLocalTestPlan(t, source)
			for _, f := range p.Functions {
				if f.Decl != nil && f.Decl.Name.Name == "sum" && plan != nil && len(plan.frames[f]) != 0 {
					t.Fatal("unproved original callable local use acquired carrier", add)
				}
			}
		})
	}
	p, _, e, plan := typedIRPrivateCallableLocalTestPlan(t, typedIRPrivateCallableLocalSource)
	f, c := typedIRPrivateCallableLocalTestSlot(t, plan)
	e.fn = f
	e.privateCallableLocals = plan
	var pid IRPlaceID
	for _, q := range c.path {
		if q.Kind == IRPlaceField && q.Span == p.SpanNode(c.selector) {
			pid = q.ID
		}
	}
	if pid == 0 || len(f.Places[pid].Field) != 1 || f.Places[pid].Field[0] != 0 {
		t.Fatal("actual selected array projection missing")
	}
	q := &f.Places[pid]
	saved := *q
	q.Field = []int{1}
	generic := verifyTypedIR(p)
	fresh := prepareTypedIRPrivateCallableLocals(e)
	stale := e.privateCallableLocals.recheckFrame(e)
	*q = saved
	if generic != nil || fresh.raw(e, c.id) != nil || stale == nil || verifyTypedIR(p) != nil {
		t.Fatal("copied same-type field retarget did not refuse and restore", generic, stale)
	}
	restored := prepareTypedIRPrivateCallableLocals(e)
	if restored.raw(e, c.id) == nil {
		t.Fatal("actual original field receipt not restored")
	}
	// Copy an actual owned PlaceID to a different kind/symbol, then confirm
	// the sealed original ID cannot fall through to memoryPlace.
	for pid, r := range c.loads {
		old := f.Places[pid]
		f.Places[pid].Symbol = f.Receiver
		local := e
		local.block = r.block
		local.instructionIndex = r.row
		_, h, err := local.memoryPlace(pid)
		f.Places[pid] = old
		if !h || err == nil {
			t.Fatal("stale owned callable PlaceID became addressable")
		}
		break
	}
	if verifyTypedIR(p) != nil || e.privateCallableLocals.recheckFrame(e) != nil {
		t.Fatal("actual original callable graph not restored")
	}
	// The nil sample is not the actual second call sample.
	var n, crow typedIRPrivatePointerLocalRow
	for _, r := range c.loads {
		if r.block == c.store.block {
			n = r
		} else {
			crow = r
		}
	}
	if n.block == 0 || crow.block == 0 {
		t.Fatal("different original separate samples")
	}
	var call *IRInstr
	for j := range f.Blocks[crow.block].Instrs {
		op := &f.Blocks[crow.block].Instrs[j]
		if op.Op == IRCall && op.Callee == crow.op.Results[0] {
			call = op
		}
	}
	if call == nil {
		t.Fatal("missing actual indirect call sample")
	}
	// A copied false-body jump cannot create an extra entry to the
	// original true branch, even though the local is still initialized.
	falseID := c.branch.Targets[1]
	bt := &f.Blocks[falseID].Term
	if bt.Kind != IRJump || len(bt.Targets) != 1 {
		t.Fatal("actual false-body successor absent")
	}
	oldTargets := bt.Targets
	bt.Targets = []IRBlockID{crow.block}
	copiedGeneric := verifyTypedIR(p)
	copiedFrame := prepareTypedIRPrivateCallableLocals(e)
	copiedStale := e.privateCallableLocals.recheckFrame(e)
	bt.Targets = oldTargets
	if copiedGeneric != nil || copiedFrame.raw(e, c.id) != nil || copiedStale == nil || verifyTypedIR(p) != nil || e.privateCallableLocals.recheckFrame(e) != nil {
		t.Fatal("copied alternate predecessor did not refuse and restore", copiedGeneric, copiedStale)
	}
	// The existing n initializer Store is a real independent source row
	// of the same actual frame. A copied second Store inserted between
	// the original RHS load and declaration must not acquire this proof.
	var extra *IRInstr
	for _, block := range f.Blocks[1:] {
		for _, op := range block.Instrs {
			if op.Op != IRStore || len(op.Places) != 1 || len(op.Inputs) != 1 {
				continue
			}
			pl := f.Places[op.Places[0]]
			if pl.Symbol != 0 && int(pl.Symbol) < len(p.Symbols) && p.Symbols[pl.Symbol].Name == "n" {
				v := op.Inputs[0]
				for _, r := range f.Blocks[block.ID].Instrs {
					if r.Op == IRConst && len(r.Results) == 1 && r.Results[0] == v {
						z := op
						if extra != nil {
							t.Fatal("duplicate actual independent initializer Store")
						}
						extra = &z
					}
				}
			}
		}
	}
	if extra == nil {
		t.Fatal("actual independent before-loop Store missing")
	}
	b := &f.Blocks[c.decl.block]
	originalRows := b.Instrs
	changedRows := append([]IRInstr(nil), originalRows[:c.decl.row]...)
	changedRows = append(changedRows, *extra)
	changedRows = append(changedRows, originalRows[c.decl.row:]...)
	b.Instrs = changedRows
	copiedGeneric = verifyTypedIR(p)
	copiedFrame = prepareTypedIRPrivateCallableLocals(e)
	copiedStale = e.privateCallableLocals.recheckFrame(e)
	b.Instrs = originalRows
	if copiedGeneric != nil || copiedFrame.raw(e, c.id) != nil || copiedStale == nil || verifyTypedIR(p) != nil || e.privateCallableLocals.recheckFrame(e) != nil {
		t.Fatal("copied intervening Store did not refuse and restore", copiedGeneric, copiedStale)
	}
	old := call.Callee
	call.Callee = n.op.Results[0]
	fresh = prepareTypedIRPrivateCallableLocals(e)
	stale = e.privateCallableLocals.recheckFrame(e)
	call.Callee = old
	if fresh.raw(e, c.id) != nil || stale == nil || verifyTypedIR(p) != nil || e.privateCallableLocals.recheckFrame(e) != nil {
		t.Fatal("copied nil sample acquired original call role", stale)
	}
}

func TestTypedIRPrivateCallableLocalPlainMappedActiveInverse(t *testing.T) {
	output := func(mapped bool) (map[string][]byte, string, []string) {
		p, q, e, plan := typedIRPrivateCallableLocalTestPlan(t, typedIRPrivateCallableLocalSource)
		f, c := typedIRPrivateCallableLocalTestSlot(t, plan)
		source, err := typedIRDiagnosticInstanceForFunction(q.familyBindings, f)
		if err != nil || source.DeclarationID == "" || source.ManualOwned {
			t.Fatal("actual callable owner", err)
		}
		if mapped {
			capture, err := newTypedIRRustSourceMapCapture(p, q.familyBindings)
			if err != nil {
				t.Fatal(err)
			}
			if err = emitTypedIR(p, q, capture); err != nil {
				t.Fatal(err)
			}
		} else if err := emitTypedIR(p, q); err != nil {
			t.Fatal(err)
		}
		typedIRPrivateCallableLocalAssertEmission(t, e, c, p.Compiler.files["src/go/main.rs"])
		return p.Compiler.files, source.DeclarationID, typedIRPrivateCallableLocalLines(t, e, c)
	}
	plain, id, old := output(false)
	mapped, other, want := output(true)
	if id != other || len(mapped) != len(plain)+1 || len(old) != 5 || len(want) != 5 {
		t.Fatal("different actual active pair")
	}
	for rel, b := range plain {
		if rel == typedIRRustSourceMapPath || !bytes.Equal(b, mapped[rel]) {
			t.Fatal("map changed actual ordinary active output", rel)
		}
	}
	m, err := typedIRRustSourceMapDecode(mapped[typedIRRustSourceMapPath])
	if err != nil || m.Scope != "emitted" || len(m.Ownership.Files) != len(plain) {
		t.Fatal("different actual map", err)
	}
	count := 0
	for _, file := range m.Files {
		b := mapped[file.Path]
		if file.SHA256 != typedIRManualDigest(b) {
			t.Fatal("different physical mapped body")
		}
		for _, r := range file.Ranges {
			if r.DeclarationID != id {
				continue
			}
			count++
			if r.Ownership != typedIRRustDiagnosticGeneratedBody || r.Start < 0 || r.End <= r.Start || r.End > len(b) {
				t.Fatal("different actual mapped range")
			}
			for _, line := range want {
				if bytes.Count(b[r.Start:r.End], []byte(line)) != 1 {
					t.Fatal("active local row outside actual source map", line)
				}
			}
		}
	}
	if count != 1 {
		t.Fatal("actual mapped callable owner count", count)
	}
}

func TestTypedIRPrivateCallableLocalOriginalRHSInverse(t *testing.T) {
	p, _, e, plan := typedIRPrivateCallableLocalTestPlan(t, typedIRPrivateCallableLocalSource)
	f, c := typedIRPrivateCallableLocalTestSlot(t, plan)
	e.fn = f
	e.readonlyPointerFormals = prepareTypedIRReadonlyPointerFormals(e)
	e.privatePointerLocals = prepareTypedIRPrivatePointerLocals(e)
	// This is the same actual checked frame renderer with the sole new
	// private carrier plan absent, not a user-facing mode or source rewrite.
	old, err := e.function(f)
	if err != nil {
		t.Fatal("actual original ordinary body", err)
	}
	e.privateCallableLocals = plan
	active, err := e.function(f)
	if err != nil {
		t.Fatal("actual active ordinary body", err)
	}
	name := e.local(c.id)
	rt, err := e.rustType(c.typ)
	if err != nil {
		t.Fatal(err)
	}
	z, err := e.zero(c.typ)
	if err != nil {
		t.Fatal(err)
	}
	pairs := [][2]string{
		{fmt.Sprintf("let mut %s: %s = %s;\n", name, rt, z), fmt.Sprintf("let mut %s: crate::go_memory::Place<%s> = crate::go_memory::Place::new(%s);\n", name, rt, z)},
		{name + " = " + z + ";\n", name + " = crate::go_memory::Place::new(<" + rt + ">::default());\n"},
		{name + " = (" + e.value(c.store.op.Inputs[0]) + ").clone();\n", "(" + name + ").store((" + e.value(c.store.op.Inputs[0]) + ").clone());\n"},
	}
	for _, r := range c.loads {
		v := e.value(r.op.Results[0])
		pairs = append(pairs, [2]string{v + " = " + name + ".clone();\n", v + " = (" + name + ").load();\n"})
	}
	// Each reversal is the exact old storage row; every original RHS
	// array/slice operand and projection, nil branch, and call stays.
	// Whole body equality also preserves ordinary bounds/nil fault sites.
	for _, pair := range pairs {
		if strings.Count(active, pair[0]) != 1 || strings.Count(old, pair[1]) != 1 {
			t.Fatal("different exact original carrier row", pair)
		}
		active = strings.Replace(active, pair[0], pair[1], 1)
	}
	if old != active {
		t.Fatal("non-carrier ordinary function byte changed")
	}
	_ = p
}
