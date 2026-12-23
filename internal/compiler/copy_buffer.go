package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"strings"
)

// The ordinary Copy and CopyBuffer loop is correct only when neither Go optional
// interface dispatch is reachable. We do not silently erase WriterTo or
// ReaderFrom from arbitrary interfaces just because their declared methods
// look like io.Reader/io.Writer.
type copyBufferPlan struct {
	endpoints [2]copyBufferEndpoint
}

type copyBufferEndpoint struct {
	project *copyBufferProjection
	inline  bool
}

type copyBufferProjection struct {
	local  *types.Var
	value  ast.Expr
	target types.Type
}

func (e Emitter) copyBufferFunc(n *ast.CallExpr) *types.Func {
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "io" || f.Pkg().Scope().Lookup(f.Name()) != f || n.Ellipsis.IsValid() {
		return nil
	}
	if f.Name() == "Copy" && len(n.Args) == 2 || f.Name() == "CopyBuffer" && len(n.Args) == 3 {
		return f
	}
	return nil
}

func (c *Compiler) copyDispatchGraphLabel() string {
	if c.hasExplicitCopyBuffer {
		return "proved buffered io.CopyBuffer"
	}
	return "proved buffered io.Copy"
}

func (e Emitter) copyBufferProjection(x ast.Expr) *copyBufferProjection {
	l, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok || len(l.Elts) != 1 {
		return nil
	}
	if _, ok := ast.Unparen(l.Type).(*ast.StructType); !ok {
		return nil
	}
	s, ok := e.p.Info.TypeOf(l).(*types.Struct)
	if !ok || s.NumFields() != 1 || s.Tag(0) != "" || !s.Field(0).Embedded() {
		return nil
	}
	t := s.Field(0).Type()
	if k := e.readerKind(t); k != streamReader && k != streamWriter {
		return nil
	}
	x = l.Elts[0]
	if _, keyed := x.(*ast.KeyValueExpr); keyed {
		return nil
	}
	if v := e.p.Info.TypeOf(x); v == nil || !types.AssignableTo(v, t) {
		return nil
	}
	return &copyBufferProjection{value: x, target: t}
}

// These concrete return types are closed even if the declared return type
// is an interface. Scope the proof to one unchanged direct constructor body;
// it is intentionally not general interprocedural interface type inference.
func concreteCopyBufferReturns(p *Package, out map[*types.Func]types.Type) {
	for _, file := range p.Files {
		for _, decl := range file.Decls {
			f, ok := decl.(*ast.FuncDecl)
			if !ok || f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || len(f.Body.List) != 1 {
				continue
			}
			r, ok := f.Body.List[0].(*ast.ReturnStmt)
			if !ok || len(r.Results) != 1 {
				continue
			}
			ptr, ok := ast.Unparen(r.Results[0]).(*ast.UnaryExpr)
			if !ok || ptr.Op != token.AND {
				continue
			}
			if _, ok := ast.Unparen(ptr.X).(*ast.CompositeLit); !ok {
				continue
			}
			obj, ok := p.Info.Defs[f.Name].(*types.Func)
			if !ok {
				continue
			}
			sig := obj.Type().(*types.Signature)
			if sig.Results().Len() == 1 && types.IsInterface(sig.Results().At(0).Type()) {
				out[obj] = p.Info.TypeOf(ptr)
			}
		}
	}
}

func (c *Compiler) collectCopyBuffer() {
	if c.pkgs["io"] != nil {
		return
	}
	ctors := map[*types.Func]types.Type{}
	for _, p := range c.pkgs {
		concreteCopyBufferReturns(p, ctors)
	}
	for _, p := range c.pkgs {
		importsIO := false
		for _, imported := range p.Type.Imports() {
			importsIO = importsIO || imported.Path() == "io"
		}
		if !importsIO {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			for _, item := range file.Decls {
				f, ok := item.(*ast.FuncDecl)
				if ok && f.Body != nil {
					e.collectFunctionCopyBuffer(f.Body, ctors)
				}
			}
		}
	}
}

