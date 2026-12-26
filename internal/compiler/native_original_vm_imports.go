package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// The real opiter dispatcher has three private representations alongside
// ordinary Data. A retained function result may carry an OwnedPull in Data,
// while a suspended iterator has the same live owner in Cell::Iterator.
// Neither is an ordinary recursive Array. An Address cannot enter this
// switch unless the separately checked compiler Cell-flow proof permits it;
// this renderer requires that proof to exclude Address at the physical pop.
type nativeOriginalVMImports struct {
	c *Compiler
	init *closedPackageInitPlan
	cells *nativeVMCellEmitBundle
	next *nativeVMNextEmitSource
	path *nativeVMPathIdentityReady
	sort *nativeVMFrameSortReady
	live *nativeVMLiveIterReady
	tail *nativeVMTailIterReady
	collect *nativeVMAppendPathReady
	providers func(*Package,*ast.File,*ast.ImportSpec,*types.PkgName)bool
	iterArm *ast.CaseClause
	start ast.Stmt
	consumed map[ast.Stmt]bool
	pop *ast.CallExpr
	defaultArm *ast.CaseClause
	defaultValue *types.Var
	failure *ast.AssignStmt
	failureBirth *ast.UnaryExpr
	empty ast.Expr
	emptyUse *ast.CallExpr
	stop *ast.BranchStmt
	begin ast.Stmt
	beginConsumed map[ast.Stmt]bool
	pathPush *ast.ExprStmt
}

