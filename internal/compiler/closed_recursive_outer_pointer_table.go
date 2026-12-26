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

// The original table owns each freshly evaluated private factory result
// before starting the range. Each row passes the same live pointer to
// its synchronous child. No general anonymous owner-record ABI is added.
type recursiveOuterPointerTableRow struct {
	label string
	factory *types.Func
	seedUse *ast.Ident
	want ast.Expr
	wantSlice string
	fields []*types.Var
}
type preparedRecursiveOuterPointerTableUnit struct {
	p *Package
	file *ast.File
	root *ast.FuncDecl
	producer *recursiveOuterProducer
	factories *preparedRecursiveOuterReadPairUnit
	child *ast.FuncLit
	rootHandle,handle,row *types.Var
	labelField,ownerField,wantField *types.Var
	rows []recursiveOuterPointerTableRow
	factoryUses map[*ast.Ident]*types.Func
	methods map[*ast.CallExpr]*types.Func
	diagnostics map[*ast.CallExpr]bool
	wantIsSlice bool
	helper *preparedRecursiveOuterSliceAssertion
	helperUse *ast.Ident
	body string
}
func recursivePointerTableIdent(n ast.Expr) *ast.Ident {
	id,_:=ast.Unparen(n).(*ast.Ident)
	return id
}
func recursivePointerTableCall(n ast.Expr) *ast.CallExpr {
	call,_:=ast.Unparen(n).(*ast.CallExpr)
	return call
}
func recursivePointerTableLabel(s string) string {
	if len(s)==0||len(s)>128 {return ""}
	for _,c:=range []byte(s) {
		if c>='a'&&c<='z'||c>='A'&&c<='Z'||c>='0'&&c<='9'||c==' '||c=='_'||c=='-'||c=='.' {continue}
		return ""
	}
	// Reject dynamic duplicate names after the framework's whitespace
	// normalization; retain the real original label for invocation.
	return strings.ReplaceAll(s," ","_")
}
func (q *preparedRecursiveOuterPointerTableUnit) field(n ast.Expr) *types.Var {
	sel,_:=ast.Unparen(n).(*ast.SelectorExpr)
	if sel==nil||q.p.Info.Uses[recursivePointerTableIdent(sel.X)]!=q.row{return nil}
	pick:=q.p.Info.Selections[sel]
	if pick==nil||pick.Kind()!=types.FieldVal||pick.Indirect()||len(pick.Index())!=1||
		!types.Identical(pick.Recv(),q.row.Type()){return nil}
	f,_:=pick.Obj().(*types.Var)
	if f==q.labelField||f==q.ownerField||f==q.wantField{return f}
	return nil
}
func recursivePointerTableConstant(p *Package,n ast.Expr) string {
	if n==nil{return ""}
	tv:=p.Info.Types[ast.Unparen(n)]
	if tv.Value==nil||tv.Type==nil{return ""}
	switch types.Default(tv.Type) {
	case types.Typ[types.Int]:
		if tv.Value.Kind()==constant.Int {
			if x,ok:=constant.Int64Val(tv.Value);ok{return fmt.Sprintf("%di64",x)}
		}
	case types.Typ[types.Bool]:
		if tv.Value.Kind()==constant.Bool{return fmt.Sprint(constant.BoolVal(tv.Value))}
	}
	return ""
}
type recursivePointerTableBody struct {
	q *preparedRecursiveOuterPointerTableUnit
	roles recursiveOuterProducerRoles
	locals map[*types.Var]bool
	slices map[*types.Var]bool
}
func (b *recursivePointerTableBody) scalar(n ast.Expr) string {
	if n==nil{return ""}
	if value:=recursivePointerTableConstant(b.q.p,n);value!=""{return value}
	if b.q.wantField!=nil&&!b.q.wantIsSlice&&b.q.field(n)==b.q.wantField{return "_g_row_want"}
	id:=recursivePointerTableIdent(n)
	v,_:=b.q.p.Info.Uses[id].(*types.Var)
	if v==nil||!b.locals[v]{return ""}
	return name(v.Name())
}
func (b *recursivePointerTableBody) comparison(n ast.Expr) string {
	cmp,_:=ast.Unparen(n).(*ast.BinaryExpr)
	if cmp==nil{return ""}
	left,right:=b.scalar(cmp.X),b.scalar(cmp.Y)
	x,y:=types.Default(b.q.p.Info.TypeOf(cmp.X)),types.Default(b.q.p.Info.TypeOf(cmp.Y))
	if left==""||right==""||x!=y{return ""}
	switch cmp.Op {
	case token.EQL,token.NEQ:
		if x!=types.Typ[types.Int]&&x!=types.Typ[types.Bool]{return ""}
	case token.LSS,token.LEQ,token.GTR,token.GEQ:
		if x!=types.Typ[types.Int]{return ""}
	default:return ""
	}
	return "("+left+" "+cmp.Op.String()+" "+right+")"
}
func (b *recursivePointerTableBody) method(call *ast.CallExpr,want types.Type) string {
	q,p:=b.q,b.q.p
	var decl *ast.FuncDecl
	switch want {
	case nil:decl=b.roles.clear
	case types.Typ[types.Int]:decl=b.roles.len
	case types.Typ[types.Bool]:decl=b.roles.empty
	default:
		if !q.wantIsSlice||!types.Identical(want,types.NewSlice(types.Typ[types.Int])){return ""}
		for _, candidate:=range []*ast.FuncDecl{b.roles.peekAll,b.roles.dequeueAll} {
			if candidate==nil {continue}
			f,_:=p.Info.Defs[candidate.Name].(*types.Func)
			if recursiveOuterSelectedCall(p,call,f,0)!=nil {
				if decl!=nil{return ""}
				decl=candidate
			}
		}
	}
	if decl==nil||q.producer.bodies[decl]==""{return ""}
	fn,_:=p.Info.Defs[decl.Name].(*types.Func)
	if fn==nil||fn.Pkg()!=p.Type{return ""}
	effect,known:=q.producer.budget[fn.Origin()]
	if !known||effect!=recursiveOuterFixedAllocations||q.producer.stringPanics[fn.Origin()]{return ""}
	sel:=recursiveOuterSelectedCall(p,call,fn,0)
	if sel==nil||q.field(sel.X)!=q.ownerField{return ""}
	sig,_:=p.Info.Selections[sel].Type().(*types.Signature)
	if sig==nil||sig.Variadic()||sig.Params().Len()!=0{return ""}
	if want==nil {
		if sig.Results().Len()!=0{return ""}
	} else if sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),want){return ""}
	q.methods[call]=fn
	return "crate::"+packageName(p.ImportPath)+"::"+q.producer.layout.symbol+"::"+name(fn.Name())+"(_g_row_owner.clone())"
}
func recursivePointerTableSliceLiteral(p *Package, raw ast.Expr) string {
	lit,_:=ast.Unparen(raw).(*ast.CompositeLit)
	if lit==nil||!types.Identical(p.Info.TypeOf(lit),types.NewSlice(types.Typ[types.Int]))||
		len(lit.Elts)>64{return ""}
	var cells []string
	for _,item:=range lit.Elts {
		if types.Default(p.Info.TypeOf(item))!=types.Typ[types.Int]{return ""}
		code:=recursivePointerTableConstant(p,item)
		if code==""{return ""}
		cells=append(cells,code)
	}
	// The ordinary Slice literal representation retains a real fresh
	// backing header, including an empty non-nil value.
	return "crate::go_slice::Slice::<i64>::literal(vec!["+strings.Join(cells,",")+"])"
}

