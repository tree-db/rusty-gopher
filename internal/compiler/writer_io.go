package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

func (kind readerKind) isWriter() bool {
	return kind == streamWriter || kind == streamWriteCloser || kind == bufferedWriter
}

// Boxing a supported local pointer retains the pointer itself, not a copy
// of its pointee. Each operation goes back through the original compiled Go
// method. In particular, a nil pointer is still a non-nil interface and its
// method can choose to handle nil. Do not promote or synthesize a method.
func (e Emitter) boxLocalIO(x ast.Expr, want types.Type, from types.Type, kind readerKind) (string, bool) {
	if kind == streamReadCloser {
		return e.boxLocalReadCloser(x, want, from)
	}
	switch kind {
	case streamReader, streamWriter, streamWriteCloser:
	default:
		return "", false
	}
	el := e.ptrElem(from)
	if el == nil {
		return "", false
	}
	if _, ok := el.Underlying().(*types.Struct); !ok {
		return "", false
	}
	iface, ok := want.Underlying().(*types.Interface)
	if !ok || !types.Implements(from, iface) {
		return "", false
	}
	set := types.NewMethodSet(from)
	meth := func(method string) string {
		sel := set.Lookup(nil, method)
		if sel == nil || len(sel.Index()) != 1 {
			e.reject(x, "I/O bridge requires a direct pointer-receiver method")
		}
		fn := sel.Obj().(*types.Func)
		if !types.Identical(from, fn.Type().(*types.Signature).Recv().Type()) {
			e.reject(x, "I/O bridge requires a direct pointer-receiver method")
		}
		return e.receiverType(el, x) + "::" + name(fn.Name())
	}
	e.c.noteLocalIOBox(el, x.Pos())
	pointer := e.eval(x, nil)
	prefix := "{ let _g_io_ptr = " + pointer + "; "
	wrap := "crate::go_io::" + string(kind)
	e.c.usesReaderIO = true
	if kind.isWriter() {
		e.c.usesWriterIO = true
	}
	switch kind {
	case streamReader:
		if e.c.byteReaderCapability && directStockReaderByteMethod(from) {
			e.markStreamIO(streamByteReader)
			return prefix + "let _g_byte_ptr = _g_io_ptr.clone(); " + wrap +
				"::from_fn(move |_g_io_buf| " + meth("Read") + "(_g_io_ptr.clone(), _g_io_buf))" +
				".with_identity(crate::go_io::ByteReader::from_read_byte(move || " + meth("ReadByte") + "(_g_byte_ptr.clone()))) }", true
		}
		return prefix + wrap + "::from_fn(move |_g_io_buf| " + meth("Read") + "(_g_io_ptr.clone(), _g_io_buf)) }", true
	case streamWriter:
		return prefix + wrap + "::from_fn(move |_g_io_buf| " + meth("Write") + "(_g_io_ptr.clone(), _g_io_buf)) }", true
	case streamWriteCloser:
		return prefix + "let _g_io_write_ptr = _g_io_ptr.clone(); " + wrap + "::from_fns(" +
			"move |_g_io_buf| " + meth("Write") + "(_g_io_write_ptr.clone(), _g_io_buf), " +
			"move || " + meth("Close") + "(_g_io_ptr.clone())) }", true
	}
	return "", false
}

// Supported I/O record fields are opaque and cloneable. Don't derive Rust
// equality/debug on those records or on containing records: that could either
// require unsupported closure traits or suggest Go interface equality.
func (e Emitter) recordHasIO(t types.Type) bool {
	if t == nil {
		return false
	}
	if e.readerKind(t) != noReader {
		return true
	}
	switch t := t.Underlying().(type) {
	case *types.Struct:
		for i := 0; i < t.NumFields(); i++ {
			if e.recordHasIO(t.Field(i).Type()) {
				return true
			}
		}
	case *types.Array:
		return e.recordHasIO(t.Elem())
	}
	return false
}

