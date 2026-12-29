package compiler

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestTypedIRNamedLibraryCandidateTags(t *testing.T) {
	for _, tc := range []struct {
		flags, file string
		want        bool
	}{
		{"", "helper_windows.go", false},
		{"", "helper_linux_amd64_test.go", true},
		{"", "helper_linux_arm64.s", false},
		{"", "data_amd64.syso", true},
		{"-tags=extra,windows", "helper_windows.go", true},
		{"-tags=windows --tags=ordinary", "helper_windows.go", false},
		{"'-tags=windows arm64'", "helper_windows_arm64_test.go", true},
		{"-tags='windows'", "helper_windows.s", true},
	} {
		target, err := libraryFilenameContext(&typedIRStockProfile{GoOS: "linux", GoArch: "amd64", GoFlags: tc.flags})
		if err != nil {
			t.Fatal(err)
		}
		match, err := target.MatchFile("", tc.file)
		if got := match || err == errLibraryHeader; got != tc.want {
			t.Errorf("%q %s matched %t, error %v", tc.flags, tc.file, match, err)
		}
	}
}

func TestTypedIRNamedLibraryUnitModuleLink(t *testing.T) {
	root, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	nested := filepath.Join(root, "nested")
	if err := os.Mkdir(nested, 0700); err != nil {
		t.Fatal(err)
	}
	target := filepath.Join(root, "boundary")
	write := func(path, body string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	const content = "module example.org/first\n"
	write(target, content)
	if err := os.Symlink("../boundary", filepath.Join(nested, "go.mod")); err != nil {
		t.Fatal(err)
	}
	receipt, err := newTypedIRNamedLibraryReceipt(root, nested, nested)
	if err != nil {
		t.Fatal(err)
	}
	if err := receipt.recordPackage("example.org/first", nested, nested); err != nil {
		t.Fatal(err)
	}
	check := func(changed bool) {
		t.Helper()
		err := receipt.checkLive(root, "./nested")
		if (!changed && err != nil) || (changed && (err == nil || !strings.Contains(err.Error(), "module boundary"))) {
			t.Fatalf("module boundary changed=%v, got %v", changed, err)
		}
	}
	check(false)
	write(target, "module example.org/other\n")
	check(true)
	write(target, content)
	check(false)
	write(target+".next", content)
	if err := os.Rename(target+".next", target); err != nil {
		t.Fatal(err)
	}
	check(true)
}

func TestTypedIRNamedLibraryUnitStartup(t *testing.T) {
	typedIRMathPureTestProfile(t)
	dir := t.TempDir()
	for name, body := range map[string]string{
		"go.mod":     "module example.org/order\n\ngo 1.26.3\n",
		"a.b/a.go":   "package a\nimport (\"example.org/order/state\"; _ \"example.org/order/z\")\nfunc init(){state.X = state.X*10+1}\n",
		"a-b/b.go":   "package b\nimport \"example.org/order/state\"\nfunc init(){state.X = state.X*10+2}\n",
		"z/z.go":     "package z\nconst N = 1\n",
		"state/s.go": "package state\nvar X int\n",
		"order.go":   "package order\nimport (_ \"example.org/order/a.b\"; _ \"example.org/order/a-b\"; \"example.org/order/state\")\nfunc Read() int{return state.X}\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	p, err := loadTypedIR(dir, ".", "omit")
	if err != nil {
		t.Fatal(err)
	}
	s := p.ordinaryStartup
	if s == nil || s.library != "example.org/order" || s.launcher != "" || s.priorities["example.org/order/z"] != "" {
		t.Fatal("incorrect production startup graph")
	}
	var observed []string
	for _, id := range p.InitPackages {
		if len(p.Packages[id].InitFuncs) != 0 {
			observed = append(observed, p.Packages[id].Path)
		}
	}
	if strings.Join(observed, " ") != "example.org/order/a.b example.org/order/a-b" {
		t.Fatalf("unexpected sibling order: %v", observed)
	}
	t.Run("SDK replacement after staging", func(t *testing.T) {
		root := t.TempDir()
		selected := filepath.Join(root, "selected")
		replacement := filepath.Join(root, "replacement")
		for _, path := range []string{selected, replacement} {
			if err := os.Symlink(p.StockProfile.GoRoot, path); err != nil {
				t.Fatal(err)
			}
		}
		t.Setenv("GOROOT", selected)
		lib, err := loadTypedIR(dir, ".", "omit")
		if err != nil {
			t.Fatal(err)
		}
		if lib.ordinaryStartup == nil || lib.StockProfile.GoRoot != selected {
			t.Fatal("missing selected startup SDK")
		}
		plan, err := prepareTypedIRInitializedLibrary(lib, []string{"Read"})
		if err != nil {
			t.Fatal(err)
		}
		if err := emitTypedIRInitializedLibrary(lib, plan.planner, plan); err != nil {
			t.Fatal(err)
		}
		if err := lib.checkSourceSnapshot(); err != nil {
			t.Fatal(err)
		}
		parent := t.TempDir()
		dst := filepath.Join(parent, "crate")
		seen := false
		err = lib.publishInitializedLibrary(dst, func() error {
			files, err := filepath.Glob(filepath.Join(parent, ".go2rust-stage-*", "src", "lib.rs"))
			if err != nil || len(files) != 1 {
				t.Fatalf("missing staged library: %v %v", files, err)
			}
			seen = true
			return os.Rename(replacement, selected)
		})
		if !seen || err == nil || !strings.Contains(err.Error(), "startup SDK directory") {
			t.Fatalf("expected refusal after replacing SDK entry: %v", err)
		}
		if _, err := os.Lstat(dst); !os.IsNotExist(err) {
			t.Fatalf("published stale crate: %v", err)
		}
		assertNoLibraryStage(t, dst)
	})
	for _, flags := range []string{"-race", "-race -trimpath"} {
		t.Run(flags, func(t *testing.T) {
			t.Setenv("CGO_ENABLED", "1")
			t.Setenv("GOFLAGS", flags)
			raced, err := loadTypedIR(dir, ".", "omit")
			if err != nil {
				t.Fatal(err)
			}
			graph := raced.ordinaryStartup
			if graph == nil || graph.launcher != "" || graph.library != s.library {
				t.Fatal("race instrumented library needs its own startup graph")
			}
			var roots []string
			for _, id := range raced.InitPackages {
				if len(raced.Packages[id].InitFuncs) != 0 {
					roots = append(roots, raced.Packages[id].Path)
				}
			}
			if strings.Join(roots, " ") != strings.Join(observed, " ") {
				t.Fatalf("race changed sibling order: %v", roots)
			}
		})
	}
	t.Run("production with cache helper", func(t *testing.T) {
		helper, err := os.Executable()
		if err != nil {
			t.Fatal(err)
		}
		cache := t.TempDir()
		t.Setenv("GO2RUST_TEST_STARTUP_CACHE_DIR", cache)
		t.Setenv("GOCACHEPROG", "\""+helper+"\" -test.run=^TestTypedIRStartupCacheProgram$")
		if err := recheckLibrarySelection(p, ".", "omit"); err != nil {
			t.Fatal(err)
		}
		if entries, err := os.ReadDir(cache); err != nil || len(entries) == 0 {
			t.Fatal("cache helper did not publish production exports")
		}
	})
	p.InitPackages[0], p.InitPackages[1] = p.InitPackages[1], p.InitPackages[0]
	if err := recheckLibrarySelection(p, ".", "omit"); err == nil || !strings.Contains(err.Error(), "startup order") {
		t.Fatalf("stale production order: %v", err)
	}
	delete(s.edges, "example.org/order/a.b")
	if _, err := s.project(p); err == nil {
		t.Fatal("accepted incomplete production graph")
	}
}

func TestTypedIRNamedLibraryUnit(t *testing.T) {
	typedIRMathPureTestProfile(t)
	original := os.Args
	t.Cleanup(func() { os.Args = original })
	root := t.TempDir()
	mod := filepath.Join(root, "in")
	write := func(name, body string) {
		t.Helper()
		p := filepath.Join(mod, name)
		if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(body), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module example.org/numbers\n\ngo 1.26.3\n")
	write("dep/mid/leaf/leaf.go", "package leaf\nconst Start = 10\n")
	write("dep/dep.go", "package dep\nimport \"example.org/numbers/dep/mid/leaf\"\nvar Start = leaf.Start\nfunc init(){Start++}\n")
	write("testdep/mid/leaf/leaf.go", "package leaf\nconst State = 112\n")
	write("testdep/dep.go", "package testdep\nimport \"example.org/numbers/testdep/mid/leaf\"\nconst State = leaf.State\n")
	write("unrelated/leaf/ignored.txt", "unselected\n")
	const lib = `package numbers
import "example.org/numbers/dep"
var state = dep.Start
func init(){state++}
func Read() int {return state}
func private() int {return 0}
func Count(b []byte) int {return len(b)}
`
	write("lib.go", lib)
	const same = `package numbers
import "testing"
func init(){state += 100}
func TestFirst(t *testing.T){if Read()!=112{t.Fatal("state")}}
func ExtraForTests() int {return 0}
`
	write("lib_test.go", same)
	write("external_test.go", `package numbers_test
import ("testing"; n "example.org/numbers"; "example.org/numbers/testdep")
func TestSecond(t *testing.T){if n.Read()!=testdep.State || n.Count([]byte("ab"))!=2 {t.Fatal("state")}}
`)
	translate := func(t *testing.T, tag, mode, name string, want bool, flags ...string) string {
		t.Helper()
		t.Helper()
		out := filepath.Join(root, tag)
		os.Args = []string{"go2rust", "translate", "--source", mod, "--backend", "typed-ir", "--package", ".", "--out", out, "--postprocess", "none", "--tests", mode, "--crate-name", name}
		os.Args = append(os.Args, flags...)
		status := Run()
		_, err := os.Lstat(out)
		if !want {
			if status != 2 || !os.IsNotExist(err) {
				t.Fatalf("expected %s refusal without publication, status %d, stat %v", tag, status, err)
			}
		} else if status != 0 || err != nil {
			t.Fatalf("expected %s translation, status %d, stat %v", tag, status, err)
		}
		return out
	}
	read := func(root, name string) []byte {
		t.Helper()
		data, err := os.ReadFile(filepath.Join(root, name))
		if err != nil {
			t.Fatal(err)
		}
		return data
	}
	const flag = "--initialized-library-export"
	exports := []string{flag, "Read", "--initialized-library-byte-input-export", "Count"}
	link := func(t *testing.T, name, target string) {
		t.Helper()
		path := filepath.Join(mod, name)
		if err := os.Symlink(target, path); err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { os.Remove(path) })
	}
	both := translate(t, "unit", "unit", "auto", true, exports...)
	prod := translate(t, "omit", "omit", "auto", true, exports...)
	for _, rel := range []string{"Cargo.lock", "go2rust-manifest.json", "go2rust-typed-ir.json", "src/lib.rs", "src/go/lib.rs"} {
		if !bytes.Equal(read(prod, rel), read(both, rel)) {
			t.Fatalf("tests changed production artifact %s", rel)
		}
	}
	cargo := string(read(both, "Cargo.toml"))
	if !strings.Contains(cargo, automaticCrateName("example.org/numbers")) || !strings.Contains(cargo, "unit/src/go_test_main.rs") || strings.Contains(string(read(prod, "Cargo.toml")), "[[test]]") {
		t.Fatal("wrong Cargo identities or test targets")
	}
	if data := string(read(both, "unit/go2rust-original-test-roots.json")); !strings.Contains(data, "TestFirst") || !strings.Contains(data, "TestSecond") {
		t.Fatal(data)
	}
	t.Run("ordinary flags", func(t *testing.T) {
		t.Setenv("GOFLAGS", "-tags=feature")
		write("feature.go", "//go:build feature\n\npackage numbers\nfunc Feature() int { return 99 }\n")
		defer os.Remove(filepath.Join(mod, "feature.go"))
		translate(t, "feature", "omit", "auto", true, flag, "Feature")
		translate(t, "feature_unit", "unit", "auto", true, flag, "Feature")
	})
	t.Run("excluded symlink", func(t *testing.T) {
		write("helper.txt", "package numbers\nconst Extra = 1\n")
		write("helper_windows.s", "// platform-excluded Go assembly\n")
		t.Cleanup(func() { os.Remove(filepath.Join(mod, "helper_windows.s")) })
		link(t, "helper_windows.go", "helper.txt")
		translate(t, "excluded_link_omit", "omit", "auto", true, flag, "Read")
		translate(t, "excluded_link_unit", "unit", "auto", true, flag, "Read")
	})
	t.Run("selected symlink", func(t *testing.T) {
		write("helper.txt", "package numbers\nconst Extra = 1\n")
		link(t, "helper.go", "helper.txt")
		translate(t, "selected_link_omit", "omit", "auto", false, flag, "Read")
		translate(t, "selected_link_unit", "unit", "auto", false, flag, "Read")
	})
	t.Run("excluded link to FIFO", func(t *testing.T) {
		if runtime.GOOS != "linux" {
			t.Skip("exercise a Linux FIFO")
		}
		fifo := filepath.Join(mod, "pipe")
		if b, err := exec.Command("mkfifo", fifo).CombinedOutput(); err != nil {
			t.Fatalf("mkfifo: %v: %s", err, b)
		}
		link(t, "helper_windows.go", "pipe")
		translate(t, "fifo_link", "omit", "auto", true, flag, "Read")
		translate(t, "fifo_link_unit", "unit", "auto", true, flag, "Read")
	})
	translate(t, "byte", "unit", "named_bytes", true, exports[2:]...)
	translate(t, "private", "unit", "named", false, flag, "private")
	translate(t, "test_export", "unit", "named", false, flag, "ExtraForTests")
	translate(t, "duplicate", "unit", "named", false, flag, "Read", "--crate-name", "two")
	translate(t, "bad", "unit", "mod", false, flag, "Read")
	translate(t, "resource", "unit", "named", false, "--initialized-library-resource-factory", "Read")
	translate(t, "diagnostic", "unit", "named", false, flag, "Read", "--diagnostics", filepath.Join(root, "report"))
	t.Run("stale", func(t *testing.T) {
		modules := &typedIRMaintenanceModuleSnapshot{}
		p, err := loadOrdinaryLibrarySources(mod, ".", modules)
		if err != nil {
			t.Fatal(err)
		}
		plan, err := prepareTypedIRInitializedLibrary(p, []string{"Read"})
		if err != nil {
			t.Fatal(err)
		}
		// Emission consumes stock ownership. Check the binding while the
		// planner is prepared, before writing either graph.
		old := plan.roots[0]
		plan.roots[0].Name = "ExtraForTests"
		if plan.recheck(p, plan.planner) == nil {
			t.Fatal("accepted stale export")
		}
		plan.roots[0] = old
		if err := emitTypedIRInitializedLibrary(p, plan.planner, plan); err != nil {
			t.Fatal(err)
		}
		var unit *IRProgram
		out := filepath.Join(root, "stale")
		if runTypedIRProduct(&unit, p.Compiler.root, ".", out, "none", "", "unit", "", "", "", typedIRMaintenanceOptions{}, typedIRDiagnosticOptions{}, false, "", "", false, false) != 0 {
			t.Fatal("missing original unit graph")
		}
		for _, graph := range []struct {
			mode    string
			program *IRProgram
		}{{"omit", p}, {"unit", unit}} {
			t.Run(graph.mode+" toolchain", func(t *testing.T) {
				original := graph.program.StockProfile
				t.Cleanup(func() { graph.program.StockProfile = original })
				for _, mutate := range []func(*typedIRStockProfile){
					func(s *typedIRStockProfile) { s.GoVersion += "-different" },
					func(s *typedIRStockProfile) { s.GoRoot += "-different" },
					func(s *typedIRStockProfile) { s.GoFlags = "-tags=unrelated" },
				} {
					changed := *original
					mutate(&changed)
					graph.program.StockProfile = &changed
					if err := recheckLibrarySelection(graph.program, ".", graph.mode); err == nil || !strings.Contains(err.Error(), "toolchain") {
						t.Errorf("accepted different %s toolchain with identical sources: %v", graph.mode, err)
					}
				}
			})
		}
		t.Run("added production file", func(t *testing.T) {
			write("late.go", "package numbers\nfunc init(){state++}\n")
			defer os.Remove(filepath.Join(mod, "late.go"))
			var changed *IRProgram
			if runTypedIRProduct(&changed, p.Compiler.root, ".", out, "none", "", "unit", "", "", "", typedIRMaintenanceOptions{}, typedIRDiagnosticOptions{}, false, "", "", false, false) != 0 {
				t.Fatal("missing augmented graph")
			}
			if err := plan.attachOriginalTests(changed); err == nil || !strings.Contains(err.Error(), "late.go") {
				t.Fatalf("missed added production initializer: %v", err)
			}
		})
		checkLate := func(t *testing.T, mode, name, body string, tests *IRProgram, refusal string) {
			t.Helper()
			driver, err := exec.LookPath("go")
			if err != nil {
				t.Fatal(err)
			}
			bin := t.TempDir()
			dest := filepath.Join(mod, name)
			t.Cleanup(func() { os.Remove(dest) })
			t.Setenv("LIBRARY_GO", driver)
			t.Setenv("LIBRARY_LATE", dest)
			t.Setenv("LIBRARY_MODE", mode)
			t.Setenv("LIBRARY_BODY", body)
			// Change the real input only after the last go list has produced
			// its output. The earlier check and all known file bytes agree.
			shim := `#!/bin/sh
"$LIBRARY_GO" "$@" || exit $?
if [ "$1" = list ]; then
    mode=omit
    for arg in "$@"; do
        if [ "$arg" = -test ]; then mode=unit; fi
    done
    if [ "$mode" = "$LIBRARY_MODE" ]; then
        printf '%s' "$LIBRARY_BODY" > "$LIBRARY_LATE"
    fi
fi
`
			if err := os.WriteFile(filepath.Join(bin, "go"), []byte(shim), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			dst := filepath.Join(t.TempDir(), "crate")
			err = p.Compiler.publishFilesChecked(dst, "none", func() error {
				return plan.checkLibrarySources(modules, tests, ".")
			})
			if got, readErr := os.ReadFile(dest); readErr != nil || string(got) != body {
				t.Fatalf("file not installed after list: %v", readErr)
			}
			_, statErr := os.Lstat(dst)
			if refusal != "" && (err == nil || !strings.Contains(err.Error(), refusal) || !os.IsNotExist(statErr)) {
				t.Fatalf("expected %s candidate-change refusal without publication: %v, stat %v", mode, err, statErr)
			}
			assertNoLibraryStage(t, dst)
			if refusal == "" && (err != nil || statErr != nil) {
				t.Fatalf("did not publish unchanged %s graph: %v, stat %v", mode, err, statErr)
			}
		}
		t.Run("late production", func(t *testing.T) {
			checkLate(t, "omit", "after.go", "package numbers\nfunc init(){state++}\n", nil, "source candidates")
		})
		t.Run("late dependency", func(t *testing.T) {
			checkLate(t, "omit", "dep/after.go", "package dep\nfunc init(){Start++}\n", nil, "source candidates")
		})
		t.Run("late assembly in production", func(t *testing.T) {
			checkLate(t, "omit", "after.s", "// newly selected Go assembly\n", nil, "source candidates")
		})
		t.Run("late ignored candidates", func(t *testing.T) {
			for _, name := range []string{"after_test.go", "_after.s", ".after.go", "after_windows.go", "after_linux_arm64.s"} {
				t.Run(name, func(t *testing.T) {
					checkLate(t, "omit", name, "ignored by the Go loader\n", nil, "")
				})
			}
		})
		if err := plan.attachOriginalTests(unit); err != nil {
			t.Fatal(err)
		}
		t.Run("late tests", func(t *testing.T) {
			checkLate(t, "unit", "after_test.go", "package numbers\nimport \"testing\"\nfunc TestLater(t *testing.T){}\n", unit, "source candidates")
		})
		t.Run("late assembly in test dependency", func(t *testing.T) {
			checkLate(t, "unit", "testdep/after.s", "// newly selected Go assembly\n", unit, "source candidates")
		})
		t.Run("late constraint behind identical link", func(t *testing.T) {
			write("constraint.txt", "//go:build ignoredlate\n\npackage testdep\nconst Extra = 1\n")
			link(t, "testdep/constraint.go", "../constraint.txt")
			checkLate(t, "unit", "constraint.txt", "package testdep\nconst Extra = 1\n", unit, "source candidates")
		})
		t.Run("late production module boundary", func(t *testing.T) {
			checkLate(t, "omit", "dep/mid/go.mod", "module elsewhere.example/production\n\ngo 1.26.3\n", nil, "module boundary")
		})
		t.Run("late test-only module boundary", func(t *testing.T) {
			checkLate(t, "unit", "testdep/mid/go.mod", "module elsewhere.example/testonly\n\ngo 1.26.3\n", unit, "module boundary")
		})
		t.Run("late unrelated module boundary", func(t *testing.T) {
			checkLate(t, "unit", "unrelated/go.mod", "module elsewhere.example/unrelated\n\ngo 1.26.3\n", unit, "")
		})
		if err := plan.checkLibrarySources(modules, unit, "."); err != nil {
			t.Fatal(err)
		}
		write("late_test.go", "//go:build ignoredlate\n\npackage numbers\n")
		if err := plan.checkLibrarySources(modules, unit, "."); err != nil {
			t.Fatalf("ignored test changed selection: %v", err)
		}
		write("late_test.go", "package numbers\nimport \"testing\"\nfunc TestLater(t *testing.T){}\n")
		if plan.checkLibrarySources(modules, unit, ".") == nil {
			t.Fatal("accepted new original test")
		}
		if err := os.Remove(filepath.Join(mod, "late_test.go")); err != nil {
			t.Fatal(err)
		}
		write("lib_test.go", same+"// changed\n")
		if plan.checkLibrarySources(modules, unit, ".") == nil {
			t.Fatal("accepted changed test source")
		}
		write("lib_test.go", same)
		module := string(read(mod, "go.mod"))
		write("go.mod", module+"// changed\n")
		if plan.checkLibrarySources(modules, unit, ".") == nil {
			t.Fatal("accepted changed module")
		}
		write("go.mod", module)
		if _, err := os.Lstat(out); !os.IsNotExist(err) {
			t.Fatalf("unit preparation published output: %v", err)
		}
	})
	write("lib_test.go", same+"func TestMain(m *testing.M){}\n")
	translate(t, "test_failure", "unit", "named", false, flag, "Read")
	write("lib_test.go", same)
	t.Run("selected foreign source", func(t *testing.T) {
		write("testdep/selected.s", "// selected by Go only with the unit graph\n")
		t.Cleanup(func() { os.Remove(filepath.Join(mod, "testdep/selected.s")) })
		translate(t, "foreign_omit", "omit", "auto", true, flag, "Read")
		translate(t, "foreign_unit", "unit", "auto", false, flag, "Read")
	})
	write("foreign.go", "package numbers\nimport _ \"os\"\n")
	translate(t, "foreign", "unit", "named", false, flag, "Read")
}

func assertNoLibraryStage(t *testing.T, dst string) {
	t.Helper()
	stages, err := filepath.Glob(filepath.Join(filepath.Dir(dst), ".go2rust-stage-*"))
	if err != nil || len(stages) != 0 {
		t.Fatalf("publication left staging paths: %v, %v", stages, err)
	}
}

func TestTypedIRNamedLibraryUnitDirectoryAlias(t *testing.T) {
	typedIRMathPureTestProfile(t)
	for _, mode := range []string{"omit", "unit"} {
		t.Run(mode, func(t *testing.T) {
			root := t.TempDir()
			alias := filepath.Join(root, "aliased")
			outputs := t.TempDir()
			owner := "library.go"
			if mode == "unit" {
				owner = "library_test.go"
			}
			for name, source := range map[string]string{
				"go.mod":          "module example.org/aliases\n\ngo 1.26.3\n",
				"library.go":      "package aliases\nimport \"example.org/aliases/first\"\nfunc Read() int { return first.Value }\n",
				"library_test.go": "package aliases\nimport \"testing\"\nfunc TestRead(t *testing.T) { if Read()!=3 { t.Fatal(\"value\") } }\n",
				"first/first.go":  "package first\nvar Value int\nfunc init() { Value=3 }\n",
				"old/second.go":   "package second\nvar Value int\nfunc init() { Value=4 }\n",
				"new/second.go":   "package second\nvar Value int\nfunc init() { Value=4 }\n",
			} {
				if name == owner {
					source = strings.Replace(source, "\nimport ", "\nimport _ \"example.org/aliases/aliased\"\nimport ", 1)
				}
				path := filepath.Join(root, name)
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(source), 0600); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.Symlink("old", alias); err != nil {
				t.Fatal(err)
			}
			source := filepath.Join(t.TempDir(), "source")
			if err := os.Symlink(root, source); err != nil {
				t.Fatal(err)
			}
			modules := &typedIRMaintenanceModuleSnapshot{}
			p, err := loadOrdinaryLibrarySources(source, ".", modules)
			if err != nil {
				t.Fatal(err)
			}
			plan, err := prepareTypedIRInitializedLibrary(p, []string{"Read"})
			if err != nil {
				t.Fatal(err)
			}
			if err := emitTypedIRInitializedLibrary(p, plan.planner, plan); err != nil {
				t.Fatal(err)
			}
			var unit *IRProgram
			if mode == "unit" {
				if runTypedIRProduct(&unit, root, ".", filepath.Join(outputs, "prepare"), "none", "", "unit", "", "", "", typedIRMaintenanceOptions{}, typedIRDiagnosticOptions{}, false, "", "", false, false) != 0 {
					t.Fatal("missing original unit graph")
				}
				if err := plan.attachOriginalTests(unit); err != nil {
					t.Fatal(err)
				}
			}
			check := func() error { return plan.checkLibrarySources(modules, unit, ".") }
			stable := filepath.Join(outputs, "stable")
			if err := p.publishInitializedLibrary(stable, check); err != nil {
				t.Fatalf("unchanged in-module alias did not publish: %v", err)
			}
			assertNoLibraryStage(t, stable)
			for _, change := range []string{"removed", "retargeted"} {
				t.Run("source "+change, func(t *testing.T) {
					if err := os.Remove(source); err != nil {
						t.Fatal(err)
					}
					t.Cleanup(func() {
						os.Remove(source)
						if err := os.Symlink(root, source); err != nil {
							t.Fatal(err)
						}
					})
					if change == "retargeted" {
						if err := os.Symlink(t.TempDir(), source); err != nil {
							t.Fatal(err)
						}
					}
					dst := filepath.Join(outputs, change)
					err := p.publishInitializedLibrary(dst, check)
					if _, statErr := os.Lstat(dst); err == nil || !strings.Contains(err.Error(), "source root") || !os.IsNotExist(statErr) {
						t.Fatalf("expected source root refusal before publication, got %v, stat %v", err, statErr)
					}
					assertNoLibraryStage(t, dst)
				})
			}

			driver, err := exec.LookPath("go")
			if err != nil {
				t.Fatal(err)
			}
			bin := t.TempDir()
			t.Setenv("LIBRARY_GO", driver)
			t.Setenv("LIBRARY_ALIAS", alias)
			t.Setenv("LIBRARY_ALIAS_MODE", mode)
			t.Setenv("LIBRARY_FIRST_LIST", filepath.Join(bin, "first-list"))
			// The independent initializers require a startup export replay.
			// The first list supplies the paths used for parsing. Retarget
			// only after the second list has consumed them and written JSON.
			shim := `#!/bin/sh
"$LIBRARY_GO" "$@" || exit $?
if [ "$1" = list ]; then
    mode=omit
    for arg in "$@"; do
        if [ "$arg" = -test ]; then mode=unit; fi
    done
    if [ "$mode" = "$LIBRARY_ALIAS_MODE" ]; then
        if [ -e "$LIBRARY_FIRST_LIST" ]; then
            ln -s new "$LIBRARY_ALIAS.replacement" &&
                mv -fT "$LIBRARY_ALIAS.replacement" "$LIBRARY_ALIAS" || exit 1
        else
            touch "$LIBRARY_FIRST_LIST" || exit 1
        fi
    fi
fi
`
			if err := os.WriteFile(filepath.Join(bin, "go"), []byte(shim), 0700); err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", bin+string(os.PathListSeparator)+os.Getenv("PATH"))
			dst := filepath.Join(outputs, "changed")
			err = p.publishInitializedLibrary(dst, check)
			if now, readErr := os.Readlink(alias); readErr != nil || now != "new" {
				t.Fatalf("alias not retargeted after startup export replay: %q, %v (publication: %v)", now, readErr, err)
			}
			_, statErr := os.Lstat(dst)
			if err == nil || !strings.Contains(err.Error(), "package directory") || !os.IsNotExist(statErr) {
				t.Fatalf("expected late %s directory-change refusal without publication: %v, stat %v", mode, err, statErr)
			}
			assertNoLibraryStage(t, dst)
		})
	}
}
