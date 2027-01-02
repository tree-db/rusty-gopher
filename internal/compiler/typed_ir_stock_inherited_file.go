package compiler

// Bounded genuine retained File provider, local ordinary neutral profile only.
// Source and physical receipts are required before the common interface pass;
// startup, canonical returned errors and final dynamic bindings are independent.
import (
	"crypto/sha256"
	_ "embed"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
	"sort"
	"strings"
)

//go:embed runtime/go_inherited_file.rs
var typedIRInheritedFileRuntime []byte

//go:embed runtime/go_inherited_file_error.rs
var typedIRInheritedFileErrorRuntime []byte

type typedIRInheritedFileNativeMethod uint8

const (
	typedIRInheritedFileRead typedIRInheritedFileNativeMethod = iota + 1
	typedIRInheritedFileWrite
	typedIRInheritedFileErrnoError
	typedIRInheritedFilePathError
)

type typedIRInheritedFileProvider struct {
	self                                   *typedIRInheritedFileProvider
	q                                      *typedIRInterfacePlanner
	source                                 *typedIRInheritedFileSourceReceipt
	archive                                *typedIRArchivedFileFprintfEnvelope // exact archive-only source/effect envelope, nil old route
	flow                                   *typedIRInheritedFileLocalFlowProof
	formatted                              *typedIRRetainedFileFprintfProvider
	errors                                 *typedIRInheritedFileErrorSourceReceipt
	allowed                                map[*ast.Ident]bool
	errorKey                               typedIRMethodID
	errnoBox, pathBox                      *typedIRInterfaceBox
	fileID, pathID, pathPointerID, errnoID IRTypeID
	stock                                  *preparedTypedIRStock
	sourceOwner                            IRPackageID
	native                                 map[*types.Selection]typedIRInheritedFileNativeMethod
}

func typedIRInheritedFileNeutralProfile(p *IRProgram) bool {
	return typedIRInheritedFileLocalProfile(p, false)
}
func typedIRInheritedFileLocalProfile(p *IRProgram, formatted bool) bool {
	if !typedIRProcessExitOrdinary(p) || p.archiveSource != nil || p.ownedV7 != nil ||
		p.pureSDKDiagnostic != nil || p.exampleSourceProofMode || typedIRHasGoSource(p) ||
		len(p.Packages) != 2 || len(p.InitPackages) != 1 || p.InitPackages[0] != p.Packages[1].ID ||
		p.Compiler == nil || p.Compiler.typedIRReadableLocals || p.Compiler.typedIRReadableModules || p.Compiler.heapClasses != "" || p.StockProfile == nil || p.StockProfile.GoAMD64 != "v1" || p.StockProfile.GoExperiment != "" {
		return false
	}
	src := p.Packages[1].Source
	imports := 2
	if formatted {
		imports = 3
	}
	if src == nil || src.Type == nil || src.Type.Name() != "main" || len(src.Type.Imports()) != imports ||
		len(p.Packages[1].InitOrder) != 0 || len(p.Packages[1].InitFuncs) != 0 || p.Packages[1].InitFunction != 0 {
		return false
	}
	seen := map[string]bool{}
	for _, dep := range src.Type.Imports() {
		if dep == nil || !p.StockPaths[dep.Path()] || p.packageIDs[dep] != 0 ||
			dep.Path() != "os" && dep.Path() != "io" && (!formatted || dep.Path() != "fmt") || seen[dep.Path()] {
			return false
		}
		seen[dep.Path()] = true
	}
	return seen["os"] && seen["io"] && seen["fmt"] == formatted
}

// Complete an already existing checked package, not an invented nominal
// error identity. Reuse the loader's exact frozen selected export importer.
func typedIRInheritedFileCompleteErrorOwner(q *typedIRInterfacePlanner, path, name string) error {
	pkg, err := q.actualStockPackage(path)
	if err != nil {
		return err
	}
	if pkg == nil || pkg.Path() != path || pkg.Name() != name {
		return fmt.Errorf("missing actual inherited File %s export package", path)
	}
	if pkg.Complete() {
		return nil
	}
	p := q.program
	if p.Compiler == nil || p.Compiler.ext == nil || p.StockProfile == nil {
		return fmt.Errorf("missing selected inherited File %s export loader", path)
	}
	meta, ok := p.StockProfile.packages[path]
	if !ok || !meta.Standard || !meta.Goroot || meta.ImportPath != path || meta.Name != name || meta.ForTest != "" || meta.Export == "" {
		return fmt.Errorf("different selected inherited File %s export owner", path)
	}
	completed, err := p.Compiler.ext.Import(path)
	if err != nil || completed != pkg || !completed.Complete() {
		return fmt.Errorf("different completed inherited File %s export identity: %v", path, err)
	}
	return nil
}

