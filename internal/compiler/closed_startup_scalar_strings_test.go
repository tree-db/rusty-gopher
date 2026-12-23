package compiler

import "testing"

func TestStartupScalarStringsPhysicalBinding(t *testing.T) {
	const first = `package ordinary
import text "strings"
func split(s string) (string, string, bool) { return text.Cut(s, "=") }
func has(s string) bool { return text.HasPrefix(s, "$") }
func trim(s string) string { return text.TrimPrefix(s, "\xff") }
`
	p := startupStrconvTestPackage(t, first, `package ordinary
import text "strings"
func unknown(s string) string { return text.Join([]string{s}, "") }
`)
	a, b := p.Files[0], p.Files[1]
	trims := startupScalarStringCalls(p, a, a.Imports[0])
	if len(trims) != 1 {
		t.Fatal("the exact imported native byte-string calls should include the original TrimPrefix")
	}
	for n, site := range trims {
		if site.pkg != p || site.fn.Name() != "TrimPrefix" ||
			(Emitter{c: &Compiler{}, p: p}).emitClosedStartupTrimPrefix(n) != "" {
			t.Fatal("typed TrimPrefix must not activate without installed scoped startup")
		}
	}
	if startupScalarStringCalls(p, b, b.Imports[0]) != nil ||
		startupScalarStringCalls(p, b, a.Imports[0]) != nil {
		t.Fatal("another file's qualifier cannot inherit the first file's binding proof")
	}
}

func TestStartupScalarStringsDeclinesUnprovedUses(t *testing.T) {
	for _, tc := range []struct{ name, body string }{
		{"runtime-prefix", `func f(s, prefix string) string { return text.TrimPrefix(s, prefix) }`},
		{"first-pass-init", `var message = text.TrimPrefix("abc", "a")`},
		{"function-value", `var l = text.HasPrefix
func f(s string) string { return text.TrimPrefix(s, "a") }`},
		{"same-file-unknown", `func f(s string) string { return text.TrimPrefix(s, "a") }
func other(s string) string { return text.ToUpper(s) }`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := startupStrconvTestPackage(t, "package ordinary\nimport text \"strings\"\n"+tc.body)
			f := p.Files[0]
			if startupScalarStringCalls(p, f, f.Imports[0]) != nil {
				t.Fatal("an unproved site must hold the entire physical binding")
			}
		})
	}
}
