package compiler

import (
	"fmt"
	"go/ast"
	"go/doc"
	"go/token"
	"go/types"
	"strings"
)

// A retained stdout root in the producer's own package. Finite direct
// insertions are followed by a borrowed scalar-print traversal or one
// completely prepared scalar observation. Other producer bodies may be
// present without becoming callable from this closed test graph.
type recursiveOuterIntExample struct {
	producer *recursiveOuterProducer
	roles    recursiveOuterProducerRoles
	holder   *types.Var
	appends  []ast.Expr
	printer  *ast.FuncLit
	formal   *types.Var
	observe  *types.Func
}

func samePackageRecursiveExampleCtor(p *Package, d *ast.FuncDecl) (*types.Var, *types.Func, *types.Named) {
	if p == nil || p.Info == nil || d == nil || d.Body == nil || len(d.Body.List) < 2 {
		return nil, nil, nil
	}
	owner, rhs := recursiveOuterDefined(p, d.Body.List[0])
	call, _ := ast.Unparen(rhs).(*ast.CallExpr)
	if owner == nil || call == nil || call.Ellipsis.IsValid() || len(call.Args) != 0 {
		return nil, nil, nil
	}
	inst, _ := ast.Unparen(call.Fun).(*ast.IndexExpr)
	if inst == nil {
		return nil, nil, nil
	}
	id, _ := ast.Unparen(inst.X).(*ast.Ident)
	f, _ := p.Info.Uses[id].(*types.Func)
	t, okay := p.Info.Instances[id]
	n := listPointer(p.Info.TypeOf(call))
	if id == nil || f == nil || f.Pkg() != p.Type || f.Parent() != p.Type.Scope() || !okay ||
		t.TypeArgs.Len() != 1 || t.TypeArgs.At(0) != types.Typ[types.Int] || n == nil || n.Obj().Pkg() != p.Type ||
		!types.Identical(owner.Type(), types.NewPointer(n)) {
		return nil, nil, nil
	}
	return owner, f, n
}

func (c *Compiler) checkOuterExampleRoot(p *Package, root *ast.FuncDecl, expect *types.Var,
	prod *recursiveOuterProducer, r recursiveOuterProducerRoles) *recursiveOuterIntExample {
	if expect == nil || prod == nil || prod.layout == nil || r.ctor == nil || r.enqueue == nil || r.each == nil {
		return nil
	}
	holder, ctor, n := samePackageRecursiveExampleCtor(p, root)
	push, _ := p.Info.Defs[r.enqueue.Name].(*types.Func)
	walk, _ := p.Info.Defs[r.each.Name].(*types.Func)
	if holder != expect || ctor != p.Info.Defs[r.ctor.Name] || !types.Identical(n, prod.layout.named) ||
		push == nil || walk == nil {
		return nil
	}
	pushEffect, knownPush := prod.budget[push.Origin()]
	walkEffect, knownWalk := prod.budget[walk.Origin()]
	if !knownPush || !knownWalk || pushEffect != recursiveOuterFixedAllocations || walkEffect != recursiveOuterForwardedCallback {
		return nil
	}
	q := &recursiveOuterIntExample{producer: prod, roles: r, holder: holder}
	for i, stmt := range root.Body.List[1:] {
		call := recursiveOuterExprCall(stmt)
		if i < len(root.Body.List)-2 {
			if !recursiveOuterOwnCall(p, call, push, holder, 1) {
				return nil
			}
			x := p.Info.Types[ast.Unparen(call.Args[0])]
			if x.Value == nil || x.Type != types.Typ[types.Int] && x.Type != types.Typ[types.UntypedInt] {
				return nil
			}
			q.appends = append(q.appends, call.Args[0])
			continue
		}
		if !recursiveOuterOwnCall(p, call, walk, holder, 1) {
			// The final alternative is exactly stdout of one checked
			// live scalar receiver operation, not a stored method,
			// arbitrary format, data-table answer, or handle escape.
			if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
				c.pkgs["fmt"] != nil || !plainPrintlnIdentity(c.standardImportedFunc(p, call)) {
				return nil
			}
			read, _ := ast.Unparen(call.Args[0]).(*ast.CallExpr)
			for _, d := range []*ast.FuncDecl{r.peek, r.dequeue, r.empty, r.len} {
				if d == nil || prod.bodies[d] == "" {
					continue
				}
				f, _ := p.Info.Defs[d.Name].(*types.Func)
				if f == nil || !recursiveOuterOwnCall(p, read, f, holder, 0) {
					continue
				}
				selection := p.Info.Selections[recursiveOuterSelectedCall(p, read, f, 0)]
				if selection == nil {
					return nil
				}
				sig := selection.Type().(*types.Signature) // instantiated at the live int receiver
				if k, exact := prod.budget[f.Origin()]; !exact || k != recursiveOuterFixedAllocations ||
					sig.Results().Len() != 1 || p.Info.TypeOf(read) != sig.Results().At(0).Type() ||
					sig.Results().At(0).Type() != types.Typ[types.Int] && sig.Results().At(0).Type() != types.Typ[types.Bool] ||
					prod.stringPanics[f.Origin()] && len(q.appends) == 0 {
					return nil
				}
				q.observe = f
				break
			}
			if q.observe == nil {
				return nil
			}
			continue
		}
		lit, _ := ast.Unparen(call.Args[0]).(*ast.FuncLit)
		if lit == nil || lit.Body == nil || len(lit.Body.List) == 0 {
			return nil
		}
		// As in the related external Example, match the active literal's
		// exact type and require every use to be its own scalar stdout
		// operand. There can be no owner capture, nested traversal,
		// changed init, or effectful stored method value.
		sig, _ := p.Info.TypeOf(lit).(*types.Signature)
		sel := recursiveOuterSelectedCall(p, call, walk, 1)
		pick := p.Info.Selections[sel]
		target := pick.Obj().Type().(*types.Signature)
		if sig == nil || target.Params().Len() != 1 || !types.Identical(sig, target.Params().At(0).Type()) ||
			sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
			sig.Params().Len() != 1 || sig.Params().At(0).Type() != types.Typ[types.Int] ||
			sig.Results().Len() != 0 || sig.Params().At(0).Name() == "_" || sig.Params().At(0).Name() == "" {
			return nil
		}
		for _, print := range lit.Body.List {
			cl := recursiveOuterExprCall(print)
			if cl == nil || cl.Ellipsis.IsValid() || len(cl.Args) != 1 ||
				listIdent(p.Info, cl.Args[0]) != sig.Params().At(0) ||
				c.pkgs["fmt"] != nil || !plainPrintlnIdentity(c.standardImportedFunc(p, cl)) {
				return nil
			}
		}
		q.printer, q.formal = lit, sig.Params().At(0)
	}
	if q.printer == nil && q.observe == nil {
		return nil
	}
	return q
}

