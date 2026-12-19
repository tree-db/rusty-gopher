package compiler

import (
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// Private global data, direct lookup only. Record key equality is the same
// value equality already used for a flat non-floating Go record; there is
// no hash implementation, map alias, mutation or traversal exposed.
func (e Emitter) privateStaticRecordMap(v *types.Var, m *types.Map) bool {
	if v == nil || m == nil || v.Pkg() != e.p.Type || ast.IsExported(v.Name()) || !e.flatStaticMapRecord(m.Key()) || !e.flatStaticMapRecord(m.Elem()) {
		return false
	}
	return !hasFloatField(m.Key())
}

func (e Emitter) flatStaticMapRecord(t types.Type) bool {
	n, ok := t.(*types.Named)
	if !ok || n.Obj().Pkg() != e.p.Type || n.TypeParams().Len() != 0 {
		return false
	}
	return e.c.checkPlainRecord(n, false)
}

// New constant collections can make the whole graph admissible even if
// the declaration is unused. Preflight the existing trap-order fence
// from the typed declaration rather than waiting for its first lookup.
func (e Emitter) staticRecordCollectionDecl(s *ast.ValueSpec) bool {
	if len(s.Names) != 1 || len(s.Values) != 1 {
		return false
	}
	v, _ := e.p.Info.Defs[s.Names[0]].(*types.Var)
	if v == nil || v.Pkg() != e.p.Type || v.Parent() != e.p.Type.Scope() {
		return false
	}
	switch t := v.Type().(type) {
	case *types.Map:
		return e.privateStaticRecordMap(v, t)
	case *types.Slice:
		return v.Exported() && e.publicFlatRecordTable(t) && e.privateRecordTable(t, s)
	}
	return false
}

func (e Emitter) publicFlatRecordTable(t *types.Slice) bool {
	row, ok := t.Elem().(*types.Named)
	return ok && row.Obj().Exported() && e.flatStaticMapRecord(row) && !e.c.privateRecordType(t)
}

func (e Emitter) staticRecordMapDecl(s *ast.ValueSpec, v *types.Var, m *types.Map) (string, string) {
	if len(s.Values) != 1 {
		e.reject(s, "static record maps require a constant flat literal")
	}
	lit, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
	if !ok {
		e.reject(s, "static record maps require a constant flat literal")
	}
	// The literal is moved into heap storage, but Rust can materialize
	// stack temporaries for it first. Bound the two aligned record halves.
	size := int64(len(lit.Elts))
	if size > fixedRecordTableMaxStorage/2 ||
		!fixedRecordTableFitsStack(types.NewArray(m.Key(), 2*size)) ||
		!fixedRecordTableFitsStack(types.NewArray(m.Elem(), 2*size)) {
		e.reject(lit, "static record-map literal exceeds the 64 KiB native value storage bound")
	}
	var pairs []string
	seen := map[string]bool{}
	record := m.Key().Underlying().(*types.Struct)
	for _, item := range lit.Elts {
		pair, ok := item.(*ast.KeyValueExpr)
		if !ok || !e.literalRecordRow(pair.Key) || !e.literalRecordRow(pair.Value) {
			e.reject(item, "static record maps require constant keys and values")
		}
		key := e.staticRecordMapKey(ast.Unparen(pair.Key).(*ast.CompositeLit), record)
		if seen[key] {
			e.reject(pair.Key, "duplicate static record-map key")
		}
		seen[key] = true
		pairs = append(pairs, "("+e.eval(pair.Key, m.Key())+", "+e.eval(pair.Value, m.Elem())+")")
	}
	// A declaration alone can make a new graph admissible.
	e.c.usesStaticRecordCollection = true
	leaf := "_g_static_record_map_" + name(v.Name())
	exported := leaf + " as " + name(v.Name())
	return fmt.Sprintf("std::thread_local! { pub(crate) static %s: Vec<(%s, %s)> = vec![%s]; }\n",
		leaf, e.valueType(m.Key(), s), e.valueType(m.Elem(), s), strings.Join(pairs, ", ")), exported
}

// Compare the semantic key, not its syntactic spelling. A keyed field
// may be omitted (implicit zero), and any present value can be a constant
// expression rather than a literal. JSON separates raw string components.
func (e Emitter) staticRecordMapKey(lit *ast.CompositeLit, record *types.Struct) string {
	values := make([]string, record.NumFields())
	for i := range values {
		f := types.Unalias(record.Field(i).Type()).(*types.Basic)
		switch f.Kind() {
		case types.String:
			values[i] = constant.MakeString("").ExactString()
		case types.Bool:
			values[i] = "false"
		default:
			values[i] = "0"
		}
	}
	for i, x := range lit.Elts {
		if pair, ok := x.(*ast.KeyValueExpr); ok {
			id := ast.Unparen(pair.Key).(*ast.Ident)
			f := e.p.Info.ObjectOf(id)
			for at := 0; at < record.NumFields(); at++ {
				if record.Field(at) == f || record.Field(at).Name() == id.Name {
					i = at
					break
				}
			}
			x = pair.Value
		}
		c := e.p.Info.Types[x].Value
		if c == nil {
			e.reject(x, "static record-map key requires scalar constant fields")
		}
		b := types.Unalias(record.Field(i).Type()).(*types.Basic)
		if b.Info()&types.IsInteger != 0 {
			c = constant.ToInt(c)
			if c.Kind() != constant.Int {
				e.reject(x, "static record-map integer key has no exact constant value")
			}
		}
		values[i] = c.ExactString()
	}
	raw, _ := json.Marshal(values)
	return string(raw)
}

func (e Emitter) staticRecordMapRead(n *ast.IndexExpr) (string, bool) {
	m, _ := e.p.Info.TypeOf(n.X).(*types.Map)
	v := e.globalVar(n.X)
	if !e.privateStaticRecordMap(v, m) {
		return "", false
	}
	e.c.usesStaticRecordCollection = true
	body := e.object(v, v.Name()) + ".with(|rows| rows.iter().find(|(key, _)| key == &_g_map_key).map(|(_, value)| value.clone()))"
	if t, ok := e.p.Info.TypeOf(n).(*types.Tuple); ok && t.Len() == 2 && e.p.Info.Types[n].HasOk() {
		body = "match " + body + " { Some(value) => (value,true), None => (Default::default(),false) }"
	} else {
		body += ".unwrap_or_default()"
	}
	return "{ let _g_map_key = " + e.eval(n.Index, m.Key()) + "; " + body + " }", true
}
