package compiler

import(
 "bytes"
 "go/ast"
 "go/constant"
 "go/token"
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
func Folded(n int)(a,b int){return n+(1+2),3*4}
func Unary(n int,flag bool)(a int,b bool){return -n,!flag}
func FoldedUnary(n int)(a,b int){return n+(-2),-(3*4)}
func Unevaluated(n int)(a,b int){return len([1]int{-n}),len([2]int{n+1,n*2})}
func Mark(n int)int{print(n);return n}
func PairEffect(n int)(a,b int){return Mark(n+1),Mark(n+2)}
func First()int{print(1);return 2}
func Second()int{print(2);return 3}
func FirstBool()bool{print(1);return true}
func NestedEffect()(a,b int){return First()+1,Second()+2}
func Preceding()(a,b int){Mark(0);return Mark(1)+1,Mark(2)+2}
func Short(flag bool)(a bool,b int){return flag&&FirstBool(),Second()}
func Bare(n int)(a,b int){a=n;b=n+1;return}
func Assigned(n int)(a,b int){a=n;b=n+1;return b,a}
func Tuple()(a,b int){return Cross()}
func FloatPair(n int)(a int,b float64){return n,2.5}
func main(){x,y:=Cross();println(x,y);m,k:=Mixed(true,4);println(m,k);a,b,c:=Triple(3,true);println(a,b,c);x,y=PairEffect(3);println(x,y);x,y=NestedEffect();println(x,y);x,y=Preceding();println(x,y);s,q:=Short(true);println(s,q);x,y=Bare(5);println(x,y);x,y=Assigned(6);println(x,y);x,y=Folded(2);println(x,y);x,y=FoldedUnary(3);println(x,y);x,y=Unevaluated(3);println(x,y);m,k=Unary(3,true);println(m,k);x,y=Tuple();println(x,y);z,f:=FloatPair(2);println(z,f)}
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
  {"Cross",2,1},{"Mixed",2,2},{"Triple",3,1},{"Folded",2,1},{"Unary",2,1},{"FoldedUnary",2,1},{"Unevaluated",2,1},{"PairEffect",2,1},{"NestedEffect",2,1},{"Preceding",2,1},{"Short",0,0},{"Bare",0,0},{"Assigned",0,0},{"Tuple",0,0},{"FloatPair",0,0},
 }{
  fn:=readableStraightActualFunction(t,p,row.name)
  r:=typedIRReadableNamedResultReceiptFor(p,fn)
  region:=typedIRReadableRegions(p,fn,owner)
  if (r!=nil)!=(row.slots!=0)||(region!=nil)!=(row.slots!=0){t.Fatal("different actual named scalar vector scope",row.name,r!=nil,region!=nil)}
  if r!=nil{
   sourceOnly:=typedIRReadableNamedResultSourceReceiptFor(p,fn)
   if len(r.symbols)!=row.slots||len(r.terms)!=row.returns||!r.valid(p,fn)||
    r.origin==nil||!r.origin.valid(p,fn)||sourceOnly==nil||sourceOnly.origin!=nil||sourceOnly.valid(p,fn){
    t.Fatal("different actual shared origin or independent source census",row.name)
   }
  }
  body:=readableStraightFunctionText(t,p,fn)
  if strings.Contains(body,"match pc {")== (row.slots!=0)||readableLocalRawControl(body){t.Fatal("different actual combined presentation",row.name,body)}
  for _,prior:=range programs[:3]{
   oldFn:=readableStraightActualFunction(t,prior,row.name)
   if oldFn.readableGlobalOrigin!=nil{t.Fatal("default/separate named source captured original physical receipt",row.name)}
   raw:=readableStraightFunctionText(t,prior,oldFn)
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
 refused:=!fn.readableGlobalOrigin.valid(p,fn)&&!receipt.valid(p,fn)&&typedIRReadableNamedResultReceiptFor(p,fn)==nil&&typedIRReadableNamedResultSourceReceiptFor(p,fn)==nil&&typedIRReadableRegions(p,fn,owner)==nil
 block.Instrs=old
 if verification!=nil||!refused||!receipt.valid(p,fn)||typedIRReadableRegions(p,fn,owner)==nil{
  t.Fatal("interleaved sampled result store was not independently refused",verification)
 }
 block.Instrs[firstStore],block.Instrs[firstStore+1]=block.Instrs[firstStore+1],block.Instrs[firstStore]
 verification=verifyTypedIR(p)
 refused=!fn.readableGlobalOrigin.valid(p,fn)&&!receipt.valid(p,fn)&&typedIRReadableNamedResultReceiptFor(p,fn)==nil&&typedIRReadableNamedResultSourceReceiptFor(p,fn)==nil&&typedIRReadableRegions(p,fn,owner)==nil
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
 refused=!effect.readableGlobalOrigin.valid(p,effect)&&!effectReceipt.valid(p,effect)&&typedIRReadableNamedResultReceiptFor(p,effect)==nil&&typedIRReadableNamedResultSourceReceiptFor(p,effect)==nil&&typedIRReadableRegions(p,effect,owner)==nil
 effectBlock.Instrs=original
 if verification!=nil||!refused||!effectReceipt.valid(p,effect)||typedIRReadableRegions(p,effect,owner)==nil{
  t.Fatal("reversed actual effectful RHS evaluation retained authority",verification)
 }
 // Source-only alteration must reach the independent source proof
 // despite unchanged original physical storage/guard/call ownership.
 var returned *ast.ReturnStmt
 ast.Inspect(fn.Body,func(n ast.Node)bool{
  if r,ok:=n.(*ast.ReturnStmt);ok{if returned!=nil{t.Fatal("multiple crossed source returns")};returned=r}
  return true
 })
 if returned==nil||len(returned.Results)!=2{t.Fatal("missing actual crossed source operands")}
 returned.Results[0],returned.Results[1]=returned.Results[1],returned.Results[0]
 physicalUnchanged:=fn.readableGlobalOrigin.valid(p,fn)
 refused=typedIRReadableNamedResultReceiptFor(p,fn)==nil&&typedIRReadableNamedResultSourceReceiptFor(p,fn)==nil
 returned.Results[0],returned.Results[1]=returned.Results[1],returned.Results[0]
 if !physicalUnchanged||!refused||!receipt.valid(p,fn){t.Fatal("source-only crossed operands were not independently refused")}
 // The checked AST operator may be changed in an adverse test while
 // every physical instruction and source span remains intact. The
 // independent source receipt must bind its exact operator.
 binary,ok:=ast.Unparen(returned.Results[0]).(*ast.BinaryExpr)
 if !ok||binary.Op!=token.ADD{t.Fatal("missing actual crossed checked addition")}
 binary.Op=token.SUB
 physicalUnchanged=fn.readableGlobalOrigin.valid(p,fn)
 refused=typedIRReadableNamedResultReceiptFor(p,fn)==nil&&typedIRReadableNamedResultSourceReceiptFor(p,fn)==nil&&!receipt.valid(p,fn)
 binary.Op=token.ADD
 if !physicalUnchanged||!refused||!receipt.valid(p,fn){t.Fatal("changed checked binary operator retained authority")}
 // Conversely a same-typed physical token mutation remains
 // verifier-valid but cannot pass even the independent source receipt.
 sourceSpan:=p.Span(fn.File,binary)
 operatorIndex:=-1
 for index,op:=range block.Instrs[:firstStore]{
  if op.Op==IRBinary&&op.Span==sourceSpan{
   if operatorIndex>=0||op.Token!=token.ADD{t.Fatal("different actual crossed physical operator")}
   operatorIndex=index
  }
 }
 if operatorIndex<0{t.Fatal("missing actual crossed physical addition")}
 block.Instrs[operatorIndex].Token=token.SUB
 verification=verifyTypedIR(p)
 refused=!fn.readableGlobalOrigin.valid(p,fn)&&typedIRReadableNamedResultSourceReceiptFor(p,fn)==nil&&typedIRReadableNamedResultReceiptFor(p,fn)==nil&&typedIRReadableRegions(p,fn,owner)==nil
 block.Instrs[operatorIndex].Token=token.ADD
 if verification!=nil||!refused||!receipt.valid(p,fn)||typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("different physical binary operator retained authority",verification)}
 // The same checked operator join covers nonconstant scalar unary
 // values. Source-only and physical-only same-typed +/- mutations
 // are independently refused without changing the original source.
 unaryFn:=readableStraightActualFunction(t,p,"Unary")
 unaryReceipt:=typedIRReadableNamedResultReceiptFor(p,unaryFn)
 if unaryReceipt==nil||len(unaryReceipt.terms)!=1{t.Fatal("missing actual unary vector receipt")}
 var unaryReturn *ast.ReturnStmt
 ast.Inspect(unaryFn.Body,func(node ast.Node)bool{
  if r,ok:=node.(*ast.ReturnStmt);ok{if unaryReturn!=nil{t.Fatal("multiple actual unary returns")};unaryReturn=r}
  return true
 })
 if unaryReturn==nil||len(unaryReturn.Results)!=2{t.Fatal("missing actual checked unary operands")}
 checkedUnary,ok:=ast.Unparen(unaryReturn.Results[0]).(*ast.UnaryExpr)
 if !ok||checkedUnary.Op!=token.SUB{t.Fatal("missing actual original checked unary negation")}
 checkedUnary.Op=token.ADD
 physicalUnchanged=unaryFn.readableGlobalOrigin.valid(p,unaryFn)
 refused=typedIRReadableNamedResultSourceReceiptFor(p,unaryFn)==nil&&typedIRReadableNamedResultReceiptFor(p,unaryFn)==nil&&!unaryReceipt.valid(p,unaryFn)
 checkedUnary.Op=token.SUB
 if !physicalUnchanged||!refused||!unaryReceipt.valid(p,unaryFn){t.Fatal("different actual checked unary token retained authority")}
 var unaryBlock *IRBlock
 unaryIndex:=-1
 unarySpan:=p.Span(unaryFn.File,checkedUnary)
 for i:=range unaryFn.Blocks{
  for index,op:=range unaryFn.Blocks[i].Instrs{
   if op.Op==IRUnary&&op.Span==unarySpan{
    if unaryBlock!=nil||op.Token!=token.SUB{t.Fatal("different actual physical unary negation")}
    unaryBlock=&unaryFn.Blocks[i];unaryIndex=index
   }
  }
 }
 if unaryBlock==nil{t.Fatal("missing actual physical unary producer")}
 unaryBlock.Instrs[unaryIndex].Token=token.ADD
 verification=verifyTypedIR(p)
 refused=!unaryFn.readableGlobalOrigin.valid(p,unaryFn)&&typedIRReadableNamedResultSourceReceiptFor(p,unaryFn)==nil&&typedIRReadableNamedResultReceiptFor(p,unaryFn)==nil&&typedIRReadableRegions(p,unaryFn,owner)==nil
 unaryBlock.Instrs[unaryIndex].Token=token.SUB
 if verification!=nil||!refused||!unaryReceipt.valid(p,unaryFn)||typedIRReadableRegions(p,unaryFn,owner)==nil{t.Fatal("different physical unary token retained authority",verification)}
 // Checked len(array expression) is constant even though its
 // unevaluated element source arithmetic is not. Authenticate the
 // actual checked parent folds against their physical constants.
 unused:=readableStraightActualFunction(t,p,"Unevaluated")
 unusedReceipt:=typedIRReadableNamedResultReceiptFor(p,unused)
 unusedPkg:=p.SourcePackage(unused.Package)
 if unusedReceipt==nil||unusedPkg==nil||unusedPkg.Info==nil{t.Fatal("missing actual unevaluated operand source receipt")}
 var foldedReturn *ast.ReturnStmt
 ast.Inspect(unused.Body,func(node ast.Node)bool{
  if ret,ok:=node.(*ast.ReturnStmt);ok{if foldedReturn!=nil{t.Fatal("multiple actual folded returns")};foldedReturn=ret}
  return true
 })
 if foldedReturn==nil||len(foldedReturn.Results)!=2{t.Fatal("missing actual folded result operands")}
 var firstFold *ast.CallExpr
 for position,expr:=range foldedReturn.Results{
  call,ok:=ast.Unparen(expr).(*ast.CallExpr)
  if !ok{t.Fatal("different checked folded len source")}
  checked,known:=unusedPkg.Info.Types[call]
  expected:=constant.MakeInt64(int64(position+1))
  if !known||checked.Type==nil||checked.Value==nil||checked.Value.Kind()!=constant.Int||!constant.Compare(checked.Value,token.EQL,expected){
   t.Fatal("different checked constant parent")
  }
  nested:=0
  ast.Inspect(call,func(node ast.Node)bool{
   switch n:=node.(type){
   case *ast.UnaryExpr:
    tv,known:=unusedPkg.Info.Types[n];if !known||tv.Type==nil||tv.Value!=nil{t.Fatal("different actual unevaluated unary child")};nested++
   case *ast.BinaryExpr:
    tv,known:=unusedPkg.Info.Types[n];if !known||tv.Type==nil||tv.Value!=nil{t.Fatal("different actual unevaluated binary child")};nested++
   }
   return true
  })
  if nested!=position+1{t.Fatal("different actual unevaluated operator census",nested)}
  sourceSpan:=p.Span(unused.File,call)
  actual:=0
  for _,block:=range unused.Blocks{
   for _,op:=range block.Instrs{
    if op.Op==IRConst&&op.Span==sourceSpan{
     if op.Constant==nil||op.Constant.Kind()!=constant.Int||!constant.Compare(op.Constant,token.EQL,expected){t.Fatal("different actual folded IR constant")}
     actual++
    }
   }
  }
  if actual!=1{t.Fatal("missing exact actual folded physical parent")}
  if position==0{firstFold=call}
 }
 // Pruning is not a broad syntax exemption: change only the checked
 // constant parent value while leaving all physical IR and AST
 // occurrence addresses intact, and the source receipt must refuse.
 previous:=unusedPkg.Info.Types[firstFold]
 different:=previous;different.Value=constant.MakeInt64(3)
 unusedPkg.Info.Types[firstFold]=different
 physicalUnchanged=unused.readableGlobalOrigin.valid(p,unused)
 refused=typedIRReadableNamedResultSourceReceiptFor(p,unused)==nil&&typedIRReadableNamedResultReceiptFor(p,unused)==nil&&!unusedReceipt.valid(p,unused)
 unusedPkg.Info.Types[firstFold]=previous
 if !physicalUnchanged||!refused||!unusedReceipt.valid(p,unused)||typedIRReadableRegions(p,unused,owner)==nil{
  t.Fatal("different checked folded parent retained source authority")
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
 refused=!nested.readableGlobalOrigin.valid(p,nested)&&!nestedReceipt.valid(p,nested)&&typedIRReadableNamedResultReceiptFor(p,nested)==nil&&typedIRReadableNamedResultSourceReceiptFor(p,nested)==nil&&typedIRReadableRegions(p,nested,owner)==nil
 nestedBlock.Instrs=original
 if verification!=nil||!refused||!nestedReceipt.valid(p,nested)||typedIRReadableRegions(p,nested,owner)==nil{
  t.Fatal("nested effectful call order was not independently refused",verification)
 }
 // Preserve both operand calls' relative order and final RHS/store
 // definitions, but interleave an unrelated preceding discarded call.
 preceding:=readableStraightActualFunction(t,p,"Preceding")
 precedingReceipt:=typedIRReadableNamedResultReceiptFor(p,preceding)
 if precedingReceipt==nil||len(precedingReceipt.terms)!=1{t.Fatal("missing actual preceding effect receipt")}
 for id:=range precedingReceipt.terms{ret=id}
 precedingBlock:=&preceding.Blocks[ret]
 original=precedingBlock.Instrs
 calls:=[]int{}
 for index,op:=range original{if op.Op==IRCall{calls=append(calls,index)}}
 if len(calls)!=3||len(original[calls[0]].Results)!=0||len(original[calls[1]].Results)!=1||len(original[calls[2]].Results)!=1{
  t.Fatal("missing actual preceding discarded and operand calls")
 }
 first,second=calls[0],calls[1]
 reversed=append([]IRInstr(nil),original[:first]...)
 reversed=append(reversed,original[first+1:second+1]...)
 reversed=append(reversed,original[first])
 reversed=append(reversed,original[second+1:]...)
 if !orderedDefs(original)||!orderedDefs(reversed){t.Fatal("preceding call mutation changed final arithmetic definition order")}
 precedingBlock.Instrs=reversed
 verification=verifyTypedIR(p)
 refused=!preceding.readableGlobalOrigin.valid(p,preceding)&&!precedingReceipt.valid(p,preceding)&&
  typedIRReadableNamedResultReceiptFor(p,preceding)==nil&&typedIRReadableNamedResultSourceReceiptFor(p,preceding)==nil&&
  typedIRReadableRegions(p,preceding,owner)==nil
 precedingBlock.Instrs=original
 if verification!=nil||!refused||!precedingReceipt.valid(p,preceding)||typedIRReadableRegions(p,preceding,owner)==nil{
  t.Fatal("unrelated preceding call interleaving retained authority",verification)
 }
}
