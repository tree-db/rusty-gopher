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

type nativeModFMAOperation struct {
	goName, rustName string
	arity            int
}

var nativeModFMAOperations = [...]nativeModFMAOperation{
	{"FMA", "fma", 3},
	{"Mod", "modulo", 2},
}

type nativeModFMASite struct {
	pkg      *Package
	function *types.Func
}

type preparedNativeStockModFMA struct {
	compiler               *Compiler
	goRoot                 string
	stock                  *types.Package
	calls                  map[*ast.CallExpr]nativeModFMASite
	orderCallees           map[*types.Func]bool
	closedProductionLocals map[*ast.CallExpr]*Package
	used, production       bool
}

const nativeStockModFMAOrder = "native stock Mod/FMA graph mixes calls with potentially trapping operands"

func nativeModFMASignature(fn *types.Func) (nativeModFMAOperation, bool) {
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "math" ||
		fn.Pkg().Scope().Lookup(fn.Name()) != fn {
		return nativeModFMAOperation{}, false
	}
	s, _ := fn.Type().(*types.Signature)
	if s == nil || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Results().Len() != 1 || !types.Identical(s.Results().At(0).Type(), types.Typ[types.Float64]) {
		return nativeModFMAOperation{}, false
	}
	for _, op := range nativeModFMAOperations {
		if fn.Name() != op.goName || s.Params().Len() != op.arity {
			continue
		}
		for i := 0; i < op.arity; i++ {
			if !types.Identical(s.Params().At(i).Type(), types.Typ[types.Float64]) {
				return nativeModFMAOperation{}, false
			}
		}
		return op, true
	}
	return nativeModFMAOperation{}, false
}

func (q *preparedNativeStockModFMA) operation(c *Compiler, fn *types.Func) (nativeModFMAOperation, bool) {
	if q == nil || c == nil || fn == nil || q.compiler != c ||
		q.stock == nil || fn.Pkg() != q.stock || q.goRoot == "" || q.goRoot != c.heapGoRoot ||
		c.heapProfileName != heapMode || !c.standardMathPredicates || c.pkgs["math"] != nil {
		return nativeModFMAOperation{}, false
	}
	return nativeModFMASignature(fn)
}

func (q *preparedNativeStockModFMA) direct(c *Compiler, p *Package, call *ast.CallExpr) (nativeModFMAOperation, bool) {
	if q == nil || c == nil || p == nil || call == nil || call.Ellipsis.IsValid() {
		return nativeModFMAOperation{}, false
	}
	site, ok := q.calls[call]
	if !ok || site.pkg != p || c.standardImportedFunc(p, call) != site.function {
		return nativeModFMAOperation{}, false
	}
	op, ok := q.operation(c, site.function)
	return op, ok && len(call.Args) == op.arity
}

// Seed the existing typed call-graph closure at only actual collected
// direct sites. Unknown dynamic dispatch keeps the conservative boundary.
func (q *preparedNativeStockModFMA) unknownMayReachOrder(e Emitter, call *ast.CallExpr, fn *types.Func) bool {
	if _, direct := q.direct(e.c, e.p, call); direct {
		return true
	}
	if q.exactStockFloatLeaf(e, call, fn) {
		return false // this exact Rust lowering executes no Go code; still walk the argument
	}
	if q != nil && e.p != nil && e.production() && q.closedProductionLocals[call] == e.p {
		return false
	}
	return !e.stockCallCannotReenterGo(call, fn)
}

// The same typed inventory used by the native math profile identifies the
// existing stateless scalar Rust lowerings. It excludes host trig and other
// unproved calls. Each operand is still visited for reachable Mod/FMA.
func (q *preparedNativeStockModFMA) exactStockFloatLeaf(e Emitter, call *ast.CallExpr, fn *types.Func) bool {
	if q == nil || e.c == nil || e.p == nil || e.p.Info == nil || q.compiler != e.c || q.stock == nil ||
		e.c.pkgs["math"] != nil || fn == nil || fn.Pkg() != q.stock ||
		q.stock.Scope().Lookup(fn.Name()) != fn || call == nil || call.Ellipsis.IsValid() ||
		e.c.standardImportedFunc(e.p, call) != fn || !nativeStockMathExistingDirect(fn) {
		return false
	}
	return len(call.Args) == fn.Type().(*types.Signature).Params().Len()
}

func (e Emitter) nativeStockModFMAOrderOperands(group []ast.Expr) bool {
	q := e.c.nativeStockModFMA
	// A retained-only native Mod marker has no direct call-order graph.
	return q != nil && len(q.calls) != 0 && e.checkedOrderOperands(group, q.orderCallees, q.unknownMayReachOrder)
}

func (e Emitter) emitNativeStockModFMA(call *ast.CallExpr) string {
	q := e.c.nativeStockModFMA
	op, ok := q.direct(e.c, e.p, call)
	if !ok {
		return ""
	}
	e.checkSiblingTrapOrder(call.Args, nativeStockModFMAOrder)
	// Rust call arguments evaluate left to right. Each original checked operand
	// is present once; the runtime operates only on the resulting f64 values.
	values := make([]string, len(call.Args))
	for i, x := range call.Args {
		values[i] = e.eval(x, types.Typ[types.Float64])
	}
	e.markFloat()
	if e.c.exactFloatMath == nil {
		e.c.exactFloatMath = make(map[string]bool)
	}
	e.c.exactFloatMath[op.goName] = true
	q.used = true
	q.production = q.production || e.production()
	return "crate::go_native_mod_fma::" + op.rustName + "(" + strings.Join(values, ", ") + ")"
}

