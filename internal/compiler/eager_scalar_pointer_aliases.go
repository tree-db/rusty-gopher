package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A private constant new(value) root and exact aliases can use the existing
// eager, single-threaded package initializer. Keep this default profile out
// of library, concurrency, variable-header rebinding, and general init paths.
func (c *Compiler) planEagerScalarPointerAliases() {
	if len(c.pkgs) != 1 || c.closedPackageInit != nil || c.stdlibCallAudit != nil ||
		c.heapProfileName != "" || !c.literalNumericProfile() {
		return
	}
	for _, p := range c.pkgs {
		if p.Name != "main" {
			return
		}
		info := p.Info
		declared := make(map[*types.Var]bool)
		var entry *ast.FuncDecl
		for _, file := range p.Files {
			if len(file.Imports) != 0 {
				return
			}
			for _, group := range file.Comments {
				for _, comment := range group.List {
					if strings.HasPrefix(comment.Text, "//go:") ||
						strings.HasPrefix(comment.Text, "//line ") || strings.HasPrefix(comment.Text, "/*line ") {
						return
					}
				}
			}
			for _, raw := range file.Decls {
				switch d := raw.(type) {
				case *ast.FuncDecl:
					if entry != nil || d.Name.Name != "main" || d.Recv != nil || d.Body == nil {
						return
					}
					entry = d
				case *ast.GenDecl:
					if d.Tok != token.VAR {
						return
					}
					for _, rawSpec := range d.Specs {
						s := rawSpec.(*ast.ValueSpec)
						if len(s.Names) != 1 || len(s.Values) != 1 {
							return
						}
						v, _ := info.Defs[s.Names[0]].(*types.Var)
						if v == nil || v.Exported() || v.Name() == "_" ||
							v.Parent() != p.Type.Scope() || scalarPointerElem(v.Type()) == nil {
							return
						}
						declared[v] = true
					}
				default:
					return
				}
			}
		}
		if entry == nil || len(declared) < 2 {
			return
		}
		rows, err := checkedPackageInitialization(p.Type, info)
		if err != nil || len(rows) != len(declared) {
			return
		}
		asVar := func(x ast.Expr) *types.Var {
			id, _ := ast.Unparen(x).(*ast.Ident)
			if id == nil {
				return nil
			}
			v, _ := info.Uses[id].(*types.Var)
			return v
		}
		builtin := func(x ast.Expr, name string) bool {
			id, _ := ast.Unparen(x).(*ast.Ident)
			return id != nil && info.Uses[id] == types.Universe.Lookup(name)
		}
		seen := make(map[*types.Var]bool)
		roots, aliases := 0, 0
		for _, row := range rows {
			if len(row.destinations) != 1 {
				return
			}
			v := row.destinations[0]
			if !declared[v] || seen[v] {
				return
			}
			// The initializer list is already in checked Go dependency
			// order, which can differ from source order across files.
			switch x := ast.Unparen(row.expression).(type) {
			case *ast.Ident:
				from := asVar(x)
				if !seen[from] || !types.Identical(from.Type(), v.Type()) {
					return
				}
				aliases++
			case *ast.CallExpr:
				if !builtin(x.Fun, "new") || len(x.Args) != 1 || x.Ellipsis.IsValid() ||
					!types.Identical(info.TypeOf(x), v.Type()) {
					return
				}
				arg := info.Types[ast.Unparen(x.Args[0])]
				if arg.Value == nil || !arg.IsValue() ||
					!types.Identical(types.Default(arg.Type), scalarPointerElem(v.Type())) {
					return
				}
				roots++
			default:
				return
			}
			seen[v] = true
		}
		if roots == 0 || aliases == 0 {
			return
		}

		ok, panicText := true, false
		printlnSites := make(map[*ast.CallExpr]bool)
		ast.Inspect(entry.Body, func(node ast.Node) bool {
			if !ok {
				return false
			}
			switch n := node.(type) {
			case *ast.FuncLit, *ast.GoStmt, *ast.ChanType, *ast.SendStmt, *ast.SelectStmt, *ast.DeferStmt:
				ok = false
			case *ast.AssignStmt:
				for _, target := range n.Lhs {
					ok = ok && !declared[asVar(target)]
				}
			case *ast.RangeStmt:
				ok = n.Tok != token.ASSIGN || (!declared[asVar(n.Key)] && !declared[asVar(n.Value)])
			case *ast.IncDecStmt:
				ok = !declared[asVar(n.X)]
			case *ast.UnaryExpr:
				ok = n.Op != token.AND && n.Op != token.ARROW
			case *ast.CallExpr:
				switch {
				case builtin(n.Fun, "new"):
					ok = len(n.Args) == 1 && !n.Ellipsis.IsValid()
				case builtin(n.Fun, "println"):
					ok = !n.Ellipsis.IsValid()
					for _, x := range n.Args {
						t, _ := types.Default(info.TypeOf(x)).(*types.Basic)
						ok = ok && t != nil && genericScalar(t)
					}
					if ok {
						printlnSites[n] = true
					}
				case builtin(n.Fun, "panic") && ordinaryPackageInitStringPanic(info, n):
					v := info.Types[ast.Unparen(n.Args[0])].Value
					ok = v != nil && v.Kind() == constant.String && !n.Ellipsis.IsValid()
					if ok {
						for _, b := range []byte(constant.StringVal(v)) {
							ok = ok && b >= 0x20 && b <= 0x7e
						}
					}
					panicText = panicText || ok
				default:
					ok = false
				}
			}
			return ok
		})
		if !ok {
			return
		}
		c.eagerScalarPrintlnSites = printlnSites
		c.closedPackageInit = &closedPackageInitPlan{
			terminalStringPanic: panicText,
			units:               []closedPackageInitUnit{{pkg: p, initializers: rows}},
			globals:             declared,
		}
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			e.checkClosedInitSiblingOrder(file)
		}
	}
}
