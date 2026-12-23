package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A first Grow on the exact zero local has no user-observable receiver
// expression or existing buffer state. This is not general Grow on a
// pointer, on a reused buffer or with an unproved count.
const initialByteBufferGrowLimit = 16 * 1024

type initialByteBufferGrow struct {
	owner *types.Var
	count int64
}

type initialBufferQuotedView struct {
	view    *ast.CallExpr
	formats []*ast.CallExpr
}

func initialStockBuffer(t types.Type) *types.Named {
	if t == nil {
		return nil
	}
	n, _ := types.Unalias(t).(*types.Named)
	if n == nil || n.Obj().Pkg() == nil || n.Obj().Pkg().Path() != "bytes" ||
		n.Obj().Pkg().Scope().Lookup("Buffer") != n.Obj() {
		return nil
	}
	return n
}

func initialBufferMethod(info *types.Info, call *ast.CallExpr, method string) (*ast.Ident, *types.Var, *types.Signature) {
	if call == nil || call.Ellipsis.IsValid() {
		return nil, nil, nil
	}
	s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s == nil {
		return nil, nil, nil
	}
	id, _ := ast.Unparen(s.X).(*ast.Ident)
	sel := info.Selections[s]
	if id == nil || sel == nil || sel.Kind() != types.MethodVal || len(sel.Index()) != 1 {
		return nil, nil, nil
	}
	v, _ := info.Uses[id].(*types.Var)
	fn, _ := sel.Obj().(*types.Func)
	if v == nil || fn == nil || fn.Name() != method || v.Type() == nil {
		return nil, nil, nil
	}
	n := initialStockBuffer(v.Type())
	sig, _ := fn.Type().(*types.Signature)
	if n == nil || fn.Pkg() != n.Obj().Pkg() || sig == nil || sig.Recv() == nil ||
		sig.Variadic() || !types.Identical(sig.Recv().Type(), types.NewPointer(n)) {
		return nil, nil, nil
	}
	return id, v, sig
}

func planInitialByteBufferGrow(info *types.Info, f *ast.FuncDecl) map[*ast.CallExpr]initialByteBufferGrow {
	if info == nil || f == nil || f.Body == nil || f.Type.TypeParams != nil {
		return nil
	}
	parents := parentNodes(f.Body)
	locals := make(map[*types.Var]bool)
	first := make(map[*types.Var]*ast.Ident)
	var calls []*ast.CallExpr
	for n := range ast.Preorder(f.Body) {
		switch q := n.(type) {
		case *ast.BranchStmt:
			if q.Tok == token.GOTO {
				return nil
			}
		case *ast.Ident:
			v, _ := info.Uses[q].(*types.Var)
			if v != nil && initialStockBuffer(v.Type()) != nil && first[v] == nil {
				first[v] = q
			}
		case *ast.DeclStmt:
			d, _ := q.Decl.(*ast.GenDecl)
			if d == nil || d.Tok != token.VAR {
				continue
			}
			for _, field := range d.Specs {
				s, _ := field.(*ast.ValueSpec)
				if s == nil || s.Type == nil || len(s.Values) != 0 || initialStockBuffer(info.TypeOf(s.Type)) == nil {
					continue
				}
				for _, id := range s.Names {
					v, _ := info.Defs[id].(*types.Var)
					if v != nil && id.Name != "_" {
						locals[v] = true
					}
				}
			}
		case *ast.CallExpr:
			calls = append(calls, q)
		}
	}
	out := make(map[*ast.CallExpr]initialByteBufferGrow)
	for _, call := range calls {
		if len(call.Args) != 1 {
			continue
		}
		id, owner, sig := initialBufferMethod(info, call, "Grow")
		if id == nil || !locals[owner] || first[owner] != id || sig.Params().Len() != 1 ||
			!types.Identical(sig.Params().At(0).Type(), types.Typ[types.Int]) || sig.Results().Len() != 0 {
			continue
		}
		tv := info.Types[call.Args[0]]
		if tv.Value == nil || tv.Value.Kind() != constant.Int {
			continue
		}
		count, ok := constant.Int64Val(tv.Value)
		if !ok || count < 0 || count > initialByteBufferGrowLimit {
			continue
		}
		host := fixtureOuter(call, parents)
		if _, statement := parents[host].(*ast.ExprStmt); !statement {
			continue
		}
		// First AST use suffices only in these straight-line/if blocks.
		// Switch case operands and select communication operands can be
		// evaluated before a syntactically earlier default/body. They
		// have no first-execution proof in this planner.
		once := true
		for cur := parents[host]; cur != nil && cur != f.Body; cur = parents[cur] {
			switch cur.(type) {
			case *ast.ForStmt, *ast.RangeStmt, *ast.FuncLit, *ast.LabeledStmt,
				*ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
				once = false
			}
		}
		if once {
			out[call] = initialByteBufferGrow{owner: owner, count: count}
		}
	}
	return out
}