// Include the selected no-assembly Mod wrapper, its dyadic reduction, both
// FMA routes, and their Go 1.26.3 Linux/amd64 v1 feature selection.
var nativeModFMASources = map[string]struct {
	size int64
	sha  string
}{
	"src/cmd/compile/internal/amd64/ssa.go": {78532, "ec36daa5c90a20e71c7dcfb3ff866fc7459cf9ea23579a73ac3de3aa08aed862"},
	"src/cmd/compile/internal/ssa/_gen/AMD64.rules": {107708, "ec81165464b683213b377da1c6b9be24abc630c463894b10196a77de8d970571"},
	"src/cmd/compile/internal/ssagen/intrinsics.go": {92492, "009eb448d5738f4c3bd8e7de927563f4c2c848d9d969f11c23b08c3905aae99e"},
	"src/internal/cpu/cpu_x86.go": {8583, "d1071bde37c203929b294beb870c7a3d6d6cb0f3ee2ae45eba3a2b15beb84a50"},
	"src/math/abs.go": {366, "9608d0f0e20d941025c2bf268e8541dbecaf7e9b1524e030c390166384a7da96"},
	"src/math/bits.go": {1933, "eaf5a27831d55da48238beb6a86b08e8ce209cd36a535a24a457f7546ca031f7"},
	"src/math/bits/bits.go": {18317, "694e0114bda396589e8c993a3d7880a0b461da23ee64c272929a3a5b69c2acf2"},
	"src/math/const.go": {2828, "859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c"},
	"src/math/fma.go": {4977, "e73845c65d1cfc98669fe58d2af47269727d41b554475056f66c41a4f21d0669"},
	"src/math/frexp.go": {929, "5f11ebcb154799d67e2d15c13673c8812557994be6141500edf0358550cffab7"},
	"src/math/ldexp.go": {1077, "d928bbad23be48527ee0c7255fd9ce5f35b60dc958d60289b5fcdfa8066524b4"},
	"src/math/mod.go": {903, "2ee912a367bbaeab29dbcf76f1112804b7eb543e8838e76bf869aab7eb5157d2"},
	"src/math/stubs.go": {2634, "191ed067c7368ec75c25d1f7298720e14bbe7280230aa4d6ae5f791a77452015"},
	"src/math/unsafe.go": {1634, "dfe6fe17844c02c370d06d7d7ca824ce167f8dc010ef79b692f4a14fa1ffa896"},
}

func pinnedNativeStockModFMA(root string) bool {
	if root == "" || !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return false
	}
	for path, pin := range nativeModFMASources {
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

func (c *Compiler) prepareNativeStockModFMA(stock *types.Package) *preparedNativeStockModFMA {
	if c == nil || stock == nil || stock.Path() != "math" ||
		c.heapProfileName != heapMode || !c.standardMathPredicates || c.pkgs["math"] != nil ||
		!pinnedNativeStockModFMA(c.heapGoRoot) {
		return nil
	}
	return &preparedNativeStockModFMA{compiler: c, goRoot: c.heapGoRoot, stock: stock}
}

func (c *Compiler) collectNativeStockModFMA() {
	if c == nil || c.heapProfileName != heapMode || !c.standardMathPredicates || c.pkgs["math"] != nil {
		return
	}
	calls := make(map[*ast.CallExpr]nativeModFMASite)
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
				if call == nil || call.Ellipsis.IsValid() {
					return true
				}
				fn := c.standardImportedFunc(p, call)
				if op, ok := nativeModFMASignature(fn); ok && len(call.Args) == op.arity {
					if stock == nil {
						stock = fn.Pkg()
					}
					mixed = mixed || fn.Pkg() != stock
					calls[call] = nativeModFMASite{pkg: p, function: fn}
				}
				return true
			})
		}
	}
	if mixed {
		if command != nil {
			fail(closedPackageInitFeature, "native command Mod/FMA owner changed")
		}
		return
	}
	var q *preparedNativeStockModFMA
	if command != nil {
		q = command.mod
		q.calls = calls
		if len(calls) == 0 {
			return
		}
	} else {
		if len(calls) == 0 {
			return
		}
		q = c.prepareNativeStockModFMA(stock)
	}
	if q != nil {
		q.calls = calls
		// This per-call proof depends on the immutable local body, not on
		// which physical files contain otherwise unrelated Mod/FMA calls.
		q.closedProductionLocals = c.nativeDimClosedProductionLocalCalls()
		q.orderCallees = c.checkedOrderCallees(q.unknownMayReachOrder)
		c.nativeStockModFMA = q
	}
}

//go:embed runtime/go_native_mod_fma.rs
var nativeStockModFMARuntime []byte

func (c *Compiler) emitNativeStockModFMA(top *strings.Builder) {
	q := c.nativeStockModFMA
	if q == nil || !q.used || q.compiler != c {
		return
	}
	c.files["src/go_native_mod_fma.rs"] = nativeStockModFMARuntime
	if !q.production {
		top.WriteString("#[cfg(test)] ")
	}
	top.WriteString("mod go_native_mod_fma;\n")
}
