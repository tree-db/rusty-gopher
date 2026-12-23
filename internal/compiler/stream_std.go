package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

func (e Emitter) markStreamIO(kind readerKind) {
	e.c.usesReaderIO = true
	if kind.isWriter() || kind == byteBuffer || kind == stringBuilder {
		e.c.usesWriterIO = true
	}
	switch kind {
	case bufferedReader, bufferedWriter:
		e.c.usesNativeBufio,e.c.usesShortWrite,e.c.usesWriterIO=true,true,true
	case bufferedScanner:
		e.c.usesBufferedScanner = true
	case streamByteReader:
		e.c.usesByteReader = true
	case byteBuffer:
		e.c.usesByteBuffer = true
	case stringBuilder:
		e.c.usesStringBuilder = true
	case stringReader:
		e.c.usesStringReader = true
	}
}

func (e Emitter) zeroStreamPointer(x ast.Expr) (string, bool) {
	kind := e.readerKind(e.p.Info.TypeOf(x))
	if kind != byteBuffer && kind != stringBuilder {
		return "", false
	}
	switch v := x.(type) {
	case *ast.UnaryExpr:
		if v.Op != token.AND {
			return "", false
		}
		if kind == byteBuffer {
			if local := e.localByteBuffer(v.X); local != nil {
				e.markStreamIO(kind)
				return "(" + e.object(local, local.Name()) + ").clone()", true
			}
		} else if local := e.localStringBuilder(v.X); local != nil {
			e.markStreamIO(kind)
			return "(" + e.object(local, local.Name()) + ").clone()", true
		}
		c, ok := ast.Unparen(v.X).(*ast.CompositeLit)
		if !ok || len(c.Elts) != 0 {
			e.reject(v, "standard buffer/builder requires an empty address literal")
		}
	case *ast.CallExpr:
		id, ok := ast.Unparen(v.Fun).(*ast.Ident)
		if !ok {
			return "", false
		}
		b, ok := e.p.Info.Uses[id].(*types.Builtin)
		if !ok || b.Name() != "new" {
			return "", false
		}
		if len(v.Args) != 1 || !e.p.Info.Types[v.Args[0]].IsType() {
			e.reject(v, "use new with a standard buffer/builder type")
		}
	default:
		return "", false
	}
	e.markStreamIO(kind)
	return "crate::go_io::" + string(kind) + "::new()", true
}

func (e Emitter) stdStreamCoercion(from, to readerKind) string {
	switch from {
	case bufferedReader:
		if to==streamReader{return "as_reader"}
	case bufferedWriter:
		if to==streamWriter{return "as_writer"}
	case byteBuffer:
		if to == streamReader {
			return "as_reader"
		}
		if to == streamWriter {
			return "as_writer"
		}
	case stringBuilder:
		if to == streamWriter {
			return "as_writer"
		}
	case stringReader:
		if to == streamReader {
			return "as_reader"
		}
		if to == offsetReader {
			return "as_reader_at"
		}
	}
	return ""
}