func prepareNativeOriginalVMImports(c *Compiler, init *closedPackageInitPlan,
	cells *nativeVMCellEmitBundle,next *nativeVMNextEmitSource,
	path *nativeVMPathIdentityReady,sort *nativeVMFrameSortReady,
	live *nativeVMLiveIterReady,tail *nativeVMTailIterReady,collect *nativeVMAppendPathReady,
	providers func(*Package,*ast.File,*ast.ImportSpec,*types.PkgName)bool,
	// Actual physical VM pop data/iterator/tail lineage, not a source
	// shape predicate. Address and arbitrary control words excluded.
	ownsIterInput func(*Package,*ast.TypeSwitchStmt,*ast.CallExpr,*nativeVMValueRender)bool,
	// Real shared tagged iteratorError record and exact source assignment.
	ownsDefaultError func(*Package,*ast.AssignStmt,*ast.UnaryExpr,*types.Var,*types.Var,*nativeVMTryRuntimeDomain)bool,
) *nativeOriginalVMImports {
	if c==nil || init==nil || cells==nil || cells.stack==nil || cells.stack.forks==nil ||
		cells.stack.entry==nil || cells.stack.entry.init!=init || cells.stack.entry.c!=c ||
		next==nil || next.source==nil || next.mixed==nil || next.mixed.family==nil ||
		next.c!=c || next.init!=init || next.source.cells!=cells ||
		path==nil || path.source==nil || path.source.path==nil || path.source.path.source==nil ||
		path.runtime==nil || path.runtime.source!=path.source || path.source.reflect==nil ||
		path.source.c!=c || path.source.init!=init || path.source.values!=cells.stack.forks.values ||
		sort==nil || sort.source==nil || sort.source.frames==nil || sort.source.frames.sort==nil ||
		sort.source.frames.tail==nil || sort.source.c!=c || sort.source.init!=init ||
		sort.source.values!=path.source.values || sort.source.path!=path.source.path ||
		sort.frames==nil || sort.frames.role!=sort.source.frames ||
		live==nil || live.source==nil || live.source.address==nil || live.source.address.storage==nil ||
		tail==nil || tail.source!=sort.source.frames.tail || tail.source.live!=live.source || tail.path!=path.source.path ||
		collect==nil || collect.source==nil || collect.source!=path.source.path.source.result || collect.source.exec==nil ||
		providers==nil || ownsIterInput==nil || ownsDefaultError==nil || sort.serial==nil ||
		!sort.serial.matchesStartup(c,init,providers) {
		return nil
	}
	p:=next.source.p
	frames:=sort.source.frames
	boundary:=path.source.path.source
	w:=live.source.address.storage.wire
	if p==nil || w==nil || w.pkg!=p || path.source.reflect.pkg!=p || frames.sort.pkg!=p ||
		boundary.stack!=live.source.address.storage || boundary.stack!=path.source.values.storage ||
		next.source.recv!=w.env || next.source.err!=live.source.err || next.source.pc!=live.source.address.pc ||
		live.source.pull==nil || live.source.pull.iface==nil ||
		!path.owns(c,p,path.source.reflect.file,path.source.reflect.spec) ||
		!sort.owns(c,p,frames.sort.file,frames.sort.spec) {
		return nil
	}
	q:=&nativeOriginalVMImports{c:c,init:init,cells:cells,next:next,path:path,sort:sort,live:live,tail:tail,
		collect:collect,providers:providers,consumed:map[ast.Stmt]bool{},beginConsumed:map[ast.Stmt]bool{}}
	// The actual opiter sibling roster and both path boundary bodies.
	var parents map[ast.Node]ast.Node
	for _,f:=range p.Files {
		par:=parentNodes(f)
		arm,_:=par[live.source.dispatch].(*ast.CaseClause)
		if arm!=nil {
			if q.iterArm!=nil {return nil}
			q.iterArm,parents=arm,par
		}
	}
	if q.iterArm==nil || len(q.iterArm.Body)!=7 || q.iterArm.Body[3]!=live.source.dispatch ||
		q.iterArm.Body[4]!=tail.source.suspended || q.iterArm.Body[6]!=tail.source.path ||
		!nativeOriginalVMWithin(p,parents,q.iterArm,next.source.method) {
		return nil
	}
	start,_:=q.iterArm.Body[2].(*ast.DeclStmt)
	if start==nil {return nil}
	q.start=start
	for _,stmt:=range q.iterArm.Body[3:] {q.consumed[stmt]=true}
	d:=live.source.dispatch
	bind,_:=d.Assign.(*ast.AssignStmt)
	if bind==nil || len(bind.Rhs)!=1 {return nil}
	guard,_:=ast.Unparen(bind.Rhs[0]).(*ast.TypeAssertExpr)
	if guard==nil || guard.Type!=nil {return nil}
	var popMethod *types.Func
	q.pop,popMethod=w.method(guard.X,0)
	if q.pop==nil || popMethod!=w.pop || !ownsIterInput(p,d,q.pop,path.source.values) {
		return nil
	}
	// Complete exact 5 cases; no partial type switch or foreign body.
	if len(d.Body.List)!=5 || frames.array.arm==nil || frames.object.arm==nil ||
		len(frames.array.arm.Body)!=4 || len(frames.object.arm.Body)!=6 ||
		!sort.ownsMapSuffix(p,frames.object.arm,frames.object.arm.Body[2:]) {
		return nil
	}
	for _,raw:=range d.Body.List {
		a,_:=raw.(*ast.CaseClause)
		if a==nil {return nil}
		switch a {
		case live.source.arm,tail.source.tailArm,frames.array.arm,frames.object.arm:
			continue
		}
		if len(a.List)!=0 || q.defaultArm!=nil || len(a.Body)!=3 {return nil}
		q.defaultArm=a
	}
	if q.defaultArm==nil {return nil}
	q.defaultValue,_=p.Info.Implicits[q.defaultArm].(*types.Var)
	q.failure,_=q.defaultArm.Body[0].(*ast.AssignStmt)
	if q.defaultValue==nil || !exactRecursiveEmptyInterface(q.defaultValue.Type()) || q.failure==nil ||
		q.failure.Tok!=token.ASSIGN || len(q.failure.Lhs)!=1 || len(q.failure.Rhs)!=1 ||
		!w.reference(q.failure.Lhs[0],live.source.err) {
		return nil
	}
	q.failureBirth,_=ast.Unparen(q.failure.Rhs[0]).(*ast.UnaryExpr)
	if q.failureBirth==nil || q.failureBirth.Op!=token.AND ||
		!ownsDefaultError(p,q.failure,q.failureBirth,q.defaultValue,live.source.err,next.mixed.family) {
		return nil
	}
	// The exact physical birth also needs the actual complete nominal
	// runtime domain, not merely a method signature.
	errorRow:=false
	for _,row:=range next.mixed.family.rows {
		if row.p==p && row.nominal!=nil && (row.site==q.failureBirth || row.site==q.failure) &&
			types.Identical(row.nominal,p.Info.TypeOf(q.failureBirth)) { errorRow=true }
	}
	if !errorRow {return nil}
	put,_:=q.defaultArm.Body[1].(*ast.ExprStmt)
	q.stop,_=q.defaultArm.Body[2].(*ast.BranchStmt)
	if put==nil || q.stop==nil || next.source.branches[q.stop]!=vmNextBreak {return nil}
	call,fn:=w.method(put.X,1)
	if call==nil || fn!=w.push {return nil}
	q.emptyUse,q.empty=call,ast.Unparen(call.Args[0])
	empty,ok:=live.source.pull.sites[q.empty]
	if !ok || empty.method==nil || !exactRecursiveEmptyInterface(empty.want) ||
		!types.Identical(empty.source,p.Info.TypeOf(q.empty)) ||
		next.source.branches[live.source.failure]!=vmNextBreak || next.source.branches[live.source.end]!=vmNextBreak ||
		next.source.branches[live.source.resume]!=vmNextContinue {
		return nil
	}
	if boundary.begin==nil || len(boundary.begin.Body)!=3 || boundary.out==nil {return nil}
	q.begin=boundary.begin.Body[0]
	q.beginConsumed[boundary.begin.Body[1]]=true
	q.beginConsumed[boundary.begin.Body[2]]=true
	par:=parents[collect.source.exec]
	push,_:=par.(*ast.CallExpr)
	// A parenthesized actual arg is allowed by source check above.
	for par!=nil && push==nil {
		if _,ok:=par.(*ast.ParenExpr);!ok {break}
		par=parents[par]
		push,_=par.(*ast.CallExpr)
	}
	if push==nil {return nil}
	q.pathPush,_=parents[push].(*ast.ExprStmt)
	if q.pathPush==nil || !nativeOriginalVMWithin(p,parents,q.pathPush,next.source.method) {return nil}
	pushCall,pushMethod:=w.method(q.pathPush.X,1)
	if pushCall!=push || pushMethod!=w.push || ast.Unparen(push.Args[0])!=collect.source.exec {return nil}
	return q
}

