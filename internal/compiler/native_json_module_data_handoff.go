package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
	"slices"
)

// The actual selected compiler's JSON-module import result reaches two
// separate original code literals. The metadata and basic optional-method
// guards remain original source. The latter is absent only on this
// authenticated concrete ModuleLoader, not on arbitrary implementations.
type nativeJSONModuleValueHandoff struct {
	ports *nativeJSONModuleLivePorts
	loader *nativeModuleLoaderTransport
	entrance *nativeCLICompileModuleSource
	normalizer *ordinaryNumericNormalizer
	code *nativeVMCodeDataOrigins
	meta,basic *nativeModuleLoaderProjection
	fn *types.Func
	value *types.Var
	normalize *ast.CallExpr
	seeds [2]*ast.CompositeLit
	seedValues [2]*ast.Ident
	stores [2]*ast.CallExpr
}

func moduleJSONResultGuard(p *Package, q *nativeModuleLoaderProjection, vals *types.Var) *types.Var {
	if p==nil || q==nil || q.guard==nil || q.guard.Body==nil || len(q.guard.Body.List)!=1 || q.call==nil { return nil }
	i,_:=q.guard.Body.List[0].(*ast.IfStmt)
	if i==nil || i.Else!=nil || i.Body==nil || len(i.Body.List)!=1 { return nil }
	a,_:=i.Init.(*ast.AssignStmt)
	if a==nil || a.Tok!=token.ASSIGN || len(a.Lhs)!=2 || len(a.Rhs)!=1 ||
		ast.Unparen(a.Rhs[0])!=q.call || nativeInputUse(p,a.Lhs[0])!=vals { return nil }
	err:=nativeInputUse(p,a.Lhs[1])
	ret,_:=i.Body.List[0].(*ast.ReturnStmt)
	if err==nil || !goError(err.Type()) || !nativeCLIProcessNotNil(p,i.Cond,err) ||
		ret==nil || len(ret.Results)!=1 || nativeInputUse(p,ret.Results[0])!=err { return nil }
	return err
}

// Exact direct append of one original code literal; do not grant a
// general compiler callback or field access because it has the same name.
func moduleJSONCodeLiteral(p *Package,w *ordinaryWordRecordPlan,recv *types.Var,stmt ast.Stmt,
	appendFn *types.Func, tag *types.Const,
) (*ast.CallExpr,*ast.CompositeLit,ast.Expr) {
	x,_:=stmt.(*ast.ExprStmt)
	if x==nil { return nil,nil,nil }
	call:=nativeCLIProcessMethod(p,x.X,recv,appendFn,1)
	if call==nil || call.Ellipsis.IsValid() { return nil,nil,nil }
	addr,_:=ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
	if addr==nil || addr.Op!=token.AND || !types.Identical(p.Info.TypeOf(addr),types.NewPointer(w.owner)) { return nil,nil,nil }
	lit,_:=ast.Unparen(addr.X).(*ast.CompositeLit)
	if lit==nil || !types.Identical(p.Info.TypeOf(lit),w.owner) || len(lit.Elts)!=2 { return nil,nil,nil }
	var op,val ast.Expr
	for _,x:=range lit.Elts {
		kv,_:=x.(*ast.KeyValueExpr)
		if kv==nil { return nil,nil,nil }
		switch logicalID(p.Info,kv.Key,false) {
		case w.discriminant:
			if op!=nil { return nil,nil,nil }; op=kv.Value
		case w.payload:
			if val!=nil { return nil,nil,nil }; val=kv.Value
		default:
			return nil,nil,nil
		}
	}
	if op==nil || logicalID(p.Info,op,false)!=tag || val==nil { return nil,nil,nil }
	return call,lit,val
}

