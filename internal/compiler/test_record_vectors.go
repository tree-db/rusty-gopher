package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

const testRecordVectorFeature = "plain test record vector fields"

func testRecordVectorType(p *Package, t types.Type) *types.Slice {
	// Reuse the closed shape proof for same-package named value records:
	// scalars and plain scalar slice headers, no recursive/reference fields.
	q, _ := t.(*types.Slice)
	if q == nil {
		return nil
	}
	elem, _ := q.Elem().(*types.Named)
	if elem == nil || indexedReadonlyRecord(elem, p) == nil {
		return nil
	}
	st := elem.Underlying().(*types.Struct)
	for i := 0; i < st.NumFields(); i++ {
		ft := st.Field(i).Type()
		if sl := testPlainScalarSlice(ft); sl != nil {
			// This is the already-supported record-field representation.
			if _, direct := ft.(*types.Slice); direct && genericScalar(sl.Elem()) {
				continue
			}
		}
		if !genericScalar(ft) {
			return nil
		}
	}
	return q
}

func (e Emitter) testRecordVectorField(t types.Type) *types.Slice {
	if !e.test || e.example || e.genericName != "" {
		return nil
	}
	return testRecordVectorType(e.p, t)
}

func hasTestRecordVectorField(p *Package, r *types.Struct) bool {
	for i := 0; i < r.NumFields(); i++ {
		if testRecordVectorType(p, r.Field(i).Type()) != nil {
			return true
		}
	}
	return false
}

type testRecordVectorEntry struct {
	index int64
	value *ast.CompositeLit
}

type testRecordVectorLiteral struct {
	slice   *types.Slice
	length  int64
	entries []testRecordVectorEntry
}

func pureTestRecordVectorOperand(p *Package, x ast.Expr, budget *int) bool {
	*budget = *budget - 1
	if *budget < 0 {
		return false
	}
	x = ast.Unparen(x)
	if p.Info.Types[x].Value != nil {
		return true
	}
	if id, ok := x.(*ast.Ident); ok {
		return p.Info.Uses[id] == types.Universe.Lookup("nil")
	}
	row, _ := x.(*ast.CompositeLit)
	if row == nil || testPlainScalarSlice(p.Info.TypeOf(row)) == nil {
		return false
	}
	for _, it := range row.Elts {
		if _, keyed := it.(*ast.KeyValueExpr); keyed || !pureTestRecordVectorOperand(p, it, budget) {
			return false // Only existing simple scalar-slice literal grammar.
		}
	}
	return true
}

func matchKeyedTestRecordVector(p *Package, lit *ast.CompositeLit) *testRecordVectorLiteral {
	q := testRecordVectorType(p, p.Info.TypeOf(lit))
	if q == nil {
		return nil
	}
	vector := &testRecordVectorLiteral{slice: q}
	seen := map[int64]bool{}
	var next int64
	hasKey := false
	budget := 16384
	for _, elem := range lit.Elts {
		if kv, ok := elem.(*ast.KeyValueExpr); ok {
			hasKey = true
			k := p.Info.Types[kv.Key].Value
			if k == nil || k.Kind() != constant.Int {
				return nil
			}
			var exact bool
			next, exact = constant.Int64Val(k)
			if !exact {
				return nil
			}
			elem = kv.Value
		}
		if next < 0 || next >= 4096 || seen[next] {
			return nil
		}
		row, _ := ast.Unparen(elem).(*ast.CompositeLit)
		if row == nil || !types.Identical(p.Info.TypeOf(row), q.Elem()) {
			return nil
		}
		for _, it := range row.Elts {
			if kv, ok := it.(*ast.KeyValueExpr); ok {
				it = kv.Value
			}
			if !pureTestRecordVectorOperand(p, it, &budget) {
				return nil
			}
		}
		vector.entries = append(vector.entries, testRecordVectorEntry{next, row})
		seen[next] = true
		next++
		if next > vector.length {
			vector.length = next
		}
	}
	if !hasKey {
		return nil
	}
	return vector
}

func (c *Compiler) collectTestRecordVectors() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || !strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			named := map[*ast.StructType]bool{}
			ast.Inspect(file, func(n ast.Node) bool {
				switch x := n.(type) {
				case *ast.TypeSpec:
					if st, _ := ast.Unparen(x.Type).(*ast.StructType); st != nil {
						named[st] = true
					}
				case *ast.StructType:
					if r, ok := p.Info.TypeOf(x).(*types.Struct); !named[x] && ok && hasTestRecordVectorField(p, r) {
						c.testRecordVectorGraph = true
					}
				case *ast.CompositeLit:
					if v := matchKeyedTestRecordVector(p, x); v != nil {
						if c.keyedTestRecordVectors == nil {
							c.keyedTestRecordVectors = map[*ast.CompositeLit]*testRecordVectorLiteral{}
						}
						c.keyedTestRecordVectors[x] = v
						c.testRecordVectorGraph = true
					}
				}
				return true
			})
		}
	}
}

func (e Emitter) emitKeyedTestRecordVector(lit *ast.CompositeLit) string {
	v := e.c.keyedTestRecordVectors[lit]
	if v == nil || e.testRecordVectorField(v.slice) == nil {
		return ""
	}
	if e.c.stdlibCallAudit != nil {
		e.reject(lit, testRecordVectorFeature+" cannot be combined with stdlib call audit")
	}
	var b strings.Builder
	e.c.usesSlice = true
	fmt.Fprintf(&b, "{ let mut _g_record_vector: Vec<%s> = vec![Default::default(); %d]; ",
		e.valueType(v.slice.Elem(), lit), v.length)
	for _, it := range v.entries {
		fmt.Fprintf(&b, "_g_record_vector[%d] = %s; ", it.index, e.eval(it.value, v.slice.Elem()))
	}
	b.WriteString("crate::go_slice::Slice::literal(_g_record_vector) }")
	return b.String()
}
