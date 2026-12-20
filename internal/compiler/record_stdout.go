package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

const recordStdoutFeature = "native flat record stdout"

type recordStdoutShape struct {
	row     *types.Struct
	pointer bool
}

func recordStdoutScalar(t types.Type) bool {
	if t == nil {
		return false
	}
	b, ok := types.Unalias(t).(*types.Basic)
	return ok && b.Kind() != types.Uintptr && b.Info()&(types.IsInteger|types.IsBoolean|types.IsString) != 0
}

// Only types expressed by the ordinary scalar record and named-record
// pointer ABIs. Format, String, Error and promoted dispatch are not modeled.
func recordStdoutType(p *Package, t types.Type) recordStdoutShape {
	// Other formatting adapters still consume the scalar-only proof.
	return recordStdoutTypeWith(p, t, false, false)
}

func (c *Compiler) recordStdoutType(p *Package, t types.Type) recordStdoutShape {
	row := t
	if ptr, ok := t.(*types.Pointer); ok {
		row = ptr.Elem()
	}
	return recordStdoutTypeWith(p, t, c.jsonV2CertifiedRecord(row), true)
}

func recordStdoutTypeWith(p *Package, t types.Type, tagged, slices bool) recordStdoutShape {
	if t == nil {
		return recordStdoutShape{}
	}
	pointer := false
	if ptr, ok := t.(*types.Pointer); ok {
		pointer = true
		t = ptr.Elem()
	}
	// JSON tags do not affect default fmt formatting. Admit tagged rows
	// only when an independent JSON codec proof already allows the row.
	// Existing pointer lowering requires a direct named package record.
	if n, ok := t.(*types.Named); ok {
		obj := n.Obj()
		if obj.Pkg() != p.Type || obj.Parent() != p.Type.Scope() ||
			n.TypeParams().Len() != 0 || n.TypeArgs().Len() != 0 ||
			types.NewMethodSet(n).Len() != 0 || types.NewMethodSet(types.NewPointer(n)).Len() != 0 {
			return recordStdoutShape{}
		}
		t = n.Underlying()
	} else if pointer {
		return recordStdoutShape{}
	}
	row, ok := t.(*types.Struct)
	if !ok {
		return recordStdoutShape{}
	}
	for i := 0; i < row.NumFields(); i++ {
		f := row.Field(i)
		if f.Name() == "_" || f.Embedded() || (row.Tag(i) != "" && !tagged) ||
			(!recordStdoutScalar(f.Type()) && (!slices || plainSlicePrintElem(f.Type()) == types.Invalid)) {
			return recordStdoutShape{}
		}
	}
	return recordStdoutShape{row, pointer}
}

func (c *Compiler) recordPrintlnArgs(p *Package, n *ast.CallExpr) bool {
	hasRecord := false
	for _, a := range n.Args {
		t := p.Info.TypeOf(a)
		if c.recordStdoutType(p, t).row != nil {
			hasRecord = true
		} else if !recordStdoutScalar(t) {
			return false
		}
	}
	return hasRecord
}

func (c *Compiler) collectRecordPrints() {
	if !c.standardFmtErrors || c.pkgs["fmt"] != nil {
		return
	}
	c.recordPrints = map[*ast.CallExpr]*plainSlicePrintScope{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] {
			continue
		}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" {
					continue
				}
				scope := &plainSlicePrintScope{fn: fn}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					if _, nested := node.(*ast.FuncLit); nested {
						return false
					}
					if stmt, ok := node.(*ast.ExprStmt); ok {
						if n, ok := ast.Unparen(stmt.X).(*ast.CallExpr); ok && !n.Ellipsis.IsValid() &&
							plainPrintlnIdentity(c.standardImportedFunc(p, n)) && c.recordPrintlnArgs(p, n) {
							c.recordPrints[n] = scope
						}
					}
					return true
				})
			}
		}
	}
}

func recordStdoutRow(b *strings.Builder, st *types.Struct) {
	emitRecordStdoutRow(b, st)
}

