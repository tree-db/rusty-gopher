package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A nested test fixture remains immutable when its byte view flows only into
// closed, type-checked ordinary functions that consume that particular formal.
// Other formals may be mutated. Prove each forwarded position independently;
// lexical names (including an equal spelling of a package/function) are not evidence.
func (e Emitter) readonlyTestByteArgument(x ast.Expr, call *ast.CallExpr) bool {
	p := fixtureByteProof{c: e.c, seen: map[fixtureByteFormal]uint8{}}
	return p.arguments(e.p, x, call, 0)
}

type fixtureByteFormal struct {
	fn  *types.Func
	arg int
}

type fixtureByteProof struct {
	c *Compiler
	// The local immutable-snapshot table has separately proved that its
	// references are read-only. Admit more value reads in its closed consumers
	// without changing any preexisting shared fixture admission.
	valueReads bool
	// 1 denotes active (also fail closed for recursion), 2 denied, 3 proved.
	seen map[fixtureByteFormal]uint8
}

func exactFixtureBytes(t types.Type) bool {
	return t != nil && types.Identical(t, types.NewSlice(types.Typ[types.Byte]))
}

func (p fixtureByteProof) arguments(owner *Package, x ast.Expr, call *ast.CallExpr, depth int) bool {
	if depth >= 32 || call.Ellipsis.IsValid() || !exactFixtureBytes(owner.Info.TypeOf(x)) {
		return false
	}
	slot := -1
	for i, a := range call.Args {
		if a == x {
			slot = i
			break
		}
	}
	if slot < 0 {
		return false
	}
	var fn *types.Func
	switch target := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		fn, _ = owner.Info.Uses[target].(*types.Func)
	case *ast.SelectorExpr:
		if owner.Info.Selections[target] != nil {
			return false
		}
		fn, _ = owner.Info.Uses[target.Sel].(*types.Func)
		id, ok := ast.Unparen(target.X).(*ast.Ident)
		if !ok || fn == nil {
			return false
		}
		pkg, _ := owner.Info.Uses[id].(*types.PkgName)
		if pkg == nil || pkg.Imported() != fn.Pkg() {
			return false
		}
	}
	if fn == nil || fn.Pkg() == nil || fn.Parent() != fn.Pkg().Scope() {
		return false
	}
	sig, ok := fn.Type().(*types.Signature)
	if !ok || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != len(call.Args) || !exactFixtureBytes(sig.Params().At(slot).Type()) {
		return false
	}
	if p.valueReads && pinnedBytePredicate(p.c, owner, x, call) {
		return true
	}
	actual := p.c.pkgs[fn.Pkg().Path()]
	if actual == nil || actual.Type != fn.Pkg() {
		return false
	}
	key := fixtureByteFormal{fn, slot}
	if s := p.seen[key]; s != 0 {
		return s == 3
	}
	p.seen[key] = 1
	defer func() {
		if p.seen[key] == 1 {
			p.seen[key] = 2
		}
	}()
	for _, f := range actual.Files {
		for _, decl := range f.Decls {
			d, ok := decl.(*ast.FuncDecl)
			if !ok || d.Body == nil || actual.Info.Defs[d.Name] != fn {
				continue
			}
			input := sig.Params().At(slot)
			safe := true
			visit := func(n ast.Node, ancestors []ast.Node) bool {
				if !safe {
					return false
				}
				id, ok := n.(*ast.Ident)
				if !ok || actual.Info.Uses[id] != input {
					return true
				}
				// A copied ranged byte and len/cap are value reads. Aliasing, reslicing,
				// reassignments, returns, unproved forwarding, and captures are not.
				for _, scope := range ancestors {
					switch scope.(type) {
					case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
						safe = false
						return false
					}
				}
				var read ast.Expr = id
				i := len(ancestors) - 1
				for i >= 0 {
					par, ok := ancestors[i].(*ast.ParenExpr)
					if !ok {
						break
					}
					read, i = par, i-1
				}
				if i < 0 {
					safe = false
					return false
				}
				switch host := ancestors[i].(type) {
				case *ast.RangeStmt:
					safe = host.X == read && (host.Key == nil || host.Tok == token.DEFINE)
				case *ast.IndexExpr:
					safe = p.valueReads && host.X == read && fixtureIndexValueRead(host, ancestors[:i])
				case *ast.SliceExpr:
					safe = p.valueReads && host.X == read && !host.Slice3 && fixtureEndianWindow(p.c, actual, host, ancestors[:i])
				case *ast.CallExpr:
					fun := host.Fun
					if !p.valueReads {
						fun = ast.Unparen(fun) // preserve pre-existing fixture behavior
					} else if b := groupedFixtureLenCap(actual, host, read); b != "" {
						p.c.bad(host.Pos(), "unsupported", "parenthesized builtin is not lowered with "+mixedLocalByteBuiltinGraph+": "+b)
					}
					if id, ok := fun.(*ast.Ident); ok && len(host.Args) == 1 && host.Args[0] == read {
						builtin := actual.Info.Uses[id]
						if builtin == types.Universe.Lookup("len") || builtin == types.Universe.Lookup("cap") {
							return true
						}
					}
					safe = p.arguments(actual, read, host, depth+1)
				default:
					safe = false
				}
				return safe
			}
			var ancestors []ast.Node
			ast.Inspect(d.Body, func(n ast.Node) bool {
				if n == nil {
					ancestors = ancestors[:len(ancestors)-1]
					return true
				}
				if !visit(n, ancestors) {
					return false
				}
				ancestors = append(ancestors, n)
				return true
			})
			if safe {
				p.seen[key] = 3
			}
			return safe
		}
	}
	return false
}

