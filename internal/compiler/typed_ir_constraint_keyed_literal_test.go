package compiler

import (
 "go/ast"
 "go/types"
 "testing"
)

const typedIRConstraintKeyedLiteralNeutral = `package main
type shape[T any] interface{~struct{Left T; Right T}}
type pair[T any] struct{Left T; Right T}
type other struct{Left int; Right int}
type count int
func mark[T any](label string,v T)T{println(label);return v}
func construct[T any,U shape[T]](left,right T)U{
    return U{Right:mark("right",right),Left:mark("left",left)}
}
func main(){
    a:=construct[int,pair[int]](2,9)
    println("pair",a.Left,a.Right)
    b:=construct[string,struct{Left string; Right string}]("left","right")
    println("word",b.Left,b.Right)
    c:=construct[int,other](14,21)
    println("other",c.Left,c.Right)
    d:=construct[count,pair[count]](3,10)
    println("nominal",int(d.Left),int(d.Right))
}
`

func TestTypedIRConstraintKeyedLiteralPhysicalAndNativeParity(t *testing.T){
 p:=lowerConcreteIRSource(t,typedIRConstraintKeyedLiteralNeutral)
 seen:=0
 for _,f:=range p.Functions{
  fn,_:=p.Symbols[f.Symbol].Object.(*types.Func)
  if fn==nil||fn.Origin().Name()!="construct"{continue}
  pkg:=p.SourcePackage(f.Package)
  var literal *ast.CompositeLit
  ast.Inspect(f.Body,func(n ast.Node)bool{
   if c,ok:=n.(*ast.CompositeLit);ok{
    if _,param:=types.Unalias(pkg.Info.TypeOf(c)).(*types.TypeParam);param{
     if literal!=nil{t.Fatal("duplicate checked constraint literal")}
     literal=c
    }
   }
   return true
  })
  if literal==nil||len(literal.Elts)!=2{t.Fatal("missing checked constraint literal")}
  param:=types.Unalias(pkg.Info.TypeOf(literal)).(*types.TypeParam)
  constraint:=types.Unalias(param.Constraint()).Underlying().(*types.Interface)
  if constraint.NumEmbeddeds()!=1{t.Fatal("different independent source constraint")}
  union,ok:=constraint.EmbeddedType(0).(*types.Union)
  if !ok||union.Len()!=1||!union.Term(0).Tilde(){t.Fatal("missing exact checked structural term")}
  template,ok:=union.Term(0).Type().Underlying().(*types.Struct)
  if !ok||template.NumFields()!=2{t.Fatal("missing exact checked literal template")}
  for j,ordinal:=range []int{1,0}{
   key:=literal.Elts[j].(*ast.KeyValueExpr).Key.(*ast.Ident)
   field,_:=pkg.Info.Uses[key].(*types.Var)
   if field==nil||field.Origin()!=template.Field(ordinal).Origin(){t.Fatal("different actual checked key origin",key.Name)}
  }
  count:=0
  for _,b:=range f.Blocks{
   defs:=map[IRValueID]IRInstr{}
   for _,op:=range b.Instrs{
    if op.Op==IRComposite&&op.Span==p.SpanNode(literal){
     if len(op.Results)!=1||len(op.Inputs)!=2||len(op.CompositeKeys)!=2||
      len(op.CompositeKeys[0])!=1||op.CompositeKeys[0][0]!=1||
      len(op.CompositeKeys[1])!=1||op.CompositeKeys[1][0]!=0{t.Fatal("different checked reverse keyed field order")}
     record,ok:=p.Types[f.Values[op.Results[0]].Type].Go.Underlying().(*types.Struct)
     if !ok||record.NumFields()!=2{t.Fatal("different actual concrete record")}
     for j,ordinal:=range []int{1,0}{
      if record.Field(ordinal).Origin()==template.Field(ordinal).Origin(){t.Fatal("fixture failed to distinguish template and concrete origins")}
      sample:=defs[op.Inputs[j]]
      if sample.Op!=IRCall||sample.Symbol==0||int(sample.Symbol)>=len(p.Symbols){t.Fatal("different actual sampled field input")}
      target,_:=p.Symbols[sample.Symbol].Object.(*types.Func)
      if target==nil||target.Origin().Name()!="mark"||sample.Instance==0{t.Fatal("different actual sampled generic field input")}
      if !types.Identical(p.Types[f.Values[op.Inputs[j]].Type].Go,record.Field(ordinal).Type()){
       t.Fatal("different actual concrete field type")
      }
     }
     count++
    }
    for _,v:=range op.Results{defs[v]=op}
   }
  }
  if count!=1{t.Fatal("different exact concrete constraint literal count",count)}
  seen++
 }
 if seen!=4||verifyTypedIR(p)!=nil{t.Fatal("different exact four concrete instances",seen)}
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-keyed-constraint-literal",func(*testing.T)string{return typedIRConstraintKeyedLiteralNeutral},"","right\nleft\npair 2 9\nright\nleft\nword left right\nright\nleft\nother 14 21\nright\nleft\nnominal 3 10\n")
}

