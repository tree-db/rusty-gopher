package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const ownedBufferPath = "bytes/buffer.go"
const ownedBufferHash = "4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119"

type ownedBufferCall struct {
	buffer *types.Var
	kind   string
}

func (e Emitter) ownedBufferVar(g *ast.GenDecl) *types.Var {
	if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil
	}
	d := g.Specs[0].(*ast.ValueSpec)
	if len(d.Names) != 1 || len(d.Values) != 0 {
		return nil
	}
	v, _ := e.p.Info.Defs[d.Names[0]].(*types.Var)
	if v != nil && e.readerKind(types.NewPointer(v.Type())) == byteBuffer {
		return v
	}
	return nil
}

// We can transfer the backing storage only if no Go alias to this Buffer
// or its bytes can exist before the owning function returns. Nothing here
// changes methods on an already-supported *bytes.Buffer.
func (e Emitter) planOwnedBuffers(f *ast.FuncDecl) (map[*types.Var]bool, map[*ast.CallExpr]ownedBufferCall) {
	if f.Body == nil {
		return nil, nil
	}
	info := e.p.Info
	var owned map[*types.Var]bool
	var locals []*types.Var
	for _, s := range f.Body.List {
		d, ok := s.(*ast.DeclStmt)
		if !ok {
			continue
		}
		g, _ := d.Decl.(*ast.GenDecl)
		if v := e.ownedBufferVar(g); v != nil {
			if e.nativeStartupMarshalLocal(f, v) {
				continue // this sole proved owner has a live shared Writer alias
			}
			if owned == nil {
				owned = map[*types.Var]bool{}
			}
			owned[v] = true
			locals = append(locals, v)
		}
	}
	if len(owned) == 0 {
		return nil, nil
	}
	varOf := func(x ast.Expr) (*ast.Ident, *types.Var) {
		id, ok := ast.Unparen(x).(*ast.Ident)
		if !ok {
			return nil, nil
		}
		v, _ := info.Uses[id].(*types.Var)
		return id, v
	}
	terminal := map[*ast.CallExpr]bool{}
	allowed := map[*ast.Ident]bool{}
	requiresOwned := map[*types.Var]bool{}
	badMethod := map[*types.Var]ast.Node{}
	otherUse := map[*types.Var]ast.Node{}
	calls := map[*ast.CallExpr]ownedBufferCall{}
	ast.Inspect(f.Body, func(n ast.Node) bool {
		switch q := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if len(q.Results) == 1 {
				if call, ok := ast.Unparen(q.Results[0]).(*ast.CallExpr); ok {
					terminal[call] = true
				}
			}
		case *ast.CallExpr:
			s, ok := ast.Unparen(q.Fun).(*ast.SelectorExpr)
			if !ok {
				return true
			}
			if id, v := varOf(s.X); owned[v] {
				m := info.Selections[s]
				if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 {
					return true
				}
				fn := m.Obj().(*types.Func)
				if e.readerKind(fn.Type().(*types.Signature).Recv().Type()) != byteBuffer {
					return true
				}
				switch fn.Name() {
				case "Bytes":
					if e.c.localTestBufferReads[q] {
						return true // Ordinary addressable local, not a terminal transfer.
					}
					requiresOwned[v] = true
					if !terminal[q] {
						e.reject(q, "owned bytes.Buffer.Bytes must be the sole direct return expression")
					}
				case "WriteString":
					requiresOwned[v] = true
				case "Write":
				default:
					if badMethod[v] == nil {
						badMethod[v] = q
					}
					return true
				}
				allowed[id] = true
				calls[q] = ownedBufferCall{v, fn.Name()}
				return true
			}
			if e.c.pkgs["fmt"] != nil || len(q.Args) < 2 {
				return true
			}
			pkgID, ok := ast.Unparen(s.X).(*ast.Ident)
			if !ok {
				return true
			}
			pkg, ok := info.ObjectOf(pkgID).(*types.PkgName)
			fn, fnOK := info.ObjectOf(s.Sel).(*types.Func)
			if !ok || !fnOK || fn.Pkg() == nil || fn.Pkg() != pkg.Imported() || fn.Pkg().Path() != "fmt" || fn.Name() != "Fprintf" {
				return true
			}
			ptr, ok := ast.Unparen(q.Args[0]).(*ast.UnaryExpr)
			if !ok || ptr.Op != token.AND {
				return true
			}
			if id, v := varOf(ptr.X); owned[v] {
				requiresOwned[v] = true
				allowed[id] = true
				calls[q] = ownedBufferCall{v, "Fprintf"}
			}
		}
		return true
	})
	ast.Inspect(f.Body, func(n ast.Node) bool {
		if id, ok := n.(*ast.Ident); ok {
			if v, ok := info.Uses[id].(*types.Var); ok && owned[v] && !allowed[id] && otherUse[v] == nil {
				otherUse[v] = id
			}
		}
		return true
	})
	// A variable gets one representation for its entire lifetime. A
	// method that needs ownership cannot be mixed with a shared handle.
	// Ordinary Write alone can keep the earlier exclusive mode; other
	// uses with no exclusive requirement must pass the shared lowering's
	// own value-copy, stream and address-taking checks.
	for _, v := range locals {
		if requiresOwned[v] {
			if e.c.heapClasses == "" {
				e.reject(f, "owned bytes.Buffer requires the pinned Go heap profile")
			}
			if n := badMethod[v]; n != nil {
				e.reject(n, "owned bytes.Buffer permits only Write, WriteString, and terminal Bytes")
			}
			if n := otherUse[v]; n != nil {
				e.reject(n, "owned bytes.Buffer cannot be copied, captured, or passed by address")
			}
		} else if badMethod[v] != nil || otherUse[v] != nil || e.c.heapClasses == "" {
			delete(owned, v)
		}
	}
	for call, plan := range calls {
		if !owned[plan.buffer] {
			delete(calls, call)
		}
	}
	return owned, calls
}