// Invoke only after the old direct stream observer refuses. Returning nil
// retains that exact old refusal. The only attempted admission here is a
// complete independently verified local flow, never archived Gojo stock
// consumers or another ordinary profile.
func prepareTypedIRInheritedFileNeutral(q *typedIRInterfacePlanner) (*typedIRInheritedFileProvider, error) {
	if q == nil || q.program == nil || q.familyBindings == nil {
		return nil, nil
	}
	archived := q.program.archiveSource != nil
	formatted := archived
	if archived {
		// Cheap non-authorizing nomination. All source, graph, owner, stock
		// and startup receipts below remain independently mandatory. Ineligible
		// archives preserve the existing atomic ordinary stream refusal.
		p := q.program
		if !typedIRProcessExitOrdinary(p) || p.archiveSource.compatibility != nil || len(p.StockPaths) != 61 || len(p.Packages) < 3 || len(p.Packages) > 17 {
			return nil, nil
		}
	} else if !typedIRInheritedFileNeutralProfile(q.program) {
		if !typedIRInheritedFileLocalProfile(q.program, true) {
			return nil, nil
		}
		formatted = true
	}
	p, b := q.program, q.familyBindings
	g, err := typedIRInheritedCarrierGeometry(p, b)
	if err != nil {
		return nil, nil
	}
	var canonicalFmt *types.Package
	if formatted {
		// A selected fmt import alone does not nominate this new provider.
		// Preserve the original stream refusal for an actual carrier that
		// has no entered canonical Fprintf field consumer (e.g. only an
		// unrelated fmt.Println). Full source/physical/format/stock proof
		// below is still independently required on every nominated case.
		canonical, err := q.actualStockPackage("fmt")
		if err != nil || canonical == nil || !canonical.Complete() ||
			!typedIRProcessExitDirectImport(g.source, canonical) {
			return nil, nil
		}
		origin, _ := canonical.Scope().Lookup("Fprintf").(*types.Func)
		if origin == nil || origin.Pkg() != canonical || origin.Origin() != origin {
			return nil, nil
		}
		nominated := false
		for _, use := range g.uses {
			if use.target.Origin == origin {
				nominated = true
				break
			}
		}
		if !nominated {
			return nil, nil
		}
		canonicalFmt = canonical
	}
	o, err := authenticateTypedIRInheritedFileSource(p, b, g)
	if err != nil {
		if archived {
			return nil, nil
		}
		return nil, err
	}
	var archive *typedIRArchivedFileFprintfEnvelope
	if archived {
		archive, err = observeTypedIRArchivedFileFprintfEnvelope(o, canonicalFmt)
		if err != nil || archive == nil {
			return nil, nil
		}
	}
	var fmtSource *typedIRRetainedFileFprintfSource
	if formatted {
		fmtSource, err = observeTypedIRRetainedFileFprintfSourceWithArchive(q, o, archive)
		if err != nil {
			if archived {
				return nil, nil
			}
			return nil, err
		}
	}
	flow, err := observeTypedIRInheritedFileLocalFlowWithFprintf(o, fmtSource)
	if err != nil {
		if archived {
			return nil, nil
		}
		return nil, err
	}
	if !typedIRProcessExitDemand(p, o.os) || typedIRProcessArgsDemand(p, o.os) {
		if archived {
			return nil, nil
		}
		return nil, fmt.Errorf("retained File neutral requires independent os.Exit without Args")
	}
	for _, pkg := range []struct{ path, name string }{{"io/fs", "fs"}, {"syscall", "syscall"}} {
		if err = typedIRInheritedFileCompleteErrorOwner(q, pkg.path, pkg.name); err != nil {
			return nil, err
		}
	}
	errors, err := authenticateTypedIRInheritedFileErrorSource(q, o)
	if err != nil {
		return nil, err
	}
	owner := p.Packages[1].ID
	if archived {
		if archive.entry != g.caller.Package || archive.entrySource != g.source || fmtSource == nil || fmtSource.archive != archive {
			return nil, nil
		}
		owner = archive.entry
	}
	r := &typedIRInheritedFileProvider{q: q, source: o, archive: archive, flow: flow, errors: errors, allowed: map[*ast.Ident]bool{}, sourceOwner: owner}
	r.self = r
	if formatted {
		r.formatted, err = prepareTypedIRRetainedFileFprintf(r, fmtSource)
		if err != nil {
			return nil, err
		}
	}
	for _, role := range g.roles {
		if role.source == nil || role.source.Sel == nil || r.allowed[role.source.Sel] {
			return nil, fmt.Errorf("different actual inherited File source root identifier")
		}
		r.allowed[role.source.Sel] = true
	}
	if len(r.allowed) != 3 {
		return nil, fmt.Errorf("different actual inherited File source root count")
	}
	target := types.Universe.Lookup("error").Type()
	r.errorKey, err = q.nativeErrorMethod()
	if err != nil {
		return nil, err
	}
	r.errnoBox, err = q.Box(errors.errno, target)
	if err != nil {
		return nil, err
	}
	r.pathBox, err = q.Box(errors.pathPointer, target)
	if err != nil {
		return nil, err
	}
	// PathError.Error itself may call Err.Error, independent of a caller
	// directly naming Error. Bind that actual shared method key too.
	q.demanded[r.errorKey] = true
	r.fileID = p.TypeID(o.file.Type())
	r.pathID = p.TypeID(errors.pathName.Type())
	r.pathPointerID = p.TypeID(errors.pathPointer)
	r.errnoID = p.TypeID(errors.errno)
	if r.fileID == 0 || r.pathID == 0 || r.pathPointerID == 0 || r.errnoID == 0 {
		return nil, fmt.Errorf("missing canonical inherited File nominal TypeIDs")
	}
	return r, nil
}

