package compiler

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"testing"
)

func newPushSeqProfileTestCompiler(t *testing.T) *Compiler {
	t.Helper()
	root := t.TempDir()
	c := &Compiler{
		heapGoRoot:      root,
		heapProfileName: heapMode,
		pushSequences:   &pushSeqPlan{itoa: true},
		files:           map[string][]byte{},
	}
	// The rows are shaped like the same effective cmd/go rows used in
	// production. Only the qualified files are linked into this fixture;
	// there is no alternate Go executable, package build, or export cache.
	for _, pkg := range []string{"iter", "slices", "strconv", "internal/strconv"} {
		subdir := filepath.Join("src", filepath.FromSlash(pkg))
		dir := filepath.Join(root, subdir)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		var names []string
		for name := range pushSeqStockSources[pkg] {
			if err := os.Symlink(filepath.Join(runtime.GOROOT(), subdir, name), filepath.Join(dir, name)); err != nil {
				t.Fatal(err)
			}
			names = append(names, name)
		}
		sort.Strings(names)
		c.notePushSeqStockPackage(GoPackage{
			ImportPath: pkg, Name: filepath.Base(pkg), Dir: dir, Export: "selected-export",
			Standard: true, Goroot: true, GoFiles: names,
		})
	}
	return c
}

func needPushSeqProfileRefusal(t *testing.T, c *Compiler, detail string) {
	t.Helper()
	defer func() {
		got := recover()
		if got != (Reject{Code: "push-seq-profile", Detail: detail}) {
			t.Errorf("profile refusal = %#v, want %q", got, detail)
		}
		if len(c.files) != 0 {
			t.Errorf("refused qualifier populated output: %v", c.files)
		}
	}()
	c.qualifyPushSeqStockSources()
}

func TestPushSeqStockActiveInventoryAndItoaDigest(t *testing.T) {
	if runtime.Version() != "go1.26.3" || runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
		t.Skip("pinned Go 1.26.3 linux/amd64 stock dependency profile")
	}
	t.Setenv("GOCOMPILEDEBUG", "")
	const pkg = "internal/strconv"
	const inventory = "requires the canonical active standard package files for internal/strconv"
	const helper = "src/internal/strconv/itoa.go"
	t.Run("canonical", func(t *testing.T) {
		c := newPushSeqProfileTestCompiler(t)
		c.qualifyPushSeqStockSources()
		var receipt struct {
			Sources map[string]string `json:"active_go_source_sha256"`
		}
		if err := json.Unmarshal(c.files["go2rust-push-sequence-profile.json"], &receipt); err != nil {
			t.Fatal(err)
		}
		if got := receipt.Sources[helper]; got != "cfda0d39152dc8ad8e2eb0407682c399ea0a321796211e015096fa57b17a35d5" {
			t.Fatalf("effective Itoa digest = %q", got)
		}
	})
	t.Run("extra-active-file", func(t *testing.T) {
		c := newPushSeqProfileTestCompiler(t)
		row := &c.pushSeqListedPackages[pkg][0]
		const extra = "extra.go"
		if err := os.WriteFile(filepath.Join(row.Dir, extra), []byte("package strconv\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		row.GoFiles = append(row.GoFiles, extra)
		needPushSeqProfileRefusal(t, c, inventory)
	})
	t.Run("renamed-active-file", func(t *testing.T) {
		c := newPushSeqProfileTestCompiler(t)
		row := &c.pushSeqListedPackages[pkg][0]
		const renamed = "renamed.go"
		for i, name := range row.GoFiles {
			if name == "itoa.go" {
				if err := os.Rename(filepath.Join(row.Dir, name), filepath.Join(row.Dir, renamed)); err != nil {
					t.Fatal(err)
				}
				row.GoFiles[i] = renamed
				needPushSeqProfileRefusal(t, c, inventory)
				return
			}
		}
		t.Fatal("test fixture is missing the active Itoa implementation")
	})
	t.Run("modified-effective-itoa", func(t *testing.T) {
		c := newPushSeqProfileTestCompiler(t)
		path := filepath.Join(c.heapGoRoot, filepath.FromSlash(helper))
		source, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		// Unlink the fixture symlink before creating modified bytes so the
		// real toolchain remains untouched and its active inventory unchanged.
		if err := os.Remove(path); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, append(source, []byte("\n// Mutated helper bytes.\n")...), 0o644); err != nil {
			t.Fatal(err)
		}
		needPushSeqProfileRefusal(t, c, "toolchain source differs: "+helper)
	})
}
