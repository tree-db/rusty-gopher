package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
)

// The two original positional slice headers do not start as allocated empty
// arrays. The actual parser may leave both nil, write live strings, or pad
// a second positional option with nil interface values. No result or decoder
// authority is inferred from the header placeholders.
type nativeCLIPositionalFlagSources struct {
	pkg *Package
	run, parse, format *types.Func
	options *types.Var
	address *ast.UnaryExpr
	call *ast.CallExpr
	argsField, jsonField *types.Var
	argsRead, jsonRead *ast.SelectorExpr
	stores *nativeCLIPositionalFlagStores
}

type nativeCLIPositionalFlagStores struct {
	parse *types.Func
	positional, active *types.Var
	switchSlot *ast.AssignStmt
	raw [2]*ast.CallExpr
	pad, regular *ast.CallExpr
}

func prepareNativeCLIPositionalFlagSources(p *Package, run, parser, formatter *ast.FuncDecl) *nativeCLIPositionalFlagSources {
	if p == nil || p.Info == nil || p.Type == nil || run == nil || run.Body == nil ||
		parser == nil || parser.Body == nil || formatter == nil || formatter.Body == nil ||
		len(run.Body.List) < 3 {
		return nil
	}
	info := p.Info
	r, _ := info.Defs[run.Name].(*types.Func)
	parse, _ := info.Defs[parser.Name].(*types.Func)
	format, _ := info.Defs[formatter.Name].(*types.Func)
	if r == nil || parse == nil || format == nil || r.Pkg() != p.Type || parse.Pkg() != p.Type ||
		format.Pkg() != p.Type || r == parse || r == format || parse == format {
		return nil
	}
	rs, _ := r.Type().(*types.Signature)
	if rs == nil || rs.Recv() == nil || rs.Variadic() || rs.Params().Len() != 1 || rs.Results().Len() != 1 ||
		!types.Identical(rs.Params().At(0).Type(), types.NewSlice(types.Typ[types.String])) ||
		!types.Identical(rs.Results().At(0).Type(), types.Universe.Lookup("error").Type()) {
		return nil
	}
	q := &nativeCLIPositionalFlagSources{pkg: p, run: r, parse: parse, format: format}
	q.options = nativeCLIPositionalZeroVar(info, run.Body.List[0])
	if q.options == nil {
		return nil
	}
	q.argsField, q.jsonField = nativeCLIPositionalFieldTags(q.options.Type())
	assign, _ := run.Body.List[1].(*ast.AssignStmt)
	if q.argsField == nil || q.jsonField == nil || assign == nil || assign.Tok != token.ASSIGN ||
		len(assign.Lhs) != 2 || len(assign.Rhs) != 1 ||
		ordinaryIteratorVariable(info, assign.Lhs[0]) != rs.Params().At(0) ||
		ordinaryIteratorVariable(info, assign.Lhs[1]) != rs.Results().At(0) {
		return nil
	}
	q.call, _ = ast.Unparen(assign.Rhs[0]).(*ast.CallExpr)
	if q.call == nil || q.call.Ellipsis.IsValid() || len(q.call.Args) != 2 ||
		nativeCLIPositionalIdentFunc(info, q.call.Fun) != parse ||
		ordinaryIteratorVariable(info, q.call.Args[0]) != rs.Params().At(0) {
		return nil
	}
	q.address, _ = ast.Unparen(q.call.Args[1]).(*ast.UnaryExpr)
	if q.address == nil || q.address.Op != token.AND || ordinaryIteratorVariable(info, q.address.X) != q.options ||
		!nativeCLIPositionalEarlyError(p, run.Body.List[2], rs.Results().At(0)) {
		return nil
	}
	q.stores = inspectNativeCLIPositionalFlagStores(p, parser, parse)
	if q.stores == nil {
		return nil
	}
	par := closedCallableParents(run)
	parsed, display := 0, 0
	for n := range ast.Preorder(run.Body) {
		id, _ := n.(*ast.Ident)
		if id == nil || info.Uses[id] != q.options {
			continue
		}
		access := closedCallableParent(par, id)
		switch v := access.(type) {
		case *ast.UnaryExpr:
			call, _ := closedCallableParent(par, v).(*ast.CallExpr)
			if v.Op != token.AND || ast.Unparen(v.X) != id || call == nil {
				return nil
			}
			if v == q.address && call == q.call {
				parsed++
			} else if len(call.Args) == 1 && ast.Unparen(call.Args[0]) == v &&
				!call.Ellipsis.IsValid() && nativeCLIPositionalIdentFunc(info, call.Fun) == format &&
				nativeCLIPositionalTerminatingDisplay(par, run.Body, call) {
				// The same original help-only branch terminates before any
				// positional header use. Its body has no normal-flow authority.
				display++
			} else {
				return nil
			}
		case *ast.SelectorExpr:
			s := info.Selections[v]
			if ast.Unparen(v.X) != id || s == nil || s.Kind() != types.FieldVal || len(s.Index()) != 1 {
				return nil
			}
			switch s.Obj() {
			case q.argsField:
				a, _ := closedCallableParent(par, v).(*ast.AssignStmt)
				if q.argsRead != nil || a == nil || a.Tok != token.DEFINE ||
					len(a.Lhs) != 1 || len(a.Rhs) != 1 || ast.Unparen(a.Rhs[0]) != v {
					return nil
				}
				q.argsRead = v
			case q.jsonField:
				rng, _ := closedCallableParent(par, v).(*ast.RangeStmt)
				if q.jsonRead != nil || rng == nil || rng.Tok != token.DEFINE ||
					ast.Unparen(rng.X) != v || rng.Key == nil || rng.Value == nil {
					return nil
				}
				q.jsonRead = v
			}
		default:
			return nil // the whole options object did not stay private
		}
	}
	if parsed != 1 || display != 1 || q.argsRead == nil || q.jsonRead == nil ||
		q.argsRead.Pos() <= q.call.End() || q.jsonRead.Pos() <= q.argsRead.End() {
		return nil
	}
	return q
}

