package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

// Three actual prefixed stderr operands, with distinct true-nonnil and
// method-membership guards. The original process and exit source plans
// already prove the physical branch/return relation; do not infer this
// observation merely from a value of static type error.
type nativeCLIErrorStringSite struct {
	call *ast.CallExpr
	arg ast.Expr
	variable *types.Var
	physical *nativeCoreErrorCallUse
	guard *ast.TypeAssertExpr
}

type nativeCLIErrorStringSource struct {
	boundary *nativeCoreErrorBoundarySource
	data *nativeDataResultGraph
	exit *nativeCLIExitSource
	process *nativeCLIProcessSource
	p *Package
	sites [3]nativeCLIErrorStringSite
}

func prepareNativeCLIErrorStringSource(boundary *nativeCoreErrorBoundarySource,data *nativeDataResultGraph,
	exit *nativeCLIExitSource,process *nativeCLIProcessSource)*nativeCLIErrorStringSource {
	if boundary==nil || boundary.core==nil || data==nil || data.collections==nil ||
		exit==nil || process==nil || process.pkg==nil || exit.process!=process ||
		exit.format==nil || exit.marker==nil || process.formats[0]==nil || process.formats[1]==nil ||
		process.inputError==nil || process.haltError==nil || process.ops.format==nil ||
		len(data.collections.order)!=len(boundary.order) {return nil}
	p:=process.pkg
	if p.Info==nil || p.Type==nil || p==boundary.core.p {return nil}
	inOrder:=false
	for i,actual:=range data.collections.order {
		if actual!=boundary.order[i] {return nil}
		inOrder=inOrder || actual==p
	}
	if !inOrder {return nil}
	fmtFn:=process.ops.format
	if fmtFn.Pkg()==nil || fmtFn.Pkg().Path()!="fmt" || fmtFn.Pkg().Scope().Lookup("Fprintf")!=fmtFn {return nil}
	q:=&nativeCLIErrorStringSource{boundary:boundary,data:data,exit:exit,process:process,p:p}
	calls:=[3]*ast.CallExpr{exit.format,process.formats[0],process.formats[1]}
	guards:=[3]*ast.TypeAssertExpr{exit.marker,process.inputError,process.haltError}
	for i,call:=range calls {
		if call.Ellipsis.IsValid() || len(call.Args)!=4 ||
			nativeCoreErrorCallTargetFunc(p,call)!=fmtFn ||
			!nativeCLIProcessError(p.Info.TypeOf(call.Args[3])) {return nil}
		format:=p.Info.Types[call.Args[1]].Value
		if format==nil || format.Kind()!=constant.String || constant.StringVal(format)!="%s: %s\n" {return nil}
		arg:=call.Args[3]
		v:=ordinaryIteratorVariable(p.Info,arg)
		if v==nil || !nativeCLIProcessError(v.Type()) {return nil}
		if i!=1 && ordinaryIteratorVariable(p.Info,guards[i].X)!=v {return nil}
		var row *nativeCoreErrorCallUse
		for j:=range boundary.calls {
			at:=&boundary.calls[j]
			if at.p!=p || at.call!=call {continue}
			if row!=nil || at.fn!=fmtFn || at.dynamic {return nil}
			found:=false
			for _,x:=range at.observerArgs {found=found || x==arg}
			if !found {return nil}
			row=at
		}
		if row==nil {return nil}
		q.sites[i]=nativeCLIErrorStringSite{call,arg,v,row,guards[i]}
	}
	if calls[0]==calls[1] || calls[0]==calls[2] || calls[1]==calls[2] {return nil}
	return q
}

func nativeCoreErrorCallTargetFunc(p *Package,c *ast.CallExpr)*types.Func {
	f,dynamic:=nativeCoreErrorCallTarget(p,c)
	if dynamic {return nil}
	return f
}

// A stock private concrete error may not be expressible in imported
// export data. Such a row is permitted only via the identical physical
// provider return/call ledger entry; the actual provider must certify its
// concrete Error method and absence of a Formatter override. There is
// no general error-interface or unknown-origin admission.
type nativeCLIErrorStringRow struct {
	p *Package
	origin ast.Node
	nominal types.Type
	method *types.Func
	provider *nativeCoreErrorCallUse
	variant string
	typedNil bool
}

type nativeCLIErrorStringInput struct {
	site *ast.CallExpr
	rows []nativeCLIErrorStringRow
}

// This is an implementation obligation for the actual complete compiler
// error/data graph, not a callback installed by an individual stdout site.
// It must connect each original argument to all possible concrete producers
// including opaque stock leaves, and attest that the shared lazy GoError
// text observer is nonpanicking and faithfully calls their actual Error
// method: specifically the installed crate::go_error::error_text bytes
// must equal original fmt bare %s, not an arbitrary byte-view observer. A typed-nil concrete pointer would require separate fmt handling
// and is not admitted by this plain Error-text route.
type nativeCLIErrorStringFamilyAuthority interface {
	ownsCLIErrorStringFamily(*Compiler,*closedPackageInitPlan,*nativeCLIErrorStringSource,
		*nativeVMCodeDataOrigins,*ordinaryAnyPayloadInstall,nativeCLIErrorStringSite,[]nativeCLIErrorStringRow) bool
	ownsCLIErrorStringRow(*Compiler,*closedPackageInitPlan,*nativeCLIErrorStringSource,nativeCLIErrorStringRow) bool
}

