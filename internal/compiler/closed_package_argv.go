package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A first reusable multi-package argv surface. Go's os.Args may carry an
// allocator-derived capacity; the admitted observations use only length,
// iteration, and closed forwarding, not append, cap or header rebinding.
type closedArgvPackage struct {
	p       *Package
	parents map[ast.Node]ast.Node
}

type closedArgvFunction struct {
	owner *closedArgvPackage
	decl  *ast.FuncDecl
}

type closedArgvParameter struct {
	fn    *types.Func
	index int
}

type closedArgvProof struct {
	functions map[*types.Func]closedArgvFunction
	active    map[closedArgvParameter]bool
	approved  map[closedArgvParameter]bool
}

func (p *closedArgvPackage) argvContext(x ast.Node, initial bool) (ast.Node, ast.Node) {
	didSlice := false
	for parent := p.parents[x]; parent != nil; parent = p.parents[x] {
		switch n := parent.(type) {
		case *ast.ParenExpr:
			x = parent
		case *ast.SliceExpr:
			if !initial || didSlice || n.X != x || n.Low == nil || n.High != nil || n.Max != nil || n.Slice3 {
				return nil, nil
			}
			value := p.p.Info.Types[ast.Unparen(n.Low)].Value
			if value == nil || value.Kind() != constant.Int {
				return nil, nil
			}
			lo, exact := constant.Int64Val(value)
			if !exact || lo != 1 {
				return nil, nil
			}
			x, didSlice = parent, true
		default:
			return x, parent
		}
	}
	return nil, nil
}

func (q *closedArgvProof) argvUse(p *closedArgvPackage, origin ast.Expr, initial bool) bool {
	for parent := p.parents[origin]; parent != nil; parent = p.parents[parent] {
		if _, nested := parent.(*ast.FuncLit); nested {
			return false
		}
	}
	x, parent := p.argvContext(origin, initial)
	switch n := parent.(type) {
	case *ast.RangeStmt:
		return n.X == x
	case *ast.CallExpr:
		if n.Ellipsis.IsValid() {
			return false
		}
		var fn *types.Func
		switch target := ast.Unparen(n.Fun).(type) {
		case *ast.Ident:
			if p.p.Info.Uses[target] == types.Universe.Lookup("len") {
				return len(n.Args) == 1 && x == n.Args[0]
			}
			fn, _ = p.p.Info.Uses[target].(*types.Func)
		case *ast.SelectorExpr:
			if p.p.Info.Selections[target] != nil {
				return false // no receiver/interface transfer yet
			}
			fn, _ = p.p.Info.Uses[target.Sel].(*types.Func)
		}
		if q.functions[fn].owner == nil {
			return false
		}
		sig, _ := fn.Type().(*types.Signature)
		if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
			len(n.Args) != sig.Params().Len() {
			return false
		}
		for index, arg := range n.Args {
			if arg == x && processStringSliceType(sig.Params().At(index).Type()) {
				return q.parameter(closedArgvParameter{fn, index}, sig.Params().At(index))
			}
		}
	}
	return false
}

func (q *closedArgvProof) parameter(k closedArgvParameter, variable *types.Var) bool {
	if q.approved[k] {
		return true
	}
	if q.active[k] {
		return false
	}
	f := q.functions[k.fn]
	if f.owner == nil || f.decl.Body == nil {
		return false
	}
	q.active[k] = true
	defer delete(q.active, k)
	for site, object := range f.owner.p.Info.Uses {
		if object == variable && !q.argvUse(f.owner, site, false) {
			return false
		}
	}
	q.approved[k] = true
	return true
}

