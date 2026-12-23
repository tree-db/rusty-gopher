package compiler

import (
	"go/ast"
	"go/types"
)

// The real CLI encoder has its own terminal diagnostic, not core
// Preview's recoverable frame. Bind its physical fmt occurrence and
// default-arm alias separately even though the byte formatter is shared.
type nativeCLIEncoderFallbackSource struct {
	compiler *Compiler
	drain *preparedNativeCLIBufferDrain
	pkg *Package
	file *ast.File
	spec *ast.ImportSpec
	binding *types.PkgName
	shape *closedEncoderFallback
}

func (c *Compiler) prepareNativeCLIEncoderFallbackSource(drain *preparedNativeCLIBufferDrain) *nativeCLIEncoderFallbackSource {
	if c==nil || drain==nil || drain.p==nil || drain.encode==nil ||
		c.selectedInitPackage(drain.p.Type)!=drain.p || c.heapProfileName!=heapMode || c.heapClasses=="" ||
		!c.standardFmtErrors || c.pkgs["fmt"]!=nil || !pinnedNativeEncoderFallbackFmtSources(c.heapGoRoot) {
		return nil
	}
	p:=drain.p
	decl:=logicalDecl(p,drain.encode)
	if decl==nil || decl.Body==nil || len(decl.Body.List)==0 { return nil }
	switchSite,_:=decl.Body.List[0].(*ast.TypeSwitchStmt)
	if switchSite==nil { return nil }
	parents:=parentNodes(decl.Body)
	var shape *closedEncoderFallback
	for _,n:=range switchSite.Body.List {
		arm,_:=n.(*ast.CaseClause)
		if arm==nil || len(arm.List)!=0 { continue }
		if shape!=nil || len(arm.Body)!=1 { return nil }
		call:=cliDrainExpression(arm.Body[0])
		if !previewBuiltin(p.Info,call,"panic",1) { return nil }
		slot:=encoderDefaultPanic(p,call,parents)
		if slot==nil { return nil }
		shape=planEncoderFallbackAt(p,call,slot,nil,false)
		if shape==nil || shape.switchSite!=switchSite { return nil }
	}
	if shape==nil { return nil }
	sig:=drain.encode.Type().(*types.Signature)
	if sig.Params().Len()!=1 || sig.Params().At(0)!=shape.argument { return nil }
	fn:=c.standardImportedFunc(p,shape.formatCall)
	if !nativeEncoderFallbackFmtSignature(fn) { return nil }
	var out *nativeCLIEncoderFallbackSource
	for _,f:=range p.Files {
		for _,im:=range f.Imports {
			binding:=checkedEncoderFallbackFmtBinding(p,f,im,shape.formatCall,fn)
			if binding==nil { continue }
			if out!=nil { return nil }
			out=&nativeCLIEncoderFallbackSource{c,drain,p,f,im,binding,shape}
		}
	}
	return out
}
func (q *nativeCLIEncoderFallbackSource) owns(c *Compiler,p *Package,f *ast.File,im *ast.ImportSpec) bool {
	return q!=nil && c!=nil && p!=nil && q.compiler==c && q.pkg==p && q.file==f && q.spec==im &&
		q.binding==checkedInitImport(p,im) && q.drain!=nil && q.drain.p==p && q.shape!=nil &&
		c.heapProfileName==heapMode && c.standardFmtErrors && c.pkgs["fmt"]==nil &&
		pinnedNativeEncoderFallbackFmtSources(c.heapGoRoot)
}

type preparedNativeCLIEncoderFallbackText struct {
	source *nativeCLIEncoderFallbackSource
	data *ordinaryAnyPayloadInstall
	plan *closedEncoderFallback
	rows []nativeEncoderFallbackRow
}

