package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

const statefulCounterFeature = "stateful counter factories"

// A single captured Go int, mutated and returned on each invocation. The
// function value, not its environment's integer value, is copied on aliasing.
type counterFactory struct {
	seed, step int64
	op         string
}
type counterPlans struct {
	factories map[*ast.FuncDecl]*counterFactory
	bindings  map[*ast.AssignStmt]counterBinding
	calls     map[*ast.CallExpr]*types.Var
}

type counterBinding struct {
	local   *types.Var
	factory *types.Func
	alias   *types.Var
}

func (b counterBinding) emit(e Emitter) string {
	var rhs string
	if b.factory != nil {
		rhs = e.object(b.factory, b.factory.Name()) + "()"
	} else {
		rhs = e.object(b.alias, b.alias.Name()) + ".clone()"
	}
	return "let " + e.object(b.local, b.local.Name()) + " = " + rhs + ";\n"
}

func (c *Compiler) statefulCounterGraph() bool { return c.counterFactories != nil }

func (c *Compiler) counterProductionFile(p *Package, f *ast.File) bool {
	physical := c.fs.File(f.Pos())
	return p.ForTest == "" && !c.testOnly[p.ImportPath] && physical != nil && !strings.HasSuffix(physical.Name(), "_test.go")
}

func (e Emitter) counterPrintln(call *ast.CallExpr) bool {
	if call.Ellipsis.IsValid() || !e.c.standardFmtErrors {
		return false
	}
	f := e.c.standardImportedFunc(e.p, call)
	if f == nil || f.Pkg().Path() != "fmt" || f != f.Pkg().Scope().Lookup("Println") {
		return false
	}
	sig := f.Type().(*types.Signature)
	return sig.Recv() == nil && sig.Variadic() && sig.Params().Len() == 1 && sig.Results().Len() == 2 &&
		types.Identical(sig.Params().At(0).Type(), types.NewSlice(types.Universe.Lookup("any").Type())) &&
		types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) && goError(sig.Results().At(1).Type())
}

// Only constants with the existing unboxed Println representation may
// accompany a handle. Exclude named values/formatters and other adapters.
func counterPrintConstant(info *types.Info, x ast.Expr) bool {
	tv := info.Types[x]
	b, ok := tv.Type.(*types.Basic)
	if tv.Value == nil || !ok {
		return false
	}
	switch b.Kind() {
	case types.UntypedString, types.String, types.UntypedBool, types.Bool, types.UntypedInt, types.UntypedRune, types.Int:
		return true
	default:
		return false
	}
}

func counterAssignmentTarget(p *Package, x ast.Expr) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	if id.Name == "_" {
		return true
	}
	v, _ := p.Info.ObjectOf(id).(*types.Var)
	return v != nil && v.Parent() != p.Type.Scope() && types.Identical(types.Unalias(v.Type()), types.Typ[types.Int])
}

func intConstAt(info *types.Info, x ast.Expr) (int64, bool) {
	v := info.Types[x].Value
	if v == nil {
		return 0, false
	}
	i := constant.ToInt(v)
	if i.Kind() != constant.Int {
		return 0, false
	}
	return constant.Int64Val(i)
}
func counterSig(t types.Type) bool {
	s, ok := t.(*types.Signature)
	return ok && s.Params().Len() == 0 && s.Results().Len() == 1 && s.Results().At(0).Name() == "" && types.Identical(s.Results().At(0).Type(), types.Typ[types.Int])
}
func matchCounterFactory(p *Package, f *ast.FuncDecl) *counterFactory {
	if f.Recv != nil || f.Type.TypeParams != nil || f.Body == nil || len(f.Body.List) != 2 || f.Name.Name == "_" {
		return nil
	}
	sig := p.Info.Defs[f.Name].Type().(*types.Signature)
	if sig.Params().Len() != 0 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" || !counterSig(sig.Results().At(0).Type()) {
		return nil
	}
	decl, ok := f.Body.List[0].(*ast.AssignStmt)
	if !ok || decl.Tok != token.DEFINE || len(decl.Lhs) != 1 || len(decl.Rhs) != 1 {
		return nil
	}
	id, ok := decl.Lhs[0].(*ast.Ident)
	if !ok {
		return nil
	}
	v, ok := p.Info.Defs[id].(*types.Var)
	if !ok || !types.Identical(v.Type(), types.Typ[types.Int]) {
		return nil
	}
	seed, ok := intConstAt(p.Info, decl.Rhs[0])
	if !ok {
		return nil
	}
	ret, ok := f.Body.List[1].(*ast.ReturnStmt)
	if !ok || len(ret.Results) != 1 {
		return nil
	}
	lit, ok := ast.Unparen(ret.Results[0]).(*ast.FuncLit)
	if !ok || !counterSig(p.Info.TypeOf(lit)) || len(lit.Body.List) != 2 {
		return nil
	}
	captured := func(x ast.Expr) bool { i, ok := ast.Unparen(x).(*ast.Ident); return ok && p.Info.Uses[i] == v }
	plan := &counterFactory{seed: seed, step: 1, op: "wrapping_add"}
	switch s := lit.Body.List[0].(type) {
	case *ast.IncDecStmt:
		if !captured(s.X) {
			return nil
		}
		if s.Tok == token.DEC {
			plan.op = "wrapping_sub"
		}
	case *ast.AssignStmt:
		if len(s.Lhs) != 1 || len(s.Rhs) != 1 || !captured(s.Lhs[0]) || (s.Tok != token.ADD_ASSIGN && s.Tok != token.SUB_ASSIGN) {
			return nil
		}
		if plan.step, ok = intConstAt(p.Info, s.Rhs[0]); !ok {
			return nil
		}
		if s.Tok == token.SUB_ASSIGN {
			plan.op = "wrapping_sub"
		}
	default:
		return nil
	}
	out, ok := lit.Body.List[1].(*ast.ReturnStmt)
	if !ok || len(out.Results) != 1 || !captured(out.Results[0]) {
		return nil
	}
	return plan
}

