package compiler

import (
	"bytes"
	"fmt"
	"go/ast"
	"strings"
	"testing"
)

// Authored names and result ordinals deliberately differ from the
// measured donor. The same callback can yield nil, retain one pointer,
// mutate it after the earlier call, and yield the other tuple ordinal.
const typedIRPrivatePointerLocalSource = `package main
type Tile struct { Value int }
type Engine struct { Current *Tile; Tick int }
func produce(v int) *Tile { return &Tile{Value:v} }
func decoy(v int) *Tile { return &Tile{Value:v+1} }
func query(t *Tile) int { return t.Value }
func renovate(v int) *Tile {
 spare := produce(v)
 spare.Value += 3
 return spare
}
func offer(e *Engine) (int,*Tile,*Tile) {
 e.Tick++
 if e.Tick == 1 { return 0,nil,nil }
 if e.Tick == 2 { return 1,e.Current,nil }
 e.Current.Value = 19
 return 1,nil,e.Current
}
func scan(e *Engine, action func(*Engine)(int,*Tile,*Tile), unrelated *Tile, fallback func(*Engine)(int,*Tile,*Tile)) int {
 sum := 0
 for k:=0;k<3;k++ {
  if advance, first, second := action(e); advance != 0 {
   if first != nil { sum += query(first) }
   if second != nil { sum += query(second) }
  }
 }
 return sum
}
func main(){
 e:=&Engine{Current:&Tile{Value:7}}
 total:=scan(e,offer,e.Current,offer)
 current:=e.Current.Value
 ticks:=e.Tick
 updated:=query(renovate(3))
 _ = query(decoy(0))
 println(total,current,ticks,updated)
}
`

func typedIRPrivatePointerLocalTestPlan(t *testing.T, source string) (*IRProgram, *typedIRInterfacePlanner, irRustEmitter, *typedIRPrivatePointerLocalPlan) {
	t.Helper()
	p, q, e, _ := typedIRReadonlyPointerTestPlan(t, source)
	return p, q, e, prepareTypedIRPrivatePointerLocals(e)
}
func TestTypedIRPrivatePointerLocalNativeResetCallbackParity(t *testing.T) {
	typedIRNumericProductionParityExactSourceFirst(t, "example.invalid/ordinary-private-pointer-local-reset",
		func(*testing.T) string { return typedIRPrivatePointerLocalSource }, "", "26 19 3 6\n")
}