func (e Emitter) stdStreamMethod(call *ast.CallExpr, kind readerKind, sig *types.Func, receiver ast.Expr) (string, bool) {
	var pkg, method string
	switch kind {
	case bufferedScanner:
		return e.emitBufferedScannerMethod(call, sig, receiver), true
	case bufferedReader:
		pkg="bufio"
		method=map[string]string{"Read":"read","ReadByte":"read_byte","ReadSlice":"read_slice","Buffered":"buffered","Size":"size"}[sig.Name()]
		if sig.Name() == "ReadRune" {
			if !e.exactBufferedReadRune(call, sig) {
				e.reject(call, "bufio.Reader.ReadRune requires the exact stock direct method")
			}
			e.c.usesBufferedReadRune = true
			method = "read_rune"
		}
		if sig.Name() == "ReadString" {
			if !e.exactBufferedReadString(call, sig) || e.c.heapProfileName != heapMode ||
				e.c.heapClasses == "" || !e.c.literalNumericProfile() {
				e.reject(call, bufferedReadStringFeature+" requires the exact stock method and pinned Go heap profile")
			}
			e.c.usesBufferedReadString = true
			method = "read_string"
		}
	case bufferedWriter:
		pkg="bufio"
		method=map[string]string{"Write":"write","WriteByte":"write_byte","Flush":"flush","Buffered":"buffered","Available":"available","Size":"size"}[sig.Name()]
		if sig.Name() == "AvailableBuffer" {
			if !e.exactBufferedAvailableBuffer(call, sig) || !e.c.literalNumericProfile() {
				e.reject(call, bufferedAvailableBufferFeature+" requires the exact stock method and Go 1.26.3 linux/amd64 v1")
			}
			e.c.usesBufferedAvailableBuffer = true
			method = "available_buffer"
		}
		if p := e.c.bufioReadFrom; sig.Name() == "ReadFrom" && p != nil && p.calls[call] {
			method = "read_from_string"
			if !p.usedAt.IsValid() || call.Pos() < p.usedAt {
				p.usedAt = call.Pos()
			}
			e.markStreamIO(stringReader)
		}
	case byteBuffer:
		pkg = "bytes"
		privateWrite := e.c.privateByteBufferWrites[call] == sig
		method = map[string]string{"Read": "read", "ReadByte": "read_byte", "Write": "write", "String": "string", "Len": "len",
			"WriteTo": "write_to_buffer", "Reset": "reset", "WriteRune": "write_rune", "Bytes": "bytes", "WriteByte": "write_byte"}[sig.Name()]
		if sig.Name() == "Grow" {
			plan, proved := e.c.initialByteBufferGrowCalls[call]
			if proved && plan.owner == e.localByteBuffer(receiver) && e.c.usesByteBufferViews {
				method, e.c.usesInitialByteBufferGrow = "grow_initial", true
			}
		}
		if sig.Name() == "WriteString" && privateWrite {
			method = "write_string"
		}
		if method == "write_byte" {
			// Preserve the old addressable-local proof. Only the exact
			// certified field sites also accept the pinned shared route.
			t := sig.Type().(*types.Signature)
			if e.localByteBuffer(receiver) == nil && !privateWrite ||
				t.Recv() == nil || e.readerKind(t.Recv().Type()) != byteBuffer || t.Variadic() ||
				t.Params().Len() != 1 || !types.Identical(t.Params().At(0).Type(), types.Typ[types.Byte]) ||
				t.Results().Len() != 1 || !goError(t.Results().At(0).Type()) {
				e.reject(call, "bytes.Buffer.WriteByte requires an addressable zero local")
			}
		}
		// An implicit value-local Bytes call otherwise needs the
		// exclusive terminal-return proof. The exact test consumers of
		// an immediate live view and the native Encoder's terminal
		// shared-owner view are separate exact routes. Typed pointers
		// (including &local) retain their existing shared-view support.
		if method == "bytes" && (e.c.heapClasses == "" || !e.c.usesByteBufferViews ||
			e.localByteBuffer(receiver) != nil && !e.c.localTestBufferReads[call] && !e.nativeStartupMarshalRead(call, receiver)) {
			e.reject(call, "bytes.Buffer.Bytes requires the pinned append heap profile and a supported concrete receiver")
		}
		if method == "len" {
			e.c.usesByteBufferLen = true
		}
		switch method {
		case "write", "write_byte", "write_string", "write_rune", "reset", "write_to_buffer":
			e.noteBufferWrite(call)
			switch method {
			case "write_byte":
				if privateWrite {
					e.c.bufferMutation |= bufferFieldByte
				} else {
					e.c.bufferMutation |= bufferByte
				}
			case "write_string":
				e.c.bufferMutation |= bufferFieldString
			case "write_rune":
				e.c.bufferMutation |= bufferRune
			case "reset":
				e.c.bufferMutation |= bufferReset
			case "write_to_buffer":
				if call.Ellipsis.IsValid() || len(call.Args) != 1 || e.readerKind(e.p.Info.TypeOf(call.Args[0])) != byteBuffer {
					e.reject(call, "bytes.Buffer.WriteTo requires an exact concrete *bytes.Buffer destination")
				}
				e.c.bufferMutation |= bufferTransfer
			}
		case "read_byte":
			e.markStreamIO(streamByteReader)
		}
	case stringBuilder:
		pkg = "strings"
		method = map[string]string{"Write": "write", "WriteByte": "write_byte", "String": "string", "Grow": "grow",
			"WriteString": "write_string", "WriteRune": "write_rune", "Len": "len"}[sig.Name()]
	case stringReader:
		pkg = "strings"
		method = stringReaderMethodLowering(sig)
		if method == "seek" {
			if !e.exactStringReaderSeek(call, sig) || !e.c.literalNumericProfile() {
				e.reject(call, stringReaderSeekFeature+" requires the exact stock direct method on Go 1.26.3 linux/amd64 v1")
			}
			e.c.usesStringReaderSeek = true
		}
	default:
		return "", false
	}
	if sig.Pkg() == nil || sig.Pkg().Path() != pkg || method == "" {
		e.reject(call, "unsupported method on exact standard buffer, builder or string reader")
	}
	if kind == stringBuilder && (method == "write_string" || method == "write_rune" || method == "len") {
		e.c.usesStringBuilderText = true
	}
	if kind == stringBuilder && method == "grow" {
		e.c.usesStringBuilderGrow = true
	}
	if kind == stringBuilder && method == "write_byte" {
		e.c.usesStringBuilderByte = true
	}
	// Exact Buffer.Write consumes only the contents of its source
	// slice. Exact Buffer.Read mutates only len(destination) bytes
	// and retains none of its backing. Neither observes capacity.
	if kind == byteBuffer && (method == "write" || method == "read") && len(call.Args) == 1 {
		e.c.noteByteContentsArgument(call.Args[0])
	}
	e.markStreamIO(kind)
	return e.emitStreamMethodCall(call, receiver, sig.Type().(*types.Signature), method), true
}