func (e Emitter) emitOwnedBufferDecl(g *ast.GenDecl) (string, bool) {
	v := e.ownedBufferVar(g)
	if !e.ownedBuffers[v] {
		return "", false
	}
	e.c.usesSlice = true
	e.c.usesOwnedBuffers = true
	return "let mut " + e.object(v, v.Name()) + " = crate::go_slice::OwnedWriteBuffer::default();\n", true
}

func (e Emitter) emitOwnedBufferCall(q *ast.CallExpr, b ownedBufferCall) string {
	dst := e.object(b.buffer, b.buffer.Name())
	if b.kind == "Bytes" {
		return dst + ".into_bytes()"
	}
	// Stage operands before taking the mutable borrow of the destination.
	var load, write string
	switch b.kind {
	case "Write":
		e.c.noteByteContentsArgument(q.Args[0])
		load = e.eval(q.Args[0], types.NewSlice(types.Typ[types.Byte]))
		write = "_g_buf_input.with_values(|v| " + dst + ".append_raw(v))"
	case "WriteString":
		load = e.eval(q.Args[0], types.Typ[types.String])
		write = dst + ".append_raw(_g_buf_input.bytes())"
	case "Fprintf":
		format := *q
		format.Args = q.Args[1:]
		load = e.formatBytes(&format, false)
		write = dst + ".append_raw(&_g_buf_input)"
	}
	return "{ let _g_buf_input = " + load + "; let _g_buf_count = " + write +
		"; (_g_buf_count, <" + e.errorType() + ">::default()) }"
}

func (c *Compiler) stampOwnedBuffers() {
	env := exec.Command("go", "env", "GOROOT")
	env.Dir = c.root
	root, err := env.Output()
	if err != nil {
		fail("buffer-profile", err.Error())
	}
	src, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "src", ownedBufferPath))
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(src)) != ownedBufferHash {
		fail("buffer-profile", "Go source differs: "+ownedBufferPath)
	}
	c.files["go2rust-owned-buffer.json"] = []byte(fmt.Sprintf(`{"profile":%q,"source":%q,"sha256":%q,"scope":"write-only local values with terminal Bytes transfer"}`+"\n", heapMode, ownedBufferPath, ownedBufferHash))
}

const ownedBufferRuntime = `
// The local buffer is proven unaliased until the owner returns. Rust's
// physical Vec capacity need not equal Go's observable slice capacity.
#[derive(Default)]
pub(crate) struct OwnedWriteBuffer {
    data: Vec<u8>,
    go_cap: usize,
}
impl OwnedWriteBuffer {
    pub(crate) fn append_raw(&mut self, src: &[u8]) -> i64 {
        let end = self.data.len().checked_add(src.len()).expect("bytes.Buffer: too large");
        if end > self.go_cap {
            self.go_cap = if self.go_cap == 0 && end <= 64 {
                64
            } else {
                // No reads: off is zero, so the sliding branch cannot be
                // selected after tryGrowByReslice fails.
                let want = end.max(self.go_cap.checked_mul(2).expect("bytes.Buffer: too large"));
                go_heap_cap(want, 0, 1, false)
            };
            self.data.reserve_exact(self.go_cap - self.data.len());
        }
        self.data.extend_from_slice(src);
        src.len() as i64
    }
    pub(crate) fn into_bytes(mut self) -> Slice<u8> {
        if self.go_cap == 0 { return Slice::default(); }
        let len = self.data.len();
        self.data.resize(self.go_cap, 0);
        Slice { store: Some(Rc::new(RefCell::new(self.data))),
            off: 0, len, cap: self.go_cap }
    }
}
`
