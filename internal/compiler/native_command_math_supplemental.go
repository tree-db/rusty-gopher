package compiler

import (
	"go/ast"
	"go/types"
	"slices"
)

// Complete mode-dependent and tuple-wrapper stock sources, sharing the
// very same scalar and CPU-origin objects. No package name or callback
// spelling chooses a different native implementation.
type preparedNativeCommandMathSupplemental struct {
	scalars *preparedNativeCommandMathScalarOwners
	core    *Package
	gamma   *preparedNativeCommandGammaSource
	hyper   *preparedNativeCommandHyperbolic
	erf     *preparedNativeCommandErf
	bessel  *preparedNativeCommandBesselSource
	lgamma  *preparedNativeCommandLgammaSource
	direct  map[*ast.CallExpr]*nativeCommandExpDirectSite
}

type emittedNativeCommandMathSupplemental struct {
	source   *preparedNativeCommandMathSupplemental
	io       *preparedNativeCommandIOCommit
	exp      *emittedNativeCommandExp
	gamma    *emittedNativeCommandGamma
	hyper    *emittedNativeCommandHyperbolic
	erf      *emittedNativeCommandErf
	bessel   *emittedNativeCommandBessel
	lgamma   *emittedNativeCommandLgamma
	rendered map[*ast.CallExpr]bool
}

func (c *Compiler) prepareNativeCommandMathSupplemental(core *Package, order []*Package,
	scalars *preparedNativeCommandMathScalarOwners,
) *preparedNativeCommandMathSupplemental {
	if c == nil || core == nil || core.Info == nil || c.pkgs[core.ImportPath] != core ||
		c.closedPackageInit != nil || scalars == nil || !scalars.canInstall(c) ||
		!slices.Equal(order, scalars.exp.origin.order) || !slices.Contains(order, core) {
		return nil
	}
	exp := scalars.exp
	q := &preparedNativeCommandMathSupplemental{scalars: scalars, core: core,
		gamma: prepareNativeCommandGammaSource(c, exp, scalars.trig),
		hyper: prepareNativeCommandHyperbolicSource(c, exp),
		erf: prepareNativeCommandErfSource(c, exp),
		bessel: c.prepareNativeCommandBesselSource(core, exp.stock, scalars.trig, scalars.ieee),
		lgamma: c.prepareNativeCommandLgammaSource(core, exp.stock, scalars.trig, scalars.ieee),
		direct: make(map[*ast.CallExpr]*nativeCommandExpDirectSite),
	}
	for _, p := range order {
		if p == nil || p.Info == nil {
			return nil
		}
		for _, f := range p.Files {
			for n := range ast.Preorder(f) {
				call, _ := n.(*ast.CallExpr)
				if call == nil {
					continue
				}
				if site := exp.prepareExactDirect(c, p, call); site != nil {
					q.direct[call] = site
				}
			}
		}
	}
	if !q.matches(c, core, scalars) {
		return nil
	}
	return q
}

func (q *preparedNativeCommandMathSupplemental) matches(c *Compiler, core *Package,
	scalars *preparedNativeCommandMathScalarOwners,
) bool {
	if q == nil || c == nil || core == nil || q.core != core || q.scalars != scalars || scalars == nil ||
		!scalars.matchesSource(c, scalars.exp) || c.pkgs[core.ImportPath] != core ||
		q.gamma == nil || q.hyper == nil || q.erf == nil || q.bessel == nil || q.direct == nil {
		return false
	}
	exp := scalars.exp
	return q.gamma.compiler == c && q.gamma.expSource == exp && q.gamma.trig == scalars.trig &&
		q.hyper.compiler == c && q.hyper.expSource == exp && q.erf.compiler == c && q.erf.expSource == exp &&
		q.bessel.compiler == c && q.bessel.pkg == core && q.bessel.stock == exp.stock &&
		q.bessel.math != nil && q.bessel.math.trig == scalars.trig && q.bessel.math.log == scalars.ieee &&
		(q.lgamma == nil || q.lgamma.compiler == c && q.lgamma.pkg == core && q.lgamma.stock == exp.stock &&
			q.lgamma.math != nil && q.lgamma.math.trig == scalars.trig && q.lgamma.math.scalars == scalars.ieee)
}

