package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strconv"
)

const slicesRepeatAdapter = "slices.Repeat (fresh exact []int, constant nonnegative count)"

// A fresh result goes straight into one new local. Do not admit this
// allocation or backing read inside a sibling evaluation group.
func (c *Compiler) slicesRepeatLocalSite(p *Package, call *ast.CallExpr) bool {
	if c.slicesRepeatSites == nil {
		c.slicesRepeatSites = make(map[*Package]map[*ast.CallExpr]bool)
	}
	sites := c.slicesRepeatSites[p]
	if sites == nil {
		sites = make(map[*ast.CallExpr]bool)
		c.slicesRepeatSites[p] = sites
		for _, file := range p.Files {
			ast.Inspect(file, func(n ast.Node) bool {
				a, ok := n.(*ast.AssignStmt)
				if !ok || a.Tok != token.DEFINE || len(a.Lhs) != 1 || len(a.Rhs) != 1 {
					return true
				}
				lhs, named := a.Lhs[0].(*ast.Ident)
				if !named || lhs.Name == "_" {
					return true
				}
				v, defined := p.Info.Defs[lhs].(*types.Var)
				rhs, simple := ast.Unparen(a.Rhs[0]).(*ast.CallExpr)
				if defined && simple && exactIntSlice(v.Type()) {
					if id := standardExactSlices(p, rhs); id != nil && id.Name == "Repeat" {
						sites[rhs] = true
					}
				}
				return true
			})
		}
	}
	return sites[call]
}

func (e Emitter) emitSlicesRepeat(call *ast.CallExpr, f *types.Func, inst types.Instance) string {
	if !e.c.standardOrderedSlices || e.genericName != "" || e.c.stdlibCallAudit != nil ||
		f.Pkg().Scope().Lookup("Repeat") != f || call.Ellipsis.IsValid() || len(call.Args) != 2 ||
		inst.TypeArgs.Len() != 2 || !exactIntSlice(inst.TypeArgs.At(0)) ||
		!types.Identical(inst.TypeArgs.At(1), types.Typ[types.Int]) ||
		!e.c.slicesRepeatLocalSite(e.p, call) {
		e.reject(call, "slices.Repeat requires one fresh local exact []int binding")
	}
	seq := inst.TypeArgs.At(0)
	if e.sliceType(seq, call) == nil {
		e.reject(call, "slices.Repeat requires an ordinary []int argument")
	}
	count := e.p.Info.Types[call.Args[1]].Value
	if count == nil || count.Kind() != constant.Int {
		e.reject(call.Args[1], "slices.Repeat requires a nonnegative constant count")
	}
	n, ok := constant.Int64Val(count)
	if !ok || n < 0 {
		e.reject(call.Args[1], "slices.Repeat requires a nonnegative constant count")
	}
	e.checkSiblingTrapOrder(call.Args, "slices.Repeat arguments mix calls with potentially trapping operands")
	e.c.usesSlicesRepeat, e.c.usesSlice = true, true
	// The Go header expression runs once, before the fresh backing is made.
	return "crate::go_slices::repeat_ints(" + e.eval(call.Args[0], seq) + ", " + strconv.FormatInt(n, 10) + "usize)"
}

const slicesRepeatRuntime = `
pub(crate) fn repeat_ints(data: Slice<i64>, count: usize) -> Slice<i64> {
    data.with_values(|source| {
        let size = source.len().checked_mul(count).filter(|&n| n <= i64::MAX as usize)
            .expect("the result of (len(x) * count) overflows");
        if size == 0 {
            return Slice::literal(Vec::new());
        }
        let mut out = Vec::new();
        out.try_reserve_exact(size).expect("slices.Repeat allocation failed");
        for _ in 0..count {
            out.extend_from_slice(source);
        }
        Slice::literal(out)
    })
}
`
