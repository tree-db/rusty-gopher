package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type bytealgOperation uint8

const (
	bytealgIndexString bytealgOperation = 1 << iota
	bytealgIndexRK
	bytealgLastIndexRK
	bytealgHash
	bytealgHashRev
	bytealgCutover
)

const bytealgPath = "internal/bytealg"
const stockStringlitePath = "internal/stringslite/strings.go"
const stockStringliteSHA = "764f3227e30300d0227b8c971aa718032232aa16370535476dd8e7e830fa4985"

var nativeBytealgSources = map[string]string{
	"internal/bytealg/bytealg.go":      "d13371f1998de1505505052cfdf98f27e7bd8840ce5aa4736235ec3f629a9ba1",
	"internal/bytealg/index_amd64.go":  "77d0b48b8915657b09447ba36b163134a0e3fd08a776668dbf2dadfda6915bb4",
	"internal/bytealg/index_native.go": "885de0c47293c3e4d7083972be04e365e66cc4e9411a59393b2b835fba3e3105",
	"internal/bytealg/index_amd64.s":   "f475516c44e8a0bcffbef3a08daec4842d42f0f5eb211857e8af0a81d2bdad8e",
}

func readBytealgPinnedSource(root, path, want string) []byte {
	p := filepath.Join(root, filepath.FromSlash(path))
	physical, err := filepath.EvalSymlinks(p)
	if err != nil || physical != p {
		fail("bytealg-profile", "expected original non-symlink source file: "+path)
	}
	data, err := os.ReadFile(p)
	if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != want {
		fail("bytealg-profile", "source identity mismatch: "+path)
	}
	return data
}

func (c *Compiler) stockStringliteSource(path string) []byte {
	if path == filepath.Join(c.root, filepath.FromSlash(stockStringlitePath)) {
		return c.stockStringliteBytes
	}
	return nil
}

func (e Emitter) stockStringliteSite(n ast.Node) bool {
	f := e.c.fs.File(n.Pos())
	return f != nil && e.p.ImportPath == "internal/stringslite" && e.c.stockStringliteSource(f.Name()) != nil
}

func (e Emitter) bytealgName(s *ast.SelectorExpr) types.Object {
	if !e.c.hasStandardBytealg || e.c.pkgs[bytealgPath] != nil || !stringBytealgImport(e.p, bytealgPath) {
		return nil
	}
	id, ok := ast.Unparen(s.X).(*ast.Ident)
	if !ok {
		return nil
	}
	p, ok := e.p.Info.Uses[id].(*types.PkgName)
	if !ok || p.Imported().Path() != bytealgPath {
		return nil
	}
	obj := e.p.Info.Uses[s.Sel]
	if obj == nil || obj.Pkg() != p.Imported() || p.Imported().Scope().Lookup(obj.Name()) != obj {
		return nil
	}
	return obj
}

func (e Emitter) exactBytealgCall(call *ast.CallExpr) (*ast.Ident, bytealgOperation, types.Type) {
	x := ast.Unparen(call.Fun)
	switch idx := x.(type) {
	case *ast.IndexExpr:
		x = ast.Unparen(idx.X)
	case *ast.IndexListExpr:
		x = ast.Unparen(idx.X)
	}
	s, ok := x.(*ast.SelectorExpr)
	if !ok || call.Ellipsis.IsValid() {
		return nil, 0, nil
	}
	f, _ := e.bytealgName(s).(*types.Func)
	if f == nil {
		return nil, 0, nil
	}
	var op bytealgOperation
	count := 2
	var in types.Type = types.Typ[types.String]
	var result types.Type = types.Typ[types.Int]
	switch f.Name() {
	case "IndexString":
		// The assembly entry point requires 2 <= len(needle) <= MaxLen.
		// Only this exact stock file guards both of its calls with those
		// bounds. Publicly exposing a total Rust search here would silently
		// admit other Go graphs outside the assembler's contract.
		if !e.stockStringliteSite(call) {
			return nil, 0, nil
		}
		op = bytealgIndexString
	case "Cutover":
		op, count, in = bytealgCutover, 1, types.Typ[types.Int]
	case "IndexRabinKarp":
		op = bytealgIndexRK
	case "LastIndexRabinKarp":
		op = bytealgLastIndexRK
	case "HashStr":
		op, count, result = bytealgHash, 1, types.Typ[types.Uint32]
	case "HashStrRev":
		op, count, result = bytealgHashRev, 1, types.Typ[types.Uint32]
	default:
		return nil, 0, nil
	}
	if len(call.Args) != count {
		return nil, 0, nil
	}
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.Variadic() {
		return nil, 0, nil
	}
	if op != bytealgIndexString && op != bytealgCutover {
		inst, ok := e.p.Info.Instances[s.Sel]
		if !ok || sig.TypeParams().Len() != 1 || inst.TypeArgs.Len() != 1 {
			return nil, 0, nil
		}
		var sigOK bool
		sig, sigOK = inst.Type.(*types.Signature)
		if !sigOK {
			return nil, 0, nil
		}
		in = types.Unalias(inst.TypeArgs.At(0))
		if !types.Identical(in, types.Typ[types.String]) && !goBytes(in) {
			return nil, 0, nil
		}
	} else if sig.TypeParams().Len() != 0 {
		return nil, 0, nil
	}
	if sig.Params().Len() != count {
		return nil, 0, nil
	}
	for i := 0; i < count; i++ {
		if !types.Identical(sig.Params().At(i).Type(), in) {
			return nil, 0, nil
		}
	}
	rc := 1
	if op == bytealgHash || op == bytealgHashRev {
		rc = 2
	}
	if sig.Results().Len() != rc {
		return nil, 0, nil
	}
	for i := 0; i < rc; i++ {
		if !types.Identical(sig.Results().At(i).Type(), result) {
			return nil, 0, nil
		}
	}
	return s.Sel, op, in
}

