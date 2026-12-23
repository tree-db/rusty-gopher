package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"strings"
)

// A scoped, source-driven printer over one exact external value wrapper.
// The printer's only caller must be its checked local Example, so the
// stock fmt.Print sink can use the ordinary scoped example stdout capture.
type preparedExternalBoardPrinter struct {
	example *preparedExternalSharedValueExample
	fn *types.Func
	receiver, builder *types.Var
	width, height, get *types.Func
	record, source string
}

type externalBoardRender struct {
	c *Compiler
	p *Package
	q *preparedExternalBoardPrinter
	formats map[*ast.ExprStmt]localBuilderFormat
	locals map[*types.Var]bool
}

func (r externalBoardRender) scope() externalBoardRender {
	m:=map[*types.Var]bool{}
	for v:=range r.locals {m[v]=true}
	r.locals=m
	return r
}

func externalBoardConst(tv types.TypeAndValue) string {
	if tv.Value==nil||tv.Type==nil {return ""}
	if types.Identical(types.Default(tv.Type),types.Typ[types.Uint8]) && tv.Value.Kind()==constant.Int {
		if v,ok:=constant.Uint64Val(tv.Value);ok&&v<=255 {return fmt.Sprintf("%du8",v)}
		return ""
	}
	switch types.Default(tv.Type) {
	case types.Typ[types.Int]:
		if tv.Value.Kind()==constant.Int {if v,ok:=constant.Int64Val(tv.Value);ok{return fmt.Sprintf("%di64",v)}}
	case types.Typ[types.String]:
		if tv.Value.Kind()==constant.String {return "crate::go_string::Str::new("+rustByteLiteral(constant.StringVal(tv.Value))+")"}
	}
	return ""
}

func (r externalBoardRender) providerMethod(n *ast.CallExpr, expected *types.Func) string {
	q,p:=r.q,r.p
	if n==nil||expected==nil||n.Ellipsis.IsValid() {return ""}
	sel,_:=ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if sel==nil||!q.example.layout.directSelection(p,sel.X,q.receiver) {return ""}
	pick:=p.Info.Selections[sel]
	if pick==nil||pick.Kind()!=types.MethodVal||pick.Indirect()||len(pick.Index())!=1||
		!types.Identical(pick.Recv(),q.example.layout.inner.named) {return ""}
	f,_:=pick.Obj().(*types.Func)
	sig,_:=pick.Type().(*types.Signature)
	if f==nil||f.Origin()!=expected.Origin()||sig==nil||sig.Variadic()||
		len(n.Args)!=sig.Params().Len()||sig.Results().Len()!=1 {return ""}
	var out strings.Builder
	out.WriteString("{ let _g_receiver = "+name(q.receiver.Name())+"."+name(q.example.layout.field.Name())+".clone(); ")
	args:=[]string{"_g_receiver"}
	for i,x:=range n.Args {
		if !types.Identical(p.Info.TypeOf(x),types.Typ[types.Int]) {return ""}
		arg:=r.expr(x)
		if arg=="" {return ""}
		slot:=fmt.Sprintf("_g_coord%d",i)
		fmt.Fprintf(&out,"let %s = %s; ",slot,arg)
		args=append(args,slot)
	}
	out.WriteString(q.record+"::"+name(f.Name())+"("+strings.Join(args,", ")+") }")
	return out.String()
}

func (r externalBoardRender) expr(x ast.Expr) string {
	if x==nil {return ""}
	x=ast.Unparen(x)
	info:=r.p.Info
	if tv:=info.Types[x];tv.Value!=nil {return externalBoardConst(tv)}
	switch n:=x.(type) {
	case *ast.Ident:
		v,_:=info.Uses[n].(*types.Var)
		if r.locals[v]&&(types.Identical(v.Type(),types.Typ[types.Int])||types.Identical(v.Type(),types.Typ[types.Uint8])) {return name(v.Name())}
	case *ast.BinaryExpr:
		a,b:=r.expr(n.X),r.expr(n.Y)
		if a==""||b=="" {return ""}
		l,rt:=types.Unalias(types.Default(info.TypeOf(n.X))),types.Unalias(types.Default(info.TypeOf(n.Y)))
		if !types.Identical(l,rt) {return ""}
		if l==types.Typ[types.Int] && n.Op==token.REM {
			v:=info.Types[ast.Unparen(n.Y)].Value
			if v==nil||v.Kind()!=constant.Int {return ""}
			k,ok:=constant.Int64Val(v)
			if !ok||k<=0 {return ""}
			return "("+a+" % "+b+")"
		}
		if (types.Identical(l,types.Typ[types.Int])||types.Identical(l,types.Typ[types.Uint8]))&&n.Op==token.EQL {
			return "("+a+" == "+b+")"
		}
	case *ast.CallExpr:
		// The exact direct cell reader is allowed only with actual
		// integer coordinate operands and its checked provider method.
		return r.providerMethod(n,r.q.get)
	}
	return ""
}

