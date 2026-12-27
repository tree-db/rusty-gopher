package compiler

import (
 "bytes"
 "fmt"
 "go/constant"
 "go/token"
 "strings"
 "testing"
)

func TestTypedIRReadableReadonlyStringAndConstantRemainder(t *testing.T){
 const source=`package main
func Show(msg string,n int){
 if n>0 { println("prefix:"+msg) } else { print(msg) }
}
func Literal(){Show("gopher",1)}
func Rem(n int)int{return n%(-1)+n%7}
func Store(msg string){msg="changed";println(msg)}
func Return(msg string)string{return msg}
func Compare(a,b string)bool{return a==b}
func Dynamic(n,d int)int{return n%d}
func main(){
 Literal()
 println(Rem(7))
 Store("x")
 println(Return("y"),Compare("z","q"),Dynamic(5,2))
}
`
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,source,profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual source manifest")}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p:=programs[3];owner:=owners[3]
 for _,other:=range programs[:3]{
  if !bytes.Equal(other.Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){t.Fatal("presentation changed source ownership")}
 }
 for _,name:=range []string{"Show","Literal","Rem","Store","Return","Compare","Dynamic","main"}{
  fn:=readableStraightActualFunction(t,p,name)
  positive:=name=="Show"||name=="Literal"||name=="Rem"
  plan:=typedIRReadableRegions(p,fn,owner)
  if (plan!=nil)!=positive{t.Fatalf("different actual receipt eligibility %s plan=%v",name,plan!=nil)}
  body:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(body,"match pc {")==positive||readableLocalRawControl(body){t.Fatal("different actual combined presentation",name,body)}
  for _,other:=range programs[:3]{
   old:=readableStraightFunctionText(t,other,readableStraightActualFunction(t,other,name))
   if !strings.Contains(old,"match pc {")||readableLocalRawControl(old){t.Fatal("default/separate presentation changed",name,old)}
  }
  if !positive{continue}
  extra,ok:=typedIRReadableExtras(p,fn,owner)
  if !ok||extra==nil{t.Fatal("missing actual checked extra receipt",name)}
  // Destructor-bearing string temps remain at the existing mutable
  // prelude; the scalar lexical relocation class is unchanged.
  for id:=range extra.stringValues{
   if typedIRReadableScalarType(p,fn.Values[id].Type){t.Fatal("string entered scalar relocation class")}
   marker:=fmt.Sprintf("let mut t_%d: Vec<u8> =",id)
   immutable:=fmt.Sprintf("let t_%d: Vec<u8> =",id)
   if strings.Count(body,marker)!=1||strings.Contains(body,immutable){t.Fatal("string storage moved out of original prelude",name,body)}
  }
  if name=="Show"&&(len(extra.stringParams)!=1||len(extra.stringValues)<3){t.Fatal("different actual readonly formal/load/concat census")}
  if name=="Literal"&&(len(extra.stringParams)!=0||len(extra.stringValues)!=1){t.Fatal("different actual checked literal call census")}
  if name=="Rem"&&(len(extra.remainders)!=2||len(extra.stringValues)!=0){t.Fatal("different actual constant remainder census")}
 }
 // Re-derive the receipt from live actual source/IR. Mutating only
 // the physical constant must fail even though the ordinary opcode
 // and type are otherwise admissible.
 for _,name:=range []string{"Literal","Rem"}{
  fn:=readableStraightActualFunction(t,p,name)
  var wanted IRValueID
  for _,block:=range fn.Blocks[1:]{
   for _,op:=range block.Instrs{
    if name=="Literal"&&op.Op==IRConst&&typedIRReadableExactString(p,op.Type)&&len(op.Results)==1{wanted=op.Results[0]}
    if name=="Rem"&&op.Op==IRBinary&&op.Token==token.REM&&len(op.Inputs)==2&&wanted==0{wanted=op.Inputs[1]}
   }
  }
  if wanted==0{t.Fatal("missing actual producer to mutate",name)}
  mutated:=false
  for bi:=range fn.Blocks[1:]{
   block:=&fn.Blocks[bi+1]
   for j:=range block.Instrs{
    op:=&block.Instrs[j]
    if op.Op!=IRConst||len(op.Results)!=1||op.Results[0]!=wanted{continue}
    old:=op.Constant
    if name=="Literal"{op.Constant=constant.MakeString("different checked source")}else{op.Constant=constant.MakeInt64(0)}
    refused:=typedIRReadableRegions(p,fn,owner)==nil
    op.Constant=old
    if !refused||typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("actual source/physical constant receipt failed closed",name)}
    mutated=true
   }
  }
  if !mutated{t.Fatal("missing actual physical constant producer",name)}
 }
}
