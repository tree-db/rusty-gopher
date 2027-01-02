package compiler

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
)

// Join, do not infer, the independent inherited stream and ordinary
// generated Usage callback nomination with the mixed source receipt.
func typedIRFlagLogPairedNomination(s *preparedTypedIRStock, g *flagCommandSourcePlan) (*typedIRMixedFlagLogNomination, error) {
	bad := func() (*typedIRMixedFlagLogNomination, error) {
		return nil, fmt.Errorf("different actual paired flag/log process roles")
	}
	if s == nil || s.owner == nil {
		return bad()
	}
	log := s.owner.ordinaryLog
	if log == nil || log.plan == nil || log.plan.mixed == nil {
		return nil, nil
	}
	r := log.plan.mixed
	if g == nil || g.usage == nil || r.program != s.program || r.bindings != s.bindings || g.p != r.program || g.b != r.bindings || g.source != r.source || g.entry != r.entry || g.canonical != r.flag || g.console != r.fmtPkg || g.os != r.osPkg ||
		log.q != s.owner || log.plan.source != r.source || log.plan.canonical != r.log || g.usage.target != r.exit.frame || g.usage.target != r.stream.frame || !r.matches(s.program, s.bindings) {
		return bad()
	}
	streams := s.owner.processStreams
	if streams == nil || streams.self != streams || streams.q != s.owner || streams.b != s.bindings || streams.os != r.osPkg || streams.fmt != r.fmtPkg || len(streams.sites) != 1 || len(streams.allowed) != 1 || !streams.allowed[r.streamIdentifier] || streams.revalidateGeometry() != nil {
		return bad()
	}
	site := streams.sites[0]
	if site.source.source != r.source || site.source.call != r.stream.source || site.source.stream == nil || site.source.stream.Sel != r.streamIdentifier || site.source.variable != r.streamVariable || site.fn != r.stream.frame || site.block != r.stream.block || site.callIndex != r.stream.index || !reflect.DeepEqual(site.call, r.stream.instruction) || site.format == nil {
		return bad()
	}
	return r, nil
}
func typedIRFlagLogPairedExit(s *preparedTypedIRStock, g *flagCommandSourcePlan) bool {
	r, e := typedIRFlagLogPairedNomination(s, g)
	return e == nil && r != nil
}
func (r *typedIRMixedFlagLogNomination) ownsExitSource(source *Package, id *ast.Ident) bool {
	if r == nil || source != r.source || id == nil || r.exit.source == nil {
		return false
	}
	sel, ok := ast.Unparen(r.exit.source.Fun).(*ast.SelectorExpr)
	return ok && sel.Sel == id && source.Info.Uses[id] == r.osPkg.Scope().Lookup("Exit")
}

// Exactly one conditional transaction: stage both distinct owners, then
// publish readiness together within the same stock owner, or unwind both.
func finalizeTypedIRFlagLogPair(s *preparedTypedIRStock) error {
	if s == nil || s.owner == nil || s.owner.stock != s || s.flagBool == nil || s.flagBool.generic == nil || s.flagBool.boundary == nil || s.owner.ordinaryLog == nil || s.owner.inheritedFile != nil || s.syncStartup != nil {
		return fmt.Errorf("missing actual mixed flag/log stock owner")
	}
	flag, log := s.flagBool, s.owner.ordinaryLog
	g := flag.generic
	r, e := typedIRFlagLogPairedNomination(s, g)
	if e != nil || r == nil {
		return fmt.Errorf("missing actual paired flag/log source receipt: %v", e)
	}
	if flag.ready || log.ready || log.stock != nil || s.processExit == nil || !s.processExit.exit || s.processExit.internalFlag != g || s.owner.standardUses[r.source.Type][r.flag] || s.owner.standardUses[r.source.Type][r.log] {
		return fmt.Errorf("different actual pre-final paired flag/log owner")
	}
	order, e := prepareTypedIRMixedFlagLogActionOrder(r)
	if e != nil {
		return e
	}
	log.actionOrder = order
	oldPrior := flag.boundary.priorIter
	oldDue := append([]IRPackageID(nil), flag.boundary.priorIterDue...)
	rollback := func() {
		flag.boundary.priorIter = oldPrior
		flag.boundary.priorIterDue = oldDue
		flag.ready = false
		log.ready = false
		log.stock = nil
		log.actionOrder = typedIRMixedFlagLogActionOrder{}
		delete(s.owner.standardUses[r.source.Type], r.flag)
		delete(s.owner.standardUses[r.source.Type], r.log)
	}
	if e = flag.prepareFinalizeGeneric(s); e != nil {
		rollback()
		return e
	}
	if e = log.prepareFinalize(s); e != nil {
		rollback()
		return e
	}
	flag.ready = true
	log.ready = true
	if e = flag.revalidateGeneric(); e != nil {
		rollback()
		return e
	}
	if e = log.revalidate(); e != nil {
		rollback()
		return e
	}
	return nil
}
func (r *typedIROrdinaryLog) validPairedOrder() bool {
	if r == nil || r.plan == nil || r.plan.mixed == nil || r.actionOrder.nomination != r.plan.mixed {
		return false
	}
	fresh, e := prepareTypedIRMixedFlagLogActionOrder(r.plan.mixed)
	return e == nil && fresh.nomination == r.actionOrder.nomination && fresh.fingerprint == r.actionOrder.fingerprint && fresh.custodyFingerprint == r.actionOrder.custodyFingerprint && reflect.DeepEqual(fresh.actions, r.actionOrder.actions)
}
func typedIRFlagLogPairedActions(s *preparedTypedIRStock) bool {
	if s == nil || s.owner == nil || s.flagBool == nil || s.owner.ordinaryLog == nil {
		return false
	}
	log := s.owner.ordinaryLog
	if !log.validPairedOrder() || !log.ready || !s.flagBool.ready || log.stock != s {
		return false
	}
	actions := s.initializationActions()
	if len(actions) != len(log.actionOrder.actions) {
		return false
	}
	for j, path := range log.actionOrder.actions {
		var expected typedIRStockStartupAction
		switch path {
		case "iter":
			expected = s.iterStartup
		case "flag":
			expected = s.flagBool
		case "log":
			expected = log
		default:
			return false
		}
		if actions[j] != expected {
			return false
		}
	}
	return true
}

