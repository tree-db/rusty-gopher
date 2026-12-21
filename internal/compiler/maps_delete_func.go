package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const mapsDeleteFuncFeature = "total maps.DeleteFunc on exact map[string]int"

type mapDeleteFuncPlan struct {
	id         *ast.Ident
	header     *types.Map
	key, value *types.Var
	result     ast.Expr
}

func mapDeleteScalarKind(t types.Type) types.BasicKind {
	if t == nil {
		return types.Invalid
	}
	b, _ := types.Unalias(t).(*types.Basic)
	if b == nil {
		return types.Invalid
	}
	switch b.Kind() {
	case types.String, types.UntypedString:
		return types.String
	case types.Int, types.UntypedInt:
		return types.Int
	case types.Bool, types.UntypedBool:
		return types.Bool
	}
	return types.Invalid
}

// Total on all allowed builtin inputs and closed over just its two
// parameters. In particular no calls, free reads, dereferences, captures,
// updates, or unproved divisors can observe the map's traversal order.
func mapDeleteTotalExpr(p *Package, e ast.Expr, key, value *types.Var, budget *int) bool {
	if e == nil || *budget <= 0 {
		return false
	}
	*budget -= 1
	e = ast.Unparen(e)
	here := mapDeleteScalarKind(p.Info.TypeOf(e))
	if here == types.Invalid {
		return false
	}
	switch n := e.(type) {
	case *ast.BasicLit:
		return p.Info.Types[n].Value != nil
	case *ast.Ident:
		obj := p.Info.ObjectOf(n)
		_, constantName := obj.(*types.Const)
		return obj == key || obj == value || constantName
	case *ast.UnaryExpr:
		checked := n.Op == token.NOT && here == types.Bool ||
			(n.Op == token.ADD || n.Op == token.SUB) && here == types.Int && p.Info.Types[n].Value != nil
		return checked && mapDeleteTotalExpr(p, n.X, key, value, budget)
	case *ast.BinaryExpr:
		l := mapDeleteScalarKind(p.Info.TypeOf(n.X))
		r := mapDeleteScalarKind(p.Info.TypeOf(n.Y))
		if l == types.Invalid || l != r {
			return false
		}
		switch n.Op {
		case token.LAND, token.LOR:
			if l != types.Bool || here != types.Bool {
				return false
			}
		case token.EQL, token.NEQ:
			if here != types.Bool {
				return false
			}
		case token.LSS, token.LEQ, token.GTR, token.GEQ:
			if (l != types.Int && l != types.String) || here != types.Bool {
				return false
			}
		case token.REM:
			d := p.Info.Types[ast.Unparen(n.Y)].Value
			if l != types.Int || here != types.Int || d == nil || d.Kind() != constant.Int || constant.Sign(d) <= 0 {
				return false
			}
		default:
			return false
		}
		return mapDeleteTotalExpr(p, n.X, key, value, budget) && mapDeleteTotalExpr(p, n.Y, key, value, budget)
	}
	return false
}

func localMapDeleteHeader(p *Package, e ast.Expr) *types.Var {
	id, ok := ast.Unparen(e).(*ast.Ident)
	if !ok {
		return nil
	}
	v, _ := p.Info.ObjectOf(id).(*types.Var)
	if v == nil || v.Pkg() != p.Type || v.Parent() == nil || v.Parent() == p.Type.Scope() ||
		printStringIntMap(v.Type()) == nil {
		return nil
	}
	return v
}

func (c *Compiler) exactMapsDeleteFunc(p *Package, call *ast.CallExpr) *mapDeleteFuncPlan {
	id := c.exactImportedGenericArity(p, call, "maps", "DeleteFunc", 2)
	if id == nil || c.pkgs["maps"] != nil {
		return nil
	}
	inst, ok := p.Info.Instances[id]
	if !ok || inst.TypeArgs.Len() != 3 || call.Ellipsis.IsValid() {
		return nil
	}
	seq := printStringIntMap(inst.TypeArgs.At(0))
	if seq == nil || !types.Identical(inst.TypeArgs.At(1), types.Typ[types.String]) ||
		!types.Identical(inst.TypeArgs.At(2), types.Typ[types.Int]) {
		return nil
	}
	if v := localMapDeleteHeader(p, call.Args[0]); v == nil || !types.Identical(v.Type(), seq) {
		return nil
	}
	lit, ok := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	if !ok || len(lit.Body.List) != 1 {
		return nil
	}
	sig, _ := p.Info.TypeOf(lit).(*types.Signature)
	if sig == nil || sig.Variadic() || sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		sig.Results().At(0).Name() != "" || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.Bool]) {
		return nil
	}
	key, value := sig.Params().At(0), sig.Params().At(1)
	if key.Name() == "" || key.Name() == "_" || value.Name() == "" || value.Name() == "_" ||
		!types.Identical(key.Type(), types.Typ[types.String]) || !types.Identical(value.Type(), types.Typ[types.Int]) {
		return nil
	}
	ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
	budget := 48
	if !ok || len(ret.Results) != 1 || mapDeleteScalarKind(p.Info.TypeOf(ret.Results[0])) != types.Bool ||
		!mapDeleteTotalExpr(p, ret.Results[0], key, value, &budget) {
		return nil
	}
	return &mapDeleteFuncPlan{id: id, header: seq, key: key, value: value, result: ret.Results[0]}
}