// A shared constraint node may be embedded through two different named
// interfaces. Explicit and elided pointer-keyed literals both retain the
// same checked structural field identity after actual specialization.
func TestTypedIRConstraintKeyedLiteralDiamondAndPointerForms(t *testing.T){
 const source=`package main
type Shape interface{~struct{Left,Right int}}
type West interface{Shape}
type East interface{Shape}
type Both interface{West;East}
type Record struct{Left,Right int}
func makeRecord[T Both](a,b int)T{return T{Right:b,Left:a}}
func makePointers[T Both](a,b int)[]*T{
 return []*T{{Right:b,Left:a},&T{Right:a,Left:b}}
}
func main(){
 value:=makeRecord[Record](3,8)
 println(value.Left,value.Right)
 ptrs:=makePointers[Record](4,9)
 println(ptrs[0].Left,ptrs[0].Right,ptrs[1].Left,ptrs[1].Right)
}
`
 p:=lowerConcreteIRSource(t,source)
 counts:=map[string]int{}
 for _,f:=range p.Functions{
  obj,_:=p.Symbols[f.Symbol].Object.(*types.Func)
  if obj==nil{continue}
  name:=obj.Origin().Name()
  if name!="makeRecord"&&name!="makePointers"{continue}
  for _,block:=range f.Blocks{for _,op:=range block.Instrs{
   if op.Op!=IRComposite||len(op.Results)!=1{continue}
   actual:=p.Types[f.Values[op.Results[0]].Type].Go
   pointer,ptr:=types.Unalias(actual).Underlying().(*types.Pointer)
   if ptr{actual=pointer.Elem()}
   record,ok:=types.Unalias(actual).Underlying().(*types.Struct);if !ok{continue}
   if record.NumFields()!=2||len(op.CompositeKeys)!=2||
    len(op.CompositeKeys[0])!=1||op.CompositeKeys[0][0]!=1||
    len(op.CompositeKeys[1])!=1||op.CompositeKeys[1][0]!=0||
    ptr!=(name=="makePointers"){t.Fatal("different concrete diamond keyed literal identity",name)}
   counts[name]++
  }}
 }
 if counts["makeRecord"]!=1||counts["makePointers"]!=2||len(counts)!=2||verifyTypedIR(p)!=nil{t.Fatal("different exact diamond/pointer literal roster",counts)}
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-keyed-constraint-diamond-pointer",func(*testing.T)string{return source},"","3 8\n4 9 9 4\n")
}

