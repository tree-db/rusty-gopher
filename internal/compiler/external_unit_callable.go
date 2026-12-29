package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"maps"
	"strings"
)

type externalUnitCallablePlan struct {
	panicRoots map[*ast.FuncDecl]*externalUnitPanicPlan
	formals    map[*types.Var]*ast.FuncLit
	calls      map[*ast.CallExpr]*types.Var
	arguments  map[*ast.CallExpr]externalUnitCallableArgument
	aliases    map[*types.TypeName]types.Type
}

type externalUnitCallableHelper struct {
	binding *types.Var
	literal *ast.FuncLit
	param   *types.Var
	ordinal int
	call    *ast.CallExpr
}

// Keep the package-wide census, including references outside the synchronous
// walk (e.g. a second call inside a closure). Index it once per checked package.
type externalUnitCallableUses map[*types.Var][]*ast.Ident

func indexExternalUnitCallableUses(info *types.Info) externalUnitCallableUses {
	uses := make(externalUnitCallableUses)
	for id, obj := range info.Uses {
		if v, ok := obj.(*types.Var); ok && !v.IsField() {
			if _, ok := types.Unalias(v.Type()).(*types.Signature); ok {
				uses[v] = append(uses[v], id)
			}
		}
	}
	return uses
}

type externalUnitCallableArgument struct {
	ordinal int
	target  *types.Func
	wrapper *ast.FuncLit
	inputs  []int
}

func externalUnitCallableSignature(t types.Type) *types.Signature {
	sig, ok := types.Unalias(t).(*types.Signature)
	if !ok || sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() ||
		sig.Results().Len() != 2 {
		return nil
	}
	arity := sig.Params().Len()
	if arity != 2 && arity != 3 {
		return nil
	}
	word := types.Unalias(sig.Params().At(0).Type())
	if word != types.Typ[types.Uint] && word != types.Typ[types.Uint32] && word != types.Typ[types.Uint64] {
		return nil
	}
	for _, tuple := range []*types.Tuple{sig.Params(), sig.Results()} {
		for i := 0; i < tuple.Len(); i++ {
			if !types.Identical(tuple.At(i).Type(), word) {
				return nil
			}
		}
	}
	return sig
}

// Both proofs start with the parser's original candidates. Each adds
// only the source bytes it actually needs to the final publication check.
func (c *Compiler) planExternalUnitProofs(p *Package, sources *externalUnitProofSources) {
	captured := c.externalUnitCandidates
	c.planExternalUnitSizeof(p, sources)
	if sources != nil {
		c.planExternalUnitCallables(p, captured, sources.types)
	}
}