func (p *counterFactory) emit(f *ast.FuncDecl) string {
	// Go int on the compiler's qualified linux/amd64 target; explicit
	// wrapping is necessary even in Rust debug. Rc copies share the Cell.
	return "pub(crate) fn " + name(f.Name.Name) + "() -> std::rc::Rc<dyn Fn() -> i64> {\n" +
		"let state = std::cell::Cell::new(" + strconv.FormatInt(p.seed, 10) + "i64);\n" +
		"std::rc::Rc::new(move || { let n = state.get()." + p.op + "(" + strconv.FormatInt(p.step, 10) + "i64); state.set(n); n })\n}\n"
}
func (c *Compiler) collectCounterFactories() {
	plans := &counterPlans{
		factories: map[*ast.FuncDecl]*counterFactory{},
		bindings:  map[*ast.AssignStmt]counterBinding{},
		calls:     map[*ast.CallExpr]*types.Var{},
	}
	fns := map[*types.Func]bool{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			if !c.counterProductionFile(p, file) {
				continue
			}
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if !ok {
					continue
				}
				plan := matchCounterFactory(p, f)
				if plan == nil {
					continue
				}
				fn := p.Info.Defs[f.Name].(*types.Func)
				if fn.Exported() {
					e.reject(f.Name, "stateful counter factory must be unexported")
				}
				plans.factories[f] = plan
				fns[fn] = true
			}
		}
	}
	if len(fns) == 0 {
		return
	}
	c.counterFactories = plans
	for _, k := range c.keys() {
		p := c.pkgs[k]
		e := Emitter{c: c, p: p}
		handles := map[*types.Var]bool{}
		allowed := map[*ast.Ident]bool{}
		findHandleCall := func(x ast.Expr) (*ast.CallExpr, *ast.Ident, *types.Var) {
			call, ok := ast.Unparen(x).(*ast.CallExpr)
			if !ok || call.Ellipsis.IsValid() || len(call.Args) != 0 {
				return nil, nil, nil
			}
			id, ok := ast.Unparen(call.Fun).(*ast.Ident)
			if !ok {
				return nil, nil, nil
			}
			v, _ := p.Info.Uses[id].(*types.Var)
			if !handles[v] {
				return nil, nil, nil
			}
			return call, id, v
		}
		allowHandleCall := func(x ast.Expr) bool {
			call, id, v := findHandleCall(x)
			if v == nil {
				return false
			}
			allowed[id] = true
			plans.calls[call] = v
			return true
		}
		for _, file := range p.Files {
			if !c.counterProductionFile(p, file) {
				continue
			}
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if !ok || f.Recv != nil || f.Type.TypeParams != nil || f.Name.Name == "init" || f.Body == nil || plans.factories[f] != nil {
					continue
				}
				// Top-level straight-line local handles only. The check below
				// still visits unsupported contexts, tests, and sibling packages.
				for _, s := range f.Body.List {
					switch a := s.(type) {
					case *ast.AssignStmt:
						if (a.Tok != token.DEFINE && a.Tok != token.ASSIGN) || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
							continue
						}
						if a.Tok == token.DEFINE {
							if id, ok := a.Lhs[0].(*ast.Ident); ok && id.Name != "_" {
								if v, ok := p.Info.Defs[id].(*types.Var); ok {
									b := counterBinding{local: v}
									switch src := ast.Unparen(a.Rhs[0]).(type) {
									case *ast.CallExpr:
										if callee, ok := ast.Unparen(src.Fun).(*ast.Ident); ok && !src.Ellipsis.IsValid() && len(src.Args) == 0 {
											fn, _ := p.Info.Uses[callee].(*types.Func)
											if fns[fn] && counterSig(v.Type()) {
												b.factory = fn
												allowed[callee] = true
											}
										}
									case *ast.Ident:
										from, _ := p.Info.Uses[src].(*types.Var)
										if handles[from] && types.Identical(from.Type(), v.Type()) {
											b.alias = from
											allowed[src] = true
										}
									}
									if b.factory != nil || b.alias != nil {
										handles[v] = true
										plans.bindings[a] = b
										continue
									}
								}
							}
						}
						if counterAssignmentTarget(p, a.Lhs[0]) {
							allowHandleCall(a.Rhs[0])
						}
					case *ast.ExprStmt:
						if allowHandleCall(a.X) {
							continue
						}
						out, ok := ast.Unparen(a.X).(*ast.CallExpr)
						if !ok || !e.counterPrintln(out) {
							continue
						}
						// Println stages every argument before writing. This
						// lane permits only nontrapping scalars and our total
						// handle calls, evaluated left to right.
						all := true
						for _, arg := range out.Args {
							if _, _, v := findHandleCall(arg); v == nil && !counterPrintConstant(p.Info, arg) {
								all = false
								break
							}
						}
						if all {
							for _, arg := range out.Args {
								allowHandleCall(arg)
							}
						}
					}
				}
			}
		}
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				if id, ok := n.(*ast.Ident); ok && !allowed[id] {
					obj := p.Info.Uses[id]
					fn, _ := obj.(*types.Func)
					v, _ := obj.(*types.Var)
					if fns[fn] || handles[v] {
						e.reject(id, "stateful counter factory requires straight-line local fresh bindings, aliases and sequenced direct calls")
					}
				}
				return true
			})
		}
	}
}
