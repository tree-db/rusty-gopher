package compiler

import (
	"go/ast"
	"go/types"
)

// The two exposed zero-size error paths now reach the actual original
// CLI consumers without pretending that a valid cardinality or live
// input always makes their original branches unreachable. This is the
// source partition only: the final selected provider/observer graph,
// including no indirect invocation or identity observation, is still
// required before any zero-size nominal runtime representation.
type nativeCoreZeroErrorSourceClosure struct {
	zero *nativeCoreZeroIdentitySource
	time *nativeCoreTimeErrorCauseSource
	iter *nativeCoreZeroIterSources
	denied *nativeCoreDeniedCompileRelay
	transfers *nativeCoreErrorTransferSources
	process *nativeCLIProcessSource
	print *nativeCLIPrintSource
	exit *nativeCLIExitSource
	// These are actual physical direct references in selected source,
	// not a library API or proof of arbitrary method-value absence.
	runSites map[*ast.CallExpr]*types.Func
}

func prepareNativeCoreZeroErrorSourceClosure(zero *nativeCoreZeroIdentitySource,
	time *nativeCoreTimeErrorCauseSource, iter *nativeCoreZeroIterSources,
	denied *nativeCoreDeniedCompileRelay, transfers *nativeCoreErrorTransferSources,
	process *nativeCLIProcessSource, print *nativeCLIPrintSource,
	exit *nativeCLIExitSource) *nativeCoreZeroErrorSourceClosure {
	if zero==nil || zero.core==nil || zero.core.mixed==nil || zero.core.records==nil ||
		time==nil || time.zero!=zero || iter==nil || iter.zero!=zero || iter.unit==nil ||
		iter.unit.pull==nil || iter.args==nil || iter.args.source==nil || iter.arity==nil ||
		denied==nil || denied.zero!=zero || denied.iter!=iter || denied.methods==nil ||
		denied.methods.domain!=zero.core || denied.cli==nil || denied.cli.named==nil ||
		denied.birth==nil || iter.arity.owner==nil ||
		transfers==nil || transfers.domain!=zero.core ||
		process==nil || print==nil || exit==nil || exit.process!=process {
		return nil
	}
	p,cp:=zero.core.p,zero.core.mixed.cli
	args:=iter.args.source
	if p==nil || cp==nil || cp.Info==nil || process.pkg!=cp || print.pkg!=cp ||
		args.p!=cp || process.ops.run!=args.coreRun || process.run!=args.codeRun ||
		process.ops.args!=args.values || process.print==nil ||
		process.ops.print!=print.method || len(process.print.Args)!=1 ||
		ast.Unparen(process.print.Args[0])!=process.run ||
		print.next==nil || print.errorValue==nil || print.ops.next!=iter.unit.pull.next ||
		!iter.unit.pull.calls[print.next] || transfers.cli[print.errorValue]!=print.decl {
		return nil
	}
	// The genuine Halt pointer assertion is the earlier distinguished
	// outcome. Neither zero-size error can match it. The original
	// non-Halt diagnostic and emptyError wrap stay owned by F.
	if process.haltError==nil || !types.Identical(cp.Info.TypeOf(process.haltError.Type),
		types.NewPointer(zero.core.mixed.b.halt)) ||
		process.printedError==nil || process.formats[1]==nil || process.ops.printed==nil ||
		exit.marker==nil || exit.code==nil || exit.causeCode==nil || exit.causeStatus==nil ||
		exit.silentType==nil || exit.statusType==nil || exit.statusMethod==nil || exit.fallback==nil {
		return nil
	}
	views:=denied.methods.views
	if views[nativeCoreErrorExitView].site!=exit.code ||
		views[nativeCoreErrorEmptyView].site!=exit.marker ||
		!types.Identical(views[nativeCoreErrorExitView].iface,exit.statusType) ||
		!types.Identical(views[nativeCoreErrorEmptyView].iface,exit.silentType) {
		return nil
	}
	// The causeStatus assertion is the independently checked same
	// ExitCode method-set, on the actual private emptyError field.
	// A too-many-values error has no ExitCode, so this original
	// branch uses its fallback, not a synthetic successful code.
	cause,yes:=nativeCoreErrorViewFromAssertion(cp,exit.causeCode,"ExitCode",[]types.Type{types.Typ[types.Int]})
	if !yes || !types.Identical(cause.iface,exit.statusType) ||
		types.Implements(types.NewPointer(iter.arity.owner.named),cause.iface) {
		return nil
	}
	// The input-denied compile failure is a distinct *compileError.
	// Preserve its actual original status method and lack of a
	// duplicate-print marker, rather than inheriting the inner cause.
	wrapped:=types.NewPointer(denied.cli.named)
	member:=types.NewMethodSet(wrapped).Lookup(exit.statusMethod.Pkg(),exit.statusMethod.Name())
	if member==nil || member.Obj()!=denied.cli.exitFn ||
		!types.Implements(wrapped,exit.statusType) || types.Implements(wrapped,exit.silentType) {
		return nil
	}

	// Every source birth of the exact local zero-size family must be
	// accounted for once. No fallback Eq, fabricated zerobase, or
	// blanket proof for zero-sized pointers is supplied.
	for addr,site:=range zero.exposed {
		if addr==nil || site==nil || site.owner==nil || !site.owner.zero {
			return nil
		}
		n:=0
		if time.births[addr]==site {
			n++
		}
		if iter.arity==site {
			n++
		}
		if denied.birth==site {
			n++
		}
		if n!=1 {
			return nil
		}
		for _,kind:=range []nativeCoreErrorMethodView{nativeCoreErrorValueView,nativeCoreErrorExitView,nativeCoreErrorQueryView,nativeCoreErrorJSONView} {
			view:=views[kind]
			m,known:=denied.methods.localMethod(view.p,kind,view.site,types.NewPointer(site.owner.named))
			if !known || m!=nil {
				return nil
			}
		}
	}
	if zero.exposed[iter.arity.ptr]!=iter.arity || zero.exposed[denied.birth.ptr]!=denied.birth ||
		len(zero.exposed)!=len(time.births)+2 || len(zero.causes)==0 {
		return nil
	}

	// Complete direct method-value reference census in the same typed
	// production order. Query's public convenience Run is retained,
	// not dropped; there is no independent selected caller of it.
	// The selected provider graph later proves absence of indirect
	// method-transport routes. A source-only merkle/census cannot.
	refs:=nativeCoreCompileErrorRefs(denied.order)
	if refs==nil || iter.queryRun==nil || iter.queryContext==nil ||
		iter.ingress==nil || iter.ingress.method==nil || args.coreRun==nil {
		return nil
	}
	expected:=map[*types.Func]map[*ast.CallExpr]*Package{
		args.coreRun:{args.codeRun:cp},
		iter.ingress.method:{iter.codeForward:p,iter.queryCode:p},
		iter.queryContext:{iter.queryForward:p},
		iter.queryRun:{},
	}
	q:=&nativeCoreZeroErrorSourceClosure{zero:zero,time:time,iter:iter,denied:denied,
		transfers:transfers,process:process,print:print,exit:exit,runSites:map[*ast.CallExpr]*types.Func{}}
	for fn,calls:=range expected {
		if fn==nil || len(refs[fn])!=len(calls) {
			return nil
		}
		for _,ref:=range refs[fn] {
			call,_:=ref.direct(fn)
			if call==nil || calls[call]!=ref.p || q.runSites[call]!=nil {
				return nil
			}
			q.runSites[call]=fn
			delete(calls,call)
		}
		if len(calls)!=0 {
			return nil
		}
	}
	return q
}

