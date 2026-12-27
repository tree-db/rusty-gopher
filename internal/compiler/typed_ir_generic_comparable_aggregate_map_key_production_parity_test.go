package compiler

import "testing"

// A distinct fresh ordinary production witness for concrete generic
// aggregate map keys. Each row is printed only after its independently
// expected equal-key, copy, mutation, alias and removal facts hold.
func TestTypedIRGenericComparableAggregateMapKeyProductionParity(t *testing.T){
    const fixture=`package main
type Route[T comparable] struct {
    pair [2]T
    lane int
}
func examine[T comparable](label string,a,b,c T) {
    original:=Route[T]{pair:[2]T{a,b},lane:7}
    table:=make(map[Route[T]]int)
    table[original]=19
    saved:=original
    original.pair[1]=c
    table[original]=23
    prior,presentPrior:=table[saved]
    changed,presentChanged:=table[original]
    if a!=b&&b!=c&&saved.pair[1]==b&&original.pair[1]==c&&
        presentPrior&&prior==19&&presentChanged&&changed==23&&len(table)==2 {
        println(label,"distinct copied keys")
    }
    equivalent:=Route[T]{pair:[2]T{a,b},lane:7}
    alias:=table
    alias[equivalent]=31
    revised,presentRevised:=table[saved]
    distinct,presentDistinct:=alias[original]
    if saved==equivalent&&presentRevised&&revised==31&&
        presentDistinct&&distinct==23&&len(table)==2&&len(alias)==2 {
        println(label,"equal key updates shared table")
    }
    newLane:=original
    newLane.lane=8
    absent,foundLane:=table[newLane]
    delete(alias,saved)
    removed,foundRemoved:=table[equivalent]
    retained,foundRetained:=alias[original]
    if !foundLane&&absent==0&&!foundRemoved&&removed==0&&
        foundRetained&&retained==23&&len(table)==1&&len(alias)==1&&
        original.lane==7&&newLane.lane==8 {
        println(label,"field mutation and alias removal")
    }
}
func main(){
    examine("integer",5,9,12)
    examine("string","first","middle","last")
}
`
    // Exactly six guarded rows: each of the three distinct facts must
    // hold independently for integer and string concrete selections.
    typedIRNumericProductionParity(t,"example.test/genericaggregatekeyparity",fixture,6)
}
