package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A preview for a small positive (or empty) array allocation. Both its
// layout and every use need proof before installation. In particular the
// private carrier does not implement the general Go makeslice fault ABI.
type preparedSharedValueConstructor struct {
	fn             *types.Func
	row            *concreteSharedScalarSliceValue
	symbol, source string
	usesHelper     bool
}

func sharedValueSliceConstructorCall(n ast.Expr) *ast.CallExpr {
	x, _ := ast.Unparen(n).(*ast.CallExpr)
	return x
}

func sharedValueConstructorSite(b *sharedValueLeaf, candidate *ast.CallExpr, width, height *types.Var) bool {
	if candidate == nil || !b.builtin(candidate, "make", 2) ||
		b.kind(b.e.p.Info.TypeOf(candidate.Args[0])) != sharedValueSlice {
		return false
	}
	product, ok := ast.Unparen(candidate.Args[1]).(*ast.BinaryExpr)
	return ok && product.Op == token.MUL && b.local(product.X) == width && b.local(product.Y) == height &&
		b.kind(b.e.p.Info.TypeOf(product)) == sharedValueInt
}

func (e Emitter) prepareSharedValueSliceConstructors(row *concreteSharedScalarSliceValue, symbol string) map[*types.Func]preparedSharedValueConstructor {
	out := map[*types.Func]preparedSharedValueConstructor{}
	if e.c == nil || e.p == nil || e.p.Info == nil || row == nil || symbol == "" {
		return out
	}
	helpers := e.prepareSharedValueSliceHelpers(row, symbol)
	for _, file := range e.p.Files {
		for _, raw := range file.Decls {
			d, ok := raw.(*ast.FuncDecl)
			if !ok || d.Recv != nil || !d.Name.IsExported() || d.Body == nil || len(d.Body.List) == 0 {
				continue
			}
			f, ok := e.p.Info.Defs[d.Name].(*types.Func)
			if !ok || f.Pkg() != e.p.Type {
				continue
			}
			sig := f.Type().(*types.Signature)
			if sig.Recv() != nil || sig.Variadic() || sig.TypeParams().Len() != 1 ||
				sig.Params().Len() < 2 || sig.Params().Len() > 3 || sig.Results().Len() != 1 ||
				sig.Results().At(0).Name() != "" {
				continue
			}
			formal := sig.TypeParams().At(0)
			if !unconstrainedParam(formal) {
				continue
			}
			b := &sharedValueLeaf{e: e, row: row, formal: formal, symbol: symbol, result: sharedValueOwner,
				helpers: helpers, locals: map[*types.Var]sharedValueKind{}}
			if b.kind(sig.Results().At(0).Type()) != sharedValueOwner {
				continue
			}
			args := make([]string, 0, sig.Params().Len())
			good := true
			for i := range sig.Params().Len() {
				v := sig.Params().At(i)
				k := b.kind(v.Type())
				if v.Name() == "" || v.Name() == "_" || (i < 2 && k != sharedValueInt) || (i == 2 && k != sharedValueItem) {
					good = false
					break
				}
				b.locals[v] = k
				args = append(args, name(v.Name())+": "+b.rust(k))
			}
			if !good {
				continue
			}
			last, _ := d.Body.List[len(d.Body.List)-1].(*ast.ReturnStmt)
			if last == nil || len(last.Results) != 1 {
				continue
			}
			lit, _ := ast.Unparen(last.Results[0]).(*ast.CompositeLit)
			if lit == nil {
				continue
			}
			w, h := sig.Params().At(0), sig.Params().At(1)
			var fieldSlice ast.Expr
			for _, n := range lit.Elts {
				kv, ok := n.(*ast.KeyValueExpr)
				if ok {
					id, _ := kv.Key.(*ast.Ident)
					v, _ := e.p.Info.Uses[id].(*types.Var)
					if v != nil && v.Origin() == row.record.Field(row.sliceSlot).Origin() {
						fieldSlice = kv.Value
					}
				}
			}
			if fieldSlice == nil {
				continue
			}
			filled := sig.Params().Len() == 3
			var size *ast.CallExpr
			switch {
			case !filled && len(d.Body.List) == 1:
				size = sharedValueSliceConstructorCall(fieldSlice)
			case filled && len(d.Body.List) == 3:
				a, _ := d.Body.List[0].(*ast.AssignStmt)
				call, _ := d.Body.List[1].(*ast.ExprStmt)
				if a == nil || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 || call == nil {
					continue
				}
				id, _ := a.Lhs[0].(*ast.Ident)
				dst, _ := e.p.Info.Defs[id].(*types.Var)
				if dst == nil || b.local(fieldSlice) != dst {
					continue
				}
				invoke := sharedValueSliceConstructorCall(call.X)
				if invoke == nil || len(invoke.Args) != 2 || b.local(invoke.Args[0]) != dst ||
					b.local(invoke.Args[1]) != sig.Params().At(2) {
					continue
				}
				size = sharedValueSliceConstructorCall(a.Rhs[0])
			}
			if !sharedValueConstructorSite(b, size, w, h) {
				continue
			}
			b.smallMake = size
			rust, ok := b.block(d.Body)
			if !ok || !e.preparedSharedSliceOrder(d.Body) {
				continue
			}
			target := "__rg_shared_constructor_" + name(f.Name()) + "_" + symbol
			body := fmt.Sprintf("#[allow(non_snake_case)]\npub(crate) fn %s(%s) -> %s {\n%s}\n",
				target, strings.Join(args, ", "), symbol, rust)
			out[f.Origin()] = preparedSharedValueConstructor{fn: f.Origin(), row: row, symbol: target, source: body, usesHelper: filled}
		}
	}
	return out
}

