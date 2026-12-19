package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const recursiveIntFeature = "native scalar recursive local recurrence"

// A closed one-argument int recurrence. The two right-hand operands
// of addition are exact self-calls, with strictly decreasing arguments
// or constants already in the base case. The grammar has no captures,
// external effects, evaluation faults or argument writes.
type recursiveIntRecurrence struct {
	threshold int64
	baseParam bool
	baseValue int64
	children  [2]recursiveIntChild
}

type recursiveIntChild struct {
	delta    int64 // positive for n - delta; zero for a base-case constant
	constant int64
}

func recursiveIntConstant(info *types.Info, x ast.Expr) (int64, bool) {
	v := info.Types[x].Value
	if v == nil || v.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(v)
}

func recursiveObject(info *types.Info, x ast.Expr) types.Object {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return nil
	}
	return info.ObjectOf(id)
}

func matchRecursiveInt(info *types.Info, variable *types.Var, lit *ast.FuncLit) *recursiveIntRecurrence {
	sig, ok := info.TypeOf(lit).(*types.Signature)
	if !ok || !types.Identical(variable.Type(), sig) || sig.Variadic() || sig.Params().Len() != 1 ||
		sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int]) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) ||
		len(lit.Body.List) != 2 {
		return nil
	}
	param := sig.Params().At(0)
	if param.Name() == "" || param.Name() == "_" {
		return nil
	}
	base, ok := lit.Body.List[0].(*ast.IfStmt)
	if !ok || base.Init != nil || base.Else != nil || len(base.Body.List) != 1 {
		return nil
	}
	cond, ok := ast.Unparen(base.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.LSS || recursiveObject(info, cond.X) != param {
		return nil
	}
	threshold, ok := recursiveIntConstant(info, cond.Y)
	// If recursion continues, n >= threshold >= 0. Then subtracting any
	// positive signed int cannot wrap, so every descent reaches a base case.
	if !ok || threshold < 0 {
		return nil
	}
	baseReturn, ok := base.Body.List[0].(*ast.ReturnStmt)
	if !ok || len(baseReturn.Results) != 1 {
		return nil
	}
	plan := &recursiveIntRecurrence{threshold: threshold}
	if recursiveObject(info, baseReturn.Results[0]) == param {
		plan.baseParam = true
	} else if value, constant := recursiveIntConstant(info, baseReturn.Results[0]); constant {
		plan.baseValue = value
	} else {
		return nil
	}
	recur, ok := lit.Body.List[1].(*ast.ReturnStmt)
	if !ok || len(recur.Results) != 1 {
		return nil
	}
	sum, ok := ast.Unparen(recur.Results[0]).(*ast.BinaryExpr)
	if !ok || sum.Op != token.ADD {
		return nil
	}
	for i, x := range []ast.Expr{sum.X, sum.Y} {
		call, ok := ast.Unparen(x).(*ast.CallExpr)
		if !ok || call.Ellipsis.IsValid() || len(call.Args) != 1 || recursiveObject(info, call.Fun) != variable {
			return nil
		}
		arg := call.Args[0]
		if v, constant := recursiveIntConstant(info, arg); constant && v < threshold {
			plan.children[i].constant = v
			continue
		}
		diff, ok := ast.Unparen(arg).(*ast.BinaryExpr)
		if !ok || diff.Op != token.SUB || recursiveObject(info, diff.X) != param {
			return nil
		}
		delta, ok := recursiveIntConstant(info, diff.Y)
		if !ok || delta <= 0 {
			return nil
		}
		plan.children[i].delta = delta
	}
	return plan
}

// Preflight before any function emission so earlier functions and other
// selected packages keep the same trap, grouped-builtin and capacity fence.
func (c *Compiler) collectRecursiveIntRecurrences() {
	c.recursiveIntRecurrences = map[*ast.FuncLit]*recursiveIntRecurrence{}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[key] {
			continue
		}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				fn, ok := decl.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Type.TypeParams != nil {
					continue
				}
				fun, ok := p.Info.Defs[fn.Name].(*types.Func)
				if !ok || fun.Type().(*types.Signature).RecvTypeParams().Len() != 0 {
					continue
				}
				for i, decl := range fn.Body.List {
					if i+1 == len(fn.Body.List) {
						break
					}
					v, _, lit := recursiveLocalBinding(p.Info, decl, fn.Body.List[i+1])
					if lit != nil {
						if plan := matchRecursiveInt(p.Info, v, lit); plan != nil {
							c.recursiveIntRecurrences[lit] = plan
						}
					}
				}
			}
		}
	}
}

func recursiveIntLiteral(v int64) string { return fmt.Sprintf("%di64", v) }

func (c recursiveIntChild) child() string {
	if c.delta == 0 {
		return recursiveIntLiteral(c.constant)
	}
	return "n - " + recursiveIntLiteral(c.delta)
}

func (p *recursiveIntRecurrence) emit(symbol string) string {
	base := recursiveIntLiteral(p.baseValue)
	if p.baseParam {
		base = "n"
	}
	// Store the continuation, not source-local callbacks or references.
	// Execute each branch in Go order and join using Go signed wrapping.
	return fmt.Sprintf(`fn %s(first: i64) -> i64 {
    enum Frame { Enter(i64), AfterLeft(i64), AfterRight(i64) }
    let mut work = vec![Frame::Enter(first)];
    let mut value = 0i64;
    while let Some(frame) = work.pop() {
        match frame {
            Frame::Enter(n) if n < %s => value = %s,
            Frame::Enter(n) => {
                work.push(Frame::AfterLeft(n));
                work.push(Frame::Enter(%s));
            }
            Frame::AfterLeft(n) => {
                work.push(Frame::AfterRight(value));
                work.push(Frame::Enter(%s));
            }
            Frame::AfterRight(left) => value = left.wrapping_add(value),
        }
    }
    value
}
`, symbol, recursiveIntLiteral(p.threshold), base, p.children[0].child(), p.children[1].child())
}
