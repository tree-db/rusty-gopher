package compiler

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// This is a native oracle input manifest, not a lowering recognizer. Admission
// below uses typed source and native facts; package and file seals only pin
// the ordinary stock compilation on which those facts are based.
var stockTestByteCapacitySources = map[string]map[string]string{
	"unicode/utf8": {
		"utf8.go":         "3c145ee25fd7631ebbc670fd1236e8c163ca30ae8913c796489efbf3f267ad54",
		"utf8_test.go":    "e2ead5deda366af6a63227244f4a5f17a4dc7b25d6fc67a6f296809be19225d6",
		"example_test.go": "853d04a131f6593798000093de676637d6a14d01bb514761556d3442f36cd822",
	},
}

func stockTestByteHeapMode(f testByteCapFact) testByteCapMode {
	if f.heap != 1 || f.local != 0 || f.zero != 0 || f.conflicting != 0 {
		return ""
	}
	return testByteHeapCopy
}

// Use the stock oracle only for a direct dynamic conversion into a new local
// whose capacity is visibly used to reslice that exact header. Matching a name
// or a cap test in a different local slot is not evidence.
func directStockByteCapUse(p *Package, fn *ast.FuncDecl, call *ast.CallExpr) bool {
	var local *types.Var
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch a := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.AssignStmt:
			if a.Tok == token.DEFINE && len(a.Lhs) == 1 && len(a.Rhs) == 1 && ast.Unparen(a.Rhs[0]) == call {
				if id, ok := a.Lhs[0].(*ast.Ident); ok {
					local, _ = p.Info.Defs[id].(*types.Var)
				}
			}
		}
		return true
	})
	if local == nil {
		return false
	}
	same := func(x ast.Expr) bool {
		if x == nil {
			return false
		}
		id, ok := ast.Unparen(x).(*ast.Ident)
		return ok && p.Info.Uses[id] == local
	}
	used, rebound := false, false
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		if n == nil {
			return true
		}
		switch move := n.(type) {
		case *ast.FuncLit:
			ast.Inspect(move.Body, func(inner ast.Node) bool {
				id, ok := inner.(*ast.Ident)
				rebound = rebound || ok && p.Info.Uses[id] == local
				return true
			})
			return false
		case *ast.AssignStmt:
			for _, lhs := range move.Lhs {
				rebound = rebound || same(lhs)
			}
		case *ast.RangeStmt:
			rebound = rebound || same(move.Value) || same(move.Key)
		case *ast.UnaryExpr:
			rebound = rebound || move.Op == token.AND && same(move.X)
		}
		s, ok := n.(*ast.SliceExpr)
		if !ok || s.Slice3 || s.High == nil || !same(s.X) || s.Pos() <= call.End() {
			return true
		}
		if s.Low != nil {
			if low := p.Info.Types[s.Low].Value; low == nil || constant.Sign(low) != 0 {
				return true
			}
		}
		high, ok := ast.Unparen(s.High).(*ast.CallExpr)
		if !ok || len(high.Args) != 1 || !same(high.Args[0]) {
			return true
		}
		id, ok := ast.Unparen(high.Fun).(*ast.Ident)
		if ok && p.Info.Uses[id] == types.Universe.Lookup("cap") {
			used = true
		}
		return true
	})
	return used && !rebound
}

func (c *Compiler) stockTestByteCapacitySites(primary *Package) []testByteCapSite {
	byCall := map[*ast.CallExpr]testByteCapSite{}
	for _, site := range c.testByteCapacitySites(primary) {
		byCall[site.call] = site
	}
	var sites []testByteCapSite
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.Dir != primary.Dir || p != primary && p.ForTest != primary.ImportPath {
			continue
		}
		for _, f := range p.Files {
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil {
					continue
				}
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					call, ok := n.(*ast.CallExpr)
					if site, admitted := byCall[call]; ok && admitted && directStockByteCapUse(p, fn, call) {
						sites = append(sites, site)
					}
					return true
				})
			}
		}
	}
	return sites
}

