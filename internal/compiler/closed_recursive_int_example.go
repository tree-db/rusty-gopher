package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// These are exact retained original source declarations and typed direct use
// sites, not a Go-to-host List adapter. The first closed caller model is a
// stdout Example in an external test package. Other callers, exported native
// ABI, pointer escapes, and recovery from pointer traps stay outside it.
type recursiveIntExample struct {
	root, ctor *ast.FuncDecl
	p, impl    *Package
	family     *recursiveScalarBodyFamily
	bodies     map[*ast.FuncDecl]string
	records    map[*ast.TypeSpec]bool // true means same-node weak-edge layout
	ctorSymbol string
	owner      *types.Var
	calls      []recursiveIntExampleCall
	outer      *recursiveOuterIntExample
	outerRoots map[*ast.FuncDecl]*recursiveOuterIntExample
	unit       *preparedRecursiveOuterReadPairUnit
	eachUnit   *preparedRecursiveOuterEachUnit
	tableUnits map[*ast.FuncDecl]*preparedRecursiveOuterPointerTableUnit
	liveUnits map[*ast.FuncDecl]*preparedRecursiveOuterLiveUnit
	sliceAssert *preparedRecursiveOuterSliceAssertion
	unitDocs   map[*ast.FuncDecl]*recursiveOuterIntExample
}

type recursiveIntExampleCall struct {
	head  *types.Var
	fn    *types.Func
	ints  []ast.Expr
	cb    *ast.FuncLit
	form  *types.Var
}

func (c *Compiler) collectRecursiveIntExamples() {
	if (!c.stdoutExampleSelection && !(c.unitExamplesSelection && len(c.testRoots) >= 1 && len(c.testRoots) <= 8)) ||
		!c.standardFmtErrors || c.rustLayout != nil || len(c.pkgs) != 2 || len(c.testExamples) == 0 || len(c.testExamples) > 16 {
		return
	}
	if q := c.prepareRecursiveOuterIntExample(); q != nil {
		c.recursiveIntExample = q
		c.usesPtr, c.usesSlice, c.usesTypedPanic = true, true, true
		if q.sliceAssert != nil { c.usesPlainSlicePrint = true }
		return
	}
	if !c.stdoutExampleSelection || len(c.testExamples) != 1 {
		return // the ordinary external producer path is still exactly one stdout root
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		impl := p.externalOwner
		if impl == nil || p.ForTest != impl.ImportPath || len(p.Files) != 1 || len(impl.Files) != 1 ||
			p.rebuiltFmt != nil || len(impl.TestGoFiles) != 0 {
			continue
		}
		// No new imports or startup behavior are hidden by the selected
		// caller body. Require precisely the physically selected owner
		// and the opaque canonical fmt package.
		imports := map[string]bool{}
		for _, spec := range p.Files[0].Imports {
			var obj types.Object
			if spec.Name == nil {
				obj = p.Info.Implicits[spec]
			} else if spec.Name.Name != "." && spec.Name.Name != "_" {
				obj = p.Info.Defs[spec.Name]
			}
			b, ok := obj.(*types.PkgName)
			if !ok || imports[b.Imported().Path()] ||
				b.Imported() != impl.Type && b.Imported().Path() != "fmt" {
				return
			}
			imports[b.Imported().Path()] = true
		}
		if len(imports) != 2 || !imports[impl.Type.Path()] || !imports["fmt"] {
			return
		}
		var root *ast.FuncDecl
		for _, d := range p.Files[0].Decls {
			if f, ok := d.(*ast.FuncDecl); ok {
				fn, _ := p.Info.Defs[f.Name].(*types.Func)
				if _, selected := c.testExamples[fn]; !selected || root != nil {
					return
				}
				root = f
			} else if g, ok := d.(*ast.GenDecl); !ok || g.Tok != token.IMPORT {
				return
			}
		}
		if root == nil || root.Body == nil || len(root.Body.List) < 2 {
			return
		}
		local, expression := listAssign(root.Body.List[0], token.DEFINE)
		id, ok := local.(*ast.Ident)
		call, callOK := ast.Unparen(expression).(*ast.CallExpr)
		if !ok || !callOK || len(call.Args) != 0 || call.Ellipsis.IsValid() {
			return
		}
		namedCall, ok := ast.Unparen(call.Fun).(*ast.IndexExpr)
		if !ok {
			return
		}
		factory, ok := ast.Unparen(namedCall.X).(*ast.SelectorExpr)
		if !ok {
			return
		}
		pkgID, _ := ast.Unparen(factory.X).(*ast.Ident)
		pkgBound, _ := p.Info.Uses[pkgID].(*types.PkgName)
		wanted, _ := p.Info.Uses[factory.Sel].(*types.Func)
		inst, instOK := p.Info.Instances[factory.Sel]
		if pkgBound == nil || pkgBound.Imported() != impl.Type || wanted == nil || wanted.Pkg() != impl.Type ||
			wanted.Parent() != impl.Type.Scope() || !instOK || inst.TypeArgs.Len() != 1 ||
			inst.TypeArgs.At(0) != types.Typ[types.Int] {
			return
		}
		holder, ok := p.Info.Defs[id].(*types.Var)
		owner := listPointer(p.Info.TypeOf(call))
		if !ok || id.Name == "_" || owner == nil || owner.Obj().Pkg() != impl.Type ||
			!types.Identical(holder.Type(), p.Info.TypeOf(call)) {
			return
		}
		st, ok := owner.Underlying().(*types.Struct)
		if !ok {
			return
		}
		var node *concreteRecursiveScalarLayout
		for i := 0; i < st.NumFields(); i++ {
			if k := listPointer(st.Field(i).Type()); k != nil {
				if node == nil {
					node = checkedConcreteRecursiveScalarLayout(k)
				}
				if node == nil || !types.Identical(node.runtime.named, k) {
					return
				}
			}
		}
		outside := checkedConcreteRecursiveScalarOwnerLayout(owner, node)
		if outside == nil {
			return
		}
		f := &recursiveScalarBodyFamily{node: node, owner: outside, nodeSymbol: name(node.runtime.named.Obj().Name()) + "_int",
			ownerSymbol: name(owner.Obj().Name()) + "_int"}
		q := &recursiveIntExample{root: root, p: p, impl: impl, family: f, owner: holder, ctorSymbol: name(wanted.Name()) + "_int",
			records: map[*ast.TypeSpec]bool{}}
		for _, raw := range impl.Files[0].Decls {
			switch d := raw.(type) {
			case *ast.GenDecl:
				if d.Tok != token.TYPE {
					return // no package state or startup is delegated here
				}
				for _, raw := range d.Specs {
					s := raw.(*ast.TypeSpec)
					if s.Assign.IsValid() || s.TypeParams == nil || s.Name.Name == "_" {
						return
					}
					switch impl.Info.Defs[s.Name] {
					case owner.Origin().Obj():
						q.records[s] = false
					case node.runtime.named.Origin().Obj():
						q.records[s] = true
					default:
						return
					}
				}
			case *ast.FuncDecl:
				if d.Recv == nil {
					if impl.Info.Defs[d.Name] != wanted || q.ctor != nil {
						return
					}
					q.ctor = d
				}
			default:
				return
			}
		}
		if len(q.records) != 2 || q.ctor == nil ||
			q.ctorSymbol == q.family.nodeSymbol || q.ctorSymbol == q.family.ownerSymbol {
			return
		}
		q.bodies, _ = f.prepareRecursiveScalarBodies(impl, q.ctor, q.ctorSymbol)
		// Admit only a complete producer inventory. The proof walker did not
		// install a staged body or accidentally skip an unsupported operation.
		if q.bodies == nil || len(q.bodies) != 1+owner.NumMethods()+node.runtime.named.NumMethods() {
			return
		}
		seenCallback := false
		for _, stmt := range root.Body.List[1:] {
			edge, ok := q.checkedCall(c, stmt)
			if !ok {
				return
			}
			seenCallback = seenCallback || edge.cb != nil
			q.calls = append(q.calls, edge)
		}
		if !seenCallback {
			return
		}
		c.recursiveIntExample = q
		c.usesPtr = true
		return
	}
}

