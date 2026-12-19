package main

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

const goPCGPath = "math/rand/v2"

type pcgLocal struct {
	hi, lo ast.Expr
}

func (e Emitter) nativePCGFunction(call *ast.CallExpr, name string) bool {
	if !e.c.standardPCG {
		return false
	}
	f := e.c.standardImportedFunc(e.p, call)
	return f != nil && f.Name() == name && f.Pkg().Path() == goPCGPath && f.Pkg().Scope().Lookup(name) == f && !call.Ellipsis.IsValid()
}

func (e Emitter) nativePCGDecl(n *ast.AssignStmt) (*types.Var, *pcgLocal) {
	if n.Tok != token.DEFINE || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
		return nil, nil
	}
	id, _ := n.Lhs[0].(*ast.Ident)
	outer, _ := ast.Unparen(n.Rhs[0]).(*ast.CallExpr)
	if id == nil || id.Name == "_" || outer == nil || len(outer.Args) != 1 || !e.nativePCGFunction(outer, "New") {
		return nil, nil
	}
	inner, _ := ast.Unparen(outer.Args[0]).(*ast.CallExpr)
	if inner == nil || len(inner.Args) != 2 || !e.nativePCGFunction(inner, "NewPCG") {
		return nil, nil
	}
	v, _ := e.p.Info.Defs[id].(*types.Var)
	if v == nil {
		return nil, nil
	}
	return v, &pcgLocal{inner.Args[0], inner.Args[1]}
}

// A narrowly typed sealed local keeps nil, rebinding, aliasing, interface casts,
// and arbitrary Sources outside this port. The two emitted methods retain call
// effects: they both advance the same state, except on IntN argument failure.
func (e Emitter) pcgMethod(call *ast.CallExpr) (string, *ast.Ident) {
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || call.Ellipsis.IsValid() {
		return "", nil
	}
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	recv, _ := e.p.Info.Uses[id].(*types.Var)
	if e.c.pcgLocals[recv] == nil {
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
	if r == nil || r.Obj().Pkg() == nil || r.Obj().Pkg().Path() != goPCGPath ||
		r.Obj().Name() != "Rand" || f == nil || f.Pkg() != r.Obj().Pkg() {
		return "", nil
	}
	switch {
	case f.Name() == "Uint64" && len(call.Args) == 0:
		return "uint64", id
	case f.Name() == "IntN" && len(call.Args) == 1:
		return "int_n", id
	}
	return "", nil
}

func (c *Compiler) collectNativePCG() {
	if !c.standardPCG || c.pkgs[goPCGPath] != nil {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				a, ok := n.(*ast.AssignStmt)
				if !ok {
					return true
				}
				v, plan := e.nativePCGDecl(a)
				if plan != nil {
					if c.pcgLocals == nil {
						c.pcgLocals = map[*types.Var]*pcgLocal{}
					}
					c.pcgLocals[v] = plan
				}
				return true
			})
		}
	}
	if len(c.pcgLocals) == 0 {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			allowed := map[*ast.Ident]bool{}
			ast.Inspect(f, func(n ast.Node) bool {
				if call, ok := n.(*ast.CallExpr); ok {
					if _, id := e.pcgMethod(call); id != nil {
						allowed[id] = true
					}
				}
				return true
			})
			ast.Inspect(f, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok {
					if v, ok := p.Info.Uses[id].(*types.Var); ok && c.pcgLocals[v] != nil && !allowed[id] {
						c.bad(id.Pos(), "unsupported", "native PCG local cannot escape, rebind, or use unsupported methods")
					}
				}
				return true
			})
		}
	}
}

func (e Emitter) emitPCGDecl(n *ast.AssignStmt) string {
	v, plan := e.nativePCGDecl(n)
	if plan == nil || e.c.pcgLocals[v] == nil {
		return ""
	}
	e.checkSiblingTrapOrder([]ast.Expr{plan.hi, plan.lo}, "PCG seeds mix calls with potentially trapping operands")
	e.c.usedPCG = true
	hi := e.eval(plan.hi, types.Typ[types.Uint64])
	lo := e.eval(plan.lo, types.Typ[types.Uint64])
	return "let " + e.object(v, v.Name()) + " = crate::go_pcg::Pcg::new(" + hi + ", " + lo + ");\n"
}

