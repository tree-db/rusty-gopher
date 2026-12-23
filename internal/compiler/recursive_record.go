package compiler

import (
	_ "embed"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

//go:embed runtime/go_recursive_record.rs
var recursiveRecordRuntime []byte

// Same-concrete-type records with plain scalar payloads and pointer edges.
// Avoid retaining arbitrary Go values in an arena until that wider nested
// value/identity/ownership model is verified.
type recursiveRecordShape struct {
	named *types.Named
	edge  map[*types.Var]bool
}

func (c *Compiler) collectRecursiveRecords() {
	c.recursiveRecords = map[*types.Named]*recursiveRecordShape{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			for _, d := range f.Decls {
				g, ok := d.(*ast.GenDecl)
				if !ok || g.Tok != token.TYPE {
					continue
				}
				for _, x := range g.Specs {
					q := x.(*ast.TypeSpec)
					obj, ok := p.Info.Defs[q.Name].(*types.TypeName)
					if !ok || obj.Parent() != p.Type.Scope() || q.TypeParams != nil || q.Assign.IsValid() {
						continue
					}
					named, ok := obj.Type().(*types.Named)
					if !ok {
						continue
					}
					if v, scalarAny := checkedRecursiveRecordLayout(named); v != nil {
						c.recursiveRecords[named] = v
						c.recursiveScalarAny = c.recursiveScalarAny || scalarAny
					}
				}
			}
		}
	}
}

// Used by both the legacy collector and startup admission. A nominal record
// must never silently acquire two incompatible pointer representations.
func checkedRecursiveRecordLayout(named *types.Named) (*recursiveRecordShape, bool) {
	st, ok := named.Underlying().(*types.Struct)
	if !ok {
		return nil, false
	}
	v := &recursiveRecordShape{named: named, edge: map[*types.Var]bool{}}
	scalarAny := false
	for j := 0; j < st.NumFields(); j++ {
		field := st.Field(j)
		t := types.Unalias(field.Type())
		if field.Embedded() || st.Tag(j) != "" || field.Name() == "_" {
			return nil, false
		}
		if ptr, ok := t.(*types.Pointer); ok && types.Unalias(ptr.Elem()) == named {
			v.edge[field] = true
			continue
		}
		if exactRecursiveEmptyInterface(t) {
			scalarAny = true
			continue
		}
		if !genericScalar(t) {
			return nil, false
		}
	}
	if len(v.edge) == 0 {
		return nil, false
	}
	return v, scalarAny
}

// Rust closure lifetimes must not silently change which Go graph handle an
// upvar observes. Only variables declared inside the literal itself may be
// used as recursive graph values in its body.
func (c *Compiler) checkRecursiveRecordCaptures() {
	if len(c.recursiveRecords) == 0 {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(node ast.Node) bool {
				lit, ok := node.(*ast.FuncLit)
				if !ok {
					return true
				}
				ast.Inspect(lit.Body, func(x ast.Node) bool {
					id, ok := x.(*ast.Ident)
					if !ok {
						return true
					}
					v, ok := p.Info.Uses[id].(*types.Var)
					if !ok || v.IsField() || (v.Pos() >= lit.Pos() && v.Pos() < lit.End()) {
						return true
					}
					if e.recursiveRecord(v.Type()) != nil || e.recursivePointer(v.Type()) != nil {
						e.reject(id, "closure capture of same-type recursive record graph values is not lowered")
					}
					return true
				})
				return true
			})
		}
	}
}

func (e Emitter) recursiveRecord(t types.Type) *recursiveRecordShape {
	if t == nil {
		return nil
	}
	n, _ := types.Unalias(t).(*types.Named)
	return e.c.recursiveRecords[n]
}
func (e Emitter) recursivePointer(t types.Type) *recursiveRecordShape {
	if t == nil {
		return nil
	}
	p, ok := types.Unalias(t).(*types.Pointer)
	if !ok {
		return nil
	}
	return e.recursiveRecord(p.Elem())
}
func (e Emitter) recursiveRecordRust(a *ast.TypeSpec, r *recursiveRecordShape) string {
	return e.recursiveRecordRustSymbol(a, r, name(a.Name.Name))
}