func (e Emitter) collectFunctionCopyBuffer(body *ast.BlockStmt, ctors map[*types.Func]types.Type) {
	// Take no action for functions outside this site's exact stock API.
	var calls []*ast.CallExpr
	ast.Inspect(body, func(n ast.Node) bool {
		if _, nested := n.(*ast.FuncLit); nested {
			return false
		}
		if call, ok := n.(*ast.CallExpr); ok && e.copyBufferFunc(call) != nil {
			calls = append(calls, call)
		}
		return true
	})
	if len(calls) == 0 {
		return
	}
	info := e.p.Info
	up := parentNodes(body)
	bindings := map[*types.Var]ast.Expr{}
	written := map[*types.Var]bool{}
	projections := map[*types.Var]*copyBufferProjection{}
	decls := map[*types.Var]*ast.AssignStmt{}
	projectable := map[*ast.Ident]readerKind{}
	t := []readerKind{streamWriter, streamReader}
	for _, call := range calls {
		for i := range t {
			if id, ok := ast.Unparen(call.Args[i]).(*ast.Ident); ok {
				projectable[id] = t[i]
			}
		}
	}
	poison := func(x ast.Expr) {
		if id, ok := ast.Unparen(x).(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok {
				written[v] = true
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch a := n.(type) {
		case *ast.AssignStmt:
			if a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
				if id, ok := a.Lhs[0].(*ast.Ident); ok {
					if v, ok := info.Defs[id].(*types.Var); ok && id.Name != "_" {
						bindings[v] = a.Rhs[0]
						if p := e.copyBufferProjection(a.Rhs[0]); p != nil {
							// Only regular block declarations use the
							// lowered interface-header statement form.
							if _, ok := up[a].(*ast.BlockStmt); ok {
								p.local = v
								projections[v], decls[v] = p, a
							}
						}
					}
				}
			}
			for _, x := range a.Lhs {
				poison(x)
			}
		case *ast.RangeStmt:
			poison(a.Key)
			poison(a.Value)
		case *ast.IncDecStmt:
			poison(a.X)
		case *ast.UnaryExpr:
			if a.Op == token.AND {
				poison(a.X)
			}
		}
		return true
	})
	// A projected record is represented by just its embedded interface
	// header. Reject any other access, identity observation, or escape.
	ast.Inspect(body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			v, _ := info.Uses[id].(*types.Var)
			if p := projections[v]; p != nil && e.readerKind(p.target) != projectable[id] {
				delete(projections, v)
			}
		}
		return true
	})

	c := e.c
	for _, call := range calls {
		plan := &copyBufferPlan{}
		complete := true
		for i, kind := range t {
			x := ast.Unparen(call.Args[i])
			if p := e.copyBufferProjection(x); p != nil && e.readerKind(p.target) == kind {
				plan.endpoints[i] = copyBufferEndpoint{project: p, inline: true}
				continue
			}
			concrete := info.TypeOf(x)
			if id, ok := x.(*ast.Ident); ok {
				v, _ := info.Uses[id].(*types.Var)
				if p := projections[v]; p != nil && !written[v] && e.readerKind(p.target) == kind {
					plan.endpoints[i].project = p
					continue
				}
				if !written[v] && bindings[v] != nil {
					if tp := concreteCopyBufferCall(info, ast.Unparen(bindings[v]), ctors); tp != nil {
						concrete = tp
					}
				}
			}
			if tp := concreteCopyBufferCall(info, x, ctors); tp != nil {
				concrete = tp
			}
			if !plainCopyBufferEndpoint(concrete, i) {
				complete = false
			}
		}
		if !complete {
			continue
		}
		if c.copyBufferCalls == nil {
			c.copyBufferCalls = map[*ast.CallExpr]*copyBufferPlan{}
			c.copyBufferDecls = map[*ast.AssignStmt]*copyBufferProjection{}
		}
		c.copyBufferCalls[call] = plan
		c.hasExplicitCopyBuffer = c.hasExplicitCopyBuffer || len(call.Args) == 3
		for _, p := range plan.endpoints {
			if p.project != nil && !p.inline {
				c.copyBufferDecls[decls[p.project.local]] = p.project
			}
		}
	}
}

func concreteCopyBufferCall(info *types.Info, x ast.Expr, ctors map[*types.Func]types.Type) types.Type {
	n, ok := x.(*ast.CallExpr)
	if !ok {
		return nil
	}
	switch fn := ast.Unparen(n.Fun).(type) {
	case *ast.Ident:
		f, _ := info.Uses[fn].(*types.Func)
		return ctors[f]
	case *ast.SelectorExpr:
		if info.Selections[fn] == nil {
			f, _ := info.Uses[fn.Sel].(*types.Func)
			return ctors[f]
		}
	}
	return nil
}

func plainCopyBufferEndpoint(t types.Type, i int) bool {
	if t == nil || types.IsInterface(t) {
		return false
	}
	optional := "ReadFrom"
	if i == 1 {
		optional = "WriteTo"
		// LimitedReader changes the nil-buffer size even if it has no
		// WriterTo method. Do not claim that special case yet.
		if ptr, ok := types.Unalias(t).(*types.Pointer); ok {
			if n, ok := types.Unalias(ptr.Elem()).(*types.Named); ok && n.Obj().Pkg() != nil &&
				n.Obj().Pkg().Path() == "io" && n.Obj().Name() == "LimitedReader" {
				return false
			}
		}
	}
	m, _, _ := types.LookupFieldOrMethod(t, false, nil, optional)
	return m == nil
}

