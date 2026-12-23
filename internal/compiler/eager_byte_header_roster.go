package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// This is a source custody receipt, not a general mutable package slice
// admission. The eventual startup and ordinary emitter must consume the
// exact live slots, initializer rows, range pointers and call-site reads.
type eagerByteHeaderInit struct {
	slot   *types.Var
	source *ast.CallExpr
	ctor   *types.Func // nil means the actual typed nil conversion
}

type eagerByteHeaderRead struct {
	call  *ast.CallExpr
	arg   int
	fn    *types.Func
	slot  *types.Var
}

type eagerByteHeaderRoster struct {
	p      *Package
	file   *ast.File
	setter *types.Func
	slots  map[*types.Var]*eagerByteHeaderInit
	reads  map[*ast.Ident]eagerByteHeaderRead
	order  []*types.Var
	ranges *ast.RangeStmt
	target *types.Var
	writes map[*ast.AssignStmt]*ast.StarExpr
}

func eagerByteHeaderSlice(t types.Type) bool {
	return t != nil && types.Identical(t, types.NewSlice(types.Typ[types.Uint8]))
}

func eagerByteHeaderNil(p *Package, x ast.Expr) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id != nil && p.Info.ObjectOf(id) == types.Universe.Lookup("nil")
}

func eagerByteHeaderCall(p *Package, call *ast.CallExpr) *types.Func {
	if call == nil || call.Ellipsis.IsValid() {
		return nil
	}
	var obj types.Object
	switch x := ast.Unparen(call.Fun).(type) {
	case *ast.Ident:
		obj = p.Info.ObjectOf(x)
	case *ast.SelectorExpr:
		if sel := p.Info.Selections[x]; sel != nil && sel.Kind() == types.MethodVal && len(sel.Index()) == 1 {
			obj = sel.Obj()
		}
	}
	fn, _ := obj.(*types.Func)
	if fn == nil || fn.Pkg() != p.Type {
		return nil
	}
	return fn
}

// The first constructor shape is a fresh byte conversion of a checked
// string concatenation. Only immutable string constants and one read of
// the constructor's own formal occur; the ordinary byte conversion and
// heap profile retain the actual fresh Go backing.
func eagerByteHeaderConstructor(p *Package, fn *types.Func) bool {
	if fn == nil || fn.Pkg() != p.Type {
		return false
	}
	sig, _ := fn.Type().(*types.Signature)
	if sig == nil || sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 0 ||
		sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.String]) ||
		!eagerByteHeaderSlice(sig.Results().At(0).Type()) {
		return false
	}
	var d *ast.FuncDecl
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			if f, ok := raw.(*ast.FuncDecl); ok && p.Info.Defs[f.Name] == fn {
				d = f
			}
		}
	}
	if d == nil || d.Body == nil || len(d.Body.List) != 1 {
		return false
	}
	r, _ := d.Body.List[0].(*ast.ReturnStmt)
	if r == nil || len(r.Results) != 1 {
		return false
	}
	cast, _ := ast.Unparen(r.Results[0]).(*ast.CallExpr)
	if cast == nil || cast.Ellipsis.IsValid() || len(cast.Args) != 1 ||
		!p.Info.Types[cast.Fun].IsType() || !eagerByteHeaderSlice(p.Info.TypeOf(cast.Fun)) {
		return false
	}
	formals, literalBytes, budget := 0, 0, 32
	var walk func(ast.Expr) bool
	walk = func(x ast.Expr) bool {
		budget--
		typ := p.Info.TypeOf(x)
		if budget < 0 || typ == nil || !types.Identical(types.Default(typ), types.Typ[types.String]) {
			return false
		}
		if value := p.Info.Types[x].Value; value != nil {
			if value.Kind() != constant.String {
				return false
			}
			literalBytes += len(constant.StringVal(value))
			return true
		}
		switch n := ast.Unparen(x).(type) {
		case *ast.Ident:
			if p.Info.ObjectOf(n) == sig.Params().At(0) {
				formals++
				return true
			}
		case *ast.BinaryExpr:
			return n.Op == token.ADD && walk(n.X) && walk(n.Y)
		}
		return false
	}
	return walk(cast.Args[0]) && formals == 1 && literalBytes > 0
}