func (c *Compiler) planExternalUnitCallables(p *Package, captured map[string][]byte, declarations *externalUnitTypeInputs) {
	if len(captured) == 0 || c.stockArithmetic == nil || p == nil ||
		p.externalOwner != c.stockArithmetic.pkg {
		return
	}
	// Parsing and publication share the frozen external files already
	// captured for this stock heap selection.
	targets := map[*types.Func]bool{}
	panicTargets := map[*types.Func]bool{}
	for _, inputs := range []struct {
		owner *Package
		files map[string][]byte
	}{{p, captured}, {p.externalOwner, c.stockArithmetic.packageSource}} {
		for _, file := range inputs.owner.Files {
			if inputs.files[c.fs.File(file.Pos()).Name()] == nil {
				continue
			}
			for _, decl := range file.Decls {
				f, ok := decl.(*ast.FuncDecl)
				if !ok || f.Body == nil || f.Recv != nil {
					continue
				}
				fn, _ := inputs.owner.Info.Defs[f.Name].(*types.Func)
				if fn == nil || fn.Pkg() != inputs.owner.Type || fn.Parent() != inputs.owner.Type.Scope() {
					continue
				}
				sig := externalUnitCallableSignature(fn.Type())
				if sig == nil {
					continue
				}
				targets[fn] = true
				// Stock arithmetic calls in the panic observer have their
				// own, three-input authority.
				if inputs.owner == p.externalOwner && sig.Params().Len() == 3 {
					panicTargets[fn] = true
				}
			}
		}
	}
	if len(targets) == 0 {
		return
	}
	uses := indexExternalUnitCallableUses(p.Info)
	plan := &externalUnitCallablePlan{
		formals: map[*types.Var]*ast.FuncLit{}, calls: map[*ast.CallExpr]*types.Var{},
		arguments: map[*ast.CallExpr]externalUnitCallableArgument{},
		aliases:   map[*types.TypeName]types.Type{},
	}
	admitted := map[string][]byte{}
	checked := map[*ast.FuncDecl]bool{}
	accept := func(root *ast.FuncDecl, helper *ast.FuncLit, args map[*ast.CallExpr]externalUnitCallableArgument) bool {
		proof := declarations.proof()
		proof.requireSyntax(p.Type, helper.Type)
		for _, arg := range args {
			proof.requireObject(arg.target)
			if arg.wrapper != nil {
				proof.requireSyntax(p.Type, arg.wrapper.Type)
			}
		}
		if !proof.ok {
			return false
		}
		// A scalar argument may be initialized or reassigned outside the
		// invocation. Follow the original checked uses of the enclosing
		// test once. Only a successful walk publishes its files below.
		if _, seen := checked[root]; !seen {
			checked[root] = c.externalUnitBodySources(p, declarations.uses[p.Type], proof.files, root.Body)
		}
		if !checked[root] {
			return false
		}
		// Keep the declaration identity until the proof succeeds. Only
		// aliases actually used in these signatures share the canonical
		// scalar or function representation in the external test package.
		for obj := range proof.seen {
			name, ok := obj.(*types.TypeName)
			if !ok || !name.IsAlias() || name.Pkg() != p.Type {
				continue
			}
			t := types.Unalias(name.Type())
			if t == types.Typ[types.String] || t == types.Typ[types.Uint] || t == types.Typ[types.Uint32] ||
				t == types.Typ[types.Uint64] || externalUnitCallableSignature(t) != nil {
				plan.aliases[name] = t
			}
		}
		maps.Copy(admitted, proof.files)
		return true
	}
	for _, file := range p.Files {
		if captured[c.fs.File(file.Pos()).Name()] == nil {
			continue
		}
		for _, root := range c.testFileRoots(p, file) {
			if root.Kind == "unit" && goTestSyntax(root.decl, "T") {
				plan.addRoot(p.Info, root.decl, targets, uses, accept)
				plan.addPanicRoot(p.Info, file, root.decl, p.externalOwner.Type, panicTargets)
				if plan.panicRoots[root.decl] != nil {
					// A folded divisor or diagnostic can depend on the value of a
					// constant in another file, including through a typed alias.
					inputs := map[string][]byte{}
					if c.externalObserverSources(p, root.decl, inputs) {
						maps.Copy(admitted, inputs)
					} else {
						delete(plan.panicRoots, root.decl)
					}
				}
			}
		}
	}
	if len(plan.formals) == 0 && len(plan.panicRoots) == 0 {
		return
	}
	c.retainExternalUnitInputs(admitted)
	p.externalUnitCallables = plan
}

func (p *externalUnitCallablePlan) addRoot(info *types.Info, root *ast.FuncDecl, targets map[*types.Func]bool,
	uses externalUnitCallableUses, accept func(*ast.FuncDecl, *ast.FuncLit, map[*ast.CallExpr]externalUnitCallableArgument) bool) {
	if root.Body == nil {
		return
	}
	fn, ok := info.Defs[root.Name].(*types.Func)
	if !ok {
		return
	}
	params := fn.Type().(*types.Signature).Params()
	if params.Len() != 1 || !standardTestT(params.At(0).Type()) {
		return
	}
	handle := params.At(0)
	directCalls := map[*ast.Ident]*ast.CallExpr{}
	var helpers []*externalUnitCallableHelper
	ast.Inspect(root.Body, func(n ast.Node) bool {
		switch n := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			return false
		case *ast.AssignStmt:
			if helper := proveExternalUnitCallableHelper(info, n, handle, uses); helper != nil {
				helpers = append(helpers, helper)
			}
		case *ast.CallExpr:
			if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok {
				if v, ok := info.Uses[id].(*types.Var); ok {
					if _, ok := types.Unalias(v.Type()).(*types.Signature); ok {
						directCalls[id] = n
					}
				}
			}
		}
		return true
	})
	for _, helper := range helpers {
		sig := externalUnitCallableSignature(helper.param.Type())
		arity := helper.binding.Type().(*types.Signature).Params().Len()
		args := map[*ast.CallExpr]externalUnitCallableArgument{}
		for _, id := range uses[helper.binding] {
			use := directCalls[id]
			if use == nil || use.Ellipsis.IsValid() || len(use.Args) != arity {
				args = nil
				break
			}
			arg, ok := proveExternalUnitCallableArgument(info, use.Args[helper.ordinal], sig, targets)
			if !ok {
				args = nil
				break
			}
			arg.ordinal = helper.ordinal
			args[use] = arg
		}
		if len(args) == 0 || !accept(root, helper.literal, args) {
			continue
		}
		p.formals[helper.param] = helper.literal
		p.calls[helper.call] = helper.param
		for call, arg := range args {
			p.arguments[call] = arg
		}
	}
}

