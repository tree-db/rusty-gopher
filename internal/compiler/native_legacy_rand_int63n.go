package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

const legacyRandInt63nFeature = "positive-constant direct owned Rand.Int63n"

// This is deliberately only a direct, positive-constant operation on an
// existing local fresh canonical New(NewSource(...)) receiver. A stock
// MethodVal by itself does not confer that role on any other Rand.
func (e Emitter) legacyRandInt63nCandidate(call *ast.CallExpr) *types.Var {
	if call == nil || len(call.Args) != 1 || call.Ellipsis.IsValid() ||
		!e.c.standardLegacyRand || e.c.pkgs[goLegacyRandPath] != nil {
		return nil
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil {
		return nil
	}
	id, _ := ast.Unparen(sel.X).(*ast.Ident)
	if id == nil {
		return nil
	}
	v, _ := e.p.Info.Uses[id].(*types.Var)
	local := e.c.legacyRandLocals[v]
	if v == nil || local == nil || local.seed == nil || v.Pkg() != e.p.Type {
		return nil
	}
	stock := legacyRandBorrowType(v.Type()) // exact canonical type, not borrow authority
	selection := e.p.Info.Selections[sel]
	if stock == nil || selection == nil || selection.Kind() != types.MethodVal ||
		len(selection.Index()) != 1 || !types.Identical(selection.Recv(), v.Type()) {
		return nil
	}
	f, _ := selection.Obj().(*types.Func)
	if f == nil || f.Origin() != f || f.Name() != "Int63n" || f.Pkg() != stock.Obj().Pkg() ||
		e.p.Info.Uses[sel.Sel] != f {
		return nil
	}
	method := types.NewMethodSet(v.Type()).Lookup(f.Pkg(), "Int63n")
	sig, _ := f.Type().(*types.Signature)
	if method == nil || method.Obj() != f || sig == nil || sig.Recv() == nil ||
		!types.Identical(sig.Recv().Type(), v.Type()) || sig.Variadic() ||
		sig.Params().Len() != 1 || sig.Results().Len() != 1 ||
		!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int64]) ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int64]) {
		return nil
	}
	tv := e.p.Info.Types[call.Args[0]]
	if tv.Value == nil || tv.Value.Kind() != constant.Int {
		return nil
	}
	bound, exact := constant.Int64Val(tv.Value)
	if !exact || bound <= 0 {
		return nil
	}
	return v
}

// The direct owner and call must belong to the same actual checked
// function declaration. No owner used in a closure, go or defer may
// obtain this new role, even if another old method is otherwise checked.
// The later ordinary whole-local use census still independently rejects
// rebinds, aliases, escapes and every other unsupported method use.
func (c *Compiler) collectLegacyRandInt63nSites() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		blocked := map[*types.Var]bool{}
		for _, file := range p.Files {
			for node := range ast.Preorder(file) {
				switch node.(type) {
				case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
					for inner := range ast.Preorder(node) {
						if id, ok := inner.(*ast.Ident); ok {
							v, _ := p.Info.Uses[id].(*types.Var)
							if c.legacyRandLocals[v] != nil {
								blocked[v] = true
							}
						}
					}
				}
			}
		}
		for _, file := range p.Files {
			for _, raw := range file.Decls {
				d, _ := raw.(*ast.FuncDecl)
				if d == nil || d.Body == nil {
					continue
				}
				fn, _ := p.Info.Defs[d.Name].(*types.Func)
				if fn == nil || fn.Pkg() != p.Type {
					continue
				}
				locals := map[*types.Var]bool{}
				ast.Inspect(d.Body, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
						return false
					case *ast.AssignStmt:
						v, plan := e.nativeLegacyRandDecl(n)
						if v != nil && plan != nil && plan.seed != nil &&
							c.legacyRandLocals[v] != nil && c.legacyRandLocals[v].seed == plan.seed && !blocked[v] {
							locals[v] = true
						}
					}
					return true
				})
				ast.Inspect(d.Body, func(n ast.Node) bool {
					switch n := n.(type) {
					case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
						return false
					case *ast.CallExpr:
						if v := e.legacyRandInt63nCandidate(n); v != nil && locals[v] {
							if c.legacyRandInt63nSites == nil {
								c.legacyRandInt63nSites = map[*ast.CallExpr]*types.Var{}
							}
							c.legacyRandInt63nSites[n] = v
						}
					}
					return true
				})
			}
		}
	}
}

// Same seeded state_word and exact Go1.26.3 Int63n width and rejection
// condition. The source gate proves positive int64 constants; the assert is
// defensive only and does not grant a Go panic or dynamic-bound ABI.
const nativeLegacyRandInt63n = `

    pub(crate) fn int63n(&self, bound: i64) -> i64 {
        assert!(bound > 0, "invalid argument to Int63n");
        let n = bound as u64;
        let range = 1u64 << 63;
        let sample = || self.state_word() & (range - 1);
        if n.is_power_of_two() { return (sample() & (n-1)) as i64; }
        let max = range - 1 - range % n;
        loop {
            let v = sample();
            if v <= max { return (v % n) as i64; }
        }
    }`
