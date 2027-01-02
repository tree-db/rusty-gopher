package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const typedIRPrivateOriginalIssue44688 = "// run\n\n// Copyright 2021 The Go Authors. All rights reserved.\n// Use of this source code is governed by a BSD-style\n// license that can be found in the LICENSE file.\n\n// derived & expanded from cmd/compile/internal/types2/testdata/fixedbugs/issue44688.go2\n\npackage main\n\ntype A1[T any] struct {\n\tval T\n}\n\nfunc (p *A1[T]) m1(val T) {\n\tp.val = val\n}\n\ntype A2[T any] interface {\n\tm2(T)\n}\n\ntype B1[T any] struct {\n\tfiller int\n\t*A1[T]\n\tA2[T]\n}\n\ntype B2[T any] interface {\n\tA2[T]\n}\n\ntype ImpA2[T any] struct {\n\tf T\n}\n\nfunc (a2 *ImpA2[T]) m2(s T) {\n\ta2.f = s\n}\n\ntype C[T any] struct {\n\tfiller1 int\n\tfiller2 int\n\tB1[T]\n}\n\ntype D[T any] struct {\n\tfiller1 int\n\tfiller2 int\n\tfiller3 int\n\tC[T]\n}\n\nfunc test1[T any](arg T) {\n\t// calling embedded methods\n\tvar b1 B1[T]\n\tb1.A1 = &A1[T]{}\n\tb1.A2 = &ImpA2[T]{}\n\n\tb1.A1.m1(arg)\n\tb1.m1(arg)\n\n\tb1.A2.m2(arg)\n\tb1.m2(arg)\n\n\tvar b2 B2[T]\n\tb2 = &ImpA2[T]{}\n\tb2.m2(arg)\n\n\t// a deeper nesting\n\tvar d D[T]\n\td.C.B1.A1 = &A1[T]{}\n\td.C.B1.A2 = &ImpA2[T]{}\n\td.m1(arg)\n\td.m2(arg)\n\n\t// calling method expressions\n\tm1x := B1[T].m1\n\tm1x(b1, arg)\n\t// TODO(khr): reenable these.\n\t//m2x := B2[T].m2\n\t//m2x(b2, arg)\n\n\t// calling method values\n\tm1v := b1.m1\n\tm1v(arg)\n\tm2v := b1.m2\n\tm2v(arg)\n\tb2v := b2.m2\n\tb2v(arg)\n}\n\nfunc test2() {\n\t// calling embedded methods\n\tvar b1 B1[string]\n\tb1.A1 = &A1[string]{}\n\tb1.A2 = &ImpA2[string]{}\n\n\tb1.A1.m1(\"\")\n\tb1.m1(\"\")\n\n\tb1.A2.m2(\"\")\n\tb1.m2(\"\")\n\n\tvar b2 B2[string]\n\tb2 = &ImpA2[string]{}\n\tb2.m2(\"\")\n\n\t// a deeper nesting\n\tvar d D[string]\n\td.C.B1.A1 = &A1[string]{}\n\td.C.B1.A2 = &ImpA2[string]{}\n\td.m1(\"\")\n\td.m2(\"\")\n\n\t// calling method expressions\n\tm1x := B1[string].m1\n\tm1x(b1, \"\")\n\tm2x := B2[string].m2\n\tm2x(b2, \"\")\n\n\t// calling method values\n\tm1v := b1.m1\n\tm1v(\"\")\n\tm2v := b1.m2\n\tm2v(\"\")\n\tb2v := b2.m2\n\tb2v(\"\")\n}\n\n// actual test case from issue\n\ntype A[T any] struct{}\n\nfunc (*A[T]) f(T) {}\n\ntype B[T any] struct{ A[T] }\n\nfunc test3() {\n\tvar b B[string]\n\tb.A.f(\"\")\n\tb.f(\"\")\n}\n\nfunc main() {\n\ttest1[string](\"\")\n\ttest2()\n\ttest3()\n}\n"

// Preserve the untouched official Go1.26.3 generic embedded pointer/interface
// method program with its one ordinary valid silent no-argument case. The original
// package has no imports. Use the normal source-first compiler and linked Rust path.
func TestTypedIRUntouchedOfficialIssue44688LinkedParity(t *testing.T) {
	original := map[string]string{"go.mod": "module example.test/official_issue44688\n\ngo 1.26.3\n", "issue44688.go": typedIRPrivateOriginalIssue44688}
	pins := map[string]string{"go.mod": "390f13bbfd40cba3d484673ab73728f64f08d798a5f66f57a47018b856b746d7", "issue44688.go": "28f3deeac14a339b1a51ceb6af4b829fac521c929013a3bab78bc9d8f4b4fb43"}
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
				return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/issue44688.rs", linkedRust: []string{"src/go/issue44688.rs"}, ordinaryArgvMatrix: &typedIRNumericParityArgvMatrix{argv0: "issue44688", rows: []typedIRNumericParityArgvCase{{name: "ordinary", args: []string{}, status: 0, stdout: "", stderr: ""}}}, verifyEmission: func(t *testing.T, generated string) {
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
					if row.Go != "issue44688.go" || row.Rust != "src/go/issue44688.rs" || row.Package != "example.test/official_issue44688" || row.Role != "production" || row.SHA256 != pins[row.Go] || len(read(row.Rust)) == 0 {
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
