package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

// Untouched Go 1.26.3 programs previously qualified on the same protected
// compiler tree. This is a fresh current CLI/native/Rust parity regression,
// not a retained-result substitute or a fixture-specific compiler admission.
func TestTypedIRUntouchedOfficialTypeSwitchAndNilCallableBothLayouts(t *testing.T) {
	required := os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST") == "1"
	t.Setenv("CGO_ENABLED", "0")
	typedIRErrorsJoinRequireOrdinaryProfile(t, required)
	if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" || runtime.Version() != "go1.26.3" {
		if required {
			t.Fatal("required exact Go1.26.3 Linux/amd64 ordinary official parity")
		}
		t.Skip("optional ordinary official parity profile")
	}
	if !required && (os.Getenv("CI") == "true" || os.Getenv("GITHUB_ACTIONS") == "true") {
		t.Skip("Go-only optional feedback; mandatory Core qualifies linked Rust")
	}
	type fixture struct {
		name, path, blob, sha, module, file, stderr string
		size                                        int
		recover                                     bool
	}
	rows := []fixture{
		{name: "typeswitch1", path: "typeparam/typeswitch1.go", blob: "a0468d378fba709d3b4da82b361c9589cb7af22d", sha: "1eecf9a8f84b51651cd9707f348057638910d0d42838dfd22186076b9a98755c", size: 648, module: "example.test/typeswitch1", file: "typeswitch1.go", stderr: "T\nint\nint32/int16\nstruct{T,T}\nother\nT\nint32/int16\nT\nint\n"},
		{name: "closure4", path: "closure4.go", blob: "ec4e0a18ebec8391787ed9d05224527d7c92d10e", sha: "f36b1a13e0d534e5acd4a7c2a47d6c9b90ea99d9854538fcab24008adc98a087", size: 364, module: "example.test/closure4", file: "closure4.go", recover: true},
	}
	for _, row := range rows {
		t.Run(row.name, func(t *testing.T) {
			readOfficial := func(name, blob, sha string, size int) []byte {
				t.Helper()
				root, err := filepath.EvalSymlinks(filepath.Join(runtime.GOROOT(), "test"))
				if err != nil {
					if !required && os.IsNotExist(err) {
						t.Skip("optional upstream test tree absent")
					}
					t.Fatal(err)
				}
				path := filepath.Join(root, filepath.FromSlash(name))
				info, err := os.Lstat(path)
				if err != nil {
					if !required && os.IsNotExist(err) {
						t.Skipf("optional upstream fixture absent: %s", name)
					}
					t.Fatal(err)
				}
				resolved, err := filepath.EvalSymlinks(path)
				if err != nil || resolved != path || !info.Mode().IsRegular() {
					t.Fatal("different physical official source", name, err)
				}
				raw, err := typedIRReadableOfficialSourceRead(path, blob)
				if err != nil || len(raw) != size || fmt.Sprintf("%x", sha256.Sum256(raw)) != sha {
					t.Fatal("different exact official file", name, err)
				}
				return raw
			}
			typedIRReadableNamingCurrentCLIParity(t, typedIRReadableNamingParityFixture{
				layout: "readable", canonicalRecover: row.recover,
				sourceLoader: func(t *testing.T) map[string]string {
					t.Helper()
					raw := readOfficial(row.path, row.blob, row.sha, row.size)
					if row.name == "typeswitch1" {
						golden := readOfficial("typeparam/typeswitch1.out", "6b8a33c34575374933aa8d3970f9536a18f152ad", "b9ff2d43943bc820f1def22e7d220571bb7a80fa037693f953dbae3be5d7b51d", 56)
						if string(golden) != row.stderr {
							t.Fatal("changed actual upstream output contract")
						}
					}
					t.Cleanup(func() {
						if !bytes.Equal(raw, readOfficial(row.path, row.blob, row.sha, row.size)) {
							t.Fatal("changed original upstream source")
						}
					})
					return map[string]string{"go.mod": "module " + row.module + "\n\ngo 1.26.3\n", row.file: string(raw)}
				},
				aliases:        map[string]string{row.module: row.name},
				packages:       map[string]string{row.file: row.module},
				expectedStderr: row.stderr, expectedExit: 0,
				verifySources: func(t *testing.T, readFile func(string, string) []byte, plain, readable string) {
					t.Helper()
					counterpart := "src/go/" + row.name + ".rs"
					for _, dir := range []string{plain, readable} {
						raw := readFile(dir, counterpart)
						if len(raw) == 0 {
							t.Fatal("empty actual generated official counterpart", row.name, dir)
						}
						var ir struct {
							Backend             string `json:"backend"`
							Files               int    `json:"files"`
							Packages            int    `json:"packages"`
							ConcreteInstances   int    `json:"concrete_instances"`
							ClosureBodies       int    `json:"closure_bodies"`
							OriginalTestRoots   int    `json:"original_test_roots"`
							PackageInitializers int    `json:"package_initializers"`
							LegacyFallback      bool   `json:"legacy_fallback"`
						}
						if err := json.Unmarshal(readFile(dir, "go2rust-typed-ir.json"), &ir); err != nil || ir.Backend != "typed-ir" || ir.Files != 1 || ir.Packages != 1 || ir.OriginalTestRoots != 0 || ir.PackageInitializers != 0 || ir.LegacyFallback || ir.ConcreteInstances == 0 {
							t.Fatal("different actual official ordinary IR ownership", row.name, ir, err)
						}
						if row.recover && ir.ClosureBodies == 0 {
							t.Fatal("actual deferred closure body absent", row.name)
						}
					}
				},
			})
		})
	}
}
