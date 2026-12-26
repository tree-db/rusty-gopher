package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
	"strings"
)

// A VM call packet keeps an actual compatible function value, arity, and
// name. Its only recognized read is the VM's own type-dispatched arm. The
// preparation below does not accept a guessed runtime from these shapes.
type ordinaryVMCallPacket struct {
	pkg        *Package
	arm        *ast.CaseClause
	packet     *types.Var
	literals   map[*ast.CompositeLit]ast.Expr
	arity      *ast.TypeAssertExpr
	label      *ast.TypeAssertExpr
	invoke     *ast.CallExpr
	factories  map[*types.Func]*ordinaryVMCallFactory
	fields     map[*types.Var]map[*ast.SelectorExpr]bool
	fieldCalls map[*ast.CallExpr]*ast.SelectorExpr
}

type ordinaryVMCallEmission struct {
	proof      *ordinaryVMCallPacket
	breakError *nativeVMLabeledBreakRuntime
	providers  map[ast.Expr]ordinaryVMCallProvider
	factories  map[*ast.FuncDecl]*ordinaryVMCallFactory
	retainedFields *nativeVMRetainedFieldSources
}

type ordinaryVMCallProvider struct {
	fn       *types.Func
	receiver *ast.SelectorExpr
	owner    *types.Named
	factory  *ordinaryVMCallFactory
	retainedField *ast.SelectorExpr
}

// Captures are copied at the actual factory call and then bound inside its
// returned callable. They are not read at the later packet dispatch site.
type ordinaryVMCallFactory struct {
	decl     *ast.FuncDecl
	fn       *types.Func
	literal  *ast.FuncLit
	result   ast.Expr
	captured []*types.Var
}

func ordinaryVMCallableSignature(t types.Type) *types.Signature {
	if t == nil {
		return nil
	}
	sig, _ := types.Unalias(t).(*types.Signature)
	if sig == nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!exactRecursiveEmptyInterface(sig.Params().At(0).Type()) ||
		!exactRecursiveEmptyInterface(sig.Results().At(0).Type()) {
		return nil
	}
	if ordinaryAnyCollectionTag(types.Unalias(sig.Params().At(1).Type())) != "Array" {
		return nil
	}
	return sig
}

func ordinaryVMCallArray(t types.Type) bool {
	if t != nil {
		if a, _ := types.Unalias(t).(*types.Array); a != nil && a.Len() == 3 && exactRecursiveEmptyInterface(a.Elem()) {
			return true
		}
	}
	return false
}

