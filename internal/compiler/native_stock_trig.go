package compiler

import (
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

// The same certified provider serves ordinary calls and retained numerical
// function values. Preparing it does not install the production role or
// grant the rest of an import. A profile is never inferred from a function
// name, libm compatibility, or a runtime-generated Rust binary.
type preparedNativeStockTrig struct {
	compiler   *Compiler
	root       string
	stock      *types.Package
	used       map[string]bool
	orderCalls map[*ast.CallExpr]bool
	production           bool
	nearProduction       bool
	inverseLogReady      bool
	inverseLogUsed       bool
	inverseLogProduction bool
}

func (c *Compiler) prepareNativeStockTrig(stock *types.Package) *preparedNativeStockTrig {
	if c == nil || stock == nil || stock.Path() != "math" || !c.standardMathPredicates ||
		c.pkgs["math"] != nil || c.heapProfileName != heapMode || !pinnedNativeTrigSources(c.heapGoRoot) {
		return nil
	}
	return &preparedNativeStockTrig{compiler: c, root: c.heapGoRoot, stock: stock, used: map[string]bool{},
		inverseLogReady: pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockLogSourcePins) &&
			pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockInverseHyperbolicPins)}
}

func (q *preparedNativeStockTrig) operation(c *Compiler, f *types.Func) string {
	if q == nil || c == nil || f == nil || q.compiler != c || q.stock == nil || q.stock.Path() != "math" ||
		q.root == "" || q.root != c.heapGoRoot || c.heapProfileName != heapMode ||
		!c.standardMathPredicates || c.pkgs["math"] != nil || f.Pkg() != q.stock ||
		q.stock.Scope().Lookup(f.Name()) != f {
		return ""
	}
	s, width := ordinaryNativeTrigSig(f.Type())
	if s == nil {
		return ""
	}
	if f.Name() == "Sincos" && width == 1 && s.Results().Len() == 2 {
		return "sincos"
	}
	if f.Name() == "Atan2" && width == 2 && s.Results().Len() == 1 {
		return "atan2"
	}
	if width != 1 || s.Results().Len() != 1 {
		return ""
	}
	switch f.Name() {
	case "Sin":
		return "sin"
	case "Cos":
		return "cos"
	case "Tan":
		return "tan"
	case "Asin":
		return "asin"
	case "Acos":
		return "acos"
	case "Atan":
		return "atan"
	case "Expm1":
		return "expm1"
	case "Log1p":
		return "log1p"
	case "Atanh":
		return "atanh"
	case "Cbrt":
		return "cbrt"
	case "Asinh":
		if q.inverseLogReady {
			return "asinh"
		}
	case "Acosh":
		if q.inverseLogReady {
			return "acosh"
		}
	}
	return ""
}

func ordinaryNativeTrigSig(t types.Type) (*types.Signature, int) {
	s, _ := t.(*types.Signature)
	if s == nil || s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 ||
		s.Params().Len() < 1 || s.Params().Len() > 2 || s.Results().Len() < 1 || s.Results().Len() > 2 {
		return nil, 0
	}
	for _, row := range []*types.Tuple{s.Params(), s.Results()} {
		for i := 0; i < row.Len(); i++ {
			if !types.Identical(row.At(i).Type(), types.Typ[types.Float64]) {
				return nil, 0
			}
		}
	}
	return s, s.Params().Len()
}

func (q *preparedNativeStockTrig) direct(c *Compiler, p *Package, n *ast.CallExpr) (*types.Func, string) {
	if q == nil || p == nil || n == nil || n.Ellipsis.IsValid() {
		return nil, ""
	}
	f := c.standardImportedFunc(p, n)
	op := q.operation(c, f)
	if op == "" || len(n.Args) != f.Type().(*types.Signature).Params().Len() {
		return nil, ""
	}
	return f, op
}

// The immutable expression description is suitable for a same-load
// retained callback proof. Usage is recorded only at actual emission.
func (q *preparedNativeStockTrig) expression(c *Compiler, f *types.Func, args []string) string {
	o := q.operation(c, f)
	if o == "" || len(args) != f.Type().(*types.Signature).Params().Len() {
		return ""
	}
	module := "go_native_trig"
	if nativeNearZeroMath(f.Name()) {
		module = "go_native_near_zero"
	}
	arguments := strings.Join(args, ", ")
	if nativeInverseHyperbolicMath(f.Name()) {
		arguments += ", crate::go_native_log::log_amd64"
	}
	return "crate::" + module + "::" + o + "(" + arguments + ")"
}

func nativeInverseHyperbolicMath(name string) bool {
	return name == "Asinh" || name == "Acosh"
}

func nativeNearZeroMath(name string) bool {
	switch name {
	case "Expm1", "Log1p", "Atanh", "Asinh", "Acosh", "Cbrt":
		return true
	}
	return false
}

