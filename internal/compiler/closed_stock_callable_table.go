package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

type closedStockCallableTable struct {
	pureCallbacks     bool
	literal           *ast.CompositeLit
	separatedReads    bool
	variable          *types.Var
	row               *types.Named
	pointer, function *types.Var
	signature         *types.Signature
	rows              []*ast.CompositeLit
	references        map[*ast.Ident]*types.Func
	calls             map[*ast.CallExpr]*ast.SelectorExpr
	ranges            map[*ast.RangeStmt]bool
}

func (c *Compiler) planClosedStockCallableTable(p *Package) *closedStockCallableTable {
	parents := map[ast.Node]ast.Node{}
	var files []*ast.File
	for _, f := range p.Files {
		var stack []ast.Node
		ast.Inspect(f, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return false
			}
			if len(stack) != 0 {
				parents[n] = stack[len(stack)-1]
			}
			stack = append(stack, n)
			return true
		})
		if strings.HasSuffix(c.fs.File(f.Pos()).Name(), "_test.go") {
			files = append(files, f)
		}
	}
	var plan *closedStockCallableTable
	e := Emitter{c: c, p: p}
	for _, f := range files {
		for _, d := range f.Decls {
			g, ok := d.(*ast.GenDecl)
			if !ok || g.Tok != token.VAR {
				continue
			}
			for _, raw := range g.Specs {
				s := raw.(*ast.ValueSpec)
				x := e.matchClosedStockCallableTable(s, parents)
				if x == nil {
					continue
				}
				if !x.pureCallbacks {
					c.bad(x.literal.Pos(), closedPackageInitFeature, "closed stock callable table requires read-only nonrecursive callbacks")
				}
				if plan != nil {
					c.bad(s.Pos(), closedPackageInitFeature, "only one closed stock callable table is admitted")
				}
				plan = x
			}
		}
	}
	return plan
}

