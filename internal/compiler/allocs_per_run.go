package compiler

import (
	_ "embed"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
)

const allocsPerRunSourceSHA = "4fa935b51bd22e94d35d285234c4fb42329708348901915565990e64e8864a72"

//go:embed runtime/go_allocs_per_run.rs
var allocsPerRunRuntime []byte

type allocationTestCall struct {
	callback *ast.FuncLit
	bytes    string
	sites    map[*ast.CallExpr]*types.Func
	captures map[*types.Var]ast.Node
	stores   map[*ast.AssignStmt]*types.Var
	refusal  string
}

type allocationTests struct {
	calls  map[*ast.CallExpr]*allocationTestCall
	serial bool
	sink   *allocationSinkPlan
	worker *allocationWorkerPlan
}

func (c *Compiler) planAllocationTests(packages []*Package, listed map[string]GoPackage) {
	plan := &allocationTests{calls: make(map[*ast.CallExpr]*allocationTestCall)}
	var sinkUses []allocationSinkUse
	var pinned, inspected bool
	var workerPinned, workerInspected bool
	var worker *allocationWorkerPlan
	for _, p := range packages {
		if p == nil {
			continue
		}
		for _, f := range p.Files {
			if file := c.fs.File(f.Pos()); file == nil || !strings.HasSuffix(file.Name(), "_test.go") {
				continue
			}
			spec, binding := runtimeWorkerImport(f, p)
			if binding != nil && !workerInspected {
				workerPinned = pinnedAllocationWorkerSDK(c, listed["runtime"])
				workerInspected = true
			}
			for _, r := range c.testFileRoots(p, f) {
				if r.Kind != "unit" || r.decl.Body == nil {
					continue
				}
				ast.Inspect(r.decl.Body, func(node ast.Node) bool {
					if _, nested := node.(*ast.FuncLit); nested {
						return false
					}
					call, ok := node.(*ast.CallExpr)
					if !ok || !checkedAllocsPerRun(p, call) {
						return true
					}
					if !inspected {
						harness := listed["testing"]
						pinned = c.heapProfileName == heapMode && harness.Standard && harness.Goroot &&
							harness.Dir == filepath.Join(c.heapGoRoot, "src", "testing") &&
							pinnedNativeStockMathFiles(harness.Dir, map[string]nativeStockMathSourcePin{
								"allocs.go": {1521, allocsPerRunSourceSHA},
							})
						inspected = true
					}
					found := c.planAllocationTestCall(p, r.decl, call, pinned, binding != nil && workerPinned)
					plan.calls[call] = found
					plan.serial = plan.serial || found.refusal == ""
					if len(found.stores) != 0 {
						sinkUses = append(sinkUses, allocationSinkUse{p, r.decl, found})
					}
					return true
				})
			}
			if binding != nil && workerPinned {
				if worker == nil {
					worker = &allocationWorkerPlan{
						imports:   make(map[*ast.ImportSpec]bool),
						queries:   make(map[*ast.CallExpr]bool),
						observers: make(map[*ast.FuncDecl]*allocationWorkerObserver),
					}
				}
				worker.planFile(c, p, f, spec, binding, plan.calls)
			}
		}
	}
	if worker != nil && len(worker.imports) != 0 {
		worker.checkSerialGraph(c, packages)
		plan.worker = worker
		plan.serial = true
	}
	if len(plan.calls) != 0 || plan.worker != nil {
		plan.sink = c.planAllocationSink(sinkUses)
		c.allocationTests = plan
	}
}

func checkedAllocsPerRun(p *Package, call *ast.CallExpr) bool {
	fn := allocationFunction(p, call.Fun)
	if fn == nil || fn.Name() != "AllocsPerRun" || fn.Pkg() == nil || fn.Pkg().Path() != "testing" {
		return false
	}
	for _, imported := range p.Type.Imports() {
		if imported == fn.Pkg() && imported.Scope().Lookup(fn.Name()) == fn {
			return true
		}
	}
	return false
}

