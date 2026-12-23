package compiler

import (
	_ "embed"
	"go/ast"
	"go/token"
	"go/types"
)

//go:embed runtime/native_bufio_read_from.rs
var nativeBufioReadFromRuntime []byte

const bufioReadFromFeature = "bufio.Writer.ReadFrom (local bytes.Buffer and strings.Reader)"

type bufioReadFromPlan struct {
	calls        map[*ast.CallExpr]bool
	destinations map[ast.Expr]bool
	usedAt       token.Pos
	sinkUsed     bool
}

// Keys are typed variable identities. A source-visible write or address use
// invalidates the initializer proof for this function's plan.
type bufioReadFromBindingFacts struct {
	initializers map[*types.Var]ast.Expr
	changed      map[*types.Var]bool
}

func (b bufioReadFromBindingFacts) resolveStableArgument(x ast.Expr, v *types.Var) ast.Expr {
	if v == nil {
		return x
	}
	if b.changed[v] {
		return nil
	}
	return b.initializers[v]
}

// Only exact concrete endpoints can use the adapter. They cannot call
// back into translated Go or change the stock ReaderFrom dispatch.
func (c *Compiler) collectNativeBufioReadFrom() {
	if !c.nativeBufioGraph || c.pkgs["bytes"] != nil || c.pkgs["strings"] != nil || c.pkgs["io"] != nil {
		return
	}
	for _, p := range c.pkgs {
		importsBufio := false
		for _, imp := range p.Type.Imports() {
			importsBufio = importsBufio || imp.Path() == "bufio"
		}
		if !importsBufio {
			continue
		}
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				if f, ok := d.(*ast.FuncDecl); ok && f.Body != nil {
					e.collectFunctionBufioReadFrom(f.Body)
				}
			}
		}
	}
}

func (e Emitter) collectFunctionBufioReadFrom(body *ast.BlockStmt) {
	info := e.p.Info
	var calls []*ast.CallExpr
	ast.Inspect(body, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok && e.directBufioReadFrom(call) != nil {
			calls = append(calls, call)
		}
		return true
	})
	if len(calls) == 0 {
		return
	}

	locals := bufioReadFromBindingFacts{
		initializers: map[*types.Var]ast.Expr{},
		changed:      map[*types.Var]bool{},
	}
	zeroBuffers := map[*types.Var]bool{}
	varOf := func(x ast.Expr, definition bool) *types.Var {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return nil
		}
		obj := info.Uses[id]
		if definition {
			obj = info.Defs[id]
		}
		v, _ := obj.(*types.Var)
		return v
	}
	poison := func(x ast.Expr) {
		if v := varOf(x, false); v != nil {
			locals.changed[v] = true
		}
	}
	// Include nested literal bodies here: a capture may assign the same
	// variable even though the caller does not take its address explicitly.
	ast.Inspect(body, func(n ast.Node) bool {
		switch a := n.(type) {
		case *ast.AssignStmt:
			if a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 {
				if v := varOf(a.Lhs[0], true); v != nil {
					locals.initializers[v] = a.Rhs[0]
				}
			}
			for _, x := range a.Lhs {
				poison(x)
			}
		case *ast.ValueSpec:
			if len(a.Names) == 1 && len(a.Values) == 1 {
				if v := varOf(a.Names[0], true); v != nil {
					locals.initializers[v] = a.Values[0]
				}
			}
			if a.Type != nil && len(a.Values) == 0 && e.byteBufferValue(info.TypeOf(a.Type)) {
				for _, id := range a.Names {
					if v := varOf(id, true); v != nil {
						zeroBuffers[v] = true
					}
				}
			}
		case *ast.RangeStmt:
			poison(a.Key)
			poison(a.Value)
		case *ast.UnaryExpr:
			if a.Op == token.AND {
				poison(a.X)
			}
		}
		return true
	})
	ctor := func(x ast.Expr, kind readerKind, pkg string) (*ast.CallExpr, *types.Func) {
		if !e.matchesBufioReadFromEndpointType(info.TypeOf(x), kind) {
			return nil, nil
		}
		x = locals.resolveStableArgument(x, varOf(x, false))
		n, ok := ast.Unparen(x).(*ast.CallExpr)
		if !ok || n.Ellipsis.IsValid() {
			return nil, nil
		}
		f := e.c.standardImportedFunc(e.p, n)
		if f == nil || f.Pkg().Path() != pkg || f.Pkg().Scope().Lookup(f.Name()) != f {
			return nil, nil
		}
		return n, f
	}
	for _, n := range calls {
		dest, f := ctor(e.directBufioReadFrom(n).X, bufferedWriter, "bufio")
		if f == nil || !((f.Name() == "NewWriter" && len(dest.Args) == 1) ||
			(f.Name() == "NewWriterSize" && len(dest.Args) == 2)) {
			continue
		}
		sink := dest.Args[0]
		// Only this constructor argument can carry the buffer identity.
		// An interface local may already have erased it before this call.
		if !e.isConcreteBufioReadFromSink(info.TypeOf(sink)) {
			continue
		}
		sink = locals.resolveStableArgument(sink, varOf(sink, false))
		if sink == nil || !e.directBufioReadFromBuffer(sink, func(x ast.Expr) bool { return zeroBuffers[varOf(x, false)] }) {
			continue
		}
		src, f := ctor(n.Args[0], stringReader, "strings")
		if f == nil || f.Name() != "NewReader" || len(src.Args) != 1 {
			continue
		}
		if e.c.bufioReadFrom == nil {
			e.c.bufioReadFrom = &bufioReadFromPlan{
				calls:        make(map[*ast.CallExpr]bool),
				destinations: make(map[ast.Expr]bool),
			}
		}
		e.c.bufioReadFrom.calls[n] = true
		e.c.bufioReadFrom.destinations[dest.Args[0]] = true
	}
}

