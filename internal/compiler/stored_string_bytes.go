package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
)

// A direct store into an element of a slice marks the RHS heap-escaping
// and potentially mutated in cmd/compile's pinned no-inline profile.
// An indexed []string input cannot become the direct constant or string
// addition that Go's walk handles differently. Narrower than an escape
// guess about arbitrary assignments, returns, calls, or selectors.
func (c *Compiler) collectStoredStringBytes() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if outer, ok := n.(*ast.CallExpr); ok && c.splitHeapStore(p, outer) {
					c.requireStringHeapCopy(ast.Unparen(outer.Args[0]).(*ast.CallExpr))
				}
				a, ok := n.(*ast.AssignStmt)
				if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
					return true
				}
				dst, ok := ast.Unparen(a.Lhs[0]).(*ast.IndexExpr)
				if !ok || !types.Identical(p.Info.TypeOf(dst.X), types.NewSlice(types.NewSlice(types.Typ[types.Byte]))) {
					return true
				}
				call, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
				if !ok || !dynamicStringBytes(p.Info, call) || !goBytes(p.Info.TypeOf(call)) {
					return true
				}
				src, ok := ast.Unparen(call.Args[0]).(*ast.IndexExpr)
				if !ok || !types.Identical(p.Info.TypeOf(src.X), types.NewSlice(types.Typ[types.String])) {
					return true
				}
				c.requireStringHeapCopy(call)
				return true
			})
		}
	}
}

func (c *Compiler) requireStringHeapCopy(call *ast.CallExpr) {
	if !c.heapNoInline {
		c.bad(call.Pos(), "byte-heap-profile", "stored string-to-byte copy requires the pinned no-inline append profile")
	}
	if c.storedStringBytes == nil {
		c.storedStringBytes = map[*ast.CallExpr]bool{}
	}
	c.storedStringBytes[call] = true
}

// With inlining disabled, the original standard Split forwards its source
// to genSplit, which stores it into the returned slice of headers. Its
// escaping (not make-length-clamped) source can be observed in the final
// view's capacity. Proof for a direct variable read, not a foldable or
// specialized concatenation expression.
func (c *Compiler) splitHeapStore(p *Package, call *ast.CallExpr) bool {
	if len(call.Args) != 2 {
		return false
	}
	if f := c.standardBytesFunc(p, call); f == nil || f.Name() != "Split" {
		return false
	}
	x, ok := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if !ok || !dynamicStringBytes(p.Info, x) || !goBytes(p.Info.TypeOf(x)) {
		return false
	}
	id, ok := ast.Unparen(x.Args[0]).(*ast.Ident)
	if !ok {
		return false
	}
	v, ok := p.Info.Uses[id].(*types.Var)
	return ok && v.Pkg() == p.Type && v.Parent() == p.Type.Scope() && types.Identical(v.Type(), types.Typ[types.String])
}

func (c *Compiler) emitStoredStringByteProof() {
	sources := map[string]string{
		"bytes/bytes.go":                        "2228844174e0f9b5e751bade463cb9ad5f0cd8ef209f5cabcb3cc18d8844438c",
		"cmd/compile/internal/escape/assign.go": "7449e3f11aaea30023fa392f71f1112d187201620ae123bd457aceac5725ff5b",
		"cmd/compile/internal/escape/escape.go": "024f78d137d468634fee98e8029e378f2567d2e1622d697ef06bf5e9daaccf20",
		"cmd/compile/internal/escape/expr.go":   "8d6248057a399e187bca7e743945df1cf8ff538b0c51fc2cc8a2b767a8e19e3f",
		"cmd/compile/internal/walk/convert.go":  "dff79da5df66cd29cb7352291d09a457b4a81e4575028fc4537a227f565156b5",
	}
	// Hash compiler sources from the same Go selected and verified in
	// the source module. The launch directory can select another Go.
	if c.heapGoRoot == "" {
		fail("byte-heap-profile", "stored string conversion requires the verified Go root")
	}
	for rel, sum := range sources {
		data, err := os.ReadFile(filepath.Join(c.heapGoRoot, "src", rel))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != sum {
			fail("byte-heap-profile", "toolchain source differs: "+rel)
		}
	}
	proof := "heap-escaping byte copies: indexed [][]byte store and exact bytes.Split source of a global string"
	if c.returnedFormatBytes {
		proof += "; direct returned []byte of exact literal fmt.Sprintf, pinned no-inline"
		sources["runtime/string.go"] = "ba5aca9b7febcacdbe0e49c308768d79e09da1b2ddd4184e973d9f0c33b95c75"
		// The no-inline append profile separately verifies this source
		// before any code is emitted.
	}
	data, err := json.MarshalIndent(struct {
		Proof   string            `json:"proof"`
		Sources map[string]string `json:"compiler_source_sha256"`
	}{proof, sources}, "", "  ")
	if err != nil {
		fail("byte-heap-profile", err.Error())
	}
	c.files["go2rust-stored-string-byte-profile.json"] = append(data, '\n')
}