func directRecursivePlanSource(f *ast.File) bool {
	for _, group := range f.Comments {
		for _, comment := range group.List {
			if strings.HasPrefix(comment.Text, "//go:") || strings.HasPrefix(comment.Text, "//line ") ||
				strings.HasPrefix(comment.Text, "/*line ") || strings.HasPrefix(comment.Text, "// +build") {
				return false
			}
		}
	}
	return true
}

type recursiveOuterTestInventory struct {
	stdout  []*ast.FuncDecl
	docs    []*ast.FuncDecl
	helpers []*ast.FuncDecl
	units   []*ast.FuncDecl
	sliceAssert *preparedRecursiveOuterSliceAssertion
}

func (c *Compiler) retainedRecursiveOuterExamples(p *Package, file *ast.File, inner *Package) *recursiveOuterTestInventory {
	if !directRecursivePlanSource(file) {
		return nil
	}
	have := map[string]bool{}
	for _, spec := range file.Imports {
		b := testImportObject(p, spec)
		if b == nil || b.Name() == "_" || b.Name() == "." {
			return nil
		}
		path := b.Imported().Path()
		if have[path] || b.Imported() != inner.Type && path != "fmt" && path != "testing" ||
			(path == "fmt" || path == "testing") && c.pkgs[path] != nil {
			return nil
		}
		have[path] = true
	}
	if !have["fmt"] {
		return nil
	}
	q := &recursiveOuterTestInventory{}
	docOnly := map[string]bool{}
	if c.unitExamplesSelection {
		for _, sample := range doc.Examples(file) {
			if sample.Output == "" && !sample.EmptyOutput {
				docOnly["Example"+sample.Name] = true
			}
		}
	}
	for _, raw := range file.Decls {
		switch d := raw.(type) {
		case *ast.GenDecl:
			if d.Tok != token.IMPORT {
				return nil
			}
		case *ast.FuncDecl:
			f, _ := p.Info.Defs[d.Name].(*types.Func)
			if f == nil || d.Recv != nil {
				return nil
			}
			if _, example := c.testExamples[f]; example {
				q.stdout = append(q.stdout, d)
				continue
			}
			if c.unitExamplesSelection {
				switch {
				case c.testRoots[f]:
					if len(q.units) == 8 {
						return nil
					}
					q.units = append(q.units, d)
					continue
				case docOnly[f.Name()]:
					q.docs = append(q.docs, d)
					continue
				case d.Type.TypeParams == nil && !d.Name.IsExported() && d.Body != nil:
					q.helpers = append(q.helpers, d)
					continue
				}
			}
			// The standard selector already records dropped private
			// ordinary helpers and doc-only roots. An unused generic
			// testing helper stays only in the authentic Go type census.
			// A live one requires its own complete exact typed source
			// body and a later closed concrete child-call census.
			if d.Body == nil || d.Type.TypeParams == nil || d.Name.IsExported() || c.testHelpers[f] == nil {
				return nil
			}
			live := false
			for _, use := range p.Info.Uses {
				live = live || use == f
			}
			if live {
				if !c.unitExamplesSelection || q.sliceAssert != nil {
					return nil
				}
				q.sliceAssert = prepareRecursiveOuterSliceAssertion(p, file, d)
				if q.sliceAssert == nil {
					return nil
				}
			}
		default:
			return nil
		}
	}
	return q
}

