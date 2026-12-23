package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

const ordinaryRetainedStringsRustType = "crate::go_retained_callback::Strings"

// This is the delayed func() []string value, not an eager environment
// snapshot, a command import permission, or an Any interface payload.
type ordinaryRetainedEnvOption struct {
	pkg         *Package
	option      *types.Named
	field       *types.Var
	constructor *types.Func
	parameter   *types.Var
	wrapper     *ordinaryRetainedLiteral
	calls       map[*ast.CallExpr]bool
	nilTests    map[*ast.BinaryExpr]*ast.SelectorExpr
}

func ordinaryRetainedStringHeader(t types.Type) bool {
	if t == nil {
		return false
	}
	s, _ := types.Unalias(t).(*types.Slice)
	return s != nil && s.Elem() == types.Typ[types.String]
}

func ordinaryRetainedStringsSignature(t types.Type) *types.Signature {
	if t == nil {
		return nil
	}
	s, _ := types.Unalias(t).(*types.Signature)
	if s == nil || s.Recv() != nil || s.TypeParams().Len() != 0 || s.Variadic() ||
		s.Params().Len() != 0 || s.Results().Len() != 1 || !ordinaryRetainedStringHeader(s.Results().At(0).Type()) {
		return nil
	}
	return s
}

// Prepare from exact checked objects after the source package and actual
// callback provider have been independently identified. Only this owned
// record field's typed writes/reads are selectable.
func (c *Compiler) prepareOrdinaryRetainedEnvOption(p *Package, option *types.Named, field *types.Var, constructor *types.Func) *ordinaryRetainedEnvOption {
	if p == nil || p.Type == nil || p.Info == nil || c.pkgs[p.ImportPath] != p || c.testOnly[p.ImportPath] ||
		c.rustLayout != nil || field == nil || !field.IsField() || field.Exported() || constructor == nil ||
		constructor.Pkg() != p.Type || constructor.Parent() != p.Type.Scope() {
		return nil
	}
	owner := ordinaryRetainedOptionOwner(p, option)
	if owner == nil || ordinaryRetainedStringsSignature(field.Type()) == nil {
		return nil
	}
	member := owner.Underlying().(*types.Struct)
	memberIndex := -1
	for i := 0; i < member.NumFields(); i++ {
		if member.Field(i) == field {
			memberIndex = i
		}
	}
	if memberIndex < 0 {
		return nil
	}
	fsig := constructor.Type().(*types.Signature)
	if fsig.Recv() != nil || fsig.Variadic() || fsig.TypeParams().Len() != 0 ||
		fsig.Params().Len() != 1 || fsig.Results().Len() != 1 ||
		!types.Identical(fsig.Params().At(0).Type(), field.Type()) || !types.Identical(fsig.Results().At(0).Type(), option) {
		return nil
	}
	info := p.Info
	parents := map[ast.Node]ast.Node{}
	var setter *ast.FuncDecl
	for _, f := range p.Files {
		for child, parent := range closedCallableParents(f) {
			parents[child] = parent
		}
		for _, raw := range f.Decls {
			if x, ok := raw.(*ast.FuncDecl); ok && info.Defs[x.Name] == constructor {
				setter = x
			}
		}
	}
	if setter == nil || setter.Body == nil || len(setter.Body.List) != 1 {
		return nil
	}
	ret, _ := setter.Body.List[0].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 1 {
		return nil
	}
	closure, _ := ast.Unparen(ret.Results[0]).(*ast.FuncLit)
	if closure == nil || len(closure.Body.List) != 1 ||
		!types.Identical(info.TypeOf(closure), option.Underlying()) {
		return nil
	}
	put, _ := closure.Body.List[0].(*ast.AssignStmt)
	receiver := option.Underlying().(*types.Signature).Params().At(0)
	lsig := info.TypeOf(closure).(*types.Signature)
	if put == nil || put.Tok != token.ASSIGN || len(put.Lhs) != 1 || len(put.Rhs) != 1 ||
		!types.Identical(lsig.Params().At(0).Type(), receiver.Type()) ||
		!ordinaryRetainedField(info, put.Lhs[0], lsig.Params().At(0), field) ||
		!ordinaryRetainedBinding(info, put.Rhs[0], fsig.Params().At(0)) {
		return nil
	}
	wrapped := planOrdinaryRetainedLiteral(p, setter, closure, map[*types.Var]ordinaryRetainedCaptureKind{
		fsig.Params().At(0): ordinaryRetainedCallable,
	})
	if wrapped == nil || len(wrapped.captures) != 1 || wrapped.captures[0].object != fsig.Params().At(0) {
		return nil
	}
	plan := &ordinaryRetainedEnvOption{
		pkg: p, option: option, field: field, constructor: constructor, parameter: fsig.Params().At(0), wrapper: wrapped,
		calls: map[*ast.CallExpr]bool{}, nilTests: map[*ast.BinaryExpr]*ast.SelectorExpr{},
	}
	good := true
	for _, file := range p.Files {
		ast.Inspect(file, func(n ast.Node) bool {
			if !good {
				return false
			}
			switch x := n.(type) {
			case *ast.CompositeLit:
				if !types.Identical(info.TypeOf(x), owner) {
					return true
				}
				for i, elt := range x.Elts {
					slot := i == memberIndex
					if k, ok := elt.(*ast.KeyValueExpr); ok {
						id, _ := k.Key.(*ast.Ident)
						slot, elt = info.Uses[id] == field, k.Value
					}
					if slot && !info.Types[elt].IsNil() {
						good = false // constructor cannot smuggle in an unplanned producer
						return false
					}
				}
			case *ast.SelectorExpr:
				m := info.Selections[x]
				if m == nil || m.Obj() != field {
					return true
				}
				if m.Kind() != types.FieldVal || len(m.Index()) != 1 {
					good = false
					return false
				}
				if ast.Unparen(put.Lhs[0]) == x {
					return true
				}
				switch parent := closedCallableParent(parents, x).(type) {
				case *ast.CallExpr:
					good = ast.Unparen(parent.Fun) == x && len(parent.Args) == 0 && !parent.Ellipsis.IsValid()
					if good {
						plan.calls[parent] = true
					}
				case *ast.BinaryExpr:
					other := parent.X
					if ast.Unparen(other) == x {
						other = parent.Y
					}
					good = (parent.Op == token.EQL || parent.Op == token.NEQ) && info.Types[other].IsNil()
					if good {
						plan.nilTests[parent] = x
					}
				default:
					good = false // not addressable or reusable as an unproved alternative carrier
				}
			}
			return good
		})
	}
	if !good || len(plan.calls) == 0 || len(plan.nilTests) == 0 {
		return nil
	}
	return plan
}

