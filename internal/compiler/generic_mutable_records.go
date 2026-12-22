package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// mutableRecordPlan is a typed candidate for closed scalar specialization.
// It deliberately does not register emission or relax any existing guard.
// Keeping discovery independent of runtime emission makes scope reviewable.
type mutableRecordPlan struct {
	origin      *types.Named
	scalarField bool
	node        *ast.TypeSpec
	methods     map[*types.Func]*ast.FuncDecl
	ctors       map[*types.Func]*ast.FuncDecl
	value       *finiteValueRecord
}

func unconstrainedParam(p *types.TypeParam) bool {
	return p != nil && types.Identical(p.Constraint(), types.Universe.Lookup("any").Type())
}

func mutableNamedRecord(t types.Type) (*types.Named, bool) {
	t = types.Unalias(t)
	ptr, indirect := t.(*types.Pointer)
	if indirect {
		t = types.Unalias(ptr.Elem())
	}
	n, _ := t.(*types.Named)
	return n, indirect
}

// Only package-scoped exported one-T structs with private ordinary fields.
// The original profile has one []T slot; the selected official graph may
// instead use one T slot. Neither profile accepts aliases, tags or nesting.
func discoverMutableRecord(p *Package, d *ast.TypeSpec, allowScalar bool) *mutableRecordPlan {
	if d.Assign.IsValid() || !ast.IsExported(d.Name.Name) {
		return nil
	}
	o, ok := p.Info.Defs[d.Name].(*types.TypeName)
	if !ok || o.Pkg() == nil || o.Parent() != o.Pkg().Scope() || o.IsAlias() {
		return nil
	}
	n, ok := o.Type().(*types.Named)
	if !ok || n.TypeParams().Len() != 1 || n.NumMethods() == 0 {
		return nil
	}
	t := n.TypeParams().At(0)
	r, ok := n.Underlying().(*types.Struct)
	if !ok || !unconstrainedParam(t) {
		return nil
	}
	if r.NumFields() != 1 || r.Tag(0) != "" {
		return nil
	}
	f := r.Field(0)
	if f.Name() == "_" || f.Exported() || f.Embedded() {
		return nil
	}
	scalar := allowScalar && types.Identical(f.Type(), t)
	if !scalar {
		slot, ok := types.Unalias(f.Type()).(*types.Slice)
		if !ok || !types.Identical(slot.Elem(), t) {
			return nil
		}
	}
	return &mutableRecordPlan{origin: n, scalarField: scalar, node: d, methods: map[*types.Func]*ast.FuncDecl{}, ctors: map[*types.Func]*ast.FuncDecl{}}
}

// Recognize the one origin and the one formal by typed identity, not names.
// A constructor or method cannot exchange a different type argument, silently
// create another instance, or expose a second record through its signature.
func (m *mutableRecordPlan) isInstance(t types.Type, formal *types.TypeParam) (yes, pointer bool) {
	n, indirect := mutableNamedRecord(t)
	if n == nil || n.Origin() != m.origin || n.TypeArgs().Len() != 1 {
		return false, indirect
	}
	return types.Identical(n.TypeArgs().At(0), formal), indirect
}

