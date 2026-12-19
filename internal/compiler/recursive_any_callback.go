package compiler

import (
	"go/ast"
	"go/types"
)

// An admitted callback borrows only until the enclosing synchronous method
// returns. Nil is an ordinary value and must not trap before invocation.
const recursiveAnyCallbackRustType = "Option<&mut dyn FnMut(" + recursiveScalarAnyRustType + ")>"

func (e Emitter) recursiveAnyCallbackSignature(t types.Type) *types.Signature {
	if t == nil {
		return nil
	}
	s, ok := types.Unalias(t).(*types.Signature)
	if !ok || s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 ||
		s.Params().Len() != 1 || !e.recursiveAnyType(s.Params().At(0).Type()) || s.Results().Len() != 0 {
		return nil
	}
	return s
}

func (c *Compiler) collectRecursiveAnyCallbacks() {
	if !c.recursiveScalarAny {
		return
	}
	c.recursiveAnyCallbacks = map[*types.Func]*types.Var{}
	c.recursiveAnyCallbackParams = map[*types.Var]bool{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for _, d := range file.Decls {
				node, ok := d.(*ast.FuncDecl)
				if !ok || node.Recv == nil || node.Body == nil {
					continue
				}
				fn, ok := p.Info.Defs[node.Name].(*types.Func)
				if !ok {
					continue
				}
				s := fn.Type().(*types.Signature)
				shape := e.recursivePointer(s.Recv().Type())
				if shape == nil || s.Variadic() || s.Params().Len() != 1 || s.Results().Len() != 0 {
					continue
				}
				param := s.Params().At(0)
				if param.Name() == "" || param.Name() == "_" || e.recursiveAnyCallbackSignature(param.Type()) == nil {
					continue
				}
				// Admitting a borrowed callback requires a closed-use proof,
				// not merely recognizing the signature. In particular a Go
				// function value copied into another slot can escape.
				direct := map[*ast.Ident]bool{}
				ast.Inspect(node.Body, func(n ast.Node) bool {
					switch x := n.(type) {
					case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit:
						e.reject(x, "recursive payload callback method requires synchronous invocation without deferred work or nested closures")
					case *ast.CallExpr:
						if id, ok := ast.Unparen(x.Fun).(*ast.Ident); ok && p.Info.Uses[id] == param {
							direct[id] = true
						}
					case *ast.Ident:
						if p.Info.Uses[x] == param && !direct[x] {
							e.reject(x, "recursive payload callback formal is only usable in direct synchronous calls")
						}
					}
					return true
				})
				c.recursiveAnyCallbacks[fn] = param
				c.recursiveAnyCallbackParams[param] = true
			}
		}
	}
}

func (e Emitter) recursiveAnyCallbackCall(n *ast.CallExpr) string {
	id, ok := ast.Unparen(n.Fun).(*ast.Ident)
	if !ok {
		return ""
	}
	v, ok := e.p.Info.Uses[id].(*types.Var)
	if !ok || !e.c.recursiveAnyCallbackParams[v] {
		return ""
	}
	if len(n.Args) != 1 || n.Ellipsis.IsValid() {
		e.reject(n, "invalid direct recursive payload callback argument")
	}
	sig := e.recursiveAnyCallbackSignature(v.Type())
	// Stage argument evaluation first. A payload field is cloned under a
	// short arena borrow; callable code never runs under the arena borrow.
	x := e.eval(n.Args[0], sig.Params().At(0).Type())
	return "{ let _g_callback_arg = " + x + "; " + e.object(v, v.Name()) + ".as_mut().expect(\"call of nil Go function\")(_g_callback_arg); }"
}

func (e Emitter) recursiveAnyCallbackArg(x ast.Expr) string {
	if e.nilLiteral(x) {
		return "None"
	}
	x = ast.Unparen(x)
	if sig := e.recursiveAnyCallbackSignature(e.p.Info.TypeOf(x)); sig == nil {
		e.reject(x, "recursive payload callback must have the exact synchronous func(any) signature")
	}
	var f *types.Func
	switch v := x.(type) {
	case *ast.Ident:
		f, _ = e.p.Info.ObjectOf(v).(*types.Func)
	case *ast.SelectorExpr:
		if e.p.Info.Selections[v] == nil {
			f, _ = e.p.Info.ObjectOf(v.Sel).(*types.Func)
		}
	case *ast.FuncLit:
		return e.recursiveAnyCallbackLiteral(v)
	}
	if f != nil && f.Pkg() != nil && f.Parent() == f.Pkg().Scope() && e.c.pkgs[f.Pkg().Path()] != nil {
		return "Some(&mut " + e.object(f, f.Name()) + ")"
	}
	e.reject(x, "recursive payload callback value must be nil, a direct compiled function, or an inline scoped literal")
	return ""
}

func (e Emitter) recursiveAnyCallbackLiteral(lit *ast.FuncLit) string {
	sig := e.recursiveAnyCallbackSignature(e.p.Info.TypeOf(lit))
	if sig == nil {
		e.reject(lit, "invalid recursive payload callback literal")
	}
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit:
			e.reject(x, "recursive payload callback literal requires synchronous execution without deferred work or nested closures")
		case *ast.Ident:
			v, ok := e.p.Info.ObjectOf(x).(*types.Var)
			if !ok || v.IsField() || (v.Pos() >= lit.Pos() && v.Pos() < lit.End()) {
				return true
			}
			// Ordinary Rust borrowing is adequate for stack scalar upvars
			// when no address can observe or rebind an alias concurrently.
			if v.Pkg() != e.p.Type || v.Parent() == nil || v.Parent() == e.p.Type.Scope() ||
				recursiveAnyScalarTag(v.Type()) == "" || e.slots[v] || e.recursiveBorrow[v] != "" ||
				(e.typedRecover != nil && e.typedRecover.slots[v] != "") {
				e.reject(x, "recursive payload callback capture requires an unaddressed builtin scalar local")
			}
			// An existing local closure may already borrow this local for
			// later calls. Refuse the overlap instead of emitting two Rust
			// borrows or attempting to snapshot Go's shared capture.
			for _, other := range e.closures {
				ast.Inspect(other.Body, func(n ast.Node) bool {
					if id, ok := n.(*ast.Ident); ok && e.p.Info.Uses[id] == v {
						e.reject(x, "recursive payload callback cannot overlap a local closure capture")
					}
					return true
				})
			}
		}
		return true
	})
	v := sig.Params().At(0)
	param := "_g_callback_unused"
	if v.Name() != "" && v.Name() != "_" {
		param = "mut " + name(v.Name())
	}
	child := e
	child.recursiveAnyClosureBody = true
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels = nil
	child.staticDefers, child.typedRecover = false, nil
	return "Some(&mut |" + param + ": " + recursiveScalarAnyRustType + "| {\n" + child.seq(lit.Body.List, nil) + "})"
}
