package compiler

import (
	"bytes"
	"encoding/hex"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

const archiveUnitMain = `package main
import "example.test/base"
var State = base.Seed.N + 1
func init() { State *= 2; base.Report("local init", State) }
func main() { base.Report("production", State) }
`
const archiveUnitInternal = `package main
import "testing"
func TestState(t *testing.T) {
	if State != 14 { t.Fatal("incorrect local state", State) }
}
`
const archiveUnitExternal = `package main_test
import (
	"example.test/command"
	"example.test/middle"
	"testing"
)
func TestState(t *testing.T) {
	if main.State != 14 || middle.Value.N != 14 { t.Fatal("incorrect imported state") }
}
`

func archiveUnitFixture(t *testing.T) string {
	t.Helper()
	archiveTestProfile(t)
	return archiveTestMakeFixture(t, archiveUnitVariation())
}

func archiveUnitVariation() archiveTestVariation {
	return archiveTestVariation{
		base: archiveTestBase,
		main: archiveUnitMain,
		baseMembers: []archiveTestMember{{"donor_test.go", `package base
import "testing"
func TestDonorIsExcluded(t *testing.T) { t.Fatal("donor tests are not selected") }
`}},
		localMembers: []archiveTestMember{
			{"same_test.go", archiveUnitInternal},
			{"external_test.go", archiveUnitExternal},
		},
	}
}

func runArchiveUnitHarness(t *testing.T, out string) string {
	t.Helper()
	return runArchiveUnitProfile(t, out, false)
}

func runArchiveUnitProfile(t *testing.T, out string, release bool) string {
	t.Helper()
	return runArchiveUnitOwners(t, out, true, release)
}

func runArchiveUnitOwners(t *testing.T, out string, internal, release bool, internalLogs ...string) string {
	t.Helper()
	work := t.TempDir()
	receipt := filepath.Join(work, "original-go.json")
	cmd := exec.Command("cargo", "test", "--locked", "--offline", "--test", "original_go")
	if release {
		cmd.Args = append(cmd.Args, "--release")
	}
	tools := t.TempDir()
	for _, name := range []string{"cargo", "rustc", "rustdoc", "cc", "gcc", "as", "ld", "ar"} {
		path, err := exec.LookPath(name)
		if err != nil {
			if name == "gcc" {
				continue
			}
			t.Fatal(err)
		}
		if err := os.Symlink(path, filepath.Join(tools, name)); err != nil {
			t.Fatal(err)
		}
	}
	cmd.Dir = out
	cmd.Env = append(os.Environ(), "PATH="+tools, "GO2RUST_TEST_RECEIPT="+receipt, "CARGO_TARGET_DIR="+filepath.Join(work, "target"))
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	stdout, err := cmd.Output()
	if err != nil {
		t.Fatalf("generated archived unit harness: %v\n%s\n%s", err, stdout, &stderr)
	}
	data, err := os.ReadFile(receipt)
	if err != nil {
		t.Fatal(err)
	}
	var result struct {
		Schema string
		Roots  []struct {
			Package string `json:"package_hex"`
			Source  string `json:"source_hex"`
			Name    string `json:"declared_name_hex"`
			Report  struct {
				Name                      string `json:"name_hex"`
				Finished, Failed, Skipped bool
				Logs                      []struct {
					Text string `json:"text_hex"`
				}
			}
		}
	}
	if err = json.Unmarshal(data, &result); err != nil || result.Schema != "go2rust-generic-tests/v1" {
		t.Fatalf("invalid archived unit completion receipt: %v\n%s", err, data)
	}
	encode := func(s string) string { return hex.EncodeToString([]byte(s)) }
	name := encode("TestState")
	var want [][3]string
	if internal {
		want = append(want, [3]string{encode("example.test/command"), encode("same_test.go"), name})
	}
	want = append(want, [3]string{encode("example.test/command_test"), encode("external_test.go"), name})
	if len(result.Roots) != len(want) {
		t.Fatalf("incorrect archived original unit completions: %s", data)
	}
	for i, root := range result.Roots {
		id := [3]string{root.Package, root.Source, root.Name}
		if id != want[i] || root.Report.Name != name || !root.Report.Finished || root.Report.Failed || root.Report.Skipped {
			t.Fatalf("unexpected archive unit root or completion: %+v\n%s", root, data)
		}
		var expected []string
		if root.Package == encode("example.test/command") {
			for _, message := range internalLogs {
				expected = append(expected, encode(message))
			}
		}
		var actual []string
		for _, entry := range root.Report.Logs {
			actual = append(actual, entry.Text)
		}
		if !slices.Equal(actual, expected) {
			t.Fatalf("archive unit logs for %v: got %v, want %v", id, actual, expected)
		}
	}
	if len(internalLogs) != 0 {
		t.Logf("archived original unit receipt (release=%t): %s", release, data)
	}
	return string(stdout)
}

func loadArchiveUnit(app string) (*IRProgram, error) {
	return loadTypedIRWithOrdinaryArchiveIntent(app, ".", "unit", "", "", "", false, nil, "", "", true)
}

func TestTypedIRArchiveUnitSelectedSources(t *testing.T) {
	app := archiveUnitFixture(t)
	p, err := loadArchiveUnit(app)
	if err != nil {
		t.Fatal(err)
	}
	if p.archiveSource == nil || p.Entry != 0 || len(p.TestRoots) != 2 {
		t.Fatal("incomplete archived original unit selection")
	}
	var order []string
	for _, id := range p.InitPackages {
		order = append(order, p.Packages[id].Path)
	}
	if want := []string{"example.test/base", "example.test/middle", "example.test/command", "example.test/command_test"}; !slices.Equal(order, want) {
		t.Fatalf("source startup order %v, want %v", order, want)
	}
	owners := map[string]string{}
	for _, root := range p.TestRoots {
		if root.Name != "TestState" || root.Object.Pkg() != p.Packages[root.Package].Source.Type {
			t.Fatalf("different original test identity: %+v", root)
		}
		owners[p.Packages[root.Package].Path] = p.Files[root.File].Path
	}
	if owners["example.test/command"] != "same_test.go" || owners["example.test/command_test"] != "external_test.go" {
		t.Fatalf("different original test owners: %v", owners)
	}
	var files []string
	for _, file := range p.Files[1:] {
		files = append(files, file.Path)
	}
	slices.Sort(files)
	if want := []string{"@modules/example.test/base@v1.0.0/same.go", "@modules/example.test/middle@v1.0.0/same.go", "external_test.go", "same.go", "same_test.go"}; !slices.Equal(files, want) {
		t.Fatalf("selected source files %v, want %v", files, want)
	}
	if err := p.checkSourceSnapshot(); err != nil {
		t.Fatal(err)
	}
	out := filepath.Join(t.TempDir(), "rust")
	if code := runTypedIR(app, ".", out, "none", "", "unit"); code != 0 {
		t.Fatalf("archive unit emission failed: %d", code)
	}
	startup, err := os.ReadFile(filepath.Join(out, "go2rust-ordinary-archive-stock-actions.json"))
	if err != nil {
		t.Fatal(err)
	}
	var receipt struct {
		Root  string
		Steps []typedIRArchivedStartupTraceRow
	}
	if err := json.Unmarshal(startup, &receipt); err != nil {
		t.Fatal(err)
	}
	var emitted []string
	for _, step := range receipt.Steps {
		if step.Kind == "source" {
			emitted = append(emitted, step.Owner)
		}
	}
	if receipt.Root != "src/go_test_main.rs" || !slices.Equal(emitted, order) {
		t.Fatalf("unexpected physical unit startup: %s %v", receipt.Root, emitted)
	}
	runArchiveUnitHarness(t, out)

	if err := os.WriteFile(filepath.Join(app, "external_test.go"), []byte(archiveUnitExternal+"\n// changed after selection\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := p.checkSourceSnapshot(); err == nil || !strings.Contains(err.Error(), "changed") || len(p.Compiler.files) != 0 {
		t.Fatalf("edited test sources entered publication: %v", err)
	}
}

func TestTypedIRArchiveUnitOrdinaryLauncher(t *testing.T) {
	archiveTestProfile(t)
	v := archiveUnitVariation()
	// No internal tests and no explicit import of the local package.
	// The pinned driver still imports it for side effects in _testmain.
	v.localMembers = []archiveTestMember{{"external_test.go", `package main_test
import (
	"example.test/middle"
	"testing"
)
func TestState(t *testing.T) {
	if middle.Value.N != 14 { t.Fatal("incorrect dependency state") }
}
`}}
	app := archiveTestMakeFixture(t, v)
	native, err := typedIRGoOutput(app, "test", "-p", "1", "-count=1", "-v", ".")
	if err != nil {
		t.Fatal(err)
	}
	startup, _, ok := strings.Cut(string(native), "=== RUN")
	if !ok || strings.Count(startup, "local init 14\n") != 1 {
		t.Fatalf("missing ordinary package side effect in Go: %q", native)
	}
	out := filepath.Join(t.TempDir(), "rust")
	if code := runTypedIR(app, ".", out, "none", "", "unit"); code != 0 {
		t.Fatalf("archive external-only emission failed: %d", code)
	}
	if rust := runArchiveUnitOwners(t, out, false, false); rust != startup {
		t.Fatalf("different external-only startup:\nGo:\n%sRust:\n%s", startup, rust)
	}
}

func TestTypedIRArchiveUnitStockSibling(t *testing.T) {
	rows := map[string]typedIRSelectedListPackage{}
	for _, id := range []string{"iter", "unsafe"} {
		var row typedIRSelectedListPackage
		row.Standard, row.Goroot = true, true
		rows[id] = row
	}
	order := []string{"unsafe", "dep", "iter", "main"}
	edges := map[string][]string{"unsafe": nil, "dep": nil, "iter": nil, "main": {"dep", "iter", "unsafe"}}
	if !typedIRArchivedSourceSiblings(order, rows, edges) {
		t.Fatal("a source chain alone cannot order an independent stock action")
	}
	order[1], order[2] = order[2], order[1]
	edges["dep"] = []string{"iter"}
	if typedIRArchivedSourceSiblings(order, rows, edges) {
		t.Fatal("a fixed action chain should not need an exported task probe")
	}
}

func TestTypedIRArchiveUnitNativeInitOrder(t *testing.T) {
	archiveTestProfile(t)
	v := archiveUnitVariation()
	v.main = strings.Replace(v.main, `import "example.test/base"`, `import (
	"fmt"
	"example.test/base"
	_ "example.test/base/a"
	_ "example.test/base/a-b"
	_ "example.test/base/a.b"
	_ "example.test/base/b"
	"example.test/base/trace"
	_ "example.test/base/x"
)`, 1)
	v.main = strings.Replace(v.main, `base.Report("local init", State)`, `base.Report("local init", State); fmt.Print(trace.Order)`, 1)
	// Record before the launcher prints, so the tied packages do not
	// depend on fmt. The artificial /z edge would then delay /a beyond /x,
	// whereas removing /zrelay's actual forwarding task would advance /b.
	v.baseMembers = append(v.baseMembers,
		archiveTestMember{"a/startup.go", `package a
import ("example.test/base/trace"; "example.test/base/z")
func init() { if z.Value == 1 { trace.Record("a") } }
`},
		archiveTestMember{"a-b/startup.go", `package a
import "example.test/base/trace"
func init() { trace.Record("a-b") }
`},
		archiveTestMember{"a.b/startup.go", `package a
import "example.test/base/trace"
func init() { trace.Record("a.b") }
`},
		archiveTestMember{"b/startup.go", `package b
import ("example.test/base/trace"; _ "example.test/base/zrelay")
func init() { trace.Record("b") }
`},
		archiveTestMember{"trace/trace.go", `package trace
var Order string
func Record(name string) { Order += name + "\n" }
`},
		archiveTestMember{"x/startup.go", `package x
import "example.test/base/trace"
func init() { trace.Record("x") }
`},
		archiveTestMember{"z/z.go", `package z
const Value = 1
`},
		archiveTestMember{"zrelay/relay.go", `package zrelay
import _ "example.test/base/a-b"
`},
	)
	app := archiveTestMakeFixture(t, v)
	native, err := typedIRGoOutput(app, "test", "-p", "1", "-count=1", "-v", ".")
	if err != nil {
		t.Fatal(err)
	}
	startup, _, ok := strings.Cut(string(native), "=== RUN")
	if want := "base var 3\nbase init 6\nmiddle var 7\nmiddle init 14\nlocal init 14\na.b\na-b\na\nx\nb\n"; !ok || startup != want {
		t.Fatalf("different native Go init order: %q", native)
	}
	out := filepath.Join(t.TempDir(), "rust")
	if code := runTypedIR(app, ".", out, "none", "", "unit"); code != 0 {
		t.Fatalf("archive unit emission failed: %d", code)
	}
	if rust := runArchiveUnitHarness(t, out); rust != startup {
		t.Fatalf("different native Go and Rust startup:\nGo:\n%sRust:\n%s", startup, rust)
	}
	t.Logf("native Go and generated Rust startup:\n%s", startup)
	// Production omits the test-only import but must schedule the same
	// sibling side effects as Go before entering main.
	commandGo, err := typedIRGoOutput(app, "run", "-p", "1", "-buildvcs=false", ".")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(commandGo), "a.b\na-b\na\nx\nb\nproduction 14\n") {
		t.Fatalf("different Go command startup: %q", commandGo)
	}
	commandOut := filepath.Join(t.TempDir(), "production")
	if code := runTypedIR(app, ".", commandOut, "none", "", "omit"); code != 0 {
		t.Fatalf("archive command emission failed: %d", code)
	}
	for _, mode := range []string{"debug", "release"} {
		args := []string{"run", "--locked", "--offline"}
		if mode == "release" {
			args = append(args, "--release")
		}
		cmd := exec.Command("cargo", args...)
		cmd.Dir = commandOut
		cmd.Env = append(os.Environ(), "CARGO_TARGET_DIR="+filepath.Join(commandOut, "target"))
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		rust, err := cmd.Output()
		if err != nil || !bytes.Equal(commandGo, rust) {
			t.Fatalf("different %s command startup: %v\nGo:\n%sRust:\n%s\n%s", mode, err, commandGo, rust, &stderr)
		}
	}
}

func TestTypedIRArchiveUnitSourceRefusals(t *testing.T) {
	t.Run("missing test-only archive", func(t *testing.T) {
		app := archiveUnitFixture(t)
		archive := filepath.Join(os.Getenv("GOMODCACHE"), "cache/download/example.test/middle/@v/v1.0.0.zip")
		if err := os.Remove(archive); err != nil {
			t.Fatal(err)
		}
		p, err := loadArchiveUnit(app)
		if p != nil || err == nil {
			t.Fatalf("unit source accepted missing test-only archive: %v", err)
		}
		t.Log(err)
		production, err := loadTypedIRWithOrdinaryArchiveIntent(app, ".", "omit", "", "", "", false, nil, "", "", true)
		if err != nil || production.archiveSource == nil || len(production.archiveSource.pin.Modules) != 1 ||
			production.archiveSource.pin.Modules[0].Path != "example.test/base" {
			t.Fatalf("production selected the test-only archive: %v", err)
		}
	})

	t.Run("wrong test-only sum", func(t *testing.T) {
		app := archiveUnitFixture(t)
		name := filepath.Join(app, "go.sum")
		body, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		const prefix = "example.test/middle v1.0.0 h1:"
		if !strings.Contains(string(body), prefix) {
			t.Fatal("test-only checksum missing from fixture")
		}
		badSum := strings.Replace(string(body), prefix, prefix+"A", 1)
		if err := os.WriteFile(name, []byte(badSum), 0600); err != nil {
			t.Fatal(err)
		}
		p, err := loadArchiveUnit(app)
		if p != nil || err == nil || !strings.Contains(strings.ToLower(err.Error()), "checksum") && !strings.Contains(err.Error(), "sum mismatch") {
			t.Fatalf("unit source accepted wrong test-only sum: %v", err)
		}
		t.Log(err)
	})

	t.Run("changed test-only extracted source", func(t *testing.T) {
		app := archiveUnitFixture(t)
		p, err := loadArchiveUnit(app)
		if err != nil {
			t.Fatal(err)
		}
		cache := os.Getenv("GOMODCACHE")
		name := filepath.Join(cache, "example.test/middle@v1.0.0/same.go")
		if err := os.Chmod(name, 0600); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(name, []byte(archiveTestMiddle+"\n// changed after binding\n"), 0600); err != nil {
			t.Fatal(err)
		}
		if err := p.checkSourceSnapshot(); err == nil || !strings.Contains(err.Error(), "changed") && !strings.Contains(err.Error(), "bytes differ") || len(p.Compiler.files) != 0 {
			t.Fatalf("edited test-only donor entered publication: %v", err)
		}
		t.Log("changed donor was refused before publication")
	})

	t.Run("replacement", func(t *testing.T) {
		app := archiveUnitFixture(t)
		name := filepath.Join(app, "go.mod")
		body, err := os.ReadFile(name)
		if err != nil {
			t.Fatal(err)
		}
		body = append(body, "\nreplace example.test/middle v1.0.0 => ../cache/example.test/middle@v1.0.0\n"...)
		if err := os.WriteFile(name, body, 0600); err != nil {
			t.Fatal(err)
		}
		p, err := loadArchiveUnit(app)
		if p != nil || err == nil || !strings.Contains(err.Error(), "module identity or import remap") {
			t.Fatalf("unit source accepted test-only donor replacement: %v", err)
		}
	})
}