func (q *preparedNativeCommandMathSupplemental) current(c *Compiler) *emittedNativeCommandMathSupplemental {
	if q == nil || c == nil || c.nativeCommandMathIO == nil {
		return nil
	}
	r := c.nativeCommandMathIO
	v := r.mathSupplemental
	if v == nil || v.source != q || v.io != r || v.exp != c.nativeCommandExp ||
		r.init != c.closedPackageInit || !q.scalars.installed(c) {
		return nil
	}
	return v
}

func (q *preparedNativeCommandMathSupplemental) retainedFloat(c *Compiler, f *types.Func, n int) *ordinaryRetainedNativeFloat {
	if q == nil || !q.matches(c, q.core, q.scalars) {
		return nil
	}
	if v := q.scalars.exp.retainedFloat(c, f, n, func(c *Compiler) *emittedNativeCommandExp {
		if got := q.current(c); got != nil {
			return got.exp
		}
		return nil
	}); v != nil {
		return v
	}
	if v := q.gamma.retainedFloat(c, f, n, func(c *Compiler) *emittedNativeCommandGamma {
		if got := q.current(c); got != nil {
			return got.gamma
		}
		return nil
	}); v != nil {
		return v
	}
	if v := q.hyper.retainedFloat(c, f, n, func(c *Compiler) *emittedNativeCommandHyperbolic {
		if got := q.current(c); got != nil {
			return got.hyper
		}
		return nil
	}); v != nil {
		return v
	}
	if v := q.erf.retainedFloat(c, f, n, func(c *Compiler) *emittedNativeCommandErf {
		if got := q.current(c); got != nil {
			return got.erf
		}
		return nil
	}); v != nil {
		return v
	}
	return q.bessel.retainedFloat(c, f, n, func(c *Compiler) *emittedNativeCommandBessel {
		if got := q.current(c); got != nil {
			return got.bessel
		}
		return nil
	})
}

func (q *preparedNativeCommandMathSupplemental) ownsDirect(p *Package, call *ast.CallExpr, fn *types.Func) bool {
	if q == nil || q.scalars == nil || !q.matches(q.scalars.compiler, q.core, q.scalars) ||
		p == nil || call == nil || fn == nil {
		return false
	}
	c := q.scalars.compiler
	if c.pkgs[p.ImportPath] != p || c.standardImportedFunc(p, call) != fn ||
		fn.Pkg() != q.scalars.exp.stock || fn.Pkg().Scope().Lookup(fn.Name()) != fn {
		return false
	}
	if row := q.direct[call]; row != nil && row.source == q.scalars.exp && row.pkg == p &&
		row.fn == fn && slices.Equal(row.args, call.Args) && nativeCommandExpOperands(p, call, row.op) {
		return true
	}
	return q.bessel.ownsDirect(p, call, fn) || q.lgamma.owns(p, call, fn)
}

// The existing typed scalar predicate and bitcast classifiers are pure.
// The normal emitters still run their ordinary bit-observation/order checks.
func (q *preparedNativeCommandMathScalarOwners) ownsDirectPredicate(p *Package, call *ast.CallExpr, fn *types.Func) bool {
	if q == nil || !q.matchesSource(q.compiler, q.exp) || p == nil || p.Info == nil ||
		call == nil || fn == nil || q.compiler.pkgs[p.ImportPath] != p ||
		q.compiler.standardImportedFunc(p, call) != fn ||
		fn.Pkg() != q.exp.stock || q.exp.stock.Scope().Lookup(fn.Name()) != fn {
		return false
	}
	e := Emitter{c: q.compiler, p: p}
	return e.floatPredicate(call) != "" || e.stockFloat64BitCast(call) != ""
}

func (q *preparedNativeCommandMathSupplemental) afterStartup(c *Compiler, r *preparedNativeCommandIOCommit,
	exp *emittedNativeCommandExp,
) *emittedNativeCommandMathSupplemental {
	if q == nil || c == nil || r == nil || r.prepare == nil || r.prepare.math == nil ||
		r.prepare.math.supplemental != q || r.prepare.math.scalars != q.scalars ||
		r.retained == nil || r.retained.pkg != q.core || r.init != c.closedPackageInit ||
		r.init == nil || r.init.stockTestOnly || !q.matches(c, q.core, q.scalars) ||
		!q.scalars.installed(c) || c.nativeCommandMathIO != r || exp == nil || exp.plan != r.mathExp {
		return nil
	}
	v := &emittedNativeCommandMathSupplemental{source: q, io: r, exp: exp,
		gamma: q.gamma.afterExpStartup(c, exp),
		hyper: q.hyper.afterExpStartup(c, exp),
		erf: q.erf.afterExpStartup(c, exp),
		bessel: q.bessel.afterInit(c, r.init),
		rendered: make(map[*ast.CallExpr]bool),
	}
	if q.lgamma != nil {
		v.lgamma = q.lgamma.afterInit(c, r.init)
		if v.lgamma == nil {
			return nil
		}
	}
	if v.gamma == nil || v.hyper == nil || v.erf == nil || v.bessel == nil {
		return nil
	}
	return v
}

