package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"slices"
	"strings"
)

type nativeStockMathBindingCensus struct {
	seen                  int
	direct, retained      int
	constants             int
	nativeDirect          int
	modefulDirect         int
	nativeRetained        int
	first                 *ast.SelectorExpr
	firstWhy              string
	missing               []string
}

// This census runs only in the existing unchanged command's failure path.
// It exposes the concrete missing operations within the one refused physical
// binding, not an allowance to evaluate it or proceed past startup. A static
// function argument has a typed shape, not a retained runtime owner.
func (c *Compiler) describeNativeStockMathRefusal(order []*Package, at checkedStartupImportRefusal,
	early *preparedNativeEarlyCPUOrigin,
) string {
	if at.path != "math" || !at.pos.IsValid() || !c.standardMathPredicates || c.pkgs["math"] != nil {
		return ""
	}
	for _, p := range order {
		for _, file := range p.Files {
			for _, im := range file.Imports {
				if im.Pos() != at.pos {
					continue
				}
				q := c.nativeStockMathBindingUses(p, file, im, early)
				if q == nil || q.first == nil {
					return ""
				}
				position := c.fs.PositionFor(q.first.Sel.Pos(), false)
				return fmt.Sprintf("; exact math binding has %d uses (%d direct, %d function arguments, %d constants), %d direct native sites, %d command-mode direct sites prepared, and %d prepared retained sites (not emitted); first missing owner at %d:%d: math.%s (%s); unresolved numerical providers: %s",
					q.seen, q.direct, q.retained, q.constants, q.nativeDirect, q.modefulDirect, q.nativeRetained, position.Line, position.Column,
					q.first.Sel.Name, q.firstWhy, strings.Join(q.missing, ", "))
			}
		}
	}
	return ""
}

