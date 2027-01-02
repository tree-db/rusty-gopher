package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

// Durable ordinary gate, staged only after independent actual retained
// parity. Same native source and exact status/stream oracle, existing
// generic ordinary argv matrix and Go-free debug/release on both layouts.
func TestTypedIROrdinaryLogLinkedParity(t *testing.T) {
	rows := []typedIRNumericParityArgvCase{{name: "ordinary_logger", args: []string{}, status: 1, stdout: "", stderr: "before: count=3\nafter: line\nafter: \"λ 世界\"\n\nterminal \"done\"\n"}}
	for _, readable := range []bool{false, true} {
		name := "default"
		if readable {
			name = "readable"
		}
		t.Run(name, func(t *testing.T) {
			empty := ""
			typedIRNumericProductionParityCheckedFixtureProfileLayoutMode(t, "", "", nil, 0, "", &empty, true, func(t *testing.T) typedIRNumericParityArchiveFixture {
				root, err := filepath.EvalSymlinks(t.TempDir())
				if err != nil || !filepath.IsAbs(root) {
					t.Fatal("noncanonical ordinary log source root", err)
				}
				inputs := map[string][]byte{filepath.Join(root, "go.mod"): []byte(typedIROrdinaryLogMeasuredModule), filepath.Join(root, "main.go"): []byte(typedIROrdinaryLogMeasuredMain)}
				for path, data := range inputs {
					if err := os.WriteFile(path, data, 0600); err != nil {
						t.Fatal(err)
					}
				}
				return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/main.rs", linkedRust: []string{"src/go/main.rs"},
					ordinaryArgvMatrix: &typedIRNumericParityArgvMatrix{argv0: "ordinary-log-neutral", rows: rows},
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
							t.Fatal("different ordinary logger source counterpart manifest", e)
						}
						row := manifest.Files[0]
						if row.Go != "main.go" || row.Rust != "src/go/main.rs" || row.Package != "example.test/ordinary_log_output" || row.Role != "production" || row.SHA256 != fmt.Sprintf("%x", sha256.Sum256([]byte(typedIROrdinaryLogMeasuredMain))) {
							t.Fatal("different exact original logger source counterpart", row)
						}
						var receipt struct {
							Schema, Owner, Stock string
							Runtime              string `json:"runtime_sha256"`
							Operations           []struct{ Operation string }
							Startup              []string `json:"startup_action_order"`
							Stderr               bool     `json:"actual_inherited_stderr"`
							Direct               bool     `json:"direct_user_os_owner"`
							Descriptor           []string `json:"descriptor_source_pins"`
						}
						if e := json.Unmarshal(read("go2rust-stock-ordinary-log.json"), &receipt); e != nil || receipt.Schema != "go2rust-stock-ordinary-log/v1" || receipt.Owner != "example.test/ordinary_log_output" || receipt.Stock != "log" || receipt.Runtime != fmt.Sprintf("%x", sha256.Sum256(read("src/go_ordinary_log.rs"))) || !receipt.Stderr || receipt.Direct ||
							!reflect.DeepEqual(receipt.Startup, []string{"iter", "log"}) || !reflect.DeepEqual(receipt.Descriptor, typedIRProcessStreamDescriptorReceiptPins()) {
							t.Fatal("different actual ordinary logger receipt", e)
						}
						var ops []string
						for _, x := range receipt.Operations {
							ops = append(ops, x.Operation)
						}
						if !reflect.DeepEqual(ops, []string{"SetFlags", "SetPrefix", "Printf", "SetPrefix", "Printf", "Printf", "SetPrefix", "Printf", "Fatalf"}) {
							t.Fatal("different ordinary logger source operation roster", ops)
						}
						for _, bad := range []string{"go2rust-stock-process-exit.json", "go2rust-stock-flag-command.json", "go2rust-sdk-source-owner.json"} {
							if _, e := os.Lstat(filepath.Join(generated, bad)); !os.IsNotExist(e) {
								t.Fatal("unexpected unrelated stock owner", bad, e)
							}
						}
					}}
			}, "", readable)
		})
	}
}