// Boxed local I/O values retain their receiver. Keep edges to such
// receivers constructor-initialized unless a single exact Reader or Writer
// field store is certified by the whole-graph leaf-box check.
// Go can collect cycles of these edges, whereas the Rust Rc model cannot.
func (e Emitter) checkIOOwnershipStores(root ast.Node) {
	// Only exact admitted I/O interfaces can hold a boxed callback. Do
	// not follow raw pointers here: copying one doesn't update its pointee.
	hasIO := func(t types.Type) bool {
		seen := map[types.Type]bool{}
		var visit func(types.Type) bool
		visit = func(t types.Type) bool {
			t = types.Unalias(e.actualType(t))
			if t == nil || seen[t] {
				return false
			}
			seen[t] = true
			switch e.readerKind(t) {
			case streamByteReader:
				return e.c.byteReaderCapability
			case streamReader, offsetReader, streamWriter, streamReadCloser, streamWriteCloser, bufferedReader, bufferedWriter:
				return true
			}
			switch x := t.Underlying().(type) {
			case *types.Struct:
				for i := 0; i < x.NumFields(); i++ {
					if visit(x.Field(i).Type()) {
						return true
					}
				}
			case *types.Slice:
				return visit(x.Elem())
			case *types.Array:
				return visit(x.Elem())
			case *types.Map:
				return visit(x.Key()) || visit(x.Elem())
			}
			return false
		}
		return visit(t)
	}
	destination := func(x ast.Expr, declare, allowDirectField bool) {
		if x == nil {
			return
		}
		if id, ok := ast.Unparen(x).(*ast.Ident); ok {
			if id.Name == "_" || (declare && e.p.Info.Defs[id] != nil) {
				return
			}
			// Rebinding an unaddressed local (or its value header) does
			// not write into a shared record, array or container element.
			if e.globalVar(id) == nil && e.slotVar(id) == nil && e.arraySlotVar(id) == nil {
				return
			}
		}
		if allowDirectField && e.mutableDirectIOField(x) {
			e.c.noteMutableIOField(x.Pos())
			return
		}
		if hasIO(e.p.Info.TypeOf(x)) {
			e.reject(x, "I/O interface fields require constructor initialization; shared field or aggregate stores can form ownership cycles")
		}
	}
	ast.Inspect(root, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.AssignStmt:
			for _, lhs := range x.Lhs {
				destination(lhs, x.Tok == token.DEFINE, x.Tok == token.ASSIGN && len(x.Lhs) == 1 && len(x.Rhs) == 1)
			}
		case *ast.RangeStmt:
			destination(x.Key, x.Tok == token.DEFINE, false)
			destination(x.Value, x.Tok == token.DEFINE, false)
		}
		return true
	})
}

func (c *Compiler) emitWriterIO(runtime []byte, provided []string) ([]byte, []string) {
	if !c.usesWriterIO {
		return runtime, provided
	}
	return append(runtime, []byte(writerRuntime)...),
		append(provided, "io.Writer and io.WriteCloser (exact interfaces)")
}

const writerRuntime = `
pub type WriteResult = (i64, GError);

#[derive(Clone, Default)]
pub struct Writer(Option<Rc<dyn Fn(Slice<u8>) -> WriteResult>>);

impl Writer {
    pub fn from_fn(f: impl Fn(Slice<u8>) -> WriteResult + 'static) -> Self {
        Self(Some(Rc::new(f)))
    }

    pub fn is_nil(&self) -> bool {
        self.0.is_none()
    }

    pub fn write(&self, buf: Slice<u8>) -> WriteResult {
        (self.0.as_ref().expect("nil Go io.Writer"))(buf)
    }
}

#[derive(Clone, Default)]
pub struct WriteCloser {
    writer: Writer,
    close_fn: Option<Rc<dyn Fn() -> GError>>,
}

impl WriteCloser {
    pub fn from_fns(
        write: impl Fn(Slice<u8>) -> WriteResult + 'static,
        close: impl Fn() -> GError + 'static,
    ) -> Self {
        Self { writer: Writer::from_fn(write), close_fn: Some(Rc::new(close)) }
    }

    pub fn as_writer(&self) -> Writer {
        self.writer.clone()
    }

    pub fn is_nil(&self) -> bool {
        self.close_fn.is_none()
    }

    pub fn write(&self, buf: Slice<u8>) -> WriteResult {
        if self.is_nil() {
            panic!("nil Go io.WriteCloser");
        }
        self.writer.write(buf)
    }

    pub fn close(&self) -> GError {
        // Cloning a handle never starts a separate stream. Close forwards to
        // the same receiver and does not impose a new closed flag of its own.
        (self.close_fn.as_ref().expect("nil Go io.WriteCloser"))()
    }
}
`