func (c *Compiler) collectBytealgOrder() {
	if !c.hasStandardBytealg {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				if c.bytealgOrder {
					return false
				}
				if x, ok := n.(ast.Expr); ok {
					t := p.Info.Types[x]
					if t.IsType() || t.Value != nil {
						return false
					}
				}
				if call, ok := n.(*ast.CallExpr); ok {
					id, _, _ := e.exactBytealgCall(call)
					if id != nil {
						c.bytealgOrder = true
						c.stringCursorOrder = true
					}
				}
				return !c.bytealgOrder
			})
			if c.bytealgOrder {
				return
			}
		}
	}
}

func (e Emitter) emitBytealgCall(n *ast.CallExpr) string {
	_, op, typ := e.exactBytealgCall(n)
	if op == 0 {
		return ""
	}
	e.c.bytealgOps |= op
	args := make([]string, len(n.Args))
	for i, x := range n.Args {
		args[i] = e.eval(x, typ)
	}
	if op == bytealgCutover {
		return "(" + args[0] + ").wrapping_add(16i64) / 8i64"
	}
	fn := map[bytealgOperation]string{bytealgIndexString: "indexed", bytealgIndexRK: "rk", bytealgLastIndexRK: "rk_last", bytealgHash: "hash", bytealgHashRev: "hash_rev"}[op]
	// Evaluate all Go arguments in the enclosing order before taking
	// either live slice borrow. Aliased inputs stay one shared backing.
	byteInput := goBytes(typ)
	e.c.usesSlice = e.c.usesSlice || byteInput
	var b strings.Builder
	b.WriteString("{ let _g_ba0 = " + args[0] + "; ")
	if len(args) == 2 {
		b.WriteString("let _g_ba1 = " + args[1] + "; ")
	}
	callee := "crate::go_bytealg::" + fn
	if !byteInput {
		argv := "_g_ba0.bytes()"
		if len(args) == 2 {
			argv += ", _g_ba1.bytes()"
		}
		b.WriteString(callee + "(" + argv + ")")
	} else if len(args) == 2 {
		b.WriteString("_g_ba0.with_values(|a| _g_ba1.with_values(|b| " + callee + "(a, b)))")
	} else {
		b.WriteString("_g_ba0.with_values(" + callee + ")")
	}
	b.WriteString(" }")
	return b.String()
}

// MaxLen is a real CPU-dependent variable, NOT a normal adapter constant.
// In precisely the unchanged stock stringslite branch only, choose the
// valid 31-byte tuning threshold without exposing a fake Go variable.
func (e Emitter) stockStringliteMaxLen(s *ast.SelectorExpr) bool {
	if !e.stockStringliteSite(s) {
		return false
	}
	v, ok := e.bytealgName(s).(*types.Var)
	if !ok || v.Name() != "MaxLen" || !types.Identical(v.Type(), types.Typ[types.Int]) {
		return false
	}
	e.c.usesStringliteMaxLen = true
	return true
}