func (c *Compiler) stdStreamAdapters(rt []byte, provided []string) ([]byte, []string) {
	readFrom := c.bufioReadFrom
	if readFrom != nil && readFrom.usedAt.IsValid() && !c.bufioReadFromCapacityPrivate() && !c.bufioReadFromPinnedViews() {
		c.bad(readFrom.usedAt, "unsupported", bufioReadFromFeature+" requires the capacity-private bytes.Buffer runtime")
	}
	if c.usesByteBuffer {
		buffer := byteBufferRuntime
		if c.usesByteBufferViews {
			if c.heapClasses == "" {
				fail("stdlib-profile", "bytes.Buffer.Bytes requires the pinned append heap profile")
			}
			buffer = bufferWithAliasedBytesRuntime
			if c.closedEncoderWriterEmission != nil {
				buffer += encoderViewedBufferWrites
			}
			provided = append(provided, "bytes.Buffer.Bytes (aliased byte view, pinned growth)")
		} else if c.usesSeededByteBuffer {
			buffer = seededBufferRuntime(buffer)
			provided = append(provided, "bytes.NewBuffer (shared initial backing, read-only graph)")
		} else {
			provided = append(provided, "bytes.Buffer (zero construction, Read, Write, String)")
			if c.stockCopyFastPathWitnessAvailable() {
				buffer = stockCopyFastPathObservableBuffer(buffer)
			}
		}
		if c.usesInitialByteBufferGrow {
			buffer += initialByteBufferGrowRuntime
			provided = append(provided, "bytes.Buffer.Grow (proved first use, pinned heap)")
		}
		if c.usesByteBufferLen {
			body := "b.data.len()"
			if c.usesByteBufferViews {
				body = "b.data.len() as usize"
			} else if c.usesSeededByteBuffer {
				body = "b.seed.as_ref().map_or(b.data.len(), |s| s.len() as usize)"
			}
			buffer += "\nimpl BytesBuffer {\n    pub fn len(&self) -> i64 { self.0.with(|b| (" + body + " - b.off) as i64) }\n}\n"
			provided = append(provided, "bytes.Buffer.Len")
		}
		if len(c.localByteBuffers) != 0 {
			provided = append(provided, "bytes.Buffer (addressable zero locals, no value copies)")
		}
		if c.usesOwnedBufferSeed {
			if c.usesByteBufferViews {
				buffer += freshViewedBufferRuntime
			} else {
				buffer += freshOwnedBufferRuntime
			}
			provided = append(provided, "bytes.NewBuffer (fresh owned empty capacity)")
		}
		if !c.usesByteBufferViews && len(c.freshBufferFormats) != 0 {
			buffer += freshBufferFormatPartsRuntime
		}
		extra, methods := c.emitBufferMutation()
		provided = append(provided, methods...)
		if readFrom != nil && readFrom.sinkUsed {
			buffer += bufioReadFromSinkRuntime
		}
		if readFrom != nil && readFrom.usedAt.IsValid() {
			if c.bufioReadFromPinnedViews() {
				buffer += bufioReadFromViewedRuntime
			} else {
				buffer += bufioReadFromAppendRuntime
			}
		}
		rt = append(rt, []byte(buffer+extra)...)
	}
	if c.usesStringBuilder {
		rt = append(rt, []byte(stringBuilderRuntime)...)
		provided = append(provided, "strings.Builder (zero construction, Write, String)")
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], []byte(stringAppendRuntime)...)
		if len(c.localStringBuilders) != 0 {
			provided = append(provided, "strings.Builder (addressable zero locals, no value copies)")
		}
		if c.usesStringBuilderGrow {
			rt = append(rt, []byte(stringBuilderGrowRuntime)...)
			provided = append(provided, "strings.Builder.Grow (reserved bytes, not exact allocator capacity)")
			c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], []byte(stringBuilderReserveRuntime)...)
		}
		if c.usesStringBuilderText {
			rt = append(rt, []byte(stringBuilderTextRuntime)...)
			provided = append(provided, "strings.Builder.WriteString, WriteRune, Len")
		}
		if c.usesStringBuilderByte {
			rt = append(rt, []byte(stringBuilderByteRuntime)...)
			provided = append(provided, "strings.Builder.WriteByte")
		}
	}
	if c.usesStringReader {
		rt = append(rt, []byte(stringReaderRuntime)...)
		provided = append(provided, "strings.NewReader (Read, ReadAt)")
		if c.usesStringReaderSeek {
			c.checkStringReaderSeekSources()
			rt = append(rt, stringReaderSeekRuntime...)
			provided = append(provided, stringReaderSeekFeature)
		}
		if len(c.exampleCopyStringReaders) != 0 || c.usesExampleMultiReader {
			rt = append(rt, exampleCopyStringReaderRuntime...)
		}
		provided = c.exampleCapturedCopyFeatures(provided)
	}
	if c.usesExampleMultiReader {
		c.checkExampleMultiReaderSources()
		rt = append(rt, exampleMultiReaderRuntime...)
		provided = append(provided, exampleMultiReaderFeature)
	}
	if c.usesBuilderFanout {
		c.checkBuilderFanoutSources()
		rt = append(rt, []byte(builderFanoutRuntime)...)
		provided = append(provided, "io.MultiWriter and io.Copy (closed local strings.Builder fan-out)")
	}
	return rt, provided
}

