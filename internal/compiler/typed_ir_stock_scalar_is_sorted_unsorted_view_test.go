package compiler

import "testing"

// Distinct first unsorted nonzero-offset view coverage requested by
// review. Both direct and generic comparisons see the same exact view,
// excluding two outside values; no previous dedicated fixture replay.
const typedIRDirectScalarIsSortedUnsortedViewParityProgram=`package main
import "slices"
type ReachabilityKey string
type Keys []ReachabilityKey
type Ordered interface{~string|~uint64}
func genericSorted[S ~[]E,E Ordered](x S)bool{return slices.IsSorted(x)}
func main(){
    keyBacking:=Keys{"a","b","a","c","d"}
    keys:=keyBacking[1:4]
    println(1,len(keys),cap(keys),keys==nil,slices.IsSorted(keys),genericSorted(keys))
    slices.IsSorted(keys)
    numberBacking:=[]uint64{0,9223372036854775808,1,18446744073709551615,18446744073709551615}
    numbers:=numberBacking[1:4]
    println(2,len(numbers),cap(numbers),numbers==nil,slices.IsSorted(numbers),genericSorted(numbers))
    slices.IsSorted(numbers)
}
`

func TestTypedIRDirectScalarIsSortedUnsortedViewParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-scalar-is-sorted-unsorted-view",typedIRDirectScalarIsSortedUnsortedViewParityProgram,2)
}
