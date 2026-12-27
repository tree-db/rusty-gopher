package compiler

import (
 "bytes"
 "strings"
 "testing"
)

// Verify generic explicit scalar named result presentation, including
// multiple actual return blocks, without changing result storage or ABI.
func TestTypedIRReadableSingleNamedScalarReturnActualSource(t *testing.T){
 const source=`package main
func One(n int)(r int){if n<0{return 2};return n+1}
func Flag(n bool)(r bool){return n}
func Bare(n int)(r int){r=n;return}
func Assigned(n int)(r int){r=n;return r}
func Pair(n int)(x,y int){return n,n+1}
func Float(n float64)(r float64){return n}
func noop(){}
func Deferred(n int)(r int){defer noop();return n}
func main(){println(One(0),Flag(true),Bare(1),Assigned(2));x,y:=Pair(3);println(x,y,Float(1),Deferred(3))}
`
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,source,profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual source ownership")}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p,owner:=programs[3],owners[3]
 for _,other:=range programs[:3]{
  if !bytes.Equal(other.Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){t.Fatal("different actual source ownership")}
 }
 for _,row:=range []struct{name string;returns int}{
  {"One",2},{"Flag",1},{"Bare",0},{"Assigned",0},{"Pair",1},{"Float",0},{"Deferred",0},
 }{
  fn:=readableStraightActualFunction(t,p,row.name)
  receipt:=typedIRReadableNamedResultReceiptFor(p,fn)
  region:=typedIRReadableRegions(p,fn,owner)
  if (receipt!=nil)!=(row.returns!=0)||(region!=nil)!=(row.returns!=0){t.Fatalf("different actual named return admission %s receipt %v region %v",row.name,receipt!=nil,region!=nil)}
  if receipt!=nil&&len(receipt.terms)!=row.returns{t.Fatal("different actual named return census",row.name)}
  body:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(body,"match pc {")== (row.returns!=0)||readableLocalRawControl(body){t.Fatal("different actual combined presentation",row.name,body)}
  for _,other:=range programs[:3]{
   raw:=readableStraightFunctionText(t,other,readableStraightActualFunction(t,other,row.name))
   if !strings.Contains(raw,"match pc {")||readableLocalRawControl(raw){t.Fatal("different actual default/separate presentation",row.name,raw)}
  }
 }
 fn:=readableStraightActualFunction(t,p,"One")
 receipt:=typedIRReadableNamedResultReceiptFor(p,fn)
 if receipt==nil||!receipt.valid(p,fn){t.Fatal("missing original named result receipt")}
 // Both original explicit result stores have distinct source operands.
 var first,second *IRInstr
 for id:=range receipt.terms{
  body:=fn.Blocks[id].Instrs
  op:=&body[len(body)-1]
  if first==nil{first=op}else{second=op}
 }
 if first==nil||second==nil||first.Inputs[0]==second.Inputs[0]||fn.Values[first.Inputs[0]].Span==fn.Values[second.Inputs[0]].Span{t.Fatal("missing distinct actual explicit return operands")}
 a,b:=first.Inputs[0],second.Inputs[0]
 first.Inputs[0],second.Inputs[0]=b,a
 refused:=!receipt.valid(p,fn)&&typedIRReadableNamedResultReceiptFor(p,fn)==nil&&typedIRReadableRegions(p,fn,owner)==nil
 first.Inputs[0],second.Inputs[0]=a,b
 if !refused||!receipt.valid(p,fn)||typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("exchange of original return operands retained authority")}
}
