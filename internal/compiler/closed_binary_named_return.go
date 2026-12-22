package compiler

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// The first emitted lifetime is a static return immediately consumed by an
// ordinary binary call. The checker keeps that lifetime closed package-wide.
type closedBinaryNamedPlan struct {
	decls        map[*ast.TypeSpec]*closedBinaryCallable
	types        map[*types.TypeName]*closedBinaryCallable
	references   map[ast.Expr]*genericSpec
	referenceIDs map[*ast.Ident]bool
	calls        map[*ast.CallExpr]*closedBinaryCallable
}

type closedBinaryWrapper struct {
	ref     *closedBinaryCallable
	value   ast.Expr
	typeUse *ast.Ident
	uses    map[*ast.CallExpr]bool
	invalid bool
}

// A permitted ordinary scalar provider may compare, select a branch and
// return values, but cannot evaluate a callback or capture another binding.
func closedBinaryPureProvider(d *genericDecl) bool {
	if d == nil || d.specs == nil || d.open != nil || d.layout != nil || d.callableFactory != nil ||
		d.node.Body == nil || d.origin.TypeParams().Len() != 1 || d.origin.Params().Len() != 2 {
		return false
	}
	a, b := d.origin.Params().At(0), d.origin.Params().At(1)
	valid := true
	ast.Inspect(d.node.Body, func(n ast.Node) bool {
		if !valid {
			return false
		}
		switch x := n.(type) {
		case nil, *ast.BlockStmt, *ast.ReturnStmt, *ast.ParenExpr:
		case *ast.IfStmt:
			valid = x.Init == nil
		case *ast.BasicLit:
			valid = d.pkg.Info.Types[x].Value != nil
		case *ast.Ident:
			obj := d.pkg.Info.Uses[x]
			valid = obj == a || obj == b || d.pkg.Info.Types[x].Value != nil
		case *ast.UnaryExpr:
			valid = x.Op == token.SUB || x.Op == token.ADD || x.Op == token.NOT
		case *ast.BinaryExpr:
			switch x.Op {
			case token.LSS, token.LEQ, token.GTR, token.GEQ, token.EQL, token.NEQ, token.LAND, token.LOR:
			default:
				valid = false
			}
		default:
			valid = false
		}
		return valid
	})
	return valid
}

func closedBinaryFactoryCall(p *Package, parents map[ast.Node]ast.Node, id *ast.Ident, wrapper *closedBinaryWrapper) *ast.CallExpr {
	var factory ast.Expr = id
	if sel, ok := parents[id].(*ast.SelectorExpr); ok && sel.Sel == id && p.Info.Selections[sel] == nil {
		factory = sel
	}
	factory = fixtureOuter(factory, parents)
	build, ok := parents[factory].(*ast.CallExpr)
	if !ok || build.Fun != factory || build.Ellipsis.IsValid() || len(build.Args) != 0 ||
		!types.Identical(p.Info.TypeOf(build), wrapper.ref.named) {
		return nil
	}
	value := fixtureOuter(build, parents)
	call, ok := parents[value].(*ast.CallExpr)
	if !ok || call.Fun != value || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		!types.Identical(p.Info.TypeOf(call), wrapper.ref.output) {
		return nil
	}
	switch parents[call].(type) {
	case *ast.GoStmt, *ast.DeferStmt:
		return nil
	}
	// This first surface does not stage live operands across calls or
	// traps. Both arguments are verified Go scalar constants.
	for _, x := range call.Args {
		t := p.Info.Types[x]
		if t.Value == nil || !types.AssignableTo(t.Type, wrapper.ref.input) {
			return nil
		}
	}
	return call
}

// The caller checks binding and instantiation. This only finds the base
// identifier at an explicitly typed use of a function or its named type.
func closedBinaryTypedName(x ast.Expr) *ast.Ident {
	x = ast.Unparen(x)
	switch n := x.(type) {
	case *ast.IndexExpr:
		x = ast.Unparen(n.X)
	case *ast.IndexListExpr:
		x = ast.Unparen(n.X)
	}
	switch id := x.(type) {
	case *ast.Ident:
		return id
	case *ast.SelectorExpr:
		return id.Sel
	}
	return nil
}

