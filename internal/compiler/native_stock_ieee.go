package compiler

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"go/ast"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// These operations share one stock backend for both direct calls and checked
// retained function values. This token alone does not admit a physical math
// import, change the startup scheduler, or turn on any dynamic carrier.
type preparedNativeStockIEEE struct {
	compiler   *Compiler
	goRoot     string
	stock      *types.Package
	used       bool
	production bool
	logReady   bool
	logUsed    bool
	logProd    bool
	exp2Ready  bool
	exp2Used   bool
	exp2Prod   bool
	logVariantsReady bool
	logVariantsUsed bool
	logVariantsProd bool
	orderCalls map[*ast.CallExpr]bool
	signProofs map[*Package]*nativeIEEESignProof
}

func (c *Compiler) prepareNativeStockIEEE(stock *types.Package) *preparedNativeStockIEEE {
	if c == nil || stock == nil || stock.Path() != "math" || !c.standardMathPredicates ||
		c.pkgs["math"] != nil || c.heapProfileName != heapMode ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockIEEESourcePins) {
		return nil
	}
	logReady := pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockLogSourcePins)
	return &preparedNativeStockIEEE{compiler: c, goRoot: c.heapGoRoot, stock: stock,
		logReady: logReady, logVariantsReady: logReady && pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockLogVariantSources),
		exp2Ready: pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockExp2SourcePins)}
}

const nativeStockIEEEOrder = "native binary64 stock math mixes calls with potentially trapping operands"

// Discover actual native calls first, then propagate only through checked
// direct references to the enclosing ordinary functions. An unrelated
// function does not acquire a new operand-order guard just because it is
// part of a project that happens to import math.
func (c *Compiler) collectNativeStockIEEE() {
	if c == nil || c.heapProfileName != heapMode || !c.standardMathPredicates ||
		c.pkgs["math"] != nil {
		return
	}
	type ownedCall struct {
		p     *Package
		call  *ast.CallExpr
		owner *types.Func
	}
	var all []ownedCall
	var stock *types.Package
	command := c.installedNativeCommandMathScalars()
	if command != nil {
		stock = command.exp.stock
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, f := range p.Files {
			for _, d := range f.Decls {
				var owner *types.Func
				if decl, ok := d.(*ast.FuncDecl); ok {
					owner, _ = p.Info.Defs[decl.Name].(*types.Func)
				}
				ast.Inspect(d, func(n ast.Node) bool {
					call, _ := n.(*ast.CallExpr)
					if call == nil {
						return true
					}
					all = append(all, ownedCall{p, call, owner})
					if fn := c.standardImportedFunc(p, call); fn != nil && fn.Pkg().Path() == "math" {
						switch fn.Name() {
						case "Copysign", "Exp2", "Frexp", "Ldexp", "Log", "Log10", "Log2", "Logb", "Modf":
							if stock == nil {
								stock = fn.Pkg()
							} else if command != nil && fn.Pkg() != stock {
								fail(closedPackageInitFeature, "native command math IEEE owner changed")
							}
						}
					}
					return true
				})
			}
		}
	}
	var q *preparedNativeStockIEEE
	if command != nil {
		q = command.ieee
	} else {
		q = c.prepareNativeStockIEEE(stock)
	}
	if q == nil {
		return
	}
	byCallee := map[*types.Func][]ownedCall{}
	q.orderCalls = make(map[*ast.CallExpr]bool)
	seen := map[*types.Func]bool{}
	var callers []*types.Func
	add := func(ref ownedCall) {
		q.orderCalls[ref.call] = true
		if ref.owner != nil && !seen[ref.owner] {
			seen[ref.owner] = true
			callers = append(callers, ref.owner)
		}
	}
	for _, ref := range all {
		if _, op := q.direct(c, ref.p, ref.call); op != "" {
			add(ref)
			continue
		}
		if fn := nativeIEEECalledFunc(ref.p, ref.call); fn != nil {
			byCallee[fn] = append(byCallee[fn], ref)
		}
	}
	for i := 0; i < len(callers); i++ {
		for _, ref := range byCallee[callers[i]] {
			add(ref)
		}
	}
	if len(q.orderCalls) != 0 {
		c.nativeStockIEEE = q
	}
}

func nativeIEEECalledFunc(p *Package, call *ast.CallExpr) *types.Func {
	key := ast.Unparen(call.Fun)
	switch index := key.(type) {
	case *ast.IndexExpr:
		key = ast.Unparen(index.X)
	case *ast.IndexListExpr:
		key = ast.Unparen(index.X)
	}
	switch n := key.(type) {
	case *ast.Ident:
		fn, _ := p.Info.Uses[n].(*types.Func)
		return fn
	case *ast.SelectorExpr:
		fn, _ := p.Info.Uses[n.Sel].(*types.Func)
		return fn
	}
	return nil
}

