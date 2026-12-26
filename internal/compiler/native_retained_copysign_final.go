package compiler

import (
	"go/ast"
	"go/types"
)

// Final command ownership for the original retained signed-bit operation.
// The kernel is exact for its two input payloads; this owner does not
// classify the output of unrelated floating-point computations.
type preparedNativeRetainedCopysign struct {
	compiler *Compiler
	family   *ordinaryRetainedNumeric
	source   *retainedCopysignSource
	provider *preparedNativeStockIEEE
	wire     *nativeVMFloat64Wire
	values   *nativeVMValueRender
	value    *ordinaryRetainedNativeFloat
}

type preparedNativeRetainedCopysignCommit struct {
	prepared *preparedNativeRetainedCopysign
	init     *closedPackageInitPlan
	options  *ordinaryRetainedOptionGraph
	packet   *ordinaryVMCallEmission
	scratch  *ordinaryAnyScratchPlan
}

type emittedNativeRetainedCopysign struct {
	*preparedNativeRetainedCopysignCommit
}

func prepareNativeRetainedCopysign(c *Compiler, family *ordinaryRetainedNumeric, source *retainedCopysignSource,
	provider *preparedNativeStockIEEE, wire *nativeVMFloat64Wire, values *nativeVMValueRender,
	current func(*Compiler) *emittedNativeRetainedCopysign,
) *preparedNativeRetainedCopysign {
	if c == nil || family == nil || source == nil || source.pkg == nil || source.pkg.Type == nil ||
		source.wrapper == nil || source.wrapper.arity != 2 || family.pkg != source.pkg ||
		family.wrappers[source.wrapper.fn] != source.wrapper ||
		!family.observesStockValue(source.pkg, source.selector, source.stock) ||
		wire == nil || wire.pkg != source.pkg || wire.packet == nil || wire.scratch == nil ||
		values == nil || values.family == nil || values.family.wire != wire || current == nil ||
		!values.ownsStackAndSlots(source.pkg, wire.values, wire.push, wire.pop, wire.slotGet, wire.slotPut, wire.dup) {
		return nil
	}
	target := source.describeStockCopysignKernel(c, provider, source.pkg, source.file, source.spec,
		source.selector, source.stock, "left", "right")
	if target != "crate::go_ieee_scalar::copysign(left, right)" {
		return nil
	}
	q := &preparedNativeRetainedCopysign{compiler: c, family: family, source: source, provider: provider, wire: wire, values: values}
	q.value = &ordinaryRetainedNativeFloat{
		compiler: c,
		fn:       source.stock,
		arity:    2,
		describe: func(args []string) string {
			if len(args) != 2 {
				return ""
			}
			return source.describeStockCopysignKernel(c, provider, source.pkg, source.file, source.spec,
				source.selector, source.stock, args[0], args[1])
		},
		markUsed: func(e Emitter) bool {
			if e.c != c || e.p != source.pkg || !e.production() {
				return false
			}
			got := current(c)
			return got != nil && got.preparedNativeRetainedCopysignCommit != nil && got.prepared == q && got.installed(c) &&
				provider.renderProvedFunction(e, source.stock, "copysign") == "crate::go_ieee_scalar::copysign"
		},
	}
	return q
}

func (q *preparedNativeRetainedCopysign) retainedFloat(c *Compiler, f *types.Func, arity int) *ordinaryRetainedNativeFloat {
	if q == nil || q.compiler != c || q.source == nil || q.source.stock != f || arity != 2 {
		return nil
	}
	return q.value
}

// Prepare the production transaction without installing any runtime or
// callback. All package, function and ABI identities come from the actual
// selected command. The final candidate cannot substitute a different
// provider or a stack receipt from a peer package.
func (q *preparedNativeRetainedCopysign) beforeInit(c *Compiler, init *closedPackageInitPlan,
	options *ordinaryRetainedOptionGraph, packet *ordinaryVMCallEmission, scratch *ordinaryAnyScratchPlan,
) *preparedNativeRetainedCopysignCommit {
	if q == nil || c == nil || q.compiler != c || c.closedPackageInit != nil ||
		init == nil || init.stockTestOnly || options == nil || options.pkg != q.source.pkg ||
		options.numeric == nil || options.numeric.source != q.family || options.numeric.native[q.source.stock] != q.value ||
		packet == nil || packet.proof != q.wire.packet || scratch == nil || scratch != q.wire.scratch ||
		q.values.family.wire != q.wire {
		return nil
	}
	found := false
	for _, u := range init.units {
		if u.pkg == q.source.pkg {
			if found {
				return nil
			}
			found = true
		}
	}
	if !found {
		return nil
	}
	return &preparedNativeRetainedCopysignCommit{prepared: q, init: init, options: options, packet: packet, scratch: scratch}
}