// A retained result's checked structural destination needs the same
// canonical field proof and exact physical operand ordinal in the
// concrete generic caller. No other region/receiver authority changes.
func TestTypedIRConstraintKeyedLiteralRetainedResultContext(t *testing.T){
 const source=`package main
type Result []int
type Pair struct{A,B []int}
type Shape interface{~struct{A,B []int}}
type Counter struct{Rows Result}
func(c Counter) Add(n int)Result{c.Rows[0]+=n;return c.Rows}
func apply(n int,f func(int)Result)Result{return f(n)}
func assemble[T Shape](old Result,alternate []int)T{
 c:=Counter{Rows:old}
 root:=c.Add
 copied:=root
 pair:=T{B:alternate,A:(apply(5,copied))}
 return pair
}
func worker(out chan any){out<-uint16(6)}
func main(){
 old:=Result{2,3}
 alternate:=[]int{8,9}
 out:=make(chan any,1);go worker(out)
 pair:=assemble[Pair](old,alternate)
 println(pair.A[0],pair.B[0],old[0],(<-out).(uint16))
}
`
 p,b,_:=typedIRCheckedParentDynamicRegionCommand(t,source)
 owner:=readableStraightActualFunction(t,p,"assemble")
 inspect:=func()*typedIRRetainedFormalTransfer{
  t.Helper()
  closures,ok:=prepareTypedIRRegionImmediateClosures(b)
  if !ok||closures==nil{t.Fatal("missing actual independent closure inventory")}
  edges,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
  if !ok||len(edges)!=2||len(targets)!=1||len(closures.retainedMethodCopies)!=1{t.Fatal("missing actual generic retained-result structural receipt",ok,len(edges),len(targets))}
  for _,r:=range closures.retainedMethodCopies{
   if r==nil||r.owner!=owner||r.transfer==nil||r.transfer.caller!=owner{t.Fatal("different actual concrete retained-result caller")}
   return r.transfer
  }
  t.Fatal("missing exact retained transfer");return nil
 }
 receipt:=inspect()
 call:=owner.Blocks[receipt.call.block].Instrs[receipt.call.index]
 if len(call.Results)!=1{t.Fatal("different actual retained result")}
 block:=&owner.Blocks[receipt.call.block]
 convertAt:=receipt.call.index+1
 convert:=block.Instrs[convertAt]
 if convert.Op!=IRConvert||len(convert.Results)!=1||len(convert.Inputs)!=1||convert.Inputs[0]!=call.Results[0]{t.Fatal("missing actual named-to-field result conversion")}
 var selected *IRInstr
 for j:=convertAt+1;j<len(block.Instrs);j++{
  i:=&block.Instrs[j]
  if i.Op==IRComposite&&len(i.Inputs)==2&&i.Inputs[1]==convert.Results[0]{
   if selected!=nil{t.Fatal("duplicate actual generic structural consumer")}
   selected=i
  }
 }
 if selected==nil||len(selected.CompositeKeys)!=2||len(selected.CompositeKeys[0])!=1||
  selected.CompositeKeys[0][0]!=1||len(selected.CompositeKeys[1])!=1||selected.CompositeKeys[1][0]!=0{
  t.Fatal("different exact retained result destination ordinal")
 }
 original:=selected.CompositeKeys
 selected.CompositeKeys=[][]int{{0},{1}}
 if err:=verifyTypedIR(p);err!=nil{selected.CompositeKeys=original;t.Fatal("copied same-typed swapped fields must remain ordinary verifier valid",err)}
 closures,ok:=prepareTypedIRRegionImmediateClosures(b)
 if !ok||closures==nil{selected.CompositeKeys=original;t.Fatal("copied fields changed unrelated closure proof")}
 edges,targets,ok:=typedIRRegionImmediateMethodsWithClosures(b,closures)
 selected.CompositeKeys=original
 if ok||edges!=nil||targets!=nil{t.Fatal("copied field ordinal borrowed checked retained-result authority")}
 if err:=verifyTypedIR(p);err!=nil{t.Fatal("actual generic structural source did not restore",err)}
 inspect()
 typedIRNumericProductionParityExactSourceFirst(t,"example.test/ordinary-keyed-constraint-retained-result",func(*testing.T)string{return source},"","7 8 7 6\n")
}
