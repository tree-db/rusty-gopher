package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
)

const goLegacyRandPath = "math/rand"

const (
	legacyRandWideFeature  = "seeded legacy Rand.Read or Uint64"
	legacyRandInt31Feature = "seeded legacy Rand.Int31"
)

type legacyRandLocal struct {
	seed ast.Expr
}

func (e Emitter) nativeLegacyRandFunction(call *ast.CallExpr, name string) bool {
	if !e.c.standardLegacyRand {
		return false
	}
	f := e.c.standardImportedFunc(e.p, call)
	return f != nil && f.Name() == name && f.Pkg().Path() == goLegacyRandPath && f.Pkg().Scope().Lookup(name) == f && !call.Ellipsis.IsValid()
}

func (e Emitter) nativeLegacyRandDecl(n *ast.AssignStmt) (*types.Var, *legacyRandLocal) {
	if q := e.c.legacyRandSourceDecls[n]; q != nil {
		return q.local, &legacyRandLocal{}
	}
	if n.Tok != token.DEFINE || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return nil, nil
	}
	id, _ := n.Lhs[0].(*ast.Ident)
	outer, _ := ast.Unparen(n.Rhs[0]).(*ast.CallExpr)
	if id == nil || id.Name == "_" || outer == nil || len(outer.Args) != 1 || !e.nativeLegacyRandFunction(outer, "New") {
		return nil, nil
	}
	inner, _ := ast.Unparen(outer.Args[0]).(*ast.CallExpr)
	if inner == nil || len(inner.Args) != 1 || !e.nativeLegacyRandFunction(inner, "NewSource") {
		return nil, nil
	}
	v, _ := e.p.Info.Defs[id].(*types.Var)
	if v == nil {
		return nil, nil
	}
	return v, &legacyRandLocal{inner.Args[0]}
}

// Direct local methods preserve one evolving seed and Read cache. Escapes,
// custom Sources, and package-global randomness stay unsupported.
func (e Emitter) legacyRandMethod(call *ast.CallExpr) (string, *ast.Ident) {
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || call.Ellipsis.IsValid() {
		return "", nil
	}
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	recv, _ := e.p.Info.Uses[id].(*types.Var)
	if q := e.c.legacyRandBorrowFormals[recv]; q != nil {
		if q.pkg == e.p && q.calls[call] == id && legacyRandBorrowIntn(e.p, call, q.formal) == id {
			return "intn", id
		}
		return "", nil
	}
	if e.c.legacyRandLocals[recv] == nil {
		return "", nil
	}
	selected := e.p.Info.Selections[sel]
	if selected == nil || selected.Kind() != types.MethodVal || len(selected.Index()) != 1 {
		return "", nil
	}
	named, _ := types.Unalias(selected.Recv()).(*types.Pointer)
	if named == nil {
		return "", nil
	}
	r, _ := types.Unalias(named.Elem()).(*types.Named)
	f, _ := selected.Obj().(*types.Func)
	if r == nil || r.Obj().Pkg() == nil || r.Obj().Pkg().Path() != goLegacyRandPath ||
		r.Obj().Name() != "Rand" || f == nil || f.Pkg() != r.Obj().Pkg() {
		return "", nil
	}
	switch f.Name() {
	case "Uint32":
		if len(call.Args) == 0 {
			return "uint32", id
		}
	case "Int31":
		s, _ := f.Type().(*types.Signature)
		if s != nil && len(call.Args) == 0 && !s.Variadic() && s.Params().Len() == 0 &&
			s.Results().Len() == 1 && types.Identical(s.Results().At(0).Type(), types.Typ[types.Int32]) {
			return "int31", id
		}
	case "Intn":
		if len(call.Args) == 1 {
			return "intn", id
		}
	case "Int63n":
		if e.c.legacyRandInt63nSites[call] == recv && e.legacyRandInt63nCandidate(call) == recv {
			return "int63n", id
		}
	case "Uint64":
		s := f.Type().(*types.Signature)
		if len(call.Args) == 0 && !s.Variadic() && s.Params().Len() == 0 && s.Results().Len() == 1 &&
			types.Identical(s.Results().At(0).Type(), types.Typ[types.Uint64]) {
			return "uint64", id
		}
	case "Read":
		s := f.Type().(*types.Signature)
		if len(call.Args) == 1 && !s.Variadic() && s.Params().Len() == 1 && goBytes(s.Params().At(0).Type()) &&
			s.Results().Len() == 2 && types.Identical(s.Results().At(0).Type(), types.Typ[types.Int]) &&
			goError(s.Results().At(1).Type()) &&
			(goBytes(types.Unalias(e.p.Info.TypeOf(call.Args[0]))) || e.nilLiteral(call.Args[0])) {
			return "read", id
		}
	}
	return "", nil
}

