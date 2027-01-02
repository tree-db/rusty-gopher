package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const typedIRPrivateOriginalValue = "// run\n\n// Copyright 2021 The Go Authors. All rights reserved.\n// Use of this source code is governed by a BSD-style\n// license that can be found in the LICENSE file.\n\npackage main\n\nimport \"fmt\"\n\ntype value[T any] struct {\n\tval T\n}\n\nfunc get[T any](v *value[T]) T {\n\treturn v.val\n}\n\nfunc set[T any](v *value[T], val T) {\n\tv.val = val\n}\n\nfunc (v *value[T]) set(val T) {\n\tv.val = val\n}\n\nfunc (v *value[T]) get() T {\n\treturn v.val\n}\n\nfunc main() {\n\tvar v1 value[int]\n\tset(&v1, 1)\n\tif got, want := get(&v1), 1; got != want {\n\t\tpanic(fmt.Sprintf(\"get() == %d, want %d\", got, want))\n\t}\n\n\tv1.set(2)\n\tif got, want := v1.get(), 2; got != want {\n\t\tpanic(fmt.Sprintf(\"get() == %d, want %d\", got, want))\n\t}\n\n\tv1p := new(value[int])\n\tset(v1p, 3)\n\tif got, want := get(v1p), 3; got != want {\n\t\tpanic(fmt.Sprintf(\"get() == %d, want %d\", got, want))\n\t}\n\n\tv1p.set(4)\n\tif got, want := v1p.get(), 4; got != want {\n\t\tpanic(fmt.Sprintf(\"get() == %d, want %d\", got, want))\n\t}\n\n\tvar v2 value[string]\n\tset(&v2, \"a\")\n\tif got, want := get(&v2), \"a\"; got != want {\n\t\tpanic(fmt.Sprintf(\"get() == %q, want %q\", got, want))\n\t}\n\n\tv2.set(\"b\")\n\tif got, want := get(&v2), \"b\"; got != want {\n\t\tpanic(fmt.Sprintf(\"get() == %q, want %q\", got, want))\n\t}\n\n\tv2p := new(value[string])\n\tset(v2p, \"c\")\n\tif got, want := get(v2p), \"c\"; got != want {\n\t\tpanic(fmt.Sprintf(\"get() == %d, want %d\", got, want))\n\t}\n\n\tv2p.set(\"d\")\n\tif got, want := v2p.get(), \"d\"; got != want {\n\t\tpanic(fmt.Sprintf(\"get() == %d, want %d\", got, want))\n\t}\n}\n"

// Preserve the untouched official Go1.26.3 generic value get/set program,
// with its one ordinary valid silent no-argument case. Use the normal
// source-first compiler and linked Rust path; dormant diagnostics are not run.
func TestTypedIRUntouchedOfficialValueLinkedParity(t *testing.T) {
	original := map[string]string{"go.mod": "module example.test/official_value\n\ngo 1.26.3\n", "value.go": typedIRPrivateOriginalValue}
	pins := map[string]string{"go.mod": "c93bb50f444cde603ac9b843570e1a60f931011515597b9f6a075e789b935c6c", "value.go": "daed61fa553579326e3bbf4caaef8d7dfc2b11135984a1869d449cea768fad84"}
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
				return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/value.rs", linkedRust: []string{"src/go/value.rs"}, ordinaryArgvMatrix: &typedIRNumericParityArgvMatrix{argv0: "value", rows: []typedIRNumericParityArgvCase{{name: "ordinary", args: []string{}, status: 0, stdout: "", stderr: ""}}}, verifyEmission: func(t *testing.T, generated string) {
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
					if row.Go != "value.go" || row.Rust != "src/go/value.rs" || row.Package != "example.test/official_value" || row.Role != "production" || row.SHA256 != pins[row.Go] || len(read(row.Rust)) == 0 {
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
