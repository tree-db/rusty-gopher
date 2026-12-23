package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// One source-owned stock scalar family shared by actual direct calls and
// retained function values. It neither admits a physical import nor installs
// a live provider until the full command transaction has succeeded.
type preparedNativeCommandMathScalarOwners struct {
	compiler *Compiler
	exp      *preparedNativeCommandExpSource
	ieee     *preparedNativeStockIEEE
	trig     *preparedNativeStockTrig
	round    *preparedNativeStockRounding
	unary    *preparedNativeRetainedStockUnaryMath
	binary   *preparedNativeRetainedStockBinaryMath
	mod      *preparedNativeStockModFMA
}

func (c *Compiler) prepareNativeCommandMathScalarOwners(exp *preparedNativeCommandExpSource) *preparedNativeCommandMathScalarOwners {
	if !exp.compatible(c) || !exp.origin.matches(c) || c.closedPackageInit != nil {
		return nil
	}
	q := &preparedNativeCommandMathScalarOwners{compiler: c, exp: exp}
	q.ieee = c.prepareNativeStockIEEE(exp.stock)
	q.trig = c.prepareNativeStockTrig(exp.stock)
	q.round = c.prepareNativeStockRounding(exp.stock)
	q.unary = c.prepareNativeRetainedStockUnaryMath(exp.stock)
	q.mod = c.prepareNativeStockModFMA(exp.stock)
	q.binary = prepareNativeRetainedStockBinaryMath(c, q.ieee)
	if !q.matchesSource(c, exp) || !q.canInstall(c) {
		return nil
	}
	return q
}

func (q *preparedNativeCommandMathScalarOwners) matchesSource(c *Compiler, exp *preparedNativeCommandExpSource) bool {
	if q == nil || c == nil || q.compiler != c || q.exp != exp || !exp.compatible(c) ||
		q.ieee == nil || q.trig == nil || q.round == nil || q.unary == nil || q.mod == nil || q.binary == nil {
		return false
	}
	stock := exp.stock
	return q.ieee.compiler == c && q.ieee.stock == stock && q.ieee.goRoot == exp.goRoot &&
		q.trig.compiler == c && q.trig.stock == stock && q.trig.root == exp.goRoot &&
		q.round.compiler == c && q.round.stock == stock && q.round.goRoot == exp.goRoot &&
		q.unary.compiler == c && q.unary.stock == stock && q.unary.goRoot == exp.goRoot &&
		q.mod.compiler == c && q.mod.stock == stock && q.mod.goRoot == exp.goRoot &&
		q.binary.ieee == q.ieee
}

func (q *preparedNativeCommandMathScalarOwners) canInstall(c *Compiler) bool {
	return q != nil && q.matchesSource(c, q.exp) &&
		(c.nativeStockIEEE == nil || c.nativeStockIEEE == q.ieee) &&
		(c.nativeStockTrig == nil || c.nativeStockTrig == q.trig) &&
		(c.nativeStockRound == nil || c.nativeStockRound == q.round) &&
		(c.nativeRetainedStockUnaryMath == nil || c.nativeRetainedStockUnaryMath == q.unary) &&
		(c.nativeStockModFMA == nil || c.nativeStockModFMA == q.mod)
}

// Called in the single command commit after canInstall, never in diagnosis.
func (q *preparedNativeCommandMathScalarOwners) install(c *Compiler) {
	c.nativeStockIEEE, c.nativeStockTrig, c.nativeStockRound = q.ieee, q.trig, q.round
	c.nativeRetainedStockUnaryMath, c.nativeStockModFMA = q.unary, q.mod
}

func (q *preparedNativeCommandMathScalarOwners) installed(c *Compiler) bool {
	return q != nil && q.matchesSource(c, q.exp) &&
		c.nativeStockIEEE == q.ieee && c.nativeStockTrig == q.trig &&
		c.nativeStockRound == q.round && c.nativeRetainedStockUnaryMath == q.unary &&
		c.nativeStockModFMA == q.mod
}

