package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

const typedIRPrivateOriginalList = "// run\n\n// Copyright 2021 The Go Authors. All rights reserved.\n// Use of this source code is governed by a BSD-style\n// license that can be found in the LICENSE file.\n\npackage main\n\nimport (\n\t\"fmt\"\n)\n\ntype Ordered interface {\n\t~int | ~int8 | ~int16 | ~int32 | ~int64 |\n\t\t~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |\n\t\t~float32 | ~float64 |\n\t\t~string\n}\n\n// _List is a linked list of ordered values of type T.\ntype _List[T Ordered] struct {\n\tnext *_List[T]\n\tval  T\n}\n\nfunc (l *_List[T]) Largest() T {\n\tvar max T\n\tfor p := l; p != nil; p = p.next {\n\t\tif p.val > max {\n\t\t\tmax = p.val\n\t\t}\n\t}\n\treturn max\n}\n\ntype OrderedNum interface {\n\t~int | ~int8 | ~int16 | ~int32 | ~int64 |\n\t\t~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr |\n\t\t~float32 | ~float64\n}\n\n// _ListNum is a linked _List of ordered numeric values of type T.\ntype _ListNum[T OrderedNum] struct {\n\tnext *_ListNum[T]\n\tval  T\n}\n\nconst Clip = 5\n\n// ClippedLargest returns the largest in the list of OrderNums, but a max of 5.\n// Test use of untyped constant in an expression with a generically-typed parameter\nfunc (l *_ListNum[T]) ClippedLargest() T {\n\tvar max T\n\tfor p := l; p != nil; p = p.next {\n\t\tif p.val > max && p.val < Clip {\n\t\t\tmax = p.val\n\t\t}\n\t}\n\treturn max\n}\n\nfunc main() {\n\ti3 := &_List[int]{nil, 1}\n\ti2 := &_List[int]{i3, 3}\n\ti1 := &_List[int]{i2, 2}\n\tif got, want := i1.Largest(), 3; got != want {\n\t\tpanic(fmt.Sprintf(\"got %d, want %d\", got, want))\n\t}\n\n\tb3 := &_List[byte]{nil, byte(1)}\n\tb2 := &_List[byte]{b3, byte(3)}\n\tb1 := &_List[byte]{b2, byte(2)}\n\tif got, want := b1.Largest(), byte(3); got != want {\n\t\tpanic(fmt.Sprintf(\"got %d, want %d\", got, want))\n\t}\n\n\tf3 := &_List[float64]{nil, 13.5}\n\tf2 := &_List[float64]{f3, 1.2}\n\tf1 := &_List[float64]{f2, 4.5}\n\tif got, want := f1.Largest(), 13.5; got != want {\n\t\tpanic(fmt.Sprintf(\"got %f, want %f\", got, want))\n\t}\n\n\ts3 := &_List[string]{nil, \"dd\"}\n\ts2 := &_List[string]{s3, \"aa\"}\n\ts1 := &_List[string]{s2, \"bb\"}\n\tif got, want := s1.Largest(), \"dd\"; got != want {\n\t\tpanic(fmt.Sprintf(\"got %s, want %s\", got, want))\n\t}\n\n\tj3 := &_ListNum[int]{nil, 1}\n\tj2 := &_ListNum[int]{j3, 32}\n\tj1 := &_ListNum[int]{j2, 2}\n\tif got, want := j1.ClippedLargest(), 2; got != want {\n\t\tpanic(fmt.Sprintf(\"got %d, want %d\", got, want))\n\t}\n\tg3 := &_ListNum[float64]{nil, 13.5}\n\tg2 := &_ListNum[float64]{g3, 1.2}\n\tg1 := &_ListNum[float64]{g2, 4.5}\n\tif got, want := g1.ClippedLargest(), 4.5; got != want {\n\t\tpanic(fmt.Sprintf(\"got %f, want %f\", got, want))\n\t}\n}\n"

// Preserve the untouched official Go1.26.3 generic recursive ordered list program,
// with its one ordinary valid silent no-argument case. Use the normal
// source-first compiler and linked Rust path; dormant diagnostics are not run.
func TestTypedIRUntouchedOfficialListLinkedParity(t *testing.T) {
	original := map[string]string{"go.mod": "module example.test/official_list\n\ngo 1.26.3\n", "list.go": typedIRPrivateOriginalList}
	pins := map[string]string{"go.mod": "9526e99f6f7dfff71cd58b54932424a18a3eeb3e2d307d413206ff4ebbcf6f14", "list.go": "6033f2f7946109ef61d1d343feced14572d9546921b210ab6c71f27c7c98bff7"}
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
				return typedIRNumericParityLinkedFixture{root: root, inputs: inputs, mainRust: "src/go/list.rs", linkedRust: []string{"src/go/list.rs"}, ordinaryArgvMatrix: &typedIRNumericParityArgvMatrix{argv0: "list", rows: []typedIRNumericParityArgvCase{{name: "ordinary", args: []string{}, status: 0, stdout: "", stderr: ""}}}, verifyEmission: func(t *testing.T, generated string) {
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
					if row.Go != "list.go" || row.Rust != "src/go/list.rs" || row.Package != "example.test/official_list" || row.Role != "production" || row.SHA256 != pins[row.Go] || len(read(row.Rust)) == 0 {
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
