package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// An original private addressable record may expose an embedded stock Buffer
// as its promoted Writer while implementing its own live Reader. The two
// methods and status share the same retained owner, not copied buffers.
type stockReadDataErrorOwner struct {
	pkg                      *Package
	named                    *types.Named
	pointer                  *types.Pointer
	spec                     *ast.TypeSpec
	zero                     *ast.DeclStmt
	initError                *ast.AssignStmt
	input                    *types.Var
	addr                     *ast.UnaryExpr
	field, buffer            *types.Var
	method                   *ast.FuncDecl
	receiver                 *types.Var
	underRead, underLen       *ast.CallExpr
	readError                *ast.SelectorExpr
	initEOF                  *ast.Ident
	branch                   *stockReadDataErrorTypeArm
}

type stockReadDataErrorTypeArm struct {
	statement   *ast.IfStmt
	bind        *ast.AssignStmt
	errReads    [2]*ast.SelectorExpr
	eof         *ast.Ident
}

func stockReadDataOwner(p *Package, file *ast.File, stock *types.TypeName, ioPkg *types.Package,
	unit *ast.FuncDecl, zero *ast.DeclStmt, v *types.Var, addr *ast.UnaryExpr,
) *stockReadDataErrorOwner {
	info := p.Info
	named, _ := v.Type().(*types.Named)
	if named == nil || named.Obj().Pkg() != p.Type || named.Obj().Parent() != p.Type.Scope() ||
		named.Obj().Exported() || named.TypeParams().Len() != 0 || len(unit.Body.List) != 3 {
		return nil
	}
	ptr, _ := info.TypeOf(addr).(*types.Pointer)
	if ptr == nil || !types.Identical(ptr.Elem(), named) || stockReadWriterIdent(p, addr.X) != v {
		return nil
	}
	layout, _ := named.Underlying().(*types.Struct)
	stockPtr := types.NewPointer(stock.Type())
	if layout == nil || layout.NumFields() != 2 || layout.Tag(0) != "" || layout.Tag(1) != "" ||
		layout.Field(0).Embedded() || layout.Field(0).Name() == "_" || !goError(layout.Field(0).Type()) ||
		!layout.Field(1).Embedded() || !types.Identical(layout.Field(1).Type(), stock.Type()) {
		return nil
	}
	m := types.NewMethodSet(ptr)
	orig := types.NewMethodSet(stockPtr)
	read, write, nativeRead, nativeLen, nativeWrite := m.Lookup(nil, "Read"), m.Lookup(nil, "Write"),
		orig.Lookup(nil, "Read"), orig.Lookup(nil, "Len"), orig.Lookup(nil, "Write")
	if read == nil || write == nil || nativeRead == nil || nativeLen == nil || nativeWrite == nil ||
		len(read.Index()) != 1 || read.Obj().Pkg() != p.Type ||
		len(write.Index()) != 2 || write.Index()[0] != 1 || write.Obj() != nativeWrite.Obj() {
		return nil
	}
	for _, name := range []string{"Reader", "Writer", "ReadWriter"} {
		t := stockCopyIface(ioPkg, name)
		if t == nil || !types.Implements(ptr, t) {
			return nil
		}
	}

	q := &stockReadDataErrorOwner{pkg: p, named: named, pointer: ptr, zero: zero, input: v,
		addr: addr, field: layout.Field(0), buffer: layout.Field(1)}
	for _, d := range file.Decls {
		switch d := d.(type) {
		case *ast.GenDecl:
			if d.Tok == token.TYPE && len(d.Specs) == 1 {
				s, _ := d.Specs[0].(*ast.TypeSpec)
				if s != nil && info.Defs[s.Name] == named.Obj() {
					q.spec = s
				}
			}
		case *ast.FuncDecl:
			if info.Defs[d.Name] == read.Obj() {
				q.method = d
			}
		}
	}
	if q.spec == nil || q.spec.Assign.IsValid() || q.method == nil || !q.checkRead(read.Obj(), nativeRead.Obj(), nativeLen.Obj()) {
		return nil
	}
	set, _ := unit.Body.List[1].(*ast.AssignStmt)
	if set == nil || set.Tok != token.ASSIGN || len(set.Lhs) != 1 || len(set.Rhs) != 1 ||
		q.fieldUse(set.Lhs[0], v, q.field, 0) == nil {
		return nil
	}
	q.initError = set
	if eof := q.stockEOF(ioPkg, set.Rhs[0]); eof != nil {
		q.initEOF = eof
	} else {
		format := stockCopyCall(set.Rhs[0])
		if format == nil || format.Ellipsis.IsValid() || len(format.Args) != 1 || !goError(info.TypeOf(format)) {
			return nil
		}
		member, _ := ast.Unparen(format.Fun).(*ast.SelectorExpr)
		if member == nil || info.Selections[member] != nil {
			return nil
		}
		pkg, _ := stockReadWriterIdent(p, member.X).(*types.PkgName)
		f, _ := info.Uses[member.Sel].(*types.Func)
		value := info.Types[format.Args[0]].Value
		// A constant percent-free error uses the actual ordinary fmt.Errorf
		// emitter and allocates one distinct error, without fmt dispatch.
		if pkg == nil || pkg.Imported() == nil || pkg.Imported().Path() != "fmt" ||
			f == nil || pkg.Imported().Scope().Lookup("Errorf") != f || !stockReadPlainError(value) {
			return nil
		}
	}
	return q
}

