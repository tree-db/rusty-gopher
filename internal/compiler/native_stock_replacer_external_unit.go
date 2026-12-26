package compiler

import (
	"bytes"
	"encoding/json"
	"go/ast"
	"go/types"
	"path/filepath"
	"slices"
)

func (c *Compiler) loadStockExternalStringsUnit(primary *Package, tested map[string]GoPackage, selected, cache string) *Compiler {
	src, err := c.prepareNativeStockStringsOriginal(primary, tested, selected, cache)
	if err != nil {
		c.rejectStockExternalStrings(err)
	}
	q := src.pkg
	// Prepare the library role against the same typed external package.
	// Do not overwrite the compiler's graph or allow a connected default
	// strings adapter merely to diagnose a failed plan.
	probe := *c
	probe.pkgs = map[string]*Package{q.ImportPath: q}
	var bytesPkg *types.Package
	for _, p := range q.Type.Imports() {
		if p.Path() == "bytes" {
			bytesPkg = p
		}
	}
	spread := probe.planNativeReplacerSpreads(q, src.file, src.root, src.stock)
	rows := planNativeReplacerCaseTable(q, src.root, src.stock, bytesPkg)
	values := probe.prepareNativeReplacerCaseValues(q, src.file, src.root, rows, src.stock, spread)
	var init *nativeOriginalStringsInit
	var effects *nativeOriginalStringsEffects
	var bindings *nativeOriginalStringsBindings
	if values != nil {
		init, err = probe.prepareNativeOriginalStringsInit(src, values)
		if err != nil {
			c.rejectStockExternalStrings(err)
		}
		effects, err = probe.prepareNativeOriginalStringsEffects(init)
		if err != nil {
			c.rejectStockExternalStrings(err)
		}
		bindings, err = prepareNativeOriginalStringsBindings(effects, spread)
	} else {
		// This requires a disjoint, completely typed local Switch -> one
		// function-slot root. It is not a fallback for a rejected rule
		// table, unproved Writer or different external initializer.
		trim, trimErr := probe.prepareNativeStockTrimUnit(src)
		if trimErr == nil {
			init, err = probe.prepareNativeOriginalStringsTrimInit(trim)
			if err != nil {
				c.rejectStockExternalStrings(err)
			}
			bindings, err = prepareNativeOriginalStringsTrimBindings(init)
		} else {
			split, splitErr := probe.prepareNativeStockSplitUnit(src)
			if splitErr != nil {
				c.rejectStockExternalStrings(splitErr)
			}
			init, err = probe.prepareNativeOriginalStringsSplitInit(split)
			if err != nil {
				c.rejectStockExternalStrings(err)
			}
			bindings, err = prepareNativeOriginalStringsSplitBindings(init)
		}
	}
	if err != nil {
		c.rejectStockExternalStrings(err)
	}
	if !c.prepareOriginalStringsDependencyBoundary(bindings) {
		c.bad(src.root.Pos(), stockExternalUnitMode, "original selected strings scope lacks its exact stock startup boundary")
	}
	for path, before := range src.frozen {
		after, err := freezeNativeExternalStringInput(q.Dir, filepath.Base(path))
		if err != nil || !bytes.Equal(before, after) {
			fail(stockExternalUnitMode, "original external strings input changed before commit")
		}
	}

	if trim := bindings.trim; trim != nil &&
		(trim.provider.compiler != &probe || trim.provider.root != c.heapGoRoot || trim.provider.stock != src.stock) {
		fail(stockExternalUnitMode, "cannot attach the same verified original trim provider")
	}

	if split := bindings.split; split != nil &&
		(split.provider.compiler != &probe || split.provider.goRoot != c.heapGoRoot || split.provider.stock != src.stock) {
		fail(stockExternalUnitMode, "cannot attach the same verified original split provider")
	}

	// All retained statements remain the original typed ones. Only
	// unselected roots and their already-disposed initialized globals
	// are physically outside this emitted test crate.
	kept := make(map[*ast.ValueSpec]bool, len(init.kept))
	for _, s := range init.kept {
		kept[s] = true
	}
	for _, f := range q.Files {
		var decls []ast.Decl
		for _, d := range f.Decls {
			switch x := d.(type) {
			case *ast.FuncDecl:
				if x == src.root {
					decls = append(decls, x)
				} else {
					dropTestRootFacts(q.Info, x)
				}
			case *ast.GenDecl:
				var remain []ast.Spec
				for _, spec := range x.Specs {
					v, _ := spec.(*ast.ValueSpec)
					st, _ := spec.(*ast.TypeSpec)
					if v != nil && kept[v] {
						remain = append(remain, v)
					} else if split := bindings.split; split != nil && st != nil && q.Info.Defs[st.Name] == split.row.Obj() {
						remain = append(remain, st)
					} else {
						dropTestRootFacts(q.Info, spec)
					}
				}
				if len(remain) != 0 {
					copy := *x
					copy.Specs = remain
					decls = append(decls, &copy)
				}
			}
		}
		f.Decls = decls
	}
	if trim := bindings.trim; trim != nil {
		trim.provider.compiler = c
	}
	if split := bindings.split; split != nil {
		split.provider.compiler = c
		if c.lexicalTestByteRecords == nil {
			c.lexicalTestByteRecords = map[*types.Named]*types.Struct{}
		}
		c.lexicalTestByteRecords[split.row] = split.row.Underlying().(*types.Struct)
	}
	c.pkgs = probe.pkgs
	c.ext = src.imports
	c.testOnly = map[string]bool{q.ImportPath: true}
	c.stockExternalStrings = bindings
	if effects != nil {
		// Same lexical value-record ABI used by existing pointer rows:
		// clone handles, never copy or reconstruct the pointee.
		if c.lexicalTestByteRecords == nil {
			c.lexicalTestByteRecords = map[*types.Named]*types.Struct{}
		}
		c.lexicalTestByteRecords[values.table.record] = effects.row
	}
	type receipt struct {
		Schema       string                 `json:"schema"`
		Scope        string                 `json:"scope"`
		Roots        []testRootSelection    `json:"roots"`
		Initializers int                    `json:"checked_external_initializers"`
		NativeOrder  []string               `json:"retained_eager_replacers"`
		EagerTrimTables []string             `json:"retained_eager_trim_tables,omitempty"`
		EagerSplitTable []string             `json:"retained_eager_split_inputs,omitempty"`
		SplitSites      int                  `json:"native_split_calls,omitempty"`
		TrimItems int                       `json:"native_trim_function_items,omitempty"`
		Rows         int                    `json:"live_table_rows"`
		Ctors        int                    `json:"native_constructors"`
		Spreads      int                    `json:"checked_variadic_copy_sites"`
		Repeats      int                    `json:"native_repeat_calls"`
		Reports      int                    `json:"original_report_calls"`
		Imports      int                    `json:"physical_imports"`
		Dependencies string                 `json:"ordinary_stock_dependency_sources_sha256"`
	}
	meta := receipt{
		Schema: "go2rust-stock-external-strings/v1",
		Scope: "one authentic selected external strings unit with a closed native Replacer and fresh Buffer; not stock production or whole-package replay",
		Roots: src.roots, Initializers: len(init.order), Imports: len(bindings.physical),
		Dependencies: src.archiveHash,
	}
	if effects != nil {
		meta.Ctors, meta.Spreads, meta.Repeats, meta.Reports = len(values.constructs), len(spread.spreads),
			len(bindings.repeats), len(effects.report)
		for _, slot := range init.order {
			if slot.keep {
				meta.NativeOrder = append(meta.NativeOrder, slot.value.Name())
			}
		}
		for _, appendRows := range values.table.rows {
			meta.Rows += len(appendRows)
		}
	} else if t := bindings.trim; t != nil {
		meta.Scope = "one authentic selected external strings unit with a finite live trim function slot; not stock production or whole-package replay"
		meta.TrimItems, meta.Reports = len(t.assign), len(t.reports)
		meta.EagerTrimTables = []string{t.table.Name()}
		meta.Rows = len(t.tableLit.Elts)
	} else {
		s := bindings.split
		meta.Scope = "one authentic selected external strings unit with actual ordered Split/Collect outcomes; not stock production or whole-package replay"
		meta.Rows, meta.Reports, meta.SplitSites = len(s.tableLit.Elts), len(s.reports), len(s.sites)
		for _, slot := range init.order {
			if slot.keep {
				meta.EagerSplitTable = append(meta.EagerSplitTable, slot.value.Name())
			}
		}
	}
	record, err := json.MarshalIndent(meta, "", "  ")
	if err != nil {
		fail(stockExternalUnitMode, err.Error())
	}
	c.files["go2rust-stock-external-strings.json"] = append(record, '\n')
	return c
}

