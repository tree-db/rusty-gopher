package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"slices"
)

// A variadic rule source aliases a live Go slice only until NewReplacer
// copies its immutable string headers. This ticket covers the exact
// reset, bounded pair-production loop and consuming constructor.
// Writer, record-storage, package startup and emission are separate roles.
type nativeReplacerSpread struct {
	slot     *types.Var
	reset    *ast.AssignStmt
	loop     *ast.ForStmt
	append   *ast.CallExpr
	call     *ast.CallExpr
	length   int
	maxValue int
}

type nativeReplacerSpreadPlan struct {
	binding *types.PkgName
	spreads map[*ast.CallExpr]*nativeReplacerSpread
	bytes   map[*ast.CallExpr]*types.Var
	repeats map[*ast.CallExpr]*types.Func
}

// The caller also needs the complete authentic selected-file and
// package-initialization proof. This subplan never admits an import.
func (c *Compiler) planNativeReplacerSpreads(p *Package, file *ast.File, root *ast.FuncDecl, stock *types.Package) *nativeReplacerSpreadPlan {
	if p == nil || p.Info == nil || p.Type == nil || file == nil || root == nil || root.Body == nil ||
		stock == nil || stock.Path() != "strings" || c.pkgs["strings"] != nil {
		return nil
	}
	if !slices.Contains(p.Files, file) || !slices.Contains(file.Decls, ast.Decl(root)) {
		return nil
	}
	var binding *types.PkgName
	for _, spec := range file.Imports {
		if b := checkedInitImport(p, spec); b != nil && b.Imported() == stock {
			if binding != nil || b.Pkg() != p.Type || b.Name() == "_" {
				return nil
			}
			binding = b
		}
	}
	if binding == nil {
		return nil
	}
	sp := buildNativeIEEESignProof(Emitter{c: c, p: p, test: true})
	if sp == nil || sp.hasGoto[root] {
		return nil
	}
	plan := &nativeReplacerSpreadPlan{binding, map[*ast.CallExpr]*nativeReplacerSpread{},
		map[*ast.CallExpr]*types.Var{}, map[*ast.CallExpr]*types.Func{}}
	allowed := map[*ast.Ident]bool{}
	tracked := map[*types.Var]bool{}
	for j, stmt := range root.Body.List {
		decl, _ := stmt.(*ast.AssignStmt)
		if decl == nil || len(decl.Rhs) != 1 {
			continue
		}
		call, _ := ast.Unparen(decl.Rhs[0]).(*ast.CallExpr)
		if call == nil || !call.Ellipsis.IsValid() {
			continue
		}
		fn := plan.stockCall(p, call, "NewReplacer")
		if fn == nil {
			continue
		}
		if j < 2 || len(call.Args) != 1 || decl.Tok != token.DEFINE || len(decl.Lhs) != 1 ||
			!nativeReplacerCtorSignature(fn, stock) {
			return nil
		}
		slotID, _ := ast.Unparen(call.Args[0]).(*ast.Ident)
		if slotID == nil {
			return nil
		}
		slot, _ := p.Info.Uses[slotID].(*types.Var)
		if slot == nil || slot.Pkg() != p.Type || slot.Parent() == p.Type.Scope() ||
			!types.Identical(slot.Type(), types.NewSlice(types.Typ[types.String])) {
			return nil
		}
		reset, _ := root.Body.List[j-2].(*ast.AssignStmt)
		loop, _ := root.Body.List[j-1].(*ast.ForStmt)
		if reset == nil || reset.Tok != token.ASSIGN || len(reset.Lhs) != 1 || len(reset.Rhs) != 1 || loop == nil {
			return nil
		}
		resetID, _ := ast.Unparen(reset.Lhs[0]).(*ast.Ident)
		nilID, _ := ast.Unparen(reset.Rhs[0]).(*ast.Ident)
		if resetID == nil || p.Info.Uses[resetID] != slot ||
			nilID == nil || p.Info.Uses[nilID] != types.Universe.Lookup("nil") {
			return nil
		}
		index, count := nativeReplacerSpreadIndex(p, loop)
		if index == nil {
			return nil
		}
		appendStmt, _ := loop.Body.List[len(loop.Body.List)-1].(*ast.AssignStmt)
		if appendStmt == nil || appendStmt.Tok != token.ASSIGN ||
			len(appendStmt.Lhs) != 1 || len(appendStmt.Rhs) != 1 {
			return nil
		}
		dst, _ := ast.Unparen(appendStmt.Lhs[0]).(*ast.Ident)
		appendCall, _ := ast.Unparen(appendStmt.Rhs[0]).(*ast.CallExpr)
		if dst == nil || p.Info.Uses[dst] != slot || appendCall == nil ||
			appendCall.Ellipsis.IsValid() || len(appendCall.Args) != 3 {
			return nil
		}
		appendID, _ := ast.Unparen(appendCall.Fun).(*ast.Ident)
		base, _ := ast.Unparen(appendCall.Args[0]).(*ast.Ident)
		if appendID == nil || p.Info.Uses[appendID] != types.Universe.Lookup("append") ||
			base == nil || p.Info.Uses[base] != slot {
			return nil
		}
		if !plan.noteNativeReplacerByteString(p, root, index, appendCall.Args[1]) {
			return nil
		}
		maxValue := 1
		if len(loop.Body.List) == 1 {
			if !plan.noteNativeReplacerByteString(p, root, index, appendCall.Args[2]) {
				return nil
			}
		} else {
			var ok bool
			maxValue, ok = plan.noteNativeReplacerRepeat(p, root, loop, index, count, appendCall.Args[2])
			if !ok {
				return nil
			}
		}
		plan.spreads[call] = &nativeReplacerSpread{slot, reset, loop, appendCall, call, count * 2, maxValue}
		tracked[slot] = true
		for _, id := range []*ast.Ident{resetID, dst, base, slotID} {
			allowed[id] = true
		}
	}
	byteIDs := map[*ast.Ident]bool{}
	byteVars := map[*types.Var]bool{}
	for site, v := range plan.bytes {
		if sp.unstable[v] {
			return nil
		}
		id := ast.Unparen(site.Fun).(*ast.Ident)
		byteIDs[id], byteVars[v] = true, true
	}
	for id, obj := range p.Info.Uses {
		if v, _ := obj.(*types.Var); tracked[v] && !allowed[id] || byteVars[v] && !byteIDs[id] {
			return nil
		}
	}
	if len(plan.spreads) == 0 {
		return nil
	}
	return plan
}