func closedArgvMetadata(p *Package) (*closedArgvPackage, bool) {
	owner := &closedArgvPackage{p: p, parents: map[ast.Node]ast.Node{}}
	for _, file := range p.Files {
		valid := true
		var stack []ast.Node
		ast.Inspect(file, func(n ast.Node) bool {
			if n == nil {
				stack = stack[:len(stack)-1]
				return true
			}
			if _, goStmt := n.(*ast.GoStmt); goStmt {
				valid = false
			}
			if len(stack) != 0 {
				owner.parents[n] = stack[len(stack)-1]
			}
			stack = append(stack, n)
			return true
		})
		if !valid {
			return nil, false
		}
	}
	return owner, true
}

// The linked command must already have the independently checked terminal
// transfer. Consume only the remaining exact stock os.Args imports. Excluded
// OS operations stay genuinely unsupported; no common blanket os exception.
func (c *Compiler) planCrossPackageArgv() *processInputPlan {
	if !c.stockProcessOS || c.pkgs["os"] != nil || c.rustLayout != nil || len(c.pkgs) < 2 || c.terminalExit == nil {
		return nil
	}
	q := &closedArgvProof{functions: map[*types.Func]closedArgvFunction{},
		active: map[closedArgvParameter]bool{}, approved: map[closedArgvParameter]bool{}}
	owners := make([]*closedArgvPackage, 0, len(c.pkgs))
	for _, path := range c.keys() {
		p := c.pkgs[path]
		if p.ForTest != "" || c.testOnly[path] || len(p.TestGoFiles)+len(p.XTestGoFiles) != 0 {
			return nil
		}
		owner, valid := closedArgvMetadata(p)
		if !valid {
			return nil
		}
		owners = append(owners, owner)
		for _, f := range p.Files {
			for _, group := range f.Comments {
				for _, comment := range group.List {
					if strings.HasPrefix(comment.Text, "//go:") &&
						!strings.HasPrefix(comment.Text, "//go:build ") &&
						!strings.HasPrefix(comment.Text, "//go:generate ") {
						return nil
					}
				}
			}
			for _, item := range f.Decls {
				if d, ok := item.(*ast.FuncDecl); ok {
					fn, _ := p.Info.Defs[d.Name].(*types.Func)
					if d.Body == nil {
						return nil
					}
					if fn != nil && d.Recv == nil {
						q.functions[fn] = closedArgvFunction{owner, d}
					}
				}
			}
		}
	}
	plan := &processInputPlan{args: map[*ast.SelectorExpr]bool{}, imports: map[*ast.ImportSpec]bool{}}
	for _, owner := range owners {
		p := owner.p
		stock := map[*types.PkgName]*ast.ImportSpec{}
		approved := map[*ast.Ident]bool{}
		for _, f := range p.Files {
			for _, im := range f.Imports {
				binding := testImportObject(p, im)
				if binding == nil || binding.Name() == "_" || binding.Name() == "." {
					return nil
				}
				if local := c.pkgs[binding.Imported().Path()]; local != nil && local.Type == binding.Imported() {
					continue
				}
				switch binding.Imported().Path() {
				case "fmt", "strings", "strconv":
				case "os":
					if !c.terminalExit.imports[im] {
						stock[binding] = im
					}
				default:
					return nil
				}
			}
			ast.Inspect(f, func(n ast.Node) bool {
				sel, _ := n.(*ast.SelectorExpr)
				if sel == nil {
					return true
				}
				id, _ := sel.X.(*ast.Ident)
				binding, _ := p.Info.Uses[id].(*types.PkgName)
				if stock[binding] == nil {
					return true
				}
				member, _ := p.Info.Uses[sel.Sel].(*types.Var)
				if member != nil && member == binding.Imported().Scope().Lookup("Args") &&
					processStringSliceType(member.Type()) && q.argvUse(owner, sel, true) {
					approved[id], plan.args[sel] = true, true
				}
				return true
			})
		}
		for id, object := range p.Info.Uses {
			if binding, ok := object.(*types.PkgName); ok && stock[binding] != nil && !approved[id] {
				return nil
			}
		}
		for _, im := range stock {
			plan.imports[im] = true
		}
	}
	if len(plan.args) == 0 {
		return nil
	}
	return plan
}
