package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The CLI encoder's map snapshot is not the core Preview frame: its
// actual method returns an error, has live indent/depth effects, and
// may flush a real borrowed output. Retain all those source statements;
// only authorize the exact same native allocation/record/sort window.
type nativeCLIEncoderMapSource struct {
	compiler *Compiler
	drain *preparedNativeCLIBufferDrain
	pkg *Package
	file *ast.File
	spec *ast.ImportSpec
	binding *types.PkgName
	snapshot *closedEncoderMapSnapshot
	mapFormal *types.Var
	outer *ast.CallExpr
}

func cliEncoderMapMethod(drain *preparedNativeCLIBufferDrain) (*types.Func,*ast.CallExpr) {
	if drain==nil || drain.p==nil || drain.owner==nil || drain.encode==nil { return nil,nil }
	p:=drain.p
	decl:=logicalDecl(p,drain.encode)
	if decl==nil || decl.Body==nil || len(decl.Body.List)==0 { return nil,nil }
	sig:=drain.encode.Type().(*types.Signature)
	if sig.Recv()==nil || sig.Params().Len()!=1 || !exactRecursiveEmptyInterface(sig.Params().At(0).Type()) { return nil,nil }
	sw,_:=decl.Body.List[0].(*ast.TypeSwitchStmt)
	if sw==nil || sw.Init!=nil { return nil,nil }
	bind,_:=sw.Assign.(*ast.AssignStmt)
	if bind==nil || bind.Tok!=token.DEFINE || len(bind.Lhs)!=1 || len(bind.Rhs)!=1 { return nil,nil }
	assertion,_:=ast.Unparen(bind.Rhs[0]).(*ast.TypeAssertExpr)
	if assertion==nil || assertion.Type!=nil || logicalID(p.Info,assertion.X,false)!=sig.Params().At(0) { return nil,nil }
	var found *types.Func
	var site *ast.CallExpr
	for _,item:=range sw.Body.List {
		arm,_:=item.(*ast.CaseClause)
		if arm==nil || len(arm.List)!=1 || encoderOrdinaryObject(p.Info.TypeOf(arm.List[0]))==nil { continue }
		if found!=nil || len(arm.Body)!=1 { return nil,nil }
		guard,_:=arm.Body[0].(*ast.IfStmt)
		if guard==nil || guard.Else!=nil || guard.Body==nil || len(guard.Body.List)!=1 { return nil,nil }
		err,call:=cliDrainInit(p.Info,guard.Init)
		if err==nil || !goError(err.Type()) || call==nil || call.Ellipsis.IsValid() || len(call.Args)!=1 ||
			logicalID(p.Info,call.Args[0],false)!=p.Info.Implicits[arm] ||
			logicalID(p.Info,cliDrainNE(p.Info,guard.Cond,err),false)!=types.Universe.Lookup("nil") ||
			!cliDrainOnlyReturn(p.Info,guard.Body.List[0],err) { return nil,nil }
		sel,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
		if sel==nil { return nil,nil }
		m:=p.Info.Selections[sel]
		if m==nil || m.Kind()!=types.MethodVal { return nil,nil }
		fn,_:=m.Obj().(*types.Func)
		if fn==nil || cliDrainSelection(p,call,sig.Recv(),fn)==nil { return nil,nil }
		method:=logicalDecl(p,fn)
		f,fs:=cliDrainFunc(p,drain.owner,method,1)
		if f!=fn || fs==nil || encoderOrdinaryObject(fs.Params().At(0).Type())==nil { return nil,nil }
		found,site=fn,call
	}
	return found,site
}

func cliEncoderMapIntField(p *Package,recv *types.Var,x ast.Expr) *types.Var {
	s,_:=ast.Unparen(x).(*ast.SelectorExpr)
	if s==nil || logicalID(p.Info,s.X,false)!=recv { return nil }
	m:=p.Info.Selections[s]
	if m==nil || m.Kind()!=types.FieldVal || len(m.Index())!=1 { return nil }
	v,_:=m.Obj().(*types.Var)
	if v==nil || v.Exported() || v.Embedded() || !types.Identical(v.Type(),types.Typ[types.Int]) { return nil }
	return v
}

