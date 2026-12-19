package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

const variadicIntStdoutFeature = "native int-slice Print"

// fmt.Print's results are only unobservable at direct expression statements.
// A proved int-slice pair or a closed ordinary scalar pack uses the same
// graph guards. Defined types, ellipsis and interface boxes stay outside.
func (e Emitter) variadicIntStdoutSite(n *ast.CallExpr) bool {
	if n.Ellipsis.IsValid() || e.c.pkgs["fmt"] != nil {
		return false
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Print" || f.Pkg().Scope().Lookup("Print") != f {
		return false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 2 ||
		!types.Identical(sig.Params().At(0).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) || !goError(sig.Results().At(1).Type()) {
		return false
	}
	return e.scalarStdoutPrintArgs(n) ||
		len(n.Args) == 2 && plainSlicePrintElem(e.p.Info.TypeOf(n.Args[0])) == types.Int &&
			types.Identical(types.Default(e.p.Info.TypeOf(n.Args[1])), types.Typ[types.String])
}

func (c *Compiler) collectVariadicIntStdout() {
	if !c.standardFmtErrors || c.pkgs["fmt"] != nil {
		return
	}
	c.variadicIntStdout = map[*ast.CallExpr]*plainSlicePrintScope{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.ForTest != "" || c.testOnly[p.ImportPath] {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, d := range file.Decls {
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
				scope := &plainSlicePrintScope{fn: fn}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, nested := n.(*ast.FuncLit); nested {
						return false
					}
					if stmt, ok := n.(*ast.ExprStmt); ok {
						if call, ok := ast.Unparen(stmt.X).(*ast.CallExpr); ok && e.variadicIntStdoutSite(call) {
							c.variadicIntStdout[call] = scope
						}
					}
					return true
				})
			}
		}
	}
}

func (e Emitter) emitVariadicIntStdout(s *ast.ExprStmt) string {
	n, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok || !e.production() || e.example || e.genericName != "" || e.c.variadicIntStdout[n] == nil {
		return ""
	}
	if e.scalarStdoutPrintArgs(n) {
		return e.emitScalarStdoutPrint(n, e.c.variadicIntStdout[n])
	}
	e.checkSiblingTrapOrder(n.Args, variadicIntStdoutFeature+" mixes calls with potentially trapping operands")
	if arrayPrintEvaluatesCall(e.p, n.Args[0]) || arrayPrintEvaluatesCall(e.p, n.Args[1]) {
		scope := e.c.variadicIntStdout[n]
		scope.prepare(e)
		for _, operand := range n.Args {
			if !scope.stable(e, operand) && !scope.directCall(e, operand) {
				e.reject(operand, variadicIntStdoutFeature+" with sibling calls requires stable local operands or direct calls over them")
			}
		}
	}

	// Materialize both operands before reading any backing elements. A
	// sibling call can change the shared backing without rebinding the
	// local header; Go's Print formats those changed elements.
	e.c.usesSlice, e.c.usesPlainSlicePrint, e.c.usesVariadicIntStdout = true, true, true
	return "{ let _g_print_ints = " + e.eval(n.Args[0], types.NewSlice(types.Typ[types.Int])) +
		"; let _g_print_suffix = " + e.eval(n.Args[1], types.Typ[types.String]) +
		"; let mut _g_stdout = Vec::<u8>::new(); " +
		"crate::go_slice::append_print_ints(&mut _g_stdout, &_g_print_ints); " +
		"_g_stdout.extend_from_slice(_g_print_suffix.bytes()); " +
		"crate::go_slice::flush_variadic_int_stdout(&_g_stdout); };\n"
}

const variadicIntStdoutRuntime = `
pub(crate) fn flush_variadic_int_stdout(bytes: &[u8]) {
    use std::io::Write as _;
    let mut out = std::io::stdout().lock();
    let _ = out.write_all(bytes);
    // Unlike Println there is no automatic line-boundary flush. Do not
    // hold these bytes until a later newline, panic or process exit.
    let _ = out.flush();
}
`
