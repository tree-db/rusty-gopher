package compiler

import(
 "bytes"
 "strings"
 "testing"
)

// Generic ordered named scalar result vectors. Cross detects incorrect
// interleaving of result stores with the second sampled RHS.
func TestTypedIRReadableOrderedNamedScalarResultsActualSource(t *testing.T){
 const source=`package main
func Cross()(a,b int){return b+1,a+2}
func Mixed(flag bool,n int)(a int,b bool){if flag{return n+1,false};return n-1,true}
func Triple(n int,flag bool)(a int,b bool,c int){return n,flag,n+1}
func Mark(n int)int{print(n);return n}
func PairEffect(n int)(a,b int){return Mark(n+1),Mark(n+2)}
func First()int{print(1);return 2}
func Second()int{print(2);return 3}
func FirstBool()bool{print(1);return true}
func NestedEffect()(a,b int){return First()+1,Second()+2}
func Short(flag bool)(a bool,b int){return flag&&FirstBool(),Second()}
func Bare(n int)(a,b int){a=n;b=n+1;return}
func Assigned(n int)(a,b int){a=n;b=n+1;return b,a}
func Tuple()(a,b int){return Cross()}
func FloatPair(n int)(a int,b float64){return n,2.5}
func main(){x,y:=Cross();println(x,y);m,k:=Mixed(true,4);println(m,k);a,b,c:=Triple(3,true);println(a,b,c);x,y=PairEffect(3);println(x,y);x,y=NestedEffect();println(x,y);s,q:=Short(true);println(s,q);x,y=Bare(5);println(x,y);x,y=Assigned(6);println(x,y);x,y=Tuple();println(x,y);z,f:=FloatPair(2);println(z,f)}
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
 for _,prior:=range programs[:3]{
  if !bytes.Equal(prior.Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){t.Fatal("actual source ownership changed")}
 }
 for _,row:=range []struct{name string;slots,returns int}{
  {"Cross",2,1},{"Mixed",2,2},{"Triple",3,1},{"PairEffect",2,1},{"NestedEffect",2,1},{"Short",0,0},{"Bare",0,0},{"Assigned",0,0},{"Tuple",0,0},{"FloatPair",0,0},
 }{
  fn:=readableStraightActualFunction(t,p,row.name)
  r:=typedIRReadableNamedResultReceiptFor(p,fn)
  region:=typedIRReadableRegions(p,fn,owner)
  if (r!=nil)!=(row.slots!=0)||(region!=nil)!=(row.slots!=0){t.Fatal("different actual named scalar vector scope",row.name,r!=nil,region!=nil)}
  if r!=nil&&(len(r.symbols)!=row.slots||len(r.terms)!=row.returns||!r.valid(p,fn)){t.Fatal("different actual ordered result/source census",row.name)}
  body:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(body,"match pc {")== (row.slots!=0)||readableLocalRawControl(body){t.Fatal("different actual combined presentation",row.name,body)}
  for _,prior:=range programs[:3]{
   raw:=readableStraightFunctionText(t,prior,readableStraightActualFunction(t,prior,row.name))
   if !strings.Contains(raw,"match pc {")||readableLocalRawControl(raw){t.Fatal("different actual default/separate presentation",row.name)}
  }
 }
 fn:=readableStraightActualFunction(t,p,"Cross")
 receipt:=typedIRReadableNamedResultReceiptFor(p,fn)
 if receipt==nil||len(receipt.terms)!=1||len(fn.Results)!=2{t.Fatal("missing actual crossed result receipt")}
 var ret IRBlockID
 for id:=range receipt.terms{ret=id}
 block:=&fn.Blocks[ret]
 old:=block.Instrs
 firstStore:=len(old)-2
 if firstStore<1||old[firstStore].Op!=IRStore||old[firstStore+1].Op!=IRStore{t.Fatal("missing actual ordered result store suffix")}
 // Find the second RHS read of the first original checked result.
 loadIndex,firstDef:=-1,-1
 for index,op:=range old[:firstStore]{
  if op.Op==IRLoad&&len(op.Places)==1&&op.Places[0]!=0&&int(op.Places[0])<len(fn.Places)&&fn.Places[op.Places[0]].Symbol==fn.Results[0]{
   if loadIndex>=0{t.Fatal("multiple actual second RHS loads")};loadIndex=index
  }
  for _,id:=range op.Results{if id==old[firstStore].Inputs[0]{firstDef=index}}
 }
 if firstDef<0||loadIndex<=firstDef||loadIndex>=firstStore{t.Fatal("missing actual staged crossed RHS order")}
 // Keep each operation and SSA identity, but perform the first write
 // before sampling the other original result. This is verifier-valid,
 // not valid source simultaneous evaluation.
 moved:=append([]IRInstr(nil),old[:loadIndex]...)
 moved=append(moved,old[firstStore]);moved=append(moved,old[loadIndex:firstStore]...)
 moved=append(moved,old[firstStore+1:]...)
 block.Instrs=moved
 verification:=verifyTypedIR(p)
 refused:=!receipt.valid(p,fn)&&typedIRReadableNamedResultReceiptFor(p,fn)==nil&&typedIRReadableRegions(p,fn,owner)==nil
 block.Instrs=old
 if verification!=nil||!refused||!receipt.valid(p,fn)||typedIRReadableRegions(p,fn,owner)==nil{
  t.Fatal("interleaved sampled result store was not independently refused",verification)
 }
 block.Instrs[firstStore],block.Instrs[firstStore+1]=block.Instrs[firstStore+1],block.Instrs[firstStore]
 verification=verifyTypedIR(p)
 refused=!receipt.valid(p,fn)&&typedIRReadableNamedResultReceiptFor(p,fn)==nil&&typedIRReadableRegions(p,fn,owner)==nil
 block.Instrs[firstStore],block.Instrs[firstStore+1]=block.Instrs[firstStore+1],block.Instrs[firstStore]
 if verification!=nil||!refused||!receipt.valid(p,fn)||typedIRReadableRegions(p,fn,owner)==nil{
  t.Fatal("swapped result-store order retained authority",verification)
 }
 // Preserve argument definitions, original result identities and final
 // slot writes, but delay the first actual effectful RHS call until
 // after the second. Both are still verifier-valid and sampled before
 // the stores; the checked source operand order must refuse it.
 effect:=readableStraightActualFunction(t,p,"PairEffect")
 effectReceipt:=typedIRReadableNamedResultReceiptFor(p,effect)
 if effectReceipt==nil||len(effectReceipt.terms)!=1{t.Fatal("missing actual effectful named result receipt")}
 for id:=range effectReceipt.terms{ret=id}
 effectBlock:=&effect.Blocks[ret]
 original:=effectBlock.Instrs
 first,second:=-1,-1
 for index,op:=range original{
  if op.Op==IRCall{if first<0{first=index}else if second<0{second=index}else{t.Fatal("multiple actual effectful calls")}}
 }
 if first<0||second<=first||second>=len(original)-2||
  len(original[first].Results)!=1||len(original[second].Results)!=1||
  original[len(original)-2].Inputs[0]!=original[first].Results[0]||
  original[len(original)-1].Inputs[0]!=original[second].Results[0]{
  t.Fatal("missing actual ordered effectful RHS call results")
 }
 reversed:=append([]IRInstr(nil),original[:first]...)
 reversed=append(reversed,original[first+1:second+1]...)
 reversed=append(reversed,original[first])
 reversed=append(reversed,original[second+1:]...)
 effectBlock.Instrs=reversed
 verification=verifyTypedIR(p)
 refused=!effectReceipt.valid(p,effect)&&typedIRReadableNamedResultReceiptFor(p,effect)==nil&&typedIRReadableRegions(p,effect,owner)==nil
 effectBlock.Instrs=original
 if verification!=nil||!refused||!effectReceipt.valid(p,effect)||typedIRReadableRegions(p,effect,owner)==nil{
  t.Fatal("reversed actual effectful RHS evaluation retained authority",verification)
 }
 // Now the effectful calls are nested below arithmetic, so their
 // relative order can change without changing the final RHS def order.
 nested:=readableStraightActualFunction(t,p,"NestedEffect")
 nestedReceipt:=typedIRReadableNamedResultReceiptFor(p,nested)
 if nestedReceipt==nil||len(nestedReceipt.terms)!=1{t.Fatal("missing actual nested effect receipt")}
 for id:=range nestedReceipt.terms{ret=id}
 nestedBlock:=&nested.Blocks[ret]
 original=nestedBlock.Instrs
 first,second=-1,-1
 for index,op:=range original{
  if op.Op==IRCall{if first<0{first=index}else if second<0{second=index}else{t.Fatal("multiple nested actual calls")}}
 }
 if first<0||second<=first||second>=len(original)-2||len(original[first].Inputs)!=0||len(original[second].Inputs)!=0||
  len(original[first].Results)!=1||len(original[second].Results)!=1{t.Fatal("missing actual nested zero-argument calls")}
 orderedDefs:=func(ops []IRInstr)bool{
  firstID,secondID:=ops[len(ops)-2].Inputs[0],ops[len(ops)-1].Inputs[0]
  a,b:=-1,-1
  for i,op:=range ops[:len(ops)-2]{
   if op.Op!=IRBinary||len(op.Results)!=1{continue}
   if op.Results[0]==firstID{a=i}
   if op.Results[0]==secondID{b=i}
  }
  return a>=0&&b>a
 }
 reversed=append([]IRInstr(nil),original[:first]...)
 reversed=append(reversed,original[second])
 reversed=append(reversed,original[first:second]...)
 reversed=append(reversed,original[second+1:]...)
 if !orderedDefs(original)||!orderedDefs(reversed){t.Fatal("nested call mutation changed final arithmetic definition order")}
 nestedBlock.Instrs=reversed
 verification=verifyTypedIR(p)
 refused=!nestedReceipt.valid(p,nested)&&typedIRReadableNamedResultReceiptFor(p,nested)==nil&&typedIRReadableRegions(p,nested,owner)==nil
 nestedBlock.Instrs=original
 if verification!=nil||!refused||!nestedReceipt.valid(p,nested)||typedIRReadableRegions(p,nested,owner)==nil{
  t.Fatal("nested effectful call order was not independently refused",verification)
 }
}
