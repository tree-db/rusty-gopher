package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A first reusable multi-package argv surface. Go's os.Args may carry an
// allocator-derived capacity. The admitted operations observe length, range
// and indexed string values, or forward to a checked local parameter. They
// do not expose capacity, the slice header or an address into its backing.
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
	fresh     map[*ast.FuncDecl]*closedArgvFreshSlice
}

func (p *closedArgvPackage) argvContext(x ast.Node, initial bool) (ast.Node, ast.Node) {
	didSlice := false
	for parent := p.parents[x]; parent != nil; parent = p.parents[x] {
		switch n := parent.(type) {
		case *ast.ParenExpr:
			x = parent
		case *ast.SliceExpr:
			if didSlice || n.X != x || n.Low == nil || n.High != nil || n.Max != nil || n.Slice3 {
				return nil, nil
			}
			if initial {
				value := p.p.Info.Types[ast.Unparen(n.Low)].Value
				if value == nil || value.Kind() != constant.Int {
					return nil, nil
				}
				lo, exact := constant.Int64Val(value)
				if !exact || lo != 1 {
					return nil, nil
				}
			}
			x, didSlice = parent, true
		default:
			return x, parent
		}
	}
	return nil, nil
}

// A direct MethodVal on an explicitly typed, local pointer-to-record can
// forward an argv parameter just like a local function. It is not a method
// expression/value passed as data, a promotion or an interface dispatch.
func closedArgvPointerReceiver(sel *types.Selection, fn *types.Func, sig *types.Signature) bool {
	if sel == nil || sig.Recv() == nil || sel.Kind() != types.MethodVal ||
		sel.Obj() != fn || len(sel.Index()) != 1 ||
		!types.Identical(sel.Recv(), sig.Recv().Type()) {
		return false
	}
	ptr, ok := types.Unalias(sel.Recv()).(*types.Pointer)
	if !ok {
		return false
	}
	named, ok := types.Unalias(ptr.Elem()).(*types.Named)
	if !ok || named.Obj().Pkg() != fn.Pkg() || named.TypeArgs().Len() != 0 {
		return false
	}
	_, record := named.Underlying().(*types.Struct)
	return record
}

// Reading or replacing one string element never exposes the input slice's
// capacity. Handing out a pointer to that element needs a separate identity
// model and stays outside this proof.
func (p *closedArgvPackage) argvIndexValue(x *ast.IndexExpr) bool {
	if !types.Identical(p.p.Info.TypeOf(x), types.Typ[types.String]) {
		return false
	}
	var value ast.Node = x
	for owner := p.parents[value]; owner != nil; owner = p.parents[value] {
		switch op := owner.(type) {
		case *ast.ParenExpr:
			value = owner
		case *ast.UnaryExpr:
			return op.Op != token.AND
		default:
			return true
		}
	}
	return false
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
	case *ast.IndexExpr:
		return !initial && n.X == x && p.argvIndexValue(n)
	case *ast.CallExpr:
		if n.Ellipsis.IsValid() {
			return !initial && q.argvCopiedIntoFresh(p, n, x)
		}
		var fn *types.Func
		var selected *types.Selection
		switch target := ast.Unparen(n.Fun).(type) {
		case *ast.Ident:
			if p.p.Info.Uses[target] == types.Universe.Lookup("len") {
				return len(n.Args) == 1 && x == n.Args[0]
			}
			fn, _ = p.p.Info.Uses[target].(*types.Func)
		case *ast.SelectorExpr:
			selected = p.p.Info.Selections[target]
			fn, _ = p.p.Info.Uses[target.Sel].(*types.Func)
		}
		if q.functions[fn].owner == nil {
			return false
		}
		sig, _ := fn.Type().(*types.Signature)
		if sig == nil || sig.Variadic() || sig.TypeParams().Len() != 0 || sig.RecvTypeParams().Len() != 0 ||
			len(n.Args) != sig.Params().Len() {
			return false
		}
		if selected != nil {
			if !closedArgvPointerReceiver(selected, fn, sig) {
				return false
			}
		} else if sig.Recv() != nil {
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
	left, until := q.argvFreshRebind(f, variable)
	for site, object := range f.owner.p.Info.Uses {
		if object != variable || left != nil && (site == left || site.Pos() >= until) {
			continue
		}
		if !q.argvUse(f.owner, site, false) {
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

func (q *closedArgvProof) registerArgvFunctions(owner *closedArgvPackage, file *ast.File) bool {
	for _, item := range file.Decls {
		if d, ok := item.(*ast.FuncDecl); ok {
			if d.Body == nil {
				return false
			}
			fn, _ := owner.p.Info.Defs[d.Name].(*types.Func)
			if fn != nil && fn.Pkg() == owner.p.Type {
				q.functions[fn] = closedArgvFunction{owner, d}
			}
		}
	}
	return true
}

func (p *closedArgvPackage) argvEnvCall(call *ast.CallExpr, selector *ast.SelectorExpr, binding *types.PkgName) bool {
	if call.Ellipsis.IsValid() || len(call.Args) != 1 || p.p.Info.Selections[selector] != nil ||
		binding.Imported().Path() != "os" {
		return false
	}
	fn, _ := p.p.Info.Uses[selector.Sel].(*types.Func)
	if fn == nil || fn != binding.Imported().Scope().Lookup("Getenv") {
		return false
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.String]) {
		return false
	}
	// Every call is tied to an ordinary, non-instantiated production
	// body checked by the existing emitter. Do not admit an os function
	// value, generated Go init path, or arbitrary closure on this route.
	for n := p.parents[call]; n != nil; n = p.parents[n] {
		switch body := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.FuncDecl:
			decl, _ := p.p.Info.Defs[body.Name].(*types.Func)
			if decl == nil || body.Name.Name == "init" || body.Body == nil {
				return false
			}
			f, _ := decl.Type().(*types.Signature)
			return f != nil && f.TypeParams().Len() == 0 && f.RecvTypeParams().Len() == 0
		}
	}
	return false
}

// The linked command must already have the independently checked terminal
// transfer. Consume only the remaining exact stock os.Args and direct
// os.Getenv uses. Exhaustive package binding checks prevent computed
// function escapes or environment mutation; ordinary graph checks still
// decide whether the command itself can be translated.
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
			if !q.registerArgvFunctions(owner, f) {
				return nil
			}
		}
	}
	plan := &processInputPlan{
		args: map[*ast.SelectorExpr]bool{}, getenv: map[*ast.CallExpr]bool{},
		imports: map[*ast.ImportSpec]bool{},
	}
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
				if call, ok := n.(*ast.CallExpr); ok {
					if s, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr); ok {
						id, _ := s.X.(*ast.Ident)
						binding, _ := p.Info.Uses[id].(*types.PkgName)
						if stock[binding] != nil && owner.argvEnvCall(call, s, binding) {
							approved[id], plan.getenv[call] = true, true
						}
					}
				}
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