func moduleJSONDirectMethod(p *Package,call *ast.CallExpr,recv *types.Var) *types.Func {
	if p==nil || p.Info==nil || call==nil || call.Ellipsis.IsValid() || recv==nil { return nil }
	s,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s==nil || nativeInputUse(p,s.X)!=recv { return nil }
	m:=p.Info.Selections[s]
	if m==nil || m.Kind()!=types.MethodVal || len(m.Index())!=1 || !types.Identical(m.Recv(),recv.Type()) { return nil }
	f,_:=m.Obj().(*types.Func)
	if f==nil || f.Pkg()!=p.Type || nativeCLIProcessMethod(p,call,recv,f,len(call.Args))!=call { return nil }
	return f
}

// The exact original compiler append retains the same record pointer in
// its code slice. It cannot evaluate an operand or invoke a callback.
func moduleJSONAppendEffect(p *Package,w *ordinaryWordRecordPlan,owner *types.Named,appendFn *types.Func) bool {
	decl:=logicalDecl(p,appendFn)
	sig,recv:=nativeInputOwner(p,decl)
	if recv==nil || sig==nil || !types.Identical(recv.Type(),types.NewPointer(owner)) || sig.Params().Len()!=1 ||
		!types.Identical(sig.Params().At(0).Type(),types.NewPointer(w.owner)) || sig.Results().Len()!=0 ||
		sig.Variadic() || decl.Body==nil || len(decl.Body.List)!=1 { return false }
	a,_:=decl.Body.List[0].(*ast.AssignStmt)
	if a==nil || a.Tok!=token.ASSIGN || len(a.Lhs)!=1 || len(a.Rhs)!=1 { return false }
	lhs,_:=ast.Unparen(a.Lhs[0]).(*ast.SelectorExpr)
	call:=logicalCall(a.Rhs[0])
	if lhs==nil || nativeInputUse(p,lhs.X)!=recv || call==nil || call.Ellipsis.IsValid() || len(call.Args)!=2 ||
		logicalID(p.Info,call.Fun,false)!=types.Universe.Lookup("append") || nativeInputUse(p,call.Args[1])!=sig.Params().At(0) {
		return false
	}
	lhsSel:=p.Info.Selections[lhs]
	rhs,_:=ast.Unparen(call.Args[0]).(*ast.SelectorExpr)
	if lhsSel==nil || rhs==nil || nativeInputUse(p,rhs.X)!=recv { return false }
	got:=p.Info.Selections[rhs]
	field,_:=lhsSel.Obj().(*types.Var)
	return field!=nil && nativeCompilerDepthField(owner,field) && lhsSel.Kind()==types.FieldVal &&
		got!=nil&&got.Kind()==types.FieldVal&&got.Obj()==field&&
		len(lhsSel.Index())==1&&slices.Equal(lhsSel.Index(),got.Index())&&
		types.Identical(field.Type(),types.NewSlice(types.NewPointer(w.owner)))
}

