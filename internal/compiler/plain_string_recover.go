package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

type plainStringRecoverPlan struct {
	entry  *ast.DeferStmt
	main   *ast.FuncDecl
	args   []ast.Expr
	bound  types.Object
	panics map[*ast.CallExpr]bool
}

// Recovering the actual builtin string payload is a narrow, whole-command
// proof. Do not consume a host Rust panic, use a textual surrogate for an
// arbitrary Go payload, or skip side effects before the panic.
func (c *Compiler) collectPlainStringRecover() {
	if len(c.pkgs) != 1 {
		return
	}
	for _, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[p.ImportPath] {
			return
		}
		e := Emitter{c: c, p: p}
		var root *ast.FuncDecl
		fn := make(map[*types.Func]*ast.FuncDecl)
		for _, file := range p.Files {
			physical := c.fs.File(file.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				return
			}
			for _, group := range file.Comments {
				for _, comment := range group.List {
					if strings.HasPrefix(comment.Text, "//go:") || strings.HasPrefix(comment.Text, "// +build") {
						return
					}
				}
			}
			for _, raw := range file.Decls {
				switch d := raw.(type) {
				case *ast.GenDecl:
					if d.Tok != token.IMPORT {
						return
					}
					for _, raw := range d.Specs {
						spec := raw.(*ast.ImportSpec)
						path, err := strconv.Unquote(spec.Path.Value)
						if err != nil || path != "fmt" {
							return
						}
					}
				case *ast.FuncDecl:
					obj, ok := p.Info.Defs[d.Name].(*types.Func)
					if !ok || d.Body == nil || d.Recv != nil || d.Name.Name == "init" || d.Name.Name == "_" {
						return
					}
					sig := obj.Type().(*types.Signature)
					if sig.TypeParams().Len() != 0 || sig.Results().Len() != 0 || sig.Variadic() {
						return
					}
					for i := 0; i < sig.Params().Len(); i++ {
						v := sig.Params().At(i)
						if v.Name() == "" || v.Name() == "_" ||
							!types.Identical(v.Type(), types.Typ[types.String]) && !types.Identical(v.Type(), types.Typ[types.Bool]) {
							return
						}
					}
					if d.Name.Name == "main" {
						root = d
					}
					fn[obj] = d
				default:
					return
				}
			}
		}
		plan := e.directPlainStringRecover(root)
		if plan == nil {
			return
		}
		const (
			visiting = 1
			visited  = 2
		)
		state := make(map[*ast.FuncDecl]int)
		var check func(*types.Func, *ast.FuncDecl) bool
		check = func(obj *types.Func, d *ast.FuncDecl) bool {
			switch state[d] {
			case visiting:
				return false
			case visited:
				return true
			}
			state[d] = visiting
			param := make(map[types.Object]bool)
			params := obj.Type().(*types.Signature).Params()
			for i := 0; i < params.Len(); i++ {
				param[params.At(i)] = true
			}
			operand := func(x ast.Expr, k constant.Kind) bool {
				if tv := p.Info.Types[x]; tv.Value != nil {
					return tv.Value.Kind() == k &&
						(types.Identical(tv.Type, types.Typ[types.String]) || types.Identical(tv.Type, types.Typ[types.UntypedString]) ||
							types.Identical(tv.Type, types.Typ[types.Bool]) || types.Identical(tv.Type, types.Typ[types.UntypedBool]))
				}
				id, ok := ast.Unparen(x).(*ast.Ident)
				if !ok || !param[p.Info.ObjectOf(id)] {
					return false
				}
				t := p.Info.TypeOf(x)
				return k == constant.String && types.Identical(t, types.Typ[types.String]) ||
					k == constant.Bool && types.Identical(t, types.Typ[types.Bool])
			}
			var body func([]ast.Stmt) bool
			body = func(list []ast.Stmt) bool {
				for _, s := range list {
					if s == plan.entry {
						continue
					}
					switch v := s.(type) {
					case *ast.BlockStmt:
						if !body(v.List) {
							return false
						}
					case *ast.IfStmt:
						if v.Init != nil || !operand(v.Cond, constant.Bool) || !body(v.Body.List) ||
							v.Else != nil && !body([]ast.Stmt{v.Else}) {
							return false
						}
					case *ast.ReturnStmt:
						if len(v.Results) != 0 {
							return false
						}
					case *ast.ExprStmt:
						call, ok := ast.Unparen(v.X).(*ast.CallExpr)
						if !ok || call.Ellipsis.IsValid() {
							return false
						}
						if e.recoverBuiltin(call, "panic", 1) {
							if !operand(call.Args[0], constant.String) {
								return false
							}
							plan.panics[call] = true
						} else if e.plainRecoverPrintln(call) {
							for _, a := range call.Args {
								if !operand(a, constant.String) && !operand(a, constant.Bool) {
									return false
								}
							}
						} else {
							id, ok := call.Fun.(*ast.Ident)
							if !ok {
								return false
							}
							target, _ := p.Info.ObjectOf(id).(*types.Func)
							child := fn[target]
							if child == nil || child == root {
								return false
							}
							wants := target.Type().(*types.Signature).Params()
							if len(call.Args) != wants.Len() {
								return false
							}
							for i, a := range call.Args {
								k := constant.String
								if types.Identical(wants.At(i).Type(), types.Typ[types.Bool]) {
									k = constant.Bool
								}
								if !operand(a, k) {
									return false
								}
							}
							if !check(target, child) {
								return false
							}
						}
					default:
						return false
					}
				}
				return true
			}
			if !body(d.Body.List) {
				return false
			}
			state[d] = visited
			return true
		}
		// Every emitted function is proved, even when currently uncalled. The
		// named-payload and terminal-Errorf modes cannot enter this graph.
		for obj, d := range fn {
			if !check(obj, d) {
				return
			}
		}
		c.plainStringRecover = plan
		e.markTypedPanic()
	}
}

