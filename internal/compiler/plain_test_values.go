package compiler

import (
	"fmt"
	"go/ast"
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
	if s := e.closedEncoderSnapshotRecord(typ); s != nil {
		return typ, s.fields
	}
	if !ok || typ.TypeParams().Len() != 0 || !e.test && e.sortLocalRecord(t) == nil {
		return nil, nil
	}
	o := typ.Obj()
	if pkg := o.Pkg(); pkg == nil || pkg != e.p.Type || o.Parent() == pkg.Scope() {
		return nil, nil
	}
	if r := testPrintRecord(t); r != nil {
		return typ, r
	}
	if e.test && !e.example && e.genericName == "" {
		if r := e.c.lexicalTestByteRecords[typ]; r != nil {
			return typ, r
		}
		if r := e.c.localIntMatrixInputRecords[typ]; r != nil {
			return typ, r
		}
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
		checked := e.p.Info.Defs[d.Name].Type()
		if d.Assign.IsValid() && e.unitCallableAlias(checked) != nil {
			// The checked callable plan emits the canonical type at its uses.
			continue
		}
		t, r := e.localTestRecord(checked)
		_, direct := d.Type.(*ast.StructType)
		if t == nil || !direct || d.Assign.IsValid() || d.TypeParams != nil {
			e.reject(d, "local test types require a method-free flat scalar struct")
		}
		if e.c.lexicalTestByteRecords[t] != nil || e.c.localIntMatrixInputRecords[t] != nil || e.closedEncoderSnapshotRecord(t) != nil {
			fmt.Fprintf(&out, "#[allow(non_camel_case_types)]\n#[derive(Clone, Debug, Default)]\nstruct %s {\n", localTestRecordName(t))
			for i := 0; i < r.NumFields(); i++ {
				f := r.Field(i)
				fmt.Fprintf(&out, "%s: %s,\n", name(f.Name()), e.valueType(f.Type(), d))
			}
		} else {
			fmt.Fprintf(&out, "#[allow(non_camel_case_types)]\n#[derive(Clone, Debug, Default, Eq, PartialEq)]\nstruct %s {\n", localTestRecordName(t))
			for i := 0; i < r.NumFields(); i++ {
				f := r.Field(i)
				fmt.Fprintf(&out, "%s: %s,\n", name(f.Name()), e.basic(f.Type(), d))
			}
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
		if e.nilLiteral(arg) || goError(t) || goBytes(t) {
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
	e.checkSiblingTrapOrder(n.Args, "separate calls from potentially trapping operands in test diagnostics")
}

func appendTestScalar(out *strings.Builder, t *types.Basic, value string) {
	if t.Info()&types.IsString != 0 {
		fmt.Fprintf(out, "_g_test_line.extend_from_slice((%s).bytes()); ", value)
	} else {
		fmt.Fprintf(out, "{ use std::io::Write as _; write!(&mut _g_test_line, \"{}\", %s).unwrap(); } ", value)
	}
}

func (e Emitter) testPrintln(n *ast.CallExpr, fatal bool) string {
	return e.testFailure(e.plainTestLine(n), fatal, "Go test Fatal")
}

func (e Emitter) plainTestLine(n *ast.CallExpr) string {
	if n.Ellipsis.IsValid() || len(n.Args) == 0 {
		e.reject(n, "test diagnostics require direct printable arguments")
	}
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
		byteList := goBytes(t)
		if scalar == nil && record == nil && !isError && !byteList {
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
		case byteList:
			e.c.noteByteContentsArgument(x)
			e.c.usesByteStringDiagnostics = true
			fmt.Fprintf(&out, "{ use std::io::Write as _; _g_test_line.push(b'['); %s.with_values(|items| { for (i, item) in items.iter().enumerate() { if i != 0 { _g_test_line.push(b' '); } write!(&mut _g_test_line, \"{}\", item).unwrap(); } }); _g_test_line.push(b']'); } ", arg)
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
	return "{ " + pre.String() + out.String() + " _g_test_line }"
}