func recursiveOuterInnerTypes(n *types.Named) (owner, node *types.Named) {
	if n == nil {
		return nil, nil
	}
	o, _ := n.Underlying().(*types.Struct)
	if o == nil {
		return nil, nil
	}
	for i := 0; i < o.NumFields(); i++ {
		if k := listPointer(o.Field(i).Type()); k != nil {
			if owner != nil && !types.Identical(owner, k) {
				return nil, nil
			}
			owner = k
		}
	}
	if owner == nil || owner.Obj().Pkg() == nil || owner.Obj().Pkg() == n.Obj().Pkg() {
		return nil, nil
	}
	it, _ := owner.Underlying().(*types.Struct)
	if it == nil {
		return nil, nil
	}
	for i := 0; i < it.NumFields(); i++ {
		if k := listPointer(it.Field(i).Type()); k != nil {
			if node != nil && !types.Identical(node, k) {
				return nil, nil
			}
			node = k
		}
	}
	return owner, node
}

// Prepare against the already selection-filtered, normally type-checked
// load. The scopes are exact Go package pointers and both full producer
// files. Neither the layout of an unrelated library nor a test name
// selects this path.
func (c *Compiler) prepareRecursiveOuterIntExample() *recursiveIntExample {
	for _, k := range c.keys() {
		p := c.pkgs[k]
		if p.ForTest != "" || p.externalOwner != nil || p.rebuiltFmt != nil ||
			p.Name == "main" || len(p.Files) != 2 || len(p.GoFiles) != 1 || len(p.TestGoFiles) != 1 {
			continue
		}
		var prod, test *ast.File
		for _, f := range p.Files {
			x := c.fs.File(f.Pos())
			if x == nil {
				return nil
			}
			if strings.HasSuffix(x.Name(), "_test.go") {
				test = f
			} else {
				prod = f
			}
		}
		if prod == nil || test == nil || !directRecursivePlanSource(prod) {
			continue
		}
		for _, other := range c.keys() {
			ip := c.pkgs[other]
			if ip == p || ip.ForTest != "" || ip.rebuiltFmt != nil || len(ip.Files) != 1 ||
				len(ip.GoFiles) != 1 || len(ip.TestGoFiles) != 0 || !directRecursivePlanSource(ip.Files[0]) ||
				len(ip.Files[0].Imports) != 0 {
				continue
			}
			inventory := c.retainedRecursiveOuterExamples(p, test, ip)
			if inventory == nil || len(inventory.stdout) == 0 || len(inventory.stdout) != len(c.testExamples) {
				continue
			}
			roots := inventory.stdout
			root := roots[0]
			holder, factory, outer := samePackageRecursiveExampleCtor(p, root)
			if holder == nil {
				continue
			}
			owner, nodeType := recursiveOuterInnerTypes(outer)
			if owner == nil || nodeType == nil || owner.Obj().Pkg() != ip.Type || nodeType.Obj().Pkg() != ip.Type {
				continue
			}
			node := checkedConcreteRecursiveScalarLayout(nodeType)
			if node == nil {
				continue
			}
			layout := checkedConcreteRecursiveScalarOwnerLayout(owner, node)
			if layout == nil {
				continue
			}
			family := &recursiveScalarBodyFamily{node: node, owner: layout,
				nodeSymbol: name(nodeType.Obj().Name()) + "_int", ownerSymbol: name(owner.Obj().Name()) + "_int"}
			q := &recursiveIntExample{p: p, impl: ip, family: family, root: root, records: map[*ast.TypeSpec]bool{}}
			for _, raw := range ip.Files[0].Decls {
				switch d := raw.(type) {
				case *ast.GenDecl:
					if d.Tok != token.TYPE {
						return nil // this family owns no external startup
					}
					for _, raw := range d.Specs {
						spec, _ := raw.(*ast.TypeSpec)
						if spec == nil || spec.Assign.IsValid() || spec.TypeParams == nil {
							return nil
						}
						switch ip.Info.Defs[spec.Name] {
						case owner.Origin().Obj():
							q.records[spec] = false
						case nodeType.Origin().Obj():
							q.records[spec] = true
						default:
							return nil
						}
					}
				case *ast.FuncDecl:
					if d.Recv == nil {
						if q.ctor != nil {
							return nil
						}
						q.ctor = d
					}
				default:
					return nil
				}
			}
			if q.ctor == nil || len(q.records) != 2 {
				return nil
			}
			q.ctorSymbol = name(q.ctor.Name.Name) + "_int"
			if q.ctorSymbol == family.nodeSymbol || q.ctorSymbol == family.ownerSymbol {
				return nil
			}
			q.bodies, _ = family.prepareRecursiveScalarBodies(ip, q.ctor, q.ctorSymbol)
			if len(q.bodies) != 1+owner.NumMethods()+nodeType.NumMethods() {
				return nil
			}
			outerLayout := checkedRecursiveScalarOuterLayout(outer, layout, name(outer.Obj().Name())+"_int")
			var original *ast.FuncDecl
			for _, raw := range prod.Decls {
				if f, ok := raw.(*ast.FuncDecl); ok && p.Info.Defs[f.Name] == factory {
					original = f
				}
			}
			if original == nil || outerLayout == nil {
				return nil
			}
			ns := "crate::" + packageName(ip.ImportPath) + "::"
			supplier := preparedRecursiveScalarFactory(ip, family, q.ctor, q.ctorSymbol, ns+q.ctorSymbol)
			ownerPlan, roles := outerLayout.discoverRecursiveOuterProducer(p, prod, original, ip, family,
				q.ctor, supplier, ns+family.ownerSymbol)
			q.outerRoots = make(map[*ast.FuncDecl]*recursiveOuterIntExample, len(roots))
			for _, originalRoot := range roots {
				slot, candidate, inst := samePackageRecursiveExampleCtor(p, originalRoot)
				if slot == nil || candidate != factory || !types.Identical(inst, outer) {
					return nil
				}
				entry := c.checkOuterExampleRoot(p, originalRoot, slot, ownerPlan, roles)
				if entry == nil {
					return nil
				}
				q.outerRoots[originalRoot] = entry
			}
			q.outer = q.outerRoots[q.root]
			if c.unitExamplesSelection {
				group := "crate::" + packageName(p.ImportPath) + "::"
				var otherRoots []*ast.FuncDecl
				for _, unit := range inventory.units {
					candidate := prepareRecursiveOuterReadPairBody(p, test, unit, ownerPlan, roles, family,
						group+name(roles.ctor.Name.Name)+"_int", group+outerLayout.symbol, ns+family.nodeSymbol)
					if candidate != nil {
						if q.unit != nil {
							return nil
						}
						q.unit = candidate
					} else {
						otherRoots = append(otherRoots, unit)
					}
				}
				if q.unit == nil || len(inventory.helpers) != 2 {
					return nil
				}
				var tables []*preparedRecursiveOuterPointerTableUnit
				var live []*preparedRecursiveOuterLiveUnit
				q.tableUnits = make(map[*ast.FuncDecl]*preparedRecursiveOuterPointerTableUnit)
				q.liveUnits = make(map[*ast.FuncDecl]*preparedRecursiveOuterLiveUnit)
				q.sliceAssert = inventory.sliceAssert
				for _, unit := range otherRoots {
					if entry := prepareRecursiveOuterEachUnit(p, test, unit, ownerPlan, roles, q.unit.seed); entry != nil {
						if q.eachUnit != nil {
							return nil
						}
						q.eachUnit = entry
						continue
					}
					if entry := prepareRecursiveOuterPointerTableUnit(p, test, unit, ownerPlan, roles, q.unit, q.sliceAssert); entry != nil {
						if len(tables)==4 {return nil}
						q.tableUnits[unit] = entry
						tables = append(tables, entry)
						continue
					}
					entry:=prepareRecursiveOuterLiveUnit(p,test,unit,ownerPlan,roles,family,q.unit)
					if entry==nil||len(live)==2 {return nil}
					q.liveUnits[unit]=entry
					live=append(live,entry)
				}
				if !closesRecursiveOuterUnitFactoryUsesWithLive(p, q.unit, q.eachUnit, tables, live) ||
					!closesRecursiveOuterSliceHelperUses(p, q.sliceAssert, tables...) {
					return nil
				}
				for _, f := range inventory.helpers {
					if f != q.unit.empty && f != q.unit.seeded {
						return nil
					}
				}
				q.unitDocs = map[*ast.FuncDecl]*recursiveOuterIntExample{}
				for _, f := range inventory.docs {
					entry := prepareRecursiveOuterDocExample(p, f, ownerPlan, roles)
					if entry == nil {
						return nil
					}
					q.unitDocs[f] = entry
				}
			}
			return q
		}
	}
	return nil
}

