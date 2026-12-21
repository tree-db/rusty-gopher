package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

const lexicalTestByteRecordFeature = "lexical test byte-slice record"

// This is an ordinary value representation for private test-local rows,
// not Go fmt, interface dispatch, or address/escape support. Slice::Clone
// copies its header while retaining the shared backing and bounds.
func lexicalTestRecordHead(p *Package, s *ast.TypeSpec) (*types.Named, *types.Struct) {
	if s.Assign.IsValid() || s.TypeParams != nil {
		return nil, nil
	}
	if _, ok := s.Type.(*ast.StructType); !ok {
		return nil, nil
	}
	o, _ := p.Info.Defs[s.Name].(*types.TypeName)
	if o == nil || o.Pkg() != p.Type || o.Parent() == p.Type.Scope() {
		return nil, nil
	}
	n, _ := o.Type().(*types.Named)
	if n == nil || types.NewMethodSet(types.NewPointer(n)).Len() != 0 {
		return nil, nil
	}
	r, _ := n.Underlying().(*types.Struct)
	if r == nil || r.NumFields() == 0 || r.NumFields() > 16 {
		return nil, nil
	}
	return n, r
}

func lexicalTestByteRecordShape(p *Package, s *ast.TypeSpec) (*types.Named, *types.Struct) {
	n, r := lexicalTestRecordHead(p, s)
	if n == nil {
		return nil, nil
	}
	hasSlice := false
	for i := 0; i < r.NumFields(); i++ {
		f := r.Field(i)
		if f.Name() == "_" || f.Embedded() || r.Tag(i) != "" {
			return nil, nil
		}
		if goBytes(f.Type()) { // only exact unnamed []byte
			hasSlice = true
		} else if testPrintScalar(f.Type()) == nil {
			return nil, nil
		}
	}
	if !hasSlice {
		return nil, nil
	}
	return n, r
}

// An exact ordinary pointer handle can be copied in a private row without
// copying its pointee. Unlike the byte-row path, only an immediate scalar
// receiver call can project that handle back out of the test-local row.
func (c *Compiler) lexicalTestPointerRecordShape(p *Package, s *ast.TypeSpec) (*types.Named, *types.Struct) {
	n, r := lexicalTestRecordHead(p, s)
	if n == nil {
		return nil, nil
	}
	e := Emitter{c: c, p: p}
	pointers := 0
	for i := 0; i < r.NumFields(); i++ {
		f := r.Field(i)
		if f.Name() == "_" || f.Embedded() || r.Tag(i) != "" {
			return nil, nil
		}
		if testPrintScalar(f.Type()) != nil {
			continue
		}
		decl := e.ptrElem(f.Type())
		if decl == nil || decl.Obj().Pkg() != p.Type || e.recursivePointer(f.Type()) != nil {
			return nil, nil
		}
		if _, ok := decl.Underlying().(*types.Struct); !ok {
			return nil, nil
		}
		pointers++
	}
	if pointers != 1 {
		return nil, nil
	}
	return n, r
}

func (c *Compiler) collectLexicalTestByteRecords() {
	for _, key := range c.keys() {
		p := c.pkgs[key]
		for _, source := range p.Files {
			f := c.fs.File(source.Pos())
			if f == nil || !strings.HasSuffix(f.Name(), "_test.go") {
				continue
			}
			for _, d := range source.Decls {
				root, ok := d.(*ast.FuncDecl)
				if !ok || root.Body == nil || !goTestSyntax(root, "T") || !testingParam(p, root, "T") {
					continue
				}
				fn, _ := p.Info.Defs[root.Name].(*types.Func)
				if !c.testRoots[fn] {
					continue
				}
				up := parentNodes(root.Body)
				for _, s := range root.Body.List {
					ds, _ := s.(*ast.DeclStmt)
					if ds == nil {
						continue
					}
					g, _ := ds.Decl.(*ast.GenDecl)
					if g == nil || g.Tok != token.TYPE || len(g.Specs) != 1 {
						continue
					}
					spec := g.Specs[0].(*ast.TypeSpec)
					n, r := lexicalTestByteRecordShape(p, spec)
					pointerRow := false
					if n == nil {
						n, r = c.lexicalTestPointerRecordShape(p, spec)
						pointerRow = n != nil
					}
					if n == nil || !(testByteRecordUse{c, p, n, up, pointerRow}).closed(root.Body) {
						continue
					}
					if c.lexicalTestByteRecords == nil {
						c.lexicalTestByteRecords = map[*types.Named]*types.Struct{}
					}
					c.lexicalTestByteRecords[n] = r
				}
			}
		}
	}
}

