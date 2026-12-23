package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// Discover only the original CLI module-loader provider selected by its
// actual nested Compile option. The MethodSet/absence proof belongs to
// the existing complete physical loader source, never an empty-interface
// representation chosen from the name ModuleLoader.
func prepareNativeCommandModuleTransport(c *Compiler,order []*Package,
	cli *nativeCLICompileModuleSource)*nativeModuleLoaderTransport {
	if c==nil||cli==nil||cli.flags==nil||cli.flags.compiler!=c||cli.module==nil||
		cli.module.pkg==nil||cli.module.loader==nil||cli.compileFn==nil||
		cli.moduleFn==nil||cli.loaderFn==nil{return nil}
	p:=cli.module.pkg
	with,compile:=cli.moduleFn.Type().(*types.Signature),cli.compileFn.Type().(*types.Signature)
	if with.Params().Len()!=1||with.Results().Len()!=1||compile.Params().Len()==0{return nil}
	loader,_:=types.Unalias(with.Params().At(0).Type()).(*types.Named)
	option,_:=types.Unalias(with.Results().At(0).Type()).(*types.Named)
	ptr,_:=types.Unalias(compile.Params().At(0).Type()).(*types.Pointer)
	if loader==nil||option==nil||ptr==nil{return nil}
	query,_:=types.Unalias(ptr.Elem()).(*types.Named)
	owner:=ordinaryRetainedOptionOwner(p,option)
	if query==nil||owner==nil{return nil}
	st,_:=owner.Underlying().(*types.Struct)
	if st==nil{return nil}
	var field *types.Var
	for i:=0;i<st.NumFields();i++{
		f:=st.Field(i)
		if f.Embedded()||!types.Identical(f.Type(),loader){continue}
		if field!=nil{return nil}
		field=f
	}
	q:=prepareNativeModuleLoaderTransport(p,order,nativeModuleLoaderBindings{
		loader:loader,concrete:cli.module.loader,compiler:owner,query:query,option:option,field:field,
		newLoader:cli.loaderFn,withLoader:cli.moduleFn,compile:cli.compileFn,
	})
	if q==nil||q.factory!=cli.module.newDecl||q.options[cli.moduleOption]!=cli.loader{return nil}
	return q
}

// The named empty ModuleLoader is not ordinary boxed user Data. It has
// exactly the original selected live concrete pointer or a genuinely
// empty interface. The three implemented methods must have their actual
// body providers before the transport can emit. An absent alternate
// interface projection remains false, after its original field read.
type nativeModuleLoaderEmission struct {
	c *Compiler
	io *preparedNativeCommandIOCommit
	graph *ordinaryRetainedOptionGraph
	source *nativeModuleLoaderTransport
	cli *nativeCLICompileModuleSource
	path *preparedNativeModuleEffects
	initial *nativeModuleInitEffectsReady
	code *nativeModuleCodeReady
	json *preparedNativeJSONModule
	ports *nativeJSONModuleLivePortsReady
	base nativeJSONModuleRenderers
	jsonUsed bool
}

func prepareNativeModuleLoaderEmission(c *Compiler,io *preparedNativeCommandIOCommit,
	g *ordinaryRetainedOptionGraph,cli *nativeCLICompileModuleSource,path *preparedNativeModuleEffects,
	initial *nativeModuleInitEffectsReady,code *nativeModuleCodeReady,
	json *preparedNativeJSONModule,ports *nativeJSONModuleLivePortsReady,
	base nativeJSONModuleRenderers)*nativeModuleLoaderEmission{
	if c==nil||io==nil||g==nil||g.pkg==nil||g.module==nil||g.moduleEmission!=nil||io.retained!=g||
		c.ordinaryRetainedOptions[g.pkg.Type]!=g||cli==nil||path==nil||initial==nil||
		code==nil||json==nil||ports==nil||base.lookup==nil||base.append==nil||base.cause==nil||
		base.open!=nil||base.close!=nil||base.decoder!=nil||base.useNumber!=nil||base.decode!=nil||
		base.eof!=nil||base.seek!=nil||base.load!=nil{return nil}
	r:=&nativeModuleLoaderEmission{c:c,io:io,graph:g,source:g.module,cli:cli,path:path,
		initial:initial,code:code,json:json,ports:ports,base:base}
	if !r.providerMatch(c){return nil}
	return r
}