func (e Emitter) matchClosedStockCallableTable(s *ast.ValueSpec, parents map[ast.Node]ast.Node) *closedStockCallableTable {
	if len(s.Names) != 1 || len(s.Values) != 1 || ast.IsExported(s.Names[0].Name) {
		return nil
	}
	info := e.p.Info
	v, _ := info.Defs[s.Names[0]].(*types.Var)
	if v == nil || v.Pkg() != e.p.Type || v.Parent() != e.p.Type.Scope() {
		return nil
	}
	slice, _ := v.Type().(*types.Slice)
	if slice == nil {
		return nil
	}
	row, _ := slice.Elem().(*types.Named)
	if row == nil || row.Obj().Pkg() != e.p.Type || ast.IsExported(row.Obj().Name()) || row.NumMethods() != 0 || row.TypeParams().Len() != 0 {
		return nil
	}
	fields, _ := row.Underlying().(*types.Struct)
	if fields == nil || fields.NumFields() != 2 || fields.Field(0).Embedded() || fields.Field(1).Embedded() || fields.Tag(0) != "" || fields.Tag(1) != "" {
		return nil
	}
	pointer, function := fields.Field(0), fields.Field(1)
	sig, _ := function.Type().(*types.Signature)
	if e.closedInitRecordPointer(pointer.Type()) == nil || sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 1 ||
		sig.Results().Len() != 1 || !genericScalar(sig.Params().At(0).Type()) || !genericScalar(sig.Results().At(0).Type()) {
		return nil
	}
	lit, _ := ast.Unparen(s.Values[0]).(*ast.CompositeLit)
	if lit == nil || !types.Identical(info.TypeOf(lit), slice) || len(lit.Elts) == 0 || len(lit.Elts) > 64 {
		return nil
	}
	literalType, _ := lit.Type.(*ast.ArrayType)
	if literalType == nil || literalType.Len != nil {
		return nil
	}
	typeID, _ := literalType.Elt.(*ast.Ident)
	if typeID == nil || info.ObjectOf(typeID) != row.Obj() {
		return nil
	}
	// Blank Go fields do not name stored members and may repeat. This
	// lowering requires two named selectors; do not turn blanks into
	// Rust fields (including duplicate g__ names) or discard their operands.
	for _, field := range []*types.Var{pointer, function} {
		if field.Name() == "_" {
			e.c.bad(field.Pos(), closedPackageInitFeature, "closed stock callable table requires nonblank field names")
		}
	}
	plan := &closedStockCallableTable{variable: v, row: row, pointer: pointer, function: function, signature: sig,
		references: map[*ast.Ident]*types.Func{}, calls: map[*ast.CallExpr]*ast.SelectorExpr{}, ranges: map[*ast.RangeStmt]bool{}}
	for _, item := range lit.Elts {
		entry, _ := ast.Unparen(item).(*ast.CompositeLit)
		if entry == nil || entry.Type != nil || len(entry.Elts) != 2 || !types.Identical(info.TypeOf(entry), row) ||
			!types.Identical(info.TypeOf(entry.Elts[0]), pointer.Type()) {
			return nil
		}
		id, _ := ast.Unparen(entry.Elts[1]).(*ast.Ident)
		if id == nil {
			return nil
		}
		fn, _ := info.ObjectOf(id).(*types.Func)
		if fn == nil || fn.Pkg() != e.p.Type || fn.Parent() != e.p.Type.Scope() || !types.Identical(fn.Type(), sig) {
			return nil
		}
		plan.references[id] = fn
		plan.rows = append(plan.rows, entry)
	}
	above := func(n ast.Node) (ast.Node, ast.Node) {
		for {
			up := parents[n]
			if _, ok := up.(*ast.ParenExpr); !ok {
				return n, up
			}
			n = up
		}
	}
	bindings := map[*types.Var]*ast.RangeStmt{}
	for id, obj := range info.Uses {
		if obj == row.Obj() && id != typeID {
			return nil
		}
		if obj != v {
			continue
		}
		x, up := above(id)
		r, ok := up.(*ast.RangeStmt)
		if !ok || r.X != x || r.Tok != token.DEFINE {
			return nil
		}
		value, _ := r.Value.(*ast.Ident)
		if value == nil || value.Name == "_" {
			return nil
		}
		dst, _ := info.Defs[value].(*types.Var)
		if dst == nil || !types.Identical(dst.Type(), row) {
			return nil
		}
		bindings[dst] = r
		plan.ranges[r] = true
	}
	for id, obj := range info.Uses {
		variable, _ := obj.(*types.Var)
		r := bindings[variable]
		if r == nil {
			continue
		}
		for a := parents[id]; a != nil && a != r; a = parents[a] {
			if _, nested := a.(*ast.FuncLit); nested {
				return nil
			}
		}
		x, up := above(id)
		sel, ok := up.(*ast.SelectorExpr)
		if !ok || sel.X != x {
			return nil
		}
		field := info.Selections[sel]
		if field == nil || field.Kind() != types.FieldVal || field.Indirect() || len(field.Index()) != 1 {
			return nil
		}
		x, up = above(sel)
		if field.Obj() == function {
			call, ok := up.(*ast.CallExpr)
			if !ok || call.Fun != x || len(call.Args) != 1 || call.Ellipsis.IsValid() {
				return nil
			}
			plan.calls[call] = sel
		} else if field.Obj() == pointer {
			// Retained pointer value may only serve as a direct method receiver.
			method, ok := up.(*ast.SelectorExpr)
			if !ok || method.X != x {
				return nil
			}
			x, up = above(method)
			call, ok := up.(*ast.CallExpr)
			m := info.Selections[method]
			if !ok || call.Fun != x || m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 {
				return nil
			}
		} else {
			return nil
		}
	}
	plan.literal = lit
	plan.separatedReads = e.provedClosedStockTableOperands(plan)
	plan.pureCallbacks = e.provedClosedStockStringFunctions(plan)
	return plan
}

