package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"strings"
)

// The same original selected path-stack record and both original
// collection comparisons. No uintptr is rendered or kept in the Cell;
// this is not an allocator registry, and is not a general reflect port.
type nativeVMPathIdentitySource struct {
	reflect *nativePathReflectProspect
	c *Compiler
	init *closedPackageInitPlan
	values *nativeVMValueRender
	path *nativeVMPathBoundaryReady
	decl *ast.FuncDecl
	fn *types.Func
	recv,input,saved,value *types.Var
	top *ast.CallExpr
	topAssert *ast.TypeAssertExpr
	fallback *ast.ReturnStmt
	nan [2]*ast.CallExpr
	nanFn *types.Func
	callers []*ast.CallExpr
}

func prepareNativeVMPathIdentitySource(c *Compiler,init *closedPackageInitPlan,
	reflect *nativePathReflectProspect, values *nativeVMValueRender,
	path *nativeVMPathBoundaryReady) *nativeVMPathIdentitySource {
	if c==nil || init==nil || init.stockTestOnly || c.closedPackageInit!=nil && c.closedPackageInit!=init ||
		reflect==nil || reflect.pkg==nil || reflect.pkg.Info==nil || reflect.outer==nil ||
		path==nil || path.source==nil || path.source.result==nil || path.source.stack==nil ||
		values==nil || values.storage!=path.source.stack || values.family==nil ||
		values.storage.wire==nil || values.family.wire!=values.storage.wire ||
		values.storage.wire.pkg!=reflect.pkg || !reflect.owns(c,reflect.pkg,reflect.file,reflect.spec) {
		return nil
	}
	p,info:=reflect.pkg,reflect.pkg.Info
	parent:=parentNodes(reflect.file)
	var decl *ast.FuncDecl
	for n:=ast.Node(reflect.outer);n!=nil;n=parent[n] {
		if _,capture:=n.(*ast.FuncLit);capture {
			return nil
		}
		if d,yes:=n.(*ast.FuncDecl);yes {
			decl=d
			break
		}
	}
	if decl==nil || decl.Body==nil || len(decl.Body.List)!=3 || decl.Body.List[1]!=reflect.outer {
		return nil
	}
	fn,_:=info.Defs[decl.Name].(*types.Func)
	if fn==nil || fn.Pkg()!=p.Type || logicalDecl(p,fn)!=decl {
		return nil
	}
	sig:=fn.Type().(*types.Signature)
	if sig.Recv()==nil || !types.Identical(sig.Recv().Type(),values.storage.wire.env.Type()) ||
		sig.Variadic() || sig.Params().Len()!=1 || !exactRecursiveEmptyInterface(sig.Params().At(0).Type()) ||
		sig.Results().Len()!=1 || !types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]) {
		return nil
	}
	q:=&nativeVMPathIdentitySource{reflect:reflect,c:c,init:init,values:values,path:path,decl:decl,fn:fn,
		recv:sig.Recv(),input:sig.Params().At(0)}
	if reflect.outer.Body==nil || !nativeReflectRef(p,nativeReflectSwitchInput(reflect.outer,true),q.input) ||
		!q.matchTop(decl.Body.List[0]) || !q.matchRest(decl.Body.List[2]) || !q.matchCallers() {
		return nil
	}
	return q
}

