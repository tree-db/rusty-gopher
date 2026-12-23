package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

const ordinaryRetainedCallbackRustType = "crate::go_retained_callback::Callback"

type ordinaryRetainedOptionGraph struct {
	pkg        *Package
	option     *types.Named
	owner      *types.Named
	record     *types.Named
	callback   *types.Var
	table      *ordinaryRetainedCallbackTable
	env        *ordinaryRetainedEnvOption
	input      *nativeCLIInputOptionReady
	iter       *nativeRetainedIterABI
	module     *nativeModuleLoaderTransport
	moduleEmission *nativeModuleLoaderEmission
	arity      *ordinaryRetainedArity
	numeric    *ordinaryRetainedNumericReady
	literals   map[*ast.FuncLit]*ordinaryRetainedLiteral
}

func (c *Compiler) collectOrdinaryRetainedOptions() {
	if c.rustLayout != nil || c.stdlibCallAudit != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p == nil || p.Type == nil || p.Info == nil || p.ForTest != "" || c.testOnly[key] ||
			c.recursiveScalarAny || c.sealedNominal != nil ||
			!c.ordinaryAnyPackages[p.Type] || !c.ordinaryAnyCollectionPackages[p.Type] {
			continue
		}
		if c.ordinaryRetainedOptions[p.Type] == nil {
			if q := prepareOrdinaryRetainedOptions(p); q != nil {
				c.commitOrdinaryRetainedOptions(q)
			}
		}
	}
}

func prepareOrdinaryRetainedOptions(p *Package) *ordinaryRetainedOptionGraph {
	return prepareOrdinaryRetainedOptionsWithEnv(p, nil)
}

func prepareOrdinaryRetainedOptionsWithEnv(p *Package, env *ordinaryRetainedEnvOption) *ordinaryRetainedOptionGraph {
	return prepareOrdinaryRetainedOptionsWithArity(p, env, nil)
}

func prepareOrdinaryRetainedOptionsWithNumeric(p *Package, env *ordinaryRetainedEnvOption,
	ready *ordinaryRetainedNumericReady,
) *ordinaryRetainedOptionGraph {
	return prepareOrdinaryRetainedOptionsWithInputAndNumeric(p, env, nil, ready)
}

func prepareOrdinaryRetainedOptionsWithInputAndNumeric(p *Package, env *ordinaryRetainedEnvOption,
	input *nativeCLIInputOptionReady, ready *ordinaryRetainedNumericReady,
) *ordinaryRetainedOptionGraph {
	return prepareOrdinaryRetainedOptionsWithCommandCaptures(p,env,input,ready,nil,nil)
}

func prepareOrdinaryRetainedOptionsWithNativeInputAndIterator(p *Package, env *ordinaryRetainedEnvOption,
	ready *ordinaryRetainedNumericReady, input *nativeCLIInputOptionReady, iter *nativeRetainedIterABI,
) *ordinaryRetainedOptionGraph {
	return prepareOrdinaryRetainedOptionsWithCommandCaptures(p,env,input,ready,iter,nil)
}

func prepareOrdinaryRetainedOptionsWithCommandCaptures(p *Package, env *ordinaryRetainedEnvOption,
	input *nativeCLIInputOptionReady, ready *ordinaryRetainedNumericReady, iter *nativeRetainedIterABI,
	module *nativeModuleLoaderTransport,
) *ordinaryRetainedOptionGraph {
	if ready == nil || ready.source == nil || ready.source.pkg != p {
		return nil
	}
	q := prepareOrdinaryRetainedOptionsWithArityInputIterAndModule(p,env,ready.source.arityExtra(),input,iter,module)
	if q == nil || q.arity == nil {
		return nil
	}
	for lit, w := range ready.source.literals {
		if q.record != w.layout || q.arity.leaves[lit] != w.literal {
			return nil
		}
	}
	q.numeric = ready
	return q
}

func prepareOrdinaryRetainedOptionsWithArity(p *Package, env *ordinaryRetainedEnvOption, extra *ordinaryRetainedArityExtra) *ordinaryRetainedOptionGraph {
	return prepareOrdinaryRetainedOptionsWithInputAndArity(p, env, nil, extra)
}

