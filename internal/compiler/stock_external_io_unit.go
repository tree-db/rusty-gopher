package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

const stockExternalUnitMode = "stock-external-unit"

var stockExternalIOSourcePins = map[string]string{
	"io/example_test.go": "9699c87bc2a292f5fe70a3e864a769846d686a1a11dfb7adf7f6a9d726e551bf",
	"io/io_test.go": "6ad3c7f21690d825b365e195fa003712ccc9db2413880befa6099edece3125b9",
	"io/multi_test.go": "8914f63fe65ab2e7218886150db00b54cd2c588ec183f7ac3cb3f7d3ba7f120f",
	"io/pipe_test.go": "2cc890b507434365e6b79e75933e39f440c67d91f85abae1dbf297ec909c0f29",
	"io/io.go": "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274",
	"io/multi.go": "acb61a128d4e49dcc8b5dcd268ee1bd61008fd97af0e459f839166e3ae51384e",
	"io/pipe.go": "75ef56f505592fcffb188bf7660c6ea6abede3f2701b500d6946fa519c37e233",
	"io/export_test.go": "a45ee1ffc9c7b1e45376fcd00a3fc8098fd7a4e1b945faf34708dcfe87643428",
	"bytes/buffer.go": "4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119",
}

// stockExternalUnitDriver cannot download modules, toolchains, or invoke
// VCS while authenticating this explicitly selected standard test graph.
func (c *Compiler) stockExternalUnitDriver(args ...string) *exec.Cmd {
	cmd := exec.Command("go", args...)
	cmd.Dir = c.root
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOTOOLCHAIN=local", "GOPROXY=off", "GOSUMDB=off", "GOVCS=*:off")
	return cmd
}

func (c *Compiler) pinnedStockExternalIOFiles() map[string][]byte {
	out := map[string][]byte{}
	for rel, digest := range stockExternalIOSourcePins {
		path := filepath.Join(c.root, filepath.FromSlash(rel))
		physical, e := filepath.EvalSymlinks(path)
		st, stErr := os.Lstat(path)
		if e != nil || stErr != nil || physical != path || !st.Mode().IsRegular() {
			fail(stockExternalUnitMode, "expected a pinned physical original file: "+rel)
		}
		body, err := os.ReadFile(path)
		if err != nil || fmt.Sprintf("%x", sha256.Sum256(body)) != digest {
			fail(stockExternalUnitMode, "stock Go source bytes differ: "+rel)
		}
		out[rel] = body
	}
	return out
}

// Check the compiler and effective offline Go environment before requesting
// any export archives. Source/dependency/archive identities still belong to
// the selected graph loader after it has actual go list rows.
func (c *Compiler) prepareStockExternalIOUnit() string {
	if !literalNumericProfileWithDriver(c.stockExternalUnitDriver) {
		fail(stockExternalUnitMode, "requires the pinned Go 1.26.3 linux/amd64 stock io profile with empty GOFLAGS")
	}
	var environment map[string]string
	envBytes, err := c.stockExternalUnitDriver("env", "-json", "GOCACHE", "CGO_ENABLED").Output()
	if err != nil || json.Unmarshal(envBytes, &environment) != nil || environment["CGO_ENABLED"] != "0" ||
		!filepath.IsAbs(environment["GOCACHE"]) {
		fail(stockExternalUnitMode, "requires CGO_ENABLED=0 and an absolute Go export cache")
	}
	return filepath.Clean(environment["GOCACHE"])
}

