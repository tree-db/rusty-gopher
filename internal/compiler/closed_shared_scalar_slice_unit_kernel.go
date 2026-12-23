package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
)

type sharedSliceEmission struct {
	code, privateSymbol, extraPrivateSymbol string
}

type sharedSliceUnitCall struct {
	id  *ast.Ident
	sym string
	sig *types.Signature
}

type closedSharedValueUnitKernel struct {
	owner        *Package
	layout       *concreteSharedScalarSliceValue
	decl         *ast.TypeSpec
	symbol       string
	leaves       map[*ast.FuncDecl]sharedSliceEmission
	constructors map[*ast.CallExpr]sharedSliceUnitCall
	methods      map[*ast.CallExpr]*types.Signature
	panicsText, builderText, builderByte bool
	rectangularRoots int
	byteLayout *concreteSharedScalarSliceValue
	byteSymbol string
	externalRecordSpec *ast.TypeSpec
	externalRecordCode string
	externalRoot *ast.FuncDecl
}

func (c *Compiler) prepareClosedSharedValueUnitKernel(p *Package) *closedSharedValueUnitKernel {
	if p == nil || len(p.GoFiles) != 1 {
		fail(closedSharedValueUnitLoadMode, "requires one complete original production source leaf")
	}
	var production *ast.File
	for _, f := range p.Files {
		if filepath.Base(c.fs.File(f.Pos()).Name()) == p.GoFiles[0] {
			production = f
			break
		}
	}
	if production == nil {
		fail(closedSharedValueUnitLoadMode, "missing original value-record source leaf")
	}
	q := &closedSharedValueUnitKernel{
		owner: p, leaves: make(map[*ast.FuncDecl]sharedSliceEmission),
		constructors: make(map[*ast.CallExpr]sharedSliceUnitCall), methods: make(map[*ast.CallExpr]*types.Signature),
	}
	var origin *types.Named
	for _, d := range production.Decls {
		switch d := d.(type) {
		case *ast.FuncDecl:
			// Every original function will have to be prepared below.
		case *ast.GenDecl:
			if d.Tok == token.IMPORT {
				continue
			}
			if d.Tok == token.TYPE && len(d.Specs) == 1 && q.decl == nil {
				spec := d.Specs[0].(*ast.TypeSpec)
				if obj, ok := p.Info.Defs[spec.Name].(*types.TypeName); ok &&
					!spec.Assign.IsValid() && obj.Parent() == p.Type.Scope() && !obj.IsAlias() {
					origin, _ = obj.Type().(*types.Named)
					q.decl = spec
					continue
				}
			}
			c.bad(d.Pos(), closedSharedValueUnitLoadMode, "unproved production declaration or initialization")
		default:
			c.bad(d.Pos(), closedSharedValueUnitLoadMode, "unproved production source")
		}
	}
	if origin == nil || origin.TypeParams().Len() != 1 {
		c.bad(production.Pos(), closedSharedValueUnitLoadMode, "expected one named generic value record")
	}
	// This qualification starts with the exact signed int instantiation.
	// Other concrete layouts can be proven without sharing that identity.
	t, err := types.Instantiate(nil, origin, []types.Type{types.Typ[types.Int]}, true)
	q.layout = checkedConcreteSharedScalarSliceValue(t)
	if err != nil || q.layout == nil {
		c.bad(q.decl.Pos(), closedSharedValueUnitLoadMode, "value record lacks the checked shared scalar slice layout")
	}
	q.symbol = "__rg_shared_slice_" + name(origin.Obj().Name())
	checked:=c.prepareSharedValueUnitSpecialization(p,production,q.layout,q.symbol)
	q.leaves=checked.leaves
	q.panicsText,q.builderText,q.builderByte=checked.panicsText,checked.builderText,checked.builderByte
	bodies,factories,jagged,methods:=checked.bodies,checked.factories,checked.jagged,checked.methods

	// First prove the retained test callers. A record is born once at a
	// direct bounded declaration in each harness. Its backing may be
	// observed through true slice views, but the owner itself may not
	// escape into a callback, helper, interface, or retained method value.
	var rootCount int
	for _, file := range p.Files {
		if file == production {
			continue
		}
		for _, d := range file.Decls {
			switch d := d.(type) {
			case *ast.GenDecl:
				if d.Tok != token.IMPORT {
					c.bad(d.Pos(), closedSharedValueUnitLoadMode, "unproved selected test-file initialization")
				}
			case *ast.FuncDecl:
				if d.Body == nil || d.Recv != nil || d.Name.Name == "init" {
					c.bad(d.Pos(), closedSharedValueUnitLoadMode, "unproved test helper, method, or init")
				}
				if root := looksLikeGoTest(d.Name.Name, "Test") && testingParam(p, d, "T"); root {
					rootCount++
					if code := q.prepareRectangularTestRoot(c,d,factories,jagged,bodies); code != "" {
						q.leaves[d]=sharedSliceEmission{code:code}
						q.rectangularRoots++
					} else {
						q.bindClosedTestOwners(c, d, methods, factories, jagged)
					}
				} else {
					q.bindClosedTestOwners(c, d, methods, nil, nil)
				}
			default:
				c.bad(d.Pos(), closedSharedValueUnitLoadMode, "unproved selected test-file declaration")
			}
		}
	}
	if rootCount == 0 || q.rectangularRoots == 0 && (len(q.constructors) == 0 || len(q.methods) == 0) {
		c.bad(production.Pos(), closedSharedValueUnitLoadMode, "missing checked selected test use of the live-slice owner")
	}
	return q
}