func planEagerByteHeaderInit(p *Package, spec *ast.ValueSpec) *eagerByteHeaderInit {
	if p == nil || p.Type == nil || p.Info == nil || spec == nil ||
		len(spec.Names) != 1 || len(spec.Values) != 1 {
		return nil
	}
	slot, _ := p.Info.Defs[spec.Names[0]].(*types.Var)
	call, _ := ast.Unparen(spec.Values[0]).(*ast.CallExpr)
	if slot == nil || slot.Exported() || slot.Name() == "_" || slot.Pkg() != p.Type ||
		slot.Parent() != p.Type.Scope() || !eagerByteHeaderSlice(slot.Type()) ||
		call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 ||
		!eagerByteHeaderSlice(p.Info.TypeOf(call)) {
		return nil
	}
	if p.Info.Types[call.Fun].IsType() {
		if eagerByteHeaderSlice(p.Info.TypeOf(call.Fun)) && eagerByteHeaderNil(p, call.Args[0]) {
			return &eagerByteHeaderInit{slot: slot, source: call}
		}
		return nil
	}
	fn := eagerByteHeaderCall(p, call)
	value := p.Info.Types[call.Args[0]].Value
	if value == nil || value.Kind() != constant.String || !eagerByteHeaderConstructor(p, fn) {
		return nil
	}
	return &eagerByteHeaderInit{slot: slot, source: call, ctor: fn}
}

