package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

const ordinaryJSONNumberRustType = "crate::go_closed_any::JsonNumber"

func exactOrdinaryJSONNumber(t types.Type) bool {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.TypeParams().Len() != 0 {
		return false
	}
	o := n.Obj()
	b, _ := n.Underlying().(*types.Basic)
	return o.Pkg() != nil && o.Pkg().Path() == "encoding/json" && o.Name() == "Number" &&
		o.Parent() == o.Pkg().Scope() && b != nil && b.Kind() == types.String
}

func ordinaryAnyDataTag(t types.Type) string {
	if exactOrdinaryJSONNumber(t) {
		return "JsonNumber"
	}
	return ordinaryAnyCollectionTag(t)
}

func (e Emitter) ordinaryJSONNumber(t types.Type) bool {
	return e.ordinaryAnyCollections() && exactOrdinaryJSONNumber(t)
}

func (e Emitter) constantOrdinaryJSONNumber(x ast.Expr, want types.Type) string {
	tv := e.p.Info.Types[x]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return ""
	}
	if !e.ordinaryJSONNumber(want) && (want != nil || !e.ordinaryJSONNumber(tv.Type)) {
		return ""
	}
	return ordinaryJSONNumberRustType + "(" + e.constant(tv, x, types.Typ[types.String]) + ")"
}

func (e Emitter) ordinaryJSONNumberCast(dst, src types.Type, x ast.Expr) string {
	if e.ordinaryJSONNumber(dst) {
		if e.ordinaryJSONNumber(src) {
			return e.eval(x, nil)
		}
		if types.Identical(types.Default(src), types.Typ[types.String]) {
			return ordinaryJSONNumberRustType + "(" + e.eval(x, types.Typ[types.String]) + ")"
		}
		e.reject(x, "json.Number conversion requires an exact string or json.Number")
	}
	if e.ordinaryJSONNumber(src) {
		if !types.Identical(dst, types.Typ[types.String]) {
			e.reject(x, "json.Number conversion requires the exact builtin string destination")
		}
		return "(" + e.eval(x, nil) + ").into_text()"
	}
	return ""
}

func (e Emitter) ordinaryJSONNumberMethod(n *ast.CallExpr, sel *ast.SelectorExpr, m *types.Selection) string {
	if !e.ordinaryJSONNumber(m.Recv()) {
		return ""
	}
	f, ok := m.Obj().(*types.Func)
	if !ok || m.Kind() != types.MethodVal || m.Indirect() || len(m.Index()) != 1 ||
		f.Pkg() == nil || f.Pkg().Path() != "encoding/json" ||
		len(n.Args) != 0 || n.Ellipsis.IsValid() {
		e.reject(n, "only exact json.Number.String and checked Int64 are lowered for recursive data")
	}
	if f.Name() == "Int64" {
		return e.emitOrdinaryJSONInt64(n, sel)
	}
	if f.Name() != "String" {
		e.reject(n, "only exact json.Number.String and checked Int64 are lowered for recursive data")
	}
	s := f.Type().(*types.Signature)
	if s.Params().Len() != 0 || s.Results().Len() != 1 ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.String]) {
		e.reject(n, "json.Number.String lost its exact checked signature")
	}
	return "(" + e.eval(sel.X, nil) + ").into_text()"
}

// Go1.26.3 encoding/json/decode.go declares Number as a defined string
// type. Neither construction nor String reparses the value. This crate
// local stable boundary lets a pinned UseNumber decoder retain the owned
// token unchanged, even above the lossless range of binary64.
const ordinaryJSONNumberRuntime = `
#[derive(Clone, Debug, Default, PartialEq, Eq)]
pub struct JsonNumber(pub(crate) crate::go_string::Str);
impl JsonNumber {
    pub(crate) fn into_text(self) -> crate::go_string::Str { self.0 }
}
`
