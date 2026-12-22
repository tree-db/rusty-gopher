package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
)

const examplePipeFeature = "io.Pipe (synchronous one-producer selected Example, closed text writes and captured Copy)"

type examplePipePlan struct {
	launch *ast.GoStmt
	stdout *ast.SelectorExpr
	chunks []string
	window int64 // evaluated CopyBuffer argument only; File.ReadFrom uses its own default scratch
	err    *types.Var
	fatal  *ast.ExprStmt
	reads  []examplePipeRead
}

type examplePipeRead struct {
	size int64
	n, err *types.Var
	eof bool
	fatal *ast.ExprStmt
}

func (p *examplePipePlan) containsLaunch(s *ast.GoStmt) bool {
	return p != nil && p.launch == s
}

func (c *Compiler) collectExamplePipes() {
	if !c.stdoutExampleSelection || !c.stockRegularReadIO || !c.stockProcessOS ||
		c.pkgs["io"] != nil || c.pkgs["os"] != nil || c.pkgs["fmt"] != nil || c.pkgs["log"] != nil {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for _, d := range file.Decls {
				f, _ := d.(*ast.FuncDecl)
				if f == nil || f.Body == nil {
					continue
				}
				fn, _ := p.Info.Defs[f.Name].(*types.Func)
				if _, selected := c.testExamples[fn]; !selected {
					continue
				}
				if plan := e.planExamplePipe(f.Body); plan != nil {
					if !c.literalNumericProfile() {
						c.bad(plan.launch.Pos(), "stdlib-profile", examplePipeFeature+" requires stock Go 1.26.3 linux/amd64 v1")
					}
					if c.examplePipes == nil {
						c.examplePipes = map[*types.Func]*examplePipePlan{}
					}
					if c.exampleStdoutUses == nil {
						c.exampleStdoutUses = map[*ast.Ident]bool{}
					}
					c.examplePipes[fn] = plan
					if plan.stdout != nil {
						c.exampleStdoutUses[ast.Unparen(plan.stdout.X).(*ast.Ident)] = true
					}
				}
			}
		}
	}
}

func pipeExprCall(s ast.Stmt) *ast.CallExpr {
	e, _ := s.(*ast.ExprStmt)
	if e == nil {
		return nil
	}
	call, _ := ast.Unparen(e.X).(*ast.CallExpr)
	return call
}

func pipeIdentObject(p *Package, x ast.Expr) types.Object {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil
	}
	return p.Info.ObjectOf(id)
}