func (q *stockReadDataErrorOwner) fieldUse(x ast.Expr, recv, field *types.Var, index int) *ast.SelectorExpr {
	s, _ := ast.Unparen(x).(*ast.SelectorExpr)
	if s == nil || stockReadWriterIdent(q.pkg, s.X) != recv {
		return nil
	}
	pick := q.pkg.Info.Selections[s]
	if pick == nil || pick.Kind() != types.FieldVal || pick.Obj() != field ||
		len(pick.Index()) != 1 || pick.Index()[0] != index {
		return nil
	}
	return s
}

func (q *stockReadDataErrorOwner) stockBufferMethod(x ast.Expr, want types.Object, arity int) *ast.CallExpr {
	c := stockCopyCall(x)
	if c == nil || c.Ellipsis.IsValid() || len(c.Args) != arity {
		return nil
	}
	s, _ := ast.Unparen(c.Fun).(*ast.SelectorExpr)
	if s == nil || q.fieldUse(s.X, q.receiver, q.buffer, 1) == nil || !q.pkg.Info.Types[s.X].Addressable() {
		return nil
	}
	pick := q.pkg.Info.Selections[s]
	if pick == nil || pick.Kind() != types.MethodVal || pick.Obj() != want || len(pick.Index()) != 1 {
		return nil
	}
	return c
}

func (q *stockReadDataErrorOwner) checkRead(method, nativeRead, nativeLen types.Object) bool {
	p := q.pkg
	sig, _ := method.Type().(*types.Signature)
	f := q.method
	if f.Body == nil || len(f.Body.List) != 3 || sig == nil || sig.Recv() == nil ||
		!types.Identical(sig.Recv().Type(), q.pointer) || sig.Variadic() ||
		sig.Params().Len() != 1 || !goBytes(sig.Params().At(0).Type()) || sig.Results().Len() != 2 ||
		!types.Identical(sig.Results().At(0).Type(), types.Typ[types.Int]) || !goError(sig.Results().At(1).Type()) {
		return false
	}
	q.receiver = sig.Recv()
	count, status := sig.Results().At(0), sig.Results().At(1)
	seq, _ := f.Body.List[0].(*ast.AssignStmt)
	branch, _ := f.Body.List[1].(*ast.IfStmt)
	ret, _ := f.Body.List[2].(*ast.ReturnStmt)
	if seq == nil || seq.Tok != token.ASSIGN || len(seq.Lhs) != 2 || len(seq.Rhs) != 1 ||
		stockReadWriterIdent(p, seq.Lhs[0]) != count || stockReadWriterIdent(p, seq.Lhs[1]) != status ||
		branch == nil || branch.Init != nil || branch.Else != nil || len(branch.Body.List) != 1 ||
		ret == nil || len(ret.Results) != 0 {
		return false
	}
	q.underRead = q.stockBufferMethod(seq.Rhs[0], nativeRead, 1)
	if q.underRead == nil || stockReadWriterIdent(p, q.underRead.Args[0]) != sig.Params().At(0) {
		return false
	}
	all := stockReadDataBin(branch.Cond, token.LAND)
	if all == nil {
		return false
	}
	left, noError := stockReadDataBin(all.X, token.LAND), stockReadDataBin(all.Y, token.EQL)
	if left == nil || noError == nil || stockReadWriterIdent(p, noError.X) != status ||
		stockReadWriterIdent(p, noError.Y) != types.Universe.Lookup("nil") {
		return false
	}
	positive, empty := stockReadDataBin(left.X, token.GTR), stockReadDataBin(left.Y, token.EQL)
	if positive == nil || empty == nil || stockReadWriterIdent(p, positive.X) != count ||
		!stockReadDataZero(p, positive.Y) || !stockReadDataZero(p, empty.Y) {
		return false
	}
	q.underLen = q.stockBufferMethod(empty.X, nativeLen, 0)
	set, _ := branch.Body.List[0].(*ast.AssignStmt)
	if q.underLen == nil || set == nil || set.Tok != token.ASSIGN ||
		len(set.Lhs) != 1 || len(set.Rhs) != 1 || stockReadWriterIdent(p, set.Lhs[0]) != status {
		return false
	}
	q.readError = q.fieldUse(set.Rhs[0], q.receiver, q.field, 0)
	return q.readError != nil
}

