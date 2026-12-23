package compiler

import (
	_ "embed"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const nativeStockExpExampleOrder = "native stock Exp/Pow operands mix calls with potentially trapping operands"

type nativeStockExpExamplePlan struct {
	pkg   *Package
	root  *types.Func
	calls map[*ast.CallExpr]string
}

//go:embed runtime/go_native_exponential.rs
var nativeStockExponentialRuntime []byte

// The current physical proof is for a sole, closed stdout Example. It
// installs the same native CPU state before evaluating any of that root's
// operands. It cannot authorize Exp/Pow in arbitrary command code or a
// package initializer. A command needs its own earlier startup owner.
func (c *Compiler) collectNativeStockExpExample() {
	if c.heapProfileName != heapMode || !c.standardMathPredicates || c.closedPackageInit != nil ||
		c.pkgs["math"] != nil || c.pkgs["fmt"] != nil || len(c.testExamples) != 1 || len(c.pkgs) != 2 {
		return
	}
	var p *Package
	for _, q := range c.pkgs {
		if q.ForTest != "" {
			if p != nil {
				return
			}
			p = q
			continue
		}
		if len(q.Files) != 1 || len(q.Files[0].Decls) != 0 {
			return
		}
	}
	if p == nil || p.rebuiltFmt != nil || len(p.Files) != 1 || c.pkgs[p.ForTest] == nil {
		return
	}
	var root *ast.FuncDecl
	file := p.Files[0]
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Tok != token.IMPORT {
				return
			}
		case *ast.FuncDecl:
			if root != nil || d.Recv != nil || d.Body == nil {
				return
			}
			root = d
		default:
			return
		}
	}
	if root == nil {
		return
	}
	f, _ := p.Info.Defs[root.Name].(*types.Func)
	if _, selected := c.testExamples[f]; !selected {
		return
	}

	var stock *types.Package
	for _, im := range file.Imports {
		if im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
			return
		}
		binding := checkedInitImport(p, im)
		if binding == nil || binding.Imported() == nil {
			return
		}
		switch binding.Imported().Path() {
		case "math":
			if stock != nil {
				return
			}
			stock = binding.Imported()
		case "fmt":
			// Ordinary test-stdout format rules still apply after this
			// start-of-root CPU capture. No OS/file imports enter this scope.
		default:
			return
		}
	}
	if stock == nil || !pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockIEEESourcePins) ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockLogSourcePins) ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockExpMathPins) ||
		!pinnedNativeStockExpCPUSources(c.heapGoRoot) {
		return
	}
	out := &nativeStockExpExamplePlan{pkg: p, root: f, calls: map[*ast.CallExpr]string{}}
	valid, hyperbolic := true, false
	ast.Inspect(root.Body, func(n ast.Node) bool {
		switch a := n.(type) {
		case *ast.GoStmt, *ast.FuncLit:
			valid = false
		case *ast.CallExpr:
			fn := c.standardImportedFunc(p, a)
			if fn == nil {
				return valid
			}
			if fn.Pkg().Path() == "fmt" && fn.Name() != "Printf" && fn.Name() != "Println" {
				valid = false
				return false
			}
			if op := nativeExpExternalOp(stock, fn, a); op != "" {
				out.calls[a] = op
				hyperbolic = hyperbolic || nativeStockHyperbolicName(op) != ""
			}
		}
		return valid
	})
	if valid && len(out.calls) != 0 &&
		(!hyperbolic || pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockHyperbolicPins)) {
		c.nativeStockExpExample = out
	}
}

func nativeExpExternalOp(stock *types.Package, fn *types.Func, n *ast.CallExpr) string {
	if stock == nil || fn == nil || fn.Pkg() != stock || stock.Scope().Lookup(fn.Name()) != fn ||
		n == nil || n.Ellipsis.IsValid() {
		return ""
	}
	arity := 1
	var operation string
	switch fn.Name() {
	case "Exp":
		operation = "exp"
	case "Pow":
		operation, arity = "pow", 2
	case "Sinh":
		operation = "sinh"
	case "Cosh":
		operation = "cosh"
	case "Tanh":
		operation = "tanh"
	default:
		return ""
	}
	s, _ := fn.Type().(*types.Signature)
	if s == nil || s.Recv() != nil || s.Variadic() || s.TypeParams().Len() != 0 ||
		s.Params().Len() != arity || len(n.Args) != arity || s.Results().Len() != 1 ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Float64]) {
		return ""
	}
	for i := 0; i < arity; i++ {
		if !types.Identical(s.Params().At(i).Type(), types.Typ[types.Float64]) {
			return ""
		}
	}
	return operation
}