// Prepare the complete physical production leaf for one exact concrete
// scalar layout. Both retained specializations go through the same
// originating declarations, body checks and ordered source call proofs.
type sharedValueUnitSpecialization struct {
	leaves map[*ast.FuncDecl]sharedSliceEmission
	bodies map[*ast.FuncDecl]preparedSharedValueSliceBody
	factories map[*types.Func]preparedSharedValueConstructor
	jagged map[*types.Func]*preparedSharedValueJagged
	methods map[*types.Func]bool
	panicsText,builderText,builderByte bool
}

func (c *Compiler) prepareSharedValueUnitSpecialization(p *Package, production *ast.File,
	layout *concreteSharedScalarSliceValue,symbol string) *sharedValueUnitSpecialization {
	s:=&sharedValueUnitSpecialization{leaves:map[*ast.FuncDecl]sharedSliceEmission{}}
	e := Emitter{c: c, p: p}
	bodies := e.prepareSharedValueSliceBodies(layout, symbol)
	helpers := e.prepareSharedValueSliceHelpers(layout, symbol)
	factories := e.prepareSharedValueSliceConstructors(layout, symbol)
	jagged := map[*types.Func]*preparedSharedValueJagged{}
	methods := map[*types.Func]bool{}
	for _, d := range production.Decls {
		fn, ok := d.(*ast.FuncDecl)
		if !ok {
			continue
		}
		obj, ok := p.Info.Defs[fn.Name].(*types.Func)
		if !ok || fn.Body == nil || obj.Pkg() != p.Type || fn.Recv == nil && fn.Name.Name == "init" {
			c.bad(fn.Pos(), closedSharedValueUnitLoadMode, "unproved original function or init")
		}
		method, helper, factory := bodies[fn], helpers[obj.Origin()], factories[obj.Origin()]
		switch {
		case method.code != "":
			s.leaves[fn] = sharedSliceEmission{code: method.code}
			methods[obj.Origin()] = true
		case helper.body.code != "":
			s.leaves[fn] = sharedSliceEmission{code: helper.body.code}
			method = helper.body
		case factory.source != "":
			s.leaves[fn] = sharedSliceEmission{code: factory.source, privateSymbol: factory.symbol}
		default:
			if j := e.prepareSharedValueJagged(layout, fn, symbol, factories, bodies); j != nil {
				s.leaves[fn] = sharedSliceEmission{code: j.source, privateSymbol: j.symbol}
				jagged[obj.Origin()] = j
			} else {
				c.bad(fn.Pos(), closedSharedValueUnitLoadMode, "original method or helper is outside the prepared live-slice bodies")
			}
		}
		s.panicsText = s.panicsText || method.panicsText
		s.builderText = s.builderText || method.builderText
		s.builderByte = s.builderByte || method.builderByte
	}
	if len(factories) == 0 || len(methods) == 0 {
		c.bad(production.Pos(), closedSharedValueUnitLoadMode, "no complete record factory/method family")
	}

	s.bodies,s.factories,s.jagged,s.methods=bodies,factories,jagged,methods
	return s
}