func (c *Compiler) rejectStockExternalStrings(err error) {
	if d, ok := err.(externalMathScopeError); ok {
		c.bad(d.pos, stockExternalUnitMode, d.reason)
	}
	fail(stockExternalUnitMode, err.Error())
}

// The native external unit is a selected test with no flag/environment
// observer. Keep custody for real physical testenv and asan imports;
// their actual original native actions are not representation permissions.
// Various testenv computations are deferred OnceValues, and the two
// immediate os.Environ/flag.Bool results cannot be observed by the proved
// stock Replacer/Buffer/assertion path. The Go oracle must still run the
// authentic selected root with its original initialization and no extra
// flags, never a manufactured or rewritten test package.
func (c *Compiler) prepareOriginalStringsDependencyBoundary(q *nativeOriginalStringsBindings) bool {
	if c.heapProfileName != heapMode || c.heapClasses == "" {
		return false
	}
	src := q.stockOriginal()
	if src == nil {
		return false
	}
	archives := src.archivePlan
	if src.archiveHash == "" || src.pkg == nil || archives == nil ||
		archives.owner.ImportPath != "strings [strings.test]" || archives.owner.ForTest != "strings" ||
		archives.external.ImportPath != src.pkg.ImportPath || archives.external.ForTest != "strings" {
		return false
	}
	for _, object := range q.live {
		p := object.Pkg()
		if b, ok := object.(*types.PkgName); ok {
			p = b.Imported()
		}
		if p == nil {
			return false
		}
		switch p.Path() {
		case "strings", "bytes", "testing":
		case "slices", "math":
			if q.split == nil || q.splitInit == nil {return false}
		default:
			return false
		}
	}
	// These are the canonical-name rows from the same import plan that
	// type-checked the original external source, not an ordinary-name
	// lookup in go list -test results. testenv directly imports the tested
	// strings package, so its checked export is the augmented variant.
	for _, path := range []string{"internal/testenv", "internal/asan"} {
		row, ok := archives.archives[path]
		if !ok || !checkedOriginalStringsProjectedDependency(c.root, path, row) {
			return false
		}
	}
	return pinnedNativeStockMathFiles(filepath.Join(c.heapGoRoot, "src"), nativeOriginalStringsProjectionPins)
}