func (b *recursivePointerTableBody) helperCall(call *ast.CallExpr) string {
	q,p:=b.q,b.q.p
	if !q.wantIsSlice||q.helper==nil||q.helperUse!=nil{return ""}
	id:=q.helper.concreteCaller(call)
	if id==nil||p.Info.Uses[recursivePointerTableIdent(call.Args[0])]!=q.handle||
		q.field(call.Args[2])!=q.wantField{return ""}
	got,_:=p.Info.Uses[recursivePointerTableIdent(call.Args[1])].(*types.Var)
	if got==nil||!b.slices[got]{return ""}
	q.helperUse=id
	// Go passes both source headers by value. The actual helper reads
	// both backing stores and returns only from its own current call.
	return "self::"+q.helper.intSymbol()+"(_g_child, "+name(got.Name())+".clone(), _g_row_want.clone())"
}

func (b *recursivePointerTableBody) diagnostic(call *ast.CallExpr) string {
	q,p:=b.q,b.q.p
	if call==nil||call.Ellipsis.IsValid()||len(call.Args)==0{return ""}
	sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel==nil||p.Info.Uses[recursivePointerTableIdent(sel.X)]!=q.handle||
		!recursiveOuterReadPairTestDiagnostic(p.Info.Selections[sel])||
		p.Info.Selections[sel].Obj().Name()!="Errorf"{return ""}
	tv:=p.Info.Types[ast.Unparen(call.Args[0])]
	if tv.Value==nil||tv.Value.Kind()!=constant.String{return ""}
	format:=constant.StringVal(tv.Value)
	if len(format)>1024||!utf8.ValidString(format){return ""}
	var out strings.Builder
	out.WriteString("{ ")
	for i,arg:=range call.Args[1:] {
		code:=b.scalar(arg)
		if code==""{return ""}
		fmt.Fprintf(&out,"let _g_fmt%d = %s; ",i+1,code)
	}
	out.WriteString("let mut _g_text = Vec::<u8>::new(); ")
	arg:=1
	for i:=0;i<len(format);i++ {
		if format[i]!='%' {fmt.Fprintf(&out,"_g_text.push(%d); ",format[i]);continue}
		i++
		if i>=len(format){return ""}
		if format[i]=='%' {out.WriteString("_g_text.push(37); ");continue}
		if arg>=len(call.Args){return ""}
		t:=types.Default(p.Info.TypeOf(call.Args[arg]))
		if t!=types.Typ[types.Int]&&t!=types.Typ[types.Bool]||
			format[i]!='v'&&(format[i]!='d'||t!=types.Typ[types.Int]){return ""}
		fmt.Fprintf(&out,"_g_text.extend_from_slice(_g_fmt%d.to_string().as_bytes()); ",arg)
		arg++
	}
	if arg!=len(call.Args){return ""}
	out.WriteString("_g_child.set(true); eprintln!(\"{}\",String::from_utf8_lossy(&_g_text)); }")
	q.diagnostics[call]=true
	return out.String()
}
// Each ordinary child statement must be entirely represented. The row
// binding and held owner never escape or get rebound.
func (b *recursivePointerTableBody) render() string {
	p:=b.q.p
	stmts:=b.q.child.Body.List
	if len(stmts)==0||len(stmts)>16{return ""}
	var out strings.Builder
	for _,raw:=range stmts {
		switch s:=raw.(type) {
		case *ast.ExprStmt:
			call:=recursiveOuterExprCall(s)
			code:=b.method(call,nil)
			if code==""{code=b.helperCall(call)}
			if code==""{return ""}
			out.WriteString(code+";\n")
		case *ast.AssignStmt:
			if s.Tok!=token.DEFINE||len(s.Lhs)!=1||len(s.Rhs)!=1{return ""}
			v,_:=p.Info.Defs[recursivePointerTableIdent(s.Lhs[0])].(*types.Var)
			if v==nil||v.Name()=="_"||b.locals[v]||b.slices[v]{return ""}
			isSlice:=types.Identical(v.Type(),types.NewSlice(types.Typ[types.Int]))
			if v.Type()!=types.Typ[types.Int]&&v.Type()!=types.Typ[types.Bool]&&
				!(b.q.wantIsSlice&&isSlice){return ""}
			code:=b.method(recursivePointerTableCall(s.Rhs[0]),v.Type())
			if code==""{return ""}
			if isSlice{b.slices[v]=true}else{b.locals[v]=true}
			fmt.Fprintf(&out,"let %s = %s;\n",name(v.Name()),code)
		case *ast.IfStmt:
			if s.Init!=nil||s.Else!=nil||s.Body==nil||len(s.Body.List)!=1{return ""}
			cond:=b.comparison(s.Cond)
			diag:=b.diagnostic(recursiveOuterExprCall(s.Body.List[0]))
			if cond==""||diag==""{return ""}
			out.WriteString("if "+cond+" { "+diag+"; }\n")
		default:return ""
		}
	}
	if len(b.q.methods)==0||len(b.q.diagnostics)==0||
		b.q.wantIsSlice&&(len(b.slices)==0||b.q.helperUse==nil){return ""}
	return out.String()
}
func prepareRecursiveOuterPointerTableUnit(p *Package,test *ast.File,root *ast.FuncDecl,
	prod *recursiveOuterProducer,roles recursiveOuterProducerRoles,read *preparedRecursiveOuterReadPairUnit,
	helpers ...*preparedRecursiveOuterSliceAssertion) *preparedRecursiveOuterPointerTableUnit {
	if len(helpers)>1{return nil}
	if p==nil||p.Type==nil||p.Info==nil||test==nil||root==nil||root.Body==nil||len(root.Body.List)!=2||
		!looksLikeGoTest(root.Name.Name,"Test")||!testingParam(p,root,"T")||prod==nil||prod.layout==nil||
		read==nil||read.file!=test||read.root==root||read.empty==nil||read.seeded==nil||read.seed==nil{return nil}
	hasRoot:=false
	for _,raw:=range test.Decls {hasRoot=hasRoot||raw==root}
	if !hasRoot{return nil}
	fn,_:=p.Info.Defs[root.Name].(*types.Func)
	if fn==nil||fn.Pkg()!=p.Type||fn.Parent()!=p.Type.Scope(){return nil}
	rootHandle:=fn.Type().(*types.Signature).Params().At(0)
	define,_:=root.Body.List[0].(*ast.AssignStmt)
	if define==nil||define.Tok!=token.DEFINE||len(define.Lhs)!=1||len(define.Rhs)!=1{return nil}
	tableVar,_:=p.Info.Defs[recursivePointerTableIdent(define.Lhs[0])].(*types.Var)
	table,_:=ast.Unparen(define.Rhs[0]).(*ast.CompositeLit)
	if tableVar==nil||tableVar.Name()=="_"||table==nil||len(table.Elts)!=2||
		!types.Identical(p.Info.TypeOf(table),tableVar.Type()){return nil}
	sl,_:=tableVar.Type().(*types.Slice)
	if sl==nil{return nil}
	rowType,_:=sl.Elem().(*types.Struct)
	if rowType==nil||rowType.NumFields()<2||rowType.NumFields()>3{return nil}
	q:=&preparedRecursiveOuterPointerTableUnit{p:p,file:test,root:root,rootHandle:rootHandle,producer:prod,factories:read,
		factoryUses:map[*ast.Ident]*types.Func{},methods:map[*ast.CallExpr]*types.Func{},diagnostics:map[*ast.CallExpr]bool{}}
	for i:=0;i<rowType.NumFields();i++{
		f:=rowType.Field(i)
		if f.Embedded()||f.Name()=="_"||rowType.Tag(i)!=""{return nil}
		switch{
		case f.Type()==types.Typ[types.String]&&q.labelField==nil:q.labelField=f
		case f.Type()==types.Typ[types.Bool]&&q.wantField==nil:q.wantField=f
		case types.Identical(f.Type(),types.NewSlice(types.Typ[types.Int]))&&q.wantField==nil:
			q.wantField=f;q.wantIsSlice=true
		case types.Identical(f.Type(),types.NewPointer(prod.layout.named))&&q.ownerField==nil:q.ownerField=f
		default:return nil
		}
	}
	if q.labelField==nil||q.ownerField==nil{return nil}
	if q.wantIsSlice {
		if len(helpers)!=1||helpers[0]==nil||helpers[0].p!=p||helpers[0].file!=test||
			helpers[0].decl==root||helpers[0].intBody()==""{return nil}
		q.helper=helpers[0]
	}
	empty,_:=p.Info.Defs[read.empty.Name].(*types.Func)
	seeded,_:=p.Info.Defs[read.seeded.Name].(*types.Func)
	if empty==nil||seeded==nil||seeded!=read.seed.function||read.seed.code==""||
		empty.Pkg()!=p.Type||seeded.Pkg()!=p.Type||empty.Parent()!=p.Type.Scope()||seeded.Parent()!=p.Type.Scope()||
		read.empty.Name.IsExported()||read.seeded.Name.IsExported(){return nil}
	used:=map[*types.Func]bool{}
	labels:=map[string]bool{}
	for _,raw:=range table.Elts {
		lit,_:=ast.Unparen(raw).(*ast.CompositeLit)
		if lit==nil||len(lit.Elts)!=rowType.NumFields()||!types.Identical(p.Info.TypeOf(lit),rowType){return nil}
		var c recursiveOuterPointerTableRow
		seen:=map[*types.Var]bool{}
		for _,item:=range lit.Elts{
			kv,_:=item.(*ast.KeyValueExpr)
			if kv==nil{return nil}
			field,_:=p.Info.Uses[recursivePointerTableIdent(kv.Key)].(*types.Var)
			if field==nil||seen[field]{return nil}
			seen[field]=true
			c.fields=append(c.fields,field)
			switch field {
			case q.labelField:
				tv:=p.Info.Types[ast.Unparen(kv.Value)]
				if tv.Value==nil||tv.Value.Kind()!=constant.String||types.Default(tv.Type)!=types.Typ[types.String]{return nil}
				c.label=constant.StringVal(tv.Value)
				label:=recursivePointerTableLabel(c.label)
				if label==""||labels[label]{return nil}
				labels[label]=true
			case q.ownerField:
				call:=recursivePointerTableCall(kv.Value)
				if call==nil||len(call.Args)!=0||call.Ellipsis.IsValid()||
					!types.Identical(p.Info.TypeOf(call),q.ownerField.Type()){return nil}
				id:=recursivePointerTableIdent(call.Fun)
				c.factory,_=p.Info.Uses[id].(*types.Func)
				if c.factory!=empty&&c.factory!=seeded||used[c.factory]||id==nil||read.uses[id]{return nil}
				used[c.factory]=true
				c.seedUse=id
				q.factoryUses[id]=c.factory
			case q.wantField:
				if q.wantIsSlice {
					c.wantSlice=recursivePointerTableSliceLiteral(p,kv.Value)
					if c.wantSlice==""{return nil}
				} else if types.Default(p.Info.TypeOf(kv.Value))!=types.Typ[types.Bool]||
					recursivePointerTableConstant(p,kv.Value)==""{return nil}
				c.want=kv.Value
			default:return nil
			}
		}
		if c.label==""||c.factory==nil||q.wantField!=nil&&c.want==nil{return nil}
		q.rows=append(q.rows,c)
	}
	if len(used)!=2||!used[empty]||!used[seeded]{return nil}
	r,_:=root.Body.List[1].(*ast.RangeStmt)
	if r==nil||r.Tok!=token.DEFINE||r.Body==nil||len(r.Body.List)!=1||
		recursivePointerTableIdent(r.Key)==nil||recursivePointerTableIdent(r.Key).Name!="_"||
		p.Info.Uses[recursivePointerTableIdent(r.X)]!=tableVar{return nil}
	q.row,_=p.Info.Defs[recursivePointerTableIdent(r.Value)].(*types.Var)
	if q.row==nil||q.row.Name()=="_"||!types.Identical(q.row.Type(),rowType){return nil}
	run:=recursiveOuterExprCall(r.Body.List[0])
	if run==nil||len(run.Args)!=2||run.Ellipsis.IsValid()||q.field(run.Args[0])!=q.labelField{return nil}
	sel,_:=ast.Unparen(run.Fun).(*ast.SelectorExpr)
	mt:=p.Info.Selections[sel]
	if sel==nil||p.Info.Uses[recursivePointerTableIdent(sel.X)]!=rootHandle||mt==nil||
		mt.Kind()!=types.MethodVal||len(mt.Index())!=1||!standardTestT(mt.Recv())||
		mt.Obj().Pkg()==nil||mt.Obj().Pkg().Path()!="testing"||mt.Obj().Name()!="Run"{return nil}
	q.child,_=ast.Unparen(run.Args[1]).(*ast.FuncLit)
	if q.child==nil||q.child.Body==nil{return nil}
	sig:=(Emitter{p:p}).subtestCallbackSignature(q.child)
	if sig==nil{return nil}
	q.handle=sig.Params().At(0)
	b:=&recursivePointerTableBody{q:q,roles:roles,locals:map[*types.Var]bool{},slices:map[*types.Var]bool{}}
	q.body=b.render()
	if q.body==""{return nil}
	return q
}

