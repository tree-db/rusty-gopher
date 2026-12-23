package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// A real one-value NewIter call returns a fresh unitIter. The payload
// is read from its original retained object exactly once (including a
// raw nominal error). The exhausted packet is nil,false, not a cached
// Error value. This is source custody rather than a new Pull runtime.
type nativeCoreUnitErrorIter struct {
	p *Package
	pull *ordinaryOwnedPullProtocol
	newIter, next *types.Func
	owner *types.Named
	birth *ast.UnaryExpr
	value, done *types.Var
	store *ast.AssignStmt
	result *ast.ReturnStmt
}

func prepareNativeCoreUnitErrorIter(domain *nativeCoreErrorDomainSource,
	pull *ordinaryOwnedPullProtocol) *nativeCoreUnitErrorIter {
	if domain==nil || domain.p==nil || domain.p.Info==nil || domain.newIter==nil || domain.iter==nil ||
		pull==nil || pull.iface!=domain.iter || !pull.pkgs[domain.p] {
		return nil
	}
	p,info:=domain.p,domain.p.Info
	a:=types.Universe.Lookup("any").Type()
	n:=nativeCoreErrorScopeNamed(p,"unitIter")
	layout:=nativeVMTryPrivateFields(n,[]types.Type{a,types.Typ[types.Bool]})
	if n==nil || layout==nil {
		return nil
	}
	value,done:=layout.Field(0),layout.Field(1)
	if value.Name()!="value" || done.Name()!="done" {
		return nil
	}
	ptr:=types.NewPointer(n)
	ms:=types.NewMethodSet(ptr)
	sel:=ms.Lookup(p.Type,"Next")
	if ms.Len()!=1 || sel==nil || len(sel.Index())!=1 {
		return nil
	}
	next,_:=sel.Obj().(*types.Func)
	if next==nil || next.Pkg()!=p.Type || !ordinaryOwnedPullResult(next.Type().(*types.Signature)) {
		return nil
	}
	d:=nativeCallAddressDecl(p,next)
	if d==nil || d.Body==nil || len(d.Body.List)!=3 || d.Recv==nil || len(d.Recv.List)!=1 {
		return nil
	}
	r:=next.Type().(*types.Signature).Recv()
	g,_:=d.Body.List[0].(*ast.IfStmt)
	store,_:=d.Body.List[1].(*ast.AssignStmt)
	ret,_:=d.Body.List[2].(*ast.ReturnStmt)
	if r==nil || !types.Identical(r.Type(),ptr) || g==nil || g.Init!=nil || g.Else!=nil ||
		g.Body==nil || len(g.Body.List)!=1 || nativeVMEntryDirectField(p,g.Cond,r)!=done ||
		store==nil || store.Tok!=token.ASSIGN || len(store.Lhs)!=1 || len(store.Rhs)!=1 ||
		nativeVMEntryDirectField(p,store.Lhs[0],r)!=done || !nativeRetainedInputBool(p,store.Rhs[0],true) ||
		ret==nil || len(ret.Results)!=2 || nativeVMEntryDirectField(p,ret.Results[0],r)!=value ||
		!nativeRetainedInputBool(p,ret.Results[1],true) {
		return nil
	}
	end,_:=g.Body.List[0].(*ast.ReturnStmt)
	if end==nil || len(end.Results)!=2 || !info.Types[ast.Unparen(end.Results[0])].IsNil() ||
		!nativeRetainedInputBool(p,end.Results[1],false) {
		return nil
	}

	maker:=domain.newIter
	m:=nativeCallAddressDecl(p,maker)
	sig:=maker.Type().(*types.Signature)
	if m==nil || m.Body==nil || len(m.Body.List)!=1 || sig.Recv()!=nil || !sig.Variadic() ||
		sig.Params().Len()!=1 || !types.Identical(sig.Params().At(0).Type(),types.NewSlice(a)) ||
		sig.Results().Len()!=1 || !types.Identical(sig.Results().At(0).Type(),domain.iter) {
		return nil
	}
	sw,_:=m.Body.List[0].(*ast.SwitchStmt)
	if sw==nil || sw.Init!=nil || sw.Body==nil || len(sw.Body.List)!=3 {
		return nil
	}
	length:=nativeCLIArgBuiltin(p,sw.Tag,"len",1)
	if length==nil || ordinaryIteratorVariable(info,length.Args[0])!=sig.Params().At(0) {
		return nil
	}
	zero,_:=sw.Body.List[0].(*ast.CaseClause)
	one,_:=sw.Body.List[1].(*ast.CaseClause)
	other,_:=sw.Body.List[2].(*ast.CaseClause)
	if zero==nil || len(zero.List)!=1 || !nativeVMEntryInt(p,zero.List[0],0) ||
		one==nil || len(one.List)!=1 || !nativeVMEntryInt(p,one.List[0],1) || len(one.Body)!=1 ||
		other==nil || len(other.List)!=0 {
		return nil
	}
	unitRet,_:=one.Body[0].(*ast.ReturnStmt)
	if unitRet==nil || len(unitRet.Results)!=1 {
		return nil
	}
	addr,_:=ast.Unparen(unitRet.Results[0]).(*ast.UnaryExpr)
	if addr==nil || addr.Op!=token.AND || !types.Identical(info.TypeOf(addr),ptr) {
		return nil
	}
	lit,_:=ast.Unparen(addr.X).(*ast.CompositeLit)
	if lit==nil || !types.Identical(info.TypeOf(lit),n) || len(lit.Elts)!=1 {
		return nil
	}
	elem,_:=lit.Elts[0].(*ast.KeyValueExpr)
	if elem==nil {
		return nil
	}
	key,_:=elem.Key.(*ast.Ident)
	index,_:=ast.Unparen(elem.Value).(*ast.IndexExpr)
	if key==nil || info.Uses[key]!=value || index==nil ||
		ordinaryIteratorVariable(info,index.X)!=sig.Params().At(0) || !nativeVMEntryInt(p,index.Index,0) {
		return nil
	}
	binding:=pull.sites[addr]
	if binding.method!=next || !types.Identical(binding.source,ptr) ||
		!types.Identical(binding.want,domain.iter) {
		return nil
	}
	// The only concrete unit-field observers are the original
	// constructor key and three actual Next reads/writes.
	guardRead,_:=ast.Unparen(g.Cond).(*ast.SelectorExpr)
	doneWrite,_:=ast.Unparen(store.Lhs[0]).(*ast.SelectorExpr)
	valueRead,_:=ast.Unparen(ret.Results[0]).(*ast.SelectorExpr)
	typeUse,_:=ast.Unparen(lit.Type).(*ast.Ident)
	receiverUse:=nativeVMBreakPointerSyntax(p,d.Recv.List[0].Type,n)
	if guardRead==nil || doneWrite==nil || valueRead==nil || typeUse==nil || receiverUse==nil {
		return nil
	}
	fields:=map[*ast.Ident]bool{key:true,guardRead.Sel:true,doneWrite.Sel:true,valueRead.Sel:true}
	typesUsed:=map[*ast.Ident]bool{typeUse:true,receiverUse:true}
	for id,obj:=range info.Uses {
		if obj==value || obj==done {
			if !fields[id] {
				return nil
			}
			delete(fields,id)
		}
		if obj==n.Obj() {
			if !typesUsed[id] {
				return nil
			}
			delete(typesUsed,id)
		}
	}
	if len(fields)!=0 || len(typesUsed)!=0 {
		return nil
	}
	return &nativeCoreUnitErrorIter{p,pull,maker,next,n,addr,value,done,store,ret}
}

