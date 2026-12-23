package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Bounded fresh-byte fixture effect, for use only with an independently
// checked native original-root initializer and authentic private Rand.
type nativeReplacerByteFill struct {
	body   *ast.BlockStmt
	buffer *types.Var
	random *types.Var
	length int64
}

func nativeDiscardedByteFill(p *Package, body *ast.BlockStmt, stockRand *types.Package) *nativeReplacerByteFill {
	if p == nil || p.Info == nil || body == nil || (len(body.List) != 3 && len(body.List) != 4) {
		return nil
	}
	buf, be := nativeReplacerFixtureDefinition(p, body.List[0])
	makeCall := nativeReplacerFixtureBuiltin(p, be, "make", 2)
	if buf == nil || makeCall == nil || !types.Identical(buf.Type(), types.NewSlice(types.Typ[types.Uint8])) {
		return nil
	}
	length, small := nativeReplacerFixtureInteger(p, makeCall.Args[1])
	if !small || length <= 0 || length > 1<<20 {
		return nil
	}
	var rng *types.Var
	var randType *types.Pointer
	at := 1
	if len(body.List) == 4 {
		if stockRand == nil || stockRand.Path() != "math/rand" {
			return nil
		}
		var e ast.Expr
		rng, e = nativeReplacerFixtureDefinition(p, body.List[1])
		ctor := nativeReplacerFixtureRandCall(p, e, stockRand, "New")
		name, _ := stockRand.Scope().Lookup("Rand").(*types.TypeName)
		if rng == nil || ctor == nil || name == nil || name.IsAlias() {
			return nil
		}
		randType = types.NewPointer(name.Type())
		seed := nativeReplacerFixtureRandCall(p, ctor.Args[0], stockRand, "NewSource")
		if !types.Identical(rng.Type(), randType) || seed == nil {
			return nil
		}
		if _, ok := nativeReplacerFixtureInteger(p, seed.Args[0]); !ok {
			return nil
		}
		at++
	}
	loop, _ := body.List[at].(*ast.RangeStmt)
	ret, _ := body.List[at+1].(*ast.ReturnStmt)
	if loop == nil || loop.Tok != token.DEFINE || loop.Key == nil || loop.Value != nil ||
		loop.Body == nil || len(loop.Body.List) != 1 || !nativeReplacerFixtureReads(p, loop.X, buf) ||
		ret == nil || len(ret.Results) != 1 {
		return nil
	}
	key, _ := ast.Unparen(loop.Key).(*ast.Ident)
	if key == nil {
		return nil
	}
	i, _ := p.Info.Defs[key].(*types.Var)
	if i == nil || !types.Identical(i.Type(), types.Typ[types.Int]) {
		return nil
	}
	result, _ := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
	if result == nil || result.Ellipsis.IsValid() || len(result.Args) != 1 ||
		!p.Info.Types[result.Fun].IsType() || !types.Identical(p.Info.TypeOf(result), types.Typ[types.String]) ||
		!nativeReplacerFixtureReads(p, result.Args[0], buf) {
		return nil
	}
	storeByte := func(stmt ast.Stmt) bool {
		a, _ := stmt.(*ast.AssignStmt)
		if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
			!nativeReplacerFixtureIndexed(p, a.Lhs[0], buf, i) {
			return false
		}
		k, ok := nativeReplacerFixtureInteger(p, a.Rhs[0])
		return ok && 0 <= k && k <= 255
	}
	callIntn := func(e ast.Expr) bool {
		call, _ := ast.Unparen(e).(*ast.CallExpr)
		if rng == nil || randType == nil || call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() {
			return false
		}
		s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		n, nOK := nativeReplacerFixtureInteger(p, call.Args[0])
		return s != nil && nOK && 0 < n && n <= 256 && nativeReplacerFixtureReads(p, s.X, rng) &&
			nativeReplacerExactMethod(p, s, stockRand, randType, "Intn") != nil
	}
	switch action := loop.Body.List[0].(type) {
	case *ast.AssignStmt:
		if rng != nil || !storeByte(action) {
			return nil
		}
	case *ast.IfStmt:
		other, _ := action.Else.(*ast.BlockStmt)
		eq, _ := ast.Unparen(action.Cond).(*ast.BinaryExpr)
		if action.Init != nil || action.Body == nil || len(action.Body.List) != 1 ||
			other == nil || len(other.List) != 1 || eq == nil || eq.Op != token.EQL ||
			!callIntn(eq.X) || !storeByte(action.Body.List[0]) || !storeByte(other.List[0]) {
			return nil
		}
		if k, ok := nativeReplacerFixtureInteger(p, eq.Y); !ok || k < 0 {
			return nil
		}
	case *ast.SwitchStmt:
		if action.Init != nil || action.Tag == nil || !callIntn(action.Tag) ||
			action.Body == nil || len(action.Body.List) != 3 {
			return nil
		}
		first, _ := action.Body.List[0].(*ast.CaseClause)
		second, _ := action.Body.List[1].(*ast.CaseClause)
		def, _ := action.Body.List[2].(*ast.CaseClause)
		if first == nil || second == nil || def == nil ||
			len(first.List) != 1 || len(first.Body) != 1 || len(second.List) != 1 ||
			len(second.Body) != 2 || len(def.List) != 0 || len(def.Body) != 1 ||
			!storeByte(first.Body[0]) || !storeByte(def.Body[0]) {
			return nil
		}
		f0, a := nativeReplacerFixtureInteger(p, first.List[0])
		f1, b := nativeReplacerFixtureInteger(p, second.List[0])
		if !a || !b || f0 == f1 || !nativeGuardedFixtureCopy(p, second.Body[0], buf, i) {
			return nil
		}
		fall, _ := second.Body[1].(*ast.BranchStmt)
		if fall == nil || fall.Tok != token.FALLTHROUGH || fall.Label != nil {
			return nil
		}
	default:
		return nil
	}
	return &nativeReplacerByteFill{body, buf, rng, length}
}

