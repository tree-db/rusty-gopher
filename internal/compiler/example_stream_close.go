package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A registered stdout Example can own one narrowly typed streaming sink.
// Its Go defer captures a local interface at the registration point. Do
// not pass arbitrary os.File values or ordinary production defers here.
type exampleStreamClosePlan struct {
	stdout  *ast.SelectorExpr
	cleanup *ast.DeferStmt
	writes  map[*ast.CallExpr]bool
}

func (c *Compiler) collectExampleStreamCloses() {
	if len(c.testExamples) == 0 || c.pkgs["os"] != nil || c.pkgs["io"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for _, d := range file.Decls {
				f, ok := d.(*ast.FuncDecl)
				if !ok {
					continue
				}
				obj, _ := p.Info.Defs[f.Name].(*types.Func)
				if _, selected := c.testExamples[obj]; !selected {
					continue
				}
				plan := e.exampleStreamClose(f)
				if plan == nil {
					continue
				}
				if c.exampleStreamCloses == nil {
					c.exampleStreamCloses = map[*types.Func]*exampleStreamClosePlan{}
					c.exampleStdoutUses = map[*ast.Ident]bool{}
				}
				c.exampleStreamCloses[obj] = plan
				c.exampleStdoutUses[ast.Unparen(plan.stdout.X).(*ast.Ident)] = true
			}
		}
	}
}

func (e Emitter) exampleStreamClose(f *ast.FuncDecl) *exampleStreamClosePlan {
	info := e.p.Info
	var local *types.Var
	var stdout *ast.SelectorExpr
	var ctor *types.Func
	var deferAt int
	var initAt int
	var cleanup *ast.DeferStmt
	for i, s := range f.Body.List {
		if d, ok := s.(*ast.DeferStmt); ok {
			if cleanup != nil {
				return nil
			}
			cleanup, deferAt = d, i
		}
		a, ok := s.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		id, _ := a.Lhs[0].(*ast.Ident)
		v, _ := info.Defs[id].(*types.Var)
		call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if v == nil || id.Name == "_" || e.readerKind(v.Type()) != streamWriteCloser ||
			call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
			continue
		}
		x := e.exactExampleStdout(call.Args[0])
		if x == nil {
			continue
		}
		g := directExampleStreamFunc(info, call.Fun)
		if g == nil || local != nil {
			return nil
		}
		local, stdout, ctor, initAt = v, x, g, i
	}
	if local == nil || cleanup == nil || deferAt <= initAt {
		return nil
	}
	recv := e.exampleCloseReceiver(cleanup.Call, local, "Close", 0)
	if recv == nil {
		return nil
	}
	target := e.closedExampleWriter(ctor)
	if target == nil {
		return nil
	}
	p := &exampleStreamClosePlan{stdout: stdout, cleanup: cleanup, writes: map[*ast.CallExpr]bool{}}
	up, valid := parentNodes(f.Body), true
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case *ast.DeferStmt:
			valid = x == cleanup
		case *ast.FuncLit, *ast.GoStmt:
			valid = false
		case *ast.Ident:
			if info.Uses[x] != local {
				break
			}
			m, _ := up[fixtureOuter(x, up)].(*ast.SelectorExpr)
			if m == nil || ast.Unparen(m.X) != x {
				valid = false
				break
			}
			call, _ := up[fixtureOuter(m, up)].(*ast.CallExpr)
			if call == nil || ast.Unparen(call.Fun) != m {
				valid = false
				break
			}
			if call == cleanup.Call {
				break
			}
			if e.exampleCloseReceiver(call, local, "Write", 1) == nil {
				valid = false
				break
			}
			p.writes[call] = true
		}
		return valid
	})
	if !valid {
		return nil
	}
	if len(p.writes) != 0 {
		proof := fixtureReadProof{
			c: e.c, active: map[testByteArgument]bool{}, passed: map[testByteArgument]bool{},
			failed: map[testByteArgument]bool{}, capacityHidden: true, exampleRangeWindows: true,
		}
		if !proof.function(target.pkg, target.write, 0) {
			return nil
		}
	}
	return p
}