func (r externalBoardRender) builderCall(n *ast.CallExpr, method string) bool {
	if n==nil||n.Ellipsis.IsValid() {return false}
	p,q:=r.p,r.q
	sel,_:=ast.Unparen(n.Fun).(*ast.SelectorExpr)
	if sel==nil||listIdent(p.Info,sel.X)!=q.builder {return false}
	m:=p.Info.Selections[sel]
	if m==nil||m.Kind()!=types.MethodVal||len(m.Index())!=1||m.Obj().Pkg()==nil||m.Obj().Pkg().Path()!="strings"||
		m.Obj().Name()!=method||!types.Identical(m.Recv(),q.builder.Type()) {return false}
	sig,_:=m.Obj().Type().(*types.Signature)
	if sig==nil||sig.Recv()==nil||sig.Variadic() {return false}
	ptr,_:=types.Unalias(sig.Recv().Type()).(*types.Pointer)
	if ptr==nil||!types.Identical(ptr.Elem(),q.builder.Type())||sig.Params().Len()!=len(n.Args) {return false}
	switch method {
	case "String":
		return len(n.Args)==0&&sig.Results().Len()==1&&types.Identical(sig.Results().At(0).Type(),types.Typ[types.String])
	case "WriteString":
		return len(n.Args)==1&&types.Identical(sig.Params().At(0).Type(),types.Typ[types.String])&&sig.Results().Len()==2&&
			types.Identical(sig.Results().At(0).Type(),types.Typ[types.Int])&&goError(sig.Results().At(1).Type())
	case "WriteByte":
		return len(n.Args)==1&&types.Identical(sig.Params().At(0).Type(),types.Typ[types.Uint8])&&sig.Results().Len()==1&&
			goError(sig.Results().At(0).Type())
	}
	return false
}

func (r externalBoardRender) sequence(stmts []ast.Stmt) (string,bool) {
	var out strings.Builder
	for _,s:=range stmts {
		code,ok:=r.statement(s)
		if !ok {return "",false}
		out.WriteString(code)
	}
	return out.String(),true
}