// Exact prepared body with eager original row/factory evaluation. The
// installed root uses the ordinary test harness and its live failure Cell.
func (q *preparedRecursiveOuterPointerTableUnit) renderBody() string {
	if q==nil||q.body==""||len(q.rows)!=2{return ""}
	var out strings.Builder
	out.WriteString("let _g_cases = [\n")
	for _,r:=range q.rows{
		out.WriteString("{ ")
		for _,field:=range r.fields{
			switch field{
			case q.labelField:out.WriteString("let _g_label = crate::go_string::Str::new("+rustByteLiteral(r.label)+"); ")
			case q.ownerField:out.WriteString("let _g_owner = "+name(r.factory.Name())+"(); ")
			case q.wantField:
				code:=recursivePointerTableConstant(q.p,r.want)
				if q.wantIsSlice{code=r.wantSlice}
				if code==""{return ""}
				out.WriteString("let _g_want = "+code+"; ")
			default:return ""
			}
		}
		out.WriteString("(_g_label,_g_owner")
		if q.wantField!=nil{out.WriteString(",_g_want")}
		out.WriteString(") },\n")
	}
	out.WriteString("];\nfor (_g_row_label,_g_row_owner")
	if q.wantField!=nil{out.WriteString(",_g_row_want")}
	out.WriteString(") in _g_cases {\nlet _g_ok = crate::go_subtest::run(_g_row_label,|_g_child| {\n"+
		q.body+"}); if !_g_ok { _g_failed.set(true); }\n}\n")
	return out.String()
}

func (q *preparedRecursiveOuterPointerTableUnit) render(e Emitter) string {
	if q==nil||e.c==nil||!e.test||e.p!=q.p||!e.useTestCell||
		!e.testHandles[q.rootHandle]||q.file==nil||q.root==nil||q.factories==nil {
		return ""
	}
	installed:=e.c.recursiveIntExample
	if installed==nil||installed.p!=q.p||installed.tableUnits[q.root]!=q||
		installed.unit!=q.factories||installed.unit.file!=q.file||
		installed.outer==nil||installed.outer.producer!=q.producer||
		q.wantIsSlice&&installed.sliceAssert!=q.helper {
		return ""
	}
	return q.renderBody()
}
