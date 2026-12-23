package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type provedInputSeed uint8

const (
	inputInheritedLease provedInputSeed = 1 << iota
	inputClosedMemoryReader
)

// This is an identity ledger, not an Open/Close or Cursor installation.
// In particular memory Readers must remain ordinary non-Files and the
// inherited File must remain the same open file description.
type nativeInputOriginLedger struct {
	holder  *types.Named
	file    *types.Var
	stdin   *types.Var
	factory *types.Func
	readerFactory *types.Var
	alt     map[*ast.AssignStmt]bool
	reset   map[*ast.AssignStmt]bool
	seed    map[*ast.CallExpr]provedInputSeed
}

func nativeInputOriginField(info *types.Info, x ast.Expr) (*ast.SelectorExpr, *types.Var) {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil {
		return nil, nil
	}
	f := info.Selections[s]
	if f == nil || f.Kind() != types.FieldVal || len(f.Index()) != 1 {
		return nil, nil
	}
	v, _ := f.Obj().(*types.Var)
	return s, v
}

func proveNativeInputFileOrigins(p *Package, binding *nativeInputFileBinding, known map[*ast.SelectorExpr]provedInputSeed) *nativeInputOriginLedger {
	if p == nil || p.Info == nil || p.Type == nil || binding == nil || binding.open == nil || len(binding.closes) == 0 {
		return nil
	}
	o := binding.open
	if o.owner == nil || o.field == nil || o.store == nil {
		return nil
	}
	ptr, _ := types.Unalias(o.owner.Type()).(*types.Pointer)
	if ptr == nil {
		return nil
	}
	holder, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if holder == nil || holder.Obj().Pkg() != p.Type || holder.Obj().Parent() != p.Type.Scope() ||
		holder.Obj().Exported() || holder.TypeParams().Len() != 0 {
		return nil
	}
	info := p.Info
	out := &nativeInputOriginLedger{
		holder: holder, file: o.field,
		alt: make(map[*ast.AssignStmt]bool), reset: make(map[*ast.AssignStmt]bool),
		seed: make(map[*ast.CallExpr]provedInputSeed),
	}
	closeWhere := make(map[*ast.IfStmt]bool)
	for n, c := range binding.closes {
		if c == nil || c.file != out.file || c.stdin == nil || out.stdin != nil && out.stdin != c.stdin {
			return nil
		}
		out.stdin, closeWhere[n] = c.stdin, true
	}
	if out.stdin == nil || out.stdin == out.file || out.stdin.Exported() || out.file.Exported() ||
		!types.Identical(out.stdin.Type(), out.file.Type()) ||
		nativeInputCanonical(out.stdin.Type(), "io", "Reader") == nil {
		return nil
	}
	nilObject := types.Universe.Lookup("nil")
	paramAt := -1
	owners := make(map[*types.Var]bool)
	ownerMethods := make(map[*types.Func]bool)
	for _, file := range p.Files {
		for _, decl := range file.Decls {
			f, _ := decl.(*ast.FuncDecl)
			if f == nil {
				continue
			}
			fn, _ := info.Defs[f.Name].(*types.Func)
			if fn == nil {
				return nil
			}
			sig, _ := fn.Type().(*types.Signature)
			if sig != nil && sig.Recv() != nil && encoderOwnedPtr(sig.Recv().Type(), holder) {
				owners[sig.Recv()], ownerMethods[fn] = true, true
			}
		}
	}
	factoryCount := 0
	for _, file := range p.Files {
		parents := parentNodes(file)
		for q := range ast.Preorder(file) {
			lit, _ := q.(*ast.CompositeLit)
			if lit == nil {
				continue
			}
			t := info.TypeOf(lit)
			if t == nil || !types.Identical(t, holder) {
				continue
			}
			factoryCount++
			host := fixtureOuter(lit, parents)
			addr, _ := parents[host].(*ast.UnaryExpr)
			if addr == nil || addr.Op != token.AND || addr.X != host {
				return nil
			}
			value := fixtureOuter(addr, parents)
			ret, _ := parents[value].(*ast.ReturnStmt)
			if ret == nil || len(ret.Results) != 1 || ret.Results[0] != value {
				return nil
			}
			blk, _ := parents[ret].(*ast.BlockStmt)
			f, _ := parents[blk].(*ast.FuncDecl)
			if f == nil || f.Body != blk || f.Recv != nil || len(blk.List) != 1 {
				return nil
			}
			fn, _ := info.Defs[f.Name].(*types.Func)
			if fn == nil || fn.Exported() || fn.Pkg() != p.Type || out.factory != nil && out.factory != fn {
				return nil
			}
			sig, _ := fn.Type().(*types.Signature)
			if sig == nil || sig.TypeParams().Len() != 0 || sig.Variadic() || sig.Results().Len() != 1 {
				return nil
			}
			which := -1
			var readerFactory *types.Var
			for _, element := range lit.Elts {
				kv, _ := element.(*ast.KeyValueExpr)
				if kv == nil {
					return nil
				}
				key := nativeInputIdent(kv.Key)
				if key == nil || info.Uses[key] == out.file {
					return nil
				}
				if info.Uses[key] != out.stdin {
					field, _ := info.Uses[key].(*types.Var)
					value := nativeInputUse(p, kv.Value)
					if field == nil || value == nil {
						continue
					}
					fs, _ := field.Type().Underlying().(*types.Signature)
					if fs == nil {
						continue
					}
					if readerFactory != nil || fs.Variadic() || fs.Params().Len() != 2 ||
						!types.Identical(fs.Params().At(0).Type(), out.stdin.Type()) ||
						!types.Identical(fs.Params().At(1).Type(), types.Typ[types.String]) ||
						fs.Results().Len() != 1 || !types.Identical(fs.Results().At(0).Type(), sig.Results().At(0).Type()) ||
						!types.Identical(field.Type(), value.Type()) {
						return nil
					}
					arg := false
					for i := 0; i < sig.Params().Len(); i++ {
						arg = arg || sig.Params().At(i) == value
					}
					if !arg {
						return nil
					}
					readerFactory = field
					continue
				}
				v := nativeInputUse(p, kv.Value)
				if v == nil || !types.Identical(v.Type(), out.stdin.Type()) || which >= 0 {
					return nil
				}
				for i := 0; i < sig.Params().Len(); i++ {
					if sig.Params().At(i) == v {
						which = i
					}
				}
			}
			if which < 0 || readerFactory == nil {
				return nil
			}
			out.factory, paramAt, out.readerFactory = fn, which, readerFactory
		}
	}
	if factoryCount != 1 {
		return nil
	}
	factoryType, _ := out.factory.Type().(*types.Signature)
	iface, _ := factoryType.Results().At(0).Type().Underlying().(*types.Interface)
	if iface == nil || iface.NumMethods() != 3 || !types.Implements(ptr, iface) {
		return nil
	}
	operation := map[string]bool{"Next": true, "Name": true, "Close": true}
	for i := 0; i < iface.NumMethods(); i++ {
		f := iface.Method(i)
		if !operation[f.Name()] {
			return nil
		}
	}
	for m := range ownerMethods {
		if m.Exported() && !operation[m.Name()] {
			return nil
		}
	}
	openSeen := false
	for _, file := range p.Files {
		parents := parentNodes(file)
		inClose := func(n ast.Node) bool {
			for cur := parents[n]; cur != nil; cur = parents[cur] {
				if x, _ := cur.(*ast.IfStmt); closeWhere[x] {
					return true
				}
			}
			return false
		}
		for q := range ast.Preorder(file) {
			switch n := q.(type) {
			case *ast.Ident:
				obj := info.Uses[n]
				if obj == holder.Obj() && !encoderOwnerTypeUse(n, parents, holder, info) {
					return nil
				}
				if v, _ := obj.(*types.Var); v != nil && encoderOwnedPtr(v.Type(), holder) {
					host := fixtureOuter(n, parents)
					selector, _ := parents[host].(*ast.SelectorExpr)
					if !owners[v] || selector == nil || selector.X != host {
						return nil
					}
				}
				if obj != out.factory {
					continue
				}
				host := fixtureOuter(n, parents)
				call, _ := parents[host].(*ast.CallExpr)
				if call == nil || call.Fun != host || call.Ellipsis.IsValid() || len(call.Args) <= paramAt {
					return nil
				}
				in := ast.Unparen(call.Args[paramAt])
				if id, exact := in.(*ast.Ident); exact && info.Uses[id] == nilObject {
					out.seed[call] = 0
					continue
				}
				s, _ := in.(*ast.SelectorExpr)
				role := known[s]
				if s == nil || role == 0 || role & ^(inputInheritedLease | inputClosedMemoryReader) != 0 {
					return nil
				}
				out.seed[call] = role
			case *ast.SelectorExpr:
				_, slot := nativeInputOriginField(info, n)
				if slot == out.readerFactory {
					host := fixtureOuter(n, parents)
					call, _ := parents[host].(*ast.CallExpr)
					if call == nil || call.Fun != host || call.Ellipsis.IsValid() || len(call.Args) != 2 {
						return nil
					}
					s, provided := nativeInputOriginField(info, call.Args[0])
					if provided != out.file || nativeInputUse(p, s.X) != nativeInputUse(p, n.X) {
						return nil
					}
					continue
				}
				if slot != out.file && slot != out.stdin {
					continue
				}
				id := nativeInputIdent(n.X)
				v, _ := info.Uses[id].(*types.Var)
				if id == nil || !owners[v] {
					return nil
				}
				host := fixtureOuter(n, parents)
				switch use := parents[host].(type) {
				case *ast.AssignStmt:
					if use == o.store && slot == out.file && len(use.Lhs) == 1 && use.Lhs[0] == host {
						openSeen = true
						continue
					}
					if use.Tok != token.ASSIGN {
						return nil
					}
					if slot == out.file && len(use.Lhs) == 1 && len(use.Rhs) == 1 &&
						use.Lhs[0] == host && info.Uses[nativeInputIdent(use.Rhs[0])] == nilObject {
						out.reset[use] = true
						continue
					}
					if len(use.Lhs) != 2 || len(use.Rhs) != 2 {
						return nil
					}
					left, leftField := nativeInputOriginField(info, use.Lhs[0])
					right, rightField := nativeInputOriginField(info, use.Rhs[0])
					if leftField != out.file || rightField != out.stdin ||
						nativeInputUse(p, left.X) != v || nativeInputUse(p, right.X) != v {
						return nil
					}
					out.alt[use] = true
				case *ast.BinaryExpr:
					if use.Op != token.EQL && use.Op != token.NEQ {
						return nil
					}
					other := use.X
					if host == other {
						other = use.Y
					}
					if info.Uses[nativeInputIdent(other)] == nilObject || inClose(n) {
						continue
					}
					return nil
				case *ast.TypeAssertExpr:
					if !inClose(n) || slot != out.file || use.X != host {
						return nil
					}
				case *ast.CallExpr:
					// This is an ordinary Reader view for the closed
					// iterator factory, not a new concrete File view.
					s, _ := ast.Unparen(use.Fun).(*ast.SelectorExpr)
					if slot != out.file || s == nil || use.Ellipsis.IsValid() ||
						len(use.Args) != 2 || use.Args[0] != host || nativeInputUse(p, s.X) != v {
						return nil
					}
					u := info.Selections[s]
					if u == nil || u.Kind() != types.FieldVal || len(u.Index()) != 1 || u.Obj() != out.readerFactory {
						return nil
					}
					fn, _ := u.Obj().Type().Underlying().(*types.Signature)
					if fn == nil || fn.Variadic() || fn.Params().Len() != 2 ||
						!types.Identical(fn.Params().At(0).Type(), slot.Type()) {
						return nil
					}
				default:
					return nil
				}
			}
		}
	}
	if !openSeen || len(out.seed) == 0 || len(out.alt) != 1 || len(out.reset) == 0 {
		return nil
	}
	return out
}
