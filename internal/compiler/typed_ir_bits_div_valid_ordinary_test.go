package compiler

import "testing"

// Independent ordinary valid Div64 input: exact checked constants and a
// separate immutable formal guard. Every actual caller uses hi < d and
// a positive divisor. This does not admit unproved callers or FastDiv.
const typedIRBitsDiv64OrdinaryProductionProgram = `package main
import "math/bits"
func quotient(hi,lo,d uint64)(uint64,uint64,bool){
    if hi<d {
        q,r:=bits.Div64(hi,lo,d)
        return q,r,true
    }
    return 0,0,false
}
func line(hi,lo,d uint64){q,r,ok:=quotient(hi,lo,d);println(q,r,ok)}
func main(){
    line(0,0,1)
    line(0,18446744073709551615,3)
    line(2,9,3)
    line(18446744073709551614,18446744073709551615,18446744073709551615)
    line(1,0,2)
    line(0,18446744073709551615,18446744073709551615)
    q0,r0:=bits.Div64(1,7,4);println(q0,r0,true)
    q1,r1:=bits.Div64(0,17,5);println(q1,r1,true)
    q2,r2:=bits.Div64(7,123,9);println(q2,r2,true)
}
`
const typedIRBitsDiv64OrdinaryExpectedStderr = `0 0 true
6148914691236517205 0 true
12297829382473034413 2 true
18446744073709551615 18446744073709551614 true
9223372036854775808 0 true
1 0 true
4611686018427387905 3 true
3 2 true
14347467612885206826 1 true
`

func TestTypedIRBitsDiv64OrdinaryProductionParity(t *testing.T) {
    typedIRNumericProductionParityExactSourceFirst(t, "example.invalid/ordinary-div64-valid", func(*testing.T) string {
        return typedIRBitsDiv64OrdinaryProductionProgram
    }, "", typedIRBitsDiv64OrdinaryExpectedStderr)
}