func (e Emitter) exactExampleStdout(x ast.Expr) *ast.SelectorExpr {
	n, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if n == nil {
		return nil
	}
	id, _ := ast.Unparen(n.X).(*ast.Ident)
	p, _ := e.p.Info.ObjectOf(id).(*types.PkgName)
	if p == nil || p.Imported().Path() != "os" {
		return nil
	}
	v, _ := e.p.Info.ObjectOf(n.Sel).(*types.Var)
	if v == nil || v != p.Imported().Scope().Lookup("Stdout") || v.Pkg() != p.Imported() {
		return nil
	}
	ptr, _ := types.Unalias(v.Type()).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	f, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if f == nil || f.Obj() != p.Imported().Scope().Lookup("File") {
		return nil
	}
	return n
}

func directExampleStreamFunc(info *types.Info, x ast.Expr) *types.Func {
	switch fn := ast.Unparen(x).(type) {
	case *ast.Ident:
		g, _ := info.ObjectOf(fn).(*types.Func)
		return g
	case *ast.SelectorExpr:
		id, _ := ast.Unparen(fn.X).(*ast.Ident)
		pkg, _ := info.ObjectOf(id).(*types.PkgName)
		g, _ := info.ObjectOf(fn.Sel).(*types.Func)
		if info.Selections[fn] == nil && pkg != nil && g != nil && g.Pkg() == pkg.Imported() {
			return g
		}
	}
	return nil
}

func (e Emitter) exampleCloseReceiver(call *ast.CallExpr, v *types.Var, method string, argc int) *ast.Ident {
	if call.Ellipsis.IsValid() || len(call.Args) != argc {
		return nil
	}
	info := e.p.Info
	n, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if n == nil {
		return nil
	}
	id, _ := ast.Unparen(n.X).(*ast.Ident)
	s := info.Selections[n]
	if id == nil || info.Uses[id] != v || s == nil || s.Kind() != types.MethodVal ||
		len(s.Index()) != 1 || e.readerKind(s.Recv()) != streamWriteCloser ||
		s.Obj().Name() != method || s.Obj().Pkg() == nil || s.Obj().Pkg().Path() != "io" {
		return nil
	}
	if argc == 1 && !exactFixtureBytes(info.TypeOf(call.Args[0])) {
		return nil
	}
	return id
}

type exampleConcreteWriter struct {
	pkg   *Package
	write *types.Func
}

// Own the concrete receiver returned by the selected constructor. Require
// one stored writer interface, with the captured stdout as its exact
// value. Both methods must remain grounded in that same private state.
func (e Emitter) closedExampleWriter(ctor *types.Func) *exampleConcreteWriter {
	if ctor.Pkg() == nil || ctor.Parent() != ctor.Pkg().Scope() {
		return nil
	}
	p := e.c.pkgs[ctor.Pkg().Path()]
	if p == nil || p.Type != ctor.Pkg() {
		return nil
	}
	owner := Emitter{c: e.c, p: p}
	sig := ctor.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 ||
		owner.readerKind(sig.Params().At(0).Type()) != streamWriter || sig.Results().Len() != 1 ||
		owner.readerKind(sig.Results().At(0).Type()) != streamWriteCloser {
		return nil
	}
	fn := owner.localBody(ctor)
	if fn == nil || len(fn.Body.List) != 1 {
		return nil
	}
	r, _ := fn.Body.List[0].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return nil
	}
	outer, _ := ast.Unparen(r.Results[0]).(*ast.UnaryExpr)
	if outer == nil || outer.Op != token.AND {
		return nil
	}
	record, _ := ast.Unparen(outer.X).(*ast.CompositeLit)
	if record == nil || len(record.Elts) != 1 {
		return nil
	}
	item, _ := record.Elts[0].(*ast.KeyValueExpr)
	if item == nil {
		return nil
	}
	fieldName, _ := ast.Unparen(item.Key).(*ast.Ident)
	src, _ := ast.Unparen(item.Value).(*ast.Ident)
	if fieldName == nil || src == nil || p.Info.ObjectOf(src) != sig.Params().At(0) {
		return nil
	}
	field, _ := p.Info.Uses[fieldName].(*types.Var)
	t := p.Info.TypeOf(outer)
	m := types.NewMethodSet(t)
	lookup := func(name string) *types.Func {
		bound := m.Lookup(nil, name)
		if bound == nil || len(bound.Index()) != 1 {
			return nil
		}
		f := bound.Obj().(*types.Func)
		recv := f.Type().(*types.Signature).Recv()
		if f.Pkg() != p.Type || recv == nil || !types.Identical(recv.Type(), t) {
			return nil
		}
		return f
	}
	write, close := lookup("Write"), lookup("Close")
	if field == nil || !field.IsField() || owner.readerKind(field.Type()) != streamWriter ||
		write == nil || close == nil || !owner.exampleConcreteWriterMethod(write, field, false) ||
		!owner.exampleConcreteWriterMethod(close, field, true) {
		return nil
	}
	return &exampleConcreteWriter{pkg: p, write: write}
}

