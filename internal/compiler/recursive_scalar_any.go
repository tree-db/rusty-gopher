package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const (
	recursiveScalarAnyRustType     = "crate::go_recursive_any::ScalarAny"
	recursiveAnyOrderDiagnostic    = "scalar recursive payload graph mixes calls with potentially trapping operands"
	recursiveAnySnapshotDiagnostic = "scalar recursive payload sibling effect needs stable unaddressed lexical scalars or constants"
)

func exactRecursiveEmptyInterface(t types.Type) bool {
	if t == nil {
		return false
	}
	i, ok := types.Unalias(t).(*types.Interface)
	return ok && i.NumMethods() == 0 && i.NumEmbeddeds() == 0
}

func (e Emitter) recursiveAnyType(t types.Type) bool {
	return e.c.recursiveScalarAny && exactRecursiveEmptyInterface(t)
}

type recursiveAnyTag struct {
	kind       types.BasicKind
	name, rust string
}

// Distinct Go identities even where the backing Rust primitive is the same.
// Only copyable scalar payloads enter an arena: a value in the enum cannot
// retain another graph root or carry an opaque method or finalizer.
var recursiveAnyTags = []recursiveAnyTag{
	{types.Bool, "Bool", "bool"},
	{types.String, "Str", "crate::go_string::Str"},
	{types.Int, "Int", "i64"}, {types.Int8, "Int8", "i8"}, {types.Int16, "Int16", "i16"},
	{types.Int32, "Int32", "i32"}, {types.Int64, "Int64", "i64"},
	{types.Uint, "Uint", "u64"}, {types.Uint8, "Uint8", "u8"}, {types.Uint16, "Uint16", "u16"},
	{types.Uint32, "Uint32", "u32"}, {types.Uint64, "Uint64", "u64"},
	{types.Float64, "Float64", "f64"},
}

func recursiveAnyScalarTag(t types.Type) string {
	b, ok := types.Unalias(t).(*types.Basic)
	if !ok {
		return ""
	}
	for _, tag := range recursiveAnyTags {
		if tag.kind == b.Kind() {
			return tag.name
		}
	}
	return ""
}

func recursiveScalarAnyRuntime() []byte { return scalarAnyRuntime("") }

func scalarAnyRuntime(extra string) []byte {
	var out strings.Builder
	out.WriteString("#[derive(Debug, Clone, Default)]\npub enum ScalarAny {\n#[default]\nNil,\n")
	for _, tag := range recursiveAnyTags {
		fmt.Fprintf(&out, "%s(%s),\n", tag.name, tag.rust)
	}
	out.WriteString(extra)
	out.WriteString("}\nimpl ScalarAny { pub fn is_nil(&self) -> bool { matches!(self, Self::Nil) } }\n")
	return []byte(out.String())
}

func (e Emitter) recursiveAnyBox(x ast.Expr, want types.Type) string {
	if !e.recursiveAnyType(want) {
		return ""
	}
	if e.nilLiteral(x) {
		return recursiveScalarAnyRustType + "::Nil"
	}
	source := e.actualType(e.p.Info.TypeOf(x))
	if e.recursiveAnyType(source) {
		return ""
	}
	if source == nil {
		e.reject(x, "recursive payload requires a supported typed scalar or nil")
	}
	base := types.Default(source)
	tag := recursiveAnyScalarTag(base)
	if tag == "" {
		e.reject(x, "recursive payload dynamic type must be an exact supported builtin scalar or nil")
	}
	return recursiveScalarAnyRustType + "::" + tag + "(" + e.eval(x, types.Unalias(base)) + ")"
}

func (e Emitter) recursiveAnyNilComparison(x *ast.BinaryExpr) string {
	lhs, rhs := x.X, x.Y
	if e.nilLiteral(lhs) {
		lhs, rhs = rhs, lhs
	}
	if !e.recursiveAnyType(e.p.Info.TypeOf(lhs)) || !e.nilLiteral(rhs) || (x.Op != token.EQL && x.Op != token.NEQ) {
		e.reject(x, "recursive payload comparison supports only == nil or != nil")
	}
	code := "(" + e.eval(lhs, nil) + ").is_nil()"
	if x.Op == token.NEQ {
		return "!" + code
	}
	return code
}

func (e Emitter) recursiveAnyAssertion(n *ast.TypeAssertExpr) string {
	if !e.recursiveAnyType(e.p.Info.TypeOf(n.X)) {
		return ""
	}
	// The two-result form has only the tagged value or the type's zero
	// value; no panic/recover semantics or open-ended type switches.
	if _, ok := e.p.Info.TypeOf(n).(*types.Tuple); !ok || n.Type == nil {
		e.reject(n, "recursive payload assertion requires a two-result builtin scalar assertion")
	}
	t := e.p.Info.TypeOf(n.Type)
	tag := recursiveAnyScalarTag(t)
	if tag == "" {
		e.reject(n, "recursive payload assertion requires an exact supported builtin scalar")
	}
	zero := "<" + e.valueType(types.Unalias(t), n) + ">::default()"
	return "match " + e.eval(n.X, nil) + " { " + recursiveScalarAnyRustType + "::" + tag + "(_g_value) => (_g_value, true), _ => (" + zero + ", false) }"
}
