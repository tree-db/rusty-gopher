package compiler

import "testing"

// Fresh numerical uintptr parity only, no addresses, pointer
// conversions, unsafe operations, or earlier workload. Both result
// values use the existing hardened native/D/R comparison.
const typedIRUintptrBinarySearchParityProgram=`package main
import "slices"
type Token uintptr
type Tokens []Token
func lookup[S ~[]T,T ~uintptr](data S,target T)(int,bool){return slices.BinarySearch(data,target)}
func plain(tag int,data []uintptr,target uintptr){
    i,b:=slices.BinarySearch(data,target)
    j,c:=lookup(data,target)
    println(tag,len(data),data==nil,i,b,j,c)
    slices.BinarySearch(data,target)
}
func named(tag int,data Tokens,target Token){
    i,b:=slices.BinarySearch[Tokens,Token](data,target)
    j,c:=lookup(data,target)
    println(tag,len(data),data==nil,i,b,j,c)
    slices.BinarySearch(data,target)
}
func main(){
    data:=[]uintptr{2,0x7fffffffffffffff,0x8000000000000000,0x8000000000000000,0xfffffffffffffffe,0xffffffffffffffff}
    plain(1,data,0)
    plain(2,data,0x7ffffffffffffffe)
    plain(3,data,0x8000000000000000)
    plain(4,data,0x8000000000000001)
    plain(5,data,0xfffffffffffffffe)
    plain(6,data,0xffffffffffffffff)
    var absent []uintptr
    plain(7,absent,0x8000000000000000)
    plain(8,[]uintptr{},0x8000000000000000)

    backing:=Tokens{0,1,0x7ffffffffffffffe,0x8000000000000002,0x8000000000000002,0xfffffffffffffffe,0xffffffffffffffff}
    view:=backing[1:6]
    named(9,view,1)
    named(10,view,0x8000000000000000)
    named(11,view,0x8000000000000002)
    named(12,view,0xffffffffffffffff)
    named(13,view,0)
}
`

func TestTypedIRUintptrBinarySearchProductionParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-uintptr-binary-search-native",typedIRUintptrBinarySearchParityProgram,13)
}