func prepareOrdinaryRetainedOptionsWithInputAndArity(p *Package, env *ordinaryRetainedEnvOption,
	input *nativeCLIInputOptionReady, extra *ordinaryRetainedArityExtra,
) *ordinaryRetainedOptionGraph {
	return prepareOrdinaryRetainedOptionsWithArityInputIterAndModule(p,env,extra,input,nil,nil)
}

func prepareOrdinaryRetainedOptionsWithArityInputAndIterator(p *Package,env *ordinaryRetainedEnvOption,
	extra *ordinaryRetainedArityExtra,input *nativeCLIInputOptionReady,iter *nativeRetainedIterABI,
) *ordinaryRetainedOptionGraph {
	return prepareOrdinaryRetainedOptionsWithArityInputIterAndModule(p,env,extra,input,iter,nil)
}

func prepareOrdinaryRetainedOptionsWithArityInputIterAndModule(p *Package,env *ordinaryRetainedEnvOption,
	extra *ordinaryRetainedArityExtra,input *nativeCLIInputOptionReady,iter *nativeRetainedIterABI,
	module *nativeModuleLoaderTransport,
) *ordinaryRetainedOptionGraph {
	if p==nil || p.Info==nil || env != nil && env.pkg != p || input != nil && (input.source == nil || input.source.core.pkg != p) {
		return nil
	}
	info := p.Info
	var result *ordinaryRetainedOptionGraph
	for _, f := range p.Files {
		for _, raw := range f.Decls {
			d, _ := raw.(*ast.FuncDecl)
			if d == nil || d.Body == nil || d.Recv != nil || len(d.Body.List) == 0 {
				continue
			}
			fn, _ := info.Defs[d.Name].(*types.Func)
			if fn == nil {
				continue
			}
			sig := fn.Type().(*types.Signature)
			if sig.Results().Len() != 1 {
				continue
			}
			opt, _ := types.Unalias(sig.Results().At(0).Type()).(*types.Named)
			owner := ordinaryRetainedOptionOwner(p, opt)
			ret, _ := d.Body.List[len(d.Body.List)-1].(*ast.ReturnStmt)
			if owner == nil || ret == nil || len(ret.Results) != 1 {
				continue
			}
			setup, _ := ast.Unparen(ret.Results[0]).(*ast.FuncLit)
			if setup == nil {
				continue
			}
			st := owner.Underlying().(*types.Struct)
			for _, s := range setup.Body.List {
				branch, _ := s.(*ast.IfStmt)
				if branch == nil || branch.Init == nil {
					continue
				}
				for i := 0; i < st.NumFields(); i++ {
					field := st.Field(i)
					m, _ := types.Unalias(field.Type()).(*types.Map)
					if m == nil || !types.Identical(m.Key(), types.Typ[types.String]) {
						continue
					}
					rec, _ := types.Unalias(m.Elem()).(*types.Named)
					if rec == nil || rec.Obj().Pkg() != p.Type || rec.Obj().Exported() {
						continue
					}
					members, _ := rec.Underlying().(*types.Struct)
					if members == nil {
						continue
					}
					for j := 0; j < members.NumFields(); j++ {
						cb := members.Field(j)
						if q := planOrdinaryRetainedCallbackTable(p, d, setup, branch, field, cb); q != nil {
							if result != nil {
								return nil // do not choose between competing owners
							}
							result = &ordinaryRetainedOptionGraph{
								pkg: p, option: opt, owner: owner, record: rec, callback: cb, table: q,
								literals: map[*ast.FuncLit]*ordinaryRetainedLiteral{
									q.setup.lit: q.setup, q.merge.dispatch.lit: q.merge.dispatch,
								},
							}
						}
					}
				}
			}
		}
	}
	if result == nil {
		return nil
	}
	if env != nil {
		if !types.Identical(result.option, env.option) {
			return nil
		}
		result.env = env
		result.literals[env.wrapper.lit] = env.wrapper
	}
	if extra != nil {
		q := prepareOrdinaryRetainedArity(p, result.record, result.callback, extra)
		if q == nil {
			return nil
		}
		result.arity = q
		for lit, plan := range q.outer {
			if result.literals[lit] != nil {
				return nil
			}
			result.literals[lit] = plan
		}
	}
	if input != nil {
		core := input.source.core
		if core.bind.option != result.option || core.bind.receiver != result.owner ||
			core.apply == nil || input.source.capture == nil || result.literals[core.apply] != nil {
			return nil
		}
		result.input = input
		result.literals[core.apply] = input.source.capture
	}
	if iter!=nil {
		if !iter.matches(result){return nil}
		source:=iter.source.owner
		if source==nil || source.inner==nil || source.capture==nil || result.literals[source.inner]!=nil{return nil}
		result.iter=iter
		result.literals[source.inner]=source.capture
	}
	if module!=nil {
		if module.core!=p || module.bind.option!=result.option || module.bind.compiler!=result.owner ||
			module.capture==nil || module.capture.lit==nil || module.with==nil || module.storage==nil ||
			result.literals[module.capture.lit]!=nil || len(module.options)==0 {
			return nil
		}
		result.module=module
		result.literals[module.capture.lit]=module.capture
	}
	if !result.collectLiteralUses() {
		return nil
	}
	return result
}

