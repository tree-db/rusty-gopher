package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const privatePackageStringFeature = "private package string slots"

// Keep these RefCell slots within one physically selected import-free
// command. No explicit init, foreign bodies, Go directives, or operation
// that can execute this package's functions on another thread is admitted.
func (c *Compiler) planPrivatePackageStrings() {
	if len(c.pkgs) != 1 || c.stdlibCallAudit != nil || c.heapProfileName != "" ||
		!c.literalNumericProfile() || len(c.defaultIntPackageSlots) != 0 ||
		c.orderedScalarCommand != nil || c.closedPackageInit != nil {
		return
	}
	c.collectPrivatePackageStrings()
}

// Keep typed lifetime proof separate from the pinned host/target check.
func (c *Compiler) collectPrivatePackageStrings() {
	for key, p := range c.pkgs {
		if p.Name != "main" || p.ForTest != "" || c.testOnly[key] ||
			p.Type.Scope().Lookup("main") == nil || len(p.Info.InitOrder) != 0 {
			return
		}
		globals := make(map[*types.Var]bool)
		for _, f := range p.Files {
			if len(f.Imports) != 0 {
				return
			}
			physical := c.fs.File(f.Pos())
			if physical == nil || strings.HasSuffix(physical.Name(), "_test.go") {
				return
			}
			for _, group := range f.Comments {
				for _, comment := range group.List {
					if strings.HasPrefix(comment.Text, "//go:") ||
						strings.HasPrefix(comment.Text, "//line ") ||
						strings.HasPrefix(comment.Text, "/*line ") {
						return
					}
				}
			}
			for _, decl := range f.Decls {
				switch d := decl.(type) {
				case *ast.FuncDecl:
					if d.Body == nil || (d.Recv == nil && d.Name.Name == "init") {
						return
					}
				case *ast.GenDecl:
					if d.Tok == token.TYPE || d.Tok == token.CONST {
						continue
					}
					if d.Tok != token.VAR {
						return
					}
					for _, raw := range d.Specs {
						v := raw.(*ast.ValueSpec)
						if len(v.Values) != 0 {
							return
						}
						for _, id := range v.Names {
							obj, _ := p.Info.Defs[id].(*types.Var)
							if obj == nil || obj.Name() == "_" || obj.Exported() ||
								obj.Parent() != p.Type.Scope() ||
								!types.Identical(obj.Type(), types.Typ[types.String]) {
								return
							}
							globals[obj] = true
						}
					}
				default:
					return
				}
			}
		}
		if len(globals) == 0 {
			return
		}
		e := Emitter{c: c, p: p}
		var writes int
		supported := true
		for _, f := range p.Files {
			ast.Inspect(f, func(raw ast.Node) bool {
				if !supported {
					return false
				}
				switch n := raw.(type) {
				case *ast.GoStmt, *ast.SendStmt, *ast.SelectStmt, *ast.ChanType, *ast.DeferStmt:
					supported = false
				case *ast.CallExpr:
					id, _ := ast.Unparen(n.Fun).(*ast.Ident)
					if id != nil && p.Info.Uses[id] == types.Universe.Lookup("recover") {
						supported = false
					}
				case *ast.UnaryExpr:
					supported = n.Op != token.ARROW && !(n.Op == token.AND && globals[e.globalVar(n.X)])
				case *ast.RangeStmt:
					supported = !globals[e.globalVar(n.Key)] && !globals[e.globalVar(n.Value)]
				case *ast.AssignStmt:
					for _, l := range n.Lhs {
						if !globals[e.globalVar(l)] {
							continue
						}
						supported = len(n.Lhs) == 1 && len(n.Rhs) == 1 &&
							(n.Tok == token.ASSIGN || n.Tok == token.ADD_ASSIGN &&
								plainPackageStringAppendOperand(p.Info, n.Rhs[0]))
						writes++
					}
				}
				return supported
			})
		}
		if !supported || writes == 0 {
			return
		}
		c.privatePackageStrings = globals
		for _, f := range p.Files {
			e.checkPackageStateSiblingOrder(f, func(v *types.Var) bool { return globals[v] }, privatePackageStringFeature)
		}
	}
}

// Do not choose when the old global value is read beside an effectful RHS:
// for now admit only byte-string constants and variable reads/concatenation.
func plainPackageStringAppendOperand(info *types.Info, x ast.Expr) bool {
	x = ast.Unparen(x)
	t := info.TypeOf(x)
	if t == nil || !types.Identical(types.Default(t), types.Typ[types.String]) {
		return false
	}
	if info.Types[x].Value != nil {
		return true
	}
	switch a := x.(type) {
	case *ast.Ident:
		_, ok := info.Uses[a].(*types.Var)
		return ok
	case *ast.BinaryExpr:
		return a.Op == token.ADD && plainPackageStringAppendOperand(info, a.X) &&
			plainPackageStringAppendOperand(info, a.Y)
	}
	return false
}

func (e Emitter) privatePackageStringAssignment(n *ast.AssignStmt) string {
	if len(n.Lhs) != 1 {
		return ""
	}
	v := e.globalVar(n.Lhs[0])
	if !e.c.privatePackageStrings[v] {
		return ""
	}
	if len(n.Rhs) != 1 || (n.Tok != token.ASSIGN && (n.Tok != token.ADD_ASSIGN ||
		!plainPackageStringAppendOperand(e.p.Info, n.Rhs[0]))) {
		e.reject(n, privatePackageStringFeature+" needs one assignment or effect-free concatenation")
	}
	rhs := e.eval(n.Rhs[0], v.Type())
	if n.Tok == token.ADD_ASSIGN {
		rhs = e.globalRead(v) + " + &(" + rhs + ")"
	}
	// RHS and any ordinary Go calls finish before the destination borrow.
	return "{ let _rg_pkg_rhs = " + rhs + ";\n" +
		e.closedInitStore(v, "_rg_pkg_rhs") + "}\n"
}

