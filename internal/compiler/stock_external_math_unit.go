package compiler

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/parser"
	"go/types"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

var originalExternalMathInputs = map[string]string{
	"all_test.go":     "2f41152dfdfbb35f8a043198294f6dc6132f0c028063b85475b03a47e2ef4dfe",
	"const_test.go":   "2bb9ec94abb24fbd80637e81315ae51d8a7942e0f2c115031ab4b39b4fe09cc7",
	"example_test.go": "7ffe540ede6a96ce2ad442b87eeee1179730893abde72ff2b05c5d2effdbd95b",
	"export_test.go":  "063eef953ba2cc04e59447faee1c72bb5381c02d5b63f5b0e3f835c5312c8e2d",
	"huge_test.go":    "9183aca02b7ed90d878f30f1d960e98a7ec87878768a08b7636b8a7d59c55e5a",
}

func (c *Compiler) freezeExternalMathInput(dir, name string) []byte {
	expected, selected := originalExternalMathInputs[name]
	file := filepath.Join(dir, name)
	actual, err := filepath.EvalSymlinks(file)
	st, stErr := os.Lstat(file)
	if !selected || err != nil || stErr != nil || actual != file || !st.Mode().IsRegular() || st.Size() > 128<<10 {
		fail(stockExternalUnitMode, "invalid physical input to the original stock math scope: "+name)
	}
	raw, err := os.ReadFile(file)
	if err != nil || int64(len(raw)) != st.Size() || fmt.Sprintf("%x", sha256.Sum256(raw)) != expected {
		fail(stockExternalUnitMode, "pinned original stock math source differs: "+name)
	}
	return raw
}