// Invoked after the graph's final fallible readiness check. The optional
// string-source role and the actual stored options are published together.
func (c *Compiler) commitOrdinaryRetainedOptions(q *ordinaryRetainedOptionGraph) {
	if c.ordinaryRetainedOptions == nil {
		c.ordinaryRetainedOptions = make(map[*types.Package]*ordinaryRetainedOptionGraph)
	}
	c.ordinaryRetainedOptions[q.pkg.Type] = q
	if q.arity != nil {
		c.usesTerminalTextPanic = true
	}
	if q.env != nil {
		c.commitOrdinaryRetainedEnvOption(q.env)
	}
}

func ordinaryRetainedOptionOwner(p *Package, option *types.Named) *types.Named {
	if option == nil || option.Obj().Pkg() != p.Type || option.Obj().Parent() != p.Type.Scope() ||
		option.TypeParams().Len() != 0 || option.NumMethods() != 0 {
		return nil
	}
	s, _ := option.Underlying().(*types.Signature)
	if s == nil || s.Recv() != nil || s.Variadic() || s.Params().Len() != 1 || s.Results().Len() != 0 {
		return nil
	}
	ptr, _ := types.Unalias(s.Params().At(0).Type()).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	n, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if n == nil || n.Obj().Pkg() != p.Type || n.Obj().Exported() || n.TypeParams().Len() != 0 {
		return nil
	}
	if _, ok := n.Underlying().(*types.Struct); ok {
		return n
	}
	return nil
}

func (g *ordinaryRetainedOptionGraph) collectLiteralUses() bool {
	p := g.pkg
	info := p.Info
	// Both certified table literals already have their own precise
	// capture proof. An otherwise opaque retained leaf may not own older
	// callable handles: it only gets the ordinary immutable scalar proof.
	good := true
	for _, f := range p.Files {
		for _, d := range f.Decls {
			outer, _ := d.(*ast.FuncDecl)
			if outer == nil || outer.Body == nil {
				continue
			}
			parents := closedCallableParents(f)
			ast.Inspect(outer.Body, func(n ast.Node) bool {
				if !good {
					return false
				}
				lit, _ := n.(*ast.FuncLit)
				if lit == nil || g.literals[lit] != nil {
					return true
				}
				want := ordinaryRetainedLiteralDestination(info, parents, lit)
				if !ordinaryRetainedAnyCallback(want) && !types.Identical(want, g.option) {
					return true // never infer ownership from the literal signature alone
				}
				q := planOrdinaryRetainedLiteral(p, outer, lit, nil)
				if q == nil || !types.Identical(q.sig, want.Underlying()) {
					good = false
					return false
				}
				g.literals[lit] = q
				return true
			})
		}
	}
	return good
}