// Rejoin the exact scope, not a package-path exemption. This is a
// source/owner receipt only and deliberately must NOT call the archived
// stock action projector: that invokes startupOwner and revalidate.
func (r *typedIRInheritedFileProvider) sourceScope() error {
	if r == nil || r.self != r || r.source == nil || r.source.program == nil || r.source.geometry == nil || r.source.geometry.caller == nil || r.source.geometry.source == nil {
		return fmt.Errorf("missing actual retained File source scope")
	}
	p, g := r.source.program, r.source.geometry
	if r.archive == nil {
		if p.archiveSource != nil || r.source.archive != nil || !typedIRInheritedFileLocalProfile(p, r.formatted != nil) || r.sourceOwner != p.Packages[1].ID ||
			r.formatted != nil && (r.formatted.source == nil || r.formatted.source.archive != nil) {
			return fmt.Errorf("different exact retained File local source scope")
		}
		return nil
	}
	a := r.archive
	if a.self != a || a.o != r.source || a.p != p || a.b != r.source.bindings || a.archive != p.archiveSource || p.archiveSource == nil ||
		a.entry != r.sourceOwner || a.entry != g.caller.Package || a.entrySource != g.source || p.SourcePackage(a.entry) != g.source ||
		r.formatted == nil || r.formatted.source == nil || r.formatted.source.archive != a || r.formatted.source.canonical != a.fmtPackage {
		return fmt.Errorf("different exact archived retained File source scope")
	}
	return a.revalidate()
}

