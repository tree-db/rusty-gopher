package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
	"strings"
)

// An ordered Example can compute stock TrimSpace on a true Go string
// constant at generation time. It needs neither a string-view ABI switch
// nor an emitted stdlib adapter. Ordinary/dynamic TrimSpace keeps exactly
// the existing fallback, and this admits no new import or callable value.
func (e Emitter) literalExampleTrimSpace(n *ast.CallExpr) (string, bool) {
	if !e.example || !e.c.stockStringByte || e.genericName != "" || n.Ellipsis.IsValid() || len(n.Args) != 1 {
		return "", false
	}
	f := e.c.standardImportedFunc(e.p, n)
	if f == nil || f.Pkg().Path() != "strings" || f.Name() != "TrimSpace" || f.Pkg().Scope().Lookup("TrimSpace") != f {
		return "", false
	}
	sig := f.Type().(*types.Signature)
	str := types.Typ[types.String]
	if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), str) || !types.Identical(sig.Results().At(0).Type(), str) {
		return "", false
	}
	v := e.p.Info.Types[n.Args[0]].Value
	if v == nil || v.Kind() != constant.String {
		return "", false
	}
	// Go strings can contain arbitrary bytes. The exact standard
	// TrimSpace stops at an invalid UTF-8 byte; never normalize through
	// Unicode or Rust character replacement during the fold or emission.
	out := strings.TrimSpace(constant.StringVal(v))
	return "crate::go_string::Str::new(" + rustByteLiteral(out) + ")", true
}
