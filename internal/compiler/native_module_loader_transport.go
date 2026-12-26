package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeModuleLoaderBindings struct {
	loader, concrete, compiler, query, option *types.Named
	field                                    *types.Var
	newLoader, withLoader, compile             *types.Func
}

type nativeModuleLoaderProjection struct {
	assert *ast.TypeAssertExpr
	guard  *ast.IfStmt
	bound  *types.Var
	asked  *types.Func
	actual *types.Func // absent implementation is possible, never fabricated
	call   *ast.CallExpr
}

type nativeModuleLoaderTransport struct {
	core      *Package
	bind      nativeModuleLoaderBindings
	factory   *ast.FuncDecl
	value     *ast.UnaryExpr
	with      *ast.FuncDecl
	capture   *ordinaryRetainedLiteral
	storage   *ast.SelectorExpr
	options   map[*ast.CallExpr]*ast.CallExpr
	nilTests  map[*ast.BinaryExpr]bool
	probes    map[*ast.TypeAssertExpr]*nativeModuleLoaderProjection
	providers map[*types.Func]*ast.FuncDecl
}

func prepareNativeModuleLoaderTransport(core *Package, graph []*Package, b nativeModuleLoaderBindings) *nativeModuleLoaderTransport {
	if core == nil || core.Type == nil || core.Info == nil || b.loader == nil || b.concrete == nil ||
		b.compiler == nil || b.query == nil || b.option == nil || b.field == nil ||
		b.newLoader == nil || b.withLoader == nil || b.compile == nil ||
		!nativeCompilerDepthField(b.compiler, b.field) || !types.Identical(b.field.Type(), b.loader) {
		return nil
	}
	for _, n := range []*types.Named{b.loader, b.concrete, b.compiler, b.query, b.option} {
		if n.Obj().Pkg() != core.Type || n.TypeArgs().Len() != 0 {
			return nil
		}
	}
	for _, f := range []*types.Func{b.newLoader, b.withLoader, b.compile} {
		if f.Pkg() != core.Type || core.Type.Scope().Lookup(f.Name()) != f {
			return nil
		}
	}
	if i, _ := b.loader.Underlying().(*types.Interface); i == nil || i.NumMethods() != 0 || i.NumEmbeddeds() != 0 {
		return nil
	}
	q := &nativeModuleLoaderTransport{core: core, bind: b,
		factory: nativeCallAddressDecl(core, b.newLoader), with: nativeCallAddressDecl(core, b.withLoader),
		options: map[*ast.CallExpr]*ast.CallExpr{}, nilTests: map[*ast.BinaryExpr]bool{},
		probes: map[*ast.TypeAssertExpr]*nativeModuleLoaderProjection{}, providers: map[*types.Func]*ast.FuncDecl{}}
	if q.factory == nil || q.with == nil || !q.checkFactoryAndCapture() || !q.checkField() || !q.checkOrigins(graph) {
		return nil
	}
	return q
}

