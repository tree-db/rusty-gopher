package compiler

import "testing"

// Distinct first returned-descriptor write-through witness. The
// pre-write moved value and removed tail are sampled before writing
// through the returned slice; the original backing and preexisting
// alias are sampled afterward. No expected data is passed to either
// native Go or Rust, and no previously dedicated fixture is rerun.
const typedIRDirectScalarCompactWriteParityProgram=`package main
import "slices"
type TreeFileID uint32
type TreeFileIDs []TreeFileID
func compactGeneric[S ~[]E,E comparable](x S) S{return slices.Compact(x)}
func row(tag int,data TreeFileIDs,useGeneric bool,replacement TreeFileID){
    view:=data[1:5]
    alias:=view
    result:=view
    if useGeneric{result=compactGeneric(alias)}else{result=slices.Compact(view)}
    before:=result[1]
    tailBefore:=alias[3]
    result[1]=replacement
    println(tag,len(result),cap(result),result==nil,before,tailBefore,data[0],data[1],data[2],data[3],data[4],data[5],alias[0],alias[1],alias[2],alias[3],result[0],result[len(result)-1])
}
func main(){
    row(1,TreeFileIDs{201,42,42,66,66,202},false,77)
    row(2,TreeFileIDs{201,42,42,66,66,202},true,77)
    row(3,TreeFileIDs{301,13,17,19,23,302},false,91)
    row(4,TreeFileIDs{301,13,17,19,23,302},true,91)
}
`

func TestTypedIRDirectScalarCompactReturnedWriteParity(t *testing.T){
    typedIRNumericProductionParity(t,"example.invalid/ordinary-scalar-compact-return-write",typedIRDirectScalarCompactWriteParityProgram,4)
}
