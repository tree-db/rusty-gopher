package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// Dormant closed ordinary test caller for the independently complete
// slice-owner producer. One stable local owner, direct synchronous calls,
// exact current test diagnostics and finite counted source loops only.
// No ABI, source suppression, or runtime/module installation is done here.
type preparedScalarSliceOwnerRoot struct{
	producer *preparedScalarSliceOwnerModule
	file *ast.File
	root *ast.FuncDecl
	owner,handle *types.Var
	nilOwner bool
	symbol string
	known map[*types.Var]int64
	counter int
}
func(r *preparedScalarSliceOwnerRoot) fresh(prefix string)string{
	r.counter++
	return fmt.Sprintf("_g_%s%d",prefix,r.counter)
}
func(r *preparedScalarSliceOwnerRoot) scalar(t types.Type)string{
	if t==nil{return ""}
	if scalarSliceOwnerInt(t){return "i64"}
	if scalarSliceOwnerBool(t){return "bool"}
	if types.Default(t)==types.Typ[types.String]{return "crate::go_string::Str"}
	if types.Identical(t,types.Typ[types.Int32]){return "i32"}
	return ""
}
func(r *preparedScalarSliceOwnerRoot) method(call *ast.CallExpr)string{
	p,q:=r.producer.p,r.producer
	if call==nil||call.Ellipsis.IsValid(){return ""}
	sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel==nil||scalarSliceOwnerIdent(p,sel.X)!=r.owner{return ""}
	pick:=p.Info.Selections[sel]
	if pick==nil||pick.Kind()!=types.MethodVal||len(pick.Index())!=1{return ""}
	receiver,_:=mutableNamedRecord(pick.Recv())
	f,_:=pick.Obj().(*types.Func)
	if receiver==nil||!types.Identical(receiver,q.layout.named)||f==nil||q.methods[f.Origin()]==nil{return ""}
	sig,_:=pick.Type().(*types.Signature)
	if sig==nil||sig.Variadic()||sig.Params().Len()!=len(call.Args){return ""}
	var args []string
	for i,x:=range call.Args{
		want:=sig.Params().At(i).Type()
		if fn,ok:=want.(*types.Signature);ok{
			lit,_:=ast.Unparen(x).(*ast.FuncLit)
			if lit==nil||lit.Body==nil||len(lit.Body.List)!=1||!types.Identical(p.Info.TypeOf(lit),fn)||
				fn.Params().Len()!=1||fn.Results().Len()!=1||!types.Identical(fn.Params().At(0).Type(),q.layout.element)||
				fn.Results().At(0).Type()!=types.Typ[types.Bool]{return ""}
			ret,_:=lit.Body.List[0].(*ast.ReturnStmt)
			if ret==nil||len(ret.Results)!=1{return ""}
			value:=p.Info.Types[ast.Unparen(ret.Results[0])].Value
			if value==nil||value.Kind()!=constant.Bool{return ""}
			args=append(args,fmt.Sprintf("Some(&mut |_g_pred_item: %s| %t)",q.layout.rustElement,constant.BoolVal(value)))
			continue
		}
		if r.scalar(want)==""||!types.Identical(types.Default(p.Info.TypeOf(x)),want)||!r.callFreeScalar(x){return ""}
		code:=r.expr(x)
		if code==""{return ""}
		args=append(args,code)
	}
	tail:=""
	if len(args)>0{tail=", "+strings.Join(args,", ")}
	return r.symbol+"::"+name(f.Name())+"(_g_owner.clone()"+tail+")"
}
func(r *preparedScalarSliceOwnerRoot) callFreeScalar(x ast.Expr)bool{
	if x==nil{return false}
	p:=r.producer.p
	if p.Info.Types[ast.Unparen(x)].Value!=nil{return true}
	id,_:=ast.Unparen(x).(*ast.Ident)
	if id!=nil{
		v,_:=p.Info.Uses[id].(*types.Var)
		return v!=nil&&v!=r.owner&&v!=r.handle&&!v.IsField()&&v.Parent()!=p.Type.Scope()&&r.scalar(v.Type())!=""
	}
	switch a:=ast.Unparen(x).(type){
	case *ast.BinaryExpr:return r.callFreeScalar(a.X)&&r.callFreeScalar(a.Y)
	case *ast.UnaryExpr:return r.callFreeScalar(a.X)
	}
	return false
}
func(r *preparedScalarSliceOwnerRoot) expr(raw ast.Expr)string{
	if raw==nil{return ""}
	p:=r.producer.p
	raw=ast.Unparen(raw)
	tv:=p.Info.Types[raw]
	if tv.Value!=nil{
		switch tv.Value.Kind(){
		case constant.Int:
			n,ok:=constant.Int64Val(tv.Value)
			if !ok{return ""}
			if scalarSliceOwnerInt(tv.Type){return fmt.Sprintf("%di64",n)}
			if types.Identical(tv.Type,types.Typ[types.Int32]){return fmt.Sprintf("%di32",n)}
		case constant.String:return "crate::go_string::Str::new("+rustByteLiteral(constant.StringVal(tv.Value))+")"
		case constant.Bool:return fmt.Sprint(constant.BoolVal(tv.Value))
		}
		return ""
	}
	switch n:=raw.(type){
	case *ast.Ident:
		v,_:=p.Info.Uses[n].(*types.Var)
		if v==nil||v==r.owner||v==r.handle||r.scalar(v.Type())==""||v.Parent()==p.Type.Scope(){return ""}
		code:=name(v.Name())
		if v.Type()==types.Typ[types.String]{code+=".clone()"}
		return code
	case *ast.BinaryExpr:
		if n.Op!=token.LAND&&n.Op!=token.LOR&&!r.callFreeScalar(n.X)&&!r.callFreeScalar(n.Y){return ""}
		a,b:=r.expr(n.X),r.expr(n.Y)
		if a==""||b==""{return ""}
		switch n.Op{
		case token.ADD,token.SUB,token.MUL,token.REM:
			if !scalarSliceOwnerInt(p.Info.TypeOf(n.X))||!scalarSliceOwnerInt(p.Info.TypeOf(n.Y)){return ""}
			method:=map[token.Token]string{token.ADD:"wrapping_add",token.SUB:"wrapping_sub",token.MUL:"wrapping_mul",token.REM:"wrapping_rem"}[n.Op]
			return "("+a+")."+method+"("+b+")"
		case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ,token.LAND,token.LOR:
			return "("+a+" "+n.Op.String()+" "+b+")"
		}
	case *ast.UnaryExpr:
		x:=r.expr(n.X);if x==""{return ""}
		if n.Op==token.SUB&&scalarSliceOwnerInt(p.Info.TypeOf(n.X)){return "("+x+").wrapping_neg()"}
		if n.Op==token.NOT&&scalarSliceOwnerBool(p.Info.TypeOf(n.X)){return "!("+x+")"}
	case *ast.CallExpr:
		if n.Ellipsis.IsValid(){return ""}
		if id,ok:=ast.Unparen(n.Fun).(*ast.Ident);ok&&p.Info.Uses[id]==types.Universe.Lookup("len"){
			if len(n.Args)!=1{return ""}
			sel,_:=ast.Unparen(n.Args[0]).(*ast.SelectorExpr)
			if sel==nil||scalarSliceOwnerIdent(p,sel.X)!=r.owner{return ""}
			pick:=p.Info.Selections[sel]
			if pick==nil||pick.Kind()!=types.FieldVal||len(pick.Index())!=1{return ""}
			owner,_:=mutableNamedRecord(pick.Recv())
			f,_:=pick.Obj().(*types.Var)
			if owner==nil||!types.Identical(owner,r.producer.layout.named)||f==nil||
				r.producer.layout.byOrigin[f.Origin()]!=r.producer.layout.slot{return ""}
			return "_g_owner.with(|v| v."+name(f.Name())+".len())"
		}
		return r.method(n)
	}
	return ""
}
func(r *preparedScalarSliceOwnerRoot) testDiagnostic(stmt *ast.ExprStmt)string{
	p:=r.producer.p
	call,_:=ast.Unparen(stmt.X).(*ast.CallExpr)
	if call==nil||call.Ellipsis.IsValid(){return ""}
	sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel==nil||scalarSliceOwnerIdent(p,sel.X)!=r.handle{return ""}
	pick:=p.Info.Selections[sel]
	if pick==nil||pick.Kind()!=types.MethodVal||!standardTestT(pick.Recv()){return ""}
	f,_:=pick.Obj().(*types.Func)
	if f==nil||f.Pkg()==nil||f.Pkg().Path()!="testing"{return ""}
	fatal,formatted:=f.Name()=="Fatal"||f.Name()=="Fatalf",f.Name()=="Errorf"||f.Name()=="Fatalf"
	if f.Name()!="Error"&&f.Name()!="Errorf"&&!fatal{return ""}
	sig,_:=f.Type().(*types.Signature)
	if sig==nil||sig.Recv()==nil||!sig.Variadic()||sig.Results().Len()!=0{return ""}
	arity:=1
	if formatted{
		arity=2
		if sig.Params().Len()!=arity||sig.Params().At(0).Type()!=types.Typ[types.String]{return ""}
	}
	if sig.Params().Len()!=arity{return ""}
	rest,_:=sig.Params().At(arity-1).Type().(*types.Slice)
	if rest==nil||!types.Identical(rest.Elem(),types.Universe.Lookup("any").Type()){return ""}
	idx:=pick.Index()
	if len(idx)==1{
		if !types.Identical(sig.Recv().Type(),pick.Recv()){return ""}
	}else if len(idx)==2{
		ptr,_:=types.Unalias(pick.Recv()).(*types.Pointer)
		if ptr==nil{return ""}
		n,_:=types.Unalias(ptr.Elem()).(*types.Named)
		if n==nil||n.Obj().Pkg()!=f.Pkg(){return ""}
		st,_:=n.Underlying().(*types.Struct)
		if st==nil||idx[0]<0||idx[0]>=st.NumFields(){return ""}
		field:=st.Field(idx[0])
		common,_:=types.Unalias(field.Type()).(*types.Named)
		if !field.Embedded()||field.Name()!="common"||common==nil||common.Obj().Pkg()!=f.Pkg()||
			common.Obj().Name()!="common"||!types.Identical(sig.Recv().Type(),types.NewPointer(common)){return ""}
	}else{return ""}
	var args []string
	var isString []bool
	var out strings.Builder
	out.WriteString("{\n")
	start:=0
	format:=""
	if formatted{
		if len(call.Args)==0{return ""}
		v:=p.Info.Types[ast.Unparen(call.Args[0])].Value
		if v==nil||v.Kind()!=constant.String{return ""}
		format=constant.StringVal(v)
		start=1
	}
	other:=0
	for _,x:=range call.Args[start:]{
		// A real method observation may be interleaved only with
		// constant or stable ordinary scalar-local operands, never
		// a second receiver evaluation whose order remains unproved.
		if !r.callFreeScalar(x){other++}
		if other>1{return ""}
		code:=r.expr(x)
		t:=p.Info.TypeOf(x)
		if code==""||r.scalar(t)==""{return ""}
		local:=r.fresh("diag_arg")
		fmt.Fprintf(&out,"let %s = %s;\n",local,code)
		args=append(args,local)
		isString=append(isString,types.Default(t)==types.Typ[types.String])
	}
	data:=r.fresh("diag_text")
	fmt.Fprintf(&out,"let mut %s = Vec::<u8>::new();\n",data)
	appendArg:=func(i int){
		if isString[i]{fmt.Fprintf(&out,"%s.extend_from_slice(%s.bytes());\n",data,args[i])}else{
			fmt.Fprintf(&out,"%s.extend_from_slice(%s.to_string().as_bytes());\n",data,args[i])
		}
	}
	if !formatted{
		for i:=range args{if i>0{fmt.Fprintf(&out,"%s.push(32);\n",data)};appendArg(i)}
	}else{
		at,arg:=0,0
		for i:=0;i<len(format);i++{
			if format[i]!='%'{continue}
			if i>at{fmt.Fprintf(&out,"%s.extend_from_slice(%s);\n",data,rustByteLiteral(format[at:i]))}
			i++
			if i>=len(format){return ""}
			if format[i]=='%'{fmt.Fprintf(&out,"%s.push(37);\n",data)}else{
				if arg>=len(args)||format[i]!='v'&&(format[i]!='d'||!scalarSliceOwnerInt(p.Info.TypeOf(call.Args[arg+start]))){return ""}
				appendArg(arg);arg++
			}
			at=i+1
		}
		if arg!=len(args){return ""}
		if at<len(format){fmt.Fprintf(&out,"%s.extend_from_slice(%s);\n",data,rustByteLiteral(format[at:]))}
	}
	fmt.Fprintf(&out,"_g_failed.set(true); eprintln!(\"{}\",String::from_utf8_lossy(&%s));\n",data)
	if fatal{out.WriteString("return;\n")} // the root's enclosing ordinary failure-latch closure
	out.WriteString("}\n")
	return out.String()
}
func(r *preparedScalarSliceOwnerRoot) staticInt(x ast.Expr)(int64,bool){
	p:=r.producer.p
	v:=p.Info.Types[ast.Unparen(x)].Value
	if v!=nil&&v.Kind()==constant.Int&&scalarSliceOwnerInt(p.Info.TypeOf(x)){return constant.Int64Val(v)}
	id,_:=ast.Unparen(x).(*ast.Ident)
	if id==nil{return 0,false}
	obj,_:=p.Info.Uses[id].(*types.Var)
	n,ok:=r.known[obj]
	return n,ok
}
func(r *preparedScalarSliceOwnerRoot) validateLoop(n *ast.ForStmt)bool{
	p:=r.producer.p
	init,_:=n.Init.(*ast.AssignStmt)
	cond,_:=n.Cond.(*ast.BinaryExpr)
	post,_:=n.Post.(*ast.IncDecStmt)
	if init==nil||init.Tok!=token.DEFINE||len(init.Lhs)!=1||len(init.Rhs)!=1||cond==nil||post==nil||n.Body==nil{return false}
	id,_:=ast.Unparen(init.Lhs[0]).(*ast.Ident)
	slot,_:=p.Info.Defs[id].(*types.Var)
	if slot==nil||slot.Type()!=types.Typ[types.Int]||scalarSliceOwnerIdent(p,cond.X)!=slot||
		scalarSliceOwnerIdent(p,post.X)!=slot{return false}
	a,ok:=r.staticInt(init.Rhs[0]);b,found:=r.staticInt(cond.Y)
	if !ok||!found||a< -256||a>256||b< -256||b>256{return false}
	bound,_:=scalarSliceOwnerIdent(p,cond.Y).(*types.Var)
	delta:=int64(1)
	if post.Tok==token.DEC{delta=-1}
	count:=int64(-1)
	switch cond.Op{
	case token.LSS:if delta==1{count=b-a}
	case token.LEQ:if delta==1{count=b-a+1}
	case token.GTR:if delta==-1{count=a-b}
	case token.GEQ:if delta==-1{count=a-b+1}
	}
	if count<0||count>256{return false}
	// The actual loop induction variable and any source local bound
	// cannot be reassigned or addressed in its body. Calls mutate only
	// the separately held actual owner, not either integer local.
	stable:=true
	ast.Inspect(n.Body,func(node ast.Node)bool{
		var targets []ast.Expr
		switch n:=node.(type){
		case *ast.AssignStmt:targets=n.Lhs
		case *ast.IncDecStmt:targets=[]ast.Expr{n.X}
		case *ast.UnaryExpr:if n.Op==token.AND{targets=[]ast.Expr{n.X}}
		case *ast.FuncLit:stable=false
		}
		for _,x:=range targets{v:=scalarSliceOwnerIdent(p,x);if v==slot||bound!=nil&&v==bound{stable=false}}
		return stable
	})
	return stable
}
func(r *preparedScalarSliceOwnerRoot) seq(stmts []ast.Stmt)(string,bool){
	var out strings.Builder
	for _,stmt:=range stmts{
		code,ok:=r.stmt(stmt)
		if !ok{return "",false}
		out.WriteString(code)
	}
	return out.String(),true
}
func(r *preparedScalarSliceOwnerRoot) stmt(raw ast.Stmt)(string,bool){
	p:=r.producer.p
	switch n:=raw.(type){
	case *ast.AssignStmt:
		if len(n.Lhs)!=1||len(n.Rhs)!=1||n.Tok!=token.ASSIGN&&n.Tok!=token.DEFINE{return "",false}
		id,_:=n.Lhs[0].(*ast.Ident)
		if id==nil{return "",false}
		v,_:=p.Info.Uses[id].(*types.Var)
		if n.Tok==token.DEFINE{v,_=p.Info.Defs[id].(*types.Var)}
		if v==nil||v==r.owner||v==r.handle||r.scalar(v.Type())==""{return "",false}
		code:=r.expr(n.Rhs[0]);if code==""{return "",false}
		value,known:=r.staticInt(n.Rhs[0])
		delete(r.known,v)
		if n.Tok==token.DEFINE&&known{r.known[v]=value}
		if n.Tok==token.DEFINE{return "let mut "+name(v.Name())+": "+r.scalar(v.Type())+" = "+code+";\n",true}
		return name(v.Name())+" = "+code+";\n",true
	case *ast.IncDecStmt:
		v,_:=scalarSliceOwnerIdent(p,n.X).(*types.Var)
		if v==nil||v==r.owner||v==r.handle||v.Type()!=types.Typ[types.Int]{return "",false}
		method:="wrapping_add";if n.Tok==token.DEC{method="wrapping_sub"}
		delete(r.known,v)
		x:=name(v.Name())
		return x+" = "+x+"."+method+"(1i64);\n",true
	case *ast.ExprStmt:
		call,_:=ast.Unparen(n.X).(*ast.CallExpr)
		code:=r.method(call)
		if code!=""{return code+";\n",true}
		code=r.testDiagnostic(n)
		return code,code!=""
	case *ast.IfStmt:
		if n.Init!=nil||n.Else!=nil{return "",false}
		cond:=r.expr(n.Cond)
		before:=map[*types.Var]int64{}
		for v,k:=range r.known{before[v]=k}
		body,ok:=r.seq(n.Body.List)
		// A condition's body may not execute. Keep a known outer
		// loop bound only when both paths agree; never branch-fold.
		for v,k:=range r.known{if prior,has:=before[v];!has||prior!=k{delete(r.known,v)}}
		if cond==""||!ok{return "",false}
		return "if "+cond+" {\n"+body+"}\n",true
	case *ast.ForStmt:
		if !r.validateLoop(n){return "",false}
		init,ok:=r.stmt(n.Init)
		if !ok{return "",false}
		cond:=r.expr(n.Cond)
		body,ok:=r.seq(n.Body.List)
		if !ok||cond==""{return "",false}
		post,ok:=r.stmt(n.Post)
		if !ok{return "",false}
		return "{\n"+init+"while "+cond+" {\n{\n"+body+"}\n"+post+"}\n}\n",true
	}
	return "",false
}
func prepareScalarSliceOwnerRoot(producer *preparedScalarSliceOwnerModule,file *ast.File,root *ast.FuncDecl,symbol string)(*preparedScalarSliceOwnerRoot,string){
	if producer==nil||producer.p==nil||file==nil||root==nil||root.Body==nil||len(root.Body.List)<2||symbol==""||
		!looksLikeGoTest(root.Name.Name,"Test")||!testingParam(producer.p,root,"T"){return nil,""}
	p:=producer.p
	present:=false
	for _,raw:=range file.Decls{present=present||raw==root}
	if !present{return nil,""}
	f,_:=p.Info.Defs[root.Name].(*types.Func)
	if f==nil||f.Pkg()!=p.Type{return nil,""}
	r:=&preparedScalarSliceOwnerRoot{producer:producer,file:file,root:root,symbol:symbol,
		handle:f.Type().(*types.Signature).Params().At(0),known:map[*types.Var]int64{}}
	switch n:=root.Body.List[0].(type){
	case *ast.DeclStmt:
		d,_:=n.Decl.(*ast.GenDecl)
		if d==nil||d.Tok!=token.VAR||len(d.Specs)!=1{return nil,""}
		v,_:=d.Specs[0].(*ast.ValueSpec)
		if v==nil||len(v.Names)!=1||len(v.Values)!=0{return nil,""}
		r.owner,_=p.Info.Defs[v.Names[0]].(*types.Var)
		if r.owner!=nil{_,r.nilOwner=mutableNamedRecord(r.owner.Type())}
	case *ast.AssignStmt:
		if n.Tok!=token.DEFINE||len(n.Lhs)!=1||len(n.Rhs)!=1{return nil,""}
		id,_:=n.Lhs[0].(*ast.Ident)
		r.owner,_=p.Info.Defs[id].(*types.Var)
		call,_:=ast.Unparen(n.Rhs[0]).(*ast.CallExpr)
		if call==nil||call.Ellipsis.IsValid()||len(call.Args)!=1{return nil,""}
		builtin,_:=call.Fun.(*ast.Ident)
		if builtin==nil||p.Info.Uses[builtin]!=types.Universe.Lookup("new")||
			!types.Identical(p.Info.TypeOf(call.Args[0]),producer.layout.named)||
			!types.Identical(p.Info.TypeOf(call),types.NewPointer(producer.layout.named)){return nil,""}
	default:return nil,""
	}
	if r.owner==nil||r.owner.Name()=="_"||r.owner.Pkg()!=p.Type{return nil,""}
	n,_:=mutableNamedRecord(r.owner.Type())
	if n==nil||!types.Identical(n,producer.layout.named){return nil,""}
	body,ok:=r.seq(root.Body.List[1:])
	if !ok{return nil,""}
	owner:="crate::go_ptr::Ptr::new("+symbol+"::default())"
	if r.nilOwner{owner="crate::go_ptr::Ptr::<"+symbol+">::default()"}
	return r,"#[test]\nfn "+name(root.Name.Name)+"() {\nlet _g_owner = "+owner+";\nlet _g_failed = std::cell::Cell::new(false);\n(|| {\n"+body+"})();\nassert!(!_g_failed.get(),\"Go test reported one or more errors\");\n}\n"
}