func (m *mutableRecordPlan) binding(f *types.Func) (formal *types.TypeParam, method bool) {
	sig, ok := f.Type().(*types.Signature)
	if !ok || sig.Variadic() {
		return nil, false
	}
	if recv := sig.Recv(); recv != nil {
		rp := sig.RecvTypeParams()
		if rp.Len() != 1 || sig.TypeParams().Len() != 0 {
			return nil, false
		}
		formal = rp.At(0)
		if same, ptr := m.isInstance(recv.Type(), formal); !same || !ptr {
			return nil, false
		}
		method = true
	} else if m.scalarField {
		tp := sig.TypeParams()
		if !f.Exported() || tp.Len() != 1 || sig.Params().Len() == 0 {
			return nil, false
		}
		formal = tp.At(0)
		if same, pointer := m.isInstance(sig.Params().At(0).Type(), formal); !same || !pointer {
			return nil, false
		}
	} else {
		tp := sig.TypeParams()
		if !f.Exported() || tp.Len() != 1 || sig.Results().Len() != 1 {
			return nil, false
		}
		formal = tp.At(0)
		if same, ptr := m.isInstance(sig.Results().At(0).Type(), formal); !same || !ptr {
			return nil, false
		}
	}
	if !unconstrainedParam(formal) {
		return nil, false
	}
	if m.scalarField {
		i := 0
		if !method {
			i = 1 // An exact pointer owner is the first free-function argument.
		}
		if sig.Params().Len() == i && sig.Results().Len() == 1 && sig.Results().At(0).Name() == "" &&
			types.Identical(sig.Results().At(0).Type(), formal) {
			return formal, method
		}
		if sig.Params().Len() == i+1 && sig.Results().Len() == 0 && types.Identical(sig.Params().At(i).Type(), formal) {
			return formal, method
		}
		return nil, false
	}
	check := func(tup *types.Tuple, result bool) bool {
		for i := range tup.Len() {
			t := types.Unalias(tup.At(i).Type())
			if types.Identical(t, formal) || genericScalar(t) {
				continue
			}
			if same, ptr := m.isInstance(t, formal); result && same && ptr && tup.Len() == 1 {
				continue
			}
			return false
		}
		return true
	}
	if !check(sig.Params(), false) || !check(sig.Results(), true) || sig.Results().Len() > 2 {
		return nil, false
	}
	return formal, method
}

// Methods can be declared across files. Every declared method must be
// present and qualify before the whole public record can be admitted. The
// caller must also eventually verify body/evaluation and every actual use.
func closeMutableRecord(p *Package, m *mutableRecordPlan) bool {
	next := *m
	next.methods = make(map[*types.Func]*ast.FuncDecl)
	next.ctors = make(map[*types.Func]*ast.FuncDecl)
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			fd, ok := raw.(*ast.FuncDecl)
			if !ok || fd.Body == nil {
				continue
			}
			f, ok := p.Info.Defs[fd.Name].(*types.Func)
			if !ok {
				continue
			}
			formal, method := m.binding(f)
			if formal == nil {
				continue
			}
			if method {
				next.methods[f.Origin()] = fd
			} else {
				next.ctors[f.Origin()] = fd
			}
		}
	}
	if len(next.ctors) == 0 || len(next.methods) != m.origin.NumMethods() {
		return false
	}
	for i := range m.origin.NumMethods() {
		if fd := next.methods[m.origin.Method(i).Origin()]; fd == nil || !next.closedBody(p, fd) {
			return false
		}
	}
	for _, fd := range next.ctors {
		if !next.closedBody(p, fd) {
			return false
		}
	}
	if !next.acyclicBodyCalls(p) {
		return false
	}
	m.methods, m.ctors = next.methods, next.ctors
	return true
}

