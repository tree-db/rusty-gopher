package compiler

import (
	"go/ast"
	"go/types"
)

// Keep the converter on the original ordinary Any switch and BigInt
// renderer. A Float64 case returns the payload as-is; it does not prove what
// some earlier arithmetic operation produced. The other arms have their
// own canonical native body and fallback.
type preparedNativeCommandRetainedFloatConversion struct {
	compiler *Compiler
	pkg      *Package
	convert  *types.Func
	payload  *ordinaryAnyPayloadInstall
	native   *preparedNativeBigIntProgram
	decimal  *ordinaryBigIntDecimalParsePlan
}

func (c *Compiler) prepareNativeCommandRetainedFloatConversion(numbers *preparedNativeCommandNumbers,
	converter *types.Func, payload *ordinaryAnyPayloadInstall,
	ownsDirectMath func(*Package, *ast.CallExpr, *types.Func) bool,
) *preparedNativeCommandRetainedFloatConversion {
	if c == nil || c.closedPackageInit != nil || numbers == nil || numbers.compiler != c ||
		numbers.corePkg == nil || numbers.native == nil || numbers.native.program == nil ||
		payload == nil || payload.pkg != numbers.corePkg || payload.roles.bigInt == nil ||
		!c.eligibleOrdinaryAnyDataPackage(numbers.corePkg) || ownsDirectMath == nil {
		return nil
	}
	p, native := numbers.corePkg, numbers.native
	if native.program.pointerOrigin(p, payload.roles.bigInt) == nil {
		return nil
	}
	convert, big, copy := checkRetainedFloatSignConversion(p, converter)
	if convert == nil {
		return nil
	}
	sw, _ := convert.Body.List[0].(*ast.TypeSwitchStmt)
	shape := planOrdinaryAnySwitchPayloads(p.Info, sw, true, payload.roles)
	if shape == nil || !shape.collections {
		return nil
	}
	binary64 := false
	for _, arm := range shape.arms {
		if arm.clause.Body[0] == copy {
			binary64 = arm.binding != nil && arm.unbox && len(arm.patterns) == 1 &&
				arm.patterns[0] == ordinaryAnyRustType+"::Float64(_g_case_value)"
		}
	}
	if !binary64 {
		return nil
	}
	parse := c.prepareOrdinaryBigIntDecimalParse(p, nil)
	if !parse.matchesNative(c, native) {
		return nil
	}
	// These assertions follow the identical, already validated source
	// shape above, not the spelling of either original local helper.
	ifParse := big.Body.List[1].(*ast.IfStmt)
	outer, _ := ast.Unparen(ifParse.Init.(*ast.AssignStmt).Rhs[0]).(*ast.CallExpr)
	site := parse.calls[outer]
	ptr := stockBigIntPointer(site.provider)
	if site.pkg != p || ptr == nil || !types.Identical(ptr, payload.roles.bigInt) {
		return nil
	}
	inf, _ := ast.Unparen(big.Body.List[2].(*ast.ReturnStmt).Results[0]).(*ast.CallExpr)
	fn := retainedSignStockCall(p, inf, "math", "Inf", 1)
	if fn == nil || c.standardImportedFunc(p, inf) != fn || !ownsDirectMath(p, inf, fn) {
		return nil
	}
	seen := map[string]bool{}
	for n := range ast.Preorder(big.Body) {
		call, _ := n.(*ast.CallExpr)
		if call == nil || call == outer || call == inf || p.Info.Types[call.Fun].IsType() {
			continue
		}
		sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		selection := p.Info.Selections[sel]
		if selection == nil {
			return nil
		}
		method, _ := selection.Obj().(*types.Func)
		if method == nil || method.Pkg() != site.provider || seen[method.Name()] ||
			native.program.calls[call] != (nativeBigIntCallProof{pkg: p, provider: site.provider, target: method}) {
			return nil
		}
		switch method.Name() {
		case "IsInt64", "Int64", "String", "Sign":
			seen[method.Name()] = true
		default:
			return nil
		}
	}
	if len(seen) != 4 {
		return nil
	}
	return &preparedNativeCommandRetainedFloatConversion{
		compiler: c, pkg: p, convert: converter, payload: payload, native: native, decimal: parse,
	}
}

func (q *preparedNativeCommandRetainedFloatConversion) ownsConvert(p *Package, fn *types.Func) bool {
	return q != nil && p != nil && fn != nil && q.pkg == p && q.convert == fn &&
		q.compiler.pkgs[p.ImportPath] == p && q.payload.pkg == p
}

// Complete the same all-use strconv pass. Giving the exact converter one
// parse authority does not admit any peer import or other selector from the
// converter's own physical file.
func (c *Compiler) prepareNativeStartupStrconvWithRetainedFloat(order []*Package,
	conv *preparedNativeCommandRetainedFloatConversion, atoi *preparedNativeObservedAtoi,
) (*preparedNativeStartupStrconv, *nativeStartupStrconvHold) {
	if c == nil || conv == nil || conv.compiler != c || !conv.decimal.matchesNative(c, conv.native) {
		return nil, &nativeStartupStrconvHold{detail: "strconv needs the same prepared native retained float converter"}
	}
	q, hold := c.prepareNativeStartupStrconvWithObserved(order, conv.native, conv.decimal.sites(), atoi)
	if hold != nil {
		return nil, hold
	}
	q.retainedFloat = conv
	return q, nil
}

func (q *preparedNativeStartupStrconv) matchesRetainedFloat(c *Compiler, init *closedPackageInitPlan,
	retained *ordinaryRetainedOptionGraph,
) bool {
	if q == nil || q.retainedFloat == nil {
		return true
	}
	r := q.retainedFloat
	if q.compiler != c || r.compiler != c || c.closedPackageInit != nil || init == nil || init.stockTestOnly ||
		retained == nil || retained.pkg != r.pkg || retained.numeric == nil || retained.numeric.source == nil ||
		!r.ownsConvert(retained.numeric.source.pkg, retained.numeric.source.convert) ||
		!r.decimal.matchesNative(c, r.native) || !q.matchesPending(r.native, r.decimal.sites()) {
		return false
	}
	found := 0
	for _, unit := range init.units {
		if unit.pkg == r.pkg {
			found++
		}
	}
	return found == 1
}
