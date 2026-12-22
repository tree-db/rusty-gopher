package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const liveUnitStringFixtureFeature = "single-root live string-slice fixture"

type liveUnitStringFixtures struct {
	holders map[*types.Var]bool
	views   map[*ast.SliceExpr]*types.Var
}

func plainFixtureStrings(t types.Type) bool {
	s, ok := t.(*types.Slice)
	return ok && s.Elem() == types.Typ[types.String]
}

// A pure, private test literal can share the existing slice backing between
// whole views in one ordinary, retained test root. The Go test package is
// checked before selection; use facts of a genuinely dropped benchmark are
// already removed. No registered test other than this root can reach the
// holder and no alias of its backing may leave the synchronous call graph.
func (c *Compiler) collectLiveUnitStringFixtures() {
	if !c.unitExamplesSelection || c.rustLayout != nil || c.closedPackageInit != nil || c.stdlibCallAudit != nil ||
		c.pkgs["testing"] != nil {
		return
	}
	out := &liveUnitStringFixtures{map[*types.Var]bool{}, map[*ast.SliceExpr]*types.Var{}}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if c.testOnly[key] {
			continue
		}
		for _, f := range p.Files {
			for _, group := range f.Comments {
				for _, comment := range group.List {
					if strings.HasPrefix(comment.Text, "//go:") && !strings.HasPrefix(comment.Text, "//go:build ") {
						return // no external or linker-level aliases to a private holder
					}
				}
			}
		}
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if c.testOnly[key] {
			continue
		}
		for _, f := range p.Files {
			file := c.fs.File(f.Pos())
			if file == nil || !strings.HasSuffix(file.Name(), "_test.go") {
				continue
			}
			for _, d := range f.Decls {
				g, _ := d.(*ast.GenDecl)
				if g == nil || g.Tok != token.VAR {
					continue
				}
				for _, raw := range g.Specs {
					decl := raw.(*ast.ValueSpec)
					v := privateStringFixtureLiteral(p, decl)
					if v == nil {
						continue
					}
					proof := liveStringFixtureProof{c, p, map[*types.Var]bool{}}
					if views := proof.rootViews(v); len(views) != 0 {
						out.holders[v] = true
						for _, view := range views {
							out.views[view] = v
						}
					}
				}
			}
		}
	}
	if len(out.views) != 0 {
		c.liveUnitStringFixtures = out
	}
}

func privateStringFixtureLiteral(p *Package, decl *ast.ValueSpec) *types.Var {
	if len(decl.Names) != 1 || len(decl.Values) != 1 {
		return nil
	}
	v, _ := p.Info.Defs[decl.Names[0]].(*types.Var)
	lit, _ := ast.Unparen(decl.Values[0]).(*ast.CompositeLit)
	if v == nil || v.Name() == "_" || v.Exported() || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() ||
		lit == nil || !plainFixtureStrings(v.Type()) || !types.Identical(p.Info.TypeOf(lit), v.Type()) ||
		len(lit.Elts) == 0 || len(lit.Elts) > 4096 {
		return nil
	}
	for _, elt := range lit.Elts {
		tv := p.Info.Types[elt]
		if tv.Value == nil || tv.Value.Kind() != constant.String {
			return nil
		}
	}
	return v
}

type liveStringFixtureProof struct {
	c      *Compiler
	p      *Package
	active map[*types.Var]bool
}