func (c *Compiler) emitBytealg(top *strings.Builder) {
	if c.bytealgOps == 0 {
		return
	}
	// Cutover is architecture-specific. Require the actual checked stock
	// exports with no Go flag or experiment overlay.
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOFLAGS", "GOEXPERIMENT")
	cmd.Dir = c.root
	raw, err := cmd.Output()
	env := map[string]string{}
	if err != nil || json.Unmarshal(raw, &env) != nil || env["GOVERSION"] != "go1.26.3" ||
		env["GOOS"] != "linux" || env["GOARCH"] != "amd64" || env["GOAMD64"] != "v1" ||
		env["GOFLAGS"] != "" || env["GOEXPERIMENT"] != "" {
		fail("bytealg-profile", "requires Go 1.26.3 linux/amd64 v1 with empty GOFLAGS and GOEXPERIMENT")
	}
	for _, p := range []string{"internal/bytealg/bytealg.go", "internal/bytealg/index_amd64.go",
		"internal/bytealg/index_native.go", "internal/bytealg/index_amd64.s"} {
		readBytealgPinnedSource(c.root, p, nativeBytealgSources[p])
	}
	c.files["src/go_bytealg.rs"] = []byte(bytealgRust)
	top.WriteString("mod go_bytealg;\n")
	const manifest = "go2rust-bytealg-profile.json"
	names := []string{}
	for _, row := range []struct {
		op   bytealgOperation
		name string
	}{
		{bytealgIndexString, "IndexString"}, {bytealgIndexRK, "IndexRabinKarp"},
		{bytealgLastIndexRK, "LastIndexRabinKarp"}, {bytealgHash, "HashStr"},
		{bytealgHashRev, "HashStrRev"}, {bytealgCutover, "Cutover"},
	} {
		if c.bytealgOps&row.op != 0 {
			names = append(names, "internal/bytealg."+row.name)
		}
	}
	record := struct {
		Profile               string            `json:"profile"`
		Provided              []string          `json:"provided"`
		SourceSHA256          map[string]string `json:"go_source_sha256"`
		FixedStringliteTuning int               `json:"stringslite_fixed_tuning,omitempty"`
	}{"go1.26.3-linux-amd64-v1", names, nativeBytealgSources, 0}
	if c.usesStringliteMaxLen {
		record.FixedStringliteTuning = 31
	}
	data, err := json.Marshal(record)
	if err != nil {
		fail("bytealg-profile", err.Error())
	}
	c.files[manifest] = append(data, '\n')
}

const bytealgRust = `
const PRIME: u32 = 16777619;
fn power(mut n: usize) -> u32 {
    let (mut r, mut sq) = (1u32, PRIME);
    while n != 0 {
        if n & 1 != 0 { r = r.wrapping_mul(sq); }
        sq = sq.wrapping_mul(sq);
        n >>= 1;
    }
    r
}
fn polynomial(iter: impl Iterator<Item=u8>) -> u32 {
    iter.fold(0u32, |h, b| h.wrapping_mul(PRIME).wrapping_add(b as u32))
}
pub(crate) fn hash(s: &[u8]) -> (u32,u32) {
    (polynomial(s.iter().copied()),power(s.len()))
}
pub(crate) fn hash_rev(s: &[u8]) -> (u32,u32) {
    (polynomial(s.iter().rev().copied()),power(s.len()))
}
pub(crate) fn indexed(s: &[u8], sep: &[u8]) -> i64 {
    if sep.is_empty(){ return 0; }
    s.windows(sep.len()).position(|s| s == sep).map_or(-1, |i| i as i64)
}
pub(crate) fn rk(s: &[u8], sep: &[u8]) -> i64 {
    let n = sep.len();
    let (expected,pow) = hash(sep);
    let mut h = polynomial(s[..n].iter().copied());
    if h == expected && &s[..n] == sep { return 0; }
    for i in n..s.len() {
        h = h.wrapping_mul(PRIME).wrapping_add(s[i] as u32).wrapping_sub(pow.wrapping_mul(s[i-n] as u32));
        if h == expected && &s[i+1-n..i+1] == sep { return (i+1-n) as i64; }
    }
    -1
}
pub(crate) fn rk_last(s: &[u8], sep: &[u8]) -> i64 {
    let n = sep.len();
    let (expected,pow) = hash_rev(sep);
    let end = s.len().checked_sub(n).expect("Go bytealg reverse search operand out of bounds");
    let mut h = polynomial(s[end..].iter().rev().copied());
    if h == expected && &s[end..] == sep { return end as i64; }
    for i in (0..end).rev() {
        h = h.wrapping_mul(PRIME).wrapping_add(s[i] as u32).wrapping_sub(pow.wrapping_mul(s[i+n] as u32));
        if h == expected && &s[i..i+n] == sep { return i as i64; }
    }
    -1
}
`
