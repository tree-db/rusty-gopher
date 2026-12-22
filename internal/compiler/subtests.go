package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Helpers can be emitted before their callers. Select one fatal payload for the
// entire test build before emitting either; production builds don't need it.
// A child can also mutate a captured local. Go can load a sibling operand after
// the callback even when it was written first; Rust evaluates left to right.
// Only lower Run in contexts with no unsequenced sibling operands. A return
// inside a different callback does not sequence that callback's caller.
func (c *Compiler) collectSubtests(p *Package, f *ast.File) {
	standalone := map[*ast.CallExpr]bool{}
	callbacks := map[*ast.FuncLit]bool{}
	isRun := func(call *ast.CallExpr) bool {
		sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok || sel.Sel.Name != "Run" {
			return false
		}
		m := p.Info.Selections[sel]
		return m != nil && m.Kind() == types.MethodVal && m.Obj().Pkg() != nil &&
			m.Obj().Pkg().Path() == "testing" && standardTestT(m.Recv())
	}
	var allow func(ast.Expr)
	allow = func(x ast.Expr) {
		if x == nil {
			return
		}
		switch n := ast.Unparen(x).(type) {
		case *ast.UnaryExpr:
			if n.Op == token.NOT {
				allow(n.X)
			}
		case *ast.BinaryExpr:
			if n.Op == token.LAND || n.Op == token.LOR {
				allow(n.X)
				allow(n.Y)
			}
		case *ast.CallExpr:
			standalone[n] = true
		}
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.ExprStmt:
			allow(v.X)
		case *ast.IfStmt:
			allow(v.Cond)
		case *ast.ForStmt:
			allow(v.Cond)
		case *ast.SwitchStmt:
			allow(v.Tag)
		case *ast.AssignStmt:
			if len(v.Lhs) == 1 && len(v.Rhs) == 1 {
				if _, ok := ast.Unparen(v.Lhs[0]).(*ast.Ident); ok {
					allow(v.Rhs[0])
				}
			}
		case *ast.ValueSpec:
			if len(v.Names) == 1 && len(v.Values) == 1 {
				allow(v.Values[0])
			}
		case *ast.ReturnStmt:
			if len(v.Results) == 1 {
				allow(v.Results[0])
			}
		case *ast.CallExpr:
			if !isRun(v) {
				break
			}
			c.usesSubtests = true
			if !standalone[v] {
				c.bad(v.Pos(), "unsupported", "store the Run result separately from sibling expressions")
			}
			if len(v.Args) == 2 {
				if fn, ok := ast.Unparen(v.Args[1]).(*ast.FuncLit); ok {
					callbacks[fn] = true
				}
			}
		case *ast.FuncLit:
			if callbacks[v] {
				break
			}
			// Only an admitted Run callback gets a fresh synchronous
			// boundary. Hiding Run in sort.Search or a local closure
			// can otherwise bypass the sequencing check above.
			ast.Inspect(v.Body, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok && isRun(call) {
					c.bad(call.Pos(), "unsupported", "testing.T.Run inside a non-Run callback is not lowered")
				}
				return true
			})
			return false
		}
		return true
	})
}

func (e Emitter) subtestCallbackSignature(fn *ast.FuncLit) *types.Signature {
	sig, ok := e.p.Info.TypeOf(fn).(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 0 || !standardTestT(sig.Params().At(0).Type()) {
		return nil
	}
	return sig
}

func (e Emitter) runSubtest(call *ast.CallExpr) string {
	if !e.c.usesSubtests || !e.test || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		e.reject(call, "Run requires a name and a synchronous inline testing.T callback")
	}
	fn, ok := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	if !ok {
		e.reject(call.Args[1], "Run requires a synchronous inline testing.T callback")
	}
	sig := e.subtestCallbackSignature(fn)
	if sig == nil {
		e.reject(fn, "Run requires func(*testing.T)")
	}
	// Neither a parent handle nor a previously declared closure may bypass
	// the child's private failure boundary (even via an indirect capture).
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v, ok := e.p.Info.Uses[id].(*types.Var); ok && (v.Pos() < fn.Pos() || v.Pos() >= fn.End()) {
				if standardTestT(v.Type()) || e.closures[v] != nil {
					e.reject(id, "Run callback cannot capture an outer test handle or local closure")
				}
			}
		}
		return true
	})
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels = nil
	child.testHandles = map[*types.Var]bool{sig.Params().At(0): true}
	child.testContext = "_g_child"
	testName := e.eval(call.Args[0], types.Typ[types.String])
	body := child.seq(fn.Body.List, nil)
	return "{ let _g_case_name = " + testName + "; let _g_ok = crate::go_subtest::run(_g_case_name, |_g_child| {\n" + body + "}); if !_g_ok { " + e.markTestFailure() + " } _g_ok }"
}

func testStringSlice(t types.Type) bool {
	s, ok := t.(*types.Slice)
	return ok && types.Identical(s.Elem(), types.Typ[types.String])
}

// A panic is not a test failure signal. Only the private, typed Fatal marker
// means "stop this child and resume the parent"; all other panics propagate.
const subtestRuntimePrefix = `use std::cell::Cell;
use std::panic::{catch_unwind, resume_unwind, AssertUnwindSafe};

pub(crate) struct Fatal;

pub(crate) fn run(name: crate::go_string::Str, f: impl FnOnce(&Cell<bool>)) -> bool {
    let failed = Cell::new(false);
    match catch_unwind(AssertUnwindSafe(|| f(&failed))) {
        Ok(()) => (),
        Err(reason) if reason.is::<Fatal>() => failed.set(true),
        Err(reason) => resume_unwind(reason),
    }
    if failed.get() {
        eprintln!("Go subtest failed: {}", name);
`

const subtestRuntimeReturn = `    !failed.get()
}
`

const subtestRuntime = subtestRuntimePrefix + "    }\n" + subtestRuntimeReturn

const subtestCompletionTraceRuntime = subtestRuntimePrefix + `    } else if std::env::var_os("GO2RUST_TEST_SUBTEST_TRACE").as_deref()
        == Some(std::ffi::OsStr::new("completion-v1"))
    {
        let _ = trace_completion(&name);
    }
` + subtestRuntimeReturn + `
// An opt-in receipt of successful callback completion, not a Go test name
// rewrite. Hex framing preserves raw names without delimiter ambiguity.
fn trace_completion(name: &crate::go_string::Str) -> std::io::Result<()> {
    use std::io::Write;
    let stderr = std::io::stderr();
    let mut sink = stderr.lock();
    sink.write_all(b"GO2RUST_SUBTEST_PASS_V1\t")?;
    for &byte in name.bytes() {
        write!(sink, "{byte:02x}")?;
    }
    sink.write_all(b"\n")
}
`