func (q *preparedNativeStockTrig) markUse(e Emitter, f *types.Func) bool {
	if q.operation(e.c, f) == "" {
		return false
	}
	e.markFloat()
	q.used[f.Name()] = true
	if nativeInverseHyperbolicMath(f.Name()) {
		q.inverseLogUsed = true
		q.inverseLogProduction = q.inverseLogProduction || e.production()
	}
	if nativeNearZeroMath(f.Name()) {
		q.nearProduction = q.nearProduction || e.production()
	} else {
		q.production = q.production || e.production()
	}
	return true
}

func (q *preparedNativeStockTrig) renderDirect(e Emitter, n *ast.CallExpr) string {
	f, op := q.direct(e.c, e.p, n)
	if op == "" {
		return ""
	}
	e.checkSiblingTrapOrder(n.Args, "stock math."+f.Name()+" mixes calls with potentially trapping operands")
	if !q.markUse(e, f) {
		return ""
	}
	args := make([]string, len(n.Args))
	for i, x := range n.Args {
		args[i] = e.eval(x, types.Typ[types.Float64])
	}
	return q.expression(e.c, f, args)
}

// Close only the exact native trig direct calls backwards through ordinary
// typed function uses. Stock math classification at the leaf cannot see a
// sibling call that reaches it through one or several translated helpers.
// This does not authorize a retained callback, which needs its own owner.
func (q *preparedNativeStockTrig) collectDirectOrder(c *Compiler) {
	type ownedCall struct {
		call  *ast.CallExpr
		owner *types.Func
	}
	byCallee := map[*types.Func][]ownedCall{}
	seen := map[*types.Func]bool{}
	var callers []*types.Func
	q.orderCalls = make(map[*ast.CallExpr]bool)
	add := func(ref ownedCall) {
		q.orderCalls[ref.call] = true
		if ref.owner != nil && !seen[ref.owner] {
			seen[ref.owner] = true
			callers = append(callers, ref.owner)
		}
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p == nil || p.Info == nil {
			continue
		}
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				var owner *types.Func
				if f, ok := decl.(*ast.FuncDecl); ok {
					if fn, ok := p.Info.Defs[f.Name].(*types.Func); ok {
						owner = fn.Origin()
					}
				}
				ast.Inspect(decl, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					ref := ownedCall{call, owner}
					if _, op := q.direct(c, p, call); op != "" {
						add(ref)
					} else if f := nativeIEEECalledFunc(p, call); f != nil {
						byCallee[f.Origin()] = append(byCallee[f.Origin()], ref)
					}
					return true
				})
			}
		}
	}
	for i := 0; i < len(callers); i++ {
		for _, ref := range byCallee[callers[i]] {
			add(ref)
		}
	}
}

func (q *preparedNativeStockTrig) orders(call *ast.CallExpr) bool {
	return q != nil && q.orderCalls[call]
}

func (c *Compiler) collectNativeStockTrig() {
	if command := c.installedNativeCommandMathScalars(); command != nil {
		command.trig.collectDirectOrder(c)
		return
	}
	if c.heapProfileName != heapMode || !c.standardMathPredicates || c.pkgs["math"] != nil || c.nativeStockTrig != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p == nil || p.Type == nil || p.Info == nil {
			continue
		}
		for _, site := range p.Info.Uses {
			f, _ := site.(*types.Func)
			if f == nil || f.Pkg() == nil || f.Pkg().Path() != "math" {
				continue
			}
			switch f.Name() {
			case "Sin", "Cos", "Tan", "Sincos", "Asin", "Acos", "Atan", "Atan2", "Expm1", "Log1p", "Atanh", "Asinh", "Acosh", "Cbrt":
				if _, n := ordinaryNativeTrigSig(f.Type()); n == 0 || f.Pkg().Scope().Lookup(f.Name()) != f {
					continue
				}
				if q := c.prepareNativeStockTrig(f.Pkg()); q != nil {
					q.collectDirectOrder(c)
					c.nativeStockTrig = q
				}
				return
			}
		}
	}
}

//go:embed runtime/go_native_trig.rs
var nativeStockTrigRuntime []byte

//go:embed runtime/go_native_trig.LICENSE
var nativeStockTrigNotice []byte

func (q *preparedNativeStockTrig) emitRuntime(c *Compiler, out *strings.Builder) {
	if q == nil || len(q.used) == 0 || q.compiler != c {
		return
	}
	var trig, near bool
	for name := range q.used {
		isNear := nativeNearZeroMath(name)
		near = near || isNear
		trig = trig || !isNear
	}
	emit := func(module, license string, source, notice []byte, production bool) {
		c.files["src/"+module+".rs"] = source
		c.files["licenses/"+license+".txt"] = notice
		if !production {
			out.WriteString("#[cfg(test)]\n")
		}
		out.WriteString("mod " + module + ";\n")
	}
	if trig {
		emit("go_native_trig", "GO-STOCK-TRIG", nativeStockTrigRuntime, nativeStockTrigNotice, q.production)
	}
	if near {
		emit("go_native_near_zero", "GO-STOCK-NEAR-ZERO", nativeStockNearZeroRuntime, nativeStockNearZeroNotice, q.nearProduction)
	}
	if q.inverseLogUsed {
		c.emitNativeStockSharedLogRuntime(out)
	}
}

