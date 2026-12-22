package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const orderedIntSliceExtremeFeature = "slices.Min/Max over proven nonempty []int"

type orderedIntSliceExtremePlan struct {
	seq      *types.Slice
	selector *ast.Ident
}

func literalNonemptyIntSlice(p *Package, x ast.Expr) bool {
	lit, ok := ast.Unparen(x).(*ast.CompositeLit)
	if !ok || len(lit.Elts) == 0 {
		return false
	}
	t := p.Info.TypeOf(lit)
	seq, _ := types.Unalias(t).(*types.Slice)
	if seq == nil || !types.Identical(seq.Elem(), types.Typ[types.Int]) {
		return false
	}
	for _, elem := range lit.Elts {
		v := p.Info.Types[elem].Value
		if v == nil || v.Kind() != constant.Int {
			return false // No keyed entries or runtime evaluation in the literal.
		}
	}
	return true
}

// A normal Go slice assignment copies the header; rebinding a copy cannot
// change the original variable's length. Its elements may still be changed
// through any view. Addressed header slots or any later header write are
// outside this proof, even inside local closures.
func nonemptyIntSliceLocals(p *Package, body *ast.BlockStmt) map[*types.Var]bool {
	initialized, changed := map[*types.Var]bool{}, map[*types.Var]bool{}
	rebind := func(x ast.Expr) {
		if id, ok := ast.Unparen(x).(*ast.Ident); ok {
			if v, ok := p.Info.ObjectOf(id).(*types.Var); ok {
				changed[v] = true
			}
		}
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch s := n.(type) {
		case *ast.AssignStmt:
			if s.Tok == token.DEFINE && len(s.Lhs) == 1 && len(s.Rhs) == 1 {
				if id, ok := s.Lhs[0].(*ast.Ident); ok {
					if v, ok := p.Info.Defs[id].(*types.Var); ok && literalNonemptyIntSlice(p, s.Rhs[0]) {
						initialized[v] = true
						return true
					}
				}
			}
			for _, lhs := range s.Lhs {
				rebind(lhs)
			}
		case *ast.RangeStmt:
			if s.Tok == token.ASSIGN {
				rebind(s.Key)
				rebind(s.Value)
			}
		case *ast.UnaryExpr:
			if s.Op == token.AND {
				rebind(s.X)
			}
		}
		return true
	})
	for v := range changed {
		delete(initialized, v)
	}
	return initialized
}

func (c *Compiler) admittedIntSliceExtreme(p *Package, call *ast.CallExpr, locals map[*types.Var]bool) *orderedIntSliceExtremePlan {
	id := c.exactImportedGenericArity(p, call, "slices", "Min", 1)
	if id == nil {
		id = c.exactImportedGenericArity(p, call, "slices", "Max", 1)
	}
	if id == nil {
		return nil
	}
	ins := p.Info.Instances[id]
	if ins.TypeArgs.Len() != 2 {
		return nil
	}
	seq, _ := types.Unalias(ins.TypeArgs.At(0)).(*types.Slice)
	word := types.Typ[types.Int]
	arg := call.Args[0]
	if seq == nil || !types.Identical(seq.Elem(), word) || !types.Identical(ins.TypeArgs.At(1), word) ||
		!types.Identical(p.Info.TypeOf(arg), seq) {
		return nil
	}
	sig, _ := ins.Type.(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), seq) || !types.Identical(sig.Results().At(0).Type(), word) {
		return nil
	}
	if !literalNonemptyIntSlice(p, arg) {
		name, _ := ast.Unparen(arg).(*ast.Ident)
		if name == nil {
			return nil
		}
		v, _ := p.Info.ObjectOf(name).(*types.Var)
		if !locals[v] {
			return nil
		}
	}
	return &orderedIntSliceExtremePlan{seq: seq, selector: id}
}

func (c *Compiler) collectOrderedIntSliceExtremeCalls() {
	if !c.standardOrderedSlices || c.pkgs["slices"] != nil {
		return
	}
	for _, path := range c.keys() {
		p := c.pkgs[path]
		e := Emitter{c: c, p: p}
		for _, f := range p.Files {
			physical := c.fs.File(f.Pos())
			if physical == nil {
				continue
			}
			for _, d := range f.Decls {
				fn, ok := d.(*ast.FuncDecl)
				if !ok || fn.Body == nil || fn.Recv != nil || fn.Type.TypeParams != nil {
					continue
				}
				obj, _ := p.Info.Defs[fn.Name].(*types.Func)
				if obj == nil {
					continue
				}
				if strings.HasSuffix(physical.Name(), "_test.go") {
					if _, selected := c.testExamples[obj]; !selected {
						continue
					}
				}
				locals := nonemptyIntSliceLocals(p, fn.Body)
				ast.Inspect(fn.Body, func(n ast.Node) bool {
					if _, literal := n.(*ast.FuncLit); literal {
						return false
					}
					if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
						return false
					}
					if call, ok := n.(*ast.CallExpr); ok {
						if plan := c.admittedIntSliceExtreme(p, call, locals); plan != nil {
							if c.orderedIntSliceExtremeCalls == nil {
								c.orderedIntSliceExtremeCalls = make(map[*ast.CallExpr]*orderedIntSliceExtremePlan)
							}
							c.orderedIntSliceExtremeCalls[call] = plan
						}
					}
					return true
				})
			}
		}
	}
	if len(c.orderedIntSliceExtremeCalls) != 0 && !c.orderedSliceReadOrder {
		c.orderedSliceReadOrder = true
		c.collectOrderedSliceCallees()
	}
}

func (e Emitter) orderedIntSliceExtremeCall(call *ast.CallExpr) string {
	plan := e.c.orderedIntSliceExtremeCalls[call]
	if plan == nil {
		return ""
	}
	if !e.c.orderedSliceReadOrder || e.genericName != "" || e.sliceType(plan.seq, call) == nil {
		e.reject(call, orderedIntSliceExtremeFeature+" requires a checked ordinary call")
	}
	e.checkSiblingTrapOrder(call.Args, orderedIntSliceExtremeFeature+" arguments mix calls with potentially trapping operands")
	method := "min"
	if plan.selector.Name == "Max" {
		method = "max"
	}
	e.c.usesOrderedIntSliceExtreme = true
	return "{ let _g_slice_extreme_window = " + e.eval(call.Args[0], plan.seq) +
		"; _g_slice_extreme_window.with_values(|items| items[1..].iter().fold(items[0], |out, &item| out." +
		method + "(item))) }"
}
