package compiler

import "testing"

func TestNativeStartupUTF8ExportsAreExact(t *testing.T) {
	p := startupStrconvTestPackage(t, `package ordinary
import text "unicode/utf8"
func initial(s string) (rune, int) { return text.DecodeRuneInString(s) }
func ascii(b byte) bool { return b < text.RuneSelf }
func bad() rune { return text.RuneError }
`, `package ordinary
import text "unicode/utf8"
func other(s string) bool { return text.ValidString(s) }
`)
	a, b := p.Files[0], p.Files[1]
	q := nativeStartupUTF8Uses(p, a, a.Imports[0])
	if q == nil || len(q.calls) != 1 ||
		nativeStartupUTF8Uses(p, b, b.Imports[0]) != nil ||
		nativeStartupUTF8Uses(p, b, a.Imports[0]) != nil {
		t.Fatal("exact direct string decoder and its two scalar constants need one complete physical binding")
	}
	if q.owns(nil, p, a, a.Imports[0]) {
		t.Fatal("typed inventory alone cannot be a startup authority")
	}
	for n := range q.calls {
		if (Emitter{c: &Compiler{}, p: p}).emitClosedStartupUTF8(n) != "" {
			t.Fatal("default startup must not activate the new adapter")
		}
	}
}

func TestNativeStartupUTF8RefusesUnownedPeer(t *testing.T) {
	for _, body := range []string{
		`var f = u.DecodeRuneInString`,
		`var r, n = u.DecodeRuneInString("ab")`,
		`func f(s string) { defer u.DecodeRuneInString(s) }`,
		`func f(s string) int { return u.RuneCountInString(s) }`,
		`func f(b []byte) (rune, int) { return u.DecodeLastRune(b) }`,
	} {
		p := startupStrconvTestPackage(t, "package ordinary\nimport u \"unicode/utf8\"\n"+
			"func direct(s string) (rune, int) { return u.DecodeRuneInString(s) }\n"+body)
		f := p.Files[0]
		if nativeStartupUTF8Uses(p, f, f.Imports[0]) != nil {
			t.Fatalf("an unproved peer got startup permission: %s", body)
		}
	}
}
