package compiler

import "testing"

func TestTypedIRRuneSliceReadConversionRequiresCheckedObserver(t *testing.T) {
	const v, result IRValueID = 1, 2
	op := IRInstr{Op: IRConvert, Inputs: []IRValueID{v}, Results: []IRValueID{result}}
	f := &IRFunction{Values: make([]IRValue, 3), Places: []IRPlace{{}},
		Blocks: []IRBlock{{}, {Instrs: []IRInstr{op}}}}
	if typedIRRuneSliceReadUses(f, v) || typedIRRuneSliceReadUsesWithConversion(f, v, func(IRInstr) bool { return false }) {
		t.Fatal("unproved conversion admitted a capacity-sensitive value")
	}
	approved := func(got IRInstr) bool { return got.Op == IRConvert && len(got.Results) == 1 && got.Results[0] == result }
	if !typedIRRuneSliceReadUsesWithConversion(f, v, approved) {
		t.Fatal("checked direct conversion did not consume the private value")
	}
	f.Blocks = append(f.Blocks, IRBlock{Instrs: []IRInstr{{Op: IRCap, Inputs: []IRValueID{v}}}})
	if typedIRRuneSliceReadUsesWithConversion(f, v, approved) {
		t.Fatal("approved consumption masked another capacity observer")
	}
}
