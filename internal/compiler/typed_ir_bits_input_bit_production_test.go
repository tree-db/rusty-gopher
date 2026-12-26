package compiler

import "testing"

// An independent boundary fixture for the second Add/Sub flag only.
// max+0 has no first-step carry, but +1 carries; 7-7 has no first-step
// borrow, but -1 borrows. All three unsigned widths use those same
// documented input-bit boundaries.
const typedIRBitsInputBitProductionProgram = `package main
import "math/bits"
func measure(w,v,c uint,a,b,d uint32,x,y,e uint64){
    sum,carry:=bits.Add(w,v,c)
    diff,borrow:=bits.Sub(w,v,c)
    println(sum,carry,diff,borrow)
    sum32,carry32:=bits.Add32(a,b,d)
    diff32,borrow32:=bits.Sub32(a,b,d)
    println(sum32,carry32,diff32,borrow32)
    sum64,carry64:=bits.Add64(x,y,e)
    diff64,borrow64:=bits.Sub64(x,y,e)
    println(sum64,carry64,diff64,borrow64)
}
func main(){
    measure(^uint(0),0,1,^uint32(0),0,1,^uint64(0),0,1)
    measure(7,7,1,7,7,1,7,7,1)
}
`

func TestTypedIRBitsInputBitProductionParity(t *testing.T) {
    typedIRNumericProductionParity(t,"example.invalid/ordinary-bits-input-bit-native",typedIRBitsInputBitProductionProgram,6)
}
