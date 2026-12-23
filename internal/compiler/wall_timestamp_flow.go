package compiler

import (
	_ "embed"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

//go:embed runtime/wall_timestamp.rs
var wallTimestampRuntime string

// This is a set of stock layout tokens, not a filename, package, producer
// or expected-record selector. The typed layout value still reaches Rust.
func wallShortTimestampLiteral(info *types.Info, x ast.Expr) bool {
	v := info.Types[ast.Unparen(x)].Value
	if v == nil || v.Kind() != constant.String {
		return false
	}
	switch constant.StringVal(v) {
	case "2006-1-2T15:4:5.999999999Z07:00",
		"2006-1-2t15:4:5.999999999Z07:00",
		"2006-1-2 15:4:5.999999999",
		"2006-1-2":
		return true
	}
	return false
}

// Besides a constant, admit only the checker's exact per-iteration value of
// a private scalar string table. The original global and range ABI already
// retains the table and evaluates it by value. Prove its complete source/use
// set rather than inferring a domain from the function or global's name.
func (a *wallFlowAnalysis) closedWallTimestampLayout(p *Package, call *ast.CallExpr) bool {
	arg := ast.Unparen(call.Args[0])
	if wallShortTimestampLiteral(p.Info, arg) {
		return true
	}
	ident, ok := arg.(*ast.Ident)
	if !ok {
		return false
	}
	value, ok := p.Info.Uses[ident].(*types.Var)
	if !ok || !types.Identical(value.Type(), types.Typ[types.String]) {
		return false
	}
	for node := a.parents[call]; node != nil; node = a.parents[node] {
		switch loop := node.(type) {
		case *ast.FuncDecl, *ast.FuncLit:
			return false
		case *ast.RangeStmt:
			id, _ := ast.Unparen(loop.Value).(*ast.Ident)
			if loop.Tok != token.DEFINE || p.Info.Defs[id] != value {
				continue
			}
			if !a.wallTimestampRangeDominates(loop, call) || !a.wallTimestampOnlyUse(p, value, ident) {
				return false
			}
			tableID, table := literalTableIdent(p.Info, loop.X)
			if table == nil || table.Pkg() != p.Type || table.Parent() != p.Type.Scope() ||
				table.Exported() || !literalStringSlice(table.Type()) ||
				literalTablesHaveAliasDirective(p.Files) || !a.wallTimestampOnlyUse(p, table, tableID) {
				return false
			}
			return wallTimestampTable(p, table)
		}
	}
	return false
}

func (a *wallFlowAnalysis) wallTimestampRangeDominates(loop *ast.RangeStmt, n ast.Node) bool {
	for ; n != nil && n != loop; n = a.parents[n] {
		if n == loop.Body {
			return true
		}
	}
	return false
}

func (a *wallFlowAnalysis) wallTimestampOnlyUse(p *Package, value *types.Var, only *ast.Ident) bool {
	for ident, use := range p.Info.Uses {
		if use == value && ident != only {
			return false
		}
	}
	return only != nil && p.Info.Uses[only] == value
}

func wallTimestampTable(p *Package, table *types.Var) bool {
	for _, file := range p.Files {
		for _, raw := range file.Decls {
			d, ok := raw.(*ast.GenDecl)
			if !ok || d.Tok != token.VAR {
				continue
			}
			for _, spec := range d.Specs {
				v, lit := literalTableInitializer(p, spec.(*ast.ValueSpec))
				if v != table {
					continue
				}
				if len(lit.Elts) == 0 || len(lit.Elts) > 16 {
					return false
				}
				for _, item := range lit.Elts {
					if !wallShortTimestampLiteral(p.Info, item) {
						return false
					}
				}
				return true
			}
		}
	}
	return false
}

// ParseError is not a general value ABI here. The real stock failure text
// is retained, but the checked error binding can do no more than test nil
// in the owning if. Neither a constructor nor an error value may escape.
func (a *wallFlowAnalysis) closedWallTimestampErrorUse(p *Package, call *ast.CallExpr) bool {
	child := a.outsideParens(call)
	binding, ok := a.parents[child].(*ast.AssignStmt)
	if !ok || binding.Tok != token.DEFINE || len(binding.Lhs) != 2 || len(binding.Rhs) != 1 ||
		binding.Rhs[0] != child {
		return false
	}
	errorID, ok := ast.Unparen(binding.Lhs[1]).(*ast.Ident)
	if !ok {
		return false
	}
	value, ok := p.Info.Defs[errorID].(*types.Var)
	if !ok || !goError(value.Type()) {
		return false
	}
	ifStmt, ok := a.parents[binding].(*ast.IfStmt)
	if !ok || ifStmt.Init != binding {
		return false
	}
	cond, ok := ast.Unparen(ifStmt.Cond).(*ast.BinaryExpr)
	if !ok || cond.Op != token.EQL && cond.Op != token.NEQ {
		return false
	}
	x, y := ast.Unparen(cond.X), ast.Unparen(cond.Y)
	if p.Info.Types[x].IsNil() {
		x, y = y, x
	}
	id, ok := x.(*ast.Ident)
	return ok && p.Info.Types[y].IsNil() && a.wallTimestampOnlyUse(p, value, id)
}

// canonical Format constants have a role only at the exact checked layout
// operand. Do not expose a broad stock string-constant namespace.
func (a *wallFlowAnalysis) closedWallTimestampFormatSelector(x *ast.SelectorExpr, v *types.Const) bool {
	arg := a.outsideParens(x)
	call, ok := a.parents[arg].(*ast.CallExpr)
	if !ok || len(call.Args) != 1 || call.Args[0] != arg {
		return false
	}
	switch a.plan.calls[call].op {
	case "format_rfc3339":
		return v.Name() == "RFC3339"
	case "format_rfc3339_nano":
		return v.Name() == "RFC3339Nano"
	}
	return false
}