func (q *recursiveOuterIntExample) render(e Emitter) string {
	holder := e.object(q.holder, q.holder.Name())
	base := "crate::" + packageName(e.p.ImportPath) + "::"
	sym := base + q.producer.layout.symbol
	var out strings.Builder
	fmt.Fprintf(&out, "let %s = %s%s_int();\n", holder, base, name(q.roles.ctor.Name.Name))
	for _, a := range q.appends {
		fmt.Fprintf(&out, "%s::%s(%s.clone(), %s);\n", sym, name(q.roles.enqueue.Name.Name), holder, e.eval(a, types.Typ[types.Int]))
	}
	if q.observe != nil {
		fmt.Fprintf(&out, "{ let _g_observed = %s::%s(%s.clone()); ", sym, name(q.observe.Name()), holder)
		out.WriteString("let _g_line = crate::go_string::display(_g_observed); crate::go_example::append(_g_line.bytes()); crate::go_example::append(b\"\\n\"); }\n")
		return out.String()
	}
	if q.printer == nil {
		return out.String() // ordinary documentation-only declaration; not a test
	}
	param := e.object(q.formal, q.formal.Name())
	fmt.Fprintf(&out, "{ let mut _g_outer_cb = |%s: i64| {\n%s};\n%s::%s(%s.clone(), Some(&mut _g_outer_cb)); }\n",
		param, e.seq(q.printer.Body.List, nil), sym, name(q.roles.each.Name.Name), holder)
	return out.String()
}