func (e Emitter) recordStdoutRow(b *strings.Builder, st *types.Struct) {
	if emitRecordStdoutRow(b, st) {
		e.c.usesSlice, e.c.usesPlainSlicePrint = true, true
	}
}

func emitRecordStdoutRow(b *strings.Builder, st *types.Struct) bool {
	usesSlices := false
	b.WriteString("_g_record_out.push(b'{'); ")
	for i := 0; i < st.NumFields(); i++ {
		if i != 0 {
			b.WriteString("_g_record_out.push(b' '); ")
		}
		f := st.Field(i)
		field := "_g_record." + name(f.Name())
		switch plainSlicePrintElem(f.Type()) {
		case types.Int:
			usesSlices = true
			fmt.Fprintf(b, "crate::go_slice::append_print_ints(&mut _g_record_out, &%s); ", field)
		case types.String:
			usesSlices = true
			fmt.Fprintf(b, "crate::go_slice::append_print_strings(&mut _g_record_out, &%s); ", field)
		default:
			if goStr(f.Type()) {
				fmt.Fprintf(b, "_g_record_out.extend_from_slice(%s.bytes()); ", field)
			} else {
				fmt.Fprintf(b, "_g_record_out.extend_from_slice(%s.to_string().as_bytes()); ", field)
			}
		}
	}
	b.WriteString("_g_record_out.push(b'}'); ")
	return usesSlices
}

func (e Emitter) emitRecordPrintln(s *ast.ExprStmt) string {
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || !e.production() || e.example || e.genericName != "" {
		return ""
	}
	scope := e.c.recordPrints[n]
	if scope == nil {
		return ""
	}
	e.checkSiblingTrapOrder(n.Args, recordStdoutFeature+" mixes calls with potentially trapping operands")
	if len(n.Args) > 1 {
		for _, a := range n.Args {
			if arrayPrintEvaluatesCall(e.p, a) {
				scope.prepare(e)
				for _, sibling := range n.Args {
					if !scope.stable(e, sibling) && !scope.directCall(e, sibling) {
						e.reject(sibling, recordStdoutFeature+" with sibling calls requires stable locals or direct calls over them")
					}
				}
				break
			}
		}
	}
	// Snapshot each value first, but copy only the pointer header for a
	// pointer operand. The pointee remains live until rendering after all
	// argument effects have run, exactly as it does after Go boxing.
	var out strings.Builder
	out.WriteString("{ ")
	for i, a := range n.Args {
		t := types.Default(e.p.Info.TypeOf(a))
		fmt.Fprintf(&out, "let _g_record_arg%d = %s; ", i, e.eval(a, t))
	}
	out.WriteString("let mut _g_record_out = Vec::<u8>::new(); ")
	for i, a := range n.Args {
		if i != 0 {
			out.WriteString("_g_record_out.push(b' '); ")
		}
		t := e.p.Info.TypeOf(a)
		arg := fmt.Sprintf("_g_record_arg%d", i)
		shape := e.c.recordStdoutType(e.p, t)
		switch {
		case shape.pointer:
			fmt.Fprintf(&out, "if %s.is_nil() { _g_record_out.extend_from_slice(b\"<nil>\"); } else { _g_record_out.push(b'&'); %s.with(|_g_record| { ", arg, arg)
			e.recordStdoutRow(&out, shape.row)
			out.WriteString("}); } ")
		case shape.row != nil:
			fmt.Fprintf(&out, "{ let _g_record = &%s; ", arg)
			e.recordStdoutRow(&out, shape.row)
			out.WriteString("} ")
		case goStr(t):
			fmt.Fprintf(&out, "_g_record_out.extend_from_slice(%s.bytes()); ", arg)
		default:
			fmt.Fprintf(&out, "_g_record_out.extend_from_slice(%s.to_string().as_bytes()); ", arg)
		}
	}
	out.WriteString("_g_record_out.push(b'\\n'); use std::io::Write as _; let _ = std::io::stdout().lock().write_all(&_g_record_out); }\n")
	return out.String()
}
