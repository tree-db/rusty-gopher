package compiler

import (
	"encoding/json"
	"os"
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
	return archiveTestMakeFixture(t, archiveTestVariation{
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
	})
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

	if err := os.WriteFile(filepath.Join(app, "external_test.go"), []byte(archiveUnitExternal+"\n// changed after selection\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := p.checkSourceSnapshot(); err == nil || !strings.Contains(err.Error(), "changed") || len(p.Compiler.files) != 0 {
		t.Fatalf("edited test sources entered publication: %v", err)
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