// The caller census may only mark concrete small constant sizes with the
// first constructor representation. Other value flows, taking the function
// value or arbitrary dynamic size checks remain outside this first scope.
func (q preparedSharedValueConstructor) boundedUse(p *Package, call *ast.CallExpr) bool {
	if q.fn == nil || q.row == nil || p == nil || p.Info == nil || call == nil || call.Ellipsis.IsValid() ||
		len(call.Args) != q.fn.Type().(*types.Signature).Params().Len() {
		return false
	}
	fun := ast.Unparen(call.Fun)
	if x, ok := fun.(*ast.IndexExpr); ok {
		fun = ast.Unparen(x.X)
	}
	var id *ast.Ident
	switch f := fun.(type) {
	case *ast.Ident:
		id = f
	case *ast.SelectorExpr:
		owner, _ := ast.Unparen(f.X).(*ast.Ident)
		pkg, _ := p.Info.Uses[owner].(*types.PkgName)
		if pkg == nil || pkg.Imported() != q.fn.Pkg() {
			return false
		}
		id = f.Sel
	}
	f, _ := p.Info.Uses[id].(*types.Func)
	i, seen := p.Info.Instances[id]
	if f == nil || f.Origin() != q.fn || !seen || i.TypeArgs.Len() != 1 ||
		!types.Identical(i.TypeArgs.At(0), q.row.element) ||
		!types.Identical(p.Info.TypeOf(call), q.row.named) {
		return false
	}
	return sharedValueSmallDimensions(p.Info, call.Args[0], call.Args[1])
}

func sharedValueSmallDimensions(info *types.Info, width, height ast.Expr) bool {
	read := func(x ast.Expr) (int64, bool) {
		v := info.Types[ast.Unparen(x)].Value
		if v == nil || v.Kind() != constant.Int {
			return 0, false
		}
		return constant.Int64Val(v)
	}
	const smallMax = 1 << 20 // bound this opt-in slice allocation, not Go's max slice length
	w, wok := read(width)
	h, hok := read(height)
	return wok && hok && 0 <= w && w <= smallMax && 0 <= h && h <= smallMax && (h == 0 || w <= smallMax/h)
}