func (c *Compiler) prepareOrdinaryVMCallPackets(words *ordinaryWordRecordPlan, scratch *ordinaryAnyScratchPlan) *ordinaryVMCallPacket {
	if words == nil || scratch == nil || words.pkg != scratch.pkg || words.payload == nil ||
		words.discriminant == nil || !c.eligibleOrdinaryAnyDataPackage(words.pkg) {
		return nil
	}
	p := words.pkg
	parents := map[ast.Node]ast.Node{}
	funcs := map[*types.Func]*ast.FuncDecl{}
	for _, file := range p.Files {
		for node, parent := range closedCallableParents(file) {
			parents[node] = parent
		}
		for _, raw := range file.Decls {
			if f, ok := raw.(*ast.FuncDecl); ok && f.Body != nil {
				if fn, _ := p.Info.Defs[f.Name].(*types.Func); fn != nil {
					funcs[fn] = f
				}
			}
		}
	}
	info := p.Info
	scan := &ordinaryWordRecordScan{
		info: info, record: words.owner, tag: words.discriminant, value: words.payload,
		parents: parents, funcs: funcs, readonly: map[*types.Func]uint8{},
	}
	plan := &ordinaryVMCallPacket{
		pkg: p, literals: map[*ast.CompositeLit]ast.Expr{},
		factories: map[*types.Func]*ordinaryVMCallFactory{}, fields: map[*types.Var]map[*ast.SelectorExpr]bool{},
		fieldCalls: map[*ast.CallExpr]*ast.SelectorExpr{},
	}
	good := true
	var tag int64
	for _, file := range p.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			if !good {
				return false
			}
			tw, _ := n.(*ast.TypeSwitchStmt)
			if tw == nil || tw.Init != nil {
				return true
			}
			as, _ := tw.Assign.(*ast.AssignStmt)
			if as == nil || as.Tok != token.DEFINE || len(as.Rhs) != 1 || len(as.Lhs) != 1 {
				return true
			}
			ta, _ := ast.Unparen(as.Rhs[0]).(*ast.TypeAssertExpr)
			if ta == nil || ta.Type != nil {
				return true
			}
			sel := scan.field(ta.X, words.payload)
			if sel == nil {
				return true
			}
			for _, item := range tw.Body.List {
				arm := item.(*ast.CaseClause)
				if len(arm.List) != 1 || !ordinaryVMCallArray(info.TypeOf(arm.List[0])) {
					continue
				}
				guard := scan.guardedCase(tw, sel.X)
				if plan.arm != nil || guard == nil || len(guard.tags) != 1 || guard.tags[0] == 0 ||
					!scan.stableBefore(guard, tw, false) {
					good = false
					break
				}
				tag, plan.arm = guard.tags[0], arm
			}
			return good
		})
	}
	if !good || plan.arm == nil {
		return nil
	}
	plan.packet, _ = info.Implicits[plan.arm].(*types.Var)
	if plan.packet == nil || !ordinaryVMCallArray(plan.packet.Type()) ||
		!plan.checkOriginalPacketReads(parents, scratch) {
		return nil
	}

	// Record direct literals; one genuine forwarding method may transport
	// an opaque int program counter or one of these literal packets.
	knownArgs := map[*ast.CallExpr]*ast.CompositeLit{}
	knownMethods := map[*types.Func]*types.Var{}
	for _, file := range p.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			if !good {
				return false
			}
			lit, _ := n.(*ast.CompositeLit)
			if lit == nil || !ordinaryVMCallArray(info.TypeOf(lit)) {
				return true
			}
			if len(lit.Elts) != 3 || ordinaryVMCallableSignature(info.TypeOf(lit.Elts[0])) == nil ||
				!ordinaryVMExactScalar(info.TypeOf(lit.Elts[1]), types.Typ[types.Int]) ||
				!ordinaryVMExactScalar(info.TypeOf(lit.Elts[2]), types.Typ[types.String]) {
				good = false
				return false
			}
			if !ordinaryVMCallPayloadSite(scan, lit, tag) {
				call, _ := closedCallableParent(parents, lit).(*ast.CallExpr)
				method := ordinaryVMCallDirectMethod(info, call)
				own := funcs[method]
				if own == nil || len(call.Args) == 0 || ast.Unparen(call.Args[0]) != lit ||
					method.Type().(*types.Signature).Variadic() {
					good = false
					return false
				}
				formal := method.Type().(*types.Signature).Params().At(0)
				if !exactRecursiveEmptyInterface(formal.Type()) ||
					!ordinaryVMCallFormal(scan, own, formal, tag) {
					good = false
					return false
				}
				knownArgs[call], knownMethods[method] = lit, formal
			}
			value := lit.Elts[0]
			plan.literals[lit] = value
			switch x := ast.Unparen(value).(type) {
			case *ast.CallExpr:
				if id, _ := ast.Unparen(x.Fun).(*ast.Ident); id != nil {
					f, _ := info.Uses[id].(*types.Func)
					if src := funcs[f]; src != nil {
						if factory := ordinaryVMFactoryShape(p, src, f); factory != nil {
							plan.factories[f] = factory
						}
					}
				}
			case *ast.SelectorExpr:
				if sel := info.Selections[x]; sel != nil && sel.Kind() == types.FieldVal && len(sel.Index()) == 1 {
					if member, _ := sel.Obj().(*types.Var); member != nil {
						if plan.fields[member] == nil {
							plan.fields[member] = map[*ast.SelectorExpr]bool{}
						}
						plan.fields[member][x] = true
					}
				}
			}
			return true
		})
	}
	if !good || len(plan.literals) == 0 || len(knownMethods) == 0 {
		return nil
	}

	for _, file := range p.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			if !good {
				return false
			}
			switch x := n.(type) {
			case *ast.ArrayType:
				if ordinaryVMCallArray(info.TypeOf(x)) &&
					closedCallableParent(parents, x) != plan.arm {
					lit, _ := closedCallableParent(parents, x).(*ast.CompositeLit)
					good = lit != nil && plan.literals[lit] != nil
				}
			case *ast.SelectorExpr:
				s := info.Selections[x]
				if s == nil {
					break
				}
				if field, _ := s.Obj().(*types.Var); plan.fields[field] != nil {
					reads := plan.fields[field]
					if s.Kind() != types.FieldVal || len(s.Index()) != 1 {
						good = false
						break
					}
					if !reads[x] {
						call, _ := closedCallableParent(parents, x).(*ast.CallExpr)
						if call == nil || ast.Unparen(call.Fun) != x || call.Ellipsis.IsValid() || len(call.Args) != 2 {
							good = false // not a stored or writable unproven callable value
							break
						}
						plan.fieldCalls[call] = x
					}
				}
				method, _ := s.Obj().(*types.Func)
				if knownMethods[method] != nil {
					call, _ := closedCallableParent(parents, x).(*ast.CallExpr)
					good = call != nil && ast.Unparen(call.Fun) == x && !call.Ellipsis.IsValid() &&
						len(call.Args) != 0 && (knownArgs[call] != nil ||
						ordinaryVMExactScalar(info.TypeOf(call.Args[0]), types.Typ[types.Int]))
				}
			case *ast.Ident:
				if f, _ := info.Uses[x].(*types.Func); plan.factories[f] != nil {
					call, _ := closedCallableParent(parents, x).(*ast.CallExpr)
					if call == nil || ast.Unparen(call.Fun) != x || call.Ellipsis.IsValid() {
						good = false
						break
					}
					lit, _ := closedCallableParent(parents, call).(*ast.CompositeLit)
					good = lit != nil && ast.Unparen(plan.literals[lit]) == call
				}
			case *ast.CompositeLit:
				if types.Identical(info.TypeOf(x), words.owner) {
					kind, present := ordinaryVMCallLiteralField(info, x, words.discriminant)
					if present {
						id, ok := scan.constant(kind)
						if !ok {
							good = false
						} else if id == tag {
							arg, present := ordinaryVMCallLiteralField(info, x, words.payload)
							if !present {
								good = false
							} else if packet, _ := ast.Unparen(arg).(*ast.CompositeLit); packet != nil {
								good = plan.literals[packet] != nil
							} else {
								v := ordinaryBinaryAnyLocal(info, arg)
								good = ordinaryVMExactScalar(info.TypeOf(arg), types.Typ[types.Int])
								for _, known := range knownMethods {
									good = good || v != nil && known == v
								}
							}
						}
					}
				}
			case *ast.AssignStmt:
				for _, lhs := range x.Lhs {
					if !good {
						break
					}
					if scan.field(lhs, words.discriminant) != nil {
						if len(x.Lhs) != 1 || len(x.Rhs) != 1 || x.Tok != token.ASSIGN {
							good = false
						} else {
							id, ok := scan.constant(x.Rhs[0])
							good = ok && id != tag
						}
					}
					if val := scan.field(lhs, words.payload); val != nil {
						guard := scan.guardedCase(x, val.X)
						if guard == nil {
							good = false
						} else {
							for _, id := range guard.tags {
								if id == tag && (len(x.Lhs) != 1 || len(x.Rhs) != 1 ||
									!ordinaryVMExactScalar(info.TypeOf(x.Rhs[0]), types.Typ[types.Int])) {
									good = false
								}
							}
						}
					}
				}
			}
			return good
		})
	}
	if !good {
		return nil
	}
	return plan
}

