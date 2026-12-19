package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

const (
	maxCPUJobSteps uint64 = 65_536
	maxCPUJobNodes uint64 = 1_024
	maxCPUPoolWork uint64 = 1_048_576
)

// Count all source nodes, including folded constant/shift operands and
// grouping. This also limits recursion depth before the typed body proof.
// A false visitor result prunes the rest of an over-budget subtree.
func cpuJobNodes(root ast.Node) uint64 {
	var n uint64
	ast.Inspect(root, func(x ast.Node) bool {
		if x == nil {
			return false
		}
		if n <= maxCPUJobNodes {
			n++
		}
		return n <= maxCPUJobNodes
	})
	return n
}

func cpuPoolWorkFits(perJob uint64, batches, jobs int) bool {
	if perJob == 0 || perJob > maxCPUJobSteps || batches < 1 || batches > 8 ||
		jobs < 0 || jobs > 128 {
		return false
	}
	return uint64(batches*jobs) <= maxCPUPoolWork/perJob
}

// cpuJobProof certifies bounded, effect-free scalar work. The ordinary
// scalar emitter, not the pool adapter, lowers the accepted function.
type cpuJobProof struct {
	function *types.Func
	maxSteps uint64
}

func exactCPUWord(t types.Type) bool { return types.Identical(t, types.Typ[types.Uint64]) }

func cpuPredicate(t types.Type) bool {
	return t == types.Typ[types.Bool] || t == types.Typ[types.UntypedBool]
}

func cpuJobLiteral(info *types.Info, x ast.Expr, max uint64) (uint64, bool) {
	tv := info.Types[ast.Unparen(x)]
	if tv.Value == nil || tv.Value.Kind() != constant.Int {
		return 0, false
	}
	n, ok := constant.Uint64Val(tv.Value)
	return n, ok && n <= max
}

type cpuJobScope struct {
	info  *types.Info
	words map[*types.Var]bool
	steps map[*types.Var]bool // read-only int induction variables
}

func (s cpuJobScope) expr(x ast.Expr) bool {
	x = ast.Unparen(x)
	tv := s.info.Types[x]
	if tv.Value != nil {
		return (tv.Value.Kind() == constant.Bool && cpuPredicate(tv.Type)) ||
			(tv.Value.Kind() == constant.Int &&
				(exactCPUWord(tv.Type) || tv.Type == types.Typ[types.UntypedInt]))
	}
	switch n := x.(type) {
	case *ast.Ident:
		v, _ := s.info.Uses[n].(*types.Var)
		return s.words[v]
	case *ast.UnaryExpr:
		return (n.Op == token.XOR && exactCPUWord(tv.Type) ||
			n.Op == token.NOT && cpuPredicate(tv.Type)) && s.expr(n.X)
	case *ast.BinaryExpr:
		switch n.Op {
		case token.ADD, token.SUB, token.MUL, token.XOR, token.AND, token.OR, token.AND_NOT:
			return exactCPUWord(tv.Type) && s.expr(n.X) && s.expr(n.Y)
		case token.SHL, token.SHR:
			_, ok := cpuJobLiteral(s.info, n.Y, 63)
			return exactCPUWord(tv.Type) && ok && s.expr(n.X)
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return cpuPredicate(tv.Type) && exactCPUWord(s.info.TypeOf(n.X)) &&
				exactCPUWord(s.info.TypeOf(n.Y)) && s.expr(n.X) && s.expr(n.Y)
		case token.LAND, token.LOR:
			return cpuPredicate(tv.Type) && cpuPredicate(s.info.TypeOf(n.X)) &&
				cpuPredicate(s.info.TypeOf(n.Y)) && s.expr(n.X) && s.expr(n.Y)
		}
	case *ast.CallExpr:
		id, ok := ast.Unparen(n.Fun).(*ast.Ident)
		if !ok || s.info.Uses[id] != types.Universe.Lookup("uint64") ||
			n.Ellipsis.IsValid() || len(n.Args) != 1 || !exactCPUWord(tv.Type) {
			return false
		}
		if s.expr(n.Args[0]) {
			return true
		}
		arg, ok := ast.Unparen(n.Args[0]).(*ast.Ident)
		if !ok {
			return false
		}
		v, _ := s.info.Uses[arg].(*types.Var)
		return s.steps[v]
	}
	return false
}