func (c *Compiler) prepareNativeCLIEncoderMapSource(drain *preparedNativeCLIBufferDrain) *nativeCLIEncoderMapSource {
	if c==nil || drain==nil || drain.p==nil || c.selectedInitPackage(drain.p.Type)!=drain.p ||
		c.heapProfileName!=heapMode || c.heapClasses=="" || drain.bufferPlan==nil { return nil }
	p:=drain.p
	fn,outer:=cliEncoderMapMethod(drain)
	if fn==nil || outer==nil { return nil }
	decl:=logicalDecl(p,fn)
	if decl==nil || decl.Body==nil || len(decl.Body.List)!=12 { return nil }
	sig:=fn.Type().(*types.Signature)
	b:=decl.Body.List
	up,_:=b[1].(*ast.AssignStmt)
	down,_:=b[8].(*ast.AssignStmt)
	if up==nil || down==nil || up.Tok!=token.ADD_ASSIGN || down.Tok!=token.SUB_ASSIGN ||
		len(up.Lhs)!=1 || len(up.Rhs)!=1 || len(down.Lhs)!=1 || len(down.Rhs)!=1 { return nil }
	depth,indent:=cliEncoderMapIntField(p,sig.Recv(),up.Lhs[0]),cliEncoderMapIntField(p,sig.Recv(),up.Rhs[0])
	if depth==nil || indent==nil || depth==indent ||
		cliEncoderMapIntField(p,sig.Recv(),down.Lhs[0])!=depth ||
		cliEncoderMapIntField(p,sig.Recv(),down.Rhs[0])!=indent { return nil }
	after,_:=b[9].(*ast.IfStmt)
	if after==nil || after.Init!=nil || after.Else!=nil || after.Body==nil || len(after.Body.List)!=1 { return nil }
	and,_:=ast.Unparen(after.Cond).(*ast.BinaryExpr)
	if and==nil || and.Op!=token.LAND { return nil }
	a,_:=ast.Unparen(and.X).(*ast.BinaryExpr)
	z,_:=ast.Unparen(and.Y).(*ast.BinaryExpr)
	if a==nil || z==nil || a.Op!=token.GTR || z.Op!=token.NEQ ||
		cliEncoderMapIntField(p,sig.Recv(),z.X)!=indent { return nil }
	az,ok:=cliDrainConstInt(p.Info,a.Y)
	bz,valid:=cliDrainConstInt(p.Info,z.Y)
	if !ok || !valid || az!=0 || bz!=0 { return nil }
	extra:=logicalCall(a.X)
	snapshot:=proveClosedEncoderMapSnapshotWindow(p,fn,decl.Body,2,extra)
	if snapshot==nil || extra==nil || !nativeEncoderSnapshotSourcesReady(c,p,snapshot) { return nil }
	stock:=c.standardImportedFunc(p,snapshot.sortCall)
	if !nativeEncoderValueSortSignature(stock) { return nil }
	var out *nativeCLIEncoderMapSource
	for _,f:=range p.Files {
		for _,im:=range f.Imports {
			binding:=checkedEncoderValueSortBinding(p,f,im,snapshot,stock)
			if binding==nil { continue }
			if out!=nil { return nil }
			out=&nativeCLIEncoderMapSource{c,drain,p,f,im,binding,snapshot,sig.Params().At(0),outer}
		}
	}
	return out
}

func (q *nativeCLIEncoderMapSource) owns(c *Compiler,p *Package,f *ast.File,im *ast.ImportSpec) bool {
	return q!=nil && c!=nil && q.compiler==c && p!=nil && q.pkg==p && q.file==f && q.spec==im &&
		q.binding==checkedInitImport(p,im) && c.heapProfileName==heapMode &&
		q.drain!=nil && q.drain.p==p && q.snapshot!=nil && q.mapFormal!=nil && q.outer!=nil
}

