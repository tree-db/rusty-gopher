package compiler

import(
 "bytes"
 "fmt"
 "go/constant"
 "go/token"
 "strings"
 "testing"
)

// Generic checked nonzero integer division and read-only float formal
// conversions, not a floating arithmetic/storage/relocation grant.
func TestTypedIRReadableConstantDivisionAndFloatCastActualSource(t *testing.T){
 const source=`package main
func Divide(n int)int{return n/2}
func NegativeDivisor(n int)int{return n/-1}
func Cast(f float64)int{return int(f)}
func Mixed(n int,f float64)int{return n/3+int(f)}
func Two(a,b float64)int{return int(a)+int(b)}
func Dynamic(n,d int)int{return n/d}
func FloatAdd(f float64)int{return int(f+1)}
func FloatStore(f float64)int{x:=f;return int(x)}
func FloatReturn(f float64)float64{return f}
type F float64
func FloatNamed(f F)int{return int(f)}
type N int
func TargetNamed(f float64)N{return N(f)}
func main(){println(Divide(4),NegativeDivisor(5),Cast(2.5),Mixed(6,1.5),Two(2,3),Dynamic(4,2),FloatAdd(1),FloatStore(3),FloatReturn(4),FloatNamed(2),TargetNamed(3))}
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
 for _,row:=range []struct{name string;divisions,casts int}{
  {"Divide",1,0},{"NegativeDivisor",1,0},{"Cast",0,1},{"Mixed",1,1},{"Two",0,2},
  {"Dynamic",0,0},{"FloatAdd",0,0},{"FloatStore",0,0},{"FloatReturn",0,0},{"FloatNamed",0,0},{"TargetNamed",0,0},
 }{
  fn:=readableStraightActualFunction(t,p,row.name)
  positive:=row.divisions!=0||row.casts!=0
  region:=typedIRReadableRegions(p,fn,owner)
  if (region!=nil)!=positive{t.Fatal("different actual bounded scalar cast/divide region",row.name,region!=nil)}
  if positive{
   extra,ok:=typedIRReadableExtras(p,fn,owner)
   if !ok||extra==nil||len(extra.divisions)!=row.divisions||len(extra.remainders)!=0{t.Fatal("different actual checked constant division census",row.name)}
   count:=0
   if extra.float!=nil{if !extra.float.valid(p,fn,owner){t.Fatal("stale actual float receipt")};count=len(extra.float.casts)}
   if count!=row.casts{t.Fatal("different actual checked float conversion census",row.name,count)}
  }
  body:=readableStraightFunctionText(t,p,fn)
  if positive&&row.casts!=0{
   for _,block:=range fn.Blocks[1:]{for _,op:=range block.Instrs{
    if !typedIRReadableFloatOperation(p,fn,op){continue}
    if len(op.Results)!=1{t.Fatal("different actual bounded float receipt operation")}
    name:=fmt.Sprintf("t_%d",op.Results[0])
    if strings.Count(body,"\nlet mut "+name+": ")!=1||strings.Count(body,"\n"+name+" = ")!=1||
     strings.Contains(body,"\nlet "+name+": "){t.Fatal("float load/cast received new SSA relocation authority",row.name,body)}
   }}
  }
  if strings.Contains(body,"match pc {")==positive||readableLocalRawControl(body){t.Fatal("different actual combined bounded cast/divide presentation",row.name,body)}
  for _,prior:=range programs[:3]{
   raw:=readableStraightFunctionText(t,prior,readableStraightActualFunction(t,prior,row.name))
   if !strings.Contains(raw,"match pc {")||readableLocalRawControl(raw){t.Fatal("different default/separate presentation",row.name)}
  }
 }
 divide:=readableStraightActualFunction(t,p,"Divide")
 extra,ok:=typedIRReadableExtras(p,divide,owner)
 if !ok||extra==nil||len(extra.divisions)!=1{t.Fatal("missing actual constant division proof")}
 var quotient *IRInstr
 var blockID IRBlockID
 for _,block:=range divide.Blocks[1:]{for i:=range block.Instrs{
  if block.Instrs[i].Op==IRBinary&&block.Instrs[i].Token==token.QUO{quotient=&block.Instrs[i];blockID=block.ID}
 }}
 if quotient==nil||blockID==0||!extra.constantDivisorAllowed(p,divide,*quotient){t.Fatal("missing actual quotient")}
 proof:=extra.divisions[quotient.Span]
 producer:=&divide.Blocks[proof.producerBlock].Instrs[proof.producerIndex]
 old:=producer.Constant;producer.Constant=constant.MakeInt64(3)
 _,freshOK:=typedIRReadableExtras(p,divide,owner)
 refused:=!extra.constantDivisorAllowed(p,divide,*quotient)&&!freshOK&&typedIRReadableRegions(p,divide,owner)==nil
 producer.Constant=old
 if !refused||typedIRReadableRegions(p,divide,owner)==nil{t.Fatal("changed actual checked divisor retained authority")}
 two:=readableStraightActualFunction(t,p,"Two")
 extra,ok=typedIRReadableExtras(p,two,owner)
 if !ok||extra==nil||extra.float==nil||len(extra.float.casts)!=2{t.Fatal("missing actual two float conversions")}
 var left,right *IRInstr
 for _,block:=range two.Blocks[1:]{for i:=range block.Instrs{
  op:=&block.Instrs[i]
  if op.Op==IRConvert{if left==nil{left=op}else{right=op}}
 }}
 if left==nil||right==nil||left.Inputs[0]==right.Inputs[0]{t.Fatal("missing distinct checked float cast inputs")}
 a,b:=left.Inputs[0],right.Inputs[0]
 left.Inputs[0],right.Inputs[0]=b,a
 _,freshOK=typedIRReadableExtras(p,two,owner)
 refused=!extra.float.valid(p,two,owner)&&!freshOK&&typedIRReadableRegions(p,two,owner)==nil
 left.Inputs[0],right.Inputs[0]=a,b
 if !refused||!extra.float.valid(p,two,owner)||typedIRReadableRegions(p,two,owner)==nil{
  t.Fatal("exchanged actual float operands retained authority")
 }
}