type nativeCLIErrorStringReady struct {
	source *nativeCLIErrorStringSource
	c *Compiler
	init *closedPackageInitPlan
	code *nativeVMCodeDataOrigins
	payload *ordinaryAnyPayloadInstall
	authority nativeCLIErrorStringFamilyAuthority
	inputs [3][]nativeCLIErrorStringRow
}

func (q *nativeCLIErrorStringSource) prepare(c *Compiler,init *closedPackageInitPlan,
	code *nativeVMCodeDataOrigins,payload *ordinaryAnyPayloadInstall,authority nativeCLIErrorStringFamilyAuthority,
	inputs []nativeCLIErrorStringInput)*nativeCLIErrorStringReady {
	if q==nil || c==nil || init==nil || q.data==nil || q.data.collections==nil ||
		q.data.collections.c!=c || q.data.collections.init!=init || payload==nil ||
		payload.pkg!=q.p || authority==nil || len(inputs)!=len(q.sites) ||
		code==nil || code.data!=q.data {return nil}
	r:=&nativeCLIErrorStringReady{source:q,c:c,init:init,code:code,payload:payload,authority:authority}
	for _,input:=range inputs {
		ordinal:=-1
		for i,site:=range q.sites {if site.call==input.site {ordinal=i;break}}
		if ordinal<0 || r.inputs[ordinal]!=nil || len(input.rows)==0 {return nil}
		rows:=append([]nativeCLIErrorStringRow(nil),input.rows...)
		for i,row:=range rows {
			if !q.validRow(row) || !authority.ownsCLIErrorStringRow(c,init,q,row) {return nil}
			for _,old:=range rows[:i] {
				if old.origin==row.origin && old.p==row.p && old.variant==row.variant {return nil}
			}
		}
		if !authority.ownsCLIErrorStringFamily(c,init,q,code,payload,q.sites[ordinal],rows) {return nil}
		r.inputs[ordinal]=rows
	}
	return r
}

func (q *nativeCLIErrorStringSource) validRow(row nativeCLIErrorStringRow)bool {
	if q==nil || row.p==nil || row.origin==nil || row.variant=="" || row.typedNil ||
		!nativeCoreErrorActualNode(row.p,row.origin) {return false}
	known:=false
	for _,p:=range q.boundary.order {known=known || p==row.p}
	if !known {return false}
	if row.nominal==nil {
		// Only an authenticated foreign/native physical producer,
		// never a guessed private type or stand-in text error.
		if row.method!=nil || row.provider==nil {return false}
		for i:=range q.boundary.calls {
			p:=&q.boundary.calls[i]
			if p==row.provider && p.p==row.p && p.call==row.origin && len(p.resultSlots)>0 {return true}
		}
		return false
	}
	if _,unknown:=types.Unalias(row.nominal).Underlying().(*types.Interface);unknown ||
		row.provider!=nil || !types.Implements(row.nominal,types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {return false}
	set:=types.NewMethodSet(row.nominal)
	// A Format method with even an unrecognized signature is held.
	// Go fmt may otherwise prefer Formatter to Error for bare %s.
	if set.Lookup(nil,"Format")!=nil {return false}
	errorMethod:=set.Lookup(nil,"Error")
	if errorMethod==nil || errorMethod.Obj()!=row.method || row.method==nil {return false}
	sig,_:=row.method.Type().(*types.Signature)
	return sig!=nil && sig.Params().Len()==0 && sig.Results().Len()==1 &&
		types.Identical(sig.Results().At(0).Type(),types.Typ[types.String])
}

func (q *nativeCLIErrorStringReady) ownsPrepared(c *Compiler,init *closedPackageInitPlan,p *Package,
	call *ast.CallExpr,arg ast.Expr)bool {
	if q==nil || q.source==nil || q.c!=c || q.init!=init || q.source.p!=p || q.authority==nil ||
		q.code==nil || q.payload==nil || q.code.data!=q.source.data {return false}
	for i,site:=range q.source.sites {
		if site.call!=call || site.arg!=arg || len(q.inputs[i])==0 {continue}
		// Recheck the exact same ready family/rows, not arbitrary error values.
		for _,row:=range q.inputs[i] {
			if !q.source.validRow(row) || !q.authority.ownsCLIErrorStringRow(c,init,q.source,row) {return false}
		}
		return q.authority.ownsCLIErrorStringFamily(c,init,q.source,q.code,q.payload,site,
			append([]nativeCLIErrorStringRow(nil),q.inputs[i]...))
	}
	return false
}

// Final observer gate used by F's existing same Writer formatter. The
// original nonnil guards are separately proved for all three sites.
func (q *nativeCLIErrorStringReady) ownsCLIErrorString(c *Compiler,p *Package,call *ast.CallExpr,arg ast.Expr)bool {
	if q==nil || c==nil || p==nil || q.payload==nil || q.payload.pkg!=p ||
		c.closedPackageInit!=q.init || !c.usesErrorValues() || !c.hasOrdinaryAnyDataRole(p) {return false}
	roles:=c.ordinaryAnyPayloadRoles(p.Type)
	return roles.bigInt==q.payload.roles.bigInt && roles.binary32==q.payload.roles.binary32 &&
		q.ownsPrepared(c,q.init,p,call,arg)
}
