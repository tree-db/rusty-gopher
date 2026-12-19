package compiler

import (
	"go/ast"
	"go/types"
)

func exactIntSlice(t types.Type) bool {
	s, ok := types.Unalias(t).(*types.Slice)
	return ok && types.Identical(s.Elem(), types.Typ[types.Int])
}

// Generic specialization replaces the visible types for its body. It
// cannot introduce one of these test-only admissions after the original
// typed-AST graph has already been checked.
func (e Emitter) requireConcreteIntSliceTest(n ast.Node) {
	if e.genericName != "" {
		e.reject(n, "concrete integer slice test adapters are not admitted inside generic specializations")
	}
	if !e.c.testAggregateSliceOrder {
		e.reject(n, "concrete integer slice test adapter requires an original typed order preflight")
	}
}

func (e Emitter) intSlicePrintln(n *ast.CallExpr) bool {
	if n == nil || len(n.Args) != 2 || n.Ellipsis.IsValid() || e.c.pkgs["fmt"] != nil {
		return false
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Println" {
		return false
	}
	t := e.p.Info.TypeOf(n.Args[0])
	return (types.Identical(t, types.Typ[types.Int]) || types.Identical(t, types.Typ[types.UntypedInt])) &&
		exactIntSlice(e.p.Info.TypeOf(n.Args[1]))
}

func (e Emitter) emitIntSliceTestPrintln(n *ast.ExprStmt) string {
	call, _ := ast.Unparen(n.X).(*ast.CallExpr)
	if !e.test || e.example || len(e.testHandles) == 0 || !e.intSlicePrintln(call) {
		return ""
	}
	e.requireConcreteIntSliceTest(call)
	e.checkSiblingTrapOrder(call.Args, "test integer-slice Println mixes calls with potentially trapping operands")
	e.c.usesSlice = true
	e.c.usesIntSliceTestDisplay = true
	a := e.eval(call.Args[0], types.Typ[types.Int])
	b := e.eval(call.Args[1], e.p.Info.TypeOf(call.Args[1]))
	// Box/stage both values before formatting the live second backing.
	return "{ let _g_int_print_head = " + a + "; let _g_int_print_items = " + b +
		"; let mut _g_int_print_bytes = Vec::new(); crate::go_slice::append_test_int_slice(&mut _g_int_print_bytes, &_g_int_print_items); " +
		"crate::go_string::line(&[crate::go_string::display(_g_int_print_head), crate::go_string::Str::new(&_g_int_print_bytes)]); }\n"
}

const intSliceTestDisplayRuntime = `
pub(crate) fn append_test_int_slice(out: &mut Vec<u8>, value: &Slice<i64>) {
    use std::io::Write as _;
    out.push(b'[');
    value.with_values(|items| {
        for (i, n) in items.iter().enumerate() {
            if i != 0 { out.push(b' '); }
            write!(out, "{}", n).unwrap();
        }
    });
    out.push(b']');
}
`