// The same representation and pure renderer do not prove this source's
// root data. Require E's actual CLI-specific closure, including values
// produced by the native command and every recursive child.
func (q *nativeCLIEncoderFallbackSource) prepareText(c *Compiler,data *ordinaryAnyPayloadInstall,
	possible []types.Type,possibleNil bool,
	covers func(*ast.TypeSwitchStmt,*types.Var,[]types.Type,bool)bool) *preparedNativeCLIEncoderFallbackText {
	if q==nil || !q.owns(c,q.pkg,q.file,q.spec) { return nil }
	shape:=q.shape
	plan:=planEncoderFallbackAt(q.pkg,shape.panicCall,shape.status,possible,possibleNil)
	if plan==nil || plan.switchSite!=shape.switchSite || plan.argument!=shape.argument ||
		plan.formatCall!=shape.formatCall { return nil }
	rows,ok:=nativeEncoderFallbackRows(c,q.pkg,data,plan.requiredRows)
	if !ok || !plan.readyToRender(covers,func(row encoderFallbackRow)bool{
		for _,r:=range rows {
			if types.Identical(r.row.input,row.input) && r.row.value==row.value && r.row.goName==row.goName &&
				r.row.stringer==row.stringer { return true }
		}
		return false
	}) { return nil }
	return &preparedNativeCLIEncoderFallbackText{q,data,plan,rows}
}

func (r *preparedNativeCLIEncoderFallbackText) ownsSynchronous(c *Compiler,p *Package,f *ast.File,im *ast.ImportSpec) bool {
	return r!=nil && r.source!=nil && r.data!=nil && r.data.pkg==p && r.plan!=nil &&
		r.source.owns(c,p,f,im) && r.plan.formatCall==r.source.shape.formatCall &&
		r.plan.panicCall==r.source.shape.panicCall && r.plan.argument==r.source.shape.argument
}

// Same selected command terminal ABI, but explicitly the actual CLI
// diagnostic panic. There is no default or implementation supplied here.
type nativeCLIEncoderFallbackTerminalAuthority interface {
	ownsCLIEncoderFallbackTerminal(*Compiler,*closedPackageInitPlan,*Package,*ast.CallExpr)bool
}

type preparedNativeCLIEncoderFallbackRender struct {
	text *preparedNativeCLIEncoderFallbackText
	origin *installedNativeCLIMarshalWriterOrigins
	terminal nativeCLIEncoderFallbackTerminalAuthority
}

func (r *preparedNativeCLIEncoderFallbackRender) matches(c *Compiler,init *closedPackageInitPlan,
	origin *installedNativeCLIMarshalWriterOrigins) bool {
	if r==nil || r.text==nil || r.text.source==nil || origin==nil || origin.source==nil ||
		r.origin!=origin || origin.compiler!=c || origin.init!=init || init==nil || init.stockTestOnly ||
		r.terminal==nil { return false }
	q:=r.text.source
	return q.compiler==c && origin.source.pkg==q.pkg && origin.source.drain==q.drain &&
		origin.matches(q.pkg) && r.text.ownsSynchronous(c,q.pkg,q.file,q.spec) &&
		r.terminal.ownsCLIEncoderFallbackTerminal(c,init,q.pkg,r.text.plan.panicCall)
}

func (r *preparedNativeCLIEncoderFallbackText) withWriters(c *Compiler,init *closedPackageInitPlan,
	b *preparedNativeCLIMarshalWriterBodies,terminal nativeCLIEncoderFallbackTerminalAuthority) *preparedNativeCLIMarshalWriterBodies {
	if r==nil || r.source==nil || b==nil || b.fallback!=nil || !b.matchesPrepared(c,init,r.source.pkg) { return nil }
	ready:=&preparedNativeCLIEncoderFallbackRender{r,b.origin,terminal}
	if !ready.matches(c,init,b.origin) { return nil }
	out:=*b
	out.fallback=ready
	return &out
}

func (e Emitter) nativeCLIEncoderFallbackInstalled() *preparedNativeCLIEncoderFallbackRender {
	if e.c==nil || !e.production() || e.genericName!="" || !e.ordinaryAnyCollections() { return nil }
	installed:=e.c.nativeCLIPrivateBufferImports
	if installed==nil || installed.io==nil || installed.writers==nil || installed.writers.fallback==nil { return nil }
	w,r:=installed.writers,installed.writers.fallback
	if r.text==nil || r.text.source==nil || r.text.source.pkg!=e.p ||
		!w.matches(e.c,installed.io.init,e.p) || !r.matches(e.c,installed.io.init,w.origin) { return nil }
	return r
}