// Emit the generic type alias with its real formal argument shape, without
// admitting any other instances at Go use sites. This is a plain Go type
// parameter repeated in both inputs, and either that parameter or int out.
func closedBinaryNamedResult(n *types.Named) types.Type {
	o := n.Origin()
	s, ok := o.Underlying().(*types.Signature)
	if !ok || o.TypeParams().Len() != 1 || s.Recv() != nil || s.Variadic() ||
		s.Params().Len() != 2 || s.Results().Len() != 1 {
		return nil
	}
	arg := o.TypeParams().At(0)
	if !types.Identical(arg.Constraint(), types.Universe.Lookup("any").Type()) ||
		!types.Identical(s.Params().At(0).Type(), arg) || !types.Identical(s.Params().At(1).Type(), arg) {
		return nil
	}
	out := s.Results().At(0).Type()
	if types.Identical(out, arg) || types.Identical(out, types.Typ[types.Int]) {
		return out
	}
	return nil
}

func (c *Compiler) closedBinaryProductionSource(p *Package, pos token.Pos) bool {
	if c.fs == nil || p.ForTest != "" || c.testOnly[p.ImportPath] {
		return false
	}
	file := c.fs.File(pos)
	return file != nil && !strings.HasSuffix(file.Name(), "_test.go")
}

func (c *Compiler) collectClosedBinaryNamedReturns(decls map[*types.Func]*genericDecl) {
	if c.rustLayout != nil || c.stdlibCallAudit != nil {
		return
	}
	allowed := map[*types.Func]bool{}
	for f, d := range decls {
		if closedBinaryPureProvider(d) && c.closedBinaryProductionSource(d.pkg, d.node.Pos()) {
			allowed[f] = true
		}
	}
	if len(allowed) == 0 {
		return
	}
	typeNodes := map[*types.TypeName]*ast.TypeSpec{}
	wrappers := map[*types.Func]*closedBinaryWrapper{}
	owners := map[*types.TypeName][]*closedBinaryWrapper{}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, f := range p.Files {
			if !c.closedBinaryProductionSource(p, f.Pos()) {
				continue
			}
			for _, node := range f.Decls {
				switch d := node.(type) {
				case *ast.GenDecl:
					if d.Tok != token.TYPE {
						continue
					}
					for _, s := range d.Specs {
						t := s.(*ast.TypeSpec)
						if t.TypeParams == nil || t.Assign.IsValid() {
							continue
						}
						if _, ok := ast.Unparen(t.Type).(*ast.FuncType); ok {
							if obj, ok := p.Info.Defs[t.Name].(*types.TypeName); ok {
								typeNodes[obj] = t
							}
						}
					}
				case *ast.FuncDecl:
					if d.Recv != nil || d.Type.TypeParams != nil || d.Type.Results == nil ||
						len(d.Type.Results.List) != 1 || d.Name.Name == "init" {
						continue
					}
					f, ok := p.Info.Defs[d.Name].(*types.Func)
					if !ok {
						continue
					}
					sig := f.Type().(*types.Signature)
					if sig.Params().Len() != 0 || sig.Results().Len() != 1 || sig.Results().At(0).Name() != "" {
						continue
					}
					ret := pushOneReturn(d.Body)
					if ret == nil {
						continue
					}
					ref := c.checkedBinaryCallableRef(p, ret, sig.Results().At(0).Type(), allowed)
					if ref == nil || ref.named == nil || closedBinaryNamedResult(ref.named) == nil {
						continue
					}
					id := closedBinaryTypedName(d.Type.Results.List[0].Type)
					if id == nil || p.Info.Uses[id] != ref.named.Obj() {
						continue
					}
					w := &closedBinaryWrapper{ref: ref, value: ast.Unparen(ret), typeUse: id, uses: map[*ast.CallExpr]bool{}}
					wrappers[f] = w
					owners[ref.named.Obj()] = append(owners[ref.named.Obj()], w)
				}
			}
		}
	}
	if len(wrappers) == 0 {
		return
	}
	for _, k := range c.keys() {
		p := c.pkgs[k]
		for _, file := range p.Files {
			parents := parentNodes(file)
			production := c.closedBinaryProductionSource(p, file.Pos())
			ast.Inspect(file, func(node ast.Node) bool {
				id, ok := node.(*ast.Ident)
				if !ok {
					return true
				}
				switch obj := p.Info.Uses[id].(type) {
				case *types.TypeName:
					for _, w := range owners[obj] {
						if w.typeUse != id {
							w.invalid = true
						}
					}
				case *types.Func:
					if w := wrappers[obj]; w != nil {
						if call := closedBinaryFactoryCall(p, parents, id, w); production && call != nil {
							w.uses[call] = true
						} else {
							w.invalid = true
						}
					}
				}
				return true
			})
		}
	}
	out := &closedBinaryNamedPlan{
		decls: map[*ast.TypeSpec]*closedBinaryCallable{}, types: map[*types.TypeName]*closedBinaryCallable{},
		references: map[ast.Expr]*genericSpec{}, referenceIDs: map[*ast.Ident]bool{},
		calls: map[*ast.CallExpr]*closedBinaryCallable{},
	}
	for _, w := range wrappers {
		obj := w.ref.named.Obj()
		if w.invalid || len(w.uses) == 0 || len(owners[obj]) != 1 || typeNodes[obj] == nil {
			continue
		}
		g := decls[w.ref.origin]
		id := closedBinaryTypedName(w.value)
		if g == nil || id == nil {
			continue
		}
		args := []string{w.ref.input.Name()}
		tag, _ := json.Marshal([]any{g.pkg.ImportPath, w.ref.origin.Name(), args})
		key := string(tag)
		spec := g.specs[key]
		if spec == nil {
			spec = &genericSpec{
				Package: g.pkg.ImportPath, Function: w.ref.origin.Name(), TypeArgs: args,
				Symbol: fmt.Sprintf("_g_spec_%x", sha256.Sum256(tag)),
				actual: map[*types.TypeParam]types.Type{g.origin.TypeParams().At(0): w.ref.input},
				signature: w.ref.signature,
			}
			g.specs[key] = spec
		}
		spec.TestOnly = false
		out.decls[typeNodes[obj]], out.types[obj] = w.ref, w.ref
		out.referenceIDs[id], out.references[w.value] = true, spec
		for call := range w.uses {
			out.calls[call] = w.ref
		}
	}
	if len(out.references) != 0 {
		c.closedBinaryNamed = out
		c.firstOrderFunctionValues = true
	}
}

