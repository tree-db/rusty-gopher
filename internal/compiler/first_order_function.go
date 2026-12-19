package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

func (e Emitter) functionHandle(t types.Type) (*types.Named, *types.Signature) {
	if t == nil {
		return nil, nil
	}
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Pkg() == nil || n.Obj().Parent() != n.Obj().Pkg().Scope() || e.c.pkgs[n.Obj().Pkg().Path()] == nil || n.TypeParams().Len() != 0 || n.NumMethods() != 0 {
		return nil, nil
	}
	s, ok := n.Underlying().(*types.Signature)
	if !ok || s.Recv() != nil || s.Variadic() || s.Params().Len() != 1 || s.Results().Len() != 1 || !genericScalar(s.Params().At(0).Type()) || !genericScalar(s.Results().At(0).Type()) {
		return nil, nil
	}
	return n, s
}

func (e Emitter) staticFunctionHandle(x ast.Expr, want types.Type) (string, bool) {
	_, sig := e.functionHandle(want)
	if sig == nil || e.p.Info.TypeOf(x) == nil {
		return "", false
	}
	var fn *types.Func
	switch f := ast.Unparen(x).(type) {
	case *ast.Ident:
		fn, _ = e.p.Info.ObjectOf(f).(*types.Func)
	case *ast.SelectorExpr:
		if e.p.Info.Selections[f] == nil {
			fn, _ = e.p.Info.ObjectOf(f.Sel).(*types.Func)
		}
	}
	if fn == nil {
		return "", false
	}
	if fn.Pkg() == nil || e.c.pkgs[fn.Pkg().Path()] == nil || fn.Parent() != fn.Pkg().Scope() || !types.Identical(fn.Type(), sig) {
		e.reject(x, "function handle requires a compiled direct package function with exact scalar signature")
	}
	return "Some(" + e.object(fn, fn.Name()) + ")", true
}

func (e Emitter) callFunctionHandle(call *ast.CallExpr) (string, bool) {
	_, sig := e.functionHandle(e.p.Info.TypeOf(call.Fun))
	if sig == nil {
		return "", false
	}
	if len(call.Args) != 1 || call.Ellipsis.IsValid() {
		e.reject(call, "unsupported function handle call")
	}
	f := e.goOperandOrder(call.Args[0])
	if f.call {
		e.reject(call, "function handle call requires an effect-free argument or explicit sequencing")
	}
	dst := e.eval(call.Fun, nil)
	arg := e.eval(call.Args[0], sig.Params().At(0).Type())
	return "{ let _g_func_value = " + dst + "; let _g_func_arg = " + arg + "; _g_func_value.expect(\"call of nil Go function\")(_g_func_arg) }", true
}

func (c *Compiler) collectFirstOrderFunctionValues() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				g, ok := d.(*ast.GenDecl)
				if !ok || g.Tok != token.TYPE {
					continue
				}
				for _, raw := range g.Specs {
					s := raw.(*ast.TypeSpec)
					if s.Name.Name == "_" || s.Assign.IsValid() {
						continue
					}
					if v := p.Info.Defs[s.Name]; v != nil {
						if _, sig := e.functionHandle(v.Type()); sig != nil {
							c.firstOrderFunctionValues = true
							return
						}
					}
				}
			}
		}
	}
}
