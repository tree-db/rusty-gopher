package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// Closed package literal tables have no other observable access to the
// backing data. In particular, package-private alone is not an immutability
// proof. Keep the typed use sites so neither direct reads nor a read-only
// argument relax the ordinary global read/write rules.
type closedLiteralStringTables struct {
	decls     map[*types.Var]*ast.CompositeLit
	reads     map[*ast.IndexExpr]*types.Var
	arguments map[ast.Expr]*types.Var
}

func literalTableIdent(info *types.Info, expression ast.Expr) (*ast.Ident, *types.Var) {
	id, ok := ast.Unparen(expression).(*ast.Ident)
	if !ok {
		return nil, nil
	}
	v, _ := info.Uses[id].(*types.Var)
	return id, v
}

func literalStringSlice(t types.Type) bool {
	s, ok := t.(*types.Slice)
	return ok && types.Identical(s.Elem(), types.Typ[types.String])
}

func literalByteStringMap(t types.Type) bool {
	m, ok := t.(*types.Map)
	return ok && types.Identical(m.Key(), types.Typ[types.Byte]) && types.Identical(m.Elem(), types.Typ[types.String])
}

func literalTableConstant(info *types.Info, e ast.Expr, kind constant.Kind) bool {
	value := info.Types[e].Value
	return value != nil && value.Kind() == kind
}

func literalTableInitializer(p *Package, spec *ast.ValueSpec) (*types.Var, *ast.CompositeLit) {
	if len(spec.Names) != 1 || len(spec.Values) != 1 {
		return nil, nil
	}
	v, ok := p.Info.Defs[spec.Names[0]].(*types.Var)
	if !ok || v.Name() == "_" || v.Exported() || v.Pkg() != p.Type || v.Parent() != p.Type.Scope() || p.externalTables[v] != nil {
		return nil, nil
	}
	lit, ok := ast.Unparen(spec.Values[0]).(*ast.CompositeLit)
	if !ok || !types.Identical(p.Info.TypeOf(lit), v.Type()) {
		return nil, nil
	}
	switch {
	case literalStringSlice(v.Type()):
		for _, row := range lit.Elts {
			if !literalTableConstant(p.Info, row, constant.String) {
				return nil, nil
			}
		}
	case literalByteStringMap(v.Type()):
		for _, row := range lit.Elts {
			kv, ok := row.(*ast.KeyValueExpr)
			if !ok || !literalTableConstant(p.Info, kv.Key, constant.Int) ||
				!literalTableConstant(p.Info, kv.Value, constant.String) {
				return nil, nil
			}
		}
	default:
		return nil, nil
	}
	return v, lit
}

type literalTableAccess struct {
	writes   map[*ast.IndexExpr]bool
	async    map[*ast.CallExpr]bool
}

// The same proof excludes assignment through an index, an index used as
// a range destination, and taking a pointer to a slice element.
func inspectLiteralTableAccess(files []*ast.File) literalTableAccess {
	a := literalTableAccess{writes: make(map[*ast.IndexExpr]bool), async: make(map[*ast.CallExpr]bool)}
	mark := func(expr ast.Expr) {
		if n, ok := ast.Unparen(expr).(*ast.IndexExpr); ok {
			a.writes[n] = true
		}
	}
	for _, f := range files {
		ast.Inspect(f, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.AssignStmt:
				for _, lhs := range n.Lhs {
					mark(lhs)
				}
			case *ast.RangeStmt:
				mark(n.Key)
				mark(n.Value)
			case *ast.IncDecStmt:
				mark(n.X)
			case *ast.UnaryExpr:
				if n.Op == token.AND {
					mark(n.X)
				}
			case *ast.GoStmt:
				a.async[n.Call] = true
			case *ast.DeferStmt:
				a.async[n.Call] = true
			}
			return true
		})
	}
	return a
}