func (e Emitter) emitCopyBuffer(n *ast.CallExpr, f *types.Func) string {
	plan := e.c.copyBufferCalls[n]
	if plan == nil {
		e.reject(n, "io."+f.Name()+" requires endpoints proved free of WriterTo and ReaderFrom dispatch; opaque interface and LimitedReader are not lowered")
	}
	sig := f.Type().(*types.Signature)
	operands := append([]ast.Expr(nil), n.Args...)
	for i, end := range plan.endpoints {
		if end.inline {
			operands[i] = end.project.value
		}
	}
	e.checkSiblingTrapOrder(operands, "io."+f.Name()+" arguments mix calls with potentially trapping operands")
	args := make([]string, len(operands))
	for i, a := range operands {
		if i < 2 {
			if p := plan.endpoints[i].project; p != nil && !plan.endpoints[i].inline {
				args[i] = "(" + e.object(p.local, p.local.Name()) + ").clone()"
				continue
			}
		}
		args[i] = e.eval(a, sig.Params().At(i).Type())
	}
	if f.Name() == "Copy" {
		// Go io.Copy is exactly copyBuffer(dst, src, nil) after the
		// already-proved absence of both optional dispatch methods.
		args = append(args, "crate::go_slice::Slice::<u8>::default()")
		e.c.usesPlainCopy = true
	} else {
		e.c.usesCopyBuffer = true
	}
	e.c.usesShortWrite = true
	e.markStreamIO(streamWriter)
	return "crate::go_io::copy_buffer(" + strings.Join(args, ", ") + ")"
}

func (c *Compiler) appendCopyBuffer(rt []byte, provided []string) ([]byte, []string) {
	if c.usesShortWrite {
		provided = append(provided, "io.ErrShortWrite")
	}
	if c.usesShortWrite || c.usesExampleSectionReaderCopy || c.usesExamplePipe {
		rt = append(rt, shortWriteRuntime...)
	}
	limited := c.stockLimitedCopyNeeded()
	if !c.usesCopyBuffer && !c.usesPlainCopy && !c.usesExampleSectionReaderCopy && !c.usesExamplePipe && !limited {
		return rt, provided
	}
	rt = append(rt, copyBufferRuntime...)
	api := "io.Copy"
	if c.usesCopyBuffer {
		api = "io.CopyBuffer"
	} else if limited {
		api = "io.CopyN/LimitedReader"
	}
	path := c.pinnedIOPath(api)
	source, err := os.ReadFile(path)
	if err != nil || !isPinnedIOSource(source) {
		fail("stdlib-profile", api+" requires pinned Go 1.26.3 io/io.go")
	}
	if c.usesCopyBuffer {
		provided = append(provided, "io.CopyBuffer (proved ordinary buffered dispatch)")
		c.files["go2rust-copybuffer-profile.json"] = []byte(fmt.Sprintf("{\"source\":\"io/io.go\",\"sha256\":\"%s\",\"dispatch\":\"plain-buffered\"}\n", readAllGoSHA))
	}
	if c.usesPlainCopy {
		provided = append(provided, "io.Copy (proved ordinary buffered dispatch)")
		c.files["go2rust-copy-profile.json"] = []byte(fmt.Sprintf("{\"source\":\"io/io.go\",\"sha256\":\"%s\",\"dispatch\":\"plain-default-buffer\"}\n", readAllGoSHA))
	}
	if c.usesExampleSectionReaderCopy {
		c.checkExampleSectionReaderCopySources()
		rt = append(rt, exampleSectionReaderCopyRuntime...)
		provided = append(provided, exampleSectionCopyFeature)
	}
	if c.usesExamplePipe {
		if c.usesErrorValues() {
			fail("stdlib-profile", examplePipeFeature+" requires the builtin error identity profile")
		}
		c.checkExamplePipeSources()
		rt = append(rt, examplePipeRuntime...)
		provided = append(provided, examplePipeFeature)
	}
	return rt, provided
}

const shortWriteRuntime = `
std::thread_local! {
    static SHORT_WRITE: Rc<Str> = Rc::new(Str::new(b"short write"));
}
pub fn short_write() -> GError {
    SHORT_WRITE.with(|e| Some(e.clone()))
}
`

const copyBufferRuntime = `
std::thread_local! {
    static INVALID_WRITE: Rc<Str> = Rc::new(Str::new(b"invalid write result"));
}

// Go's ordinary copyBuffer loop. Slice headers share backing and no
// dynamic backing borrow may span a translated Reader or Writer callback.
pub fn copy_buffer(dst: Writer, src: Reader, mut buf: Slice<u8>) -> (i64, GError) {
    assert!(buf.is_nil() || buf.len() != 0, "empty buffer in CopyBuffer");
    if buf.is_nil() {
        buf = Slice::make(32 * 1024, None);
    }
    let mut written = 0i64;
    loop {
        let (nr, read_err) = src.read(buf.clone());
        if nr > 0 {
            let hi = usize::try_from(nr).expect("slice bound out of range");
            let (mut nw, mut write_err) = dst.write(buf.view(Some(0), Some(hi), None));
            if nw < 0 || nr < nw {
                nw = 0;
                if write_err.is_none() {
                    write_err = INVALID_WRITE.with(|e| Some(e.clone()));
                }
            }
            written = written.wrapping_add(nw);
            if write_err.is_some() {
                return (written, write_err);
            }
            if nr != nw {
                return (written, short_write());
            }
        }
        if read_err.is_some() {
            return (written, if is_eof(&read_err) { None } else { read_err });
        }
    }
}
`