func (p *ordinaryVMCallPacket) checkOriginalPacketReads(parents map[ast.Node]ast.Node, scratch *ordinaryAnyScratchPlan) bool {
	info := p.pkg.Info
	seen := map[int64]*ast.TypeAssertExpr{}
	good := true
	ast.Inspect(p.arm, func(n ast.Node) bool {
		if !good {
			return false
		}
		id, _ := n.(*ast.Ident)
		if id == nil || info.Uses[id] != p.packet {
			return true
		}
		index, _ := closedCallableParent(parents, id).(*ast.IndexExpr)
		if index == nil || ast.Unparen(index.X) != id {
			good = false
			return false
		}
		value := info.Types[index.Index].Value
		if value == nil || value.Kind() != constant.Int {
			good = false
			return false
		}
		cell, ok := constant.Int64Val(value)
		good = ok
		assert, _ := closedCallableParent(parents, index).(*ast.TypeAssertExpr)
		if !good || cell < 0 || cell > 2 || seen[cell] != nil || assert == nil || assert.Type == nil ||
			ast.Unparen(assert.X) != index || !types.Identical(info.TypeOf(assert), info.TypeOf(assert.Type)) {
			good = false
			return false
		}
		seen[cell] = assert
		return true
	})
	if !good || len(seen) != 3 || ordinaryVMCallableSignature(info.TypeOf(seen[0].Type)) == nil ||
		!types.Identical(info.TypeOf(seen[1].Type), types.Typ[types.Int]) ||
		!types.Identical(info.TypeOf(seen[2].Type), types.Typ[types.String]) {
		return false
	}
	invoke, _ := closedCallableParent(parents, seen[0]).(*ast.CallExpr)
	bind, _ := closedCallableParent(parents, seen[1]).(*ast.AssignStmt)
	choose, _ := closedCallableParent(parents, seen[2]).(*ast.SwitchStmt)
	out, _ := closedCallableParent(parents, scratch.window).(*ast.AssignStmt)
	if invoke == nil || ast.Unparen(invoke.Fun) != seen[0] || len(invoke.Args) != 2 || invoke.Ellipsis.IsValid() ||
		bind == nil || bind.Tok != token.DEFINE || len(bind.Lhs) != 1 || len(bind.Rhs) != 1 ||
		choose == nil || ast.Unparen(choose.Tag) != seen[2] ||
		out == nil || out.Tok != token.DEFINE || len(out.Lhs) != 2 || len(out.Rhs) != 2 ||
		ast.Unparen(out.Rhs[1]) != scratch.window {
		return false
	}
	arity := ordinaryKeysDefined(info, bind.Lhs[0])
	x, args := ordinaryKeysDefined(info, out.Lhs[0]), ordinaryKeysDefined(info, out.Lhs[1])
	if arity == nil || ordinaryBinaryAnyLocal(info, scratch.window.High) != arity ||
		!ordinaryKeysUses(info, invoke.Args, x, args) {
		return false
	}
	p.arity, p.label, p.invoke = seen[1], seen[2], invoke
	return true
}

