package compiler

import "testing"

// A fresh combined-direction command, exercising both independently
// authenticated ordinary source receipts and the one shared matcher.
const typedIRBytesReverseKMPProductionProgram = `package main
import "bytes"
type BothAlias = []byte
func generic[T ~[]byte](a,b T,c byte)(int,int,int,int){
    return bytes.Index([]byte(a),[]byte(b)),bytes.LastIndex([]byte(a),[]byte(b)),bytes.IndexByte([]byte(a),c),bytes.LastIndexByte([]byte(a),c)
}
func observe(row int,a,b []byte,c byte){
    gf,gr,gfb,grb:=generic[BothAlias](a,b,c)
    println(row,len(a),len(b),a==nil,b==nil,c,bytes.Index(a,b),bytes.LastIndex(a,b),bytes.IndexByte(a,c),bytes.LastIndexByte(a,c),gf,gr,gfb,grb)
    bytes.Index(a,b)
    bytes.LastIndex(a,b)
    bytes.IndexByte(a,c)
    bytes.LastIndexByte(a,c)
}
func main(){
    var absent []byte
    empty:=[]byte{}
    hay:=[]byte{0x46,0x91,0x46,0x91,0x46,0x00,0xf2,0x46}
    exact:=[]byte{0x46,0x91,0x46,0x91,0x46,0x00,0xf2,0x46}
    overlap:=[]byte{0x46,0x91,0x46}
    longer:=[]byte{0x46,0x91,0x46,0x91,0x46,0x00,0xf2,0x46,0x19}
    missing:=[]byte{0x46,0x63}
    storage:=[]byte{0xf7,0x61,0x00,0x61,0x7a,0x61,0xf7}
    candidate:=[]byte{0x83,0x61,0x7a,0x16}
    outside:=[]byte{0xf7}
    tiny:=[]byte{0x52,0x52,0x52}
    tinyPattern:=[]byte{0x52,0x52}
    longHay:=make([]byte,1026)
    for i:=0;i<len(longHay);i++{longHay[i]=0x29}
    longNeedle:=make([]byte,513)
    for i:=0;i<len(longNeedle);i++{longNeedle[i]=0x29}
    longNeedle[0]=0x94
    observe(1,absent,empty,0xf2)
    observe(2,empty,absent,0x00)
    observe(3,absent,overlap,0x46)
    observe(4,hay,absent,0x46)
    observe(5,hay,empty,0x91)
    observe(6,hay,overlap,0x46)
    observe(7,hay,exact,0xf2)
    observe(8,hay,longer,0x19)
    observe(9,hay,missing,0x63)
    observe(10,storage[1:6],candidate[1:3],0x61)
    observe(11,storage[1:6],outside,0xf7)
    observe(12,tiny,tinyPattern,0x52)
    observe(13,longHay,longNeedle,0x94)
    longHay[0]=0x94
    longHay[513]=0x94
    observe(14,longHay,longNeedle,0x94)
}
`

func TestTypedIRBytesReverseKMPProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-bidirectional-byte-kmp-native",typedIRBytesReverseKMPProductionProgram,14)
}