type testByteRecordUse struct {
	c          *Compiler
	p          *Package
	row        *types.Named
	up         map[ast.Node]ast.Node
	pointerRow bool
}

func (b testByteRecordUse) rowType(t types.Type) bool {
	return t != nil && types.Identical(t, b.row)
}
func (b testByteRecordUse) sliceType(t types.Type) bool {
	s, ok := t.(*types.Slice)
	return ok && b.rowType(s.Elem())
}
func (b testByteRecordUse) valueType(t types.Type) bool {
	return b.rowType(t) || b.sliceType(t)
}
func (b testByteRecordUse) builtin(x ast.Expr, names ...string) bool {
	id, ok := ast.Unparen(x).(*ast.Ident)
	if !ok {
		return false
	}
	f, _ := b.p.Info.ObjectOf(id).(*types.Builtin)
	if f == nil {
		return false
	}
	for _, n := range names {
		if f == types.Universe.Lookup(n) {
			return true
		}
	}
	return false
}
func (b testByteRecordUse) nilValue(x ast.Expr) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id != nil && b.p.Info.ObjectOf(id) == types.Universe.Lookup("nil")
}

func (b testByteRecordUse) stockSort(n *ast.CallExpr) bool {
	if n == nil || len(n.Args) != 2 || n.Ellipsis.IsValid() || !b.sliceType(b.p.Info.TypeOf(n.Args[0])) {
		return false
	}
	f := b.c.standardImportedFunc(b.p, n)
	return f != nil && f.Pkg().Path() == "sort" && f.Pkg().Scope().Lookup("Slice") == f
}

func (b testByteRecordUse) captureOK(x ast.Expr) bool {
	for p := b.up[x]; p != nil; p = b.up[p] {
		if f, ok := p.(*ast.FuncLit); ok {
			if b.pointerRow {
				return false
			}
			// A separate adapter must still prove/emit this exact
			// call. Here we only reserve its storage shape.
			outer := fixtureOuter(f, b.up)
			n, _ := b.up[outer].(*ast.CallExpr)
			if !b.stockSort(n) || n.Args[1] != outer {
				return false
			}
		}
	}
	return true
}

func (b testByteRecordUse) typeUse(x ast.Expr) bool {
	x = fixtureOuter(x, b.up)
	if s, ok := b.up[x].(*ast.ArrayType); ok {
		if s.Len != nil || s.Elt != x {
			return false
		}
		x = fixtureOuter(s, b.up)
	}
	switch n := b.up[x].(type) {
	case *ast.CompositeLit:
		return n.Type == x
	case *ast.ValueSpec:
		return n.Type == x
	case *ast.CallExpr:
		if len(n.Args) == 0 || !b.sliceType(b.p.Info.TypeOf(x)) {
			return false
		}
		if n.Args[0] == x && b.builtin(n.Fun, "make") {
			return true
		}
		return n.Fun == x && len(n.Args) == 1 && b.p.Info.Types[x].IsType() && b.nilValue(n.Args[0])
	}
	return false
}

func (b testByteRecordUse) valueUse(x ast.Expr) bool {
	x = fixtureOuter(x, b.up)
	if !b.captureOK(x) {
		return false
	}
	switch n := b.up[x].(type) {
	case *ast.SelectorExpr:
		s := b.p.Info.Selections[n]
		return n.X == x && s != nil && s.Kind() == types.FieldVal && !s.Indirect() && len(s.Index()) == 1
	case *ast.IndexExpr:
		return n.X == x
	case *ast.SliceExpr:
		return n.X == x
	case *ast.RangeStmt:
		return n.X == x || n.Value == x
	case *ast.AssignStmt:
		for i, rhs := range n.Rhs {
			if rhs == x {
				if len(n.Lhs) != len(n.Rhs) {
					return false
				}
				lhs := n.Lhs[i]
				if id, ok := ast.Unparen(lhs).(*ast.Ident); ok && id.Name == "_" {
					return true
				}
				t := b.p.Info.TypeOf(lhs)
				return t != nil && types.Identical(t, b.p.Info.TypeOf(x))
			}
		}
		for _, lhs := range n.Lhs {
			if lhs == x {
				_, id := ast.Unparen(x).(*ast.Ident)
				_, idx := ast.Unparen(x).(*ast.IndexExpr)
				return id || idx
			}
		}
	case *ast.ValueSpec:
		for i, rhs := range n.Values {
			if rhs == x {
				if len(n.Names) != len(n.Values) {
					return false
				}
				o := b.p.Info.ObjectOf(n.Names[i])
				return o != nil && types.Identical(o.Type(), b.p.Info.TypeOf(x))
			}
		}
		for _, id := range n.Names {
			if id == x {
				return true
			}
		}
	case *ast.CallExpr:
		return b.builtin(n.Fun, "append", "len", "cap") || b.stockSort(n) && n.Args[0] == x
	case *ast.CompositeLit:
		return b.sliceType(b.p.Info.TypeOf(n)) && b.rowType(b.p.Info.TypeOf(x))
	case *ast.BinaryExpr:
		return (n.Op == token.EQL || n.Op == token.NEQ) &&
			(n.X == x && b.nilValue(n.Y) || n.Y == x && b.nilValue(n.X))
	}
	return false
}