func (c *Compiler) commitOrdinaryRetainedEnvOption(q *ordinaryRetainedEnvOption) {
	if c.ordinaryRetainedEnvOptions == nil {
		c.ordinaryRetainedEnvOptions = make(map[*types.Package]*ordinaryRetainedEnvOption)
	}
	c.ordinaryRetainedEnvOptions[q.pkg.Type] = q
}

func (e Emitter) ownedEnvOption() *ordinaryRetainedEnvOption {
	if e.c == nil || e.p == nil || e.genericName != "" {
		return nil
	}
	q := e.c.ordinaryRetainedEnvOptions[e.p.Type]
	options := e.c.ordinaryRetainedOptions[e.p.Type]
	if q == nil || options == nil || !types.Identical(q.option, options.option) {
		return nil
	}
	return q
}

func (e Emitter) ownedEnvCallbackType(t types.Type) bool {
	q := e.ownedEnvOption()
	// Exact formal and record-slot type objects. An identically shaped
	// unproved callable elsewhere does not get the reserved role.
	return q != nil && (t == q.field.Type() || t == q.parameter.Type())
}

func (e Emitter) emitOwnedEnvNilTest(n *ast.BinaryExpr) string {
	q := e.ownedEnvOption()
	if q == nil || q.nilTests[n] == nil {
		return ""
	}
	method := "is_none"
	if n.Op == token.NEQ {
		method = "is_some"
	}
	return "(" + e.eval(q.nilTests[n], nil) + ")." + method + "()"
}

func (e Emitter) emitOwnedEnvInvocation(n *ast.CallExpr) string {
	q := e.ownedEnvOption()
	if q == nil || !q.calls[n] {
		return ""
	}
	return "{ let _g_env_loader = " + e.eval(n.Fun, nil) +
		"; _g_env_loader.as_ref().expect(\"call of nil Go function\")() }"
}
