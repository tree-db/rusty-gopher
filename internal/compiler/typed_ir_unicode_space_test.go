package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypedIRImportOnlyUnicodeSpaceMustBeInactive(t *testing.T) {
	p := &IRProgram{}
	q := &typedIRInterfacePlanner{program: p}
	s := &preparedTypedIRStock{program: p, owner: q}
	q.stock = s
	rows, err := typedIRImportOnlyKnownProviders(p, q)
	if err != nil || len(rows) != 2 || rows[0].role != "interface" || rows[0].owner != q ||
		rows[1].role != "stock" || rows[1].owner != s {
		t.Fatalf("unexpected inactive provider census: %v, %v", rows, err)
	}
	s.unicodeSpace = &typedIRUnicodeSpaceProvider{}
	if rows, err := typedIRImportOnlyKnownProviders(p, q); err == nil || rows != nil ||
		!strings.Contains(err.Error(), "unicode.IsSpace provider is outside dependency capsule scope") {
		t.Fatalf("active ordinary unicode provider was not refused: %v, %v", rows, err)
	}
}

func TestTypedIRUnicodeSpace(t *testing.T) {
	typedIRMathPureTestProfile(t)
	before := os.Args
	t.Cleanup(func() { os.Args = before })
	for _, tc := range []struct {
		name, extra string
		ok          bool
	}{
		{"positive", "", true},
		{"neighbor", "func extra() bool { return unicode.IsDigit('5') }", false},
		{"replace", "func init() { unicode.White_Space = unicode.Digit }", false},
		{"indirect", "func init() { p := unicode.White_Space; p.R16[0].Hi = 10 }", false},
		{"properties", "func init() { unicode.Properties[\"White_Space\"].R16[0].Lo = 0 }", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := t.TempDir()
			files := map[string]string{
				"go.mod": "module example.org/spaces\n\ngo 1.26.3\n",
				"space.go": `package spaces

import "unicode"

func space(r rune) bool { return unicode.IsSpace(r) }
func IsSpace(r rune) bool { return r == -1 }
` + tc.extra,
				"space_test.go": `package spaces

import "testing"

func TestSpace(t *testing.T) {
    if space(-1) || !IsSpace(-1) || IsSpace(9) || !space(9) || !space(13) || !space(0x85) ||
        !space(0xa0) || !space(0x1680) || space(0x200b) || !space(0x2028) ||
        !space(0x3000) || space(0xfeff) || space(0x110000) { t.Fatal("different whitespace") }
}
`,
			}
			for name, body := range files {
				if err := os.WriteFile(filepath.Join(src, name), []byte(body), 0600); err != nil {
					t.Fatal(err)
				}
			}
			run := func(t *testing.T, dir, tool string, args ...string) {
				cmd := exec.Command(tool, args...)
				cmd.Dir = dir
				if out, err := cmd.CombinedOutput(); err != nil {
					t.Fatalf("%v: %v\n%s", args, err, out)
				}
			}
			if tc.ok {
				run(t, src, "go", "test", "-count=1", ".")
			} else {
				run(t, src, "go", "test", "-c", "-o", filepath.Join(t.TempDir(), "native"), ".")
			}
			out := filepath.Join(t.TempDir(), "crate")
			os.Args = []string{"go2rust", "translate", "--backend", "typed-ir", "--source", src, "--package", ".", "--tests", "unit", "--postprocess", "none", "--out", out}
			status := Run()
			_, err := os.Lstat(out)
			if tc.ok {
				if status != 0 || err != nil {
					t.Fatalf("status %d, %v", status, err)
				}
				t.Run("runtime", func(t *testing.T) {
					requireTypedIRUnitRust(t)
					run(t, out, "cargo", "test", "--locked", "--offline", "--test", "original_go")
				})
			} else if status != 2 || !os.IsNotExist(err) {
				t.Fatalf("expected refusal before publication, got %d, %v", status, err)
			}
		})
	}
}

func TestTypedIRUnicodeSpaceRanges(t *testing.T) {
	typedIRMathPureTestProfile(t)
	before := os.Args
	t.Cleanup(func() { os.Args = before })
	src := t.TempDir()
	for name, body := range map[string]string{
		"go.mod": "module example.org/ranges\n\ngo 1.26.3\n",
		"main.go": `package main

import ("unicode"; "fmt")

func main() {
    inside := false
    first := rune(0)
    for r := rune(-1); r <= 0x110000; r++ {
        space := unicode.IsSpace(r)
        if space && !inside { first = r }
        if !space && inside { fmt.Println(first, r-1) }
        inside = space
    }
    if inside { fmt.Println(first, 0x110000) }
}
`,
	} {
		if err := os.WriteFile(filepath.Join(src, name), []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	run := func(t *testing.T, dir, tool string, args ...string) string {
		cmd := exec.Command(tool, args...)
		cmd.Dir = dir
		output, err := cmd.Output()
		if err != nil {
			t.Fatalf("%v: %v", args, err)
		}
		return string(output)
	}
	want := run(t, src, "go", "run", ".")
	out := filepath.Join(t.TempDir(), "crate")
	os.Args = []string{"go2rust", "translate", "--backend", "typed-ir", "--source", src,
		"--package", ".", "--tests", "omit", "--postprocess", "none", "--out", out}
	if status := Run(); status != 0 {
		t.Fatalf("command translation status %d", status)
	}
	t.Run("runtime", func(t *testing.T) {
		requireTypedIRUnitRust(t)
		if got := run(t, out, "cargo", "run", "--locked", "--offline", "--quiet"); got != want || want == "" {
			t.Fatalf("IsSpace ranges differ: Go %q, Rust %q", want, got)
		}
	})
}
