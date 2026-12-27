package compiler

import(
 "bytes"
 "go/constant"
 "go/types"
 "strings"
 "testing"
)

// Checked literal string panic admission is presentation only. The
// source-only controls never invoke these exceptional paths.
func TestTypedIRReadableLiteralStringPanicActualSource(t *testing.T){
 const source=`package main
func Literal(flag bool){if flag{panic("literal")}}
func Both(){panic("first");print("after")}
func Parameter(s string){panic(s)}
func Concatenated(s string){panic("prefix"+s)}
func Folded(){panic("a"+"b")}
func Integer(flag bool){if flag{panic(1)}}
func main(){Literal(false);Integer(false);Both();Parameter("x");Concatenated("y");Folded()}
`
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,source,profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual checked manifest")}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p,owner:=programs[3],owners[3]
 for _,prior:=range programs[:3]{
  if !bytes.Equal(prior.Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){t.Fatal("different actual source ownership")}
 }
 for _,row:=range []struct{name string;structured,literal bool}{
  {"Literal",true,true},{"Both",true,true},{"Parameter",false,false},{"Concatenated",false,false},{"Folded",false,false},{"Integer",true,false},
 }{
  fn:=readableStraightActualFunction(t,p,row.name)
  body:=readableStraightFunctionText(t,p,fn)
  extra,ok:=typedIRReadableExtras(p,fn,owner)
  if (ok&&extra!=nil&&extra.literalPanics!=nil)!=row.literal||(typedIRReadableRegions(p,fn,owner)!=nil)!=row.structured||
   strings.Contains(body,"match pc {")==row.structured||readableLocalRawControl(body){
   t.Fatal("different actual literal panic presentation",row.name,body)
  }
  if row.literal&&(!extra.literalPanics.valid(p,fn,owner)||len(extra.literalPanics.calls)!=1){t.Fatal("different actual literal panic receipt",row.name)}
  for _,prior:=range programs[:3]{
   old:=readableStraightFunctionText(t,prior,readableStraightActualFunction(t,prior,row.name))
   if !strings.Contains(old,"match pc {")||readableLocalRawControl(old){t.Fatal("different ordinary dispatcher profile",row.name)}
  }
 }
 fn:=readableStraightActualFunction(t,p,"Literal")
 extra,ok:=typedIRReadableExtras(p,fn,owner)
 if !ok||extra==nil||extra.literalPanics==nil||len(extra.literalPanics.calls)!=1{t.Fatal("missing actual literal panic")}
 var proof typedIRReadableLiteralPanicProof
 for _,row:=range extra.literalPanics.calls{proof=row}
 producer:=&fn.Blocks[proof.producerBlock].Instrs[proof.producerIndex]
 call:=fn.Blocks[proof.callBlock].Instrs[proof.callIndex]
 if !extra.literalPanicAllowed(p,fn,call,proof.literal){t.Fatal("different actual checked original literal")}
 // Source spelling changed while the checked constant and physical IR
 // are unchanged. The separate literal receipt is not a span grant.
 previousLiteral:=proof.literal.Value
 proof.literal.Value="\"changed\""
 verification:=verifyTypedIR(p)
 fresh,ok:=typedIRReadableExtras(p,fn,owner)
 refused:=ok&&fresh!=nil&&fresh.literalPanics==nil&&!extra.literalPanics.valid(p,fn,owner)&&
  !extra.literalPanicAllowed(p,fn,call,proof.literal)&&typedIRReadableRegions(p,fn,owner)==nil
 proof.literal.Value=previousLiteral
 if verification!=nil||!refused||!extra.literalPanics.valid(p,fn,owner){t.Fatal("different checked literal spelling retained authority",verification)}
 // Same-typed physical constant change independently refuses.
 previousConstant:=producer.Constant
 producer.Constant=constant.MakeString("changed")
 verification=verifyTypedIR(p)
 fresh,ok=typedIRReadableExtras(p,fn,owner)
 refused=ok&&fresh!=nil&&fresh.literalPanics==nil&&!extra.literalPanics.valid(p,fn,owner)&&
  !extra.literalPanicAllowed(p,fn,call,proof.literal)&&typedIRReadableRegions(p,fn,owner)==nil
 producer.Constant=previousConstant
 if verification!=nil||!refused||!extra.literalPanics.valid(p,fn,owner){t.Fatal("different physical literal retained authority",verification)}
 // An additional use in the actual later print is verifier-valid
 // (same block/type and actual panic argument definition dominates
 // it), but the original panic literal is no longer a sole-use value.
 both:=readableStraightActualFunction(t,p,"Both")
 bothExtra,ok:=typedIRReadableExtras(p,both,owner)
 if !ok||bothExtra==nil||bothExtra.literalPanics==nil||len(bothExtra.literalPanics.calls)!=1{t.Fatal("missing actual sole-use literal receipt")}
 for _,row:=range bothExtra.literalPanics.calls{proof=row}
 b:=&both.Blocks[proof.callBlock]
 index:=-1
 for j,op:=range b.Instrs{
  if j>proof.callIndex&&op.Op==IRCall&&op.Symbol!=0&&int(op.Symbol)<len(p.Symbols)&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("print"){
   if index>=0||len(op.Inputs)!=1{t.Fatal("different actual following print")};index=j
  }
 }
 if index<0{t.Fatal("missing actual following print")}
 oldInput:=b.Instrs[index].Inputs[0]
 b.Instrs[index].Inputs[0]=proof.value
 verification=verifyTypedIR(p)
 fresh,ok=typedIRReadableExtras(p,both,owner)
 refused=ok&&fresh!=nil&&fresh.literalPanics==nil&&!bothExtra.literalPanics.valid(p,both,owner)&&typedIRReadableRegions(p,both,owner)==nil
 b.Instrs[index].Inputs[0]=oldInput
 if verification!=nil||!refused||!bothExtra.literalPanics.valid(p,both,owner)||typedIRReadableRegions(p,both,owner)==nil{
  t.Fatal("additional actual literal use retained authority",verification)
 }
}
