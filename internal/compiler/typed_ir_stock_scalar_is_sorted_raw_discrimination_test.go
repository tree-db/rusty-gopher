package compiler

import "testing"

// Raw invalid-byte pair specifically distinguishes lexicographic byte
// ordering from a lossy UTF-8 conversion (both would become U+FFFD).
const typedIRDirectScalarIsSortedRawDiscriminationProgram=`package main
import "slices"
type RawKey string
type RawKeys []RawKey
func genericSorted[S ~[]E,E ~string](x S)bool{return slices.IsSorted(x)}
func main(){
    backing:=RawKeys{"a","\xff","\xfe","z"}
    view:=backing[1:3]
    println(1,len(view),cap(view),view==nil,slices.IsSorted(view),genericSorted(view))
    slices.IsSorted(view)
}
`

func TestTypedIRDirectScalarIsSortedRawDiscriminationParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-scalar-is-sorted-raw-discrimination",typedIRDirectScalarIsSortedRawDiscriminationProgram,1)
}
