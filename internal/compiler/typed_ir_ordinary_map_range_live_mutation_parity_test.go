package compiler

import "testing"

// Order-independent fresh production witness. The first observed key
// determines which different existing entry is removed. No new map
// entry is inserted while ranging, so permitted Go iteration orders
// all give the same observations.
func TestTypedIROrdinaryMapRangeLiveMutationParity(t *testing.T) {
    const fixture = `package main
func main() {
    m := map[int]int{1:10, 2:20, 3:30, 4:40}
    alias := m
    seen := make(map[int]bool)
    first, drop, count := 0, 0, 0
    valid := true
    for k,v := range m {
        if k < 1 || k > 4 || seen[k] { valid = false }
        seen[k] = true
        count++
        if count == 1 {
            first = k
            if v != k*10 { valid = false }
            drop = k%4+1
            alias[1] = 101
            alias[2] = 102
            alias[3] = 103
            alias[4] = 104
            delete(alias,drop)
            m = map[int]int{9:90}
        } else {
            if k == drop || v != 100+k { valid = false }
        }
    }
    _,removed := alias[drop]
    if valid && first >= 1 && first <= 4 && seen[first] && !seen[drop] &&
        first != drop && count == 3 && len(seen) == 3 && !removed &&
        len(alias) == 3 && alias[first] == 100+first &&
        len(m) == 1 && m[9] == 90 {
        println("live range mutation",count,len(alias),len(m))
    }
}
`
    typedIRNumericProductionParity(t, "example.test/ordinary-map-range-live-mutation", fixture, 1)
}