func (q *nativeModuleLoaderTransport) checkFactoryAndCapture() bool {
	p, b := q.core, q.bind
	f := b.newLoader.Type().(*types.Signature)
	g := b.withLoader.Type().(*types.Signature)
	if f.Recv() != nil || g.Recv() != nil || f.Variadic() || g.Variadic() ||
		f.TypeParams().Len() != 0 || g.TypeParams().Len() != 0 ||
		f.Params().Len() != 1 || g.Params().Len() != 1 || f.Results().Len() != 1 || g.Results().Len() != 1 ||
		!types.Identical(f.Params().At(0).Type(), types.NewSlice(types.Typ[types.String])) ||
		!types.Identical(f.Results().At(0).Type(), b.loader) ||
		!types.Identical(g.Params().At(0).Type(), b.loader) || !types.Identical(g.Results().At(0).Type(), b.option) ||
		len(q.with.Body.List) != 1 {
		return false
	}
	for n := range ast.Preorder(q.factory.Body) {
		switch a := n.(type) {
		case *ast.FuncLit:
			return false
		case *ast.ReturnStmt:
			if q.value != nil || len(a.Results) != 1 {
				return false
			}
			ptr, _ := ast.Unparen(a.Results[0]).(*ast.UnaryExpr)
			if ptr == nil || ptr.Op != token.AND || !types.Identical(p.Info.TypeOf(ptr), types.NewPointer(b.concrete)) {
				return false
			}
			lit, _ := ast.Unparen(ptr.X).(*ast.CompositeLit)
			if lit == nil || !types.Identical(p.Info.TypeOf(lit), b.concrete) {
				return false
			}
			q.value = ptr
		}
	}
	r := nativeBuiltinIterReturn(q.with.Body.List[0], 1)
	if q.value == nil || r == nil {
		return false
	}
	body, _ := ast.Unparen(r.Results[0]).(*ast.FuncLit)
	if body == nil || len(body.Body.List) != 1 {
		return false
	}
	cb, _ := p.Info.TypeOf(body).(*types.Signature)
	if cb == nil || cb.Variadic() || cb.Params().Len() != 1 || cb.Results().Len() != 0 ||
		!types.Identical(cb.Params().At(0).Type(), types.NewPointer(b.compiler)) ||
		!types.Identical(cb, b.option.Underlying()) {
		return false
	}
	put := nativeCallAddressSingleAssign(body.Body.List[0], token.ASSIGN)
	if put == nil || !nativeCallAddressRef(p, put.Rhs[0], g.Params().At(0)) {
		return false
	}
	sel, _ := ast.Unparen(put.Lhs[0]).(*ast.SelectorExpr)
	if !nativeCallAddressField(p, sel, b.field) || !nativeCallAddressRef(p, sel.X, cb.Params().At(0)) {
		return false
	}
	cap := planOrdinaryRetainedLiteral(p, q.with, body, map[*types.Var]ordinaryRetainedCaptureKind{
		g.Params().At(0): ordinaryRetainedValue,
	})
	if cap == nil || len(cap.captures) != 1 || cap.captures[0].object != g.Params().At(0) {
		return false
	}
	q.storage, q.capture = sel, cap
	return true
}

func (q *nativeModuleLoaderTransport) checkField() bool {
	p := q.core
	found := map[*ast.Ident]bool{}
	for _, file := range p.Files {
		parents := parentNodes(file)
		for n := range ast.Preorder(file) {
			sel, _ := n.(*ast.SelectorExpr)
			if sel == nil || p.Info.Uses[sel.Sel] != q.bind.field {
				continue
			}
			if !nativeCallAddressField(p, sel, q.bind.field) ||
				!types.Identical(p.Info.TypeOf(sel.X), types.NewPointer(q.bind.compiler)) {
				return false
			}
			found[sel.Sel] = true
			if sel == q.storage {
				continue
			}
			switch x := parents[sel].(type) {
			case *ast.BinaryExpr:
				if x.Op != token.EQL && x.Op != token.NEQ ||
					!(ast.Unparen(x.X) == sel && nativeBuiltinIterUniversal(p, x.Y, "nil") ||
						ast.Unparen(x.Y) == sel && nativeBuiltinIterUniversal(p, x.X, "nil")) {
					return false
				}
				q.nilTests[x] = true
			case *ast.TypeAssertExpr:
				if ast.Unparen(x.X) != sel {
					return false
				}
				site := q.projection(parents, x)
				if site == nil {
					return false
				}
				q.probes[x] = site
			default:
				return false
			}
		}
	}
	for id, obj := range p.Info.Uses {
		if obj == q.bind.field && !found[id] {
			return false // keyed literal construction also needs a real role
		}
	}
	return found[q.storage.Sel] && len(q.probes) != 0
}

