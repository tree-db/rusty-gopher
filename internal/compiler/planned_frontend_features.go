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
	// Callers pass the package for local builtin dispatch. Graph-wide
	// checks pass nil. Predicates for checks that run before emission must
	// consult typed plans, not flags set by encountering a Rust path.
	active                   func(*Compiler, plannedFrontendCheck, *Package) bool
	allowLocalByteLengthOnly bool
}

// Rows are in diagnostic precedence order among migrated features.
// Callers keep their existing legacy checks ahead of this table until
// those features migrate together with their compatibility controls.
var plannedFrontendFeatures = [...]plannedFrontendFeature{
	{
		label:  privatePackageStringFeature,
		checks: plannedBuiltinFallback | plannedNativeOrder | plannedByteCapacity,
		active: func(c *Compiler, _ plannedFrontendCheck, _ *Package) bool {
			return len(c.privatePackageStrings) != 0
		},
		allowLocalByteLengthOnly: true,
	},
}

func (c *Compiler) plannedFrontendFeatureFor(check plannedFrontendCheck, p *Package) *plannedFrontendFeature {
	for i := range plannedFrontendFeatures {
		f := &plannedFrontendFeatures[i]
		if f.checks&check != 0 && f.active(c, check, p) {
			return f
		}
	}
	return nil
}

func (f *plannedFrontendFeature) diagnostic(check plannedFrontendCheck) string {
	if check == plannedByteCapacity && f.capacityLabel != "" {
		return f.capacityLabel
	}
	return f.label
}
