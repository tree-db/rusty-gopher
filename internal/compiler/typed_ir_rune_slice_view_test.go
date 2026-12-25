package compiler

import "testing"

func TestTypedIRRuneSliceViewsRefuseHeaderObservers(t *testing.T) {
	const v, other, result IRValueID = 1, 2, 3
	const index IRPlaceID = 1
	p := IRPlace{ID: index, Kind: IRPlaceIndex, Base: v, Index: other}
	for _, tc := range []struct {
		name  string
		op    IRInstr
		place IRPlace
		ret   []IRValueID
		want  bool
	}{
		{name: "direct load", place: p, op: IRInstr{Op: IRLoad, Places: []IRPlaceID{index}, Results: []IRValueID{result}}, want: true},
		{name: "length", op: IRInstr{Op: IRLen, Inputs: []IRValueID{v}}, want: true},
		{name: "scalar range", op: IRInstr{Op: IRRangeInit, Inputs: []IRValueID{v}}, want: true},
		{name: "capacity", op: IRInstr{Op: IRCap, Inputs: []IRValueID{v}}},
		{name: "append", op: IRInstr{Op: IRAppend, Inputs: []IRValueID{v, other}}},
		{name: "retained header", op: IRInstr{Op: IRStore, Inputs: []IRValueID{v}}},
		{name: "escape to callee", op: IRInstr{Op: IRCall, Inputs: []IRValueID{v}}},
		{name: "escape by return", op: IRInstr{Op: IRLen, Inputs: []IRValueID{v}}, ret: []IRValueID{v}},
		{name: "indirect value capture", op: IRInstr{Op: IRCall, Callee: v}},
		{name: "element mutation", place: p, op: IRInstr{Op: IRStore, Places: []IRPlaceID{index}, Inputs: []IRValueID{other}}},
		{name: "element address", place: p, op: IRInstr{Op: IRAddress, Places: []IRPlaceID{index}}},
		{name: "slice view", op: IRInstr{Op: IRSliceView, Inputs: []IRValueID{v, other}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			f := &IRFunction{
				Values: make([]IRValue, 4),
				Places: []IRPlace{{}, tc.place},
				Blocks: []IRBlock{{}, {Instrs: []IRInstr{tc.op}, Term: IRTerminator{Inputs: tc.ret}}},
			}
			if got := typedIRRuneSliceReadUses(f, v); got != tc.want {
				t.Fatalf("use proof %v, want %v", got, tc.want)
			}
		})
	}
}