const storedStringByteRuntime = `
pub(crate) fn stored_string_bytes(src: crate::go_string::Str) -> Slice<u8> {
    let raw = src.bytes();
    let len = raw.len();
    let cap = go_heap_cap(len, 0, 1, false);
    let mut out = vec![0; cap];
    out[..len].copy_from_slice(raw);
    Slice { store: Some(Rc::new(RefCell::new(out))), off: 0, len, cap }
}
`

// A local exact io.Writer is provably monomorphic if its declaration
// invokes a same-package constructor returning only &T{...}, and every
// use is a direct Write receiver. There is no interface parameter,
// field, captured writable slot, address-taking, or escaped handle.
func (c *Compiler) knownByteWriter(p *Package, n *ast.CallExpr, parents []ast.Node) *types.Func {
	e := Emitter{c: c, p: p}
	selection := func(x *ast.SelectorExpr) bool {
		m := p.Info.Selections[x]
		return m != nil && m.Kind() == types.MethodVal && m.Obj().Name() == "Write" &&
			m.Obj().Pkg() != nil && m.Obj().Pkg().Path() == "io" && e.readerKind(m.Recv()) == streamWriter
	}
	sel, ok := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if !ok || !selection(sel) {
		return nil
	}
	id, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := p.Info.Uses[id].(*types.Var)
	if !ok || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() {
		return nil
	}
	var scope *ast.FuncDecl
	for i := len(parents) - 1; i >= 0; i-- {
		if f, ok := parents[i].(*ast.FuncDecl); ok {
			scope = f
			break
		}
	}
	if scope == nil || scope.Body == nil {
		return nil
	}
	var ctor *ast.CallExpr
	var stack []ast.Node
	valid := true
	ast.Inspect(scope.Body, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		x, ok := n.(*ast.Ident)
		if !ok {
			return true
		}
		if p.Info.Defs[x] == v {
			validDef := false
			if a, ok := stack[len(stack)-2].(*ast.AssignStmt); ok &&
				a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 && a.Lhs[0] == x {
				ctor, validDef = ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
			}
			valid = valid && validDef
		} else if p.Info.Uses[x] == v {
			// Ignore wrapping parens, but require a selector then call.
			i := len(stack) - 2
			var recv ast.Expr = x
			for i >= 0 {
				b, ok := stack[i].(*ast.ParenExpr)
				if !ok {
					break
				}
				recv = b
				i--
			}
			if y, ok := stack[i].(*ast.SelectorExpr); ok && y.X == recv && selection(y) {
				var head ast.Expr = y
				i--
				for i >= 0 {
					b, ok := stack[i].(*ast.ParenExpr)
					if !ok {
						break
					}
					head = b
					i--
				}
				if call, ok := stack[i].(*ast.CallExpr); ok && call.Fun == head {
					return true
				}
			}
			valid = false
		}
		return true
	})
	if !valid || ctor == nil {
		return nil
	}
	ctorID, ok := ast.Unparen(ctor.Fun).(*ast.Ident)
	if !ok {
		return nil
	}
	makeWriter, ok := p.Info.Uses[ctorID].(*types.Func)
	if !ok {
		return nil
	}
	body := e.localBody(makeWriter)
	if body == nil || len(body.Body.List) != 1 {
		return nil
	}
	ret, ok := body.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	addr, ok := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
	if !ok || addr.Op != token.AND {
		return nil
	}
	lit, ok := ast.Unparen(addr.X).(*ast.CompositeLit)
	if !ok {
		return nil
	}
	if _, ok := p.Info.TypeOf(lit).Underlying().(*types.Struct); !ok {
		return nil
	}
	method := types.NewMethodSet(p.Info.TypeOf(addr)).Lookup(nil, "Write")
	if method == nil || len(method.Index()) != 1 {
		return nil
	}
	fn, _ := method.Obj().(*types.Func)
	return fn
}