func (s cpuJobScope) body(list []ast.Stmt, inLoop bool) (uint64, bool) {
	var steps uint64
	for _, st := range list {
		cost := uint64(1)
		switch n := st.(type) {
		case *ast.AssignStmt:
			if len(n.Lhs) != 1 || len(n.Rhs) != 1 || !exactCPUWord(s.info.TypeOf(n.Rhs[0])) || !s.expr(n.Rhs[0]) {
				return 0, false
			}
			cost += cpuJobNodes(n.Rhs[0])
			id, ok := n.Lhs[0].(*ast.Ident)
			if !ok || id.Name == "_" {
				return 0, false
			}
			switch n.Tok {
			case token.DEFINE:
				v, _ := s.info.Defs[id].(*types.Var)
				if v == nil || !exactCPUWord(v.Type()) {
					return 0, false
				}
				s.words[v] = true
			case token.ASSIGN:
				v, _ := s.info.Uses[id].(*types.Var)
				if !s.words[v] {
					return 0, false
				}
			default:
				return 0, false
			}
		case *ast.IfStmt:
			if n.Init != nil || !cpuPredicate(s.info.TypeOf(n.Cond)) || !s.expr(n.Cond) {
				return 0, false
			}
			a, ok := s.body(n.Body.List, inLoop)
			if !ok {
				return 0, false
			}
			var b uint64
			if n.Else != nil {
				alt, block := n.Else.(*ast.BlockStmt)
				if !block {
					return 0, false
				}
				b, ok = s.body(alt.List, inLoop)
				if !ok {
					return 0, false
				}
			}
			cost += cpuJobNodes(n.Cond) + max(a, b)
		case *ast.RangeStmt:
			count, ok := cpuJobLiteral(s.info, n.X, 4_096)
			if !ok || inLoop || n.Value != nil || s.info.TypeOf(n.X) != types.Typ[types.Int] {
				return 0, false
			}
			if n.Key == nil {
				if n.Tok != token.ILLEGAL {
					return 0, false
				}
			} else {
				id, ok := n.Key.(*ast.Ident)
				if !ok || n.Tok != token.DEFINE || id.Name == "_" {
					return 0, false
				}
				v, _ := s.info.Defs[id].(*types.Var)
				if v == nil || v.Type() != types.Typ[types.Int] {
					return 0, false
				}
				s.steps[v] = true
			}
			body, ok := s.body(n.Body.List, true)
			if !ok {
				return 0, false
			}
			cost += cpuJobNodes(n.X) + count*(body+1)
		default:
			// No statement calls, address-taking, goroutines or observable
			// memory; even early returns are excluded from this first proof.
			return 0, false
		}
		if cost > maxCPUJobSteps-steps {
			return 0, false
		}
		steps += cost
	}
	return steps, true
}

func proveBoundedCPUJob(info *types.Info, fn *ast.FuncDecl) (cpuJobProof, bool) {
	if fn.Recv != nil || fn.Body == nil || fn.Type.TypeParams != nil || len(fn.Body.List) == 0 ||
		cpuJobNodes(fn.Body) > maxCPUJobNodes {
		return cpuJobProof{}, false
	}
	obj, ok := info.Defs[fn.Name].(*types.Func)
	if !ok {
		return cpuJobProof{}, false
	}
	sig, ok := obj.Type().(*types.Signature)
	if !ok || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 {
		return cpuJobProof{}, false
	}
	in, out := sig.Params().At(0), sig.Results().At(0)
	if in.Name() == "" || in.Name() == "_" || out.Name() != "" || !exactCPUWord(in.Type()) || !exactCPUWord(out.Type()) {
		return cpuJobProof{}, false
	}
	list := fn.Body.List
	ret, ok := list[len(list)-1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return cpuJobProof{}, false
	}
	s := cpuJobScope{info, map[*types.Var]bool{in: true}, map[*types.Var]bool{}}
	n, ok := s.body(list[:len(list)-1], false)
	if !ok || !exactCPUWord(info.TypeOf(ret.Results[0])) || !s.expr(ret.Results[0]) {
		return cpuJobProof{}, false
	}
	n += 1 + cpuJobNodes(ret.Results[0])
	if n > maxCPUJobSteps {
		return cpuJobProof{}, false
	}
	return cpuJobProof{obj, n}, true
}
