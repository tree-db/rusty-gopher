package compiler

import (
	"bytes"
	"go/ast"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypedIRUnicodeRuneClients(t *testing.T) {
	const body = `package offset
import (u "unicode";s "strings")
func IsNumber(r rune) bool {return r=='!'}
func Word(r rune)bool{return u.IsLetter(r)||u.IsNumber(r)}
func Lower(r rune)rune{return u.ToLower(r)}
func Space(r rune)bool{return u.IsSpace(r)}
func Fold(x string) string {return s.ToLower(x)}
`
	const tests = `package offset
import "testing"
func TestWords(t *testing.T) {
    if !Word('字') || !Word('Ⅲ') || !Word('½') || !Word('𐐀') || Word('!') || Word(0x301) ||
       !IsNumber('!') || !Space(0x2028) || Space(-1) || Word(0x110000) || Word(-1) ||
       Lower('K')!='k' || Lower('İ')!='i' || Lower('𐐀')!='𐐨' || Lower(-1)!=-1 ||
       Lower(0x110000)!=0x110000 || Fold("A\xffZ")!="a�z" {t.Fatal("classification or case")}
}
`
	const bad = "direct Unicode package use is outside case projection"
	checkTypedIRStringUnits(t, true, []stringUnitCase{
		{"lower", body, tests, ""},
		{"table", body + "func dormant(){ u.Letter=u.Number }", tests, bad},
		{"alias", body + "func dormant(){ a:=u.CaseRanges; a[0].Lo=1 }", tests, bad},
		{"sibling", body + "func dormant(){ u.IsDigit(0) }", tests, bad},
		{"as value", body + "func dormant(){ f:=u.ToLower;_ = f }", tests, bad},
		{"test alias", body, strings.Replace(tests, "import \"testing\"", "import (\"testing\"; x \"unicode\")", 1) + "func dormant(){x.Properties[\"White_Space\"].R16[0].Lo=1}", bad},
		{"letter only", `package offset
import u "unicode"
func OK(r rune) bool {return u.IsLetter(r)}
`, `package offset
import "testing"
func TestOne(t *testing.T){if !OK('Ω') || OK('½'){t.Fatal("letter")}}
`, ""},
		{"number only", `package offset
import "unicode"
func OK(r rune) bool {return unicode.IsNumber(r)}
`, `package offset
import "testing"
func TestOne(t *testing.T){if OK('Ω') || !OK('½'){t.Fatal("number")}}
`, ""},
		{"lower only", `package offset
import u "unicode"
func Fold(r rune)rune{return u.ToLower(r)}
`, `package offset
import "testing"
func TestOne(t *testing.T){if Fold('Ω')!='ω'{t.Fatal("case")}}
`, ""},
	})
}

func TestTypedIRUnicodeRuneDomain(t *testing.T) {
	typedIRMathPureTestProfile(t)
	before := os.Args
	t.Cleanup(func() { os.Args = before })
	src := t.TempDir()
	// A transition list represents every membership interval. Emit each
	// nonidentity mapping individually, including the full surrogate range.
	const body = `package main
import ("fmt";u "unicode")
func main(){
    letter, number := false,false
    for r:=rune(-1);r<=0x110000;r++ {
        a:=u.IsLetter(r)
        b:=u.IsNumber(r)
        lower:=u.ToLower(r)
        if letter!=a || number!=b || lower!=r {
            fmt.Println(r,a,b,lower)
        }
        letter=a
        number=b
    }
}
`
	for name, data := range map[string]string{"go.mod": "module example.org/domain\n\ngo 1.26.3\n", "main.go": body} {
		if err := os.WriteFile(filepath.Join(src, name), []byte(data), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(dir, bin string, args ...string) []byte {
		t.Helper()
		cmd := exec.Command(bin, args...)
		cmd.Dir = dir
		got, err := cmd.Output()
		if err != nil {
			t.Fatalf("running %q: %v", cmd.Args, err)
		}
		return got
	}
	want := run(src, "go", "run", ".")
	out := filepath.Join(t.TempDir(), "out")
	os.Args = []string{"go2rust", "translate", "--backend", "typed-ir", "--source", src, "--package", ".", "--tests", "omit", "--postprocess", "none", "--out", out}
	if status := Run(); status != 0 {
		t.Fatalf("command status %d", status)
	}
	data, err := os.ReadFile(filepath.Join(out, "src", "go_native_unicode_space.rs"))
	if err != nil || bytes.Contains(data, []byte("fn is_space(")) || bytes.Contains(data, []byte("fn is_digit(")) {
		t.Fatalf("incorrect operation roster: %v", err)
	}
	t.Run("runtime", func(t *testing.T) {
		requireTypedIRUnitRust(t)
		for _, flags := range [][]string{nil, {"--release"}} {
			args := append([]string{"run", "--locked", "--offline", "--quiet"}, flags...)
			got := run(out, "cargo", args...)
			if len(want) == 0 || !bytes.Equal(want, got) {
				t.Fatalf("different classification transitions or lowercase mappings in %v: %d vs %d bytes", flags, len(want), len(got))
			}
		}
	})
}

// These mutations happen after planning. The final asset must still be bound
// to the same calls, declarations, startup and selected table operations.
func TestTypedIRUnicodeRunePublication(t *testing.T) {
	typedIRMathPureTestProfile(t)
	dir := t.TempDir()
	for name, src := range map[string]string{
		"go.mod": "module example.invalid/classify\n\ngo 1.26.3\n",
		"main.go": `package main
import "unicode"
func main() {
    r:=rune(8547)
    if unicode.IsLetter(r) || unicode.IsSpace(r) { panic("unexpected") }
    if !unicode.IsNumber(r) || unicode.ToLower(r)!=8563 { panic("miss") }
}
`,
	} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0600); err != nil {
			t.Fatal(err)
		}
	}
	p, err := loadTypedIR(dir, ".", "omit")
	if err != nil {
		t.Fatal(err)
	}
	q, s, err := typedIRErrorsJoinPrepareOrdinary(p)
	if err != nil || s == nil || s.unicodeSpace == nil {
		t.Fatalf("prepare: %v", err)
	}
	u := s.unicodeSpace
	publish := func() error { return s.appendAssets(p, q, new(strings.Builder), map[string][]byte{}) }
	if err = publish(); err != nil {
		t.Fatal(err)
	}
	check := func(reason string, change func() func()) {
		t.Helper()
		restore := change()
		err := publish()
		restore()
		if err == nil {
			t.Errorf("published %s", reason)
		}
		if err := publish(); err != nil {
			t.Fatalf("restoring %s: %v", reason, err)
		}
	}
	if len(u.sites) != 4 || len(u.ranges) == 0 {
		t.Fatal("lost calls or tables")
	}
	check("linker alias", func() func() {
		file := p.Packages[1].Source.Files[0]
		old := file.Comments
		file.Comments = append(file.Comments, &ast.CommentGroup{List: []*ast.Comment{{Text: "//go:linkname shadow unicode.Letter"}}})
		return func() { file.Comments = old }
	})
	var calls []*IRInstr
	for _, f := range p.Functions {
		for _, b := range f.Blocks[1:] {
			for j := range b.Instrs {
				i := &b.Instrs[j]
				if op := u.operation(*i); op == unicodeRuneIsNumber || op == unicodeRuneIsLetter {
					calls = append(calls, i)
				}
			}
		}
	}
	if len(calls) != 2 {
		t.Fatal("predicate census")
	}
	i := calls[0]
	check("same-shape substitution", func() func() { old := i.Symbol; i.Symbol = calls[1].Symbol; return func() { i.Symbol = old } })
	check("wrong arity", func() func() { old := i.Inputs; i.Inputs = nil; return func() { i.Inputs = old } })
	check("unplanned result", func() func() { old := i.Results; i.Results = nil; return func() { i.Results = old } })
	check("missing table", func() func() { old := u.ops; u.ops &^= unicodeRuneToLower; return func() { u.ops = old } })
	check("altered whitespace", func() func() { u.ranges[0][0]++; return func() { u.ranges[0][0]-- } })
	check("detached descriptor", func() func() { s.unicodeSpace = nil; return func() { s.unicodeSpace = u } })
	check("wrong declaration", func() func() {
		old := u.fn
		u.fn = u.fn.Pkg().Scope().Lookup("IsLetter").(*types.Func)
		return func() { u.fn = old }
	})
	if _, err := typedIRUnicodeRuneData(unicodeRuneIsUpper); err == nil {
		t.Fatal("unplanned operation admitted")
	}
}