// The coordinator stores one exact result on the already installed
// retained graph. This does not create a second ModuleLoader value.
func(r *nativeModuleLoaderEmission) providerMatch(c *Compiler)bool{
	if r==nil||c==nil||r.c!=c||r.source==nil||r.graph==nil||r.graph.pkg==nil||r.io==nil||
		r.graph.pkg!=r.source.core||r.graph.module!=r.source||r.io.retained!=r.graph||
		c.ordinaryRetainedOptions[r.graph.pkg.Type]!=r.graph||c.nativeCommandMathIO!=r.io||
		c.closedPackageInit!=r.io.init||r.cli==nil||r.cli.module==nil||
		r.source.options[r.cli.moduleOption]!=r.cli.loader||r.path==nil||
		r.path.path!=r.cli.module||!r.path.installed(c,r.io.init,r.io)||
		r.initial==nil||r.initial.source==nil||r.initial.source.source==nil||
		r.initial.source.path!=r.path||r.initial.init!=r.io.init||r.initial.io!=r.io||
		r.code==nil||r.code.source==nil||r.code.lookup==nil||
		r.code.lookup.files!=r.initial.source||r.code.lookup.init!=r.io.init||r.code.lookup.io!=r.io||
		!r.code.lookup.active(c)||r.json==nil||r.json.source==nil||
		r.json.compiler!=c||r.json.start!=r.io.init||r.json.io!=r.io||
		r.ports==nil||!r.ports.matches(c,r.io.init,r.io)||r.ports.source!=r.json.source{
		return false
	}
	p:=r.source.core
	decl:=r.initial.source.source.decl
	if decl==nil||r.code.source.decl==nil||r.json.source.body==nil{return false}
	f,_:=p.Info.Defs[decl.Name].(*types.Func)
	methods:=map[*types.Func]*ast.FuncDecl{
		f:decl,r.code.source.method:r.code.source.decl,r.json.source.method:r.json.source.body,
	}
	if f==nil||len(methods)!=3||len(r.source.providers)!=len(methods){return false}
	for m,d:=range methods {
		if m==nil||r.source.providers[m]!=d{return false}
	}
	return true
}

func(r *nativeModuleLoaderEmission) active(e Emitter)bool{
	return r!=nil&&r.graph!=nil&&r.graph.moduleEmission==r&&
		e.p==r.source.core&&e.production()&&e.genericName==""&&r.providerMatch(e.c)
}

func(e Emitter) retainedModuleLoader() *nativeModuleLoaderEmission {
	if e.c==nil||e.p==nil{return nil}
	g:=e.c.ordinaryRetainedOptions[e.p.Type]
	if g==nil||g.module==nil{return nil}
	if g.moduleEmission==nil||!g.moduleEmission.active(e){return nil}
	return g.moduleEmission
}

func(e Emitter) retainedModuleLoaderType(t types.Type,n ast.Node)string{
	if e.c==nil||t==nil||e.genericName!=""||!e.production(){return ""}
	nt,_:=types.Unalias(t).(*types.Named)
	if nt==nil||nt.Obj().Pkg()==nil{return ""}
	g:=e.c.ordinaryRetainedOptions[nt.Obj().Pkg()]
	if g==nil||g.module==nil||nt!=g.module.bind.loader{return ""}
	if g.moduleEmission==nil||g.moduleEmission.graph!=g||!g.moduleEmission.providerMatch(e.c){
		e.reject(n,"module loader type requires its checked concrete live provider")
	}
	return e.object(nt.Obj(),nt.Obj().Name())
}

func(e Emitter) retainedModuleLoaderDecl(d *ast.TypeSpec)string{
	q:=e.retainedModuleLoader()
	if q==nil||d==nil||e.p.Info.Defs[d.Name]!=q.source.bind.loader.Obj(){return ""}
	ty:=e.valueType(types.NewPointer(q.source.bind.concrete),d)
	return "pub type "+name(d.Name.Name)+" = Option<"+ty+">;\n"
}