func (c *Compiler) loadStockExternalIOUnit(primary *Package, tested map[string]GoPackage, selected, cache string) *Compiler {
	if primary == nil || primary.ImportPath != "io" || selected == "" || cache == "" {
		fail(stockExternalUnitMode, "requires a named unit in the original Go 1.26.3 linux/amd64 stock io graph")
	}
	physical, err := filepath.EvalSymlinks(cache)
	if err != nil || physical != cache {
		fail(stockExternalUnitMode, "expected a physical Go export cache")
	}
	rawSources := c.pinnedStockExternalIOFiles()
	p := tested["io"]
	if !slices.Equal(p.GoFiles, []string{"io.go", "multi.go", "pipe.go"}) ||
		!slices.Equal(p.TestGoFiles, []string{"export_test.go"}) ||
		!slices.Equal(p.XTestGoFiles, []string{"example_test.go", "io_test.go", "multi_test.go", "pipe_test.go"}) {
		fail(stockExternalUnitMode, "stock io's active source partition differs")
	}
	roots := append([]string{"io"}, p.TestImports...)
	roots = append(roots, p.XTestImports...)
	slices.Sort(roots)
	driver := c.stockExternalUnitDriver(append([]string{"list", "-buildvcs=false", "-pgo=off", "-deps", "-export", "-json"}, slices.Compact(roots)...)...)
	raw, err := driver.Output()
	if err != nil {
		fail(stockExternalUnitMode, "cannot obtain ordinary stock export metadata")
	}
	baseline := map[string]GoPackage{}
	dec := json.NewDecoder(bytes.NewReader(raw))
	for {
		var row GoPackage
		err := dec.Decode(&row)
		if err == io.EOF {
			break
		}
		if err != nil || row.ImportPath == "" || baseline[row.ImportPath].ImportPath != "" {
			fail(stockExternalUnitMode, "malformed ordinary stock export metadata")
		}
		baseline[row.ImportPath] = row
	}
	plan, err := planMixedStockArchives(c.root, "io", baseline, tested)
	if err != nil {
		fail(stockExternalUnitMode, err.Error())
	}
	// Bind the original package graph to its physical stock inputs, not
	// only archive/id strings. This is replay provenance, not a claim to
	// implement all their unrelated initialization paths.
	dependencyDigest, ok := fmtStockInputsDigest(c.root, baseline)
	if !ok {
		fail(stockExternalUnitMode, "cannot bind original stock archive dependency sources")
	}
	imports := plan.importer(c.fs, func(row GoPackage) (io.ReadCloser, error) {
		rel, e := filepath.Rel(cache, row.Export)
		ff, physicalErr := filepath.EvalSymlinks(row.Export)
		st, fileErr := os.Lstat(row.Export)
		if e != nil || !filepath.IsLocal(rel) || !filepath.IsAbs(row.Export) ||
			physicalErr != nil || ff != row.Export || fileErr != nil || !st.Mode().IsRegular() ||
			st.Size() < 1 || st.Size() > 64*1024*1024 {
			return nil, fmt.Errorf("invalid private Go export artifact for %s", row.ImportPath)
		}
		return os.Open(row.Export)
	})
	ioPkg, ioErr := imports.Import("io")
	bytesPkg, byteErr := imports.Import("bytes")
	if ioErr != nil || byteErr != nil {
		fail(stockExternalUnitMode, "could not load the exact augmented io and rebuilt bytes package exports")
	}
	q := &Package{GoPackage: plan.external}
	for _, name := range plan.external.GoFiles {
		data := rawSources["io/"+name]
		if len(data) == 0 {
			fail(stockExternalUnitMode, "unapproved external test source: "+name)
		}
		f, err := parser.ParseFile(c.fs, filepath.Join(q.Dir, name), data, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			fail(stockExternalUnitMode, err.Error())
		}
		q.Files = append(q.Files, f)
	}
	q.Info = &types.Info{
		Types: map[ast.Expr]types.TypeAndValue{}, Defs: map[*ast.Ident]types.Object{},
		Uses: map[*ast.Ident]types.Object{}, Selections: map[*ast.SelectorExpr]*types.Selection{},
		Instances: map[*ast.Ident]types.Instance{}, Implicits: map[ast.Node]types.Object{},
	}
	cfg := types.Config{Importer: imports, Sizes: types.SizesFor("gc", "amd64")}
	q.Type, err = cfg.Check(q.ImportPath, c.fs, q.Files, q.Info)
	if err != nil {
		fail(stockExternalUnitMode, err.Error())
	}
	q.State = 2
	var root *ast.FuncDecl
	var rootFile *ast.File
	var rows []testRootSelection
	for _, f := range q.Files {
		for _, r := range c.testFileRoots(q, f) {
			if r.Kind == "harness" || r.Kind == "fuzz" {
				c.bad(r.decl.Pos(), stockExternalUnitMode, "a genuine Go harness or fuzz seed is not silently omitted")
			}
			name := filepath.Base(c.fs.Position(f.Pos()).Filename)
			row := testRootSelection{testFileRoot: r, Go: "io/"+name, Package: q.ImportPath}
			if r.Kind == "unit" && r.Name == selected {
				if root != nil {
					c.bad(r.decl.Pos(), stockExternalUnitMode, "ambiguous original unit")
				}
				root, rootFile = r.decl, f
				row.Selected = true
			} else {
				row.Reason = "outside this selected original external unit"
			}
			rows = append(rows, row)
		}
	}
	if root == nil {
		fail(stockExternalUnitMode, "unknown original external stock unit")
	}
	c.stockExternalUnit = planStockExternalCopy(q, ioPkg, bytesPkg, root, rootFile)
	if c.stockExternalUnit == nil {
		c.stockExternalUnit = planStockExternalLimitedCopy(q, ioPkg, bytesPkg, root, rootFile)
	}
	if c.stockExternalUnit == nil {
		c.stockExternalUnit = planStockExternalCopyPriority(q, ioPkg, bytesPkg, root, rootFile)
	}
	if c.stockExternalUnit == nil {
		c.stockExternalUnit = planStockExternalCopyValueErrors(q, ioPkg, root, rootFile)
	}
	if c.stockExternalUnit == nil {
		c.stockExternalUnit = planStockExternalCopyInvalidCount(q, ioPkg, bytesPkg, root, rootFile)
	}
	if c.stockExternalUnit == nil {
		c.stockExternalUnit = planStockExternalSectionOuter(q, ioPkg, root, rootFile)
	}
	if c.stockExternalUnit == nil {
		c.stockExternalUnit = planStockExternalSectionReadAt(q, ioPkg, root, rootFile)
	}
	if c.stockExternalUnit == nil {
		c.stockExternalUnit = planStockExternalSectionSeek(q, ioPkg, bytesPkg, root, rootFile)
	}
	if c.stockExternalUnit == nil {
		c.stockExternalUnit = planStockExternalSectionSize(q, ioPkg, root, rootFile)
	}
	if c.stockExternalUnit == nil {
		c.stockExternalUnit, err = planStockExternalReadWriter(q, ioPkg, bytesPkg, root, rootFile)
		if err != nil {
			fail(stockExternalUnitMode, err.Error())
		}
	}
	c.stockExternalUnit.inputs = map[string][]byte{}
	for _, name := range plan.external.GoFiles {
		c.stockExternalUnit.inputs[filepath.Join(q.Dir, name)] = rawSources["io/"+name]
	}
	c.retainStockExternalUnit(q, rows, dependencyDigest)
	check := c.pinnedStockExternalIOFiles()
	for name, original := range rawSources {
		if !bytes.Equal(original, check[name]) {
			fail(stockExternalUnitMode, "original stock bytes changed while preparing external unit")
		}
	}
	// This is an adapter-backed proof of an external test package, not a
	// translation of the Go io implementation into Rust.
	c.ext = imports
	c.pkgs = map[string]*Package{q.ImportPath: q}
	c.stockRegularReadIO = true
	c.testOnly = map[string]bool{q.ImportPath: true}
	return c
}