func (q *nativeReplacerSpreadPlan) stockCall(p *Package, call *ast.CallExpr, name string) *types.Func {
	var id *ast.Ident
	switch expression := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		if q.binding.Name() != "." {
			return nil
		}
		id = expression
	case *ast.SelectorExpr:
		x, _ := ast.Unparen(expression.X).(*ast.Ident)
		if x == nil || p.Info.Uses[x] != q.binding || p.Info.Selections[expression] != nil {
			return nil
		}
		id = expression.Sel
	}
	if id == nil {
		return nil
	}
	f, _ := p.Info.Uses[id].(*types.Func)
	stock := q.binding.Imported()
	if f == nil || f.Pkg() != stock || f.Origin() != f || stock.Scope().Lookup(name) != f {
		return nil
	}
	return f
}

func nativeReplacerCtorSignature(f *types.Func, stock *types.Package) bool {
	name, _ := stock.Scope().Lookup("Replacer").(*types.TypeName)
	if name == nil || name.IsAlias() {
		return false
	}
	sig, _ := f.Type().(*types.Signature)
	return sig != nil && sig.Recv() == nil && sig.Variadic() && sig.TypeParams().Len() == 0 &&
		sig.Params().Len() == 1 && sig.Results().Len() == 1 &&
		types.Identical(sig.Params().At(0).Type(), types.NewSlice(types.Typ[types.String])) &&
		types.Identical(sig.Results().At(0).Type(), types.NewPointer(name.Type()))
}

func nativeReplacerInt(p *Package, e ast.Expr) (int64, bool) {
	if e == nil {
		return 0, false
	}
	v := p.Info.Types[ast.Unparen(e)].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	n, ok := constant.Int64Val(v)
	return n, ok && -4096 <= n && n <= 4096
}

func nativeReplacerSpreadIndex(p *Package, f *ast.ForStmt) (*types.Var, int) {
	a, _ := f.Init.(*ast.AssignStmt)
	up, _ := f.Post.(*ast.IncDecStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
		up == nil || up.Tok != token.INC || f.Cond == nil || f.Body == nil ||
		(len(f.Body.List) != 1 && len(f.Body.List) != 3) {
		return nil, 0
	}
	id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
	cond, _ := ast.Unparen(f.Cond).(*ast.BinaryExpr)
	if id == nil || cond == nil || cond.Op != token.LSS {
		return nil, 0
	}
	begin, b := nativeReplacerInt(p, a.Rhs[0])
	n, ok := nativeReplacerInt(p, cond.Y)
	index, _ := p.Info.Defs[id].(*types.Var)
	left, _ := ast.Unparen(cond.X).(*ast.Ident)
	inc, _ := ast.Unparen(up.X).(*ast.Ident)
	if index == nil || !types.Identical(index.Type(), types.Typ[types.Int]) || left == nil || inc == nil ||
		p.Info.Uses[left] != index || p.Info.Uses[inc] != index || !b || begin != 0 || !ok || n <= 0 {
		return nil, 0
	}
	return index, int(n)
}

// Only i with a small checked constant offset is needed for byte(i+1)
// and bounded Repeat arguments. Do not infer an arbitrary arithmetic range.
func nativeReplacerIndexOffset(p *Package, e ast.Expr, index *types.Var, budget int) (int64, bool) {
	if e == nil || budget == 0 {
		return 0, false
	}
	switch x := ast.Unparen(e).(type) {
	case *ast.Ident:
		return 0, p.Info.Uses[x] == index
	case *ast.BinaryExpr:
		l, ok := nativeReplacerIndexOffset(p, x.X, index, budget-1)
		r, good := nativeReplacerInt(p, x.Y)
		if !ok || !good || x.Op != token.ADD && x.Op != token.SUB {
			return 0, false
		}
		if x.Op == token.SUB {
			r = -r
		}
		return l + r, true
	}
	return 0, false
}

func (q *nativeReplacerSpreadPlan) noteNativeReplacerByteString(p *Package, root *ast.FuncDecl, index *types.Var, e ast.Expr) bool {
	call, _ := ast.Unparen(e).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return false
	}
	id, _ := ast.Unparen(call.Fun).(*ast.Ident)
	conv, _ := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if id == nil || conv == nil || conv.Ellipsis.IsValid() || len(conv.Args) != 1 ||
		!p.Info.Types[conv.Fun].IsType() || !types.Identical(p.Info.TypeOf(conv), types.Typ[types.Uint8]) {
		return false
	}
	if _, ok := nativeReplacerIndexOffset(p, conv.Args[0], index, 3); !ok {
		return false
	}
	v, _ := p.Info.Uses[id].(*types.Var)
	if v == nil || v.Pkg() != p.Type || v.Parent() == p.Type.Scope() {
		return false
	}
	var local *ast.FuncLit
	for _, st := range root.Body.List {
		a, _ := st.(*ast.AssignStmt)
		if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		decl, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
		if decl != nil && p.Info.Defs[decl] == v {
			local, _ = ast.Unparen(a.Rhs[0]).(*ast.FuncLit)
			break
		}
	}
	if !nativeReplacerExactByteLambda(p, local) {
		return false
	}
	q.bytes[call] = v
	return true
}

