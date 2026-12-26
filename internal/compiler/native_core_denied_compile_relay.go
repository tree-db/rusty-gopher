package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The actual compiler propagates inputNotAllowedError through a graph
// of private *compiler methods before the original public Compile
// boundary. The graph is discovered backwards from the exact denied
// birth on the same checked declarations, not guessed from method
// names or inlined away merely because CLI normally supplies input.
type nativeCoreCompileErrorRef struct {
	p *Package
	id *ast.Ident
	parents map[ast.Node]ast.Node
}

func nativeCoreCompileErrorRefs(order []*Package) map[*types.Func][]nativeCoreCompileErrorRef {
	refs:=map[*types.Func][]nativeCoreCompileErrorRef{}
	for _,p:=range order {
		if p==nil || p.Type==nil || p.Info==nil {
			return nil
		}
		for _,file:=range p.Files {
			parents:=nativeCoreErrorTransferParents(file)
			for node:=range ast.Preorder(file) {
				id,_:=node.(*ast.Ident)
				if id==nil {
					continue
				}
				fn,_:=p.Info.Uses[id].(*types.Func)
				if fn!=nil {
					refs[fn]=append(refs[fn],nativeCoreCompileErrorRef{p,id,parents})
				}
			}
		}
	}
	return refs
}

// Only an actual direct call of the same typed function object. A
// selected method expression/value stored elsewhere, promoted method,
// or unrelated package qualifier is not proof of a relay.
func (ref nativeCoreCompileErrorRef) direct(fn *types.Func) (*ast.CallExpr,*ast.SelectorExpr) {
	if ref.p==nil || ref.p.Info==nil || ref.id==nil || fn==nil {
		return nil,nil
	}
	p,info:=ref.p,ref.p.Info
	sig,_:=fn.Type().(*types.Signature)
	if sig==nil || info.Uses[ref.id]!=fn {
		return nil,nil
	}
	var fun ast.Expr=ref.id
	var sel *ast.SelectorExpr
	if x,yes:=nativeCoreErrorTransferParent(ref.parents,ref.id).(*ast.SelectorExpr);yes {
		sel=x
		if sel.Sel!=ref.id {
			return nil,nil
		}
		if sig.Recv()!=nil {
			m:=info.Selections[sel]
			if m==nil || m.Kind()!=types.MethodVal || len(m.Index())!=1 || m.Obj()!=fn ||
				!types.Identical(m.Recv(),sig.Recv().Type()) {
				return nil,nil
			}
		} else {
			host,_:=ast.Unparen(sel.X).(*ast.Ident)
			pkg,_:=info.Uses[host].(*types.PkgName)
			if pkg==nil || pkg.Imported()!=fn.Pkg() || info.Selections[sel]!=nil {
				return nil,nil
			}
		}
		fun=sel
	} else if sig.Recv()!=nil || fn.Pkg()!=p.Type {
		return nil,nil
	}
	call,_:=nativeCoreErrorTransferParent(ref.parents,fun).(*ast.CallExpr)
	if call==nil || ast.Unparen(call.Fun)!=fun {
		return nil,nil
	}
	return call,sel
}

func nativeCoreCompileErrorSlot(fn *types.Func) int {
	if fn==nil {
		return -1
	}
	sig,_:=fn.Type().(*types.Signature)
	if sig==nil {
		return -1
	}
	out:=-1
	for i:=0;i<sig.Results().Len();i++ {
		if goError(sig.Results().At(i).Type()) {
			if out>=0 {
				return -1
			}
			out=i
		}
	}
	return out
}

type nativeCoreCompileErrorRelay struct {
	call *ast.CallExpr
	caller,callee *types.Func
	ret *ast.ReturnStmt
	guard *ast.IfStmt
	slot *types.Var
	debug *nativeCoreMissingFuncAssertion
}

type nativeCoreDeniedCompileRelay struct {
	zero *nativeCoreZeroIdentitySource
	iter *nativeCoreZeroIterSources
	input *nativeCLIInputOptionSource
	cli *nativeCLICompileError
	methods *nativeCoreErrorMethodSets
	birth *ordinaryLocalErrorSite
	compile *types.Func
	order []*Package
	functions map[*types.Func]bool
	relays map[*ast.CallExpr]nativeCoreCompileErrorRelay
}

