package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// The ordinary owned helper stays callable. Only proven direct calls in the
// same source file use a private companion borrowing the original Slice header.
// get still holds the backing RefCell borrow only for the one byte read.
type borrowedByteLeaf struct {
	fn    *types.Func
	view  *types.Var
	index *ast.IndexExpr
}

type borrowedByteLeafCall struct {
	leaf  *borrowedByteLeaf
	base  *types.Var
	field *types.Var
	peer  *types.Var
}

type borrowedByteLeaves struct {
	functions map[*types.Func]*borrowedByteLeaf
	calls     map[*ast.CallExpr]borrowedByteLeafCall
}

func exactByteLeafSlice(t types.Type) bool {
	return types.Identical(t, types.NewSlice(types.Typ[types.Byte]))
}

func byteLeafScalar(t types.Type) bool {
	b, ok := t.(*types.Basic)
	return ok && b.Info()&(types.IsInteger|types.IsBoolean) != 0
}

func planBorrowedByteLeaf(p *Package, decl *ast.FuncDecl) *borrowedByteLeaf {
	if decl.Recv != nil || decl.Body == nil || decl.Type.TypeParams != nil || len(decl.Body.List) != 1 {
		return nil
	}
	fn, ok := p.Info.Defs[decl.Name].(*types.Func)
	if !ok || fn.Exported() || fn.Parent() != p.Type.Scope() {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
		!exactByteLeafSlice(sig.Params().At(0).Type()) || !byteLeafScalar(sig.Params().At(1).Type()) ||
		!byteLeafScalar(sig.Results().At(0).Type()) {
		return nil
	}
	view, scalar := sig.Params().At(0), sig.Params().At(1)
	if view.Name() == "" || view.Name() == "_" || scalar.Name() == "" || scalar.Name() == "_" {
		return nil
	}
	ret, ok := decl.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	shape := &borrowedByteLeaf{fn: fn, view: view}
	var pure func(ast.Expr) bool
	pure = func(x ast.Expr) bool {
		x = ast.Unparen(x)
		if t := p.Info.Types[x]; t.Value != nil {
			return byteLeafScalar(t.Type)
		}
		switch n := x.(type) {
		case *ast.Ident:
			return p.Info.Uses[n] == scalar
		case *ast.BinaryExpr:
			return byteLeafScalar(p.Info.TypeOf(n)) && pure(n.X) && pure(n.Y)
		case *ast.UnaryExpr:
			switch n.Op {
			case token.ADD, token.SUB, token.XOR, token.NOT:
				return byteLeafScalar(p.Info.TypeOf(n)) && pure(n.X)
			}
		case *ast.CallExpr:
			return len(n.Args) == 1 && !n.Ellipsis.IsValid() && p.Info.Types[n.Fun].IsType() &&
				byteLeafScalar(p.Info.TypeOf(n)) && pure(n.Args[0])
		case *ast.IndexExpr:
			if shape.index != nil {
				return false
			}
			id, ok := ast.Unparen(n.X).(*ast.Ident)
			if !ok || p.Info.Uses[id] != view {
				return false
			}
			shape.index = n
			return pure(n.Index)
		}
		return false
	}
	if !pure(ret.Results[0]) || shape.index == nil {
		return nil
	}
	return shape
}

func ownByteLeafLocal(p *Package, x ast.Expr) *types.Var {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := p.Info.Uses[id].(*types.Var)
	if v == nil || v.Pkg() != p.Type || v.IsField() || v.Parent() == p.Type.Scope() {
		return nil
	}
	return v
}

func planBorrowedByteLeafCall(p *Package, n *ast.CallExpr, choices map[*types.Func]*borrowedByteLeaf) borrowedByteLeafCall {
	id, ok := ast.Unparen(n.Fun).(*ast.Ident)
	if !ok || n.Ellipsis.IsValid() || len(n.Args) != 2 || !exactByteLeafSlice(p.Info.TypeOf(n.Args[0])) {
		return borrowedByteLeafCall{}
	}
	fn, _ := p.Info.Uses[id].(*types.Func)
	shape := choices[fn]
	if shape == nil {
		return borrowedByteLeafCall{}
	}
	plan := borrowedByteLeafCall{leaf: shape}
	if p.Info.Types[ast.Unparen(n.Args[1])].Value == nil {
		plan.peer = ownByteLeafLocal(p, n.Args[1])
		if plan.peer == nil || !byteLeafScalar(plan.peer.Type()) {
			// A later argument with a call or dereference can rebind the
			// header. Go snapshots the first argument; do not borrow then.
			return borrowedByteLeafCall{}
		}
	}
	switch place := ast.Unparen(n.Args[0]).(type) {
	case *ast.Ident:
		plan.base = ownByteLeafLocal(p, place)
	case *ast.SelectorExpr:
		field := p.Info.Selections[place]
		if field == nil || field.Kind() != types.FieldVal || field.Indirect() || len(field.Index()) != 1 {
			return borrowedByteLeafCall{}
		}
		plan.base = ownByteLeafLocal(p, place.X)
		if plan.base == nil {
			return borrowedByteLeafCall{}
		}
		if _, ok := plan.base.Type().Underlying().(*types.Struct); !ok {
			return borrowedByteLeafCall{}
		}
		plan.field, _ = field.Obj().(*types.Var)
		if plan.field == nil || !exactByteLeafSlice(plan.field.Type()) {
			return borrowedByteLeafCall{}
		}
	}
	if plan.base == nil {
		return borrowedByteLeafCall{}
	}
	return plan
}

func collectBorrowedByteLeavesInFile(p *Package, file *ast.File, plan *borrowedByteLeaves) {
	choices := map[*types.Func]*borrowedByteLeaf{}
	for _, decl := range file.Decls {
		if fn, ok := decl.(*ast.FuncDecl); ok {
			if shape := planBorrowedByteLeaf(p, fn); shape != nil {
				choices[shape.fn] = shape
			}
		}
	}
	if len(choices) == 0 {
		return
	}
	for _, decl := range file.Decls {
		fn, ok := decl.(*ast.FuncDecl)
		if !ok || fn.Body == nil || fn.Type.TypeParams != nil {
			continue
		}
		ast.Inspect(fn.Body, func(x ast.Node) bool {
			switch n := x.(type) {
			case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
				return false
			case *ast.CallExpr:
				if call := planBorrowedByteLeafCall(p, n, choices); call.leaf != nil {
					plan.calls[n] = call
					plan.functions[call.leaf.fn] = call.leaf
				}
			}
			return true
		})
	}
}

func (c *Compiler) collectBorrowedByteLeaves() {
	plan := &borrowedByteLeaves{functions: map[*types.Func]*borrowedByteLeaf{}, calls: map[*ast.CallExpr]borrowedByteLeafCall{}}
	for _, k := range c.keys() {
		if c.testOnly[k] {
			continue
		}
		p := c.pkgs[k]
		for _, file := range p.Files {
			if !strings.HasSuffix(c.fs.PositionFor(file.Pos(), false).Filename, "_test.go") {
				collectBorrowedByteLeavesInFile(p, file, plan)
			}
		}
	}
	if len(plan.functions) != 0 {
		c.borrowedByteLeaves = plan
	}
}

// Source-derived names never start with "__": legacy symbols start g_/u_,
// and readable snake case strips leading underscores. No exports are added.
func borrowedByteLeafName(f *types.Func) string {
	return "__rg_borrow_byte_leaf_" + name(f.Name())
}

func (e Emitter) borrowedByteLeafBody(f *ast.FuncDecl, fn *types.Func, result string, rt types.Type) string {
	p := e.c.borrowedByteLeaves
	if p == nil || !e.production() || e.genericName != "" || e.mutableRecordEmission || e.typedRecover != nil || len(e.recursiveBorrow) != 0 {
		return ""
	}
	b := p.functions[fn]
	if b == nil {
		return ""
	}
	peer := fn.Type().(*types.Signature).Params().At(1)
	view := e
	view.borrowedByteRead = b
	return "fn " + borrowedByteLeafName(fn) + "(" + e.object(b.view, b.view.Name()) + ": &" + e.valueType(b.view.Type(), f) +
		", " + e.object(peer, peer.Name()) + ": " + e.valueType(peer.Type(), f) + ")" + result + " {\n" +
		view.seq(f.Body.List, rt) + "}\n"
}

func (e Emitter) borrowedByteLeafCall(n *ast.CallExpr, sig *types.Signature) string {
	p := e.c.borrowedByteLeaves
	if p == nil || !e.production() || e.genericName != "" || e.mutableRecordEmission || e.typedRecover != nil || len(e.recursiveBorrow) != 0 {
		return ""
	}
	call := p.calls[n]
	if call.leaf == nil || e.slots[call.base] || call.peer != nil && e.slots[call.peer] {
		return ""
	}
	place := e.object(call.base, call.base.Name())
	if call.field != nil {
		place += "." + name(call.field.Name())
	}
	return borrowedByteLeafName(call.leaf.fn) + "(&" + place + ", " + e.evalDirectTableArg(n, 1, sig.Params().At(1).Type()) + ")"
}