func nativeReplacerExactByteLambda(p *Package, f *ast.FuncLit) bool {
	if f == nil || f.Body == nil || len(f.Body.List) != 1 {
		return false
	}
	sig, _ := p.Info.TypeOf(f).(*types.Signature)
	if sig == nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Uint8]) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return false
	}
	ret, _ := f.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return false
	}
	conv, _ := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if conv == nil || conv.Ellipsis.IsValid() || len(conv.Args) != 1 ||
		!p.Info.Types[conv.Fun].IsType() || !types.Identical(p.Info.TypeOf(conv), types.Typ[types.String]) {
		return false
	}
	bytes, _ := ast.Unparen(conv.Args[0]).(*ast.CompositeLit)
	if bytes == nil || len(bytes.Elts) != 1 ||
		!types.Identical(p.Info.TypeOf(bytes), types.NewSlice(types.Typ[types.Uint8])) {
		return false
	}
	param, _ := ast.Unparen(bytes.Elts[0]).(*ast.Ident)
	return param != nil && p.Info.Uses[param] == sig.Params().At(0)
}

func (q *nativeReplacerSpreadPlan) noteNativeReplacerRepeat(p *Package, root *ast.FuncDecl, loop *ast.ForStmt, index *types.Var, count int, e ast.Expr) (int, bool) {
	call, _ := ast.Unparen(e).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		!q.noteNativeReplacerByteString(p, root, index, call.Args[0]) {
		return 0, false
	}
	fn := q.stockCall(p, call, "Repeat")
	if fn == nil || !externalMathGoSignature(fn, []types.BasicKind{types.String, types.Int}, types.String) {
		return 0, false
	}
	a, _ := loop.Body.List[0].(*ast.AssignStmt)
	clamp, _ := loop.Body.List[1].(*ast.IfStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
		clamp == nil || clamp.Init != nil || clamp.Else != nil || clamp.Body == nil || len(clamp.Body.List) != 1 {
		return 0, false
	}
	id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
	arg, _ := ast.Unparen(call.Args[1]).(*ast.Ident)
	cond, _ := ast.Unparen(clamp.Cond).(*ast.BinaryExpr)
	set, _ := clamp.Body.List[0].(*ast.AssignStmt)
	if id == nil || arg == nil || cond == nil || cond.Op != token.LSS ||
		set == nil || set.Tok != token.ASSIGN || len(set.Lhs) != 1 || len(set.Rhs) != 1 {
		return 0, false
	}
	n, _ := p.Info.Defs[id].(*types.Var)
	read, _ := ast.Unparen(cond.X).(*ast.Ident)
	dst, _ := ast.Unparen(set.Lhs[0]).(*ast.Ident)
	one, m := nativeReplacerInt(p, cond.Y)
	fixed, k := nativeReplacerInt(p, set.Rhs[0])
	delta, ok := nativeReplacerIndexOffset(p, a.Rhs[0], index, 3)
	if n == nil || !types.Identical(n.Type(), types.Typ[types.Int]) ||
		p.Info.Uses[arg] != n || read == nil || dst == nil || p.Info.Uses[read] != n ||
		p.Info.Uses[dst] != n || !m || !k || !ok || one != 1 || fixed != 1 {
		return 0, false
	}
	maxValue := max(1, int(delta)+count-1)
	if maxValue > 4096 {
		return 0, false
	}
	q.repeats[call] = fn
	return maxValue, true
}
