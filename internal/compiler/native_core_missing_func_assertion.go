package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Actual compileFunc("debug") failure rewrites one specific nominal
// funcNotFoundError before returning it. A source roster that only
// allows pointer literals and Error receivers misses this original
// concrete assertion. Keep the blank pointer result, same raw error
// slot, typed recursive call, and live original *Func in the replacement.
type nativeCoreMissingFuncAssertion struct {
	p *Package
	owner *ordinaryLocalErrorRecord
	method *types.Func
	decl *ast.FuncDecl
	typeUse *ast.Ident
	assert *ast.TypeAssertExpr
	call *ast.CallExpr
	branch *ast.IfStmt
	err *types.Var
	replacement *ast.UnaryExpr
	store *ast.AssignStmt
	failure *ast.ReturnStmt
}

func prepareNativeCoreMissingFuncAssertion(p *Package, owner *ordinaryLocalErrorRecord) *nativeCoreMissingFuncAssertion {
	if p==nil || p.Type==nil || p.Info==nil || owner==nil || owner.named==nil ||
		owner.named!=nativeCoreErrorScopeNamed(p,"funcNotFoundError") || owner.layout==nil ||
		owner.layout.NumFields()!=1 || owner.zero {
		return nil
	}
	compiler:=nativeCoreErrorScopeNamed(p,"compiler")
	fnType:=nativeCoreErrorScopeNamed(p,"Func")
	if compiler==nil || fnType==nil || !types.Identical(owner.layout.Field(0).Type(),types.NewPointer(fnType)) {
		return nil
	}
	recvType:=types.NewPointer(compiler)
	sel:=types.NewMethodSet(recvType).Lookup(p.Type,"compileFunc")
	if sel==nil || len(sel.Index())!=1 {
		return nil
	}
	method,_:=sel.Obj().(*types.Func)
	eType:=types.NewPointer(fnType)
	if method==nil || method.Pkg()!=p.Type ||
		!nativeVMTrySignature(method,[]types.Type{eType},[]types.Type{types.Universe.Lookup("error").Type()}) {
		return nil
	}
	sig:=method.Type().(*types.Signature)
	d:=nativeCallAddressDecl(p,method)
	if d==nil || d.Body==nil || sig.Recv()==nil || !types.Identical(sig.Recv().Type(),recvType) {
		return nil
	}
	recv,arg:=sig.Recv(),sig.Params().At(0)
	info:=p.Info
	parents:=nativeCoreErrorTransferParents(d.Body)
	var out *nativeCoreMissingFuncAssertion
	for n:=range ast.Preorder(d.Body) {
		a,_:=n.(*ast.TypeAssertExpr)
		if a==nil || a.Type==nil || !types.Identical(info.TypeOf(a.Type),types.NewPointer(owner.named)) {
			continue
		}
		if out!=nil || !goError(info.TypeOf(a.X)) {
			return nil
		}
		use:=nativeVMBreakPointerSyntax(p,a.Type,owner.named)
		err:=ordinaryIteratorVariable(info,a.X)
		tuple,_:=info.TypeOf(a).(*types.Tuple)
		if use==nil || err==nil || !goError(err.Type()) || tuple==nil || tuple.Len()!=2 ||
			!types.Identical(tuple.At(0).Type(),types.NewPointer(owner.named)) ||
			!types.Identical(tuple.At(1).Type(),types.Typ[types.Bool]) {
			return nil
		}
		bind,_:=nativeCoreErrorTransferParent(parents,a).(*ast.AssignStmt)
		if bind==nil || bind.Tok!=token.DEFINE || len(bind.Lhs)!=2 || len(bind.Rhs)!=1 ||
			ast.Unparen(bind.Rhs[0])!=a {
			return nil
		}
		blank,_:=ast.Unparen(bind.Lhs[0]).(*ast.Ident)
		okvar:=ordinaryKeysDefined(info,bind.Lhs[1])
		guard,_:=nativeCoreErrorTransferParent(parents,bind).(*ast.IfStmt)
		if blank==nil || blank.Name!="_" || okvar==nil ||
			!types.Identical(okvar.Type(),types.Typ[types.Bool]) || guard==nil ||
			guard.Init!=bind || guard.Else!=nil || guard.Body==nil || len(guard.Body.List)!=1 ||
			ordinaryIteratorVariable(info,guard.Cond)!=okvar {
			return nil
		}
		store,_:=guard.Body.List[0].(*ast.AssignStmt)
		if store==nil || store.Tok!=token.ASSIGN || len(store.Lhs)!=1 || len(store.Rhs)!=1 ||
			ordinaryIteratorVariable(info,store.Lhs[0])!=err {
			return nil
		}
		birth,_:=ast.Unparen(store.Rhs[0]).(*ast.UnaryExpr)
		if birth==nil || birth.Op!=token.AND || !types.Identical(info.TypeOf(birth),types.NewPointer(owner.named)) {
			return nil
		}
		lit,_:=ast.Unparen(birth.X).(*ast.CompositeLit)
		if lit==nil || !types.Identical(info.TypeOf(lit),owner.named) || len(lit.Elts)!=1 ||
			ordinaryIteratorVariable(info,lit.Elts[0])!=arg {
			return nil
		}
		body,_:=nativeCoreErrorTransferParent(parents,guard).(*ast.BlockStmt)
		outer,_:=nativeCoreErrorTransferParent(parents,body).(*ast.IfStmt)
		if body==nil || len(body.List)!=2 || body.List[0]!=guard || outer==nil ||
			outer.Else!=nil || outer.Body!=body {
			return nil
		}
		failure,_:=body.List[1].(*ast.ReturnStmt)
		source,_:=outer.Init.(*ast.AssignStmt)
		cond,_:=ast.Unparen(outer.Cond).(*ast.BinaryExpr)
		if failure==nil || len(failure.Results)!=1 || ordinaryIteratorVariable(info,failure.Results[0])!=err ||
			source==nil || source.Tok!=token.DEFINE || len(source.Lhs)!=1 || len(source.Rhs)!=1 ||
			ordinaryKeysDefined(info,source.Lhs[0])!=err || cond==nil || cond.Op!=token.NEQ ||
			ordinaryIteratorVariable(info,cond.X)!=err || !info.Types[ast.Unparen(cond.Y)].IsNil() {
			return nil
		}
		call,_:=ast.Unparen(source.Rhs[0]).(*ast.CallExpr)
		if call==nil || call.Ellipsis.IsValid() || len(call.Args)!=1 || !goError(info.TypeOf(call)) {
			return nil
		}
		target,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if target==nil || ordinaryIteratorVariable(info,target.X)!=recv {
			return nil
		}
		ms:=info.Selections[target]
		if ms==nil || ms.Kind()!=types.MethodVal || len(ms.Index())!=1 || ms.Obj()!=method ||
			!types.Identical(ms.Recv(),recvType) {
			return nil
		}
		newFunc,_:=ast.Unparen(call.Args[0]).(*ast.UnaryExpr)
		if newFunc==nil || newFunc.Op!=token.AND || !types.Identical(info.TypeOf(newFunc),eType) {
			return nil
		}
		fLit,_:=ast.Unparen(newFunc.X).(*ast.CompositeLit)
		layout,_:=fnType.Underlying().(*types.Struct)
		if fLit==nil || !types.Identical(info.TypeOf(fLit),fnType) || len(fLit.Elts)!=1 ||
			layout==nil || layout.NumFields()!=2 {
			return nil
		}
		name,_:=fLit.Elts[0].(*ast.KeyValueExpr)
		if name==nil {
			return nil
		}
		key,_:=name.Key.(*ast.Ident)
		label,yes:=nativeVMTryConstString(p,name.Value)
		if key==nil || info.Uses[key]!=layout.Field(0) || layout.Field(0).Name()!="Name" ||
			!yes || label!="debug" {
			return nil
		}
		out=&nativeCoreMissingFuncAssertion{p,owner,method,d,use,a,call,guard,err,birth,store,failure}
	}
	return out
}

func (q *ordinaryLocalErrorRecords) ownsMissingFuncAssertion(p *Package, at *ast.TypeAssertExpr,
	named *types.Named) bool {
	if q==nil || q.missingFuncAssert==nil || p!=q.pkg || q.missingFuncAssert.p!=p ||
		at==nil || q.missingFuncAssert.assert!=at || q.missingFuncAssert.owner.named!=named {
		return false
	}
	site:=q.sites[q.missingFuncAssert.replacement]
	return site!=nil && site.owner==q.missingFuncAssert.owner && goError(site.target)
}
