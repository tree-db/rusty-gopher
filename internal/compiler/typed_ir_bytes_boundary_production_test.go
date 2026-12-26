package compiler

import "testing"

// Ordinary byte boundaries use relative slice lengths, not backing
// allocation size, capacity, signed byte order or text interpretation.
const typedIRBytesBoundaryProductionProgram = `package main
import "bytes"
type SampleAlias = []byte
func generic[T ~[]byte](a,b T)(bool,bool,bool,int){
    return bytes.HasPrefix([]byte(a),[]byte(b)),bytes.HasSuffix([]byte(a),[]byte(b)),bytes.Equal([]byte(a),[]byte(b)),bytes.Compare([]byte(a),[]byte(b))
}
func observe(row int,a,b []byte){
    gp,gs,ge,gc:=generic[SampleAlias](a,b)
    println(row,len(a),len(b),a==nil,b==nil,bytes.HasPrefix(a,b),bytes.HasSuffix(a,b),bytes.Equal(a,b),bytes.Compare(a,b),gp,gs,ge,gc)
    bytes.HasPrefix(a,b)
    bytes.HasSuffix(a,b)
}
func main(){
    var absent []byte
    empty:=[]byte{}
    whole:=[]byte{0x91,0x00,0xff,0x35}
    prefix:=[]byte{0x91,0x00}
    suffix:=[]byte{0xff,0x35}
    interior:=[]byte{0x00,0xff}
    same:=[]byte{0x91,0x00,0xff,0x35}
    longer:=[]byte{0x91,0x00,0xff,0x35,0x81}
    backing:=[]byte{0x37,0x91,0x00,0xff,0x35,0x28,0x55}
    candidates:=[]byte{0xee,0xff,0x35,0xd2}
    mismatched:=[]byte{0x91,0x01}
    observe(1,absent,absent)
    observe(2,absent,empty)
    observe(3,empty,absent)
    observe(4,absent,prefix)
    observe(5,empty,suffix)
    observe(6,whole,absent)
    observe(7,whole,empty)
    observe(8,whole,same)
    observe(9,whole,prefix)
    observe(10,whole,suffix)
    observe(11,whole,interior)
    observe(12,whole,longer)
    observe(13,whole,mismatched)
    observe(14,backing[1:5],candidates[1:3])
    observe(15,backing[1:5],backing[1:3])
    observe(16,backing[1:5],backing[5:6])
}
`

func TestTypedIRBytesBoundaryProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-byte-boundary-native",typedIRBytesBoundaryProductionProgram,16)
}