func (c *Compiler) collectStockTestByteCapacity(selector string, explicit bool) {
	importPath := strings.TrimPrefix(selector, "./")
	want := stockTestByteCapacitySources[importPath]
	primary := c.pkgs[importPath]
	if len(want) == 0 || primary == nil || !primary.Standard || !primary.Goroot ||
		primary.ForTest != "" || primary.Dir != filepath.Join(c.root, filepath.FromSlash(importPath)) ||
		c.heapProfileName != heapMode || len(c.heapClasses) == 0 {
		fail("test-byte-capacity", "stock capacity facts require a sealed original package and the exact stock heap profile")
	}
	var sites []testByteCapSite
	if !explicit {
		sites = c.stockTestByteCapacitySites(primary)
		if len(sites) == 0 {
			return
		}
		c.checkOrdinaryByteCapacityEnvironment()
	}
	for rel, sum := range testByteCapSources {
		asset := filepath.Join(c.root, filepath.FromSlash(rel))
		data, err := os.ReadFile(asset)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(data)) != sum {
			fail("test-byte-capacity", "toolchain capacity source differs: "+rel)
		}
	}
	verify := func() []string {
		entries, err := os.ReadDir(primary.Dir)
		if err != nil || len(entries) != len(want) {
			fail("test-byte-capacity", "stock package file set differs")
		}
		var names []string
		for _, item := range entries {
			sum, found := want[item.Name()]
			path := filepath.Join(primary.Dir, item.Name())
			fi, readErr := os.Lstat(path)
			data, err := os.ReadFile(path)
			parsed, ok := c.parsedByteCapInputs[path]
			if !found || readErr != nil || !fi.Mode().IsRegular() ||
				err != nil || !ok || fmt.Sprintf("%x", sha256.Sum256(data)) != sum ||
				fmt.Sprintf("%x", sha256.Sum256(parsed)) != sum {
				fail("test-byte-capacity", "stock file is not the sealed parser input: "+item.Name())
			}
			names = append(names, path)
		}
		return names
	}
	inputs := verify()
	if explicit {
		sites = c.stockTestByteCapacitySites(primary)
		if len(sites) == 0 {
			fail("test-byte-capacity", "no current typed stock capacity-observing conversion")
		}
	}

	dir, err := os.MkdirTemp("", "go2rust-stock-byte-capacity-")
	if err != nil {
		fail("test-byte-capacity", err.Error())
	}
	defer os.RemoveAll(dir)
	over := struct{ Replace map[string]string }{map[string]string{}}
	for _, source := range inputs {
		target := filepath.Join(dir, filepath.Base(source))
		if err := os.WriteFile(target, c.parsedByteCapInputs[source], 0600); err != nil {
			fail("test-byte-capacity", err.Error())
		}
		over.Replace[source] = target
	}
	data, err := json.Marshal(over)
	if err != nil {
		fail("test-byte-capacity", err.Error())
	}
	overPath := filepath.Join(dir, "overlay.json")
	if err := os.WriteFile(overPath, data, 0600); err != nil {
		fail("test-byte-capacity", err.Error())
	}
	gcflag := "-gcflags=" + importPath + "=-d=variablemakethreshold=0 -m=1"
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, "go", "test", "-c", "-p=1", "-vet=off", "-buildvcs=false",
		"-overlay="+overPath, "-o", filepath.Join(dir, "unused.test"), heapBuildFlag, gcflag, importPath)
	cmd.Dir = c.root
	cmd.Env = append(os.Environ(), "GOENV=off", "GOWORK=off", "GOTOOLCHAIN=local", "GOROOT="+c.heapGoRoot,
		"GOOS=linux", "GOARCH=amd64", "GOAMD64=v1", "CGO_ENABLED=0", "GOEXPERIMENT=", "GOCOMPILEDEBUG=",
		"GOFLAGS=", "GOPROXY=off", "GOSUMDB=off", "GOMODCACHE="+filepath.Join(dir, "module-cache"), "GOCACHEPROG=")
	if explicit {
		cmd.Env = append(cmd.Env, "GOCACHE="+filepath.Join(dir, "build-cache"))
	} else {
		cmd.Path = filepath.Join(c.heapGoRoot, "bin", "go")
	}
	raw, err := cmd.CombinedOutput()
	if err != nil {
		fail("test-byte-capacity", "could not compile sealed full stock test input: "+err.Error())
	}
	verify()
	// The overlay normally preserves the original source path in diagnostics.
	// Normalize a temporary overlay alias only if it is the exact issued path.
	for source, target := range over.Replace {
		raw = []byte(strings.ReplaceAll(string(raw), "\n"+target+":", "\n"+source+":"))
	}
	facts := parseTestByteCapacityFacts(c.root, raw, sites)
	sort.Slice(sites, func(i, j int) bool {
		if sites[i].file != sites[j].file {
			return sites[i].file < sites[j].file
		}
		return sites[i].line < sites[j].line
	})
	c.testByteCapFacts = map[*ast.CallExpr]testByteCapMode{}
	report := make([]testByteCapReport, 0, len(sites))
	for _, site := range sites {
		mode := stockTestByteHeapMode(facts[site.call])
		if mode == "" {
			c.bad(site.call.Pos(), "test-byte-capacity", "requires one unambiguous native heap-escaping conversion and no local or zero-copy facts")
		}
		c.testByteCapFacts[site.call] = mode
		rel, _ := filepath.Rel(c.root, site.file)
		report = append(report, testByteCapReport{filepath.ToSlash(rel), site.line, site.first, want[filepath.Base(site.file)], mode})
	}
	seal, err := json.MarshalIndent(struct {
		Profile   string              `json:"profile"`
		Go        string              `json:"go_version"`
		Package   string              `json:"stock_package"`
		Flag      string              `json:"diagnostic_flag"`
		Input     map[string]string   `json:"stock_sources_sha256"`
		Toolchain map[string]string   `json:"go_capacity_source_sha256"`
		Sites     []testByteCapReport `json:"sites"`
	}{c.heapProfileName, "go1.26.3", importPath, gcflag, want, testByteCapSources, report}, "", "  ")
	if err != nil {
		fail("test-byte-capacity", err.Error())
	}
	c.files["go2rust-test-byte-capacity.json"] = append(seal, '\n')
}