func literalTableReadOnlyParams(p *Package, access literalTableAccess) map[*types.Func]map[int]bool {
	eligible := make(map[*types.Func]map[int]bool)
	for _, f := range p.Files {
		for _, decl := range f.Decls {
			d, ok := decl.(*ast.FuncDecl)
			if !ok || d.Recv != nil || d.Body == nil {
				continue
			}
			fn, ok := p.Info.Defs[d.Name].(*types.Func)
			if !ok || fn.Pkg() != p.Type || fn.Parent() != p.Type.Scope() || fn.Exported() {
				continue
			}
			sig := fn.Type().(*types.Signature)
			if sig.Variadic() || sig.TypeParams().Len() != 0 {
				continue
			}
			slots := make(map[*types.Var]int)
			for i := 0; i < sig.Params().Len(); i++ {
				v := sig.Params().At(i)
				if literalStringSlice(v.Type()) {
					slots[v] = i
				}
			}
			if len(slots) == 0 {
				continue
			}
			uses := make(map[*ast.Ident]*types.Var)
			reads := make(map[*ast.Ident]bool)
			closed := true
			permit := func(x ast.Expr) {
				id, v := literalTableIdent(p.Info, x)
				if _, ok := slots[v]; ok {
					reads[id] = true
				}
			}
			ast.Inspect(d.Body, func(node ast.Node) bool {
				switch n := node.(type) {
				case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
					closed = false
				case *ast.Ident:
					if v, ok := p.Info.Uses[n].(*types.Var); ok {
						if _, ok := slots[v]; ok {
							uses[n] = v
						}
					}
				case *ast.IndexExpr:
					if !access.writes[n] {
						permit(n.X)
					}
				case *ast.RangeStmt:
					permit(n.X)
				case *ast.CallExpr:
					if len(n.Args) == 1 {
						if id, ok := ast.Unparen(n.Fun).(*ast.Ident); ok {
							obj := p.Info.Uses[id]
							if obj == types.Universe.Lookup("len") || obj == types.Universe.Lookup("cap") {
								permit(n.Args[0])
							}
						}
					}
				}
				return closed
			})
			if !closed {
				continue
			}
			for id, v := range uses {
				if !reads[id] {
					delete(slots, v)
				}
			}
			for _, i := range slots {
				if eligible[fn] == nil {
					eligible[fn] = make(map[int]bool)
				}
				eligible[fn][i] = true
			}
		}
	}
	return eligible
}

// Use the complete typed package, before any optional external-source
// retention step narrows the emitted declarations. An uninspected use
// cannot certify a table: all uses in Info must match approved sites.
func planClosedLiteralStringTables(p *Package, exclude func(*types.Var) bool) *closedLiteralStringTables {
	if literalTablesHaveAliasDirective(p.Files) {
		return nil
	}
	decls := make(map[*types.Var]*ast.CompositeLit)
	for _, f := range p.Files {
		for _, decl := range f.Decls {
			d, ok := decl.(*ast.GenDecl)
			if !ok || d.Tok != token.VAR {
				continue
			}
			for _, spec := range d.Specs {
				v, lit := literalTableInitializer(p, spec.(*ast.ValueSpec))
				if v != nil && (exclude == nil || !exclude(v)) {
					decls[v] = lit
				}
			}
		}
	}
	if len(decls) == 0 {
		return nil
	}
	a := inspectLiteralTableAccess(p.Files)
	params := literalTableReadOnlyParams(p, a)
	use := make(map[*ast.Ident]bool)
	reads := make(map[*ast.IndexExpr]*types.Var)
	args := make(map[ast.Expr]*types.Var)
	for _, f := range p.Files {
		ast.Inspect(f, func(node ast.Node) bool {
			switch n := node.(type) {
			case *ast.IndexExpr:
				if id, v := literalTableIdent(p.Info, n.X); decls[v] != nil && !a.writes[n] {
					reads[n] = v
					use[id] = true
				}
			case *ast.CallExpr:
				if a.async[n] || n.Ellipsis.IsValid() {
					return true
				}
				id, ok := ast.Unparen(n.Fun).(*ast.Ident)
				if !ok {
					return true
				}
				fn, ok := p.Info.Uses[id].(*types.Func)
				if !ok || params[fn] == nil {
					return true
				}
				for i, arg := range n.Args {
					if !params[fn][i] {
						continue
					}
					id, v := literalTableIdent(p.Info, arg)
					if decls[v] != nil && literalStringSlice(v.Type()) {
						use[id] = true
						args[ast.Unparen(arg)] = v
					}
				}
			}
			return true
		})
	}
	seen := make(map[*types.Var]bool)
	for id, obj := range p.Info.Uses {
		if v, ok := obj.(*types.Var); ok && decls[v] != nil {
			if use[id] {
				seen[v] = true
			} else {
				delete(decls, v)
			}
		}
	}
	for v := range decls {
		if !seen[v] {
			delete(decls, v)
		}
	}
	for read, v := range reads {
		if decls[v] == nil {
			delete(reads, read)
		}
	}
	for arg, v := range args {
		if decls[v] == nil {
			delete(args, arg)
		}
	}
	if len(decls) == 0 {
		return nil
	}
	return &closedLiteralStringTables{decls: decls, reads: reads, arguments: args}
}

