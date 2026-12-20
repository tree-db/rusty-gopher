package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const indexedRecordSliceFieldFeature = "staged plain slice-record field write"

type indexedRecordSliceField struct {
	target *ast.IndexExpr
	field  *ast.SelectorExpr
	source ast.Expr
}

func indexedRecordLocal(p *Package, x ast.Expr, t types.Type) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	v, _ := p.Info.Uses[id].(*types.Var)
	return v != nil && !v.IsField() && v.Pkg() == p.Type && v.Parent() != p.Type.Scope() &&
		(t == nil || types.Identical(v.Type(), t))
}

func indexedRecordBound(p *Package, x ast.Expr) bool {
	if x == nil {
		return true // Omitted low/high bounds.
	}
	if v := p.Info.Types[ast.Unparen(x)].Value; v != nil && v.Kind() == constant.Int {
		i, ok := constant.Int64Val(v)
		return ok && i >= 0
	}
	return indexedRecordLocal(p, x, types.Typ[types.Int])
}

func indexedRecordSliceFieldTarget(p *Package, s *ast.AssignStmt) *indexedRecordSliceField {
	if s.Tok != token.ASSIGN || len(s.Lhs) != 1 || len(s.Rhs) != 1 {
		return nil
	}
	f, _ := ast.Unparen(s.Lhs[0]).(*ast.SelectorExpr)
	src := ast.Unparen(s.Rhs[0])
	if f == nil {
		return nil
	}
	x, _ := ast.Unparen(f.X).(*ast.IndexExpr)
	sel := p.Info.Selections[f]
	if x == nil || sel == nil || sel.Kind() != types.FieldVal || sel.Indirect() || len(sel.Index()) != 1 ||
		!indexedRecordLocal(p, x.X, nil) || !indexedRecordBound(p, x.Index) {
		return nil
	}
	outer, _ := types.Unalias(p.Info.TypeOf(x.X)).(*types.Slice)
	if outer == nil {
		return nil
	}
	record, _ := types.Unalias(outer.Elem()).(*types.Named)
	if record == nil || record.Obj().Pkg() != p.Type || record.Obj().Parent() != p.Type.Scope() ||
		record.TypeParams().Len() != 0 || record.TypeArgs().Len() != 0 {
		return nil
	}
	st, _ := record.Underlying().(*types.Struct)
	if st == nil || st.Field(sel.Index()[0]) != sel.Obj() {
		return nil
	}
	for i := 0; i < st.NumFields(); i++ {
		v := st.Field(i)
		t := types.Unalias(v.Type())
		if q, ok := t.(*types.Slice); ok {
			t = types.Unalias(q.Elem())
		}
		if v.Embedded() || v.Name() == "_" || st.Tag(i) != "" || !genericScalar(t) {
			return nil
		}
	}
	fieldType := types.Unalias(sel.Obj().Type())
	if field, ok := fieldType.(*types.Slice); ok {
		view, _ := src.(*ast.SliceExpr)
		if view == nil || view.Slice3 || view.Max != nil ||
			!indexedRecordBound(p, view.Low) || !indexedRecordBound(p, view.High) ||
			!genericScalar(types.Unalias(field.Elem())) ||
			!types.Identical(p.Info.TypeOf(view), field) || !indexedRecordLocal(p, view.X, field) {
			return nil
		}
	} else {
		if !genericScalar(fieldType) {
			return nil
		}
		// A scalar RHS is only an ordinary local/parameter read or a
		// Go-typed constant. No calls, projections, or other evaluation
		// can mutate the staged slice header before this assignment commits.
		value := p.Info.Types[src]
		if !indexedRecordLocal(p, src, fieldType) &&
			(value.Value == nil || value.Type == nil || !types.AssignableTo(value.Type, fieldType)) {
			return nil
		}
	}
	return &indexedRecordSliceField{x, f, src}
}

func (c *Compiler) collectIndexedRecordSliceFields() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[key] {
			continue
		}
		for _, file := range p.Files {
			phys := c.fs.File(file.Pos())
			if phys == nil || strings.HasSuffix(phys.Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				f, _ := decl.(*ast.FuncDecl)
				if f == nil || f.Body == nil || f.Recv != nil || f.Type.TypeParams != nil || f.Name.Name == "init" {
					continue
				}
				ast.Inspect(f.Body, func(n ast.Node) bool {
					switch x := n.(type) {
					case *ast.FuncLit:
						return false
					case *ast.AssignStmt:
						if p := indexedRecordSliceFieldTarget(p, x); p != nil {
							if c.indexedRecordSliceFields == nil {
								c.indexedRecordSliceFields = map[*ast.AssignStmt]*indexedRecordSliceField{}
							}
							c.indexedRecordSliceFields[x] = p
						}
					}
					return true
				})
			}
		}
	}
}

func (e Emitter) emitIndexedRecordSliceField(s *ast.AssignStmt) string {
	p := e.c.indexedRecordSliceFields[s]
	if p == nil {
		return ""
	}
	if e.genericName != "" || e.test || e.c.stdlibCallAudit != nil {
		e.reject(s, indexedRecordSliceFieldFeature+" needs a plain production function outside stdlib audit")
	}
	operands := []ast.Expr{p.target.X, p.target.Index}
	if view, ok := p.source.(*ast.SliceExpr); ok {
		operands = append(operands, view.X, view.Low, view.High)
	} else {
		operands = append(operands, p.source)
	}
	for _, x := range operands {
		if x != nil && e.slotVar(x) != nil {
			e.reject(x, indexedRecordSliceFieldFeature+" does not admit address-taken operands")
		}
	}
	e.c.usesSlice = true
	e.c.usesOrderedSliceFieldStore = true
	// Snapshot only the ordinary slice header/index before evaluating the
	// complete RHS value. In the assignment commit the row bounds check
	// and access are late, with no copy/replace of an unrelated field.
	return fmt.Sprintf("{ let _g_rows = %s; let _g_raw_index = %s; let _g_row_value = %s; _g_rows.update_direct_field(usize::try_from(_g_raw_index).expect(\"slice index out of range\"), |row| row.%s = _g_row_value); }\n",
		e.eval(p.target.X, nil), e.eval(p.target.Index, nil), e.eval(p.source, e.p.Info.TypeOf(p.field)), name(p.field.Sel.Name))
}

const indexedRecordSliceFieldRust = `
impl<T> Slice<T> {
    // The generated callback is one field assignment. No translated
    // computation or user callback runs under this mutable backing borrow.
    pub(crate) fn update_direct_field(&self, i: usize, update: impl FnOnce(&mut T)) {
        assert!(i < self.len, "slice index out of range");
        let mut elements = self.store.as_ref().unwrap().borrow_mut();
        update(&mut elements[self.off + i]);
    }
}
`