func TestTypedIRPrivatePointerLocalActualRowsAndEmission(t *testing.T) {
	p, q, e, plan := typedIRPrivatePointerLocalTestPlan(t, typedIRPrivatePointerLocalSource)
	if plan == nil || len(plan.frames) != 2 {
		t.Fatal("actual private local proof demand absent")
	}
	e.privatePointerLocals = plan
	want := map[string]map[string]int{"renovate": {"spare": 0}, "scan": {"first": 1, "second": 2}}
	rows := map[*IRFunction][]string{}
	old := map[*IRFunction][]string{}
	for f, slots := range plan.frames {
		expected := want[f.Decl.Name.Name]
		if len(expected) != len(slots) || len(expected) == 0 {
			t.Fatal("different actual frame slot census")
		}
		local := e
		local.fn = f
		for id, c := range slots {
			ordinal, ok := expected[c.obj.Name()]
			if !ok || c.ordinal != ordinal || len(c.loads) != 2 || len(c.stores) != 1 || local.privatePointerLocals.slot(local, id) != c {
				t.Fatal("different checked local source and tuple role")
			}
			delete(expected, c.obj.Name())
			v := local.local(id)
			carrier, err := local.rustType(c.typ)
			if err != nil || !strings.HasPrefix(carrier, "crate::go_memory::Ptr<") {
				t.Fatal("different actual pointer carrier", err)
			}
			zero := "<" + carrier + ">::default()"
			rows[f] = append(rows[f], fmt.Sprintf("let mut %s: %s = %s;\n", v, carrier, zero), v+" = "+zero+";\n")
			old[f] = append(old[f], "("+v+").load()", "("+v+").store(", "let mut "+v+": crate::go_memory::Place<", v+" = crate::go_memory::Place::new(")
			local.block = c.decl.block
			local.instructionIndex = c.decl.row
			if got, h, err := local.memoryInstruction(c.decl.op); err != nil || !h || got != v+" = "+zero+";\n" {
				t.Fatal("different original declaration reset", got, err)
			}
			for pid, s := range c.stores {
				local.block = s.block
				local.instructionIndex = s.row
				value := "(" + local.value(s.op.Inputs[0]) + ").clone()"
				expect := v + " = " + value + ";\n"
				if got, h, err := local.memoryInstruction(s.op); err != nil || !h || got != expect {
					t.Fatal("different already-sampled RHS", got, err)
				}
				if _, h, err := local.memoryPlace(pid); !h || err == nil {
					t.Fatal("private descriptor unexpectedly addressable")
				}
				rows[f] = append(rows[f], expect)
			}
			for pid, s := range c.loads {
				local.block = s.block
				local.instructionIndex = s.row
				got, h, err := local.memoryPlaceLoad(pid)
				if err != nil || !h || got != v+".clone()" {
					t.Fatal("different actual sampled clone", got, err)
				}
				if _, h, err := local.memoryPlace(pid); !h || err == nil {
					t.Fatal("private descriptor unexpectedly addressable")
				}
				rows[f] = append(rows[f], local.value(s.op.Results[0])+" = "+v+".clone();\n")
			}
		}
	}
	for _, slots := range want {
		if len(slots) != 0 {
			t.Fatal("missing actual local proof", slots)
		}
	}
	if err := emitTypedIR(p, q); err != nil {
		t.Fatal("actual ordinary emitted source", err)
	}
	raw := string(p.Compiler.files["src/go/main.rs"])
	for f, ss := range rows {
		local := e
		local.fn = f
		marker := "pub fn " + local.unqualified(f.Symbol) + "("
		if strings.Count(raw, marker) != 1 {
			t.Fatal("missing actual emitted frame", marker)
		}
		body := raw[strings.Index(raw, marker):]
		if end := strings.Index(body[len(marker):], "\npub fn "); end >= 0 {
			body = body[:len(marker)+end]
		}
		for _, s := range ss {
			if strings.Count(body, s) != 1 {
				t.Fatal("actual selected private local row absent", marker, s)
			}
		}
		for _, s := range old[f] {
			if strings.Contains(body, s) {
				t.Fatal("old slot carrier escaped exact ownership", marker, s)
			}
		}
	}
}