// One independently selected pinned logger constructor contact. This
// is not an inherited stream grant or a waiver for any other SDK use.
type typedIRFlagLogSelectedStderrContact struct {
	owner      *typedIROrdinaryLog
	generic    *flagCommandSourcePlan
	streams    *typedIRProcessStreams
	variable   *types.Var
	start, end int
}

func prepareTypedIRFlagLogSelectedStderrContact(g *flagCommandSourcePlan, streams *typedIRProcessStreams) (*typedIRFlagLogSelectedStderrContact, error) {
	bad := func() (*typedIRFlagLogSelectedStderrContact, error) {
		return nil, fmt.Errorf("different actual paired selected logger stderr constructor contact")
	}
	if streams == nil {
		return nil, nil
	}
	q := streams.q
	if q == nil {
		return bad()
	}
	owner := q.ordinaryLog
	if owner == nil || owner.plan == nil || owner.plan.mixed == nil {
		return nil, nil
	}
	plan := owner.plan
	paired := plan.mixed
	if g == nil || g.usage == nil || g.p != q.program || g.b != q.familyBindings || streams.self != streams || streams.b != g.b || q.processStreams != streams || owner.q != q ||
		paired.source != g.source || paired.entry != g.entry || paired.osPkg != g.os || paired.exit.frame != g.usage.target || paired.stream.frame != g.usage.target ||
		!paired.matches(g.p, g.b) || plan.revalidateSource() != nil || streams.revalidateGeometry() != nil || len(streams.sites) != 1 {
		return bad()
	}
	site := streams.sites[0]
	if site.source.source != paired.source || site.source.call != paired.stream.source || site.source.variable != paired.streamVariable || site.source.stream == nil || site.source.stream.Sel != paired.streamIdentifier || !reflect.DeepEqual(site.call, paired.stream.instruction) || site.fn != paired.stream.frame || site.callIndex != paired.stream.index || site.block != paired.stream.block || site.format == nil {
		return bad()
	}
	selected := plan.selected
	if selected.log != paired.log || selected.imports["os"] != g.os || selected.checkedSource == nil || selected.checkedSource == selected.log || selected.checkedInfo == nil || selected.selectedFile == nil || selected.inventory == nil || selected.geometry.constructor == nil || selected.geometry.write == nil {
		return bad()
	}
	current, e := observeTypedIRLogSelectedOutputGeometry(selected.checkedSource, selected.checkedInfo, selected.selectedFile, selected.imports)
	if e != nil || current != selected.geometry {
		return bad()
	}
	info, file, checked := selected.checkedInfo, selected.selectedFile, selected.checkedSource
	std, ok := checked.Scope().Lookup("std").(*types.Var)
	stderr, ok2 := g.os.Scope().Lookup("Stderr").(*types.Var)
	if !ok || !ok2 || std.Pkg() != checked || stderr.Pkg() != g.os {
		return bad()
	}
	var sel *ast.SelectorExpr
	for _, init := range info.InitOrder {
		if init == nil || len(init.Lhs) != 1 || init.Lhs[0] != std {
			continue
		}
		if sel != nil {
			return bad()
		}
		call, ok := ast.Unparen(init.Rhs).(*ast.CallExpr)
		if !ok || len(call.Args) != 3 {
			return bad()
		}
		id, ok := ast.Unparen(call.Fun).(*ast.Ident)
		if !ok || info.Uses[id] != selected.geometry.constructor {
			return bad()
		}
		sel, ok = ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
		if !ok || info.Uses[sel.Sel] != stderr || info.Selections[sel] != nil || !typedIRProcessIdentical(info.TypeOf(sel), stderr.Type()) {
			return bad()
		}
	}
	if sel == nil {
		return bad()
	}
	qualifier, ok := ast.Unparen(sel.X).(*ast.Ident)
	if !ok {
		return bad()
	}
	pn, ok := info.Uses[qualifier].(*types.PkgName)
	if !ok || pn.Imported() != g.os || pn.Pkg() != checked {
		return bad()
	}
	imports := 0
	for _, im := range file.Imports {
		if info.PkgNameOf(im) == pn {
			imports++
		}
	}
	if imports != 1 {
		return bad()
	}
	seen := 0
	for id, obj := range info.Uses {
		if obj == stderr {
			if id != sel.Sel {
				return bad()
			}
			seen++
		}
	}
	membership := 0
	ast.Inspect(file, func(n ast.Node) bool {
		if n == sel {
			membership++
		}
		return true
	})
	if seen != 1 || membership != 1 || sel.Pos() < file.Pos() || sel.End() > file.End() {
		return bad()
	}
	return &typedIRFlagLogSelectedStderrContact{owner: owner, generic: g, streams: streams, variable: stderr, start: int(sel.Pos() - file.Pos()), end: int(sel.End() - file.Pos())}, nil
}

func(c *typedIRFlagLogSelectedStderrContact)same(other *typedIRFlagLogSelectedStderrContact)bool{
 if c==nil||other==nil{return c==other};return *c==*other
}