func checkedOriginalStringsProjectedDependency(root, path string, row GoPackage) bool {
	if !row.Standard || !row.Goroot || row.Module != nil ||
		row.Dir != filepath.Join(root, filepath.FromSlash(path)) ||
		len(row.CgoFiles)+len(row.SFiles) != 0 {
		return false
	}
	got := slices.Clone(row.GoFiles)
	slices.Sort(got)
	switch path {
	case "internal/testenv":
		const chosenStrings = "strings [strings.test]"
		return row.ImportPath == "internal/testenv [strings.test]" && row.ForTest == "strings" &&
			row.Name == "testenv" && row.ImportMap["strings"] == chosenStrings &&
			slices.Contains(row.Imports, chosenStrings) &&
			slices.Equal(got, []string{"exec.go", "opt.go", "testenv.go", "testenv_notwin.go", "testenv_unix.go"})
	case "internal/asan":
		return row.ImportPath == path && row.ForTest == "" && row.Name == "asan" &&
			len(row.ImportMap) == 0 && slices.Equal(got, []string{"doc.go", "noasan.go"})
	}
	return false
}

var nativeOriginalStringsProjectionPins = map[string]nativeStockMathSourcePin{
	"internal/asan/doc.go":             {460, "dfd59da21a8923944fe984eb6d64ae87ccc9eb3b9bc895240c20ec7db6115e81"},
	"internal/asan/noasan.go":          {333, "7de9002b9b667f10f43cab22616ad65348a8e35d0a1c29ef871f817c27211143"},
	"internal/testenv/exec.go":         {8210, "2a28104799ef67877aed3e920c7603cc91745e556a11fd023720789e7b55192e"},
	"internal/testenv/opt.go":          {303, "20bdac693b9960c00e972f1b85b9e770c6158f194d44e396df05b2d62e314268"},
	"internal/testenv/testenv.go":      {17211, "724ba6bc973d0ff254091960d5a741d970b2388b33b03f6617e4a457243ff41a"},
	"internal/testenv/testenv_notwin.go": {1173, "d01bb51ccc0613200303308fcbc6653b363731b4b17f3517d6e4ed0cace24bdd"},
	"internal/testenv/testenv_unix.go":  {997, "f96204a1c588770736dbea71cd8b9e62d6c8bf4e997859f732a9ca84d982670d"},
}

