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
	production bool
}

func (c *Compiler) prepareNativeStockTrig(stock *types.Package) *preparedNativeStockTrig {
	if c == nil || stock == nil || stock.Path() != "math" || !c.standardMathPredicates ||
		c.pkgs["math"] != nil || c.heapProfileName != heapMode || !pinnedNativeTrigSources(c.heapGoRoot) {
		return nil
	}
	return &preparedNativeStockTrig{compiler: c, root: c.heapGoRoot, stock: stock, used: map[string]bool{}}
}

func (q *preparedNativeStockTrig) operation(c *Compiler, f *types.Func) string {
	if q == nil || c == nil || f == nil || q.compiler != c || q.stock == nil || q.stock.Path() != "math" ||
		q.root == "" || q.root != c.heapGoRoot || c.heapProfileName != heapMode ||
		!c.standardMathPredicates || c.pkgs["math"] != nil || f.Pkg() != q.stock ||
		q.stock.Scope().Lookup(f.Name()) != f {
		return ""
	}
	s, width := ordinaryNativeTrigSig(f.Type())
	if s == nil || width != 1 {
		return ""
	}
	switch f.Name() {
	case "Sin":
		return "sin"
	case "Cos":
		return "cos"
	case "Tan":
		return "tan"
	}
	return ""
}

func ordinaryNativeTrigSig(t types.Type) (*types.Signature, int) {
	s, _ := t.(*types.Signature)
	if s == nil || s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 ||
		s.Params().Len() != 1 || s.Results().Len() != 1 ||
		!types.Identical(s.Params().At(0).Type(), types.Typ[types.Float64]) ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Float64]) {
		return nil, 0
	}
	return s, 1
}

func (q *preparedNativeStockTrig) direct(c *Compiler, p *Package, n *ast.CallExpr) (*types.Func, string) {
	if q == nil || p == nil || n == nil || n.Ellipsis.IsValid() || len(n.Args) != 1 {
		return nil, ""
	}
	f := c.standardImportedFunc(p, n)
	return f, q.operation(c, f)
}

// The immutable expression description is suitable for a same-load
// retained callback proof. Usage is recorded only at actual emission.
func (q *preparedNativeStockTrig) expression(c *Compiler, f *types.Func, args []string) string {
	o := q.operation(c, f)
	if o == "" || len(args) != 1 {
		return ""
	}
	return "crate::go_native_trig::" + o + "(" + args[0] + ")"
}

func (q *preparedNativeStockTrig) markUse(e Emitter, f *types.Func) bool {
	if q.operation(e.c, f) == "" {
		return false
	}
	e.markFloat()
	q.used[f.Name()] = true
	q.production = q.production || e.production()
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
	x := e.eval(n.Args[0], types.Typ[types.Float64])
	return q.expression(e.c, f, []string{x})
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
			case "Sin", "Cos", "Tan":
				if _, n := ordinaryNativeTrigSig(f.Type()); n != 1 || f.Pkg().Scope().Lookup(f.Name()) != f {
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
	c.files["src/go_native_trig.rs"] = nativeStockTrigRuntime
	c.files["licenses/GO-STOCK-TRIG.txt"] = nativeStockTrigNotice
	if !q.production {
		out.WriteString("#[cfg(test)]\n")
	}
	out.WriteString("mod go_native_trig;\n")
}

var nativeStockTrigSourcePins = map[string]struct {
	size int64
	sha  string
}{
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
