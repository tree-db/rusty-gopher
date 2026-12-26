package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The actual timeArrayError zero-size allocations leave their private
// helper only as its error result. Every original caller immediately
// wraps that same nonnil error as a private cause, whose sole ordinary
// record observer is Error(). This extends the earlier nested literal
// cause path WITHOUT guessing zero-size pointer equality or changing
// the actual time provider. Unsafe/reflect/native observer closure
// remains a separate final boundary obligation.
type nativeCoreTimeErrorCauseRoute struct {
	call *ast.CallExpr
	binding *ast.AssignStmt
	guard *ast.IfStmt
	err *types.Var
	wrap *ordinaryLocalErrorSite
	field *types.Var
	reads []*ast.CallExpr
}

type nativeCoreTimeErrorCauseSource struct {
	zero *nativeCoreZeroIdentitySource
	nominal *types.Named
	function *types.Func
	births map[*ast.UnaryExpr]*ordinaryLocalErrorSite
	routes map[*ast.CallExpr]nativeCoreTimeErrorCauseRoute
}

func nativeCoreTimeErrorNamed(t types.Type,name string) *types.Named {
	if t==nil {
		return nil
	}
	n,_:=types.Unalias(t).(*types.Named)
	if n==nil || n.Obj().Pkg()==nil || n.Obj().Pkg().Path()!="time" ||
		n.Obj().Name()!=name || n.Obj().Pkg().Scope().Lookup(name)!=n.Obj() {
		return nil
	}
	return n
}

func prepareNativeCoreTimeErrorCauseSource(zero *nativeCoreZeroIdentitySource) *nativeCoreTimeErrorCauseSource {
	if zero==nil || zero.core==nil || zero.core.records==nil ||
		zero.core.p==nil || zero.core.p.Info==nil || zero.core.p.Type==nil {
		return nil
	}
	p,info:=zero.core.p,zero.core.p.Info
	n:=nativeCoreErrorScopeNamed(p,"timeArrayError")
	r:=zero.core.records.records[n]
	f:=nativeCoreErrorScopeFunc(p,"arrayToTime")
	if r==nil || !r.zero || r.layout==nil || r.layout.NumFields()!=0 ||
		zero.allCauseOnly[n] || f==nil {
		return nil
	}
	sig,_:=f.Type().(*types.Signature)
	if sig==nil || sig.Recv()!=nil || sig.Variadic() || sig.Params().Len()!=2 ||
		sig.Results().Len()!=2 || !types.Identical(sig.Params().At(0).Type(),types.NewSlice(types.Universe.Lookup("any").Type())) ||
		!goError(sig.Results().At(1).Type()) {
		return nil
	}
	t:=nativeCoreTimeErrorNamed(sig.Results().At(0).Type(),"Time")
	locPtr,_:=types.Unalias(sig.Params().At(1).Type()).(*types.Pointer)
	if locPtr==nil || t==nil {
		return nil
	}
	loc:=nativeCoreTimeErrorNamed(locPtr.Elem(),"Location")
	if loc==nil || loc.Obj().Pkg()!=t.Obj().Pkg() {
		return nil
	}
	d:=nativeVMTryFunc(p,f,[]types.Type{sig.Params().At(0).Type(),sig.Params().At(1).Type()},
		[]types.Type{t,types.Universe.Lookup("error").Type()})
	if d==nil || d.Body==nil {
		return nil
	}
	q:=&nativeCoreTimeErrorCauseSource{zero:zero,nominal:n,function:f,
		births:map[*ast.UnaryExpr]*ordinaryLocalErrorSite{},routes:map[*ast.CallExpr]nativeCoreTimeErrorCauseRoute{}}
	parents:=nativeCoreErrorTransferParents(d.Body)
	all:=0
	for _,site:=range zero.core.records.ordered {
		if site==nil || site.owner==nil {
			return nil
		}
		if site.owner.named!=n {
			continue
		}
		all++
		if site.ptr==nil || site.ret==nil || !goError(site.target) ||
			zero.exposed[site.ptr]!=site || len(site.ret.Results)!=2 ||
			ast.Unparen(site.ret.Results[1])!=site.ptr ||
			!types.Identical(info.TypeOf(site.ret.Results[0]),t) ||
			nativeCoreErrorTransferParent(parents,site.ptr)!=site.ret ||
			q.births[site.ptr]!=nil {
			return nil
		}
		q.births[site.ptr]=site
	}
	if all==0 || len(q.births)!=all {
		return nil
	}
	for _,file:=range p.Files {
		parents:=nativeCoreErrorTransferParents(file)
		for node:=range ast.Preorder(file) {
			id,_:=node.(*ast.Ident)
			if id==nil || info.Uses[id]!=f {
				continue
			}
			call,_:=nativeCoreErrorTransferParent(parents,id).(*ast.CallExpr)
			if call==nil || ast.Unparen(call.Fun)!=id || q.routes[call].call!=nil {
				return nil // no callback, alias or other observation of this func
			}
			route:=q.matchRoute(parents,call,t)
			if route==nil {
				return nil
			}
			q.routes[call]=*route
		}
	}
	if len(q.routes)==0 {
		return nil
	}
	return q
}