func (r externalBoardRender) statement(s ast.Stmt) (string,bool) {
	q,p:=r.q,r.p
	switch n:=s.(type) {
	case *ast.ForStmt:
		init,_:=n.Init.(*ast.AssignStmt)
		cond,_:=ast.Unparen(n.Cond).(*ast.BinaryExpr)
		post,_:=n.Post.(*ast.IncDecStmt)
		if init==nil||init.Tok!=token.DEFINE||len(init.Lhs)!=1||len(init.Rhs)!=1||cond==nil||
			cond.Op!=token.LSS||post==nil||post.Tok!=token.INC||n.Body==nil {return "",false}
		v,_:=p.Info.Defs[sharedValueIdent(init.Lhs[0])].(*types.Var)
		tv:=p.Info.Types[ast.Unparen(init.Rhs[0])].Value
		if v==nil||v.Name()=="_"||r.locals[v]||v.Type()!=types.Typ[types.Int]||tv==nil||tv.Kind()!=constant.Int||
			constant.Sign(tv)!=0||listIdent(p.Info,cond.X)!=v||listIdent(p.Info,post.X)!=v {return "",false}
		bound:=sharedValueSliceConstructorCall(cond.Y)
		code:=r.providerMethod(bound,q.height)
		if code=="" {code=r.providerMethod(bound,q.width)}
		if code=="" {return "",false}
		child:=r.scope();child.locals[v]=true
		body,ok:=child.sequence(n.Body.List)
		if !ok {return "",false}
		counter:=name(v.Name())
		// Go re-evaluates the original loop bound every iteration.
		// Keep the original body scope inside the loop post's scope.
		return "{ let mut "+counter+" = 0i64; while "+counter+" < "+code+" {\n{\n"+body+
			"}\n"+counter+" = "+counter+".wrapping_add(1);\n}\n}\n",true
	case *ast.IfStmt:
		if n.Init!=nil||n.Body==nil||types.Default(p.Info.TypeOf(n.Cond))!=types.Typ[types.Bool] {return "",false}
		cond:=r.expr(n.Cond)
		left,ok:=r.scope().sequence(n.Body.List)
		if cond==""||!ok {return "",false}
		code:="if "+cond+" {\n"+left+"}"
		if n.Else!=nil {
			b,_:=n.Else.(*ast.BlockStmt)
			if b==nil {return "",false}
			right,ok:=r.scope().sequence(b.List)
			if !ok {return "",false}
			code+=" else {\n"+right+"}"
		}
		return code+"\n",true
	case *ast.AssignStmt:
		if n.Tok!=token.DEFINE||len(n.Lhs)!=1||len(n.Rhs)!=1 {return "",false}
		v,_:=p.Info.Defs[sharedValueIdent(n.Lhs[0])].(*types.Var)
		if v==nil||v.Name()=="_"||r.locals[v]||!types.Identical(v.Type(),types.Typ[types.Uint8]) {return "",false}
		call:=sharedValueSliceConstructorCall(n.Rhs[0])
		value:=r.providerMethod(call,q.get)
		if value=="" {return "",false}
		r.locals[v]=true
		return "let "+name(v.Name())+" = "+value+";\n",true
	case *ast.ExprStmt:
		call:=externalSharedValueExprCall(n)
		if call==nil {return "",false}
		if r.builderCall(call,"WriteString")||r.builderCall(call,"WriteByte") {
			tv:=p.Info.Types[ast.Unparen(call.Args[0])]
			value:=externalBoardConst(tv)
			if value=="" {return "",false}
			method:="write_string"
			if r.builderCall(call,"WriteByte") {method="write_byte"}
			return "let _ = "+name(q.builder.Name())+"."+method+"("+value+");\n",true
		}
		if proof,ok:=r.formats[n];ok&&proof.owner==q.builder&&proof.typ==types.Typ[types.Uint8]&&proof.left==""&&proof.right==""&&
			stockLocalBuilderFprint(r.c.standardImportedFunc(p,call)) {
			value:=r.expr(proof.value)
			if value=="" {return "",false}
			return "{ let _g_item = "+value+"; let _ = "+name(q.builder.Name())+
				".write_string(crate::go_string::display(_g_item)); }\n",true
		}
	}
	return "",false
}