// The ordinary direct collectors must build their normal use/order maps
// against the exact objects already captured by the retained callbacks.
func (c *Compiler) installedNativeCommandMathScalars() *preparedNativeCommandMathScalarOwners {
	r := c.nativeCommandMathIO
	if r == nil {
		return nil
	}
	if r.prepare == nil || r.prepare.math == nil || r.mathExp == nil ||
		r.init != c.closedPackageInit || r.prepare.math.scalars == nil ||
		!r.prepare.math.scalars.installed(c) {
		fail(closedPackageInitFeature, "native command math lost its installed scalar owners")
	}
	return r.prepare.math.scalars
}

func (q *preparedNativeCommandMathScalarOwners) retainedFloat(c *Compiler, f *types.Func, n int) *ordinaryRetainedNativeFloat {
	if q == nil || !q.matchesSource(c, q.exp) || f == nil || n == 0 {
		return nil
	}
	if v := q.trig.retainedFloat(c, f, n); v != nil {
		return v
	}
	if v := q.round.retainedFloat(c, f, n); v != nil {
		return v
	}
	if v := q.unary.retainedFloat(c, f, n); v != nil {
		return v
	}
	if v := q.ieee.retainedLog(c, f, n); v != nil {
		return v
	}
	if v := q.ieee.retainedLogVariant(c, f, n); v != nil {
		return v
	}
	if v := q.ieee.retainedExp2(c, f, n); v != nil {
		return v
	}
	if v := q.binary.retainedFloat(c, f, n); v != nil {
		return v
	}
	// Mod returns the stock canonical NaN for its exceptional inputs. FMA
	// has no retained bit-profile guarantee here, regardless of arity.
	op, ok := q.mod.operation(c, f)
	if !ok || op.goName != "Mod" || n != 2 || n != op.arity {
		return nil
	}
	v := &ordinaryRetainedNativeFloat{compiler: c, fn: f, arity: n}
	v.describe = func(args []string) string {
		again, exact := q.mod.operation(c, f)
		if !exact || again != op || len(args) != n || args[0] == "" || args[1] == "" {
			return ""
		}
		return "crate::go_native_mod_fma::" + op.rustName + "(" + strings.Join(args, ", ") + ")"
	}
	v.markUsed = func(e Emitter) bool {
		if e.c != c || e.p == nil || !e.production() || c.nativeCommandMathIO == nil ||
			c.installedNativeCommandMathScalars() != q {
			return false
		}
		r := e.retainedNumeric()
		if r == nil || r.source == nil || r.source.pkg != e.p || r.native[f] != v {
			return false
		}
		markRetainedF64Use(e, f)
		q.mod.used, q.mod.production = true, true
		return true
	}
	return v
}

// Source-level direct calls only. Mode-dependent operations and other
// complete direct renderers remain in the caller's exact per-site ledger.
func (q *preparedNativeCommandMathScalarOwners) ownsDirect(p *Package, call *ast.CallExpr, fn *types.Func) bool {
	if q == nil || !q.matchesSource(q.compiler, q.exp) || p == nil || p.Info == nil ||
		call == nil || call.Ellipsis.IsValid() || fn == nil ||
		q.compiler.pkgs[p.ImportPath] != p || q.compiler.standardImportedFunc(p, call) != fn ||
		fn.Pkg() != q.exp.stock || q.exp.stock.Scope().Lookup(fn.Name()) != fn {
		return false
	}
	c, n := q.compiler, len(call.Args)
	if _, op := q.ieee.direct(c, p, call); op != "" {
		return true
	}
	if _, op := q.trig.direct(c, p, call); op != "" {
		return true
	}
	if q.round.operation(c, fn) != "" && n == 1 {
		return true
	}
	if q.unary.operation(c, fn, n) != "" || q.binary.operation(c, fn, n) != "" {
		return true
	}
	if fn.Name() == "Inf" && n == 1 && nativeStockMathExistingDirect(fn) {
		return true
	}
	op, ok := q.mod.operation(c, fn)
	return ok && op.goName == "Mod" && n == op.arity
}