func nativeCLIPositionalZeroVar(info *types.Info, s ast.Stmt) *types.Var {
	d, _ := s.(*ast.DeclStmt)
	if d == nil {
		return nil
	}
	g, _ := d.Decl.(*ast.GenDecl)
	if g == nil || g.Tok != token.VAR || len(g.Specs) != 1 {
		return nil
	}
	v, _ := g.Specs[0].(*ast.ValueSpec)
	if v == nil || v.Type == nil || len(v.Names) != 1 || len(v.Values) != 0 {
		return nil
	}
	out, _ := info.Defs[v.Names[0]].(*types.Var)
	return out
}

func nativeCLIPositionalFieldTags(t types.Type) (args, jsonArgs *types.Var) {
	n, _ := types.Unalias(t).(*types.Named)
	if n == nil {
		return nil, nil
	}
	s, _ := n.Underlying().(*types.Struct)
	if s == nil {
		return nil, nil
	}
	for i := 0; i < s.NumFields(); i++ {
		tag := reflect.StructTag(s.Tag(i))
		long := tag.Get("long")
		if long != "args" && long != "jsonargs" {
			continue
		}
		f := s.Field(i)
		slice, _ := types.Unalias(f.Type()).(*types.Slice)
		pos, positional := tag.Lookup("positional")
		if !positional || pos != "" || tag.Get("short") != "" || f.Embedded() ||
			slice == nil || !exactRecursiveEmptyInterface(slice.Elem()) {
			return nil, nil
		}
		if long == "args" && args == nil {
			args = f
		} else if long == "jsonargs" && jsonArgs == nil {
			jsonArgs = f
		} else {
			return nil, nil
		}
	}
	return args, jsonArgs
}

func nativeCLIPositionalIdentFunc(info *types.Info, x ast.Expr) *types.Func {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil {
		return nil
	}
	f, _ := info.Uses[id].(*types.Func)
	return f
}