func (c *Compiler) collectNativeLegacyRand() {
	if !c.standardLegacyRand || c.pkgs[goLegacyRandPath] != nil {
		return
	}
	c.collectLegacyRandSourceForwarding()
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				a, ok := n.(*ast.AssignStmt)
				if !ok {
					return true
				}
				v, plan := e.nativeLegacyRandDecl(a)
				if plan != nil {
					if c.legacyRandLocals == nil {
						c.legacyRandLocals = map[*types.Var]*legacyRandLocal{}
					}
					c.legacyRandLocals[v] = plan
				}
				return true
			})
		}
	}
	if len(c.legacyRandLocals) == 0 {
		return
	}
	c.collectLegacyRandBorrowing()
	c.collectLegacyRandInt63nSites()
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			allowed := map[*ast.Ident]bool{}
			ast.Inspect(f, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if site, ok := c.legacyRandBorrowCalls[call]; ok {
						allowed[site.arg] = true
					}
					if method, id := e.legacyRandMethod(call); id != nil {
						allowed[id] = true
						c.legacyRandReadOrder = c.legacyRandReadOrder || method == "read"
						c.legacyRandUint64Order = c.legacyRandUint64Order || method == "uint64"
						c.legacyRandInt31Order = c.legacyRandInt31Order || method == "int31"
						c.legacyRandInt63nOrder = c.legacyRandInt63nOrder || method == "int63n"
					}
				}
				return true
			})
			ast.Inspect(f, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					if v, ok := p.Info.Uses[id].(*types.Var); ok {
						if c.legacyRandLocals[v] != nil && !allowed[id] {
							c.bad(id.Pos(), "unsupported", "native legacy Rand local cannot escape, rebind, or use unsupported methods")
						}
						if c.legacyRandBorrowFormals[v] != nil && !allowed[id] {
							c.bad(id.Pos(), "unsupported", "private seeded Rand formal may only use its checked direct Intn receiver")
						}
					}
				}
				return true
			})
		}
	}
	// The owning-local use census above discovers Read. This first shared
	// borrow cut only names the existing Seeded representation, not its
	// separate buffered Read wrapper.
	if len(c.legacyRandBorrowCalls) != 0 && c.legacyRandReadOrder {
		fail("legacy-rand-borrow", "private seeded Rand borrowing does not admit the buffered Read graph")
	}
	if c.legacyRandInt63nOrder && c.legacyRandReadOrder {
		fail("legacy-rand-int63n", "positive-constant owned Rand.Int63n does not admit the buffered Read graph")
	}
}

func (e Emitter) emitLegacyRandDecl(n *ast.AssignStmt) string {
	v, plan := e.nativeLegacyRandDecl(n)
	if plan == nil || e.c.legacyRandLocals[v] == nil {
		return ""
	}
	e.c.usedLegacyRand = true
	if q := e.c.legacyRandSourceDecls[n]; q != nil {
		e.c.usedLegacyRandSource = true
		source := e.object(q.formal, q.formal.Name())
		if e.c.legacyRandReadOrder {
			source = "crate::go_legacy_rand::SeededWithRead::from_source(" + source + ")"
		}
		return "let " + e.object(v, v.Name()) + " = " + source + ";\n"
	}
	seed := e.eval(plan.seed, types.Typ[types.Int64])
	runtime := "Seeded"
	if e.c.legacyRandReadOrder {
		runtime = "SeededWithRead"
	}
	return "let " + e.object(v, v.Name()) + " = crate::go_legacy_rand::" + runtime + "::new(" + seed + ");\n"
}