func (q *preparedNativeStockIEEE) orders(call *ast.CallExpr) bool {
	return q != nil && q.orderCalls[call]
}

// Only exact canonical top-level stock signatures are recognized. Keeping
// this pure lets a retained-value owner check its function object without
// granting the surrounding higher-order code any admission on that basis.
func (q *preparedNativeStockIEEE) operation(c *Compiler, fn *types.Func) string {
	if q == nil || c == nil || fn == nil || q.compiler != c || q.stock == nil ||
		q.stock.Path() != "math" || q.goRoot == "" || q.goRoot != c.heapGoRoot ||
		!c.standardMathPredicates || c.pkgs["math"] != nil || c.heapProfileName != heapMode ||
		fn.Pkg() != q.stock || q.stock.Scope().Lookup(fn.Name()) != fn {
		return ""
	}
	s, _ := fn.Type().(*types.Signature)
	if s == nil || s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 ||
		s.Params().Len() == 0 || s.Results().Len() == 0 ||
		!types.Identical(s.Params().At(0).Type(), types.Typ[types.Float64]) ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Float64]) {
		return ""
	}
	switch fn.Name() {
	case "Copysign":
		if s.Params().Len() == 2 && s.Results().Len() == 1 &&
			types.Identical(s.Params().At(1).Type(), types.Typ[types.Float64]) {
			return "copysign"
		}
	case "Exp2":
		if q.exp2Ready && s.Params().Len() == 1 && s.Results().Len() == 1 {
			return "exp2"
		}
	case "Frexp":
		if s.Params().Len() == 1 && s.Results().Len() == 2 &&
			types.Identical(s.Results().At(1).Type(), types.Typ[types.Int]) {
			return "frexp"
		}
	case "Ldexp":
		if s.Params().Len() == 2 && s.Results().Len() == 1 &&
			types.Identical(s.Params().At(1).Type(), types.Typ[types.Int]) {
			return "ldexp"
		}
	case "Log":
		if q.logReady && s.Params().Len() == 1 && s.Results().Len() == 1 {
			return "log_amd64"
		}
	case "Log10", "Log2", "Logb":
		if q.logVariantsReady && s.Params().Len() == 1 && s.Results().Len() == 1 {
			return strings.ToLower(fn.Name())
		}
	case "Modf":
		if s.Params().Len() == 1 && s.Results().Len() == 2 &&
			types.Identical(s.Results().At(1).Type(), types.Typ[types.Float64]) {
			return "modf"
		}
	}
	return ""
}

func (q *preparedNativeStockIEEE) direct(c *Compiler, p *Package, call *ast.CallExpr) (*types.Func, string) {
	if q == nil || c == nil || p == nil || call == nil || call.Ellipsis.IsValid() {
		return nil, ""
	}
	fn := c.standardImportedFunc(p, call)
	op := q.operation(c, fn)
	if op == "" || len(call.Args) != fn.Type().(*types.Signature).Params().Len() ||
		op == "copysign" && !q.copysignSecondOperand(p, call) {
		return nil, ""
	}
	return fn, op
}

// A retained function may receive completely different values later. The
// direct Copysign proof does not authorize generic retained sign observation.
func (q *preparedNativeStockIEEE) renderFunction(e Emitter, fn *types.Func) string {
	op := q.operation(e.c, fn)
	if op == "" || op == "copysign" {
		return ""
	}
	return q.renderProvedFunction(e, fn, op)
}

func (q *preparedNativeStockIEEE) renderProvedFunction(e Emitter, fn *types.Func, op string) string {
	e.markFloat()
	if e.c.exactFloatMath == nil {
		e.c.exactFloatMath = make(map[string]bool)
	}
	e.c.exactFloatMath[fn.Name()] = true
	if op == "log_amd64" {
		q.logUsed = true
		q.logProd = q.logProd || e.production()
		return "crate::go_native_log::" + op
	}
	if op == "log10" || op == "log2" || op == "logb" {
		// The single module links the qualified scalar and Log providers
		// for all three functions, including retained native function items.
		q.used, q.logUsed, q.logVariantsUsed = true, true, true
		if e.production() {
			q.production, q.logProd, q.logVariantsProd = true, true, true
		}
		return "crate::go_native_log_variants::" + op
	}
	q.used = true
	q.production = q.production || e.production()
	if op == "exp2" {
		q.exp2Used = true
		q.exp2Prod = q.exp2Prod || e.production()
		return "crate::go_native_exp2::exp2"
	}
	return "crate::go_ieee_scalar::" + op
}