func (q *closedSharedValueUnitKernel) bindClosedTestOwners(c *Compiler, d *ast.FuncDecl, methodOrigins map[*types.Func]bool,
	factories map[*types.Func]preparedSharedValueConstructor, jagged map[*types.Func]*preparedSharedValueJagged) {
	p := q.owner
	ids := map[*ast.Ident]bool{}
	owners := map[*types.Var]bool{}
	for _, s := range d.Body.List {
		a, ok := s.(*ast.AssignStmt)
		if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			continue
		}
		left, _ := a.Lhs[0].(*ast.Ident)
		x, _ := p.Info.Defs[left].(*types.Var)
		if x == nil || !types.Identical(x.Type(), q.layout.named) {
			continue
		}
		call, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if call == nil || len(owners) != 0 {
			c.bad(a.Pos(), closedSharedValueUnitLoadMode, "requires at most one direct bounded owner construction in a test")
		}
		id := genericCallee(call.Fun)
		f, _ := p.Info.Uses[id].(*types.Func)
		i, instance := p.Info.Instances[id]
		if f == nil || !instance {
			c.bad(call.Pos(), closedSharedValueUnitLoadMode, "missing concrete typed constructor at the original call")
		}
		sym := ""
		if factory := factories[f.Origin()]; factory.boundedUse(p, call) {
			sym = factory.symbol
		} else if j := jagged[f.Origin()]; j != nil && j.boundedUse(p, call) {
			sym = j.symbol
		}
		sig, ok := i.Type.(*types.Signature)
		if sym == "" || !ok || sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), q.layout.named) {
			c.bad(call.Pos(), closedSharedValueUnitLoadMode, "constructor shape, concrete argument, or constant dimensions unproved")
		}
		q.constructors[call] = sharedSliceUnitCall{id: id, sym: sym, sig: sig}
		ids[id], owners[x] = true, true
	}
	receivers := map[*ast.Ident]bool{}
	var stack []ast.Node
	ast.Inspect(d, func(n ast.Node) bool {
		if n == nil {
			stack = stack[:len(stack)-1]
			return true
		}
		stack = append(stack, n)
		switch n := n.(type) {
		case *ast.CallExpr:
			sel, _ := ast.Unparen(n.Fun).(*ast.SelectorExpr)
			if sel != nil {
				id, _ := ast.Unparen(sel.X).(*ast.Ident)
				v, _ := p.Info.Uses[id].(*types.Var)
				s := p.Info.Selections[sel]
				if owners[v] && s != nil && s.Kind() == types.MethodVal && !s.Indirect() &&
					len(s.Index()) == 1 && types.Identical(s.Recv(), q.layout.named) {
					f, _ := s.Obj().(*types.Func)
					sig, _ := s.Type().(*types.Signature)
					if f == nil || !methodOrigins[f.Origin()] || sig == nil || sig.Variadic() ||
						n.Ellipsis.IsValid() || len(n.Args) != sig.Params().Len() || sig.Results().Len() > 1 ||
						sig.Results().Len() == 1 && types.Identical(sig.Results().At(0).Type(), q.layout.named) {
						c.bad(n.Pos(), closedSharedValueUnitLoadMode, "method is not a direct checked use of the nonescaping owner")
					}
					for _, ancestor := range stack[:len(stack)-1] {
						switch ancestor.(type) {
						case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
							c.bad(n.Pos(), closedSharedValueUnitLoadMode, "owner receiver may not be retained or deferred")
						}
					}
					q.methods[n], receivers[id] = sig, true
				}
			}
		case *ast.Ident:
			obj := p.Info.Uses[n]
			if v, _ := obj.(*types.Var); owners[v] && !receivers[n] {
				c.bad(n.Pos(), closedSharedValueUnitLoadMode, "owner value escaped its direct checked receiver")
			}
			if f, ok := obj.(*types.Func); ok && f.Pkg() == p.Type && f.Type().(*types.Signature).Recv() == nil {
				// A prepared free function can only be a checked constructor.
				// Look up by original function object, not by source name.
				for fn := range q.leaves {
					if original := p.Info.Defs[fn.Name].(*types.Func); original.Origin() == f.Origin() && !ids[n] {
						c.bad(n.Pos(), closedSharedValueUnitLoadMode, "original factory or helper used outside its closed call site")
					}
				}
			}
		}
		// Catch another instantiation or a nominal aggregate assembled
		// without the proven constructor even if its value is discarded.
		x, ok := n.(ast.Expr)
		if !ok {
			return true
		}
		typ := p.Info.TypeOf(x)
		if typ == nil {
			return true
		}
		t, ok := types.Unalias(typ).(*types.Named)
		if ok && t.Origin() == q.layout.named.Origin() {
			if id, yes := ast.Unparen(x).(*ast.Ident); yes {
				v, _ := p.Info.ObjectOf(id).(*types.Var)
				if owners[v] {
					return true
				}
			}
			if call, yes := ast.Unparen(x).(*ast.CallExpr); yes && q.constructors[call].id != nil {
				return true
			}
			c.bad(x.Pos(), closedSharedValueUnitLoadMode, "value record construction or escape outside the checked instantiation")
		}
		return true
	})
}

