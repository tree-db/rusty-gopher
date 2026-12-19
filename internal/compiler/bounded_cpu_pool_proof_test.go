package compiler

import (
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"testing"
)

func TestBoundedCPUJobProofShapes(t *testing.T) {
	const source = `package pilot
var shared uint64
func external(x uint64) uint64 { return x }
func recurrence(seed uint64) uint64 {
	x := seed + 1
	for i := range 7 { x = (x*5+uint64(i)+1) ^ (x>>1) }
	return x | 1
}
func parity(seed uint64) uint64 {
	a := seed + 11
	b := uint64(1)
	for i := range 5 {
		if (seed^uint64(i))&1 == 0 { b = b + a } else { b = b*3 + 1 }
		a = (a+uint64(i)) ^ (a>>2)
	}
	return (b<<1) | 1
}
func writes(seed uint64) uint64 { shared = seed; return seed }
func reads(seed uint64) uint64 { return seed + shared }
func calls(seed uint64) uint64 { return external(seed) }
func early(seed uint64) uint64 { if seed == 0 { return 1 }; return seed }
func many(seed uint64) uint64 { for range 4097 { seed = seed + 1 }; return seed }
func nested(seed uint64) uint64 { for range 2 {for range 2 {seed = seed + 1}}; return seed }
func unsafeDiv(seed uint64) uint64 { return 16 / seed }
func wideShift(seed uint64) uint64 { return seed << 64 }
func indirect(seed uint64) uint64 { p := &seed; return *p }
func escape(seed uint64, done chan uint64) uint64 { done <- seed; return seed }
func mutationClock(seed uint64) uint64 {
	for i := range 2 { i = 0; seed = seed + uint64(i) }; return seed
}`
	fs := token.NewFileSet()
	f, err := parser.ParseFile(fs, "jobs.go", source, 0)
	if err != nil {
		t.Fatal(err)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{}, Uses: map[*ast.Ident]types.Object{}}
	cfg := types.Config{}
	if _, err = cfg.Check("fixture.test/cpujobs", fs, []*ast.File{f}, info); err != nil {
		t.Fatal(err)
	}
	for _, d := range f.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		proof, got := proveBoundedCPUJob(info, fn)
		want := fn.Name.Name == "external" || fn.Name.Name == "recurrence" || fn.Name.Name == "parity"
		if got != want || got && (proof.function != info.Defs[fn.Name] || proof.maxSteps == 0 || proof.maxSteps > maxCPUJobSteps) {
			t.Errorf("%s: accepted=%v proof=%+v, want accepted=%v", fn.Name.Name, got, proof, want)
		}
	}
}

func TestProveReusableCPUQueues(t *testing.T) {
	valid := []cpuEpochEvent{{epochStart, 2}, {epochSend, 3}, {epochDrain, 3},
		{epochSend, 3}, {epochDrain, 3}, {epochClose, 1}, {epochJoin, 2}}
	if !proveReusableCPUEpochs(2, 2, 3, 3, 3, valid) || !proveReusableCPUEpochs(2, 2, 3, 4, 4, valid) {
		t.Fatal("exact and greater capacity should prove two batches (one reuse)")
	}
	idle := []cpuEpochEvent{{epochStart, 2}, {epochSend, 0}, {epochDrain, 0}, {epochClose, 1}, {epochJoin, 2}}
	if !proveReusableCPUEpochs(2, 1, 0, 0, 0, idle) || proveReusableCPUEpochs(0, 1, 0, 0, 0, idle) {
		t.Fatal("idle still requires joining exactly the workers it started")
	}
	for _, cap := range [][2]int{{2, 3}, {3, 2}, {129, 3}, {3, 129}} {
		if proveReusableCPUEpochs(2, 2, 3, cap[0], cap[1], valid) {
			t.Errorf("accepted bounds %v", cap)
		}
	}
	for _, tc := range []struct {
		i int
		e cpuEpochEvent
	}{
		{1, cpuEpochEvent{epochSend, 4}},  // extra first-batch work
		{2, cpuEpochEvent{epochDrain, 2}}, // draining too little
		{2, cpuEpochEvent{epochClose, 1}}, // premature close
		{3, cpuEpochEvent{epochSend, 4}},  // extra reused-batch work
		{5, cpuEpochEvent{epochSend, 1}},  // send instead of closing
		{6, cpuEpochEvent{epochJoin, 1}},  // nonjoined worker
	} {
		m := append([]cpuEpochEvent(nil), valid...)
		m[tc.i] = tc.e
		if proveReusableCPUEpochs(2, 2, 3, 3, 3, m) {
			t.Errorf("mutant unexpectedly proved: %v", m)
		}
	}
	m := append(append([]cpuEpochEvent(nil), valid...), cpuEpochEvent{epochSend, 1})
	if proveReusableCPUEpochs(2, 2, 3, 3, 3, m) {
		t.Fatal("accepted a send after close/join")
	}
}