// The exact local value-record compare is synchronous independently of
// data provenance or a later output callback. No map stability or
// general sort import/Writer activation follows from this local fact.
func (q *nativeCLIEncoderMapSource) ownsSynchronous(c *Compiler,p *Package,f *ast.File,im *ast.ImportSpec) bool {
	return q!=nil && q.owns(c,p,f,im) && nativeEncoderSnapshotSourcesReady(c,p,q.snapshot)
}

// The CLI allocation's unhandled Go text panic needs an independent
// real terminal command authority. Preview's private recover is not
// that authority. F supplies only the same actual command/source edge.
type nativeCLIEncoderMapTerminalAuthority interface {
	ownsCLIEncoderMapTerminal(*Compiler,*closedPackageInitPlan,*Package,*ast.CallExpr) bool
}

type preparedNativeCLIEncoderMapRender struct {
	source *nativeCLIEncoderMapSource
	origin *installedNativeCLIMarshalWriterOrigins
	serial *serialCommandMapWindows
	data *ordinaryAnyPayloadInstall
	providers func(*Package,*ast.File,*ast.ImportSpec,*types.PkgName) bool
	terminal nativeCLIEncoderMapTerminalAuthority
}

func (q *nativeCLIEncoderMapSource) prepare(c *Compiler,init *closedPackageInitPlan,
	origin *installedNativeCLIMarshalWriterOrigins,serial *serialCommandMapWindows,
	data *ordinaryAnyPayloadInstall,providers func(*Package,*ast.File,*ast.ImportSpec,*types.PkgName) bool,
	terminal nativeCLIEncoderMapTerminalAuthority) *preparedNativeCLIEncoderMapRender {
	r:=&preparedNativeCLIEncoderMapRender{q,origin,serial,data,providers,terminal}
	if !r.matches(c,init,origin) || !origin.matchesPrepared(q.pkg) { return nil }
	return r
}

func (r *preparedNativeCLIEncoderMapRender) matches(c *Compiler,init *closedPackageInitPlan,
	origin *installedNativeCLIMarshalWriterOrigins) bool {
	if r==nil || r.source==nil || origin==nil || r.origin!=origin || origin.source==nil ||
		origin.compiler!=c || origin.init!=init || init==nil || init.stockTestOnly ||
		r.serial==nil || r.data==nil || r.providers==nil || r.terminal==nil { return false }
	q:=r.source
	return q.compiler==c && q.pkg==origin.source.pkg && q.drain==origin.source.drain &&
		origin.matches(q.pkg) && q.ownsSynchronous(c,q.pkg,q.file,q.spec) &&
		r.data.pkg==q.pkg && c.eligibleOrdinaryAnyDataPackage(q.pkg) &&
		r.serial.matchesStartup(c,init,r.providers) && r.serial.encoderSnapshotStable(q.pkg,q.snapshot,q.mapFormal) &&
		r.terminal.ownsCLIEncoderMapTerminal(c,init,q.pkg,q.snapshot.makeCall)
}

func (r *preparedNativeCLIEncoderMapRender) withWriters(c *Compiler,init *closedPackageInitPlan,
	b *preparedNativeCLIMarshalWriterBodies) *preparedNativeCLIMarshalWriterBodies {
	if b==nil || b.mapSnapshot!=nil || !r.matches(c,init,b.origin) || !b.matchesPrepared(c,init,r.source.pkg) {
		return nil
	}
	out:=*b
	out.mapSnapshot=r
	return &out
}

func (e Emitter) nativeCLIEncoderMapInstalled() *preparedNativeCLIEncoderMapRender {
	if e.c==nil || !e.production() || e.genericName!="" || !e.ordinaryAnyCollections() { return nil }
	installed:=e.c.nativeCLIPrivateBufferImports
	if installed==nil || installed.io==nil || installed.writers==nil || installed.writers.mapSnapshot==nil { return nil }
	w,r:=installed.writers,installed.writers.mapSnapshot
	if r.source==nil || r.source.pkg!=e.p || !w.matches(e.c,installed.io.init,e.p) ||
		!r.matches(e.c,installed.io.init,w.origin) { return nil }
	return r
}