func allocationFunction(p *Package, expr ast.Expr) *types.Func {
	var name *ast.Ident
	switch x := ast.Unparen(expr).(type) {
	case *ast.Ident:
		name = x
	case *ast.SelectorExpr:
		if p.Info.Selections[x] != nil {
			return nil
		}
		name = x.Sel
	default:
		return nil
	}
	fn, _ := p.Info.Uses[name].(*types.Func)
	return fn
}

func (c *Compiler) planAllocationTestCall(p *Package, root *ast.FuncDecl, call *ast.CallExpr, pinned, worker bool) *allocationTestCall {
	refuse := func(reason string) *allocationTestCall { return &allocationTestCall{refusal: reason} }
	if !pinned || c.pkgs["testing"] != nil {
		return refuse("testing.AllocsPerRun requires the pinned ordinary go1.26.3 heap test profile")
	}
	if len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return refuse("testing.AllocsPerRun requires an int and one direct func() literal")
	}
	callback, ok := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	if !ok {
		return refuse("testing.AllocsPerRun requires one direct nonescaping func() literal")
	}
	sig, ok := p.Info.TypeOf(callback).(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 0 {
		return refuse("testing.AllocsPerRun requires one direct nonescaping func() literal")
	}
	if data, ok := c.borrowedAllocationRuneCount(p, callback); ok {
		return &allocationTestCall{callback: callback, bytes: data}
	}
	plan := &allocationTestCall{
		callback: callback, sites: make(map[*ast.CallExpr]*types.Func),
		captures: make(map[*types.Var]ast.Node),
	}
	if c.checkedRangeAllocationCallback(p, root, call, plan) {
		return plan
	}
	proof := allocationCallbackProof{pkg: p, plan: plan}
	if worker {
		proof.worker = c
	}
	if !proof.block(callback.Body) {
		return refuse("testing.AllocsPerRun callback allocation behavior is not certified")
	}
	return plan
}

// A single freshly converted constant byte view is consumed by the checked
// stock RuneCount and is never stored, aliased or inspected for capacity.
func (c *Compiler) borrowedAllocationRuneCount(p *Package, callback *ast.FuncLit) (string, bool) {
	body := callback.Body.List
	if len(body) != 2 || !c.hasStandardAuditUTF8 {
		return "", false
	}
	def, ok := body[0].(*ast.AssignStmt)
	if !ok || def.Tok != token.DEFINE || len(def.Lhs) != 1 || len(def.Rhs) != 1 {
		return "", false
	}
	discard, ok := body[1].(*ast.AssignStmt)
	if !ok || discard.Tok != token.ASSIGN || len(discard.Lhs) != 1 || len(discard.Rhs) != 1 {
		return "", false
	}
	id, isID := def.Lhs[0].(*ast.Ident)
	blank, isBlank := discard.Lhs[0].(*ast.Ident)
	convert, converts := ast.Unparen(def.Rhs[0]).(*ast.CallExpr)
	call, calls := ast.Unparen(discard.Rhs[0]).(*ast.CallExpr)
	if !isID || !isBlank || blank.Name != "_" || !converts || !calls ||
		len(convert.Args) != 1 || len(call.Args) != 1 ||
		!p.Info.Types[convert.Fun].IsType() || !types.Identical(p.Info.TypeOf(convert), types.NewSlice(types.Typ[types.Byte])) {
		return "", false
	}
	use, ok := ast.Unparen(call.Args[0]).(*ast.Ident)
	binding := p.Info.Defs[id]
	if !ok || binding == nil || p.Info.Uses[use] != binding {
		return "", false
	}
	owner := c.pkgs["unicode/utf8"]
	fn := allocationFunction(p, call.Fun)
	if owner == nil || fn == nil || fn.Pkg() != owner.Type || fn != owner.Type.Scope().Lookup("RuneCount") ||
		owner.Dir != filepath.Join(c.heapGoRoot, "src", "unicode", "utf8") || !pinnedNativeASCIIRuneMapUTF8(c.heapGoRoot) {
		return "", false
	}
	value := p.Info.Types[ast.Unparen(convert.Args[0])].Value
	if value == nil || value.Kind() != constant.String {
		return "", false
	}
	return rustByteLiteral(constant.StringVal(value)), true
}