func (e Emitter) plainRecoverPrintln(call *ast.CallExpr) bool {
	if call == nil || call.Ellipsis.IsValid() {
		return false
	}
	sel, ok := call.Fun.(*ast.SelectorExpr)
	if !ok {
		return false
	}
	id, ok := sel.X.(*ast.Ident)
	if !ok {
		return false
	}
	p, _ := e.p.Info.ObjectOf(id).(*types.PkgName)
	f, _ := e.p.Info.ObjectOf(sel.Sel).(*types.Func)
	return p != nil && p.Imported().Path() == "fmt" && f != nil && f == p.Imported().Scope().Lookup("Println")
}

func (e Emitter) directPlainStringRecover(root *ast.FuncDecl) *plainStringRecoverPlan {
	entry, body, bound := e.directPlainStringRecoverProbe(root)
	if body == nil || len(body.List) != 1 {
		return nil
	}
	s, ok := body.List[0].(*ast.ExprStmt)
	if !ok {
		return nil
	}
	show, _ := ast.Unparen(s.X).(*ast.CallExpr)
	if !e.plainRecoverPrintln(show) {
		return nil
	}
	for _, a := range show.Args {
		if e.recoverRef(a, bound) {
			continue
		}
		if tv := e.p.Info.Types[a]; tv.Value == nil || tv.Value.Kind() != constant.String ||
			!types.Identical(tv.Type, types.Typ[types.String]) && !types.Identical(tv.Type, types.Typ[types.UntypedString]) {
			return nil
		}
	}
	return &plainStringRecoverPlan{entry: entry, main: root, args: show.Args, bound: bound, panics: make(map[*ast.CallExpr]bool)}
}

func (e Emitter) directPlainStringRecoverProbe(root *ast.FuncDecl) (*ast.DeferStmt, *ast.BlockStmt, types.Object) {
	if root == nil || root.Body == nil || len(root.Body.List) == 0 {
		return nil, nil, nil
	}
	d, ok := root.Body.List[0].(*ast.DeferStmt)
	if !ok || len(d.Call.Args) != 0 || d.Call.Ellipsis.IsValid() {
		return nil, nil, nil
	}
	lit, ok := ast.Unparen(d.Call.Fun).(*ast.FuncLit)
	if !ok || len(lit.Type.Params.List) != 0 ||
		lit.Type.Results != nil && len(lit.Type.Results.List) != 0 || len(lit.Body.List) != 1 {
		return nil, nil, nil
	}
	probe, ok := lit.Body.List[0].(*ast.IfStmt)
	if !ok || probe.Else != nil {
		return nil, nil, nil
	}
	init, ok := probe.Init.(*ast.AssignStmt)
	if !ok || init.Tok != token.DEFINE || len(init.Lhs) != 1 || len(init.Rhs) != 1 {
		return nil, nil, nil
	}
	bind, ok := init.Lhs[0].(*ast.Ident)
	call, _ := ast.Unparen(init.Rhs[0]).(*ast.CallExpr)
	if !ok || bind.Name == "_" || !e.recoverBuiltin(call, "recover", 0) {
		return nil, nil, nil
	}
	bound := e.p.Info.Defs[bind]
	test, ok := ast.Unparen(probe.Cond).(*ast.BinaryExpr)
	if !ok || test.Op != token.NEQ || !(e.recoverRef(test.X, bound) && e.nilLiteral(test.Y) ||
		e.recoverRef(test.Y, bound) && e.nilLiteral(test.X)) {
		return nil, nil, nil
	}
	return d, probe.Body, bound
}

func (e Emitter) plainStringRecoverBody(code string, plan *plainStringRecoverPlan) string {
	var args []string
	for _, a := range plan.args {
		if e.recoverRef(a, plan.bound) {
			args = append(args, "crate::go_string::Str::new(&_g_panic_string.bytes)")
		} else {
			args = append(args, e.eval(a, nil))
		}
	}
	return plainStringCatchBody(code, "crate::go_string::line(&["+strings.Join(args, ", ")+"])")
}

func plainStringCatchBody(code, observer string) string {
	return "let _g_caught = std::panic::catch_unwind(std::panic::AssertUnwindSafe(|| {\n" + code +
		"}));\nif let Err(_g_payload) = _g_caught {\n" +
		"match _g_payload.downcast::<crate::go_typed_panic::BuiltinStringPanic>() {\n" +
		"Ok(_g_panic_string) => " + observer + ",\n" +
		"Err(_g_original_payload) => std::panic::resume_unwind(_g_original_payload),\n" +
		"}\n}\n"
}

const plainStringRecoverRuntime = `
pub(crate) struct BuiltinStringPanic {
    pub(crate) bytes: Vec<u8>,
}

pub(crate) fn panic_builtin_str(value: Str) -> ! {
    std::panic::resume_unwind(Box::new(BuiltinStringPanic { bytes: value.bytes().to_vec() }))
}
`