func (e Emitter) emitLegacyRandMethod(call *ast.CallExpr) string {
	method, id := e.legacyRandMethod(call)
	if id == nil {
		return ""
	}
	v := e.p.Info.Uses[id]
	args := ""
	switch method {
	case "intn":
		e.c.usedLegacyRandIntn = true
		args = e.eval(call.Args[0], types.Typ[types.Int])
	case "int63n":
		e.c.usedLegacyRandInt63n = true
		args = e.eval(call.Args[0], types.Typ[types.Int64])
	case "uint64":
		e.c.usedLegacyRandUint64 = true
	case "int31":
		// Go Int31 and Uint32 each consume one Int63 sample. Dropping the
		// low bit of the latter keeps the same high 31 bits and live state.
		// Both seeded runtime forms already expose the same uint32 draw.
		e.c.usedLegacyRandInt31 = true
		return "((" + e.object(v, v.Name()) + ".uint32() >> 1u32) as i32)"
	case "read":
		e.checkNamedPanicOperands(call.Args, "seeded Rand.Read window mixes calls with potentially trapping operands")
		e.c.usesSlice = true
		args = e.eval(call.Args[0], types.NewSlice(types.Typ[types.Uint8]))
		return "{ let _g_rand_n = " + e.object(v, v.Name()) + ".read(" + args +
			"); let _g_rand_err: " + e.errorType() + " = None; (_g_rand_n, _g_rand_err) }"
	}
	return e.object(v, v.Name()) + "." + method + "(" + args + ")"
}

// Admit the import only in a file that has a real constructor in
// an emitted short declaration. Any other selectors still fail in eval.
func (e Emitter) importLegacyRand(f *ast.File, path string) bool {
	if path != goLegacyRandPath || !e.c.standardLegacyRand || e.c.pkgs[path] != nil {
		return false
	}
	for call := range e.c.legacyRandSourceCalls {
		if f.Pos() <= call.Pos() && call.End() <= f.End() {
			return true
		}
	}
	for obj := range e.c.legacyRandLocals {
		if obj.Pkg() == e.p.Type && f.Pos() <= obj.Pos() && obj.Pos() < f.End() {
			return true
		}
	}
	return false
}