func TestTypedIRPrivatePointerLocalAdverseSourceAndCopiedSlots(t *testing.T) {
	for _, test := range []struct{ name, body string }{
		{"address", "p:=makeTile(1); q:=&p; (*q).Value++; return p.Value"},
		{"rebound", "p:=makeTile(1); p=makeTile(2); return p.Value"},
		{"capture", "p:=makeTile(1); f:=func(){p.Value++};f();return p.Value"},
		{"sameTypeComparison", "p:=makeTile(1);q:=makeTile(2);if p==q{return 1};return p.Value"},
	} {
		t.Run(test.name, func(t *testing.T) {
			source := "package main\ntype T struct{Value int}\nfunc makeTile(x int)*T{return &T{Value:x}}\nfunc bad()int{" + test.body + "}\nfunc main(){println(bad())}"
			p, _, _, plan := typedIRPrivatePointerLocalTestPlan(t, source)
			for _, f := range p.Functions {
				if f.Decl != nil && f.Decl.Name.Name == "bad" && plan != nil && len(plan.frames[f]) != 0 {
					t.Fatal("unproved original local source accepted", test.name)
				}
			}
		})
	}
	p, _, e, plan := typedIRPrivatePointerLocalTestPlan(t, typedIRPrivatePointerLocalSource)
	if plan == nil {
		t.Fatal("actual ordinary plan missing")
	}
	var f *IRFunction
	var a, b *typedIRPrivatePointerLocal
	for owner, slots := range plan.frames {
		if owner.Decl.Name.Name == "scan" {
			f = owner
			for _, s := range slots {
				if s.ordinal == 1 {
					a = s
				} else if s.ordinal == 2 {
					b = s
				}
			}
		}
	}
	if f == nil || a == nil || b == nil || a.typ != b.typ || len(f.Params) != 4 || p.Symbols[f.Params[2]].Type != a.typ {
		t.Fatal("actual same-type result rows")
	}
	var ar, br typedIRPrivatePointerLocalRow
	for _, s := range a.stores {
		ar = s
	}
	for _, s := range b.stores {
		br = s
	}
	aop, bop := &f.Blocks[ar.block].Instrs[ar.row], &f.Blocks[br.block].Instrs[br.row]
	ao, bo := aop.Inputs, bop.Inputs
	aop.Inputs, bop.Inputs = []IRValueID{bo[0]}, []IRValueID{ao[0]}
	if err := verifyTypedIR(p); err != nil {
		t.Fatal("same-type copied ordinal should be generically valid", err)
	}
	e.fn = f
	e.privatePointerLocals = plan
	e.block = ar.block
	e.instructionIndex = ar.row
	if _, h, err := e.memoryPlaceStore(ar.place.ID, "("+e.value(bo[0])+").clone()"); !h || err == nil {
		t.Fatal("stale sealed result ordinal accepted")
	}
	if fresh := prepareTypedIRPrivatePointerLocals(e); fresh != nil && (fresh.frames[f][a.id] != nil || fresh.frames[f][b.id] != nil) {
		t.Fatal("fresh same-type copied ordinal admitted")
	}
	aop.Inputs, bop.Inputs = ao, bo
	var load typedIRPrivatePointerLocalRow
	for _, s := range a.loads {
		load = s
		break
	}
	pl := &f.Places[load.place.ID]
	saved := *pl
	pl.Symbol = b.id
	if err := verifyTypedIR(p); err != nil {
		t.Fatal("same-type copied symbol should be generically valid", err)
	}
	if fresh := prepareTypedIRPrivatePointerLocals(e); fresh != nil && (fresh.frames[f][a.id] != nil || fresh.frames[f][b.id] != nil) {
		t.Fatal("fresh same-type source symbol retarget admitted")
	}
	*pl = saved
	// A sealed original place ID cannot become an addressable old Place
	// merely by changing its actual Symbol to an unowned same-type formal.
	pl.Symbol = f.Params[2]
	e.block = load.block
	e.instructionIndex = load.row
	if _, h, err := e.memoryPlace(load.place.ID); !h || err == nil {
		t.Fatal("stale sealed place ID became addressable")
	}
	*pl = saved
	// The original indirect source function sample is action, never another
	// signature-compatible formal. Rejoin exact source and original sampled
	// callable SSA even when the generic verifier accepts the copied place.
	var indirect *IRPlace
	for _, block := range f.Blocks[1:] {
		for _, op := range block.Instrs {
			if op.Op == IRLoad && len(op.Places) == 1 {
				candidate := &f.Places[op.Places[0]]
				if candidate.Symbol == f.Params[1] {
					if indirect != nil {
						t.Fatal("duplicate original action sample")
					}
					indirect = candidate
				}
			}
		}
	}
	if indirect == nil || indirect.Type != p.Symbols[f.Params[3]].Type {
		t.Fatal("actual same-type callable samples")
	}
	original := *indirect
	indirect.Symbol = f.Params[3]
	if err := verifyTypedIR(p); err != nil {
		t.Fatal("generic copied callable", err)
	}
	if fresh := prepareTypedIRPrivatePointerLocals(e); fresh != nil && (fresh.frames[f][a.id] != nil || fresh.frames[f][b.id] != nil) {
		t.Fatal("fresh copied indirect callable admitted")
	}
	*indirect = original
	// A direct same-signature callee is also not authority to attach a
	// local storage proof to another sampled source operation.
	var renovate, decoy *IRFunction
	var local *typedIRPrivatePointerLocal
	for _, owner := range p.Functions {
		if owner.Decl != nil && owner.Decl.Name != nil {
			switch owner.Decl.Name.Name {
			case "renovate":
				renovate = owner
				for _, s := range plan.frames[owner] {
					local = s
				}
			case "decoy":
				decoy = owner
			}
		}
	}
	if renovate == nil || decoy == nil || local == nil {
		t.Fatal("actual alternate direct callee absent")
	}
	var direct *IRInstr
	for bi := range renovate.Blocks {
		for oi := range renovate.Blocks[bi].Instrs {
			op := &renovate.Blocks[bi].Instrs[oi]
			if op.Op == IRCall && op.Span == p.SpanNode(local.call) {
				if direct != nil {
					t.Fatal("duplicate original producer")
				}
				direct = op
			}
		}
	}
	if direct == nil || direct.Instance == 0 || direct.Symbol == 0 {
		t.Fatal("actual direct original producer")
	}
	originalCall := *direct
	direct.Symbol = decoy.Symbol
	direct.Instance = decoy.Instance
	if err := verifyTypedIR(p); err != nil {
		t.Fatal("generic copied direct callee", err)
	}
	if fresh := prepareTypedIRPrivatePointerLocals(e); fresh != nil && fresh.frames[renovate][local.id] != nil {
		t.Fatal("fresh copied direct callable admitted")
	}
	*direct = originalCall
	if err := verifyTypedIR(p); err != nil {
		t.Fatal(err)
	}
	restored := prepareTypedIRPrivatePointerLocals(e)
	if restored == nil || restored.frames[f][a.id] == nil || restored.frames[f][b.id] == nil {
		t.Fatal("actual restored original proof missing")
	}
}