func literalTablesHaveAliasDirective(files []*ast.File) bool {
	for _, f := range files {
		for _, group := range f.Comments {
			for _, c := range group.List {
				words := strings.Fields(c.Text)
				if len(words) != 0 && words[0] == "//go:linkname" {
					return true
				}
			}
		}
	}
	return false
}

func (c *Compiler) collectClosedLiteralStringTables() {
	c.closedLiteralStringTables = nil
	c.closedLiteralTableOrder = nil
	keys := c.keys()
	for _, key := range keys {
		if literalTablesHaveAliasDirective(c.pkgs[key].Files) {
			return
		}
	}
	for _, key := range keys {
		p := c.pkgs[key]
		if plan := planClosedLiteralStringTables(p, c.closedInitGlobal); plan != nil {
			if c.closedLiteralStringTables == nil {
				c.closedLiteralStringTables = make(map[*Package]*closedLiteralStringTables)
			}
			c.closedLiteralStringTables[p] = plan
		}
	}
	c.collectClosedLiteralTableOrder()
}

// Keep the existing conservative fence only if a table-using callable
// can run through a target that cannot be resolved statically. For direct
// graphs, only the affected operand groups (not whole packages) need it.
type closedLiteralTableOrder struct {
	calls   map[*ast.CallExpr]bool
	formals map[*types.Var]bool
	opaque  bool
}

type literalTableOrderCaller struct {
	call  *ast.CallExpr
	owner *types.Func
	lit   bool
}

func literalTableOrderCallee(info *types.Info, target ast.Expr) (*ast.Ident, *types.Func) {
	target = ast.Unparen(target)
	switch x := target.(type) {
	case *ast.IndexExpr:
		target = ast.Unparen(x.X)
	case *ast.IndexListExpr:
		target = ast.Unparen(x.X)
	}
	var id *ast.Ident
	switch x := target.(type) {
	case *ast.Ident:
		id = x
	case *ast.SelectorExpr:
		id = x.Sel
	}
	fn, _ := info.Uses[id].(*types.Func)
	return id, fn
}