func (q *preparedNativeStockIEEE) renderDirect(e Emitter, call *ast.CallExpr) string {
	fn, op := q.direct(e.c, e.p, call)
	if op == "" {
		return ""
	}
	e.checkSiblingTrapOrder(call.Args, "math."+fn.Name()+" arguments mix calls with potentially trapping operands")
	sig := fn.Type().(*types.Signature)
	var result strings.Builder
	result.WriteString("{ ")
	for i, arg := range call.Args {
		if i == 0 {
			result.WriteString("let _g_ieee_first: f64 = " + e.eval(arg, sig.Params().At(i).Type()) + "; ")
		} else {
			result.WriteString("let _g_ieee_second = " + e.eval(arg, sig.Params().At(i).Type()) + "; ")
		}
	}
	result.WriteString(q.renderProvedFunction(e, fn, op) + "(_g_ieee_first")
	if len(call.Args) == 2 {
		result.WriteString(", _g_ieee_second")
	}
	result.WriteString(") }")
	return result.String()
}

//go:embed runtime/go_ieee_scalar.rs
var nativeStockIEEERuntime []byte

//go:embed runtime/go_native_log.rs
var nativeStockLogRuntime []byte

//go:embed runtime/go_native_exp2.rs
var nativeStockExp2Runtime []byte

//go:embed runtime/go_native_exp2.LICENSE
var nativeStockExp2Notice []byte

//go:embed runtime/go_native_log_variants.rs
var nativeStockLogVariantsRuntime []byte

func (q *preparedNativeStockIEEE) emitRuntime(c *Compiler, out *strings.Builder) {
	if q == nil || q.compiler != c {
		return
	}
	if q.used {
		c.files["src/go_ieee_scalar.rs"] = nativeStockIEEERuntime
		if !q.production {
			out.WriteString("#[cfg(test)]\n")
		}
		out.WriteString("mod go_ieee_scalar;\n")
	}
	if q.exp2Used {
		c.files["src/go_native_exp2.rs"] = nativeStockExp2Runtime
		c.files["licenses/GO-STOCK-EXP2.txt"] = nativeStockExp2Notice
		if !q.exp2Prod {
			out.WriteString("#[cfg(test)]\n")
		}
		out.WriteString("mod go_native_exp2;\n")
	}
	if q.logUsed {
		c.emitNativeStockSharedLogRuntime(out)
	}
	if q.logVariantsUsed {
		c.files["src/go_native_log_variants.rs"] = nativeStockLogVariantsRuntime
		if !q.logVariantsProd {
			out.WriteString("#[cfg(test)]\n")
		}
		out.WriteString("mod go_native_log_variants;\n")
	}
}

// Log can be used directly or as the exact Asinh/Acosh dependency.
// Both code-generation phases record uses before adding modules;
// one production use must keep this leaf out of cfg(test).
func (c *Compiler) emitNativeStockSharedLogRuntime(out *strings.Builder) {
	used, production := false, false
	if q := c.nativeStockIEEE; q != nil && q.compiler == c && q.logUsed {
		used, production = true, q.logProd
	}
	if q := c.nativeStockTrig; q != nil && q.compiler == c && q.inverseLogUsed {
		used, production = true, production || q.inverseLogProduction
	}
	if !used {
		return
	}
	const path = "src/go_native_log.rs"
	if current := c.files[path]; current != nil {
		if !bytes.Equal(current, nativeStockLogRuntime) {
			fail("internal", "conflicting native stock Log runtime")
		}
		return
	}
	c.files[path] = nativeStockLogRuntime
	if !production {
		out.WriteString("#[cfg(test)]\n")
	}
	out.WriteString("mod go_native_log;\n")
}

// These are the implementation and architecture-selection leaves, not a
// whole-package initializer audit. The float profile separately validates
// the running Go version, GOAMD64 and other native toolchain settings.
type nativeStockMathSourcePin struct {
	size int64
	sha  string
}

