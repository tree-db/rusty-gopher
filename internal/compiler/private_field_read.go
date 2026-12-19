package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// borrowPrivateRecordField reads the same field value as pointerPlace. Only
// omit the temporary owner of the pointer slot itself, not the clone of the
// selected Go value. The .with borrow ends before the caller uses the value.
// Limit this initially to private method-bearing implementation records and
// unsynthesized local bindings. There are no operand calls or globals here.
func (e Emitter) borrowPrivateRecordField(x ast.Expr, prior string) string {
	sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok {
		return prior
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return prior
	}
	f := e.p.Info.Selections[sel]
	if f == nil || f.Kind() != types.FieldVal || len(f.Index()) != 1 {
		return prior
	}
	v, ok := e.p.Info.ObjectOf(id).(*types.Var)
	if !ok || v.Pkg() != e.p.Type || v.Parent() == e.p.Type.Scope() {
		return prior
	}
	n := e.ptrElem(v.Type())
	if n == nil && e.slotVar(id) != nil {
		n, _ = types.Unalias(v.Type()).(*types.Named)
	}
	if n == nil || !e.c.localPrivateRecordTypes[n] {
		return prior
	}
	if _, ok := n.Underlying().(*types.Struct); !ok {
		return prior
	}
	place := e.object(v, id.Name)
	if prior == "("+place+").clone()" || prior == place+".clone()" {
		return place
	}
	return prior
}

// Only apply this rule to a private implementation type for which an ordinary
// local Go value actually receives an implicit-address method call somewhere
// in its package. A public type or an interface/explicit-pointer-only object
// retains the prior lowering. Test files do not widen production scope.
func (c *Compiler) collectLocalPrivateRecordTypes() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		for sel, method := range p.Info.Selections {
			if method.Kind() != types.MethodVal || len(method.Index()) != 1 || strings.HasSuffix(c.fs.PositionFor(sel.Pos(), false).Filename, "_test.go") {
				continue
			}
			id, ok := ast.Unparen(sel.X).(*ast.Ident)
			if !ok {
				continue
			}
			v, ok := p.Info.ObjectOf(id).(*types.Var)
			if !ok || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() {
				continue
			}
			n, ok := types.Unalias(v.Type()).(*types.Named)
			if !ok || n.Obj().Exported() || n.Obj().Pkg() != p.Type || n.TypeParams().Len() != 0 {
				continue
			}
			if _, ok := n.Underlying().(*types.Struct); !ok {
				continue
			}
			f, ok := method.Obj().(*types.Func)
			if !ok {
				continue
			}
			sig, ok := f.Type().(*types.Signature)
			if !ok || sig.Recv() == nil || !types.Identical(sig.Recv().Type(), types.NewPointer(n)) {
				continue
			}
			if c.localPrivateRecordTypes == nil {
				c.localPrivateRecordTypes = map[*types.Named]bool{}
			}
			c.localPrivateRecordTypes[n] = true
		}
	}
}
