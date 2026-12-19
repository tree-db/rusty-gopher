package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

type wrappedErrorOp uint8

const (
	wrapFormat wrappedErrorOp = iota + 1
	wrapIs
	wrapUnwrap
)

// Only an unescaped bare %w can activate the wrapped-error ABI. Errorf's
// renderer still checks the entire constant format and its argument types.
func hasBareErrorWrap(tv types.TypeAndValue) bool {
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return false
	}
	s := constant.StringVal(tv.Value)
	for i := 0; i+1 < len(s); i++ {
		if s[i] == '%' {
			i++
			if s[i] == 'w' {
				return true
			}
		}
	}
	return false
}

func (e Emitter) exactWrappedErrorOp(n *ast.CallExpr) wrappedErrorOp {
	if !e.c.standardFmtErrors && !e.c.standardErrorQueries || n.Ellipsis.IsValid() {
		return 0
	}
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok || sel.Sel.Name != "Errorf" && sel.Sel.Name != "Is" && sel.Sel.Name != "Unwrap" {
		return 0
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Scope().Lookup(f.Name()) != f {
		return 0
	}
	s := f.Type().(*types.Signature)
	if s.Recv() != nil || s.TypeParams().Len() != 0 || s.Results().Len() != 1 {
		return 0
	}
	switch f.Pkg().Path() + "." + f.Name() {
	case "fmt.Errorf":
		if e.c.standardFmtErrors && s.Variadic() && s.Params().Len() == 2 &&
			types.Identical(s.Params().At(0).Type(), types.Typ[types.String]) &&
			types.Identical(s.Params().At(1).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) &&
			goError(s.Results().At(0).Type()) && len(n.Args) > 0 &&
			hasBareErrorWrap(e.p.Info.Types[n.Args[0]]) {
			return wrapFormat
		}
	case "errors.Is":
		if e.c.standardErrorQueries && !s.Variadic() && s.Params().Len() == 2 && len(n.Args) == 2 &&
			goError(s.Params().At(0).Type()) && goError(s.Params().At(1).Type()) &&
			types.Identical(s.Results().At(0).Type(), types.Typ[types.Bool]) {
			return wrapIs
		}
	case "errors.Unwrap":
		if e.c.standardErrorQueries && !s.Variadic() && s.Params().Len() == 1 && len(n.Args) == 1 &&
			goError(s.Params().At(0).Type()) && goError(s.Results().At(0).Type()) {
			return wrapUnwrap
		}
	}
	return 0
}

func (c *Compiler) collectWrappedErrorOrder() {
	if !c.standardFmtErrors && !c.standardErrorQueries {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		direct := false
		for _, dep := range p.Type.Imports() {
			if dep.Path() == "fmt" || dep.Path() == "errors" {
				direct = true
				break
			}
		}
		if !direct {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.wrappedErrorOrder {
					return false
				}
				// The emitter lowers even a dead short-circuit arm.
				// Its newly admitted operation can enable the graph.
				if call, ok := n.(*ast.CallExpr); ok && e.exactWrappedErrorOp(call) != 0 {
					c.wrappedErrorOrder = true
					return false
				}
				return true
			})
			if c.wrappedErrorOrder {
				return
			}
		}
	}
}

func (e Emitter) emitWrappedErrorOp(n *ast.CallExpr, op wrappedErrorOp) string {
	if !e.c.wrappedErrorOrder {
		e.reject(n, "missing scoped error ABI proof")
	}
	if !e.skipPanicOrder {
		e.checkSiblingTrapOrder(n.Args, "wrapped error operands mix calls with potentially trapping operands")
	}
	if !e.c.wrappedErrorSites[op].IsValid() {
		e.c.wrappedErrorSites[op] = n.Pos()
	}
	if op == wrapFormat {
		return e.formatOutput(n, false, true)
	}
	t := types.Universe.Lookup("error").Type()
	x := e.eval(n.Args[0], t)
	if op == wrapUnwrap {
		return "crate::go_error::unwrap_error(&(" + x + "))"
	}
	y := e.eval(n.Args[1], t)
	return "crate::go_error::is_error(&(" + x + "), &(" + y + "))"
}