func prepareExternalBoardPrinter(c *Compiler, ex *preparedExternalSharedValueExample, provider *Package,
	d *ast.FuncDecl, width,height,get *types.Func, methods map[*ast.FuncDecl]preparedSharedValueSliceBody, providerSymbol string) *preparedExternalBoardPrinter {
	if c==nil||ex==nil||provider==nil||d==nil||d.Recv==nil||d.Body==nil||len(d.Body.List)<2||
		ex.layout==nil||ex.layout.inner==nil||ex.p==nil||providerSymbol==""||width==nil||height==nil||get==nil||width==height||width==get||height==get||
		c.pkgs["fmt"]!=nil||c.pkgs["strings"]!=nil||c.pkgs["io"]!=nil {return nil}
	p:=ex.p
	if len(p.Files)!=1||p.Info==nil||p.Type==nil {return nil}
	haveType,haveRoot,haveMethod:=false,false,false
	for _,decl:=range p.Files[0].Decls {
		switch x:=decl.(type) {
		case *ast.GenDecl:
			if x.Tok==token.IMPORT {
				for _,raw:=range x.Specs {
					im,_:=raw.(*ast.ImportSpec)
					if im==nil {return nil}
					obj:=testImportObject(p,im)
					if obj==nil||obj.Name()=="_"||obj.Name()=="."||obj.Imported()==nil {return nil}
					path:=obj.Imported().Path()
					if obj.Imported()!=provider.Type&&path!="fmt"&&path!="strings" {return nil}
				}
				continue
			}
			if x.Tok!=token.TYPE||len(x.Specs)!=1||haveType {return nil}
			spec,_:=x.Specs[0].(*ast.TypeSpec)
			if spec==nil||p.Info.Defs[spec.Name]!=ex.layout.named.Obj() {return nil}
			haveType=true
		case *ast.FuncDecl:
			if x==ex.root&&!haveRoot {haveRoot=true
			} else if x==d&&!haveMethod {haveMethod=true
			} else {return nil}
		default:
			return nil
		}
	}
	if !haveType||!haveRoot||!haveMethod {return nil}
	f,_:=p.Info.Defs[d.Name].(*types.Func)
	if f==nil||externalSharedValuePrinterCall(p,ex.print,ex.holder,f)==nil {return nil}
	sig,_:=f.Type().(*types.Signature)
	if sig==nil||sig.Recv()==nil||!types.Identical(sig.Recv().Type(),ex.layout.named)||sig.Variadic()||
		sig.Params().Len()!=0||sig.Results().Len()!=0||sig.Recv().Name()=="_"||sig.Recv().Name()=="" {return nil}
	for _, role:=range []struct{fn *types.Func; argc int; result types.Type}{
		{width,0,types.Typ[types.Int]},{height,0,types.Typ[types.Int]},{get,2,types.Typ[types.Uint8]},
	} {
		if role.fn.Pkg()!=provider.Type {return nil}
		found:=false
		for decl,body:=range methods {
			m,_:=provider.Info.Defs[decl.Name].(*types.Func)
			if m!=nil&&m.Origin()==role.fn.Origin()&&strings.HasPrefix(body.code,"impl "+providerSymbol+" {\n") {found=true}
		}
		if !found {return nil}
		found=false
		named:=ex.layout.inner.named
		for i:=0;i<named.NumMethods();i++ {
			m:=named.Method(i)
			if m.Origin()!=role.fn.Origin() {continue}
			s:=m.Type().(*types.Signature)
			if s.Recv()==nil||!types.Identical(s.Recv().Type(),named)||s.Variadic()||s.Params().Len()!=role.argc||
				s.Results().Len()!=1||!types.Identical(s.Results().At(0).Type(),role.result) {return nil}
			for j:=0;j<s.Params().Len();j++ {if s.Params().At(j).Type()!=types.Typ[types.Int] {return nil}}
			found=true
		}
		if !found {return nil}
	}
	first,_:=d.Body.List[0].(*ast.DeclStmt)
	if first==nil {return nil}
	gen,_:=first.Decl.(*ast.GenDecl)
	if gen==nil||gen.Tok!=token.VAR||len(gen.Specs)!=1 {return nil}
	spec,_:=gen.Specs[0].(*ast.ValueSpec)
	if spec==nil||len(spec.Names)!=1||len(spec.Values)!=0||spec.Type==nil {return nil}
	b,_:=p.Info.Defs[spec.Names[0]].(*types.Var)
	e:=Emitter{c:c,p:p}
	if b==nil||!e.stringBuilderValue(b.Type())||b.Name()=="_" {return nil}
	formats:=e.prepareConcreteLocalBuilderFormats(d)
	if len(formats)==0 {return nil}
	for _,plan:=range formats {if plan.owner!=b {return nil}}
	// The Example's exact method call is the only retained caller. A
	// stored method value or another root may not receive example stdout.
	sel:=ast.Unparen(ex.print.Fun).(*ast.SelectorExpr)
	for id,obj:=range p.Info.Uses {
		if m,ok:=obj.(*types.Func);ok&&m.Origin()==f.Origin()&&id!=sel.Sel {return nil}
	}
	q:=&preparedExternalBoardPrinter{example:ex,fn:f,receiver:sig.Recv(),builder:b,width:width,height:height,get:get,
		record:"crate::"+packageName(provider.ImportPath)+"::"+providerSymbol}
	r:=externalBoardRender{c:c,p:p,q:q,formats:formats,locals:map[*types.Var]bool{}}
	body,ok:=r.sequence(d.Body.List[1:len(d.Body.List)-1])
	last:=externalSharedValueExprCall(d.Body.List[len(d.Body.List)-1])
	if !ok||last==nil||last.Ellipsis.IsValid()||len(last.Args)!=1||
		!r.builderCall(sharedValueSliceConstructorCall(last.Args[0]),"String") {return nil}
	std:=c.standardImportedFunc(p,last)
	if std==nil||std.Pkg()==nil||std.Pkg().Path()!="fmt"||std.Pkg().Scope().Lookup("Print")!=std {return nil}
	outSig:=std.Type().(*types.Signature)
	if !outSig.Variadic()||outSig.Recv()!=nil||outSig.Params().Len()!=1||outSig.Results().Len()!=2||
		!types.Identical(outSig.Params().At(0).Type(),types.NewSlice(types.Universe.Lookup("any").Type()))||
		outSig.Results().At(0).Type()!=types.Typ[types.Int]||!goError(outSig.Results().At(1).Type()) {return nil}
	q.source="impl "+ex.layout.symbol+" {\npub fn "+name(f.Name())+"("+name(q.receiver.Name())+": Self) {\nlet "+
		name(b.Name())+" = crate::go_io::StringBuilder::new();\n"+body+
		"let _g_board = "+name(b.Name())+".string(); crate::go_example::append(_g_board.bytes());\n}\n}\n"
	return q
}

