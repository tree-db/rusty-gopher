package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"net"
	"net/http"
	"strconv"
	"strings"
)

type http1StaticPlan struct {
	entry *ast.FuncDecl
	handlers map[*ast.FuncDecl]http1Handler
	imports map[*ast.ImportSpec]bool
	routes []http1Route
	declByFn map[*types.Func]*ast.FuncDecl
	host string
	port uint16
}
type http1Route struct { path string; fn *types.Func }
type http1Handler struct {
	body []http1Operation
	bodyType string
	headerEcho bool
	context *http1ContextPlan
}
type http1Operation struct {
	kind int // 0 static, 1 outer range, 2 values range, 3 formatted
	bytes string
	children []http1Operation
	fragments []http1Fragment
}
type http1Fragment struct { text string; variable int } // 1=name; 2=value
type http1Matcher struct { info *types.Info; http, fmt, time *types.Package }

func (m http1Matcher) obj(x ast.Expr) types.Object {
	id, _ := ast.Unparen(x).(*ast.Ident)
	if id == nil { return nil }
	return m.info.Uses[id]
}
func (m http1Matcher) constString(x ast.Expr) (string,bool) {
	v:=m.info.Types[ast.Unparen(x)]
	if v.Value==nil || v.Value.Kind()!=constant.String ||
		(!types.Identical(v.Type,types.Typ[types.String]) && !types.Identical(v.Type,types.Typ[types.UntypedString])) { return "",false }
	return constant.StringVal(v.Value),true
}
func (m http1Matcher) importedCall(stmt ast.Stmt, pkg *types.Package, name string) *ast.CallExpr {
	es,_:=stmt.(*ast.ExprStmt);if es==nil {return nil}
	n,_:=ast.Unparen(es.X).(*ast.CallExpr);if n==nil||n.Ellipsis.IsValid() {return nil}
	s,_:=ast.Unparen(n.Fun).(*ast.SelectorExpr);if s==nil||m.info.Selections[s]!=nil {return nil}
	p,_:=m.obj(s.X).(*types.PkgName)
	if p==nil||p.Imported()!=pkg||m.info.Uses[s.Sel]!=pkg.Scope().Lookup(name) {return nil}
	return n
}
func http1ImportObject(info *types.Info, im *ast.ImportSpec) *types.PkgName {
	var obj types.Object
	if im.Name==nil {obj=info.Implicits[im]} else {obj=info.Defs[im.Name]}
	p,_:=obj.(*types.PkgName);return p
}
func http1ExactPath(s string) bool {
	if len(s)<2||len(s)>255||s[0]!='/'||s[len(s)-1]=='/'||strings.Contains(s,"//") {return false}
	for _, seg:= range strings.Split(s[1:],"/") {if seg=="."||seg==".." {return false}}
	for _, c:= range []byte(s[1:]) {
		if !('a'<=c&&c<='z'||'A'<=c&&c<='Z'||'0'<=c&&c<='9'||strings.ContainsRune("/-._~",rune(c))) {return false}
	}
	return true
}
func (m http1Matcher) variadicText(stmt ast.Stmt, writer, key, val types.Object) (http1Operation,bool) {
	call:=m.importedCall(stmt,m.fmt,"Fprintf");if call==nil||len(call.Args)<2||m.obj(call.Args[0])!=writer {return http1Operation{},false}
	format,ok:=m.constString(call.Args[1]);if !ok||len(format)>1024 {return http1Operation{},false}
	parsed, _, valid := parseFixedOutputFormat(format)
	if !valid { return http1Operation{},false }
	var pieces []http1Fragment
	var valueSeen bool
	subst:=2
	for _,p:=range parsed {
		if p.verb==0 {pieces=append(pieces,http1Fragment{text:p.literal});continue}
		if p.verb!='s'&&p.verb!='v'||p.width!=0||p.precision!=-1||p.left||p.fields||p.goLiteral||subst>=len(call.Args) {
			return http1Operation{},false
		}
		x:=call.Args[subst];subst++
		obj:=m.obj(x)
		switch {
		case key!=nil&&obj==key: pieces=append(pieces,http1Fragment{variable:1})
		case val!=nil&&obj==val: pieces=append(pieces,http1Fragment{variable:2});valueSeen=true
		default:
			text,ok:=m.constString(x);if !ok {return http1Operation{},false}
			pieces=append(pieces,http1Fragment{text:text})
		}
	}
	if subst!=len(call.Args) {return http1Operation{},false}
	if key==nil {
		var text strings.Builder
		for _,x:=range pieces {text.WriteString(x.text)}
		return http1Operation{bytes:text.String()},true
	}
	// Exact dynamic profile: output starts with a canonical MIME header
	// name, ": ", and a header value. Other literals are ordinary text.
	if len(pieces)<3||pieces[0].variable!=1||!strings.HasPrefix(pieces[1].text,": ")||!valueSeen {return http1Operation{},false}
	for _,p:=range pieces {for _,b:=range []byte(p.text){
		if (b<32&&b!='\t'&&b!='\n'&&b!='\r')||b>126 {return http1Operation{},false}
	}}
	return http1Operation{kind:3,fragments:pieces},true
}
func (m http1Matcher) headerRange(stmt ast.Stmt, writer, request types.Object) (http1Operation,bool) {
	r,_:=stmt.(*ast.RangeStmt);if r==nil||r.Tok!=token.DEFINE||r.Key==nil||r.Value==nil||len(r.Body.List)!=1{return http1Operation{},false}
	k,_:=r.Key.(*ast.Ident); v,_:=r.Value.(*ast.Ident);if k==nil||v==nil||k.Name=="_"||v.Name=="_" {return http1Operation{},false}
	key,val:=m.info.Defs[k],m.info.Defs[v]
	if key==nil||val==nil||!types.Identical(key.Type(),types.Typ[types.String])||
		!types.Identical(val.Type(),types.NewSlice(types.Typ[types.String])) {return http1Operation{},false}
	s,_:=ast.Unparen(r.X).(*ast.SelectorExpr);if s==nil||m.obj(s.X)!=request{return http1Operation{},false}
	selection:=m.info.Selections[s]
	headerField,_,_:=types.LookupFieldOrMethod(request.Type(),false,nil,"Header")
	if selection==nil||selection.Kind()!=types.FieldVal||selection.Obj()!=headerField||len(selection.Index())!=1{return http1Operation{},false}
	child,_:=r.Body.List[0].(*ast.RangeStmt)
	if child==nil||child.Tok!=token.DEFINE||child.Key==nil||child.Value==nil||m.obj(child.X)!=val||len(child.Body.List)==0||len(child.Body.List)>16 {
		return http1Operation{},false
	}
	blank,_:=child.Key.(*ast.Ident); h,_:=child.Value.(*ast.Ident)
	if blank==nil||blank.Name!="_"||h==nil||h.Name=="_" {return http1Operation{},false}
	perValue:=m.info.Defs[h]
	if perValue==nil||!types.Identical(perValue.Type(),types.Typ[types.String]){return http1Operation{},false}
	inner:=http1Operation{kind:2}
	for _,s:=range child.Body.List {
		op,ok:=m.variadicText(s,writer,key,perValue);if !ok{return http1Operation{},false}
		inner.children=append(inner.children,op)
	}
	return http1Operation{kind:1,children:[]http1Operation{inner}},true
}
func (m http1Matcher) handler(d *ast.FuncDecl, fn *types.Func) (http1Handler,bool) {
	sig:=fn.Type().(*types.Signature)
	rw:=m.http.Scope().Lookup("ResponseWriter"); req:=m.http.Scope().Lookup("Request")
	if rw==nil||req==nil||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=0||sig.Params().Len()!=2||sig.Results().Len()!=0||
		!types.Identical(sig.Params().At(0).Type(),rw.Type())||
		!types.Identical(sig.Params().At(1).Type(),types.NewPointer(req.Type()))||len(d.Body.List)>16 {
		return http1Handler{},false
	}
	writer,request:=sig.Params().At(0),sig.Params().At(1)
	if p,ok:=m.contextHandler(d,writer,request);ok { return http1Handler{context:p},true }
	if len(d.Body.List)==1 {
		if op,ok:=m.headerRange(d.Body.List[0],writer,request);ok {
			return http1Handler{body:[]http1Operation{op},headerEcho:true},true
		}
	}
	var translated http1Handler
	var body strings.Builder
	for _,s:=range d.Body.List {
		op,ok:=m.variadicText(s,writer,nil,nil); if !ok{return http1Handler{},false}
		body.WriteString(op.bytes)
		translated.body=append(translated.body,op)
	}
	if body.Len()>128*1024 {return http1Handler{},false}
	if body.Len()>0 {translated.bodyType=http.DetectContentType([]byte(body.String()))}
	return translated,true
}