// Reject escaping/rebinding the newly captured writer, including promoted
// methods and aliased receiver access. In the deferred method itself no
// unrelated callback (including recover) can see the active Go panic.
func (e Emitter) exampleConcreteWriterMethod(fn *types.Func, field *types.Var, closing bool) bool {
	body := e.localBody(fn)
	if body == nil {
		return false
	}
	info := e.p.Info
	recv := fn.Type().(*types.Signature).Recv()
	up, valid := parentNodes(body.Body), true
	sink := func(m *ast.SelectorExpr) bool {
		if m == nil {
			return false
		}
		s := info.Selections[m]
		host, _ := ast.Unparen(m.X).(*ast.SelectorExpr)
		if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 ||
			s.Obj().Name() != "Write" || e.readerKind(s.Recv()) != streamWriter || host == nil {
			return false
		}
		v := info.Selections[host]
		id, _ := ast.Unparen(host.X).(*ast.Ident)
		return v != nil && v.Obj() == field && len(v.Index()) == 1 && id != nil && info.Uses[id] == recv
	}
	ast.Inspect(body.Body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case *ast.GoStmt, *ast.DeferStmt, *ast.FuncLit:
			valid = false
		case *ast.Ident:
			if info.Uses[x] != recv {
				break
			}
			m, _ := up[fixtureOuter(x, up)].(*ast.SelectorExpr)
			if m == nil || ast.Unparen(m.X) != x {
				valid = false
				break
			}
			sel := info.Selections[m]
			if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 {
				valid = false
				break
			}
			if sel.Obj() == field {
				target, _ := up[fixtureOuter(m, up)].(*ast.SelectorExpr)
				if !sink(target) {
					valid = false
					break
				}
				call, _ := up[fixtureOuter(target, up)].(*ast.CallExpr)
				valid = call != nil && ast.Unparen(call.Fun) == target
			}
		case *ast.CallExpr:
			if !closing {
				break
			}
			if info.Types[x.Fun].IsType() {
				break
			}
			target, _ := ast.Unparen(x.Fun).(*ast.SelectorExpr)
			valid = sink(target)
		}
		return valid
	})
	return valid
}

func (e Emitter) exampleStdoutValue(x ast.Expr, want types.Type) (string, bool) {
	if out, ok := e.exampleBufferedStdoutValue(x, want); ok {
		return out, true
	}
	p := e.exampleStreamClosePlan
	if p == nil || ast.Unparen(x) != p.stdout || e.readerKind(want) != streamWriter {
		return "", false
	}
	e.markStreamIO(streamWriter)
	return "crate::go_example::stdout_writer()", true
}

func (e Emitter) emitExampleStreamDefer(d *ast.DeferStmt) (string, bool) {
	p := e.exampleStreamClosePlan
	if p == nil || d != p.cleanup {
		return "", false
	}
	s := ast.Unparen(d.Call.Fun).(*ast.SelectorExpr)
	return "*_g_example_registered_close = Some(" + e.eval(s.X, nil) + ");\n", true
}

