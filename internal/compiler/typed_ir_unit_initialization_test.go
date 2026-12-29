package compiler

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Call only in a generated runtime subtest, after checking the Go
// translation. Qualification must always exercise the Rust side.
func requireTypedIRUnitRust(t *testing.T) {
	t.Helper()
	for _, name := range []string{"cargo", "rustc"} {
		if err := exec.Command(name, "--version").Run(); err != nil {
			if os.Getenv("CI") == "true" || os.Getenv("GITHUB_ACTIONS") == "true" {
				t.Fatalf("required Rust tool %s unavailable: %v", name, err)
			}
			t.Skipf("local Rust tool %s unavailable: %v", name, err)
		}
	}
}

func TestTypedIRUnitInitialization(t *testing.T) {
	typedIRMathPureTestProfile(t)
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	translate := func(t *testing.T, dir string, want bool) string {
		t.Helper()
		out := filepath.Join(t.TempDir(), "crate")
		os.Args = []string{"go2rust", "translate", "--backend", "typed-ir", "--source", dir,
			"--package", ".", "--tests", "unit", "--postprocess", "none", "--out", out}
		status := Run()
		_, err := os.Lstat(out)
		if want {
			if status != 0 || err != nil {
				t.Fatalf("unit translation: status %d, stat %v", status, err)
			}
		} else if status != 2 || !os.IsNotExist(err) {
			t.Fatalf("expected refusal before publication: status %d, stat %v", status, err)
		}
		return out
	}
	runHarness := func(t *testing.T, out string) {
		t.Helper()
		t.Run("runtime", func(t *testing.T) {
			requireTypedIRUnitRust(t)
			cmd := exec.Command("cargo", "test", "--locked", "--offline", "--test", "original_go")
			cmd.Dir = out
			if data, err := cmd.CombinedOutput(); err != nil || strings.Contains(string(data), "usage from main") {
				t.Fatalf("generated unit harness: %v\n%s", err, data)
			}
		})
	}
	module := func(t *testing.T, files map[string]string) string {
		t.Helper()
		dir := t.TempDir()
		for name, body := range files {
			path := filepath.Join(dir, name)
			if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
				t.Fatal(err)
			}
			if err := os.WriteFile(path, []byte(body), 0600); err != nil {
				t.Fatal(err)
			}
		}
		return dir
	}
	t.Run("constant siblings require no executable task graph", func(t *testing.T) {
		dir := module(t, map[string]string{
			"go.mod":       "module example.org/constorder\n\ngo 1.23\n",
			"a/a.go":       "package a\nvar X = 1\n",
			"b/b.go":       "package b\nvar Y = 1+1\n",
			"main.go":      "package main\nimport (\"example.org/constorder/a\"; \"example.org/constorder/b\")\nfunc result() int { return a.X*10+b.Y }\nfunc main(){ println(result()) }\n",
			"main_test.go": "package main\nimport \"testing\"\nfunc TestValues(t *testing.T){ if result()!=12 { t.Fatal(result()) } }\n",
		})
		for _, mode := range []string{"omit", "unit"} {
			p, err := loadTypedIR(dir, ".", mode)
			if err != nil {
				t.Fatal(err)
			}
			if p.ordinaryStartup != nil || p.needsExecutableStartup() || len(p.InitPackages) != 3 {
				t.Fatalf("%s: inspected executable for independent constant assignments", mode)
			}
		}
		runHarness(t, translate(t, dir, true))
	})
	t.Run("stock task delays sibling", func(t *testing.T) {
		files := map[string]string{
			"go.mod":         "module example.org/order\n\ngo 1.23\n",
			"state/state.go": "package state\nvar Value int\n",
			"a/a.go": `package a
import ("example.org/order/state"; "fmt")
func init(){ fmt.Println(17); state.Value = state.Value*10+1 }
`,
			"b/b.go": `package b
import "example.org/order/state"
func init(){ state.Value = state.Value*10+2 }
`,
			"order.go": `package order
import (_ "example.org/order/a"; _ "example.org/order/b"; "example.org/order/state")
func Value() int { return state.Value }
`,
			"order_test.go": `package order
import "testing"
func TestSiblings(t *testing.T){ if Value()!=21 { t.Fatal("order",Value()) } }
`,
		}
		for _, reverse := range []bool{false, true} {
			if reverse {
				files["a/a.go"] = strings.ReplaceAll(strings.ReplaceAll(files["a/a.go"], "; \"fmt\"", ""), "fmt.Println(17); ", "")
				files["b/b.go"] = strings.ReplaceAll(files["b/b.go"], "func init(){", "import \"fmt\"\nfunc init(){ fmt.Println(17);")
				files["order_test.go"] = strings.ReplaceAll(files["order_test.go"], "!=21", "!=12")
			}
			dir := module(t, files)
			cmd := exec.Command("go", "test", "-count=1", ".")
			cmd.Dir = dir
			if data, err := cmd.CombinedOutput(); err != nil {
				t.Fatalf("original siblings: %v\n%s", err, data)
			}
			runHarness(t, translate(t, dir, true))
			p, err := loadTypedIR(dir, ".", "unit")
			if err != nil {
				t.Fatal(err)
			}
			if p.ordinaryStartup == nil || len(p.InitPackages) != 4 {
				t.Fatal("missing executable startup order")
			}
			delete(p.ordinaryStartup.edges, "fmt")
			var out strings.Builder
			if err := (irRustEmitter{p: p}).writePackageInitializers(&out); err == nil || out.Len() != 0 {
				t.Fatalf("stale executable order produced %q with err %v", out.String(), err)
			}
		}
	})
	t.Run("command", func(t *testing.T) {
		translate(t, filepath.Join("..", "..", "tooling", "ci", "testdata", "private-main"), true)
	})
	t.Run("test variants", func(t *testing.T) {
		dir := module(t, map[string]string{
			"go.mod": `module example.org/initdemo

go 1.26.3
`,
			"dep/dep.go": `package dep

var State = 1
func init() { State = State*10 + 2 }
`,
			"lib.go": `package initdemo

import "example.org/initdemo/dep"

var State = dep.State*10 + 3
func init() { State = State*10 + 4 }
func Value() int { return State }
`,
			"lib_test.go": `package initdemo

import "testing"

func init() { State = State*10 + 5 }
func TestObserve(t *testing.T) {
    if State != 123456 { t.Fatal("wrong startup order") }
    State++
}
`,
			"external_test.go": `package initdemo_test

import (
    d "example.org/initdemo"
    "testing"
)

func init() { d.State = d.State*10 + 6 }
func TestAfter(t *testing.T) {
    if d.Value() != 123457 { t.Fatal("did not share state") }
}
`,
		})
		runHarness(t, translate(t, dir, true))
		p, err := loadTypedIR(dir, ".", "unit")
		if err != nil {
			t.Fatal(err)
		}
		if len(p.TestRoots) != 2 || len(p.InitPackages) != 3 || p.Entry != 0 {
			t.Fatal("expected two original tests and one shared package graph", p.InitPackages)
		}
		order := p.InitPackages
		for _, stale := range [][]IRPackageID{
			order[:2], {order[0], order[1], order[1]}, {order[1], order[0], order[2]},
		} {
			p.InitPackages = stale
			var b strings.Builder
			if err := (irRustEmitter{p: p}).writePackageInitializers(&b); err == nil || b.Len() != 0 {
				t.Fatalf("stale startup %v wrote %q with err %v", stale, b.String(), err)
			}
		}
	})
	t.Run("dormant command", func(t *testing.T) {
		dir := module(t, map[string]string{
			"go.mod": "module example.org/dormant\n\ngo 1.26.3\n",
			"main.go": `package main
import ("fmt"; "os")
func main(){ fmt.Println("usage from main"); os.Exit(2) }
`,
			"main_test.go": "package main\nimport \"testing\"\nfunc TestUnit(t *testing.T){}\n",
		})
		runHarness(t, translate(t, dir, true))
		if err := os.WriteFile(filepath.Join(dir, "main_test.go"), []byte(`package main
import "testing"
func TestUnit(t *testing.T){ main() }
`), 0600); err != nil {
			t.Fatal(err)
		}
		translate(t, dir, false)
	})
	for _, c := range []struct {
		name, source string
		ok           bool
	}{
		{"renamed", "import printpkg \"fmt\"\nfunc main(){ printpkg.Println(1) }", true},
		{"dot import", `import . "fmt"
func main(){ Println(1) }`, true},
		{"dot import exit", `import (. "fmt"; . "os")
func main(){ (Println)(1); (Exit)(2) }`, true},
		{"dot value", `import . "fmt"
func main(){ f:=Println; f(1) }`, false},
		{"dot indirect exit", `import (. "fmt"; . "os")
func main(){ Println(1); f:=Exit; f(2) }`, false},
		{"blank", "import _ \"fmt\"\nfunc main(){}", false},
		{"exit only", `import "os"
func main(){ os.Exit(2) }`, false},
		{"unused os", `import ("fmt"; _ "os")
func main(){fmt.Println(1)}`, false},
		{"indirect exit", `import ("fmt"; "os")
func main(){fmt.Println(1); f:=os.Exit; f(2)}`, false},
		{"other", "import _ \"os\"\nfunc main(){}", false},
		{"dynamic", "import \"fmt\"\nfunc main(){ f:=fmt.Println; f(1) }", false},
		{"dynamic startup", "import \"fmt\"\nvar f = fmt.Println\nfunc init(){f(1)}\nfunc main(){}", false},
		{"ordinary use", "import \"fmt\"\nfunc init(){fmt.Println(1)}\nfunc main(){ select{} }", true},
		{"unrelated dead code", "import \"fmt\"\nfunc other(){fmt.Println(1)}\nfunc main(){}", false},
	} {
		t.Run(c.name, func(t *testing.T) {
			dir := module(t, map[string]string{
				"go.mod":       "module example.org/unit\n\ngo 1.26.3\n",
				"main.go":      "package main\n" + c.source + "\n",
				"main_test.go": "package main\nimport \"testing\"\nfunc TestUnit(t *testing.T){}\n",
			})
			translate(t, dir, c.ok)
		})
	}
	t.Run("test-only main does not own production imports", func(t *testing.T) {
		for _, production := range []bool{false, true} {
			files := map[string]string{
				"go.mod":         "module example.org/helper\n\ngo 1.26.3\n",
				"helper_test.go": "package main\nimport \"fmt\"\nfunc main(){ fmt.Println(\"helper\") }\n",
				"unit_test.go":   "package main\nimport \"testing\"\nfunc TestHelper(t *testing.T){}\n",
			}
			if production {
				files["ordinary.go"] = "package main\nconst C = 1\n"
			}
			translate(t, module(t, files), false)
		}
	})
	t.Run("test selection precedes command proof", func(t *testing.T) {
		dir := module(t, map[string]string{
			"go.mod":       "module example.org/unit\n\ngo 1.26.3\n",
			"main.go":      "package main\nimport \"fmt\"\nfunc main(){ f:=fmt.Println; f(1) }\n",
			"main_test.go": "package main\nimport \"testing\"\nfunc TestMain(m *testing.M){}\n",
		})
		if _, err := loadTypedIR(dir, ".", "unit"); err == nil || !strings.Contains(err.Error(), "custom original TestMain") {
			t.Fatalf("test selection error lost: %v", err)
		}
	})
}