func (q *nativeModuleLoaderTransport) projection(parents map[ast.Node]ast.Node, x *ast.TypeAssertExpr) *nativeModuleLoaderProjection {
	p, b := q.core, q.bind
	if x.Type == nil {
		return nil
	}
	i, _ := types.Unalias(p.Info.TypeOf(x.Type)).(*types.Interface)
	if i == nil || i.NumEmbeddeds() != 0 || i.NumMethods() != 1 || !i.IsMethodSet() {
		return nil
	}
	asked := i.Method(0)
	sig := asked.Type().(*types.Signature)
	if !q.checkMethodSignature(asked, sig) {
		return nil
	}
	a, _ := parents[x].(*ast.AssignStmt)
	if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 || ast.Unparen(a.Rhs[0]) != x {
		return nil
	}
	v, ok := nativeCallAddressGetVar(p, a.Lhs[0], true), nativeCallAddressGetVar(p, a.Lhs[1], true)
	block, _ := parents[a].(*ast.IfStmt)
	if v == nil || ok == nil || !types.Identical(v.Type(), i) || !types.Identical(ok.Type(), types.Typ[types.Bool]) ||
		block == nil || block.Init != a || !nativeCallAddressRef(p, block.Cond, ok) {
		return nil
	}
	var once *ast.CallExpr
	for id, obj := range p.Info.Uses {
		if obj == ok && ast.Unparen(block.Cond) != id {
			return nil
		}
		if obj != v {
			continue
		}
		sel, _ := parents[id].(*ast.SelectorExpr)
		if sel == nil || ast.Unparen(sel.X) != id || p.Info.Uses[sel.Sel] != asked {
			return nil
		}
		s := p.Info.Selections[sel]
		call, _ := parents[sel].(*ast.CallExpr)
		if once != nil || s == nil || s.Kind() != types.MethodVal || len(s.Index()) != 1 || s.Obj() != asked ||
			call == nil || ast.Unparen(call.Fun) != sel || call.Ellipsis.IsValid() || len(call.Args) != sig.Params().Len() ||
			call.Pos() <= block.Body.Pos() || call.End() >= block.Body.End() {
			return nil
		}
		once = call
	}
	if once == nil {
		return nil
	}
	ptr := types.NewPointer(b.concrete)
	s := types.NewMethodSet(ptr).Lookup(asked.Pkg(), asked.Name())
	var actual *types.Func
	if s != nil {
		actual, _ = s.Obj().(*types.Func)
		if actual == nil || len(s.Index()) != 1 || !types.Implements(ptr, i) {
			return nil
		}
		match := nativeCallAddressDecl(p, actual)
		recv := nativeCallAddressReceiver(p, match)
		if recv == nil || !types.Identical(recv.Type(), ptr) {
			return nil
		}
		q.providers[actual] = match
	} else if types.Implements(ptr, i) {
		return nil
	}
	return &nativeModuleLoaderProjection{x, block, v, asked, actual, once}
}

func (q *nativeModuleLoaderTransport) checkMethodSignature(f *types.Func, s *types.Signature) bool {
	if !f.Exported() || s.Variadic() || s.TypeParams().Len() != 0 || s.Results().Len() != 2 ||
		!types.Identical(s.Results().At(1).Type(), types.Universe.Lookup("error").Type()) {
		return false
	}
	first := s.Results().At(0).Type()
	query := types.NewPointer(q.bind.query)
	params := s.Params()
	switch f.Name() {
	case "LoadInitModules":
		return params.Len() == 0 && types.Identical(first, types.NewSlice(query))
	case "LoadModule", "LoadModuleWithMeta":
		if !types.Identical(first, query) {
			return false
		}
	case "LoadJSON", "LoadJSONWithMeta":
		if !exactRecursiveEmptyInterface(first) {
			return false
		}
	default:
		return false
	}
	n := 1
	if f.Name() == "LoadModuleWithMeta" || f.Name() == "LoadJSONWithMeta" {
		n = 2
	}
	return params.Len() == n && types.Identical(params.At(0).Type(), types.Typ[types.String]) &&
		(n == 1 || types.Identical(params.At(1).Type(), types.NewMap(types.Typ[types.String], types.Universe.Lookup("any").Type())))
}