func (q *nativeCoreDeniedCompileRelay) matchRelay(ref nativeCoreCompileErrorRef,
	fn *types.Func) *nativeCoreCompileErrorRelay {
	p,info:=q.zero.core.p,q.zero.core.p.Info
	if ref.p!=p {
		return nil
	}
	call,sel:=ref.direct(fn)
	if call==nil || sel==nil || call.Ellipsis.IsValid() {
		return nil
	}
	d:=ordinaryIteratorEnclosingDecl(ref.parents,call)
	if d==nil || d.Body==nil {
		return nil
	}
	caller,_:=info.Defs[d.Name].(*types.Func)
	if caller==nil || caller.Pkg()!=p.Type {
		return nil
	}
	cs:=caller.Type().(*types.Signature)
	var receiver *types.Var
	if caller==q.compile {
		if cs.Recv()!=nil || len(d.Body.List)==0 {
			return nil
		}
		start,_:=d.Body.List[0].(*ast.AssignStmt)
		if start==nil || start.Tok!=token.DEFINE || len(start.Lhs)!=1 || len(start.Rhs)!=1 {
			return nil
		}
		receiver=ordinaryKeysDefined(info,start.Lhs[0])
		addr,_:=ast.Unparen(start.Rhs[0]).(*ast.UnaryExpr)
		if addr==nil || addr.Op!=token.AND {
			return nil
		}
		lit,_:=ast.Unparen(addr.X).(*ast.CompositeLit)
		if lit==nil || len(lit.Elts)!=0 || !types.Identical(info.TypeOf(lit),q.input.core.bind.receiver) {
			return nil
		}
	} else {
		receiver=cs.Recv()
	}
	rtype:=types.NewPointer(q.input.core.bind.receiver)
	if receiver==nil || !types.Identical(receiver.Type(),rtype) || ordinaryIteratorVariable(info,sel.X)!=receiver {
		return nil
	}
	sourceSlot,destSlot:=nativeCoreCompileErrorSlot(fn),nativeCoreCompileErrorSlot(caller)
	if sourceSlot<0 || destSlot<0 {
		return nil
	}
	fs:=fn.Type().(*types.Signature)
	parent:=nativeCoreErrorTransferParent(ref.parents,call)
	if ret,yes:=parent.(*ast.ReturnStmt);yes {
		if len(ret.Results)!=1 || ast.Unparen(ret.Results[0])!=call || fs.Results().Len()!=cs.Results().Len() ||
			sourceSlot!=destSlot {
			return nil
		}
		for i:=0;i<fs.Results().Len();i++ {
			if !types.Identical(fs.Results().At(i).Type(),cs.Results().At(i).Type()) {
				return nil
			}
		}
		return &nativeCoreCompileErrorRelay{call:call,caller:caller,callee:fn,ret:ret}
	}
	bind,_:=parent.(*ast.AssignStmt)
	if bind==nil || bind.Tok!=token.DEFINE && bind.Tok!=token.ASSIGN ||
		len(bind.Rhs)!=1 || ast.Unparen(bind.Rhs[0])!=call || len(bind.Lhs)!=fs.Results().Len() {
		return nil
	}
	err:=ordinaryIteratorVariable(info,bind.Lhs[sourceSlot])
	guard,_:=nativeCoreErrorTransferParent(ref.parents,bind).(*ast.IfStmt)
	if err==nil || !goError(err.Type()) || guard==nil || guard.Init!=bind ||
		guard.Else!=nil || guard.Body==nil || len(guard.Body.List)==0 {
		return nil
	}
	cond,_:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if cond==nil || cond.Op!=token.NEQ || ordinaryIteratorVariable(info,cond.X)!=err ||
		!info.Types[ast.Unparen(cond.Y)].IsNil() {
		return nil
	}
	ret,_:=guard.Body.List[len(guard.Body.List)-1].(*ast.ReturnStmt)
	if ret==nil || len(ret.Results)!=cs.Results().Len() ||
		ordinaryIteratorVariable(info,ret.Results[destSlot])!=err {
		return nil
	}
	for i,x:=range ret.Results {
		if i!=destSlot && !info.Types[ast.Unparen(x)].IsNil() {
			return nil
		}
	}
	row:=&nativeCoreCompileErrorRelay{call:call,caller:caller,callee:fn,ret:ret,guard:guard,slot:err}
	if len(guard.Body.List)==1 {
		return row
	}
	// Only the real debug compileFunc self-call, whose exact special
	// assertion can match funcNotFoundError but not inputNotAllowedError.
	// All other extra operations on an error path remain unproved.
	debug:=q.zero.core.records.missingFuncAssert
	if len(guard.Body.List)!=2 || debug==nil || debug.call!=call || debug.branch!=guard.Body.List[0] ||
		debug.err!=err || debug.failure!=ret || debug.owner.named==q.birth.owner.named ||
		!q.zero.core.records.ownsMissingFuncAssertion(p,debug.assert,debug.owner.named) {
		return nil
	}
	row.debug=debug
	return row
}