func (c *Compiler) collectClosedLiteralTableOrder() {
	if len(c.closedLiteralStringTables) == 0 {
		return
	}
	order := &closedLiteralTableOrder{calls: make(map[*ast.CallExpr]bool), formals: make(map[*types.Var]bool)}
	c.closedLiteralTableOrder = order
	callers := make(map[*types.Func][]literalTableOrderCaller)
	escaped := make(map[*types.Func]bool)
	selected := make(map[*types.Func]bool)
	var queue []*types.Func
	mark := func(owner *types.Func, lit bool) {
		if lit {
			order.opaque = true
		}
		if owner != nil && !selected[owner] {
			selected[owner] = true
			queue = append(queue, owner)
		}
	}
	for _, p := range c.pkgs {
		plan := c.closedLiteralStringTables[p]
		direct := make(map[*ast.Ident]bool)
		var scan func(ast.Node, *types.Func, bool)
		scan = func(root ast.Node, owner *types.Func, lit bool) {
			if root == nil {
				return
			}
			ast.Inspect(root, func(node ast.Node) bool {
				switch n := node.(type) {
				case *ast.FuncLit:
					scan(n.Body, owner, true)
					return false
				case *ast.IndexExpr:
					if plan != nil && plan.reads[n] != nil {
						mark(owner, lit)
					}
				case *ast.CallExpr:
					id, fn := literalTableOrderCallee(p.Info, n.Fun)
					if fn == nil {
						break
					}
					direct[id] = true
					origin := fn.Origin()
					callers[origin] = append(callers[origin], literalTableOrderCaller{n, owner, lit})
					if plan == nil {
						break
					}
					params := origin.Type().(*types.Signature).Params()
					for i, arg := range n.Args {
						if plan.arguments[ast.Unparen(arg)] != nil {
							order.calls[n] = true
							order.formals[params.At(i)] = true
							mark(owner, lit)
						}
					}
				}
				return true
			})
		}
		for _, file := range p.Files {
			for _, decl := range file.Decls {
				if d, ok := decl.(*ast.FuncDecl); ok {
					if d.Body == nil {
						continue
					}
					owner, _ := p.Info.Defs[d.Name].(*types.Func)
					if owner != nil {
						owner = owner.Origin()
					}
					scan(d.Body, owner, false)
				} else {
					scan(decl, nil, false)
				}
			}
		}
		for id, obj := range p.Info.Uses {
			if fn, ok := obj.(*types.Func); ok && !direct[id] {
				escaped[fn.Origin()] = true
			}
		}
	}
	for at := 0; at < len(queue); at++ {
		fn := queue[at]
		if escaped[fn] || fn.Type().(*types.Signature).Recv() != nil {
			// The original fence also protected function values and
			// interface dispatch; do not weaken either unknown path.
			order.opaque = true
		}
		for _, reader := range callers[fn] {
			order.calls[reader.call] = true
			mark(reader.owner, reader.lit)
		}
	}
}

func (e Emitter) closedLiteralTableOrderOperands(operands []ast.Expr) bool {
	order := e.c.closedLiteralTableOrder
	if order == nil {
		return false
	}
	plan := e.c.closedLiteralStringTables[e.p]
	for _, expr := range operands {
		if expr == nil {
			continue
		}
		found := false
		ast.Inspect(expr, func(node ast.Node) bool {
			if found {
				return false
			}
			if x, ok := node.(ast.Expr); ok {
				if e.unevaluatedOrderExpr(x) {
					return false
				}
				if plan != nil && plan.arguments[ast.Unparen(x)] != nil {
					found = true
					return false
				}
			}
			switch n := node.(type) {
			case *ast.FuncLit:
				return false
			case *ast.CallExpr:
				found = order.calls[n]
			case *ast.IndexExpr:
				found = e.closedLiteralStringRead(n) != nil || e.closedLiteralStringFormalIndex(n)
			}
			return !found
		})
		if found {
			return true
		}
	}
	return false
}

func (e Emitter) literalStringTableName(v *types.Var) string {
	// Always use the package facade, even from the defining leaf, so
	// Rust lexical shadowing cannot hide the sealed crate-private slot.
	return "crate::" + e.c.layoutPackageMember(v.Pkg().Path(), v, v.Name())
}

