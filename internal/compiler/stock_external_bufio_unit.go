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
	"path/filepath"
	"slices"
)

type stockExternalFilePin struct {
	size int64
	hash string
}

// A whole physical stock test corpus, not a standalone edited fixture.
// A typed adapter must still separately authorize every retained source
// effect, original root and native library surface.
type stockOpaqueExternalCorpus struct {
	owner                       string
	production, internal, tests []string // authoritative Go list partitions
	pins                        map[string]stockExternalFilePin
	vendor                      []stockOpaqueVendorAlias
}

type stockOpaqueExternalLoaded struct {
	p             *Package
	owner         *types.Package
	types         types.Importer
	verifiedInput map[string][]byte
	sourceDigest  string
	vendor        map[string]string
}

func (c *Compiler) checkedOpaqueStockBytes(corpus stockOpaqueExternalCorpus) map[string][]byte {
	out := make(map[string][]byte, len(corpus.pins))
	for rel, pin := range corpus.pins {
		if !filepath.IsLocal(rel) || pin.size < 1 || pin.size > 1024*1024 {
			fail(stockExternalUnitMode, "invalid configured stock external source pin")
		}
		name := filepath.Join(c.root, filepath.FromSlash(rel))
		resolved, err := filepath.EvalSymlinks(name)
		lst, statErr := os.Lstat(name)
		if err != nil || statErr != nil || resolved != name || !lst.Mode().IsRegular() || lst.Size() != pin.size {
			fail(stockExternalUnitMode, "wrong physical stock external source: "+rel)
		}
		f, err := os.Open(name)
		if err != nil {
			fail(stockExternalUnitMode, "cannot open checked stock external source: "+rel)
		}
		st, statErr := f.Stat()
		data, readErr := io.ReadAll(io.LimitReader(f, pin.size+1))
		closeErr := f.Close()
		if statErr != nil || !os.SameFile(st, lst) || st.Size() != pin.size ||
			readErr != nil || closeErr != nil || int64(len(data)) != pin.size ||
			fmt.Sprintf("%x", sha256.Sum256(data)) != pin.hash {
			fail(stockExternalUnitMode, "stock external source bytes differ: "+rel)
		}
		out[rel] = data
	}
	return out
}