func ordinaryVMCallDirectMethod(info *types.Info, call *ast.CallExpr) *types.Func {
	if call == nil {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel != nil {
		if m := info.Selections[sel]; m != nil && m.Kind() == types.MethodVal && len(m.Index()) == 1 {
			f, _ := m.Obj().(*types.Func)
			return f
		}
	}
	return nil
}

func ordinaryVMCallFormal(scan *ordinaryWordRecordScan, decl *ast.FuncDecl, formal *types.Var, tag int64) bool {
	count, good := 0, true
	ast.Inspect(decl.Body, func(n ast.Node) bool {
		if !good {
			return false
		}
		if id, ok := n.(*ast.Ident); ok && scan.info.Uses[id] == formal {
			count++
			good = ordinaryVMCallPayloadSite(scan, id, tag)
		}
		return good
	})
	// The original compiler forwards its packet from both the zero-arity
	// branch and the ordinary argument compilation suffix.
	return good && count != 0
}

func ordinaryVMCallPayloadSite(q *ordinaryWordRecordScan, expression ast.Expr, tag int64) bool {
	item, _ := closedCallableParent(q.parents, expression).(*ast.KeyValueExpr)
	if item == nil || ast.Unparen(item.Value) != expression {
		return false
	}
	key, _ := item.Key.(*ast.Ident)
	owner, _ := q.parents[item].(*ast.CompositeLit)
	if key == nil || q.info.Uses[key] != q.value || owner == nil || !types.Identical(q.info.TypeOf(owner), q.record) {
		return false
	}
	for _, raw := range owner.Elts {
		if row, ok := raw.(*ast.KeyValueExpr); ok {
			if key, ok := row.Key.(*ast.Ident); ok && q.info.Uses[key] == q.tag {
				n, ok := q.constant(row.Value)
				return ok && n == tag
			}
		}
	}
	return false
}

func ordinaryVMExactScalar(t types.Type, want *types.Basic) bool {
	return t != nil && types.Identical(types.Default(t), want)
}

func ordinaryVMCallLiteralField(info *types.Info, literal *ast.CompositeLit, field *types.Var) (ast.Expr, bool) {
	for _, raw := range literal.Elts {
		if row, ok := raw.(*ast.KeyValueExpr); ok {
			if key, ok := row.Key.(*ast.Ident); ok && info.Uses[key] == field {
				return row.Value, true
			}
		}
	}
	return nil, false
}

// ordinaryVMFactoryShape recognizes a single immutable Go formal captured by
// a returned callable. The original return expression is kept and lowered
// through the checked data emitter, not reconstructed from capture metadata.
// Only pure binding structure is decided here; the result type must be owned
// by the eventual producer/output plan before this callable can be installed.
func ordinaryVMFactoryShape(p *Package, decl *ast.FuncDecl, fn *types.Func) *ordinaryVMCallFactory {
	if decl == nil || decl.Body == nil || decl.Recv != nil || len(decl.Body.List) != 1 || fn == nil ||
		fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() || p.Info.Defs[decl.Name] != fn {
		return nil
	}
	sig := fn.Type().(*types.Signature)
	if sig.Variadic() || sig.TypeParams().Len() != 0 || sig.Params().Len() != 1 || sig.Results().Len() != 1 {
		return nil
	}
	capture := sig.Params().At(0)
	if capture.Name() == "" || capture.Name() == "_" || recursiveAnyScalarTag(capture.Type()) == "" {
		return nil
	}
	ret, _ := decl.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return nil
	}
	lit, _ := ast.Unparen(ret.Results[0]).(*ast.FuncLit)
	if lit == nil || ordinaryVMCallableSignature(sig.Results().At(0).Type()) == nil ||
		!types.Identical(p.Info.TypeOf(lit), sig.Results().At(0).Type()) || len(lit.Body.List) != 1 {
		return nil
	}
	payload, _ := lit.Body.List[0].(*ast.ReturnStmt)
	if payload == nil || len(payload.Results) != 1 {
		return nil
	}
	cs := ordinaryVMCallableSignature(p.Info.TypeOf(lit))
	seen := false
	good := true
	ast.Inspect(payload.Results[0], func(n ast.Node) bool {
		if !good {
			return false
		}
		switch x := n.(type) {
		case *ast.FuncLit:
			good = false
		case *ast.UnaryExpr:
			if x.Op == token.AND {
				if id, _ := ast.Unparen(x.X).(*ast.Ident); id != nil && p.Info.Uses[id] == capture {
					good = false // never an addressable capture
				}
			}
		case *ast.Ident:
			if v, _ := p.Info.Uses[x].(*types.Var); v != nil && !v.IsField() {
				switch v {
				case capture:
					seen = true
				case cs.Params().At(0), cs.Params().At(1):
				default:
					// An independent graph must certify any read of
					// retained mutable package state.
					good = false
				}
			}
		}
		return good
	})
	if !good || !seen {
		return nil
	}
	return &ordinaryVMCallFactory{
		decl: decl, fn: fn, literal: lit, result: payload.Results[0], captured: []*types.Var{capture},
	}
}