// The local finite slice of pointer-to-header values may not escape. Each
// selected Go address is one distinct package slot, in literal source
// order. The only use of the range pointer is a direct whole-header store
// of typed nil or the same pure fresh constructor, not an element copy.
func planEagerByteHeaderRoster(p *Package, file *ast.File, setter *types.Func) *eagerByteHeaderRoster {
	if p == nil || p.Type == nil || p.Info == nil || file == nil || setter == nil ||
		setter.Pkg() != p.Type {
		return nil
	}
	q := &eagerByteHeaderRoster{p: p, file: file, setter: setter,
		slots: map[*types.Var]*eagerByteHeaderInit{}, reads: map[*ast.Ident]eagerByteHeaderRead{},
		writes: map[*ast.AssignStmt]*ast.StarExpr{}}
	var d *ast.FuncDecl
	ctors := map[*types.Func]bool{}
	var orderedCtor *types.Func
	for _, raw := range file.Decls {
		switch x := raw.(type) {
		case *ast.GenDecl:
			if x.Tok != token.VAR {
				continue
			}
			for _, raw := range x.Specs {
				s := raw.(*ast.ValueSpec)
				if init := planEagerByteHeaderInit(p, s); init != nil {
					q.slots[init.slot] = init
					if init.ctor != nil {
						ctors[init.ctor] = true
					}
				}
			}
		case *ast.FuncDecl:
			if p.Info.Defs[x.Name] == setter {
				d = x
			}
		}
	}
	if d == nil || d.Body == nil || len(q.slots) == 0 || len(q.slots) > 128 || len(ctors) != 1 {
		return nil
	}
	for fn := range ctors {
		orderedCtor = fn
	}
	if orderedCtor == nil {
		return nil
	}
	for _, stmt := range d.Body.List {
		r, _ := stmt.(*ast.RangeStmt)
		if r == nil || r.Body == nil || r.Tok != token.DEFINE || r.Key == nil || r.Value == nil {
			continue
		}
		key, _ := r.Key.(*ast.Ident)
		value, _ := r.Value.(*ast.Ident)
		list, _ := ast.Unparen(r.X).(*ast.CompositeLit)
		if key == nil || key.Name != "_" || value == nil || value.Name == "_" || list == nil {
			continue
		}
		t, _ := p.Info.TypeOf(list).(*types.Slice)
		if t == nil || !types.Identical(t.Elem(), types.NewPointer(types.NewSlice(types.Typ[types.Uint8]))) {
			continue
		}
		if q.ranges != nil || len(list.Elts) == 0 {
			return nil
		}
		q.ranges = r
		q.target, _ = p.Info.Defs[value].(*types.Var)
	}
	if q.ranges == nil || q.target == nil || !types.Identical(q.target.Type(), types.NewPointer(types.NewSlice(types.Typ[types.Uint8]))) {
		return nil
	}
	usedSlots, addressed, targetUses := map[*ast.Ident]bool{}, map[*types.Var]bool{}, map[*ast.Ident]bool{}
	list := ast.Unparen(q.ranges.X).(*ast.CompositeLit)
	for _, elem := range list.Elts {
		addr, _ := ast.Unparen(elem).(*ast.UnaryExpr)
		if addr == nil || addr.Op != token.AND {
			return nil
		}
		id, _ := ast.Unparen(addr.X).(*ast.Ident)
		if id == nil {
			return nil
		}
		slot, _ := p.Info.ObjectOf(id).(*types.Var)
		if q.slots[slot] == nil || addressed[slot] {
			return nil
		}
		usedSlots[id], addressed[slot] = true, true
		q.order = append(q.order, slot)
	}
	ast.Inspect(q.ranges.Body, func(n ast.Node) bool {
		if _, nested := n.(*ast.FuncLit); nested {
			return false
		}
		a, _ := n.(*ast.AssignStmt)
		if a == nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return true
		}
		star, _ := ast.Unparen(a.Lhs[0]).(*ast.StarExpr)
		if star == nil {
			return true
		}
		id, _ := ast.Unparen(star.X).(*ast.Ident)
		if id == nil || p.Info.ObjectOf(id) != q.target {
			return true
		}
		rhs, _ := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
		if eagerByteHeaderNil(p, a.Rhs[0]) || rhs != nil && eagerByteHeaderCall(p, rhs) == orderedCtor {
			targetUses[id] = true
			q.writes[a] = star
		}
		return true
	})
	if len(q.writes) == 0 {
		return nil
	}
	// A value read is allowed only as an exact typed direct local call
	// argument. The eventual body owner/Writer must qualify each site;
	// this does not authorize any of those callees or byte mutations.
	for _, file := range p.Files {
		for n := range ast.Preorder(file) {
			call, _ := n.(*ast.CallExpr)
			if call == nil {
				continue
			}
			fn := eagerByteHeaderCall(p, call)
			sig, _ := p.Info.TypeOf(call.Fun).(*types.Signature)
			if fn == nil || sig == nil || sig.Variadic() || len(call.Args) != sig.Params().Len() {
				continue
			}
			for i, arg := range call.Args {
				id, _ := ast.Unparen(arg).(*ast.Ident)
				if id == nil {
					continue
				}
				slot, _ := p.Info.ObjectOf(id).(*types.Var)
				if q.slots[slot] != nil && eagerByteHeaderSlice(sig.Params().At(i).Type()) {
					usedSlots[id] = true
					q.reads[id] = eagerByteHeaderRead{call: call, arg: i, fn: fn, slot: slot}
				}
			}
		}
	}
	for id, obj := range p.Info.Uses {
		if obj == q.target && !targetUses[id] {
			return nil
		}
		if slot, ok := obj.(*types.Var); ok && q.slots[slot] != nil && !usedSlots[id] {
			return nil
		}
	}
	rows, err := checkedPackageInitialization(p.Type, p.Info)
	if err != nil {
		return nil
	}
	stores := map[*types.Var]bool{}
	for _, row := range rows {
		if len(row.destinations) == 1 {
			if init := q.slots[row.destinations[0]]; init != nil {
				if ast.Unparen(row.expression) != init.source || stores[init.slot] {
					return nil
				}
				stores[init.slot] = true
			}
		}
	}
	if len(stores) != len(q.slots) {
		return nil
	}
	return q
}