// Commit the three actual inherited root uses only after the ordinary
// interface inventory's immutable-body validation and consumption.
// Discovery owns method/type identity, never stock startup use.
func (r *typedIRInheritedFileProvider) prepareUses(i *typedIRInterfaceInventory) error {
	if r == nil {
		return nil
	}
	if r.self != r || r.q == nil || r.q.inheritedFile != r || r.source == nil ||
		r.flow == nil || i == nil || !i.finished || i.q != r.q ||
		i.bindings != r.source.bindings || !r.q.inventoryPending ||
		r.q.stock != nil || r.stock != nil || r.q.processStreams != nil ||
		len(r.q.standardUses) != 0 {
		return fmt.Errorf("different inherited File final inventory use phase")
	}
	if err := r.sourceScope(); err != nil {
		return err
	}
	if err := r.source.revalidate(); err != nil {
		return err
	}
	if err := r.flow.revalidate(); err != nil {
		return err
	}
	g, p := r.source.geometry, r.source.program
	if g == nil || g.caller == nil || g.source == nil || g.source.Type == nil || p != r.q.program ||
		p.SourcePackage(g.caller.Package) != g.source || p.packageIDs[g.source.Type] != g.caller.Package ||
		g.caller.Package != r.sourceOwner || !typedIRProcessExitDirectImport(g.source, r.source.os) ||
		p.packageIDs[r.source.os] != 0 || !p.StockPaths["os"] || len(g.roles) != 3 || len(r.allowed) != 3 {
		return fmt.Errorf("different actual inherited File root use owner")
	}
	seen := map[IRSymbolID]bool{}
	roots := make([]IRSymbolID, 0, 3)
	for _, role := range g.roles {
		if role.source == nil || !r.allowed[role.source.Sel] || role.place == 0 ||
			int(role.place) >= len(g.caller.Places) {
			return fmt.Errorf("different actual inherited File root use site")
		}
		slot := g.caller.Places[role.place]
		if slot.Symbol == 0 || int(slot.Symbol) >= len(p.Symbols) || seen[slot.Symbol] ||
			p.Symbols[slot.Symbol].Object != role.variable || role.variable == nil ||
			role.variable.Pkg() != r.source.os {
			return fmt.Errorf("different actual inherited File root use symbol")
		}
		seen[slot.Symbol] = true
		roots = append(roots, slot.Symbol)
	}
	for _, symbol := range roots {
		if err := r.q.recordStandardUse(g.caller.Package, symbol); err != nil {
			return err
		}
	}
	return r.formatted.prepareFormats(i)
}

func (r *typedIRInheritedFileProvider) method(d *typedIRDynamicType, m typedIRMethodBinding, declaring types.Type) (typedIRInheritedFileNativeMethod, error) {
	if r == nil {
		return 0, nil
	}
	if r.self != r || r.q == nil || r.q.inheritedFile != r || r.source == nil || r.source.program != r.q.program || r.source.bindings != r.q.familyBindings || d == nil || d.Go == nil || m.Method == nil || m.Signature == nil {
		return 0, fmt.Errorf("different actual retained File method owner")
	}
	o, z := r.source, r.errors
	var expected *types.Selection
	var kind typedIRInheritedFileNativeMethod
	if types.Identical(d.Go, o.pointer) {
		switch {
		case m.Method == o.read.Obj():
			expected, kind = o.read, typedIRInheritedFileRead
		case m.Method == o.write.Obj():
			expected, kind = o.write, typedIRInheritedFileWrite
		}
	} else if types.Identical(d.Go, z.errno) {
		if m.Method.Name() == "Error" {
			expected, kind = z.errnoMethods[0], typedIRInheritedFileErrnoError
		}
	} else if types.Identical(d.Go, z.pathPointer) {
		if m.Method.Name() == "Error" {
			expected, kind = z.pathMethods[0], typedIRInheritedFilePathError
		}
	} else {
		return 0, nil
	}
	if expected == nil || kind == 0 || m.Method != expected.Obj() || m.Selection == nil ||
		m.Selection.Obj() != expected.Obj() || !types.Identical(m.Selection.Recv(), expected.Recv()) ||
		!types.Identical(declaring, expected.Recv()) || !types.Identical(m.Selection.Type(), expected.Type()) ||
		!reflect.DeepEqual(m.Index, expected.Index()) || !types.Identical(m.Signature, typedIRSignatureWithoutReceiver(expected.Type())) {
		return 0, fmt.Errorf("unowned demanded inherited File or returned error method %s", m.Method.FullName())
	}
	return kind, nil
}