func nativeGuardedFixtureCopy(p *Package, stmt ast.Stmt, buf, index *types.Var) bool {
	check, _ := stmt.(*ast.IfStmt)
	if check == nil || check.Init != nil || check.Else != nil || check.Body == nil || len(check.Body.List) != 2 {
		return false
	}
	cond, _ := ast.Unparen(check.Cond).(*ast.BinaryExpr)
	if cond == nil || cond.Op != token.LAND {
		return false
	}
	lo, _ := ast.Unparen(cond.X).(*ast.BinaryExpr)
	eq, _ := ast.Unparen(cond.Y).(*ast.BinaryExpr)
	if lo == nil || eq == nil || lo.Op != token.GTR || eq.Op != token.EQL ||
		!nativeReplacerFixtureReads(p, lo.X, index) {
		return false
	}
	constZero, zeroOK := nativeReplacerFixtureInteger(p, lo.Y)
	char, charOK := nativeReplacerFixtureInteger(p, eq.Y)
	prev, _ := ast.Unparen(eq.X).(*ast.IndexExpr)
	if !zeroOK || constZero != 0 || !charOK || char < 0 || char > 255 ||
		prev == nil || !nativeReplacerFixtureReads(p, prev.X, buf) || !nativeFixturePrevious(p, prev.Index, index) {
		return false
	}
	write, _ := check.Body.List[0].(*ast.ExprStmt)
	stop, _ := check.Body.List[1].(*ast.BranchStmt)
	if write == nil || stop == nil || stop.Tok != token.BREAK || stop.Label != nil {
		return false
	}
	copy := nativeReplacerFixtureBuiltin(p, write.X, "copy", 2)
	if copy == nil {
		return false
	}
	dst, _ := ast.Unparen(copy.Args[0]).(*ast.SliceExpr)
	v := p.Info.Types[ast.Unparen(copy.Args[1])].Value
	return dst != nil && dst.Low != nil && dst.High == nil && dst.Max == nil && !dst.Slice3 &&
		nativeReplacerFixtureReads(p, dst.X, buf) && nativeFixturePrevious(p, dst.Low, index) &&
		v != nil && v.Kind() == constant.String && len(constant.StringVal(v)) <= 8
}

func nativeFixturePrevious(p *Package, e ast.Expr, index *types.Var) bool {
	x, _ := ast.Unparen(e).(*ast.BinaryExpr)
	if x == nil || x.Op != token.SUB || !nativeReplacerFixtureReads(p, x.X, index) {
		return false
	}
	k, ok := nativeReplacerFixtureInteger(p, x.Y)
	return ok && k == 1
}
