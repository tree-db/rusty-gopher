package compiler

import (
	"go/ast"
	"go/types"
)

const streamReadCloser readerKind = "ReadCloser"
const localReadCloserFeature = "io.ReadCloser (direct local leaf receivers, Reader view and Close)"

func exactReadCloserType(t types.Type) *types.Named {
	n, ok := types.Unalias(t).(*types.Named)
	if !ok || n.Obj().Name() != "ReadCloser" {
		return nil
	}
	pkg := n.Obj().Pkg()
	if pkg == nil || pkg.Path() != "io" || pkg.Scope().Lookup("ReadCloser") != n.Obj() {
		return nil
	}
	iface, ok := n.Underlying().(*types.Interface)
	if !ok || iface.Complete().NumMethods() != 2 {
		return nil
	}
	return n
}

// Keep the concrete dynamic value representable after upcasting to io.Reader.
// In particular a receiver advertising ReadByte or WriterTo must not silently
// lose that behavior. Interface-valued fields or promoted/value-receiver
// methods also do not enter this local ownership bridge.
func localReadCloserTargets(from, want types.Type, owner *types.Package) (read, close *types.Func, ok bool) {
	ptr, ok := types.Unalias(from).(*types.Pointer)
	if !ok {
		return nil, nil, false
	}
	elem, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok || owner == nil || elem.Obj().Pkg() != owner || elem.TypeArgs().Len() != 0 {
		return nil, nil, false
	}
	if _, ok := elem.Underlying().(*types.Struct); !ok || !ioLeafReceiver(elem) {
		return nil, nil, false
	}
	target := exactReadCloserType(want)
	if target == nil || !types.Implements(ptr, target.Underlying().(*types.Interface)) {
		return nil, nil, false
	}
	set := types.NewMethodSet(ptr)
	for i := 0; i < set.Len(); i++ {
		sel := set.At(i)
		fn, ok := sel.Obj().(*types.Func)
		if !ok {
			return nil, nil, false
		}
		if !fn.Exported() {
			continue
		}
		sig, ok := fn.Type().(*types.Signature)
		if !ok || sig.Recv() == nil || len(sel.Index()) != 1 ||
			!types.Identical(sig.Recv().Type(), ptr) {
			return nil, nil, false
		}
		switch fn.Name() {
		case "Read":
			read = fn
		case "Close":
			close = fn
		default:
			return nil, nil, false
		}
	}
	return read, close, read != nil && close != nil
}

func (e Emitter) boxLocalReadCloser(x ast.Expr, want, from types.Type) (string, bool) {
	read, close, ok := localReadCloserTargets(from, want, e.p.Type)
	if !ok {
		return "", false
	}
	elem := e.ptrElem(from)
	if elem == nil {
		return "", false
	}
	e.c.noteLocalIOBox(elem, x.Pos())
	e.markStreamIO(streamReadCloser)
	receiver := e.receiverType(elem, x)
	pointer := e.eval(x, nil)
	// Snapshot the pointer once; both closures dispatch on that same object.
	return "{ let _g_io_ptr = " + pointer + "; let _g_io_read_ptr = _g_io_ptr.clone(); " +
		"crate::go_io::ReadCloser::from_fns(move |_g_io_buf| " + receiver + "::" + name(read.Name()) +
		"(_g_io_read_ptr.clone(), _g_io_buf), move || " + receiver + "::" + name(close.Name()) +
		"(_g_io_ptr.clone())) }", true
}

// ReadCloser embeds Reader and Closer. Test method identity against the
// canonical flattened interface, rather than a promoted struct or spelling.
func readCloserDirectMethod(sel *types.Selection) string {
	if sel == nil || sel.Kind() != types.MethodVal {
		return ""
	}
	recv := exactReadCloserType(sel.Recv())
	if recv == nil {
		return ""
	}
	fn, ok := sel.Obj().(*types.Func)
	if !ok || fn.Pkg() != recv.Obj().Pkg() {
		return ""
	}
	method := types.NewMethodSet(recv).Lookup(nil, fn.Name())
	if method == nil || method.Obj() != fn {
		return ""
	}
	switch fn.Name() {
	case "Read":
		return "read"
	case "Close":
		return "close"
	}
	return ""
}

func (e Emitter) emitLocalReadCloserMethod(call *ast.CallExpr, receiver ast.Expr, sel *types.Selection) string {
	method := readCloserDirectMethod(sel)
	if method == "" {
		e.reject(call, "io.ReadCloser requires a direct stock Read or Close call")
	}
	e.markStreamIO(streamReadCloser)
	return e.emitStreamMethodCall(call, receiver, sel.Obj().Type().(*types.Signature), method)
}

func (c *Compiler) appendLocalReadCloserIO(rt []byte, provided []string) ([]byte, []string) {
	if !c.usesReadCloserIO {
		return rt, provided
	}
	return append(rt, []byte(localReadCloserRuntime)...), append(provided, localReadCloserFeature)
}

const localReadCloserRuntime = `
#[derive(Clone, Default)]
pub struct ReadCloser {
    reader: Reader,
    close_fn: Option<Rc<dyn Fn() -> GError>>,
}

impl ReadCloser {
    pub(crate) fn from_fns(
        read: impl Fn(Slice<u8>) -> ReadResult + 'static,
        close: impl Fn() -> GError + 'static,
    ) -> Self {
        Self { reader: Reader::from_fn(read), close_fn: Some(Rc::new(close)) }
    }

    pub fn is_nil(&self) -> bool {
        self.close_fn.is_none()
    }

    pub(crate) fn as_reader(&self) -> Reader {
        self.reader.clone()
    }

    pub fn read(&self, buf: Slice<u8>) -> ReadResult {
        self.reader.read(buf)
    }

    pub fn close(&self) -> GError {
        // Forward Close, don't implicitly close on clone or drop, and don't
        // invent a closed flag that the Go receiver itself does not keep.
        (self.close_fn.as_ref().expect("nil Go io.ReadCloser"))()
    }
}
`