// The exact physical direct call is selected before the ordinary emitter;
// no broad Exp function-name dispatch bypasses its checked operands.
func (r *preparedNativeCommandIOCommit) renderMathDirect(e Emitter, call *ast.CallExpr) string {
	if r == nil || r.prepare == nil || r.prepare.math == nil {
		return ""
	}
	q := r.prepare.math.supplemental
	v := q.current(e.c)
	if v == nil || v.io != r {
		fail(closedPackageInitFeature, "native math direct sites lost the final emission owner")
	}
	var text string
	if at := q.direct[call]; at != nil {
		text = v.exp.renderExactPreparedDirect(e, at)
	} else if at := q.bessel.direct[call]; at.owner != nil {
		text = v.bessel.direct(e, call)
	} else if q.lgamma != nil && q.lgamma.sites[call] != nil {
		text = v.lgamma.render(e, call)
	} else {
		return ""
	}
	if text == "" {
		fail(closedPackageInitFeature, "native math lost a selected physical direct site")
	}
	v.rendered[call] = true
	return text
}

// Called only after the base Exp, IEEE, and trig modules have been emitted
// under their actual production flags. Every selected source row must have
// really called its marker during ordinary code generation.
func (v *emittedNativeCommandMathSupplemental) leaves(c *Compiler) ([]nativeCommandExpRuntimeLeaf, map[string][]byte, bool) {
	if v == nil || v.source == nil || v.source.current(c) != v ||
		v.io.retained == nil || v.io.retained.numeric == nil {
		return nil, nil, false
	}
	q := v.source
	for call := range q.direct {
		if !v.rendered[call] {
			return nil, nil, false
		}
	}
	for call := range q.bessel.direct {
		if !v.rendered[call] {
			return nil, nil, false
		}
	}
	if q.lgamma != nil {
		for call := range q.lgamma.sites { if !v.rendered[call] { return nil, nil, false } }
	}
	// The immutable retained callback roster is the owner of all selected
	// numerical function values, not a prediction from the app's query.
	for f := range v.io.retained.numeric.native {
		if q.gamma.compatible(c, f) && !v.gamma.used ||
			q.hyper.operation(c, f) != "" && !v.hyper.used ||
			q.erf.operation(c, f) != "" && !v.erf.used ||
			q.bessel.op(f) != "" && !v.bessel.used {
			return nil, nil, false
		}
	}
	var rows []nativeCommandExpRuntimeLeaf
	notices := make(map[string][]byte)
	if v.gamma.used {
		r, ok := v.gamma.runtimeLeaf()
		if !ok {
			return nil, nil, false
		}
		rows = append(rows, r)
	}
	if v.hyper.used {
		r, notice, ok := v.hyper.runtimeLeaf()
		if !ok {
			return nil, nil, false
		}
		rows = append(rows, r)
		notices["licenses/GO-STOCK-HYPERBOLIC.txt"] = notice
	}
	if v.erf.used {
		r, notice, ok := v.erf.runtimeLeaf()
		if !ok {
			return nil, nil, false
		}
		rows = append(rows, r)
		notices["licenses/GO-STOCK-ERF.txt"] = notice
	}
	if v.bessel.used {
		r, ok := v.bessel.runtimeLeaves()
		if !ok {
			return nil, nil, false
		}
		rows = append(rows, r...)
	}
	if v.lgamma != nil {
		body, ok := v.lgamma.runtime()
		if !ok {
			return nil, nil, false
		}
		rows = append(rows, nativeCommandExpRuntimeLeaf{"src/go_native_lgamma.rs", "mod go_native_lgamma;\n", body})
	}
	return rows, notices, true
}