func (e Emitter) closedStockCallableRow(nameType types.Type, at ast.Node) string {
	p := e.c.stockCallableTable
	if p == nil || nameType != p.row {
		return ""
	}
	return fmt.Sprintf("#[derive(Clone)]\npub struct %s { pub %s: %s, pub %s: fn(%s) -> %s, }\n",
		name(p.row.Obj().Name()), name(p.pointer.Name()), e.valueType(p.pointer.Type(), at),
		name(p.function.Name()), e.valueType(p.signature.Params().At(0).Type(), at), e.valueType(p.signature.Results().At(0).Type(), at))
}
func (e Emitter) closedStockCallableGlobal(v *types.Var, at ast.Node) (string, string, bool) {
	p := e.c.stockCallableTable
	leaf := "_rg_stock_table_" + name(v.Name())
	return fmt.Sprintf("std::thread_local! { pub(crate) static %s: std::cell::RefCell<Vec<%s>> = std::cell::RefCell::new(Vec::new()); }\n",
		leaf, e.valueType(p.row, at)), leaf + " as " + name(v.Name()), true
}

func (e Emitter) closedStockCallableInitializer(p *closedStockCallableTable) string {
	typ := e.valueType(p.row, p.rows[0])
	var b strings.Builder
	b.WriteString("vec![")
	for _, row := range p.rows {
		fn := p.references[ast.Unparen(row.Elts[1]).(*ast.Ident)]
		fmt.Fprintf(&b, "%s { %s: %s, %s: %s },", typ, name(p.pointer.Name()), e.eval(row.Elts[0], p.pointer.Type()), name(p.function.Name()), e.object(fn, fn.Name()))
	}
	return b.String() + "]"
}

func (e Emitter) closedStockCallableCall(call *ast.CallExpr) string {
	p := e.c.stockCallableTable
	if p == nil || p.calls[call] == nil {
		return ""
	}
	sel := p.calls[call]
	arg := call.Args[0]
	if effects := e.goOperandOrder(arg); effects.call || effects.unorderedEffect || effects.trap != nil {
		e.reject(arg, "closed stock callable field needs a nontrapping, effect-free argument")
	}
	return "{ let _rg_conv = (" + e.eval(sel.X, nil) + ")." + name(p.function.Name()) +
		"; let _rg_arg = " + e.eval(arg, p.signature.Params().At(0).Type()) + "; _rg_conv(_rg_arg) }"
}

func (e Emitter) closedStockRedundantImport(im *ast.ImportSpec) bool {
	binding := checkedInitImport(e.p, im)
	if binding == nil || im.Name != nil && (im.Name.Name == "_" || im.Name.Name == ".") {
		return false
	}
	path := binding.Imported().Path()
	if !e.c.omittedUnitHarness[path] || e.c.pkgs[path] != nil {
		return false
	}
	for _, obj := range e.p.Info.Uses {
		if obj == binding {
			return false
		}
	}
	return true
}

// These table operands may be evaluated in source order without choosing
// when a mutable package read sees a sibling call. A direct package slot
// read does not trap or write. The only relaxed call is a value-receiver
// copy builder that writes constant scalar fields on its private copied
// receiver and returns its address. Reading a nil receiver may still
// trap; Rust executes such calls in the same relative order as Go.
func (e Emitter) provedClosedStockTableOperands(p *closedStockCallableTable) bool {
	for _, row := range p.rows {
		operand := ast.Unparen(row.Elts[0])
		if id, ok := operand.(*ast.Ident); ok && e.closedStockTablePackageSlot(id) {
			continue
		}
		call, ok := operand.(*ast.CallExpr)
		if !ok || len(call.Args) != 0 || call.Ellipsis.IsValid() {
			return false
		}
		method, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if !ok {
			return false
		}
		host, ok := ast.Unparen(method.X).(*ast.Ident)
		if !ok || !e.closedStockTablePackageSlot(host) {
			return false
		}
		selection := e.p.Info.Selections[method]
		if directPointerValueRecordSelection(selection) == nil {
			return false
		}
		fn, _ := selection.Obj().(*types.Func)
		if fn == nil || !e.provedClosedStockTableCopyMethod(fn) {
			return false
		}
	}
	return true
}

func (e Emitter) closedStockTablePackageSlot(id *ast.Ident) bool {
	binding, _ := e.p.Info.ObjectOf(id).(*types.Var)
	return binding != nil && binding.Pkg() == e.p.Type && binding.Parent() == e.p.Type.Scope() &&
		e.closedInitRecordPointer(binding.Type()) != nil
}