func ordinaryRetainedLiteralDestination(info *types.Info, parents map[ast.Node]ast.Node, lit *ast.FuncLit) types.Type {
	switch x := closedCallableParent(parents, lit).(type) {
	case *ast.ReturnStmt:
		if len(x.Results) != 1 || ast.Unparen(x.Results[0]) != lit {
			return nil
		}
		for n := parents[x]; n != nil; n = parents[n] {
			var s *types.Signature
			switch f := n.(type) {
			case *ast.FuncDecl:
				if v, _ := info.Defs[f.Name].(*types.Func); v != nil {
					s, _ = v.Type().(*types.Signature)
				}
			case *ast.FuncLit:
				s, _ = info.TypeOf(f).(*types.Signature)
			default:
				continue
			}
			if s != nil && s.Results().Len() == 1 {
				return s.Results().At(0).Type()
			}
			return nil
		}
	case *ast.CallExpr:
		t := info.TypeOf(x.Fun)
		if t == nil {
			return nil
		}
		s, _ := t.Underlying().(*types.Signature)
		if s == nil {
			return nil
		}
		formals, fixed := s.Params().Len(), s.Params().Len()
		var tail *types.Slice
		if s.Variadic() {
			if formals == 0 {
				return nil
			}
			fixed--
			tail, _ = s.Params().At(fixed).Type().Underlying().(*types.Slice)
			if tail == nil || len(x.Args) < fixed || x.Ellipsis.IsValid() && len(x.Args) != formals {
				return nil
			}
		} else if x.Ellipsis.IsValid() || len(x.Args) != formals {
			return nil
		}
		for i, a := range x.Args {
			if ast.Unparen(a) != lit {
				continue
			}
			if i < fixed {
				return s.Params().At(i).Type()
			}
			if tail != nil && !x.Ellipsis.IsValid() {
				return tail.Elem()
			}
			return nil // a final spread value is a slice, not a function literal
		}
	case *ast.CompositeLit:
		if info.TypeOf(x) == nil {
			return nil
		}
		switch s := info.TypeOf(x).Underlying().(type) {
		case *types.Struct:
			if s.NumFields() != len(x.Elts) {
				return nil
			}
			for i, a := range x.Elts {
				if ast.Unparen(a) == lit {
					return s.Field(i).Type()
				}
			}
		case *types.Slice:
			for _, a := range x.Elts {
				if ast.Unparen(a) == lit {
					return s.Elem()
				}
			}
		}
	case *ast.ValueSpec:
		if len(x.Names) != len(x.Values) {
			return nil
		}
		for i, rhs := range x.Values {
			if ast.Unparen(rhs) == lit {
				return ordinaryRetainedLocalDestination(info.Defs[x.Names[i]])
			}
		}
	case *ast.AssignStmt:
		if x.Tok != token.ASSIGN && x.Tok != token.DEFINE || len(x.Lhs) != len(x.Rhs) {
			return nil
		}
		for i, rhs := range x.Rhs {
			if ast.Unparen(rhs) != lit {
				continue
			}
			id, _ := ast.Unparen(x.Lhs[i]).(*ast.Ident)
			if id == nil {
				return nil
			}
			if x.Tok == token.DEFINE && info.Defs[id] != nil {
				return ordinaryRetainedLocalDestination(info.Defs[id])
			}
			return ordinaryRetainedLocalDestination(info.Uses[id])
		}
	case *ast.KeyValueExpr:
		id, _ := x.Key.(*ast.Ident)
		if v, _ := info.Uses[id].(*types.Var); v != nil && v.IsField() && ast.Unparen(x.Value) == lit {
			return v.Type()
		}
	}
	return nil
}

// The ordinary per-statement emitter can supply a destination only for
// a real local object. Do not treat defaults, globals or stores through
// another owner as local callable initializers.
func ordinaryRetainedLocalDestination(obj types.Object) types.Type {
	v, _ := obj.(*types.Var)
	if v == nil || v.IsField() || v.Name() == "_" || v.Pkg() == nil ||
		v.Parent() == nil || v.Parent() == v.Pkg().Scope() {
		return nil
	}
	return v.Type()
}

func (e Emitter) retainedOption(t types.Type) *ordinaryRetainedOptionGraph {
	if t == nil || e.c == nil || e.genericName != "" {
		return nil
	}
	n, _ := types.Unalias(t).(*types.Named)
	if n != nil && n.Obj().Pkg() != nil {
		if q := e.c.ordinaryRetainedOptions[n.Obj().Pkg()]; q != nil && types.Identical(n, q.option) {
			return q
		}
	}
	return nil
}

func (e Emitter) retainedCallback(t types.Type) bool {
	return e.c != nil && e.genericName == "" && e.c.ordinaryRetainedOptions[e.p.Type] != nil &&
		ordinaryRetainedAnyCallback(t)
}

