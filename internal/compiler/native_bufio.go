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
	if c.usesBufferedReadString {
		c.checkBufferedReadStringSource()
		native = append(append([]byte(nil), native...), c.bufferedReadStringSource()...)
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
		if shape.kind == "Writer" && c.usesBorrowedProcessOutput() {
			// The checked output bridge already added a concrete identity
			// slot. Use the same single nominal table as BufferedWriter;
			// a wrapper never becomes a File by forwarding its writes.
			runtime = nativeBufioBorrowedOutputWriter(runtime)
			continue
		}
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
func nativeBufioBorrowedOutputWriter(source string) string {
	source = replaceJSONV1Live(source,
		"pub struct Writer(Option<Rc<dyn Fn(Slice<u8>) -> WriteResult>>, Option<crate::go_borrowed_process_output::OutputFile>);",
		"pub struct Writer(Option<Rc<dyn Fn(Slice<u8>) -> WriteResult>>, Option<Rc<dyn std::any::Any>>);")
	source = replaceJSONV1Live(source,
		"        Self(Some(Rc::new(move |bytes| live.write_go(bytes))), Some(file))",
		"        Self::from_fn(move |bytes| live.write_go(bytes)).with_identity(file)")
	source = replaceJSONV1Live(source,
		"    pub(crate) fn checked_borrowed_output(&self) -> Option<crate::go_borrowed_process_output::OutputFile> {\n        self.1.clone()",
		"    pub(crate) fn checked_borrowed_output(&self) -> Option<crate::go_borrowed_process_output::OutputFile> {\n        self.identity::<crate::go_borrowed_process_output::OutputFile>().cloned()")
	return source + "\nimpl Writer {\n" +
		"    pub(crate) fn with_identity<T: 'static>(mut self, value: T) -> Self { self.1 = Some(Rc::new(value)); self }\n" +
		"    pub(crate) fn identity<T: 'static>(&self) -> Option<&T> { self.1.as_ref()?.downcast_ref() }\n}\n"
}

func (c *Compiler) nativeBufioLiveJSONIdentity() bool {
	legacy := len(c.jsonV1StdinImports) != 0 && !c.hasTaggedErrors()
	logical := c.liveLogicalInput != nil && c.borrowedProcessIO != nil &&
		c.liveLogicalInput.init != nil && c.closedPackageInit == c.liveLogicalInput.init
	// In the checked command, bufio's queue holds the same opaque
	// tagged status as its Reader. The two native singleton operations
	// still allocate no replacement tag, even with nominal app errors.
	return c.usesNativeBufio && (legacy || logical) &&
		!c.wrappedErrorOrder && c.base64Error == nil &&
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
