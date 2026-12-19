package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

func isIntStdoutPointer(t types.Type) bool {
	if t == nil {
		return false
	}
	p, ok := types.Unalias(t).(*types.Pointer)
	return ok && types.Unalias(p.Elem()) == types.Typ[types.Int]
}

const scalarPointerStdoutFeature = "native local int pointer stdout"

func (c *Compiler) collectScalarPointerStdout() {
	if !c.standardFmtErrors {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] {
			continue
		}
		for _, f := range p.Files {
			physical := c.fs.File(f.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Recv != nil || fn.Type.TypeParams != nil || fn.Name.Name == "init" {
					continue
				}
				ast.Inspect(fn.Body, func(node ast.Node) bool {
					if _, nested := node.(*ast.FuncLit); nested {
						return false
					}
					stmt, ok := node.(*ast.ExprStmt)
					if !ok {
						return true
					}
					n, ok := ast.Unparen(stmt.X).(*ast.CallExpr)
					if !ok || n.Ellipsis.IsValid() || !plainPrintlnIdentity(c.standardImportedFunc(p, n)) {
						return true
					}
					for _, arg := range n.Args {
						if isIntStdoutPointer(p.Info.TypeOf(arg)) {
							if c.scalarPointerPrintSites == nil {
								c.scalarPointerPrintSites = make(map[*ast.CallExpr]bool)
							}
							c.scalarPointerPrintSites[n] = true
							break
						}
					}
					return true
				})
			}
		}
	}
}

// Only direct stock stdout, ordinary scalar slots, and nontrapping
// operands. Never read the pointee or substitute an ID for its address.
func (e Emitter) emitScalarPointerStdout(st *ast.ExprStmt) string {
	n, ok := ast.Unparen(st.X).(*ast.CallExpr)
	if !ok || n.Ellipsis.IsValid() || !e.production() || e.genericName != "" || e.example ||
		!plainPrintlnIdentity(e.c.standardImportedFunc(e.p, n)) {
		return ""
	}
	if !e.c.scalarPointerPrintSites[n] {
		return ""
	}
	for _, arg := range n.Args {
		x := ast.Unparen(arg)
		if isIntStdoutPointer(e.p.Info.TypeOf(arg)) {
			if u, ok := x.(*ast.UnaryExpr); ok && u.Op == token.AND && e.slotVar(u.X) != nil {
				continue
			}
			if id, ok := x.(*ast.Ident); ok {
				if v, ok := e.p.Info.Uses[id].(*types.Var); ok && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope() {
					continue
				}
			}
		} else if t := types.Default(e.p.Info.TypeOf(arg)); t != nil &&
			(types.Identical(t, types.Typ[types.String]) || types.Identical(t, types.Typ[types.Int]) || types.Identical(t, types.Typ[types.Bool])) {
			if e.p.Info.Types[arg].Value != nil {
				continue
			}
			if id, ok := x.(*ast.Ident); ok {
				if v, ok := e.p.Info.Uses[id].(*types.Var); ok && v.Pkg() == e.p.Type && v.Parent() != e.p.Type.Scope() {
					continue
				}
			}
		}
		e.reject(arg, "scalar pointer stdout requires immutable operand evaluation over ordinary local slots or constants")
	}
	e.c.usesPtr = true
	e.c.usesScalarPointerStdout = true
	var out strings.Builder
	out.WriteString("{ ")
	for i, arg := range n.Args {
		fmt.Fprintf(&out, "let _g_ptr_stdout_%d = %s; ", i, e.eval(arg, types.Default(e.p.Info.TypeOf(arg))))
	}
	out.WriteString("let mut _g_ptr_line = Vec::<u8>::new(); ")
	for i, arg := range n.Args {
		if i != 0 {
			out.WriteString("_g_ptr_line.push(b' '); ")
		}
		x := fmt.Sprintf("_g_ptr_stdout_%d", i)
		t := types.Default(e.p.Info.TypeOf(arg))
		if isIntStdoutPointer(t) {
			fmt.Fprintf(&out, "%s.append_stdout_address(&mut _g_ptr_line); ", x)
		} else if types.Identical(t, types.Typ[types.String]) {
			fmt.Fprintf(&out, "_g_ptr_line.extend_from_slice(%s.bytes()); ", x)
		} else {
			fmt.Fprintf(&out, "_g_ptr_line.extend_from_slice(%s.to_string().as_bytes()); ", x)
		}
	}
	out.WriteString("_g_ptr_line.push(b'\\n'); use std::io::Write as _; let _ = std::io::stdout().lock().write_all(&_g_ptr_line); }\n")
	return out.String()
}

const scalarPointerStdoutRuntime = `
impl Ptr<i64> {
    pub(crate) fn append_stdout_address(&self, out: &mut Vec<u8>) {
        if let Some(slot) = self.0.as_ref() {
            use std::io::Write as _;
            let _ = write!(out, "{:p}", slot.as_ptr());
        } else {
            out.extend_from_slice(b"<nil>");
        }
    }
}
`
