package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// This is the finite private construction of an omitted fixture, not
// permission to drop any initializer. Authentic Rand source custody, the
// full external unit graph and output non-observability are separate.
type nativeSeededTokenFixture struct {
	helper *ast.FuncDecl
	tokens, storage, random *types.Var
	capacity, maxToken, maxSteps int64
}

func nativeDiscardedSeededTokenFixture(p *Package, d *ast.FuncDecl, randPkg *types.Package) *nativeSeededTokenFixture {
	if p == nil || p.Info == nil || d == nil || d.Recv != nil || d.Body == nil || len(d.Body.List) != 5 ||
		randPkg == nil || randPkg.Path() != "math/rand" {
		return nil
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	if f == nil || f.Pkg() != p.Type || !externalMathGoSignature(f, nil, types.String) {
		return nil
	}
	body := d.Body.List
	tokens, te := nativeReplacerFixtureDefinition(p, body[0])
	storage, se := nativeReplacerFixtureDefinition(p, body[1])
	rng, re := nativeReplacerFixtureDefinition(p, body[2])
	if tokens == nil || storage == nil || rng == nil {
		return nil
	}
	a, _ := types.Unalias(tokens.Type()).(*types.Array)
	table, _ := ast.Unparen(te).(*ast.CompositeLit)
	if a == nil || table == nil || a.Len() != int64(len(table.Elts)) || a.Len() <= 0 || a.Len() > 64 ||
		!types.Identical(a.Elem(), types.Typ[types.String]) {
		return nil
	}
	var maxToken int64
	for _, cell := range table.Elts {
		v := p.Info.Types[ast.Unparen(cell)].Value
		if v == nil || v.Kind() != constant.String {
			return nil
		}
		n := int64(len(constant.StringVal(v)))
		if n <= 0 || n > 4096 {
			return nil
		}
		maxToken = max(n, maxToken)
	}
	n := nativeReplacerFixtureBuiltin(p, se, "make", 3)
	if n == nil || !types.Identical(storage.Type(), types.NewSlice(types.Typ[types.Uint8])) {
		return nil
	}
	z, zok := nativeReplacerFixtureInteger(p, n.Args[1])
	cap, cok := nativeReplacerFixtureInteger(p, n.Args[2])
	if !zok || !cok || z != 0 || !(maxToken < cap && cap <= 1<<20) {
		return nil
	}
	name, _ := randPkg.Scope().Lookup("Rand").(*types.TypeName)
	ctor := nativeReplacerFixtureRandCall(p, re, randPkg, "New")
	if name == nil || name.IsAlias() || ctor == nil || !types.Identical(rng.Type(), types.NewPointer(name.Type())) {
		return nil
	}
	seed := nativeReplacerFixtureRandCall(p, ctor.Args[0], randPkg, "NewSource")
	if seed == nil {
		return nil
	}
	if _, ok := nativeReplacerFixtureInteger(p, seed.Args[0]); !ok {
		return nil
	}
	loop, _ := body[3].(*ast.ForStmt)
	ret, _ := body[4].(*ast.ReturnStmt)
	if loop == nil || loop.Init != nil || loop.Post != nil || loop.Cond != nil || loop.Body == nil ||
		len(loop.Body.List) != 3 || ret == nil || len(ret.Results) != 1 {
		return nil
	}
	idx, draw := nativeReplacerFixtureDefinition(p, loop.Body.List[0])
	get, _ := ast.Unparen(draw).(*ast.CallExpr)
	if idx == nil || get == nil || !types.Identical(idx.Type(), types.Typ[types.Int]) ||
		get.Ellipsis.IsValid() || len(get.Args) != 1 || !nativeReplacerFixtureLenOf(p, get.Args[0], tokens) {
		return nil
	}
	method, _ := ast.Unparen(get.Fun).(*ast.SelectorExpr)
	if method == nil || !nativeReplacerFixtureReads(p, method.X, rng) ||
		nativeReplacerExactMethod(p, method, randPkg, types.NewPointer(name.Type()), "Intn") == nil {
		return nil
	}
	stop, _ := loop.Body.List[1].(*ast.IfStmt)
	write, _ := loop.Body.List[2].(*ast.AssignStmt)
	if stop == nil || stop.Init != nil || stop.Else != nil || stop.Body == nil || len(stop.Body.List) != 1 ||
		write == nil || write.Tok != token.ASSIGN || len(write.Lhs) != 1 || len(write.Rhs) != 1 ||
		!nativeReplacerFixtureReads(p, write.Lhs[0], storage) {
		return nil
	}
	br, _ := stop.Body.List[0].(*ast.BranchStmt)
	cond, _ := ast.Unparen(stop.Cond).(*ast.BinaryExpr)
	if br == nil || br.Tok != token.BREAK || br.Label != nil || cond == nil || cond.Op != token.GEQ {
		return nil
	}
	limit, ok := nativeReplacerFixtureInteger(p, cond.Y)
	add, _ := ast.Unparen(cond.X).(*ast.BinaryExpr)
	if !ok || limit != cap || add == nil || add.Op != token.ADD || !nativeReplacerFixtureLenOf(p, add.X, storage) {
		return nil
	}
	sz := nativeReplacerFixtureBuiltin(p, add.Y, "len", 1)
	ap := nativeReplacerFixtureBuiltin(p, write.Rhs[0], "append", 2)
	if sz == nil || ap == nil || !ap.Ellipsis.IsValid() || !nativeReplacerFixtureReads(p, ap.Args[0], storage) ||
		!nativeReplacerFixtureIndexed(p, sz.Args[0], tokens, idx) || !nativeReplacerFixtureIndexed(p, ap.Args[1], tokens, idx) {
		return nil
	}
	conv, _ := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if conv == nil || conv.Ellipsis.IsValid() || len(conv.Args) != 1 || !p.Info.Types[conv.Fun].IsType() ||
		!types.Identical(p.Info.TypeOf(conv), types.Typ[types.String]) || !nativeReplacerFixtureReads(p, conv.Args[0], storage) {
		return nil
	}
	// Positive Intn uses the exact immutable dense token table. Each
	// productive step adds at least one byte, and cannot exceed the cap.
	return &nativeSeededTokenFixture{d, tokens, storage, rng, cap, maxToken, cap}
}

func nativeReplacerFixtureDefinition(p *Package, st ast.Stmt) (*types.Var, ast.Expr) {
	a, _ := st.(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
		return nil, nil
	}
	id, _ := ast.Unparen(a.Lhs[0]).(*ast.Ident)
	if id == nil || id.Name == "_" {
		return nil, nil
	}
	v, _ := p.Info.Defs[id].(*types.Var)
	return v, a.Rhs[0]
}

func nativeReplacerFixtureInteger(p *Package, x ast.Expr) (int64, bool) {
	v := p.Info.Types[ast.Unparen(x)].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	n, ok := constant.Int64Val(v)
	return n, ok && -(1<<20) <= n && n <= 1<<20
}

func nativeReplacerFixtureBuiltin(p *Package, x ast.Expr, name string, arity int) *ast.CallExpr {
	n, _ := ast.Unparen(x).(*ast.CallExpr)
	if n == nil || len(n.Args) != arity || n.Ellipsis.IsValid() && name != "append" {
		return nil
	}
	id, _ := ast.Unparen(n.Fun).(*ast.Ident)
	if id == nil || p.Info.Uses[id] != types.Universe.Lookup(name) {
		return nil
	}
	return n
}

func nativeReplacerFixtureRandCall(p *Package, x ast.Expr, stock *types.Package, name string) *ast.CallExpr {
	n, _ := ast.Unparen(x).(*ast.CallExpr)
	if n == nil || n.Ellipsis.IsValid() || len(n.Args) != 1 {
		return nil
	}
	s, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if s == nil || p.Info.Selections[s] != nil {
		return nil
	}
	id, _ := ast.Unparen(s.X).(*ast.Ident)
	if id == nil {
		return nil
	}
	pkg, _ := p.Info.Uses[id].(*types.PkgName)
	f, _ := p.Info.Uses[s.Sel].(*types.Func)
	if pkg == nil || pkg.Imported() != stock || f == nil || f.Pkg() != stock ||
		f.Origin() != f || stock.Scope().Lookup(name) != f {
		return nil
	}
	return n
}

func nativeReplacerFixtureReads(p *Package, x ast.Expr, v *types.Var) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id != nil && p.Info.Uses[id] == v
}

func nativeReplacerFixtureIndexed(p *Package, x ast.Expr, v, i *types.Var) bool {
	idx, _ := ast.Unparen(x).(*ast.IndexExpr)
	return idx != nil && nativeReplacerFixtureReads(p, idx.X, v) && nativeReplacerFixtureReads(p, idx.Index, i)
}

func nativeReplacerFixtureLenOf(p *Package, x ast.Expr, v *types.Var) bool {
	n := nativeReplacerFixtureBuiltin(p, x, "len", 1)
	return n != nil && nativeReplacerFixtureReads(p, n.Args[0], v)
}