func (e Emitter) emitPCGMethod(call *ast.CallExpr) string {
	method, id := e.pcgMethod(call)
	if id == nil {
		return ""
	}
	v := e.p.Info.Uses[id]
	arg := ""
	if method == "int_n" {
		arg = e.eval(call.Args[0], types.Typ[types.Int])
	}
	return e.object(v, v.Name()) + "." + method + "(" + arg + ")"
}

func (c *Compiler) emitNativePCG() {
	if !c.usedPCG {
		return
	}
	if c.nativeRandom != nil {
		// The complete closed command already authenticated the same
		// PCG and Rand sources using the loader's workspace policy.
		c.emitPinnedPCGArtifacts()
		c.files["LICENSE-Go"] = goShortestFloatLicense
		c.files["PATENTS-Go"] = goShortestFloatPatents
		return
	}
	cmd := exec.Command("go", "env", "GOROOT")
	cmd.Dir = c.root
	root, err := cmd.Output()
	if err != nil {
		fail("pcg-profile", "cannot identify the Go source of math/rand/v2")
	}
	pins := map[string]string{
		"pcg.go":  "6ebd291420193e3d127c3c5bc46e7b3ee99eb5db6c3729e3ac9786c912a0ffa5",
		"rand.go": "a0b0f516652e66ee56de089ec01457f5f786e0463cd08b2453eb025cd6ad6f58",
	}
	for file, expected := range pins {
		bytes, err := os.ReadFile(filepath.Join(strings.TrimSpace(string(root)), "src", goPCGPath, file))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(bytes)) != expected {
			fail("pcg-profile", "native PCG requires the pinned Go 1.26.3 sources: "+file)
		}
	}
	c.emitPinnedPCGArtifacts()
}

func (c *Compiler) emitPinnedPCGArtifacts() {
	c.files["src/go_pcg.rs"] = []byte(nativePCGRuntime)
	c.files["go2rust-pcg-profile.json"] = []byte("{\"source\":\"Go 1.26.3 math/rand/v2.PCG\",\"uint64\":\"DXSM\",\"bounds\":\"IntN, pinned amd64\"}\n")
}

// Behavior from Go 1.26.3's BSD-licensed math/rand/v2 PCG and Rand; the
// u128 operations below are the native Rust representation, not a Go shim.
const nativePCGRuntime = `
use std::cell::Cell;

pub(crate) struct Pcg(Cell<u128>);
impl Pcg {
    pub(crate) fn new(high: u64, low: u64) -> Self {
        Self(Cell::new(((high as u128) << 64) | low as u128))
    }
    pub(crate) fn uint64(&self) -> u64 {
        let state = self.0.get()
            .wrapping_mul((2549297995355413924u128 << 64) | 4865540595714422341u128)
            .wrapping_add((6364136223846793005u128 << 64) | 1442695040888963407u128);
        self.0.set(state);
        let lo = state as u64;
        let mut hi = (state >> 64) as u64;
        hi ^= hi >> 32;
        hi = hi.wrapping_mul(0xda942042e4dd58b5);
        hi ^= hi >> 48;
        hi.wrapping_mul(lo | 1)
    }
    pub(crate) fn int_n(&self, n: i64) -> i64 {
        assert!(n > 0, "invalid argument to IntN");
        let n = n as u64;
        if n.is_power_of_two() { return (self.uint64() & (n - 1)) as i64; }
        let mut p = self.uint64() as u128 * n as u128;
        if (p as u64) < n {
            let cutoff = n.wrapping_neg() % n;
            while (p as u64) < cutoff { p = self.uint64() as u128 * n as u128; }
        }
        (p >> 64) as i64
    }
}
`
