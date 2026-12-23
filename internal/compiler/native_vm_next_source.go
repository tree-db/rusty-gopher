package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeVMNextBranch uint8

const (
	vmNextRestart nativeVMNextBranch = iota+1
	vmNextBreak
	vmNextContinue
)

type nativeVMNextEffectSite struct {
	call *ast.CallExpr
	fn *types.Func // nil only for a checked builtin or indirect call
	dynamic bool
}

type nativeVMNextSource struct {
	mixed *nativeVMTryErrorSource
	cells *nativeVMCellEmitBundle
	p *Package
	method *types.Func
	decl *ast.FuncDecl
	recv,pc,backtrack,err *types.Var
	pcField,backtrackField,codesField,forksField *types.Var
	prefix []ast.Stmt
	cleanup *ast.DeferStmt
	label *types.Label
	loop *ast.ForStmt
	tail []ast.Stmt
	branches map[*ast.BranchStmt]nativeVMNextBranch
	contextReturn,tailReturn,lastReturn *ast.ReturnStmt
	contextDone,contextErr *ast.CallExpr
	contextErrMethod *types.Func
	effects []nativeVMNextEffectSite
	returns []*ast.ReturnStmt
}

func nativeVMNextField(p *Package,x ast.Expr,recv *types.Var,t types.Type) *types.Var {
	f:=nativeVMEntryDirectField(p,x,recv)
	if f==nil || t!=nil && !types.Identical(f.Type(),t) {
		return nil
	}
	return f
}

func nativeVMNextContextCall(p *Package,x ast.Expr,recv *types.Var,field *types.Var,
	iface *types.Named,spelling string) (*ast.CallExpr,*types.Func) {
	call,_:=ast.Unparen(x).(*ast.CallExpr)
	if call==nil || call.Ellipsis.IsValid() || len(call.Args)!=0 {
		return nil,nil
	}
	sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if sel==nil || nativeVMNextField(p,sel.X,recv,iface)!=field {
		return nil,nil
	}
	method:=types.NewMethodSet(iface).Lookup(iface.Obj().Pkg(),spelling)
	use:=p.Info.Selections[sel]
	if method==nil || len(method.Index())!=1 || use==nil || use.Kind()!=types.MethodVal ||
		len(use.Index())!=1 || use.Obj()!=method.Obj() || !types.Identical(use.Recv(),iface) {
		return nil,nil
	}
	fn,_:=method.Obj().(*types.Func)
	return call,fn
}