func (e Emitter) sharedSliceRecordType(t types.Type) string {
	if e.c == nil || t == nil {
		return ""
	}
	if q := e.c.closedSharedValueUnit; q != nil && e.p == q.owner && types.Identical(t, q.layout.named) {
		return "crate::" + e.c.layoutPackage(q.owner.ImportPath) + "::" + q.symbol
	}
	return ""
}

func (e Emitter) sharedSliceCtor(n *ast.CallExpr) string {
	q := e.c.closedSharedValueUnit
	if q == nil || e.p != q.owner || q.constructors[n].id == nil {
		return ""
	}
	ticket := q.constructors[n]
	return e.sharedSliceCall(ticket.sig, n, "", "crate::"+e.c.layoutPackage(q.owner.ImportPath)+"::"+ticket.sym)
}

func (e Emitter) sharedSliceMethod(n *ast.CallExpr, sel *ast.SelectorExpr) string {
	q := e.c.closedSharedValueUnit
	if q == nil || e.p != q.owner || q.methods[n] == nil {
		return ""
	}
	return e.sharedSliceCall(q.methods[n], n, e.eval(sel.X, q.layout.named),
		e.sharedSliceRecordType(q.layout.named)+"::"+name(sel.Sel.Name))
}

func (e Emitter) sharedSliceCall(sig *types.Signature, n *ast.CallExpr, receiver, target string) string {
	var staged strings.Builder
	staged.WriteString("{ ")
	args := make([]string, 0, len(n.Args)+1)
	if receiver != "" {
		staged.WriteString("let _g_receiver = " + receiver + "; ")
		args = append(args, "_g_receiver")
	}
	for i, x := range n.Args {
		temp := fmt.Sprintf("_g_arg_%d", i)
		staged.WriteString("let " + temp + " = " + e.eval(x, sig.Params().At(i).Type()) + "; ")
		args = append(args, temp)
	}
	return staged.String() + target + "(" + strings.Join(args, ", ") + ") }"
}