// The selected math package is an authenticated opaque owner. Its Go assembly
// is never translated and no ordinary source-translation assembly rule changes.
func (c *Compiler) loadStockExternalMathUnit(primary *Package, tested map[string]GoPackage, selected, cache string) *Compiler {
	if primary == nil || primary.ImportPath != "math" || selected == "" || cache == "" || c.heapProfileName != heapMode ||
		!c.standardMathPredicates || !pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockIEEESourcePins) ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockLogSourcePins) ||
		!pinnedNativeStockMathLeaves(c.heapGoRoot, nativeStockExpMathPins) ||
		!pinnedNativeStockExpCPUSources(c.heapGoRoot) {
		fail(stockExternalUnitMode, "requires the pinned Linux/amd64 external stock math and early startup profile")
	}
	if actual, err := filepath.EvalSymlinks(cache); err != nil || actual != cache {
		fail(stockExternalUnitMode, "expected a physical private Go archive cache")
	}
	p := tested["math"]
	if !slices.Equal(p.TestGoFiles, []string{"export_test.go"}) ||
		!slices.Equal(p.XTestGoFiles, []string{"all_test.go", "const_test.go", "example_test.go", "huge_test.go"}) {
		fail(stockExternalUnitMode, "stock math's active original test partition differs")
	}
	roots := append([]string{"math"}, p.TestImports...)
	roots = append(roots, p.XTestImports...)
	slices.Sort(roots)
	args := []string{"list", "-buildvcs=false", "-pgo=off", "-deps", "-export", "-json", "-gcflags=all=-d=variablemakethreshold=0"}
	output, err := c.stockExternalUnitDriver(append(args, slices.Compact(roots)...)...).Output()
	if err != nil {
		fail(stockExternalUnitMode, "cannot obtain ordinary stock math export metadata")
	}
	ordinary := map[string]GoPackage{}
	decoder := json.NewDecoder(bytes.NewReader(output))
	for {
		var row GoPackage
		err := decoder.Decode(&row)
		if err == io.EOF {
			break
		}
		if err != nil || row.ImportPath == "" || ordinary[row.ImportPath].ImportPath != "" {
			fail(stockExternalUnitMode, "malformed ordinary stock math archive metadata")
		}
		ordinary[row.ImportPath] = row
	}
	archives, err := planMixedStockArchives(c.root, "math", ordinary, tested)
	if err != nil {
		fail(stockExternalUnitMode, err.Error())
	}
	deps, ok := fmtStockInputsDigest(c.root, ordinary)
	if !ok {
		fail(stockExternalUnitMode, "cannot bind original stock math archive dependencies")
	}
	imports := archives.importer(c.fs, func(row GoPackage) (io.ReadCloser, error) {
		rel, err := filepath.Rel(cache, row.Export)
		actual, physicalErr := filepath.EvalSymlinks(row.Export)
		st, fileErr := os.Lstat(row.Export)
		if err != nil || !filepath.IsLocal(rel) || !filepath.IsAbs(row.Export) || physicalErr != nil ||
			actual != row.Export || fileErr != nil || !st.Mode().IsRegular() || st.Size() < 1 || st.Size() > 64<<20 {
			return nil, fmt.Errorf("invalid private Go export artifact for %s", row.ImportPath)
		}
		return os.Open(row.Export)
	})
	stock, err := imports.Import("math")
	if err != nil {
		fail(stockExternalUnitMode, "cannot open exact augmented math export")
	}
	q := &Package{GoPackage: archives.external}
	frozen := map[string][]byte{}
	internal := c.freezeExternalMathInput(q.Dir, "export_test.go")
	for _, name := range archives.external.GoFiles {
		raw := c.freezeExternalMathInput(q.Dir, name)
		path := filepath.Join(q.Dir, name)
		file, err := parser.ParseFile(c.fs, path, raw, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			fail(stockExternalUnitMode, err.Error())
		}
		frozen[path] = raw
		q.Files = append(q.Files, file)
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
	var rootsSelection []testRootSelection
	for _, file := range q.Files {
		for _, r := range c.testFileRoots(q, file) {
			if r.Kind == "harness" || r.Kind == "fuzz" {
				c.bad(r.decl.Pos(), stockExternalUnitMode, "an original harness or fuzz seed cannot be silently omitted")
			}
			row := testRootSelection{
				testFileRoot: r, Go: "math/" + filepath.Base(c.fs.PositionFor(file.Pos(), false).Filename), Package: q.ImportPath,
			}
			if r.Kind == "unit" && r.Name == selected {
				if root != nil {
					c.bad(r.decl.Pos(), stockExternalUnitMode, "ambiguous original math unit")
				}
				root, row.Selected = r.decl, true
			} else {
				row.Reason = "outside this selected original external unit"
			}
			rootsSelection = append(rootsSelection, row)
		}
	}
	if root == nil {
		fail(stockExternalUnitMode, "unknown original external stock math unit")
	}
	m, err := c.planStockExternalMath(q, stock, root)
	if d, ok := err.(externalMathScopeError); ok {
		at := c.fs.PositionFor(d.pos, false)
		path, relErr := filepath.Rel(c.root, at.Filename)
		if relErr != nil || !filepath.IsLocal(path) {
			fail(stockExternalUnitMode, d.reason)
		}
		panic(Reject{stockExternalUnitMode, filepath.ToSlash(path), at.Line, at.Column, d.reason})
	}
	if err != nil {
		fail(stockExternalUnitMode, err.Error())
	}
	if m.scaleOperation != "" && !pinnedNativeStockMathLeaves(c.heapGoRoot, stockExternalScaleExtraPins) {
		fail(stockExternalUnitMode, "selected IEEE scaling source constants or comparison leaves differ from stock")
	}
	m.inputs = frozen
	for path, before := range frozen {
		if !bytes.Equal(before, c.freezeExternalMathInput(q.Dir, filepath.Base(path))) {
			fail(stockExternalUnitMode, "original external math source changed after type checking")
		}
	}
	if !bytes.Equal(internal, c.freezeExternalMathInput(q.Dir, "export_test.go")) {
		fail(stockExternalUnitMode, "original augmented math input changed after type checking")
	}
	// Commit the complete graph in one step. As in the IO stock external
	// lane, declarations suppressed after type checking do not change the
	// original mapped file bytes. Every live function's statements stay intact.
	kept := map[*ast.ValueSpec]bool{}
	for _, t := range m.order {
		kept[t.spec] = true
	}
	if m.fma != nil {
		kept[m.fma.aliasSpec] = true
	}
	for _, file := range q.Files {
		all := make([]ast.Decl, 0, len(file.Decls))
		for _, d := range file.Decls {
			switch x := d.(type) {
			case *ast.FuncDecl:
				if m.functions[x] {
					all = append(all, x)
				} else {
					dropTestRootFacts(q.Info, x)
				}
			case *ast.GenDecl:
				var remain []ast.Spec
				for _, spec := range x.Specs {
					v, _ := spec.(*ast.ValueSpec)
					row, _ := spec.(*ast.TypeSpec)
					if v != nil && kept[v] || row != nil && m.keptRowTypes[row] {
						remain = append(remain, spec)
					} else {
						dropTestRootFacts(q.Info, spec)
					}
				}
				if len(remain) != 0 {
					copy := *x
					copy.Specs = remain
					all = append(all, &copy)
				}
			}
		}
		file.Decls = all
	}
	fn, _ := q.Info.Defs[m.root.Name].(*types.Func)
	c.stockExternalMath = m
	if len(m.powers) != 0 || m.gamma != nil || len(m.erfs) != 0 {
		calls := make(map[*ast.CallExpr]string, len(m.powers)+len(m.erfs))
		for call, operation := range m.powers {
			calls[call] = operation
		}
		for call, operation := range m.erfs {
			calls[call] = operation
		}
		c.nativeStockExpExample = &nativeStockExpExamplePlan{pkg: q, root: fn, calls: calls}
	}
	c.ext = imports
	c.pkgs = map[string]*Package{q.ImportPath: q}
	c.testOnly = map[string]bool{q.ImportPath: true}
	if m.fma != nil {
		c.nativeStockModFMA = c.prepareNativeStockModFMA(stock)
		if c.nativeStockModFMA == nil {
			fail(stockExternalUnitMode, "selected FMA needs the exact pinned native numerical source")
		}
	}
	if !c.prepareExternalMathGamma(m) {
		fail(stockExternalUnitMode, "cannot install the same checked native Gamma dependencies")
	}
	type tableReceipt struct {
		Name string `json:"name"`
		Rows int    `json:"rows"`
		Width int   `json:"width"`
	}
	receipt := struct {
		Schema string `json:"schema"`
		Scope string `json:"scope"`
		Roots []testRootSelection `json:"roots"`
		Tables []tableReceipt `json:"tables"`
		Calls int `json:"owned_math_calls"`
		PowerCalls int `json:"startup_owned_power_calls"`
		ErfCalls int `json:"startup_owned_erf_calls,omitempty"`
		ErfinvCalls int `json:"native_erfinv_calls,omitempty"`
		ErfinvOperation string `json:"native_erfinv_operation,omitempty"`
		GammaCalls int `json:"startup_owned_gamma_calls,omitempty"`
		BesselOp string `json:"stock_bessel_operation,omitempty"`
		BesselCalls int `json:"native_bessel_calls,omitempty"`
		LgammaCalls int `json:"native_lgamma_calls,omitempty"`
		ScaleOperation string `json:"stock_ieee_scale_operation,omitempty"`
		ScaleCalls int `json:"stock_ieee_scale_calls,omitempty"`
		FMADirect int `json:"native_fma_direct_calls,omitempty"`
		FMAPortable int `json:"native_fma_portable_value_calls,omitempty"`
		Ranges int `json:"read_only_table_ranges,omitempty"`
		LogVariant string `json:"stock_log_variant,omitempty"`
		LogCalls int `json:"stock_log_variant_calls,omitempty"`
		LogPeers int `json:"stock_log_peer_calls,omitempty"`
		Signbits int `json:"non_nan_signbit_calls"`
		ImportDigest string `json:"ordinary_stock_dependency_sources_sha256"`
	}{"go2rust-stock-external-math/v1", "one unchanged original external selected unit over an opaque native math owner; not a production or complete Go package qualification",
		rootsSelection, nil, len(m.mathCalls), len(m.powers), len(m.erfs), len(m.erfInverses), m.erfInverseOperation, m.gammaCallCount(), m.besselOp, len(m.besselCalls), len(m.lgammaCalls), m.scaleOperation, len(m.scaleCalls), m.fmaCallCount(), m.fmaCallCount(), len(m.ranges), m.logVariant, len(m.logCalls), len(m.logPeers), len(m.signbits), deps}
	for _, table := range m.order {
		width := 1
		if a, ok := table.elem.(*types.Array); ok {
			width = int(a.Len())
		} else if row, ok := table.elem.Underlying().(*types.Struct); ok {
			width = row.NumFields()
		}
		receipt.Tables = append(receipt.Tables, tableReceipt{table.variable.Name(), len(table.literal.Elts), width})
	}
	bytes, err := json.MarshalIndent(receipt, "", "  ")
	if err != nil {
		fail(stockExternalUnitMode, err.Error())
	}
	c.files["go2rust-stock-external-math.json"] = append(bytes, '\n')
	return c
}