// Original Next registers precisely one closure over its live pc and
// same receiver. The labeled Go for has two distinct exits: goto
// re-evaluates its condition without the post; break reaches the
// subsequent fork retry. The unlabeled continue must execute the
// actual original post before the next condition.
func prepareNativeVMNextSource(mixed *nativeVMTryErrorSource,
	cells *nativeVMCellEmitBundle) *nativeVMNextSource {
	if mixed==nil || mixed.p==nil || mixed.p.Info==nil || mixed.execute==nil || mixed.breakRole==nil ||
		cells==nil || cells.stack==nil || cells.br==nil || cells.br.source!=mixed.breakRole ||
		cells.ret==nil || cells.ret.source==nil || cells.ret.source.end==nil ||
		cells.stack.forks==nil || cells.stack.forks.values==nil || cells.stack.forks.values.storage==nil {
		return nil
	}
	p,info:=mixed.p,mixed.p.Info
	d:=mixed.execute
	method,_:=info.Defs[d.Name].(*types.Func)
	if method==nil || d.Body==nil || len(d.Body.List)!=8 || !ordinaryOwnedPullResult(method.Type().(*types.Signature)) {
		return nil
	}
	sig:=method.Type().(*types.Signature)
	storage:=cells.stack.forks.values.storage
	recv:=sig.Recv()
	if recv==nil || storage.wire==nil || storage.wire.env!=recv {
		return nil
	}
	errDecl,_:=d.Body.List[0].(*ast.DeclStmt)
	if errDecl==nil {
		return nil
	}
	gd,_:=errDecl.Decl.(*ast.GenDecl)
	if gd==nil || gd.Tok!=token.VAR || len(gd.Specs)!=1 {
		return nil
	}
	spec,_:=gd.Specs[0].(*ast.ValueSpec)
	if spec==nil || len(spec.Names)!=1 || len(spec.Values)!=0 || spec.Type==nil ||
		info.Defs[spec.Names[0]]!=mixed.breakRole.err || !goError(info.TypeOf(spec.Type)) {
		return nil
	}
	first:=nativeVMF64Assignment(d.Body.List[1],token.DEFINE,3,3)
	second:=nativeVMF64Assignment(d.Body.List[2],token.DEFINE,2,2)
	if first==nil || second==nil {
		return nil
	}
	pc:=ordinaryKeysDefined(info,first.Lhs[0])
	back:=ordinaryKeysDefined(info,second.Lhs[0])
	hasCtx:=ordinaryKeysDefined(info,second.Lhs[1])
	if pc==nil || !types.Identical(pc.Type(),types.Typ[types.Int]) ||
		back==nil || !types.Identical(back.Type(),types.Typ[types.Bool]) ||
		hasCtx==nil || !types.Identical(hasCtx.Type(),types.Typ[types.Bool]) {
		return nil
	}
	pcField:=nativeVMNextField(p,first.Rhs[0],recv,types.Typ[types.Int])
	backField:=nativeVMNextField(p,second.Rhs[0],recv,types.Typ[types.Bool])
	if pcField==nil || backField==nil {
		return nil
	}
	// pc/callpc/index begin with the same actual code header len - 1.
	minus,_:=ast.Unparen(first.Rhs[1]).(*ast.BinaryExpr)
	if minus==nil || minus.Op!=token.SUB || !nativeVMEntryInt(p,minus.Y,1) {
		return nil
	}
	length:=nativeCLIArgBuiltin(p,minus.X,"len",1)
	if length==nil {
		return nil
	}
	codes:=nativeVMNextField(p,length.Args[0],recv,nil)
	if codes==nil {
		return nil
	}
	// Exact saved receiver and context identity before the defer.
	neq,_:=ast.Unparen(second.Rhs[1]).(*ast.BinaryExpr)
	if neq==nil || neq.Op!=token.NEQ {
		return nil
	}
	ctxField:=nativeVMNextField(p,neq.X,recv,nil)
	if ctxField==nil {
		return nil
	}
	ctx,_:=types.Unalias(ctxField.Type()).(*types.Named)
	if ctx==nil || ctx.Obj().Pkg()==nil || ctx.Obj().Pkg().Path()!="context" ||
		ctx.Obj().Pkg().Scope().Lookup("Context")!=ctx.Obj() {
		return nil
	}
	background,_:=ast.Unparen(neq.Y).(*ast.CallExpr)
	if background==nil || background.Ellipsis.IsValid() || len(background.Args)!=0 {
		return nil
	}
	bs,_:=ast.Unparen(background.Fun).(*ast.SelectorExpr)
	if bs==nil || info.Selections[bs]!=nil ||
		info.Uses[bs.Sel]!=ctx.Obj().Pkg().Scope().Lookup("Background") {
		return nil
	}
	deferAt,_:=d.Body.List[3].(*ast.DeferStmt)
	if deferAt==nil || deferAt.Call==nil || deferAt.Call.Ellipsis.IsValid() || len(deferAt.Call.Args)!=0 {
		return nil
	}
	lit,_:=ast.Unparen(deferAt.Call.Fun).(*ast.FuncLit)
	if lit==nil || lit.Body==nil || len(lit.Body.List)!=1 {
		return nil
	}
	ls,_:=info.TypeOf(lit).(*types.Signature)
	if ls==nil || ls.Variadic() || ls.Params().Len()!=0 || ls.Results().Len()!=0 {
		return nil
	}
	cleanup:=nativeVMF64Assignment(lit.Body.List[0],token.ASSIGN,2,2)
	if cleanup==nil || nativeVMNextField(p,cleanup.Lhs[0],recv,types.Typ[types.Int])!=pcField ||
		nativeVMNextField(p,cleanup.Lhs[1],recv,types.Typ[types.Bool])!=backField ||
		ordinaryIteratorVariable(info,cleanup.Rhs[0])!=pc || !nativeRetainedInputBool(p,cleanup.Rhs[1],true) {
		return nil
	}
	labelled,_:=d.Body.List[4].(*ast.LabeledStmt)
	if labelled==nil {
		return nil
	}
	label,_:=info.Defs[labelled.Label].(*types.Label)
	loop,_:=labelled.Stmt.(*ast.ForStmt)
	if label==nil || loop==nil || loop.Init!=nil || loop.Body==nil || len(loop.Body.List)!=4 ||
		loop.Cond==nil || loop.Post==nil {
		return nil
	}
	cond,_:=ast.Unparen(loop.Cond).(*ast.BinaryExpr)
	post,_:=loop.Post.(*ast.IncDecStmt)
	if cond==nil || cond.Op!=token.LSS || ordinaryIteratorVariable(info,cond.X)!=pc ||
		post==nil || post.Tok!=token.INC || ordinaryIteratorVariable(info,post.X)!=pc {
		return nil
	}
	bound:=nativeCLIArgBuiltin(p,cond.Y,"len",1)
	if bound==nil || nativeVMNextField(p,bound.Args[0],recv,nil)!=codes {
		return nil
	}

	// Original context cancellation path is retained. It returns the
	// real Context.Err interface, including the genuine typed nil bit.
	cg,_:=loop.Body.List[2].(*ast.IfStmt)
	if cg==nil || cg.Init!=nil || cg.Else!=nil || cg.Body==nil || len(cg.Body.List)!=1 ||
		ordinaryIteratorVariable(info,cg.Cond)!=hasCtx {
		return nil
	}
	selectAt,_:=cg.Body.List[0].(*ast.SelectStmt)
	if selectAt==nil || selectAt.Body==nil || len(selectAt.Body.List)!=2 {
		return nil
	}
	closed,_:=selectAt.Body.List[0].(*ast.CommClause)
	other,_:=selectAt.Body.List[1].(*ast.CommClause)
	if closed==nil || closed.Comm==nil || len(closed.Body)!=2 ||
		other==nil || other.Comm!=nil || len(other.Body)!=0 {
		return nil
	}
	comm,_:=closed.Comm.(*ast.ExprStmt)
	if comm==nil {
		return nil
	}
	receive,_:=ast.Unparen(comm.X).(*ast.UnaryExpr)
	if receive==nil || receive.Op!=token.ARROW {
		return nil
	}
	done,_:=nativeVMNextContextCall(p,receive.X,recv,ctxField,ctx,"Done")
	cancel:=nativeVMF64Assignment(closed.Body[0],token.ASSIGN,2,2)
	ctxRet,_:=closed.Body[1].(*ast.ReturnStmt)
	if done==nil || cancel==nil || ordinaryIteratorVariable(info,cancel.Lhs[0])!=pc ||
		!info.Types[ast.Unparen(cancel.Rhs[1])].IsNil() || ctxRet==nil || len(ctxRet.Results)!=2 ||
		!nativeRetainedInputBool(p,ctxRet.Results[1],true) {
		return nil
	}
	stopLength:=nativeCLIArgBuiltin(p,cancel.Rhs[0],"len",1)
	forks:=nativeVMNextField(p,cancel.Lhs[1],recv,nil)
	ctxErr,ctxMethod:=nativeVMNextContextCall(p,ctxRet.Results[0],recv,ctxField,ctx,"Err")
	if stopLength==nil || nativeVMNextField(p,stopLength.Args[0],recv,nil)!=codes ||
		forks==nil || ctxErr==nil || ctxMethod==nil || !goError(info.TypeOf(ctxErr)) {
		return nil
	}

	// Actual tail: fork resume resets the same pc/backtrack locals and
	// goto restarts without post; only after no fork does the raw error
	// or exhausted packet leave Next.
	resume,_:=d.Body.List[5].(*ast.IfStmt)
	fail,_:=d.Body.List[6].(*ast.IfStmt)
	last,_:=d.Body.List[7].(*ast.ReturnStmt)
	if resume==nil || resume.Init!=nil || resume.Else!=nil || resume.Body==nil || len(resume.Body.List)!=2 ||
		fail==nil || fail.Init!=nil || fail.Else!=nil || fail.Body==nil || len(fail.Body.List)!=1 ||
		last==nil || len(last.Results)!=2 || !info.Types[ast.Unparen(last.Results[0])].IsNil() ||
		!nativeRetainedInputBool(p,last.Results[1],false) {
		return nil
	}
	more,_:=ast.Unparen(resume.Cond).(*ast.BinaryExpr)
	update:=nativeVMF64Assignment(resume.Body.List[0],token.ASSIGN,2,2)
	jump,_:=resume.Body.List[1].(*ast.BranchStmt)
	bad,_:=ast.Unparen(fail.Cond).(*ast.BinaryExpr)
	badRet,_:=fail.Body.List[0].(*ast.ReturnStmt)
	if more==nil || more.Op!=token.GTR || !nativeVMEntryInt(p,more.Y,0) ||
		update==nil || ordinaryIteratorVariable(info,update.Lhs[0])!=pc ||
		ordinaryIteratorVariable(info,update.Lhs[1])!=back || !nativeRetainedInputBool(p,update.Rhs[1],true) ||
		jump==nil || jump.Tok!=token.GOTO || jump.Label==nil || info.Uses[jump.Label]!=label ||
		bad==nil || bad.Op!=token.NEQ || ordinaryIteratorVariable(info,bad.X)!=mixed.breakRole.err ||
		!info.Types[ast.Unparen(bad.Y)].IsNil() ||
		badRet==nil || len(badRet.Results)!=2 || ordinaryIteratorVariable(info,badRet.Results[0])!=mixed.breakRole.err ||
		!nativeRetainedInputBool(p,badRet.Results[1],true) {
		return nil
	}
	n:=nativeCLIArgBuiltin(p,more.X,"len",1)
	pop,selectPop,popMethod:=ordinaryNormalizeBoundCall(p,update.Rhs[0])
	recvPtr,_:=types.Unalias(recv.Type()).(*types.Pointer)
	if n==nil || nativeVMNextField(p,n.Args[0],recv,nil)!=forks || pop==nil || selectPop==nil ||
		pop.Ellipsis.IsValid() || len(pop.Args)!=0 || ordinaryIteratorVariable(info,selectPop.X)!=recv ||
		popMethod==nil || recvPtr==nil {
		return nil
	}
	nominal,_:=types.Unalias(recvPtr.Elem()).(*types.Named)
	if nominal==nil || popMethod!=nativeCoreZeroIterMethod(p,nominal,"popfork") {
		return nil
	}

	q:=&nativeVMNextSource{mixed:mixed,cells:cells,p:p,method:method,decl:d,
		recv:recv,pc:pc,backtrack:back,err:mixed.breakRole.err,pcField:pcField,backtrackField:backField,
		codesField:codes,forksField:forks,prefix:append([]ast.Stmt(nil),d.Body.List[:3]...),
		cleanup:deferAt,label:label,loop:loop,tail:append([]ast.Stmt(nil),d.Body.List[5:]...),
		branches:map[*ast.BranchStmt]nativeVMNextBranch{},contextReturn:ctxRet,tailReturn:badRet,lastReturn:last,
		contextDone:done,contextErr:ctxErr,contextErrMethod:ctxMethod}
	parents:=nativeCoreErrorTransferParents(d)
	var defers int
	for node:=range ast.Preorder(d.Body) {
		switch x:=node.(type) {
		case *ast.DeferStmt:
			if x!=deferAt {
				return nil
			}
			defers++
		case *ast.LabeledStmt:
			if x!=labelled {
				return nil
			}
		case *ast.BranchStmt:
			if x.Label!=nil {
				if info.Uses[x.Label]!=label {
					return nil
				}
				switch x.Tok {
				case token.GOTO:
					q.branches[x]=vmNextRestart
				case token.BREAK:
					q.branches[x]=vmNextBreak
				default:
					return nil
				}
			} else if x.Tok==token.CONTINUE {
				for at:=parents[x];at!=nil;at=parents[at] {
					switch at.(type) {
					case *ast.ForStmt,*ast.RangeStmt:
						if at==loop {
							q.branches[x]=vmNextContinue
						}
						at=nil
					}
					if at==nil {
						break
					}
				}
			} else if x.Tok==token.GOTO {
				return nil
			}
		case *ast.ReturnStmt:
			if ordinaryIteratorEnclosingDecl(parents,x)!=d {
				continue // the actual sort comparator returns one bool
			}
			if len(x.Results)!=2 {
				return nil
			}
			q.returns=append(q.returns,x)
		case *ast.CallExpr:
			if info.Types[x.Fun].IsType() || x==deferAt.Call {
				continue
			}
			fn,dynamic:=nativeCoreErrorCallTarget(p,x)
			q.effects=append(q.effects,nativeVMNextEffectSite{x,fn,dynamic})
		case *ast.UnaryExpr:
			if x.Op==token.AND && (ordinaryIteratorVariable(info,x.X)==pc || ordinaryIteratorVariable(info,x.X)==recv) {
				return nil // live locals must not gain a hidden alias
			}
		case *ast.Ident:
			obj:=info.Uses[x]
			if obj!=pc && obj!=recv {
				continue
			}
			for at:=parents[x];at!=nil;at=parents[at] {
				if inner,ok:=at.(*ast.FuncLit);ok {
					if inner!=lit {
						return nil // no hidden captured pc/receiver outside the one defer
					}
					break
				}
			}
		case *ast.AssignStmt:
			for _,left:=range x.Lhs {
				if ordinaryIteratorVariable(info,left)==recv {
					return nil // same captured receiver throughout
				}
			}
		}
	}
	if defers!=1 || q.branches[jump]!=vmNextRestart || len(q.effects)==0 {
		return nil
	}
	expected:=map[*ast.ReturnStmt]bool{ctxRet:true,badRet:true,last:true,cells.ret.source.end:true}
	for _,ret:=range q.returns {
		if !expected[ret] {
			return nil
		}
		delete(expected,ret)
	}
	if len(expected)!=0 {
		return nil
	}
	return q
}