func (r *typedIRInheritedFileProvider) sealStartup(s *preparedTypedIRStock) error {
	if r == nil {
		return nil
	}
	if s == nil || r.source == nil || r.source.program == nil {
		return fmt.Errorf("missing actual retained File startup transaction")
	}
	p := r.source.program
	if err := r.sourceScope(); err != nil {
		return err
	}
	if r.self != r || r.q != s.owner || s.program != p || s.bindings != r.source.bindings || r.stock != nil ||
		s.processExit == nil || s.processExit.os != r.source.os ||
		s.processExit.streams != nil || s.processExit.args != nil || s.processExit.foldedArgs != nil ||
		s.processExit.internalFlag != nil || !s.processExit.exit || s.iterStartup == nil ||
		!s.iterStartup.dueFor(r.sourceOwner) ||
		len(s.initializationActions()) != 1 || s.initializationActions()[0] != s.iterStartup ||
		!s.ioStartup.owns(p, r.source.io) {
		return fmt.Errorf("unowned actual retained File neutral startup transaction")
	}
	// No new side effects may be inferred from the existing Exit action.
	// This admits one separate os action after the independently owned
	// iter action, and only under the explicit runtime blocking preflight.
	src := p.SourcePackage(r.sourceOwner)
	if r.archive != nil && !reflect.DeepEqual(s.iterStartup.due, r.archive.iterDue) {
		return fmt.Errorf("different exact archived retained File iter due roster")
	}
	if src == nil ||
		!r.q.standardUses[src.Type][r.source.io] || !r.q.standardUses[src.Type][r.source.os] {
		return fmt.Errorf("different exact neutral File/Exit/io source edge")
	}
	if r.formatted == nil {
		if s.processExit.independent == nil || s.processExit.independent.iter != s.iterStartup || s.processExit.independent.owners[src.Type] != r.sourceOwner {
			return fmt.Errorf("different exact independent neutral File/Exit source startup")
		}
	} else if err := r.formatted.sealStartup(s); err != nil {
		return err
	}
	if err := r.source.revalidate(); err != nil {
		return err
	}
	if err := r.flow.revalidate(); err != nil {
		return err
	}
	r.stock = s
	return nil
}
func (r *typedIRInheritedFileProvider) revalidate() error {
	if r == nil || r.self != r || r.stock == nil || r.q == nil || r.source == nil || r.source.program == nil || r.errors == nil || r.q.inheritedFile != r ||
		!r.stock.matches(r.source.program, r.q) ||
		r.stock.processExit == nil || r.stock.iterStartup == nil ||
		!r.stock.iterStartup.dueFor(r.sourceOwner) ||
		r.errnoBox == nil || r.pathBox == nil || r.errnoBox.Dynamic == nil || r.pathBox.Dynamic == nil ||
		r.errnoBox.Dynamic.ID != r.errnoID || r.pathBox.Dynamic.ID != r.pathPointerID ||
		!r.q.boxed[r.errnoID] || !r.q.boxed[r.pathPointerID] || !r.q.demanded[r.errorKey] {
		return fmt.Errorf("different final retained File neutral transaction")
	}
	if err := r.sourceScope(); err != nil {
		return err
	}
	if r.archive != nil && !reflect.DeepEqual(r.stock.iterStartup.due, r.archive.iterDue) {
		return fmt.Errorf("different final archived retained File iter due roster")
	}
	if err := r.source.revalidate(); err != nil {
		return err
	}
	if err := r.flow.revalidate(); err != nil {
		return err
	}
	fresh, err := authenticateTypedIRInheritedFileErrorSource(r.q, r.source)
	if err != nil {
		return err
	}
	if fresh.fs != r.errors.fs || fresh.syscall != r.errors.syscall || fresh.pathName != r.errors.pathName ||
		fresh.pathAlias != r.errors.pathAlias || fresh.errnoName != r.errors.errnoName || fresh.eof != r.errors.eof ||
		fresh.unexpectedEOF != r.errors.unexpectedEOF || !reflect.DeepEqual(fresh.pathFields, r.errors.pathFields) {
		return fmt.Errorf("different actual inherited File returned error identity")
	}
	p := r.source.program
	if (r.archive == nil && r.sourceOwner != p.Packages[1].ID) || r.q.processStreams != nil || len(r.stock.initializationActions()) != 2 ||
		r.stock.initializationActions()[0] != r.stock.iterStartup || r.stock.initializationActions()[1] != r {
		return fmt.Errorf("different final retained File owner/action order")
	}
	if r.formatted == nil {
		if r.stock.processExit.independent == nil || r.stock.processExit.independent.iter != r.stock.iterStartup ||
			r.stock.processExit.independent.owners[p.SourcePackage(r.sourceOwner).Type] != r.sourceOwner {
			return fmt.Errorf("different final independent retained File owner")
		}
	} else if err := r.formatted.revalidate(r.stock); err != nil {
		return err
	}
	for _, entry := range []struct {
		id IRTypeID
		t  types.Type
	}{{r.fileID, r.source.file.Type()}, {r.pathID, r.errors.pathName.Type()}, {r.pathPointerID, r.errors.pathPointer}, {r.errnoID, r.errors.errno}} {
		if entry.id == 0 || int(entry.id) >= len(p.Types) || !types.Identical(p.Types[entry.id].Go, entry.t) {
			return fmt.Errorf("different final retained File nominal type layout")
		}
	}
	for _, box := range []*typedIRInterfaceBox{r.errnoBox, r.pathBox} {
		actual := false
		for _, d := range r.q.dynamic {
			if d == box.Dynamic {
				actual = true
			}
		}
		if !actual || box.Nil || box.ReuseDynamic || !types.Identical(box.Source, box.Dynamic.Go) || !types.Identical(box.Target, types.Universe.Lookup("error").Type()) ||
			len(box.Required) != 1 || box.Required[0] != r.errorKey {
			return fmt.Errorf("different actual retained File error boxing receipt")
		}
	}
	seen := map[*types.Selection]typedIRInheritedFileNativeMethod{}
	for _, d := range r.q.dynamic {
		if !r.q.boxed[d.ID] {
			continue
		}
		for _, m := range d.Methods {
			if !r.q.demanded[m.ID] {
				continue
			}
			method, err := r.method(d, m, m.Receiver)
			if err != nil {
				return err
			}
			if method != 0 {
				seen[m.Selection] = method
			}
		}
	}
	if len(seen) == 0 || !reflect.DeepEqual(seen, r.native) {
		return fmt.Errorf("different final inherited File actual demanded method receipt")
	}
	for _, role := range r.source.geometry.roles {
		if !r.allowed[role.source.Sel] {
			return fmt.Errorf("different actual source root receipt")
		}
	}
	if len(r.allowed) != 3 {
		return fmt.Errorf("different retained File root receipt count")
	}
	return nil
}
func (r *typedIRInheritedFileProvider) dueFor(id IRPackageID) bool {
	return r != nil && r.sourceOwner == id
}
func (r *typedIRInheritedFileProvider) startupOwner(p *IRProgram, q *typedIRInterfacePlanner) (*types.Package, error) {
	if r == nil || r.q != q || r.source.program != p {
		return nil, fmt.Errorf("different inherited File startup owner")
	}
	if err := r.revalidate(); err != nil {
		return nil, err
	}
	return r.source.os, nil
}
func (r *typedIRInheritedFileProvider) startupCode(e irRustEmitter) (string, error) {
	if r == nil || r.checkEmitter(&e) != nil {
		return "", fmt.Errorf("different retained File startup emission")
	}
	if err := r.revalidate(); err != nil {
		return "", err
	}
	return "    crate::go_inherited_file::initialize_blocking_numbered_file_roots();\n", nil
}
func (r *typedIRInheritedFileProvider) appendAssets(e irRustEmitter, root *strings.Builder, out map[string][]byte) error {
	if r == nil {
		return nil
	}
	if r.checkEmitter(&e) != nil {
		return fmt.Errorf("different retained File asset emission scope")
	}
	if err := r.revalidate(); err != nil {
		return err
	}
	for _, asset := range []struct {
		name string
		body []byte
		size int
		sha  string
	}{
		{"go_inherited_file", typedIRInheritedFileRuntime, 11132, "0778954847a01ba9766f4eb5fcf31d05b52552a821777a96c8884074d369a08a"},
		{"go_inherited_file_error", typedIRInheritedFileErrorRuntime, 9636, "2bfff228e1a60c6b0f72a62844244718365fb274a92ac058650611022c8c9a57"},
	} {
		path := "src/" + asset.name + ".rs"
		if _, exists := out[path]; exists || len(asset.body) != asset.size || fmt.Sprintf("%x", sha256.Sum256(asset.body)) != asset.sha {
			return fmt.Errorf("different retained File runtime asset")
		}
		fmt.Fprintf(root, "mod %s;\n", asset.name)
		out[path] = append([]byte(nil), asset.body...)
	}
	// This authenticates the prepared provider scope. It becomes a receipt
	// in a successful emitted crate only after the common body/initializer
	// emission and publication finish. It is not by itself physical emitter
	// row consumption or linked native/Rust parity evidence.
	// Direct source consumer calls, dynamic methods and physical root roles
	// are recorded alongside the selected seven SDK owner digests.
	type methodRow struct {
		Type      IRTypeID
		Key       typedIRMethodID
		Operation string
	}
	var methods []methodRow
	for _, d := range r.q.dynamic {
		for _, m := range d.Methods {
			if k := r.native[m.Selection]; k != 0 {
				names := map[typedIRInheritedFileNativeMethod]string{typedIRInheritedFileRead: "(*os.File).Read", typedIRInheritedFileWrite: "(*os.File).Write", typedIRInheritedFileErrnoError: "syscall.Errno.Error", typedIRInheritedFilePathError: "(*fs.PathError).Error"}
				methods = append(methods, methodRow{d.ID, m.ID, names[k]})
			}
		}
	}
	sort.Slice(methods, func(i, j int) bool {
		if methods[i].Type != methods[j].Type {
			return methods[i].Type < methods[j].Type
		}
		return methods[i].Key < methods[j].Key
	})
	type roleRow struct {
		Role        string
		Ordinal     int
		Block       IRBlockID
		Instruction int
		Place       IRPlaceID
	}
	var roles []roleRow
	for _, role := range r.source.geometry.roles {
		roles = append(roles, roleRow{role.variable.Name(), role.ordinal, role.load.block, role.load.index, role.place})
	}
	owners := map[string]string{}
	for _, x := range r.source.owners {
		owners[x.meta.ImportPath] = x.sourceDigest
	}
	schema := "go2rust-retained-inherited-file-neutral/v1"
	scope := "single local ordinary command, borrowed numbered valid blocking regular/directory or exact null/full descriptors; disallowed runtime effect exits 125 before source or at unowned effect; no universal os startup, poll, signal or archive consumer claim"
	startup := "actual independent iter action before os File roots before sole local source"
	if r.formatted != nil {
		startup = "actual mixed fmt-to-os Exit owner, iter action before os File roots before sole local source"
	}
	if r.archive != nil {
		schema = "go2rust-retained-inherited-file-archive-neutral/v1"
		scope = "prepared exact locked ordinary archive with selected pure scalar donors and entry-only File transport; borrowed numbered valid blocking regular/directory or exact null/full descriptors; unowned runtime effects exit 125; no universal os/poll/signal or donor stream consumer claim"
		startup = "actual canonical fmt-to-os Exit owner, prepared iter and os File actions at authenticated native archive ranks; final archive action trace independently required"
	}
	receipt := struct {
		Schema, Scope, Startup string
		File, PathError, Errno IRTypeID
		Methods                []methodRow
		Roles                  []roleRow
		SelectedStock          map[string]string
	}{
		schema,
		scope,
		startup,
		r.fileID, r.pathPointerID, r.errnoID, methods, roles, owners,
	}
	data, err := json.Marshal(receipt)
	if err != nil {
		return err
	}
	path := "go2rust-stock-inherited-file.json"
	if _, exists := out[path]; exists {
		return fmt.Errorf("duplicate actual retained File qualification receipt")
	}
	out[path] = append(data, '\n')
	return r.formatted.appendReceipt(e, out)
}
func (r *typedIRInheritedFileProvider) ownsFileRecord(p *IRProgram, id IRTypeID) bool {
	return r != nil && r.self == r && r.q != nil && r.q.inheritedFile == r && r.stock.matches(p, r.q) && r.source.program == p && r.fileID == id && id != 0 && int(id) < len(p.Types) && types.Identical(p.Types[id].Go, r.source.file.Type())
}

