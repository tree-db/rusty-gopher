package compiler

import "testing"

// A distinct ordinary public forward-search fixture. Repetitive
// near-misses exercise the KMP fallback without timing assertions.
const typedIRBytesKMPProductionProgram = `package main
import "bytes"
type BytesAlias = []byte
func generic[T ~[]byte](a,b T,c byte)(bool,int,int){
    return bytes.Contains([]byte(a),[]byte(b)),bytes.Index([]byte(a),[]byte(b)),bytes.IndexByte([]byte(a),c)
}
func observe(row int,a,b []byte,c byte){
    gc,gi,gb:=generic[BytesAlias](a,b,c)
    println(row,len(a),len(b),a==nil,b==nil,c,bytes.Contains(a,b),bytes.Index(a,b),bytes.IndexByte(a,c),gc,gi,gb)
    bytes.Contains(a,b)
    bytes.Index(a,b)
}
func main(){
    var absent []byte
    empty:=[]byte{}
    a:=[]byte{0x61,0xd4,0x61,0xd4,0x61,0x00,0xce,0x61}
    overlap:=[]byte{0x61,0xd4,0x61}
    exact:=[]byte{0x61,0xd4,0x61,0xd4,0x61,0x00,0xce,0x61}
    longer:=[]byte{0x61,0xd4,0x61,0xd4,0x61,0x00,0xce,0x61,0xba}
    one:=[]byte{0xce}
    storage:=[]byte{0xfe,0xd4,0x61,0xd4,0x61,0x00,0xee}
    candidate:=[]byte{0x99,0xd4,0x61,0xa1}
    outside:=[]byte{0xfe}
    hay:=make([]byte,1025)
    for i:=0;i<len(hay);i++{hay[i]=0x37}
    needle:=make([]byte,513)
    for i:=0;i<len(needle);i++{needle[i]=0x37}
    needle[len(needle)-1]=0x8d
    observe(1,absent,empty,0xce)
    observe(2,empty,absent,0x00)
    observe(3,absent,one,0xce)
    observe(4,a,empty,0xd4)
    observe(5,a,overlap,0x61)
    observe(6,a,exact,0x00)
    observe(7,a,longer,0xba)
    observe(8,a,one,0xce)
    observe(9,storage[1:6],candidate[1:3],0x61)
    observe(10,storage[1:6],outside,0xfe)
    observe(11,hay,needle,0x8d)
    hay[len(hay)-1]=0x8d
    observe(12,hay,needle,0x8d)
}
`

func TestTypedIRBytesKMPProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-byte-kmp-native",typedIRBytesKMPProductionProgram,12)
}
