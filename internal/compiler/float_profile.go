package compiler

import (
	"encoding/json"
	"go/types"
	"os"
	"os/exec"
)

const (
	advancedFloatDecimal uint8 = 1 << iota
	advancedFloatLower
	advancedFloatUpper
)

func goFloat64(t types.Type) bool {
	if t == nil {
		return false
	}
	b, _ := t.Underlying().(*types.Basic)
	return b != nil && (b.Kind() == types.Float64 || b.Kind() == types.UntypedFloat)
}
func goFloat32(t types.Type) bool {
	if t == nil {
		return false
	}
	b, _ := t.Underlying().(*types.Basic)
	return b != nil && b.Kind() == types.Float32
}
func hasFloatField(t types.Type) bool {
	if goFloat64(t) || goFloat32(t) {
		return true
	}
	switch v := t.Underlying().(type) {
	case *types.Array:
		return hasFloatField(v.Elem())
	case *types.Struct:
		for i := 0; i < v.NumFields(); i++ {
			if hasFloatField(v.Field(i).Type()) {
				return true
			}
		}
	}
	return false
}

// The new scalar type enables ordinary helpers whose caller need
// not mention float32. Find typed sites before walking sibling order.
func (c *Compiler) collectBinary32Order() {
	for _, path := range c.keys() {
		p := c.pkgs[path]
		for _, tv := range p.Info.Types {
			if goFloat32(tv.Type) {
				c.binary32Order = true
				return
			}
		}
	}
}

func (e Emitter) markFloat() {
	e.c.usesFloat = true
	if e.production() {
		e.c.floatProduction = true
	}
}

