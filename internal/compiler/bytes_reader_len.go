package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
)

const bytesReaderLenFeature = "bytes.Reader.Len (direct unread byte count)"
const bytesReaderLenSourceSHA = "5b42a3100971836c10b1e0d3699b46cffd41c8be23d09e1642ee42ff795dc6ab"

func (e Emitter) emitBytesReaderLen(call *ast.CallExpr, receiver ast.Expr, f *types.Func) string {
	sig := f.Type().(*types.Signature)
	if f.Pkg() == nil || f.Pkg().Path() != "bytes" || f.Name() != "Len" ||
		sig.Recv() == nil || e.readerKind(sig.Recv().Type()) != bytesReader ||
		!types.Identical(sig.Recv().Type(), e.p.Info.TypeOf(receiver)) ||
		sig.Variadic() || sig.Params().Len() != 0 || len(call.Args) != 0 || call.Ellipsis.IsValid() ||
		sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) ||
		!e.c.literalNumericProfile() {
		e.reject(call, bytesReaderLenFeature+" requires the exact stock direct Go 1.26.3 linux/amd64 method")
	}
	e.c.usesReaderIO, e.c.usesBytesReaderLen = true, true
	return e.emitStreamMethodCall(call, receiver, sig, "len")
}

func (c *Compiler) appendBytesReaderLen(rt []byte, provided []string) ([]byte, []string) {
	if !c.usesBytesReaderLen {
		return rt, provided
	}
	root := filepath.Dir(filepath.Dir(c.pinnedIOPath("bytes.Reader.Len")))
	b, err := os.ReadFile(filepath.Join(root, "bytes", "reader.go"))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != bytesReaderLenSourceSHA {
		fail("stdlib-profile", bytesReaderLenFeature+" requires pinned Go 1.26.3 bytes/reader.go")
	}
	return append(rt, bytesReaderLenRuntime...), append(provided, bytesReaderLenFeature)
}

const bytesReaderLenRuntime = `
impl BytesReader {
    pub fn len(&self) -> i64 {
        self.0.with(|s| {
            let len = s.data.len();
            if s.pos >= len { 0 } else { len.wrapping_sub(s.pos) }
        })
    }
}
`