func(r *nativeModuleLoaderEmission) renderValue(e Emitter,x ast.Expr,want types.Type)string{
	if !r.active(e)||x==nil{return ""}
	q:=r.source
	if want!=nil&&types.Identical(want,q.bind.loader){
		if e.nilLiteral(x){return "None"}
		if ast.Unparen(x)==q.value {
			return "Some("+e.eval(x,types.NewPointer(q.bind.concrete))+")"
		}
	}
	if t:=e.p.Info.TypeOf(x);t==nil||!types.Identical(t,q.bind.loader){return ""}
	switch n:=ast.Unparen(x).(type){
	case *ast.Ident:
		v,_:=e.p.Info.Uses[n].(*types.Var)
		if v==nil||v!=q.bind.withLoader.Type().(*types.Signature).Params().At(0){return ""}
		return e.object(v,n.Name)+".clone()"
	case *ast.SelectorExpr:
		if !nativeCallAddressField(e.p,n,q.bind.field){return ""}
		if base,path,ok:=e.pointerPlace(n);ok&&path!=""{
			return base+".with(|_g_module_owner| _g_module_owner"+path+".clone())"
		}
	}
	return ""
}
func(r *nativeModuleLoaderEmission) renderNil(e Emitter,b *ast.BinaryExpr)string{
	if !r.active(e)||b==nil||!r.source.nilTests[b]{return ""}
	left,right:=b.X,b.Y
	if e.nilLiteral(left){left,right=right,left}
	if !e.nilLiteral(right)||!types.Identical(e.p.Info.TypeOf(left),r.source.bind.loader){return ""}
	op:="is_none"
	if b.Op==token.NEQ{op="is_some"}else if b.Op!=token.EQL{return ""}
	return "("+e.eval(left,r.source.bind.loader)+")."+op+"()"
}

// Each original comma-ok guard evaluates the same selected field. A
// genuinely absent method cannot take its body in the closed-world
// provider; its original else (if any) remains evaluated on the false
// edge. Present methods retain the same actual concrete pointer.
func(r *nativeModuleLoaderEmission) renderGuard(e Emitter,g *ast.IfStmt,ret types.Type)string{
	if !r.active(e)||g==nil{return ""}
	for _,p:=range r.source.probes{
		if p.guard!=g{continue}
		host:=e.eval(p.assert.X,r.source.bind.loader)
		if p.actual==nil{
			out:="{ let _ = "+host+";\n"
			if g.Else!=nil{out+=e.stmt(g.Else,ret)}
			return out+"}\n"
		}
		if e.slots[p.bound]||e.arraySlots[p.bound]{e.reject(g,"module projection requires its checked readonly local interface handle")}
		out:="if let Some("+e.object(p.bound,p.bound.Name())+") = "+host+" {\n"+
			e.seq(g.Body.List,ret)+"}\n"
		if g.Else!=nil{out+="else {\n"+e.stmt(g.Else,ret)+"}\n"}
		return out
	}
	return r.code.lookup.probe(e,r.code.lookup.source.decl,g)
}

func(r *nativeModuleLoaderEmission) renderCall(e Emitter,n *ast.CallExpr)string{
	if !r.active(e)||n==nil{return ""}
	for _,p:=range r.source.probes{
		if p.call!=n{continue}
		if p.actual==nil{e.reject(n,"unreachable nonmember module projection was emitted")}
		sig:=p.actual.Type().(*types.Signature)
		if sig.Recv()==nil||len(n.Args)!=sig.Params().Len()||n.Ellipsis.IsValid(){return ""}
		call:=e.receiverType(r.source.bind.concrete,n)+"::"+name(p.actual.Name())+"(_g_module_recv"
		if v:=e.flatReceiver(sig.Recv().Type());v!=nil{
			call="crate::"+packageName(v.Obj().Pkg().Path())+"::"+flatMethodName(v,p.actual.Name())+"(_g_module_recv"
		}
		out:="{ let _g_module_recv = "+e.object(p.bound,p.bound.Name())+".clone(); "
		for i,x:=range n.Args {
			v:=fmt.Sprintf("_g_module_arg%d",i)
			out+="let "+v+" = "+e.eval(x,sig.Params().At(i).Type())+"; "
			call+=", "+v
		}
		return out+call+") }"
	}
	if code:=r.initial.text(e,r.initial.source.source.decl,n);code!=""{return code}
	if code:=r.code.text(e,r.code.source.decl,n);code!=""{return code}
	return r.code.lookup.missing(e,r.code.lookup.source.decl,n)
}

func(r *nativeModuleLoaderEmission) renderSeq(e Emitter,s []ast.Stmt)(string,int){
	if !r.active(e)||len(s)==0{return "",0}
	if len(s)>=2 {
		if a,ok:=s[0].(*ast.AssignStmt);ok {
			if code:=r.path.render(e,r.path.path.resolver,a,s[1],r.io.init,r.io);code!=""{return code,2}
		}
		if code:=r.initial.read(e,r.initial.source.source.decl,s[:2]);code!=""{return code,2}
		if code:=r.code.read(e,r.code.source.decl,s[:2]);code!=""{return code,2}
	}
	if len(s)>=3 {
		if code:=r.initial.stat(e,r.initial.source.source.decl,s[:3]);code!=""{return code,3}
	}
	return "",0
}

