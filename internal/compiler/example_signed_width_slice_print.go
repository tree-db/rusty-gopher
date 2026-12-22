package compiler

import (
	"go/ast"
	"go/types"
)

// Retain the existing []int and []byte paths. Defined slices or elements can
// dispatch Go fmt methods and must not take this builtin decimal renderer.
func exampleSignedWidthSlice(t types.Type) *types.Slice {
	seq, _ := types.Unalias(t).(*types.Slice)
	if seq == nil {
		return nil
	}
	for _, k := range []types.BasicKind{types.Int8, types.Int16, types.Int32, types.Int64} {
		if types.Identical(seq.Elem(), types.Typ[k]) {
			return seq
		}
	}
	return nil
}

func (c *Compiler) exampleSignedWidthSliceSite(p *Package, s *ast.ExprStmt) (*ast.CallExpr, *types.Slice) {
	if !c.stdoutExampleSelection || p.ForTest == "" || c.pkgs["fmt"] != nil || p.rebuiltFmt != nil {
		return nil, nil
	}
	n, _ := ast.Unparen(s.X).(*ast.CallExpr)
	if n == nil || len(n.Args) != 1 || n.Ellipsis.IsValid() || !plainPrintlnIdentity(c.standardImportedFunc(p, n)) {
		return nil, nil
	}
	id, _ := ast.Unparen(n.Args[0]).(*ast.Ident)
	if id == nil {
		return nil, nil
	}
	v, _ := p.Info.ObjectOf(id).(*types.Var)
	if v == nil || v.Pkg() != p.Type || v.Parent() == nil || v.Parent() == p.Type.Scope() {
		return nil, nil
	}
	seq := exampleSignedWidthSlice(v.Type())
	if seq == nil {
		return nil, nil
	}

	// A retained stdout Example is an uncallable harness entry. Require
	// statement identity in that entry itself, not an ordinary helper or
	// nested callback. No result pair, sibling arguments or Go fmt dispatch.
	for _, file := range p.Files {
		if s.Pos() < file.Pos() || s.End() > file.End() {
			continue
		}
		for _, d := range file.Decls {
			f, ok := d.(*ast.FuncDecl)
			if !ok || f.Recv != nil || f.Body == nil || s.Pos() < f.Body.Pos() || s.End() > f.Body.End() {
				continue
			}
			fn, _ := p.Info.Defs[f.Name].(*types.Func)
			if _, ok := c.testExamples[fn]; fn == nil || !ok {
				return nil, nil
			}
			for _, stmt := range f.Body.List {
				if stmt == s {
					return n, seq
				}
			}
			return nil, nil
		}
		return nil, nil
	}
	return nil, nil
}

func (e Emitter) exampleSignedWidthSlicePrintln(s *ast.ExprStmt) string {
	if !e.test || !e.example || e.genericName != "" || e.c.stdlibCallAudit != nil {
		return ""
	}
	n, seq := e.c.exampleSignedWidthSliceSite(e.p, s)
	if n == nil {
		return ""
	}
	e.c.usesSlice, e.c.usesExampleSignedWidthSlice = true, true
	return "crate::go_string::line(&[crate::go_example::render_signed_width_slice(&(" + e.eval(n.Args[0], seq) + "))]);\n"
}

const exampleSignedWidthSliceRuntime = `
pub(crate) fn render_signed_width_slice<T: Clone + Default + std::fmt::Display>(values: &crate::go_slice::Slice<T>) -> Str {
    use std::fmt::Write as _;
    values.with_values(|items| {
        let mut out = String::from("[");
        for (i, value) in items.iter().enumerate() {
            if i != 0 { out.push(' '); }
            write!(&mut out, "{}", value).unwrap();
        }
        out.push(']');
        Str::new(out.as_bytes())
    })
}
`