// Scalar locals may be mutated synchronously. An escaping scalar cell can
// be sampled only at a checked noinline source function returning &param.
// The ordinary pointer carrier allocates once there in both Rust profiles.
type allocationCallbackProof struct {
	pkg    *Package
	plan   *allocationTestCall
	worker *Compiler
}

func allocationScalar(t types.Type) bool {
	t = types.Default(t)
	return t == types.Typ[types.Int] || t == types.Typ[types.Int64] || t == types.Typ[types.Bool]
}

func allocationCell(t types.Type) bool {
	ptr, ok := t.(*types.Pointer)
	return ok && ptr.Elem() == types.Typ[types.Int64]
}

func (q allocationCallbackProof) local(id *ast.Ident) bool {
	v, ok := q.pkg.Info.ObjectOf(id).(*types.Var)
	if !ok || v.Pkg() != q.pkg.Type || v.Parent() == q.pkg.Type.Scope() ||
		(!allocationScalar(v.Type()) && !allocationCell(v.Type())) {
		return false
	}
	if q.plan.captures[v] == nil && (v.Pos() < q.plan.callback.Pos() || v.Pos() >= q.plan.callback.End()) {
		q.plan.captures[v] = id
	}
	return true
}

func (q allocationCallbackProof) block(block *ast.BlockStmt) bool {
	for _, stmt := range block.List {
		switch s := stmt.(type) {
		case *ast.BlockStmt:
			if !q.block(s) {
				return false
			}
		case *ast.IfStmt:
			if s.Init != nil || !q.expr(s.Cond) || !q.block(s.Body) {
				return false
			}
			if s.Else != nil {
				other, ok := s.Else.(*ast.BlockStmt)
				if !ok || !q.block(other) {
					return false
				}
			}
		case *ast.AssignStmt:
			if len(s.Lhs) != 1 || len(s.Rhs) != 1 || (s.Tok != token.ASSIGN && s.Tok != token.DEFINE) {
				return false
			}
			id, ok := ast.Unparen(s.Lhs[0]).(*ast.Ident)
			if !ok {
				return false
			}
			local := q.local(id) || id.Name == "_"
			if !q.expr(s.Rhs[0]) || (!local && !q.sinkStore(s, id)) {
				return false
			}
		case *ast.IncDecStmt:
			id, ok := ast.Unparen(s.X).(*ast.Ident)
			if !ok || !q.local(id) || !allocationScalar(q.pkg.Info.TypeOf(id)) {
				return false
			}
		case *ast.ExprStmt:
			panicCall, ok := ast.Unparen(s.X).(*ast.CallExpr)
			if !ok || len(panicCall.Args) != 1 || !allocationBuiltin(q.pkg, panicCall, "panic") {
				return false
			}
			value := q.pkg.Info.Types[ast.Unparen(panicCall.Args[0])].Value
			if value == nil || value.Kind() != constant.String {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func allocationBuiltin(p *Package, call *ast.CallExpr, name string) bool {
	id, ok := ast.Unparen(call.Fun).(*ast.Ident)
	return ok && p.Info.Uses[id] == types.Universe.Lookup(name)
}

func (q allocationCallbackProof) expr(expr ast.Expr) bool {
	expr = ast.Unparen(expr)
	typ := q.pkg.Info.TypeOf(expr)
	if !allocationScalar(typ) && !allocationCell(typ) {
		return false
	}
	if q.pkg.Info.Types[expr].Value != nil {
		return true
	}
	switch x := expr.(type) {
	case *ast.Ident:
		return q.local(x)
	case *ast.UnaryExpr:
		switch x.Op {
		case token.ADD, token.SUB, token.XOR, token.NOT:
			return q.expr(x.X)
		}
	case *ast.BinaryExpr:
		switch x.Op {
		case token.ADD, token.SUB, token.MUL, token.EQL, token.NEQ, token.LSS,
			token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			return allocationScalar(q.pkg.Info.TypeOf(x.X)) && allocationScalar(q.pkg.Info.TypeOf(x.Y)) &&
				q.expr(x.X) && q.expr(x.Y)
		}
	case *ast.CallExpr:
		if len(x.Args) != 1 || x.Ellipsis.IsValid() || !q.expr(x.Args[0]) {
			return false
		}
		if q.worker != nil && checkedAllocationWorker(q.worker, q.pkg, x) {
			return allocationWorkerZero(q.pkg, x)
		}
		if allocationBuiltin(q.pkg, x, "int64") {
			return true
		}
		fn := allocationFunction(q.pkg, x.Fun)
		if q.checkedScalarAllocation(fn) {
			q.plan.sites[x] = fn
			return true
		}
	}
	return false
}

func (q allocationCallbackProof) checkedScalarAllocation(fn *types.Func) bool {
	if fn == nil || fn.Pkg() != q.pkg.Type || fn.Parent() != q.pkg.Type.Scope() {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		sig.Params().At(0).Type() != types.Typ[types.Int64] || !allocationCell(sig.Results().At(0).Type()) {
		return false
	}
	for _, file := range q.pkg.Files {
		for _, raw := range file.Decls {
			d, ok := raw.(*ast.FuncDecl)
			if !ok || q.pkg.Info.Defs[d.Name] != fn || d.Body == nil || len(d.Body.List) != 1 {
				continue
			}
			noinline := false
			if d.Doc != nil {
				for _, c := range d.Doc.List {
					noinline = noinline || c.Text == "//go:noinline"
				}
			}
			ret, ok := d.Body.List[0].(*ast.ReturnStmt)
			if !noinline || !ok || len(ret.Results) != 1 {
				return false
			}
			addr, ok := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
			if !ok || addr.Op != token.AND {
				return false
			}
			id, ok := ast.Unparen(addr.X).(*ast.Ident)
			return ok && q.pkg.Info.Uses[id] == sig.Params().At(0)
		}
	}
	return false
}

func (e Emitter) emitAllocsPerRun(n *ast.CallExpr) string {
	if fn := e.allocationSites[n]; fn != nil {
		callee := e.object(fn, fn.Name())
		arg := e.eval(n.Args[0], fn.Signature().Params().At(0).Type())
		return "std::hint::black_box(" + callee + "(" + arg + "))"
	}
	if e.c.allocationTests == nil {
		return ""
	}
	plan := e.c.allocationTests.calls[n]
	if plan == nil {
		return ""
	}
	if plan.refusal != "" {
		e.reject(n, plan.refusal)
	}
	if !e.test || e.genericName != "" || e.benchmark != nil || e.example {
		e.reject(n, "testing.AllocsPerRun requires one selected ordinary serial test root")
	}
	var firstAddressed ast.Node
	for capture, site := range plan.captures {
		if (e.slots[capture] || e.arraySlots[capture]) &&
			(firstAddressed == nil || site.Pos() < firstAddressed.Pos()) {
			firstAddressed = site
		}
	}
	if firstAddressed != nil {
		e.reject(firstAddressed, "testing.AllocsPerRun cannot capture an address-taken binding")
	}
	runs := e.eval(n.Args[0], types.Typ[types.Int])
	var body string
	if plan.bytes != "" {
		e.c.usesStd, e.c.usesBorrowedRuneCount = true, true
		body = "std::hint::black_box(crate::go_std::bytes_rune_count(std::hint::black_box(" + plan.bytes + ")));\n"
	} else {
		child := e
		child.allocationSites = plan.sites
		body = child.seq(plan.callback.Body.List, nil)
	}
	observe := "observe"
	if e.c.workerAllocationTests() != nil {
		observe = "observe_workers"
	}
	return "crate::go_allocs_per_run::" + observe + "(" + runs + ", || {\n" + body + "})"
}

func (c *Compiler) serialAllocationTestRoots() bool {
	return c.allocationTests != nil && c.allocationTests.serial
}