func(r *nativeModuleLoaderEmission) ownsJSON(e Emitter,f *types.Func,d *ast.FuncDecl)bool{
	return r.active(e)&&r.json.source.body==d&&r.json.source.method==f
}
func(r *nativeModuleLoaderEmission) jsonBody(e Emitter,f *types.Func,d *ast.FuncDecl)(nativeOriginalAppFunction,bool){
	if !r.ownsJSON(e,f,d){return nativeOriginalAppFunction{},false}
	s:=f.Type().(*types.Signature)
	if s.Recv()==nil||s.Params().Len()!=2||e.slots[s.Recv()]||e.slots[s.Params().At(0)]||e.slots[s.Params().At(1)]{return nativeOriginalAppFunction{},false}
	ports,ok:=r.ports.renderers(e,r.json,r.base)
	if !ok{return nativeOriginalAppFunction{},false}
	value:=r.json.renderBody(e,d,e.object(s.Recv(),s.Recv().Name()),
		e.object(s.Params().At(0),s.Params().At(0).Name()),e.object(s.Params().At(1),s.Params().At(1).Name()),ports)
	if value==""{return nativeOriginalAppFunction{},false}
	r.jsonUsed=true
	return nativeOriginalAppFunction{body:value+"\n"},true
}

// All module-runtime fragments come only from the actual body owners.
// No duplicate module declarations or alternate runtime source may be
// published with the selected command.
func(r *nativeModuleLoaderEmission) runtime(c *Compiler,top *strings.Builder){
	if r==nil||r.graph==nil||r.graph.moduleEmission!=r||!r.providerMatch(c)||top==nil{
		fail(closedPackageInitFeature,"module runtime lost its exact installed owner")
	}
	if !r.path.used||!r.initial.source.used||!r.jsonUsed{
		fail(closedPackageInitFeature,"module provider source did not emit all original body owners")
	}
	r.path.emitRuntime(c,r.io.init,r.io,top)
	r.initial.emitRuntime(c,top)
	leaf:=r.ports.runtimeLeaf(c,r.json)
	if len(leaf)==0||c.files["src/go_json_module_loading.rs"]!=nil{
		fail(closedPackageInitFeature,"module JSON lost its exact installed runtime leaf")
	}
	c.files["src/go_json_module_loading.rs"]=leaf
	top.WriteString("mod go_json_module_loading;\n")
}

func(g *ordinaryRetainedOptionGraph) installModuleEmission(c *Compiler,r *nativeModuleLoaderEmission)bool{
	if g==nil||r==nil||g.moduleEmission!=nil||r.graph!=g||!r.providerMatch(c){return false}
	g.moduleEmission=r
	return true
}

func(r *nativeModuleLoaderEmission) ownsOption(p *Package,option *ast.CallExpr,optionFn *types.Func,
	loader *ast.CallExpr,loaderFn *types.Func)bool{
	return r!=nil&&r.graph!=nil&&r.graph.moduleEmission==r&&r.providerMatch(r.c)&&
		r.cli!=nil&&r.cli.flags!=nil&&r.cli.flags.position!=nil&&r.cli.flags.position.source!=nil&&
		p==r.cli.flags.position.source.pkg&&option==r.cli.moduleOption&&loader==r.cli.loader&&
		optionFn==r.source.bind.withLoader&&loaderFn==r.source.bind.newLoader&&r.source.options[option]==loader
}

func(e Emitter) moduleLoaderExpr(x ast.Expr,want types.Type)string{
	r:=e.retainedModuleLoader()
	if r==nil{return ""}
	if code:=r.renderValue(e,x,want);code!=""{return code}
	switch n:=ast.Unparen(x).(type){
	case *ast.BinaryExpr:return r.renderNil(e,n)
	case *ast.CallExpr:return r.renderCall(e,n)
	}
	return ""
}

func(c *Compiler) emitNativeModuleLoaderRuntime(top *strings.Builder){
	if c==nil{return}
	var selected *nativeModuleLoaderEmission
	for _,key:=range c.keys(){
		p:=c.pkgs[key]
		if p==nil||p.Type==nil{continue}
		g:=c.ordinaryRetainedOptions[p.Type]
		if g==nil||g.module==nil{continue}
		if g.moduleEmission==nil||selected!=nil||g.moduleEmission.graph!=g{
			fail(closedPackageInitFeature,"native command lost its single completed module loader owner")
		}
		selected=g.moduleEmission
	}
	if selected!=nil{selected.runtime(c,top)}
}
