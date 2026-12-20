package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// orderedScalarCommand proves a closed, single-threaded command before
// admitting private mixed scalar package mutation or terminal text panic.
type orderedScalarCommand struct {
	slots      map[*types.Var]bool
	increments map[*ast.IncDecStmt]*types.Var
	appends    map[*ast.AssignStmt]orderedScalarAppend
}
type orderedScalarAppend struct {
	slot *types.Var
	text string
}

func (c *Compiler) planOrderedScalarCommand() {
	if len(c.pkgs) != 1 || c.stdlibCallAudit != nil || c.heapProfileName != "" ||
		len(c.defaultIntPackageSlots) != 0 || !c.literalNumericProfile() {
		return
	}
	for _, p := range c.pkgs {
		if p.Name != "main" || len(p.Info.InitOrder) != 0 {
			return
		}
		info := p.Info
		slots := make(map[*types.Var]bool)
		incs := make(map[*ast.IncDecStmt]*types.Var)
		appends := make(map[*ast.AssignStmt]orderedScalarAppend)
		panics := make(map[*ast.CallExpr]string)
		funcs := make(map[*types.Func]*ast.FuncDecl)
		attached := make(map[*ast.Comment]bool)
		var entry *types.Func
		hasInt, hasString := false, false
		scalar := func(t types.Type) bool {
			return t != nil && (types.Identical(t, types.Typ[types.Int]) ||
				types.Identical(t, types.Typ[types.String]) || types.Identical(t, types.Typ[types.Bool]))
		}
		for _, file := range p.Files {
			if len(file.Imports) != 0 {
				return
			}
			for _, raw := range file.Decls {
				switch d := raw.(type) {
				case *ast.GenDecl:
					if d.Tok != token.VAR {
						return
					}
					for _, spec := range d.Specs {
						v := spec.(*ast.ValueSpec)
						if len(v.Names) != 1 || len(v.Values) != 0 {
							return
						}
						id := v.Names[0]
						obj, _ := info.Defs[id].(*types.Var)
						if obj == nil || id.Name == "_" || obj.Exported() || obj.Parent() != p.Type.Scope() {
							return
						}
						switch {
						case types.Identical(obj.Type(), types.Typ[types.Int]):
							hasInt = true
						case types.Identical(obj.Type(), types.Typ[types.String]):
							hasString = true
						default:
							return
						}
						slots[obj] = true
					}
				case *ast.FuncDecl:
					if d.Recv != nil || d.Body == nil || d.Type.TypeParams != nil ||
						d.Name.Name == "init" || d.Name.Name == "_" || ast.IsExported(d.Name.Name) {
						return
					}
					obj, _ := info.Defs[d.Name].(*types.Func)
					if obj == nil {
						return
					}
					sig := obj.Type().(*types.Signature)
					if sig.Params().Len() != 0 {
						return
					}
					if d.Name.Name == "main" {
						if sig.Results().Len() != 0 {
							return
						}
						entry = obj
					} else if sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" ||
						!scalar(sig.Results().At(0).Type()) {
						return
					}
					if d.Doc != nil {
						for _, comment := range d.Doc.List {
							if comment.Text == "//go:noinline" {
								attached[comment] = true
							}
						}
					}
					funcs[obj] = d
				default:
					return
				}
			}
			for _, group := range file.Comments {
				for _, comment := range group.List {
					if !attached[comment] && (strings.HasPrefix(comment.Text, "//go:") ||
						strings.HasPrefix(comment.Text, "//line ") || strings.HasPrefix(comment.Text, "/*line ")) {
						return
					}
				}
			}
		}
		if entry == nil || !hasInt || !hasString {
			return
		}
		var current *types.Func
		edges := make(map[*types.Func][]*types.Func)
		slot := func(x ast.Expr) *types.Var {
			id, _ := ast.Unparen(x).(*ast.Ident)
			if id == nil {
				return nil
			}
			v, _ := info.Uses[id].(*types.Var)
			if !slots[v] {
				return nil
			}
			return v
		}
		var expr func(ast.Expr) bool
		expr = func(raw ast.Expr) bool {
			x := ast.Unparen(raw)
			if tv := info.Types[x]; tv.Value != nil {
				if !scalar(types.Default(tv.Type)) {
					return false
				}
				switch tv.Value.Kind() {
				case constant.Int, constant.Bool, constant.String:
					return true
				}
				return false
			}
			switch n := x.(type) {
			case *ast.Ident:
				return slot(n) != nil
			case *ast.CallExpr:
				id, _ := ast.Unparen(n.Fun).(*ast.Ident)
				if id == nil || len(n.Args) != 0 || n.Ellipsis.IsValid() {
					return false
				}
				f, _ := info.Uses[id].(*types.Func)
				if funcs[f] == nil || f == entry {
					return false
				}
				edges[current] = append(edges[current], f)
				return true
			case *ast.BinaryExpr:
				return (n.Op == token.EQL || n.Op == token.NEQ) && expr(n.X) && expr(n.Y)
			}
			return false
		}
		var stmt func(ast.Stmt) bool
		stmt = func(raw ast.Stmt) bool {
			switch n := raw.(type) {
			case *ast.BlockStmt:
				for _, child := range n.List {
					if !stmt(child) {
						return false
					}
				}
				return true
			case *ast.IfStmt:
				return n.Init == nil && expr(n.Cond) && stmt(n.Body) &&
					(n.Else == nil || stmt(n.Else))
			case *ast.ReturnStmt:
				if current == entry {
					return len(n.Results) == 0
				}
				return len(n.Results) == 1 && expr(n.Results[0])
			case *ast.IncDecStmt:
				v := slot(n.X)
				if v == nil || !types.Identical(v.Type(), types.Typ[types.Int]) || n.Tok != token.INC {
					return false
				}
				incs[n] = v
				return true
			case *ast.AssignStmt:
				if n.Tok != token.ADD_ASSIGN || len(n.Lhs) != 1 || len(n.Rhs) != 1 {
					return false
				}
				v := slot(n.Lhs[0])
				arg := info.Types[ast.Unparen(n.Rhs[0])].Value
				if v == nil || !types.Identical(v.Type(), types.Typ[types.String]) ||
					arg == nil || arg.Kind() != constant.String {
					return false
				}
				appends[n] = orderedScalarAppend{v, constant.StringVal(arg)}
				return true
			case *ast.ExprStmt:
				call, _ := ast.Unparen(n.X).(*ast.CallExpr)
				if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() ||
					!ordinaryPackageInitStringPanic(info, call) {
					return false
				}
				v := info.Types[ast.Unparen(call.Args[0])].Value
				if v == nil || v.Kind() != constant.String {
					return false
				}
				msg := constant.StringVal(v)
				for i := 0; i < len(msg); i++ {
					if msg[i] < 0x20 || msg[i] > 0x7e {
						return false
					}
				}
				panics[call] = msg
				return true
			}
			return false
		}
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				if d, ok := raw.(*ast.FuncDecl); ok {
					current = info.Defs[d.Name].(*types.Func)
					if !stmt(d.Body) {
						return
					}
				}
			}
		}
		// Refuse recursion even in unused helpers. The terminal panic route
		// is a closed command, not a general Go stack/unwind implementation.
		color := make(map[*types.Func]uint8)
		var visit func(*types.Func) bool
		visit = func(f *types.Func) bool {
			if color[f] != 0 {
				return color[f] == 2
			}
			color[f] = 1
			for _, callee := range edges[f] {
				if !visit(callee) {
					return false
				}
			}
			color[f] = 2
			return true
		}
		for f := range funcs {
			if !visit(f) {
				return
			}
		}
		if len(incs) == 0 || len(appends) == 0 {
			return
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			e.checkPackageStateSiblingOrder(file, func(v *types.Var) bool { return slots[v] }, "unsupported")
		}
		c.orderedScalarCommand = &orderedScalarCommand{slots, incs, appends}
		// Reuse the existing exact AST-site terminal string panic route.
		// Mixed command selection is disjoint from the earlier int-only plan.
		c.defaultIntPackagePanics = panics
	}
}

func (e Emitter) orderedScalarInc(n *ast.IncDecStmt) string {
	if p := e.c.orderedScalarCommand; p != nil {
		if v := p.increments[n]; v != nil {
			return "{ let _rg_pkg_rhs = (" + e.globalRead(v) + ").wrapping_add(1i64);\n" +
				e.closedInitStore(v, "_rg_pkg_rhs") + "}\n"
		}
	}
	return ""
}

func (e Emitter) orderedScalarAppend(n *ast.AssignStmt) string {
	if p := e.c.orderedScalarCommand; p != nil {
		if a, ok := p.appends[n]; ok {
			return "{ let _rg_pkg_rhs = crate::go_string::Str::new(&[" +
				"(" + e.globalRead(a.slot) + ").bytes(), " + rustByteLiteral(a.text) + "].concat());\n" +
				e.closedInitStore(a.slot, "_rg_pkg_rhs") + "}\n"
		}
	}
	return ""
}