func ordinaryVMInlineFactoryResult(info *types.Info, result ast.Expr) bool {
	t := info.TypeOf(result)
	if t == nil {
		return false
	}
	if info.Types[result].IsNil() || exactRecursiveEmptyInterface(t) {
		return true
	}
	t = types.Default(t)
	return recursiveAnyScalarTag(t) != "" || ordinaryAnyDataTag(t) != ""
}

// Only providers with a represented value may enter the packet runtime.
// A shape proof is insufficient: an arbitrary function field or returned
// stored closure needs its own retained owner/producer contract. In
// particular do not substitute the contents of a nil inner slot or a
// package function with a similar spelling.
func (c *Compiler) prepareOrdinaryVMCallEmission(proof *ordinaryVMCallPacket) *ordinaryVMCallEmission {
	return c.prepareOrdinaryVMCallEmissionWithBreak(proof, nil)
}

func (c *Compiler) prepareOrdinaryVMCallEmissionWithBreak(proof *ordinaryVMCallPacket,
	br *nativeVMLabeledBreakRuntime) *ordinaryVMCallEmission {
	return c.prepareOrdinaryVMCallEmissionWithRetained(proof,br,nil)
}

// The old entry remains the direct-only discipline. The actual closed
// retained registry path joins its exact original field producers and
// custom options explicitly; a compatible field signature is not enough.
func (c *Compiler) prepareOrdinaryVMCallEmissionWithRetained(proof *ordinaryVMCallPacket,
	br *nativeVMLabeledBreakRuntime, fields *nativeVMRetainedFieldSources) *ordinaryVMCallEmission {
	if proof == nil || !c.eligibleOrdinaryAnyDataPackage(proof.pkg) ||
		c.rustLayout != nil || len(proof.literals) == 0 ||
		br != nil && (br.c != c || br.source == nil || !br.source.ownsFactory(proof, br.source.factory)) ||
		fields!=nil && (fields.proof!=proof || fields.graph==nil || fields.graph.pkg!=proof.pkg ||
			fields.registry==nil || fields.custom==nil || fields.registry.data==nil ||
			fields.registry.data.collections==nil || fields.registry.data.collections.c!=c ||
			len(fields.packets)==0) {
		return nil
	}
	out := &ordinaryVMCallEmission{
		proof: proof, breakError: br, providers: map[ast.Expr]ordinaryVMCallProvider{}, factories: map[*ast.FuncDecl]*ordinaryVMCallFactory{},retainedFields:fields,
	}
	info := proof.pkg.Info
	for _, expr := range proof.literals {
		if ordinaryVMCallableSignature(info.TypeOf(expr)) == nil {
			return nil
		}
		if call, _ := ast.Unparen(expr).(*ast.CallExpr); call != nil && !call.Ellipsis.IsValid() && len(call.Args) == 1 {
			if id, _ := ast.Unparen(call.Fun).(*ast.Ident); id != nil {
				if f, _ := info.Uses[id].(*types.Func); proof.factories[f] != nil {
					q := proof.factories[f]
					if !ordinaryVMInlineFactoryResult(info, q.result) && (br == nil || !br.source.ownsFactory(proof, q)) {
						return nil // e.g. a distinct, not-yet-owned nominal error
					}
					out.providers[expr] = ordinaryVMCallProvider{fn: f, factory: q}
					out.factories[q.decl] = q
					continue
				}
			}
		}
		if sel,_:=ast.Unparen(expr).(*ast.SelectorExpr);sel!=nil && fields!=nil && fields.owns(proof.pkg,sel) {
			out.providers[expr]=ordinaryVMCallProvider{retainedField:sel}
			continue
		}
		provider, ok := ordinaryVMCheckedProvider(proof.pkg, expr)
		if !ok {
			return nil // no partial packet plan or unchecked field value
		}
		out.providers[expr] = provider
	}
	return out
}