func proveExternalUnitCallableHelper(info *types.Info, bind *ast.AssignStmt, handle *types.Var, uses externalUnitCallableUses) *externalUnitCallableHelper {
	if bind.Tok != token.DEFINE || len(bind.Lhs) != 1 || len(bind.Rhs) != 1 {
		return nil
	}
	id, _ := bind.Lhs[0].(*ast.Ident)
	helper, _ := info.Defs[id].(*types.Var)
	lit, _ := ast.Unparen(bind.Rhs[0]).(*ast.FuncLit)
	if helper == nil || id.Name == "_" || lit == nil || len(lit.Body.List) == 0 {
		return nil
	}
	sig, _ := info.TypeOf(lit).(*types.Signature)
	if sig == nil || sig.Variadic() || sig.Results().Len() != 0 || !types.Identical(helper.Type(), sig) {
		return nil
	}
	var param *types.Var
	var callable *types.Signature
	var ordinal int
	for i := 0; i < sig.Params().Len(); i++ {
		v := sig.Params().At(i)
		if checked := externalUnitCallableSignature(v.Type()); checked != nil {
			if param != nil {
				return nil
			}
			param, callable, ordinal = v, checked, i
		} else if t := types.Unalias(v.Type()); t != types.Typ[types.String] && t != types.Typ[types.Uint] &&
			t != types.Typ[types.Uint32] && t != types.Typ[types.Uint64] {
			return nil
		}
	}
	if param == nil {
		return nil
	}
	// The first statement consumes both checked result slots. This gives
	// exactly one synchronous indirect call per helper invocation.
	a, ok := lit.Body.List[0].(*ast.AssignStmt)
	if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 2 || len(a.Rhs) != 1 {
		return nil
	}
	call, ok := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
	if !ok || len(call.Args) != callable.Params().Len() || call.Ellipsis.IsValid() {
		return nil
	}
	formal, ok := ast.Unparen(call.Fun).(*ast.Ident)
	if !ok || info.Uses[formal] != param {
		return nil
	}
	results, _ := info.TypeOf(call).(*types.Tuple)
	if results == nil || !types.Identical(results, callable.Results()) {
		return nil
	}
	if refs := uses[param]; len(refs) != 1 || refs[0] != formal {
		return nil
	}
	safe := true
	ast.Inspect(lit.Body, func(n ast.Node) bool {
		if !safe {
			return false
		}
		switch n := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
			safe = false
		case *ast.Ident:
			v, _ := info.Uses[n].(*types.Var)
			if v != nil && v != handle && !v.IsField() && (v.Pos() < lit.Pos() || v.Pos() >= lit.End()) {
				safe = false
			}
		}
		return safe
	})
	if !safe {
		return nil
	}
	return &externalUnitCallableHelper{helper, lit, param, ordinal, call}
}

