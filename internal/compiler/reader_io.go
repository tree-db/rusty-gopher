package compiler

import (
	"encoding/json"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// This is an allowlist of exact standard-library I/O types, not an
// implementation of Go's general interface conversions, equality, or RTTI.
type readerKind string

const (
	noReader          readerKind = ""
	streamReader      readerKind = "Reader"
	streamByteReader  readerKind = "ByteReader"
	offsetReader      readerKind = "ReaderAt"
	bytesReader       readerKind = "BytesReader"
	sectionReader     readerKind = "SectionReader"
	streamWriter      readerKind = "Writer"
	streamWriteCloser readerKind = "WriteCloser"
	byteBuffer        readerKind = "BytesBuffer"
	stringBuilder     readerKind = "StringBuilder"
	stringReader      readerKind = "StringReader"
	bufferedReader readerKind = "BufferedReader"
	bufferedWriter readerKind = "BufferedWriter"
	bufferedScanner readerKind = "Scanner"
)

func (e Emitter) readerKind(t types.Type) readerKind {
	t = types.Unalias(t)
	ptr, isPtr := t.(*types.Pointer)
	if isPtr {
		t = types.Unalias(ptr.Elem())
	}
	n, ok := t.(*types.Named)
	if !ok {
		return noReader
	}
	p := n.Obj().Pkg()
	if p == nil || e.c.pkgs[p.Path()] != nil {
		return noReader
	}
	switch p.Path() + "." + n.Obj().Name() {
	case "io.Reader":
		if !isPtr {
			return streamReader
		}
	case "io.ByteReader":
		if !isPtr {
			return streamByteReader
		}
	case "io.ReaderAt":
		if !isPtr {
			return offsetReader
		}
	case "io.Writer":
		if !isPtr {
			return streamWriter
		}
	case "io.WriteCloser":
		if !isPtr {
			return streamWriteCloser
		}
	case "bytes.Buffer":
		if isPtr {
			return byteBuffer
		}
	case "strings.Builder":
		if isPtr {
			return stringBuilder
		}
	case "strings.Reader":
		if isPtr {
			return stringReader
		}
	case "bufio.Reader":
		if isPtr {return bufferedReader}
	case "bufio.Writer":
		if isPtr {return bufferedWriter}
	case "bufio.Scanner":
		if isPtr { return bufferedScanner }
	case "bytes.Reader":
		if isPtr {
			return bytesReader
		}
	case "io.SectionReader":
		if isPtr {
			return sectionReader
		}
	}
	return noReader
}

func (e Emitter) readerConversion(x ast.Expr, want types.Type) (string, bool) {
	to := e.readerKind(want)
	if to == noReader {
		return "", false
	}
	if e.nilLiteral(x) {
		return "<" + e.valueType(want, x) + ">::default()", true
	}
	from := e.readerKind(e.p.Info.TypeOf(x))
	if from == to {
		return "", false
	}
	if e.c.byteReaderCapability {
		switch from {
		case bytesReader, byteBuffer, stringReader:
			if to == streamReader {
				e.markStreamIO(from)
				e.markStreamIO(streamByteReader)
				return "(" + e.eval(x, nil) + ").as_capable_reader()", true
			}
		}
		if to == streamByteReader && (from == bufferedReader || from == stringReader) {
			e.markStreamIO(from)
			e.markStreamIO(to)
			return "(" + e.eval(x, nil) + ").as_byte_reader()", true
		}
	}
	if to == streamByteReader && (from == bytesReader || from == byteBuffer) {
		e.markStreamIO(to)
		e.markStreamIO(from)
		return "(" + e.eval(x, nil) + ").as_byte_reader()", true
	}
	if from == bytesReader || from == sectionReader {
		src := "(" + e.eval(x, nil) + ")"
		switch to {
		case streamReader:
			return src + ".as_reader()", true
		case offsetReader:
			return src + ".as_reader_at()", true
		}
	}
	if method := e.stdStreamCoercion(from, to); method != "" {
		if from == byteBuffer && to == streamWriter {
			e.noteBufferWrite(x)
			if p := e.c.bufioReadFrom; p != nil && p.destinations[x] {
				p.sinkUsed, method = true, "as_read_from_writer"
			}
		}
		e.markStreamIO(from)
		return "(" + e.eval(x, nil) + ")." + method + "()", true
	}
	if from == streamWriteCloser && to == streamWriter {
		e.c.usesReaderIO, e.c.usesWriterIO = true, true
		return "(" + e.eval(x, nil) + ").as_writer()", true
	}
	if code, ok := e.boxLocalIO(x, want, e.p.Info.TypeOf(x), to); ok {
		return code, true
	}
	e.reject(x, "I/O conversion requires an exact supported stdlib reader/writer type or a direct local pointer-receiver bridge")
	return "", false
}

func (e Emitter) readerCompare(n *ast.BinaryExpr) string {
	if n.Op != token.EQL && n.Op != token.NEQ {
		e.reject(n, "reader comparison supports only nil")
	}
	left,right:=e.readerKind(e.p.Info.TypeOf(n.X)),e.readerKind(e.p.Info.TypeOf(n.Y))
	if !e.nilLiteral(n.X)&&!e.nilLiteral(n.Y)&&left==right&&(left==bufferedReader||left==bufferedWriter){
		e.checkSiblingTrapOrder([]ast.Expr{n.X,n.Y},"buffered IO identity comparison mixes calls with potentially trapping operands")
		if arrayPrintEvaluatesCall(e.p,n.X)||arrayPrintEvaluatesCall(e.p,n.Y){e.reject(n,"buffered IO identity comparison requires directly retained handles")}
		code:="("+e.eval(n.X,nil)+").same_handle(&("+e.eval(n.Y,nil)+"))"
		if n.Op==token.NEQ{return "!"+code};return code
	}
	side := n.X
	if e.nilLiteral(n.X) {
		side = n.Y
	} else if !e.nilLiteral(n.Y) {
		e.reject(n, "reader comparison supports only nil")
	}
	result := "(" + e.eval(side, nil) + ").is_nil()"
	if n.Op == token.NEQ {
		return "!" + result
	}
	return result
}

func (e Emitter) ioSentinel(n *ast.SelectorExpr) string {
	id, ok := ast.Unparen(n.X).(*ast.Ident)
	if !ok {
		return ""
	}
	pkg, ok := e.p.Info.Uses[id].(*types.PkgName)
	if !ok || e.c.pkgs[pkg.Imported().Path()] != nil ||
		(pkg.Imported().Path() != "io" && pkg.Imported().Path() != "bufio") {
		return ""
	}
	v, ok := e.p.Info.Uses[n.Sel].(*types.Var)
	if !ok || v.Pkg() != pkg.Imported() || pkg.Imported().Scope().Lookup(v.Name()) != v || !goError(v.Type()) {
		return ""
	}
	if pkg.Imported().Path() == "bufio" {
		switch v.Name() {
		case "ErrTooLong":
			e.markStreamIO(bufferedScanner)
			return "crate::go_io::scanner_err_too_long()"
		case "ErrBadReadCount":
			e.markStreamIO(bufferedScanner)
			return "crate::go_io::scanner_err_bad_read_count()"
		default:
			return ""
		}
	}
	return e.ioSentinelValue(n, v)
}

func (e Emitter) ioSentinelValue(n ast.Expr, v *types.Var) string {
	switch v.Name() {
	case "ErrNoProgress":
		e.markStreamIO(bufferedScanner)
		return "crate::go_io::scanner_err_no_progress()"
	case "EOF":
		e.c.usesReaderIO = true
		return "crate::go_io::eof()"
	case "ErrShortWrite":
		if len(e.c.copyBufferCalls) == 0 {
			e.reject(n, "io.ErrShortWrite requires a proved buffered io.CopyBuffer graph")
		}
		e.c.usesReaderIO, e.c.usesShortWrite = true, true
		return "crate::go_io::short_write()"
	case "ErrUnexpectedEOF":
		e.c.usesReaderIO = true
		return "crate::go_io::unexpected_eof()"
	case "ErrShortBuffer":
		if !e.c.stockRegularReadIO || v.Pkg().Scope().Lookup(v.Name()) != v || !goError(v.Type()) {
			return ""
		}
		e.c.usesReaderIO, e.c.usesReadAtLeast = true, true
		return "crate::go_io::short_buffer()"
	}
	return ""
}

func (e Emitter) readerCall(n *ast.CallExpr) (string, bool) {
	if code := e.stockExternalBufioCall(n); code != "" {
		return code, true
	}
	if code, ok := e.stockExternalUnitIOCall(n); ok {
		return code, true
	}
	info := e.p.Info
	if info.Types[n.Fun].IsType() {
		if to := e.readerKind(info.TypeOf(n)); to != noReader {
			if len(n.Args) != 1 || n.Ellipsis.IsValid() {
				e.reject(n, "invalid reader conversion")
			}
			return e.eval(n.Args[0], info.TypeOf(n)), true
		}
		return "", false
	}
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok {
		return "", false
	}
	if m := info.Selections[sel]; m != nil {
		kind := e.readerKind(m.Recv())
		if kind == noReader && e.localByteBuffer(sel.X) != nil {
			kind = byteBuffer
		} else if kind == noReader && e.localStringBuilder(sel.X) != nil {
			kind = stringBuilder
		}
		if kind == noReader {
			return "", false
		}
		if m.Kind() != types.MethodVal || len(m.Index()) != 1 {
			e.reject(n, "reader calls require a direct method")
		}
		f := m.Obj().(*types.Func)
		if out, ok := e.stdStreamMethod(n, kind, f, sel.X); ok {
			return out, true
		}
		wantPkg := "io"
		if kind == bytesReader {
			wantPkg = "bytes"
		}
		if f.Pkg() == nil || f.Pkg().Path() != wantPkg {
			e.reject(n, "reader calls require the standard method")
		}
		var method string
		switch f.Name() {
		case "Read":
			if kind != offsetReader && !kind.isWriter() {
				method = "read"
			}
		case "ReadByte":
			if kind == streamByteReader || kind == bytesReader {
				method = "read_byte"
				e.markStreamIO(streamByteReader)
			}
		case "ReadAt":
			if kind != streamReader && !kind.isWriter() {
				method = "read_at"
			}
		case "Len":
			if kind == bytesReader {
				return e.emitBytesReaderLen(n, sel.X, f), true
			}
		case "Size":
			if kind == sectionReader {
				method = "size"
			}
		case "Seek":
			if kind == sectionReader {
				if out, ok := e.exampleSectionReaderSeek(n, sel.X); ok {
					return out, true
				}
			}
			if kind == bytesReader {
				method = "seek"
				e.c.usesBytesReaderSeek = true
			}
		}
		if kind.isWriter() {
			switch f.Name() {
			case "Write":
				method = "write"
			case "Close":
				if kind == streamWriteCloser {
					method = "close"
				}
			}
			if method == "" {
				e.reject(n, "writer supports only Write and Close")
			}
			if e.exampleStreamClosePlan != nil && e.exampleStreamClosePlan.writes[n] {
				e.c.noteByteContentsArgument(n.Args[0])
			}
			e.c.usesWriterIO = true
		} else if method == "" {
			e.reject(n, "reader supports only Read and ReadAt")
		}
		e.c.usesReaderIO = true
		return e.emitStreamMethodCall(n, sel.X, f.Type().(*types.Signature), method), true
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return "", false
	}
	p, ok := info.Uses[id].(*types.PkgName)
	if !ok || e.c.pkgs[p.Imported().Path()] != nil {
		return "", false
	}
	f, ok := info.Uses[sel.Sel].(*types.Func)
	if !ok || f.Pkg() != p.Imported() {
		return "", false
	}
	var adapter string
	switch p.Imported().Path() + "." + f.Name() {
	case "bufio.NewScanner":
		return e.emitScannerConstructor(n, f), true
 case "bufio.NewReader", "bufio.NewReaderSize", "bufio.NewWriter", "bufio.NewWriterSize":
  return e.emitBufioConstructor(n,f),true
	case "fmt.Fprint":
		if code := e.exampleBufferedFprint(n); code != "" {
			return code, true
		}
		return "", false
	case "bytes.NewReader":
		// The supported bytes.Reader surface cannot expose the saved
		// backing capacity. In particular, neither its WriterTo method
		// nor conversion to WriterTo/io.Copy is admitted. Only this
		// typed constructor's direct byte conversion gets that proof.
		if len(e.c.readerAtRecords) != 0 && len(n.Args) == 1 && !n.Ellipsis.IsValid() {
			e.c.noteByteContentsArgument(n.Args[0])
		}
		adapter = "new_bytes_reader"
	case "bytes.NewBuffer":
		e.markStreamIO(byteBuffer)
		if seed := e.c.ownedBufferConsumes[n]; seed != nil {
			return e.object(seed, seed.Name()), true
		}
		if capacity := e.emptyBufferCapacity(n.Args[0]); capacity != nil {
			return e.ownedEmptyBuffer(capacity), true
		}
		if !e.c.usesByteBufferViews || !e.nilLiteral(n.Args[0]) {
			e.c.usesSeededByteBuffer = true
		}
		adapter = "new_bytes_buffer"
	case "encoding/binary.ReadUvarint":
		e.markStreamIO(streamByteReader)
		e.c.usesBinaryReadUvarint = true
		adapter = "read_uvarint"
	case "strings.NewReader":
		e.markStreamIO(stringReader)
		adapter = "new_string_reader"
	case "io.NewSectionReader":
		adapter = "new_section_reader"
	case "io.Copy", "io.CopyBuffer":
		if f.Name() == "Copy" {
			if out := e.exampleMultiReaderCopy(n); out != "" {
				return out, true
			}
			if out := e.emitBuilderFanoutCopy(n); out != "" {
				return out, true
			}
			if out := e.exampleSectionReaderCopy(n); out != "" {
				return out, true
			}
		}
		return e.emitCopyBuffer(n, f), true
	case "io.TeeReader":
		if out := e.emitLiveBufferTee(n); out != "" { return out, true }
		return e.emitExampleTeeReader(n), true
	case "io.ReadFull":
		adapter = "read_full"
	case "io.ReadAtLeast":
		if !e.exactReadAtLeast(n, f) {
			e.reject(n, "io.ReadAtLeast requires the exact stock Reader, byte slice and int signature")
		}
		e.c.usesReadAtLeast = true
		adapter = "read_at_least"
	case "io.LimitReader":
		if !e.exactStringLimitReader(n, f) {
			e.reject(n, "io.LimitReader requires the stock constructor on a concrete *strings.Reader")
		}
		if !e.c.literalNumericProfile() {
			e.reject(n, stringLimitReaderFeature+" requires stock Go 1.26.3 linux/amd64 v1")
		}
		e.c.usesStringLimitReader = true
		adapter = "limit_string_reader"
	case "io.ReadAll":
		if e.c.heapClasses == "" {
			e.reject(n, "io.ReadAll requires the pinned append heap profile")
		}
		e.c.usesReadAll = true
		if code, ok := e.directBufferedReadAll(n, f); ok {
			return code, true
		}
		adapter = "read_all"
	case "strings.Repeat":
		e.c.usesStringRepeat = true
		return "crate::go_string::repeat(" + e.readerCallArgs(n, f.Type().(*types.Signature)) + ")", true
	default:
		return "", false
	}
	e.c.usesReaderIO = true
	return "crate::go_io::" + adapter + "(" + e.readerCallArgs(n, f.Type().(*types.Signature)) + ")", true
}

// A Go argument call can run before a method receiver's non-call loads;
// Rust evaluates the receiver eagerly. In particular, p.W.Write(f()) can
// run f before trapping on a nil p, even when f's body is a pure expression
// whose evaluation may itself trap. Keep this separate from method dispatch:
// a plain nil reader/writer still evaluates its arguments before the method
// traps, and a call is not a sibling of its own nested argument expressions.
func (e Emitter) emitStreamMethodCall(call *ast.CallExpr, receiver ast.Expr, sig *types.Signature, method string) string {
	recv := e.goOperandOrder(receiver)
	readerAtFieldGraph := len(e.c.readerAtRecords) != 0 && method == "read_at" && e.readerKind(e.p.Info.TypeOf(receiver)) == offsetReader
	var receiverOwner *types.Var
	if readerAtFieldGraph && recv.freeTrap != nil {
		receiverOwner = e.readerAtFieldOwner(receiver)
	}
	if recv.call || recv.freeTrap != nil {
		for _, arg := range call.Args {
			operand := e.goOperandOrder(arg)
			if recv.freeTrap != nil && operand.call {
				e.reject(recv.freeTrap, "separate a potentially trapping stream receiver from argument calls")
			}
			if recv.trap != nil && operand.unorderedEffect {
				e.reject(recv.trap, "separate a potentially trapping stream receiver from argument calls")
			}
			if recv.call && operand.trap != nil {
				e.reject(operand.trap, "separate a stream receiver call from potentially trapping arguments")
			}
			// Go may check an argument's bounds or divide before an
			// implicit receiver dereference. Rust reads the receiver first.
			// Two direct fields of the same stable pointer can only compete
			// at the very same nil owner; different owners or traps cannot.
			if readerAtFieldGraph && recv.freeTrap != nil && operand.trap != nil &&
				(receiverOwner == nil || e.readerAtFieldOwner(arg) != receiverOwner) {
				e.reject(operand.trap, "separate a potentially trapping ReaderAt receiver from independently trapping arguments")
			}
		}
	}
	e.checkSiblingTrapOrder([]ast.Expr{receiver}, "stream receiver mixes calls with potentially trapping operands")
	var args string
	if method == "write_to_buffer" || method == "read_from_string" {
		// The argument was proved an exact concrete endpoint by
		// stdStreamMethod. Retain it instead of boxing an I/O interface.
		e.checkSiblingTrapOrder(call.Args, "stream arguments mix calls with potentially trapping operands")
		args = e.eval(call.Args[0], nil)
	} else {
		args = e.readerCallArgs(call, sig)
	}
	if local := e.localByteBuffer(receiver); local != nil {
		return e.object(local, local.Name()) + "." + method + "(" + args + ")"
	}
	if local := e.localStringBuilder(receiver); local != nil {
		return e.object(local, local.Name()) + "." + method + "(" + args + ")"
	}
	return "(" + e.eval(receiver, nil) + ")." + method + "(" + args + ")"
}

func (e Emitter) readerCallArgs(n *ast.CallExpr, sig *types.Signature) string {
	if n.Ellipsis.IsValid() || len(n.Args) != sig.Params().Len() {
		e.reject(n, "reader call requires ordinary positional arguments")
	}
	// Check sibling expressions inside arguments even with a plain
	// receiver or a package adapter. Do not compare a call to its own
	// argument: w.Write(f(s[i])) must still evaluate s[i] before f.
	e.checkSiblingTrapOrder(n.Args, "stream arguments mix calls with potentially trapping operands")
	args := make([]string, len(n.Args))
	for i, a := range n.Args {
		args[i] = e.eval(a, sig.Params().At(i).Type())
	}
	return strings.Join(args, ", ")
}

func (c *Compiler) emitIOAndStringAdapters(top *strings.Builder) {
	if !c.usesReaderIO && !c.usesStringRepeat {
		return
	}
	const manifest = "go2rust-stdlib-adapters.json"
	var stamp struct {
		Provided []string `json:"provided"`
	}
	if old := c.files[manifest]; len(old) > 0 {
		if err := json.Unmarshal(old, &stamp); err != nil {
			fail("stdlib-manifest", err.Error())
		}
	}
	if c.usesReaderIO {
		c.usesSlice, c.usesPtr = true, true
		top.WriteString("pub mod go_io;\n")
		rt := []byte(readerRuntime)
		stamp.Provided = append(stamp.Provided, "io.Reader and io.ReaderAt (exact interfaces)",
			"bytes.NewReader", "io.NewSectionReader", "io.ReadFull", "io.EOF", "io.ErrUnexpectedEOF")
		rt, stamp.Provided = c.emitWriterIO(rt, stamp.Provided)
		rt, stamp.Provided = c.stdStreamAdapters(rt, stamp.Provided)
		rt, stamp.Provided = c.byteReaderAdapters(rt, stamp.Provided)
		if c.usesBytesReaderSeek {
			rt = append(rt, []byte(bytesReaderSeekRuntime)...)
			stamp.Provided = append(stamp.Provided, "bytes.Reader.Seek (direct)")
		}
		rt, stamp.Provided = c.appendBytesReaderLen(rt, stamp.Provided)
		if c.usesReadAll {
			readAll := readAllRuntime
			stamp.Provided = append(stamp.Provided, "io.ReadAll (pinned Go 1.26.3 heap profile)")
			if c.usesDirectBufferedReadAll {
				readAll = directReadAllRuntime()
				stamp.Provided = append(stamp.Provided, "io.ReadAll (synchronous local buffered Read method)")
			}
			rt = append(rt, []byte(readAll)...)
			c.checkReadAllSource()
		}
		rt, stamp.Provided = c.appendCopyBuffer(rt, stamp.Provided)
		rt, stamp.Provided = c.appendStockExternalCopy(rt, stamp.Provided)
		rt, stamp.Provided = c.appendStockExternalSectionOuter(rt, stamp.Provided)
		rt, stamp.Provided = c.appendStockExternalSectionSeek(rt, stamp.Provided)
		rt, stamp.Provided = c.appendExampleSectionReaderSeek(rt, stamp.Provided)
		rt, stamp.Provided = c.appendExampleTeeReader(rt, stamp.Provided)
		rt, stamp.Provided = c.appendStringLimitReader(rt, stamp.Provided)
		rt, stamp.Provided = c.appendReadAtLeast(rt, stamp.Provided)
		rt = c.emitNativeBufio(rt, top)
		c.verifyExampleBufferedStdout()
		if p := c.bufioReadFrom; p != nil && p.usedAt.IsValid() {
			stamp.Provided = append(stamp.Provided, bufioReadFromFeature)
		}
		if c.usesBufferedReadRune {
			stamp.Provided = append(stamp.Provided, bufferedReadRuneFeature)
		}
		if c.usesBufferedReadString {
			stamp.Provided = append(stamp.Provided, bufferedReadStringFeature)
		}
		if c.usesBufferedScanner {
			rt = c.emitBufferedScanner(rt)
			stamp.Provided = append(stamp.Provided, bufferedScannerFeature)
			if c.usesScannerFinalDelimiter {
				stamp.Provided = append(stamp.Provided, scannerFinalDelimiterFeature)
			}
			if c.usesScannerDelimiterStop {
				stamp.Provided = append(stamp.Provided, scannerDelimiterStopFeature)
			}
		}
		if c.usesLiveBufferTee {
			rt = append(rt, []byte(liveBufferTeeRuntime)...)
			stamp.Provided = append(stamp.Provided, liveBufferTeeFeature)
		}
		if ready := c.liveLogicalInput; ready != nil {
			rt = append(rt, ready.ioRuntime()...)
			stamp.Provided = append(stamp.Provided, "closed live File-or-Tee decoder input and diagnostic cursor")
		}
		c.files["src/go_io.rs"] = c.jsonV1LiveReaderRuntime(c.taggedIORuntime(rt))
 if c.usesNativeBufio {stamp.Provided=append(stamp.Provided,"bufio.Reader/Writer (typed buffered byte subset)")}
	}
	if c.usesStringRepeat {
		c.files["src/go_string.rs"] = append(c.files["src/go_string.rs"], []byte(repeatStringRuntime)...)
		stamp.Provided = append(stamp.Provided, "strings.Repeat")
	}
	result, err := json.Marshal(stamp)
	if err != nil {
		fail("stdlib-manifest", err.Error())
	}
	c.files[manifest] = append(result, '\n')
}

const readerRuntime = `use crate::go_ptr::Ptr;
use crate::go_slice::Slice;
use crate::go_string::Str;
use std::rc::Rc;

pub type GError = Option<Rc<Str>>;
pub type ReadResult = (i64, GError);

std::thread_local! {
    static EOF: Rc<Str> = Rc::new(Str::new(b"EOF"));
    static UNEXPECTED_EOF: Rc<Str> = Rc::new(Str::new(b"unexpected EOF"));
}

pub fn eof() -> GError {
    EOF.with(|e| Some(e.clone()))
}

pub fn unexpected_eof() -> GError {
    UNEXPECTED_EOF.with(|e| Some(e.clone()))
}

fn is_eof(err: &GError) -> bool {
    err.as_ref().is_some_and(|err| EOF.with(|e| Rc::ptr_eq(e, err)))
}

// None is the zero interface. Some may hold a boxed, nil concrete pointer.
// Cloning the interface preserves that distinction, and never clones the reader state.
#[derive(Clone, Default)]
pub struct Reader(Option<Rc<dyn Fn(Slice<u8>) -> ReadResult>>);

impl Reader {
    pub fn from_fn(f: impl Fn(Slice<u8>) -> ReadResult + 'static) -> Self {
        Self(Some(Rc::new(f)))
    }

    pub fn is_nil(&self) -> bool {
        self.0.is_none()
    }

    pub fn read(&self, buf: Slice<u8>) -> ReadResult {
        (self.0.as_ref().expect("nil Go io.Reader"))(buf)
    }
}

#[derive(Clone, Default)]
pub struct ReaderAt(Option<Rc<dyn Fn(Slice<u8>, i64) -> ReadResult>>);

impl ReaderAt {
    pub fn from_fn(f: impl Fn(Slice<u8>, i64) -> ReadResult + 'static) -> Self {
        Self(Some(Rc::new(f)))
    }

    pub fn is_nil(&self) -> bool {
        self.0.is_none()
    }

    pub fn read_at(&self, buf: Slice<u8>, off: i64) -> ReadResult {
        (self.0.as_ref().expect("nil Go io.ReaderAt"))(buf, off)
    }
}

struct BytesState {
    data: Slice<u8>,
    pos: i64,
}

#[derive(Clone, Default)]
pub struct BytesReader(Ptr<BytesState>);

pub fn new_bytes_reader(data: Slice<u8>) -> BytesReader {
    BytesReader(Ptr::new(BytesState { data, pos: 0 }))
}

impl BytesReader {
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

    pub fn read(&self, buf: Slice<u8>) -> ReadResult {
        self.0.with_mut(|s| {
            if s.pos >= s.data.len() {
                return (0, eof());
            }
            // The original header (and length) is kept, but bytes.Reader
            // sees later writes into the same backing storage.
            let n = buf.copy_from(s.data.view(Some(s.pos as usize), None, None));
            s.pos += n;
            (n, None)
        })
    }

    pub fn read_at(&self, buf: Slice<u8>, off: i64) -> ReadResult {
        // Go checks this before dereferencing a possibly nil receiver.
        if off < 0 {
            return (0, Some(Rc::new(Str::new(b"bytes.Reader.ReadAt: negative offset"))));
        }
        self.0.with(|s| {
            if off >= s.data.len() {
                return (0, eof());
            }
            let n = buf.copy_from(s.data.view(Some(off as usize), None, None));
            (n, if n < buf.len() { eof() } else { None })
        })
    }
}

#[derive(Clone)]
struct SectionState {
    inner: ReaderAt,
    base: i64,
    pos: i64,
    limit: i64,
}

#[derive(Clone, Default)]
pub struct SectionReader(Ptr<SectionState>);

pub fn new_section_reader(inner: ReaderAt, off: i64, n: i64) -> SectionReader {
    // Preserve Go's bounded positive addition AND the signed wrap behavior
    // for negative lengths. In particular, do not use saturating_add here.
    let limit = if off <= i64::MAX.wrapping_sub(n) {
        n.wrapping_add(off)
    } else {
        i64::MAX
    };
    SectionReader(Ptr::new(SectionState {
        inner,
        base: off,
        pos: off,
        limit,
    }))
}

impl SectionReader {
    pub fn size(&self) -> i64 {
        // Go's declared size uses the original bounds, not the live cursor
        // or how many bytes the underlying ReaderAt can currently supply.
        self.0.with(|s| s.limit.wrapping_sub(s.base))
    }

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

    pub fn read(&self, mut buf: Slice<u8>) -> ReadResult {
        let s = self.0.with(Clone::clone);
        if s.pos >= s.limit {
            return (0, eof());
        }
        let max = s.limit.wrapping_sub(s.pos);
        if buf.len() > max {
            buf = buf.view(None, Some(usize::try_from(max).expect("slice bound out of range")), None);
        }
        let (n, err) = s.inner.read_at(buf, s.pos);
        // Never hold a RefCell borrow over a call into the underlying reader.
        self.0.with_mut(|current| current.pos = current.pos.wrapping_add(n));
        (n, err)
    }

    pub fn read_at(&self, mut buf: Slice<u8>, off: i64) -> ReadResult {
        // A negative relative offset is EOF, even on a typed nil SectionReader.
        if off < 0 {
            return (0, eof());
        }
        let s = self.0.with(Clone::clone);
        if off >= s.limit.wrapping_sub(s.base) {
            return (0, eof());
        }
        let start = off.wrapping_add(s.base);
        let max = s.limit.wrapping_sub(start);
        if buf.len() > max {
            buf = buf.view(None, Some(usize::try_from(max).expect("slice bound out of range")), None);
            let (n, err) = s.inner.read_at(buf, start);
            return (n, if err.is_none() { eof() } else { err });
        }
        s.inner.read_at(buf, start)
    }
}

pub fn read_full(r: Reader, buf: Slice<u8>) -> ReadResult {
    let need = buf.len();
    read_until_minimum(r, buf, need)
}

fn read_until_minimum(r: Reader, buf: Slice<u8>, min: i64) -> ReadResult {
    let mut n: i64 = 0;
    let mut err = None;
    while n < min && err.is_none() {
        let window = buf.view(Some(usize::try_from(n).expect("slice bound out of range")), None, None);
        let (count, failure) = r.read(window);
        n = n.wrapping_add(count);
        err = failure;
    }
    if n >= min {
        err = None;
    } else if n > 0 && is_eof(&err) {
        err = unexpected_eof();
    }
    (n, err)
}
`