func (c *Compiler) retainStockExternalUnit(p *Package, roots []testRootSelection, dependencyDigest string) {
	plan := c.stockExternalUnit
	if q := plan.sectionOuter; q != nil && q.table != nil {
		if c.testErrorRows == nil {
			c.testErrorRows = map[*types.Struct]bool{}
		}
		c.testErrorRows[q.table.row] = true
	}
	active := map[types.Object]bool{}
	retainedFunctions := []*ast.FuncDecl{plan.unit, plan.helper}
	if s := plan.copyUnit; s != nil && s.valuePair != nil {
		retainedFunctions = append(retainedFunctions, s.valuePair.src.method, s.valuePair.dst.method)
	}
	if s := plan.copyUnit; s != nil && s.invalidCount != nil {
		retainedFunctions = append(retainedFunctions, s.invalidCount.endpoint.method)
	}
	if q := plan.readDataError; q != nil {
		retainedFunctions = append(retainedFunctions, q.method)
	}
	for _, d := range retainedFunctions {
		if d == nil {
			continue
		}
		ast.Inspect(d, func(n ast.Node) bool {
			if s, ok := n.(*ast.IfStmt); ok && s == plan.dead {
				return false
			}
			if id, ok := n.(*ast.Ident); ok {
				if obj := p.Info.ObjectOf(id); obj != nil {
					active[obj] = true
				}
			}
			return true
		})
	}
	var omittedInits []string
	for _, f := range p.Files {
		for _, comment := range f.Comments {
			for _, line := range comment.List {
				if strings.HasPrefix(line.Text, "//go:") && !strings.HasPrefix(line.Text, "//go:build ") {
					c.bad(line.Pos(), stockExternalUnitMode, "unknown original test directive")
				}
			}
		}
		kept := f.Decls[:0]
		for _, d := range f.Decls {
			switch x := d.(type) {
			case *ast.FuncDecl:
				if slices.Contains(retainedFunctions, x) {
					kept = append(kept, d)
					continue
				}
				if x.Name.Name == "init" || active[p.Info.Defs[x.Name]] {
					c.bad(x.Pos(), stockExternalUnitMode, "selected graph needs an unlowered original function")
				}
			case *ast.GenDecl:
				if x.Tok == token.IMPORT {
					// The authenticated graph was already type-checked
					// in one private universe. The retained AST has only
					// exact native adapter uses of these imports.
					continue
				}
				// Keep the real selected declaration on its original file
				// mapping. The existing buffer projection owns its proved
				// unobservable slots; a value endpoint keeps its real struct.
				if plan.copyUnit != nil && x.Tok == token.TYPE && len(x.Specs) == 1 {
					if t, ok := x.Specs[0].(*ast.TypeSpec); ok && (plan.copyUnit.projections[t] || plan.copyUnit.valuePair.retainsType(t) || plan.copyUnit.invalidCount.retainsType(t)) {
						kept = append(kept, x)
						continue
					}
				}
				if q := plan.readDataError; q != nil && x.Tok == token.TYPE && len(x.Specs) == 1 && x.Specs[0] == q.spec {
					kept = append(kept, x)
					continue
				}
				for _, spec := range x.Specs {
					switch v := spec.(type) {
					case *ast.TypeSpec:
						if active[p.Info.Defs[v.Name]] {
							c.bad(v.Pos(), stockExternalUnitMode, "selected graph needs an unlowered original type")
						}
					case *ast.ValueSpec:
						for _, id := range v.Names {
							if active[p.Info.Defs[id]] {
								c.bad(id.Pos(), stockExternalUnitMode, "selected graph observes omitted package state")
							}
							if x.Tok == token.VAR {
								omittedInits = append(omittedInits, id.Name)
							}
						}
						for _, value := range v.Values {
							if !stockExternalUnitInertInitializer(p, plan.owner, value) {
								c.bad(value.Pos(), stockExternalUnitMode, "unproved eager initializer in original external unit graph")
							}
						}
					default:
						c.bad(spec.Pos(), stockExternalUnitMode, "unknown original declaration")
					}
				}
			default:
				c.bad(d.Pos(), stockExternalUnitMode, "unknown original external declaration")
			}
			dropTestRootFacts(p.Info, d)
		}
		f.Decls = kept
	}
	var staticallyFalse int
	if plan.dead != nil {
		staticallyFalse = c.fs.Position(plan.dead.Pos()).Line
		plan.helper.Body.List = slices.DeleteFunc(plan.helper.Body.List, func(s ast.Stmt) bool { return s == plan.dead })
		dropTestRootFacts(p.Info, plan.dead)
	}
	var copyDispatch, liveDataError string
	if q := plan.readDataError; q != nil {
		liveDataError = "format-error"
		if q.initEOF != nil {
			liveDataError = "canonical-eof"
		}
	}
	valueEndpoints := 0
	if plan.copyUnit != nil {
		copyDispatch = plan.copyUnit.mode.String()
		if plan.copyUnit.valuePair != nil {
			valueEndpoints = 2
		} else if plan.copyUnit.invalidCount != nil {
			valueEndpoints = 1
		}
	}
	reads, sectionTable, sectionSeeks := len(plan.readSites), 0, 0
	if q := plan.sectionSeek; q != nil {
		sectionSeeks = len(q.methods)
		if q.read != nil {
			reads++
		}
	}
	if plan.sectionOuter != nil {
		reads += len(plan.sectionOuter.read)
		if plan.sectionOuter.readAt != nil {
			reads++
			sectionTable = plan.sectionOuter.table.rows
		}
	}
	sizeRows := 0
	if q := plan.sectionSize; q != nil {
		sizeRows = q.rows
	}
	receipt := struct {
		Schema       string              `json:"schema"`
		Scope        string              `json:"scope"`
		Roots        []testRootSelection `json:"roots"`
		Initializers []string            `json:"omitted_private_inert_initializers"`
		StaticCheck  int                 `json:"nonmatching_assertion_line"`
		ReadSites    int                 `json:"native_read_sites"`
		WriteSites   int                 `json:"native_write_sites"`
		GoDependencySHA256 string        `json:"ordinary_stock_dependency_sources_sha256"`
		CopyDispatch       string        `json:"native_copy_dispatch,omitempty"`
		SectionOuter       bool          `json:"native_section_outer,omitempty"`
		SectionTable       int           `json:"native_section_read_at_table_rows,omitempty"`
		SectionSeeks       int           `json:"native_section_seek_sites,omitempty"`
		SectionSizeRows    int           `json:"native_section_size_table_rows,omitempty"`
		ValueEndpoints     int           `json:"native_copy_value_endpoints,omitempty"`
		ReadDataError      string        `json:"native_read_data_error_endpoint,omitempty"`
	}{"go2rust-stock-external-unit/v1", "one unchanged original external stock unit over native adapters; no io production package or full test suite claim",
		roots, omittedInits, staticallyFalse, reads, len(plan.writes), dependencyDigest, copyDispatch, plan.sectionOuter != nil, sectionTable, sectionSeeks, sizeRows, valueEndpoints, liveDataError}
	s, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		fail(stockExternalUnitMode, err.Error())
	}
	c.files["go2rust-stock-external-unit.json"] = append(s, '\n')
}

// In the pinned external tests the unobserved state consists of zero-value
// allocation sinks and a private record slice of constants/nil plus the
// original ErrShortWrite singleton. No user calls, callbacks, or writes are
// certifiable from this initializer analysis.
func stockExternalUnitInertInitializer(p *Package, owner *types.Package, v ast.Expr) bool {
	if p.Info.Types[v].Value != nil {
		return true
	}
	switch v := ast.Unparen(v).(type) {
	case *ast.Ident:
		o := p.Info.ObjectOf(v)
		return o == types.Universe.Lookup("nil") || o != nil && o == owner.Scope().Lookup("ErrShortWrite")
	case *ast.CompositeLit:
		for _, elem := range v.Elts {
			if !stockExternalUnitInertInitializer(p, owner, elem) {
				return false
			}
		}
		return true
	default:
		return false
	}
}