func (e Emitter) matchesBufioReadFromEndpointType(t types.Type, want readerKind) bool {
	return e.readerKind(t) == want
}

func (c *Compiler) bufioReadFromCapacityPrivate() bool {
	return !c.usesByteBufferViews && !c.usesSeededByteBuffer && !c.usesOwnedBufferSeed
}

// The shared profile has its own stock ReadFrom growth loop. Do not
// silently replace the private fast append on an observable byte view, or
// broaden the previously out-of-scope seeded buffer graphs.
func (c *Compiler) bufioReadFromPinnedViews() bool {
	return c.usesByteBufferViews && c.heapProfileName == heapMode && c.heapClasses != "" &&
		!c.usesSeededByteBuffer && !c.usesOwnedBufferSeed
}

// isConcreteBufioReadFromSink checks the argument's static type. The caller
// must still prove the local allocation and supported storage runtime.
func (e Emitter) isConcreteBufioReadFromSink(t types.Type) bool {
	return e.matchesBufioReadFromEndpointType(t, byteBuffer)
}

func (e Emitter) directBufioReadFrom(call *ast.CallExpr) *ast.SelectorExpr {
	if call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	m := e.p.Info.Selections[sel]
	if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 || e.readerKind(m.Recv()) != bufferedWriter {
		return nil
	}
	f := m.Obj().(*types.Func)
	if f.Pkg() == nil || f.Pkg().Path() != "bufio" || f.Name() != "ReadFrom" {
		return nil
	}
	return sel
}

func (e Emitter) directBufioReadFromBuffer(x ast.Expr, localZero func(ast.Expr) bool) bool {
	info := e.p.Info
	if !e.isConcreteBufioReadFromSink(info.TypeOf(x)) {
		return false
	}
	switch x := ast.Unparen(x).(type) {
	case *ast.UnaryExpr:
		if x.Op != token.AND {
			return false
		}
		if lit, ok := ast.Unparen(x.X).(*ast.CompositeLit); ok {
			return len(lit.Elts) == 0
		}
		return localZero(x.X)
	case *ast.CallExpr:
		id, ok := ast.Unparen(x.Fun).(*ast.Ident)
		return ok && info.Uses[id] == types.Universe.Lookup("new") &&
			len(x.Args) == 1 && !x.Ellipsis.IsValid() && info.Types[x.Args[0]].IsType()
	}
	return false
}