func (e Emitter) externalMathTableDeclaration(v *types.Var, s *ast.ValueSpec) (string, string) {
	q := e.c.stockExternalMath
	if q == nil || q.pkg != e.p {
		return "", ""
	}
	if f := q.fma; f != nil && f.alias == v && f.aliasSpec == s {
		return e.externalMathFMASlot(f)
	}
	if q.tables[v] == nil || q.tables[v].spec != s {
		return "", ""
	}
	t := q.tables[v]
	rustType := e.valueType(t.elem, s)
	leaf := "_g_stock_external_math_" + name(v.Name())
	var out strings.Builder
	fmt.Fprintf(&out, "std::thread_local! { pub(crate) static %s: [%s; %d] = [\n",
		leaf, rustType, len(t.literal.Elts))
	for _, row := range t.literal.Elts {
		fmt.Fprintf(&out, "%s,\n", e.eval(row, t.elem))
	}
	out.WriteString("]; }\n")
	return out.String(), leaf + " as " + name(v.Name())
}

func (e Emitter) externalMathTablePrelude(fn *types.Func) string {
	q := e.c.stockExternalMath
	if !e.test || q == nil || q.pkg != e.p || q.pkg.Info.Defs[q.root.Name] != fn {
		return ""
	}
	var s strings.Builder
	if q.fma != nil && q.fma.aliasFirst {
		v := q.fma.alias
		fmt.Fprintf(&s, "%s.with(|_| ());\n", e.object(v, v.Name()))
	}
	for _, table := range q.order {
		v := table.variable
		fmt.Fprintf(&s, "%s.with(|_| ());\n", e.object(v, v.Name()))
	}
	if q.fma != nil && !q.fma.aliasFirst {
		v := q.fma.alias
		fmt.Fprintf(&s, "%s.with(|_| ());\n", e.object(v, v.Name()))
	}
	return s.String()
}