func (e Emitter) retainedCallbackMap(m *types.Map) bool {
	q := e.c.ordinaryRetainedOptions[e.p.Type]
	return q != nil && m != nil && e.genericName == "" && types.Identical(m.Key(), types.Typ[types.String]) &&
		types.Identical(m.Elem(), q.record)
}

func (e Emitter) retainedCallbackRecord(t types.Type) bool {
	q := e.c.ordinaryRetainedOptions[e.p.Type]
	return q != nil && t != nil && e.genericName == "" && types.Identical(t, q.record)
}

func (e Emitter) retainedOptionTypeDecl(t types.Type, n *ast.TypeSpec) string {
	q := e.retainedOption(t)
	if q == nil {
		return ""
	}
	arg := e.valueType(q.option.Underlying().(*types.Signature).Params().At(0).Type(), n)
	return "#[allow(non_camel_case_types)]\npub type " + name(n.Name.Name) +
		" = Option<crate::go_retained_callback::OptionHandle<" + arg + ">>;\n"
}

func (e Emitter) emitRetainedCallbackValue(x ast.Expr, want types.Type) string {
	q := e.c.ordinaryRetainedOptions[e.p.Type]
	isOption := e.retainedOption(want) != nil
	isCallback := e.retainedCallback(want)
	isStrings := e.ownedEnvCallbackType(want)
	if !isOption && !isCallback && !isStrings || q == nil && !isOption {
		return ""
	}
	// A named option's destination already determines its nullable ABI,
	// even when the caller does not own a local retained graph.
	if e.nilLiteral(x) {
		return "None"
	}
	if q == nil {
		return "" // non-nil literals still need the caller's exact ownership plan
	}
	rust := ordinaryRetainedCallbackRustType
	if isOption {
		rust = e.valueType(want, x)
	} else if isStrings {
		rust = ordinaryRetainedStringsRustType
	}
	switch v := ast.Unparen(x).(type) {
	case *ast.FuncLit:
		plan := q.literals[v]
		if plan == nil {
			e.reject(v, "retained option/callback capture has no checked ownership plan")
		}
		if isCallback && q.iter!=nil {
			if code:=q.iter.wrapperRust(e,v);code!=""{return code}
		}
		if isCallback && q.table != nil && q.table.merge != nil && q.table.merge.dispatch == plan {
			m := q.table.merge
			for _, v := range plan.captures {
				if e.slots[v.object] || e.arraySlots[v.object] {
					e.reject(plan.lit, "retained dispatch still has an address-taken binding")
				}
			}
			// The proof admits no other use of the prior record. Freeze
			// only its real callback field at the physical replacement,
			// not a map lookup or a closure owning the whole older chain.
			mask := e.object(m.mask, m.mask.Name())
			newer := e.object(m.newBinding, m.newBinding.Name())
			previous := e.object(m.previous, m.previous.Name()) + "." + name(m.member.Name())
			return "crate::go_retained_callback::merge(" + mask + ", &" + newer + ", &" + previous + ")"
		}
		return e.emitOrdinaryRetainedLiteral(plan, rust, isOption)
	case *ast.SelectorExpr:
		if !ordinaryRetainedStoredSelector(e.p.Info, v) {
			e.reject(v, "retained callback requires a checked local function item or a direct stored field")
		}
	case *ast.Ident:
		if f, _ := e.p.Info.Uses[v].(*types.Func); f != nil {
			if f.Pkg() == nil || f.Pkg() != e.p.Type || e.c.pkgs[f.Pkg().Path()] != e.p || f.Parent() != f.Pkg().Scope() ||
				!types.Identical(f.Type(), want.Underlying()) {
				e.reject(v, "retained callback requires the exact checked compiled function item")
			}
			item := e.object(f, f.Name())
			if isOption {
				return "{ let _g_fn: " + rust + " = Some(crate::go_retained_callback::OptionHandle::new(" + item + ")); _g_fn }"
			}
			return "crate::go_retained_callback::callback(" + item + ")"
		}
	}
	return "" // ordinary typed value copies use existing Clone paths
}