func ordinaryVMCheckedProvider(p *Package, expr ast.Expr) (ordinaryVMCallProvider, bool) {
	switch x := ast.Unparen(expr).(type) {
	case *ast.Ident:
		f, _ := p.Info.Uses[x].(*types.Func)
		if f != nil && f.Pkg() == p.Type && f.Parent() == p.Type.Scope() {
			return ordinaryVMCallProvider{fn: f}, true
		}
	case *ast.SelectorExpr:
		s := p.Info.Selections[x]
		if s != nil && s.Kind() == types.MethodVal && len(s.Index()) == 1 {
			f, _ := s.Obj().(*types.Func)
			if f != nil && f.Pkg() == p.Type {
				sig := f.Type().(*types.Signature)
				r := sig.Recv()
				if r == nil || !types.Identical(r.Type(), s.Recv()) {
					return ordinaryVMCallProvider{}, false
				}
				ptr, _ := types.Unalias(r.Type()).(*types.Pointer)
				if ptr != nil {
					owner, _ := types.Unalias(ptr.Elem()).(*types.Named)
					if owner != nil && owner.Obj().Pkg() == p.Type && owner.TypeArgs().Len() == 0 {
						if _, ok := owner.Underlying().(*types.Struct); ok {
							return ordinaryVMCallProvider{fn: f, receiver: x, owner: owner}, true
						}
					}
				}
			}
		}
	}
	return ordinaryVMCallProvider{}, false
}

