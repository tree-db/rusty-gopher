package compiler

import (
	_ "embed"
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

// A physical stock-owner receipt can be inspected before the complete
// startup graph is available. It has no emitter, startup or native state.
type preparedNativeCommandExpSource struct {
	compiler *Compiler
	stock    *types.Package
	origin   *preparedNativeEarlyCPUOrigin
	goRoot   string
}

func (c *Compiler) prepareNativeCommandExpSource(stock *types.Package,
	origin *preparedNativeEarlyCPUOrigin) *preparedNativeCommandExpSource {
	if c == nil || stock == nil || stock.Path() != "math" || c.pkgs["math"] != nil ||
		!c.standardMathPredicates || c.heapProfileName != heapMode || !origin.matches(c) ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockIEEESourcePins) ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockLogSourcePins) ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockExpMathPins) ||
		!pinnedNativeStockExpCPUSources(c.heapGoRoot) {
		return nil
	}
	return &preparedNativeCommandExpSource{compiler: c, stock: stock, origin: origin, goRoot: c.heapGoRoot}
}

func (q *preparedNativeCommandExpSource) compatible(c *Compiler) bool {
	return q != nil && c != nil && q.compiler == c && q.stock != nil && q.origin != nil &&
		q.origin.compiler == c && q.origin.goRoot == q.goRoot &&
		q.goRoot != "" && q.goRoot == c.heapGoRoot && c.heapProfileName == heapMode &&
		c.standardMathPredicates && c.pkgs["math"] == nil
}

func (q *preparedNativeCommandExpSource) operation(c *Compiler, fn *types.Func) (nativeCommandExpOperation, bool) {
	if !q.compatible(c) || !q.origin.matches(c) {
		return nativeCommandExpOperation{}, false
	}
	return nativeCommandExpFunction(q.stock, fn)
}

type preparedNativeCommandExp struct {
	compiler *Compiler
	stock    *types.Package
	early    *preparedNativeEarlyCPUSnapshot
	source   *preparedNativeCommandExpSource
	goRoot   string
}

func (q *preparedNativeCommandExpSource) finish(c *Compiler, early *preparedNativeEarlyCPUSnapshot) *preparedNativeCommandExp {
	if !q.compatible(c) || !q.origin.matches(c) ||
		early == nil || early.compiler != c || early.origin != q.origin ||
		early.process == nil || early.process.argv != q.origin.argv || early.process.io == nil ||
		early.goRoot != q.goRoot || early.entry != q.origin.entry ||
		!slices.Equal(early.order, q.origin.order) ||
		!nativeEarlyCPUStartupOrder(c, early.init, early.entry, early.order) {
		return nil
	}
	return &preparedNativeCommandExp{compiler: c, stock: q.stock, early: early, source: q, goRoot: q.goRoot}
}

func (c *Compiler) prepareNativeCommandExp(stock *types.Package, early *preparedNativeEarlyCPUSnapshot) *preparedNativeCommandExp {
	if early == nil {
		return nil
	}
	return c.prepareNativeCommandExpSource(stock, early.origin).finish(c, early)
}

type nativeCommandExpOperation struct {
	name  string
	arity int
}

func (q *preparedNativeCommandExp) operation(c *Compiler, fn *types.Func) (nativeCommandExpOperation, bool) {
	if q == nil || c == nil || c != q.compiler || q.early == nil ||
		!q.source.compatible(c) || q.source.stock != q.stock || q.source.origin != q.early.origin ||
		q.source.goRoot != q.goRoot {
		return nativeCommandExpOperation{}, false
	}
	return nativeCommandExpFunction(q.stock, fn)
}

func nativeCommandExpFunction(stock *types.Package, fn *types.Func) (nativeCommandExpOperation, bool) {
	if stock == nil || stock.Path() != "math" || fn == nil || fn.Pkg() != stock ||
		stock.Scope().Lookup(fn.Name()) != fn {
		return nativeCommandExpOperation{}, false
	}
	var op nativeCommandExpOperation
	switch fn.Name() {
	case "Exp":
		op = nativeCommandExpOperation{"command_exp", 1}
	case "Pow":
		op = nativeCommandExpOperation{"command_pow", 2}
	default:
		return nativeCommandExpOperation{}, false
	}
	s, _ := fn.Type().(*types.Signature)
	if s == nil || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Params().Len() != op.arity || s.Results().Len() != 1 ||
		!types.Identical(s.Results().At(0).Type(), types.Typ[types.Float64]) {
		return nativeCommandExpOperation{}, false
	}
	for i := 0; i < op.arity; i++ {
		if !types.Identical(s.Params().At(i).Type(), types.Typ[types.Float64]) {
			return nativeCommandExpOperation{}, false
		}
	}
	return op, true
}

