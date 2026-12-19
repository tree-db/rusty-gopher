package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

const staticNominalStringMapFeature = "private nominal integer string map lookup"

type staticNominalStringMapRead struct {
	table *types.Var
	key   *types.Named
}

func staticNominalStringUse(info *types.Info, x ast.Expr) (*ast.Ident, *types.Var) {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil, nil
	}
	v, _ := info.Uses[id].(*types.Var)
	return id, v
}

// This is a read-only view of an existing constant thread-local table,
// not general map identity, mutation, iteration, or aliasing.
func (c *Compiler) collectStaticNominalStringMaps() {
	reads := make(map[*ast.IndexExpr]staticNominalStringMapRead)
	for _, path := range c.keys() {
		p := c.pkgs[path]
		if p.ForTest != "" || c.testOnly[path] {
			continue
		}
		tables := make(map[*types.Var]*types.Named)
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				g, ok := d.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, s := range g.Specs {
					spec, ok := s.(*ast.ValueSpec)
					if !ok || len(spec.Names) != 1 || len(spec.Values) != 1 || ast.IsExported(spec.Names[0].Name) {
						continue
					}
					v, ok := p.Info.Defs[spec.Names[0]].(*types.Var)
					if !ok || v.Name() == "_" || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() {
						continue
					}
					m, ok := v.Type().(*types.Map)
					if !ok || !types.Identical(m.Elem(), types.Typ[types.String]) {
						continue
					}
					key, ok := m.Key().(*types.Named)
					if !ok || key.TypeParams().Len() != 0 || key.Obj().Pkg() != p.Type || key.Obj().Parent() != p.Type.Scope() {
						continue
					}
					k, ok := key.Underlying().(*types.Basic)
					if !ok || k.Info()&types.IsInteger == 0 || k.Kind() == types.Uintptr {
						continue
					}
					lit, ok := ast.Unparen(spec.Values[0]).(*ast.CompositeLit)
					if !ok || !types.Identical(p.Info.TypeOf(lit), m) {
						continue
					}
					pure := true
					for _, elt := range lit.Elts {
						kv, ok := elt.(*ast.KeyValueExpr)
						if !ok {
							pure = false
							break
						}
						k, v := p.Info.Types[kv.Key].Value, p.Info.Types[kv.Value].Value
						if k == nil || k.Kind() != constant.Int || v == nil || v.Kind() != constant.String {
							pure = false
							break
						}
					}
					if pure {
						tables[v] = key
					}
				}
			}
		}
		if len(tables) == 0 {
			continue
		}

		writes := make(map[*ast.IndexExpr]bool)
		write := func(x ast.Expr) {
			if x != nil {
				if ix, ok := ast.Unparen(x).(*ast.IndexExpr); ok {
					writes[ix] = true
				}
			}
		}
		direct := make(map[*ast.Ident]*ast.IndexExpr)
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				switch n := n.(type) {
				case *ast.IndexExpr:
					if id, v := staticNominalStringUse(p.Info, n.X); tables[v] != nil {
						direct[id] = n
					}
				case *ast.AssignStmt:
					for _, dst := range n.Lhs {
						write(dst)
					}
				case *ast.RangeStmt:
					write(n.Key)
					write(n.Value)
				case *ast.IncDecStmt:
					write(n.X)
				}
				return true
			})
		}
		// Inspect every reference to the exact globals. Whole-map
		// moves, map methods, len, range, address escapes, stores, and
		// map aliases invalidate the proof, including in unused helpers.
		for id, obj := range p.Info.Uses {
			v, _ := obj.(*types.Var)
			if tables[v] != nil && (direct[id] == nil || writes[direct[id]]) {
				delete(tables, v)
			}
		}
		for id, ix := range direct {
			v, _ := p.Info.Uses[id].(*types.Var)
			if key := tables[v]; key != nil {
				reads[ix] = staticNominalStringMapRead{v, key}
			}
		}
	}
	if len(reads) != 0 {
		c.staticNominalStringReads = reads
		c.staticNominalStringTables = make(map[*types.Var]bool)
		for _, r := range reads {
			c.staticNominalStringTables[r.table] = true
		}
		c.staticStringMapLookupOrder = true
	}
}

func (e Emitter) staticNominalStringMapRead(x *ast.IndexExpr) (string, bool) {
	r, ok := e.c.staticNominalStringReads[x]
	if !ok {
		return "", false
	}
	if !e.production() || e.genericName != "" {
		e.reject(x, staticNominalStringMapFeature+" requires an ordinary production lookup")
	}
	e.c.staticStringMapLookup = true
	table := e.object(r.table, r.table.Name())
	lookup := table + ".with(|rows| rows.iter().find(|(key, _)| key == &_g_nominal_map_key).map(|(_, value)| value.clone()))"
	if t, ok := e.p.Info.TypeOf(x).(*types.Tuple); ok && t.Len() == 2 && e.p.Info.Types[x].HasOk() {
		lookup = "match " + lookup + " { Some(value) => (value,true), None => (Default::default(),false) }"
	} else {
		lookup += ".unwrap_or_default()"
	}
	// Key effects complete before the read; the table borrow never calls
	// Go code and a found string is a cheap clone of its immutable bytes.
	return "{ let _g_nominal_map_key = " + e.eval(x.Index, r.key) + "; " + lookup + " }", true
}