func (r *typedIRInheritedFileProvider) instruction(e irRustEmitter, i IRInstr) (string, bool, error) {
	if r == nil {
		return "", false, nil
	}
	if err := r.checkEmitter(&e); err != nil {
		return "", true, err
	}
	if code, handled, err := r.formatted.instruction(e, i); handled || err != nil {
		return code, handled, err
	}
	if e.fn == nil || i.Op != IRLoad {
		return "", false, nil
	}
	for _, role := range r.source.geometry.roles {
		if e.fn != r.source.geometry.caller || e.block != role.load.block || e.instructionIndex != role.load.index {
			continue
		}
		if !r.stock.matches(e.p, e.interfaces) || len(i.Results) != 1 || i.Results[0] != role.root || len(i.Places) != 1 || i.Places[0] != role.place {
			return "", true, fmt.Errorf("different actual inherited File load emission")
		}
		actual := e.fn.Blocks[e.block].Instrs[e.instructionIndex]
		if !reflect.DeepEqual(i, actual) {
			return "", true, fmt.Errorf("different actual inherited File load instruction")
		}
		name := ""
		switch role.role {
		case borrowedProcessStdin:
			name = "Stdin"
		case borrowedProcessStdout:
			name = "Stdout"
		case borrowedProcessStderr:
			name = "Stderr"
		}
		if name == "" {
			return "", true, fmt.Errorf("different actual numbered File role")
		}
		return fmt.Sprintf("%s = crate::go_inherited_file::root(crate::go_inherited_file::Role::%s).expect(\"actual inherited File startup\");", e.value(role.root), name), true, nil
	}
	return "", false, nil
}