var nativeStockInverseHyperbolicPins = map[string]nativeStockMathSourcePin{
	"asinh.go": {1967, "7bd3753d8bb94eb86682c9215c6266efccd75a66701aad16fc94d9fbfb89ccb1"},
	"acosh.go": {1749, "e1b20885bef3ccb7763ae868d23120194cf38faef70f1af45d2870ccb1a00140"},
}

//go:embed runtime/go_native_near_zero.rs
var nativeStockNearZeroRuntime []byte

//go:embed runtime/go_native_near_zero.LICENSE
var nativeStockNearZeroNotice []byte

var nativeStockTrigSourcePins = map[string]struct {
	size int64
	sha  string
}{
	"src/math/cbrt.go": {2366, "de08f8225477bd143bd5318c5f46b7e26bdb008db8e4d174c6130e751e66e335"},
	"src/math/expm1.go": {8099, "b05c184f92e2e4bdfb09eb34e6d2474fe4570a4eaf5eb1e128d2b6904908d63c"},
	"src/math/log1p.go": {6497, "10cb153951ada1c8c5ed3897caded00d90a7314c0640812847c3064a0c5f4b06"},
	"src/math/atanh.go": {2042, "2afbcd791957596e7af481c3d23640f15e2d1149d8ed70fc108ddd1d5ab79430"},
	"src/math/asin.go": {1115, "846e55289485807288cf67f40a20c7f16c246dd831a784fec3e88e7af9c96a4c"},
	"src/math/atan.go": {3099, "777b61ebf72d42b754004fe6a5e9a4ac7fb85fb95cd5e6fef396540ce6c42ee1"},
	"src/math/atan2.go": {1560, "5a928623ed08c894f79463e5941671cf889b925c1d44eb69842f4cb5fa65406e"},
	"src/math/sqrt.go": {4865, "c7e036d1511bea94992014f9b8c9259e5737c385cdd5135db9092369250d4a94"},
	"src/math/copysign.go": {396, "9d7e6179f8bf2df156b1bd054de7ef12afe26205c1b786e3ec059b1a80284bda"},
	"src/cmd/compile/internal/ssagen/intrinsics.go": {92492, "009eb448d5738f4c3bd8e7de927563f4c2c848d9d969f11c23b08c3905aae99e"},
	"src/cmd/compile/internal/ssa/_gen/AMD64.rules": {107708, "ec81165464b683213b377da1c6b9be24abc630c463894b10196a77de8d970571"},
	"src/math/sincos.go": {1800, "d1a9614979455110d808aa194fa6e2451cbfe837b11584311fbb356a664a52e5"},
	"src/math/sin.go": {6505, "913640c10f5093e8cdaafa1ebebbf5175b5a156bdc0fa89d77350dd4dad3be9b"},
	"src/math/tan.go": {3768, "b1a549f6d267acf37399b29827ecc4cc152cfb655d8a2ed6dfe56a67e58f8e60"},
	"src/math/trig_reduce.go": {3419, "fa54b4e9e792707630cd402f19e742ba23c574dc6255867a395e737494a61595"},
	"src/math/stubs.go": {2634, "191ed067c7368ec75c25d1f7298720e14bbe7280230aa4d6ae5f791a77452015"},
	"src/math/bits.go": {1933, "eaf5a27831d55da48238beb6a86b08e8ce209cd36a535a24a457f7546ca031f7"},
	"src/math/bits/bits.go": {18317, "694e0114bda396589e8c993a3d7880a0b461da23ee64c272929a3a5b69c2acf2"},
	"src/math/const.go": {2828, "859fedd369b0359b356ee4c54345a8d528e8a19f69c2eb93e7256a073689fe5c"},
	"src/math/unsafe.go": {1634, "dfe6fe17844c02c370d06d7d7ca824ce167f8dc010ef79b692f4a14fa1ffa896"},
	"LICENSE": {1453, "911f8f5782931320f5b8d1160a76365b83aea6447ee6c04fa6d5591467db9dad"},
}

func pinnedNativeTrigSources(root string) bool {
	if !filepath.IsAbs(root) {
		return false
	}
	for name, pin := range nativeStockTrigSourcePins {
		path := filepath.Join(root, name)
		prior, err := os.Lstat(path)
		if err != nil || !prior.Mode().IsRegular() || prior.Size() != pin.size {
			return false
		}
		fd, err := os.Open(path)
		if err != nil {
			return false
		}
		opened, statErr := fd.Stat()
		if statErr != nil || !os.SameFile(prior, opened) || !opened.Mode().IsRegular() || opened.Size() != pin.size {
			_ = fd.Close()
			return false
		}
		data, readErr := io.ReadAll(io.LimitReader(fd, pin.size+1))
		closeErr := fd.Close()
		sum := sha256.Sum256(data)
		if readErr != nil || closeErr != nil || int64(len(data)) != pin.size || hex.EncodeToString(sum[:]) != pin.sha {
			return false
		}
	}
	return true
}
