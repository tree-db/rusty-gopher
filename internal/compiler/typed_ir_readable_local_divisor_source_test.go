package compiler

import(
 "bytes"
 "go/ast"
 "go/constant"
 "strings"
 "testing"
)

// Dynamic Go operands are admitted only if the actual source local is
// initialized once to a checked nonzero constant, and that exact store
// dominates every original read. No arbitrary runtime divisor grant.
func TestTypedIRReadableLocalNonzeroDivisorsActualSource(t *testing.T){
 const source=`package main
func Quotient(n int)int{var d int=3;return n/d}
func Remainder(n int)int{var d int=-3;return n%d}
func Width(n int8)int8{var d int8=-1;return n/d}
func Unsigned(n uint16)uint16{var d uint16=3;return n%d}
func Mixed(n int)int{var d int=3;return n/d+n%2}
func Loop(n int)int{var d int=3;sum:=0;for i:=0;i<n;i++{sum+=i/d};return sum}
func Joined(n int,flag bool)int{var d int=3;if flag{n=n+1};return n/d}
func Writable(n int)int{var d int=3;d=2;return n/d}
func Parameter(n,d int)int{return n/d}
func Zero(n int)int{var d int=0;return n/d}
func Conditional(n int,flag bool)int{var d int;if flag{d=3};return n/d}
func Address(n int)int{var d int=3;p:=&d;*p=2;return n/d}
func main(){println(Quotient(8),Remainder(-8),Width(-128),Unsigned(8),Mixed(5),Loop(5),Joined(8,true),Joined(8,false));println(Writable(8),Parameter(8,2),Conditional(8,true),Address(8),Zero(8))}
`
 profiles:=[]struct{locals,modules bool}{{false,false},{true,false},{false,true},{true,true}}
 var programs []*IRProgram
 var owners []*typedIRReadableModulePlan
 for _,profile:=range profiles{
  p,owner:=readableStraightActualOutput(t,source,profile.locals,profile.modules)
  if len(p.Compiler.files["go2rust-manifest.json"])==0{t.Fatal("missing actual checked source manifest")}
  programs=append(programs,p);owners=append(owners,owner)
 }
 p,owner:=programs[3],owners[3]
 for _,prior:=range programs[:3]{
  if !bytes.Equal(prior.Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){t.Fatal("different actual source manifest")}
 }
 for _,row:=range []struct{name,operator string;allowed bool}{
  {"Quotient","wrapping_div(",true},{"Remainder","wrapping_rem(",true},{"Width","wrapping_div(",true},{"Unsigned","wrapping_rem(",true},
  {"Mixed","wrapping_div(",true},{"Loop","wrapping_div(",true},{"Joined","wrapping_div(",true},
  {"Writable","",false},{"Parameter","",false},{"Zero","",false},{"Conditional","",false},{"Address","",false},
 }{
  fn:=readableStraightActualFunction(t,p,row.name)
  extra,ok:=typedIRReadableExtras(p,fn,owner)
  body:=readableStraightFunctionText(t,p,fn)
  if (ok&&extra!=nil&&extra.localDivisors!=nil)!=row.allowed||(typedIRReadableRegions(p,fn,owner)!=nil)!=row.allowed||
   strings.Contains(body,"match pc {")==row.allowed||readableLocalRawControl(body){
   t.Fatal("different actual checked nonzero-local scope",row.name,body)
  }
  if row.allowed&&(!strings.Contains(body,row.operator)||len(extra.localDivisors.inits)!=1||len(extra.localDivisors.ops)!=1){
   t.Fatal("different actual original divisor receipt",row.name)
  }
  if row.name=="Mixed"&&(len(extra.remainders)!=1||!strings.Contains(body,"wrapping_rem(")){t.Fatal("prior nonzero constant path changed")}
  for _,prior:=range programs[:3]{
   original:=readableStraightFunctionText(t,prior,readableStraightActualFunction(t,prior,row.name))
   if !strings.Contains(original,"match pc {")||readableLocalRawControl(original){t.Fatal("different original dispatcher profile",row.name)}
  }
 }
 fn:=readableStraightActualFunction(t,p,"Quotient")
 extra,ok:=typedIRReadableExtras(p,fn,owner)
 graph:=typedIRReadablePhysicalGraph(p,fn)
 if !ok||extra==nil||extra.localDivisors==nil||graph==nil||!typedIRReadableTopological(graph,fn.Entry){t.Fatal("missing actual local divisor proof")}
 dom:=typedIRReadableAncestorTree(graph,false)
 receipt:=extra.localDivisors
 if !receipt.valid(p,fn,owner,dom)||len(receipt.inits)!=1||len(receipt.reads)!=1{t.Fatal("different actual local initializer/read proof")}
 var init typedIRReadableLocalDivisorInit
 for _,row:=range receipt.inits{init=row}
 var read typedIRReadableLocalDivisorLoad
 for _,row:=range receipt.reads{read=row}
 if init.storeBlock!=read.block||init.storeIndex>=read.index{t.Fatal("missing actual ordered local store/read")}
 block:=&fn.Blocks[init.storeBlock]
 producerIndex:=-1
 for index,op:=range block.Instrs{
  if op.Op==IRConst&&len(op.Results)==1&&op.Results[0]==init.valueID{
   if producerIndex>=0{t.Fatal("multiple actual local constant producers")};producerIndex=index
  }
 }
 if producerIndex<0{t.Fatal("missing actual original nonzero physical constant")}
 // Same typed physical token value, but different exact source value.
 oldConstant:=block.Instrs[producerIndex].Constant
 block.Instrs[producerIndex].Constant=constant.MakeInt64(0)
 verification:=verifyTypedIR(p)
 _,fresh:=typedIRReadableExtras(p,fn,owner)
 refused:=!fresh&&!receipt.valid(p,fn,owner,dom)&&typedIRReadableRegions(p,fn,owner)==nil
 block.Instrs[producerIndex].Constant=oldConstant
 if verification!=nil||!refused||!receipt.valid(p,fn,owner,dom){t.Fatal("different physical initializer retained nonzero authority",verification)}
 // Preserve all physical operations and type/SSA identities; move the
 // initializer store after the actual local load. A fresh structural
 // source receipt alone is not an actual dominance proof.
 original:=block.Instrs
 moved:=append([]IRInstr(nil),original[:init.storeIndex]...)
 moved=append(moved,original[init.storeIndex+1:read.index+1]...)
 moved=append(moved,original[init.storeIndex])
 moved=append(moved,original[read.index+1:]...)
 block.Instrs=moved
 verification=verifyTypedIR(p)
 staged,ok:=typedIRReadableExtras(p,fn,owner)
 refused=ok&&staged!=nil&&staged.localDivisors!=nil&&!staged.localDivisors.valid(p,fn,owner,dom)&&!receipt.valid(p,fn,owner,dom)&&typedIRReadableRegions(p,fn,owner)==nil
 block.Instrs=original
 if verification!=nil||!refused||!receipt.valid(p,fn,owner,dom){t.Fatal("nondominating actual initializer retained authority",verification)}
 // Independent checked source-only mutation leaves physical IR intact.
 var initializer ast.Expr
 ast.Inspect(fn.Body,func(node ast.Node)bool{
  if v,ok:=node.(*ast.ValueSpec);ok&&p.Span(fn.File,v)==init.declSpan{
   if initializer!=nil||len(v.Values)!=1{t.Fatal("different actual source initializer")};initializer=ast.Unparen(v.Values[0])
  }
  return true
 })
 pkg:=p.SourcePackage(fn.Package)
 if initializer==nil||pkg==nil||pkg.Info==nil{t.Fatal("missing checked original initializer")}
 previous:=pkg.Info.Types[initializer]
 changed:=previous;changed.Value=constant.MakeInt64(0)
 pkg.Info.Types[initializer]=changed
 verification=verifyTypedIR(p)
 _,fresh=typedIRReadableExtras(p,fn,owner)
 refused=!fresh&&!receipt.valid(p,fn,owner,dom)&&typedIRReadableRegions(p,fn,owner)==nil
 pkg.Info.Types[initializer]=previous
 if verification!=nil||!refused||!receipt.valid(p,fn,owner,dom)||typedIRReadableRegions(p,fn,owner)==nil{
  t.Fatal("changed checked source initializer retained authority",verification)
 }
 // Distinct actual CFG dominance control: the original initializer
 // sequence is source-correct and physically intact, but moved to one
 // branch arm while the original divisor read remains after the join.
 // Source/physical structural admission alone must not suffice.
 joined:=readableStraightActualFunction(t,p,"Joined")
 joinedExtra,ok:=typedIRReadableExtras(p,joined,owner)
 joinedGraph:=typedIRReadablePhysicalGraph(p,joined)
 if !ok||joinedExtra==nil||joinedExtra.localDivisors==nil||joinedGraph==nil||!typedIRReadableTopological(joinedGraph,joined.Entry){
  t.Fatal("missing actual joined local divisor source proof")
 }
 joinedDom:=typedIRReadableAncestorTree(joinedGraph,false)
 joinedReceipt:=joinedExtra.localDivisors
 if !joinedReceipt.valid(p,joined,owner,joinedDom)||len(joinedReceipt.inits)!=1||len(joinedReceipt.reads)!=1{
  t.Fatal("different original joined divisor dominance")
 }
 for _,row:=range joinedReceipt.inits{init=row}
 for _,row:=range joinedReceipt.reads{read=row}
 start:=&joined.Blocks[init.storeBlock]
 if init.storeBlock==read.block||start.Term.Kind!=IRBranch||len(start.Term.Targets)!=2||
  start.Term.Targets[0]==read.block||start.Term.Targets[0]==start.Term.Targets[1]{
  t.Fatal("different actual joined source branch shape")
 }
 arm:=&joined.Blocks[start.Term.Targets[0]]
 ci:=-1
 for index,op:=range start.Instrs{
  if op.Op==IRConst&&len(op.Results)==1&&op.Results[0]==init.valueID{
   if ci>=0{t.Fatal("duplicate joined initializer producer")};ci=index
  }
 }
 if ci<0||ci+1!=init.declareIndex||init.declareIndex+1!=init.storeIndex||
  start.Instrs[init.declareIndex].Op!=IRDeclare||start.Instrs[init.storeIndex].Op!=IRStore{
  t.Fatal("different actual original contiguous initializer")
 }
 // Move the exact original producer/declaration/store together;
 // their existing source identities and operand ordering stay intact.
 originalStart,originalArm:=start.Instrs,arm.Instrs
 movedInit:=append([]IRInstr(nil),originalStart[ci:init.storeIndex+1]...)
 start.Instrs=append(append([]IRInstr(nil),originalStart[:ci]...),originalStart[init.storeIndex+1:]...)
 arm.Instrs=append(movedInit,originalArm...)
 verification=verifyTypedIR(p)
 staged,ok=typedIRReadableExtras(p,joined,owner)
 mutatedGraph:=typedIRReadablePhysicalGraph(p,joined)
 var mutatedDom *typedIRReadableAncestors
 if mutatedGraph!=nil&&typedIRReadableTopological(mutatedGraph,joined.Entry){mutatedDom=typedIRReadableAncestorTree(mutatedGraph,false)}
 refused=verification==nil&&ok&&staged!=nil&&staged.localDivisors!=nil&&mutatedDom!=nil&&
  !staged.localDivisors.valid(p,joined,owner,mutatedDom)&&!joinedReceipt.valid(p,joined,owner,mutatedDom)&&typedIRReadableRegions(p,joined,owner)==nil
 start.Instrs,arm.Instrs=originalStart,originalArm
 if !refused||!joinedReceipt.valid(p,joined,owner,joinedDom)||typedIRReadableRegions(p,joined,owner)==nil{
  t.Fatal("bypassed actual initializer retained authority or failed independent structural proof",verification)
 }
}
