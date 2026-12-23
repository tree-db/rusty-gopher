package compiler

import (
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"strings"
)

// An opaque stock math function is selected by its exact typed owner. Names
// alone do not admit a local math replacement, a lookalike or a retained
// function value lacking its separately complete consumer graph.
var nativeStockRoundingOps = []struct {
	goName, rustName string
}{
	{"Ceil", "ceil"},
	{"Round", "round"},
	{"RoundToEven", "round_to_even"},
	{"Trunc", "trunc"},
}

type nativeStockRoundSite struct {
	pkg      *Package
	function *types.Func
}

type preparedNativeStockRounding struct {
	compiler   *Compiler
	goRoot     string
	stock      *types.Package
	calls      map[*ast.CallExpr]nativeStockRoundSite
	used       bool
	production bool
}

const nativeStockRoundOrder = "native stock rounding graph mixes calls with potentially trapping operands"

func nativeStockRoundSignature(fn *types.Func) string {
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "math" ||
		fn.Pkg().Scope().Lookup(fn.Name()) != fn {
		return ""
	}
	s, _ := fn.Type().(*types.Signature)
	if s == nil || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Params().Len() != 1 || s.Results().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), types.Typ[types.Float64]) ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Float64]) {
		return ""
	}
	for _, op := range nativeStockRoundingOps {
		if op.goName == fn.Name() {
			return op.rustName
		}
	}
	return ""
}

func (q *preparedNativeStockRounding) operation(c *Compiler, fn *types.Func) string {
	if q == nil || c == nil || fn == nil || q.compiler != c ||
		q.stock == nil || fn.Pkg() != q.stock || q.goRoot == "" || q.goRoot != c.heapGoRoot ||
		c.heapProfileName != heapMode || !c.standardMathPredicates || c.pkgs["math"] != nil {
		return ""
	}
	return nativeStockRoundSignature(fn)
}

func (q *preparedNativeStockRounding) direct(c *Compiler, p *Package, call *ast.CallExpr) (*types.Func, string) {
	if q == nil || c == nil || p == nil || call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return nil, ""
	}
	site, ok := q.calls[call]
	if !ok || site.pkg != p || c.standardImportedFunc(p, call) != site.function {
		return nil, ""
	}
	return site.function, q.operation(c, site.function)
}

func (e Emitter) emitNativeStockRounding(call *ast.CallExpr) string {
	q := e.c.nativeStockRound
	fn, operation := q.direct(e.c, e.p, call)
	if operation == "" {
		return ""
	}
	e.checkSiblingTrapOrder(call.Args, nativeStockRoundOrder)
	value := e.eval(call.Args[0], types.Typ[types.Float64])
	e.markFloat()
	if e.c.exactFloatMath == nil {
		e.c.exactFloatMath = make(map[string]bool)
	}
	e.c.exactFloatMath[fn.Name()] = true
	q.used = true
	q.production = q.production || e.production()
	return "crate::go_native_rounding::" + operation + "(" + value + ")"
}

// Pin both the purpose-built Go routines and the selected x86-64
// intrinsic/fallback selection. The append/float profile also authenticates
// the selected Go version, architecture, ABI and flags.
var nativeStockRoundSources = map[string]struct {
	size int64
	sha  string
}{
	"src/cmd/compile/internal/amd64/ssa.go": {78532, "ec36daa5c90a20e71c7dcfb3ff866fc7459cf9ea23579a73ac3de3aa08aed862"},
	"src/cmd/compile/internal/ssa/_gen/AMD64.rules": {107708, "ec81165464b683213b377da1c6b9be24abc630c463894b10196a77de8d970571"},
	"src/cmd/compile/internal/ssagen/intrinsics.go": {92492, "009eb448d5738f4c3bd8e7de927563f4c2c848d9d969f11c23b08c3905aae99e"},
	"src/internal/cpu/cpu_x86.go": {8583, "d1071bde37c203929b294beb870c7a3d6d6cb0f3ee2ae45eba3a2b15beb84a50"},
	"src/math/bits.go": {1933, "eaf5a27831d55da48238beb6a86b08e8ce209cd36a535a24a457f7546ca031f7"},
	"src/math/floor.go": {3522, "86315519ca54caa22134e79c02126704a67c00f68dd25ea8289e958278060033"},
	"src/math/floor_amd64.s": {2047, "73cbaf1ac9f05bb7989a50fc82cce01f6ab20162ba03c8862819416cb2a270fe"},
	"src/math/floor_asm.go": {453, "8f537d2f130c98357554f7b7aca14c5dfa89614e76c8a10cfdf0bdfba8056afd"},
	"src/math/floor_noasm.go": {555, "9c80643255b8afe355b537116b63c661732f867fd73885cec8390f65b5728f3e"},
	"src/math/unsafe.go": {1634, "dfe6fe17844c02c370d06d7d7ca824ce167f8dc010ef79b692f4a14fa1ffa896"},
}