func nativeCLIPositionalEarlyError(p *Package, s ast.Stmt, err *types.Var) bool {
	g, _ := s.(*ast.IfStmt)
	if g == nil || g.Init != nil || g.Else != nil || g.Body == nil || len(g.Body.List) != 1 {
		return false
	}
	b, _ := ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if b == nil || b.Op != token.NEQ || ordinaryIteratorVariable(p.Info, b.X) != err {
		return false
	}
	n, _ := ast.Unparen(b.Y).(*ast.Ident)
	ret, _ := g.Body.List[0].(*ast.ReturnStmt)
	if n == nil || p.Info.Uses[n] != types.Universe.Lookup("nil") || ret == nil || len(ret.Results) != 1 {
		return false
	}
	u, _ := ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
	if u == nil || u.Op != token.AND {
		return false
	}
	lit, _ := ast.Unparen(u.X).(*ast.CompositeLit)
	return lit != nil && len(lit.Elts) == 1 && ordinaryIteratorVariable(p.Info, lit.Elts[0]) == err
}

func nativeCLIPositionalTerminatingDisplay(par map[ast.Node]ast.Node, body *ast.BlockStmt, node ast.Node) bool {
	// No nested function or loop can defer executing this address use out
	// of the help-only branch. The direct return ends the same invocation.
	for n := par[node]; n != nil && n != body; n = par[n] {
		switch x := n.(type) {
		case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt, *ast.ForStmt, *ast.RangeStmt:
			return false
		case *ast.IfStmt:
			if par[x] != body || x.Body == nil || x.Else != nil || len(x.Body.List) == 0 {
				return false
			}
			ret, ok := x.Body.List[len(x.Body.List)-1].(*ast.ReturnStmt)
			return ok && ret != nil
		}
	}
	return false
}

func nativeCLIPositionalReflectNamed(t types.Type) bool {
	n, _ := types.Unalias(t).(*types.Named)
	return n != nil && n.Obj() != nil && n.Obj().Pkg() != nil && n.Obj().Pkg().Path() == "reflect" &&
		n.Obj().Name() == "Value" && n.Obj().Pkg().Scope().Lookup("Value") == n.Obj()
}

func nativeCLIPositionalReflectCall(p *Package, x ast.Expr, name string, method bool) (*ast.CallExpr, *ast.SelectorExpr) {
	c, _ := ast.Unparen(x).(*ast.CallExpr)
	if c == nil || c.Ellipsis.IsValid() {
		return nil, nil
	}
	s, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if s == nil {
		return nil, nil
	}
	if method {
		v := p.Info.Selections[s]
		if v == nil || v.Kind() != types.MethodVal || len(v.Index()) != 1 {
			return nil, nil
		}
		f, _ := v.Obj().(*types.Func)
		if f == nil || f.Name() != name || f.Pkg() == nil || f.Pkg().Path() != "reflect" {
			return nil, nil
		}
	} else {
		id, _ := ast.Unparen(s.X).(*ast.Ident)
		if id == nil || p.Info.Selections[s] != nil {
			return nil, nil
		}
		imp, _ := p.Info.Uses[id].(*types.PkgName)
		f, _ := p.Info.Uses[s.Sel].(*types.Func)
		if imp == nil || imp.Imported() == nil || imp.Imported().Path() != "reflect" ||
			f == nil || f.Pkg() != imp.Imported() || f.Name() != name || f.Pkg().Scope().Lookup(name) != f {
			return nil, nil
		}
	}
	return c, s
}

