package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

const sortSearchFeature = "sort.Search"

func (c *Compiler) stockSortSearchPredicate(p *Package, call *ast.CallExpr) *ast.FuncLit {
	if !c.standardSortFind || len(call.Args) != 2 || call.Ellipsis.IsValid() {
		return nil
	}
	f := c.standardImportedFunc(p, call)
	if f == nil || f.Pkg().Path() != "sort" || f.Name() != "Search" || f.Pkg().Scope().Lookup("Search") != f {
		return nil
	}
	integer, boolean := types.Typ[types.Int], types.Typ[types.Bool]
	sig := f.Type().(*types.Signature)
	if sig.Recv() != nil || sig.TypeParams().Len() != 0 || sig.Variadic() ||
		sig.Params().Len() != 2 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), integer) ||
		!types.Identical(p.Info.TypeOf(call.Args[0]), integer) ||
		!types.Identical(sig.Results().At(0).Type(), integer) {
		return nil
	}
	lit, _ := ast.Unparen(call.Args[1]).(*ast.FuncLit)
	if lit == nil {
		return nil
	}
	fn, _ := p.Info.TypeOf(lit).(*types.Signature)
	if fn == nil || !types.Identical(fn, sig.Params().At(1).Type()) || fn.Recv() != nil ||
		fn.Variadic() || fn.Params().Len() != 1 || fn.Results().Len() != 1 ||
		!types.Identical(fn.Params().At(0).Type(), integer) ||
		!types.Identical(fn.Results().At(0).Type(), boolean) ||
		fn.Params().At(0).Name() == "" || fn.Params().At(0).Name() == "_" ||
		fn.Results().At(0).Name() != "" || !ordinaryInlineSliceCallback(lit) {
		return nil
	}
	return lit
}

func (c *Compiler) collectSortSearchCalls() {
	c.collectSortSearchCallsWhen(func() bool {
		profileOK, sourceOK := c.stockSortSearchSourceStatus()
		return profileOK && sourceOK
	})
}

func (c *Compiler) collectSortSearchCallsWhen(qualified func() bool) {
	if !c.standardSortFind || c.pkgs["sort"] != nil {
		return
	}
	var planned map[*ast.CallExpr]*ast.FuncLit
	// This early order probe must not seed the ordinary emitter's effect cache.
	probe := *c
	probe.readOnlyCallMemo = nil
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: &probe, p: p}
		for _, file := range p.Files {
			incompatible := false
			ast.Inspect(file, func(n ast.Node) bool {
				if incompatible {
					return false
				}
				if x, ok := n.(ast.Expr); ok && e.unevaluatedOrderExpr(x) {
					return false
				}
				if call, ok := n.(*ast.CallExpr); ok {
					if lit := c.stockSortSearchPredicate(p, call); lit != nil {
						if !e.sortSearchOperandsFit(call) {
							incompatible = true
							return false
						}
						if planned == nil {
							planned = make(map[*ast.CallExpr]*ast.FuncLit)
						}
						planned[call] = lit
					}
				}
				return true
			})
			if incompatible {
				// This plan also enables a shared enclosing-order graph. Do
				// not replace a legacy caller or turn on that graph through
				// another Search in the same translation.
				return
			}
		}
	}
	// The dedicated path must not displace the previous go_std::search
	// lowering outside the profile, or mark an order graph for those callers.
	if len(planned) == 0 || !qualified() {
		return
	}
	c.sortSearchCalls = planned
	if !c.orderedSliceReadOrder {
		c.orderedSliceReadOrder = true
		c.collectOrderedSliceCallees()
	}
}

// Use the existing sibling classifier without emitting a diagnostic or
// running the operands. The emitter still checks them in its real context.
func (e Emitter) sortSearchOperandsFit(call *ast.CallExpr) bool {
	memo := map[ast.Expr]operandOrder{}
	fits := true
	check := func(group []ast.Expr) {
		if fits {
			fits = e.immediateSiblingTrapConflict(group, memo) == nil
		}
	}
	check(call.Args)
	e.walkSiblingTrapGroups(call.Args, func(ast.Expr) bool { return fits }, check)
	return fits
}

func (e Emitter) emitSortSearchCall(call *ast.CallExpr, lit *ast.FuncLit) string {
	if e.genericName != "" || !e.c.orderedSliceReadOrder {
		e.reject(call, sortSearchFeature+" requires an ordinary prechecked direct predicate call")
	}
	e.checkSiblingTrapOrder(call.Args, sortSearchFeature+" arguments mix calls with potentially trapping operands")
	fn := e.p.Info.TypeOf(lit).(*types.Signature)
	index := fn.Params().At(0)
	if e.slots[index] {
		e.reject(lit, sortSearchFeature+" requires a non-addressed inline predicate parameter")
	}
	e.checkSearchCaptures(lit)
	child := e
	child.naked, child.loopExit, child.loopNext = "", "", ""
	child.loopLabels = nil
	e.c.usesSortSearch = true
	return "{ let _g_search_len: i64 = " + e.eval(call.Args[0], types.Typ[types.Int]) +
		"; crate::go_sort_search::search(_g_search_len, |mut " + name(index.Name()) + ": i64| -> bool {\n" +
		child.seq(lit.Body.List, types.Typ[types.Bool]) + terminalSwitchTail(lit.Body, true) + "}) }"
}

func (c *Compiler) emitSortSearch(top *strings.Builder) {
	if !c.usesSortSearch {
		return
	}
	c.requireStockSortSearchSource(sortSearchFeature, "sort-search-profile")
	c.files["go2rust-sort-search-profile.json"] = []byte(
		"{\"source\":\"" + sortFindSource + "\",\"sha256\":\"" + sortFindSourceSHA256 +
			"\",\"go_profile\":\"go1.26.3-linux-amd64-v1\"}\n")
	top.WriteString("mod go_sort_search;\n")
	c.files["src/go_sort_search.rs"] = []byte(sortSearchRuntime)
}

const sortSearchRuntime = `
// Adapted from Go 1.26.3 sort.Search (src/sort/search.go).
// Copyright 2009 The Go Authors. All rights reserved. See LICENSE-Go.
pub(crate) fn search(n: i64, mut predicate: impl FnMut(i64) -> bool) -> i64 {
    let (mut left, mut right) = (0, n);
    while left < right {
        let mid = left + (right - left) / 2;
        if predicate(mid) {
            right = mid;
        } else {
            left = mid + 1;
        }
    }
    left
}
`