func prepareNativeJSONModuleValueHandoff(ports *nativeJSONModuleLivePorts,loader *nativeModuleLoaderTransport,
	entrance *nativeCLICompileModuleSource,normalizer *ordinaryNumericNormalizer,code *nativeVMCodeDataOrigins,
) *nativeJSONModuleValueHandoff {
	if ports==nil || !ports.matchesSource() || loader==nil ||
		entrance==nil || entrance.module==nil || entrance.flags==nil || entrance.flags.position==nil ||
		entrance.flags.position.source==nil || normalizer==nil || !normalizer.keepsHeader ||
		code==nil || code.words==nil || code.data==nil || code.data.collections==nil ||
		code.data.collections.c!=ports.compiler { return nil }
	p,source,w:=ports.source.pkg,ports.source,code.words
	if loader.core!=p || w.pkg!=p || w.owner==nil || w.payload==nil || w.discriminant==nil ||
		normalizer.p!=p || entrance.module.pkg!=p || entrance.module.loader!=loader.bind.concrete ||
		entrance.loaderFn!=loader.bind.newLoader || entrance.moduleFn!=loader.bind.withLoader ||
		entrance.compileFn!=loader.bind.compile || loader.options[entrance.moduleOption]!=entrance.loader ||
		len(loader.options)!=1 || entrance.flags.position.source.pkg!=ports.before.decoder.pkg ||
		loader.providers[source.method]!=source.body { return nil }
	q:=&nativeJSONModuleValueHandoff{ports:ports,loader:loader,entrance:entrance,normalizer:normalizer,code:code}
	for _,s:=range loader.probes {
		if s==nil || s.asked==nil { return nil }
		switch s.asked.Name() {
		case "LoadJSONWithMeta":
			if q.meta!=nil || s.actual!=source.method { return nil };q.meta=s
		case "LoadJSON":
			if q.basic!=nil || s.actual!=nil { return nil };q.basic=s
		}
	}
	if q.meta==nil || q.basic==nil || q.meta.guard==nil || q.basic.guard==nil ||
		q.meta.guard.Else!=q.basic.guard { return nil }
	fallback,_:=q.basic.guard.Else.(*ast.BlockStmt)
	if fallback==nil || len(fallback.List)!=1 { return nil }
	failed,_:=fallback.List[0].(*ast.ReturnStmt)
	if failed==nil || len(failed.Results)!=1 || !goError(p.Info.TypeOf(failed.Results[0])) { return nil }
	var parents map[ast.Node]ast.Node
	for _,f:=range p.Files {
		m:=parentNodes(f)
		if m[q.meta.guard]!=nil {
			if parents!=nil { return nil };parents=m
		}
	}
	if parents==nil { return nil }
	body,_:=parents[q.meta.guard].(*ast.BlockStmt)
	if body==nil || len(body.List)!=8 || body.List[1]!=q.meta.guard { return nil }
	outer,_:=parents[body].(*ast.IfStmt)
	if outer==nil || outer.Body!=body || outer.Init!=nil || outer.Else!=nil { return nil }
	var decl *ast.FuncDecl
	for x:=ast.Node(outer);x!=nil;x=parents[x] {
		if d,ok:=x.(*ast.FuncDecl);ok { decl=d;break }
	}
	sig,recv:=nativeInputOwner(p,decl)
	if recv==nil || sig==nil || !types.Identical(recv.Type(),types.NewPointer(loader.bind.compiler)) { return nil }
	q.fn,_=p.Info.Defs[decl.Name].(*types.Func)
	if q.fn==nil { return nil }
	at:=slices.Index(decl.Body.List,ast.Stmt(outer))
	if at<=0 { return nil }
	nilGuard,_:=decl.Body.List[at-1].(*ast.IfStmt)
	if nilGuard==nil || nilGuard.Init!=nil || nilGuard.Else!=nil || nilGuard.Body==nil || len(nilGuard.Body.List)!=1 { return nil }
	test,_:=ast.Unparen(nilGuard.Cond).(*ast.BinaryExpr)
	nilReturn,_:=nilGuard.Body.List[0].(*ast.ReturnStmt)
	if test==nil || test.Op!=token.EQL || !loader.nilTests[test] || nilReturn==nil ||
		len(nilReturn.Results)!=1 || !goError(p.Info.TypeOf(nilReturn.Results[0])) { return nil }

	d,_:=body.List[0].(*ast.DeclStmt)
	if d==nil { return nil }
	g,_:=d.Decl.(*ast.GenDecl)
	if g==nil || g.Tok!=token.VAR || len(g.Specs)!=1 { return nil }
	v,_:=g.Specs[0].(*ast.ValueSpec)
	if v==nil || len(v.Names)!=1 || len(v.Values)!=0 { return nil }
	q.value=nativeInputDef(p,v.Names[0])
	if q.value==nil || !exactRecursiveEmptyInterface(q.value.Type()) { return nil }
	err:=moduleJSONResultGuard(p,q.meta,q.value)
	if err==nil || moduleJSONResultGuard(p,q.basic,q.value)!=err { return nil }
	a,_:=body.List[2].(*ast.AssignStmt)
	if a==nil || a.Tok!=token.ASSIGN || len(a.Lhs)!=1 || len(a.Rhs)!=1 || nativeInputUse(p,a.Lhs[0])!=q.value { return nil }
	q.normalize=logicalCall(a.Rhs[0])
	if q.normalize==nil || q.normalize.Ellipsis.IsValid() || len(q.normalize.Args)!=1 ||
		logicalID(p.Info,q.normalize.Fun,false)!=normalizer.fn || nativeInputUse(p,q.normalize.Args[0])!=q.value { return nil }
	pushTag,_:=p.Type.Scope().Lookup("oppush").(*types.Const)
	storeTag,_:=p.Type.Scope().Lookup("opstore").(*types.Const)
	if pushTag==nil || storeTag==nil || !types.Identical(pushTag.Type(),w.discriminant.Type()) ||
		!types.Identical(storeTag.Type(),w.discriminant.Type()) { return nil }
	first,_:=body.List[3].(*ast.ExprStmt)
	if first==nil { return nil }
	appendFn:=moduleJSONDirectMethod(p,logicalCall(first.X),recv)
	if appendFn==nil || !moduleJSONAppendEffect(p,w,loader.bind.compiler,appendFn) { return nil }
	for j,pos:=range []int{3,5} {
		call,lit,x:=moduleJSONCodeLiteral(p,w,recv,body.List[pos],appendFn,pushTag)
		id:=nativeInputIdent(x)
		if call==nil || lit==nil || id==nil || p.Info.Uses[id]!=q.value { return nil }
		matches:=0
		for _,seed:=range code.seed {
			if seed.at==lit && seed.expr==id { matches++ }
		}
		if matches!=1 { return nil }
		q.seeds[j],q.seedValues[j]=lit,id
		_,_,value:=moduleJSONCodeLiteral(p,w,recv,body.List[pos+1],appendFn,storeTag)
		q.stores[j]=logicalCall(value)
		if q.stores[j]==nil || moduleJSONDirectMethod(p,q.stores[j],recv)==nil { return nil }
	}
	ret,_:=body.List[7].(*ast.ReturnStmt)
	if ret==nil || len(ret.Results)!=1 || !nativeCLIProcessBuiltin(p,ret.Results[0],"nil") { return nil }
	// The normalizer is the only local replacement. The two tuple writes
	// and the two code literal operands are the other four physical uses;
	// the store effects are checked by the separate scope owner.
	metaInner:=q.meta.guard.Body.List[0].(*ast.IfStmt).Init.(*ast.AssignStmt)
	basicInner:=q.basic.guard.Body.List[0].(*ast.IfStmt).Init.(*ast.AssignStmt)
	if !moduleJSONExactUses(p,q.value,metaInner.Lhs[0],basicInner.Lhs[0],a.Lhs[0],q.normalize.Args[0],q.seedValues[0],q.seedValues[1]) {
		return nil
	}
	return q
}

