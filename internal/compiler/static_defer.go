package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"strings"
)

type staticDeferFrame struct {
	first        *ast.DeferStmt
	own          map[*ast.DeferStmt]bool
	liveReceiver *liveReceiverDefer
}

// Classify actual emitted source before lowering any function. A static
// cleanup can execute during an ordinary helper's call, including via a
// supported adapter, so operand ordering must not depend on declaration
// order or on having a defer statement in the caller itself.
func (c *Compiler) collectStaticDeferOrder() {
	print, println := types.Universe.Lookup("print"), types.Universe.Lookup("println")
	for _, path := range c.keys() {
		p := c.pkgs[path]
		for _, file := range p.Files {
			if !c.builtinPrintlnOrder {
				// A caller can also reach the newly admitted debug
				// primitive with no defer anywhere. Only the actual Go
				// universe builtin opts in, not a shadow or fmt.Println.
				ast.Inspect(file, func(n ast.Node) bool {
					if call, ok := n.(*ast.CallExpr); ok {
						id, _ := ast.Unparen(call.Fun).(*ast.Ident)
						if id != nil {
							obj := p.Info.ObjectOf(id)
							if obj == print || obj == println {
								c.builtinPrintlnOrder = true
							}
						}
					}
					return !c.builtinPrintlnOrder
				})
			}
			for _, node := range file.Decls {
				fn, ok := node.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				frame := directStaticDeferFrame(fn.Body)
				if frame.first == nil && !strings.HasSuffix(c.fs.PositionFor(file.Pos(), false).Filename, "_test.go") &&
					c.stdlibCallAudit == nil && !c.testOnly[path] {
					if live := planLiveReceiverDefer(p, fn); live != nil {
						frame.first, frame.liveReceiver = live.stmt, live
					}
				}
				if frame.first == nil {
					continue
				}
				if c.staticDeferFrames == nil {
					c.staticDeferFrames = map[*ast.FuncDecl]staticDeferFrame{}
				}
				c.staticDeferFrames[fn] = frame
			}
		}
	}
}

func directStaticDeferFrame(body *ast.BlockStmt) staticDeferFrame {
	var frame staticDeferFrame
	var literal bool
	ast.Inspect(body, func(n ast.Node) bool {
		if _, ok := n.(*ast.FuncLit); ok {
			return false
		}
		if d, ok := n.(*ast.DeferStmt); ok {
			if frame.first == nil {
				frame.first = d
				frame.own = map[*ast.DeferStmt]bool{}
			}
			frame.own[d] = true
			if _, ok := ast.Unparen(d.Call.Fun).(*ast.FuncLit); ok {
				literal = true
			}
		}
		return true
	})
	if literal {
		// Inline and mixed closures remain on the separate typed-recover
		// path; they do not enable the static-defer operand-order gate.
		return staticDeferFrame{}
	}
	return frame
}

func (e Emitter) planStaticDefers(f *ast.FuncDecl, sig *types.Signature) bool {
	frame := e.c.staticDeferFrames[f]
	first := frame.first
	if first == nil || frame.liveReceiver != nil {
		return false
	}
	if e.genericName != "" {
		e.reject(first, "static defer does not support generic function bodies")
	}
	for i := 0; i < sig.Results().Len(); i++ {
		if sig.Results().At(i).Name() != "" {
			e.reject(first, "static defer does not support named results")
		}
	}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if d, ok := n.(*ast.DeferStmt); ok && !frame.own[d] {
			e.reject(d, "static defer does not support a deferred statement inside a function literal")
		}
		return true
	})
	e.c.usesStaticDefers = true
	e.c.staticDeferProduction = e.c.staticDeferProduction || e.production()
	return true
}

// A deferred cleanup may call small, directly resolved non-trapping
// operations only. Do not use Rust's unwinding destructor path for a
// callable that can panic, recover, perform an unchecked dereference, or
// observe a Go local/result through an unmodeled by-reference capture.
type staticCleanupProof struct {
	open   map[*types.Func]bool
	budget int
}