func (e Emitter) provedClosedStockTableCopyMethod(fn *types.Func) bool {
	sig := fn.Type().(*types.Signature)
	if fn.Pkg() != e.p.Type || sig.Recv() == nil || sig.Params().Len() != 0 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Results().At(0).Type(), types.NewPointer(sig.Recv().Type())) {
		return false
	}
	for _, f := range e.p.Files {
		for _, raw := range f.Decls {
			decl, ok := raw.(*ast.FuncDecl)
			if !ok || e.p.Info.Defs[decl.Name] != fn {
				continue
			}
			if decl.Body == nil || len(decl.Body.List) < 2 {
				return false
			}
			for _, stmt := range decl.Body.List[:len(decl.Body.List)-1] {
				a, ok := stmt.(*ast.AssignStmt)
				if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
					e.p.Info.Types[a.Rhs[0]].Value == nil {
					return false
				}
				dest, ok := ast.Unparen(a.Lhs[0]).(*ast.SelectorExpr)
				if !ok {
					return false
				}
				recv, ok := ast.Unparen(dest.X).(*ast.Ident)
				sel := e.p.Info.Selections[dest]
				if !ok || e.p.Info.ObjectOf(recv) != sig.Recv() || sel == nil || sel.Kind() != types.FieldVal ||
					sel.Indirect() || len(sel.Index()) != 1 || !genericScalar(sel.Obj().Type()) {
					return false
				}
			}
			ret, ok := decl.Body.List[len(decl.Body.List)-1].(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 1 {
				return false
			}
			addr, ok := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
			if !ok || addr.Op != token.AND {
				return false
			}
			recv, ok := ast.Unparen(addr.X).(*ast.Ident)
			return ok && e.p.Info.ObjectOf(recv) == sig.Recv()
		}
	}
	return false
}

// This is a total string conversion, not a promise that an arbitrary
// function value is pure. The original Go bodies can read only their own
// input, assign only their own input, and use acyclic checked converters.
// The admitted standard operations cannot increase the length of the input.
func (e Emitter) provedClosedStockStringFunctions(table *closedStockCallableTable) bool {
	declarations := map[*types.Func]*ast.FuncDecl{}
	for _, f := range e.p.Files {
		for _, raw := range f.Decls {
			if d, ok := raw.(*ast.FuncDecl); ok {
				if fn, ok := e.p.Info.Defs[d.Name].(*types.Func); ok {
					declarations[fn] = d
				}
			}
		}
	}
	str := types.Typ[types.String]
	memo := map[*types.Func]bool{}
	verifiedSource, checkedSource := false, false
	stockStrings := func() bool {
		if !checkedSource {
			checkedSource = true
			if e.c.heapGoRoot != "" {
				data, err := os.ReadFile(filepath.Join(e.c.heapGoRoot, "src", "strings", "strings.go"))
				verifiedSource = err == nil && fmt.Sprintf("%x", sha256.Sum256(data)) == stringTransformsSourceSHA
			}
		}
		return verifiedSource
	}
	var check func(*types.Func) bool
	var expression func(ast.Expr, *types.Var) bool
	literal := func(x ast.Expr) (string, bool) {
		v := e.p.Info.Types[ast.Unparen(x)].Value
		if v == nil || v.Kind() != constant.String {
			return "", false
		}
		return constant.StringVal(v), true
	}
	expression = func(x ast.Expr, input *types.Var) bool {
		if _, ok := literal(x); ok {
			return true
		}
		info := e.p.Info
		switch n := ast.Unparen(x).(type) {
		case *ast.Ident:
			return info.ObjectOf(n) == input
		case *ast.CallExpr:
			if n.Ellipsis.IsValid() {
				return false
			}
			if e.c.closedStockReplaceAllCall(e.p, n) {
				old, ok := literal(n.Args[1])
				replacement, valid := literal(n.Args[2])
				return stockStrings() && ok && valid && len(old) == 1 && len(replacement) <= 1 && expression(n.Args[0], input)
			}
			if isASCIITrimRightTarget(e.c.standardImportedFunc(e.p, n)) {
				if len(n.Args) != 2 {
					return false
				}
				cut, ok := literal(n.Args[1])
				if !stockStrings() || !ok || len(cut) > 64 {
					return false
				}
				for i := range len(cut) {
					if cut[i] >= 128 {
						return false
					}
				}
				return expression(n.Args[0], input)
			}
			if len(n.Args) == 1 {
				id, _ := ast.Unparen(n.Fun).(*ast.Ident)
				if id == nil {
					return false
				}
				fn, _ := info.ObjectOf(id).(*types.Func)
				return fn != nil && expression(n.Args[0], input) && check(fn)
			}
		}
		return false
	}
	check = func(fn *types.Func) bool {
		if pure, ok := memo[fn]; ok {
			return pure
		}
		memo[fn] = false
		d := declarations[fn]
		sig := fn.Type().(*types.Signature)
		if d == nil || d.Body == nil || d.Recv != nil || len(d.Body.List) == 0 || sig.Variadic() ||
			sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
			!types.Identical(sig.Params().At(0).Type(), str) || !types.Identical(sig.Results().At(0).Type(), str) {
			return false
		}
		input := sig.Params().At(0)
		for _, raw := range d.Body.List[:len(d.Body.List)-1] {
			a, ok := raw.(*ast.AssignStmt)
			if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				return false
			}
			id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
			if id == nil || e.p.Info.ObjectOf(id) != input || !expression(a.Rhs[0], input) {
				return false
			}
		}
		ret, ok := d.Body.List[len(d.Body.List)-1].(*ast.ReturnStmt)
		memo[fn] = ok && len(ret.Results) == 1 && expression(ret.Results[0], input)
		return memo[fn]
	}
	for _, fn := range table.references {
		if !check(fn) {
			return false
		}
	}
	return true
}