func (r *typedIRInheritedFileProvider) checkEmitter(e *irRustEmitter) error {
	if r == nil {
		return nil
	}
	if r.self != r || r.q == nil || r.q.inheritedFile != r || r.source == nil || e == nil || e.p != r.source.program ||
		e.interfaces != r.q || e.sharedPointers != nil || !r.stock.matches(e.p, e.interfaces) {
		return fmt.Errorf("different actual installed retained File emitter owner")
	}
	return nil
}

func (r *typedIRInheritedFileProvider) methodCall(e *irRustEmitter, kind typedIRInheritedFileNativeMethod, receiver string, args []string) (string, error) {
	if r == nil || r.checkEmitter(e) != nil {
		return "", fmt.Errorf("different retained File native method owner")
	}
	switch kind {
	case typedIRInheritedFileErrnoError:
		if len(args) != 0 {
			return "", fmt.Errorf("different canonical Errno.Error ABI")
		}
		return "crate::go_inherited_file_error::errno_error(" + receiver + ")", nil
	case typedIRInheritedFilePathError:
		if len(args) != 0 {
			return "", fmt.Errorf("different canonical PathError.Error ABI")
		}
		access := "crate::go_inherited_file_error::PathErrorAccess { op: |v| &v." + e.memoryFieldName(0, "Op") + ", path: |v| &v." + e.memoryFieldName(1, "Path") + ", cause: |v| v." + e.memoryFieldName(2, "Err") + ".clone() }"
		return fmt.Sprintf("crate::go_inherited_file_error::path_error_text(%s,%s,%s)", receiver, access, irStdMethod(r.errorKey)), nil
	case typedIRInheritedFileRead, typedIRInheritedFileWrite:
		if len(args) != 1 {
			return "", fmt.Errorf("different canonical inherited File Read/Write ABI")
		}
		operation := "read_raw"
		if kind == typedIRInheritedFileWrite {
			operation = "write_raw"
		}
		errnoBox, err := e.interfaceBoxExpression(r.errnoBox, "raw_errno as u64")
		if err != nil {
			return "", err
		}
		rec, err := e.rustType(r.pathID)
		if err != nil {
			return "", err
		}
		pathBox, err := e.interfaceBoxExpression(r.pathBox, "path")
		if err != nil {
			return "", err
		}
		var out strings.Builder
		fmt.Fprintf(&out, "{ let (n,status)=crate::go_inherited_file::%s(%s,%s); let error=match status {", operation, receiver, args[0])
		out.WriteString("crate::go_inherited_file::RawStatus::Nil=>crate::go_interface::InterfaceValue::nil(),")
		fmt.Fprintf(&out, "crate::go_inherited_file::RawStatus::Eof=>crate::go_interface_std::io_error(crate::go_interface_std::IoError::Eof,%s),", irStdMethod(r.errorKey))
		fmt.Fprintf(&out, "crate::go_inherited_file::RawStatus::Path{operation,role,cause}=>{let cause=match cause{crate::go_inherited_file::PathCause::Errno(raw_errno)=>%s,crate::go_inherited_file::PathCause::UnexpectedEof=>crate::go_interface_std::io_error(crate::go_interface_std::IoError::UnexpectedEof,%s)};", errnoBox, irStdMethod(r.errorKey))
		fmt.Fprintf(&out, "let path=crate::go_memory::Ptr::new(%s{%s:operation.path_error_name().to_vec(),%s:role.path().to_vec(),%s:cause});%s},", rec, e.memoryFieldName(0, "Op"), e.memoryFieldName(1, "Path"), e.memoryFieldName(2, "Err"), pathBox)
		out.WriteString("_=>crate::go_inherited_file::unsupported_effect(),}; (n,error) }")
		return out.String(), nil
	}
	return "", fmt.Errorf("unowned inherited File native method")
}
