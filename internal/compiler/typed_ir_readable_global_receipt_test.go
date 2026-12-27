package compiler

import (
 "bytes"
 "go/types"
 "strings"
 "testing"
)

func TestTypedIRReadableCheckedGlobalScalarPlaces(t *testing.T){
 const source=`package main
var x,y=11,3
var escaped int
func Adjust(n int)int{
 x,y=y+n,x
 {var x int;x=n;y=x+y}
 return x+y
}
func Poison(n int)int{p:=&escaped;*p=n;return escaped}
func Escaped(n int)int{escaped=n;return escaped}
func Compound(n int)int{x+=n;return x}
func TuplePair()(int,int){return 7,8}
func Tuple(){x,y=TuplePair()}
type Named int
func Converted(n Named){x=int(n)}
func main(){println(Adjust(2),Poison(7),Escaped(9),Compound(1));Tuple();Converted(2)}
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
  if !bytes.Equal(other.Compiler.files["go2rust-manifest.json"],p.Compiler.files["go2rust-manifest.json"]){t.Fatal("presentation changed actual source ownership")}
 }
 fn:=readableStraightActualFunction(t,p,"Adjust")
 pkg:=p.SourcePackage(fn.Package)
 if pkg==nil||pkg.Type==nil{t.Fatal("missing actual checked package")}
 ids:=make(map[string]IRSymbolID)
 for _,name:=range []string{"x","y","escaped"}{
  object,ok:=pkg.Type.Scope().Lookup(name).(*types.Var)
  if !ok||object==nil{t.Fatal("missing actual checked package global",name)}
  ids[name]=p.symbolIDs[object]
  if ids[name]==0{t.Fatal("missing actual global symbol",name)}
 }
 if owner.globalPresentation[ids["x"]]==0||owner.globalPresentation[ids["y"]]==0||
  owner.globalPresentation[ids["escaped"]]!=0{t.Fatal("different exact ordinary/escaped global roster",owner.globalPresentation)}
 init:=p.Packages[fn.Package].InitFunction
 if init==0||p.Function(init)==nil||!p.Function(init).InitOwner||typedIRReadableRegions(p,p.Function(init),owner)!=nil{
  t.Fatal("global initialization acquired new structured authority")
 }
 for _,name:=range []string{"Adjust","Poison","Escaped","Compound","Tuple","Converted"}{
  f:=readableStraightActualFunction(t,p,name)
  region:=typedIRReadableRegions(p,f,owner)
  positive:=name=="Adjust"
  if (region!=nil)!=positive{t.Fatalf("different actual global admission %s region=%v",name,region!=nil)}
  body:=readableStraightFunctionText(t,p,f)
  if strings.Contains(body,"match pc {")==positive||readableLocalRawControl(body){t.Fatal("different combined structure",name,body)}
  for _,other:=range programs[:3]{
   raw:=readableStraightFunctionText(t,other,readableStraightActualFunction(t,other,name))
   if !strings.Contains(raw,"match pc {")||readableLocalRawControl(raw){t.Fatal("default/separate presentation changed",name,raw)}
  }
 }
 tuple:=readableStraightActualFunction(t,p,"Tuple")
 if _,ok:=typedIRReadableGlobals(p,tuple,owner);ok{t.Fatal("tuple RHS acquired unproved global receipt")}
 global,ok:=typedIRReadableGlobals(p,fn,owner)
 if !ok||global==nil{t.Fatal("missing actual checked global receipt")}
 // Swap two actual original global reads with distinct checked
 // objects. Both symbols and aggregate counts remain unchanged,
 // but the source operand join and stale physical receipt must fail.
 var first,second *IRInstr
 var firstKey typedIRReadableGlobalInstructionKey
 var firstSymbol IRSymbolID
 for bi:=1;bi<len(fn.Blocks);bi++{
  block:=&fn.Blocks[bi]
  for j:=range block.Instrs{
   op:=&block.Instrs[j]
   if op.Op!=IRLoad||len(op.Places)!=1{continue}
   proof,known:=global.places[op.Places[0]]
   if !known{continue}
   if first==nil{first=op;firstSymbol=proof.symbol;firstKey=typedIRReadableGlobalInstructionKey{block.ID,j};continue}
   if proof.symbol!=firstSymbol&&second==nil{second=op}
  }
 }
 if first==nil||second==nil{t.Fatal("missing actual distinct global loads")}
 a,b:=first.Places[0],second.Places[0]
 first.Places[0],second.Places[0]=b,a
 staleRefused:=!typedIRReadableGlobalInstruction(p,fn,owner,global,firstKey.block,firstKey.index,*first)
 freshRefused:=typedIRReadableRegions(p,fn,owner)==nil
 first.Places[0],second.Places[0]=a,b
 if !staleRefused||!freshRefused||typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("actual exchanged global operands did not fail closed")}

 // Same checked destinations and store order, but swap the sampled
 // same-typed RHS inputs before a new receipt is constructed.
 var left,right *IRInstr
 var leftKey typedIRReadableGlobalInstructionKey
 var leftSymbol IRSymbolID
 for bi:=1;bi<len(fn.Blocks);bi++{
  block:=&fn.Blocks[bi]
  for j:=range block.Instrs{
   op:=&block.Instrs[j]
   if op.Op!=IRStore||len(op.Places)!=1||len(op.Inputs)!=1{continue}
   proof,known:=global.places[op.Places[0]]
   if !known{continue}
   if left==nil{left=op;leftSymbol=proof.symbol;leftKey=typedIRReadableGlobalInstructionKey{block.ID,j};continue}
   if right==nil&&op.Span==left.Span&&proof.symbol!=leftSymbol{right=op}
  }
 }
 if left==nil||right==nil||left.Inputs[0]==right.Inputs[0]||fn.Values[left.Inputs[0]].Type!=fn.Values[right.Inputs[0]].Type{
  t.Fatal("missing actual same-typed staged distinct global store inputs")
 }
 aValue,bValue:=left.Inputs[0],right.Inputs[0]
 left.Inputs[0],right.Inputs[0]=bValue,aValue
 staleRefused=!typedIRReadableGlobalInstruction(p,fn,owner,global,leftKey.block,leftKey.index,*left)
 _,freshOK:=typedIRReadableGlobals(p,fn,owner)
 freshRefused=!freshOK&&typedIRReadableRegions(p,fn,owner)==nil
 left.Inputs[0],right.Inputs[0]=aValue,bValue
 if !staleRefused||!freshRefused||typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("actual exchanged staged RHS operands did not fail closed")}

 escaped:=readableStraightActualFunction(t,p,"Poison")
 address:=false
 for _,block:=range escaped.Blocks[1:]{for _,op:=range block.Instrs{
  if op.Op==IRAddress{for _,id:=range op.Places{if id!=0&&int(id)<len(escaped.Places)&&escaped.Places[id].Symbol==ids["escaped"]{address=true}}}
 }}
 if !address{t.Fatal("missing actual global address escape control")}
 // Structural adverse worker opcode: the optional candidate roster
 // must clear before any individual ordinary function can acquire it.
 copyRoster:=make(map[IRSymbolID]IRFileID)
 for id,file:=range owner.globalPresentation{copyRoster[id]=file}
 var worker *IRInstr
 for bi:=1;bi<len(fn.Blocks)&&worker==nil;bi++{if len(fn.Blocks[bi].Instrs)>0{worker=&fn.Blocks[bi].Instrs[0]}}
 if worker==nil{t.Fatal("missing actual physical operation for adverse worker control")}
 old:=worker.Op
 worker.Op=IRGo
 pruneTypedIRReadableGlobalPresentation(p,copyRoster)
 worker.Op=old
 if len(copyRoster)!=0||typedIRReadableRegions(p,fn,owner)==nil{t.Fatal("worker adverse roster did not clear")}
}
