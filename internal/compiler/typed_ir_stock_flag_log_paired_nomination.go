package compiler

// Pure ordinary mixed owner nomination. This receipt creates no standardUses,
// provider state, runtime asset, emission, or startup action.
import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/types"
	"reflect"
	"sort"
	"strings"
)

type typedIRMixedFlagLogSite struct {
	frame       *IRFunction
	block       IRBlockID
	index       int
	source      *ast.CallExpr
	instruction IRInstr
}
type typedIRMixedFlagLogOperand struct {
	source          *ast.Ident
	variable        *types.Var
	symbol          IRSymbolID
	load, box, pack IRInstr
}
type typedIRMixedFlagLogNomination struct {
	self                     *typedIRMixedFlagLogNomination
	program                  *IRProgram
	bindings                 *typedIRInstanceBindings
	source                   *Package
	entry                    *IRFunction
	flag, fmtPkg, log, osPkg *types.Package
	order, prior             []IRPackageID
	stock                    []string
	exit, stream             typedIRMixedFlagLogSite
	streamVariable           *types.Var
	streamIdentifier         *ast.Ident
	logSites                 []typedIRMixedFlagLogSite
	dynamic                  []typedIRMixedFlagLogOperand
}

func typedIRMixedFlagLogNames(m map[string]bool) []string {
	a := make([]string, 0, len(m))
	for k, v := range m {
		if v {
			a = append(a, k)
		}
	}
	sort.Strings(a)
	return a
}
func typedIRMixedFlagLogDiff(a, b map[string]bool) []string {
	m := map[string]bool{}
	for k, v := range a {
		if v && !b[k] {
			m[k] = true
		}
	}
	return typedIRMixedFlagLogNames(m)
}
func typedIRMixedFlagLogDirect(p *IRProgram, b *typedIRInstanceBindings, source *Package, file *ast.File, call *ast.CallExpr, target *types.Func) (typedIRMixedFlagLogSite, error) {
	bad := func() (typedIRMixedFlagLogSite, error) {
		return typedIRMixedFlagLogSite{}, fmt.Errorf("different exact mixed ordinary checked direct call")
	}
	if call == nil || target == nil || call.Ellipsis.IsValid() {
		return bad()
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok || source.Info.Uses[sel.Sel] != target || source.Info.Selections[sel] != nil {
		return bad()
	}
	qid, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return bad()
	}
	qualifier, ok := source.Info.Uses[qid].(*types.PkgName)
	if !ok || qualifier.Pkg() != source.Type || qualifier.Imported() != target.Pkg() {
		return bad()
	}
	lexical, ok := typedIRStockOriginalLexicalAt(source.Info, file, qid)
	if !ok || lexical.object != qualifier {
		return bad()
	}
	imports := 0
	for _, im := range file.Imports {
		if source.Info.PkgNameOf(im) == qualifier {
			imports++
		}
	}
	if imports != 1 {
		return bad()
	}
	var site typedIRMixedFlagLogSite
	for _, f := range p.Functions {
		if f == nil {
			return bad()
		}
		if f.Package != p.packageIDs[source.Type] {
			continue
		}
		for _, block := range f.Blocks[1:] {
			for j, i := range block.Instrs {
				if i.Span != p.SpanNode(call) || i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) || p.Symbols[i.Symbol].Object != target {
					continue
				}
				if site.frame != nil || i.Op != IRCall || i.Callee != 0 || checkTypedIRStockExternalInstance(p, b, i) != nil ||
					!reflect.DeepEqual(i, IRInstr{Op: IRCall, Type: i.Type, Span: i.Span, Symbol: i.Symbol, Instance: i.Instance, Inputs: i.Inputs, Results: i.Results}) {
					return bad()
				}
				checked, _ := typedIRMethodSiteSourceOwner(b, f, call)
				ref, ok := b.Graph.Resolve(f.Instance, call.Fun)
				if checked != source || !ok || ref.Kind != typedIRDirectFunction || ref.Origin != target || ref.Instance != i.Instance {
					return bad()
				}
				site = typedIRMixedFlagLogSite{f, block.ID, j, call, typedIRRecoverCopiedInstruction(i)}
			}
		}
	}
	if site.frame == nil {
		return bad()
	}
	return site, nil
}
func typedIRMixedFlagLogDynamic(p *IRProgram, b *typedIRInstanceBindings, source *Package, file *ast.File, site typedIRMixedFlagLogSite) ([]typedIRMixedFlagLogOperand, error) {
	bad := func() ([]typedIRMixedFlagLogOperand, error) {
		return nil, fmt.Errorf("different exact mixed logger scalar lexical operand or variadic pack")
	}
	f, i, call := site.frame, site.instruction, site.source
	if f == nil || call == nil || len(call.Args) < 2 || len(i.Inputs) != 2 || len(i.Results) != 0 {
		return bad()
	}
	format := ast.Unparen(call.Args[0])
	tv, ok := source.Info.Types[format]
	if !ok || tv.Value == nil || tv.Value.Kind() != constant.String || !typedIRFlagBoolConstant(p, f, site.block, site.index, i.Inputs[0], format, tv.Type, tv.Value, types.Typ[types.String], i.Span) {
		return bad()
	}
	defs := map[IRValueID]typedIRProcessStreamDef{}
	uses := map[IRValueID]int{}
	add := func(id IRValueID) {
		if id != 0 {
			uses[id]++
		}
	}
	for _, bl := range f.Blocks[1:] {
		for j, op := range bl.Instrs {
			for _, id := range op.Results {
				if id == 0 || defs[id].block != 0 {
					return bad()
				}
				defs[id] = typedIRProcessStreamDef{bl.ID, j, op}
			}
			for _, id := range op.Inputs {
				add(id)
			}
			add(op.Callee)
			for _, c := range op.SelectCases {
				add(c.Channel)
				add(c.Send)
			}
		}
		for _, id := range bl.Term.Inputs {
			add(id)
		}
	}
	for _, place := range f.Places[1:] {
		add(place.Base)
		add(place.Index)
	}
	anyType := types.Universe.Lookup("any").Type()
	pid := i.Inputs[1]
	pack := defs[pid]
	if pack.block != site.block || pack.index >= site.index || uses[pid] != 1 || pack.op.Op != IRComposite || len(pack.op.Results) != 1 || pack.op.Results[0] != pid ||
		!typedIRFlagBoolValueType(p, f, pid, types.NewSlice(anyType)) || len(pack.op.Inputs) != len(call.Args)-1 || pack.op.Index != len(pack.op.Inputs) || len(pack.op.CompositeKeys) != len(pack.op.Inputs) {
		return bad()
	}
	out := []typedIRMixedFlagLogOperand{}
	for j, id := range pack.op.Inputs {
		if len(pack.op.CompositeKeys[j]) != 1 || pack.op.CompositeKeys[j][0] != j {
			return bad()
		}
		box := defs[id]
		expr := ast.Unparen(call.Args[j+1])
		tv, ok := source.Info.Types[expr]
		if box.block != site.block || box.index >= pack.index || uses[id] != 1 || box.op.Op != IRBox || len(box.op.Inputs) != 1 || len(box.op.Results) != 1 || box.op.Results[0] != id || !typedIRFlagBoolValueType(p, f, id, anyType) || !ok || !typedIRProcessTypePresent(tv.Type) {
			return bad()
		}
		want := types.Default(tv.Type)
		if tv.Value != nil {
			basic, ok := want.(*types.Basic)
			if !ok || basic.Info()&(types.IsInteger|types.IsFloat|types.IsBoolean|types.IsString) == 0 || !typedIRFlagBoolConstant(p, f, site.block, box.index, box.op.Inputs[0], expr, tv.Type, tv.Value, want, i.Span) {
				return bad()
			}
			continue
		}
		// Deliberately only an actual lexically resolved ordinary local string load.
		ident, ok := expr.(*ast.Ident)
		if !ok || !types.Identical(want, types.Typ[types.String]) {
			return bad()
		}
		obj, ok := source.Info.Uses[ident].(*types.Var)
		lexical, lexok := typedIRStockOriginalLexicalAt(source.Info, file, ident)
		if !ok || !lexok || lexical.object != obj || obj.Pkg() != source.Type || !types.Identical(obj.Type(), want) {
			return bad()
		}
		sid := b.locals[f.Instance][obj]
		vid := box.op.Inputs[0]
		load := defs[vid]
		if sid == 0 || int(sid) >= len(p.Symbols) || load.block != site.block || load.index >= box.index || uses[vid] != 1 || load.op.Op != IRLoad || len(load.op.Places) != 1 || len(load.op.Results) != 1 || load.op.Results[0] != vid || !typedIRFlagBoolValueType(p, f, vid, want) || load.op.Span != p.SpanNode(ident) ||
			!reflect.DeepEqual(load.op, IRInstr{Op: IRLoad, Places: load.op.Places, Results: load.op.Results, Type: load.op.Type, Span: load.op.Span}) {
			return bad()
		}
		placeID := load.op.Places[0]
		if placeID == 0 || int(placeID) >= len(f.Places) {
			return bad()
		}
		place := f.Places[placeID]
		sym := p.Symbols[sid]
		if place.ID != placeID || place.Kind != IRPlaceSymbol || place.Symbol != sid || place.Parent != 0 || place.Base != 0 || place.Index != 0 || len(place.Field) != 0 || place.Span != p.SpanNode(ident) || !typedIRProcessIdentical(typedIRMethodSiteType(p, place.Type), want) || sym.Object != obj || sym.Kind != IRSymbolVar || sym.External || sym.Global || sym.Type != place.Type {
			return bad()
		}
		out = append(out, typedIRMixedFlagLogOperand{ident, obj, sid, typedIRRecoverCopiedInstruction(load.op), typedIRRecoverCopiedInstruction(box.op), typedIRRecoverCopiedInstruction(pack.op)})
	}
	return out, nil
}

