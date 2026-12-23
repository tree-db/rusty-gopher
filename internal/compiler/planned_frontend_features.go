package compiler

// plannedFrontendCheck names validation work, not support for a Go
// operation. Selecting a row cannot enable an emitter or a new ABI.
type plannedFrontendCheck uint8

const (
	plannedBuiltinFallback plannedFrontendCheck = 1 << iota
	plannedNativeOrder
	plannedByteCapacity
)

type plannedFrontendFeature struct {
	label         string
	capacityLabel string // Optional diagnostic distinct from the builtin label.
	checks        plannedFrontendCheck
	capacityRank  uint8 // Lower ranks win among byte-capacity fallback rows.
	// Callers pass the package for local builtin dispatch. Graph-wide
	// checks pass nil. Predicates for checks that run before emission must
	// consult typed plans, not flags set by encountering a Rust path.
	active                   func(*Compiler, plannedFrontendCheck, *Package) bool
	allowLocalByteLengthOnly bool
}

// Rows are in diagnostic precedence order for builtin fallback. Byte
// capacity uses its own ranks because its existing precedence differs.
// Callers keep their existing legacy checks ahead of this table until
// those features migrate together with their compatibility controls.
var plannedFrontendFeatures = [...]plannedFrontendFeature{
	{
		label:        privatePackageStringFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 1,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return len(c.privatePackageStrings) != 0
		},
		allowLocalByteLengthOnly: true,
	},
	{
		label: "concrete integer slice DeepEqual",
		// Its emission-time capacity check retains its earlier legacy
		// precedence. These two guards use the collected typed plan.
		checks: plannedBuiltinFallback | plannedNativeOrder,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return c.concreteIntDeepEqual != nil
		},
	},
	{
		label:         "ordinary closed any",
		capacityLabel: "ordinary closed any nil comparisons",
		checks:        plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		active: func(c *Compiler, check plannedFrontendCheck, _ *Package) bool {
			switch check {
			case plannedBuiltinFallback:
				return !c.recursiveScalarAny && len(c.ordinaryAnyPackages) != 0
			case plannedNativeOrder:
				return len(c.ordinaryAnyPackages) != 0
			case plannedByteCapacity:
				return c.usesOrdinaryAnyNilComparison
			}
			return false
		},
	},
	{
		label:        parallelIntSliceRowFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 2,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return len(c.parallelIntSliceRows) != 0
		},
	},
	{
		label:        localIntMatrixTestTableFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 3,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return len(c.localIntMatrixTestRows) != 0
		},
	},
	{
		label: slicesDeleteFuncFeature,
		checks: plannedBuiltinFallback | plannedNativeOrder,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return len(c.slicesDeleteFuncCalls) != 0
		},
	},
	{
		label:        localIntMatrixTestEqualFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 4,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return len(c.localIntMatrixTestEqual) != 0
		},
	},
	{
		label:        namedTextElementSnapshotFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 5,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return len(c.namedTextElementSnapshots) != 0
		},
	},
	{
		label:        stringSliceSprintfFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 7,
		active: func(c *Compiler, check plannedFrontendCheck, _ *Package) bool {
			if check == plannedByteCapacity {
				return c.usesStringSliceSprintf
			}
			return len(c.stringSliceSprintfCalls) != 0
		},
	},
	{
		label:  orderedSliceCompareFeature,
		checks: plannedBuiltinFallback | plannedNativeOrder,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return c.orderedSliceCompareOrder
		},
	},
	{
		label:        orderedIntSliceIndexFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 10,
		active: func(c *Compiler, check plannedFrontendCheck, _ *Package) bool {
			if check == plannedByteCapacity {
				return c.usesOrderedIntSliceIndex
			}
			return len(c.orderedIntSliceIndexCalls) != 0
		},
	},
	{
		label:        orderedIntSliceExtremeFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 11,
		active: func(c *Compiler, check plannedFrontendCheck, _ *Package) bool {
			if check == plannedByteCapacity {
				return c.usesOrderedIntSliceExtreme
			}
			return len(c.orderedIntSliceExtremeCalls) != 0
		},
	},
	{
		label:        orderedSliceContainsFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 12,
		active: func(c *Compiler, check plannedFrontendCheck, _ *Package) bool {
			if check == plannedByteCapacity {
				return c.usesOrderedSliceContains
			}
			return c.orderedSliceContainsOrder
		},
	},
	{
		label:        closedGenericMapKeysFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 13,
		active: func(c *Compiler, check plannedFrontendCheck, _ *Package) bool {
			if check == plannedByteCapacity {
				return c.usesClosedGenericMapKeys
			}
			return c.closedGenericMapKeysOrder
		},
	},
	{
		label:        intSliceSprintfFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 20,
		active: func(c *Compiler, check plannedFrontendCheck, _ *Package) bool {
			if check == plannedByteCapacity {
				return c.usesIntSliceSprintf
			}
			return len(c.intSliceSprintfCalls) != 0
		},
	},
	{
		label:        dynamicDecimalAtoiFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 21,
		active: func(c *Compiler, check plannedFrontendCheck, _ *Package) bool {
			if check == plannedByteCapacity {
				return c.usesDynamicDecimalAtoi
			}
			return len(c.dynamicDecimalAtoiCalls) != 0
		},
	},
	{
		label:        liveUnitStringFixtureFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 22,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return c.liveUnitStringFixtures != nil
		},
	},
	{
		label:        "closed recursive data collections",
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 24,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return len(c.ordinaryAnyCollectionPackages) != 0
		},
	},
	{
		label:        "closed package string tables",
		checks:       plannedBuiltinFallback | plannedByteCapacity,
		capacityRank: 25,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return len(c.closedLiteralStringTables) != 0
		},
	},
	{
		label:        "os.Expand",
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 26,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return c.stockOSExpand != nil
		},
	},
	{
		label:        "scoped lexical control or closed wall calendar fixtures",
		checks:       plannedByteCapacity,
		capacityRank: 27,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return c.usesScopedLocalControl || c.usesWallCalendarFixtures || c.wallStockFlow != nil
		},
	},
	{
		label:        "closed fixed-zone calendar",
		checks:       plannedByteCapacity,
		capacityRank: 28,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return c.closedUTCCalendar != nil
		},
	},
	{
		label:        nativeAppendFloatFeature,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 40,
		active: func(c *Compiler, check plannedFrontendCheck, _ *Package) bool {
			if check == plannedByteCapacity {
				return c.usesNativeAppendFloat
			}
			return len(c.nativeAppendFloatCalls) != 0
		},
	},
	{
		label:        closedSharedValueUnitLoadMode,
		checks:       plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		capacityRank: 41,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return c.closedSharedValueUnit != nil
		},
	},
	{
		label:  nativeSHA256Feature,
		checks: plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return c.nativeSHA256 != nil
		},
	},
}

func (c *Compiler) plannedFrontendFeatureFor(check plannedFrontendCheck, p *Package) *plannedFrontendFeature {
	var capacity *plannedFrontendFeature
	for i := range plannedFrontendFeatures {
		f := &plannedFrontendFeatures[i]
		if f.checks&check == 0 || !f.active(c, check, p) {
			continue
		}
		if check != plannedByteCapacity {
			return f
		}
		if capacity == nil || f.capacityRank < capacity.capacityRank {
			capacity = f
		}
	}
	return capacity
}

func (f *plannedFrontendFeature) diagnostic(check plannedFrontendCheck) string {
	if check == plannedByteCapacity && f.capacityLabel != "" {
		return f.capacityLabel
	}
	return f.label
}
