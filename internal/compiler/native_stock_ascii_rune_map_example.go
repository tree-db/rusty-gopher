package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type stockASCIIRuneMapExample struct {
	root  *ast.FuncDecl
	decl  *ast.AssignStmt
	local *types.Var
	call  *ast.CallExpr
	table nativeASCIIRuneTable
	used  bool
}

// Retain a real pure local callback in the selected stdout root. It is
// represented as a fixed checked lookup table, but the Map call still
// receives and transforms its original source string during execution.
func (c *Compiler) planStockASCIIRuneMapExample(p *Package, root *ast.FuncDecl, stock, output *types.PkgName) *stockASCIIRuneMapExample {
	if len(root.Body.List) != 2 {
		return nil
	}
	decl, _ := root.Body.List[0].(*ast.AssignStmt)
	out, _ := root.Body.List[1].(*ast.ExprStmt)
	if decl == nil || decl.Tok != token.DEFINE || len(decl.Lhs) != 1 || len(decl.Rhs) != 1 || out == nil {
		return nil
	}
	id, _ := ast.Unparen(decl.Lhs[0]).(*ast.Ident)
	literal, _ := ast.Unparen(decl.Rhs[0]).(*ast.FuncLit)
	print, _ := ast.Unparen(out.X).(*ast.CallExpr)
	if id == nil || id.Name == "_" || literal == nil || print == nil || print.Ellipsis.IsValid() ||
		len(print.Args) != 1 || c.checkedStockByteReplacerFunction(p, print, output, "Println") == nil {
		return nil
	}
	call, _ := ast.Unparen(print.Args[0]).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		c.checkedStockByteReplacerFunction(p, call, stock, "Map") == nil ||
		!types.Identical(p.Info.TypeOf(call), types.Typ[types.String]) {
		return nil
	}
	local, _ := p.Info.Defs[id].(*types.Var)
	use, _ := ast.Unparen(call.Args[0]).(*ast.Ident)
	v := p.Info.Types[ast.Unparen(call.Args[1])].Value
	if local == nil || use == nil || p.Info.Uses[use] != local || v == nil ||
		v.Kind() != constant.String || len(constant.StringVal(v)) > 4096 {
		return nil
	}
	for site, obj := range p.Info.Uses {
		if obj == local && site != use {
			return nil
		}
	}
	table, ok := nativeASCIIRuneMapTable(p, literal)
	if !ok || !pinnedNativeASCIIRuneMapUTF8(c.heapGoRoot) {
		return nil
	}
	return &stockASCIIRuneMapExample{root: root, decl: decl, local: local, call: call, table: table}
}

// The base string layout needs the owned-byte constructor only if a
// selected Map site was emitted. Shared storage already defines it.
func (c *Compiler) usedStockASCIIRuneMap() bool {
	q := c.stockByteReplacerExample
	return q != nil && q.ascii != nil && q.ascii.used
}

// This single declaration is the previously proved immutable byte table,
// not an ordinary local closure. No other use gets the exception: the
// same selected root's plan has already checked the sole typed Map use.
func (e Emitter) stockASCIIRuneMapDeclaration(root *ast.FuncDecl, decl *ast.AssignStmt) bool {
	q := e.c.stockByteReplacerExample
	return e.example && root != nil && decl != nil && q != nil && q.pkg == e.p &&
		q.ascii != nil && q.ascii.root == root && q.ascii.decl == decl
}