func proveExternalUnitCallableArgument(info *types.Info, arg ast.Expr, want *types.Signature, targets map[*types.Func]bool) (
	externalUnitCallableArgument, bool,
) {
	var out externalUnitCallableArgument
	if !types.Identical(info.TypeOf(arg), want) {
		return out, false
	}
	if lit, ok := ast.Unparen(arg).(*ast.FuncLit); ok {
		// A direct forwarding literal has no captures. Prove each
		// forwarded argument by object identity, including permutations.
		if len(lit.Body.List) != 1 {
			return out, false
		}
		ret, ok := lit.Body.List[0].(*ast.ReturnStmt)
		if !ok || len(ret.Results) != 1 {
			return out, false
		}
		call, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
		if !ok || call.Ellipsis.IsValid() || len(call.Args) != want.Params().Len() {
			return out, false
		}
		params := info.TypeOf(lit).(*types.Signature).Params()
		for _, x := range call.Args {
			id, _ := ast.Unparen(x).(*ast.Ident)
			index := 0
			for index < params.Len() && info.Uses[id] != params.At(index) {
				index++
			}
			if index == params.Len() {
				return out, false
			}
			out.inputs = append(out.inputs, index)
		}
		out.wrapper, arg = lit, call.Fun
	}
	switch x := ast.Unparen(arg).(type) {
	case *ast.Ident:
		out.target, _ = info.Uses[x].(*types.Func)
	case *ast.SelectorExpr:
		id, _ := ast.Unparen(x.X).(*ast.Ident)
		binding, _ := info.Uses[id].(*types.PkgName)
		fn, _ := info.Uses[x.Sel].(*types.Func)
		if binding != nil && fn != nil && binding.Imported() == fn.Pkg() && info.Selections[x] == nil {
			out.target = fn
		}
	}
	return out, targets[out.target] && types.Identical(out.target.Type(), want)
}

func (e Emitter) unitCallableAlias(t types.Type) types.Type {
	alias, ok := t.(*types.Alias)
	if !ok || e.p == nil || e.p.externalUnitCallables == nil || !e.test || e.example {
		return nil
	}
	return e.p.externalUnitCallables.aliases[alias.Obj()]
}

func (e Emitter) unitCallableParameter(lit *ast.FuncLit, v *types.Var) string {
	p := e.p.externalUnitCallables
	if !e.test || e.example || p == nil || p.formals[v] != lit {
		return ""
	}
	return e.unitCallableType(v.Type(), lit)
}

func (e Emitter) unitCallableType(t types.Type, site ast.Node) string {
	sig := externalUnitCallableSignature(t)
	if sig == nil {
		return e.basic(types.Unalias(t), site)
	}
	word := e.valueType(types.Unalias(sig.Params().At(0).Type()), site)
	return "fn(" + strings.Repeat(word+", ", sig.Params().Len()-1) + word + ") -> (" + word + ", " + word + ")"
}

func (e Emitter) unitCallableArgument(call *ast.CallExpr, i int) string {
	p := e.p.externalUnitCallables
	if !e.test || e.example || p == nil {
		return ""
	}
	arg, ok := p.arguments[call]
	if !ok || arg.ordinal != i {
		return ""
	}
	e.checkSiblingTrapOrder(call.Args, "test helper arguments mix calls with potentially trapping operands")
	item := e.object(arg.target, arg.target.Name())
	if arg.wrapper == nil {
		return item
	}
	params := make([]string, len(arg.inputs))
	for i := range params {
		params[i] = fmt.Sprintf("_g_callable_%d", i)
	}
	inputs := make([]string, len(arg.inputs))
	for i, index := range arg.inputs {
		inputs[i] = params[index]
	}
	return "|" + strings.Join(params, ", ") + "| " + item + "(" + strings.Join(inputs, ", ") + ")"
}

func (e Emitter) unitCallableCall(call *ast.CallExpr) string {
	p := e.p.externalUnitCallables
	if !e.test || e.example || p == nil || p.calls[call] == nil {
		return ""
	}
	v := p.calls[call]
	sig := externalUnitCallableSignature(v.Type())
	e.checkSiblingTrapOrder(call.Args, "test callback arguments mix calls with potentially trapping operands")
	args := make([]string, sig.Params().Len())
	for i, x := range call.Args {
		args[i] = e.eval(x, types.Unalias(sig.Params().At(i).Type()))
	}
	return e.object(v, v.Name()) + "(" + strings.Join(args, ", ") + ")"
}