func (e Emitter) staticCleanupFunction(x ast.Expr) (*types.Func, ast.Expr) {
	switch a := ast.Unparen(x).(type) {
	case *ast.Ident:
		f, _ := e.p.Info.ObjectOf(a).(*types.Func)
		return f, nil
	case *ast.SelectorExpr:
		if sel := e.p.Info.Selections[a]; sel != nil {
			if sel.Kind() != types.MethodVal || sel.Indirect() || len(sel.Index()) != 1 {
				return nil, nil
			}
			f, _ := sel.Obj().(*types.Func)
			return f, a.X
		}
		id, ok := ast.Unparen(a.X).(*ast.Ident)
		if !ok {
			return nil, nil
		}
		p, ok := e.p.Info.ObjectOf(id).(*types.PkgName)
		if !ok {
			return nil, nil
		}
		f, ok := e.p.Info.ObjectOf(a.Sel).(*types.Func)
		if !ok || p.Imported() != f.Pkg() {
			return nil, nil
		}
		return f, nil
	}
	return nil, nil
}

func (e Emitter) staticCleanupBuiltin(x ast.Expr, want string) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	return ok && e.p.Info.ObjectOf(id) == types.Universe.Lookup(want)
}

// Only constants, copies of declared value parameters, and direct fields
// of such values are eligible operands inside a certified cleanup body.
func (e Emitter) safeCleanupOperand(x ast.Expr, params map[types.Object]bool) bool {
	if e.p.Info.Types[x].Value != nil {
		return true
	}
	switch a := ast.Unparen(x).(type) {
	case *ast.Ident:
		return params[e.p.Info.ObjectOf(a)]
	case *ast.SelectorExpr:
		s := e.p.Info.Selections[a]
		return s != nil && s.Kind() == types.FieldVal && !s.Indirect() && len(s.Index()) == 1 &&
			e.safeCleanupOperand(a.X, params)
	}
	return false
}

func (p *staticCleanupProof) usable(e Emitter, f *types.Func) bool {
	if f == nil || f.Pkg() == nil || p.open[f] || len(p.open) >= 32 || p.budget == 0 {
		return false
	}
	q := e.c.pkgs[f.Pkg().Path()]
	_, example := e.c.testExamples[f]
	if q == nil || f.Pkg() != q.Type || e.c.testHelpers[f] != nil || example ||
		e.c.benchmarkHandles[f] != nil || f.Name() == "init" || f.Name() == "main" ||
		looksLikeGoTest(f.Name(), "Test") {
		return false
	}
	sig := f.Type().(*types.Signature)
	if sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Results().Len() != 0 {
		return false
	}
	em := Emitter{p: q, c: e.c}
	params := map[types.Object]bool{}
	if v := sig.Recv(); v != nil {
		if _, ok := v.Type().(*types.Named); !ok || !e.c.checkPlainRecord(v.Type(), false) {
			return false
		}
		params[v] = true
	}
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		t := types.Unalias(v.Type())
		_, m := t.(*types.Map)
		if !m && !genericScalar(t) && !e.c.checkPlainRecord(t, false) {
			return false
		}
		params[v] = true
	}
	d := em.localBody(f)
	if d == nil {
		return false
	}
	p.budget--
	p.open[f] = true
	defer delete(p.open, f)
	return p.body(em, d.Body.List, params)
}

func (p *staticCleanupProof) body(e Emitter, body []ast.Stmt, params map[types.Object]bool) bool {
	for _, s := range body {
		if p.budget == 0 {
			return false
		}
		p.budget--
		switch a := s.(type) {
		case *ast.EmptyStmt:
		case *ast.ReturnStmt:
			if len(a.Results) != 0 {
				return false
			}
		case *ast.BlockStmt:
			if !p.body(e, a.List, params) {
				return false
			}
		case *ast.IfStmt:
			if a.Init != nil || !e.safeCleanupOperand(a.Cond, params) || !p.body(e, a.Body.List, params) ||
				(a.Else != nil && !p.body(e, []ast.Stmt{a.Else}, params)) {
				return false
			}
		case *ast.ExprStmt:
			c, ok := ast.Unparen(a.X).(*ast.CallExpr)
			if !ok || c.Ellipsis.IsValid() {
				return false
			}
			for _, x := range c.Args {
				if !e.safeCleanupOperand(x, params) {
					return false
				}
			}
			if e.staticCleanupBuiltin(c.Fun, "println") {
				for _, x := range c.Args {
					if builtinPrintType(e.p.Info.TypeOf(x)) == nil {
						return false
					}
				}
			} else if e.staticCleanupBuiltin(c.Fun, "delete") {
				if len(c.Args) != 2 || e.mapType(e.p.Info.TypeOf(c.Args[0]), c.Args[0]) == nil {
					return false
				}
			} else {
				f, recv := e.staticCleanupFunction(c.Fun)
				if (recv != nil && !e.safeCleanupOperand(recv, params)) || !p.usable(e, f) {
					return false
				}
			}
		default:
			return false
		}
	}
	return true
}