func (c *Compiler) emitNativeLegacyRand(top *strings.Builder) {
	if !c.usedLegacyRand {
		return
	}
	cmd := exec.Command("go", "env", "GOROOT")
	cmd.Dir = c.root
	root, err := cmd.Output()
	if err != nil {
		fail("legacy-rand-profile", "cannot identify the Go source of math/rand")
	}
	pins := []struct{ file, digest string }{
		{"rng.go", "e301d938fe5dbe4ef5ff52f31de68d2547c3ab50da5c95bb21c49ea983a817ab"},
		{"rand.go", "a57f58bcc4baa4ac71fb09a6f2a8ce525f6f097d7b9c7ea61f206bcfd910aa39"},
	}
	var rng []byte
	for _, pin := range pins {
		b, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "src", goLegacyRandPath, pin.file))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(b)) != pin.digest {
			fail("legacy-rand-profile", "requires the pinned Go 1.26.3 sources: "+pin.file)
		}
		if pin.file == "rng.go" {
			rng = b
		}
	}
	tree, err := parser.ParseFile(token.NewFileSet(), "rng.go", rng, 0)
	if err != nil {
		fail("legacy-rand-profile", "unable to parse pinned rng.go")
	}
	var cooked []string
	ast.Inspect(tree, func(n ast.Node) bool {
		s, _ := n.(*ast.ValueSpec)
		if s == nil || len(s.Names) != 1 || s.Names[0].Name != "rngCooked" {
			return true
		}
		lit, _ := s.Values[0].(*ast.CompositeLit)
		if lit == nil {
			fail("legacy-rand-profile", "invalid pinned seed vector")
		}
		for _, x := range lit.Elts {
			sign := ""
			if u, ok := x.(*ast.UnaryExpr); ok && u.Op == token.SUB {
				sign = "-"
				x = u.X
			}
			num, _ := x.(*ast.BasicLit)
			if num == nil || num.Kind != token.INT {
				fail("legacy-rand-profile", "invalid pinned seed element")
			}
			v, err := strconv.ParseInt(sign+num.Value, 10, 64)
			if err != nil {
				fail("legacy-rand-profile", "invalid pinned signed seed element")
			}
			cooked = append(cooked, strconv.FormatUint(uint64(v), 10))
		}
		return false
	})
	if len(cooked) != 607 {
		fail("legacy-rand-profile", "unexpected pinned seed vector width")
	}
	top.WriteString("pub(crate) mod go_legacy_rand;\n")
	runtime, scope := legacyRandUint32Body, "explicitly seeded local Uint32; no global RNG"
	if c.usedLegacyRandIntn || c.legacyRandReadOrder || c.usedLegacyRandUint64 || c.usedLegacyRandInt63n {
		runtime = legacyRandStateWordBody
	}
	if c.usedLegacyRandIntn || c.legacyRandReadOrder {
		runtime += nativeLegacyRandIntn
		scope = "explicitly seeded local Uint32 and Intn; no global RNG"
	}
	if c.usedLegacyRandUint64 || c.legacyRandReadOrder {
		runtime += nativeLegacyRandUint64
		scope = "explicitly seeded local Uint32, Uint64 and optionally Intn; no global RNG"
	}
	if c.usedLegacyRandInt63n {
		runtime += nativeLegacyRandInt63n
		scope = strings.Replace(scope, "; no global RNG", "; positive-constant direct owned Int63n; no global RNG", 1)
	}
	trailing := nativeLegacyRandRuntimeSuffix
	if c.legacyRandReadOrder {
		// The runtime itself names Slice even if the typed Read site
		// was folded away before emitting any call or slice operand.
		c.usesSlice = true
		trailing += nativeLegacyRandReadRuntime
		scope = "explicitly seeded local Uint32, Uint64, Intn and buffered Read; no global RNG"
	}
	if c.usedLegacyRandSource {
		if c.legacyRandReadOrder {
			trailing += nativeLegacyRandReadSourceRuntime
		}
		scope = strings.Replace(scope, "; no global RNG", "; direct fresh stock Source to one local Rand, crate-private ABI; no global RNG", 1)
	}
	if c.usedLegacyRandInt31 {
		scope = strings.Replace(scope, "; no global RNG", "; Int31 uses one seeded draw; no global RNG", 1)
	}
	if c.usedLegacyRandBorrow {
		scope = strings.Replace(scope, "; no global RNG", "; direct private borrowed existing seeded Rand Intn; no global RNG", 1)
	}
	// Every generated seeded runtime copies Go's pinned seed table,
	// regardless of whether its source was forwarded or constructed locally.
	c.emitGo1263Licenses()
	c.files["src/go_legacy_rand.rs"] = []byte("const COOKED: [u64; 607] = [" + strings.Join(cooked, ",") + "];\n" + nativeLegacyRandRuntimePrefix + runtime + trailing)
	receipt := struct {
		Source       string            `json:"source"`
		Scope        string            `json:"scope"`
		SourceSHA256 map[string]string `json:"source_sha256"`
	}{
		"Go 1.26.3 math/rand NewSource",
		scope,
		map[string]string{pins[0].file: pins[0].digest, pins[1].file: pins[1].digest},
	}
	raw, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		fail("legacy-rand-profile", "cannot encode pinned source receipt")
	}
	c.files["go2rust-legacy-rand-profile.json"] = append(raw, '\n')
}

// Behavior based on Go 1.26.3's BSD-licensed math/rand/rng.go and rand.go.
// Rust stores the feedback register as u64, whose wrapping operations are
// exactly the word-bit semantics of the Go signed vector.
const nativeLegacyRandRuntimePrefix = `
use std::cell::RefCell;
const LEN: usize = 607;
struct State { tap: usize, feed: usize, vec: [u64; LEN] }
pub(crate) struct Seeded(RefCell<State>);
impl Seeded {
    pub(crate) fn new(mut seed: i64) -> Self {
        const M: i64 = 2147483647;
        seed %= M;
        if seed < 0 { seed += M; }
        if seed == 0 { seed = 89482311; }
        fn step(n: i64) -> i64 { (n * 48271) % 2147483647 }
        for _ in 0..20 { seed = step(seed); }
        let mut vec = [0; LEN];
        for (i, v) in vec.iter_mut().enumerate() {
            seed = step(seed); let mut u = (seed as u64) << 40;
            seed = step(seed); u ^= (seed as u64) << 20;
            seed = step(seed); u ^= seed as u64;
            *v = u ^ COOKED[i];
        }
        Self(RefCell::new(State { tap: 0, feed: LEN-273, vec }))
    }

`

