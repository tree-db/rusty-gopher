package compiler

import (
	"crypto/sha256"
	"encoding/hex"
	"go/types"
	"os"
	"path/filepath"
)

type preparedNativeRetainedStockUnaryMath struct {
	compiler *Compiler
	stock    *types.Package
	goRoot   string
}

func (c *Compiler) prepareNativeRetainedStockUnaryMath(stock *types.Package) *preparedNativeRetainedStockUnaryMath {
	if c == nil || stock == nil || stock.Path() != "math" || c.pkgs["math"] != nil ||
		c.heapProfileName != heapMode || !c.standardMathPredicates ||
		!pinnedNativeRetainedStockUnaryMath(c.heapGoRoot) {
		return nil
	}
	return &preparedNativeRetainedStockUnaryMath{compiler: c, stock: stock, goRoot: c.heapGoRoot}
}

func (q *preparedNativeRetainedStockUnaryMath) operation(c *Compiler, fn *types.Func, arity int) string {
	if q == nil || c == nil || q.compiler != c || fn == nil || q.stock == nil ||
		fn.Pkg() != q.stock || q.stock.Path() != "math" || q.stock.Scope().Lookup(fn.Name()) != fn ||
		q.goRoot == "" || q.goRoot != c.heapGoRoot || c.heapProfileName != heapMode ||
		!c.standardMathPredicates || c.pkgs["math"] != nil || arity != 1 {
		return ""
	}
	if _, typed := ordinaryFloat64Callable(fn.Type()); typed != 1 {
		return ""
	}
	switch fn.Name() {
	case "Floor", "Abs", "Sqrt":
		return fn.Name()
	}
	return ""
}

func (q *preparedNativeRetainedStockUnaryMath) retainedFloat(c *Compiler, fn *types.Func, arity int) *ordinaryRetainedNativeFloat {
	op := q.operation(c, fn, arity)
	if op == "" {
		return nil
	}
	return &ordinaryRetainedNativeFloat{
		compiler: c, fn: fn, arity: arity,
		describe: func(args []string) string {
			if q.operation(c, fn, arity) != op || len(args) != 1 {
				return ""
			}
			return exactStockUnaryFloatValue(op, args[0])
		},
		markUsed: func(e Emitter) bool {
			if e.c != c || c.nativeRetainedStockUnaryMath != q || q.operation(c, fn, arity) != op {
				return false
			}
			if op == "Floor" {
				e.markFloat()
				c.usesFloor = true
			} else {
				markRetainedF64Use(e, fn)
			}
			return true
		},
	}
}

var nativeRetainedStockUnaryMathSources = map[string]struct {
	size int64
	sha  string
}{
	"src/cmd/compile/internal/amd64/ssa.go": {78532, "ec36daa5c90a20e71c7dcfb3ff866fc7459cf9ea23579a73ac3de3aa08aed862"},
	"src/cmd/compile/internal/ssa/_gen/AMD64.rules": {107708, "ec81165464b683213b377da1c6b9be24abc630c463894b10196a77de8d970571"},
	"src/cmd/compile/internal/ssagen/intrinsics.go": {92492, "009eb448d5738f4c3bd8e7de927563f4c2c848d9d969f11c23b08c3905aae99e"},
	"src/math/abs.go": {366, "9608d0f0e20d941025c2bf268e8541dbecaf7e9b1524e030c390166384a7da96"},
	"src/math/bits.go": {1933, "eaf5a27831d55da48238beb6a86b08e8ce209cd36a535a24a457f7546ca031f7"},
	"src/math/floor.go": {3522, "86315519ca54caa22134e79c02126704a67c00f68dd25ea8289e958278060033"},
	"src/math/floor_amd64.s": {2047, "73cbaf1ac9f05bb7989a50fc82cce01f6ab20162ba03c8862819416cb2a270fe"},
	"src/math/floor_asm.go": {453, "8f537d2f130c98357554f7b7aca14c5dfa89614e76c8a10cfdf0bdfba8056afd"},
	"src/math/floor_noasm.go": {555, "9c80643255b8afe355b537116b63c661732f867fd73885cec8390f65b5728f3e"},
	"src/math/sqrt.go": {4865, "c7e036d1511bea94992014f9b8c9259e5737c385cdd5135db9092369250d4a94"},
	"src/math/unsafe.go": {1634, "dfe6fe17844c02c370d06d7d7ca824ce167f8dc010ef79b692f4a14fa1ffa896"},
}

func pinnedNativeRetainedStockUnaryMath(root string) bool {
	if root == "" || !filepath.IsAbs(root) || filepath.Clean(root) != root {
		return false
	}
	for path, pin := range nativeRetainedStockUnaryMathSources {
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
