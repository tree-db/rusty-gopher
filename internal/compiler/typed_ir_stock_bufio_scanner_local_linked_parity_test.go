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

func TestTypedIROrdinaryLocalScannerLinesLinkedParity(t *testing.T) {
	for _, fixture := range []struct{ name, module, source, argv0, stderr string }{
		{"scanner-lines", "example.test/ordinary_bufio_scanner_lines", typedIRPrivateScannerLinesFixture, "ordinary-bufio-scanner-lines-neutral", "alpha\n\nλ世界\nlast\n4 true alpha\n"},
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
							t.Fatal("noncanonical ordinary local ScannerLines source root", e)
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
									t.Fatal("different actual ordinary local ScannerLines source mapping", e)
								}
								row := manifest.Files[0]
								if row.Go != "main.go" || row.Rust != "src/go/main.rs" || row.Package != fixture.module || row.Role != "production" || row.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(fixture.source))) {
									t.Fatal("different original local ScannerLines source counterpart", row)
								}
								main := string(read("src/go/main.rs"))
								if !bytes.Equal(read("src/go_interface_std.rs"), typedIRInterfaceStdRuntime) || len(read("src/go_memory_types.rs")) == 0 || strings.Count(main, "crate::go_native_string_reader::new_reader(") != 1 || strings.Count(main, "crate::go_memory::Ptr::new(state)") != 1 || strings.Count(main, "remaining.iter().position(|b| *b == b'\\n')") != 1 || strings.Count(main, "remaining[..token_end].to_vec()") != 1 || !bytes.Equal(read("src/go_native_string_reader.rs"), typedIRStringReaderRust) {
									t.Fatal("different actual canonical finite local bufio.Scanner method/storage output")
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