// Keep this proof on top-level synchronous expression statements. A selected
// Example can use the same existing map formatter only over a local header
// already seen at one of these exact typed call sites in this function.
func (c *Compiler) collectMapsDeleteFunc() {
	if c.pkgs["maps"] != nil {
		return
	}
	for _, path := range c.keys() {
		p := c.pkgs[path]
		usesMaps := false
		for _, imp := range p.Type.Imports() {
			usesMaps = usesMaps || imp.Path() == "maps"
		}
		if !usesMaps {
			continue
		}
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			isTest := physical != nil && strings.HasSuffix(physical.Name(), "_test.go")
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if !ok || f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || f.Name.Name == "init" {
					continue
				}
				fn, _ := p.Info.Defs[f.Name].(*types.Func)
				_, example := c.testExamples[fn]
				example = example && c.stdoutExampleSelection && isTest
				if !example && (p.ForTest != "" || c.testOnly[path] || isTest) {
					continue
				}
				seen := map[*types.Var]bool{}
				for _, stmt := range f.Body.List {
					s, ok := stmt.(*ast.ExprStmt)
					if !ok {
						continue
					}
					call, ok := ast.Unparen(s.X).(*ast.CallExpr)
					if !ok {
						continue
					}
					if plan := c.exactMapsDeleteFunc(p, call); plan != nil {
						if c.mapsDeleteFuncCalls == nil {
							c.mapsDeleteFuncCalls = map[*ast.CallExpr]*mapDeleteFuncPlan{}
						}
						c.mapsDeleteFuncCalls[call] = plan
						seen[localMapDeleteHeader(p, call.Args[0])] = true
					} else if example && len(call.Args) == 1 && !call.Ellipsis.IsValid() &&
						seen[localMapDeleteHeader(p, call.Args[0])] && c.standardFmtErrors && c.pkgs["fmt"] == nil &&
						plainPrintlnIdentity(c.standardImportedFunc(p, call)) {
						if c.mapsDeleteExamplePrints == nil {
							c.mapsDeleteExamplePrints = map[*ast.CallExpr]bool{}
						}
						c.mapsDeleteExamplePrints[call] = true
					}
				}
			}
		}
	}
}

func (e Emitter) emitMapDeleteFuncStatement(s *ast.ExprStmt) string {
	call, ok := ast.Unparen(s.X).(*ast.CallExpr)
	if !ok {
		return ""
	}
	if q := e.c.mapsDeleteFuncCalls[call]; q != nil {
		if e.genericName != "" || !e.production() && !e.example {
			e.reject(s, mapsDeleteFuncFeature+" requires a proved ordinary statement")
		}
		e.checkSiblingTrapOrder(call.Args, mapsDeleteFuncFeature+" mixes calls with potentially trapping operands")
		if e.mapType(q.header, call) == nil {
			e.reject(call, mapsDeleteFuncFeature+" lost its checked map type")
		}
		e.c.usesMapsDeleteFunc = true
		return "{ let _g_delete_func_map = " + e.eval(call.Args[0], q.header) +
			"; _g_delete_func_map.delete_matching(|" + e.object(q.key, q.key.Name()) + ", " +
			e.object(q.value, q.value.Name()) + "| " + e.eval(q.result, types.Typ[types.Bool]) + "); }\n"
	}
	if e.example && e.c.mapsDeleteExamplePrints[call] {
		e.c.usesMapDisplay = true
		return "{ let _g_delete_print_map = " + e.eval(call.Args[0], nil) +
			"; let mut _g_delete_print_bytes = Vec::<u8>::new(); _g_delete_print_map.append_print_map(&mut _g_delete_print_bytes);" +
			" _g_delete_print_bytes.push(b'\\n'); crate::go_example::append(&_g_delete_print_bytes); }\n"
	}
	return ""
}

const mapsDeleteFuncRuntime = `
impl Map<crate::go_string::Str, i64> {
    pub(crate) fn delete_matching(&self, pred: impl Fn(crate::go_string::Str, i64) -> bool) {
        if let Some(backing) = &self.0 {
            // The typed callback cannot observe the map or the visit order.
            // Retain mutates the shared header's backing rather than replacing it.
            backing.borrow_mut().retain(|key, value| !pred(key.clone(), *value));
        }
    }
}
`
