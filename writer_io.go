package main

import (
	"go/ast"
	"go/types"
)

func (kind readerKind) isWriter() bool {
	return kind == streamWriter || kind == streamWriteCloser
}

// Boxing a supported local pointer retains the pointer itself, not a copy
// of its pointee. Each operation goes back through the original compiled Go
// method. In particular, a nil pointer is still a non-nil interface and its
// method can choose to handle nil. Do not promote or synthesize a method.
func (e Emitter) boxLocalIO(x ast.Expr, want types.Type, from types.Type, kind readerKind) (string, bool) {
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
	pointer := e.eval(x, nil)
	prefix := "{ let _g_io_ptr = " + pointer + "; "
	wrap := "crate::go_io::" + string(kind)
	e.c.usesReaderIO = true
	if kind.isWriter() {
		e.c.usesWriterIO = true
	}
	switch kind {
	case streamReader:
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
