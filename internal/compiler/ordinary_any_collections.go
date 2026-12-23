package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The recursive data carriers are exact ordinary slice and map headers.
// Do not collect executable handles, errors, fixed operand tuples or
// nominal wrappers under a JSON value tag just because Go uses any.
func ordinaryAnyCollectionTag(t types.Type) string {
	switch x := t.(type) {
	case *types.Slice:
		if exactRecursiveEmptyInterface(x.Elem()) {
			return "Array"
		}
	case *types.Map:
		if x.Key() == types.Typ[types.String] && exactRecursiveEmptyInterface(x.Elem()) {
			return "Object"
		}
	}
	return ""
}

func (e Emitter) ordinaryAnyCollections() bool {
	return !e.c.recursiveScalarAny && e.c.sealedNominal == nil &&
		e.genericName == "" && e.c.ordinaryAnyCollectionPackages[e.p.Type]
}

func (e Emitter) ordinaryCollectionAssertion(n *ast.TypeAssertExpr) string {
	if !e.ordinaryAnyCollections() || n.Type == nil || !e.ordinaryAnyType(e.p.Info.TypeOf(n.X)) {
		return ""
	}
	if tuple, ok := e.p.Info.TypeOf(n).(*types.Tuple); !ok || tuple.Len() != 2 {
		return "" // the existing exact singleton witness, or a refusal
	}
	if code := e.ordinaryIteratorErrorUnbox(n); code != "" {
		return code
	}
	t := e.p.Info.TypeOf(n.Type)
	tag := e.ordinaryAnyDataPayloadTag(t)
	if tag == "" {
		tag = recursiveAnyScalarTag(t)
	}
	if tag == "" {
		return ""
	}
	zero := "<" + e.valueType(t, n) + ">::default()"
	return "match " + e.eval(n.X, nil) + " { " + ordinaryAnyRustType + "::" + tag +
		"(_g_any_value) => (_g_any_value, true), _ => (" + zero + ", false) }"
}

// An interface compared with the concrete builtin bool's dynamic type is
// false when their dynamic types differ, even for an array or object.
// This is not any-to-any equality: do not compare uncomparable payloads.
func (e Emitter) ordinaryCollectionBoolComparison(n *ast.BinaryExpr) string {
	if !e.ordinaryAnyCollections() || n.Op != token.EQL && n.Op != token.NEQ {
		return ""
	}
	left, right := e.p.Info.TypeOf(n.X), e.p.Info.TypeOf(n.Y)
	a, b := "_g_cmp_l", "_g_cmp_r"
	if !e.ordinaryAnyType(left) || types.Default(right) != types.Typ[types.Bool] {
		if !e.ordinaryAnyType(right) || types.Default(left) != types.Typ[types.Bool] {
			return ""
		}
		a, b = b, a
	}
	e.checkSiblingTrapOrder([]ast.Expr{n.X, n.Y}, "closed recursive data bool check mixes calls with potentially trapping operands")
	e.checkStableScalarSnapshots([]ast.Expr{n.X, n.Y}, "closed recursive data bool check requires stable scalar siblings")
	negate := ""
	if n.Op == token.NEQ {
		negate = "!"
	}
	return "{ let _g_cmp_l = " + e.eval(n.X, nil) + "; let _g_cmp_r = " + e.eval(n.Y, nil) + "; " +
		negate + "matches!(" + a + ", " + ordinaryAnyRustType + "::Bool(_g_v) if _g_v == " + b + ") }"
}