func (q liveStringFixtureProof) rootViews(holder *types.Var) []*ast.SliceExpr {
	allowed := map[*ast.Ident]bool{}
	var views []*ast.SliceExpr
	var sole *types.Func
	for _, f := range q.p.Files {
		physical := q.c.fs.File(f.Pos())
		if physical == nil || !strings.HasSuffix(physical.Name(), "_test.go") {
			continue
		}
		for _, raw := range f.Decls {
			fn, _ := raw.(*ast.FuncDecl)
			if fn == nil || !testingParam(q.p, fn, "T") || fn.Body == nil {
				continue
			}
			root, _ := q.p.Info.Defs[fn.Name].(*types.Func)
			if !q.c.testRoots[root] {
				continue
			}
			var aliases []*types.Var
			ast.Inspect(fn.Body, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
					return false
				case *ast.AssignStmt:
					if node.Tok != token.DEFINE || len(node.Lhs) != 1 || len(node.Rhs) != 1 {
						return true
					}
					id, _ := node.Lhs[0].(*ast.Ident)
					view, _ := ast.Unparen(node.Rhs[0]).(*ast.SliceExpr)
					if id == nil || view == nil || view.Low != nil || view.High != nil || view.Max != nil || view.Slice3 {
						return true
					}
					base, _ := ast.Unparen(view.X).(*ast.Ident)
					local, _ := q.p.Info.Defs[id].(*types.Var)
					if base != nil && q.p.Info.Uses[base] == holder && local != nil && local.Name() != "_" &&
						local.Parent() != q.p.Type.Scope() && plainFixtureStrings(local.Type()) {
						allowed[base] = true
						views = append(views, view)
						aliases = append(aliases, local)
					}
				}
				return true
			})
			if len(aliases) == 0 {
				continue
			}
			if sole != nil && sole != root {
				return nil
			}
			sole = root
			for _, alias := range aliases {
				if !q.synchronousReadsAndWrites(fn.Body, alias, 0) {
					return nil
				}
			}
		}
	}
	if sole == nil {
		return nil
	}
	for id, obj := range q.p.Info.Uses {
		if obj == holder && !allowed[id] || obj == sole {
			return nil
		}
	}
	return views
}

func (q liveStringFixtureProof) isBinding(x ast.Expr, want *types.Var) *ast.Ident {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id != nil && q.p.Info.Uses[id] == want {
		return id
	}
	return nil
}

func (q liveStringFixtureProof) localBody(fn *types.Func) *ast.BlockStmt {
	if fn == nil || fn.Pkg() != q.p.Type {
		return nil
	}
	for _, f := range q.p.Files {
		for _, raw := range f.Decls {
			if d, ok := raw.(*ast.FuncDecl); ok && q.p.Info.Defs[d.Name] == fn && d.Type.TypeParams == nil {
				return d.Body
			}
		}
	}
	return nil
}

// Elements are copied strings, so passing an indexed value does not pass a
// mutable view. Direct address-taking, closure capture, aggregate copies
// and scheduler transfers stop this path before emission.
func (q liveStringFixtureProof) synchronousReadsAndWrites(body *ast.BlockStmt, v *types.Var, depth int) bool {
	if body == nil || depth > 6 || q.active[v] {
		return false
	}
	q.active[v] = true
	defer delete(q.active, v)
	allowed := map[*ast.Ident]bool{}
	valid := true
	e := Emitter{c: q.c, p: q.p}
	ast.Inspect(body, func(node ast.Node) bool {
		if !valid {
			return false
		}
		switch n := node.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.SendStmt, *ast.SelectStmt:
			valid = false
		case *ast.UnaryExpr:
			index, _ := ast.Unparen(n.X).(*ast.IndexExpr)
			if n.Op == token.ARROW || n.Op == token.AND && index != nil && q.isBinding(index.X, v) != nil {
				valid = false
			}
		case *ast.IndexExpr:
			if id := q.isBinding(n.X, v); id != nil {
				allowed[id] = true // checked Go index reads or stores of plain strings
			}
		case *ast.BinaryExpr:
			if n.Op == token.EQL || n.Op == token.NEQ {
				for _, pair := range [][2]ast.Expr{{n.X, n.Y}, {n.Y, n.X}} {
					if id := q.isBinding(pair[0], v); id != nil && e.nilLiteral(pair[1]) {
						allowed[id] = true
					}
				}
			}
		case *ast.CallExpr:
			if sel, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr); sel != nil {
				if fn, _ := q.p.Info.Uses[sel.Sel].(*types.Func); fn != nil && fn.Pkg() != nil &&
					fn.Pkg().Path() == "testing" && (fn.Name() == "Parallel" || fn.Name() == "Run") {
					valid = false
					break
				}
			}
			if id := q.sortReceiverArg(n, v, depth); id != nil {
				allowed[id] = true
			}
			for i, arg := range n.Args {
				id := q.isBinding(arg, v)
				if id == nil {
					continue
				}
				if q.directConsumer(n, i, depth) {
					allowed[id] = true
				}
			}
		}
		return valid
	})
	if !valid {
		return false
	}
	for id, obj := range q.p.Info.Uses {
		if obj == v && !allowed[id] {
			return false
		}
	}
	return true
}

