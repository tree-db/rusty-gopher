package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

func (e Emitter) ordinaryJSONInt64Call(n *ast.CallExpr) bool {
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok || len(n.Args) != 0 || n.Ellipsis.IsValid() {
		return false
	}
	m := e.p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || m.Indirect() || len(m.Index()) != 1 ||
		!e.ordinaryJSONNumber(m.Recv()) {
		return false
	}
	f, ok := m.Obj().(*types.Func)
	if !ok || f.Pkg() == nil || f.Pkg().Path() != "encoding/json" || f.Name() != "Int64" {
		return false
	}
	t := f.Type().(*types.Signature)
	return t.Params().Len() == 0 && t.Results().Len() == 2 &&
		types.Identical(t.Results().At(0).Type(), types.Typ[types.Int64]) && goError(t.Results().At(1).Type())
}

// Translate an opaque error value only where the source's typed binding is
// observed solely through nil (or blank). The error's concrete *NumError
// payload and identity have not been modeled by this accessor.
func jsonInt64NilErrorOnly(body *ast.BlockStmt, info *types.Info, v *types.Var) bool {
	allowed := map[*ast.Ident]bool{}
	pair := func(x, y ast.Expr) {
		ident, ok := ast.Unparen(x).(*ast.Ident)
		if !ok || info.Uses[ident] != v {
			return
		}
		if nilID, ok := ast.Unparen(y).(*ast.Ident); ok {
			if _, ok := info.ObjectOf(nilID).(*types.Nil); ok {
				allowed[ident] = true
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		if b, ok := n.(*ast.BinaryExpr); ok && (b.Op == token.EQL || b.Op == token.NEQ) {
			pair(b.X, b.Y)
			pair(b.Y, b.X)
		}
		return true
	})
	ok := true
	ast.Inspect(body, func(n ast.Node) bool {
		if id, isID := n.(*ast.Ident); isID && info.Uses[id] == v && !allowed[id] {
			ok = false
		}
		return ok
	})
	return ok
}

func (c *Compiler) collectOrdinaryJSONInt64Calls() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		if !e.ordinaryAnyCollections() || !e.production() || c.rustLayout != nil {
			continue
		}
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if !ok || f.Body == nil || f.Type.TypeParams != nil {
					continue
				}
				ast.Inspect(f.Body, func(n ast.Node) bool {
					if _, lit := n.(*ast.FuncLit); lit {
						return false
					}
					a, ok := n.(*ast.AssignStmt)
					if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
						return true
					}
					call, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
					id, ident := a.Lhs[1].(*ast.Ident)
					if !ok || !ident || !e.ordinaryJSONInt64Call(call) {
						return true
					}
					v, _ := p.Info.Defs[id].(*types.Var)
					if id.Name != "_" && (v == nil || !goError(v.Type()) || !jsonInt64NilErrorOnly(f.Body, p.Info, v)) {
						return true
					}
					if c.ordinaryJSONInt64Calls == nil {
						c.ordinaryJSONInt64Calls = map[*ast.CallExpr]bool{}
					}
					c.ordinaryJSONInt64Calls[call] = true
					return true
				})
			}
		}
	}
}

func (e Emitter) emitOrdinaryJSONInt64(n *ast.CallExpr, sel *ast.SelectorExpr) string {
	if e.genericName != "" || !e.c.ordinaryJSONInt64Calls[n] || !e.ordinaryJSONInt64Call(n) {
		e.reject(n, "json.Number.Int64 requires an exact checked nil-only or discarded error")
	}
	return "{ let (_g_num_value, _g_num_error) = (" + e.eval(sel.X, nil) +
		").int64_result(); (_g_num_value, match _g_num_error { Some(text) => " +
		e.newTextError("text") + ", None => <" + e.errorType() + ">::default() }) }"
}

// Go ParseInt(10,64) scans the unsigned prefix before signed saturation.
// In particular a later non-digit cannot hide an earlier unsigned overflow;
// an unsigned magnitude that fit is not signed-clamped until syntax is valid.
const ordinaryJSONInt64Runtime = `
impl JsonNumber {
    pub(crate) fn int64_result(self) -> (i64, Option<crate::go_string::Str>) {
        let src = &self.0;
        let raw = src.bytes();
        let (negative, digits) = match raw {
            [b'-', rest @ ..] => (true, rest),
            [b'+', rest @ ..] => (false, rest),
            _ => (false, raw),
        };
        let err = |why: &[u8]| {
            let mut text = b"strconv.ParseInt: parsing ".to_vec();
            text.extend(crate::go_string::go_quote(src));
            text.extend_from_slice(b": ");
            text.extend_from_slice(why);
            Some(crate::go_string::Str::new(&text))
        };
        let prefix = digits.iter().position(|b| !b.is_ascii_digit()).unwrap_or(digits.len());
        if prefix == 0 {
            return (0, err(b"invalid syntax"));
        }
        let saturated = if negative { i64::MIN } else { i64::MAX };
        let magnitude = match std::str::from_utf8(&digits[..prefix]).expect("decimal ASCII prefix").parse::<u64>() {
            Ok(value) => value,
            Err(_) => return (saturated, err(b"value out of range")),
        };
        if prefix != digits.len() {
            return (0, err(b"invalid syntax"));
        }
        let limit = (i64::MAX as u64) + if negative { 1 } else { 0 };
        if magnitude > limit {
            return (saturated, err(b"value out of range"));
        }
        let value = magnitude as i64;
        (if negative { value.wrapping_neg() } else { value }, None)
    }
}
`
