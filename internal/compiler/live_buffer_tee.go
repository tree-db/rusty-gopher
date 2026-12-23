package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

const liveBufferTeeFeature = "io.TeeReader (ordinary live Reader and addressable bytes.Buffer)"

func (e Emitter) emitLiveBufferTee(call *ast.CallExpr) string {
	if !e.production() || e.genericName != "" || len(call.Args) != 2 {
		return ""
	}
	s, _ := ast.Unparen(call.Args[1]).(*ast.UnaryExpr)
	if s == nil || s.Op != token.AND || e.localByteBuffer(s.X) == nil {
		return ""
	}
	// This ordinary typed adapter deliberately starts with stable caller
	// objects: no re-evaluation of side-effecting source or target.
	if _, ok := ast.Unparen(call.Args[0]).(*ast.Ident); !ok {
		e.reject(call, liveBufferTeeFeature+" requires a direct Reader binding")
	}
	f := e.c.standardImportedFunc(e.p, call)
	if f == nil { e.reject(call, liveBufferTeeFeature+" requires stock io.TeeReader") }
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Params().Len() != 2 || !e.exactExampleTeeReaderCall(call, sig.Params().At(0).Type()) ||
		!e.c.literalNumericProfile() {
		e.reject(call, liveBufferTeeFeature+" requires the pinned ordinary typed signature")
	}
	readerKind := e.readerKind(e.p.Info.TypeOf(call.Args[0]))
	switch readerKind {
	case streamReader, bytesReader, stringReader:
	default:
		e.reject(call, liveBufferTeeFeature+" requires a represented non-callback cursor")
	}
	e.c.usesLiveBufferTee = true
	e.markStreamIO(byteBuffer)
	e.noteBufferWrite(call)
	return "crate::go_io::tee_to_live_buffer(" + e.eval(call.Args[0], sig.Params().At(0).Type()) +
		", " + e.eval(call.Args[1], nil) + ")"
}

const liveBufferTeeRuntime = `
pub(crate) fn tee_to_live_buffer(source: Reader, sink: BytesBuffer) -> Reader {
    // Evaluate and retain the two Go source objects once. Positional data
    // is neither prefetched nor copied to a replacement string or buffer.
    Reader::from_fn(move |buf| {
        let (n, error) = source.read(buf.clone());
        if n > 0 {
            let (written, write_error) = sink.write(buf.view(None, Some(n as usize), None));
            if write_error.is_some() {
                return (written, write_error);
            }
        }
        (n, error)
    })
}
`