// Render the actual constructor constant operands as independently
// allocated Go-shaped live rows, then the direct original setter and
// sole external printer invocation. A future Example root wrapper must
// use the original go/doc expectation and its ordinary capture protocol.
// No table of final lines or precomputed final board participates here.
func renderPreparedExternalBoardExample(q *preparedExternalBoardPrinter, ex *preparedExternalSharedValueExample,
	jagged *preparedSharedValueJagged, setter *types.Func) string {
	if q==nil||ex==nil||q.example!=ex||q.source==""||jagged==nil||setter==nil||
		ex.layout==nil||jagged.row!=ex.layout.inner||!jagged.boundedUse(ex.p,ex.constructor) {return ""}
	p:=ex.p
	if externalSharedValuePrinterCall(p,ex.print,ex.holder,q.fn)==nil||len(ex.update.Args)!=3 {return ""}
	sel,_:=ast.Unparen(ex.update.Fun).(*ast.SelectorExpr)
	if sel==nil||!ex.layout.directSelection(p,sel.X,ex.holder) {return ""}
	pick:=p.Info.Selections[sel]
	if pick==nil||pick.Kind()!=types.MethodVal {return ""}
	f,_:=pick.Obj().(*types.Func)
	if f==nil||f.Origin()!=setter.Origin() {return ""}
	var dims []string
	for _,arg:=range ex.constructor.Args[:2] {
		x:=externalBoardConst(p.Info.Types[ast.Unparen(arg)])
		if x=="" {return ""}
		dims=append(dims,x)
	}
	w,wok:=constant.Int64Val(p.Info.Types[ast.Unparen(ex.constructor.Args[0])].Value)
	h,hok:=constant.Int64Val(p.Info.Types[ast.Unparen(ex.constructor.Args[1])].Value)
	if !wok||!hok||!smallExternalByteRows(p,ex.constructor.Args[2],w,h) {return ""}
	matrix:=ast.Unparen(ex.constructor.Args[2]).(*ast.CompositeLit)
	var rows []string
	for _,raw:=range matrix.Elts {
		row:=ast.Unparen(raw).(*ast.CompositeLit)
		var items []string
		for _,item:=range row.Elts {
			code:=externalBoardConst(p.Info.Types[ast.Unparen(item)])
			if code=="" {return ""}
			items=append(items,code)
		}
		rows=append(rows,"crate::go_slice::Slice::<u8>::literal(vec!["+strings.Join(items,",")+"])")
	}
	dims=append(dims,"crate::go_slice::Slice::<crate::go_slice::Slice<u8>>::literal(vec!["+strings.Join(rows,",")+"])")
	prefix:="crate::"+packageName(jagged.row.named.Obj().Pkg().Path())+"::"
	local:=name(ex.holder.Name())
	field:=name(ex.layout.field.Name())
	code:="let "+local+" = "+ex.layout.symbol+" { "+field+": "+prefix+jagged.symbol+"("+strings.Join(dims,", ")+") };\n"
	var args=[]string{local+"."+field+".clone()"}
	for _,arg:=range ex.update.Args {
		value:=externalBoardConst(p.Info.Types[ast.Unparen(arg)])
		if value=="" {return ""}
		args=append(args,value)
	}
	return code+q.record+"::"+name(setter.Name())+"("+strings.Join(args,", ")+");\n"+
		ex.layout.symbol+"::"+name(q.fn.Name())+"("+local+".clone());\n"
}