// The ABI around the rendezvous is deliberately closed. There are no
// arbitrary cross-thread Go values, observers, deferred closes or dynamic
// callbacks admitted here. The Rust producer actually waits for reads.
func (e Emitter) planExamplePipe(body *ast.BlockStmt) *examplePipePlan {
	if len(body.List) < 3 || len(body.List) > 18 {
		return nil
	}
	start, _ := body.List[0].(*ast.AssignStmt)
	if start == nil || start.Tok != token.DEFINE || len(start.Lhs) != 2 || len(start.Rhs) != 1 {
		return nil
	}
	call, _ := ast.Unparen(start.Rhs[0]).(*ast.CallExpr)
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return nil
	}
	ctor := e.c.standardImportedFunc(e.p, call)
	if ctor == nil || ctor.Pkg() == nil || ctor.Pkg().Path() != "io" ||
		ctor.Name() != "Pipe" || ctor.Pkg().Scope().Lookup("Pipe") != ctor {
		return nil
	}
	src, _ := pipeIdentObject(e.p, start.Lhs[0]).(*types.Var)
	sink, _ := pipeIdentObject(e.p, start.Lhs[1]).(*types.Var)
	if src == nil || sink == nil ||
		!exactPipeEndpoint(src.Type(), ctor.Pkg(), "PipeReader") ||
		!exactPipeEndpoint(sink.Type(), ctor.Pkg(), "PipeWriter") {
		return nil
	}
	sig := ctor.Type().(*types.Signature)
	if sig.Recv() != nil || !exactCallSignatureTypes(sig, nil, []types.Type{src.Type(), sink.Type()}) {
		return nil
	}

	goStmt, _ := body.List[1].(*ast.GoStmt)
	if goStmt == nil || len(goStmt.Call.Args) != 0 || goStmt.Call.Ellipsis.IsValid() {
		return nil
	}
	worker, _ := ast.Unparen(goStmt.Call.Fun).(*ast.FuncLit)
	if worker == nil || worker.Body == nil || len(worker.Body.List) < 2 || len(worker.Body.List) > 9 {
		return nil
	}
	wsig, _ := e.p.Info.TypeOf(worker).(*types.Signature)
	if wsig == nil || !exactCallSignatureTypes(wsig, nil, nil) {
		return nil
	}
	ops := worker.Body.List
	if !e.exactExamplePipeWriterClose(pipeExprCall(ops[len(ops)-1]), sink, ctor.Pkg()) {
		return nil
	}
	var chunks []string
	total := 0
	for _, step := range ops[:len(ops)-1] {
		next := pipeExprCall(step)
		if next == nil || len(next.Args) != 2 || next.Ellipsis.IsValid() ||
			pipeIdentObject(e.p, next.Args[0]) != sink {
			return nil
		}
		f := e.c.standardImportedFunc(e.p, next)
		if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Fprint" || !e.exactBufferedExampleFprint(f) {
			return nil
		}
		tv := e.p.Info.Types[next.Args[1]]
		if tv.Value == nil || tv.Value.Kind() != constant.String || !exampleFprintString(tv.Type) {
			return nil
		}
		s := constant.StringVal(tv.Value)
		if len(s) > 4096-total {
			return nil
		}
		total += len(s)
		chunks = append(chunks, s)
	}

	if len(body.List) > 3 {
		reads := e.planExamplePipeDirectReads(body.List[2:], src, ctor.Pkg(), chunks)
		if reads == nil {
			return nil
		}
		return &examplePipePlan{launch: goStmt, chunks: chunks, reads: reads}
	}

	ifStmt, _ := body.List[2].(*ast.IfStmt)
	if ifStmt == nil || ifStmt.Else != nil || len(ifStmt.Body.List) != 1 {
		return nil
	}
	startCopy, _ := ifStmt.Init.(*ast.AssignStmt)
	if startCopy == nil || startCopy.Tok != token.DEFINE || len(startCopy.Lhs) != 2 || len(startCopy.Rhs) != 1 {
		return nil
	}
	blank, _ := ast.Unparen(startCopy.Lhs[0]).(*ast.Ident)
	copyErr, _ := pipeIdentObject(e.p, startCopy.Lhs[1]).(*types.Var)
	copyCall, _ := ast.Unparen(startCopy.Rhs[0]).(*ast.CallExpr)
	if blank == nil || blank.Name != "_" || copyErr == nil || !goError(copyErr.Type()) {
		return nil
	}
	stdout, win, ok := e.exactExamplePipeCopy(copyCall, src, ctor.Pkg())
	if !ok {
		return nil
	}
	cond, _ := ast.Unparen(ifStmt.Cond).(*ast.BinaryExpr)
	if cond == nil || cond.Op != token.NEQ || pipeIdentObject(e.p, cond.X) != copyErr ||
		!e.nilLiteral(cond.Y) {
		return nil
	}
	fatal := e.exactExamplePipeFatal(ifStmt.Body, copyErr)
	if fatal == nil {
		return nil
	}
	return &examplePipePlan{launch: goStmt, stdout: stdout, chunks: chunks, window: win, err: copyErr, fatal: fatal}
}