func TestTypedIRPrivatePointerLocalCopiedNonEnclosingSameName(t *testing.T) {
	source := `package main
type T struct{Value int}
func produce(n int)*T{return &T{Value:n}}
func inspect()int{
 total:=0
 two,three:=2,3
 { shard:=produce(two);total+=shard.Value }
 { shard:=produce(three);total+=shard.Value }
 return total
}
func main(){println(inspect())}
`
	p, q, e, plan := typedIRPrivatePointerLocalTestPlan(t, source)
	if plan == nil {
		t.Fatal("missing actual same-name independent scope proof")
	}
	var f *IRFunction
	var slots []*typedIRPrivatePointerLocal
	for owner, ss := range plan.frames {
		if owner.Decl.Name.Name == "inspect" {
			f = owner
			for _, c := range ss {
				slots = append(slots, c)
			}
		}
	}
	if f == nil || len(slots) != 2 || slots[0].obj.Name() != slots[1].obj.Name() || slots[0].obj == slots[1].obj || slots[0].typ != slots[1].typ || slots[0].obj.Parent() == slots[1].obj.Parent() {
		t.Fatal("different actual independent source object")
	}
	a, b := slots[0], slots[1]
	src := q.familyBindings.Graph.Instance(f.Instance).Package
	var id *ast.Ident
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if x, ok := n.(*ast.Ident); ok && src.Info.Uses[x] == a.obj {
			if id != nil {
				t.Fatal("duplicate original lexical use")
			}
			id = x
		}
		return true
	})
	if id == nil || !typedIRPrivatePointerLocalLexical(src, id, a.obj) {
		t.Fatal("actual source lexical identity")
	}
	var r typedIRPrivatePointerLocalRow
	for _, x := range a.loads {
		r = x
	}
	if r.place.ID == 0 || len(a.loads) != 1 {
		t.Fatal("actual original sampled use")
	}
	pl := &f.Places[r.place.ID]
	saved := *pl
	src.Info.Uses[id] = b.obj
	pl.Symbol = b.id
	if err := verifyTypedIR(p); err != nil {
		t.Fatal("generic copied scope", err)
	}
	if typedIRPrivatePointerLocalLexical(src, id, b.obj) {
		t.Fatal("false non-enclosing lexical scope accepted")
	}
	if fresh := prepareTypedIRPrivatePointerLocals(e); fresh != nil && (fresh.frames[f][a.id] != nil || fresh.frames[f][b.id] != nil) {
		t.Fatal("copied non-enclosing same-name source slot admitted")
	}
	src.Info.Uses[id] = a.obj
	*pl = saved
	if err := verifyTypedIR(p); err != nil {
		t.Fatal(err)
	}
	if fresh := prepareTypedIRPrivatePointerLocals(e); fresh == nil || fresh.frames[f][a.id] == nil || fresh.frames[f][b.id] == nil {
		t.Fatal("actual original scopes not restored")
	}
}