func (q *recursiveIntExample) checkedCall(c *Compiler, stmt ast.Stmt) (recursiveIntExampleCall, bool) {
	var out recursiveIntExampleCall
	expr, ok := stmt.(*ast.ExprStmt)
	if !ok {
		return out, false
	}
	call, ok := ast.Unparen(expr.X).(*ast.CallExpr)
	if !ok || call.Ellipsis.IsValid() {
		return out, false
	}
	sel, ok := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if !ok {
		return out, false
	}
	info := q.p.Info
	pick := info.Selections[sel]
	if pick == nil || pick.Kind() != types.MethodVal || len(pick.Index()) != 1 {
		return out, false
	}
	fn, ok := pick.Obj().(*types.Func)
	if !ok {
		return out, false
	}
	sig := fn.Type().(*types.Signature)
	out.fn = fn
	if sig.Recv() == nil || sig.Results().Len() != 0 || len(call.Args) != sig.Params().Len() ||
		!types.Identical(pick.Recv(), sig.Recv().Type()) {
		return out, false
	}
	component := []*types.Named{q.family.node.runtime.named, q.family.owner.named}
	if listIdent(info, sel.X) == q.owner {
		if bindRecursiveScalarMethod(component[1], fn, component) == nil {
			return out, false
		}
		for i, a := range call.Args {
			// Exactly valued builtin int constants have no call or commit
			// order effect; the ordinary expression renderer emits their
			// native value, not an assumed list element.
			t := info.Types[a]
			if t.Value == nil || sig.Params().At(i).Type() != types.Typ[types.Int] ||
				(t.Type != types.Typ[types.Int] && t.Type != types.Typ[types.UntypedInt]) {
				return out, false
			}
		}
		out.ints = call.Args
		return out, true
	}
	field, ok := ast.Unparen(sel.X).(*ast.SelectorExpr)
	if !ok || listIdent(info, field.X) != q.owner || len(call.Args) != 1 ||
		bindRecursiveScalarMethod(component[0], fn, component) == nil {
		return out, false
	}
	proof := recursiveScalarBody{q: q.family, p: q.p}
	_, f, edge := proof.field(info.Selections[field])
	if f == nil || edge || !q.family.owner.targets[f] || !types.Identical(f.Type(), pick.Recv()) {
		return out, false
	}
	cb, ok := ast.Unparen(call.Args[0]).(*ast.FuncLit)
	if !ok || len(cb.Body.List) == 0 {
		return out, false
	}
	cs := info.TypeOf(cb).(*types.Signature)
	if !types.Identical(cs, sig.Params().At(0).Type()) || cs.Variadic() ||
		cs.Params().Len() != 1 || cs.Params().At(0).Type() != types.Typ[types.Int] ||
		cs.Params().At(0).Name() == "_" || cs.Params().At(0).Name() == "" || cs.Results().Len() != 0 {
		return out, false
	}
	param := cs.Params().At(0)
	for _, stmt := range cb.Body.List {
		e, ok := stmt.(*ast.ExprStmt)
		if !ok {
			return out, false
		}
		cl, ok := ast.Unparen(e.X).(*ast.CallExpr)
		if !ok || cl.Ellipsis.IsValid() || len(cl.Args) != 1 || listIdent(info, cl.Args[0]) != param {
			return out, false
		}
		stock := c.standardImportedFunc(q.p, cl)
		if !plainPrintlnIdentity(stock) || c.pkgs["fmt"] != nil {
			return out, false
		}
	}
	out.cb, out.form, out.head = cb, param, f
	return out, true
}

