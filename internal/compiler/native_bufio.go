package compiler

import (
	_ "embed"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

//go:embed runtime/native_bufio.rs
var nativeBufioRuntime []byte

func (c *Compiler) collectNativeBufioGraph() {
	if c.pkgs["bufio"] != nil {
		return
	}
	for _, p := range c.pkgs {
		for _, f := range p.Files {
			for _, im := range f.Imports {
				var o types.Object
				if im.Name != nil {
					o = p.Info.Defs[im.Name]
				} else {
					o = p.Info.Implicits[im]
				}
				if q, ok := o.(*types.PkgName); ok && q.Imported().Path() == "bufio" {
					c.nativeBufioGraph = true
					return
				}
			}
		}
	}
}

func (e Emitter) emitBufioConstructor(call *ast.CallExpr, fn *types.Func) string {
	sig := fn.Type().(*types.Signature)
	var kind readerKind
	var dst string
	switch fn.Name() {
	case "NewReader", "NewReaderSize":
		kind = bufferedReader
		dst = "BufferedReader"
	case "NewWriter", "NewWriterSize":
		kind = bufferedWriter
		dst = "BufferedWriter"
	default:
		e.reject(call, "unsupported exact bufio constructor")
	}
	if e.c.pkgs["bufio"] != nil || fn.Pkg() == nil || fn.Pkg().Path() != "bufio" || sig.Recv() != nil ||
		fn.Pkg().Scope().Lookup(fn.Name()) != fn || sig.Results().Len() != 1 || e.readerKind(sig.Results().At(0).Type()) != kind ||
		sig.Variadic() || len(call.Args) != sig.Params().Len() || call.Ellipsis.IsValid() {
		e.reject(call, "non-stock or unsupported bufio constructor shape")
	}
	method := "new"
	if strings.HasSuffix(fn.Name(), "Size") {
		method = "new_size"
	}
	e.markStreamIO(kind)
	return "crate::go_io::" + dst + "::" + method + "(" + e.readerCallArgs(call, sig) + ")"
}

func (c *Compiler) emitNativeBufio(io []byte, top *strings.Builder) []byte {
	if !c.usesNativeBufio {
		return io
	}
	var first token.Pos
	for owner, at := range c.localIOBoxes {
		// Pure constructors and scalar leaf bridge states cannot take an
		// enclosing buffered owner back into themselves.
		if !ioLeafReceiver(owner) && (!first.IsValid() || at < first) {
			first = at
		}
	}
	if first.IsValid() {
		c.bad(first, "unsupported", "native bufio local callbacks require leaf-owned I/O receivers")
	}
	// Match the I/O runtime's complete ABI predicate, including wrapping,
	// Base64 errors, and record errors, not just named tagged errors.
	if c.usesErrorValues() && !c.nativeBufioLiveJSONIdentity() {
		fail("stdlib-profile", "native bufio requires the current builtin error identity profile")
	}
	top.WriteString("pub mod go_native_bufio;\n")
	native := c.bufferedByteReaderAdapter()
	if c.nativeBufioLiveJSONIdentity() {
		native = nativeBufioTaggedSingletons(native)
	}
	if c.usesBufferedReadRune {
		c.checkBufferedReadRuneSource()
		native = append(append([]byte(nil), native...), []byte(bufferedReadRuneRuntime)...)
	}
	if c.usesBufferedAvailableBuffer {
		c.checkBufferedAvailableBufferSource()
		native = append(append([]byte(nil), native...), []byte(bufferedAvailableBufferRuntime)...)
	}
	if p := c.bufioReadFrom; p != nil && p.usedAt.IsValid() {
		native = append(append([]byte(nil), native...), nativeBufioReadFromRuntime...)
	}
	if q := c.stockExternalUnit; q != nil && q.bufioConstruction != nil && q.bufioConstruction.peek != nil {
		if c.usesErrorValues() {
			fail("stdlib-profile", "the proved stock Peek root requires builtin error identity")
		}
		native = append(append([]byte(nil), native...), []byte(stockBufioPeekNative)...)
	}
	if q := c.stockExternalUnit; q != nil && q.bufioConstruction != nil && q.bufioConstruction.readLine != nil {
		if c.usesErrorValues() {
			fail("stdlib-profile", "the proved stock ReadLine roots require builtin error identity")
		}
		native = append(append([]byte(nil), native...), []byte(stockBufioReadLineNative)...)
		if q.bufioConstruction.lineFixture != nil {
			native = append(native, []byte(stockBufioLineFixtureNative)...)
		}
	}
	c.files["src/go_native_bufio.rs"] = native
	// Buffer wrappers round-trip identity through the exact io interface
	// only when this adapter is used. Do not perturb established io output.
	runtime := string(io)
	for _, shape := range []struct{ kind, result string }{{"Reader", "ReadResult"}, {"Writer", "WriteResult"}} {
		before := "pub struct " + shape.kind + "(Option<Rc<dyn Fn(Slice<u8>) -> " + shape.result + ">>);"
		after := "pub struct " + shape.kind + "(Option<Rc<dyn Fn(Slice<u8>) -> " + shape.result + ">>, Option<Rc<dyn std::any::Any>>);"
		if strings.Count(runtime, before) != 1 {
			fail("stdlib-profile", "native bufio could not identify "+shape.kind+" IO runtime")
		}
		runtime = strings.Replace(runtime, before, after, 1)
		before = "impl " + shape.kind + " {\n    pub fn from_fn(f: impl Fn(Slice<u8>) -> " + shape.result + " + 'static) -> Self {\n        Self(Some(Rc::new(f)))"
		after = "impl " + shape.kind + " {\n    pub(crate) fn with_identity<T: 'static>(mut self, value: T) -> Self { self.1=Some(Rc::new(value)); self }\n    pub(crate) fn identity<T: 'static>(&self) -> Option<&T> { self.1.as_ref()?.downcast_ref() }\n    pub fn from_fn(f: impl Fn(Slice<u8>) -> " + shape.result + " + 'static) -> Self {\n        Self(Some(Rc::new(f)), None)"
		if strings.Count(runtime, before) != 1 {
			fail("stdlib-profile", "native bufio could not identify "+shape.kind+" constructor")
		}
		runtime = strings.Replace(runtime, before, after, 1)
	}
	return []byte(runtime + "\npub use crate::go_native_bufio::{BufferedReader,BufferedWriter};\n")
}

// The first shared error ABI admits live v1 file decoding with ordinary
// buffered I/O. Other tagged/error/capability combinations remain fenced
// until their exact extra runtime fragments are independently qualified.
func (c *Compiler) nativeBufioLiveJSONIdentity() bool {
	return c.usesNativeBufio && len(c.jsonV1StdinImports) != 0 &&
		!c.hasTaggedErrors() && !c.wrappedErrorOrder && c.base64Error == nil &&
		len(c.recordErrorCalls) == 0 && !c.byteReaderCapability &&
		!c.usesBufferedReadRune && !c.usesBufferedAvailableBuffer && !c.usesBufferedScanner &&
		(c.bufioReadFrom == nil || !c.bufioReadFrom.usedAt.IsValid())
}

func nativeBufioTaggedSingletons(runtime []byte) []byte {
	src := string(runtime)
	for _, name := range []string{"BUFFER_FULL", "NO_PROGRESS"} {
		old := name + ".with(|x| Some(x.clone()))"
		src = replaceJSONV1Live(src, old, name+".with(|x| Some(crate::go_error::Value::Text(x.clone())))")
	}
	return []byte(src)
}