func (q *nativeVMPathIdentitySource) matchTop(stmt ast.Stmt)bool {
	p,info:=q.reflect.pkg,q.reflect.pkg.Info
	a:=nativeVMF64Assignment(stmt,token.DEFINE,1,1)
	if a==nil {
		return false
	}
	saved:=ordinaryKeysDefined(info,a.Lhs[0])
	value,_:=ast.Unparen(a.Rhs[0]).(*ast.SelectorExpr)
	if saved==nil || !exactRecursiveEmptyInterface(saved.Type()) || value==nil {
		return false
	}
	pick:=info.Selections[value]
	cast,_:=ast.Unparen(value.X).(*ast.TypeAssertExpr)
	row:=q.path.source.result.frame
	if pick==nil || pick.Kind()!=types.FieldVal || pick.Indirect() || len(pick.Index())!=1 ||
		cast==nil || cast.Type==nil || row==nil || !types.Identical(info.TypeOf(cast.Type),row) {
		return false
	}
	field,_:=pick.Obj().(*types.Var)
	if field==nil || field==q.path.source.result.key || name(field.Name())!=q.path.valueField ||
		!exactRecursiveEmptyInterface(field.Type()) {
		return false
	}
	top,_:=ast.Unparen(cast.X).(*ast.CallExpr)
	if top==nil || top.Ellipsis.IsValid() || len(top.Args)!=0 || !exactRecursiveEmptyInterface(info.TypeOf(top)) {
		return false
	}
	sel,_:=ast.Unparen(top.Fun).(*ast.SelectorExpr)
	if sel==nil || nativeVMEntryDirectField(p,sel.X,q.recv)!=q.path.source.result.paths {
		return false
	}
	method:=types.NewMethodSet(q.path.source.result.paths.Type()).Lookup(p.Type,"top")
	selection:=info.Selections[sel]
	if method==nil || selection==nil || selection.Kind()!=types.MethodVal ||
		len(selection.Index())!=1 || selection.Obj()!=method.Obj() ||
		ordinaryVMCallDirectMethod(info,top)!=method.Obj() {
		return false
	}
	if !nativeReflectRef(p,q.reflect.operands[1],saved) {
		return false
	}
	q.saved,q.value,q.top,q.topAssert=saved,field,top,cast
	return true
}

func (q *nativeVMPathIdentitySource) matchRest(stmt ast.Stmt)bool {
	p,info:=q.reflect.pkg,q.reflect.pkg.Info
	fallback,_:=stmt.(*ast.ReturnStmt)
	if fallback==nil || len(fallback.Results)!=1 {
		return false
	}
	equal,_:=ast.Unparen(fallback.Results[0]).(*ast.BinaryExpr)
	if equal==nil || equal.Op!=token.EQL || !nativeReflectRef(p,equal.X,q.input) ||
		!nativeReflectRef(p,equal.Y,q.saved) || len(q.reflect.outer.Body.List)!=2 {
		return false
	}
	var float *ast.CaseClause
	for _,raw:=range q.reflect.outer.Body.List {
		arm,_:=raw.(*ast.CaseClause)
		if arm==nil {
			return false
		}
		if len(arm.List)==2 && nativeReflectCollectionCase(p,arm) {
			continue
		}
		if float!=nil || len(arm.List)!=1 || !types.Identical(info.TypeOf(arm.List[0]),types.Typ[types.Float64]) ||
			len(arm.Body)!=1 {
			return false
		}
		float=arm
	}
	if float==nil {
		return false
	}
	lhs,_:=info.Implicits[float].(*types.Var)
	g,_:=float.Body[0].(*ast.IfStmt)
	if lhs==nil || g==nil || g.Else!=nil || g.Body==nil || len(g.Body.List)!=1 {
		return false
	}
	guard:=nativeVMF64Assignment(g.Init,token.DEFINE,2,1)
	if guard==nil {
		return false
	}
	rhs,ok:=ordinaryKeysDefined(info,guard.Lhs[0]),ordinaryKeysDefined(info,guard.Lhs[1])
	cast,_:=ast.Unparen(guard.Rhs[0]).(*ast.TypeAssertExpr)
	ret,_:=g.Body.List[0].(*ast.ReturnStmt)
	if rhs==nil || ok==nil || cast==nil || cast.Type==nil ||
		!types.Identical(info.TypeOf(cast.Type),types.Typ[types.Float64]) ||
		!nativeReflectRef(p,cast.X,q.saved) || !nativeReflectRef(p,g.Cond,ok) || ret==nil ||
		len(ret.Results)!=1 {
		return false
	}
	or,_:=ast.Unparen(ret.Results[0]).(*ast.BinaryExpr)
	if or==nil || or.Op!=token.LOR {
		return false
	}
	eq,_:=ast.Unparen(or.X).(*ast.BinaryExpr)
	and,_:=ast.Unparen(or.Y).(*ast.BinaryExpr)
	if eq==nil || eq.Op!=token.EQL || !nativeReflectRef(p,eq.X,lhs) || !nativeReflectRef(p,eq.Y,rhs) ||
		and==nil || and.Op!=token.LAND {
		return false
	}
	for i,x:=range []ast.Expr{and.X,and.Y} {
		call,_:=ast.Unparen(x).(*ast.CallExpr)
		if call==nil || call.Ellipsis.IsValid() || len(call.Args)!=1 ||
			!nativeReflectRef(p,call.Args[0],[]*types.Var{lhs,rhs}[i]) {
			return false
		}
		sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel==nil || info.Selections[sel]!=nil {
			return false
		}
		f,_:=info.Uses[sel.Sel].(*types.Func)
		if f==nil || f.Pkg()==nil || f.Pkg().Path()!="math" ||
			f.Pkg().Scope().Lookup("IsNaN")!=f || q.nanFn!=nil && q.nanFn!=f {
			return false
		}
		q.nan[i],q.nanFn=call,f
	}
	q.fallback=fallback
	return true
}

