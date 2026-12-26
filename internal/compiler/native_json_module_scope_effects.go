package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// Exact bridge to the previously prepared compiler scope allocator. The
// real pushVariable performs only a variable-name/depth lookup on its
// current scope and delegates to the actual checked createVariable
// implementation. No code payload, ordinary Data, or arbitrary callback
// can be read or changed. This is a source effect proof, not a new slot
// allocation renderer or permission to run unbounded compilation.
type nativeJSONModuleScopeStoreEffects struct {
	handoff *nativeJSONModuleValueHandoff
	allocator *nativeVMAppendScopeAllocator
	method,creator *types.Func
}

func nativeModuleScopeStoreRef(a *nativeVMAppendScopeAllocator,x ast.Expr,recv *types.Var, field *types.Var) bool {
	_,got:=a.ownerField(x,recv)
	return field!=nil&&got==field
}

func nativeModuleScopeStringExpr(p *Package,x ast.Expr,alias *types.Var) bool {
	if x==nil || p==nil || p.Info==nil || alias==nil { return false }
	if nativeInputUse(p,x)==alias { return true }
	if value:=p.Info.Types[x].Value;value!=nil { return types.Identical(p.Info.TypeOf(x),types.Typ[types.String]) ||
		types.Identical(p.Info.TypeOf(x),types.Typ[types.UntypedString]) }
	switch s:=ast.Unparen(x).(type) {
	case *ast.BinaryExpr:
		return s.Op==token.ADD && nativeModuleScopeStringExpr(p,s.X,alias)&&nativeModuleScopeStringExpr(p,s.Y,alias)
	case *ast.SliceExpr:
		return !s.Slice3&&s.Max==nil&&s.High==nil&&nativeInputUse(p,s.X)==alias&&
			s.Low!=nil&&nativeJSONModuleStringIndex(p,s.Low)
	}
	return false
}

func nativeJSONModuleStringIndex(p *Package,x ast.Expr) bool {
	v:=p.Info.Types[x].Value
	return v!=nil&&v.Kind()==constant.Int&&constant.Compare(v,token.EQL,constant.MakeInt64(1))
}

