package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// A private original test table may contain unnamed records of ordinary
// immutable scalar values. Do not widen anonymous runtime record passing,
// embedded/pointer layouts, or allocate aliased referents in static rows.
func (e Emitter) anonymousTestScalarRow(t types.Type) bool {
	if !e.test {
		return false
	}
	r, ok := t.(*types.Struct)
	if !ok || r.NumFields() < 1 || r.NumFields() > 32 {
		return false
	}
	for i := 0; i < r.NumFields(); i++ {
		f := r.Field(i)
		if f.Embedded() || f.Name() == "_" || r.Tag(i) != "" || !genericScalar(f.Type()) {
			return false
		}
	}
	return true
}
func (e Emitter) anonymousTestScalarTable(t types.Type) bool {
	q, ok := t.(*types.Slice)
	return ok && e.anonymousTestScalarRow(q.Elem())
}
func (c *Compiler) collectAnonymousTestScalarTableOrder() {
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p, test: true}
		for _, file := range p.Files {
			if !strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") {
				continue
			}
			for _, raw := range file.Decls {
				d, ok := raw.(*ast.GenDecl)
				if !ok || d.Tok != token.VAR {
					continue
				}
				for _, raw := range d.Specs {
					s := raw.(*ast.ValueSpec)
					if len(s.Names) != 1 || len(s.Values) != 1 {
						continue
					}
					v, ok := p.Info.Defs[s.Names[0]].(*types.Var)
					if !ok || v.Exported() {
						continue
					}
					if literal, ok := ast.Unparen(s.Values[0]).(*ast.CompositeLit); ok {
						if len(literal.Elts) != 0 && e.anonymousTestScalarTable(v.Type()) {
							c.anonScalarTestOrder = true
						}
						if e.literalUnsignedTestTable(v, literal) {
							c.anonScalarTestOrder = true
							if c.staticUnsignedTestTables == nil {
								c.staticUnsignedTestTables = map[*types.Var]bool{}
							}
							c.staticUnsignedTestTables[v] = true
						}
					}
				}
			}
		}
	}
}

func (e Emitter) literalUnsignedTestTable(v *types.Var, literal *ast.CompositeLit) bool {
	if !e.test || v.Exported() || len(literal.Elts) < 1 || len(literal.Elts) > 8192 || !types.Identical(e.p.Info.TypeOf(literal), v.Type()) {
		return false
	}
	seq, ok := v.Type().(*types.Slice)
	if !ok {
		return false
	}
	elem, ok := seq.Elem().(*types.Basic)
	if !ok || elem.Kind() != types.Uint16 && elem.Kind() != types.Uint32 && elem.Kind() != types.Uint64 {
		return false
	}
	for _, a := range literal.Elts {
		// The first use only needs plain positional constant words.
		if e.p.Info.Types[a].Value == nil {
			return false
		}
	}
	return true
}
