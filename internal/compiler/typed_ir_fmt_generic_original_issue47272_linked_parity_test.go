package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Original official Go1.26.3 typeparam issue47272, source filename,
// module and benign error data unchanged. This test takes the ordinary
// source-first compiler path before any fresh native/linked invocation.
func TestTypedIRFmtGenericOriginalIssue47272LinkedParity(t *testing.T) {
	original := map[string]string{"go.mod": "module example.test/official_issue47272\n\ngo 1.26.3\n\n", "issue47272.go": typedIRFmtGenericScalarOriginal}
	pins := map[string]string{"go.mod": "ac3af671e3b7a6e3c9f5dea0f80a3d7d3e5d71fd679bb03feb70288972acb98d", "issue47272.go": "3836410949e6e4a77c081734d158600f8baafffb5c804af546156825d99a82b4"}
	if len(original) != len(pins) {
		t.Fatal("different exact original roster")
	}
	for name, pin := range pins {
		if fmt.Sprintf("%x", sha256.Sum256([]byte(original[name]))) != pin {
			t.Fatal("different exact original input", name)
		}
	}
	rows := []typedIRNumericParityArgvCase{{name: "ordinary", args: []string{}, status: 0, stdout: "Some(1) None\nOk(1) Err(test)\n", stderr: ""}}
	for _, readable := range []bool{false, true} {
		layout := "default"
		if readable {
			layout = "readable"
		}
		t.Run(layout, func(t *testing.T) {
			empty := ""
			typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t, "", "", nil, 0, "", &empty, true, func(t *testing.T) typedIRNumericParityArchiveFixture {
				root, e := filepath.EvalSymlinks(t.TempDir())
				if e != nil || !filepath.IsAbs(root) {
					t.Fatal("different canonical original root", e)
				}
				inputs := map[string][]byte{}
				for name, data := range original {
					if !filepath.IsLocal(name) || filepath.ToSlash(filepath.Clean(name)) != name {
						t.Fatal("different original source path", name)
					}
					path := filepath.Join(root, name)
					raw := []byte(data)
					if e = os.WriteFile(path, raw, 0600); e != nil {
						t.Fatal(e)
					}
					inputs[path] = raw
				}
				return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/issue47272.rs", linkedRust: []string{"src/go/issue47272.rs"}, ordinaryArgvMatrix: &typedIRNumericParityArgvMatrix{argv0: "issue47272", rows: rows}, verifyEmission: func(t *testing.T, generated string) {
					read := func(name string) []byte {
						t.Helper()
						b, e := os.ReadFile(filepath.Join(generated, filepath.FromSlash(name)))
						if e != nil {
							t.Fatal(e)
						}
						return b
					}
					var manifest struct {
						Schema, Backend string
						Files           []Entry
						NotSelected     []string `json:"not_selected"`
					}
					if e := json.Unmarshal(read("go2rust-manifest.json"), &manifest); e != nil || manifest.Schema != "go2rust-manifest/v1" || manifest.Backend != "typed-ir" || len(manifest.Files) != 1 || len(manifest.NotSelected) != 0 {
						t.Fatal("different original official manifest", e)
					}
					entry := manifest.Files[0]
					if entry.Go != "issue47272.go" || entry.Rust != "src/go/issue47272.rs" || entry.Package != "example.test/official_issue47272" || entry.Role != "production" || entry.SHA256 != pins[entry.Go] {
						t.Fatal("different original exact counterpart", entry)
					}
					var ir struct {
						Schema, Backend string
						Files, Packages int
						Legacy          bool `json:"legacy_fallback"`
						Tests           int  `json:"original_test_roots"`
					}
					if e := json.Unmarshal(read("go2rust-typed-ir.json"), &ir); e != nil || ir.Schema != "go2rust-typed-ir/v1" || ir.Backend != "typed-ir" || ir.Files != 1 || ir.Packages != 1 || ir.Legacy || ir.Tests != 0 {
						t.Fatal("different original ordinary typed IR", e)
					}
					source := read(entry.Rust)
					if bytes.Count(source, []byte("crate::go_fmt_scalar::render(")) != 3 || bytes.Count(source, []byte("crate::go_interface_std::print_discard(")) != 2 || bytes.Count(source, []byte("crate::go_interface_std::new_text_error(")) != 1 || !bytes.Equal(read("src/go_interface_std.rs"), typedIRInterfaceStdRuntime) {
						t.Fatal("different original exact scalar/error method operation roster")
					}
					for _, name := range []string{"src/go_recover.rs", "go2rust-sdk-source-owner.json", "go2rust-sdk-source-spec.json", "go2rust-append-profile.json"} {
						if _, e := os.Lstat(filepath.Join(generated, filepath.FromSlash(name))); !os.IsNotExist(e) {
							t.Fatal("unexpected catcher, SDK or append route", name, e)
						}
					}
					if e := filepath.WalkDir(filepath.Join(generated, "src"), func(path string, item os.DirEntry, e error) error {
						if e != nil {
							return e
						}
						if item.IsDir() || !strings.HasSuffix(path, ".rs") {
							return nil
						}
						raw, e := os.ReadFile(path)
						if e != nil {
							return e
						}
						if bytes.Contains(raw, []byte(".fmt_catcher(")) || bytes.Contains(raw, []byte(".fmt_pointer_catcher(")) {
							return fmt.Errorf("unexpected catcher call in %s", path)
						}
						return nil
					}); e != nil {
						t.Fatal(e)
					}
				}}
			}, "", readable)
		})
	}
}