// The borrowed header of a fresh buffer can be observed by an Example
// after ordinary prefix writes without changing the length at capture.
// Every owner use is accounted for, and the old header can only be
// resliced to the exact live Len in the existing quote renderer.
func initialByteBufferGrowExampleView(info *types.Info, f *ast.FuncDecl, grow *ast.CallExpr, proof initialByteBufferGrow) *initialBufferQuotedView {
	parents := parentNodes(f.Body)
	top := func(call *ast.CallExpr) ast.Stmt {
		host := fixtureOuter(call, parents)
		s, _ := parents[host].(ast.Stmt)
		if parents[s] == f.Body {
			return s
		}
		return nil
	}
	if top(grow) == nil {
		return nil
	}
	type use struct {
		id   *ast.Ident
		call *ast.CallExpr
	}
	var owning []use
	for n := range ast.Preorder(f.Body) {
		id, _ := n.(*ast.Ident)
		if id == nil || info.Uses[id] != proof.owner {
			continue
		}
		base := fixtureOuter(id, parents)
		sel, _ := parents[base].(*ast.SelectorExpr)
		if sel == nil || sel.X != base {
			return nil
		}
		host := fixtureOuter(sel, parents)
		call, _ := parents[host].(*ast.CallExpr)
		if call == nil || call.Fun != host {
			return nil
		}
		owning = append(owning, use{call: call, id: sel.Sel})
	}
	var view *ast.CallExpr
	var v *types.Var
	reads := make(map[*ast.CallExpr]bool)
	total := int64(0)
	for _, u := range owning {
		n := u.call
		if n == grow {
			continue
		}
		_, owner, sig := initialBufferMethod(info, n, u.id.Name)
		if owner != proof.owner || sig == nil {
			return nil
		}
		switch u.id.Name {
		case "Bytes":
			bind, _ := top(n).(*ast.AssignStmt)
			if view != nil || n.Pos() <= grow.Pos() || len(n.Args) != 0 || sig.Params().Len() != 0 ||
				sig.Results().Len() != 1 || !goBytes(sig.Results().At(0).Type()) || bind == nil ||
				bind.Tok != token.DEFINE || len(bind.Lhs) != 1 || len(bind.Rhs) != 1 {
				return nil
			}
			id, _ := ast.Unparen(bind.Lhs[0]).(*ast.Ident)
			if id == nil || id.Name == "_" {
				return nil
			}
			v, _ = info.Defs[id].(*types.Var)
			if v == nil || !goBytes(v.Type()) {
				return nil
			}
			view = n
		case "Write":
			stmt, _ := top(n).(*ast.ExprStmt)
			if view == nil || n.Pos() <= view.Pos() || stmt == nil || len(n.Args) != 1 ||
				sig.Params().Len() != 1 || !goBytes(sig.Params().At(0).Type()) {
				return nil
			}
			convert, _ := ast.Unparen(n.Args[0]).(*ast.CallExpr)
			if convert == nil || convert.Ellipsis.IsValid() || len(convert.Args) != 1 ||
				!info.Types[convert.Fun].IsType() || !goBytes(info.TypeOf(convert)) {
				return nil
			}
			raw := info.Types[convert.Args[0]].Value
			if raw == nil || raw.Kind() != constant.String {
				return nil
			}
			size := int64(len(constant.StringVal(raw)))
			if size > proof.count-total {
				return nil
			}
			total += size
		case "Len":
			if view == nil || n.Pos() <= view.Pos() || len(n.Args) != 0 || sig.Params().Len() != 0 ||
				sig.Results().Len() != 1 || !types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) {
				return nil
			}
			reads[n] = true
		default:
			return nil
		}
	}
	if view == nil || len(reads) == 0 {
		return nil
	}
	var formats []*ast.CallExpr
	for n := range ast.Preorder(f.Body) {
		id, _ := n.(*ast.Ident)
		if id == nil || info.Uses[id] != v {
			continue
		}
		base := fixtureOuter(id, parents)
		slice, _ := parents[base].(*ast.SliceExpr)
		if slice == nil || slice.X != base || slice.Low != nil || slice.High == nil || slice.Max != nil || slice.Slice3 ||
			!goBytes(info.TypeOf(slice)) {
			return nil
		}
		high, _ := ast.Unparen(slice.High).(*ast.CallExpr)
		if !reads[high] {
			return nil
		}
		host := fixtureOuter(slice, parents)
		call, _ := parents[host].(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 2 || call.Args[1] != host || top(call) == nil {
			return nil
		}
		s, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if s == nil {
			return nil
		}
		pkgID, _ := ast.Unparen(s.X).(*ast.Ident)
		if pkgID == nil {
			return nil
		}
		binding, _ := info.Uses[pkgID].(*types.PkgName)
		fn, _ := info.Uses[s.Sel].(*types.Func)
		format := info.Types[call.Args[0]].Value
		if binding == nil || fn == nil || binding.Imported() != fn.Pkg() || fn.Pkg().Path() != "fmt" ||
			fn.Pkg().Scope().Lookup("Printf") != fn || format == nil || format.Kind() != constant.String ||
			constant.StringVal(format) != "%q" {
			return nil
		}
		delete(reads, high)
		formats = append(formats, call)
	}
	if len(formats) == 0 || len(reads) != 0 {
		return nil
	}
	return &initialBufferQuotedView{view: view, formats: formats}
}