func pinnedNativeStockRounding(root string) bool {
	if root == "" || !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return false
	}
	for path, pin := range nativeStockRoundSources {
		p := filepath.Join(root, filepath.FromSlash(path))
		f, err := os.Lstat(p)
		if err != nil || !f.Mode().IsRegular() || f.Size() != pin.size {
			return false
		}
		physical, err := filepath.EvalSymlinks(p)
		if err != nil || physical != p {
			return false
		}
		raw, err := os.ReadFile(p)
		if err != nil || int64(len(raw)) != pin.size {
			return false
		}
		sum := sha256.Sum256(raw)
		if hex.EncodeToString(sum[:]) != pin.sha {
			return false
		}
	}
	return true
}

func (c *Compiler) prepareNativeStockRounding(stock *types.Package) *preparedNativeStockRounding {
	if c == nil || stock == nil || stock.Path() != "math" ||
		c.heapProfileName != heapMode || !c.standardMathPredicates || c.pkgs["math"] != nil ||
		!pinnedNativeStockRounding(c.heapGoRoot) {
		return nil
	}
	return &preparedNativeStockRounding{compiler: c, goRoot: c.heapGoRoot, stock: stock}
}

func (c *Compiler) collectNativeStockRounding() {
	if c == nil || c.heapProfileName != heapMode || !c.standardMathPredicates || c.pkgs["math"] != nil {
		return
	}
	calls := make(map[*ast.CallExpr]nativeStockRoundSite)
	var stock *types.Package
	var mixed bool
	command := c.installedNativeCommandMathScalars()
	if command != nil {
		stock = command.exp.stock
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p == nil || p.Info == nil {
			continue
		}
		for _, f := range p.Files {
			ast.Inspect(f, func(n ast.Node) bool {
				call, _ := n.(*ast.CallExpr)
				if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
					return true
				}
				fn := c.standardImportedFunc(p, call)
				if nativeStockRoundSignature(fn) != "" {
					if stock == nil {
						stock = fn.Pkg()
					}
					mixed = mixed || fn.Pkg() != stock
					calls[call] = nativeStockRoundSite{pkg: p, function: fn}
				}
				return true
			})
		}
	}
	if mixed {
		if command != nil {
			fail(closedPackageInitFeature, "native command rounding owner changed")
		}
		return
	}
	if command != nil {
		command.round.calls = calls
		return
	}
	if len(calls) == 0 {
		return
	}
	if plan := c.prepareNativeStockRounding(stock); plan != nil {
		plan.calls = calls
		c.nativeStockRound = plan
	}
}

//go:embed runtime/go_native_rounding.rs
var nativeStockRoundingRuntime []byte

func (c *Compiler) emitNativeStockRounding(top *strings.Builder) {
	q := c.nativeStockRound
	if q == nil || !q.used || q.compiler != c {
		return
	}
	c.files["src/go_native_rounding.rs"] = nativeStockRoundingRuntime
	if !q.production {
		top.WriteString("#[cfg(test)] ")
	}
	top.WriteString("mod go_native_rounding;\n")
}
