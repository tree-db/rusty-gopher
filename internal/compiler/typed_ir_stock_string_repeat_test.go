package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestTypedIRStringsRepeat(t *testing.T) {
	typedIRMathPureTestProfile(t)
	before := os.Args
	t.Cleanup(func() { os.Args = before })
	for _, tc := range []struct {
		name, code, extra string
		ok                bool
	}{
		{"unit", `if s.Repeat("▄ ",Count+2)!="▄ ▄ ▄ ▄ " || s.Repeat("x",0)!="" || s.Repeat("",3)!="" || s.Repeat("\xff",1)!="\xff" || Repeat("x",3)!="user" { t.Fatal("repeat") }`, `const Count=2
func Repeat(a string,b int) string { return "user" }`, true},
		{"limit", `if len(s.Repeat("é",1<<19))!=1<<20 {t.Fatal("wrong byte length")}`, "", true},
		{"negative", `s.Repeat("a",-1)`, "", false},
		{"overflow", `s.Repeat("ab",1<<62)`, "", false},
		{"large", `s.Repeat("",1<<21)`, "", false},
		{"large-result", `s.Repeat("é",1<<20)`, "", false},
		{"cumulative", `s.Repeat("a",1<<20);s.Repeat("a",1)`, "", false},
		{"count-variable", `n:=2;s.Repeat("a",n)`, "", false},
		{"text-variable", `x:="z";s.Repeat(x,3)`, "", false},
		{"indirect", `fn:=s.Repeat; fn("a",3)`, "", false},
		{"neighbor", `s.Repeat("a",1);s.Clone("a")`, "", false},
		{"unused-neighbor", `s.Repeat("a",1)`, `func other() string{return s.Clone("y")}`, false},
		{"sibling-init", `s.Repeat("a",1)`, "", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			src := t.TempDir()
			files := map[string]string{"go.mod": "module example.org/reps\n\ngo 1.23\n",
				"reps.go":      "package reps\n",
				"reps_test.go": "package reps\nimport (\"testing\";s \"strings\")\n" + tc.extra + "\nfunc TestRepeat(t *testing.T){" + tc.code + "}\n",
			}
			if tc.name == "sibling-init" {
				files["reps.go"] = "package reps\nimport _ \"example.org/reps/side\"\n"
				if err := os.Mkdir(filepath.Join(src, "side"), 0700); err != nil {
					t.Fatal(err)
				}
				files["side/side.go"] = "package side\nfunc init(){println(13)}\n"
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

func TestTypedIRStringsRepeatCommand(t *testing.T) {
	typedIRMathPureTestProfile(t)
	before := os.Args
	t.Cleanup(func() { os.Args = before })
	src := t.TempDir()
	for name, body := range map[string]string{
		"go.mod": "module example.org/ranges\n\ngo 1.26.3\n",
		"main.go": `package main
import ("fmt"; s "strings")
func main(){fmt.Println(s.Index(s.Repeat("▄ ",int(2)), " "), s.Repeat(string("a"), 3))}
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
			t.Fatalf("strings results differ: Go %q, Rust %q", want, got)
		}
	})
}
