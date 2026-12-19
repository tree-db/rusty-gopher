package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// An immediate test range over a closed literal of unary callbacks needs
// neither general function storage nor a mutable Go map. The values stay
// inside the loop and can only be used as direct callees.
type callbackLiteralRange struct {
	lit *ast.CompositeLit
	sig *types.Signature
	fn  *types.Var
}

func callbackLiteralRangeAt(p *Package, n *ast.RangeStmt) *callbackLiteralRange {
	if n.Tok != token.DEFINE {
		return nil
	}
	lit, ok := ast.Unparen(n.X).(*ast.CompositeLit)
	if !ok || len(lit.Elts) == 0 || len(lit.Elts) > 64 {
		return nil
	}
	m, ok := p.Info.TypeOf(lit).(*types.Map)
	if !ok || !types.Identical(m.Key(), types.Typ[types.String]) {
		return nil
	}
	sig, ok := m.Elem().(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() > 1 {
		return nil
	}
	if sig.Results().Len() == 1 && !goError(sig.Results().At(0).Type()) {
		return nil
	}
	if _, ptr := sig.Params().At(0).Type().(*types.Pointer); !ptr && !goBytes(sig.Params().At(0).Type()) {
		return nil
	}
	id, ok := n.Value.(*ast.Ident)
	if !ok || id.Name == "_" {
		return nil
	}
	fn, ok := p.Info.Defs[id].(*types.Var)
	if !ok {
		return nil
	}
	return &callbackLiteralRange{lit: lit, sig: sig, fn: fn}
}

func (c *Compiler) collectCallbackLiteralRanges() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			// A diagnostic //line directive cannot move a real test
			// file out of the ordering/capacity preflight.
			if !strings.HasSuffix(c.fs.PositionFor(f.Pos(), false).Filename, "_test.go") {
				continue
			}
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || !looksLikeGoTest(fn.Name.Name, "Test") || fn.Recv != nil || fn.Body == nil ||
					!testingParam(p, fn, "T") || !goTestSyntax(fn, "T") {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if x, ok := n.(ast.Expr); ok {
						tv := p.Info.Types[x]
						if tv.IsType() || tv.Value != nil {
							return false
						}
					}
					if r, ok := n.(*ast.RangeStmt); ok && callbackLiteralRangeAt(p, r) != nil {
						c.callbackLiteralRangeOrder = true
						return false
					}
					return !c.callbackLiteralRangeOrder
				})
				if c.callbackLiteralRangeOrder {
					return
				}
			}
		}
	}
}

func (e Emitter) callbackLiteralRangeRows(n *ast.RangeStmt, p *callbackLiteralRange) string {
	uses := map[*ast.Ident]bool{}
	ast.Inspect(n.Body, func(x ast.Node) bool {
		if f, ok := x.(*ast.FuncLit); ok {
			ast.Inspect(f.Body, func(y ast.Node) bool {
				if id, ok := y.(*ast.Ident); ok && e.p.Info.Uses[id] == p.fn {
					e.reject(id, "literal callback range binding cannot escape or be captured")
				}
				return true
			})
			return false
		}
		if call, ok := x.(*ast.CallExpr); ok {
			if id, ok := ast.Unparen(call.Fun).(*ast.Ident); ok && e.p.Info.Uses[id] == p.fn {
				uses[id] = true
			}
		}
		if id, ok := x.(*ast.Ident); ok && e.p.Info.Uses[id] == p.fn && !uses[id] {
			e.reject(id, "literal callback range binding requires a direct call")
		}
		return true
	})
	h := p.sig.Params().At(0).Type()
	if !goBytes(h) && e.ptrElem(h) == nil {
		e.reject(n, "unsupported literal callback parameter")
	}
	ty := e.valueType(h, n)
	retTy := "()"
	var ret types.Type
	if p.sig.Results().Len() == 1 {
		ret = p.sig.Results().At(0).Type()
		retTy = e.valueType(ret, n)
	}
	rows := []string{}
	for _, item := range p.lit.Elts {
		kv, ok := item.(*ast.KeyValueExpr)
		if !ok || e.p.Info.Types[kv.Key].Value == nil {
			e.reject(item, "literal callback range requires constant string keys")
		}
		fn, ok := ast.Unparen(kv.Value).(*ast.FuncLit)
		if !ok {
			e.reject(item, "literal callback range requires noncapturing function literals")
		}
		s := e.p.Info.TypeOf(fn).(*types.Signature)
		param := s.Params().At(0)
		if param.Name() == "" || param.Name() == "_" || s.Results().Len() != 0 && s.Results().At(0).Name() != "" {
			e.reject(fn, "literal callback requires one named parameter and no named result")
		}
		ast.Inspect(fn.Body, func(y ast.Node) bool {
			switch q := y.(type) {
			case *ast.FuncLit:
				e.reject(q, "nested literal range callbacks are not lowered")
			case *ast.UnaryExpr:
				if q.Op == token.AND {
					e.reject(q, "address-taking inside a literal range callback is not lowered")
				}
			case *ast.Ident:
				if v, ok := e.p.Info.Uses[q].(*types.Var); ok && !v.IsField() && v != param && (v.Pos() < fn.Body.Pos() || v.Pos() >= fn.Body.End()) {
					e.reject(q, "literal callback range requires a noncapturing function")
				}
			}
			return true
		})
		child := e
		child.naked, child.loopExit, child.loopNext = "", "", ""
		child.loopLabels = nil
		child.checkMapOrder(fn.Body)
		rows = append(rows, fmt.Sprintf("(%s, |mut %s: %s| -> %s {\n%s%s})", e.eval(kv.Key, types.Typ[types.String]), name(param.Name()), ty, retTy, child.seq(fn.Body.List, ret), terminalSwitchTail(fn.Body, ret != nil)))
	}
	e.checkCallbackRowIsolation(n, p)
	return fmt.Sprintf("let _g_callback_rows: [(crate::go_string::Str, fn(%s) -> %s); %d] = [%s];\n", ty, retTy, len(rows), strings.Join(rows, ", "))
}