func (c *Compiler) commitOrdinaryVMCalls(emission *ordinaryVMCallEmission) {
	if c.ordinaryVMCalls == nil {
		c.ordinaryVMCalls = make(map[*types.Package]*ordinaryVMCallEmission)
	}
	c.ordinaryVMCalls[emission.proof.pkg.Type] = emission
}

func (e Emitter) ordinaryVMCallSitePlan() *ordinaryVMCallEmission {
	if !e.ordinaryAnyCollections() || !e.production() {
		return nil
	}
	return e.c.ordinaryVMCalls[e.p.Type]
}

func (e Emitter) ordinaryVMCallPacketBox(x ast.Expr) string {
	q := e.ordinaryVMCallSitePlan()
	lit, _ := ast.Unparen(x).(*ast.CompositeLit)
	if q == nil || lit == nil || q.proof.literals[lit] == nil {
		return ""
	}
	slot := q.providers[q.proof.literals[lit]]
	if slot.fn == nil && slot.retainedField == nil {
		return ""
	}
	e.checkSiblingTrapOrder(lit.Elts, "retained packet fields mix calls with potentially trapping operands")
	e.checkNamedPanicOperands(lit.Elts, "retained packet fields mix calls with potentially trapping operands")
	const module = "crate::go_closed_any::"
	holder := ""
	if slot.retainedField != nil {
		// Evaluate and clone the actual private function field once,
		// before the arity/name siblings. The packet holds the same
		// selected Rc including an older merged dispatch. A nil
		// outer function remains nil; an existing outer callback over
		// a nil raw arity leaf still panics at actual invocation.
		fields:=q.retainedFields
		if fields==nil || !fields.owns(e.p,slot.retainedField) ||
			e.c.ordinaryRetainedOptions[e.p.Type]!=fields.graph {
			e.reject(lit,"retained VM field callback requires its same installed original table")
		}
		field:=e.eval(slot.retainedField,fields.graph.callback.Type())
		value:=ordinaryAnyRustType
		holder="{ let _g_retained_field = "+field+"; _g_retained_field.map(|_g_retained| -> std::rc::Rc<dyn Fn("+
			value+", crate::go_slice::Slice<"+value+">) -> "+value+"> { std::rc::Rc::new(move |_g_call_input, _g_call_args| "+
			"_g_retained.invoke(_g_call_input, _g_call_args)) }) }"
	} else if slot.factory != nil {
		call := ast.Unparen(q.proof.literals[lit]).(*ast.CallExpr)
		x := e.eval(call.Args[0], slot.factory.captured[0].Type())
		holder = e.object(slot.fn, slot.fn.Name()) + "(" + x + ")"
	} else if slot.receiver == nil {
		holder = "Some(std::rc::Rc::new(" + e.object(slot.fn, slot.fn.Name()) + "))"
	} else {
		// A Go MethodVal captures the evaluated pointer, not a clone of
		// its pointee and not a borrowed dereference. A later call gets a
		// fresh handle to the same immutable receiver binding.
		if e.ptrElem(e.p.Info.TypeOf(slot.receiver.X)) != slot.owner ||
			e.recursiveRecord(slot.owner) != nil {
			e.reject(lit, "retained packet method requires the checked nonrecursive pointer ABI")
		}
		rt := e.receiverType(slot.owner, lit)
		host := e.eval(slot.receiver.X, nil)
		holder = "{ let _g_call_recv = " + host + "; Some(std::rc::Rc::new(move |_g_call_input, _g_call_args| " +
			rt + "::" + name(slot.fn.Name()) + "(_g_call_recv.clone(), _g_call_input, _g_call_args))) }"
	}
	e.c.usesOrdinaryVMCalls = true
	return "{ let _g_vm_callback: " + module + "VMCallable = " + holder +
		"; let _g_vm_arity = " + e.eval(lit.Elts[1], types.Typ[types.Int]) +
		"; let _g_vm_name = " + e.eval(lit.Elts[2], types.Typ[types.String]) +
		"; " + ordinaryAnyRustType + "::VMCall(" + module +
		"VMCallPacket{callback: _g_vm_callback, arity: _g_vm_arity, name: _g_vm_name}) }"
}