func (c *Compiler) loadOpaqueStockExternalCorpus(
	primary *Package, tested map[string]GoPackage, cache string, corpus stockOpaqueExternalCorpus, input map[string][]byte,
) *stockOpaqueExternalLoaded {
	if primary == nil || primary.ImportPath != corpus.owner || !filepath.IsAbs(cache) ||
		len(corpus.production) == 0 || len(corpus.internal) == 0 || len(corpus.tests) == 0 || len(input) != len(corpus.pins) {
		fail(stockExternalUnitMode, "requires one verified opaque stock external corpus")
	}
	resolved, err := filepath.EvalSymlinks(cache)
	if err != nil || resolved != cache {
		fail(stockExternalUnitMode, "expected a physical Go export cache")
	}
	p := tested[corpus.owner]
	if !slices.Equal(p.GoFiles, corpus.production) || !slices.Equal(p.TestGoFiles, corpus.internal) ||
		!slices.Equal(p.XTestGoFiles, corpus.tests) {
		fail(stockExternalUnitMode, "unexpected active stock source partition for "+corpus.owner)
	}
	roots := append([]string{corpus.owner}, p.TestImports...)
	roots = append(roots, p.XTestImports...)
	slices.Sort(roots)
	args := []string{"list", "-buildvcs=false", "-pgo=off", "-deps", "-export", "-json"}
	if corpus.owner == "bufio" && c.heapProfileName == heapMode {
		// Both the augmented selected archive and its ordinary
		// dependencies need this same authenticated Go build profile.
		args = append(args, heapBuildFlag)
	}
	cmd := c.stockExternalUnitDriver(append(args, slices.Compact(roots)...)...)
	raw, err := cmd.Output()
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
			fail(stockExternalUnitMode, "malformed ordinary opaque stock export metadata")
		}
		baseline[row.ImportPath] = row
	}
	ordinary, archives, vendor, err := authenticateOpaqueStockVendorImports(c.root, corpus.owner, input, baseline, tested, corpus.vendor)
	if err != nil {
		fail(stockExternalUnitMode, err.Error())
	}
	plan, err := planMixedStockArchives(c.root, corpus.owner, ordinary, archives)
	if err != nil {
		fail(stockExternalUnitMode, err.Error())
	}
	deps, ok := fmtStockInputsDigest(c.root, baseline)
	if !ok {
		fail(stockExternalUnitMode, "cannot bind the opaque original stock dependency sources")
	}
	imports := plan.importer(c.fs, func(row GoPackage) (io.ReadCloser, error) {
		rel, e := filepath.Rel(cache, row.Export)
		resolved, physicalErr := filepath.EvalSymlinks(row.Export)
		lst, fileErr := os.Lstat(row.Export)
		if e != nil || !filepath.IsLocal(rel) || !filepath.IsAbs(row.Export) ||
			physicalErr != nil || resolved != row.Export || fileErr != nil || !lst.Mode().IsRegular() ||
			lst.Size() < 1 || lst.Size() > 64*1024*1024 {
			return nil, fmt.Errorf("invalid private Go export artifact for %s", row.ImportPath)
		}
		f, err := os.Open(row.Export)
		if err != nil {
			return nil, err
		}
		st, err := f.Stat()
		if err != nil || !os.SameFile(st, lst) || st.Size() != lst.Size() {
			f.Close()
			return nil, fmt.Errorf("private Go export identity changed for %s", row.ImportPath)
		}
		return f, nil
	})
	owner, err := imports.Import(corpus.owner)
	if err != nil || owner == nil || owner.Path() != corpus.owner {
		fail(stockExternalUnitMode, "could not load the exact augmented archive owner "+corpus.owner)
	}
	q := &Package{GoPackage: plan.external}
	for _, name := range plan.external.GoFiles {
		data := input[corpus.owner+"/"+name]
		if len(data) == 0 {
			fail(stockExternalUnitMode, "unapproved original external source: "+name)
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
	return &stockOpaqueExternalLoaded{p: q, owner: owner, types: imports, verifiedInput: input, sourceDigest: deps, vendor: vendor}
}

// Only the Bufio construction consumer uses this path. Current io/math
// loaders and production Bufio code are not touched. Keep the Linux
// original net_test.go in both the source pins and archive census even
// though the selected Bufio construction roots never call that test.
var stockOpaqueBufioCorpus = stockOpaqueExternalCorpus{
	owner:      "bufio",
	production: []string{"bufio.go", "scan.go"},
	internal:   []string{"export_test.go"},
	tests:      []string{"bufio_test.go", "example_test.go", "net_test.go", "scan_test.go"},
	pins:       map[string]stockExternalFilePin{
		"bufio/bufio.go": {22499, "0393162eb1732d74ec5efe88760df58186f6847c525e577b297e8649c679580b"},
		"bufio/bufio_test.go": {52799, "f34c817d711870da85d379e0bb2cee8a214eb506731485f51aa9670a1630fd52"},
		"bufio/example_test.go": {5623, "6be5652e8a8b3e5de234a078f82aec40a6d992249b143331f071396995dfa163"},
		"bufio/export_test.go": {597, "a04b314337223f5319724347ebb2c499dbe099a79f2eba56b12f7df180173a05"},
		"bufio/net_test.go": {1917, "7afb1901253befb32d42de77f107799ed57658a53e15c2f4bee8a026368bffaf"},
		"bufio/scan.go": {14585, "67ad04ac41a859798cb26e112d52ac15ec2fb11b4948293e20c0f7983d029c0b"},
		"bufio/scan_test.go": {14597, "1999905bcc900211a79ecdcfc401eecc4135a37a015b8d73a87c68834307b639"},
		"bytes/bytes.go": {36356, "2228844174e0f9b5e751bade463cb9ad5f0cd8ef209f5cabcb3cc18d8844438c"},
		"bytes/reader.go": {3977, "5b42a3100971836c10b1e0d3699b46cffd41c8be23d09e1642ee42ff795dc6ab"},
		"io/io.go": {23003, "3945d328a9072e4f5970b7d4bc0eb834eec29fd22889a1ed9f3fb76ad41c3274"},
		"bytes/buffer.go": {16922, "4457385c174f963728d57902c5b474dacf5c2b7226f103045371a2b4cde7f119"},
		"errors/errors.go": {3091, "865b9cce008bf68d4d2cc4146455a9c5692756bbe57be29ee1ef0de345dafe1e"},
		"strings/reader.go": {3940, "cceec92b1c65a8b3b2b5fc2991ea0a54b1bf6c5fb75981de5fa91c7b2dadbb6d"},
		"net/dnsclient_unix.go": {25265, "97e1643224272588e5161f0572d3a36d80c4a636c1f6226ce7bc5b610144b630"},
		"vendor/golang.org/x/net/dns/dnsmessage/message.go": {71689, "e1cc3e8ed316b1b3e0153f5f3b6ee5ed2e0045d9ab3abf7eba7e00daadb773e6"},
		"vendor/golang.org/x/net/dns/dnsmessage/svcb.go": {9369, "b413325ec6bc9a8c95333e6da55be7f0f27473e3e6b1f5d317b8d0f0bd21a7b3"},
	},
	vendor: []stockOpaqueVendorAlias{{
		packagePath: "net", sourcePath: "golang.org/x/net/dns/dnsmessage",
		sourceFile: "dnsclient_unix.go", vendorFiles: []string{"message.go", "svcb.go"},
	}},
}

func (c *Compiler) loadStockExternalBufioUnit(primary *Package, tested map[string]GoPackage,
	selected, cache string, input map[string][]byte,
) *Compiler {
	corpus := stockOpaqueBufioCorpus
	loaded := c.loadOpaqueStockExternalCorpus(primary, tested, cache, corpus, input)
	p := loaded.p
	// Preserve the existing six legacy route names. Any newly admitted
	// source must independently close the actual typed ReadLine plan.
	legacy := false
	switch selected {
	case "TestNewReaderSizeIdempotent", "TestNewWriterSizeIdempotent", "TestReaderSize", "TestWriterSize", "TestBufferFull", "TestPeek":
		legacy = true
	}
	var root *ast.FuncDecl
	var source *ast.File
	var rows []testRootSelection
	for _, f := range p.Files {
		for _, a := range c.testFileRoots(p, f) {
			if a.Kind == "harness" || a.Kind == "fuzz" {
				c.bad(a.decl.Pos(), stockExternalUnitMode, "a genuine Bufio harness or fuzz seed is not silently omitted")
			}
			name := filepath.Base(c.fs.Position(f.Pos()).Filename)
			row := testRootSelection{testFileRoot: a, Go: "bufio/"+name, Package: p.ImportPath}
			if a.Kind == "unit" && a.Name == selected {
				if root != nil {
					c.bad(a.decl.Pos(), stockExternalUnitMode, "ambiguous original Bufio unit")
				}
				root, source, row.Selected = a.decl, f, true
			} else {
				row.Reason = "outside this selected original external Bufio unit"
			}
			rows = append(rows, row)
		}
	}
	q := planStockBufioConstructionUnit(p, loaded.owner, source, root)
	inactive := planStockBufioInactiveState(q)
	if q == nil || inactive == nil || (selected == "TestBufferFull") != (q.readSlicePair != nil) ||
		(selected == "TestPeek") != (q.peek != nil) || (q.readLine != nil) == legacy ||
		filepath.Base(c.fs.Position(source.Pos()).Filename) != "bufio_test.go" {
		fail(stockExternalUnitMode, "selected Bufio root is outside the proved original reader/writer slice")
	}
	needsHeap := q.readLine != nil && q.readLine.readAll != nil
	if needsHeap && (c.heapProfileName != heapMode || c.heapClasses == "") || !needsHeap && c.heapProfileName != "" {
		fail(stockExternalUnitMode, "the exact typed Bufio ReadAll path alone requires the explicit stock heap profile")
	}
	// Authenticated whole test bodies and outputs remain unchanged. Only
	// the selected root and exact constant groups may survive as active
	// Rust declarations; keep each original file mapping. The original
	// immutable Peek leaf's typed body is lowered in its unique factory.
	for _, f := range p.Files {
		kept := f.Decls[:0]
		for _, d := range f.Decls {
			g, _ := d.(*ast.GenDecl)
			if d == root || g != nil && inactive.usedConstantGroups[g] || q.lineFixture != nil &&
				(d == q.lineFixture.helper || d == q.lineFixture.decl) {
				kept = append(kept, d)
			} else if g == nil || g.Tok != token.IMPORT {
				dropTestRootFacts(p.Info, d)
			}
		}
		f.Decls = kept
	}
	inputs := map[string][]byte{}
	for _, name := range p.GoFiles {
		inputs[filepath.Join(p.Dir, name)] = loaded.verifiedInput["bufio/"+name]
	}
	check := c.checkedOpaqueStockBytes(corpus)
	for name, data := range loaded.verifiedInput {
		if !bytes.Equal(data, check[name]) {
			fail(stockExternalUnitMode, "stock Bufio source changed while preparing the original unit")
		}
	}
	c.stockExternalUnit = &stockExternalReadWriterPlan{pkg: p, owner: loaded.owner, unit: root, inputs: inputs, bufioConstruction: q}
	c.ext = loaded.types
	c.pkgs = map[string]*Package{p.ImportPath: p}
	c.stockRegularReadIO, c.nativeBufioGraph = true, true
	c.testOnly = map[string]bool{p.ImportPath: true}
	readSlices := 0
	if q.readSlicePair != nil {
		readSlices = len(q.readSlicePair.reads)
	}
	scope := "one original external Bufio construction unit over native stock constructors; no full Go source/stdlib claim"
	if q.readSlicePair != nil || q.peek != nil || q.readLine != nil {
		scope = "one original external Bufio live byte-buffer unit over native read cursors; no full Go source/stdlib claim"
	}
	peeks, reads, eofLeaves := 0, 0, 0
	if q.peek != nil {
		peeks, reads, eofLeaves = len(q.peek.receivers), q.peek.nativeReads, 1
	}
	readLines, allBeforeLines := 0, 0
	if q.readLine != nil {
		readLines = 1 // original physical call, not its dynamic loop count
		if q.readLine.readAll != nil { allBeforeLines = 1 }
	}
	lineFixtureRows, lineFixtureObservations := 0, 0
	if q.lineFixture != nil {
		lineFixtureRows, lineFixtureObservations = len(q.lineFixture.rows), q.lineFixture.sites
	}
	receipt := struct {
		Schema       string              `json:"schema"`
		Scope        string              `json:"scope"`
		Roots        []testRootSelection `json:"roots"`
		Initializers []string            `json:"omitted_private_inert_initializers"`
		SourceDigest string              `json:"ordinary_stock_dependency_sources_sha256"`
		Ctors        int                 `json:"native_buffer_constructors"`
		Sizes        int                 `json:"native_live_sizes"`
		Identity     int                 `json:"native_identity_comparisons"`
		Vendor       map[string]string   `json:"stock_goroot_vendor_edges"`
		ReadSlices   int                 `json:"native_live_read_slice_sites,omitempty"`
		Peeks        int                 `json:"native_live_peek_sites,omitempty"`
		Reads        int                 `json:"native_live_peek_read_sites,omitempty"`
		EOFLeaves    int                 `json:"inline_original_data_plus_eof_readers,omitempty"`
		ReadLines    int                 `json:"native_live_read_line_sites,omitempty"`
		LineRows     int                 `json:"native_read_line_fixture_rows,omitempty"`
		LineReads    int                 `json:"native_read_line_fixture_observations,omitempty"`
		ReadAllBeforeLine int            `json:"native_read_all_before_line_sites,omitempty"`
	}{"go2rust-stock-external-bufio/v1", scope,
		rows, inactive.zeroAndInertInitializers, loaded.sourceDigest, len(q.ctors), len(q.sizes), len(q.checks), loaded.vendor, readSlices, peeks, reads, eofLeaves, readLines, lineFixtureRows, lineFixtureObservations, allBeforeLines}
	out, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		fail("stdlib-manifest", err.Error())
	}
	c.files["go2rust-stock-external-bufio.json"] = append(out, '\n')
	return c
}

func (e Emitter) stockExternalBufioCall(call *ast.CallExpr) string {
	if out := e.stockExternalBufioPeekCall(call); out != "" {
		return out
	}
	if out := e.stockExternalBufioReadLine(call); out != "" {
		return out
	}
	if out := e.stockExternalBufioReadAllBeforeLine(call); out != "" {
		return out
	}
	active := e.c.stockExternalUnit
	if active == nil || active.pkg != e.p || active.bufioConstruction == nil {
		return ""
	}
	if fn := active.bufioConstruction.ctors[call]; fn != nil {
		return e.emitBufioConstructor(call, fn)
	}
	return ""
}
