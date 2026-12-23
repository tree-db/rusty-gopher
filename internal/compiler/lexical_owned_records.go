package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type lexicalOwnedRecord struct {
	typ  *types.Named
	name string
}

type lexicalOwnedRecordPlan struct {
	types   map[*types.Named]*lexicalOwnedRecord
	decls   map[*ast.GenDecl][]*lexicalOwnedRecord
	owners  map[*types.Var]*lexicalOwnedRecord
	places  map[*ast.Ident]bool
	promote map[*ast.SelectorExpr]string

	// A separate complete local producer/callback contour, not an
	// extension of by-value place admission.
	ptrType  *types.Named
	sortCall *ast.CallExpr
	sortSite *indexedSortSliceSite
}

func lexicalOwnedNodes(body *ast.BlockStmt) map[ast.Node]ast.Node {
	out := map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		if len(stack) != 0 {
			out[n] = stack[len(stack)-1]
		}
		stack = append(stack, n)
		return true
	})
	return out
}

func lexicalOwnedOuter(parents map[ast.Node]ast.Node, n ast.Node) ast.Node {
	x := parents[n]
	for {
		if _, paren := x.(*ast.ParenExpr); !paren {
			return x
		}
		x = parents[x]
	}
}

func lexicalOwnedScalar(t types.Type) bool {
	v, _ := t.(*types.Basic)
	return v != nil && (v.Kind() == types.Int || v.Kind() == types.Uint8 || v.Kind() == types.Bool)
}

func lexicalOwnedByteArray(t types.Type) *types.Array {
	a, _ := t.(*types.Array)
	// The predeclared byte alias has a distinct types.Basic object.
	if a != nil && types.Identical(a.Elem(), types.Typ[types.Uint8]) && a.Len() > 0 && a.Len() <= 32 {
		return a
	}
	return nil
}

// Only local, fully owned value-only records are admitted, and only when
// every instance use is an authenticated scalar field place. A byte array
// field is exact, direct, statically indexed, and never aliases a view.
func planLexicalOwnedRecords(p *Package, f *ast.FuncDecl) *lexicalOwnedRecordPlan {
	if f.Body == nil || f.Recv != nil || f.Type.TypeParams != nil {
		return nil
	}
	info := p.Info
	parents := lexicalOwnedNodes(f.Body)
	plan := &lexicalOwnedRecordPlan{
		types: map[*types.Named]*lexicalOwnedRecord{}, decls: map[*ast.GenDecl][]*lexicalOwnedRecord{},
		owners: map[*types.Var]*lexicalOwnedRecord{}, places: map[*ast.Ident]bool{},
		promote: map[*ast.SelectorExpr]string{},
	}
	typeUses := map[*ast.Ident]bool{}
	valid := true
	ast.Inspect(f.Body, func(n ast.Node) bool {
		d, ok := n.(*ast.DeclStmt)
		if !valid || !ok {
			return valid
		}
		g, ok := d.Decl.(*ast.GenDecl)
		if !ok || g.Tok != token.TYPE {
			return true
		}
		for _, raw := range g.Specs {
			s := raw.(*ast.TypeSpec)
			node, ok := s.Type.(*ast.StructType)
			if !ok {
				continue
			}
			named, shape := lexicalTestRecordHead(p, s)
			if named == nil || len(plan.types) == 16 || len(g.Specs) != 1 {
				valid = false
				return false
			}
			for j := 0; j < shape.NumFields(); j++ {
				field := shape.Field(j)
				if field.Name() == "_" || shape.Tag(j) != "" {
					valid = false
					return false
				}
				if field.Embedded() {
					// One simple underlying local record, with no nested
					// promotion, arrays, pointers, or method-set changes.
					base, _ := field.Type().(*types.Named)
					if plan.types[base] == nil || len(node.Fields.List) != 1 {
						valid = false
						return false
					}
					inner := base.Underlying().(*types.Struct)
					for k := 0; k < inner.NumFields(); k++ {
						if inner.Field(k).Embedded() || !lexicalOwnedScalar(inner.Field(k).Type()) {
							valid = false
							return false
						}
					}
					id, _ := node.Fields.List[0].Type.(*ast.Ident)
					if id == nil || info.Uses[id] != base.Obj() {
						valid = false
						return false
					}
					typeUses[id] = true
				} else if !lexicalOwnedScalar(field.Type()) && lexicalOwnedByteArray(field.Type()) == nil {
					valid = false
					return false
				}
			}
			row := &lexicalOwnedRecord{named, fmt.Sprintf("_rg_lex_record_%d", s.Pos())}
			plan.types[named] = row
			plan.decls[g] = []*lexicalOwnedRecord{row}
		}
		return true
	})
	if !valid || len(plan.types) == 0 {
		return nil
	}

	ast.Inspect(f.Body, func(n ast.Node) bool {
		row, ok := n.(*ast.ValueSpec)
		if !ok {
			return valid
		}
		id, _ := row.Type.(*ast.Ident)
		if id == nil {
			return valid
		}
		k, _ := info.TypeOf(id).(*types.Named)
		q := plan.types[k]
		if q == nil {
			return valid
		}
		if len(row.Names) != 1 || len(row.Values) != 0 || info.Uses[id] != k.Obj() {
			valid = false
			return false
		}
		v, _ := info.Defs[row.Names[0]].(*types.Var)
		if v == nil || v.Name() == "_" || v.Type() != k {
			valid = false
			return false
		}
		plan.owners[v] = q
		typeUses[id] = true
		return valid
	})
	if !valid || len(plan.owners) == 0 {
		return nil
	}

	capture := false
	for id, obj := range info.Uses {
		if t, ok := obj.(*types.TypeName); ok {
			named, _ := t.Type().(*types.Named)
			if plan.types[named] != nil && !typeUses[id] {
				return nil
			}
		}
		v, _ := obj.(*types.Var)
		row := plan.owners[v]
		if row == nil {
			continue
		}
		sel, _ := lexicalOwnedOuter(parents, id).(*ast.SelectorExpr)
		if sel == nil || ast.Unparen(sel.X) != id || !plan.checkPlace(p, parents, row, sel) {
			return nil
		}
		for cur := parents[sel]; cur != nil; cur = parents[cur] {
			if lit, ok := cur.(*ast.FuncLit); ok {
				call, _ := lexicalOwnedOuter(parents, lit).(*ast.CallExpr)
				if call == nil || directVoidFunctionLiteral(call) != lit {
					return nil
				}
				stmt, _ := lexicalOwnedOuter(parents, call).(*ast.ExprStmt)
				if stmt == nil || ast.Unparen(stmt.X) != call {
					return nil
				}
				if id.Pos() >= lit.Pos() && v.Pos() < lit.Pos() {
					capture = true
				}
			}
		}
		plan.places[id] = true
	}
	if !capture {
		return nil
	}
	return plan
}