type nativeCoreZeroIterSources struct {
	zero *nativeCoreZeroIdentitySource
	unit *nativeCoreUnitErrorIter
	args *nativeCLIArgumentVariables
	ingress *ordinaryNormalizedIngress
	arity *ordinaryLocalErrorSite
	codeForward *ast.CallExpr
	queryRun,queryContext *types.Func
	queryCompile *ast.CallExpr
	queryError *types.Var
	queryGuard *ast.IfStmt
	queryFailure *ast.CallExpr
	queryForward *ast.CallExpr
	queryCode *ast.CallExpr
}

func nativeCoreZeroIterMethod(p *Package, owner *types.Named,name string) *types.Func {
	if owner==nil {
		return nil
	}
	s:=types.NewMethodSet(types.NewPointer(owner)).Lookup(p.Type,name)
	if s==nil || len(s.Index())!=1 {
		return nil
	}
	f,_:=s.Obj().(*types.Func)
	if f==nil || f.Pkg()!=p.Type {
		return nil
	}
	return f
}

// Both actual one-value error returns, Code.RunWithContext's arity
// branch and Query.RunWithContext's raw compile failure, share the
// same source unit owner. No conclusion about unreachable branch,
// actual CLI arity equality or generic library use is drawn here.
func prepareNativeCoreZeroIterSources(zero *nativeCoreZeroIdentitySource,
	unit *nativeCoreUnitErrorIter, args *nativeCLIArgumentVariables,
	ingress *ordinaryNormalizedIngress) *nativeCoreZeroIterSources {
	if zero==nil || zero.core==nil || zero.core.mixed==nil || unit==nil || unit.p!=zero.core.p || unit.newIter!=zero.core.newIter ||
		args==nil || args.source==nil || args.namesField==nil || args.retained==nil ||
		args.retained.pkg!=unit.p || args.source.p!=zero.core.mixed.cli ||
		ingress==nil || ingress.p!=unit.p || ingress.method==nil || args.source.coreRun==nil {
		return nil
	}
	p,info:=unit.p,unit.p.Info
	a:=types.Universe.Lookup("any").Type()
	code,query:=nativeCoreErrorScopeNamed(p,"Code"),nativeCoreErrorScopeNamed(p,"Query")
	if code==nil || query==nil {
		return nil
	}
	run:=nativeCoreZeroIterMethod(p,code,"Run")
	with:=nativeCoreZeroIterMethod(p,code,"RunWithContext")
	if run==nil || with!=ingress.method || run!=args.source.coreRun || with==nil {
		return nil
	}
	sig:=with.Type().(*types.Signature)
	if sig.Params().Len()!=3 || sig.Recv()==nil || !types.Identical(sig.Recv().Type(),types.NewPointer(code)) {
		return nil
	}
	contextType,_:=types.Unalias(sig.Params().At(0).Type()).(*types.Named)
	if contextType==nil || contextType.Obj().Pkg()==nil || contextType.Obj().Pkg().Path()!="context" ||
		contextType.Obj().Pkg().Scope().Lookup("Context")!=contextType.Obj() {
		return nil
	}
	codeForward:=ingress.preparesForwarder(run,contextType.Obj().Pkg())
	d:=nativeCallAddressDecl(p,with)
	if codeForward==nil || d==nil || d.Body==nil || len(d.Body.List)!=3 {
		return nil
	}
	g,_:=d.Body.List[0].(*ast.IfStmt)
	if g==nil || g.Init!=nil || g.Body==nil || len(g.Body.List)!=1 {
		return nil
	}
	cond,_:=ast.Unparen(g.Cond).(*ast.BinaryExpr)
	if cond==nil || cond.Op!=token.GTR {
		return nil
	}
	left,right:=nativeCLIArgBuiltin(p,cond.X,"len",1),nativeCLIArgBuiltin(p,cond.Y,"len",1)
	if left==nil || right==nil || ordinaryIteratorVariable(info,left.Args[0])!=sig.Params().At(2) ||
		nativeVMEntryDirectField(p,right.Args[0],sig.Recv())!=args.namesField {
		return nil
	}
	r,_:=g.Body.List[0].(*ast.ReturnStmt)
	if r==nil || len(r.Results)!=1 {
		return nil
	}
	call,_:=ast.Unparen(r.Results[0]).(*ast.CallExpr)
	if call==nil || call.Ellipsis.IsValid() || len(call.Args)!=1 {
		return nil
	}
	fn,_:=ast.Unparen(call.Fun).(*ast.Ident)
	addr,_:=ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
	arity:=zero.exposed[addr]
	want:=nativeCoreErrorScopeNamed(p,"tooManyVariableValuesError")
	if fn==nil || info.Uses[fn]!=unit.newIter || arity==nil || arity.owner==nil ||
		arity.owner.named!=want || !arity.owner.zero || arity.ret!=r || arity.iterCall!=call ||
		!exactRecursiveEmptyInterface(arity.target) {
		return nil
	}

	qrun,qctx:=nativeCoreZeroIterMethod(p,query,"Run"),nativeCoreZeroIterMethod(p,query,"RunWithContext")
	if qrun==nil || qctx==nil || !nativeVMTrySignature(qrun,[]types.Type{a},[]types.Type{zero.core.iter}) ||
		!nativeVMTrySignature(qctx,[]types.Type{contextType,a},[]types.Type{zero.core.iter}) {
		return nil
	}
	queryDecl:=nativeCallAddressDecl(p,qctx)
	forwardDecl:=nativeCallAddressDecl(p,qrun)
	if queryDecl==nil || queryDecl.Body==nil || len(queryDecl.Body.List)!=3 ||
		forwardDecl==nil || forwardDecl.Body==nil || len(forwardDecl.Body.List)!=1 {
		return nil
	}
	qSig:=qctx.Type().(*types.Signature)
	fSig:=qrun.Type().(*types.Signature)
	if qSig.Recv()==nil || fSig.Recv()==nil ||
		!types.Identical(qSig.Recv().Type(),types.NewPointer(query)) ||
		!types.Identical(fSig.Recv().Type(),types.NewPointer(query)) {
		return nil
	}
	bind,_:=queryDecl.Body.List[0].(*ast.AssignStmt)
	fail,_:=queryDecl.Body.List[1].(*ast.IfStmt)
	okRet,_:=queryDecl.Body.List[2].(*ast.ReturnStmt)
	if bind==nil || bind.Tok!=token.DEFINE || len(bind.Lhs)!=2 || len(bind.Rhs)!=1 ||
		fail==nil || fail.Init!=nil || fail.Else!=nil || fail.Body==nil || len(fail.Body.List)!=1 ||
		okRet==nil || len(okRet.Results)!=1 {
		return nil
	}
	comp,_:=ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
	cv,err:=ordinaryKeysDefined(info,bind.Lhs[0]),ordinaryKeysDefined(info,bind.Lhs[1])
	check,_:=ast.Unparen(fail.Cond).(*ast.BinaryExpr)
	if comp==nil || comp.Ellipsis.IsValid() || len(comp.Args)!=1 || cv==nil || err==nil ||
		!types.Identical(cv.Type(),types.NewPointer(code)) || !goError(err.Type()) ||
		ordinaryIteratorVariable(info,comp.Args[0])!=qSig.Recv() ||
		check==nil || check.Op!=token.NEQ || ordinaryIteratorVariable(info,check.X)!=err ||
		!info.Types[ast.Unparen(check.Y)].IsNil() {
		return nil
	}
	compileID,_:=ast.Unparen(comp.Fun).(*ast.Ident)
	compile:=nativeCoreErrorScopeFunc(p,"Compile")
	if compileID==nil || compile==nil || info.Uses[compileID]!=compile {
		return nil
	}
	bad,_:=fail.Body.List[0].(*ast.ReturnStmt)
	if bad==nil || len(bad.Results)!=1 {
		return nil
	}
	failure,_:=ast.Unparen(bad.Results[0]).(*ast.CallExpr)
	if failure==nil || failure.Ellipsis.IsValid() || len(failure.Args)!=1 ||
		ordinaryIteratorVariable(info,failure.Args[0])!=err {
		return nil
	}
	failureID,_:=ast.Unparen(failure.Fun).(*ast.Ident)
	if failureID==nil || info.Uses[failureID]!=unit.newIter {
		return nil
	}
	codeCall,codeSel,codeMethod:=ordinaryNormalizeBoundCall(p,okRet.Results[0])
	if codeMethod!=with || codeCall==nil || codeCall.Ellipsis.IsValid() || len(codeCall.Args)!=2 ||
		ordinaryIteratorVariable(info,codeSel.X)!=cv || ordinaryIteratorVariable(info,codeCall.Args[0])!=qSig.Params().At(0) ||
		ordinaryIteratorVariable(info,codeCall.Args[1])!=qSig.Params().At(1) {
		return nil
	}
	fret,_:=forwardDecl.Body.List[0].(*ast.ReturnStmt)
	if fret==nil || len(fret.Results)!=1 {
		return nil
	}
	qforward,qsel,qfn:=ordinaryNormalizeBoundCall(p,fret.Results[0])
	if qfn!=qctx || qforward==nil || qforward.Ellipsis.IsValid() || len(qforward.Args)!=2 ||
		ordinaryIteratorVariable(info,qsel.X)!=fSig.Recv() ||
		ordinaryIteratorVariable(info,qforward.Args[1])!=fSig.Params().At(0) {
		return nil
	}
	background,_:=ast.Unparen(qforward.Args[0]).(*ast.CallExpr)
	if background==nil || background.Ellipsis.IsValid() || len(background.Args)!=0 {
		return nil
	}
	backSel,_:=ast.Unparen(background.Fun).(*ast.SelectorExpr)
	if backSel==nil || info.Uses[backSel.Sel]!=contextType.Obj().Pkg().Scope().Lookup("Background") ||
		info.Selections[backSel]!=nil {
		return nil
	}
	return &nativeCoreZeroIterSources{zero,unit,args,ingress,arity,codeForward,qrun,qctx,comp,err,fail,failure,qforward,codeCall}
}

// Exact original built-in error-to-Any packet source. Actual retained
// unit Pull ownership, raw tagged error emission and all selected
// Code/Query Run consumers must still be closed separately.
func (q *nativeCoreZeroIterSources) ownsArityBirth(p *Package, addr *ast.UnaryExpr,
	call *ast.CallExpr) bool {
	return q!=nil && q.unit!=nil && p==q.unit.p && q.arity!=nil && q.arity.ptr==addr &&
		q.arity.iterCall==call
}

func (q *nativeCoreZeroIterSources) ownsQueryFailure(p *Package, compile,iter *ast.CallExpr,
	err *types.Var) bool {
	return q!=nil && p==q.unit.p && q.queryCompile==compile && q.queryFailure==iter &&
		q.queryError==err
}
