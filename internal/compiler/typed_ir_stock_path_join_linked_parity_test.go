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

func TestTypedIROrdinaryLocalLexicalPathJoinLinkedParity(t *testing.T) {
	for _, fixture := range []struct{ name, module, source, argv0, stderr string }{
		{"path-join", "example.test/ordinary_path_join", typedIRPrivatePathJoinFixture, "ordinary-path-join-neutral", "α/世界\n/a/λ\na/b/c\n\na\\b/c\n\n"},
	} {
		t.Run(fixture.name, func(t *testing.T) {
			for _, readable := range []bool{false, true} {
				layout := "default"
				if readable {
					layout = "readable"
				}
				t.Run(layout, func(t *testing.T) {
					empty := ""
					rows := []typedIRNumericParityArgvCase{{name: fixture.name, args: []string{}, status: 0, stdout: "", stderr: fixture.stderr}}
					typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t, "", "", nil, 0, "", &empty, true, func(t *testing.T) typedIRNumericParityArchiveFixture {
						root, e := filepath.EvalSymlinks(t.TempDir())
						if e != nil || !filepath.IsAbs(root) {
							t.Fatal("noncanonical ordinary local LexicalPathJoin source root", e)
						}
						inputs := map[string][]byte{filepath.Join(root, "go.mod"): []byte("module " + fixture.module + "\n\ngo 1.26.3\n"), filepath.Join(root, "main.go"): []byte(fixture.source)}
						for name, data := range inputs {
							if e = os.WriteFile(name, data, 0600); e != nil {
								t.Fatal(e)
							}
						}
						return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/main.rs", linkedRust: []string{"src/go/main.rs"},
							ordinaryArgvMatrix: &typedIRNumericParityArgvMatrix{argv0: fixture.argv0, rows: rows},
							verifyEmission: func(t *testing.T, generated string) {
								read := func(name string) []byte {
									t.Helper()
									b, e := os.ReadFile(filepath.Join(generated, name))
									if e != nil {
										t.Fatal(e)
									}
									return b
								}
								var manifest struct {
									Schema, Backend string
									Files           []Entry
								}
								if e := json.Unmarshal(read("go2rust-manifest.json"), &manifest); e != nil || manifest.Schema != "go2rust-manifest/v1" || manifest.Backend != "typed-ir" || len(manifest.Files) != 1 {
									t.Fatal("different actual ordinary local LexicalPathJoin source mapping", e)
								}
								row := manifest.Files[0]
								if row.Go != "main.go" || row.Rust != "src/go/main.rs" || row.Package != fixture.module || row.Role != "production" || row.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(fixture.source))) {
									t.Fatal("different original local LexicalPathJoin source counterpart", row)
								}
								main := string(read("src/go/main.rs"))
								if strings.Count(main, "let mut __rg_segments:Vec<&[u8]>") != 6 || strings.Count(main, "__rg_raw.split(") != 6 {
									t.Fatal("different actual canonical lexical path.Join output")
								}
								for _, bad := range []string{"go2rust-stock-process-exit.json", "go2rust-stock-flag-command.json", "go2rust-stock-ordinary-log.json", "go2rust-sdk-source-spec.json"} {
									if _, e := os.Lstat(filepath.Join(generated, bad)); !os.IsNotExist(e) {
										t.Fatal("unexpected unrelated stock owner", bad, e)
									}
								}
							}}
					}, "", readable)
				})
			}
		})
	}
}
