package compiler

import (
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Existing canonical ParseUint's native returned family is sampled
// before a cross-block Println. A later unchecked formal assignment
// must not taint that one actual earlier sample.
const typedIRFmtLocalErrorCallWriteProgram = `package main

import (
	"fmt"
	"strconv"
)

func show(input string, later error) {
	other := later
	_ = other
	var err error
	_, err = strconv.ParseUint(input, 10, 64)
	_ = err
	if err != nil {
		fmt.Println(err)
	}
	err = later
	if err != nil {
		println("late")
	}
}

func main() {
	show("broken", nil)
	_, later := strconv.ParseUint("later", 10, 64)
	show("18446744073709551616", later)
}
`

func TestTypedIRFmtLocalErrorCallWriteNativeReturnParity(t *testing.T) {
	const stdout = "strconv.ParseUint: parsing \"broken\": invalid syntax\n" +
		"strconv.ParseUint: parsing \"18446744073709551616\": value out of range\n"
	typedIRNumericProductionParityExactSourceFirst(t, "example.invalid/ordinary-fmt-local-error-call",
		func(*testing.T) string { return typedIRFmtLocalErrorCallWriteProgram }, stdout, "late\n")
}

func TestTypedIRFmtLocalErrorCallWriteAdjacentRefusal(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	needle := "\tif err != nil {\n\t\tfmt.Println(err)"
	if strings.Count(typedIRFmtLocalErrorCallWriteProgram, needle) != 1 { t.Fatal("missing exact original sample") }
	// Valid source: a second, conditionally reaching formal write BEFORE
	// the actual formatter destroys the unique preceding store.
	source := strings.Replace(typedIRFmtLocalErrorCallWriteProgram, needle,
		"\tif later != nil { err = later }\n"+needle, 1)
	dir := typedIRScalarBinarySearchFixture(t, source)
	native := filepath.Join(t.TempDir(), "stock-native")
	if _, err := typedIRGoOutput(dir, "build", "-p=1", "-buildvcs=false", "-o", native, "."); err != nil {
		t.Fatal("adjacent source is not stock Go valid", err)
	}
	if info, err := os.Lstat(native); err != nil || !info.Mode().IsRegular() {
		t.Fatal("missing compile-only native control", err)
	}
	out := filepath.Join(t.TempDir(), "generated")
	var recovered any
	func() { defer func() { recovered = recover() }(); _ = runTypedIR(dir, ".", out, "none", "", "omit") }()
	reject, ok := recovered.(Reject)
	if !ok || reject.Code != "typed-ir-unsupported" ||
		reject.Detail != "native fmt dynamic value from escaped/nonlocal storage is not yet proved" {
		t.Fatalf("different adjacent first refusal: %#v", recovered)
	}
	if _, err := os.Lstat(out); !os.IsNotExist(err) {
		t.Fatal("adjacent refused source generated output", err)
	}
}

func TestTypedIRFmtLocalErrorCallWriteCopiedSink(t *testing.T) {
	typedIRErrorsJoinRequireOrdinaryProfile(t, false)
	p := readableStraightActualSource(t, typedIRFmtLocalErrorCallWriteProgram)
	q, _, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || q == nil { t.Fatal("actual ordinary checked source", err) }
	f := readableStraightActualFunction(t, p, "show")
	var call IRInstr
	var plan *typedIRStdCallPlan
	matches := 0
	for _, block := range f.Blocks {
		for _, op := range block.Instrs {
			if op.Op != IRCall || op.Symbol == 0 { continue }
			next, e := q.standardInterfaceCall(op.Symbol)
			if e != nil { t.Fatal(e) }
			if next != nil && next.kind == typedIRStdPrintln {
				matches++; call, plan = op, next
			}
		}
	}
	if matches != 1 { t.Fatal("missing actual direct formatter site") }
	proof, err := q.nativeFmtDomainCensus(f)
	if err != nil { t.Fatal(err) }
	proof.plan = plan
	actual := proof.directPrintlnLocalErrorLoad(call)
	if actual == 0 { t.Fatal("missing actual direct formatter load certificate") }
	pack := proof.defs[call.Inputs[0]]
	if len(pack.Inputs) != 1 { t.Fatal("different actual one-value pack") }
	bid := pack.Inputs[0]
	box := proof.defs[bid]
	if len(box.Inputs) != 1 || box.Inputs[0] != actual { t.Fatal("different actual one-box source") }
	// Two dominating discarded error samples already exist in the same
	// actual function: the distinct other local and this same err local.
	// Each has zero initial physical uses. Retargeting the sole box gives
	// exactly one use, so rejection cannot be due to a duplicated guard use.
	loads := map[string]IRValueID{}
	for _, block := range f.Blocks {
		for _, op := range block.Instrs {
			if op.Op != IRLoad || len(op.Places) != 1 || len(op.Results) != 1 ||
				op.Span.File != call.Span.File || op.Span.Start >= call.Span.Start ||
				proof.uses[op.Results[0]] != 0 { continue }
			pid := op.Places[0]
			if pid == 0 || int(pid) >= len(f.Places) { continue }
			place := f.Places[pid]
			if place.Kind != IRPlaceSymbol || place.Symbol == 0 || int(place.Symbol) >= len(p.Symbols) { continue }
			obj, ok := p.Symbols[place.Symbol].Object.(*types.Var)
			if !ok || obj == nil || !types.Identical(obj.Type(), types.Universe.Lookup("error").Type()) ||
				(obj.Name() != "other" && obj.Name() != "err") { continue }
			if loads[obj.Name()] != 0 { t.Fatal("different actual earlier load roster", obj.Name()) }
			loads[obj.Name()] = op.Results[0]
		}
	}
	if loads["other"] == 0 || loads["err"] == 0 || loads["other"] == loads["err"] ||
		loads["err"] == actual || loads["other"] == actual {
		t.Fatal("missing two distinct actual discarded dominating error loads")
	}
	actualLoad := proof.defs[actual]
	if len(actualLoad.Places) != 1 || proof.uses[actual] != 1 { t.Fatal("different exact original load") }
	actualSlot := f.Places[actualLoad.Places[0]].Symbol
	for _, name := range []string{"other", "err"} {
		load := proof.defs[loads[name]]
		if len(load.Places) != 1 || load.Span == actualLoad.Span ||
			(f.Places[load.Places[0]].Symbol == actualSlot) != (name == "err") {
			t.Fatal("earlier discarded load does not distinguish source span and owner", name)
		}
	}
	var blockID IRBlockID
	row := -1
	for _, block := range f.Blocks {
		for j, op := range block.Instrs {
			if op.Op == IRBox && len(op.Results) == 1 && op.Results[0] == bid {
				if row >= 0 { t.Fatal("different actual box definition roster") }
				blockID, row = block.ID, j
			}
		}
	}
	if blockID == 0 || row < 0 { t.Fatal("missing actual pack box") }
	original := f.Blocks[blockID].Instrs[row]
	for _, name := range []string{"other", "err"} {
		t.Run(name, func(t *testing.T) {
			changed := typedIRInterfaceInventoryCloneInstruction(original)
			changed.Inputs[0] = loads[name]
			f.Blocks[blockID].Instrs[row] = changed
			defer func() { f.Blocks[blockID].Instrs[row] = original }()
			if err := verifyTypedIR(p); err != nil { t.Fatal("copied same-type operand did not retain ordinary IR shape", err) }
			d, err := q.nativeFmtDomainCensus(f)
			if err != nil { t.Fatal(err) }
			d.plan = plan
			if d.uses[loads[name]] != 1 || d.uses[actual] != 0 {
				t.Fatal("copied operand did not preserve sole-use proof prerequisite", name)
			}
			if d.directPrintlnLocalErrorLoad(call) != 0 {
				t.Fatal("copied earlier error load gained source-specific direct formatter certificate")
			}
		})
	}
	restored, err := q.nativeFmtDomainCensus(f)
	if err != nil { t.Fatal(err) }
	restored.plan = plan
	if restored.directPrintlnLocalErrorLoad(call) != actual || verifyTypedIR(p) != nil {
		t.Fatal("restored actual direct source load")
	}
}
