package compiler

import "testing"

// Complete ordinary dynamic error method discovery witness. Cut occurs
// only inside the concrete Unwrap method; main's live Index is the
// already-proved source owner before dynamic expansion. This is an
// acceptance probe, not provisional import or emitter authority.
func TestTypedIRStockStringsCutDeferredMethodFreshSourceFirst(t *testing.T){
 const source=`package main
import("errors";"strings")
type wrapped struct{text string; inner error}
func(w wrapped) Error()string{return w.text}
func(w wrapped) Unwrap()error{
    _,tail,found:=strings.Cut(w.text,":")
    if found&&tail=="allow"{return w.inner}
    return nil
}
func unwrap(text string,target error)error{
    return errors.Unwrap(wrapped{text:text,inner:target})
}
func main(){
    target:=errors.New("target")
    println("index",strings.Index("tag:allow",":"))
    println("allow",unwrap("tag:allow",target)==target)
    println("deny",unwrap("tag:deny",target)==nil)
    println("missing",unwrap("allow",target)==nil)
    println("first-separator",unwrap("tag:allow:later",target)==nil)
}
`
 const expected="index 3\nallow true\ndeny true\nmissing true\nfirst-separator true\n"
 typedIRNumericProductionParityExactSourceFirst(t,"example.invalid/ordinary-stock-cut-deferred-method-fresh",func(t *testing.T)string{return source},"",expected)
}
