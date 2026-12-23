package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"go/types"
	"os"
	"path/filepath"
)

// Five canonical binary64 leaves already share the actual direct scalar
// rendering. This offer binds the same installed IEEE owner and original
// retained invocation; it does not authorize Dim, FMA, or a sign-sensitive
// arbitrary arithmetic value, and has no independent startup installation.
type preparedNativeRetainedStockBinaryMath struct {
	ieee *preparedNativeStockIEEE
}

func prepareNativeRetainedStockBinaryMath(c *Compiler, ieee *preparedNativeStockIEEE) *preparedNativeRetainedStockBinaryMath {
	if ieee == nil || c == nil || ieee.compiler != c || ieee.stock == nil ||
		ieee.stock.Path() != "math" || ieee.goRoot == "" || ieee.goRoot != c.heapGoRoot ||
		c.heapProfileName != heapMode || !c.standardMathPredicates || c.pkgs["math"] != nil ||
		!pinnedRetainedStockBinaryMath(ieee.goRoot) {
		return nil
	}
	return &preparedNativeRetainedStockBinaryMath{ieee: ieee}
}

func (q *preparedNativeRetainedStockBinaryMath) operation(c *Compiler, fn *types.Func, arity int) string {
	if q == nil || q.ieee == nil || c == nil || q.ieee.compiler != c || fn == nil ||
		q.ieee.stock == nil || q.ieee.stock.Path() != "math" || fn.Pkg() != q.ieee.stock ||
		q.ieee.stock.Scope().Lookup(fn.Name()) != fn || q.ieee.goRoot == "" ||
		q.ieee.goRoot != c.heapGoRoot || c.heapProfileName != heapMode ||
		!c.standardMathPredicates || c.pkgs["math"] != nil || arity != 2 {
		return ""
	}
	if _, typed := ordinaryFloat64Callable(fn.Type()); typed != arity {
		return ""
	}
	switch fn.Name() {
	case "Min", "Max", "Hypot", "Nextafter", "Remainder":
		return fn.Name()
	}
	return ""
}

func (q *preparedNativeRetainedStockBinaryMath) retainedFloat(c *Compiler, fn *types.Func, arity int) *ordinaryRetainedNativeFloat {
	op := q.operation(c, fn, arity)
	if op == "" {
		return nil
	}
	v := &ordinaryRetainedNativeFloat{compiler: c, fn: fn, arity: arity}
	v.describe = func(args []string) string {
		if q.operation(c, fn, arity) != op || len(args) != 2 || args[0] == "" || args[1] == "" {
			return ""
		}
		return exactStockBinaryFloatValue(op, args[0], args[1])
	}
	v.markUsed = func(e Emitter) bool {
		if e.c != c || e.p == nil || c.nativeStockIEEE != q.ieee ||
			c.closedPackageInit == nil || c.closedPackageInit.stockTestOnly || !e.production() ||
			q.operation(c, fn, arity) != op {
			return false
		}
		installed := e.retainedNumeric()
		if installed == nil || installed.source == nil || installed.source.pkg != e.p || installed.native[fn] != v {
			return false
		}
		e.markFloat()
		if c.exactFloatMath == nil {
			c.exactFloatMath = map[string]bool{}
		}
		c.exactFloatMath[op] = true
		return true
	}
	return v
}

// Same authentic implementation/architecture leaves as the separate
// stock ExampleRemainder and five-kernel bit differential, not a claim
// of a reached application callback or an all-purpose float profile.
var retainedStockBinaryMathSourcePins = map[string]nativeStockMathSourcePin{
	"src/math/abs.go": {366, "9608d0f0e20d941025c2bf268e8541dbecaf7e9b1524e030c390166384a7da96"},
	"src/math/bits.go": {1933, "eaf5a27831d55da48238beb6a86b08e8ce209cd36a535a24a457f7546ca031f7"},
	"src/math/const.go": {2828, "859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c"},
	"src/math/copysign.go": {396, "9d7e6179f8bf2df156b1bd054de7ef12afe26205c1b786e3ec059b1a80284bda"},
	"src/math/dim.go": {1913, "d9861a32bf027b42a280c161ef764794c8437ec028706e8db316bcf56cd023e0"},
	"src/math/dim_amd64.s": {1963, "5569939ae83d71a6edd1503908f46b4480d7cca4069a59a9eb620ded1d724e90"},
	"src/math/dim_asm.go": {355, "15b346a46f5926bb90b54de6c6c3de73c55b4ad462ab69ed168f23ae1c1470f0"},
	"src/math/frexp.go": {929, "5f11ebcb154799d67e2d15c13673c8812557994be6141500edf0358550cffab7"},
	"src/math/hypot.go": {850, "0118c2cfefb7f3085b6267439fff271843a06eed5445289c260b504c4954d6ed"},
	"src/math/hypot_amd64.s": {1080, "47046a6828e174a9b0d6fa4607d64602215123f2304b1592fd28635722ae5bf6"},
	"src/math/hypot_asm.go": {264, "bb10755f29d0625ee52cbe056320a5fbc9a819f5b6e6f9462259cc9cd28bb96e"},
	"src/math/ldexp.go": {1077, "d928bbad23be48527ee0c7255fd9ce5f35b60dc958d60289b5fcdfa8066524b4"},
	"src/math/mod.go": {903, "2ee912a367bbaeab29dbcf76f1112804b7eb543e8838e76bf869aab7eb5157d2"},
	"src/math/nextafter.go": {1239, "f52cd1442fadfca48ff5f3ea8620293655180486e3ad1f88288568c797f29e15"},
	"src/math/remainder.go": {2092, "b86740c9a71e4144feec5e728c13f18b157744151d55eeaada90c9c9f26cefef"},
	"src/math/signbit.go": {300, "4680ea79d079fdf40773678c72027558ba6af61d649fe51e73d1214bb905783f"},
	"src/math/stubs.go": {2634, "191ed067c7368ec75c25d1f7298720e14bbe7280230aa4d6ae5f791a77452015"},
	"src/math/unsafe.go": {1634, "dfe6fe17844c02c370d06d7d7ca824ce167f8dc010ef79b692f4a14fa1ffa896"},
}

func pinnedRetainedStockBinaryMath(root string) bool {
	if root == "" || !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return false
	}
	for name, pin := range retainedStockBinaryMathSourcePins {
		p := filepath.Join(root, filepath.FromSlash(name))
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