func (e Emitter) closedBinaryNamedDecl(s *ast.TypeSpec) string {
	if e.c.closedBinaryNamed == nil {
		return ""
	}
	ref := e.c.closedBinaryNamed.decls[s]
	if ref == nil {
		return ""
	}
	out := "T"
	if _, formal := closedBinaryNamedResult(ref.named).(*types.TypeParam); !formal {
		out = e.valueType(ref.output, s)
	}
	return fmt.Sprintf("#[allow(non_camel_case_types)]\npub type %s<T> = Option<fn(T, T) -> %s>;\n", name(s.Name.Name), out)
}

func (e Emitter) knownBinaryFunctionItem(x ast.Expr, t types.Type) (string, bool) {
	if e.c.closedBinaryNamed == nil || t == nil {
		return "", false
	}
	spec := e.c.closedBinaryNamed.references[ast.Unparen(x)]
	n, ok := types.Unalias(t).(*types.Named)
	if spec == nil || !ok {
		return "", false
	}
	ref := e.c.closedBinaryNamed.types[n.Obj()]
	if ref == nil || !types.Identical(n, ref.named) || !types.Identical(ref.signature, spec.signature) {
		return "", false
	}
	return "Some(crate::" + packageName(spec.Package) + "::" + spec.Symbol + ")", true
}

func (e Emitter) knownBinaryFunctionCall(call *ast.CallExpr) (string, bool) {
	if e.c.closedBinaryNamed == nil {
		return "", false
	}
	ref := e.c.closedBinaryNamed.calls[call]
	if ref == nil {
		return "", false
	}
	dst := e.eval(call.Fun, nil)
	lhs, rhs := e.eval(call.Args[0], ref.input), e.eval(call.Args[1], ref.input)
	return "{ let _g_binary_fn = " + dst + "; let _g_a = " + lhs + "; let _g_b = " + rhs +
		"; _g_binary_fn.expect(\"call of nil Go function\")(_g_a, _g_b) }", true
}
