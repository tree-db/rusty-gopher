package compiler

import (
    "go/token"
    "go/types"
    "strings"
    "testing"
)

// Independent no-defer ordinary programs, not an application or SDK
// identity rule. Both actual typed production source admission and
// Go-free Rust debug/release execution must preserve Go semantics.
func TestTypedIRPlainPanicCallbackFreeCompositionSourceFirst(t *testing.T){
    const normal = `package main
import("fmt";"math";"strings")
func apply[T any,R any](f func(T)R,v T)R{return f(v)}
func main(){
    lower:=apply(strings.ToLower,"Ä")
    if !strings.EqualFold(lower,"ä"){panic("case mismatch")}
    floats:=[]float64{1,math.NaN()}
    text:=fmt.Sprintf("%v|%q|%v|%d",floats,[]string{lower,"\xff"},[]int{2,3},7)
    println(text)
    if text!="[1 NaN]|[\"ä\" \"\\xff\"]|[2 3]|7"{panic(fmt.Sprintf("got %q, want %q",text,"expected"))}
}
`
    const fatal = `package main
import("fmt";"math";"strings")
func apply[T any,R any](f func(T)R,v T)R{return f(v)}
func main(){
    lower:=apply(strings.ToLower,"Ä")
    println("before",strings.EqualFold(lower,"ä"))
    panic(fmt.Sprintf("%v|%q|%v|%d",[]float64{1,math.NaN()},[]string{lower,"\xff"},[]int{2,3},7))
}
`
    typedIRNumericProductionParityExactSourceFirst(t,"example.test/panic-callback-free-composition/normal",func(*testing.T)string{return normal},"","[1 NaN]|[\"ä\" \"\\xff\"]|[2 3]|7\n")
    stderr:="before true\npanic: [1 NaN]|[\"ä\" \"\\xff\"]|[2 3]|7\n"
    typedIRNumericProductionParityCheckedSourceMode(t,"example.test/panic-callback-free-composition/fatal",fatal,nil,2,"",&stderr,true,
        typedIRNumericFatalObservation{markers:[]string{
            "crate::typed_ir_runtime::write_bytes(&go_panic_message)",
            "crate::go_native_string_case::to_lower",
            "crate::go_native_string_case::equal_fold",
        }})
}

func TestTypedIRPlainPanicCallbackFreeCompositionShapeAndAdjacent(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    pkg:=types.NewPackage("example.invalid/nominal","nominal")
    named:=types.NewNamed(types.NewTypeName(token.NoPos,pkg,"Named",nil),types.Typ[types.String],nil)
    for _,row:=range []struct{typ types.Type;ok bool}{
        {types.Typ[types.String],true},{types.NewSlice(types.Typ[types.Float64]),true},
        {types.Typ[types.UntypedInt],false},{named,false},{types.NewSlice(named),false},
        {types.NewSlice(types.NewSlice(types.Typ[types.String])),false},
        {types.NewPointer(types.Typ[types.Int]),false},{types.NewMap(types.Typ[types.String],types.Typ[types.Int]),false},
        {types.NewSlice(types.Universe.Lookup("any").Type()),false},
    }{
        _,_,ok:=typedIRPlainPanicSimpleFmtType(row.typ)
        if ok!=row.ok{t.Fatal("different callback-free plain format type",row.typ)}
    }
    for _,row:=range []struct{name,source string}{
        {"hook",`package main
import "fmt"
type Word struct{}
func(Word)String()string{return "hook"}
func main(){panic(fmt.Sprintf("%v",Word{}))}
`},
        {"pending-defer",`package main
import "fmt"
func main(){defer func(){println("pending")}();panic(fmt.Sprintf("%v",[]int{1}))}
`},
        {"unselected-strings",`package main
import("fmt";"strings")
func main(){println(strings.Index("abc","a"));panic(fmt.Sprintf("%v",[]int{1}))}
`},
    }{
        t.Run(row.name,func(t *testing.T){
            p:=readableStraightActualSource(t,row.source)
            q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
            if err==nil&&q!=nil{err=emitTypedIR(p,q)}
            if err==nil||!strings.Contains(err.Error(),"requires the unwind owner"){t.Fatal("different unproved adjacent no-unwind composition boundary",err)}
        })
    }
}
