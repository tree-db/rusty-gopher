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