func (e Emitter) exactExamplePipeFatal(body *ast.BlockStmt, err *types.Var) *ast.ExprStmt {
	if body == nil || len(body.List) != 1 {
		return nil
	}
	fatal, _ := body.List[0].(*ast.ExprStmt)
	end := pipeExprCall(body.List[0])
	if end == nil || end.Ellipsis.IsValid() || len(end.Args) != 1 ||
		pipeIdentObject(e.p, end.Args[0]) != err {
		return nil
	}
	log := e.c.standardImportedFunc(e.p, end)
	if log == nil || log.Pkg().Path() != "log" || log.Name() != "Fatal" || log.Pkg().Scope().Lookup("Fatal") != log {
		return nil
	}
	return fatal
}

func (e Emitter) examplePipeReadWindow(expr ast.Expr) (int64, bool) {
	m, _ := ast.Unparen(expr).(*ast.CallExpr)
	if m == nil || m.Ellipsis.IsValid() || len(m.Args) != 2 ||
		pipeIdentObject(e.p, m.Fun) != types.Universe.Lookup("make") ||
		!types.Identical(e.p.Info.TypeOf(m), types.NewSlice(types.Typ[types.Uint8])) {
		return 0, false
	}
	v := e.p.Info.Types[m.Args[1]].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	n, exact := constant.Int64Val(v)
	return n, exact && n >= 1 && n <= 4096
}

