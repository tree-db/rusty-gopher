package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// A typed unnamed slice of selected, flat, comparable value records. Named
// slice methods, reference-bearing fields, and dynamic interfaces are not
// part of this test-only reflection path.
func (e Emitter) testFlatRecordSlice(t types.Type) *types.Struct {
	s, ok := t.(*types.Slice)
	if !ok {
		return nil
	}
	n, ok := s.Elem().(*types.Named)
	if !ok || !e.c.checkPlainRecord(n, false) {
		return nil
	}
	rec, ok := n.Underlying().(*types.Struct)
	if !ok {
		return nil
	}
	for i := 0; i < rec.NumFields(); i++ {
		if !genericScalar(rec.Field(i).Type()) {
			return nil
		}
	}
	return rec
}

func (c *Compiler) collectTestAggregateSliceOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			if !strings.HasSuffix(c.fs.File(file.Pos()).Name(), "_test.go") {
				continue
			}
			ast.Inspect(file, func(node ast.Node) bool {
				if c.testAggregateSliceOrder {
					return false
				}
				if stmt, ok := node.(*ast.ExprStmt); ok {
					call, _ := ast.Unparen(stmt.X).(*ast.CallExpr)
					if e.intSlicePrintln(call) {
						c.testAggregateSliceOrder = true
						return false
					}
				}
				call, yes := node.(*ast.CallExpr)
				if !yes || len(call.Args) <= 1 {
					return true
				}
				if f := c.standardImportedFunc(p, call); f != nil &&
					f.Pkg().Path() == "reflect" && f.Name() == "DeepEqual" && len(call.Args) == 2 {
					a, b := p.Info.TypeOf(call.Args[0]), p.Info.TypeOf(call.Args[1])
					c.testAggregateSliceOrder = (exactByteDeepEqualSlice(a) || exactIntSlice(a) || e.testFlatRecordSlice(a) != nil) && types.Identical(a, b)
					return !c.testAggregateSliceOrder
				}
				if !e.typedTestNumericDiagnostic(call) || call.Ellipsis.IsValid() {
					return true
				}
				v := p.Info.Types[call.Args[0]].Value
				if v == nil || v.Kind() != constant.String {
					return true
				}
				format := constant.StringVal(v)
				arg := 1
				for i := 0; i < len(format) && arg < len(call.Args); i++ {
					if format[i] != '%' {
						continue
					}
					d, issue := readFormatDirective(format, i+1, true)
					if issue != "" {
						return true
					}
					bare := d.end == i+1
					i = d.end
					if d.verb == '%' {
						continue
					}
					if bare && d.verb == 'v' && (e.testFlatRecordSlice(p.Info.TypeOf(call.Args[arg])) != nil || exactIntSlice(p.Info.TypeOf(call.Args[arg]))) {
						c.testAggregateSliceOrder = true
						return false
					}
					arg++
				}
				return true
			})
			if c.testAggregateSliceOrder {
				return
			}
		}
	}
}

// The failure diagnostic has no fmt method dispatch. Keep the default Go
// sequence delimiters and format only actual builtin fields by value.
func (e Emitter) testFlatRecordSliceDiagnostic(typ types.Type, y string) string {
	r := e.testFlatRecordSlice(typ)
	if r == nil || !e.test || e.example || len(e.testHandles) == 0 {
		return ""
	}
	elem := typ.(*types.Slice).Elem()
	if types.NewMethodSet(elem).Len() != 0 || types.NewMethodSet(types.NewPointer(elem)).Len() != 0 {
		return ""
	}
	var b strings.Builder
	fmt.Fprintf(&b, "_g_error_line.push(b'['); %s.with_values(|_rows| { for (_i, _row) in _rows.iter().enumerate() { if _i != 0 { _g_error_line.push(b' '); } _g_error_line.push(b'{'); ", y)
	for i := 0; i < r.NumFields(); i++ {
		if i > 0 {
			b.WriteString("_g_error_line.push(b' '); ")
		}
		field := r.Field(i)
		ref := "_row." + name(field.Name())
		switch field.Type().(*types.Basic).Kind() {
		case types.String:
			fmt.Fprintf(&b, "_g_error_line.extend_from_slice(%s.bytes()); ", ref)
		case types.Float64:
			e.c.usesShortFloatDiag = true
			fmt.Fprintf(&b, "crate::go_string::append_test_short_f64(&mut _g_error_line, %s); ", ref)
		default:
			fmt.Fprintf(&b, "_g_error_line.extend_from_slice(%s.to_string().as_bytes()); ", ref)
		}
	}
	b.WriteString("_g_error_line.push(b'}'); } }); _g_error_line.push(b']'); ")
	return b.String()
}

const flatRecordTestSliceRuntime = `
#[cfg(test)]
impl<T: Clone + Default + PartialEq> Slice<T> {
    pub(crate) fn go_deep_equal_flat(&self, other: &Self) -> bool {
        if self.len != other.len {
            return false;
        }
        match (&self.store, &other.store) {
            (None, None) => true,
            (Some(a), Some(b)) => {
                // Go's reflect.DeepEqual skips comparisons for two slices
                // starting at the same element. This matters for NaNs.
                if self.off == other.off && Rc::ptr_eq(a, b) {
                    return true;
                }
                self.with_values(|l| other.with_values(|r| l == r))
            }
            _ => false,
        }
    }
}
`