func (e Emitter) closedLiteralStringDecl(v *types.Var, at ast.Node) (string, string, bool) {
	plan := e.c.closedLiteralStringTables[e.p]
	if plan == nil || plan.decls[v] == nil {
		return "", "", false
	}
	public := e.c.readableName(v, v.Name())
	symbol := "_rg_closed_string_literal_" + name(v.Name())
	t := e.valueType(v.Type(), at)
	value := e.eval(plan.decls[v], v.Type())
	return fmt.Sprintf("std::thread_local! { pub(crate) static %s: %s = %s; }\n", symbol, t, value),
		symbol + " as " + public, true
}

func (e Emitter) closedLiteralStringArgument(x ast.Expr) string {
	plan := e.c.closedLiteralStringTables[e.p]
	if plan == nil {
		return ""
	}
	v := plan.arguments[ast.Unparen(x)]
	if v == nil {
		return ""
	}
	return e.literalStringTableName(v) + ".with(|rows| rows.clone())"
}

// A recognized recovering body cannot fall back to the legacy global
// map representation: the closed declaration and its readers use one
// different ABI. Keep this combination outside the admitted graph until its
// operand and unwind behavior is independently qualified.
func (e Emitter) closedLiteralStringRecoveryRead(f *ast.FuncDecl) *ast.IndexExpr {
	plain := e.c.plainStringRecover
	if e.typedRecover == nil && (plain == nil || plain.main != f) {
		return nil
	}
	plan := e.c.closedLiteralStringTables[e.p]
	if plan == nil {
		return nil
	}
	var first *ast.IndexExpr
	ast.Inspect(f.Body, func(node ast.Node) bool {
		if first != nil {
			return false
		}
		if x, ok := node.(*ast.IndexExpr); ok && plan.reads[x] != nil {
			first = x
			return false
		}
		return true
	})
	return first
}

// A checked read is a single site attached to the emitted closed ABI.
// Fallback and recovering paths must not rely on its operand properties.
func (e Emitter) closedLiteralStringRead(n *ast.IndexExpr) *types.Var {
	if e.typedRecover != nil || e.c.plainStringRecover != nil {
		return nil
	}
	if plan := e.c.closedLiteralStringTables[e.p]; plan != nil {
		return plan.reads[n]
	}
	return nil
}

func (e Emitter) closedLiteralStringFormalIndex(n *ast.IndexExpr) bool {
	order := e.c.closedLiteralTableOrder
	if order == nil {
		return false
	}
	_, v := literalTableIdent(e.p.Info, n.X)
	return order.formals[v]
}

func (e Emitter) closedLiteralStringIndex(n *ast.IndexExpr) string {
	v := e.closedLiteralStringRead(n)
	// The caller's surrounding groups can see the whole IndexExpr. This
	// hook sees the receiver and key even when their enclosing checked
	// receiver is a read-only formal, not a direct package-table access.
	if !e.skipPanicOrder && (v != nil || e.closedLiteralStringFormalIndex(n)) {
		e.checkSiblingTrapOrder([]ast.Expr{n.X, n.Index}, "indexed read mixes calls with potentially trapping operands")
	}
	if v == nil {
		return "" // preserve the ordinary local slice access and its bounds
	}
	table := e.literalStringTableName(v)
	if m, ok := v.Type().(*types.Map); ok {
		// Finish any effects of evaluating the key before accessing the
		// immutable table; the selected Go operand is evaluated once.
		kind := "get"
		if t, ok := e.p.Info.TypeOf(n).(*types.Tuple); ok && t.Len() == 2 && e.p.Info.Types[n].HasOk() {
			kind = "get_ok"
		}
		return "{ let _rg_table_key = " + e.eval(n.Index, m.Key()) + "; " +
			table + ".with(|rows| rows." + kind + "(&_rg_table_key)) }"
	}
	return "{ let _rg_table_index = " + e.index(n.Index) + "; " +
		table + ".with(|rows| rows.get(_rg_table_index)) }"
}