// Owning a selected local callback does not prove the representation of
// an imported function item, promoted field, or method value.
func ordinaryRetainedStoredSelector(info *types.Info, selector *ast.SelectorExpr) bool {
	pick := info.Selections[selector]
	return pick != nil && pick.Kind() == types.FieldVal && len(pick.Index()) == 1
}

func (e Emitter) invokeRetainedCallback(n *ast.CallExpr) string {
	t := e.p.Info.TypeOf(n.Fun)
	opt := e.retainedOption(t)
	raw := e.retainedCallback(t)
	if opt == nil && !raw || e.p.Info.Types[n.Fun].IsType() {
		return ""
	}
	// A direct function call of the same shape is not a stored function
	// value. Keep its established direct/specialized function path.
	switch x := ast.Unparen(n.Fun).(type) {
	case *ast.Ident:
		if v, _ := e.p.Info.Uses[x].(*types.Var); v == nil || e.closures[v] != nil {
			return ""
		}
	case *ast.SelectorExpr:
		if !ordinaryRetainedStoredSelector(e.p.Info, x) {
			return ""
		}
	}
	s := t.Underlying().(*types.Signature)
	if n.Ellipsis.IsValid() || len(n.Args) != s.Params().Len() {
		e.reject(n, "retained option/callback argument shape is not lowered")
	}
	ops := append([]ast.Expr{n.Fun}, n.Args...)
	e.checkSiblingTrapOrder(ops, "retained callback mixes calls with potentially trapping operands")
	e.checkNamedPanicOperands(ops, "retained callback mixes calls with potentially trapping operands")
	var b strings.Builder
	b.WriteString("{ let _g_retained_fn = " + e.eval(n.Fun, nil) + "; ")
	var args []string
	for i, x := range n.Args {
		name := "_g_retained_arg_" + strconv.Itoa(i)
		b.WriteString("let " + name + " = " + e.eval(x, s.Params().At(i).Type()) + "; ")
		args = append(args, name)
	}
	b.WriteString("_g_retained_fn.as_ref().expect(\"call of nil Go function\").invoke(" + strings.Join(args, ", ") + ") }")
	return b.String()
}

// A reference to a checked package function has no receiver or other
// evaluated operand. It is never nil, unlike a variable, field or call
// result of the same signature. Do not fold a method value or expression.
func (e Emitter) retainedDirectFunctionItem(x ast.Expr) bool {
	info := e.p.Info
	var f *types.Func
	switch value := ast.Unparen(x).(type) {
	case *ast.Ident:
		f, _ = info.Uses[value].(*types.Func)
	case *ast.SelectorExpr:
		if info.Selections[value] != nil {
			return false
		}
		host, _ := ast.Unparen(value.X).(*ast.Ident)
		binding, _ := info.Uses[host].(*types.PkgName)
		f, _ = info.Uses[value.Sel].(*types.Func)
		if binding == nil || f == nil || binding.Imported() != f.Pkg() {
			return false
		}
	}
	if f == nil || f.Pkg() == nil || f.Parent() != f.Pkg().Scope() {
		return false
	}
	owner := e.c.pkgs[f.Pkg().Path()]
	return owner != nil && owner.Type == f.Pkg() && owner.Type.Scope().Lookup(f.Name()) == f
}

func (e Emitter) retainedCallbackNilTest(n *ast.BinaryExpr) string {
	left, right := n.X, n.Y
	if e.nilLiteral(left) {
		left, right = right, left
	}
	typ := e.p.Info.TypeOf(left)
	if !e.nilLiteral(right) || !e.retainedCallback(typ) && e.retainedOption(typ) == nil ||
		n.Op != token.EQL && n.Op != token.NEQ {
		return ""
	}
	if e.retainedDirectFunctionItem(left) {
		return strconv.FormatBool(n.Op == token.NEQ)
	}
	method := "is_none"
	if n.Op == token.NEQ {
		method = "is_some"
	}
	return "(" + e.eval(left, nil) + ")." + method + "()"
}

func (e Emitter) retainedCallbackRecordDebug(spec *ast.TypeSpec) string {
	t := e.p.Info.Defs[spec.Name].Type()
	if !e.retainedCallbackRecord(t) {
		return ""
	}
	return fmt.Sprintf("impl std::fmt::Debug for %s { fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result { f.debug_struct(%s).finish_non_exhaustive() } }\n", name(spec.Name.Name), quote(spec.Name.Name))
}

