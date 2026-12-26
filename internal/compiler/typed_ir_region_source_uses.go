package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)

// A checked complete entered instance graph, rather than only a missing
// physical frame, can establish that a lexical function body was never
// emitted. Any reached physical instance/literal must still be examined.
func typedIRGlobalUnemittedLexicalOwner(p *IRProgram,b *typedIRInstanceBindings,src *Package,parents map[ast.Node]ast.Node,owner ast.Node)bool{
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||src==nil||src.Type==nil||src.Info==nil||owner==nil||
  b.Graph.packages[src.Type]!=src||b.Graph.expanded!=len(b.Graph.instances){return false}
 switch fn:=owner.(type){
 case *ast.FuncDecl:
  if fn==nil||fn.Name==nil||fn.Body==nil{return false}
  obj,ok:=src.Info.Defs[fn.Name].(*types.Func);if !ok||obj==nil||obj.Pkg()!=src.Type{return false}
  origin:=obj.Origin();decl,ok:=b.Graph.decls[origin]
  if !ok||decl.p!=src||decl.decl!=fn||len(b.Graph.byOrigin[origin])!=0{return false}
  for j,instance:=range b.Graph.Instances(){
   if instance==nil||instance.ID!=IRInstanceID(j+1)||b.Graph.Instance(instance.ID)!=instance{return false}
   if instance.Decl==fn||instance.Origin==origin{return false}
  }
  for _,f:=range p.Functions{if f==nil||f.Decl==fn||f.Body==fn.Body{return false}}
  return true
 case *ast.FuncLit:
  if fn==nil||fn.Body==nil||src.Info.TypeOf(fn)==nil{return false}
  if _,ok:=types.Unalias(src.Info.TypeOf(fn)).Underlying().(*types.Signature);!ok{return false}
  lexical,ok:=b.Graph.lexicalParent[fn]
  if !ok||lexical!=typedIRNearestOwner(parents,fn){return false}
  for j,closure:=range b.Graph.Closures(){
   if closure==nil||closure.ID!=IRClosureID(j+1)||b.Graph.Closure(closure.ID)!=closure{return false}
   if closure.Literal==fn{return false}
  }
  for _,f:=range p.Functions{if f==nil||f.Body==fn.Body{return false}}
  return true
 }
 return false
}

// Checked declaration-only expressions are not runtime constants at the
// declaration's span. Rejoin the actual constant/type context and actual
// checked value; the complete physical census still fences every use.
func typedIRGlobalDeclarationOnlyUse(p *IRProgram,b *typedIRInstanceBindings,src *Package,id IRSymbolID,use *ast.Ident,parents map[ast.Node]ast.Node)bool{
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||src==nil||src.Type==nil||src.Info==nil||
  b.Graph.packages[src.Type]!=src||b.Graph.expanded!=len(b.Graph.instances)||id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id||
  use==nil||src.Info.Uses[use]!=p.Symbols[id].Object{return false}
 span:=p.SpanNode(use);if span.File==0{return false}
 physicalAbsent:=func()bool{
  for _,f:=range p.Functions{
   if f==nil||p.Function(f.Symbol)!=f{return false}
   for _,pl:=range f.Places[1:]{if pl.Symbol==id&&pl.Span==span{return false}}
  }
  return true
 }
 for n:=ast.Node(use);n!=nil;n=parents[n]{
  switch n.(type){case *ast.FuncDecl,*ast.FuncLit:return false}
  switch outer:=parents[n].(type){
  case *ast.ArrayType:
   if outer.Len!=n||outer.Len==nil{continue}
   checked,ok:=src.Info.Types[outer.Len];if !ok||checked.Type==nil||checked.Value==nil||checked.Value.Kind()!=constant.Int||checked.IsType(){return false}
   typ,ok:=src.Info.Types[outer];if !ok||typ.Type==nil||!typ.IsType(){return false}
   a,ok:=types.Unalias(typ.Type).Underlying().(*types.Array);if !ok{return false}
   length,ok:=constant.Int64Val(checked.Value)
   return ok&&length>=0&&length==a.Len()&&physicalAbsent()
  case *ast.ValueSpec:
   gd,ok:=parents[outer].(*ast.GenDecl);if !ok||gd.Tok!=token.CONST||len(outer.Names)!=len(outer.Values){continue}
   for j,expr:=range outer.Values{
    if expr!=n{continue}
    tv,ok:=src.Info.Types[expr];obj,ok2:=src.Info.Defs[outer.Names[j]].(*types.Const)
    if !ok||!ok2||obj==nil||obj.Val()==nil||tv.Type==nil||tv.Value==nil||tv.IsType(){return false}
    return obj.Val().Kind()==tv.Value.Kind()&&obj.Val().ExactString()==tv.Value.ExactString()&&physicalAbsent()
   }
  }
 }
 return false
}