func prepareNativeJSONModuleScopeStoreEffects(q *nativeJSONModuleValueHandoff,
	a *nativeVMAppendScopeAllocator,
) *nativeJSONModuleScopeStoreEffects {
	if q==nil || q.code==nil || q.code.words==nil || q.ports==nil || a==nil || a.producers==nil ||
		a.producers.words!=q.code.words || a.p!=q.ports.source.pkg || a.createWord==nil ||
		a.scope==nil || a.compiler==nil || a.scopeID==nil || a.wordCount==nil || q.fn==nil { return nil }
	p,info:=a.p,a.p.Info
	parent:=logicalDecl(p,q.fn)
	_,caller:=nativeInputOwner(p,parent)
	if caller==nil || !types.Identical(caller.Type(),a.compiler) { return nil }
	f:=moduleJSONDirectMethod(p,q.stores[0],caller)
	if f==nil || moduleJSONDirectMethod(p,q.stores[1],caller)!=f ||
		len(q.stores[0].Args)!=1 || len(q.stores[1].Args)!=1 { return nil }
	alias:=nativeInputUse(p,q.stores[0].Args[0])
	if alias==nil || alias.Pkg()!=p.Type || alias.Parent()==p.Type.Scope() ||
		!types.Identical(alias.Type(),types.Typ[types.String]) ||
		!nativeModuleScopeStringExpr(p,q.stores[1].Args[0],alias) { return nil }
	sig,d:=a.method(f)
	if sig==nil||d==nil||sig.Params().Len()!=1||sig.Results().Len()!=1||
		!types.Identical(sig.Params().At(0).Type(),types.Typ[types.String])||
		ordinaryWordArraySize(sig.Results().At(0).Type())!=2||len(d.Body.List)!=3 { return nil }
	b:=d.Body.List
	scopeBind:=nativeVMF64Assignment(b[0],token.DEFINE,1,1)
	if scopeBind==nil || !a.currentScope(scopeBind.Rhs[0],sig.Recv()) { return nil }
	scope:=ordinaryKeysDefined(info,scopeBind.Lhs[0])
	if scope==nil||!types.Identical(scope.Type(),types.NewPointer(a.scope)) { return nil }

	// The creator was proved by the actual allocator, not inferred from
	// this call's spelling. Compare its real scope vector and varinfo list.
	creator:=ordinaryVMCallDirectMethod(info,a.createWord)
	cs,cd:=a.method(creator)
	if creator==nil||cs==nil||cd==nil||len(cd.Body.List)!=5 { return nil }
	cb:=nativeVMF64Assignment(cd.Body.List[0],token.DEFINE,1,1)
	if cb==nil||!a.currentScope(cb.Rhs[0],cs.Recv()) { return nil }
	ci,_:=ast.Unparen(cb.Rhs[0]).(*ast.IndexExpr)
	pi,_:=ast.Unparen(scopeBind.Rhs[0]).(*ast.IndexExpr)
	if ci==nil||pi==nil { return nil }
	_,cScopes:=a.ownerField(ci.X,cs.Recv())
	_,pScopes:=a.ownerField(pi.X,sig.Recv())
	if cScopes==nil||pScopes!=cScopes { return nil }
	creatorScope:=ordinaryKeysDefined(info,cb.Lhs[0])
	entry:=nativeVMF64Assignment(cd.Body.List[3],token.ASSIGN,1,1)
	if creatorScope==nil||entry==nil { return nil }
	_,variables:=a.ownerField(entry.Lhs[0],creatorScope)
	add:=logicalCall(entry.Rhs[0])
	if variables==nil||add==nil||len(add.Args)!=2 { return nil }
	entryAddr,_:=ast.Unparen(add.Args[1]).(*ast.UnaryExpr)
	if entryAddr==nil||entryAddr.Op!=token.AND { return nil }
	record,_:=ast.Unparen(entryAddr.X).(*ast.CompositeLit)
	if record==nil||len(record.Elts)!=3 { return nil }
	_,depth:=a.ownerField(record.Elts[2],creatorScope)
	itemType,_:=types.Unalias(info.TypeOf(record)).(*types.Named)
	if itemType==nil||itemType.Obj().Pkg()!=p.Type { return nil }
	fields,_:=itemType.Underlying().(*types.Struct)
	if fields==nil||fields.NumFields()!=3||
		!types.Identical(fields.Field(0).Type(),types.Typ[types.String])||
		ordinaryWordArraySize(fields.Field(1).Type())!=2||
		!types.Identical(fields.Field(2).Type(),types.Typ[types.Int])||
		depth==nil||!types.Identical(depth.Type(),types.Typ[types.Int])||
		!types.Identical(variables.Type(),types.NewSlice(types.NewPointer(itemType))) { return nil }

	loop,_:=b[1].(*ast.RangeStmt)
	if loop==nil||loop.Tok!=token.DEFINE||loop.Body==nil||len(loop.Body.List)!=1||
		!nativeModuleScopeStoreRef(a,loop.X,scope,variables) { return nil }
	blank:=nativeInputIdent(loop.Key)
	item:=ordinaryKeysDefined(info,loop.Value)
	branch,_:=loop.Body.List[0].(*ast.IfStmt)
	if blank==nil||blank.Name!="_"||item==nil||!types.Identical(item.Type(),types.NewPointer(itemType))||
		branch==nil||branch.Init!=nil||branch.Else!=nil||branch.Body==nil||len(branch.Body.List)!=1 { return nil }
	and:=terminalBinary(branch.Cond,token.LAND)
	if and==nil { return nil }
	byName,byDepth:=terminalBinary(and.X,token.EQL),terminalBinary(and.Y,token.EQL)
	if byName==nil||byDepth==nil||!nativeModuleScopeStoreRef(a,byName.X,item,fields.Field(0))||
		nativeInputUse(p,byName.Y)!=sig.Params().At(0)||
		!nativeModuleScopeStoreRef(a,byDepth.X,item,fields.Field(2))||
		!nativeModuleScopeStoreRef(a,byDepth.Y,scope,depth) { return nil }
	ret,_:=branch.Body.List[0].(*ast.ReturnStmt)
	if ret==nil||len(ret.Results)!=1||!nativeModuleScopeStoreRef(a,ret.Results[0],item,fields.Field(1)) { return nil }
	last,_:=b[2].(*ast.ReturnStmt)
	if last==nil||len(last.Results)!=1 { return nil }
	call:=logicalCall(last.Results[0])
	if call==nil||len(call.Args)!=1||moduleJSONDirectMethod(p,call,sig.Recv())!=creator ||
		nativeInputUse(p,call.Args[0])!=sig.Params().At(0) { return nil }
	return &nativeJSONModuleScopeStoreEffects{handoff:q,allocator:a,method:f,creator:creator}
}

func (r *nativeJSONModuleScopeStoreEffects) owns(p *Package,fn *types.Func,normal *ast.CallExpr,store *ast.CallExpr) bool {
	return r!=nil&&r.handoff!=nil&&r.allocator!=nil&&r.allocator.p==p&&
		fn==r.handoff.fn&&normal==r.handoff.normalize&&
		(store==r.handoff.stores[0]||store==r.handoff.stores[1])&&
		ordinaryVMCallDirectMethod(p.Info,store)==r.method
}