const nativeLegacyRandRuntimeSuffix = `
}
`

// Emit the same original Rust artifact for graphs that only use Uint32.
const legacyRandUint32Body = `    pub(crate) fn uint32(&self) -> u32 {
        let s = &mut *self.0.borrow_mut();
        s.tap = if s.tap == 0 { LEN-1 } else { s.tap-1 };
        s.feed = if s.feed == 0 { LEN-1 } else { s.feed-1 };
        let out = s.vec[s.feed].wrapping_add(s.vec[s.tap]);
        s.vec[s.feed] = out;
        ((out & 0x7fff_ffff_ffff_ffff) >> 31) as u32
    }`

const legacyRandStateWordBody = `    fn state_word(&self) -> u64 {
        let s = &mut *self.0.borrow_mut();
        s.tap = if s.tap == 0 { LEN-1 } else { s.tap-1 };
        s.feed = if s.feed == 0 { LEN-1 } else { s.feed-1 };
        let out = s.vec[s.feed].wrapping_add(s.vec[s.tap]);
        s.vec[s.feed] = out;
        out
    }

    pub(crate) fn uint32(&self) -> u32 {
        ((self.state_word() & 0x7fff_ffff_ffff_ffff) >> 31) as u32
    }`

const nativeLegacyRandIntn = `

    pub(crate) fn intn(&self, bound: i64) -> i64 {
        if bound <= 0 { panic!("invalid argument to Intn"); }
        let n = bound as u64;
        // Go's Intn switches primitives at MaxInt32, even for powers of two.
        let width = if n <= i32::MAX as u64 { 31 } else { 63 };
        let signed_range = 1u64 << width;
        let sample = || (self.state_word() & 0x7fff_ffff_ffff_ffff) >> (63 - width);
        if n.is_power_of_two() { return (sample() & (n-1)) as i64; }
        let max = signed_range - 1 - signed_range % n;
        loop {
            let v = sample();
            if v <= max { return (v % n) as i64; }
        }
    }`

const nativeLegacyRandUint64 = `

    pub(crate) fn uint64(&self) -> u64 {
        self.state_word()
    }`

// An exact pinned NewSource is rngSource (also Source64). Rand.Read keeps
// 0..6 pending bytes independently of calls to Intn/Uint32/Uint64.
const nativeLegacyRandReadRuntime = `
pub(crate) struct SeededWithRead(Seeded, std::cell::Cell<(u64, u8)>);
impl SeededWithRead {
    pub(crate) fn new(seed: i64) -> Self {
        Self(Seeded::new(seed), std::cell::Cell::new((0, 0)))
    }
    pub(crate) fn uint32(&self) -> u32 { self.0.uint32() }
    pub(crate) fn uint64(&self) -> u64 { self.0.uint64() }
    pub(crate) fn intn(&self, bound: i64) -> i64 { self.0.intn(bound) }
    pub(crate) fn read(&self, target: crate::go_slice::Slice<u8>) -> i64 {
        let (mut word, mut left) = self.1.get();
        for i in 0..target.len() as usize {
            if left == 0 {
                word = self.0.state_word() & 0x7fff_ffff_ffff_ffff;
                left = 7;
            }
            target.set(i, word as u8);
            word >>= 8;
            left -= 1;
        }
        self.1.set((word, left));
        target.len()
    }
}
`

// Only the proved fresh Source bridge needs to move an existing state into
// a Rand-local Read cache. This does not alter SeededWithRead::new.
const nativeLegacyRandReadSourceRuntime = `
impl SeededWithRead {
    pub(crate) fn from_source(source: Seeded) -> Self {
        Self(source, std::cell::Cell::new((0, 0)))
    }
}
`