func nativeOriginalVMWithin(p *Package,parents map[ast.Node]ast.Node,n ast.Node,f *types.Func)bool {
	d:=ordinaryIteratorEnclosingDecl(parents,n)
	return d!=nil && p.Info.Defs[d.Name]==f
}

// All identity checks are pure before installation. The serial provider
// callback is rechecked again by the actual sort renderer at emission.
func (q *nativeOriginalVMImports) owns(c *Compiler,init *closedPackageInitPlan,cells *nativeVMCellEmitBundle,
	path *nativeVMPathIdentityReady,sort *nativeVMFrameSortReady)bool {
	return q!=nil && c!=nil && init!=nil && cells!=nil && path!=nil && sort!=nil &&
		q.c==c && q.init==init && q.cells==cells && q.path==path && q.sort==sort &&
		q.next!=nil && q.next.source!=nil && q.next.source.cells==cells && q.start!=nil &&
		q.begin!=nil && q.pathPush!=nil && q.failureBirth!=nil && q.emptyUse!=nil &&
		q.collect!=nil && q.live!=nil && q.tail!=nil && q.providers!=nil && q.next.source.p!=nil &&
		q.path.source!=nil && q.path.source.reflect!=nil && q.sort.source!=nil &&
		q.sort.source.frames!=nil && q.sort.source.frames.sort!=nil &&
		q.path.owns(c,q.next.source.p,q.path.source.reflect.file,q.path.source.reflect.spec) &&
		q.sort.owns(c,q.next.source.p,q.sort.source.frames.sort.file,q.sort.source.frames.sort.spec)
}

func (q *nativeOriginalVMImports) installed(e Emitter,n *nativeVMNextEmission)bool {
	return q!=nil && n!=nil && q.next!=nil && n.source==q.next.source &&
		n.mixed!=nil && n.mixed.family==q.next.mixed.family && n.active(e) &&
		q.cells.stack.active(e.c) && q.live.installed(e.c,e.p) &&
		q.sort.installed(e.c,q.cells.stack,q.providers)
}

func (q *nativeOriginalVMImports) ownsStmt(site ast.Stmt)bool {
	if q==nil || site==nil {return false}
	return site==q.start || q.consumed[site] || site==q.begin || q.beginConsumed[site] ||
		site==q.pathPush || site==q.path.source.path.source.out
}

