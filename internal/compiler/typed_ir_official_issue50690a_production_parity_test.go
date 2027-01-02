package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const typedIRPrivateOriginalIssue50690a = "// run\n\n// Copyright 2022 The Go Authors. All rights reserved.\n// Use of this source code is governed by a BSD-style\n// license that can be found in the LICENSE file.\n\npackage main\n\nimport (\n\t\"fmt\"\n)\n\n// Numeric expresses a type constraint satisfied by any numeric type.\ntype Numeric interface {\n\t~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |\n\t\t~int | ~int8 | ~int16 | ~int32 | ~int64 |\n\t\t~float32 | ~float64 |\n\t\t~complex64 | ~complex128\n}\n\n// Sum returns the sum of the provided arguments.\nfunc Sum[T Numeric](args ...T) T {\n\tvar sum T\n\tfor i := 0; i < len(args); i++ {\n\t\tsum += args[i]\n\t}\n\treturn sum\n}\n\n// Ledger is an identifiable, financial record.\ntype Ledger[T ~string, K Numeric] struct {\n\t// ID identifies the ledger.\n\tID_ T\n\n\t// Amounts is a list of monies associated with this ledger.\n\tAmounts_ []K\n\n\t// SumFn is a function that can be used to sum the amounts\n\t// in this ledger.\n\tSumFn_ func(...K) K\n}\n\n// Field accesses through type parameters are disabled\n// until we have a more thorough understanding of the\n// implications on the spec. See issue #51576.\n// Use accessor methods instead.\n\nfunc (l Ledger[T, _]) ID() T               { return l.ID_ }\nfunc (l Ledger[_, K]) Amounts() []K        { return l.Amounts_ }\nfunc (l Ledger[_, K]) SumFn() func(...K) K { return l.SumFn_ }\n\nfunc PrintLedger[\n\tT ~string,\n\tK Numeric,\n\tL interface {\n\t\t~struct {\n\t\t\tID_      T\n\t\t\tAmounts_ []K\n\t\t\tSumFn_   func(...K) K\n\t\t}\n\t\tID() T\n\t\tAmounts() []K\n\t\tSumFn() func(...K) K\n\t},\n](l L) {\n\tfmt.Printf(\"%s has a sum of %v\\n\", l.ID(), l.SumFn()(l.Amounts()...))\n}\n\nfunc main() {\n\tPrintLedger(Ledger[string, int]{\n\t\tID_:      \"fake\",\n\t\tAmounts_: []int{1, 2, 3},\n\t\tSumFn_:   Sum[int],\n\t})\n}\n"

// Preserve the untouched official Go1.26.3 generic Ledger structural/method
// constraint, variadic function-valued field and spread, with its one valid
// deterministic no-argument case through ordinary source-first compilation.
func TestTypedIRUntouchedOfficialIssue50690aLinkedParity(t *testing.T) {
	original := map[string]string{"go.mod": "module example.test/official_issue50690a\n\ngo 1.26.3\n", "issue50690a.go": typedIRPrivateOriginalIssue50690a}
	pins := map[string]string{"go.mod": "207c954501c71ff5a0858b19a68d02dc5a8f9b3260870bac2c4762092ae10385", "issue50690a.go": "63eed8a751629fc49783f276595af27f51489205caa9eb662ad986ba4e7378fc"}
	for name, sha := range pins {
		if fmt.Sprintf("%x", sha256.Sum256([]byte(original[name]))) != sha {
			t.Fatal("different exact official input", name)
		}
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
				return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/issue50690a.rs", linkedRust: []string{"src/go/issue50690a.rs"}, ordinaryArgvMatrix: &typedIRNumericParityArgvMatrix{argv0: "issue50690a", rows: []typedIRNumericParityArgvCase{{name: "ordinary", args: []string{}, status: 0, stdout: "fake has a sum of 6\n", stderr: ""}}}, verifyEmission: func(t *testing.T, generated string) {
					read := func(name string) []byte {
						t.Helper()
						b, e := os.ReadFile(filepath.Join(generated, filepath.FromSlash(name)))
						if e != nil {
							t.Fatal(e)
						}
						return b
					}
					var m struct {
						Schema, Backend string
						Files           []Entry
						NotSelected     []string `json:"not_selected"`
					}
					if e = json.Unmarshal(read("go2rust-manifest.json"), &m); e != nil || m.Schema != "go2rust-manifest/v1" || m.Backend != "typed-ir" || len(m.Files) != 1 || len(m.NotSelected) != 0 {
						t.Fatal("different ordinary manifest", e)
					}
					row := m.Files[0]
					if row.Go != "issue50690a.go" || row.Rust != "src/go/issue50690a.rs" || row.Package != "example.test/official_issue50690a" || row.Role != "production" || row.SHA256 != pins[row.Go] || len(read(row.Rust)) == 0 {
						t.Fatal("different original production counterpart", row)
					}
					var ir struct {
						Schema, Backend string
						Files, Packages int
						Legacy          bool `json:"legacy_fallback"`
						Tests           int  `json:"original_test_roots"`
					}
					if e = json.Unmarshal(read("go2rust-typed-ir.json"), &ir); e != nil || ir.Schema != "go2rust-typed-ir/v1" || ir.Backend != "typed-ir" || ir.Files != 1 || ir.Packages != 1 || ir.Legacy || ir.Tests != 0 {
						t.Fatal("different ordinary typed IR", e)
					}
					for _, name := range []string{"go2rust-sdk-source-owner.json", "go2rust-sdk-source-spec.json", "go2rust-append-profile.json"} {
						if _, e = os.Lstat(filepath.Join(generated, name)); !os.IsNotExist(e) {
							t.Fatal("unexpected SDK or append route", name, e)
						}
					}
				}}
			}, "", readable)
		})
	}
}
