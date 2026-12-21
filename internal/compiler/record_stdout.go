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

// The advanced formatter still models only flat scalar records; it must
// not inherit the native JSON additions made specifically to Println.
func recordStdoutType(p *Package, t types.Type) recordStdoutShape {
	return recordStdoutTypeWithJSONDecode(p, t, nil)
}

func (c *Compiler) recordStdoutType(p *Package, t types.Type) recordStdoutShape {
	return recordStdoutTypeWithJSONDecode(p, t, c.jsonV2DecodeCertifiedRecord)
}

// Only ordinary scalar records and named-record pointers, plus explicitly
// certified decoded record values when a caller opts in. Format, String,
// Error and promoted dispatch are not modeled.
func recordStdoutTypeWithJSONDecode(p *Package, t types.Type, certified func(*types.Named) bool) recordStdoutShape {
	if t == nil {
		return recordStdoutShape{}
	}
	pointer := false
	decoded := false
	if ptr, ok := t.(*types.Pointer); ok {
		pointer = true
		t = ptr.Elem()
	}
	// Existing pointer lowering requires a direct named package record.
	if n, ok := t.(*types.Named); ok {
		obj := n.Obj()
		if obj.Pkg() != p.Type || obj.Parent() != p.Type.Scope() ||
			n.TypeParams().Len() != 0 || n.TypeArgs().Len() != 0 ||
			types.NewMethodSet(n).Len() != 0 || types.NewMethodSet(types.NewPointer(n)).Len() != 0 {
			return recordStdoutShape{}
		}
		decoded = !pointer && certified != nil && certified(n)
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
		if f.Name() == "_" || f.Embedded() || (!decoded && row.Tag(i) != "") ||
			(!recordStdoutScalar(f.Type()) && !(decoded && jsonV2DecodeStringSlice(f.Type()))) {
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
	b.WriteString("_g_record_out.push(b'{'); ")
	for i := 0; i < st.NumFields(); i++ {
		if i != 0 {
			b.WriteString("_g_record_out.push(b' '); ")
		}
		f := st.Field(i)
		field := "_g_record." + name(f.Name())
		if goStr(f.Type()) {
			fmt.Fprintf(b, "_g_record_out.extend_from_slice(%s.bytes()); ", field)
		} else if jsonV2DecodeStringSlice(f.Type()) {
			b.WriteString("_g_record_out.push(b'['); ")
			fmt.Fprintf(b, "%s.with_values(|_g_strings| { for (i, text) in _g_strings.iter().enumerate() { ", field)
			b.WriteString("if i != 0 { _g_record_out.push(b' '); } _g_record_out.extend_from_slice(text.bytes()); } }); _g_record_out.push(b']'); ")
		} else {
			fmt.Fprintf(b, "_g_record_out.extend_from_slice(%s.to_string().as_bytes()); ", field)
		}
	}
	b.WriteString("_g_record_out.push(b'}'); ")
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
			recordStdoutRow(&out, shape.row)
			out.WriteString("}); } ")
		case shape.row != nil:
			fmt.Fprintf(&out, "{ let _g_record = &%s; ", arg)
			recordStdoutRow(&out, shape.row)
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