// The command profile is closed: every installer is consumed by the real
// Compile call and takes exact NewModuleLoader output, not an open Go any
// or a custom provider. Nil still comes from the actual zero field.
func (q *nativeModuleLoaderTransport) checkOrigins(graph []*Package) bool {
	b := q.bind
	seen := map[*Package]bool{}
	for _, p := range graph {
		if p == nil || p.Type == nil || p.Info == nil || seen[p] {
			return false
		}
		seen[p] = true
		uses := map[*ast.Ident]bool{}
		for _, file := range p.Files {
			parents := parentNodes(file)
			for n := range ast.Preorder(file) {
				switch x := n.(type) {
				case *ast.CompositeLit:
					t := p.Info.TypeOf(x)
					if t != nil && types.Identical(t, b.compiler) && len(x.Elts) != 0 {
						return false
					}
					if t != nil && types.Identical(t, b.concrete) && x != ast.Unparen(q.value.X) {
						return false
					}
				case *ast.AssignStmt:
					for _, lhs := range x.Lhs {
						if t := p.Info.TypeOf(lhs); t != nil && types.Identical(t, b.compiler) {
							return false // no whole record write can replace the loader slot
						}
					}
				case *ast.Ident:
					if p.Info.Uses[x] == b.loader.Obj() && !q.typeMention(p, parents, x) {
						return false
					}
				}
				x, _ := n.(*ast.CallExpr)
				if x == nil {
					continue
				}
				id, fn := nativeRetainedIterFunctionObject(p.Info, x.Fun)
				if fn != b.withLoader {
					continue
				}
				if len(x.Args) != 1 || x.Ellipsis.IsValid() || !types.Identical(p.Info.TypeOf(x), b.option) {
					return false
				}
				prod, _ := ast.Unparen(x.Args[0]).(*ast.CallExpr)
				if prod == nil || len(prod.Args) != 1 || prod.Ellipsis.IsValid() ||
					!types.Identical(p.Info.TypeOf(prod), b.loader) {
					return false
				}
				nid, nfn := nativeRetainedIterFunctionObject(p.Info, prod.Fun)
				host, _ := parents[x].(*ast.CallExpr)
				if nfn != b.newLoader || host == nil || host.Ellipsis.IsValid() {
					return false
				}
				_, cfn := nativeRetainedIterFunctionObject(p.Info, host.Fun)
				joined := false
				for i, arg := range host.Args {
					joined = joined || i > 0 && ast.Unparen(arg) == x
				}
				if cfn != b.compile || !joined {
					return false
				}
				q.options[x], uses[id], uses[nid] = prod, true, true
			}
		}
		for id, o := range p.Info.Uses {
			if (o == b.withLoader || o == b.newLoader) && !uses[id] {
				return false
			}
		}
	}
	return seen[q.core] && len(q.options) != 0
}

// A named empty Go interface is not a package-wide any profile. Its
// physical declarations are only the virgin compiler slot, the checked
// native producer result, and the checked option's captured formal.
func (q *nativeModuleLoaderTransport) typeMention(p *Package, parents map[ast.Node]ast.Node, id *ast.Ident) bool {
	if p != q.core {
		return false
	}
	field, _ := parents[id].(*ast.Field)
	if field == nil || ast.Unparen(field.Type) != id {
		return false
	}
	if len(field.Names) == 1 && p.Info.Defs[field.Names[0]] == q.bind.field {
		return true
	}
	list, _ := parents[field].(*ast.FieldList)
	if list == nil {
		return false
	}
	shape, _ := parents[list].(*ast.FuncType)
	if shape == nil {
		return false
	}
	return shape == q.factory.Type && list == shape.Results || shape == q.with.Type && list == shape.Params
}