func (c *Compiler) nativeStockMathBindingUses(p *Package, file *ast.File, im *ast.ImportSpec,
	early ...*preparedNativeEarlyCPUOrigin,
) *nativeStockMathBindingCensus {
	if p == nil || file == nil || im == nil || !slices.Contains(p.Files, file) || !slices.Contains(file.Imports, im) ||
		im.Name != nil && (im.Name.Name == "." || im.Name.Name == "_") {
		return nil
	}
	binding := checkedInitImport(p, im)
	if binding == nil || binding.Imported() == nil || binding.Imported().Path() != "math" {
		return nil
	}
	stock := binding.Imported()
	var exp *preparedNativeCommandExpSource
	if len(early) == 1 {
		exp = c.prepareNativeCommandExpSource(stock, early[0])
	}
	hyper := prepareNativeCommandHyperbolicSource(c, exp)
	newProvider := c.prepareNativeStockIEEE(stock)
	var retained *ordinaryRetainedStockFileSites
	var copysign *retainedCopysignSource
	trig := c.prepareNativeStockTrig(stock)
	bessel := c.prepareNativeCommandBesselSource(p, stock, trig, newProvider)
	gamma := prepareNativeCommandGammaSource(c, exp, trig)
	erf := prepareNativeCommandErfSource(c, exp)
	round := c.prepareNativeStockRounding(stock)
	unary := c.prepareNativeRetainedStockUnaryMath(stock)
	if family := c.prepareNativeCommandRetainedNumericSource(p, stock); family != nil {
		copysign = family.inspectRetainedCopysignSource(p, file, im)
		retained = family.prepareRetainedStockFileSites(c, p, file, im,
			func(fn *types.Func, arity int) *ordinaryRetainedNativeFloat {
				if provider := trig.retainedFloat(c, fn, arity); provider != nil {
					return provider
				}
				if provider := bessel.retainedFloat(c, fn, arity,
					func(*Compiler) *emittedNativeCommandBessel { return nil }); provider != nil {
					return provider
				}
				if provider := round.retainedFloat(c, fn, arity); provider != nil {
					return provider
				}
				if provider := unary.retainedFloat(c, fn, arity); provider != nil {
					return provider
				}
				if provider := newProvider.retainedLog(c, fn, arity); provider != nil {
					return provider
				}
				if provider := newProvider.retainedLogVariant(c, fn, arity); provider != nil {
					return provider
				}
				if provider := newProvider.retainedExp2(c, fn, arity); provider != nil {
					return provider
				}
				// This first-barrier census never holds an installed command token.
				// Keep the actual markers impossible to invoke from it.
				if provider := gamma.retainedFloat(c, fn, arity,
					func(*Compiler) *emittedNativeCommandGamma { return nil }); provider != nil {
					return provider
				}
				if provider := erf.retainedFloat(c, fn, arity,
					func(*Compiler) *emittedNativeCommandErf { return nil }); provider != nil {
					return provider
				}
				if provider := hyper.retainedFloat(c, fn, arity,
					func(*Compiler) *emittedNativeCommandHyperbolic { return nil }); provider != nil {
					return provider
				}
				return exp.retainedFloat(c, fn, arity,
					func(*Compiler) *emittedNativeCommandExp { return nil })
			})
	}
	e := Emitter{c: c, p: p}
	direct := map[*ast.SelectorExpr]*ast.CallExpr{}
	argument := map[*ast.SelectorExpr]bool{}
	ast.Inspect(file, func(n ast.Node) bool {
		if call, ok := n.(*ast.CallExpr); ok {
			if sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
				direct[sel] = call
			}
			sig, _ := p.Info.TypeOf(call.Fun).(*types.Signature)
			if sig == nil || sig.Variadic() || call.Ellipsis.IsValid() || sig.Params().Len() != len(call.Args) {
				return true
			}
			for i, x := range call.Args {
				sel, _ := ast.Unparen(x).(*ast.SelectorExpr)
				if sel == nil {
					continue
				}
				fn, _ := p.Info.Uses[sel.Sel].(*types.Func)
				if fn != nil && fn.Pkg() == stock && types.Identical(fn.Type(), sig.Params().At(i).Type()) {
					argument[sel] = true
				}
			}
		}
		return true
	})
	out := &nativeStockMathBindingCensus{}
	actual := map[*ast.Ident]bool{}
	missing := map[string]bool{}
	note := func(sel *ast.SelectorExpr, why string, providerMissing bool) {
		if out.first == nil {
			out.first, out.firstWhy = sel, why
		}
		if providerMissing {
			missing[sel.Sel.Name] = true
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		sel, _ := n.(*ast.SelectorExpr)
		if sel == nil {
			return true
		}
		base, _ := ast.Unparen(sel.X).(*ast.Ident)
		if base == nil || p.Info.Uses[base] != binding {
			return true
		}
		actual[base] = true
		out.seen++
		obj := p.Info.Uses[sel.Sel]
		if obj == nil || obj.Pkg() != stock || stock.Scope().Lookup(obj.Name()) != obj {
			note(sel, "not the canonical stock object", true)
			return true
		}
		if checkedStartupScalarMathConstant(p, sel, stock) {
			out.constants++
			return true
		}
		fn, _ := obj.(*types.Func)
		if fn == nil {
			note(sel, "not an admitted stock constant or callable", true)
			return true
		}
		if call := direct[sel]; call != nil {
			out.direct++
			_, newOp := newProvider.direct(c, p, call)
			if exp.prepareExactDirect(c, p, call) != nil {
				out.modefulDirect++
				return true
			}
			if newOp != "" || e.floatPredicate(call) != "" || e.stockFloat64BitCast(call) != "" ||
				nativeStockMathExistingDirect(fn) || bessel.ownsDirect(p, call, fn) {
				out.nativeDirect++
			} else if newProvider.operation(c, fn) == "copysign" {
				note(sel, "no proof for the second operand's observable sign", false)
			} else {
				note(sel, "no pinned native direct implementation", true)
			}
			return true
		}
		if argument[sel] {
			out.retained++
			if retained.owns(c, p, file, im, sel, fn) {
				out.nativeRetained++
				return true
			}
			if newProvider.operation(c, fn) == "copysign" {
				if copysign.describeStockCopysignKernel(c, newProvider, p, file, im, sel, fn, "left", "right") != "" {
					note(sel, "exact retained bit-mask kernel preview only; signed input custody is not installed", false)
				} else {
					note(sel, "no verified retained consumer with a proven sign input", false)
				}
			} else if newProvider.operation(c, fn) != "" || nativeStockMathExistingDirect(fn) {
				note(sel, "no verified retained consumer for this numerical producer", false)
			} else {
				note(sel, "no pinned native function-value implementation", true)
			}
			return true
		}
		note(sel, "outside a checked direct call or typed argument", true)
		return true
	})
	for id, use := range p.Info.Uses {
		if use == binding && !actual[id] {
			return nil
		}
	}
	if out.seen == 0 {
		return nil
	}
	for name := range missing {
		out.missing = append(out.missing, name)
	}
	slices.Sort(out.missing)
	return out
}