func (q *nativeCoreZeroErrorSourceClosure) ownsRunSource(p *Package, call *ast.CallExpr,
	fn *types.Func) bool {
	return q!=nil && q.iter!=nil && q.iter.unit!=nil && q.process!=nil &&
		p!=nil && call!=nil && fn!=nil && q.runSites[call]==fn &&
		(p==q.iter.unit.p || p==q.process.pkg) && nativeCoreErrorActualNode(p,call)
}

// This receipt is an original separated provider/observer boundary,
// not a bool that can be substituted for readiness of the actual
// closed command. The actual prepared D print recipient, F process
// and exit authority, normalized ingress/variables/retained option,
// all raw error relays, and no foreign identity route are required by
// the final coordinator. No zero-size representation is installed.
func (q *nativeCoreZeroErrorSourceClosure) ownsPreparedCLIReceivers(c *Compiler,
	init *closedPackageInitPlan, io *preparedNativeCommandIOCommit,
	input *nativeCLIInputOptionReady, vars *nativeCLIArgumentVariablesReady,
	printer *preparedNativeCLIPrint, compiled *nativeCLICompileErrorReady,
) bool {
	if q==nil || q.denied==nil || q.iter==nil || q.iter.args==nil || q.iter.unit==nil ||
		q.process==nil || q.print==nil || c==nil || init==nil || io==nil || c.closedPackageInit!=init || io.init!=init ||
		input==nil || input.source!=q.denied.input || !input.active(c) || input.init!=init ||
		vars==nil || vars.owner!=q.iter.args || vars.restore==nil || vars.restore.c!=c || vars.restore.init!=init ||
		printer==nil || printer.source!=q.print || printer.io!=io ||
		compiled==nil || compiled.source!=q.denied.cli || !compiled.active(c) ||
		c.ordinaryOwnedPull!=q.iter.unit.pull {
		return false
	}
	return printer.ownsCall(c,init,q.process.pkg,q.process.print,q.process.ops.print) &&
		vars.ownsVariables(q.process.pkg,q.iter.args.source.withVars,q.process.run,
			q.iter.args.source.names,q.iter.args.source.values)
}