// Legacy shims for NumError and PathError supply only text. Don't expose
// them to a new chain consumer. The supported named error types otherwise
// carry their original comparable values, not arbitrary interface methods.
func (c *Compiler) checkWrappedErrorGraph() {
	if !c.wrappedErrorOrder {
		return
	}
	first := token.NoPos
	for _, at := range c.wrappedErrorSites {
		if at.IsValid() && (!first.IsValid() || at < first) {
			first = at
		}
	}
	if !first.IsValid() {
		return
	}
	if c.usesLegacyParseError || c.usesFixtureRead {
		c.bad(first, "unsupported", "wrapped error graphs cannot use a legacy ParseUint or fixture ReadFile adapter which elides Go error causes")
	}
	for _, p := range c.taggedErrorPlans {
		m := types.NewMethodSet(p.n)
		if c.wrappedErrorSites[wrapFormat].IsValid() && m.Lookup(nil, "Format") != nil {
			c.bad(first, "unsupported", "wrapped error graphs do not lower custom error Format methods")
		}
		if c.wrappedErrorSites[wrapIs].IsValid() && m.Lookup(nil, "Is") != nil {
			c.bad(first, "unsupported", "wrapped error graphs do not lower custom error Is methods")
		}
		if (c.wrappedErrorSites[wrapUnwrap].IsValid() || c.wrappedErrorSites[wrapIs].IsValid()) && m.Lookup(nil, "Unwrap") != nil {
			c.bad(first, "unsupported", "wrapped error graphs do not lower custom error Unwrap methods")
		}
	}
}

func withWrappedErrorRuntime(base string) string {
	return strings.NewReplacer(
		"Text(Rc<Str>),", "Text(Rc<Str>),\n    Wrapped(Rc<WrappedError>),",
		"Self::Text(s) => s.as_ref().clone(),", "Self::Text(s) => s.as_ref().clone(),\n            Self::Wrapped(s) => s.text.clone(),",
		"Self::Text(_)", "Self::Wrapped(_) | Self::Text(_)",
		"(Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),", "(Self::Text(l), Self::Text(r)) => Rc::ptr_eq(l, r),\n            (Self::Wrapped(l), Self::Wrapped(r)) => Rc::ptr_eq(l, r),",
	).Replace(base) + wrappedErrorRuntime
}

const wrappedErrorRuntime = `
pub struct WrappedError {
    text: Str,
    cause: GoError,
}

impl std::fmt::Debug for WrappedError {
    fn fmt(&self, fmt: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        fmt.debug_struct("WrappedError").field("text", &self.text).finish_non_exhaustive()
    }
}

// Deep immutable chains must not recurse through Rust's destructor stack.
// Stop at a shared node: another error still owns and can unwrap it.
impl Drop for WrappedError {
    fn drop(&mut self) {
        let mut cause = self.cause.take();
        while let Some(Value::Wrapped(w)) = cause {
            match Rc::try_unwrap(w) {
                Ok(mut owned) => cause = owned.cause.take(),
                Err(_) => break,
            }
        }
    }
}

pub fn new_wrap(text: Str, cause: GoError) -> GoError {
    Some(Value::Wrapped(Rc::new(WrappedError { text, cause })))
}

pub fn unwrap_error(err: &GoError) -> GoError {
    match err {
        Some(Value::Wrapped(w)) => w.cause.clone(),
        _ => None,
    }
}

pub fn is_error(mut err: &GoError, target: &GoError) -> bool {
    let Some(target) = target else { return err.is_none(); };
    while let Some(candidate) = err {
        if candidate.same(target) { return true; }
        match candidate {
            Value::Wrapped(w) => err = &w.cause,
            _ => return false,
        }
    }
    false
}
`