func TestTypedIRPrivatePointerLocalPlainMappedActiveInverse(t *testing.T) {
	output := func(mapped bool) (map[string][]byte, map[string][]string) {
		p, q, e, plan := typedIRPrivatePointerLocalTestPlan(t, typedIRPrivatePointerLocalSource)
		if plan == nil || len(plan.frames) != 2 {
			t.Fatal("actual mapped/plain demand absent")
		}
		expected := map[string][]string{}
		for f, slots := range plan.frames {
			source, err := typedIRDiagnosticInstanceForFunction(q.familyBindings, f)
			if err != nil || source.DeclarationID == "" || source.ManualOwned {
				t.Fatal("actual source owner", err)
			}
			e.fn = f
			for id, c := range slots {
				v := e.local(id)
				typ, err := e.rustType(c.typ)
				if err != nil {
					t.Fatal(err)
				}
				expected[source.DeclarationID] = append(expected[source.DeclarationID], fmt.Sprintf("let mut %s: %s = <%s>::default();\n", v, typ, typ), v+" = <"+typ+">::default();\n")
				for _, sample := range c.loads {
					expected[source.DeclarationID] = append(expected[source.DeclarationID], e.value(sample.op.Results[0])+" = "+v+".clone();\n")
				}
				for _, sample := range c.stores {
					expected[source.DeclarationID] = append(expected[source.DeclarationID], v+" = ("+e.value(sample.op.Inputs[0])+").clone();\n")
				}
			}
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
		return p.Compiler.files, expected
	}
	plain, old := output(false)
	mapped, want := output(true)
	if len(old) != 2 || len(want) != 2 || len(mapped) != len(plain)+1 {
		t.Fatal("different active map scope")
	}
	for path, body := range plain {
		if path == typedIRRustSourceMapPath || !bytes.Equal(body, mapped[path]) {
			t.Fatal("map changed active emitted body", path)
		}
	}
	m, err := typedIRRustSourceMapDecode(mapped[typedIRRustSourceMapPath])
	if err != nil || m.Scope != "emitted" || len(m.Ownership.Files) != len(plain) {
		t.Fatal("actual map source", err)
	}
	seen := map[string]bool{}
	for _, file := range m.Files {
		body := mapped[file.Path]
		if file.SHA256 != typedIRManualDigest(body) {
			t.Fatal("changed final actual mapped source")
		}
		for _, row := range file.Ranges {
			lines, ok := want[row.DeclarationID]
			if !ok {
				continue
			}
			if seen[row.DeclarationID] || row.Ownership != typedIRRustDiagnosticGeneratedBody || row.Start < 0 || row.End <= row.Start || row.End > len(body) {
				t.Fatal("different actual range")
			}
			if _, ok := old[row.DeclarationID]; !ok {
				t.Fatal("different active source identity")
			}
			for _, s := range lines {
				if bytes.Count(body[row.Start:row.End], []byte(s)) != 1 {
					t.Fatal("active local source row outside map range", s)
				}
			}
			seen[row.DeclarationID] = true
		}
	}
	if len(seen) != len(want) {
		t.Fatal("missing active local map owner")
	}
}
