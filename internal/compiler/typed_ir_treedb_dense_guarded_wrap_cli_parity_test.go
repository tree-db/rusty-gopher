package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"testing"
)

// Exact selected original TreeDB dense float32 and uint32 payload helpers.
// Only ordinary valid row shapes, finite values, copy and buffer semantics.
func TestTypedIRTreeDBDenseGuardedWrapCurrentCLIParity(t *testing.T) {
	const module = "example.invalid/treedb-dense-payload"
	const expected = "float-encode true 24 32 true 91\nfloat-byte 0 0\nfloat-byte 1 0\nfloat-byte 2 160\nfloat-byte 3 63\nfloat-byte 4 0\nfloat-byte 5 0\nfloat-byte 6 32\nfloat-byte 7 192\nfloat-byte 8 0\nfloat-byte 9 0\nfloat-byte 10 0\nfloat-byte 11 0\nfloat-byte 12 0\nfloat-byte 13 0\nfloat-byte 14 12\nfloat-byte 15 65\nfloat-byte 16 0\nfloat-byte 17 0\nfloat-byte 18 128\nfloat-byte 19 190\nfloat-byte 20 0\nfloat-byte 21 0\nfloat-byte 22 128\nfloat-byte 23 65\nfloat-decode true 6 8 true 88\nfloat-value 0 5\nfloat-value 1 -10\nfloat-value 2 0\nfloat-value 3 35\nfloat-value 4 -1\nfloat-value 5 64\nfloat-independent 44 5\nfloat-grow-encode true 16 16 true 77 78\nfloat-grow-byte 0 0\nfloat-grow-byte 1 0\nfloat-grow-byte 2 80\nfloat-grow-byte 3 192\nfloat-grow-byte 4 0\nfloat-grow-byte 5 0\nfloat-grow-byte 6 240\nfloat-grow-byte 7 64\nfloat-grow-byte 8 0\nfloat-grow-byte 9 0\nfloat-grow-byte 10 0\nfloat-grow-byte 11 63\nfloat-grow-byte 12 0\nfloat-grow-byte 13 0\nfloat-grow-byte 14 0\nfloat-grow-byte 15 64\nfloat-grow-decode true 4 4 true 55\nfloat-grow-value 0 -13\nfloat-grow-value 1 30\nfloat-grow-value 2 2\nfloat-grow-value 3 8\nfloat-grow-independent 55 192\nuint-encode true 24 32 true 92\nuint-byte 0 1\nuint-byte 1 0\nuint-byte 2 0\nuint-byte 3 0\nuint-byte 4 0\nuint-byte 5 1\nuint-byte 6 0\nuint-byte 7 0\nuint-byte 8 1\nuint-byte 9 0\nuint-byte 10 1\nuint-byte 11 0\nuint-byte 12 0\nuint-byte 13 0\nuint-byte 14 0\nuint-byte 15 0\nuint-byte 16 120\nuint-byte 17 86\nuint-byte 18 52\nuint-byte 19 18\nuint-byte 20 255\nuint-byte 21 255\nuint-byte 22 255\nuint-byte 23 255\nuint-decode true 6 8 true 99\nuint-value 0 1\nuint-value 1 256\nuint-value 2 65537\nuint-value 3 0\nuint-value 4 305419896\nuint-value 5 4294967295\nuint-independent 45 1\nuint-grow-encode true 16 16 true 79 80\nuint-grow-byte 0 42\nuint-grow-byte 1 0\nuint-grow-byte 2 0\nuint-grow-byte 3 0\nuint-grow-byte 4 0\nuint-grow-byte 5 16\nuint-grow-byte 6 0\nuint-grow-byte 7 0\nuint-grow-byte 8 0\nuint-grow-byte 9 0\nuint-grow-byte 10 0\nuint-grow-byte 11 1\nuint-grow-byte 12 1\nuint-grow-byte 13 1\nuint-grow-byte 14 0\nuint-grow-byte 15 0\nuint-grow-decode true 4 4 true 56\nuint-grow-value 0 42\nuint-grow-value 1 4096\nuint-grow-value 2 16777216\nuint-grow-value 3 257\nuint-grow-independent 56 42\n"
	typedIRReadableNamingCurrentCLIParity(t, typedIRReadableNamingParityFixture{
		layout:                    "readable",
		aliases:                   map[string]string{module: "treedb_dense_payload", module + "/typedcolumn": "typedcolumn"},
		packages:                  map[string]string{"main.go": module, "typedcolumn/dense.go": module + "/typedcolumn", "typedcolumn/dense_exercise.go": module + "/typedcolumn", "typedcolumn/fixed_width.go": module + "/typedcolumn", "typedcolumn/granule.go": module + "/typedcolumn", "typedcolumn/part_image_decode.go": module + "/typedcolumn", "typedcolumn/scalar_float.go": module + "/typedcolumn"},
		expectedStderr:            expected,
		canonicalStockIterStartup: true,
		sourceLoader: func(t *testing.T) map[string]string {
			t.Helper()
			root := filepath.Join("..", "..", "testdata", "typed_ir", "treedb_dense_guarded_wrap")
			read := func(name string, n int, hash string) string {
				t.Helper()
				p := filepath.Join(root, filepath.FromSlash(name))
				info, err := os.Lstat(p)
				if err != nil || !info.Mode().IsRegular() || info.Size() != int64(n) {
					t.Fatal("different exact TreeDB dense payload input", name, err)
				}
				raw, err := os.ReadFile(p)
				sum := sha256.Sum256(raw)
				if err != nil || len(raw) != n || hex.EncodeToString(sum[:]) != hash {
					t.Fatal("different exact TreeDB dense payload input bytes", name, err)
				}
				return string(raw)
			}
			read("LICENSE-TreeDB", 1071, "6e9e9b2eba48804d5cc3835ad63993a5a7298c0efc89d30654332195737e92cb")
			read("actual-evidence.json", 6153, "40a56ba8cb22478b77323c111a814ba0cc9cff587ce7f6b4bdd002bdcc957717")
			if read("expected.stderr", 2165, "a9f68dd5b3fedefd834b8b948b53929ca48c04c6294e7ccbb10a03b40bfc9d72") != expected {
				t.Fatal("different actual valid dense native oracle")
			}
			return map[string]string{
				"main.go":                          read("main.go.txt", 112, "7a05cee38f38a31889fb85cdb574ccc3163d4d78e0473f00d3b72d5014973bb7"),
				"typedcolumn/dense.go":             read("typedcolumn/dense.go.txt", 2250, "fb8e8395a59f55fe7c4c2ab8f4ef4a3e43a294a1dc7a736881b736245f09ee08"),
				"typedcolumn/dense_exercise.go":    read("typedcolumn/dense_exercise.go.txt", 2549, "42407335db1c15108809e1b9a6b425992dce1b551a83eabe8fedd20822d7a637"),
				"typedcolumn/fixed_width.go":       read("typedcolumn/fixed_width.go.txt", 1154, "3edaa03990c9092e9d89cd9e3f909f2361c376d9b6ba15b6ef09b9045512ab60"),
				"typedcolumn/granule.go":           read("typedcolumn/granule.go.txt", 372, "81adfffc1957b0b0ccf132e304655828efb94716a3a09c0b64c768061949bc03"),
				"typedcolumn/part_image_decode.go": read("typedcolumn/part_image_decode.go.txt", 310, "1e2498c110f422c98c4b0bcf62af9e2f92e8a389dce44ca01b5d41a4b8298995"),
				"typedcolumn/scalar_float.go":      read("typedcolumn/scalar_float.go.txt", 299, "cb2fd26626de9f608976d43ab9cf06395369edf2881ded359a18098a006cc1b8"),
				"go.mod":                           read("go.mod.txt", 55, "83c8c3767e9b99f6426c68449734d2782b84206869a40a78b7570ce15efadf0f"),
			}
		},
		verifySources: func(t *testing.T, readFile func(string, string) []byte, plain, readable string) {
			t.Helper()
			for _, layout := range []string{plain, readable} {
				raw := readFile(layout, "src/go/typedcolumn/dense.rs")
				if bytes.Count(raw, []byte("formatted_error(")) != 7 || bytes.Count(raw, []byte("Some(1usize)")) != 2 {
					t.Fatal("different original selected dense guarded wrapping body", layout)
				}
			}
		},
	})
}