func (q liveStringFixtureProof) directConsumer(call *ast.CallExpr, index, depth int) bool {
	if call.Ellipsis.IsValid() {
		return false
	}
	e := Emitter{c: q.c, p: q.p}
	if built, _ := ast.Unparen(call.Fun).(*ast.Ident); built != nil {
		obj := q.p.Info.Uses[built]
		if len(call.Args) == 1 && (obj == types.Universe.Lookup("len") || obj == types.Universe.Lookup("cap")) {
			return true
		}
		fn, _ := obj.(*types.Func)
		if fn == nil || fn.Pkg() != q.p.Type || fn.Parent() != q.p.Type.Scope() {
			return false
		}
		sig, _ := fn.Type().(*types.Signature)
		if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
			sig.Params().Len() != len(call.Args) || !plainFixtureStrings(sig.Params().At(index).Type()) {
			return false
		}
		return q.synchronousReadsAndWrites(q.localBody(fn), sig.Params().At(index), depth+1)
	}
	f := e.c.standardImportedFunc(e.p, call)
	if f == nil || f.Pkg() == nil || e.c.pkgs[f.Pkg().Path()] != nil {
		return false
	}
	if f.Pkg().Path() == "strings" && f.Name() == "Join" && index == 0 && len(call.Args) == 2 {
		return true // immutable string reads, no callback
	}
	return f.Pkg().Path() == "reflect" && f.Name() == "DeepEqual" &&
		e.c.concreteIntDeepEqual != nil && e.c.concreteIntDeepEqual.calls[call] == types.String
}

// sort.Sort invokes real, checked value receivers synchronously. Their
// exact slice use census must independently prove that the receiver header
// cannot be stored or returned. We do not replace the existing sort emitter.
func (q liveStringFixtureProof) sortReceiverArg(call *ast.CallExpr, v *types.Var, depth int) *ast.Ident {
	if len(call.Args) != 1 || call.Ellipsis.IsValid() || q.c.pkgs["sort"] != nil {
		return nil
	}
	f := q.c.standardImportedFunc(q.p, call)
	if f == nil || f.Pkg().Path() != "sort" || f.Name() != "Sort" {
		return nil
	}
	cast, _ := ast.Unparen(call.Args[0]).(*ast.CallExpr)
	if cast == nil || !q.p.Info.Types[cast.Fun].IsType() || len(cast.Args) != 1 || cast.Ellipsis.IsValid() {
		return nil
	}
	id := q.isBinding(cast.Args[0], v)
	named, _ := q.p.Info.TypeOf(cast).(*types.Named)
	if id == nil || named == nil || named.Obj().Pkg() != q.p.Type ||
		!plainFixtureStrings(named.Underlying()) || !types.Identical(named.Underlying(), v.Type()) {
		return nil
	}
	methods := types.NewMethodSet(named)
	for _, name := range []string{"Len", "Less", "Swap"} {
		sel := methods.Lookup(q.p.Type, name)
		if sel == nil {
			return nil
		}
		fn, _ := sel.Obj().(*types.Func)
		if fn == nil || fn.Pkg() != q.p.Type {
			return nil
		}
		recv := fn.Type().(*types.Signature).Recv()
		if recv == nil || !types.Identical(recv.Type(), named) ||
			!q.synchronousReadsAndWrites(q.localBody(fn), recv, depth+1) {
			return nil
		}
	}
	return id
}

func (e Emitter) liveUnitStringFixtureRead(n *ast.SliceExpr) string {
	q := e.c.liveUnitStringFixtures
	if q == nil || !e.test || e.genericName != "" {
		return ""
	}
	if v := q.views[n]; v != nil {
		// An unbounded s[:] preserves s's length, capacity and offset.
		// Cloning this header retains the same mutable backing, unlike
		// the deliberately unrelated read-only test snapshot routes.
		return e.globalRead(v)
	}
	return ""
}
