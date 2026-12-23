package compiler

import (
	"crypto/sha256"
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// The original indentation loop writes a live suffix of its very own
// buffer. Certify its actual positive-width/doubling window and existing
// overlap-safe native storage, without generating different indentation
// or approving arbitrary aliased buffer writes.
type nativeCLIIndentWindow struct {
	drain *preparedNativeCLIBufferDrain
	pkg *Package
	method,outer *types.Func
	calls [2]*ast.CallExpr
	prefix,initial,suffix *ast.CallExpr
	bytes,length *ast.CallExpr
}

func cliIndentBufferCall(d *preparedNativeCLIBufferDrain,recv *types.Var,call *ast.CallExpr,label string,args int) bool {
	if d==nil || d.p==nil || d.buffer==nil || call==nil || call.Ellipsis.IsValid() || len(call.Args)!=args { return false }
	s,m:=privateStockBufferMethod(d.p.Info,call,privateStockBufferPointer(d.buffer.Type()))
	return s!=nil && m!=nil && m.Name()==label && cliDrainField(d.p,s.X,d.owner,recv,d.buffer)!=nil
}

func cliIndentBinary(info *types.Info,x ast.Expr,op token.Token,v *types.Var) ast.Expr {
	b,_:=ast.Unparen(x).(*ast.BinaryExpr)
	if b==nil || b.Op!=op || logicalID(info,b.X,false)!=v { return nil }
	return b.Y
}

func cliIndentInt(info *types.Info,x ast.Expr,n int64) bool {
	if x==nil { return false }
	v,ok:=cliDrainConstInt(info,x)
	return ok && v==n
}

func matchCLIIndentInternal(d *preparedNativeCLIBufferDrain,decl *ast.FuncDecl) *nativeCLIIndentWindow {
	if d==nil || decl==nil || decl.Recv==nil || decl.Body==nil || len(decl.Body.List)!=1 { return nil }
	p,info:=d.p,d.p.Info
	fn,_:=info.Defs[decl.Name].(*types.Func)
	if fn==nil || fn.Pkg()!=p.Type || fn.Exported() { return nil }
	sig:=fn.Type().(*types.Signature)
	if sig.Recv()==nil || !encoderOwnedPtr(sig.Recv().Type(),d.owner) || sig.Variadic() ||
		sig.Params().Len()!=2 || sig.Results().Len()!=0 ||
		!types.Identical(sig.Params().At(0).Type(),types.Typ[types.Int]) ||
		!types.Identical(sig.Params().At(1).Type(),types.Typ[types.String]) { return nil }
	n,spaces,recv:=sig.Params().At(0),sig.Params().At(1),sig.Recv()
	guard,_:=decl.Body.List[0].(*ast.IfStmt)
	if guard==nil || guard.Body==nil || len(guard.Body.List)!=1 { return nil }
	other,_:=guard.Else.(*ast.BlockStmt)
	if other==nil || len(other.List)!=2 { return nil }
	l,ln:=cliDrainInit(info,guard.Init)
	if l==nil || !types.Identical(l.Type(),types.Typ[types.Int]) || ln==nil || ln.Ellipsis.IsValid() ||
		len(ln.Args)!=1 || logicalID(info,ln.Fun,false)!=types.Universe.Lookup("len") ||
		logicalID(info,ln.Args[0],false)!=spaces || logicalID(info,cliIndentBinary(info,guard.Cond,token.LEQ,n),false)!=l { return nil }
	prefix:=cliDrainExpression(guard.Body.List[0])
	if !cliIndentBufferCall(d,recv,prefix,"WriteString",1) || d.bufferPlan.writes[prefix]==nil { return nil }
	slice,_:=ast.Unparen(prefix.Args[0]).(*ast.SliceExpr)
	if slice==nil || slice.Low!=nil || slice.High==nil || slice.Max!=nil || slice.Slice3 ||
		logicalID(info,slice.X,false)!=spaces || logicalID(info,slice.High,false)!=n { return nil }
	initial:=cliDrainExpression(other.List[0])
	if !cliIndentBufferCall(d,recv,initial,"WriteString",1) || d.bufferPlan.writes[initial]==nil ||
		logicalID(info,initial.Args[0],false)!=spaces { return nil }
	loop,_:=other.List[1].(*ast.ForStmt)
	if loop==nil || loop.Body==nil || len(loop.Body.List)!=2 ||
		!cliIndentInt(info,cliIndentBinary(info,loop.Cond,token.GTR,n),0) { return nil }
	init,_:=loop.Init.(*ast.AssignStmt)
	step,_:=loop.Post.(*ast.AssignStmt)
	if init==nil || init.Tok!=token.SUB_ASSIGN || len(init.Lhs)!=1 || len(init.Rhs)!=1 ||
		logicalID(info,init.Lhs[0],false)!=n || logicalID(info,init.Rhs[0],false)!=l ||
		step==nil || step.Tok!=token.ASSIGN || len(step.Lhs)!=2 || len(step.Rhs)!=2 ||
		logicalID(info,step.Lhs[0],false)!=n || logicalID(info,step.Lhs[1],false)!=l ||
		logicalID(info,cliIndentBinary(info,step.Rhs[0],token.SUB,n),false)!=l ||
		!cliIndentInt(info,cliIndentBinary(info,step.Rhs[1],token.MUL,l),2) { return nil }
	last,_:=loop.Body.List[0].(*ast.IfStmt)
	if last==nil || last.Init!=nil || last.Else!=nil || last.Body==nil || len(last.Body.List)!=1 ||
		logicalID(info,cliIndentBinary(info,last.Cond,token.LSS,n),false)!=l { return nil }
	set,_:=last.Body.List[0].(*ast.AssignStmt)
	if set==nil || set.Tok!=token.ASSIGN || len(set.Lhs)!=1 || len(set.Rhs)!=1 ||
		logicalID(info,set.Lhs[0],false)!=l || logicalID(info,set.Rhs[0],false)!=n { return nil }
	suffix:=cliDrainExpression(loop.Body.List[1])
	if !cliIndentBufferCall(d,recv,suffix,"Write",1) { return nil }
	v,_:=ast.Unparen(suffix.Args[0]).(*ast.SliceExpr)
	if v==nil || v.Low==nil || v.High!=nil || v.Max!=nil || v.Slice3 { return nil }
	low,_:=ast.Unparen(v.Low).(*ast.BinaryExpr)
	if low==nil || low.Op!=token.SUB || logicalID(info,low.Y,false)!=l { return nil }
	bytes,length:=logicalCall(v.X),logicalCall(low.X)
	if !cliIndentBufferCall(d,recv,bytes,"Bytes",0) || !cliIndentBufferCall(d,recv,length,"Len",0) ||
		!d.bufferPlan.orderReads[bytes] || !d.bufferPlan.orderReads[length] { return nil }
	return &nativeCLIIndentWindow{drain:d,pkg:p,method:fn,prefix:prefix,initial:initial,suffix:suffix,bytes:bytes,length:length}
}

func (q *nativeCLIIndentWindow) matchOuter(decl *ast.FuncDecl) bool {
	if q==nil || decl==nil || decl.Recv==nil || decl.Body==nil || len(decl.Body.List)!=2 { return false }
	p,d,info:=q.pkg,q.drain,q.pkg.Info
	fn,_:=info.Defs[decl.Name].(*types.Func)
	if fn==nil || fn.Pkg()!=p.Type || fn.Exported() { return false }
	sig:=fn.Type().(*types.Signature)
	if sig.Recv()==nil || !encoderOwnedPtr(sig.Recv().Type(),d.owner) || sig.Variadic() ||
		sig.Params().Len()!=0 || sig.Results().Len()!=0 { return false }
	newline:=cliDrainExpression(decl.Body.List[0])
	if !cliIndentBufferCall(d,sig.Recv(),newline,"WriteByte",1) || d.bufferPlan.writes[newline]==nil ||
		!cliIndentInt(info,newline.Args[0],10) { return false }
	guard,_:=decl.Body.List[1].(*ast.IfStmt)
	if guard==nil || guard.Else!=nil || guard.Body==nil || len(guard.Body.List)!=1 { return false }
	init,_:=guard.Init.(*ast.AssignStmt)
	if init==nil || init.Tok!=token.DEFINE || len(init.Lhs)!=1 || len(init.Rhs)!=1 { return false }
	n,_:=logicalID(info,init.Lhs[0],true).(*types.Var)
	if n==nil || !types.Identical(n.Type(),types.Typ[types.Int]) ||
		cliEncoderMapIntField(p,sig.Recv(),init.Rhs[0])==nil ||
		!cliIndentInt(info,cliIndentBinary(info,guard.Cond,token.GTR,n),0) { return false }
	tabs,_:=guard.Body.List[0].(*ast.IfStmt)
	if tabs==nil || tabs.Init!=nil || tabs.Body==nil || len(tabs.Body.List)!=1 { return false }
	other,_:=tabs.Else.(*ast.BlockStmt)
	sel,_:=ast.Unparen(tabs.Cond).(*ast.SelectorExpr)
	if other==nil || len(other.List)!=1 || sel==nil || logicalID(info,sel.X,false)!=sig.Recv() { return false }
	field:=info.Selections[sel]
	if field==nil || field.Kind()!=types.FieldVal || len(field.Index())!=1 ||
		!types.Identical(info.TypeOf(sel),types.Typ[types.Bool]) { return false }
	var calls [2]*ast.CallExpr
	for i,stmt:=range []ast.Stmt{tabs.Body.List[0],other.List[0]} {
		call:=cliDrainExpression(stmt)
		if cliDrainSelection(p,call,sig.Recv(),q.method)==nil || len(call.Args)!=2 ||
			logicalID(info,call.Args[0],false)!=n { return false }
		v:=info.Types[call.Args[1]].Value
		if v==nil || v.Kind()!=constant.String { return false }
		s:=constant.StringVal(v)
		if len(s)==0 || len(s)>64 { return false }
		want:=byte(' ')
		if i==0 { want='\t' }
		for j:=range len(s) { if s[j]!=want { return false } }
		calls[i]=call
	}
	q.outer,q.calls=fn,calls
	return true
}

func prepareNativeCLIIndentWindow(d *preparedNativeCLIBufferDrain) *nativeCLIIndentWindow {
	if d==nil || d.p==nil || d.p.Info==nil || d.owner==nil || d.bufferPlan==nil { return nil }
	p:=d.p
	var q *nativeCLIIndentWindow
	for _,f:=range p.Files {
		for _,decl:=range f.Decls {
			fd,_:=decl.(*ast.FuncDecl)
			if r:=matchCLIIndentInternal(d,fd);r!=nil {
				if q!=nil { return nil }
				q=r
			}
		}
	}
	if q==nil { return nil }
	for _,f:=range p.Files {
		for _,decl:=range f.Decls {
			fd,_:=decl.(*ast.FuncDecl)
			if q.matchOuter(fd) { break }
		}
		if q.outer!=nil { break }
	}
	if q.outer==nil { return nil }
	// The actual private inner helper has just the two guarded callers:
	// its n is positive, and its uniform source string has nonzero width.
	// Hence a nonfinal doubled block remains less than the requested n;
	// the final post update has zero remaining work. Each copied suffix
	// is no longer than the live indentation already written.
	seen:=map[*ast.CallExpr]bool{}
	for _,f:=range p.Files {
		parents:=parentNodes(f)
		for n:=range ast.Preorder(f) {
			id,_:=n.(*ast.Ident)
			if id==nil || p.Info.Uses[id]!=q.method { continue }
			call:=nativeEncoderDirectRootCall(p,parents,id,q.method)
			if call==nil || (call!=q.calls[0] && call!=q.calls[1]) || seen[call] { return nil }
			seen[call]=true
		}
	}
	if len(seen)!=2 { return nil }
	return q
}

func (q *nativeCLIIndentWindow) ready(c *Compiler,init *closedPackageInitPlan,
	origin *installedNativeCLIMarshalWriterOrigins) bool {
	// The private Buffer has no Read or advancing offset in its closed
	// field census. On reuse/growth, the source Slice keeps its backing;
	// same-backing copy_from takes a snapshot before the mutable borrow.
	// Host allocation/resource exhaustion is outside this bounds-only
	// proof, not a Go error/terminal panic grant.
	return q!=nil && c!=nil && init!=nil && !init.stockTestOnly && origin!=nil &&
		origin.compiler==c && origin.init==init && origin.source!=nil &&
		origin.source.drain==q.drain && origin.source.pkg==q.pkg && origin.buffer!=nil &&
		origin.buffer.plan==q.drain.bufferPlan && origin.matches(q.pkg) &&
		q.drain.bufferPlan.orderReads[q.bytes] && q.drain.bufferPlan.orderReads[q.length] &&
		c.heapProfileName==heapMode && c.heapClasses!="" && pinnedPrivateByteBufferProvider(c.heapGoRoot) &&
		fmt.Sprintf("%x",sha256.Sum256([]byte(bufferWithAliasedBytesRuntime)))==
			"def266c058d0544de241703823d502e7c6d80fd8c16864135d7a29ef3f68e768" &&
		fmt.Sprintf("%x",sha256.Sum256([]byte(sliceRuntime)))==
			"dc4fa03f9625666823d5078353fa534537e0c366ecfec0ced33fc54c5f481367"
}