const bufioReadFromSinkRuntime = `
impl BytesBuffer {
    pub(crate) fn as_read_from_writer(&self) -> Writer {
        self.as_writer().with_identity(self.clone())
    }
}
`

// BytesBuffer has no public backing slices in this graph, and the known
// StringReader does not inspect the destination window. Appending its remaining
// bytes directly has the same live cursor and logical Buffer state as Go's
// optional ReaderFrom path; no callback runs under these private borrows.
const bufioReadFromAppendRuntime = `
impl BytesBuffer {
    pub(crate) fn append_from_string_reader(&self, reader: &StringReader) -> i64 {
        reader.0.with_mut(|src| {
            let remaining = src.remaining();
            let n = remaining.len() as i64;
            if n > 0 {
                self.0.with_mut(|dst| append_buffer_bytes(dst, remaining));
                src.pos += n;
            }
            n
        })
    }
}

#[cfg(test)]
mod read_from_buffer_controls {
    use super::{new_string_reader, BufferedWriter, BytesBuffer, Slice, Str};

    #[test]
    fn readfrom_reuses_consumed_prefix() {
        let dst = BytesBuffer::new();
        dst.0.with_mut(|state| state.data.reserve_exact(8));
        let capacity = dst.0.with(|state| state.data.capacity());
        let (seed, err) = dst.write(Slice::literal(vec![b'a']));
        assert_eq!(seed, 1);
        assert!(err.is_none());

        let writer = BufferedWriter::new_size(dst.as_read_from_writer(), 8);
        let window = Slice::make(3, None);
        for i in 0..8 {
            let reader = new_string_reader(Str::new(b"bcd"));
            let (sent, err) = writer.read_from_string(reader);
            assert_eq!(sent, 3);
            assert!(err.is_none());
            assert_eq!(writer.buffered(), 0);
            let (read, err) = dst.read(window.clone());
            assert_eq!(read, 3);
            assert!(err.is_none());
            let expected = if i == 0 { b"abc" } else { b"dbc" };
            assert!(window.with_bytes(|bytes| bytes == expected.as_slice()));
            assert_eq!(dst.string().bytes(), b"d");
            dst.0.with(|state| {
                assert_eq!(state.data.len() - state.off, 1);
                // A small reserve already accommodates this steady live set.
                assert_eq!(state.data.capacity(), capacity);
            });
        }
    }
}
`

// bytes.Buffer.ReadFrom gives its concrete strings.Reader the full spare
// view after grow(MinRead), including an allocation before the final EOF
// probe. Shared/observable storage cannot use the private one-shot append.
const bufioReadFromViewedRuntime = `
impl BytesBuffer {
    pub(crate) fn append_from_string_reader(&self, reader: &StringReader) -> i64 {
        let mut total = 0i64;
        loop {
            let (start, window) = self.0.with_mut(|dst| {
                // ReadFrom calls grow directly; unlike WriteByte, a
                // fully consumed prefix resets even when reslicing fits.
                if dst.off != 0 && dst.off == dst.data.len() as usize {
                    dst.reset();
                }
                let start = dst.reserve_write(512);
                let end = dst.data.cap() as usize;
                let window = dst.data.view(Some(start), Some(end), None);
                dst.data = dst.data.view(None, Some(start), None);
                (start, window)
            });
            // The exact native StringReader returns only success or EOF.
            // Its read advances the same signed cursor observed by callers.
            let (read, err) = reader.read(window);
            self.0.with_mut(|dst| {
                dst.data = dst.data.view(None, Some(start + read as usize), None);
            });
            total += read;
            if err.is_some() {
                return total;
            }
        }
    }
}
`
