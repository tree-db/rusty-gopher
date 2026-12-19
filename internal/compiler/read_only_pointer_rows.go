package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

type projectedPointerTable struct {
	row  *types.Named
	lit  *ast.CompositeLit
	uses map[*types.Var]bool
}

// A private immutable table of constant non-nil pointers has a value-only
// representation when every use is a read of a scalar field on a directly
// ranged binding. Pointer identity or address is not exposed. The proof is
// lexical and typed and never follows ambiguous or effectful initializers.
func (c *Compiler) collectProjectedPointerTables() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		candidates := map[*types.Var]*projectedPointerTable{}
		parents := map[ast.Node]ast.Node{}
		testFiles := map[*ast.File]bool{}
		for _, f := range p.Files {
			testFiles[f] = strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go")
			for _, d := range f.Decls {
				decl, ok := d.(*ast.GenDecl)
				if !ok || decl.Tok != token.VAR {
					continue
				}
				for _, raw := range decl.Specs {
					s := raw.(*ast.ValueSpec)
					if len(s.Names) != 1 || len(s.Values) != 1 || s.Names[0].Name == "_" || ast.IsExported(s.Names[0].Name) {
						continue
					}
					v, ok := p.Info.Defs[s.Names[0]].(*types.Var)
					if !ok {
						continue
					}
					slice, ok := v.Type().(*types.Slice)
					if !ok {
						continue
					}
					ptr, ok := slice.Elem().(*types.Pointer)
					if !ok {
						continue
					}
					row, ok := ptr.Elem().(*types.Named)
					if !ok || !e.plainNamedValueRecord(row) || !c.checkPlainRecord(row, false) {
						continue
					}
					lit, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
					if !ok || !types.Identical(p.Info.TypeOf(lit), slice) || len(lit.Elts) == 0 {
						continue
					}
					// Use the same established value storage bound as fixed
					// global record arrays; the Rust vec initializer may stack
					// a complete value temporary in debug builds.
					if !fixedRecordTableFitsStack(types.NewArray(row, int64(len(lit.Elts)))) {
						continue
					}
					good := true
					for _, entry := range lit.Elts {
						x, ok := ast.Unparen(entry).(*ast.CompositeLit)
						if !ok || x.Type != nil || !types.Identical(p.Info.TypeOf(x), ptr) {
							good = false
							break
						}
						for _, a := range x.Elts {
							if kv, ok := a.(*ast.KeyValueExpr); ok {
								a = kv.Value
							}
							if p.Info.Types[a].Value == nil {
								good = false
								break
							}
						}
					}
					if good {
						candidates[v] = &projectedPointerTable{row: row, lit: lit, uses: map[*types.Var]bool{}}
					}
				}
			}
		}
		if len(candidates) == 0 {
			continue
		}
		for _, f := range p.Files {
			var path []ast.Node
			ast.Inspect(f, func(n ast.Node) bool {
				if n == nil {
					path = path[:len(path)-1]
					return false
				}
				if len(path) != 0 {
					parents[n] = path[len(path)-1]
				}
				path = append(path, n)
				return true
			})
		}
		owner := map[*types.Var]*types.Var{}
		ranges := map[*types.Var]*ast.RangeStmt{}
		var above = func(n ast.Node) (ast.Node, ast.Node) {
			var up ast.Node
			for {
				up = parents[n]
				if _, ok := up.(*ast.ParenExpr); !ok {
					return n, up
				}
				n = up
			}
		}
		rejected := map[*types.Var]bool{}
		for id, obj := range p.Info.Uses {
			if v, ok := obj.(*types.Var); ok && candidates[v] != nil {
				x, up := above(id)
				r, ok := up.(*ast.RangeStmt)
				if !ok || r.X != x || r.Tok != token.DEFINE {
					rejected[v] = true
					continue
				}
				b, ok := r.Value.(*ast.Ident)
				if !ok || b.Name == "_" {
					rejected[v] = true
					continue
				}
				w, ok := p.Info.Defs[b].(*types.Var)
				if !ok {
					rejected[v] = true
					continue
				}
				var f *ast.File
				for a := parents[r]; a != nil; a = parents[a] {
					if b, ok := a.(*ast.File); ok {
						f = b
						break
					}
				}
				if !testFiles[f] {
					rejected[v] = true
					continue
				}
				candidates[v].uses[w] = true
				owner[w] = v
				ranges[w] = r
			}
		}
		for id, obj := range p.Info.Uses {
			w, ok := obj.(*types.Var)
			if !ok || owner[w] == nil {
				continue
			}
			v := owner[w]
			// Passing a field value to a call is fine; give no support to
			// closures that capture an otherwise projected pointer binding.
			for a := parents[id]; a != nil && a != ranges[w]; a = parents[a] {
				if _, nested := a.(*ast.FuncLit); nested {
					rejected[v] = true
					break
				}
			}
			x, up := above(id)
			s, ok := up.(*ast.SelectorExpr)
			if !ok || s.X != x {
				rejected[v] = true
				continue
			}
			sel := p.Info.Selections[s]
			if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 || !c.plainRecordField(p.Info.TypeOf(s)) {
				rejected[v] = true
				continue
			}
			x, up = above(s)
			switch c := up.(type) {
			case *ast.AssignStmt:
				for _, l := range c.Lhs {
					if l == x {
						rejected[v] = true
					}
				}
			case *ast.IncDecStmt:
				rejected[v] = true
			case *ast.UnaryExpr:
				if c.Op == token.AND {
					rejected[v] = true
				}
			}
		}
		for v, q := range candidates {
			if rejected[v] || len(q.uses) == 0 {
				continue
			}
			if c.projectedPointerTables == nil {
				c.projectedPointerTables = map[*types.Var]*projectedPointerTable{}
				c.projectedPointerBindings = map[*types.Var]bool{}
			}
			c.projectedPointerTables[v] = q
			for w := range q.uses {
				c.projectedPointerBindings[w] = true
			}
		}
	}
}