var nativeStockIEEESourcePins = map[string]nativeStockMathSourcePin{
	"abs.go": {366, "9608d0f0e20d941025c2bf268e8541dbecaf7e9b1524e030c390166384a7da96"},
	"bits.go": {1933, "eaf5a27831d55da48238beb6a86b08e8ce209cd36a535a24a457f7546ca031f7"},
	"copysign.go": {396, "9d7e6179f8bf2df156b1bd054de7ef12afe26205c1b786e3ec059b1a80284bda"},
	"floor.go": {3522, "86315519ca54caa22134e79c02126704a67c00f68dd25ea8289e958278060033"},
	"floor_amd64.s": {2047, "73cbaf1ac9f05bb7989a50fc82cce01f6ab20162ba03c8862819416cb2a270fe"},
	"floor_asm.go": {453, "8f537d2f130c98357554f7b7aca14c5dfa89614e76c8a10cfdf0bdfba8056afd"},
	"frexp.go": {929, "5f11ebcb154799d67e2d15c13673c8812557994be6141500edf0358550cffab7"},
	"ldexp.go": {1077, "d928bbad23be48527ee0c7255fd9ce5f35b60dc958d60289b5fcdfa8066524b4"},
	"modf.go": {499, "03f1cdef8c6a368d60a88a90edf5e0b1720f3789a068a6b74b840c28c9bb037d"},
	"remainder.go": {2092, "b86740c9a71e4144feec5e728c13f18b157744151d55eeaada90c9c9f26cefef"},
	"stubs.go": {2634, "191ed067c7368ec75c25d1f7298720e14bbe7280230aa4d6ae5f791a77452015"},
	"unsafe.go": {1634, "dfe6fe17844c02c370d06d7d7ca824ce167f8dc010ef79b692f4a14fa1ffa896"},
}

var nativeStockExp2SourcePins = map[string]nativeStockMathSourcePin{
	"exp.go": {5541, "75d415ac8eca1afc796cd621b393153ff82d342c24f5b391dfdd6a6e70303f2b"},
	"exp2_noasm.go": {296, "199345cbae2f94fed9a9a2160d8e1a15389daa958ae92621c6adab22208e114a"},
}

var nativeStockLogSourcePins = map[string]nativeStockMathSourcePin{
	"log.go": {3953, "d8675d3d9c665ec0db5cc15478c03efb244301bfa1268d02ae1861bf6f2812ab"},
	"log_asm.go": {259, "92751cae986507de5d497b53d6d5459e84b4afc22e83cdd504e13d99997dfb74"},
	"log_amd64.s": {3751, "5764160fdc45d72cc258a67034fefda930857a34d68d667dbb0bf73fd0e0e88b"},
}

var nativeStockLogVariantSources = map[string]nativeStockMathSourcePin{
	"log10.go": {873, "936bbdfbe82a5b8028bd55b92666792954f3b8908a8e4e27008ec23935c96e37"},
	"logb.go":  {1021, "9cd63343d6d38130520af9e1a107b5bce1e670357a6292e157fcab90c7b82365"},
	"const.go": {2828, "859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c"},
}

func pinnedNativeStockMathLeaves(root string, pins map[string]nativeStockMathSourcePin) bool {
	return filepath.IsAbs(root) && pinnedNativeStockMathFiles(filepath.Join(root, "src", "math"), pins)
}

func pinnedNativeStockMathFiles(root string, pins map[string]nativeStockMathSourcePin) bool {
	if !filepath.IsAbs(root) {
		return false
	}
	for name, pin := range pins {
		path := filepath.Join(root, filepath.FromSlash(name))
		meta, err := os.Lstat(path)
		if err != nil || !meta.Mode().IsRegular() || meta.Size() != pin.size {
			return false
		}
		fd, err := os.Open(path)
		if err != nil {
			return false
		}
		opened, statErr := fd.Stat()
		if statErr != nil || !os.SameFile(meta, opened) || !opened.Mode().IsRegular() || opened.Size() != pin.size {
			fd.Close()
			return false
		}
		raw, readErr := io.ReadAll(io.LimitReader(fd, pin.size+1))
		closeErr := fd.Close()
		sum := sha256.Sum256(raw)
		if readErr != nil || closeErr != nil || int64(len(raw)) != pin.size || hex.EncodeToString(sum[:]) != pin.sha {
			return false
		}
	}
	return true
}

func nativeStockMathExistingDirect(fn *types.Func) bool {
	if fn == nil {
		return false
	}
	var arity int
	var input types.BasicKind
	switch fn.Name() {
	case "Abs", "Floor", "Sqrt":
		arity, input = 1, types.Float64
	case "Inf":
		arity, input = 1, types.Int
	case "Min", "Max", "Hypot", "Remainder", "Nextafter":
		arity, input = 2, types.Float64
	default:
		// Host-opt-in trigonometry is not a pinned native provider.
		return false
	}
	s, _ := fn.Type().(*types.Signature)
	if s == nil || s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 || s.Params().Len() != arity ||
		s.Results().Len() != 1 || !types.Identical(s.Results().At(0).Type(), types.Typ[types.Float64]) {
		return false
	}
	for i := 0; i < arity; i++ {
		if !types.Identical(s.Params().At(i).Type(), types.Typ[input]) {
			return false
		}
	}
	return true
}
