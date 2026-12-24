package compiler

import (
    "go/types"
    "testing"
)
func TestTypedIRFmtOrdinaryAggregateDomain(t *testing.T){
    p,_:=typedIRInterfaceCheck(t,"example/aggregate_default",`package aggregate_default
type Row struct { A int; B [2]string; C []float64; hidden map[string]uint }
type Text int
func (x Text) String() string { return "custom" }
type Nested struct { Value Text }
type Recursive []Recursive
`)
    if !typedIRFmtOrdinaryAggregateSupported(p.Scope().Lookup("Row").Type()){t.Fatal("ordinary recursively typed record/array/slice/map refused")}
    if typedIRFmtOrdinaryAggregateSupported(p.Scope().Lookup("Nested").Type()){t.Fatal("unimplemented nested Stringer admitted")}
    if typedIRFmtOrdinaryAggregateSupported(p.Scope().Lookup("Recursive").Type()){t.Fatal("recursive aggregate admitted")}
    if typedIRFmtOrdinaryAggregateSupported(types.NewMap(types.Typ[types.Float64],types.Typ[types.Int])){t.Fatal("unimplemented float map ordering admitted")}
    if typedIRFmtOrdinaryAggregateSupported(types.NewSlice(types.Universe.Lookup("any").Type())){t.Fatal("unimplemented dynamic child domain admitted")}
    if !typedIRFmtOrdinaryAggregateSpec(nil)||!typedIRFmtOrdinaryAggregateSpec(&typedIRFmtSpec{verb:'v',width:-1,precision:-1})||
        !typedIRFmtOrdinaryAggregateSpec(&typedIRFmtSpec{verb:'v',flags:irFmtPlus,width:-1,precision:-1}){t.Fatal("ordinary aggregate default field-mode refused")}
    if typedIRFmtOrdinaryAggregateSpec(&typedIRFmtSpec{verb:'q',width:-1,precision:-1})||
        typedIRFmtOrdinaryAggregateSpec(&typedIRFmtSpec{verb:'v',width:4,precision:-1})||
        typedIRFmtOrdinaryAggregateSpec(&typedIRFmtSpec{verb:'v',flags:irFmtSharp,width:-1,precision:-1}){t.Fatal("unimplemented aggregate directive admitted")}
}