// A byte value can be freely copied, but its originating backing array
// must not be written, addressed or reused as a range assignment target.
func fixtureIndexValueRead(index *ast.IndexExpr, ancestors []ast.Node) bool {
	var x ast.Expr = index
	i := len(ancestors) - 1
	for ; i >= 0; i-- {
		p, ok := ancestors[i].(*ast.ParenExpr)
		if !ok || p.X != x {
			break
		}
		x = p
	}
	if i < 0 {
		return false
	}
	switch n := ancestors[i].(type) {
	case *ast.UnaryExpr:
		return n.X != x || n.Op != token.AND
	case *ast.AssignStmt:
		for _, lhs := range n.Lhs {
			if lhs == x {
				return false
			}
		}
	case *ast.IncDecStmt:
		return n.X != x
	case *ast.RangeStmt:
		return n.Key != x && n.Value != x
	}
	return true
}

func fixtureEndianWindow(c *Compiler, p *Package, view *ast.SliceExpr, ancestors []ast.Node) bool {
	var x ast.Expr = view
	i := len(ancestors) - 1
	for ; i >= 0; i-- {
		a, ok := ancestors[i].(*ast.ParenExpr)
		if !ok || a.X != x {
			break
		}
		x = a
	}
	if i < 0 {
		return false
	}
	call, ok := ancestors[i].(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Args[0] != x {
		return false
	}
	e := Emitter{c: c, p: p}
	return e.exactEndianReadWidth(call) != 0
}

func pinnedBytePredicate(c *Compiler, p *Package, x ast.Expr, call *ast.CallExpr) bool {
	if call.Ellipsis.IsValid() || len(call.Args) != 2 || call.Args[0] != x && call.Args[1] != x {
		return false
	}
	f := c.standardBytesFunc(p, call)
	if f == nil || f.Name() != "Equal" && f.Name() != "HasPrefix" {
		return false
	}
	s := f.Type().(*types.Signature)
	return s.Recv() == nil && !s.Variadic() && s.Params().Len() == 2 &&
		exactFixtureBytes(s.Params().At(0).Type()) && exactFixtureBytes(s.Params().At(1).Type()) &&
		s.Results().Len() == 1 && types.Identical(s.Results().At(0).Type(), types.Typ[types.Bool])
}
