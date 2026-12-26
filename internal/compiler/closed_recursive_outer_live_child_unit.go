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

// A finite original two-child unit with real local Queue-like ownership.
// This preparation is independent of selection/emission; a later suite
// must close every private factory reference and install the same roots.
type preparedRecursiveOuterLiveUnit struct{
	p *Package
	file *ast.File
	root *ast.FuncDecl
	producer *recursiveOuterProducer
	family *recursiveScalarBodyFamily
	factories *preparedRecursiveOuterReadPairUnit
	rootHandle *types.Var
	factoryUses map[*ast.Ident]*types.Func
	children []recursiveOuterLiveChild
}
type recursiveOuterLiveChild struct{label,body string}
type recursiveOuterLiveBody struct{
	q *preparedRecursiveOuterLiveUnit
	roles recursiveOuterProducerRoles
	handle,owner *types.Var
	factory *ast.Ident
	locals map[*types.Var]bool
	counter int
	diagnostics int
}
func(b *recursiveOuterLiveBody) fresh(prefix string)string{
	b.counter++
	return fmt.Sprintf("_g_%s%d",prefix,b.counter)
}
func(b *recursiveOuterLiveBody) bindFactory(raw ast.Expr)string{
	p,q:=b.q.p,b.q
	call,_:=ast.Unparen(raw).(*ast.CallExpr)
	if call==nil||call.Ellipsis.IsValid()||len(call.Args)!=0||b.factory!=nil||
		!types.Identical(p.Info.TypeOf(call),types.NewPointer(q.producer.layout.named)){return ""}
	id,_:=ast.Unparen(call.Fun).(*ast.Ident)
	f,_:=p.Info.Uses[id].(*types.Func)
	if id==nil||f==nil||q.factories.uses[id]||q.factoryUses[id]!=nil{return ""}
	empty,seeded:=p.Info.Defs[q.factories.empty.Name],p.Info.Defs[q.factories.seeded.Name]
	if f!=empty&&f!=seeded{return ""}
	b.factory=id
	q.factoryUses[id]=f
	return name(f.Name())+"()"
}
func(b *recursiveOuterLiveBody) method(call *ast.CallExpr)(string,types.Type){
	p,q:=b.q.p,b.q
	if call==nil{return "",nil}
	for _,d:=range []*ast.FuncDecl{b.roles.enqueue,b.roles.tryDequeue,b.roles.len,b.roles.empty}{
		if d==nil||q.producer.bodies[d]==""{continue}
		f,_:=p.Info.Defs[d.Name].(*types.Func)
		if f==nil{continue}
		effect,known:=q.producer.budget[f.Origin()]
		if !known||effect!=recursiveOuterFixedAllocations||q.producer.stringPanics[f.Origin()]{continue}
		arity:=0
		if d==b.roles.enqueue{arity=1}
		sel:=recursiveOuterSelectedCall(p,call,f,arity)
		if sel==nil{continue}
		var arg string
		if arity==1{
			arg=recursivePointerTableConstant(p,call.Args[0])
			if arg==""||types.Default(p.Info.TypeOf(call.Args[0]))!=types.Typ[types.Int]{return "",nil}
		}
		sig,_:=p.Info.Selections[sel].Type().(*types.Signature)
		if sig==nil||sig.Variadic()||sig.Params().Len()!=arity{return "",nil}
		var result types.Type
		switch d{
		case b.roles.enqueue:if sig.Results().Len()!=0{return "",nil}
		case b.roles.tryDequeue:
			if sig.Results().Len()!=2||sig.Results().At(0).Type()!=types.Typ[types.Int]||
				sig.Results().At(1).Type()!=types.Typ[types.Bool]{return "",nil}
			result=sig.Results()
		case b.roles.len:
			if sig.Results().Len()!=1||sig.Results().At(0).Type()!=types.Typ[types.Int]{return "",nil}
			result=types.Typ[types.Int]
		case b.roles.empty:
			if sig.Results().Len()!=1||sig.Results().At(0).Type()!=types.Typ[types.Bool]{return "",nil}
			result=types.Typ[types.Bool]
		default:return "",nil
		}
		owner:=""
		pre:=""
		if b.owner!=nil&&listIdent(p.Info,sel.X)==b.owner{
			owner=name(b.owner.Name())+".clone()"
		}else if b.owner==nil&&d==b.roles.tryDequeue{
			code:=b.bindFactory(sel.X)
			if code==""{return "",nil}
			owner=b.fresh("inline_owner")
			pre="{ let "+owner+" = "+code+"; "
		}else{return "",nil}
		tail:=""
		if arg!=""{tail=", "+arg}
		code:="crate::"+packageName(p.ImportPath)+"::"+q.producer.layout.symbol+"::"+name(f.Name())+"("+owner+tail+")"
		if pre!=""{code=pre+code+" }"}
		return code,result
	}
	return "",nil
}