func (b testByteRecordUse) rootedInStorage(x ast.Expr) bool {
	for x != nil {
		if b.valueType(b.p.Info.TypeOf(x)) {
			return true
		}
		switch t := ast.Unparen(x).(type) {
		case *ast.SelectorExpr:
			x = t.X
		case *ast.IndexExpr:
			x = t.X
		case *ast.SliceExpr:
			x = t.X
		default:
			return false
		}
	}
	return false
}

func (b testByteRecordUse) pointerProjection(s *ast.SelectorExpr) bool {
	ptr, ok := b.p.Info.TypeOf(s).(*types.Pointer)
	if !ok || !b.rowType(b.p.Info.TypeOf(s.X)) {
		return true
	}
	access := fixtureOuter(s, b.up)
	method, ok := b.up[access].(*ast.SelectorExpr)
	if !ok || method.X != access || !b.captureOK(access) {
		return false
	}
	sel := b.p.Info.Selections[method]
	if sel == nil || sel.Kind() != types.MethodVal || len(sel.Index()) != 1 || !types.Identical(sel.Recv(), ptr) {
		return false
	}
	fn, _ := sel.Obj().(*types.Func)
	if fn == nil || fn.Pkg() != b.p.Type {
		return false
	}
	sig := fn.Type().(*types.Signature)
	if !types.Identical(sig.Recv().Type(), ptr) || sig.Variadic() ||
		sig.Results().Len() != 1 || testPrintScalar(sig.Results().At(0).Type()) == nil {
		return false
	}
	for i := 0; i < sig.Params().Len(); i++ {
		if testPrintScalar(sig.Params().At(i).Type()) == nil {
			return false
		}
	}
	slot := fixtureOuter(method, b.up)
	call, ok := b.up[slot].(*ast.CallExpr)
	return ok && call.Fun == slot && !call.Ellipsis.IsValid()
}

func (b testByteRecordUse) closed(root *ast.BlockStmt) bool {
	valid := true
	ast.Inspect(root, func(n ast.Node) bool {
		if !valid {
			return false
		}
		x, ok := n.(ast.Expr)
		if !ok {
			return true
		}
		if id, ok := x.(*ast.Ident); ok && b.p.Info.ObjectOf(id) == b.row.Obj() {
			valid = b.p.Info.Defs[id] == b.row.Obj() || b.typeUse(id)
			return valid
		}
		if sel, ok := x.(*ast.SelectorExpr); ok && b.pointerRow && !b.pointerProjection(sel) {
			valid = false
			return false
		}
		if addr, ok := x.(*ast.UnaryExpr); ok && addr.Op == token.AND && b.rootedInStorage(addr.X) {
			valid = false
			return false
		}
		if _, paren := x.(*ast.ParenExpr); !paren && !b.nilValue(x) && !b.p.Info.Types[x].IsType() && b.valueType(b.p.Info.TypeOf(x)) {
			valid = b.valueUse(x)
		}
		return valid
	})
	return valid
}

// An explicit conversion of the predeclared nil has the same header as
// an implicit nil assigned to this already admitted slice type. In
// particular, no allocated empty backing may be introduced by conversion.
func (e Emitter) lexicalTestNilRecordSlice(n *ast.CallExpr) string {
	if !e.test || len(n.Args) != 1 || !e.p.Info.Types[n.Fun].IsType() || n.Ellipsis.IsValid() || !e.nilLiteral(n.Args[0]) {
		return ""
	}
	dst, _ := e.p.Info.TypeOf(n).(*types.Slice)
	if dst == nil {
		return ""
	}
	row, _ := dst.Elem().(*types.Named)
	if e.c.lexicalTestByteRecords[row] == nil {
		return ""
	}
	return e.eval(n.Args[0], dst)
}