const exampleStreamCloseRuntime = `
#[cfg(not(panic = "unwind"))]
compile_error!("captured Go Example close requires Rust panic=unwind");

// Only emitted for exact selected stdout Example plans. This is the
// redirected write endpoint, not a general os.File or OS adapter.
pub(crate) fn stdout_writer() -> crate::go_io::Writer {
    crate::go_io::Writer::from_fn(|buf| {
        let n = buf.len();
        buf.with_values(append);
        (n, None)
    })
}

// Go runs the registered Close before the testing harness measures
// stdout, even if the example exits early or panics. Execute Close
// outside an active Rust unwind. The supported Go Close cannot
// explicitly panic or dispatch an opaque callback. Defensively retain
// both payloads if an unexpected cleanup panic follows a body panic.
// No Go recover model or cross-language panic stack parity is added.
#[allow(dead_code)]
struct ExampleCleanupPanics {
    body: Box<dyn std::any::Any + Send>,
    close: Box<dyn std::any::Any + Send>,
}
pub(crate) fn run_with_close(
    body: impl FnOnce(&mut Option<crate::go_io::WriteCloser>),
    expected: &[u8],
) {
    run(|| {
        let mut captured = None;
        let body_result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| body(&mut captured)));
        let close_result = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {
            if let Some(closer) = captured.take() {
                let _ = closer.close();
            }
        }));
        match (body_result, close_result) {
            (Ok(()), Ok(())) => (),
            (Err(payload), Ok(())) | (Ok(()), Err(payload)) => std::panic::resume_unwind(payload),
            (Err(body), Err(close)) => std::panic::resume_unwind(Box::new(ExampleCleanupPanics {body, close})),
        }
    }, expected);
}
`

// In the selected Write proof only, a one-byte ordinary slice from the
// same unrebound ranged header cannot see capacity: Go's fresh range key
// stays in [0,len), so both bounds stay inside that same length. Any
// write/address of the key or header defeats this narrow proof.
func exampleRangeByteWindow(p *Package, s *ast.SliceExpr, up map[ast.Node]ast.Node) bool {
	if s.Slice3 || s.Low == nil || s.High == nil {
		return false
	}
	info := p.Info
	host, _ := ast.Unparen(s.X).(*ast.Ident)
	low, _ := ast.Unparen(s.Low).(*ast.Ident)
	add, _ := ast.Unparen(s.High).(*ast.BinaryExpr)
	if host == nil || low == nil || add == nil || add.Op != token.ADD ||
		!types.Identical(info.TypeOf(low), types.Typ[types.Int]) {
		return false
	}
	v, _ := info.Uses[host].(*types.Var)
	idx, _ := info.Uses[low].(*types.Var)
	if v == nil || idx == nil {
		return false
	}
	left, _ := ast.Unparen(add.X).(*ast.Ident)
	one := integerConstant(p, add.Y)
	if left == nil || info.Uses[left] != idx || one == nil || one.ExactString() != "1" {
		return false
	}
	for n := up[s]; n != nil; n = up[n] {
		switch n := n.(type) {
		case *ast.RangeStmt:
			id, _ := n.Key.(*ast.Ident)
			if id == nil || n.Tok != token.DEFINE || info.Defs[id] != idx ||
				!sameByteHeader(p, n.X, v) || s.Pos() < n.Body.Pos() || s.End() > n.Body.End() ||
				byteHeaderAssigned(p, n.Body, v) || byteHeaderAssigned(p, n.Body, idx) {
				return false
			}
			safe := true
			cannotMutate := func(x ast.Expr) bool {
				id, _ := ast.Unparen(x).(*ast.Ident)
				return id == nil || info.Uses[id] != v && info.Uses[id] != idx
			}
			ast.Inspect(n.Body, func(n ast.Node) bool {
				if !safe {
					return false
				}
				switch a := n.(type) {
				case *ast.UnaryExpr:
					if a.Op == token.AND {
						safe = cannotMutate(a.X)
					}
				case *ast.IncDecStmt:
					safe = cannotMutate(a.X)
				case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
					safe = false
				}
				return safe
			})
			return safe
		case *ast.FuncLit, *ast.FuncDecl:
			return false
		}
	}
	return false
}