func (e Emitter) projectedPointerTableDecl(v *types.Var, q *projectedPointerTable) (string, string, bool) {
	typ := e.valueType(q.row, q.lit)
	r := q.row.Underlying().(*types.Struct)
	var rows strings.Builder
	for _, item := range q.lit.Elts {
		l := ast.Unparen(item).(*ast.CompositeLit)
		fmt.Fprintf(&rows, "%s { ", typ)
		for i, node := range l.Elts {
			var f *types.Var
			if kv, ok := node.(*ast.KeyValueExpr); ok {
				f = e.p.Info.ObjectOf(kv.Key.(*ast.Ident)).(*types.Var)
				node = kv.Value
			} else {
				f = r.Field(i)
			}
			fmt.Fprintf(&rows, "%s: %s, ", name(f.Name()), e.eval(node, f.Type()))
		}
		if len(l.Elts) != r.NumFields() {
			rows.WriteString("..Default::default() ")
		}
		rows.WriteString("}, ")
	}
	n := name(v.Name())
	symbol := "_g_readonly_pointer_table_" + n
	return fmt.Sprintf("std::thread_local! { pub(crate) static %s: Vec<%s> = vec![%s]; }\n", symbol, typ, rows.String()), symbol + " as " + n, true
}

// A new scalar arithmetic site can make otherwise refused helpers
// reachable. Start a whole emitted-graph ordering pass before any file
// containing such a site is lowered.
func (c *Compiler) collectFloatScalarSteps() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.floatScalarStepOrder {
					return false
				}
				st, ok := n.(*ast.IncDecStmt)
				if ok {
					if id, ok := ast.Unparen(st.X).(*ast.Ident); ok && e.globalVar(id) == nil {
						if b, ok := types.Unalias(p.Info.TypeOf(id)).(*types.Basic); ok && b.Kind() == types.Float64 {
							c.floatScalarStepOrder = true
						}
					}
				}
				return !c.floatScalarStepOrder
			})
		}
	}
}