const byteBufferRuntime = `
#[derive(Default)]
struct BufferState {
    data: Vec<u8>,
    off: usize,
}

#[derive(Clone, Default)]
pub struct BytesBuffer(Ptr<BufferState>);

impl BytesBuffer {
    pub fn new() -> Self {
        Self(Ptr::new(BufferState::default()))
    }

    pub fn is_nil(&self) -> bool {
        self.0.is_nil()
    }

    pub fn as_reader(&self) -> Reader {
        let p = self.clone();
        Reader::from_fn(move |buf| p.read(buf))
    }

    pub fn as_writer(&self) -> Writer {
        let p = self.clone();
        Writer::from_fn(move |buf| p.write(buf))
    }

    pub fn read(&self, dst: Slice<u8>) -> ReadResult {
        self.0.with_mut(|b| {
            if b.off == b.data.len() {
                b.data.clear();
                b.off = 0;
                return (0, if dst.len() == 0 { None } else { eof() });
            }
            let n = dst.write_prefix(&b.data[b.off..]);
            b.off += n as usize;
            (n, None)
        })
    }

    pub fn write(&self, src: Slice<u8>) -> WriteResult {
        self.0.with_mut(|b| {
            // No byte slices into b.data can escape this supported API.
            if b.off == b.data.len() {
                b.data.clear();
                b.off = 0;
            }
            src.with_bytes(|bytes| {
                // Amortize a sliding-buffer workload instead of copying
                // every time bytes are appended after a partial read.
                let remaining = b.data.len() - b.off;
                if b.off > 0 && b.off >= remaining && bytes.len() > b.data.capacity() - b.data.len() {
                    b.data.copy_within(b.off.., 0);
                    b.data.truncate(remaining);
                    b.off = 0;
                }
                b.data.extend_from_slice(bytes);
                (bytes.len() as i64, None)
            })
        })
    }

    pub fn string(&self) -> Str {
        if self.is_nil() {
            Str::new(b"<nil>")
        } else {
            self.0.with(|b| Str::new(&b.data[b.off..]))
        }
    }
}
`