func (c *Compiler) collectInitialByteBufferGrow(examples bool) {
	// Ordinary production is planned with the existing buffer passes.
	// External Examples have a separate pass after collectTestExamples
	// has registered their selected typed roots and output harness.
	// The aliased buffer runtime carries Go 1.26.3 heap-rounded spare
	// capacity. It is not the plain capacity-private Vec buffer model.
	if c.heapProfileName != heapMode || c.heapClasses == "" || c.pkgs["bytes"] != nil {
		return
	}
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, file := range p.Files {
			test := strings.HasSuffix(c.fs.PositionFor(file.Pos(), false).Filename, "_test.go")
			if test != examples {
				continue
			}
			for _, d := range file.Decls {
				f, _ := d.(*ast.FuncDecl)
				if f == nil {
					continue
				}
				fn, _ := p.Info.Defs[f.Name].(*types.Func)
				_, example := c.testExamples[fn]
				if examples && !example {
					continue
				}
				for call, plan := range planInitialByteBufferGrow(p.Info, f) {
					if c.initialByteBufferGrowCalls == nil {
						c.initialByteBufferGrowCalls = make(map[*ast.CallExpr]initialByteBufferGrow)
					}
					c.initialByteBufferGrowCalls[call] = plan
					c.usesByteBufferViews = true
					if examples {
						if view := initialByteBufferGrowExampleView(p.Info, f, call, plan); view != nil {
							if c.localTestBufferReads == nil {
								c.localTestBufferReads = make(map[*ast.CallExpr]bool)
								c.localTestBufferEquals = make(map[*ast.CallExpr]bool)
							}
							if c.initialByteBufferGrowQuotes == nil {
								c.initialByteBufferGrowQuotes = make(map[*ast.CallExpr]bool)
							}
							c.localTestBufferReads[view.view] = true
							for _, quote := range view.formats {
								c.initialByteBufferGrowQuotes[quote] = true
							}
						}
					}
				}
			}
		}
	}
}

const initialByteBufferGrowRuntime = `
impl BytesBuffer {
    pub(crate) fn grow_initial(&self, n: i64) {
        let want = usize::try_from(n).expect("proved small initial Buffer.Grow count");
        self.0.with_mut(|b| {
            debug_assert!(b.off == 0 && b.data.is_nil());
            let start = b.reserve_write(want);
            b.data = b.data.view(None, Some(start), None);
        });
    }
}
`