func (e Emitter) emitNativeStockExpExample(n *ast.CallExpr) string {
	q := e.c.nativeStockExpExample
	if q == nil || !e.test || e.p != q.pkg || q.calls[n] == "" {
		return ""
	}
	op := q.calls[n]
	e.checkSiblingTrapOrder(n.Args, nativeStockExpExampleOrder)
	e.markFloat()
	if e.c.exactFloatMath == nil {
		e.c.exactFloatMath = make(map[string]bool)
	}
	args := e.eval(n.Args[0], types.Typ[types.Float64])
	if name := nativeStockHyperbolicName(op); name != "" {
		e.c.exactFloatMath[name] = true
		return "crate::go_native_hyperbolic::" + op + "(" + args +
			", |_g_stock_exp_argument| _g_stock_exp_startup.exp(_g_stock_exp_argument))"
	}
	if name := nativeStockErfName(op); name != "" {
		e.c.exactFloatMath[name] = true
		return "crate::go_native_erf::" + op + "(" + args +
			", |_g_stock_exp_argument| _g_stock_exp_startup.exp(_g_stock_exp_argument))"
	}
	if op == "exp" {
		e.c.exactFloatMath["Exp"] = true
		return "_g_stock_exp_startup.exp(" + args + ")"
	}
	e.c.exactFloatMath["Pow"] = true
	second := e.eval(n.Args[1], types.Typ[types.Float64])
	return "{ let _g_pow_base: f64 = " + args + "; let _g_pow_exponent: f64 = " + second +
		"; _g_stock_exp_startup.pow(_g_pow_base, _g_pow_exponent) }"
}

func (e Emitter) nativeStockExpExamplePrelude(fn *types.Func) string {
	if q := e.c.nativeStockExpExample; q != nil && q.root == fn && q.pkg == e.p {
		return "let _g_stock_exp_startup = crate::go_native_exponential::ExpStartupMode::capture_example_start();\n"
	}
	return ""
}

func (c *Compiler) emitNativeStockExpRuntime(out *strings.Builder) {
	q := c.nativeStockExpExample
	hyperbolic := c.nativeStockHyperbolicUsed()
	erf := c.exactFloatMath["Erf"] || c.exactFloatMath["Erfc"]
	if q == nil || !c.exactFloatMath["Exp"] && !c.exactFloatMath["Pow"] && !hyperbolic && !erf {
		return
	}
	for _, module := range []struct {
		name string
		text []byte
	}{
		{"go_ieee_scalar", nativeStockIEEERuntime},
		{"go_native_log", nativeStockLogRuntime},
		{"go_native_exponential", nativeStockExponentialRuntime},
	} {
		path := "src/" + module.name + ".rs"
		if c.files[path] == nil {
			c.files[path] = module.text
			out.WriteString("#[cfg(test)] mod " + module.name + ";\n")
		}
	}
	if hyperbolic {
		c.files["src/go_native_hyperbolic.rs"] = nativeStockHyperbolicRuntime
		c.files["licenses/GO-STOCK-HYPERBOLIC.txt"] = nativeStockHyperbolicNotice
		out.WriteString("#[cfg(test)] mod go_native_hyperbolic;\n")
	}
	if erf {
		c.files["src/go_native_erf.rs"] = nativeStockErfRuntime
		c.files["licenses/GO-STOCK-ERF.txt"] = nativeStockErfNotice
		out.WriteString("#[cfg(test)] mod go_native_erf;\n")
	}
}

func nativeStockHyperbolicName(operation string) string {
	switch operation {
	case "sinh":
		return "Sinh"
	case "cosh":
		return "Cosh"
	case "tanh":
		return "Tanh"
	}
	return ""
}

func (c *Compiler) nativeStockHyperbolicUsed() bool {
	for _, operation := range []string{"sinh", "cosh", "tanh"} {
		if c.exactFloatMath[nativeStockHyperbolicName(operation)] {
			return true
		}
	}
	return false
}

var nativeStockHyperbolicPins = map[string]nativeStockMathSourcePin{
	"sinh.go": {1733, "325a233cb3a9f01b214a82a47ad438795122cf88f2f9e04e9fdf6819f394acda"},
	"tanh.go": {2721, "a80f128fa85ddc9e94983b53f4a928f6811b96174e7920032e3e1a4367b96591"},
}

//go:embed runtime/go_native_hyperbolic.rs
var nativeStockHyperbolicRuntime []byte

//go:embed runtime/go_native_hyperbolic.LICENSE
var nativeStockHyperbolicNotice []byte

var nativeStockExpMathPins = map[string]nativeStockMathSourcePin{
	"exp.go": {5541, "75d415ac8eca1afc796cd621b393153ff82d342c24f5b391dfdd6a6e70303f2b"},
	"exp_asm.go": {279, "152874757ad993e65449015bcc5e7a494c8b5139e6774f89b9c6c43a15414cda"},
	"exp_amd64.go": {261, "4c01fe9e09324bf28d617f81ace0ad03f3bf1cbd72930a772d18762fbffb32a5"},
	"exp_amd64.s": {4344, "6b0b9ca5b73d27e457fa3ce283dec9fdbc8411ac3b28afe262059330c32e9980"},
	"pow.go": {3734, "848a205994a0a507046a91a02ad4a95172af2fa5f6f11847acb8cb634471b670"},
}

var nativeStockExpCPUPins = map[string]nativeStockMathSourcePin{
	"src/internal/cpu/cpu.go": {8856, "926a074453853ebcd5a16754d716a1a2fa3af30906ae32198cf06b13a8dd911b"},
	"src/internal/cpu/cpu_x86.go": {8583, "d1071bde37c203929b294beb870c7a3d6d6cb0f3ee2ae45eba3a2b15beb84a50"},
	"src/internal/cpu/cpu_x86.s": {831, "ee4dca9916b29475e600d85f71f0dfd134496d153c77d20a643b139cc6e18fed"},
	"src/runtime/proc.go": {240698, "b0ea864c1dd251cd9146644863ae9126ca57761dff05862dc80ab0799925fec6"},
}

func pinnedNativeStockExpCPUSources(root string) bool {
	return pinnedNativeStockMathFiles(root, nativeStockExpCPUPins)
}
