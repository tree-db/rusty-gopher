package compiler

import (
 "go/types"
 "strings"
 "testing"
)

func TestTypedIRImmutableTypedAndUntypedStringIndex(t *testing.T){
 // Actual checked source and ordinary CFG: a string constant retains
 // its untyped String carrier at a nonconstant index. Both string
 // forms use identical immutable Go byte indexing, never a Place.
 p,err:=lowerOrdinaryIRSource(t,"example.test/stringindex",`package main
 const alphabet = "0123456789abcdef"
 func fromConstant(i uint8) byte { return alphabet[i&15] }
 func fromVariable(s string,i int) byte { return s[i] }
 func main(){println(fromConstant(17),fromVariable("ab",1))}
 `)
 if err!=nil{t.Fatal(err)}
 for _,tc:=range []struct{name string;kind types.BasicKind}{{"fromConstant",types.UntypedString},{"fromVariable",types.String}}{
  f:=ordinaryIRFunction(t,p,tc.name)
  e:=irRustEmitter{p:p,fn:f}
  found:=0
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   if i.Op!=IRLoad||len(i.Places)!=1{continue}
   place:=f.Places[i.Places[0]]
   if place.Kind!=IRPlaceIndex||place.Parent!=0||place.Base==0{continue}
   base,ok:=e.memoryValueType(place.Base);shape,valid:=e.memoryShape(base)
   if !ok||!valid||shape.Kind!=IRTypeBasic||shape.Basic!=tc.kind{t.Fatalf("different actual checked %s source index carrier",tc.name)}
   found++
   code,handled,err:=e.memoryPlaceLoad(place.ID)
   if err!=nil||!handled||!strings.Contains(code,".get(usize::try_from(")||!strings.Contains(code,"string index out of range"){t.Fatalf("actual checked immutable %s string load refused: %v (%s)",tc.name,err,code)}
   if _,handled,err:=e.memoryPlaceStore(place.ID,"1u8");!handled||err==nil{t.Fatal("string index acquired writable Place")}
   if _,_,err:=e.memoryPlace(place.ID);err==nil{t.Fatal("string index acquired addressable Place")}
  }}
  if found!=1{t.Fatalf("actual checked %s immutable index census = %d",tc.name,found)}
 }
}
