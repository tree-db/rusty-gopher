package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strconv"
	"strings"
)

// This is static readonly data, not a general implementation of maps with
// array keys or mutable slices of array rows. Only private initialized
// tables, integer arrays, direct reads and their checked bounds are admitted.
func intTableArray(t types.Type) *types.Array {
	a, ok := t.(*types.Array)
	if !ok || a.Len() == 0 || a.Len() > 32 || !types.Identical(a.Elem(), types.Typ[types.Int]) {
		return nil
	}
	return a
}

func staticIntMap(v *types.Var) (key, value *types.Array) {
	if v == nil {
		return nil, nil
	}
	t, ok := v.Type().(*types.Map)
	if !ok {
		return nil, nil
	}
	a, b := intTableArray(t.Key()), intTableArray(t.Elem())
	if a == nil || b == nil {
		return nil, nil
	}
	return a, b
}

func staticIntRows(v *types.Var) *types.Array {
	if v == nil {
		return nil
	}
	t, ok := v.Type().(*types.Slice)
	if !ok {
		return nil
	}
	return intTableArray(t.Elem())
}

func intTableType(a *types.Array) string {
	return fmt.Sprintf("[i64; %d]", a.Len())
}

func (e Emitter) intTableRow(x ast.Expr, a *types.Array) string {
	lit, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok || !types.Identical(e.p.Info.TypeOf(lit), a) {
		e.reject(x, "static integer table row must be an exact fixed-array literal")
	}
	filled := make([]string, int(a.Len()))
	for i := range filled {
		filled[i] = "0i64"
	}
	next := int64(0)
	for _, entry := range lit.Elts {
		value := entry
		if kv, ok := entry.(*ast.KeyValueExpr); ok {
			if n := e.p.Info.Types[kv.Key].Value; n != nil && n.Kind() == constant.Int {
				next, ok = constant.Int64Val(n)
			} else {
				ok = false
			}
			if !ok {
				e.reject(kv.Key, "static integer table row needs a constant index")
			}
			value = kv.Value
		}
		if next < 0 || next >= a.Len() {
			e.reject(entry, "static integer table index outside row")
		}
		n := e.p.Info.Types[value].Value
		if n == nil || n.Kind() != constant.Int {
			e.reject(value, "static integer table rows cannot have runtime elements")
		}
		val, ok := constant.Int64Val(n)
		if !ok {
			e.reject(value, "static integer row element exceeds Go int")
		}
		filled[next] = strconv.FormatInt(val, 10) + "i64"
		next++
	}
	return "[" + strings.Join(filled, ", ") + "]"
}

func (e Emitter) staticIntTableDecl(s *ast.ValueSpec, v *types.Var) (decl string, ok bool) {
	key, value := staticIntMap(v)
	row := staticIntRows(v)
	if key == nil && row == nil {
		return "", false
	}
	if ast.IsExported(v.Name()) || len(s.Values) != 1 {
		e.reject(s, "static integer table requires a private binding with a constant initializer")
	}
	lit, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
	if !ok || !types.Identical(e.p.Info.TypeOf(lit), v.Type()) {
		e.reject(s, "static integer table requires an exact literal initializer")
	}
	e.c.usesStaticIntTables = true
	symbol := name(v.Name())
	var out strings.Builder
	if row != nil {
		fmt.Fprintf(&out, "pub(crate) static %s: [%s; %d] = [\n", symbol, intTableType(row), len(lit.Elts))
		for _, x := range lit.Elts {
			fmt.Fprintln(&out, e.intTableRow(x, row)+",")
		}
		out.WriteString("];\n")
		return out.String(), true
	}

	fmt.Fprintf(&out, "pub(crate) fn %s(key: %s) -> (%s, bool) {\nmatch key {\n", symbol, intTableType(key), intTableType(value))
	seen := make(map[string]bool)
	// An array literal is comparable, but not a Go constant. Equal
	// literal keys may legally repeat, and the later row is retained.
	for i := len(lit.Elts) - 1; i >= 0; i-- {
		raw := lit.Elts[i]
		kv, ok := raw.(*ast.KeyValueExpr)
		if !ok {
			e.reject(raw, "expected ordered key and value in static array map")
		}
		k, v := e.intTableRow(kv.Key, key), e.intTableRow(kv.Value, value)
		if !seen[k] {
			fmt.Fprintf(&out, "%s => (%s, true),\n", k, v)
			seen[k] = true
		}
	}
	fmt.Fprintf(&out, "_ => ([0i64; %d], false),\n}\n}\n", value.Len())
	return out.String(), true
}

func (e Emitter) staticIntTableOperand(x *ast.IndexExpr) bool {
	v := e.globalVar(x.X)
	k, _ := staticIntMap(v)
	return k != nil || staticIntRows(v) != nil
}

func (e Emitter) staticIntTableRead(x *ast.IndexExpr) (string, bool) {
	v := e.globalVar(x.X)
	k, _ := staticIntMap(v)
	row := staticIntRows(v)
	if k == nil && row == nil {
		return "", false
	}
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder([]ast.Expr{x.Index}, "static integer table index mixes calls with potentially trapping operands")
	}
	o := e.object(v, v.Name())
	if row != nil {
		return o + "[" + e.index(x.Index) + "]", true
	}
	call := o + "(" + e.eval(x.Index, k) + ")"
	if t, ok := e.p.Info.TypeOf(x).(*types.Tuple); ok && t.Len() == 2 && e.p.Info.Types[x].HasOk() {
		return call, true
	}
	return call + ".0", true
}
