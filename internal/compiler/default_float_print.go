package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

// Only ordinary direct fmt.Println statements with ignored results
// admit native default float formatting. Named scalars, interface dispatch,
// spreads, and other operand categories are left on existing paths.
func (e Emitter) defaultFloatPrintSite(n *ast.CallExpr) bool {
	if e.c.pkgs["fmt"] != nil || n.Ellipsis.IsValid() || len(n.Args) == 0 {
		return false
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Println" || f.Pkg().Scope().Lookup(f.Name()) != f {
		return false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 2 ||
		!types.Identical(sig.Params().At(0).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) || !goError(sig.Results().At(1).Type()) {
		return false
	}
	hasFloat := false
	for _, a := range n.Args {
		b, ok := types.Unalias(e.p.Info.TypeOf(a)).(*types.Basic)
		if !ok || b.Kind() == types.Uintptr || b.Info()&(types.IsInteger|types.IsBoolean|types.IsString|types.IsFloat) == 0 {
			return false
		}
		hasFloat = hasFloat || b.Info()&types.IsFloat != 0
	}
	return hasFloat
}

func (c *Compiler) collectDefaultFloatPrints() {
	c.defaultFloatPrintSites = make(map[*ast.CallExpr]bool)
	for _, path := range c.keys() {
		p := c.pkgs[path]
		if p.ForTest != "" || c.testOnly[p.ImportPath] {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			physical := c.fs.File(f.Pos())
			// Same-package tests can share p.ForTest and package metadata
			// with regular source; only physical production leaves count.
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Name.Name == "init" {
					continue
				}
				obj, ok := p.Info.Defs[fn.Name].(*types.Func)
				if !ok {
					continue
				}
				sig := obj.Type().(*types.Signature)
				if sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, literal := n.(*ast.FuncLit); literal {
						return false
					}
					if stmt, ok := n.(*ast.ExprStmt); ok {
						if call, ok := ast.Unparen(stmt.X).(*ast.CallExpr); ok && e.defaultFloatPrintSite(call) {
							c.defaultFloatPrintSites[call] = true
						}
					}
					return true
				})
			}
		}
	}
}

func (e Emitter) emitDefaultFloatPrint(s *ast.ExprStmt) string {
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || !e.production() || e.genericName != "" {
		return ""
	}
	if !e.c.defaultFloatPrintSites[n] {
		return ""
	}
	e.checkSiblingTrapOrder(n.Args, "native default floating stdout formatting mixes calls with potentially trapping operands")
	e.checkNamedPanicOperands(n.Args, "native default floating stdout formatting mixes calls with potentially trapping operands")
	e.markFloat()
	e.c.usesGoShortestFloat = true

	var code strings.Builder
	code.WriteString("{ use std::io::Write as _; ")
	t := make([]*types.Basic, len(n.Args))
	for i, a := range n.Args {
		t[i] = types.Default(types.Unalias(e.p.Info.TypeOf(a))).(*types.Basic)
		fmt.Fprintf(&code, "let _g_stdout_arg%d = %s; ", i, e.eval(a, t[i]))
	}
	// All operands have executed before stdout is acquired or written.
	code.WriteString("let mut _g_stdout_bytes = Vec::<u8>::new(); ")
	for i, b := range t {
		isString := b.Info()&types.IsString != 0
		if i != 0 {
			code.WriteString("_g_stdout_bytes.push(b' '); ")
		}
		switch {
		case isString:
			fmt.Fprintf(&code, "_g_stdout_bytes.extend_from_slice(_g_stdout_arg%d.bytes()); ", i)
		case b.Kind() == types.Float32:
			e.c.usesFloat32, e.c.usesDefaultFloatPrint32 = true, true
			fmt.Fprintf(&code, "crate::go_string::append_go_shortest_f32(&mut _g_stdout_bytes, _g_stdout_arg%d); ", i)
		case b.Kind() == types.Float64:
			e.c.usesDefaultFloatPrint64 = true
			fmt.Fprintf(&code, "crate::go_string::append_go_shortest_f64(&mut _g_stdout_bytes, _g_stdout_arg%d); ", i)
		default:
			fmt.Fprintf(&code, "write!(&mut _g_stdout_bytes, \"{}\", _g_stdout_arg%d).unwrap(); ", i)
		}
	}
	code.WriteString("_g_stdout_bytes.push(b'\\n'); ")
	code.WriteString("crate::go_string::write_default_float_stdout(&_g_stdout_bytes); };\n")
	return code.String()
}

const defaultFloatPrintRuntime = `
pub(crate) fn write_default_float_stdout(bytes: &[u8]) {
    let mut out = std::io::stdout().lock();
    let _ = std::io::Write::write_all(&mut out, bytes);
}
`
