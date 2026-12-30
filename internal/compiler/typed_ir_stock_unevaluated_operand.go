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
  parent,ok:=parents[node].(ast.Expr)
  if !ok||parent==nil{return nil}
  expr:=ast.Unparen(parent)
  if tv,known:=source.Info.Types[expr];known&&tv.Type!=nil&&tv.Value!=nil{return expr}
  node=parent
 }
}