// Only the complete caller can make this descriptor runnable. The emitted
// wrapper uses the actual raw f64 rhs; neither this check nor the bit mask
// supplies a different value or grants unrelated numerical producers.
func (r *preparedNativeRetainedCopysignCommit) afterInit(c *Compiler) *emittedNativeRetainedCopysign {
	if !r.installed(c) {
		return nil
	}
	q := r.prepared
	if !q.wire.matchesInstalled(c, q.source.pkg, r.packet, r.scratch, q.values.ownsStackAndSlots) {
		return nil
	}
	return &emittedNativeRetainedCopysign{r}
}

func (r *preparedNativeRetainedCopysignCommit) installed(c *Compiler) bool {
	if r == nil || c == nil || r.prepared == nil || r.init == nil || r.options == nil || r.packet == nil || r.scratch == nil {
		return false
	}
	q := r.prepared
	p := q.source.pkg
	return c == q.compiler && c.closedPackageInit == r.init && !r.init.stockTestOnly &&
		c.nativeStockIEEE == q.provider && q.provider.operation(c, q.source.stock) == "copysign" &&
		c.ordinaryRetainedOptions[p.Type] == r.options && r.options.numeric != nil &&
		r.options.numeric.source == q.family && r.options.numeric.native[q.source.stock] == q.value &&
		c.ordinaryVMCalls[p.Type] == r.packet && c.ordinaryAnyScratch[p.Type] == r.scratch
}

// Join this exact retained owner to the real loaded command's other
// numerical providers. Return no math admission if any retained item,
// converter, error, direct site or eagerly observed field is still absent.
type preparedNativeCommandNumericMath struct {
	numeric  *ordinaryRetainedNumericReady
	imports  *preparedNativeCommandMathImports
	copysign *preparedNativeRetainedCopysign
}

func (c *Compiler) prepareNativeCommandNumericMath(order []*Package, core *Package,
	exp *preparedNativeCommandExpSource, scalars *preparedNativeCommandMathScalarOwners,
	wire *nativeVMFloat64Wire, values *nativeVMValueRender,
	ownsConvert func(*Package, *types.Func) bool,
	ownsError func(*Package, *ast.ReturnStmt) bool,
) *preparedNativeCommandNumericMath {
	if c == nil || !exp.compatible(c) || !exp.origin.matches(c) || core == nil ||
		!scalars.matchesSource(c, exp) || !scalars.canInstall(c) ||
		ownsConvert == nil || ownsError == nil {
		return nil
	}
	supplemental := c.prepareNativeCommandMathSupplemental(core, order, scalars)
	if supplemental == nil {
		return nil
	}
	family := c.prepareNativeCommandRetainedNumericSource(core, exp.stock)
	if family == nil {
		return nil
	}
	var source *retainedCopysignSource
	for _, file := range core.Files {
		for _, spec := range file.Imports {
			if s := family.inspectRetainedCopysignSource(core, file, spec); s != nil {
				if source != nil {
					return nil
				}
				source = s
			}
		}
	}
	copy := prepareNativeRetainedCopysign(c, family, source, scalars.ieee, wire, values,
		func(c *Compiler) *emittedNativeRetainedCopysign { return c.nativeRetainedCopysign })
	if copy == nil {
		return nil
	}
	numeric := family.withVerifiedNumericalProviders(func(f *types.Func, n int) *ordinaryRetainedNativeFloat {
		if f == source.stock {
			return copy.retainedFloat(c, f, n)
		}
		if f != nil && f.Pkg() == exp.stock && (f.Name() == "FMA" || f.Name() == "Dim") {
			return nil // retained raw-result provider not yet qualified
		}
		if v := scalars.retainedFloat(c, f, n); v != nil {
			return v
		}
		return supplemental.retainedFloat(c, f, n)
	}, ownsConvert, ownsError)
	if numeric == nil {
		return nil
	}
	eager := c.prepareNativeCommandMathEager(exp)
	imports := c.prepareNativeCommandMathImports(order, eager, numeric,
		func(p *Package, call *ast.CallExpr, fn *types.Func) bool {
			if fn != nil && fn.Pkg() == exp.stock && (fn.Name() == "FMA" || fn.Name() == "Dim") {
				return false
			}
			return scalars.ownsDirect(p, call, fn) || scalars.ownsDirectPredicate(p, call, fn) ||
				supplemental.ownsDirect(p, call, fn)
		})
	if imports == nil {
		return nil
	}
	imports.scalars, imports.supplemental, imports.copysign = scalars, supplemental, copy
	return &preparedNativeCommandNumericMath{numeric: numeric, imports: imports, copysign: copy}
}