// closedBody admits only original typed expressions with a synchronous
// receiver and exact Go slice builtins. It does not prove code generation:
// the specialization still runs the existing typed lowering and safety
// checks, with no new runtime operation replacing these Go operations.
func (m *mutableRecordPlan) closedBody(p *Package, fd *ast.FuncDecl) bool {
	f, ok := p.Info.Defs[fd.Name].(*types.Func)
	if !ok || fd.Body == nil {
		return false
	}
	formal, _ := m.binding(f)
	if formal == nil {
		return false
	}
	sig := f.Type().(*types.Signature)
	if m.scalarField {
		return closedScalarFieldLeaf(p, fd, sig)
	}
	recv := sig.Recv()
	good := true
	ast.Inspect(fd.Body, func(n ast.Node) bool {
		if n == nil || !good {
			return false
		}
		switch x := n.(type) {
		case *ast.BlockStmt, *ast.ReturnStmt, *ast.IfStmt, *ast.ExprStmt,
			*ast.DeclStmt, *ast.ValueSpec, *ast.BasicLit,
			*ast.ParenExpr, *ast.IndexExpr, *ast.SliceExpr, *ast.ArrayType,
			*ast.CompositeLit, *ast.KeyValueExpr:
		case *ast.Ident:
			obj := p.Info.ObjectOf(x)
			// Struct field keys and named private field selectors are
			// resolved by the selected Go type. A free global function
			// or variable may not be read in this bounded body.
			if v, isVar := obj.(*types.Var); isVar && !v.IsField() && v.Pkg() != nil && v.Parent() == v.Pkg().Scope() {
				good = false
			}
		case *ast.GenDecl:
			good = x.Tok == token.VAR
		case *ast.AssignStmt:
			good = x.Tok == token.ASSIGN || x.Tok == token.DEFINE
		case *ast.BinaryExpr:
			switch x.Op {
			case token.ADD, token.SUB, token.EQL, token.NEQ, token.GTR,
				token.LSS, token.GEQ, token.LEQ, token.LAND, token.LOR:
			default:
				good = false
			}
		case *ast.UnaryExpr:
			good = x.Op == token.AND || x.Op == token.NOT || x.Op == token.SUB
		case *ast.SelectorExpr:
			sel := p.Info.Selections[x]
			// Deny imported, promoted or indirectly aliased field accesses.
			good = sel != nil && len(sel.Index()) == 1 && recv != nil
			if good {
				base, ok := ast.Unparen(x.X).(*ast.Ident)
				good = ok && p.Info.Uses[base] == recv
			}
		case *ast.CallExpr:
			good = !x.Ellipsis.IsValid()
			switch callee := ast.Unparen(x.Fun).(type) {
			case *ast.Ident:
				switch callee.Name {
				case "len", "append", "make", "copy":
					good = good && p.Info.Uses[callee] == types.Universe.Lookup(callee.Name)
					for _, arg := range x.Args {
						ast.Inspect(arg, func(node ast.Node) bool {
							if call, ok := node.(*ast.CallExpr); ok {
								sel, isSel := ast.Unparen(call.Fun).(*ast.SelectorExpr)
								if isSel && p.Info.Selections[sel] != nil {
									good = false
								}
							}
							return good
						})
					}

				default:
					good = false
				}
			case *ast.SelectorExpr:
				sel := p.Info.Selections[callee]
				good = good && sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) == 1
				if good {
					fn, ok := sel.Obj().(*types.Func)
					good = ok && m.methods[fn.Origin()] != nil
				}
			default:
				good = false
			}
		default:
			good = false
		}
		return good
	})
	return good
}

// Keep body recursion out of this first variant. Each edge is a synchronous
// same-receiver method call already checked by closedBody.
func (m *mutableRecordPlan) acyclicBodyCalls(p *Package) bool {
	state := map[*types.Func]byte{}
	var visit func(*types.Func) bool
	visit = func(f *types.Func) bool {
		switch state[f] {
		case 1:
			return false
		case 2:
			return true
		}
		state[f] = 1
		ok := true
		ast.Inspect(m.methods[f].Body, func(n ast.Node) bool {
			if call, exists := n.(*ast.CallExpr); exists {
				if sel, isSel := ast.Unparen(call.Fun).(*ast.SelectorExpr); isSel {
					method := p.Info.Selections[sel].Obj().(*types.Func)
					ok = ok && visit(method.Origin())
				}
			}
			return ok
		})
		state[f] = 2
		return ok
	}
	for f := range m.methods {
		if !visit(f) {
			return false
		}
	}
	return true
}

// A scalar leaf may only load or assign the sole field of its checked owner.
// Neither the owner nor its field address can escape through this body.
func closedScalarFieldLeaf(p *Package, f *ast.FuncDecl, sig *types.Signature) bool {
	if len(f.Body.List) != 1 {
		return false
	}
	owner, valueIndex := sig.Recv(), 0
	if owner == nil {
		owner, valueIndex = sig.Params().At(0), 1
	}
	field := func(x ast.Expr) bool {
		s, ok := ast.Unparen(x).(*ast.SelectorExpr)
		if !ok {
			return false
		}
		sel := p.Info.Selections[s]
		if sel == nil || sel.Kind() != types.FieldVal || len(sel.Index()) != 1 || sel.Index()[0] != 0 {
			return false
		}
		v, ok := ast.Unparen(s.X).(*ast.Ident)
		return ok && p.Info.Uses[v] == owner
	}
	if sig.Results().Len() != 0 {
		ret, ok := f.Body.List[0].(*ast.ReturnStmt)
		return ok && len(ret.Results) == 1 && field(ret.Results[0])
	}
	a, ok := f.Body.List[0].(*ast.AssignStmt)
	if !ok || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 || !field(a.Lhs[0]) {
		return false
	}
	v, ok := ast.Unparen(a.Rhs[0]).(*ast.Ident)
	return ok && p.Info.Uses[v] == sig.Params().At(valueIndex)
}
