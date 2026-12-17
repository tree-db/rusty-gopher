package main

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

func testPrintScalar(t types.Type) *types.Basic {
	b, _ := types.Unalias(t).(*types.Basic)
	if b == nil || b.Kind() == types.Uintptr ||
		b.Info()&(types.IsInteger|types.IsBoolean|types.IsString) == 0 {
		return nil
	}
	return b
}

// Default fmt rendering for a method-free flat record is {value value ...},
// not Rust Debug. Refuse methods, nesting, tags, and embeddings rather than
// guessing about formatting or representation.
func testPrintRecord(t types.Type) *types.Struct {
	r, ok := t.Underlying().(*types.Struct)
	if !ok || types.NewMethodSet(t).Len() != 0 {
		return nil
	}
	for i := 0; i < r.NumFields(); i++ {
		f := r.Field(i)
		if f.Embedded() || f.Name() == "_" || r.Tag(i) != "" || testPrintScalar(f.Type()) == nil {
			return nil
		}
	}
	return r
}

func (e Emitter) localTestRecord(t types.Type) (*types.Named, *types.Struct) {
	typ, ok := t.(*types.Named)
	if !e.test || !ok || typ.TypeParams().Len() != 0 {
		return nil, nil
	}
	o := typ.Obj()
	if pkg := o.Pkg(); pkg == nil || pkg != e.p.Type || o.Parent() == pkg.Scope() {
		return nil, nil
	}
	if r := testPrintRecord(t); r != nil {
		return typ, r
	}
	return nil, nil
}

func localTestRecordName(t *types.Named) string {
	// Rust item scope starts at the block, Go scope after the declaration.
	// Include the physical token position to preserve shadowed identities.
	return fmt.Sprintf("_g_test_record_%d", t.Obj().Pos())
}

func (e Emitter) localTestRecords(g *ast.GenDecl) string {
	var out strings.Builder
	for _, raw := range g.Specs {
		d := raw.(*ast.TypeSpec)
		t, r := e.localTestRecord(e.p.Info.Defs[d.Name].Type())
		_, direct := d.Type.(*ast.StructType)
		if t == nil || !direct || d.Assign.IsValid() || d.TypeParams != nil {
			e.reject(d, "local test types require a method-free flat scalar struct")
		}
		fmt.Fprintf(&out, "#[allow(non_camel_case_types)]\n#[derive(Clone, Debug, Default, Eq, PartialEq)]\nstruct %s {\n", localTestRecordName(t))
		for i := 0; i < r.NumFields(); i++ {
			f := r.Field(i)
			fmt.Fprintf(&out, "%s: %s,\n", name(f.Name()), e.basic(f.Type(), d))
		}
		out.WriteString("}\n")
	}
	return out.String()
}

func (e Emitter) explicitNilError(x ast.Expr) bool {
	call, ok := ast.Unparen(x).(*ast.CallExpr)
	return ok && len(call.Args) == 1 && goError(e.p.Info.TypeOf(call)) &&
		e.p.Info.Types[call.Fun].IsType() && e.nilLiteral(call.Args[0])
}

func (e Emitter) extendedPlainTestArgs(n *ast.CallExpr) bool {
	for _, arg := range n.Args {
		t := e.p.Info.TypeOf(arg)
		if e.nilLiteral(arg) || goError(t) {
			return true
		}
		if _, ok := t.Underlying().(*types.Struct); ok {
			return true
		}
	}
	return false
}

// Go orders calls lexically without necessarily evaluating other operands
// first. E.g. a second argument's call can precede a first argument's
// division-by-zero trap. Do not make Rust's stricter order observable here.
func (e Emitter) checkTestPrintOrder(n *ast.CallExpr) {
	call, trap := false, false
	for _, arg := range n.Args {
		ast.Inspect(arg, func(n ast.Node) bool {
			switch x := n.(type) {
			case *ast.FuncLit:
				return false
			case *ast.CallExpr:
				if !e.p.Info.Types[x.Fun].IsType() {
					id, _ := ast.Unparen(x.Fun).(*ast.Ident)
					b, _ := e.p.Info.Uses[id].(*types.Builtin)
					if b == nil || b.Name() != "len" && b.Name() != "cap" {
						call = true
					}
				}
			case *ast.IndexExpr, *ast.SliceExpr, *ast.StarExpr, *ast.TypeAssertExpr:
				trap = true
			case *ast.SelectorExpr:
				if s := e.p.Info.Selections[x]; s != nil && s.Kind() == types.FieldVal && s.Indirect() {
					trap = true
				}
			case *ast.BinaryExpr:
				if x.Op == token.QUO || x.Op == token.REM {
					trap = true
				}
			}
			return true
		})
	}
	if call && trap {
		e.reject(n, "separate calls from potentially trapping operands in test diagnostics")
	}
}

func appendTestScalar(out *strings.Builder, t *types.Basic, value string) {
	if t.Info()&types.IsString != 0 {
		fmt.Fprintf(out, "_g_test_line.extend_from_slice((%s).bytes()); ", value)
	} else {
		fmt.Fprintf(out, "{ use std::io::Write as _; write!(&mut _g_test_line, \"{}\", %s).unwrap(); } ", value)
	}
}

func (e Emitter) testPrintln(n *ast.CallExpr, fatal bool) string {
	if n.Ellipsis.IsValid() || len(n.Args) == 0 {
		e.reject(n, "test diagnostics require direct printable arguments")
	}
	e.checkTestPrintOrder(n)
	var pre, out strings.Builder
	out.WriteString("let mut _g_test_line = Vec::<u8>::new(); ")
	for i, x := range n.Args {
		if i != 0 {
			out.WriteString("_g_test_line.push(b' '); ")
		}
		if e.nilLiteral(x) || e.explicitNilError(x) {
			out.WriteString("_g_test_line.extend_from_slice(b\"<nil>\"); ")
			continue
		}
		t := e.p.Info.TypeOf(x)
		scalar, record, isError := testPrintScalar(t), testPrintRecord(t), goError(t)
		if scalar == nil && record == nil && !isError {
			e.reject(x, "test diagnostics require supported errors, nil, exact builtin scalars, or method-free flat records")
		}
		arg := fmt.Sprintf("_g_test_arg_%d", i)
		// Save every argument first. Format a Go value only after all
		// argument evaluations have completed.
		fmt.Fprintf(&pre, "let %s = %s; ", arg, e.eval(x, nil))
		switch {
		case isError:
			fmt.Fprintf(&out, "match &%s { Some(err) => _g_test_line.extend_from_slice(%s), None => _g_test_line.extend_from_slice(b\"<nil>\") }; ", arg, e.errorByteView("err"))
		case scalar != nil:
			appendTestScalar(&out, scalar, arg)
		default:
			out.WriteString("_g_test_line.push(b'{'); ")
			for j := 0; j < record.NumFields(); j++ {
				if j != 0 {
					out.WriteString("_g_test_line.push(b' '); ")
				}
				f := record.Field(j)
				appendTestScalar(&out, testPrintScalar(f.Type()), arg+"."+name(f.Name()))
			}
			out.WriteString("_g_test_line.push(b'}'); ")
		}
	}
	return e.testFailure("{ "+pre.String()+out.String()+" _g_test_line }", fatal, "Go test Fatal")
}
