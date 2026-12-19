package compiler

import (
	"go/ast"
	"go/types"
	"strings"
)

// Only direct standard sort functions over concrete named slices are accepted.
// Dynamic interfaces, method expressions and fabricated lengths are not lowered.
func (c *Compiler) collectSortInterfaceOrder() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		e := Emitter{c: c, p: p}
		for _, file := range p.Files {
			ast.Inspect(file, func(x ast.Node) bool {
				if c.sortInterfaceOrder {
					return false
				}
				n, ok := x.(*ast.CallExpr)
				if !ok || len(n.Args) != 1 {
					return true
				}
				f := c.standardImportedFunc(p, n)
				if f != nil && f.Pkg().Path() == "sort" && (f.Name() == "Sort" || f.Name() == "IsSorted") && e.nominalSlice(p.Info.TypeOf(n.Args[0])) != nil {
					c.sortInterfaceOrder = true
					return false
				}
				return true
			})
			if c.sortInterfaceOrder {
				return
			}
		}
	}
}

func (c *Compiler) sortLenIsRealSliceLength(m *types.Func) bool {
	p := c.pkgs[m.Pkg().Path()]
	if p == nil {
		return false
	}
	receiver := m.Type().(*types.Signature).Recv()
	for _, f := range p.Files {
		for _, d := range f.Decls {
			fn, ok := d.(*ast.FuncDecl)
			if !ok || p.Info.Defs[fn.Name] != m {
				continue
			}
			if fn.Body == nil || len(fn.Body.List) != 1 {
				return false
			}
			ret, ok := fn.Body.List[0].(*ast.ReturnStmt)
			if !ok || len(ret.Results) != 1 {
				return false
			}
			n, ok := ast.Unparen(ret.Results[0]).(*ast.CallExpr)
			if !ok || len(n.Args) != 1 || n.Ellipsis.IsValid() {
				return false
			}
			target, ok := ast.Unparen(n.Fun).(*ast.Ident)
			if !ok || p.Info.Uses[target] != types.Universe.Lookup("len") {
				return false
			}
			arg, ok := ast.Unparen(n.Args[0]).(*ast.Ident)
			return ok && p.Info.Uses[arg] == receiver
		}
	}
	return false
}

func (e Emitter) sortInterface(n *ast.CallExpr, op string) string {
	v, callbacks := e.concreteSortCallbacks(n, op)
	if !e.c.sortLenIsRealSliceLength(callbacks[0]) {
		e.reject(n, "sort."+op+" requires Len to return the real named slice length")
	}
	symbol := func(m *types.Func) string {
		return "crate::" + packageName(v.Obj().Pkg().Path()) + "::" + flatMethodName(v, m.Name())
	}
	e.c.usesSortInterface = true
	prefix := "{ let _gs_receiver = " + e.eval(n.Args[0], v) + "; let _gs_n = " + symbol(callbacks[0]) + "(_gs_receiver.clone()); "
	less := "|i,j| " + symbol(callbacks[1]) + "(_gs_receiver.clone(), i, j)"
	if op == "IsSorted" {
		return prefix + "crate::go_sort_interface::is_sorted(_gs_n, " + less + ") }"
	}
	swap := "|i,j| " + symbol(callbacks[2]) + "(_gs_receiver.clone(), i, j)"
	return prefix + "crate::go_sort_interface::sort(_gs_n, " + less + ", " + swap + "); }"
}

func (c *Compiler) emitSortInterface(top *strings.Builder) {
	if !c.usesSortInterface && !c.usesIndexedSortSlices {
		return
	}
	top.WriteString("pub mod go_sort_interface;\n")
	c.files["src/go_sort_interface.rs"] = []byte(sortInterfaceRuntime)
	if c.usesIndexedSortSlices {
		c.indexedSortSliceProfile()
	}
	if !c.usesSortInterface {
		return
	}
	c.sortCallbackProfile("sort.Sort and sort.IsSorted")
	c.files["go2rust-sort-interface.json"] = []byte("{\n  \"stdlib\": [\"sort.Sort\",\"sort.IsSorted\"],\n  \"profile\": \"Go 1.26.3 named concrete slice callbacks\"\n}\n")
}

const sortInterfaceRuntime = `
// The sort.Interface and slices.SortFunc variants use the same Go 1.26.3
// PDQ algorithm. Call real indexed Less/Swap methods without a live borrow.
` + pdqSortHints + `
pub(crate) fn is_sorted(n: i64, less: impl Fn(i64, i64) -> bool) -> bool {
    (1..n).rev().all(|i| !less(i, i - 1))
}

pub(crate) fn sort(n: i64, less: impl Fn(i64, i64) -> bool, swap: impl Fn(i64, i64)) {
    if n <= 1 { return; }
    let limit = 64 - (n as u64).leading_zeros();
    SortInterface { less, swap }.pdq(0, n, limit);
}

struct SortInterface<L, S> { less: L, swap: S }
impl<L: Fn(i64, i64) -> bool, S: Fn(i64, i64)> SortInterface<L, S> {
    fn less(&mut self, i: i64, j: i64) -> bool { (self.less)(i, j) }
    fn swap(&self, i: i64, j: i64) { (self.swap)(i, j); }

` + pdqSortMethods + `}
`
