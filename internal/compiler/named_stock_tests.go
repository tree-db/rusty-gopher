package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const namedStockUnitMode = "named-unit"
const namedStockUnitFeature = "explicit stock named-file unit selection"
const namedGoPackage = "command-line-arguments"

type namedStockTests struct {
	canonical          GoPackage
	prod, tests, files []string
	selected           []namedStockInput
	excluded           []namedStockInput
}

type namedStockInput struct {
	Go     string `json:"go"`
	SHA256 string `json:"sha256"`
}

func planNamedStockTests(c *Compiler, s *stockSelection, dir, selector string, tests []string) *namedStockTests {
	run := func(where string, args ...string) []byte {
		cmd := exec.Command("go", args...)
		cmd.Dir = where
		cmd.Env = append(os.Environ(), "GOWORK=off")
		out, err := cmd.Output()
		if err != nil {
			fail("named-test-build", "unable to authenticate the stock Go file selection: "+err.Error())
		}
		return out
	}
	var env struct{ GOFLAGS, GOEXPERIMENT, GOOS string }
	if json.Unmarshal(run(c.root, "env", "-json", "GOFLAGS", "GOEXPERIMENT", "GOOS"), &env) != nil ||
		env.GOFLAGS != "" || env.GOEXPERIMENT != "" || env.GOOS != "linux" {
		fail("named-test-build", "stock named tests require Linux, default Go experiments, and empty GOFLAGS")
	}
	n := &namedStockTests{}
	p := &n.canonical
	if json.Unmarshal(run(c.root, "list", "-buildvcs=false", "-json", selector), p) != nil ||
		!s.includes(*p) || p.Dir != dir || p.Name == "main" || p.Module != nil ||
		len(p.GoFiles) == 0 || len(p.CgoFiles)+len(p.SFiles)+len(p.EmbedFiles)+len(p.EmbedPatterns) != 0 {
		fail("named-test-build", "expected one ordinary Go stock library without assembly, cgo, or embedded resources")
	}
	seen := map[string]bool{}
	active := map[string]bool{}
	for _, f := range p.TestGoFiles {
		active[f] = true
	}
	for _, f := range tests {
		if filepath.Base(f) != f || strings.ContainsAny(f, "/\\") || !strings.HasSuffix(f, "_test.go") || !active[f] || seen[f] {
			fail("named-test-build", "expected a unique active same-package test basename: "+f)
		}
		seen[f] = true
	}
	n.prod = slices.Clone(p.GoFiles)
	n.tests = slices.Clone(tests)
	slices.Sort(n.tests)
	n.files = append(slices.Clone(n.prod), n.tests...)
	read := func(f string) namedStockInput {
		src := filepath.Join(dir, f)
		info, err := os.Lstat(src)
		if err != nil || !info.Mode().IsRegular() {
			fail("named-test-build", "expected an original regular Go source file: "+f)
		}
		rel, err := filepath.Rel(c.root, src)
		if err != nil || !in(c.root, src) {
			fail("named-test-build", "named file outside original stock root: "+f)
		}
		buf, err := os.ReadFile(src)
		if err != nil {
			fail("named-test-build", "cannot hash selected source: "+f)
		}
		return namedStockInput{filepath.ToSlash(rel), fmt.Sprintf("%x", sha256.Sum256(buf))}
	}
	for _, f := range n.files {
		n.selected = append(n.selected, read(f))
	}
	for _, f := range p.TestGoFiles {
		if !seen[f] {
			n.excluded = append(n.excluded, read(f))
		}
	}
	for _, f := range p.XTestGoFiles {
		n.excluded = append(n.excluded, read(f))
	}
	return n
}

func (n *namedStockTests) match(p GoPackage) bool {
	return p.ImportPath == namedGoPackage && p.Dir == n.canonical.Dir
}

func (n *namedStockTests) check(p GoPackage, augmented bool) {
	key, forTest, goFiles := namedGoPackage, "", n.prod
	if augmented {
		key += " [" + namedGoPackage + ".test]"
		forTest, goFiles = namedGoPackage, n.files
	}
	if p.ImportPath != key || p.ForTest != forTest || p.Dir != n.canonical.Dir || p.Name != n.canonical.Name ||
		p.DepOnly || !p.Standard || !p.Goroot || p.Module != nil || p.Export == "" || len(p.ImportMap) != 0 ||
		len(p.XTestGoFiles)+len(p.CgoFiles)+len(p.SFiles)+len(p.EmbedFiles)+len(p.EmbedPatterns) != 0 ||
		!slices.Equal(p.GoFiles, goFiles) || !slices.Equal(p.TestGoFiles, n.tests) || !slices.Equal(p.Match, n.files) {
		fail("named-test-build", "Go named-file library metadata differs from the authenticated selection")
	}
}

// The generated .test executable can import the ordinary canonical package
// through testdeps even when neither selected Go source variant imports it.
// Keep those export objects independent; never alias the named-file identity.
func (n *namedStockTests) checkSourceImportIdentity(listed map[string]GoPackage) error {
	canonical := n.canonical.ImportPath
	same := func(path string) bool { return path == canonical || strings.HasPrefix(path, canonical+" [") }
	seen := map[string]bool{}
	var walk func(string) error
	walk = func(key string) error {
		if same(key) {
			return fmt.Errorf("named files cannot resolve themselves through the ordinary stock package import path: %s", key)
		}
		if seen[key] {
			return nil
		}
		seen[key] = true
		row, ok := listed[key]
		if !ok || row.ImportPath != key {
			return fmt.Errorf("missing authenticated named-file source dependency: %s", key)
		}
		for _, raw := range row.Imports {
			if same(raw) {
				return fmt.Errorf("named files cannot resolve themselves through the ordinary stock package import path: %s", raw)
			}
			path := raw
			if mapped := row.ImportMap[raw]; mapped != "" {
				path = mapped
			}
			if err := walk(path); err != nil {
				return err
			}
		}
		return nil
	}
	for _, key := range []string{namedGoPackage, namedGoPackage + " [" + namedGoPackage + ".test]"} {
		if err := walk(key); err != nil {
			return err
		}
	}
	return nil
}

func (n *namedStockTests) finish(c *Compiler, p *Package, variants map[string][]GoPackage) {
	if p == nil || len(variants[namedGoPackage]) != 1 {
		fail("named-test-build", "expected one exact same-package Go named-file test variant")
	}
	n.check(variants[namedGoPackage][0], true)
	for _, f := range append(slices.Clone(n.selected), n.excluded...) {
		buf, err := os.ReadFile(filepath.Join(c.root, filepath.FromSlash(f.Go)))
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(buf)) != f.SHA256 {
			fail("named-test-build", "Go source changed during the named-file build: "+f.Go)
		}
	}
	data, err := json.MarshalIndent(struct {
		Schema          string            `json:"schema"`
		OriginalPackage string            `json:"original_package"`
		BuiltPackage    string            `json:"built_package"`
		OracleArgs      []string          `json:"oracle_file_arguments"`
		Selected        []namedStockInput `json:"selected"`
		Excluded        []namedStockInput `json:"excluded_from_named_build"`
	}{"go2rust-named-stock-tests/v1", n.canonical.ImportPath, p.ImportPath, n.files, n.selected, n.excluded}, "", "  ")
	if err != nil {
		fail("named-test-build", err.Error())
	}
	c.files["go2rust-named-stock-tests.json"] = append(data, '\n')
}