// Actual Compile has two original receiving routes in this selected
// command graph: the real CLI compile/error wrapper and the Query
// convenience method that emits a raw one-item error iterator.
func prepareNativeCoreDeniedCompileRelay(zero *nativeCoreZeroIdentitySource,
	iter *nativeCoreZeroIterSources,input *nativeCLIInputOptionSource,cli *nativeCLICompileError,
	methods *nativeCoreErrorMethodSets,order []*Package) *nativeCoreDeniedCompileRelay {
	if zero==nil || zero.core==nil || zero.core.p==nil || zero.core.records==nil || zero.core.mixed==nil ||
		iter==nil || iter.zero!=zero || iter.unit==nil || iter.args==nil || iter.args.source==nil ||
		input==nil || input.core==nil || input.cli!=iter.args.source ||
		input.compile!=iter.args.compile || input.core.pkg!=zero.core.p ||
		cli==nil || cli.module==nil || cli.module.query==nil || cli.module.query.source==nil ||
		methods==nil || methods.domain!=zero.core || !zero.core.mixed.matchesOrder(order) {
		return nil
	}
	p:=zero.core.p
	if cli.p!=input.cli.p || cli.p!=zero.core.mixed.cli || cli.run!=input.cli.run || cli.raw==nil ||
		input.core.compileGuard==nil || input.core.compileGuard.Body==nil ||
		len(input.core.compileGuard.Body.List)!=1 || input.core.bind.compile==nil ||
		input.core.bind.denied!=nativeCoreErrorScopeNamed(p,"inputNotAllowedError") {
		return nil
	}
	r:=nativeRetainedInputOneReturn(input.core.compileGuard.Body.List[0],1)
	if r==nil {
		return nil
	}
	addr,_:=ast.Unparen(r.Results[0]).(*ast.UnaryExpr)
	birth:=zero.exposed[addr]
	if birth==nil || birth.owner==nil || !birth.owner.zero || birth.owner.named!=input.core.bind.denied ||
		birth.ret!=r || !goError(birth.target) {
		return nil
	}
	compile:=nativeCoreErrorScopeFunc(p,"Compile")
	if compile==nil || iter.queryCompile==nil || iter.queryFailure==nil || iter.queryError==nil {
		return nil
	}
	q:=&nativeCoreDeniedCompileRelay{zero:zero,iter:iter,input:input,cli:cli,methods:methods,
		birth:birth,compile:compile,order:append([]*Package(nil),order...),
		functions:map[*types.Func]bool{},relays:map[*ast.CallExpr]nativeCoreCompileErrorRelay{}}
	refs:=nativeCoreCompileErrorRefs(order)
	if refs==nil {
		return nil
	}
	// Query/JSON module assertions cannot match this known local
	// pointer type. The remaining original CLI path stores the raw
	// object in compileError and lazily invokes its Error observer.
	deniedType:=types.NewPointer(birth.owner.named)
	queryView:=cli.module.query.source.fromMod.assert
	jsonView:=cli.module.assert
	for _,row:=range []struct{kind nativeCoreErrorMethodView; site *ast.TypeAssertExpr}{
		{nativeCoreErrorQueryView,queryView},{nativeCoreErrorJSONView,jsonView},
	} {
		fn,known:=methods.localMethod(cli.p,row.kind,row.site,deniedType)
		if !known || fn!=nil {
			return nil
		}
	}
	pending:=[]*types.Func{input.core.bind.compile}
	q.functions[pending[0]]=true
	var reached bool
	for i:=0;i<len(pending);i++ {
		fn:=pending[i]
		if fn==compile {
			reached=true
			continue
		}
		if len(refs[fn])==0 {
			return nil
		}
		for _,ref:=range refs[fn] {
			row:=q.matchRelay(ref,fn)
			if row==nil || q.relays[row.call].call!=nil {
				return nil
			}
			q.relays[row.call]=*row
			if !q.functions[row.caller] {
				q.functions[row.caller]=true
				pending=append(pending,row.caller)
			}
		}
	}
	if !reached {
		return nil
	}
	seenQuery,seenCLI:=false,false
	for _,ref:=range refs[compile] {
		call,_:=ref.direct(compile)
		if call==nil {
			return nil
		}
		switch {
		case ref.p==p && call==iter.queryCompile && !seenQuery:
			seenQuery=true
		case ref.p==cli.p && call==input.compile && !seenCLI:
			bind,_:=nativeCoreErrorTransferParent(ref.parents,call).(*ast.AssignStmt)
			if bind==nil || bind.Tok!=token.DEFINE || len(bind.Lhs)!=2 || len(bind.Rhs)!=1 ||
				ordinaryKeysDefined(cli.p.Info,bind.Lhs[1])!=cli.raw {
				return nil
			}
			seenCLI=true
		default:
			return nil // no unowned whole Compile value or caller
		}
	}
	if !seenQuery || !seenCLI {
		return nil
	}
	return q
}

// The local relay proof supplies only this zero-size error path. It is
// not sufficient by itself for the complete remaining compile-error
// family or for native provider side effects across original defers.
func (q *nativeCoreDeniedCompileRelay) ownsBirth(p *Package, addr *ast.UnaryExpr,
	ret *ast.ReturnStmt) bool {
	return q!=nil && q.zero!=nil && q.birth!=nil && p==q.zero.core.p &&
		q.birth.ptr==addr && q.birth.ret==ret
}

func (q *nativeCoreDeniedCompileRelay) ownsRelay(p *Package, call *ast.CallExpr,
	caller,callee *types.Func, ret *ast.ReturnStmt) bool {
	if q==nil || q.zero==nil || p!=q.zero.core.p {
		return false
	}
	row:=q.relays[call]
	return row.call==call && row.caller==caller && row.callee==callee && row.ret==ret
}
