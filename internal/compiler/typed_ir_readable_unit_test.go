package compiler

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestTypedIRReadableUnit(t *testing.T) {
	typedIRMathPureTestProfile(t)
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	translate := func(t *testing.T, dir string, want bool, extra ...string) string {
		t.Helper()
		out := filepath.Join(t.TempDir(), "crate")
		os.Args = []string{"go2rust", "translate", "--backend", "typed-ir", "--source", dir, "--package", ".", "--tests", "unit", "--postprocess", "none", "--out", out, "--rust-layout", "readable"}
		os.Args = append(os.Args, extra...)
		s := Run()
		_, err := os.Lstat(out)
		if !want {
			if s != 2 || !os.IsNotExist(err) {
				t.Fatalf("refusal published: %d %v", s, err)
			}
			return ""
		}
		if s != 0 || err != nil {
			t.Fatalf("readable original unit translation: %d %v", s, err)
		}
		for _, name := range []string{"main.rs", "lib.rs"} {
			if _, err := os.Lstat(filepath.Join(out, "src", name)); !os.IsNotExist(err) {
				t.Fatal("unexpected production root", name)
			}
		}
		b, err := os.ReadFile(filepath.Join(out, "src", "go_test_main.rs"))
		if err != nil || !bytes.Contains(b, []byte("mod go_test_report;")) || bytes.Contains(b, []byte("ir_pkg_")) {
			t.Fatalf("unreadable harness: %v", err)
		}
		return out
	}
	private := filepath.Join("..", "..", "tooling", "ci", "testdata", "private-main")
	variants := filepath.Join("..", "..", "testdata", "typed_ir", "test_variants")
	t.Run("private", func(t *testing.T) { translate(t, private, true) })
	t.Run("variants", func(t *testing.T) { translate(t, variants, true) })
	t.Run("collisions", func(t *testing.T) {
		var prior string
		for i := 0; i < 2; i++ {
			dir := t.TempDir()
			for name, src := range map[string]string{
				"go.mod":      "module example.org/go_testing\n\ngo 1.26.3\n",
				"mod.go":      "package go_testing\nfunc private(match int) int {return match+1}\nfunc Value()int{return private(8)}\n",
				"mod_test.go": "package go_testing\nimport \"testing\"\nfunc TestInner(t *testing.T){if private(3)!=4{t.Fail()}}\n",
				"lib_test.go": "package go_testing_test\nimport (\"testing\"; g \"example.org/go_testing\")\nfunc TestOuter(t *testing.T){if g.Value()!=9{t.Fail()}}\n",
			} {
				if err := os.WriteFile(filepath.Join(dir, name), []byte(src), 0600); err != nil {
					t.Fatal(err)
				}
			}
			out := translate(t, dir, true)
			if i > 0 {
				err := filepath.WalkDir(out, func(name string, d os.DirEntry, err error) error {
					if err != nil || d.IsDir() {
						return err
					}
					rel, err := filepath.Rel(out, name)
					if err != nil {
						return err
					}
					a, err := os.ReadFile(name)
					if err != nil {
						return err
					}
					b, err := os.ReadFile(filepath.Join(prior, rel))
					if err != nil {
						return err
					}
					if !bytes.Equal(a, b) {
						t.Fatalf("changed on relocation: %s", rel)
					}
					return nil
				})
				if err != nil {
					t.Fatal(err)
				}
			}
			prior = out
		}
	})
	for _, flags := range [][]string{{"--rust-layout", "readable-locals"}, {"--rust-layout", "readable-modules"}, {"--postprocess", "fix"}, {"--append-profile", "go1.26.3-linux-amd64-v1-heap"}, {"--diagnostics", filepath.Join(t.TempDir(), "report")}} {
		translate(t, private, false, flags...)
	}
}

func TestTypedIRReadableUnitOwner(t *testing.T) {
	typedIRMathPureTestProfile(t)
	p, err := loadTypedIR(filepath.Join("..", "..", "testdata", "typed_ir", "test_variants"), ".", "unit")
	if err != nil {
		t.Fatal(err)
	}
	var roots []typedIRRoot
	for _, root := range p.TestRoots {
		roots = append(roots, typedIRRoot{Func: root.Object})
	}
	b, err := prepareTypedIRReachableFunctions(p, roots...)
	if err != nil {
		t.Fatal(err)
	}
	if err = lowerTypedIRInstances(p, b); err != nil {
		t.Fatal(err)
	}
	if err = bindTypedIRTestRoots(p, b); err != nil {
		t.Fatal(err)
	}
	p.Compiler.typedIRReadableModules, p.Compiler.typedIRReadableLocals = true, true
	m, err := newTypedIRReadableModuleEmission(p, b)
	if err != nil {
		t.Fatal(err)
	}
	orig := p.TestRoots[0]
	p.TestRoots[0].Package = p.TestRoots[1].Package
	if orig.Package == p.TestRoots[0].Package {
		t.Fatal("missing independent variant")
	}
	if _, err = newTypedIRReadableModuleEmission(p, b); err == nil {
		t.Fatal("wrong original package identity accepted")
	}
	p.TestRoots[0] = orig
	p.readableModulePlan = m.plan
	defer func() { p.readableModulePlan = nil }()
	p.TestRoots[0], p.TestRoots[1] = p.TestRoots[1], p.TestRoots[0]
	if err = m.finish("src/go_test_main.rs", "test", map[string][]byte{"src/go_test_main.rs": []byte("test")}); err == nil || !strings.Contains(err.Error(), "root") {
		t.Fatalf("did not reject stale test order at root boundary: %v", err)
	}
	if len(p.Compiler.files) != 0 {
		t.Fatal("invalid variant generated files")
	}
}
