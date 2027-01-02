package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// The original Go team hello module, all five archived source files,
// is exercised through the ordinary source-first typed route. The two
// measured valid argv cases are intentionally the entire runtime scope;
// this does not claim the other greeting, help or error argument paths.
func TestTypedIRPrivateOrdinaryOriginalHelloLinkedParity(t *testing.T) {
	original := typedIRMixedFlagLogOriginalHelloInputs()
	sourcePins := map[string]string{
		"go.mod":                  "871d21b1a308c410ed106ac91e69eb0a1d4870350c776aa92816854e371c6641",
		"hello.go":                "b7c16bdd747b3decc81aaa59dbc0b77cadb2ee1b7e941f661155da3e4cc6d7c2",
		"reverse/reverse.go":      "4910698348676d13ee171255cef9b2414f22d97635619377ada81c93843699a1",
		"reverse/example_test.go": "85ae2b79687ba3a7b1475e9d859e830f0f85c1da716594fdb8ffbe9afdd2b6f9",
		"reverse/reverse_test.go": "1311adf3bca22a04146ead37a3b10f67a0c4ecf8b1a5bfa0e793c3e540662025",
	}
	digest := func(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
	if len(original) != len(sourcePins) {
		t.Fatal("different exact archived hello input roster")
	}
	for name, pin := range sourcePins {
		if digest([]byte(original[name])) != pin {
			t.Fatal("different original hello input", name)
		}
	}
	rows := []typedIRNumericParityArgvCase{
		{name: "default", args: []string{}, status: 0, stdout: "Hello, world!\n", stderr: ""},
		{name: "reverse", args: []string{"-r", "世界"}, status: 0, stdout: "olleH, 界世!\n", stderr: ""},
	}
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
					t.Fatal("noncanonical original hello root", e)
				}
				inputs := map[string][]byte{}
				for name, data := range original {
					if !filepath.IsLocal(name) || filepath.ToSlash(filepath.Clean(name)) != name {
						t.Fatal("different original local source path", name)
					}
					path := filepath.Join(root, filepath.FromSlash(name))
					raw := []byte(data)
					if e := os.MkdirAll(filepath.Dir(path), 0700); e != nil {
						t.Fatal(e)
					}
					if e := os.WriteFile(path, raw, 0600); e != nil {
						t.Fatal(e)
					}
					inputs[path] = raw
				}
				return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/hello.rs", linkedRust: []string{"src/go/hello.rs", "src/go/reverse/reverse.rs"},
					ordinaryArgvMatrix: &typedIRNumericParityArgvMatrix{argv0: "hello", rows: rows},
					verifyEmission: func(t *testing.T, generated string) {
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
						if e := json.Unmarshal(read("go2rust-manifest.json"), &manifest); e != nil || manifest.Schema != "go2rust-manifest/v1" || manifest.Backend != "typed-ir" || len(manifest.Files) != 2 || len(manifest.NotSelected) != 0 {
							t.Fatal("different actual original hello manifest", e)
						}
						expected := map[string]struct{ rust, pkg string }{
							"hello.go":           {"src/go/hello.rs", "golang.org/x/example/hello"},
							"reverse/reverse.go": {"src/go/reverse/reverse.rs", "golang.org/x/example/hello/reverse"},
						}
						seen := map[string]bool{}
						for _, r := range manifest.Files {
							x, ok := expected[r.Go]
							if !ok || seen[r.Go] || r.Rust != x.rust || r.Package != x.pkg || r.Role != "production" || r.SHA256 != sourcePins[r.Go] {
								t.Fatal("different original hello counterpart", r)
							}
							seen[r.Go] = true
							if info, e := os.Lstat(filepath.Join(generated, filepath.FromSlash(r.Rust))); e != nil || !info.Mode().IsRegular() {
								t.Fatal("missing actual regular original hello counterpart", r.Rust, e)
							}
						}
						var ir struct {
							Schema, Backend string
							Files, Packages int
							Legacy          bool `json:"legacy_fallback"`
							Tests           int  `json:"original_test_roots"`
						}
						if e := json.Unmarshal(read("go2rust-typed-ir.json"), &ir); e != nil || ir.Schema != "go2rust-typed-ir/v1" || ir.Backend != "typed-ir" || ir.Files != 2 || ir.Packages != 2 || ir.Legacy || ir.Tests != 0 {
							t.Fatal("different exact two-package ordinary typed IR", e)
						}
						var flag struct {
							Schema     string
							Direct     bool     `json:"direct_user_os_owner"`
							Private    bool     `json:"private_process_backing_only"`
							Runtime    string   `json:"runtime_sha256"`
							Order      []string `json:"startup_action_order"`
							Archive    string   `json:"paired_archive_order_sha256"`
							Operations []struct{ Operation string }
							Usage      struct {
								Frame    IRSymbolID
								Defaults int `json:"defaults_calls"`
								Physical []struct{ Operation string }
							} `json:"usage_callback"`
						}
						var logger struct {
							Schema     string
							Direct     bool     `json:"direct_user_os_owner"`
							Stderr     bool     `json:"actual_inherited_stderr"`
							Runtime    string   `json:"runtime_sha256"`
							Order      []string `json:"startup_action_order"`
							Archive    string   `json:"paired_archive_order_sha256"`
							Operations []struct{ Operation string }
						}
						var process struct {
							Schema      string
							Direct      bool `json:"direct_user_os_owner"`
							Operations  []string
							StreamSites int  `json:"stream_sites"`
							Source      *int `json:"args_actual_checked_source_sites"`
							Physical    *int `json:"args_actual_physical_loads"`
						}
						order := []string{"iter", "log", "flag"}
						if e := json.Unmarshal(read("go2rust-stock-flag-command.json"), &flag); e != nil || flag.Schema != "go2rust-stock-flag-command/v2" || !flag.Direct || flag.Private || flag.Runtime != digest(read("src/go_typed_flag_bool.rs")) || !reflect.DeepEqual(flag.Order, order) || len(flag.Archive) != 64 || flag.Usage.Frame == 0 || flag.Usage.Defaults != 1 {
							t.Fatal("different original hello flag receipt", e)
						}
						if e := json.Unmarshal(read("go2rust-stock-ordinary-log.json"), &logger); e != nil || logger.Schema != "go2rust-stock-ordinary-log/paired-v1" || !logger.Direct || !logger.Stderr || logger.Runtime != digest(read("src/go_ordinary_log.rs")) || !reflect.DeepEqual(logger.Order, order) || logger.Archive != flag.Archive {
							t.Fatal("different original hello logger receipt", e)
						}
						if e := json.Unmarshal(read("go2rust-stock-process-exit.json"), &process); e != nil || process.Schema != "go2rust-ordinary-flag-private-backing-with-exit-stream-log/v1" || !process.Direct || !reflect.DeepEqual(process.Operations, []string{"os.Exit(int)", "fmt.Fprintf(inherited standard stream)"}) || process.StreamSites != 1 || process.Source == nil || *process.Source != 0 || process.Physical == nil || *process.Physical != 0 {
							t.Fatal("different original hello direct process/stream receipt", e)
						}
						var flagOps, logOps, usageOps []string
						for _, x := range flag.Operations {
							flagOps = append(flagOps, x.Operation)
						}
						for _, x := range logger.Operations {
							logOps = append(logOps, x.Operation)
						}
						for _, x := range flag.Usage.Physical {
							usageOps = append(usageOps, x.Operation)
						}
						if !reflect.DeepEqual(flagOps, []string{"String", "Bool", "Parse", "Args", "PrintDefaults"}) || !reflect.DeepEqual(logOps, []string{"SetFlags", "SetPrefix", "Fatalf"}) || !reflect.DeepEqual(usageOps, []string{"Usage callback reference", "Usage store"}) {
							t.Fatal("different actual original hello operation/Usage roster", flagOps, logOps, usageOps)
						}
						root := read("src/main.rs")
						previous := -1
						for _, marker := range []string{"crate::go_iter_startup::initialize();", "crate::go_ordinary_log::initialize();", "crate::go_typed_flag_bool::initialize_flag_command("} {
							at := bytes.Index(root, []byte(marker))
							if at <= previous || bytes.Count(root, []byte(marker)) != 1 {
								t.Fatal("different original startup action order", marker)
							}
							previous = at
						}
						main := read("src/go/hello.rs")
						for _, marker := range []string{"crate::go_typed_flag_bool::flag_usage_store(", "crate::go_typed_flag_bool::flag_print_defaults(", "crate::go_process_stream::write_discard(", "crate::go_ordinary_log::set_flags(", "crate::go_ordinary_log::set_prefix(", "crate::go_ordinary_log::write_discard(", "::std::process::exit(__rg_exit_status)", "::std::process::exit(1)"} {
							if bytes.Count(main, []byte(marker)) != 1 {
								t.Fatal("different actual original hello emitted role", marker)
							}
						}
						reverse := string(read("src/go/reverse/reverse.rs"))
						if strings.Count(reverse, "crate::go_string_range::StringRange::new(") != 1 || strings.Count(reverse, "let __rg_runes = &(") != 1 {
							t.Fatal("different actual rune storage conversion markers")
						}
						for _, bad := range []string{"go2rust-sdk-source-owner.json", "go2rust-sdk-source-spec.json", "go2rust-append-profile.json"} {
							if _, e := os.Lstat(filepath.Join(generated, bad)); !os.IsNotExist(e) {
								t.Fatal("unexpected nonordinary source owner", bad, e)
							}
						}
					}}
			}, "", readable)
		})
	}
}