// Every physical selection of this private method in the selected core
// must be an original direct invocation on the same environment type.
// A retained function value/other method receiver cannot inherit it.
func (q *nativeVMPathIdentitySource) matchCallers()bool {
	p,info:=q.reflect.pkg,q.reflect.pkg.Info
	seen:=map[*ast.Ident]bool{}
	for _,f:=range p.Files {
		parent:=parentNodes(f)
		for n:=range ast.Preorder(f) {
			sel,_:=n.(*ast.SelectorExpr)
			if sel==nil || info.Uses[sel.Sel]!=q.fn {
				continue
			}
			pick:=info.Selections[sel]
			call,_:=parent[sel].(*ast.CallExpr)
			if pick==nil || pick.Kind()!=types.MethodVal || len(pick.Index())!=1 ||
				call==nil || call.Fun!=sel || call.Ellipsis.IsValid() || len(call.Args)!=1 ||
				!nativeReflectRef(p,sel.X,q.values.storage.wire.env) ||
				!types.Identical(pick.Recv(),q.recv.Type()) {
				return false
			}
			seen[sel.Sel]=true
			q.callers=append(q.callers,call)
		}
	}
	for id,obj:=range info.Uses {
		if obj==q.fn && !seen[id] {
			return false
		}
	}
	return len(q.callers)>0
}

// Go is selected in the pinned heap profile. Its ssa slice pointer
// offset is masked when the result capacity becomes zero. The existing
// logical off can safely retain the prior pointer for that zero-length,
// zero-capacity view: there is no element reachable through it. Append
// either returns that empty header or allocates new backing. In a
// separately proved heap zero-sized allocation domain, all fresh
// nonnil zero-sized backing shares Go's zerobase; independently live
// nonempty slice allocations never share identity.
const nativeVMReflectOldView = "Self {store:self.store.clone(),off:self.off+lo,len:hi-lo,cap:max-lo}"
const nativeVMReflectNewView = "Self {store:self.store.clone(),off:if max==lo {self.off} else {self.off+lo},len:hi-lo,cap:max-lo}"

const nativeVMReflectSliceIdentity = `
impl<T: Clone+Default> Slice<T> {
    pub(crate) fn same_go_reflect_data(&self,other:&Self)->bool {
        match (&self.store,&other.store) {
            (None,None)=>true,
            (Some(a),Some(b))=>{
                if Rc::ptr_eq(a,b) { self.off==other.off }
                else { a.borrow().is_empty() && b.borrow().is_empty() }
            }
            _=>false,
        }
    }
}
`
const nativeVMReflectMapIdentity = `
impl<K:Ord,V:Clone+Default> Map<K,V> {
    pub(crate) fn same_go_reflect_data(&self,other:&Self)->bool {
        match (&self.0,&other.0) {
            (None,None)=>true,
            (Some(a),Some(b))=>Rc::ptr_eq(a,b),
            _=>false,
        }
    }
}
`