// The initial paired role requires the ordinary entry source to own exactly
// the four canonical stock roots. Other generated packages may be reached
// only as earlier dependency-ordered packages with no observed initializer.
func prepareTypedIRMixedFlagLogNomination(p *IRProgram, b *typedIRInstanceBindings) (*typedIRMixedFlagLogNomination, error) {
	bad := func(s string) (*typedIRMixedFlagLogNomination, error) {
		return nil, fmt.Errorf("unproved exact ordinary flag/log paired nomination: %s", s)
	}
	if !typedIRProcessExitOrdinary(p) || b == nil || b.Program != p || b.Graph == nil || p.StockProfile == nil {
		return bad("actual ordinary source transaction")
	}
	entry := p.Function(p.Entry)
	if entry == nil || entry.Decl == nil || entry.Body != entry.Decl.Body || entry.InitOwner || entry.Receiver != 0 || entry.Closure != 0 || !flagCommandEntryOnce(entry) {
		return bad("actual ordinary source entry")
	}
	if err := flagCommandRejectRepeatedEntry(p, b, entry); err != nil {
		return bad("actual unique ordinary entry")
	}
	source := p.SourcePackage(entry.Package)
	if source == nil || source.Info == nil || source.Type == nil || !source.Type.Complete() || p.packageIDs[source.Type] != entry.Package || len(p.InitPackages) != len(p.Packages)-1 {
		return bad("complete actual source order")
	}
	r := &typedIRMixedFlagLogNomination{program: p, bindings: b, entry: entry, source: source, order: append([]IRPackageID(nil), p.InitPackages...)}
	r.self = r
	canonical := map[string]*types.Package{}
	for _, path := range []string{"flag", "fmt", "log", "os"} {
		pkg, e := typedIRFlagBoundaryCanonicalStock(p, path)
		if e != nil {
			return bad("actual canonical selected " + path)
		}
		canonical[path] = pkg
	}
	r.flag, r.fmtPkg, r.log, r.osPkg = canonical["flag"], canonical["fmt"], canonical["log"], canonical["os"]
	rank := map[IRPackageID]int{}
	for j, id := range p.InitPackages {
		if id == 0 || int(id) >= len(p.Packages) || p.Packages[id].ID != id {
			return bad("actual package identity")
		}
		if _, ok := rank[id]; ok {
			return bad("duplicate source order")
		}
		rank[id] = j
	}
	if j, ok := rank[entry.Package]; !ok || j != len(p.InitPackages)-1 {
		return bad("last actual entry source owner")
	}
	seen := map[string]bool{}
	for _, id := range p.InitPackages {
		row := p.Packages[id]
		src := p.SourcePackage(id)
		if src == nil || row.Source != src || src.Type == nil || src.Info == nil || !src.Type.Complete() || p.packageIDs[src.Type] != id {
			return bad("actual checked local package")
		}
		if id != entry.Package {
			if len(row.InitOrder) != 0 || len(row.InitFuncs) != 0 || row.InitFunction != 0 || len(src.Info.InitOrder) != 0 {
				return bad("earlier local observable initializer")
			}
			for _, file := range src.Files {
				if file == nil {
					return bad("actual earlier source file")
				}
				for _, d := range file.Decls {
					if fn, ok := d.(*ast.FuncDecl); ok && fn.Recv == nil && fn.Name.Name == "init" {
						return bad("earlier explicit initializer")
					}
				}
			}
			r.prior = append(r.prior, id)
		}
		names := []string{}
		for _, dep := range src.Type.Imports() {
			if dep == nil {
				return bad("actual checked source import")
			}
			names = append(names, dep.Path())
			if local := p.packageIDs[dep]; local != 0 {
				j, ok := rank[local]
				if !ok || j >= rank[id] {
					return bad("actual local dependency order")
				}
				continue
			}
			if id != entry.Package || canonical[dep.Path()] != dep || seen[dep.Path()] {
				return bad("additional selected stock edge")
			}
			seen[dep.Path()] = true
		}
		if !typedIRStockInventorySameSet(src.Imports, names) {
			return bad("actual original import metadata")
		}
		for a, c := range src.ImportMap {
			if a != c {
				return bad("remapped original import")
			}
		}
	}
	if len(seen) != len(canonical) {
		return bad("incomplete paired direct stock roots")
	}
	base, e := typedIRFlagBoundaryStockClosure(p, []string{"fmt"})
	if e != nil || strings.Join(typedIRMixedFlagLogNames(base), " ") != typedIRRetainedFileFprintfFullClosure {
		return bad("actual selected formatter baseline")
	}
	flag, e := typedIRFlagBoundaryStockClosure(p, []string{"flag"})
	if e != nil || !reflect.DeepEqual(typedIRMixedFlagLogDiff(flag, base), []string{"encoding", "flag", "strings"}) {
		return bad("actual selected flag delta")
	}
	log, e := typedIRFlagBoundaryStockClosure(p, []string{"log"})
	if e != nil || !reflect.DeepEqual(typedIRMixedFlagLogDiff(log, base), []string{"log", "log/internal"}) {
		return bad("actual selected logger delta")
	}
	os, e := typedIRFlagBoundaryStockClosure(p, []string{"os"})
	if e != nil || len(typedIRMixedFlagLogDiff(os, base)) != 0 || len(typedIRMixedFlagLogDiff(base, log)) != 0 || len(typedIRMixedFlagLogDiff(base, flag)) != 0 {
		return bad("actual shared baseline and selected process dependency")
	}
	union, e := typedIRFlagBoundaryStockClosure(p, []string{"flag", "fmt", "log", "os"})
	if e != nil || len(union) != len(base)+5 || len(union) != len(p.StockProfile.packages) {
		return bad("actual complete selected union")
	}
	for path, selected := range p.StockPaths {
		if selected && !union[path] {
			return bad("additional selected stock path")
		}
	}
	for path := range union {
		m, ok := p.StockProfile.packages[path]
		if !ok || !p.StockPaths[path] || !m.Standard || !m.Goroot || m.ImportPath != path {
			return bad("actual selected union metadata")
		}
	}
	r.stock = typedIRMixedFlagLogNames(union)

	original := source.typedIRProcessOriginal
	if original == nil || original.validate(source) != nil || typedIRProcessArgsDemand(p, r.osPkg) || !typedIRProcessExitDemand(p, r.osPkg) {
		return bad("actual original direct exit and zero direct Args")
	}
	exit, _ := r.osPkg.Scope().Lookup("Exit").(*types.Func)
	fprintf, _ := r.fmtPkg.Scope().Lookup("Fprintf").(*types.Func)
	stderr, _ := r.osPkg.Scope().Lookup("Stderr").(*types.Var)
	if exit == nil || fprintf == nil || stderr == nil {
		return bad("canonical process objects")
	}
	allowedOS := map[*ast.Ident]bool{}
	allowedLog := map[*ast.Ident]bool{}
	for _, file := range source.Files {
		if file == nil {
			return bad("actual source file")
		}
		parents := parentNodes(file)
		var failure error
		ast.Inspect(file, func(n ast.Node) bool {
			if failure != nil {
				return false
			}
			call, ok := n.(*ast.CallExpr)
			if !ok {
				return true
			}
			sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
			if !ok {
				return true
			}
			target, _ := source.Info.Uses[sel.Sel].(*types.Func)
			if target == nil {
				return true
			}
			fail := func(msg string) bool { failure = fmt.Errorf("%s", msg); return false }
			switch {
			case target == exit:
				if r.exit.frame != nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
					return fail("unique direct checked Exit")
				}
				occ := original.occurrences[sel.Sel]
				arg, ok := original.exitArguments[call]
				if !ok || arg.call != call || arg.raw != call.Args[0] || occ.file != file || occ.outer != call || !original.owns(file, sel.Sel, exit, sel, occ.qualifierObject) {
					return fail("actual original Exit receipt")
				}
				site, e := typedIRMixedFlagLogDirect(p, b, source, file, call, exit)
				if e != nil || len(site.instruction.Inputs) != 1 || len(site.instruction.Results) != 0 {
					return fail("actual direct physical Exit")
				}
				expr := ast.Unparen(call.Args[0])
				tv := source.Info.Types[expr]
				if tv.Value == nil || tv.Value.Kind() != constant.Int || !typedIRFlagBoolConstant(p, site.frame, site.block, site.index, site.instruction.Inputs[0], expr, tv.Type, tv.Value, types.Typ[types.Int], site.instruction.Span) {
					return fail("actual exact constant Exit operand")
				}
				allowedOS[sel.Sel] = true
				r.exit = site
			case target == fprintf:
				if r.stream.frame != nil || len(call.Args) < 2 || call.Ellipsis.IsValid() {
					return fail("unique source stderr formatting role")
				}
				stream, ok := ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
				if !ok || source.Info.Uses[stream.Sel] != stderr {
					return fail("actual inherited stderr source")
				}
				stmt, ok := parents[call].(*ast.ExprStmt)
				if !ok || stmt.X != call {
					return fail("actual discarded stream count/error")
				}
				focc := original.occurrences[sel.Sel]
				socc := original.occurrences[stream.Sel]
				if !original.owns(file, sel.Sel, fprintf, sel, focc.qualifierObject) || !original.owns(file, stream.Sel, stderr, stream, socc.qualifierObject) {
					return fail("actual original stream receipt")
				}
				site, e := typedIRMixedFlagLogDirect(p, b, source, file, call, fprintf)
				if e != nil || len(site.instruction.Inputs) != 3 || len(site.instruction.Results) != 0 {
					return fail("actual direct physical stream call")
				}
				allowedOS[stream.Sel] = true
				r.stream = site
				r.streamVariable = stderr
				r.streamIdentifier = stream.Sel
			case target.Pkg() == r.log:
				if target != r.log.Scope().Lookup(target.Name()) {
					return fail("actual canonical logger callable")
				}
				switch target.Name() {
				case "SetFlags", "SetPrefix", "Printf", "Fatalf":
				default:
					return fail("additional logger source operation")
				}
				site, e := typedIRMixedFlagLogDirect(p, b, source, file, call, target)
				if e != nil || site.frame != entry {
					return fail("actual ordinary entry logger site")
				}
				if target.Name() == "Printf" || target.Name() == "Fatalf" {
					args, e := typedIRMixedFlagLogDynamic(p, b, source, file, site)
					if e != nil {
						return fail(e.Error())
					}
					r.dynamic = append(r.dynamic, args...)
				}
				allowedLog[sel.Sel] = true
				r.logSites = append(r.logSites, site)
			}
			return true
		})
		if failure != nil {
			return bad(failure.Error())
		}
	}
	if r.exit.frame == nil || r.stream.frame == nil || r.exit.frame != r.stream.frame || len(r.logSites) == 0 || len(r.dynamic) == 0 {
		return bad("actual paired direct process and dynamic logger roles")
	}
	for _, pkg := range p.Packages[1:] {
		for id, obj := range pkg.Source.Info.Uses {
			if obj == nil {
				continue
			}
			if obj.Pkg() == r.osPkg && (pkg.Source != source || !allowedOS[id]) {
				return bad("additional os source contact")
			}
			if obj.Pkg() == r.log && (pkg.Source != source || !allowedLog[id]) {
				return bad("additional logger source contact")
			}
		}
	}
	// Every direct matching physical call is explicitly joined to one actual
	// source site; no retained external callable or second fabricated operation.
	sites := append([]typedIRMixedFlagLogSite{r.exit, r.stream}, r.logSites...)
	found := map[int]bool{}
	for _, f := range p.Functions {
		for _, bl := range f.Blocks[1:] {
			for j, i := range bl.Instrs {
				if i.Symbol == 0 || int(i.Symbol) >= len(p.Symbols) {
					continue
				}
				obj := p.Symbols[i.Symbol].Object
				if obj == nil || obj != exit && obj != fprintf && obj.Pkg() != r.log {
					continue
				}
				count := 0
				for k, s := range sites {
					if !found[k] && s.frame == f && s.block == bl.ID && s.index == j && reflect.DeepEqual(s.instruction, i) {
						found[k] = true
						count++
					}
				}
				if count != 1 {
					return bad("different complete mixed physical callable roster")
				}
			}
		}
	}
	if len(found) != len(sites) {
		return bad("missing actual joined mixed call")
	}
	return r, nil
}

func (r *typedIRMixedFlagLogNomination) matches(p *IRProgram, b *typedIRInstanceBindings) bool {
	if r == nil || r.self != r || r.program != p || r.bindings != b {
		return false
	}
	now, e := prepareTypedIRMixedFlagLogNomination(p, b)
	if e != nil || now == nil {
		return false
	}
	a, c := *r, *now
	a.self = nil
	c.self = nil
	return reflect.DeepEqual(a, c)
}