// Lower a direct registration, never defer evaluation of an argument or
// receiver itself. In particular a copied map header retains its old
// backing even if the Go variable is rebound before this function exits.
func (e Emitter) emitStaticDefer(d *ast.DeferStmt) string {
	c := d.Call
	e.checkSiblingTrapOrder(append([]ast.Expr{c.Fun}, c.Args...), "defer operands mix calls with potentially trapping operands")
	if c.Ellipsis.IsValid() {
		e.reject(d, "static defer does not support variadic spread")
	}
	// Debug builtins take ordinary value snapshots at registration, but
	// their output belongs to this function's existing LIFO cleanup frame.
	if e.staticCleanupBuiltin(c.Fun, "print") || e.staticCleanupBuiltin(c.Fun, "println") {
		prepare, write := e.builtinDebugPrintParts(c, e.staticCleanupBuiltin(c.Fun, "println"), true)
		return "{ " + prepare + "_g_defers.push(move || { " + write + " }); }\n"
	}
	if e.staticCleanupBuiltin(c.Fun, "delete") && len(c.Args) == 2 {
		m := e.mapType(e.p.Info.TypeOf(c.Args[0]), c.Args[0])
		if m == nil || e.globalVar(c.Args[0]) != nil {
			e.reject(d, "deferred delete requires an admitted non-global map")
		}
		return "{ let _g_d_map = " + e.eval(c.Args[0], m) + "; let _g_d_key = " + e.eval(c.Args[1], m.Key()) +
			"; _g_defers.push(move || _g_d_map.delete(&_g_d_key)); }\n"
	}
	f, recv := e.staticCleanupFunction(c.Fun)
	proof := &staticCleanupProof{open: make(map[*types.Func]bool), budget: 512}
	if !proof.usable(e, f) {
		e.reject(d, "static defer requires direct delete or a proven non-trapping cleanup function")
	}
	sig := f.Type().(*types.Signature)
	if len(c.Args) != sig.Params().Len() {
		e.reject(d, "static defer requires individual fixed arguments")
	}
	var locals strings.Builder
	var argv []string
	var target string
	if recv == nil {
		target = e.object(f, f.Name())
	} else {
		t := sig.Recv().Type()
		if !types.Identical(e.p.Info.TypeOf(recv), t) {
			e.reject(d, "static defer requires an exact value receiver")
		}
		target = e.receiverType(t, recv) + "::" + name(f.Name())
		fmt.Fprintf(&locals, "let _g_d_recv = %s; ", e.eval(recv, t))
		argv = append(argv, "_g_d_recv")
	}
	for i, x := range c.Args {
		n := fmt.Sprintf("_g_d_arg_%d", i)
		fmt.Fprintf(&locals, "let %s = %s; ", n, e.eval(x, sig.Params().At(i).Type()))
		argv = append(argv, n)
	}
	return "{ " + locals.String() + "_g_defers.push(move || " + target + "(" + strings.Join(argv, ", ") + ")); }\n"
}

const staticDeferRuntime = `
#[cfg(not(panic = "unwind"))]
compile_error!("Go static defer requires Rust panic=unwind");

#[derive(Default)]
pub(crate) struct Defers(Vec<Box<dyn FnOnce()>>);
impl Defers {
    pub(crate) fn push(&mut self, action: impl FnOnce() + 'static) {
        self.0.push(Box::new(action));
    }
}
impl Drop for Defers {
    fn drop(&mut self) {
        while let Some(action) = self.0.pop() {
            action();
        }
    }
}
`
