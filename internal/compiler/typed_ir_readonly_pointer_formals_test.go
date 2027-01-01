package compiler

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Authored neutral source with two by-value pointer handles that may
// alias the same record. The original Blackfriday donor is independently
// exercised by the separate exact ordinary command experiment.
const typedIRReadonlyPointerFormalAliasSource = `package main
type N struct { Parent,First,Last,Prev,Next *N; Value int }
func (n *N) detach(){
 if n.Prev!=nil{n.Prev.Next=n.Next}else if n.Parent!=nil{n.Parent.First=n.Next}
 if n.Next!=nil{n.Next.Prev=n.Prev}else if n.Parent!=nil{n.Parent.Last=n.Prev}
 n.Parent=nil
 n.Next=nil
 n.Prev=nil
}
func (n *N) add(child *N){
 child.detach()
 child.Parent=n
 if n.Last!=nil{
  n.Last.Next=child
  child.Prev=n.Last
  n.Last=child
 }else{
  n.First=child
  n.Last=child
 }
}
func (n *N) read() int { if n==nil{return -1};return n.Value }
func step(n *N) int {return n.Next.read()}
func main(){
 n,a,b:=&N{Value:4},&N{Value:5},&N{Value:7}
 n.add(a);n.add(b)
 println(n.First==a,n.Last==b,a.Next==b,b.Prev==a,step(a))
 a.detach()
 println(n.First==b,n.Last==b,b.Prev==nil,a.Parent==nil,a.Next==nil)
 b.detach()
 println(n.First==nil,n.Last==nil,b.Parent==nil)
 n.add(n)
 println(n.Parent==n,n.First==n,n.Last==n,n.Prev==nil,n.Next==nil)
 n.detach()
 println(n.Parent==nil,n.First==nil,n.Last==nil,n.Prev==nil,n.Next==nil)
 var nilN *N
 println(nilN.read())
}
`

func typedIRReadonlyPointerTestPlan(t *testing.T, source string) (*IRProgram, *typedIRInterfacePlanner, irRustEmitter, *typedIRReadonlyPointerFormalPlan) {
	t.Helper()
	p := typedIRStringIndexTestProgram(t, source)
	q, _, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || q == nil {
		t.Fatal("actual ordinary source", err)
	}
	e := irRustEmitter{p: p, interfaces: q}
	e.immediateSliceReads = newTypedIRImmediateSliceReadPlan(e)
	e.immediateFieldReads = newTypedIRImmediateFieldReadPlan(e)
	e.immediateFieldStores = newTypedIRImmediateFieldStorePlan(e)
	e.plainScalarEnabled = typedIRPlainScalarCommand(e)
	if !typedIRReadonlyPointerFormalScope(e) {
		t.Fatal("actual ordinary final profile")
	}
	return p, q, e, prepareTypedIRReadonlyPointerFormals(e)
}

func TestTypedIRReadonlyPointerFormalNativeAliasParity(t *testing.T) {
	typedIRNumericProductionParityExactSourceFirst(t, "example.invalid/ordinary-readonly-pointer-formal",
		func(*testing.T) string { return typedIRReadonlyPointerFormalAliasSource }, "",
		"true true true true 7\ntrue true true true true\ntrue true true\ntrue true true true true\ntrue true true true true\n-1\n")
}