func (q *nativeCoreTimeErrorCauseSource) matchRoute(parents map[ast.Node]ast.Node,
	call *ast.CallExpr, timeType *types.Named) *nativeCoreTimeErrorCauseRoute {
	p,info:=q.zero.core.p,q.zero.core.p.Info
	if call==nil || call.Ellipsis.IsValid() || len(call.Args)!=2 {
		return nil
	}
	binding,_:=nativeCoreErrorTransferParent(parents,call).(*ast.AssignStmt)
	if binding==nil || binding.Tok!=token.DEFINE || len(binding.Lhs)!=2 || len(binding.Rhs)!=1 ||
		ast.Unparen(binding.Rhs[0])!=call {
		return nil
	}
	t,err:=ordinaryKeysDefined(info,binding.Lhs[0]),ordinaryKeysDefined(info,binding.Lhs[1])
	results,_:=info.TypeOf(call).(*types.Tuple)
	if t==nil || err==nil || !types.Identical(t.Type(),timeType) || !goError(err.Type()) ||
		results==nil || results.Len()!=2 || !types.Identical(results.At(0).Type(),timeType) ||
		!goError(results.At(1).Type()) {
		return nil
	}
	list,_:=nativeCoreErrorTransferParent(parents,binding).(*ast.BlockStmt)
	if list==nil {
		return nil
	}
	var guard *ast.IfStmt
	for i,stmt:=range list.List {
		if stmt==binding && i+1<len(list.List) {
			guard,_=list.List[i+1].(*ast.IfStmt)
		}
	}
	if guard==nil || guard.Init!=nil || guard.Else!=nil || guard.Body==nil || len(guard.Body.List)!=1 {
		return nil
	}
	cond,_:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if cond==nil || cond.Op!=token.NEQ ||
		ordinaryIteratorVariable(info,cond.X)!=err || !info.Types[ast.Unparen(cond.Y)].IsNil() {
		return nil
	}
	testID,_:=ast.Unparen(cond.X).(*ast.Ident)
	ret,_:=guard.Body.List[0].(*ast.ReturnStmt)
	if testID==nil || ret==nil || len(ret.Results)!=1 {
		return nil
	}
	addr,_:=ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
	site:=q.zero.core.records.sites[addr]
	if site==nil || site.owner==nil || site.owner.zero || site.owner.layout==nil ||
		site.value==nil || site.ret!=ret || !q.zero.core.records.ownsReturn(p,ret,addr,site.owner.method,site.owner.named) {
		return nil
	}
	// The two real wrap layouts end with a private error field. Its
	// concrete source observer must still be the exact cause.Error call.
	if site.owner.named!=nativeCoreErrorScopeNamed(p,"func0WrapError") &&
		site.owner.named!=nativeCoreErrorScopeNamed(p,"func1WrapError") {
		return nil
	}
	last:=site.owner.layout.NumFields()-1
	if last<0 || len(site.value.Elts)!=last+1 {
		return nil
	}
	cause,_:=ast.Unparen(site.value.Elts[last]).(*ast.Ident)
	field:=site.owner.layout.Field(last)
	if cause==nil || ordinaryIteratorVariable(info,cause)!=err || !goError(field.Type()) {
		return nil
	}
	reads:=nativeCoreCauseReads(p,site.owner,field)
	owner:=ordinaryIteratorEnclosingDecl(parents,binding)
	if len(reads)==0 || owner==nil || owner.Body==nil {
		return nil
	}
	// No subsequent return, comparison, reassignment, capture or other
	// call can observe this actual error result. Its only uses are the
	// nil-interface guard and the same raw cause in the wrapper.
	count:=0
	for node:=range ast.Preorder(owner.Body) {
		id,_:=node.(*ast.Ident)
		if id==nil || info.Uses[id]!=err {
			continue
		}
		if id!=testID && id!=cause {
			return nil
		}
		count++
	}
	if count!=2 {
		return nil
	}
	return &nativeCoreTimeErrorCauseRoute{call,binding,guard,err,site,field,reads}
}

// This optional source-only augmentation of the zero-size ledger is
// consumed only together with the checked provider/observer domain.
// It doesn't alter zero.allCauseOnly or claim a general pointer model.
func (q *nativeCoreTimeErrorCauseSource) ownsBirth(p *Package, addr *ast.UnaryExpr,
	owner *types.Named) bool {
	return q!=nil && q.zero!=nil && q.zero.core!=nil && p==q.zero.core.p &&
		owner==q.nominal && q.births[addr]!=nil
}

func (q *nativeCoreTimeErrorCauseSource) ownsRoute(p *Package, call *ast.CallExpr,
	wrap *ast.CompositeLit, observer *ast.CallExpr) bool {
	if q==nil || q.zero==nil || q.zero.core==nil || p!=q.zero.core.p || call==nil || wrap==nil || observer==nil {
		return false
	}
	route:=q.routes[call]
	if route.call!=call || route.wrap==nil || route.wrap.value!=wrap {
		return false
	}
	for _,read:=range route.reads {
		if read==observer {
			return true
		}
	}
	return false
}