// A positive seed includes the actual nonnil []any from the loader and
// the recursively normalized child family; true nil is possible among
// those children, not as the successful module result root. No failure,
// absent loader or unowned optional-method branch supplies a seed.
func (q *nativeJSONModuleValueHandoff) seedFamily(p *Package,lit *ast.CompositeLit,x ast.Expr,
	store *nativeJSONModuleScopeStoreEffects,
) (root types.Type,children []types.Type,childMayNil,ok bool) {
	if q==nil || q.ports==nil || q.code==nil || q.normalizer==nil || store==nil ||
		!q.ports.matchesSource() || p!=q.ports.source.pkg || store.handoff!=q { return nil,nil,false,false }
	selected:=-1
	for i,id:=range q.seedValues {
		if lit==q.seeds[i] && x==id { selected=i;break }
	}
	if selected<0 { return nil,nil,false,false }
	for _,s:=range q.stores[:selected] {
		if !store.owns(p,q.fn,q.normalize,s) { return nil,nil,false,false }
	}
	source:=q.ports.source
	raw,yes:=q.ports.successfulChildFamily(p,source.decode,source.append,source.value)
	if !yes { return nil,nil,false,false }
	out,yes:=q.normalizer.possibleAfter(raw)
	if !yes { return nil,nil,false,false }
	return source.vals.Type(),out,true,true
}
