package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
)

const stringReaderSeekFeature = "strings.Reader.Seek (exact direct method with live signed cursor)"

func (e Emitter) exactStringReaderSeek(call *ast.CallExpr, f *types.Func) bool {
	if f == nil || !e.c.stockStringByte || !e.c.stockRegularReadIO || e.c.pkgs["strings"] != nil ||
		f.Pkg() == nil || f.Pkg().Path() != "strings" || f.Name() != "Seek" ||
		call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return false
	}
	sig := f.Type().(*types.Signature)
	return sig.Recv() != nil && e.readerKind(sig.Recv().Type()) == stringReader &&
		!sig.Variadic() && sig.TypeParams().Len() == 0 && sig.Params().Len() == 2 && sig.Results().Len() == 2 &&
		types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int64]) &&
		types.Identical(sig.Params().At(1).Type(), types.Typ[types.Int]) &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int64]) &&
		goError(sig.Results().At(1).Type())
}

// Seek can be hidden behind a direct callee, recursive component or opaque
// callback. Activate the existing checked-call reachability closure only
// when the selected graph contains an exact stock Seek.
func (c *Compiler) collectStringReaderSeekOrder() {
	if !c.stockStringByte || !c.stockRegularReadIO || c.pkgs["strings"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			active := false
			ast.Inspect(file, func(n ast.Node) bool {
				if active {
					return false
				}
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				call, ok := n.(*ast.CallExpr)
				if !ok {
					return true
				}
				sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				if !ok || sel.Sel.Name != "Seek" {
					return true
				}
				s := p.Info.Selections[sel]
				if s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 {
					return true
				}
				f, _ := s.Obj().(*types.Func)
				active = e.exactStringReaderSeek(call, f)
				return !active
			})
			if active {
				c.stringReaderSeekCallees = c.checkedOrderCallees(unknownMayReachStringReaderSeek)
				return
			}
		}
	}
}

func (e Emitter) stringReaderSeekOrderOperands(group []ast.Expr) bool {
	return e.c.stringReaderSeekCallees != nil &&
		e.checkedOrderOperands(group, e.c.stringReaderSeekCallees, unknownMayReachStringReaderSeek)
}

func unknownMayReachStringReaderSeek(e Emitter, call *ast.CallExpr, f *types.Func) bool {
	// The exact, pinned constructor has no callback or Seek. Exempt only a
	// direct stock call; its argument subtree is still checked. A function
	// value, method dispatcher or other unproved callee stays conservative.
	if f == nil || f.Name() != "NewReader" || f.Pkg() == nil || f.Pkg().Path() != "strings" ||
		e.c.standardImportedFunc(e.p, call) != f || f.Pkg().Scope().Lookup(f.Name()) != f ||
		!e.c.stockStringByte || !e.c.stockRegularReadIO {
		return true
	}
	sig := f.Type().(*types.Signature)
	return sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
		e.readerKind(sig.Results().At(0).Type()) != stringReader
}

func (c *Compiler) checkStringReaderSeekSources() {
	root := filepath.Dir(filepath.Dir(c.pinnedIOPath("strings.Reader.Seek")))
	for _, pin := range [...]struct{ path, sha string }{
		{"io/io.go", "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274"},
		{"strings/reader.go", "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"},
	} {
		raw, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(pin.path)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(raw)) != pin.sha {
			fail("stdlib-profile", "strings.Reader.Seek requires pinned Go 1.26.3 "+pin.path)
		}
	}
}

// Seek and all existing Reader aliases own the same signed byte cursor.
// Positions past EOF remain representable; only Read and WriterTo consult
// remaining(), and ReadAt never refers to that cursor. No io.Seeker
// interface erasure, Reset, or rune history is added by this adapter.
const stringReaderSeekRuntime = `
impl StringReader {
    pub fn seek(&self, offset: i64, whence: i64) -> (i64, GError) {
        self.0.with_mut(|s| {
            let absolute = match whence {
                0 => offset,
                1 => s.pos.wrapping_add(offset),
                2 => (s.data.len() as i64).wrapping_add(offset),
                _ => return (0, Some(Rc::new(Str::new(b"strings.Reader.Seek: invalid whence")))),
            };
            if absolute < 0 {
                return (0, Some(Rc::new(Str::new(b"strings.Reader.Seek: negative position"))));
            }
            s.pos = absolute;
            (absolute, None)
        })
    }
}
`