func (e Emitter) externalMathTableIndex(n *ast.IndexExpr) string {
	q := e.c.stockExternalMath
	if q == nil || q.pkg != e.p || q.indexes[n] == nil {
		return ""
	}
	t := q.indexes[n]
	v := t.variable
	read := "_g_math_table[_g_math_table_i]"
	if t.record != nil {
		read += ".clone()"
	}
	return "{ let _g_math_table_i = " + e.index(n.Index) + "; " +
		e.object(v, v.Name()) + ".with(|_g_math_table| " + read + ") }"
}

func (e Emitter) externalMathUnitCall(n *ast.CallExpr) string {
	q := e.c.stockExternalMath
	if q == nil || q.pkg != e.p {
		return ""
	}
	if table := q.lengths[n]; table != nil {
		return fmt.Sprintf("%di64", len(table.literal.Elts))
	}
	if q.fma != nil && (n == q.fma.direct || n == q.fma.portable) {
		return e.externalMathFMACall(q.fma, n)
	}
	f := q.mathCalls[n]
	if f == nil {
		return ""
	}
	if q.erfInverses[n]==f{return e.externalMathErfinv(n,f)}
	if q.lgammaCalls[n] == f {
		return e.externalMathLgamma(n, f)
	}
	if q.scaleCalls[n] == f {
		if code := e.c.nativeStockIEEE.renderDirect(e, n); code != "" {
			return code
		}
		e.reject(n, "selected stock IEEE scaling lost its exact typed native provider")
	}
	if q.besselCalls[n] == f {
		return e.externalMathBessel(n, f)
	}
	if code := e.externalMathGamma(n, f); code != "" {
		return code
	}
	if q.logCalls[n] == f || q.logPeers[n] == f && f.Name() == "Ldexp" {
		if code := e.c.nativeStockIEEE.renderDirect(e, n); code != "" {
			return code
		}
		e.reject(n, "selected stock logarithm lost its exact native IEEE provider")
	}
	switch f.Name() {
	case "Abs", "Inf", "Nextafter":
		if e.c.exactFloatMath == nil {
			e.c.exactFloatMath = map[string]bool{}
		}
		return e.exactFloatMath(n, f)
	case "Signbit":
		if q.signbits[n] {
			e.markFloat()
			if e.c.exactFloatMath == nil {
				e.c.exactFloatMath = map[string]bool{}
			}
			e.c.exactFloatMath["Signbit"] = true
			return "(" + e.eval(n.Args[0], types.Typ[types.Float64]) + ").is_sign_negative()"
		}
	}
	return ""
}

func (e Emitter) externalMathRangeTable(n *ast.RangeStmt) *externalMathTable {
	q := e.c.stockExternalMath
	if !e.test || q == nil || q.pkg != e.p {
		return nil
	}
	return q.ranges[n]
}
