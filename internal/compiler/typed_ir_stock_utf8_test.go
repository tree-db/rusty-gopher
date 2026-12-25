package compiler

import (
	"strings"
	"testing"
)

func TestTypedIRStaticUTF8StartupBoundary(t *testing.T) {
	for _, row := range []struct {
		name, body, refusal string
	}{
		{"static", "const B = 2; var a = [1]struct{ low, high uint8 }{{1, B}}", ""},
		{"exported", "var A = [1]uint8{1}", "exported or blank"},
		{"side effect", "func init() { println(1) }", "initializer or foreign"},
		{"dynamic nested", "func f() uint8 { println(1); return 1 }; var a = [1]uint8{f()}", "compile-time fixed-value"},
		{"dynamic copy", "var a = [1]uint8{1}; var b = a", "compile-time fixed-value"},
		{"heap", "var a = []uint8{1}", "compile-time fixed-value"},
		{"import", "import _ \"runtime\"", "an import or changed"},
		{"linkage", "//go:linkname f runtime.f\nfunc f()", "unmodeled directive"},
	} {
		t.Run(row.name, func(t *testing.T) {
			err := typedIRCheckStaticStockSource("unicode/utf8", "utf8", []byte("package utf8\n"+row.body+"\n"))
			if row.refusal == "" {
				if err != nil {
					t.Fatal(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), row.refusal) {
				t.Fatalf("unexpected startup diagnosis: %v", err)
			}
		})
	}
}
