package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
)

const bufferedReadStringFeature = "bufio.Reader.ReadString (live copied fragments and native status)"

func (e Emitter) exactBufferedReadString(call *ast.CallExpr, f *types.Func) bool {
	return e.c.pkgs["bufio"] == nil && exactBufferedReadStringMethod(e.p.Info, call, f)
}

func exactBufferedReadStringMethod(info *types.Info, call *ast.CallExpr, f *types.Func) bool {
	if info == nil || call == nil || f == nil || f.Pkg() == nil || f.Pkg().Path() != "bufio" || f.Name() != "ReadString" ||
		len(call.Args) != 1 || call.Ellipsis.IsValid() {
		return false
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	sig, _ := f.Type().(*types.Signature)
	if sel == nil || sig == nil || sig.Recv() == nil ||
		!liveFileStockPtr(sig.Recv().Type(), "bufio", "Reader") || sig.Variadic() ||
		sig.Params().Len() != 1 || sig.Results().Len() != 2 {
		return false
	}
	s := info.Selections[sel]
	return s != nil && s.Kind() == types.MethodVal && len(s.Index()) == 1 &&
		s.Obj() == f && types.Identical(s.Recv(), sig.Recv().Type()) &&
		types.Identical(sig.Params().At(0).Type(), types.Typ[types.Byte]) &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) &&
		types.Identical(sig.Results().At(1).Type(), types.Universe.Lookup("error").Type())
}

func (c *Compiler) checkBufferedReadStringSource() {
	// The Go provider is itself pinned by the compiler profile. Check
	// the file that owns ReadString, collectFragments and ReadSlice.
	const expected = "0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b"
	raw, err := os.ReadFile(filepath.Join(c.heapGoRoot, "src", "bufio", "bufio.go"))
	if err != nil || len(raw) != 22499 || fmt.Sprintf("%x", sha256.Sum256(raw)) != expected {
		fail("stdlib-profile", bufferedReadStringFeature+" requires the pinned bufio/bufio.go")
	}
}

func (c *Compiler) bufferedReadStringSource() []byte {
	source := bufferedReadStringRuntime
	if c.usesErrorValues() {
		source = replaceJSONV1Live(source,
			"err.as_ref().zip(buffer_full().as_ref()).is_some_and(|(got, full)| Rc::ptr_eq(got, full))",
			"crate::go_error::error_eq(&err, &buffer_full())")
	}
	return []byte(source)
}

const bufferedReadStringRuntime = `
impl BufferedReader {
    pub(crate) fn read_string(&self, delimiter: u8) -> (Str, GError) {
        let mut owned = Vec::new();
        loop {
            let (part, err) = self.read_slice(delimiter);
            // ReadSlice lends a view invalidated by its next refill.
            // Copy now, even when the same result carries EOF or error.
            part.with_values(|values| owned.extend_from_slice(values));
            let full = err.as_ref().zip(buffer_full().as_ref()).is_some_and(|(got, full)| Rc::ptr_eq(got, full));
            if !full {
                return (Str::new(&owned), err);
            }
        }
    }
}
`