func (e Emitter) recursiveRecordRustSymbol(a *ast.TypeSpec, r *recursiveRecordShape, symbol string) string {
	var out strings.Builder
	fmt.Fprintf(&out, "#[derive(Debug, Default)]\npub struct %s {\n", symbol)
	st := r.named.Underlying().(*types.Struct)
	for j := 0; j < st.NumFields(); j++ {
		f := st.Field(j)
		decl := ""
		vis := "pub(crate)"
		if r.edge[f] {
			decl = "crate::go_recursive_record::Edge<" + symbol + ">"
		} else {
			decl = e.valueType(f.Type(), a)
			if f.Exported() {
				vis = "pub"
			}
		}
		fmt.Fprintf(&out, "%s %s: %s,\n", vis, name(f.Name()), decl)
	}
	out.WriteString("}\n")
	return out.String()
}
func (e Emitter) recursiveEdgeSelector(x ast.Expr) (ast.Expr, *types.Var) {
	sel, ok := ast.Unparen(x).(*ast.SelectorExpr)
	if !ok {
		return nil, nil
	}
	pick := e.p.Info.Selections[sel]
	base := sel.X
	shape := e.recursivePointer(e.p.Info.TypeOf(base))
	if shape == nil {
		// In (*p).next the explicit indirection chooses a field location,
		// not a by-value copy of the record. Staging p retains the same
		// owner and leaves the final nil check to load/store.
		if deref, ok := ast.Unparen(base).(*ast.StarExpr); ok {
			if r := e.recursivePointer(e.p.Info.TypeOf(deref.X)); r != nil && e.recursiveRecord(e.p.Info.TypeOf(deref)) == r {
				base, shape = deref.X, r
			}
		}
	}
	if shape == nil || pick == nil || pick.Kind() != types.FieldVal || len(pick.Index()) != 1 {
		return nil, nil
	}
	f, ok := pick.Obj().(*types.Var)
	if !ok || !shape.edge[f] {
		return nil, nil
	}
	return base, f
}
func (e Emitter) recursiveRecordPointerLiteral(n *ast.UnaryExpr, r *recursiveRecordShape) string {
	lit, ok := ast.Unparen(n.X).(*ast.CompositeLit)
	if !ok {
		e.reject(n, "recursive record address requires a direct pointer literal")
	}
	if len(lit.Elts) > 1 {
		// Separate calls can affect later reads; use sequential single field
		// assignments rather than treating a mutable graph literal as pure.
		for _, x := range lit.Elts {
			if arrayPrintEvaluatesCall(e.p, x) {
				e.reject(x, "recursive pointer literal with sibling effects requires separate field initialization")
			}
		}
	}
	shape := r.named.Underlying().(*types.Struct)
	fields := make([]string, 0, len(lit.Elts)+1)
	for i, x := range lit.Elts {
		var f *types.Var
		if kv, ok := x.(*ast.KeyValueExpr); ok {
			id := kv.Key.(*ast.Ident)
			f, _ = e.p.Info.Uses[id].(*types.Var)
			x = kv.Value
		} else {
			f = shape.Field(i)
		}
		if f == nil {
			e.reject(x, "unbound recursive literal field")
		}
		rhs := e.eval(x, f.Type())
		if r.edge[f] {
			rhs = "(" + rhs + ").to_edge()"
		}
		fields = append(fields, name(f.Name())+": "+rhs)
	}
	if len(fields) < shape.NumFields() {
		fields = append(fields, "..Default::default()")
	}
	rt := e.object(r.named.Obj(), r.named.Obj().Name())
	return "<" + e.valueType(e.p.Info.TypeOf(n), n) + ">::new_with(|| " + rt + "{" + strings.Join(fields, ", ") + "})"
}
func (e Emitter) recursiveEdgeStore(n *ast.AssignStmt, base ast.Expr, f *types.Var) string {
	if len(n.Lhs) != 1 || len(n.Rhs) != 1 || n.Tok != token.ASSIGN {
		e.reject(n, "recursive pointer fields require an ordinary single assignment")
	}
	e.checkSiblingTrapOrder([]ast.Expr{base, n.Rhs[0]}, "recursive pointer field store mixes sibling calls with a trap")
	// At a pointer field store the target's final nil trap is a commit
	// effect, not an evaluated sibling of the source RHS.
	return "{let _g_edge_host = " + e.eval(base, nil) + "; let _g_edge_val = " + e.eval(n.Rhs[0], f.Type()) +
		"; _g_edge_host.update_edge(|p| &mut p." + name(f.Name()) + ", _g_edge_val); }\n"
}