//go:embed runtime/go_native_exponential_command.rs
var nativeStockExponentialCommandRuntime []byte

type nativeCommandExpRuntimeLeaf struct {
	path, declaration string
	source            []byte
}

// This is a final code-emission token, not part of startup admission. F may
// request it only after its exact process and closed package initialization
// plans have been installed, and must emit the returned first-slot capture
// and install together before any native math item may become runnable.
type emittedNativeCommandExp struct {
	plan    *preparedNativeCommandExp
	startup string
	leaves  []nativeCommandExpRuntimeLeaf
}

func (q *preparedNativeCommandExp) startupRust(c *Compiler) (*emittedNativeCommandExp, bool) {
	if q == nil || c == nil || c != q.compiler || q.stock == nil || q.early == nil ||
		q.goRoot == "" || q.goRoot != c.heapGoRoot || c.heapProfileName != heapMode ||
		!c.standardMathPredicates || c.pkgs["math"] != nil || q.early.init != c.closedPackageInit || !q.source.compatible(c) ||
		q.source.origin != q.early.origin || q.source.stock != q.stock {
		return nil, false
	}
	first, ready := q.early.startupRust(c)
	if !ready {
		return nil, false
	}
	startup := first.capture +
		"if let Err(_rg_exp_profile_error) = crate::go_native_exponential_command::install_command_exp_startup(" +
		first.rawBytes + ") { eprintln!(\"unsupported native stock Exp/Pow startup profile: {:?}\", _rg_exp_profile_error); std::process::exit(2); }\n"
	leaves := []nativeCommandExpRuntimeLeaf{
		{first.module, first.declaration, first.source},
		{"src/go_ieee_scalar.rs", "mod go_ieee_scalar;\n", nativeStockIEEERuntime},
		{"src/go_native_log.rs", "mod go_native_log;\n", nativeStockLogRuntime},
		{"src/go_native_exponential.rs", "mod go_native_exponential;\n", nativeStockExponentialRuntime},
		{"src/go_native_exponential_command.rs", "mod go_native_exponential_command;\n", nativeStockExponentialCommandRuntime},
	}
	return &emittedNativeCommandExp{plan: q, startup: startup, leaves: leaves}, true
}

func (q *emittedNativeCommandExp) retainedRust(e Emitter, fn *types.Func) string {
	if q == nil || q.plan == nil || e.p == nil || !e.production() ||
		q.plan.compiler != e.c || q.plan.early.init != e.c.closedPackageInit ||
		!slices.Contains(q.plan.early.order, e.p) || e.c.pkgs[e.p.ImportPath] != e.p {
		return ""
	}
	op, ok := q.plan.operation(e.c, fn)
	if !ok {
		return ""
	}
	e.markFloat()
	if e.c.exactFloatMath == nil {
		e.c.exactFloatMath = make(map[string]bool)
	}
	e.c.exactFloatMath[fn.Name()] = true
	return "crate::go_native_exponential_command::" + op.name
}

func (q *emittedNativeCommandExp) directRust(e Emitter, call *ast.CallExpr) string {
	if q == nil || q.plan == nil || e.p == nil || call == nil || call.Ellipsis.IsValid() {
		return ""
	}
	fn := e.c.standardImportedFunc(e.p, call)
	op, ok := q.plan.operation(e.c, fn)
	if !ok || len(call.Args) != op.arity {
		return ""
	}
	render := q.retainedRust(e, fn)
	if render == "" {
		return ""
	}
	e.checkSiblingTrapOrder(call.Args, "native command Exp/Pow operands mix calls with potentially trapping operands")
	var source strings.Builder
	source.WriteString("{ let _rg_exp_first: f64 = " + e.eval(call.Args[0], types.Typ[types.Float64]) + "; ")
	if op.arity == 2 {
		source.WriteString("let _rg_exp_second: f64 = " + e.eval(call.Args[1], types.Typ[types.Float64]) + "; ")
	}
	source.WriteString(render + "(_rg_exp_first")
	if op.arity == 2 {
		source.WriteString(", _rg_exp_second")
	}
	source.WriteString(") }")
	return source.String()
}