func (p *closedStockCallableTable) usesSlot(info *types.Info, want *types.Var) bool {
	found := false
	for _, row := range p.rows {
		ast.Inspect(row.Elts[0], func(n ast.Node) bool {
			if id, ok := n.(*ast.Ident); ok && info.ObjectOf(id) == want {
				found = true
			}
			return !found
		})
	}
	return found
}

// Reachability can drop ordinary helpers after the eligibility pass has
// accounted for all their uses. Keep the ledger aligned to emitted sites,
// not all eligible sites in the source checked before pruning.
func (c *Compiler) finishClosedStockCallableTable(p *Package) {
	plan := c.stockCallableTable
	if plan == nil {
		return
	}
	calls := map[*ast.CallExpr]*ast.SelectorExpr{}
	ranges := map[*ast.RangeStmt]bool{}
	for _, file := range p.Files {
		ast.Inspect(file, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.CallExpr:
				if sel := plan.calls[n]; sel != nil {
					calls[n] = sel
				}
			case *ast.RangeStmt:
				if plan.ranges[n] {
					ranges[n] = true
				}
			}
			return true
		})
	}
	plan.calls, plan.ranges = calls, ranges
	c.recordClosedStockCallableTable(plan)
}

func (c *Compiler) recordClosedStockCallableTable(plan *closedStockCallableTable) {
	seen := map[string]bool{}
	var names []string
	for _, fn := range plan.references {
		if n := fn.FullName(); !seen[n] {
			seen[n] = true
			names = append(names, n)
		}
	}
	sort.Strings(names)
	payload, err := json.MarshalIndent(struct {
		Scope                string   "json:\"scope\""
		Rows                 int      "json:\"rows_in_go_init_order\""
		StaticTargets        []string "json:\"static_targets\""
		Ranges               int      "json:\"range_sites\""
		Calls                int      "json:\"direct_field_calls\""
		CopyOnlyInitializers bool     "json:\"copy_only_initializer_operands\""
		TotalStringCalls     bool     "json:\"read_only_string_callbacks\""
	}{"closed single-thread same-package test table", len(plan.rows), names, len(plan.ranges), len(plan.calls), plan.separatedReads, plan.pureCallbacks}, "", "  ")
	if err != nil {
		fail(closedPackageInitFeature, err.Error())
	}
	c.files["go2rust-closed-stock-callable-table.json"] = append(payload, '\n')
}