func (e Emitter) ordinaryVMCallPacketAccess(n *ast.TypeAssertExpr) string {
	q := e.ordinaryVMCallSitePlan()
	if q == nil {
		return ""
	}
	v := q.proof.packet
	switch n {
	case q.proof.arity:
		return e.object(v, v.Name()) + ".arity"
	case q.proof.label:
		return e.object(v, v.Name()) + ".name.clone()"
	}
	return ""
}

func (e Emitter) ordinaryVMCallPacketInvoke(n *ast.CallExpr) string {
	q := e.ordinaryVMCallSitePlan()
	if q == nil || n != q.proof.invoke {
		return ""
	}
	e.c.usesOrdinaryVMCalls = true
	e.checkSiblingTrapOrder(n.Args, "retained packet invocation mixes calls with potentially trapping operands")
	e.checkNamedPanicOperands(n.Args, "retained packet invocation mixes calls with potentially trapping operands")
	v := q.proof.packet
	return "{ let _g_vm_slot = " + e.object(v, v.Name()) +
		".callback.clone(); let _g_vm_input = " + e.eval(n.Args[0], nil) +
		"; let _g_vm_args = " + e.eval(n.Args[1], nil) +
		"; _g_vm_slot.as_ref().expect(\"call of nil Go function\")(_g_vm_input, _g_vm_args) }"
}

func (e Emitter) emitOrdinaryVMFactory(decl *ast.FuncDecl) string {
	q := e.ordinaryVMCallSitePlan()
	if q == nil || q.factories[decl] == nil {
		return ""
	}
	factory := q.factories[decl]
	input := factory.captured[0]
	sig := ordinaryVMCallableSignature(e.p.Info.TypeOf(factory.literal))
	params := make([]string, sig.Params().Len())
	for i := range params {
		v := sig.Params().At(i)
		param := "_g_vm_unused_" + strconv.Itoa(i)
		if v.Name() != "_" && v.Name() != "" {
			param = e.object(v, v.Name())
		}
		params[i] = param + ": " + e.valueType(v.Type(), factory.literal)
	}
	var value string
	if q.breakError != nil && q.breakError.source.ownsFactory(q.proof, factory) {
		value = q.breakError.factoryRust(e, factory)
		if value == "" {
			e.reject(factory.result, "retained VM Break result requires the same installed error and fork owner")
		}
	} else {
		value = e.eval(factory.result, sig.Results().At(0).Type())
	}
	e.c.usesOrdinaryVMCalls = true
	return "pub fn " + e.c.readableName(factory.fn, factory.fn.Name()) + "(" +
		e.object(input, input.Name()) + ": " + e.valueType(input.Type(), decl) +
		") -> crate::go_closed_any::VMCallable { Some(std::rc::Rc::new(move |" +
		strings.Join(params, ", ") + "| " + value + ")) }\n"
}

func (e Emitter) ordinaryVMCallDeclaration(fn *types.Func, v *types.Var, at ast.Node) string {
	q := e.ordinaryVMCallSitePlan()
	if q == nil || fn == nil || v == nil || (v.Name() != "_" && v.Name() != "") {
		return ""
	}
	for _, provider := range q.providers {
		if provider.fn != fn {
			continue
		}
		sig := fn.Type().(*types.Signature)
		for i := 0; i < sig.Params().Len(); i++ {
			if sig.Params().At(i) == v {
				typ := e.valueType(v.Type(), at)
				// This consumes the evaluated argument without inventing a
				// scope binding for an original Go blank identifier.
				return "_g_vm_unused_" + strconv.Itoa(i) + ": " + typ
			}
		}
	}
	return ""
}

const ordinaryVMCallRuntime = `
pub type VMCallable = Option<std::rc::Rc<dyn Fn(ScalarAny, crate::go_slice::Slice<ScalarAny>) -> ScalarAny>>;

#[derive(Clone)]
pub struct VMCallPacket {
    pub(crate) callback: VMCallable,
    pub(crate) arity: i64,
    pub(crate) name: crate::go_string::Str,
}

impl std::fmt::Debug for VMCallPacket {
    fn fmt(&self, f: &mut std::fmt::Formatter<'_>) -> std::fmt::Result {
        // Structural compiler Debug is not Go dynamic formatting.
        f.debug_struct("VMCallPacket").field("arity", &self.arity).field("name", &self.name).finish_non_exhaustive()
    }
}
`