func TestTypedIRReadonlyPointerFormalActualSamplesAndEmission(t *testing.T) {
	p, q, e, plan := typedIRReadonlyPointerTestPlan(t, typedIRReadonlyPointerFormalAliasSource)
	if plan == nil {
		t.Fatal("missing actual source carrier plan")
	}
	want := map[string][]int{"detach": {15}, "add": {7, 7}, "read": {2}, "step": {1}}
	seen := map[string]bool{}
	type spelling struct {
		shadow  string
		samples []string
	}
	rows := []spelling{}
	for _, f := range p.Functions {
		if f.Decl == nil || f.Decl.Name == nil {
			continue
		}
		name := f.Decl.Name.Name
		counts, ok := want[name]
		if !ok {
			if len(plan.frames[f]) != 0 {
				t.Fatal("unexpected private frame", name)
			}
			continue
		}
		ids := append([]IRSymbolID(nil), f.Params...)
		if f.Receiver != 0 {
			ids = append([]IRSymbolID{f.Receiver}, ids...)
		}
		if len(ids) != len(counts) || seen[name] || len(plan.frames[f]) != len(ids) {
			t.Fatal("different actual frame role census", name)
		}
		seen[name] = true
		e.fn = f
		e.readonlyPointerFormals = plan
		for j, id := range ids {
			a := plan.formal(e, id)
			if a == nil || len(a.samples) != counts[j] {
				t.Fatal("different actual formal sample count", name, j)
			}
			name := e.local(id)
			row := spelling{shadow: fmt.Sprintf("let mut %s = %s;\n", name, name)}
			for pid, s := range a.samples {
				local := e
				local.block = s.block
				local.instructionIndex = s.row
				expr, handled, err := local.memoryPlaceLoad(pid)
				if err != nil || !handled || expr != name+".clone()" {
					t.Fatal("different exact sampled Ptr", expr, err)
				}
				if _, handled, err := local.memoryPlace(pid); !handled || err == nil {
					t.Fatal("private header unexpectedly addressable")
				}
				row.samples = append(row.samples, e.value(s.load.Results[0])+" = "+expr+";\n")
			}
			rows = append(rows, row)
		}
	}
	if len(seen) != len(want) {
		t.Fatal("incomplete actual frame census", seen)
	}
	// A method's actual selectedReceiver Load span is the selector,
	// while its private source Place spans only the lexical receiver.
	// A same-typed copied receiver or span cannot borrow that proof.
	for _, f := range p.Functions {
		if f.Decl == nil || f.Decl.Name.Name != "add" {
			continue
		}
		var method typedIRReadonlyPointerSample
		var pid IRPlaceID
		for k, s := range plan.frames[f][f.Params[0]].samples {
			if s.load.Span != s.place.Span {
				method, pid = s, k
			}
		}
		if pid == 0 {
			t.Fatal("missing actual method-selector sample")
		}
		probe := e
		probe.fn = f
		probe.readonlyPointerFormals = nil
		pl := &f.Places[pid]
		old := pl.Symbol
		pl.Symbol = f.Receiver
		generic := verifyTypedIR(p)
		fresh := prepareTypedIRReadonlyPointerFormals(probe)
		pl.Symbol = old
		if generic != nil || fresh.raw(probe, f.Params[0]) != nil || fresh.raw(probe, f.Receiver) != nil {
			t.Fatal("copied method receiver borrowed carrier", generic)
		}
		op := &f.Blocks[method.block].Instrs[method.row]
		v := &f.Values[op.Results[0]]
		os, vs := op.Span, v.Span
		op.Span, v.Span = pl.Span, pl.Span
		generic = verifyTypedIR(p)
		fresh = prepareTypedIRReadonlyPointerFormals(probe)
		op.Span, v.Span = os, vs
		if generic != nil || fresh.raw(probe, f.Params[0]) != nil || verifyTypedIR(p) != nil {
			t.Fatal("copied method span borrowed carrier", generic)
		}
		if fresh = prepareTypedIRReadonlyPointerFormals(probe); fresh.raw(probe, f.Params[0]) == nil || fresh.raw(probe, f.Receiver) == nil {
			t.Fatal("actual method source failed restore")
		}
	}
	if err := emitTypedIR(p, q); err != nil {
		t.Fatal("actual product emission", err)
	}
	body := string(p.Compiler.files["src/go/main.rs"])
	for _, row := range rows {
		if strings.Count(body, row.shadow) != 1 {
			t.Fatal("actual measured lexical shadow not emitted", row.shadow)
		}
		for _, s := range row.samples {
			if strings.Count(body, s) != 1 {
				t.Fatal("actual sampled Ptr clone missing", s)
			}
		}
	}
}

const typedIRReadonlyPointerFormalAdverseSource = `package main
type N struct { Next *N; Value int }
func (n *N) detach(){n.Next=nil}
func put(a,b *N){a.Next=b}
func addressed(a *N){p:=&a;*p=&N{};a.Value++}
func rebound(a *N){a=&N{};a.Value++}
func retained(a *N)func(){return a.detach}
func captured(a *N)int{f:=func()int{return a.Value};return f()}
func returned(a *N)*N{return a}
func main(){
 a,b:=&N{Value:3},&N{}
 put(a,b);addressed(a);rebound(a)
 f:=retained(a);f();println(captured(a),returned(a).Value)
}
`