func (p *lexicalOwnedRecordPlan) checkPlace(pkg *Package, parents map[ast.Node]ast.Node, row *lexicalOwnedRecord, sel *ast.SelectorExpr) bool {
	relation := pkg.Info.Selections[sel]
	if relation == nil || relation.Recv() != row.typ || relation.Kind() != types.FieldVal || relation.Indirect() {
		return false
	}
	ord := relation.Index()
	s := row.typ.Underlying().(*types.Struct)
	use := ast.Node(sel)
	switch len(ord) {
	case 1:
		field := s.Field(ord[0])
		if field != relation.Obj() {
			return false
		}
		if a := lexicalOwnedByteArray(field.Type()); a != nil {
			i, _ := lexicalOwnedOuter(parents, sel).(*ast.IndexExpr)
			if i == nil || ast.Unparen(i.X) != sel {
				return false
			}
			v := pkg.Info.Types[i.Index].Value
			if v == nil || v.Kind() != constant.Int {
				return false
			}
			k, exact := constant.Int64Val(v)
			if !exact || k < 0 || k >= a.Len() {
				return false
			}
			use = i
		} else if !lexicalOwnedScalar(field.Type()) || field.Embedded() {
			return false
		}
	case 2:
		host := s.Field(ord[0])
		base, _ := host.Type().(*types.Named)
		if !host.Embedded() || p.types[base] == nil {
			return false
		}
		inner := base.Underlying().(*types.Struct).Field(ord[1])
		if inner != relation.Obj() || !lexicalOwnedScalar(inner.Type()) || inner.Embedded() {
			return false
		}
		p.promote[sel] = "." + name(host.Name()) + "." + name(inner.Name())
	default:
		return false
	}
	if u, ok := lexicalOwnedOuter(parents, use).(*ast.UnaryExpr); ok && u.Op == token.AND {
		return false
	}
	return true
}

func (c *Compiler) collectLexicalOwnedRecords() {
	if c.rustLayout != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		if !e.production() || p.ForTest != "" {
			continue
		}
		for _, file := range p.Files {
			phys := c.fs.File(file.Pos())
			if phys == nil || strings.HasSuffix(phys.Name(), "_test.go") {
				continue
			}
			for _, r := range file.Decls {
				f, _ := r.(*ast.FuncDecl)
				if f == nil {
					continue
				}
				q := planLexicalOwnedRecords(p, f)
				if q == nil && c.closedPackageInit != nil && !c.closedPackageInit.stockTestOnly &&
					c.closedPackageInit.scalarInitTasks != nil && c.heapProfileName == heapMode {
					q = planClosedLexicalPointerSort(c, p, f)
					if q != nil {
						if c.indexedSortSlices[q.sortCall] != nil {
							continue
						}
						if c.indexedSortSlices == nil {
							c.indexedSortSlices = make(map[*ast.CallExpr]*indexedSortSliceSite)
						}
						c.indexedSortSlices[q.sortCall] = q.sortSite
					}
				}
				if q != nil {
					if c.lexicalOwnedRecords == nil {
						c.lexicalOwnedRecords = map[*ast.FuncDecl]*lexicalOwnedRecordPlan{}
					}
					c.lexicalOwnedRecords[f] = q
				}
			}
		}
	}
}

func (e Emitter) lexicalOwnedRecord(t types.Type) *lexicalOwnedRecord {
	if e.ownedLexicalRecords == nil {
		return nil
	}
	n, _ := t.(*types.Named)
	return e.ownedLexicalRecords.types[n]
}

func (e Emitter) lexicalOwnedDecl(g *ast.GenDecl) string {
	if e.ownedLexicalRecords == nil || len(e.ownedLexicalRecords.decls[g]) == 0 {
		return ""
	}
	var out strings.Builder
	for _, q := range e.ownedLexicalRecords.decls[g] {
		s := q.typ.Underlying().(*types.Struct)
		fmt.Fprintf(&out, "#[derive(Default, Clone)]\nstruct %s {\n", q.name)
		for i := 0; i < s.NumFields(); i++ {
			f := s.Field(i)
			typ := ""
			if a := lexicalOwnedByteArray(f.Type()); a != nil {
				e.c.usesSlice, e.c.usesArrayFields = true, true
				typ = fmt.Sprintf("crate::go_slice::ArrayField<u8, %d>", a.Len())
			} else {
				typ = e.valueType(f.Type(), g)
			}
			fmt.Fprintf(&out, "%s: %s,\n", name(f.Name()), typ)
		}
		out.WriteString("}\n")
	}
	return out.String()
}