// Caller must also establish package role and stdlib GOROOT provenance.
func bindHTTP1Static(files []*ast.File, info *types.Info) (*http1StaticPlan,error) {
	plan:=&http1StaticPlan{handlers:map[*ast.FuncDecl]http1Handler{},imports:map[*ast.ImportSpec]bool{}}
	m:=http1Matcher{info:info}
	defs:=map[*types.Func]*ast.FuncDecl{}
	for _,f:=range files {
		if f.Name.Name!="main" {return nil,fmt.Errorf("requires an entry package")}
		for _,group:=range f.Comments {for _,line:=range group.List {
			if strings.HasPrefix(line.Text,"//go:") {return nil,fmt.Errorf("source directives outside HTTP profile")}
		}}
		for _,im:=range f.Imports {
			p:=http1ImportObject(info,im);if p==nil||p.Name()=="_"||p.Name()=="." {return nil,fmt.Errorf("unsupported import binding")}
			switch p.Imported().Path() {
			case "net/http": m.http=p.Imported()
			case "fmt": m.fmt=p.Imported()
			case "time": m.time=p.Imported()
			default: return nil,fmt.Errorf("other import %q",p.Imported().Path())
			}
			plan.imports[im]=true
		}
		for _,decl:=range f.Decls {switch d:=decl.(type) {
		case *ast.FuncDecl:
			fn,_:=info.Defs[d.Name].(*types.Func)
			if fn==nil||d.Body==nil||d.Recv!=nil||d.Name.Name=="init"{return nil,fmt.Errorf("external function, method or init outside HTTP profile")}
			if d.Name.Name=="main" {
				if plan.entry!=nil {return nil,fmt.Errorf("duplicate entry")}
				plan.entry=d
			} else {defs[fn]=d}
		case *ast.GenDecl:
			if d.Tok!=token.IMPORT{return nil,fmt.Errorf("package state or type declaration outside HTTP profile")}
		default:return nil,fmt.Errorf("other declaration outside HTTP profile")
		}}
	}
	if plan.entry==nil||m.http==nil||m.fmt==nil||len(defs)==0||len(defs)>16{return nil,fmt.Errorf("requires stock HTTP/Fprintf and local handlers")}
	body:=plan.entry.Body.List
	if len(body)<2||len(body)>17{return nil,fmt.Errorf("requires routes followed by ListenAndServe")}
	listen:=m.importedCall(body[len(body)-1],m.http,"ListenAndServe")
	if listen==nil||len(listen.Args)!=2||m.obj(listen.Args[1])!=types.Universe.Lookup("nil"){return nil,fmt.Errorf("requires ignored ListenAndServe(address, nil)")}
	addr,ok:=m.constString(listen.Args[0]);if !ok{return nil,fmt.Errorf("requires a fixed listen address")}
	host,service,err:=net.SplitHostPort(addr)
	port,parseErr:=strconv.ParseUint(service,10,16)
	if err!=nil||parseErr!=nil||strconv.FormatUint(port,10)!=service||
		(host!=""&&host!="127.0.0.1"&&host!="::1") {return nil,fmt.Errorf("requires a canonical numeric port and wildcard/loopback host")}
	plan.host,plan.port=host,uint16(port)
	paths:=map[string]bool{}
	for _,s:=range body[:len(body)-1] {
		reg:=m.importedCall(s,m.http,"HandleFunc");if reg==nil||len(reg.Args)!=2{return nil,fmt.Errorf("requires direct HandleFunc registration")}
		path,ok:=m.constString(reg.Args[0]); fn,_:=m.obj(reg.Args[1]).(*types.Func); handler:=defs[fn]
		if !ok||!http1ExactPath(path)||paths[path]||handler==nil{return nil,fmt.Errorf("invalid, duplicate or dynamic HTTP route")}
		paths[path]=true
		if _,exists:=plan.handlers[handler];!exists {
			scope,ok:=m.handler(handler,fn);if !ok{return nil,fmt.Errorf("unsupported handler %s",fn.Name())}
			plan.handlers[handler]=scope
		}
		plan.routes=append(plan.routes,http1Route{path,fn})
	}
	if len(plan.handlers)!=len(defs){return nil,fmt.Errorf("unregistered helper outside HTTP profile")}
	if m.time!=nil {
		var sawContext bool
		for _,h:=range plan.handlers { sawContext = sawContext || h.context!=nil }
		if !sawContext {return nil,fmt.Errorf("time only supported for a proved request-context handler")}
	}
	plan.declByFn=defs
	return plan,nil
}
