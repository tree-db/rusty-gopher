package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
	"unicode/utf8"
)

// Closed, source-shaped private slice assertion. This is a prepared body
// for a concrete int specialization, not admission of arbitrary generic
// tests or a replacement for the actual producer's slice return values.
type preparedRecursiveOuterSliceAssertion struct {
	p *Package
	file *ast.File
	decl *ast.FuncDecl
	fn *types.Func
	handle, got, want *types.Var
	lengthDiagnostic, valueDiagnostic string
}

func sameOuterAssertionIdent(p *Package, x ast.Expr, v *types.Var) bool {
	id, _ := ast.Unparen(x).(*ast.Ident)
	return id != nil && v != nil && p.Info.Uses[id] == v
}

func recursiveOuterAssertionTestHelper(p *Package, call *ast.CallExpr, handle *types.Var) bool {
	if call == nil || len(call.Args) != 0 || call.Ellipsis.IsValid() {
		return false
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || !sameOuterAssertionIdent(p, sel.X, handle) {
		return false
	}
	pick := p.Info.Selections[sel]
	if pick == nil || pick.Kind() != types.MethodVal || !standardTestT(pick.Recv()) {
		return false
	}
	f, _ := pick.Obj().(*types.Func)
	if f == nil || f.Name() != "Helper" || f.Pkg() == nil || f.Pkg().Path() != "testing" {
		return false
	}
	sig, _ := f.Type().(*types.Signature)
	if sig == nil || sig.Recv() == nil || sig.Variadic() || sig.Params().Len() != 0 || sig.Results().Len() != 0 {
		return false
	}
	index := pick.Index()
	if len(index) == 1 {
		return types.Identical(sig.Recv().Type(), pick.Recv())
	}
	ptr, _ := types.Unalias(pick.Recv()).(*types.Pointer)
	if len(index) != 2 || ptr == nil {
		return false
	}
	n, _ := types.Unalias(ptr.Elem()).(*types.Named)
	if n == nil || n.Obj().Pkg() != f.Pkg() {
		return false
	}
	st, _ := n.Underlying().(*types.Struct)
	if st == nil || index[0] < 0 || index[0] >= st.NumFields() {
		return false
	}
	field := st.Field(index[0])
	common, _ := types.Unalias(field.Type()).(*types.Named)
	return field.Embedded() && field.Name() == "common" && common != nil &&
		common.Obj().Pkg() == f.Pkg() && common.Obj().Name() == "common" &&
		types.Identical(sig.Recv().Type(), types.NewPointer(common))
}

func recursiveOuterAssertionLen(p *Package, x ast.Expr, v *types.Var) bool {
	call, _ := ast.Unparen(x).(*ast.CallExpr)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 1 {
		return false
	}
	id, _ := call.Fun.(*ast.Ident)
	return id != nil && p.Info.Uses[id] == types.Universe.Lookup("len") &&
		sameOuterAssertionIdent(p, call.Args[0], v) && p.Info.TypeOf(call) == types.Typ[types.Int]
}

// Both diagnostics read the original two slice headers only after the
// comparison. Format text and operand order are taken from the real
// typed Errorf; only the ordinary two %v slice observations are admitted.
func recursiveOuterAssertionDiagnostic(p *Package, raw ast.Stmt, handle, got, want *types.Var) string {
	call := recursiveOuterExprCall(raw)
	if call == nil || call.Ellipsis.IsValid() || len(call.Args) != 3 ||
		!sameOuterAssertionIdent(p, call.Args[1], got) || !sameOuterAssertionIdent(p, call.Args[2], want) {
		return ""
	}
	sel, _ := ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel == nil || !sameOuterAssertionIdent(p, sel.X, handle) ||
		!recursiveOuterReadPairTestDiagnostic(p.Info.Selections[sel]) ||
		p.Info.Selections[sel].Obj().Name() != "Errorf" {
		return ""
	}
	tv := p.Info.Types[ast.Unparen(call.Args[0])]
	if tv.Value == nil || tv.Value.Kind() != constant.String {
		return ""
	}
	format := constant.StringVal(tv.Value)
	if len(format) > 1024 || !utf8.ValidString(format) {
		return ""
	}
	var out strings.Builder
	out.WriteString("let mut _g_text = Vec::<u8>::new(); ")
	at, arg := 0, 0
	for i:=0; i<len(format); i++ {
		if format[i] != '%' { continue }
		if i+1 >= len(format) { return "" }
		if i > at { fmt.Fprintf(&out, "_g_text.extend_from_slice(%s); ", rustByteLiteral(format[at:i])) }
		i++
		switch format[i] {
		case '%':
			out.WriteString("_g_text.push(37); ")
		case 'v':
			if arg > 1 { return "" }
			operand := "_g_got"
			if arg == 1 { operand = "_g_want" }
			fmt.Fprintf(&out, "crate::go_slice::append_print_ints(&mut _g_text, &%s); ", operand)
			arg++
		default:
			return ""
		}
		at=i+1
	}
	if arg != 2 { return "" }
	if at<len(format) { fmt.Fprintf(&out, "_g_text.extend_from_slice(%s); ", rustByteLiteral(format[at:])) }
	out.WriteString("_g_child.set(true); eprintln!(\"{}\",String::from_utf8_lossy(&_g_text)); return;")
	return out.String()
}

func (q *preparedRecursiveOuterSliceAssertion) conditionalDiagnostic(raw ast.Stmt, check func(ast.Expr) bool) string {
	if raw == nil { return "" }
	stmt, _ := raw.(*ast.IfStmt)
	if stmt == nil || stmt.Init != nil || stmt.Else != nil || stmt.Body == nil ||
		len(stmt.Body.List)!=2 || !check(stmt.Cond) { return "" }
	ret, _ := stmt.Body.List[1].(*ast.ReturnStmt)
	if ret == nil || len(ret.Results) != 0 { return "" }
	return recursiveOuterAssertionDiagnostic(q.p,stmt.Body.List[0],q.handle,q.got,q.want)
}

func prepareRecursiveOuterSliceAssertion(p *Package, file *ast.File, d *ast.FuncDecl) *preparedRecursiveOuterSliceAssertion {
	if p==nil||p.Info==nil||p.Type==nil||file==nil||d==nil||d.Recv!=nil||d.Body==nil||
		d.Name==nil||d.Name.IsExported()||d.Name.Name=="_"||len(d.Body.List)!=3 {return nil}
	present:=false
	for _, item:=range file.Decls {present=present||item==d}
	if !present {return nil}
	f,_:=p.Info.Defs[d.Name].(*types.Func)
	if f==nil||f.Pkg()!=p.Type||f.Parent()!=p.Type.Scope(){return nil}
	sig,_:=f.Type().(*types.Signature)
	if sig==nil||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=1||sig.Params().Len()!=3||sig.Results().Len()!=0 {return nil}
	tp:=sig.TypeParams().At(0)
	if !types.Identical(tp.Constraint(),types.Universe.Lookup("comparable").Type()) {return nil}
	h,got,want:=sig.Params().At(0),sig.Params().At(1),sig.Params().At(2)
	if !standardTestT(h.Type())||!types.Identical(got.Type(),types.NewSlice(tp))||
		!types.Identical(want.Type(),types.NewSlice(tp))||h.Name()=="_"||got.Name()=="_"||want.Name()=="_" {return nil}
	if !recursiveOuterAssertionTestHelper(p,recursiveOuterExprCall(d.Body.List[0]),h){return nil}
	q:=&preparedRecursiveOuterSliceAssertion{p:p,file:file,decl:d,fn:f,handle:h,got:got,want:want}
	q.lengthDiagnostic=q.conditionalDiagnostic(d.Body.List[1],func(expr ast.Expr)bool{
		cmp,_:=ast.Unparen(expr).(*ast.BinaryExpr)
		return cmp!=nil&&cmp.Op==token.NEQ&&recursiveOuterAssertionLen(p,cmp.X,got)&&recursiveOuterAssertionLen(p,cmp.Y,want)
	})
	r,_:=d.Body.List[2].(*ast.RangeStmt)
	if q.lengthDiagnostic==""||r==nil||r.Tok!=token.DEFINE||r.Body==nil||len(r.Body.List)!=1||
		!sameOuterAssertionIdent(p,r.X,got){return nil}
	k,_:=ast.Unparen(r.Key).(*ast.Ident)
	v,_:=ast.Unparen(r.Value).(*ast.Ident)
	index,_:=p.Info.Defs[k].(*types.Var)
	item,_:=p.Info.Defs[v].(*types.Var)
	if index==nil||item==nil||index.Name()=="_"||item.Name()=="_"||
		index.Type()!=types.Typ[types.Int]||!types.Identical(item.Type(),tp){return nil}
	q.valueDiagnostic=q.conditionalDiagnostic(r.Body.List[0],func(expr ast.Expr)bool{
		cmp,_:=ast.Unparen(expr).(*ast.BinaryExpr)
		if cmp==nil||cmp.Op!=token.NEQ||!sameOuterAssertionIdent(p,cmp.X,item){return false}
		at,_:=ast.Unparen(cmp.Y).(*ast.IndexExpr)
		return at!=nil&&sameOuterAssertionIdent(p,at.X,want)&&sameOuterAssertionIdent(p,at.Index,index)&&
			types.Identical(p.Info.TypeOf(at),tp)
	})
	if q.valueDiagnostic==""{return nil}
	return q
}

// A caller still needs its own prepared physical synchronous child,
// exact got/want operands and full factory/helper-use census. The
// checker below proves only direct concrete function identity/arity.
func (q *preparedRecursiveOuterSliceAssertion) concreteCaller(call *ast.CallExpr) *ast.Ident {
	if q==nil||call==nil||q.p==nil||q.p.Info==nil||q.file==nil||call.Ellipsis.IsValid()||len(call.Args)!=3||
		call.Pos()<q.file.Pos()||call.End()>q.file.End(){return nil}
	id,_:=ast.Unparen(call.Fun).(*ast.Ident)
	if id==nil||q.p.Info.Uses[id]!=q.fn{return nil}
	inst,ok:=q.p.Info.Instances[id]
	sig,_:=inst.Type.(*types.Signature)
	if !ok||inst.TypeArgs.Len()!=1||!types.Identical(inst.TypeArgs.At(0),types.Typ[types.Int])||
		sig==nil||sig.Variadic()||sig.Params().Len()!=3||sig.Results().Len()!=0{return nil}
	plain:=types.NewSlice(types.Typ[types.Int])
	if !standardTestT(sig.Params().At(0).Type())||!types.Identical(sig.Params().At(1).Type(),plain)||
		!types.Identical(sig.Params().At(2).Type(),plain)||!standardTestT(q.p.Info.TypeOf(call.Args[0]))||
		!types.Identical(q.p.Info.TypeOf(call.Args[1]),plain)||!types.Identical(q.p.Info.TypeOf(call.Args[2]),plain){return nil}
	return id
}

// Pure prepared source output only. A future live ticket must install
// the existing go_slice plain-int formatter and bind this exact helper
// in the same retained physical test file; no helper/runtime is installed
// by preparation alone. Return exits this helper, not the enclosing child.
func (q *preparedRecursiveOuterSliceAssertion) intSymbol() string {
	if q==nil||q.fn==nil{return ""}
	// The reserved prefix is outside the Go name mangling namespace.
	// A user factory or child local can never acquire this symbol.
	return "__rg_recursive_outer_slice_assert_"+name(q.fn.Name())+"_int"
}
func (q *preparedRecursiveOuterSliceAssertion) intBody() string {
	if q==nil||q.fn==nil||q.lengthDiagnostic==""||q.valueDiagnostic==""{return ""}
	return fmt.Sprintf("fn %s(_g_child: &std::cell::Cell<bool>, _g_got: crate::go_slice::Slice<i64>, _g_want: crate::go_slice::Slice<i64>) {\nif _g_got.len() != _g_want.len() { %s }\nlet _g_range_end = _g_got.len();\nfor _g_index in 0.._g_range_end {\nlet _g_index = usize::try_from(_g_index).expect(\"index out of range\");\nlet _g_value = _g_got.get(_g_index);\nif _g_value != _g_want.get(_g_index) { %s }\n}\n}\n", q.intSymbol(),q.lengthDiagnostic,q.valueDiagnostic)
}

// A private specialization is emitted only when every typed reference
// belongs to its already prepared exact live child call. No other
// actual generic instantiation or unselected use is lent this body.
func closesRecursiveOuterSliceHelperUses(p *Package,q *preparedRecursiveOuterSliceAssertion,tables ...*preparedRecursiveOuterPointerTableUnit) bool {
	if p==nil||p.Info==nil{return false}
	uses:=map[*ast.Ident]bool{}
	for _,table:=range tables {
		if table==nil||table.p!=p{return false}
		if !table.wantIsSlice {
			if table.helper!=nil||table.helperUse!=nil{return false}
			continue
		}
		if q==nil||q.p!=p||table.helper!=q||table.file!=q.file||table.helperUse==nil||
			p.Info.Uses[table.helperUse]!=q.fn||uses[table.helperUse]{return false}
		uses[table.helperUse]=true
	}
	if q==nil{return len(uses)==0}
	if len(uses)==0||len(uses)>2{return false}
	for id,obj:=range p.Info.Uses {
		if obj==q.fn&&!uses[id]{return false}
	}
	return true
}
