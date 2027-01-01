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

func TestHexDecodeVerifiedSelectionProfile(t *testing.T) {
	const root = "/pinned/go"
	cases := []struct {
		name, heap, heapRoot, goRoot, flags, cgo string
		want                                    bool
	}{
		{"ordinary", "", "", root, "", "1", true},
		{"heap", heapMode, root, root, "", "0", true},
		{"noinline", heapNoInlineMode, root, root, "", "0", true},
		{"purego-owned", heapPureGoMode, root, root, "-tags=purego", "0", true},
		{"ambient-purego-without-profile", "", "", root, "-tags=purego", "0", false},
		{"ambient-purego-with-plain-heap", heapMode, root, root, "-tags=purego", "0", false},
		{"ambient-purego-with-noinline", heapNoInlineMode, root, root, "-tags=purego", "0", false},
		{"purego-empty", heapPureGoMode, root, root, "", "0", false},
		{"purego-other-tag", heapPureGoMode, root, root, "-tags=other", "0", false},
		{"purego-extra-tag", heapPureGoMode, root, root, "-tags=purego,other", "0", false},
		{"purego-overlay", heapPureGoMode, root, root, "-tags=purego -overlay=/tmp/other.json", "0", false},
		{"purego-cgo", heapPureGoMode, root, root, "-tags=purego", "1", false},
		{"purego-missing-cgo", heapPureGoMode, root, root, "-tags=purego", "", false},
		{"purego-foreign-root", heapPureGoMode, root, "/other/go", "-tags=purego", "0", false},
		{"purego-missing-root", heapPureGoMode, "", "", "-tags=purego", "0", false},
		{"purego-relative-root", heapPureGoMode, "relative", "relative", "-tags=purego", "0", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			env := map[string]string{"GOROOT": tc.goRoot, "GOFLAGS": tc.flags, "CGO_ENABLED": tc.cgo}
			if got := hexDecodeSelectionProfileOK(tc.heap, tc.heapRoot, env); got != tc.want {
				t.Fatalf("selection accepted=%t, want %t", got, tc.want)
			}
		})
	}
}