type nativeVMPathIdentityRuntime struct {
	source *nativeVMPathIdentitySource
	slice,mapSource string
	originalSlice,originalMap string
}

// Header ownership must enumerate actual reachable canonical slice and
// map constructors/views/growths, including all slice uses affected by
// the shared view change, decoder seeds and distinct
// zero-sized backing. A pinned stdlib source alone does not prove those
// actual Go allocations are represented by this runtime. The separate
// fallback and top-frame proof cover the original Go equality/panic
// semantics and the exact live stack content, not just the selected
// collection cases.
type nativeVMPathIdentityAuthorities struct {
	headers func(*nativeVMPathIdentitySource,string,string)bool
	caller func(*Package,*ast.CallExpr,*types.Func,*nativeVMValueRender)bool
	top func(*Package,*ast.CallExpr,*ast.TypeAssertExpr,*types.Var)bool
	nan func(*Package,*ast.CallExpr,*types.Func)bool
	fallback func(*Package,*ast.ReturnStmt,*types.Var,*types.Var)bool
	renderFallback func(Emitter,*ast.ReturnStmt,string,string)string
}

type nativeVMPathIdentityReady struct {
	source *nativeVMPathIdentitySource
	runtime *nativeVMPathIdentityRuntime
	fallback func(Emitter,*ast.ReturnStmt,string,string)string
}

func (q *nativeVMPathIdentitySource) finish(slice,mapSource string,a nativeVMPathIdentityAuthorities) *nativeVMPathIdentityReady {
	if q==nil || a.headers==nil || a.caller==nil || a.top==nil || a.nan==nil ||
		a.fallback==nil || a.renderFallback==nil ||
		!strings.HasPrefix(slice,sliceRuntime) || !strings.HasPrefix(mapSource,goMapRuntime) ||
		strings.Count(slice,nativeVMReflectOldView)!=1 || strings.Contains(slice,"same_go_reflect_data") ||
		strings.Contains(mapSource,"same_go_reflect_data") || !a.headers(q,slice,mapSource) {
		return nil
	}
	p:=q.reflect.pkg
	for _,site:=range q.callers {
		if !a.caller(p,site,q.fn,q.values) {
			return nil
		}
	}
	if !a.top(p,q.top,q.topAssert,q.value) || !a.nan(p,q.nan[0],q.nanFn) ||
		!a.nan(p,q.nan[1],q.nanFn) || !a.fallback(p,q.fallback,q.input,q.saved) {
		return nil
	}
	r:=&nativeVMPathIdentityRuntime{q,strings.Replace(slice,nativeVMReflectOldView,nativeVMReflectNewView,1)+nativeVMReflectSliceIdentity,
		mapSource+nativeVMReflectMapIdentity,slice,mapSource}
	return &nativeVMPathIdentityReady{q,r,a.renderFallback}
}

func (q *nativeVMPathIdentityReady) owns(c *Compiler,p *Package,f *ast.File,spec *ast.ImportSpec)bool {
	return q!=nil && q.source!=nil && q.source.c==c && q.runtime!=nil &&
		q.runtime.source==q.source && q.fallback!=nil && q.source.reflect.owns(c,p,f,spec)
}

// Keep the two runtime fragments together with the actual installed
// owner. The coordinator may publish only this exact pair, not apply
// the changed slice offset globally to ordinary/default projects.
// The emitted function and eventual module files share one immutable
// receipt; confirming both actual module files is a separate final
// invariant, not inferred merely from this preparation.
type nativeVMPathIdentityRuntimeEmission struct {
	ready *nativeVMPathIdentityReady
	c *Compiler
	stack *nativeVMStackEmitter
	slice,mapSource string
}

