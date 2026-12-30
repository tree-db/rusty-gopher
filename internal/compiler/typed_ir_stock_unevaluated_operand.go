package compiler

import "go/ast"

// The ordinary AST lowerer first consumes the actual Go checker
// constant value for an expression, without evaluating its operands.
// A source occurrence of a checked stock operation under such an
// expression does not acquire a runtime site. Do not cross statements,
// function literal bodies or other lexical source boundaries. This is
// not a new constant folder or a permission to use other stock objects.
func typedIRStockFoldedOperand(source *Package,parents map[ast.Node]ast.Node,operand ast.Expr)ast.Expr{
 if source==nil||source.Info==nil||operand==nil{return nil}
 for node:=ast.Node(operand);;{
  // Fixed index-only array ranges may skip their checked X operand.
  // Require the exact direct expression ancestry and use the identical
  // source/type/arity/call/receive predicate as ordinary range lowering.
  if r,ok:=parents[node].(*ast.RangeStmt);ok{
   if node==r.X&&typedIRIndexOnlyArrayRangeElidesOperand(source,r,source.Info.TypeOf(r.X)){return r.X}
   return nil
  }
  parent,ok:=parents[node].(ast.Expr)
  if !ok||parent==nil{return nil}
  expr:=ast.Unparen(parent)
  if tv,known:=source.Info.Types[expr];known&&tv.Type!=nil&&tv.Value!=nil{return expr}
  // Layout queries with a type-parameter-dependent size may not have
  // a checker constant until concrete lowering. The same ordinary
  // lowerer recognizes these exact checked unsafe builtin objects and
  // computes their specialized layout without evaluating the operand.
  if call,ok:=expr.(*ast.CallExpr);ok{
   if _,checked:=typedIRGoLayoutCall(source,call);checked&&node==call.Args[0]{return call}
  }
  node=parent
 }
}

// A nested literal body is a distinct lexical owner, not a child
// expression of its creation. Only an independently proven absent
// graph/physical closure at every enclosing literal boundary and a
// checked folded creation site may make a checked operation within
// an omitted nested body source-only. Never infer this from a missing
// physical stock load alone.
func typedIRStockFoldedOperandOrClosure(p *IRProgram,b *typedIRInstanceBindings,source *Package,parents map[ast.Node]ast.Node,operand ast.Expr)ast.Expr{
 if folded:=typedIRStockFoldedOperand(source,parents,operand);folded!=nil{return folded}
 seen:=map[*ast.FuncLit]bool{}
 for owner:=typedIRNearestOwner(parents,operand);;{
  literal,ok:=owner.(*ast.FuncLit)
  if !ok||literal==nil||seen[literal]||!typedIRGlobalUnemittedLexicalOwner(p,b,source,parents,literal){return nil}
  seen[literal]=true
  if folded:=typedIRStockFoldedOperand(source,parents,literal);folded!=nil{return folded}
  owner=typedIRNearestOwner(parents,literal)
 }
}
