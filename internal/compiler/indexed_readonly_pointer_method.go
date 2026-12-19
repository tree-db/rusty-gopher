package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

const indexedReadonlyPointerFeature = "indexed read-only pointer receiver"

type indexedReadonlyPointerSite struct {
	index *ast.IndexExpr
}

func indexedReadonlyRecord(t types.Type, p *Package) *types.Named {
	n, _ := types.Unalias(t).(*types.Named)
	if n == nil || n.Obj().Pkg() != p.Type || n.Obj().Parent() != p.Type.Scope() ||
		n.TypeParams().Len() != 0 || n.TypeArgs().Len() != 0 {
		return nil
	}
	st, _ := n.Underlying().(*types.Struct)
	if st == nil {
		return nil
	}
	for i := 0; i < st.NumFields(); i++ {
		f := st.Field(i)
		t := types.Unalias(f.Type())
		if q, ok := t.(*types.Slice); ok {
			t = types.Unalias(q.Elem())
		}
		if f.Embedded() || f.Name() == "_" || st.Tag(i) != "" || !genericScalar(t) {
			return nil
		}
	}
	return n
}

func indexedReadonlyMethod(p *Package, d *ast.FuncDecl) (*types.Func, *types.Named) {
	if d.Recv == nil || d.Body == nil || len(d.Body.List) != 1 {
		return nil, nil
	}
	f, _ := p.Info.Defs[d.Name].(*types.Func)
	if f == nil || f.Pkg() != p.Type {
		return nil, nil
	}
	s := f.Type().(*types.Signature)
	if s.Recv() == nil || s.Variadic() || s.Params().Len() != 0 || s.Results().Len() != 1 ||
		s.Results().At(0).Name() != "" || !types.Identical(s.Results().At(0).Type(), types.Typ[types.Bool]) {
		return nil, nil
	}
	ptr, _ := types.Unalias(s.Recv().Type()).(*types.Pointer)
	if ptr == nil {
		return nil, nil
	}
	r := indexedReadonlyRecord(ptr.Elem(), p)
	ret, _ := d.Body.List[0].(*ast.ReturnStmt)
	if r == nil || ret == nil || len(ret.Results) != 1 {
		return nil, nil
	}
	field := func(x ast.Expr) types.Type {
		sel, _ := ast.Unparen(x).(*ast.SelectorExpr)
		if sel == nil {
			return nil
		}
		base, _ := ast.Unparen(sel.X).(*ast.Ident)
		q := p.Info.Selections[sel]
		if base == nil || p.Info.Uses[base] != s.Recv() || q == nil ||
			q.Kind() != types.FieldVal || !q.Indirect() || len(q.Index()) != 1 {
			return nil
		}
		st := r.Underlying().(*types.Struct)
		if st.Field(q.Index()[0]) != q.Obj() {
			return nil
		}
		return types.Unalias(q.Obj().Type())
	}
	integer := func(x ast.Expr) bool {
		x = ast.Unparen(x)
		tv := p.Info.Types[x]
		if tv.Value != nil && tv.Value.Kind() == constant.Int &&
			(types.Identical(tv.Type, types.Typ[types.Int]) || types.Identical(tv.Type, types.Typ[types.UntypedInt])) {
			return true
		}
		if types.Identical(field(x), types.Typ[types.Int]) {
			return true
		}
		call, _ := x.(*ast.CallExpr)
		if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
			return false
		}
		id, _ := call.Fun.(*ast.Ident)
		if id == nil || p.Info.Uses[id] != types.Universe.Lookup("len") {
			return false
		}
		t := field(call.Args[0])
		_, slice := t.(*types.Slice)
		return slice || types.Identical(t, types.Typ[types.String])
	}
	var boolean func(ast.Expr) bool
	boolean = func(x ast.Expr) bool {
		x = ast.Unparen(x)
		if v := p.Info.Types[x].Value; v != nil && v.Kind() == constant.Bool {
			return true
		}
		if types.Identical(field(x), types.Typ[types.Bool]) {
			return true
		}
		switch n := x.(type) {
		case *ast.UnaryExpr:
			return n.Op == token.NOT && boolean(n.X)
		case *ast.BinaryExpr:
			switch n.Op {
			case token.LAND, token.LOR:
				return boolean(n.X) && boolean(n.Y)
			case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
				return integer(n.X) && integer(n.Y)
			}
		}
		return false
	}
	if !boolean(ret.Results[0]) {
		return nil, nil
	}
	return f, r
}

func (c *Compiler) collectIndexedReadonlyPointers() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		if p.ForTest != "" || c.testOnly[key] {
			continue
		}
		var ordinary []*ast.FuncDecl
		methods := map[*types.Func]*types.Named{}
		for _, file := range p.Files {
			phys := c.fs.File(file.Pos())
			if phys == nil || strings.HasSuffix(phys.Name(), "_test.go") {
				continue
			}
			for _, decl := range file.Decls {
				f, _ := decl.(*ast.FuncDecl)
				if f == nil || f.Body == nil || f.Name.Name == "init" || f.Type.TypeParams != nil {
					continue
				}
				if f.Recv == nil {
					ordinary = append(ordinary, f)
				} else if obj, row := indexedReadonlyMethod(p, f); obj != nil {
					methods[obj] = row
				}
			}
		}
		if len(methods) == 0 {
			continue
		}
		for _, f := range ordinary {
			ast.Inspect(f.Body, func(n ast.Node) bool {
				switch n.(type) {
				case *ast.FuncLit, *ast.GoStmt, *ast.DeferStmt:
					return false
				}
				if x, ok := n.(ast.Expr); ok {
					tv := p.Info.Types[x]
					if tv.IsType() || tv.Value != nil {
						return false
					}
				}
				call, ok := n.(*ast.CallExpr)
				if !ok || call.Ellipsis.IsValid() || len(call.Args) != 0 {
					return true
				}
				sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
				m := p.Info.Selections[sel]
				if m == nil || m.Kind() != types.MethodVal || len(m.Index()) != 1 {
					return true
				}
				fn, _ := m.Obj().(*types.Func)
				row := methods[fn]
				index, _ := ast.Unparen(sel.X).(*ast.IndexExpr)
				if row == nil || index == nil || !p.Info.Types[index].Addressable() ||
					!indexedRecordLocal(p, index.X, nil) || !indexedRecordBound(p, index.Index) {
					return true
				}
				slice, _ := types.Unalias(p.Info.TypeOf(index.X)).(*types.Slice)
				if slice == nil || !types.Identical(slice.Elem(), row) || !types.Identical(m.Recv(), row) {
					return true
				}
				if c.indexedReadonlyPointers == nil {
					c.indexedReadonlyPointers = map[*ast.CallExpr]indexedReadonlyPointerSite{}
				}
				c.indexedReadonlyPointers[call] = indexedReadonlyPointerSite{index}
				return true
			})
		}
	}
}

func (e Emitter) indexedReadonlyPointerHost(call *ast.CallExpr, p indexedReadonlyPointerSite) string {
	if e.genericName != "" || e.test || e.c.stdlibCallAudit != nil ||
		e.slotVar(p.index.X) != nil || e.slotVar(p.index.Index) != nil {
		e.reject(call, indexedReadonlyPointerFeature+" requires unaddressed ordinary production operands")
	}
	e.c.usesPtr = true
	// The original slice bounds check precedes the actual method body.
	// The body cannot distinguish a shallow row snapshot from the
	// original address: it cannot expose, compare, mutate or escape it.
	return "crate::go_ptr::Ptr::new(" + e.eval(p.index, nil) + ")"
}