func (q *nativeVMPathIdentityReady) prepareRuntimeEmission(c *Compiler,stack *nativeVMStackEmitter,
	slice,mapSource string)*nativeVMPathIdentityRuntimeEmission {
	if q==nil || q.source==nil || q.runtime==nil || q.source.c!=c || c==nil ||
		c.closedPackageInit!=q.source.init || stack==nil || stack.forks==nil ||
		stack.forks.values!=q.source.values || !stack.active(c) ||
		slice!=q.runtime.originalSlice || mapSource!=q.runtime.originalMap {
		return nil
	}
	return &nativeVMPathIdentityRuntimeEmission{q,c,stack,q.runtime.slice,q.runtime.mapSource}
}

func (q *nativeVMPathIdentityRuntimeEmission) sources(c *Compiler)(string,string,bool) {
	if q==nil || q.ready==nil || q.ready.runtime==nil || q.c!=c || c==nil ||
		q.stack==nil || !q.stack.active(c) || q.slice!=q.ready.runtime.slice ||
		q.mapSource!=q.ready.runtime.mapSource {
		return "","",false
	}
	return q.slice,q.mapSource,true
}

func (q *nativeVMPathIdentityRuntimeEmission) verifiesEmitted(c *Compiler)bool {
	s,m,ok:=q.sources(c)
	return ok && string(c.files["src/go_slice.rs"])==s && string(c.files["src/go_map.rs"])==m
}

// The original top read is performed once before comparing its saved
// value. All distinct noncollection pairs still run the genuine
// admitted Go fallback, including its ordinary panic semantics.
func (q *nativeVMPathIdentityReady) body(e Emitter,stack *nativeVMStackEmitter,
	f *types.Func,d *ast.FuncDecl,runtime *nativeVMPathIdentityRuntimeEmission)string {
	if q==nil || q.source==nil || q.runtime==nil || runtime==nil || runtime.ready!=q || runtime.stack!=stack || runtime.c!=e.c ||
		e.c!=q.source.c || e.c==nil || e.c.closedPackageInit!=q.source.init ||
		stack==nil || stack.forks==nil || stack.forks.values!=q.source.values || !stack.active(e.c) ||
		e.p!=q.source.reflect.pkg || e.test || e.genericName!="" ||
		f!=q.source.fn || d!=q.source.decl || e.p.Info.Defs[d.Name]!=f ||
		e.slots[q.source.recv] || e.slots[q.source.input] || e.ptrElem(q.source.recv.Type())==nil {
		return ""
	}
	if _,_,ok:=runtime.sources(e.c);!ok {
		return ""
	}
	s:=q.source
	fallback:=q.fallback(e,s.fallback,"_g_input","_g_saved")
	if fallback=="" {
		return ""
	}
	recv,input:=e.object(s.recv,s.recv.Name()),e.object(s.input,s.input.Name())
	e.c.usesPtr,e.c.usesMap,e.c.usesSlice=true,true,true
	tag:=ordinaryAnyRustType
	return "let _g_top = "+recv+".with(|r| r."+name(s.path.source.result.paths.Name())+
		".clone()).with(|s| s.top());\nlet "+nativeVMWireStackRustModule+
		"::PathSlot::Frame(_g_frame) = _g_top else { unreachable!(\"proved live original path frame\") };\n"+
		"let _g_saved = _g_frame."+name(s.value.Name())+";\nlet _g_input = "+input+".clone();\n"+
		"match (&_g_input, &_g_saved) {\n"+
		"("+tag+"::Array(a), "+tag+"::Array(b)) => a.same_go_reflect_data(b) && a.len()==b.len(),\n"+
		"("+tag+"::Object(a), "+tag+"::Object(b)) => a.same_go_reflect_data(b) && a.len()==b.len(),\n"+
		"("+tag+"::Array(a), "+tag+"::Object(b)) => a.is_nil() && b.is_nil() && a.len()==b.len(),\n"+
		"("+tag+"::Object(a), "+tag+"::Array(b)) => a.is_nil() && b.is_nil() && a.len()==b.len(),\n"+
		"("+tag+"::Float64(a), "+tag+"::Float64(b)) => a==b || (a.is_nan() && b.is_nan()),\n"+
		"_ => "+fallback+",\n}"
}