func TestTypedIRReadonlyPointerFormalAdverseSourceAndCopies(t *testing.T) {
	p, _, e, plan := typedIRReadonlyPointerTestPlan(t, typedIRReadonlyPointerFormalAdverseSource)
	if plan == nil {
		t.Fatal("missing positive control")
	}
	var put *IRFunction
	for _, f := range p.Functions {
		if f.Decl == nil || f.Decl.Name == nil {
			continue
		}
		switch f.Decl.Name.Name {
		case "put":
			put = f
		case "addressed", "rebound", "retained", "captured", "returned":
			if len(plan.frames[f]) != 0 {
				t.Fatal("unproved lexical storage acquired carrier", f.Decl.Name.Name)
			}
		}
	}
	if put == nil || len(put.Params) != 2 || len(plan.frames[put]) != 2 {
		t.Fatal("missing two exact same-type formals")
	}
	e.fn = put
	e.readonlyPointerFormals = plan
	first, second := plan.formal(e, put.Params[0]), plan.formal(e, put.Params[1])
	if first == nil || second == nil || first.typ != second.typ || len(first.samples) != 1 || len(second.samples) != 1 {
		t.Fatal("different actual same-type sample census")
	}
	for pid, s := range first.samples {
		pl := &put.Places[pid]
		old := pl.Symbol
		pl.Symbol = put.Params[1]
		generic := verifyTypedIR(p)
		probe := e
		probe.readonlyPointerFormals = nil
		fresh := prepareTypedIRReadonlyPointerFormals(probe)
		local := e
		local.block = s.block
		local.instructionIndex = s.row
		_, handled, stale := local.memoryPlaceLoad(pid)
		pl.Symbol = old
		restored := prepareTypedIRReadonlyPointerFormals(probe)
		if generic != nil || fresh.raw(e, put.Params[0]) != nil || fresh.raw(e, put.Params[1]) != nil || !handled || stale == nil || restored.raw(e, put.Params[0]) == nil || restored.raw(e, put.Params[1]) == nil || verifyTypedIR(p) != nil {
			t.Fatal("same-type copied lexical retarget did not refuse and restore", generic, stale)
		}
	}
}