// Traverse the actual outer strong list field and the actual list's
// strong node field. No fabricated node index, address, or value
// equality: the original recursive arena pointer identity is retained.
func(b *recursiveOuterLiveBody) node(raw ast.Expr)string{
	p,q:=b.q.p,b.q
	sel,_:=ast.Unparen(raw).(*ast.SelectorExpr)
	if sel==nil||b.owner==nil{return ""}
	outer,_:=ast.Unparen(sel.X).(*ast.SelectorExpr)
	if outer==nil||listIdent(p.Info,outer.X)!=b.owner{return ""}
	pick:=p.Info.Selections[outer]
	if pick==nil||pick.Kind()!=types.FieldVal||len(pick.Index())!=1||
		!types.Identical(pick.Recv(),b.owner.Type()){return ""}
	field,_:=pick.Obj().(*types.Var)
	row:=q.producer.layout.named.Underlying().(*types.Struct)
	at:=pick.Index()[0]
	if field==nil||at<0||at>=row.NumFields(){return ""}
	f:=row.Field(at)
	if field.Origin()!=f.Origin()||!q.producer.layout.strong[f]{return ""}
	proof:=recursiveScalarBody{p:p,q:q.family}
	_,node,edge:=proof.field(p.Info.Selections[sel])
	if node==nil||edge||!q.family.owner.targets[node]||
		!types.Identical(p.Info.TypeOf(sel),types.NewPointer(q.family.node.runtime.named)){return ""}
	return name(b.owner.Name())+".with(|v| v."+name(f.Name())+".clone()).with(|v| v."+name(node.Name())+".clone())"
}
func(b *recursiveOuterLiveBody) scalar(raw ast.Expr)string{
	p:=b.q.p
	if raw==nil{return ""}
	if s:=recursivePointerTableConstant(p,raw);s!=""{return s}
	switch n:=ast.Unparen(raw).(type){
	case *ast.Ident:
		v,_:=p.Info.Uses[n].(*types.Var)
		if v!=nil&&b.locals[v]{return name(v.Name())}
	case *ast.SelectorExpr:
		node:=b.node(n.X)
		if node==""{return ""}
		f:=b.q.family.node.field(p.Info.Selections[n])
		if f==nil||b.q.family.node.runtime.edge[f]||f.Type()!=types.Typ[types.Int]{return ""}
		return node+".with(|v| v."+name(f.Name())+")"
	case *ast.CallExpr:
		// The value read here is only the original scalar observer,
		// never a mutation or tuple result hidden inside an operand.
		sel,_:=ast.Unparen(n.Fun).(*ast.SelectorExpr)
		if sel==nil||b.owner==nil||listIdent(p.Info,sel.X)!=b.owner{return ""}
		pick:=p.Info.Selections[sel]
		if pick==nil{return ""}
		f,_:=pick.Obj().(*types.Func)
		if f==nil||b.q.producer.layout.named==nil{return ""}
		allowed:=false
		for _,d:=range []*ast.FuncDecl{b.roles.len,b.roles.empty}{
			if d!=nil&&f.Origin()==p.Info.Defs[d.Name]{allowed=true}
		}
		if !allowed{return ""}
		code,result:=b.method(n)
		if result==types.Typ[types.Int]||result==types.Typ[types.Bool]{return code}
	}
	return ""
}
func(b *recursiveOuterLiveBody) condition(raw ast.Expr)string{
	p:=b.q.p
	if u,ok:=ast.Unparen(raw).(*ast.UnaryExpr);ok&&u.Op==token.NOT{
		x:=b.scalar(u.X);if x!=""&&p.Info.TypeOf(u.X)==types.Typ[types.Bool]{return "!("+x+")"}
		return ""
	}
	if cmp,ok:=ast.Unparen(raw).(*ast.BinaryExpr);ok{
		if cmp.Op!=token.EQL&&cmp.Op!=token.NEQ{return ""}
		a,c:=b.node(cmp.X),b.node(cmp.Y)
		nilObj:=types.Universe.Lookup("nil")
		if a!=""&&listIdent(p.Info,cmp.Y)==nilObj||c!=""&&listIdent(p.Info,cmp.X)==nilObj{
			if a==""{a=c}
			x:=a+".is_nil()";if cmp.Op==token.NEQ{x="!"+x};return x
		}
		if a!=""&&c!=""{return "("+a+" "+cmp.Op.String()+" "+c+")"}
		// The original scalar comparisons have one stable local or
		// literal sibling, never two potentially selected calls/read
		// paths whose relative order would otherwise be unproved.
		if recursivePointerTableConstant(p,cmp.X)==""&&recursivePointerTableConstant(p,cmp.Y)==""{
			x,_:=listIdent(p.Info,cmp.X).(*types.Var);y,_:=listIdent(p.Info,cmp.Y).(*types.Var)
			if !b.locals[x]&&!b.locals[y]{return ""}
		}
		a,c=b.scalar(cmp.X),b.scalar(cmp.Y)
		t,u:=types.Default(p.Info.TypeOf(cmp.X)),types.Default(p.Info.TypeOf(cmp.Y))
		if a!=""&&c!=""&&t==u&&(t==types.Typ[types.Int]||t==types.Typ[types.Bool]){
			return "("+a+" "+cmp.Op.String()+" "+c+")"
		}
		return ""
	}
	if p.Info.TypeOf(raw)==types.Typ[types.Bool]{return b.scalar(raw)}
	return ""
}
func(b *recursiveOuterLiveBody) diagnostic(call *ast.CallExpr)string{
	p:=b.q.p
	if call==nil||call.Ellipsis.IsValid()||len(call.Args)==0{return ""}
	sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel==nil||listIdent(p.Info,sel.X)!=b.handle||!recursiveOuterReadPairTestDiagnostic(p.Info.Selections[sel]){return ""}
	formatted:=p.Info.Selections[sel].Obj().Name()=="Errorf"
	var out strings.Builder
	out.WriteString("{ ")
	format:=""
	start:=0
	if formatted{
		tv:=p.Info.Types[ast.Unparen(call.Args[0])]
		if tv.Value==nil||tv.Value.Kind()!=constant.String{return ""}
		format=constant.StringVal(tv.Value)
		if len(format)>1024||!utf8.ValidString(format){return ""}
		start=1
	}
	var args []string
	var isString []bool
	nontrivial:=0
	for _,x:=range call.Args[start:]{
		tv:=p.Info.Types[ast.Unparen(x)]
		code:=b.scalar(x)
		str:=tv.Value!=nil&&tv.Value.Kind()==constant.String
		if str{code="crate::go_string::Str::new("+rustByteLiteral(constant.StringVal(tv.Value))+")"}
		if code==""{return ""}
		if tv.Value==nil{
			v,_:=listIdent(p.Info,x).(*types.Var)
			if !b.locals[v]{nontrivial++}
		}
		if nontrivial>1{return ""}
		local:=b.fresh("arg")
		fmt.Fprintf(&out,"let %s = %s; ",local,code)
		args=append(args,local);isString=append(isString,str)
	}
	out.WriteString("let mut _g_text = Vec::<u8>::new(); ")
	appendArg:=func(i int){
		if isString[i]{fmt.Fprintf(&out,"_g_text.extend_from_slice(%s.bytes()); ",args[i])}else{
			fmt.Fprintf(&out,"_g_text.extend_from_slice(%s.to_string().as_bytes()); ",args[i])
		}
	}
	if !formatted{
		for i:=range args{if i>0{out.WriteString("_g_text.push(32); ")};appendArg(i)}
	}else{
		arg:=0
		for i:=0;i<len(format);i++{
			if format[i]!='%'{fmt.Fprintf(&out,"_g_text.push(%d); ",format[i]);continue}
			i++
			if i>=len(format){return ""}
			if format[i]=='%'{out.WriteString("_g_text.push(37); ");continue}
			if arg>=len(args)||format[i]!='v'&&(format[i]!='d'||types.Default(p.Info.TypeOf(call.Args[arg+start]))!=types.Typ[types.Int]){return ""}
			appendArg(arg);arg++
		}
		if arg!=len(args){return ""}
	}
	out.WriteString("_g_child.set(true); eprintln!(\"{}\",String::from_utf8_lossy(&_g_text)); }")
	b.diagnostics++
	return out.String()
}
func(b *recursiveOuterLiveBody) assignment(n *ast.AssignStmt)string{
	p:=b.q.p
	if len(n.Lhs)==1&&len(n.Rhs)==1&&n.Tok==token.DEFINE{
		id,_:=ast.Unparen(n.Lhs[0]).(*ast.Ident)
		v,_:=p.Info.Defs[id].(*types.Var)
		if v==nil||v.Name()=="_"||b.locals[v]{return ""}
		if types.Identical(v.Type(),types.NewPointer(b.q.producer.layout.named)){
			if b.owner!=nil{return ""}
			code:=b.bindFactory(n.Rhs[0])
			if code==""{return ""}
			b.owner=v
			return "let "+name(v.Name())+" = "+code+";\n"
		}
		if v.Type()!=types.Typ[types.Int]&&v.Type()!=types.Typ[types.Bool]{return ""}
		code:=b.scalar(n.Rhs[0])
		if code==""{return ""}
		b.locals[v]=true
		return "let mut "+name(v.Name())+" = "+code+";\n"
	}
	if len(n.Lhs)!=2||len(n.Rhs)!=1||n.Tok!=token.DEFINE&&n.Tok!=token.ASSIGN{return ""}
	call,_:=ast.Unparen(n.Rhs[0]).(*ast.CallExpr)
	code,result:=b.method(call)
	tuple,_:=result.(*types.Tuple)
	if code==""||tuple==nil||tuple.Len()!=2{return ""}
	var slots []*types.Var
	for i,raw:=range n.Lhs{
		id,_:=ast.Unparen(raw).(*ast.Ident)
		var v *types.Var
		if n.Tok==token.DEFINE{v,_=p.Info.Defs[id].(*types.Var)}else{v,_=p.Info.Uses[id].(*types.Var)}
		if v==nil||v.Name()=="_"||v.Type()!=tuple.At(i).Type()||n.Tok==token.DEFINE&&b.locals[v]||n.Tok==token.ASSIGN&&!b.locals[v]{
			return ""
		}
		slots=append(slots,v)
	}
	if slots[0]==slots[1]{return ""}
	x,y:=b.fresh("pair"),b.fresh("pair")
	prefix:=""
	if n.Tok==token.DEFINE{
		b.locals[slots[0]],b.locals[slots[1]]=true,true
		prefix="let mut "
	}
	// Original duplicate tuple results are fully evaluated before
	// reassignment commits. Each result stays in its typed local.
	return "let ("+x+", "+y+") = "+code+";\n"+prefix+name(slots[0].Name())+" = "+x+";\n"+prefix+name(slots[1].Name())+" = "+y+";\n"
}
func(b *recursiveOuterLiveBody) seq(stmts []ast.Stmt,branch bool)string{
	if len(stmts)==0||len(stmts)>16{return ""}
	var out strings.Builder
	for _,raw:=range stmts{
		switch s:=raw.(type){
		case *ast.AssignStmt:
			if branch{return ""}
			code:=b.assignment(s)
			if code==""{return ""}
			out.WriteString(code)
		case *ast.ExprStmt:
			call:=recursiveOuterExprCall(s)
			code:=b.diagnostic(call)
			if code==""&&!branch{
				var result types.Type
				code,result=b.method(call)
				if result!=nil{return ""}
			}
			if code==""{return ""}
			out.WriteString(code+";\n")
		case *ast.IfStmt:
			if s.Init!=nil||s.Body==nil{return ""}
			cond:=b.condition(s.Cond)
			body:=b.seq(s.Body.List,true)
			if cond==""||body==""{return ""}
			out.WriteString("if "+cond+" {\n"+body+"}")
			if s.Else!=nil{
				block,_:=s.Else.(*ast.BlockStmt)
				if block==nil{return ""}
				other:=b.seq(block.List,true)
				if other==""{return ""}
				out.WriteString(" else {\n"+other+"}")
			}
			out.WriteString("\n")
		default:return ""
		}
	}
	return out.String()
}
func prepareRecursiveOuterLiveUnit(p *Package,file *ast.File,root *ast.FuncDecl,producer *recursiveOuterProducer,roles recursiveOuterProducerRoles,
	family *recursiveScalarBodyFamily,read *preparedRecursiveOuterReadPairUnit)*preparedRecursiveOuterLiveUnit{
	if p==nil||p.Info==nil||file==nil||root==nil||root.Body==nil||len(root.Body.List)!=2||
		!looksLikeGoTest(root.Name.Name,"Test")||!testingParam(p,root,"T")||producer==nil||producer.layout==nil||
		family==nil||family.owner!=producer.layout.inner||read==nil||read.file!=file||read.empty==nil||read.seeded==nil||read.seed==nil{return nil}
	h,_:=p.Info.Defs[root.Name].(*types.Func)
	if h==nil||h.Pkg()!=p.Type{return nil}
	present:=false
	for _,d:=range file.Decls{present=present||d==root}
	if !present{return nil}
	q:=&preparedRecursiveOuterLiveUnit{p:p,file:file,root:root,producer:producer,family:family,factories:read,
		rootHandle:h.Type().(*types.Signature).Params().At(0),factoryUses:map[*ast.Ident]*types.Func{}}
	labels:=map[string]bool{}
	for _,raw:=range root.Body.List{
		call:=recursiveOuterExprCall(raw)
		if call==nil||call.Ellipsis.IsValid()||len(call.Args)!=2{return nil}
		sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel==nil||listIdent(p.Info,sel.X)!=q.rootHandle{return nil}
		pick:=p.Info.Selections[sel]
		if pick==nil||pick.Kind()!=types.MethodVal||!standardTestT(pick.Recv())||len(pick.Index())!=1||
			pick.Obj().Pkg()==nil||pick.Obj().Pkg().Path()!="testing"||pick.Obj().Name()!="Run"{return nil}
		lab:=p.Info.Types[ast.Unparen(call.Args[0])].Value
		if lab==nil||lab.Kind()!=constant.String{return nil}
		s:=constant.StringVal(lab);normalized:=recursivePointerTableLabel(s)
		if normalized==""||labels[normalized]{return nil};labels[normalized]=true
		lit,_:=ast.Unparen(call.Args[1]).(*ast.FuncLit)
		if lit==nil||lit.Body==nil{return nil}
		sig:=(Emitter{p:p}).subtestCallbackSignature(lit)
		if sig==nil{return nil}
		b:=&recursiveOuterLiveBody{q:q,roles:roles,handle:sig.Params().At(0),locals:map[*types.Var]bool{}}
		body:=b.seq(lit.Body.List,false)
		if body==""||b.factory==nil||b.diagnostics==0{return nil}
		q.children=append(q.children,recursiveOuterLiveChild{s,body})
	}
	if len(q.factoryUses)!=2{return nil}
	return q
}
func(q *preparedRecursiveOuterLiveUnit) body()string{
	if q==nil||len(q.children)!=2{return ""}
	var out strings.Builder
	for _,child:=range q.children{
		out.WriteString("{ let _g_ok = crate::go_subtest::run(crate::go_string::Str::new("+rustByteLiteral(child.label)+"), |_g_child| {\n"+child.body+"}); if !_g_ok { _g_failed.set(true); } }\n")
	}
	return out.String()
}

func(q *preparedRecursiveOuterLiveUnit) render(e Emitter)string{
	if q==nil||e.c==nil||!e.test||e.p!=q.p||!e.useTestCell||
		!e.testHandles[q.rootHandle]||q.file==nil||q.root==nil||q.factories==nil{return ""}
	installed:=e.c.recursiveIntExample
	if installed==nil||installed.p!=q.p||installed.liveUnits[q.root]!=q||
		installed.unit!=q.factories||installed.unit.file!=q.file||
		installed.outer==nil||installed.outer.producer!=q.producer||installed.family!=q.family{return ""}
	return q.body()
}