func (c *Compiler) emitRetainedCallbackModule(top *strings.Builder) {
	if len(c.ordinaryRetainedOptions) == 0 {
		return
	}
	top.WriteString("pub mod go_retained_callback;\n")
	rt := ordinaryRetainedCallbackRuntime
	if len(c.ordinaryRetainedEnvOptions) != 0 {
		rt += "pub type Strings = Option<std::rc::Rc<dyn Fn() -> crate::go_slice::Slice<crate::go_string::Str>>>;\n"
	}
	var arity, numeric, iter bool
	for _, q := range c.ordinaryRetainedOptions {
		arity = arity || q.arity != nil
		numeric = numeric || q.numeric != nil
		if q.iter!=nil {
			if q.iter.pull!=c.ordinaryOwnedPull { fail("closed-pull","retained iterator function lost its exact installed Pull protocol") }
			iter=true
		}
	}
	if iter {
		rt += "pub type IterLeaf = Option<Rc<dyn Fn(Value, Args) -> crate::go_owned_pull::Pull>>;\n"
	}
	if arity {
		rt += ordinaryRetainedArityRuntime()
	}
	if numeric {
		rt += ordinaryRetainedNumericRuntime()
	}
	c.files["src/go_retained_callback.rs"] = []byte(rt)
}

const ordinaryRetainedCallbackRuntime = `
use std::fmt;
use std::rc::Rc;

type Value = crate::go_closed_any::ScalarAny;
type Args = crate::go_slice::Slice<Value>;
type Leaf = Option<Rc<dyn Fn(Value, Args) -> Value>>;
pub type Callback = Option<Rc<CallbackValue>>;

// A nullable CompilerOption keeps its callable body, but does not expose
// a closure's captures when any containing Go record derives Debug.
pub struct OptionHandle<T>(Rc<dyn Fn(T)>);
impl<T: 'static> OptionHandle<T> {
    pub fn new(f: impl Fn(T) + 'static) -> Self { Self(Rc::new(f)) }
    pub fn invoke(&self, value: T) { (self.0)(value); }
}
impl<T> Clone for OptionHandle<T> {
    fn clone(&self) -> Self { Self(Rc::clone(&self.0)) }
}
impl<T> fmt::Debug for OptionHandle<T> {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result { f.write_str("RetainedOption") }
}

// The checked dispatch matches a Go int64 mask. The table owns only the
// actual callable leaves; no cell points to an older or newer dispatch.
// Both invoking and releasing a table are independent of update history.
pub struct CallbackValue {
    arity: Option<Box<[Leaf; 64]>>,
    otherwise: Leaf,
}
impl fmt::Debug for CallbackValue {
    fn fmt(&self, f: &mut fmt::Formatter<'_>) -> fmt::Result { f.write_str("RetainedCallback") }
}
impl CallbackValue {
    fn selected(&self, len: usize) -> &Leaf {
        self.arity.as_ref().and_then(|a| a.get(len)).unwrap_or(&self.otherwise)
    }
    pub fn invoke(&self, x: Value, xs: Args) -> Value {
        let len = usize::try_from(xs.len()).expect("invalid Go slice length");
        self.selected(len).as_ref().expect("call of nil Go function")(x, xs)
    }
}

pub(crate) fn callback(f: impl Fn(Value, Args) -> Value + 'static) -> Callback {
    Some(Rc::new(CallbackValue { arity: None, otherwise: Some(Rc::new(f)) }))
}

pub(crate) fn merge(mask: i64, newer: &Callback, previous: &Callback) -> Callback {
    fn pick(callback: &Callback, len: usize) -> Leaf {
        callback.as_ref().and_then(|c| c.selected(len).clone())
    }
    let bits = mask as u64;
    let arity = Box::new(std::array::from_fn(|i| {
        pick(if bits & (1_u64 << i) != 0 { newer } else { previous }, i)
    }));
    // A shift by 64 or more is zero in the Go int operand. Every such
    // length follows the previous callback's already frozen fallback.
    Some(Rc::new(CallbackValue { arity: Some(arity), otherwise: pick(previous, 64) }))
}
`