func (q *nativeOriginalVMImports) stmt(e Emitter,n *nativeVMNextEmission,site ast.Stmt,ret types.Type)string {
	if !q.installed(e,n) || !q.ownsStmt(site) {return ""}
	recv:=n.source.recv
	if e.slots[recv] || e.ptrElem(recv.Type())==nil {return ""}
	base:=e.object(recv,recv.Name())+".clone()"
	boundary:=q.path.source.path
	switch site {
	case q.start:
		return q.iterBody(e,n,ret,base)
	case q.begin:
		r:=boundary.beginRust(e.p,boundary.source.begin,base)
		if r=="" {return ""}
		return r+"\n"
	case q.pathPush:
		data:=e.eval(q.collect.source.exec,e.p.Info.TypeOf(q.collect.source.exec))
		if data=="" {return ""}
		return nativeVMEmitDataPushValue(e,q.path.source.values.storage,ordinaryAnyRustType+"::Array("+data+")")
	case boundary.source.out:
		r:=boundary.restoreRust(e.p,boundary.source.out,base)
		if r=="" {return ""}
		return r+"\n"
	}
	if q.consumed[site] || q.beginConsumed[site] {
		// These exact siblings were emitted together at their checked
		// owning declaration. A refused replacement never silently skips.
		return "// original physical sibling emitted by its VM owner\n"
	}
	return ""
}

func (q *nativeOriginalVMImports) iterBody(e Emitter,n *nativeVMNextEmission,ret types.Type,recv string)string {
	frames:=q.sort.source.frames
	a,m:=frames.array,frames.object
	err,def:=n.source.err,q.defaultValue
	if e.slots[a.value] || e.slots[m.value] || e.slots[err] || e.slots[def] {return ""}
	av,mv,dv,es:=e.object(a.value,a.value.Name()),e.object(m.value,m.value.Name()),
		e.object(def,def.Name()),e.object(err,err.Name())
	af:=q.sort.arrayFill(e,q.cells.stack,a.arm,a.value,av+".clone()",q.providers)
	mf:=q.sort.mapFill(e,q.cells.stack,m.arm,m.value,mv+".clone()",q.providers)
	if af=="" || mf=="" {return ""}
	save:=e.eval(q.live.source.save,nil)
	live:=q.live.render(e.c,e.p,q.live.source.arm,recv,"_g_live_iter",save,es,
		n.stmt(e,q.live.source.failure,ret),n.stmt(e,q.live.source.end,ret),n.stmt(e,q.live.source.resume,ret))
	remain:=q.tail.continueFrames(e.p,q.live.source.dispatch,recv,"_g_iter_frames",e.eval(q.tail.source.save,nil))
	if live=="" || remain=="" {return ""}
	empty:=e.ownedPullValue(q.empty,types.Universe.Lookup("any").Type())
	fail:=e.stmt(q.failure,ret)
	stop:=n.stmt(e,q.stop,ret)
	if empty=="" || fail=="" || stop=="" {return ""}
	stack:=name(q.path.source.values.storage.stackField.Name())
	cell:="crate::go_retained_vm_cell::Cell"
	tag:=ordinaryAnyRustType
	// The actual guarded array/map prefix is rendered as original
	// source. Only its private complete fill suffix is replaced.
	return "{ let _g_iter_owner = "+recv+"; let _g_pop = _g_iter_owner.with(|e| e."+stack+
		".clone()).with_mut(|s| s.pop()); let _g_iter_frames = match _g_pop {\n"+
		cell+"::Tail(_g_tail) => _g_tail,\n"+
		cell+"::Data("+tag+"::Array("+av+")) => {\n"+e.seq(a.arm.Body[:2],ret)+af+" },\n"+
		cell+"::Data("+tag+"::Object("+mv+")) => {\n"+e.seq(m.arm.Body[:2],ret)+mf+" },\n"+
		cell+"::Iterator(_g_live_iter) | "+cell+"::Data("+tag+"::OwnedPull(_g_live_iter)) => "+live+",\n"+
		cell+"::Data(_g_bad_iter_input) => { let "+dv+" = _g_bad_iter_input;\n"+fail+
		"let "+tag+"::OwnedPull(_g_empty_iter) = "+empty+" else { unreachable!(\"checked empty Iter owner\") };\n"+
		"_g_iter_owner.with(|e| e."+stack+".clone()).with_mut(|s| s.push("+cell+"::Iterator(_g_empty_iter)));\n"+
		stop+"},\n"+
		cell+"::Address(_) => unreachable!(\"checked original opiter excludes private addresses\"),\n};\n"+
		remain+" }\n"
}