// The common front end returns IRConst before visiting any operand of a
// checker-folded expression. Require that exact physical expression,
// its actual specialized checked constant type/value and actual IR row.
// A real evaluated global place must never be excused by this proof.
func typedIRFoldedGlobalUse(p *IRProgram,b *typedIRInstanceBindings,src *Package,f *IRFunction,id IRSymbolID,use *ast.Ident,parents map[ast.Node]ast.Node)bool{
 if p==nil||b==nil||b.Program!=p||b.Graph==nil||src==nil||src.Info==nil||f==nil||p.Function(f.Symbol)!=f||
    id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id||use==nil||src.Info.Uses[use]!=p.Symbols[id].Object{return false}
 useSpan:=p.SpanNode(use);if useSpan.File==0{return false}
 for _,pl:=range f.Places[1:]{if pl.Symbol==id&&pl.Span==useSpan{return false}}
 for n:=ast.Node(use);n!=nil;n=parents[n]{
  expr,ok:=n.(ast.Expr);if !ok{break}
  if ast.Unparen(expr)!=expr{continue}
  checked,ok:=src.Info.Types[expr]
  if !ok||checked.Type==nil||checked.Value==nil||checked.IsType(){continue}
  if f.InitOwner{
   // Startup is a real checked synthetic instance, with its actual
   // package InitOrder rather than a function declaration/body.
   instance:=b.Graph.Instance(f.Instance)
   if instance==nil||instance.ID!=f.Instance||!instance.InitOwner||instance.Package!=src||instance.Decl!=nil||instance.External||
      b.Graph.initOwners[src.Type]!=f.Instance||b.functions[f.Instance]!=f.Symbol||f.Decl!=nil||f.Body!=nil||f.Closure!=0||
      f.Package==0||int(f.Package)>=len(p.Packages)||p.Packages[f.Package].Source!=src||p.Packages[f.Package].InitFunction!=f.Symbol{return false}
   inRHS:=false
   for parent:=ast.Node(expr);parent!=nil;parent=parents[parent]{
    for j,row:=range p.Packages[f.Package].InitOrder{
     if j>=len(src.Info.InitOrder)||row==nil||row!=src.Info.InitOrder[j]{return false}
     if row.Rhs==parent{inRHS=true}
    }
   }
   if !inRHS||len(p.Packages[f.Package].InitOrder)!=len(src.Info.InitOrder){return false}
  }
  ty,err:=b.Graph.ActualType(f.Instance,checked.Type);if err!=nil||ty==nil||f.InitOwner&&!types.Identical(ty,checked.Type){return false}
  span:=p.SpanNode(expr);if span.File==0||span.File!=useSpan.File{return false}
  matches:=0
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   if i.Op!=IRConst||i.Span!=span{continue}
   if len(i.Inputs)!=0||len(i.Places)!=0||len(i.Results)!=1||i.Symbol!=0||i.Callee!=0||
      i.Constant==nil||i.Constant.Kind()!=checked.Value.Kind()||i.Constant.ExactString()!=checked.Value.ExactString(){return false}
   result:=i.Results[0]
   if result==0||int(result)>=len(f.Values)||f.Values[result].ID!=result||f.Values[result].Type!=i.Type||
      i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].ID!=i.Type||!types.Identical(p.Types[i.Type].Go,ty){return false}
   matches++
  }}
  if matches!=0{return true}
 }
 return false
}