func (c *Compiler) recordFloatProfile() {
	cmd := exec.Command("go", "env", "-json", "GOVERSION", "GOOS", "GOARCH", "GOAMD64", "GOEXPERIMENT", "GOFLAGS")
	cmd.Dir = c.root
	if c.workspaceOff {
		cmd.Env = append(os.Environ(), "GOWORK=off")
	}
	raw, err := cmd.Output()
	var env map[string]string
	if err != nil || json.Unmarshal(raw, &env) != nil || env["GOVERSION"] != "go1.26.3" || env["GOOS"] != "linux" || env["GOARCH"] != "amd64" || env["GOAMD64"] != "v1" || env["GOEXPERIMENT"] != "" || env["GOFLAGS"] != "" {
		fail("float-profile", "requires stock Go 1.26.3 Linux/amd64 v1, empty GOEXPERIMENT and GOFLAGS")
	}
	adapters := []string{}
	if c.usesFloor {
		adapters = append(adapters, "math.Floor")
	}
	for _, op := range nativeStockRoundingOps {
		if c.exactFloatMath[op.goName] {
			adapters = append(adapters, "math."+op.goName)
		}
	}
	if c.usesFloatExtrema {
		adapters = append(adapters, "Go builtin floating min/max (binary32/binary64, signed zero and NaN classification)")
	}
	if c.exactFloatMath["Float64frombits"] {
		adapters = append(adapters, "math.Float64frombits (finite exponent only)")
	}
	for _, name := range []string{"Abs", "Copysign", "Float64bits", "Exp", "Frexp", "Gamma", "Hypot", "Inf", "IsInf", "IsNaN", "J0", "J1", "Jn", "Ldexp", "Lgamma", "Log", "Log10", "Log2", "Logb", "Max", "Min", "Modf", "NaN", "Nextafter", "Pow", "Remainder", "Signbit", "Sqrt", "Y0", "Y1", "Yn"} {
		if c.exactFloatMath[name] {
			adapters = append(adapters, "math."+name)
		}
	}

	for _, op := range nativeModFMAOperations {
		if c.exactFloatMath[op.goName] {
			adapters = append(adapters, "math."+op.goName)
		}
	}

	for _, op := range []string{"sinh", "cosh", "tanh"} {
		if name := nativeStockHyperbolicName(op); c.exactFloatMath[name] {
			adapters = append(adapters, "math."+name+" (pinned Go kernel with startup-selected Exp)")
		}
	}

	if c.exactFloatMath["Exp2"] {
		adapters = append(adapters, "math.Exp2 (pinned Go kernel with stock Ldexp)")
	}

	for _, op := range []string{"erf_with_exp", "erfc_with_exp"} {
		if name := nativeStockErfName(op); c.exactFloatMath[name] {
			adapters = append(adapters, "math."+name+" (pinned Go kernel with startup-selected Exp)")
		}
	}

	for _,name:=range []string{"Erfinv","Erfcinv"}{
		if c.exactFloatMath[name]{adapters=append(adapters,"math."+name+" (pinned Go kernel with stock Log)")}
	}

	var hostTrig []string
	for _, name := range []string{"Asin", "Atan", "Cos", "Sin", "Tan"} {
		if c.exactFloatMath[name] {
			hostTrig = append(hostTrig, "math."+name)
		}
	}

	if q := c.nativeStockTrig; q != nil {
		for _, name := range []string{"Sin", "Cos", "Tan", "Sincos", "Asin", "Acos", "Atan", "Atan2", "Expm1", "Log1p", "Atanh", "Asinh", "Acosh", "Cbrt"} {
			if q.used[name] {
				kind := "pinned Go split/large argument reduction"
				switch name {
				case "Asin", "Acos", "Atan", "Atan2":
					kind = "pinned Go inverse trigonometric kernel"
				case "Expm1", "Log1p", "Atanh":
					kind = "pinned Go cancellation-stable kernel"
				case "Cbrt":
					kind = "pinned Go bit-seeded cube-root refinement"
				case "Asinh", "Acosh":
					kind = "pinned Go inverse hyperbolic kernel with Log and Log1p"
				}
				adapters = append(adapters, "math."+name+" ("+kind+")")
			}
		}
	}

	casts := c.stockFloatCastReceipt()
	castExclusion := "dynamic integer casts"
	if len(casts) != 0 {
		// The Debug.Converthash setting can opt into different overflow
		// behavior in the pinned gc AMD64 rules.
		if os.Getenv("GOCOMPILEDEBUG") != "" {
			fail("float-profile", "stock dynamic integer casts require empty GOCOMPILEDEBUG")
		}
		castExclusion = "unlisted dynamic integer casts"
	}
	excludes := "NaN payloads, " + castExclusion + ", production float formatting"
	if c.floatFixedFormat {
		adapters = append(adapters, "fmt fixed %f (literal precision 0..32)")
		excludes = "NaN payloads, " + castExclusion + ", float formats other than fixed %f with literal precision 0..32"
	}
	if c.usesFixedFloatString {
		if !c.floatFixedFormat {
			excludes = "NaN payloads, " + castExclusion + ", float formats other than strconv fixed binary64 with constant precision 0..32"
		}
		adapters = append(adapters, "strconv.FormatFloat fixed binary64 (constant precision 0..32)")
	}
	if c.usesShortestFixedFloatString {
		adapters = append(adapters, "strconv.FormatFloat fixed binary64 (constant precision -1, shortest decimal digits)")
		excludes = "NaN payloads, " + castExclusion + ", production float formatting outside the explicitly listed adapters"
	}
	if c.usesNativeAppendFloat {
		adapters = append(adapters, "strconv.AppendFloat shortest fixed/scientific decimal on a live heap byte slice")
		excludes = "NaN payloads, " + castExclusion + ", production float formatting outside the explicitly listed adapters"
	}
	if c.usesShortFloatDiag {
		adapters = append(adapters, "shortest binary64 diagnostics for selected tests")
	}
	if c.usesDefaultFloatPrint32 || c.usesDefaultFloatPrint64 {
		excludes = "NaN payloads, " + castExclusion + ", production float formatting outside the explicitly listed adapters"
		if c.usesDefaultFloatPrint32 {
			adapters = append(adapters, "default builtin binary32 output in direct fmt.Println statements")
		}
		if c.usesDefaultFloatPrint64 {
			adapters = append(adapters, "default builtin binary64 output in direct fmt.Println statements")
		}
	}
	if c.usesWrappedFloat32 || c.usesWrappedFloat64 {
		excludes = "NaN payloads, " + castExclusion + ", production float formatting outside the explicitly listed adapters"
		if c.usesWrappedFloat32 {
			adapters = append(adapters, "default builtin binary32 %v in direct single-%w fmt.Errorf")
		}
		if c.usesWrappedFloat64 {
			adapters = append(adapters, "default builtin binary64 %v in direct single-%w fmt.Errorf")
		}
	}
	if c.advancedFloatFormats != 0 {
		excludes = "NaN payloads, " + castExclusion + ", production float formatting outside the explicitly listed adapters"
		for _, adapter := range []struct {
			mask uint8
			name string
		}{
			{advancedFloatDecimal, "fmt native binary64 %f (literal precision 0..32, optional space alignment)"},
			{advancedFloatLower, "fmt native binary64 %e (literal precision 0..32, signed exponent)"},
			{advancedFloatUpper, "fmt native binary64 %E (literal precision 0..32, signed exponent)"},
		} {
			if c.advancedFloatFormats&adapter.mask != 0 {
				adapters = append(adapters, adapter.name)
			}
		}
	}
	if c.usesSprintfFloat64DecimalMismatch {
		adapters = append(adapters, "stock fmt.Sprintf bare %d mismatch for exact builtin binary64")
		excludes = "NaN payloads, " + castExclusion + ", production float formatting outside the explicitly listed adapters"
	}
	if c.usesFloat32 {
		adapters = append(adapters, "binary32 storage, comparison and explicit binary32/binary64 conversion")
		if c.usesDefaultFloatPrint32 || c.usesWrappedFloat32 || c.usesNativeAppendFloat32 {
			excludes += "; binary32 arithmetic, other formats"
		} else {
			excludes += "; binary32 arithmetic, formatting"
		}
		if c.usedStockFloatCasts&float32ToInt == 0 {
			excludes += " and dynamic integer conversion"
		} else {
			excludes += " and unlisted dynamic integer conversions"
		}
	}
	receipt, err := json.MarshalIndent(struct {
		Version    string   `json:"go_profile"`
		Target     string   `json:"rust_target"`
		Exclusions string   `json:"exclusions"`
		Adapters   []string `json:"adapters"`
		TestOnly   bool     `json:"test_only,omitempty"`
		Casts      []string `json:"numeric_casts,omitempty"`
		HostTrig   []string `json:"host_trig_not_go_bit_identical,omitempty"`
	}{"go1.26.3-linux-amd64-v1", "x86_64 Linux", excludes, adapters, !c.floatProduction, casts, hostTrig}, "", "  ")
	if err != nil {
		fail("float-profile", err.Error())
	}
	c.files["go2rust-float-profile.json"] = append(receipt, '\n')
}