func (q *nativeOriginalStringsBindings) renderCall(e Emitter, n *ast.CallExpr) string {
	if q == nil {
		return ""
	}
	if q.trim != nil {
		return q.trim.emitCall(e, n)
	}
	if q.split != nil {
		return q.split.renderCall(e, n)
	}
	if q.effects == nil || !q.effects.init.values.ordinaryTestEmitter(e) {
		return ""
	}
	if code := q.renderRepeat(e, n); code != "" {
		return code
	}
	if code := q.effects.init.values.renderConstructor(e, n); code != "" {
		return code
	}
	return q.effects.init.values.renderMethod(e, n)
}

func (q *nativeOriginalStringsBindings) rustValueType(e Emitter, t types.Type) string {
	if q != nil && q.effects != nil && q.effects.init.values.ownsReplacerType(e, t) {
		return "crate::go_native_replacer_general::ReplacerHandle"
	}
	return ""
}

func (q *nativeOriginalStringsBindings) emitGlobal(e Emitter, value *types.Var, spec *ast.ValueSpec) (string, string) {
	if q == nil {
		return "", ""
	}
	if q.split != nil {
		return q.split.globalDecl(e, q.splitInit, value, spec)
	}
	if q.effects == nil {
		return "", ""
	}
	return q.effects.globalDecl(e, value, spec)
}

func (q *nativeOriginalStringsBindings) emitPrelude(e Emitter, f *types.Func) string {
	if q == nil {
		return ""
	}
	if t := q.trim; t != nil {
		if t.ownedEmitter(e) && e.p.Info.Defs[t.original.root.Name] == f {
			return e.object(t.table, t.table.Name()) + ".with(|_| ());\n"
		}
		return ""
	}
	if q.split != nil {
		return q.split.testPrelude(e, q.splitInit, f)
	}
	if q.effects == nil {
		return ""
	}
	return q.effects.testPrelude(e, f)
}

func (q *nativeOriginalStringsBindings) stockOriginal() *nativeStockStringsOriginal {
	if q == nil {
		return nil
	}
	if q.trimInit != nil {
		return q.trimInit.original
	}
	if q.splitInit != nil {
		return q.splitInit.original
	}
	if q.effects != nil && q.effects.init != nil {
		return q.effects.init.original
	}
	return nil
}

func (q *nativeOriginalStringsBindings) splitSequenceRuntime() string {
	if q == nil {
		return stringSplitSeqRuntime
	}
	return q.split.splitSequenceRuntime()
}

func (q *nativeOriginalStringsBindings) emitStringDecl(e Emitter, d *ast.DeclStmt) string {
	if q == nil || q.trim == nil {
		return ""
	}
	return q.trim.emitDecl(e, d)
}
func (q *nativeOriginalStringsBindings) emitStringAssign(e Emitter, s *ast.AssignStmt) string {
	if q == nil || q.trim == nil {
		return ""
	}
	return q.trim.emitAssign(e, s)
}