func inspectNativeCLIPositionalFlagStores(p *Package, root *ast.FuncDecl, fn *types.Func) *nativeCLIPositionalFlagStores {
	q := &nativeCLIPositionalFlagStores{parse: fn}
	for _, s := range root.Body.List {
		v := nativeCLIPositionalZeroVar(p.Info, s)
		if v != nil && nativeCLIPositionalReflectNamed(v.Type()) {
			if q.positional != nil {
				return nil
			}
			q.positional = v
		}
	}
	if q.positional == nil {
		return nil
	}
	for n := range ast.Preorder(root.Body) {
		a, _ := n.(*ast.AssignStmt)
		if a == nil {
			continue
		}
		for _, lhs := range a.Lhs {
			if ordinaryIteratorVariable(p.Info, lhs) != q.positional {
				continue
			}
			if q.switchSlot != nil || a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
				return nil
			}
			q.active = ordinaryIteratorVariable(p.Info, a.Rhs[0])
			if q.active == nil || q.active == q.positional || !types.Identical(q.active.Type(), q.positional.Type()) {
				return nil
			}
			q.switchSlot = a
		}
	}
	reads := 0
	for n := range ast.Preorder(root.Body) {
		x, _ := n.(*ast.CallExpr)
		if x == nil {
			continue
		}
		appendCall, _ := nativeCLIPositionalReflectCall(p, x, "Append", false)
		if appendCall == nil {
			continue
		}
		reads++
	}
	par := closedCallableParents(root)
	raw := 0
	for n := range ast.Preorder(root.Body) {
		x, _ := n.(*ast.CallExpr)
		if x == nil {
			continue
		}
		write, sel := nativeCLIPositionalReflectCall(p, x, "Set", true)
		if write == nil || len(write.Args) != 1 {
			continue
		}
		app, _ := nativeCLIPositionalReflectCall(p, write.Args[0], "Append", false)
		if app == nil {
			continue
		}
		if len(app.Args) != 2 {
			return nil
		}
		v := ordinaryIteratorVariable(p.Info, sel.X)
		if v == nil || v != ordinaryIteratorVariable(p.Info, app.Args[0]) {
			return nil
		}
		box, _ := nativeCLIPositionalReflectCall(p, app.Args[1], "ValueOf", false)
		zero, _ := nativeCLIPositionalReflectCall(p, app.Args[1], "Zero", false)
		if box != nil && (len(box.Args) != 1 || !types.Identical(p.Info.TypeOf(box.Args[0]), types.Typ[types.String])) {
			return nil
		}
		switch {
		case v == q.positional && box != nil:
			if raw >= len(q.raw) || !nativeCLIPositionalHasGuard(p, par, write, v) {
				return nil
			}
			q.raw[raw] = write
			raw++
		case v == q.active && zero != nil && len(zero.Args) == 1:
			e, elem := nativeCLIPositionalReflectCall(p, zero.Args[0], "Elem", true)
			if e == nil || len(e.Args) != 0 || q.pad != nil {
				return nil
			}
			t, typ := nativeCLIPositionalReflectCall(p, elem.X, "Type", true)
			if t == nil || len(t.Args) != 0 || ordinaryIteratorVariable(p.Info, typ.X) != v {
				return nil
			}
			q.pad = write
		case v == q.active && box != nil && q.regular == nil:
			q.regular = write
		default:
			return nil
		}
	}
	if q.switchSlot == nil || q.pad == nil || q.regular == nil || raw != len(q.raw) || reads != 4 ||
		q.switchSlot.Pos() <= q.pad.End() || q.regular.Pos() <= q.switchSlot.End() {
		return nil
	}
	return q
}

func nativeCLIPositionalHasGuard(p *Package, par map[ast.Node]ast.Node, node ast.Node, v *types.Var) bool {
	for child := node; child != nil; child = par[child] {
		parent, ok := par[child].(*ast.IfStmt)
		if !ok || child != parent.Body || parent.Init != nil {
			continue
		}
		cond := ast.Unparen(parent.Cond)
		if both, ok := cond.(*ast.BinaryExpr); ok && both.Op == token.LAND {
			cond = ast.Unparen(both.X)
		}
		call, sel := nativeCLIPositionalReflectCall(p, cond, "IsValid", true)
		if call != nil && len(call.Args) == 0 && ordinaryIteratorVariable(p.Info, sel.X) == v {
			return true
		}
	}
	return false
}

// A final flag provider must prove the actual addressable reflect fields,
// all four real Append/Set nodes and current slot switch, not merely the
// immutable reflect.StructField tags. This callback cannot grant a
// decoder, a new argument source, registry initialization, or a VM arm.
func (q *nativeCLIPositionalFlagSources) ownsSource(c *Compiler, p *Package, read *ast.SelectorExpr,
	fields func(*Compiler, *Package, *types.Func, *ast.CallExpr, *ast.UnaryExpr, *types.Var, *types.Var, *nativeCLIPositionalFlagStores) bool,
) bool {
	return q != nil && c != nil && p == q.pkg && q.stores != nil && read != nil &&
		(read == q.argsRead || read == q.jsonRead) && fields != nil &&
		fields(c, p, q.parse, q.call, q.address, q.argsField, q.jsonField, q.stores)
}