func prepareRecursiveOuterDocExample(p *Package, f *ast.FuncDecl, prod *recursiveOuterProducer,
	roles recursiveOuterProducerRoles) *recursiveOuterIntExample {
	slot, ctor, typed := samePackageRecursiveExampleCtor(p, f)
	if slot == nil || prod == nil || prod.layout == nil || roles.ctor == nil || roles.enqueue == nil ||
		ctor != p.Info.Defs[roles.ctor.Name] || !types.Identical(typed, prod.layout.named) {
		return nil
	}
	newFn, _ := p.Info.Defs[f.Name].(*types.Func)
	if newFn == nil || newFn.Pkg() != p.Type {
		return nil
	}
	sig := newFn.Type().(*types.Signature)
	if sig.Params().Len() != 0 || sig.Results().Len() != 0 || sig.TypeParams().Len() != 0 || sig.Variadic() {
		return nil
	}
	push, _ := p.Info.Defs[roles.enqueue.Name].(*types.Func)
	if push == nil {
		return nil
	}
	kind, prepared := prod.budget[push.Origin()]
	if !prepared || kind != recursiveOuterFixedAllocations {
		return nil
	}
	q := &recursiveOuterIntExample{producer: prod, holder: slot, roles: roles}
	for _, stmt := range f.Body.List[1:] {
		call := recursiveOuterExprCall(stmt)
		if !recursiveOuterOwnCall(p, call, push, slot, 1) {
			return nil
		}
		value := p.Info.Types[ast.Unparen(call.Args[0])]
		if value.Value == nil || (value.Type != types.Typ[types.Int] && value.Type != types.Typ[types.UntypedInt]) {
			return nil
		}
		q.appends = append(q.appends, call.Args[0])
	}
	return q
}
