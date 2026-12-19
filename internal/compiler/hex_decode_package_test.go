package compiler

import "testing"

func TestCanonicalHexDecodePackage(t *testing.T) {
	const root = "/pinned/go"
	baseline := GoPackage{
		ImportPath: hexDecodeStringPath, Name: "hex", Dir: root + "/src/encoding/hex",
		Standard: true, Goroot: true, DepOnly: true, GoFiles: []string{"hex.go"},
		TestGoFiles: []string{"hex_test.go"}, XTestGoFiles: []string{"example_test.go"},
	}
	if !isHexDecodeListRow(baseline) || !canonicalHexDecodePackage(root, []GoPackage{baseline}) {
		t.Fatal("canonical active stock package refused")
	}
	bad := map[string]func(*GoPackage){
		"supplemental-init": func(p *GoPackage) { p.GoFiles = []string{"hex.go", "extra.go"} },
		"replacement":       func(p *GoPackage) { p.GoFiles = []string{"replacement.go"} },
		"wrong-directory":   func(p *GoPackage) { p.Dir = "/injected/src/encoding/hex" },
		"not-standard":      func(p *GoPackage) { p.Standard = false },
		"not-goroot":        func(p *GoPackage) { p.Goroot = false },
		"test-variant":      func(p *GoPackage) { p.ForTest = hexDecodeStringPath },
		"cgo":               func(p *GoPackage) { p.CgoFiles = []string{"hex_cgo.go"} },
		"assembly":          func(p *GoPackage) { p.SFiles = []string{"hex.s"} },
		"system-object":     func(p *GoPackage) { p.SysoFiles = []string{"hex.syso"} },
		"ignored-variant":   func(p *GoPackage) { p.IgnoredGoFiles = []string{"hex_alt.go"} },
	}
	for name, mutate := range bad {
		t.Run(name, func(t *testing.T) {
			p := baseline
			mutate(&p)
			if canonicalHexDecodePackage(root, []GoPackage{p}) {
				t.Fatal("unproved package accepted")
			}
		})
	}
	variant := baseline
	variant.ImportPath += " [encoding/hex.test]"
	if !isHexDecodeListRow(variant) || canonicalHexDecodePackage(root, []GoPackage{baseline, variant}) {
		t.Fatal("alternate package variant was ignored")
	}
	if canonicalHexDecodePackage(root, nil) || canonicalHexDecodePackage("relative", []GoPackage{baseline}) {
		t.Fatal("missing package or relative GOROOT accepted")
	}
}
