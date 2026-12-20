package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// Go TrimRight treats an all-ASCII cutset as a byte set, even when the
// input contains malformed UTF-8. Preserve arbitrary source bytes and
// do not claim the Unicode cutset path.
func isASCIITrimRightTarget(fn *types.Func) bool {
	return fn != nil && fn.Pkg() != nil && fn.Pkg().Path() == "strings" && fn.Name() == "TrimRight" &&
		fn.Pkg().Scope().Lookup("TrimRight") == fn
}

func (e Emitter) asciiTrimRightCall(n *ast.CallExpr) string {
	fn := e.c.standardImportedFunc(e.p, n)
	if !isASCIITrimRightTarget(fn) {
		return ""
	}
	st := types.Typ[types.String]
	f := fn.Type().(*types.Signature)
	if f.Recv() != nil || f.Variadic() || f.TypeParams().Len() != 0 || f.Params().Len() != 2 || f.Results().Len() != 1 ||
		!types.Identical(f.Params().At(0).Type(), st) || !types.Identical(f.Params().At(1).Type(), st) ||
		!types.Identical(f.Results().At(0).Type(), st) || len(n.Args) != 2 || n.Ellipsis.IsValid() {
		e.reject(n, "unsupported ASCII TrimRight call form")
	}
	cutv := e.p.Info.Types[ast.Unparen(n.Args[1])].Value
	if cutv == nil || cutv.Kind() != constant.String {
		e.reject(n, "TrimRight requires a constant ASCII cutset")
	}
	cut := constant.StringVal(cutv)
	if len(cut) > 64 {
		e.reject(n, "TrimRight cutset exceeds the ASCII adapter limit")
	}
	for i := 0; i < len(cut); i++ {
		if cut[i] >= 128 {
			e.reject(n, "TrimRight requires a constant ASCII cutset")
		}
	}
	host := e.eval(n.Args[0], st)
	if cut == "" {
		return host
	}
	return "{ let _g_trim_host = " + host + "; let _g_trim_n = { let _g_trim_bytes = _g_trim_host.bytes(); let mut _g_trim_end = _g_trim_bytes.len(); while _g_trim_end != 0 && (" + rustByteLiteral(cut) + ").contains(&_g_trim_bytes[_g_trim_end - 1]) { _g_trim_end -= 1; } _g_trim_end }; if _g_trim_n == _g_trim_host.len() { _g_trim_host } else { _g_trim_host.view(Some(0), Some(_g_trim_n)) } }"
}