func (e Emitter) exactExamplePipeRead(call *ast.CallExpr, reader *types.Var, pkg *types.Package) (int64, bool) {
	if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return 0, false
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || pipeIdentObject(e.p, sel.X) != reader {
		return 0, false
	}
	s := e.p.Info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 || !types.Identical(s.Recv(), reader.Type()) {
		return 0, false
	}
	f, _ := s.Obj().(*types.Func)
	if f == nil || f.Pkg() != pkg || f.Name() != "Read" {
		return 0, false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() == nil || !exactPipeEndpoint(sig.Recv().Type(), pkg, "PipeReader") || !exactCallSignatureTypes(sig,
		[]types.Type{types.NewSlice(types.Typ[types.Uint8])},
		[]types.Type{types.Typ[types.Int], types.Universe.Lookup("error").Type()}) {
		return 0, false
	}
	return e.examplePipeReadWindow(call.Args[0])
}

func (e Emitter) exactExamplePipeEOF(x ast.Expr, pkg *types.Package) bool {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil {
		return false
	}
	binding, _ := pipeIdentObject(e.p, s.X).(*types.PkgName)
	obj := e.p.Info.Uses[s.Sel]
	return binding != nil && binding.Imported() == pkg && obj != nil &&
		obj == pkg.Scope().Lookup("EOF") && goError(obj.Type())
}

func (e Emitter) exactExamplePipePrintCount(call *ast.CallExpr, n *types.Var) bool {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		pipeIdentObject(e.p, call.Args[0]) != n {
		return false
	}
	f := e.c.standardImportedFunc(e.p, call)
	if f == nil || f.Pkg().Path() != "fmt" || f.Name() != "Println" || f.Pkg().Scope().Lookup("Println") != f {
		return false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || !sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 2 {
		return false
	}
	return types.Identical(sig.Params().At(0).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) && goError(sig.Results().At(1).Type())
}

// The private consumer may instead observe actual direct Read counts.
// Simulate only lengths to prove termination and an eventual EOF. Native
// code still takes counts from the real rendezvous, not from this proof.
func (e Emitter) planExamplePipeDirectReads(tail []ast.Stmt, reader *types.Var, pkg *types.Package, chunks []string) []examplePipeRead {
	var steps []examplePipeRead
	chunk, consumed := 0, 0
	for i, s := range tail {
		cond, _ := s.(*ast.IfStmt)
		if cond == nil {
			return nil
		}
		a, _ := cond.Init.(*ast.AssignStmt)
		okBlock, _ := cond.Else.(*ast.BlockStmt)
		if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 ||
			okBlock == nil || len(okBlock.List) != 1 {
			return nil
		}
		n, _ := pipeIdentObject(e.p, a.Lhs[0]).(*types.Var)
		err, _ := pipeIdentObject(e.p, a.Lhs[1]).(*types.Var)
		read, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		size, exact := e.exactExamplePipeRead(read, reader, pkg)
		compare, _ := ast.Unparen(cond.Cond).(*ast.BinaryExpr)
		if n == nil || err == nil || !types.Identical(n.Type(), types.Typ[types.Int]) ||
			!goError(err.Type()) || !exact || compare == nil || compare.Op != token.NEQ ||
			pipeIdentObject(e.p, compare.X) != err {
			return nil
		}
		eof := i == len(tail)-1
		if eof {
			if !e.exactExamplePipeEOF(compare.Y, pkg) || chunk != len(chunks) {
				return nil
			}
		} else {
			if !e.nilLiteral(compare.Y) || chunk == len(chunks) {
				return nil
			}
			consumed += min(int(size), len(chunks[chunk])-consumed)
			if consumed == len(chunks[chunk]) {
				chunk++
				consumed = 0
			}
		}
		fatal := e.exactExamplePipeFatal(cond.Body, err)
		if fatal == nil || !e.exactExamplePipePrintCount(pipeExprCall(okBlock.List[0]), n) {
			return nil
		}
		steps = append(steps, examplePipeRead{size: size, n: n, err: err, eof: eof, fatal: fatal})
	}
	return steps
}

func exactPipeEndpoint(t types.Type, p *types.Package, n string) bool {
	tn, _ := p.Scope().Lookup(n).(*types.TypeName)
	return tn != nil && types.Identical(t, types.NewPointer(tn.Type()))
}

func (e Emitter) exactExamplePipeWriterClose(call *ast.CallExpr, owner *types.Var, p *types.Package) bool {
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return false
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || pipeIdentObject(e.p, sel.X) != owner {
		return false
	}
	s := e.p.Info.Selections[sel]
	if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 || !types.Identical(s.Recv(), owner.Type()) {
		return false
	}
	f, _ := s.Obj().(*types.Func)
	if f == nil || f.Pkg() != p || f.Name() != "Close" {
		return false
	}
	sig := f.Type().(*types.Signature)
	return sig.Recv() != nil && exactPipeEndpoint(sig.Recv().Type(), p, "PipeWriter") &&
		exactCallSignatureTypes(sig, nil, []types.Type{types.Universe.Lookup("error").Type()})
}

func (e Emitter) exactExamplePipeCopy(call *ast.CallExpr, reader *types.Var, p *types.Package) (*ast.SelectorExpr, int64, bool) {
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) < 2 || len(call.Args) > 3 ||
		pipeIdentObject(e.p, call.Args[1]) != reader {
		return nil, 0, false
	}
	f := e.c.standardImportedFunc(e.p, call)
	if f == nil || f.Pkg() != p || p.Scope().Lookup(f.Name()) != f {
		return nil, 0, false
	}
	ioReader, ioWriter := p.Scope().Lookup("Reader"), p.Scope().Lookup("Writer")
	if ioReader == nil || ioWriter == nil || e.readerKind(ioReader.Type()) != streamReader ||
		e.readerKind(ioWriter.Type()) != streamWriter {
		return nil, 0, false
	}
	params := []types.Type{ioWriter.Type(), ioReader.Type()}
	var window int64
	switch f.Name() {
	case "Copy":
		if len(call.Args) != 2 {
			return nil, 0, false
		}
	case "CopyBuffer":
		if len(call.Args) != 3 {
			return nil, 0, false
		}
		params = append(params, types.NewSlice(types.Typ[types.Uint8]))
		var known bool
		window, known = e.examplePipeReadWindow(call.Args[2])
		if !known {
			return nil, 0, false
		}
	default:
		return nil, 0, false
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || !exactCallSignatureTypes(sig, params,
		[]types.Type{types.Typ[types.Int64], types.Universe.Lookup("error").Type()}) {
		return nil, 0, false
	}
	stdout := e.exactExampleStdout(call.Args[0])
	return stdout, window, stdout != nil
}

func (e Emitter) emitExamplePipe(p *examplePipePlan, ex testExample) string {
	e.example = true
	e.markStreamIO(streamWriter)
	e.c.usesExamplePipe = true
	failure := func(s *ast.ExprStmt) string {
		fatal := e.exampleFatal(s)
		if fatal == "" {
			e.reject(s, "closed pipe still requires the checked original Example failure arm")
		}
		return fatal
	}
	body := "std::thread::scope(|_g_scope| {\n" +
		"let (_g_pipe_in, _g_pipe_out) = crate::go_io::closed_example_pipe::new();\n" +
		"_g_scope.spawn(move || {\n"
	for _, s := range p.chunks {
		body += "_g_pipe_out.write_static(" + rustByteLiteral(s) + ");\n"
	}
	body += "_g_pipe_out.close();\n});\n"
	if len(p.reads) == 0 {
		if p.window > 0 {
			// Go evaluates the original third argument even though File's
			// ReaderFrom wins and its fallback uses different scratch.
			body += fmt.Sprintf("let _g_caller_scratch = crate::go_slice::Slice::<u8>::make(%d, None);\n", p.window)
		}
		err := e.object(p.err, p.err.Name())
		body += "let (_, " + err + ") = crate::go_io::closed_example_pipe::copy_to_stdout(_g_pipe_in);\n" +
			"if " + err + ".is_some() {\n" + failure(p.fatal) + "}\n"
	} else {
		for _, step := range p.reads {
			n, err := e.object(step.n, step.n.Name()), e.object(step.err, step.err.Name())
			check := err + ".is_some()"
			if step.eof {
				check = "!crate::go_io::closed_example_pipe::is_pipe_eof(&" + err + ")"
			}
			body += fmt.Sprintf("{\nlet (%s, %s) = _g_pipe_in.read(crate::go_slice::Slice::<u8>::make(%d, None));\n",
				n, err, step.size) + "if " + check + " {\n" + failure(step.fatal) + "} else {\n" +
				"crate::go_example::append(format!(\"{}\\n\", " + n + ").as_bytes());\n}\n}\n"
		}
	}
	return wrapGoExampleBody(body+"});\n", ex)
}

func (c *Compiler) checkExamplePipeSources() {
	root := filepath.Dir(filepath.Dir(c.pinnedIOPath("io.Pipe")))
	sources := map[string]string{
		"io/io.go":               readAllGoSHA,
		"io/pipe.go":             "75ef56f505592fcffb188bf7660c6ea6abede3f2701b500d6946fa519c37e233",
		"fmt/print.go":           "57250462a0d06d61f124b4530493bcdd150e9de29600bd60347e1c74457ac8a1",
		"os/file.go":             "85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139",
		"os/zero_copy_linux.go":  "6cada0ec33a15bc5be2710cf5404977d774525dc5150071d08f1e05f104c5e61",
		"testing/run_example.go": "eb8b54a7ebab3c437dd5ac67b56fdb4ee11ac2aa6796f5a8ce362730f276ad38",
	}
	for path, want := range sources {
		content, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(path)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(content)) != want {
			fail("stdlib-profile", examplePipeFeature+" requires original Go 1.26.3 "+path)
		}
	}
	receipt := struct {
		Feature string            `json:"feature"`
		Sources map[string]string `json:"go_source_sha256"`
	}{examplePipeFeature, sources}
	raw, err := json.Marshal(receipt)
	if err != nil {
		fail("stdlib-manifest", err.Error())
	}
	c.files["go2rust-example-pipe-profile.json"] = append(raw, '\n')
}

const examplePipeRuntime = `
#[cfg(test)]
pub(crate) mod closed_example_pipe {
    use super::{copy_buffer, eof, is_eof, GError, ReadResult, Reader, Rc, Slice, Str, Writer};
    use std::sync::{Arc, Condvar, Mutex};

    struct Pending {
        bytes: &'static [u8],
        next: usize,
    }

    #[derive(Default)]
    struct State {
        pending: Option<Pending>,
        accepted: usize,
        reader_closed: bool,
        writer_closed: bool,
    }

    #[derive(Default)]
    struct Rendezvous {
        state: Mutex<State>,
        changed: Condvar,
    }

    // The selected Example never aliases the producer handle or sends an
    // Rc-backed Go value between threads. Only immutable stock Go string
    // bytes may cross this narrow native boundary.
    pub(crate) struct PipeIn(Arc<Rendezvous>);
    pub(crate) struct PipeOut(Arc<Rendezvous>);

    std::thread_local! {
        static CLOSED: Rc<Str> = Rc::new(Str::new(b"io: read/write on closed pipe"));
    }

    fn closed_pipe() -> GError {
        CLOSED.with(|err| Some(err.clone()))
    }

    pub(crate) fn new() -> (PipeIn, PipeOut) {
        let pair = Arc::new(Rendezvous::default());
        (PipeIn(pair.clone()), PipeOut(pair))
    }

    impl PipeOut {
        pub(crate) fn write_static(&self, bytes: &'static [u8]) -> (i64, GError) {
            let mut state = self.0.state.lock().unwrap();
            if state.reader_closed || state.writer_closed {
                return (0, closed_pipe());
            }
            // One scoped producer. It cannot offer a second chunk before
            // the current Write receives the reader's final acknowledgement.
            assert!(state.pending.is_none());
            state.accepted = 0;
            state.pending = Some(Pending { bytes, next: 0 });
            self.0.changed.notify_all();
            while state.pending.is_some() && !state.reader_closed && !state.writer_closed {
                state = self.0.changed.wait(state).unwrap();
            }
            let accepted = state.accepted as i64;
            if state.pending.take().is_none() {
                (accepted, None)
            } else {
                (accepted, closed_pipe())
            }
        }

        pub(crate) fn close(&self) {
            let mut state = self.0.state.lock().unwrap();
            state.writer_closed = true;
            self.0.changed.notify_all();
        }
    }

    impl Drop for PipeOut {
        fn drop(&mut self) {
            self.close();
        }
    }

    impl PipeIn {
        pub(crate) fn read(&self, dst: Slice<u8>) -> ReadResult {
            let mut state = self.0.state.lock().unwrap();
            loop {
                if state.reader_closed {
                    return (0, closed_pipe());
                }
                if let Some(pending) = state.pending.as_mut() {
                    let rest = &pending.bytes[pending.next..];
                    let n = rest.len().min(dst.len() as usize);
                    for (i, b) in rest[..n].iter().copied().enumerate() {
                        dst.set(i, b);
                    }
                    pending.next += n;
                    let accepted = pending.next;
                    let complete = accepted == pending.bytes.len();
                    state.accepted = accepted;
                    // Even a zero-length Write needs a Read handshake.
                    // A partial Read keeps a nonempty Write blocked.
                    if complete {
                        state.pending = None;
                        self.0.changed.notify_all();
                    }
                    return (n as i64, None);
                }
                if state.writer_closed {
                    return (0, eof());
                }
                state = self.0.changed.wait(state).unwrap();
            }
        }
    }

    impl Drop for PipeIn {
        fn drop(&mut self) {
            let mut state = self.0.state.lock().unwrap();
            state.reader_closed = true;
            self.0.changed.notify_all();
        }
    }

    pub(crate) fn is_pipe_eof(err: &GError) -> bool {
        is_eof(err)
    }

    pub(crate) fn copy_to_stdout(src: PipeIn) -> (i64, GError) {
        let reader = Reader::from_fn(move |b| src.read(b));
        let sink = Writer::from_fn(|b| {
            let n = b.len();
            b.with_values(crate::go_example::append);
            (n, None)
        });
        // PipeReader has no WriterTo. Stock *os.File.ReadFrom wins even
        // over CopyBuffer's supplied scratch. With no kernel fastpath for
        // PipeReader, genericReadFrom runs Copy with its own default window.
        copy_buffer(sink, reader, Slice::default())
    }
}
`
