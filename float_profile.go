package main

import (
	"encoding/json"
	"go/types"
	"os"
	"os/exec"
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
	for _, name := range []string{"Abs", "Hypot", "Inf", "IsInf", "IsNaN", "Max", "Min", "Sqrt"} {
		if c.exactFloatMath[name] {
			adapters = append(adapters, "math."+name)
		}
	}

	casts := c.stockFloatCastReceipt()
	castExclusion := "dynamic integer casts"
	if len(casts) != 0 {
		// The Debug.Converthash setting can opt into different overflow
		// behavior in the pinned gc AMD64 rules.
		if os.Getenv("GOCOMPILEDEBUG") != "" {
			fail("float-profile", "stock dynamic binary64 casts require empty GOCOMPILEDEBUG")
		}
		castExclusion = "unlisted dynamic integer casts"
	}
	excludes := "NaN payloads, " + castExclusion + ", production float formatting"
	if c.floatFixedFormat {
		adapters = append(adapters, "fmt fixed %f (literal precision 0..32)")
		excludes = "NaN payloads, " + castExclusion + ", float formats other than fixed %f with literal precision 0..32"
	}
	if c.usesFloat32 {
		adapters = append(adapters, "binary32 storage, comparison and explicit binary32/binary64 conversion")
		excludes += "; binary32 arithmetic, formatting and dynamic integer conversion"
	}
	receipt, err := json.MarshalIndent(struct {
		Version    string   `json:"go_profile"`
		Target     string   `json:"rust_target"`
		Exclusions string   `json:"exclusions"`
		Adapters   []string `json:"adapters"`
		TestOnly   bool     `json:"test_only,omitempty"`
		Casts      []string `json:"numeric_casts,omitempty"`
	}{"go1.26.3-linux-amd64-v1", "x86_64 Linux", excludes, adapters, !c.floatProduction, casts}, "", "  ")
	if err != nil {
		fail("float-profile", err.Error())
	}
	c.files["go2rust-float-profile.json"] = append(receipt, '\n')
}