func TestTypedIRReadonlyPointerFormalMappedPlainActiveInverse(t *testing.T) {
	type expectedFrame struct {
		path, goFile, goSHA, id string
		start, end              int
		rows                    []string
	}
	output := func(mapped bool) (map[string][]byte, map[string]expectedFrame) {
		t.Helper()
		p, q, e, plan := typedIRReadonlyPointerTestPlan(t, typedIRReadonlyPointerFormalAliasSource)
		if plan == nil || len(plan.frames) != 4 {
			t.Fatal("actual mapped/plain carrier demand absent")
		}
		want := map[string]expectedFrame{}
		for f, slots := range plan.frames {
			if len(slots) == 0 {
				t.Fatal("missing actual private frame carrier")
			}
			original, err := typedIRDiagnosticInstanceForFunction(q.familyBindings, f)
			if err != nil || original.DeclarationID == "" || original.ManualOwned || original.Span.File != f.File {
				t.Fatal("missing actual source mapping owner", err)
			}
			if _, dup := want[original.DeclarationID]; dup {
				t.Fatal("duplicate original map identity")
			}
			src := p.Files[f.File]
			x := expectedFrame{path: "src/go/" + strings.TrimSuffix(src.Path, ".go") + ".rs", goFile: src.Path, goSHA: typedIRManualDigest(src.Source), id: original.DeclarationID, start: original.Span.Start, end: original.Span.End}
			e.fn = f
			for id, slot := range slots {
				v := e.local(id)
				x.rows = append(x.rows, fmt.Sprintf("let mut %s = %s;\n", v, v))
				for _, sample := range slot.samples {
					x.rows = append(x.rows, e.value(sample.load.Results[0])+" = "+v+".clone();\n")
				}
			}
			want[x.id] = x
		}
		if mapped {
			capture, err := newTypedIRRustSourceMapCapture(p, q.familyBindings)
			if err != nil {
				t.Fatal(err)
			}
			if err = emitTypedIR(p, q, capture); err != nil {
				t.Fatal("actual mapped carrier emission", err)
			}
		} else if err := emitTypedIR(p, q); err != nil {
			t.Fatal("actual plain carrier emission", err)
		}
		for _, x := range want {
			for _, row := range x.rows {
				if bytes.Count(p.Compiler.files[x.path], []byte(row)) != 1 {
					t.Fatal("actual emitted carrier not selected", x.id, row)
				}
			}
		}
		return p.Compiler.files, want
	}
	plain, want := output(false)
	mapped, mappedWant := output(true)
	if len(want) != len(mappedWant) || len(mapped) != len(plain)+1 {
		t.Fatal("different actual optional mapped/plain outputs")
	}
	for path, body := range plain {
		if path == typedIRRustSourceMapPath || !bytes.Equal(body, mapped[path]) {
			t.Fatal("mapped mode changed actual active carrier bytes", path)
		}
	}
	raw := mapped[typedIRRustSourceMapPath]
	m, err := typedIRRustSourceMapDecode(raw)
	if err != nil || m.Scope != "emitted" || len(m.Ownership.Files) != len(plain) {
		t.Fatal("different actual map ownership", err)
	}
	seen := map[string]bool{}
	for _, file := range m.Files {
		body := mapped[file.Path]
		if file.SHA256 != typedIRManualDigest(body) {
			t.Fatal("different actual final mapped counterpart")
		}
		for _, row := range file.Ranges {
			x, ok := mappedWant[row.DeclarationID]
			if !ok {
				continue
			}
			if seen[x.id] || row.Ownership != typedIRRustDiagnosticGeneratedBody || file.Path != x.path ||
				row.GoFile != x.goFile || row.GoSHA256 != x.goSHA || row.GoStart != x.start || row.GoEnd != x.end ||
				row.Start < 0 || row.End <= row.Start || row.End > len(body) {
				t.Fatal("different actual active source range", x.id)
			}
			old, ok := want[x.id]
			if !ok || old.path != x.path || old.goSHA != x.goSHA || old.start != x.start || old.end != x.end {
				t.Fatal("different plain/mapped original owner", x.id)
			}
			for _, line := range x.rows {
				if bytes.Count(body[row.Start:row.End], []byte(line)) != 1 {
					t.Fatal("actual active carrier outside its exact original range", x.id, line)
				}
			}
			seen[x.id] = true
		}
	}
	if len(seen) != len(mappedWant) {
		t.Fatal("unmapped active private carrier frame", seen)
	}
	root := t.TempDir()
	for path, body := range mapped {
		name := filepath.Join(root, filepath.FromSlash(path))
		if err = os.MkdirAll(filepath.Dir(name), 0o700); err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(name, body, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	checked, actual, err := typedIRReadRustSourceMap(root)
	if err != nil || len(checked.Files) != len(m.Files) || len(actual) != len(mapped) {
		t.Fatal("different actual physical mapped source inverse", err)
	}
	for path, body := range actual {
		if !bytes.Equal(body, mapped[path]) {
			t.Fatal("changed physical mapped source", path)
		}
	}
	var path string
	for _, x := range mappedWant {
		path = x.path
		break
	}
	name := filepath.Join(root, filepath.FromSlash(path))
	changed := append(append([]byte(nil), mapped[path]...), []byte("// changed after map\n")...)
	if err = os.WriteFile(name, changed, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, _, err = typedIRReadRustSourceMap(root); err == nil {
		t.Fatal("stale actual mapped private frame accepted")
	}
	body, err := os.ReadFile(name)
	if err != nil || !bytes.Equal(body, changed) {
		t.Fatal("stale mapped source changed on refusal")
	}
	if err = os.WriteFile(name, mapped[path], 0o600); err != nil {
		t.Fatal(err)
	}
	if _, again, err := typedIRReadRustSourceMap(root); err != nil || !bytes.Equal(again[path], mapped[path]) {
		t.Fatal("exact restored mapped carrier source refused", err)
	}
}