func (q *recursiveIntExample) ownsRoot(p *Package, f *ast.FuncDecl) bool {
	return q != nil && q.p == p && (q.root == f || q.outerRoots[f] != nil)
}

func (q *recursiveIntExample) emitRoot(e Emitter, f *ast.FuncDecl, ex testExample) string {
	e.example = true
	if entry := q.outerRoots[f]; entry != nil {
		return wrapGoExampleBody(entry.render(e), ex)
	}
	holder := e.object(q.owner, q.owner.Name())
	ns := "crate::" + packageName(q.impl.ImportPath) + "::"
	var body strings.Builder
	fmt.Fprintf(&body, "let %s = %s%s();\n", holder, ns, q.ctorSymbol)
	for _, call := range q.calls {
		m := name(call.fn.Name())
		if call.cb == nil {
			args := []string{holder + ".clone()"}
			for _, a := range call.ints {
				args = append(args, e.eval(a, types.Typ[types.Int]))
			}
			fmt.Fprintf(&body, "%s%s::%s(%s);\n", ns, q.family.ownerSymbol, m, strings.Join(args, ", "))
			continue
		}
		// Complete the original field dereference before creating and
		// lending the no-capture callback, then call the real producer.
		fmt.Fprintf(&body, "{ let _g_graph_receiver = %s.with(|p| p.%s.clone());\n", holder, name(call.head.Name()))
		param := e.object(call.form, call.form.Name())
		fmt.Fprintf(&body, "let mut _g_graph_cb = |%s: i64| {\n%s};\n", param, e.seq(call.cb.Body.List, nil))
		fmt.Fprintf(&body, "%s%s::%s(_g_graph_receiver, Some(&mut _g_graph_cb)); }\n", ns, q.family.nodeSymbol, m)
	}
	return wrapGoExampleBody(body.String(), ex)
}

// Keep the ordinary generic planners outside these exact prepared declarations.
func (q *recursiveIntExample) ownsFunction(p *Package, f *ast.FuncDecl) bool {
	if q == nil {
		return false
	}
	return q.impl == p && q.bodies[f] != "" || q.ownsRoot(p, f) ||
		q.p == p && q.outer != nil && (q.outer.producer.bodies[f] != "" || q.unitDocs[f] != nil ||
			q.unit != nil && (q.unit.empty == f || q.unit.seeded == f) ||
			q.eachUnit != nil && q.eachUnit.root == f || q.tableUnits[f] != nil || q.liveUnits[f] != nil ||
			q.sliceAssert != nil && q.sliceAssert.decl == f)
}

func (q *recursiveIntExample) ownsRecord(p *Package, n *ast.TypeSpec) bool {
	if q == nil {
		return false
	}
	if q.impl == p {
		_, ok := q.records[n]
		return ok
	}
	return q.p == p && q.outer != nil && q.outer.producer.decl == n
}