func (q *stockReadDataErrorOwner) stockEOF(ioPkg *types.Package, e ast.Expr) *ast.Ident {
	id, _ := ast.Unparen(e).(*ast.Ident)
	if id != nil && q.pkg.Info.Uses[id] == ioPkg.Scope().Lookup("EOF") && goError(q.pkg.Info.TypeOf(id)) {
		return id
	}
	return nil
}

func (q *stockReadDataErrorOwner) typeArm(ioPkg *types.Package, s *ast.IfStmt, formal *types.Var) *stockReadDataErrorTypeArm {
	p := q.pkg
	as, _ := s.Init.(*ast.AssignStmt)
	if as == nil || as.Tok != token.DEFINE || len(as.Lhs) != 2 || len(as.Rhs) != 1 ||
		s.Else != nil || len(s.Body.List) != 1 {
		return nil
	}
	x, _ := ast.Unparen(as.Rhs[0]).(*ast.TypeAssertExpr)
	h, _ := stockReadWriterIdent(p, as.Lhs[0]).(*types.Var)
	ok, _ := stockReadWriterIdent(p, as.Lhs[1]).(*types.Var)
	if h == nil || ok == nil || x == nil || x.Type == nil || !types.Identical(h.Type(), q.pointer) ||
		!types.Identical(p.Info.TypeOf(x.Type), q.pointer) || stockReadWriterIdent(p, x.X) != formal {
		return nil
	}
	short := stockReadDataBin(s.Cond, token.LAND)
	if short == nil || stockReadWriterIdent(p, short.X) != ok || ok.Type() != types.Typ[types.Bool] {
		return nil
	}
	nonEOF := stockReadDataBin(short.Y, token.NEQ)
	if nonEOF == nil {
		return nil
	}
	first, eof := q.fieldUse(nonEOF.X, h, q.field, 0), q.stockEOF(ioPkg, nonEOF.Y)
	set, _ := s.Body.List[0].(*ast.AssignStmt)
	if first == nil || eof == nil || set == nil || set.Tok != token.ASSIGN || len(set.Lhs) != 1 || len(set.Rhs) != 1 {
		return nil
	}
	target, _ := stockReadWriterIdent(p, set.Lhs[0]).(*types.Var)
	last := q.fieldUse(set.Rhs[0], h, q.field, 0)
	if target == nil || !goError(target.Type()) || target.Pkg() != p.Type ||
		target.Parent() == p.Type.Scope() || last == nil {
		return nil
	}
	return &stockReadDataErrorTypeArm{statement: s, bind: as,
		errReads: [2]*ast.SelectorExpr{first, last}, eof: eof}
}

func stockReadDataBin(e ast.Expr, op token.Token) *ast.BinaryExpr {
	b, _ := ast.Unparen(e).(*ast.BinaryExpr)
	if b == nil || b.Op != op {
		return nil
	}
	return b
}

func stockReadDataZero(p *Package, e ast.Expr) bool {
	v := p.Info.Types[e].Value
	return v != nil && v.Kind() == constant.Int && constant.Sign(v) == 0
}

func stockReadPlainError(v constant.Value) bool {
	return v != nil && v.Kind() == constant.String && !strings.Contains(constant.StringVal(v), "%")
}
