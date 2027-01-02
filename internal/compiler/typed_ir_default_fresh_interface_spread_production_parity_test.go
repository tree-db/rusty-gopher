package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// These exact unchanged ordinary fixtures exercise scanned fresh literal-return
// spread, not existing-destination append or an explicit heap profile.
func TestTypedIRDefaultFreshInterfaceSpreadProductionParity(t *testing.T) {
	type counterpart struct{ Go, Rust, Package, Role, SHA256 string }
	cases := []struct {
		name                          string
		inputs                        map[string]string
		expected                      []counterpart
		spreadRust, stderr, moduleSHA string
	}{
		{name: "issue62156", moduleSHA: "2f343bdf7ae48e431dc5346c30b0ab1d37683c2cebbb49fca32f8401c0cd436c", inputs: map[string]string{
			"go.mod": `module m

go 1.20
`,
			"main.go": `package main

import "m/sub"

func main() { sub.F() }
`,
			"sub/sub.go": `package sub

type iface interface{ m() }

func F() {
	f := func(rt []iface) []iface {
		return append([]iface{}, rt...)
	}
	f(nil)
}
`,
		}, expected: []counterpart{
			{"main.go", "src/go/main.rs", "m", "production", "347046ccb35fa568c38b78427caca805b6397eca2bff3a07043d6b6272e67ecc"},
			{"sub/sub.go", "src/go/sub/sub.rs", "m/sub", "production", "871d1e488e5b90ab9485652c4e929f3cc8b02f975964d14c863125d557ee84c9"},
		}, spreadRust: "src/go/sub/sub.rs", stderr: ""},
		{name: "fresh-interface-length-alias", moduleSHA: "d4702e96d8c3c4ae03d88f83086fb1e7ccaf9b09c45bc476ec441b28d64894a2", inputs: map[string]string{
			"go.mod": `module example.org/interface-spread

go 1.26.3
`,
			"main.go": `package main
type I interface{ M() int }
type N int
func(n N) M() int{return int(n)}

func copyI(src []I) []I {return append([]I{},src...)}
func main(){
 a:=[]I{N(7),N(8),N(9)}
 b:=copyI(a);b[0]=N(11)
 n:=copyI(nil);z:=copyI([]I{})
 c:=copyI([]I{N(1)});d:=copyI([]I{N(1),N(2),N(3),N(4),N(5),N(6),N(7),N(8),N(9)})
 println(a[0].M(),b[0].M(),len(b),cap(b),n==nil,z==nil,len(n),cap(n),len(z),cap(z),len(c),cap(c),len(d),cap(d))
}
`,
		}, expected: []counterpart{
			{"main.go", "src/go/main.rs", "example.org/interface-spread", "production", "8894150d373e5ed27e7db68c894ef519f6c33d18d70ca8a3f3794cf7243cfea1"},
		}, spreadRust: "src/go/main.rs", stderr: "7 11 3 3 false false 0 0 0 0 1 1 9 9\n"},
	}
	for _, tc := range cases {
		for _, readable := range []bool{false, true} {
			layout := "default"
			if readable {
				layout = "readable"
			}
			t.Run(tc.name+"/"+layout, func(t *testing.T) {
				factory := func(t *testing.T) typedIRNumericParityArchiveFixture {
					root, err := filepath.EvalSymlinks(t.TempDir())
					if err != nil || !filepath.IsAbs(root) {
						t.Fatal("noncanonical fixture root", root, err)
					}
					if fmt.Sprintf("%x", sha256.Sum256([]byte(tc.inputs["go.mod"]))) != tc.moduleSHA {
						t.Fatal("changed exact module")
					}
					inputs := map[string][]byte{}
					for rel, data := range tc.inputs {
						if !filepath.IsLocal(rel) {
							t.Fatal("unexpected fixture path", rel)
						}
						path := filepath.Join(root, rel)
						if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
							t.Fatal(err)
						}
						if err := os.WriteFile(path, []byte(data), 0600); err != nil {
							t.Fatal(err)
						}
						inputs[path] = []byte(data)
					}
					expected := map[string]counterpart{}
					linked := make([]string, 0, len(tc.expected))
					for _, row := range tc.expected {
						if fmt.Sprintf("%x", sha256.Sum256([]byte(tc.inputs[row.Go]))) != row.SHA256 {
							t.Fatal("changed exact fixture input", row.Go)
						}
						expected[row.Go] = row
						linked = append(linked, row.Rust)
					}
					status := 0
					return typedIRNumericParityLinkedFixture{
						root: root, inputs: inputs, mainRust: "src/go/main.rs", linkedRust: linked, ordinaryProcessStatus: &status,
						verifyEmission: func(t *testing.T, generated string) {
							raw, err := os.ReadFile(filepath.Join(generated, "go2rust-manifest.json"))
							var manifest struct {
								Schema, Backend string
								Files           []counterpart
								NotSelected     []json.RawMessage `json:"not_selected"`
							}
							if err != nil || json.Unmarshal(raw, &manifest) != nil || manifest.Schema != "go2rust-manifest/v1" || manifest.Backend != "typed-ir" || len(manifest.Files) != len(expected) || len(manifest.NotSelected) != 0 {
								t.Fatal("different exact ordinary source manifest", err)
							}
							seen := map[string]bool{}
							for _, row := range manifest.Files {
								want, ok := expected[row.Go]
								if !ok || seen[row.Go] || row != want {
									t.Fatal("different exact ordinary counterpart", row)
								}
								seen[row.Go] = true
								if info, err := os.Lstat(filepath.Join(generated, row.Rust)); err != nil || !info.Mode().IsRegular() {
									t.Fatal("missing ordinary counterpart", row.Rust, err)
								}
							}
							raw, err = os.ReadFile(filepath.Join(generated, tc.spreadRust))
							if err != nil || strings.Count(string(raw), "qualified_heap_capacity(old, new_len, 16, true,") != 1 || strings.Count(string(raw), ".append_slice(") != 1 {
								t.Fatal("missing exact fresh scanned spread emission", tc.spreadRust, err)
							}
						},
					}
				}
				typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t, "", "", nil, strings.Count(tc.stderr, "\n"), "", &tc.stderr, true, factory, "", readable)
			})
		}
	}
}
