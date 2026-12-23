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

type nativeDimSite struct {
	pkg      *Package
	function *types.Func
}

type preparedNativeStockDim struct {
	compiler               *Compiler
	goRoot                 string
	stock                  *types.Package
	calls                  map[*ast.CallExpr]nativeDimSite
	orderCallees           map[*types.Func]bool
	closedProductionLocals map[*ast.CallExpr]*Package
	used, production       bool
}

const nativeStockDimOrder = "native stock Dim graph mixes calls with potentially trapping operands"

func nativeDimSignature(fn *types.Func) bool {
	if fn == nil || fn.Pkg() == nil || fn.Pkg().Path() != "math" || fn.Name() != "Dim" ||
		fn.Pkg().Scope().Lookup("Dim") != fn {
		return false
	}
	s, _ := fn.Type().(*types.Signature)
	f64 := types.Typ[types.Float64]
	return s != nil && s.Recv() == nil && s.TypeParams().Len() == 0 && !s.Variadic() &&
		s.Params().Len() == 2 && s.Results().Len() == 1 &&
		types.Identical(s.Params().At(0).Type(), f64) &&
		types.Identical(s.Params().At(1).Type(), f64) &&
		types.Identical(s.Results().At(0).Type(), f64)
}

func (q *preparedNativeStockDim) ownsFunction(c *Compiler, fn *types.Func) bool {
	return q != nil && c != nil && fn != nil && q.compiler == c &&
		q.stock != nil && fn.Pkg() == q.stock && q.goRoot != "" && q.goRoot == c.heapGoRoot &&
		c.heapProfileName == heapMode && c.standardMathPredicates && c.pkgs["math"] == nil &&
		nativeDimSignature(fn)
}

func (q *preparedNativeStockDim) direct(c *Compiler, p *Package, call *ast.CallExpr) bool {
	if q == nil || c == nil || p == nil || call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 {
		return false
	}
	site, ok := q.calls[call]
	return ok && site.pkg == p && c.standardImportedFunc(p, call) == site.function && q.ownsFunction(c, site.function)
}

func (q *preparedNativeStockDim) markUsed(e Emitter) {
	e.markFloat()
	if e.c.exactFloatMath == nil {
		e.c.exactFloatMath = make(map[string]bool)
	}
	e.c.exactFloatMath["Dim"] = true
	q.used = true
	q.production = q.production || e.production()
}

// Use the same typed direct and transitive order graph as other native
// adapters. A test-only collected site cannot turn on a disjoint check.
func (q *preparedNativeStockDim) unknownMayReachOrder(e Emitter, call *ast.CallExpr, fn *types.Func) bool {
	if q.direct(e.c, e.p, call) {
		return true
	}
	if q != nil && e.p != nil && e.production() && q.closedProductionLocals[call] == e.p {
		return false
	}
	return !e.stockCallCannotReenterGo(call, fn)
}

func (e Emitter) nativeStockDimOrderOperands(group []ast.Expr) bool {
	q := e.c.nativeStockDim
	return q != nil && e.checkedOrderOperands(group, q.orderCallees, q.unknownMayReachOrder)
}

func (e Emitter) emitNativeStockDim(call *ast.CallExpr) string {
	q := e.c.nativeStockDim
	if !q.direct(e.c, e.p, call) {
		return ""
	}
	e.checkSiblingTrapOrder(call.Args, nativeStockDimOrder)
	left := e.eval(call.Args[0], types.Typ[types.Float64])
	right := e.eval(call.Args[1], types.Typ[types.Float64])
	q.markUsed(e)
	return "crate::go_native_dim::dim(" + left + ", " + right + ")"
}

// Pin the original Dim body and selected Linux/amd64 floating-point lowering.
// Dim has no architecture dispatch or math intrinsic on this Go release.
var nativeDimSources = map[string]struct {
	size int64
	sha  string
}{
	"src/cmd/compile/internal/amd64/ssa.go": {78532, "ec36daa5c90a20e71c7dcfb3ff866fc7459cf9ea23579a73ac3de3aa08aed862"},
	"src/cmd/compile/internal/ssa/_gen/AMD64.rules": {107708, "ec81165464b683213b377da1c6b9be24abc630c463894b10196a77de8d970571"},
	"src/cmd/compile/internal/ssagen/intrinsics.go": {92492, "009eb448d5738f4c3bd8e7de927563f4c2c848d9d969f11c23b08c3905aae99e"},
	"src/math/dim.go": {1913, "d9861a32bf027b42a280c161ef764794c8437ec028706e8db316bcf56cd023e0"},
}

func pinnedNativeStockDim(root string) bool {
	if root == "" || !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return false
	}
	for path, pin := range nativeDimSources {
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

func (c *Compiler) prepareNativeStockDim(stock *types.Package) *preparedNativeStockDim {
	if c == nil || stock == nil || stock.Path() != "math" ||
		c.heapProfileName != heapMode || !c.standardMathPredicates || c.pkgs["math"] != nil ||
		!pinnedNativeStockDim(c.heapGoRoot) {
		return nil
	}
	return &preparedNativeStockDim{compiler: c, goRoot: c.heapGoRoot, stock: stock}
}

func (c *Compiler) collectNativeStockDim() {
	if c == nil || c.heapProfileName != heapMode || !c.standardMathPredicates || c.pkgs["math"] != nil {
		return
	}
	calls := make(map[*ast.CallExpr]nativeDimSite)
	var stock *types.Package
	var mixed bool
	allSitesTestOnly := true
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
				if nativeDimSignature(fn) && len(call.Args) == 2 {
					if stock == nil {
						stock = fn.Pkg()
					}
					mixed = mixed || fn.Pkg() != stock
					allSitesTestOnly = allSitesTestOnly && nativeDimTestOnlyFile(c, p, f)
					calls[call] = nativeDimSite{pkg: p, function: fn}
				}
				return true
			})
		}
	}
	if mixed || len(calls) == 0 {
		return
	}
	if q := c.prepareNativeStockDim(stock); q != nil {
		q.calls = calls
		if allSitesTestOnly {
			q.closedProductionLocals = c.nativeDimClosedProductionLocalCalls()
		}
		q.orderCallees = c.checkedOrderCallees(q.unknownMayReachOrder)
		c.nativeStockDim = q
	}
}

//go:embed runtime/go_native_dim.rs
var nativeStockDimRuntime []byte

func (c *Compiler) emitNativeStockDim(top *strings.Builder) {
	q := c.nativeStockDim
	if q == nil || !q.used || q.compiler != c {
		return
	}
	c.files["src/go_native_dim.rs"] = nativeStockDimRuntime
	if !q.production {
		top.WriteString("#[cfg(test)] ")
	}
	top.WriteString("mod go_native_dim;\n")
}
