package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

const stockSearchIntsAdapter = "sort.SearchInts (ordinary builtin []int lower bound)"

func stockSearchIntsLocal(p *Package, expr ast.Expr) *types.Var {
	id, _ := ast.Unparen(expr).(*ast.Ident)
	if id == nil || id.Name == "_" {
		return nil
	}
	v, _ := p.Info.ObjectOf(id).(*types.Var)
	if v == nil || v.Pkg() != p.Type || v.Parent() == nil || v.Parent() == p.Type.Scope() {
		return nil
	}
	return v
}

// A selected stdout Example is a closed harness entry, not a Go callable:
// collectTestExamples rejects all retained typed references to its function.
// Admit only a direct assignment in that entry itself, never a helper or a
// nested body (which may run in an enclosing Go operand-order group).
func stockSearchIntsBinding(c *Compiler, p *Package, call *ast.CallExpr) bool {
	if !c.stdoutExampleSelection || p.ForTest == "" {
		return false
	}
	for _, file := range p.Files {
		if call.Pos() < file.Pos() || call.End() > file.End() {
			continue
		}
		for _, decl := range file.Decls {
			f, ok := decl.(*ast.FuncDecl)
			if !ok || f.Recv != nil || f.Body == nil || call.Pos() < f.Body.Pos() || call.End() > f.Body.End() {
				continue
			}
			fn, _ := p.Info.Defs[f.Name].(*types.Func)
			if _, selected := c.testExamples[fn]; fn == nil || !selected {
				return false
			}
			for _, stmt := range f.Body.List {
				a, ok := stmt.(*ast.AssignStmt)
				if !ok || a.Tok != token.DEFINE && a.Tok != token.ASSIGN || len(a.Lhs) != 1 || len(a.Rhs) != 1 ||
					ast.Unparen(a.Rhs[0]) != call {
					continue
				}
				v := stockSearchIntsLocal(p, a.Lhs[0])
				return v != nil && types.Identical(v.Type(), types.Typ[types.Int])
			}
			return false
		}
		return false
	}
	return false
}

func (e Emitter) emitStockSearchInts(n *ast.CallExpr, pkg *types.Package) string {
	f := e.c.standardImportedFunc(e.p, n)
	if !e.c.standardSortFind || pkg == nil || pkg.Path() != "sort" || e.c.pkgs["sort"] != nil ||
		f == nil || f.Pkg() != pkg || f.Name() != "SearchInts" || pkg.Scope().Lookup("SearchInts") != f {
		e.reject(n, "sort.SearchInts requires the exact stock function")
	}
	ints, integer := types.NewSlice(types.Typ[types.Int]), types.Typ[types.Int]
	sig := f.Type().(*types.Signature)
	if e.genericName != "" || e.c.stdlibCallAudit != nil || len(n.Args) != 2 || n.Ellipsis.IsValid() ||
		sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() || sig.Params().Len() != 2 ||
		sig.Results().Len() != 1 || !types.Identical(sig.Params().At(0).Type(), ints) ||
		!types.Identical(sig.Params().At(1).Type(), integer) || !types.Identical(sig.Results().At(0).Type(), integer) ||
		!e.test || !e.example || !stockSearchIntsBinding(e.c, e.p, n) {
		e.reject(n, "sort.SearchInts requires a direct local int binding in an external stdout Example")
	}
	seq, key := n.Args[0], n.Args[1]
	if !e.nilLiteral(seq) {
		v := stockSearchIntsLocal(e.p, seq)
		if v == nil || !types.Identical(v.Type(), ints) {
			e.reject(seq, "sort.SearchInts requires a local unnamed []int or nil")
		}
	}
	if t := e.p.Info.TypeOf(key); t == nil || !types.Identical(types.Default(t), integer) {
		e.reject(key, "sort.SearchInts requires an exact int target")
	}
	if e.p.Info.Types[key].Value == nil && stockSearchIntsLocal(e.p, key) == nil {
		e.reject(key, "sort.SearchInts requires a local int or constant target")
	}
	e.c.usesStd, e.c.usesSlice, e.c.usesStockSearchInts = true, true, true
	// Snapshot the view and target before a live backing read. The existing
	// Search loop only probes legal indices and cannot call back into Go.
	return "{ let _g_search_ints_slice: crate::go_slice::Slice<i64> = " + e.eval(seq, ints) +
		"; let _g_search_ints_target: i64 = " + e.eval(key, integer) +
		"; _g_search_ints_slice.with_values(|_g_search_ints_items| " +
		"crate::go_std::search(_g_search_ints_items.len() as i64, |_g_search_ints_index| " +
		"_g_search_ints_items[_g_search_ints_index as usize] >= _g_search_ints_target)) }"
}