// Only the proved new(bytes.Buffer) owner calls this helper: no mutating
// operations other than these Fprintf calls and no alias/local escape.
// The normal (possibly mixed seeded) runtime uses Vec, not a Slice view.
const freshBufferFormatPartsRuntime = `
impl BytesBuffer {
    pub(crate) fn write_fresh_format_parts(&self, left: &[u8], text: &[u8], right: &[u8]) {
        let n = left.len().checked_add(text.len()).and_then(|n| n.checked_add(right.len()))
            .expect("bytes.Buffer: too large");
        self.0.with_mut(|b| {
            debug_assert_eq!(b.off, 0);
            b.data.reserve(n);
            b.data.extend_from_slice(left);
            b.data.extend_from_slice(text);
            b.data.extend_from_slice(right);
        });
    }
}
`

const stringBuilderRuntime = `
#[derive(Clone, Default)]
pub struct StringBuilder(Ptr<Str>);

impl StringBuilder {
    pub fn new() -> Self {
        Self(Ptr::new(Str::default()))
    }

    pub fn is_nil(&self) -> bool {
        self.0.is_nil()
    }

    pub fn as_writer(&self) -> Writer {
        let p = self.clone();
        Writer::from_fn(move |buf| p.write(buf))
    }

    pub fn write(&self, src: Slice<u8>) -> WriteResult {
        self.0.with_mut(|s| src.with_bytes(|bytes| {
            s.append_raw(bytes);
            (bytes.len() as i64, None)
        }))
    }

    pub fn string(&self) -> Str {
        self.0.with(Clone::clone)
    }
}
`

const stringReaderRuntime = `
struct StringReadState {
    data: Str,
    pos: i64,
}

impl StringReadState {
    // Only convert to a slice index once the live signed position is in
    // range. Reader.Seek may leave positions strictly beyond EOF.
    fn remaining_offset(&self) -> Option<usize> {
        if self.pos >= self.data.len() as i64 {
            None
        } else {
            usize::try_from(self.pos).ok()
        }
    }

    fn remaining(&self) -> &[u8] {
        match self.remaining_offset() {
            Some(at) => &self.data.bytes()[at..],
            None => &[],
        }
    }
}

#[derive(Clone, Default)]
pub struct StringReader(Ptr<StringReadState>);

pub fn new_string_reader(data: Str) -> StringReader {
    StringReader(Ptr::new(StringReadState { data, pos: 0 }))
}

impl StringReader {
    pub fn is_nil(&self) -> bool {
        self.0.is_nil()
    }

    pub fn as_reader(&self) -> Reader {
        let p = self.clone();
        Reader::from_fn(move |buf| p.read(buf))
    }

    pub fn as_reader_at(&self) -> ReaderAt {
        let p = self.clone();
        ReaderAt::from_fn(move |buf, off| p.read_at(buf, off))
    }

    pub fn read(&self, dst: Slice<u8>) -> ReadResult {
        self.0.with_mut(|s| {
            // A valid Seek can leave the signed cursor beyond the data.
            let bytes = s.remaining();
            if bytes.is_empty() {
                return (0, eof());
            }
            let n = dst.write_prefix(bytes);
            s.pos += n;
            (n, None)
        })
    }

    pub fn read_at(&self, dst: Slice<u8>, off: i64) -> ReadResult {
        if off < 0 {
            return (0, Some(Rc::new(Str::new(b"strings.Reader.ReadAt: negative offset"))));
        }
        self.0.with(|s| {
            if off >= s.data.len() as i64 {
                return (0, eof());
            }
            let n = dst.write_prefix(&s.data.bytes()[off as usize..]);
            (n, if n < dst.len() { eof() } else { None })
        })
    }
}
`

const stringAppendRuntime = `
impl Str {
    pub(crate) fn append_raw(&mut self, bytes: &[u8]) {
        if !bytes.is_empty() {
            Rc::make_mut(&mut self.0).extend_from_slice(bytes);
        }
    }
}
`

const sliceByteWindowRuntime = `
// Only used by statically known memory streams. Do not invoke a translated
// Go callback under this borrow of a slice's backing array.
impl Slice<u8> {
    pub(crate) fn with_bytes<R>(&self, f: impl FnOnce(&[u8]) -> R) -> R {
        if let Some(storage) = &self.store {
            f(&storage.borrow()[self.off..self.off + self.len])
        } else {
            f(&[])
        }
    }

    pub(crate) fn write_prefix(&self, src: &[u8]) -> i64 {
        let n = self.len.min(src.len());
        if n != 0 {
            self.store.as_ref().unwrap().borrow_mut()[self.off..self.off + n]
                .copy_from_slice(&src[..n]);
        }
        n as i64
    }
}
`
