package compiler

import (
	"go/ast"
	"go/types"
)

// Source-equation least fixed point. A shared slot may occur under
// different type assertions or switch cases; marking the slot "seen"
// while traversing one branch discards another branch's valid dynamic
// types. Instead solve the per-slot union once, then apply each
// physical narrowing edge only to that edge's input. Unknown provider,
// recursive child and indirect-write terms remain explicit.
type nativeDataPendingKey struct {
	p *Package
	at ast.Node
	expr ast.Expr
	component int
	kind nativeDataTermKind
	slot *types.Var
	header ast.Expr
}

func nativeDataKey(t nativeDataTerm)nativeDataPendingKey {
	return nativeDataPendingKey{t.p,t.at,t.expr,t.component,t.kind,t.slot,t.header}
}

func mergeNativeDataFamily(dst *nativeDataFamilySummary,src nativeDataFamilySummary)bool {
	changed:=false
	if src.nilValue && !dst.nilValue {dst.nilValue=true;changed=true}
	if src.filteredBottom && !dst.filteredBottom {dst.filteredBottom=true;changed=true}
	for _,t:=range src.types {
		seen:=false
		for _,old:=range dst.types {if types.Identical(t,old) {seen=true;break}}
		if !seen {dst.types=append(dst.types,t);changed=true}
	}
	known:=make(map[nativeDataPendingKey]bool,len(dst.pending)+len(src.pending))
	for _,t:=range dst.pending {known[nativeDataKey(t)]=true}
	for _,t:=range src.pending {
		key:=nativeDataKey(t)
		if !known[key] {known[key]=true;dst.pending=append(dst.pending,t);changed=true}
	}
	return changed
}

func nativeDataMatches(t,want types.Type)bool {
	if t==nil || want==nil {return false}
	if iface,yes:=types.Unalias(want).Underlying().(*types.Interface);yes {
		return types.Implements(t,iface)
	}
	return types.Identical(t,want)
}

// Actual Go type switch precedence: ordered earlier cases exclude their
// matching concrete/interface dynamic types; default excludes all explicit
// cases. A failed comma-ok type assertion alone may manufacture a true nil.
// A typed nil pointer remains its concrete pointer type here and is a
// separate runtime producer obligation.
func filterNativeDataFamily(src nativeDataFamilySummary,t nativeDataTerm)nativeDataFamilySummary {
	out:=nativeDataFamilySummary{nilValue:t.mayNil || src.nilValue && t.narrowNil}
	for _,typ:=range src.types {
		allowed:=t.narrowAll
		for _,want:=range t.narrow {allowed=allowed || nativeDataMatches(typ,want)}
		for _,want:=range t.exclude {
			if nativeDataMatches(typ,want) {allowed=false;break}
		}
		if allowed && typ!=nil {
			mergeNativeDataFamily(&out,nativeDataFamilySummary{types:[]types.Type{typ}})
		}
	}
	// Do not erroneously eliminate an unknown foreign/dynamic child
	// because today none of the known types satisfy this guard.
	if len(src.pending)!=0 {
		mergeNativeDataFamily(&out,nativeDataFamilySummary{pending:src.pending})
		mergeNativeDataFamily(&out,nativeDataFamilySummary{pending:[]nativeDataTerm{t}})
	} else if len(out.types)==0 && !out.nilValue &&
		(len(src.types)!=0 || src.nilValue || src.filteredBottom) {
		// A real known source fully rejected by this guard is different
		// from an unseeded recursive slot. Retain the actual bottom
		// witness even if a later equation grows other useful members.
		out.filteredBottom=true
	}
	return out
}

type nativeDataEquationSolver struct {
	graph *nativeDataResultGraph
	code *nativeVMCodeDataOrigins
	ingress *nativeDataIngressSeeds
	// Source discovery is root-reachable. Reverse edges schedule only
	// dependents of a growing family, not unrelated package functions.
	order []*types.Var
	known map[*types.Var]bool
	dependents map[*types.Var][]*types.Var
	reverseSeen map[[2]*types.Var]bool
	states map[*types.Var]nativeDataFamilySummary
}

func solveNativeDataFamilies(q *nativeDataResultGraph,code *nativeVMCodeDataOrigins,
	roots []nativeDataTerm)nativeDataFamilySummary {
	return solveNativeDataFamiliesWithIngress(q,code,nil,roots)
}

func solveNativeDataFamiliesWithIngress(q *nativeDataResultGraph,code *nativeVMCodeDataOrigins,
	ingress *nativeDataIngressSeeds,roots []nativeDataTerm)nativeDataFamilySummary {
	if q==nil {return nativeDataFamilySummary{}}
	if code!=nil && (code.data!=q || code.words==nil || code.words.payload==nil) {
		return nativeDataFamilySummary{pending:append([]nativeDataTerm(nil),roots...)}
	}
	if ingress!=nil && (ingress.data!=q || ingress.code!=code) {
		return nativeDataFamilySummary{pending:append([]nativeDataTerm(nil),roots...)}
	}
	s:=&nativeDataEquationSolver{graph:q,code:code,ingress:ingress,known:map[*types.Var]bool{},
		dependents:map[*types.Var][]*types.Var{},reverseSeen:map[[2]*types.Var]bool{},states:map[*types.Var]nativeDataFamilySummary{}}
	s.discover(roots,nil)
	for i:=0;i<len(s.order);i++ {
		v:=s.order[i]
		s.discover(q.slot[v],v)
	}
	work:=append([]*types.Var(nil),s.order...)
	inQueue:=make(map[*types.Var]bool,len(work))
	for _,v:=range work {inQueue[v]=true}
	// Positive monotone unions and fixed type-membership filters have
	// a finite lattice of actual concrete types, nil and physical
	// unresolved terms. A work item is repeated only after a real
	// dependency gained a member.
	for len(work)>0 {
		v:=work[len(work)-1]
		work=work[:len(work)-1]
		inQueue[v]=false
		previous:=s.states[v]
		incoming:=s.eval(q.slot[v])
		if !mergeNativeDataFamily(&previous,incoming) {continue}
		s.states[v]=previous
		for _,dep:=range s.dependents[v] {
			if !inQueue[dep] {inQueue[dep]=true;work=append(work,dep)}
		}
	}
	out:=s.eval(roots)
	if len(out.types)==0 && !out.nilValue && len(out.pending)==0 && !out.filteredBottom {
		out.pending=append(out.pending,roots...) // no unsupported empty-cycle claim
	}
	return out
}

func (s *nativeDataEquationSolver) narrowInput(t nativeDataTerm)(nativeDataTerm,bool) {
	if t.p==nil || t.p.Info==nil || t.expr==nil {return nativeDataTerm{},false}
	ty:=t.p.Info.TypeOf(t.expr)
	if ty==nil {return nativeDataTerm{},false}
	next:=s.graph.term(t.p,t.at,t.expr,ty,-1)
	// A recursive syntactic assertion must move to its actual input,
	// not return another edge to the same expression.
	if next.kind==nativeDataNarrow && next.expr==t.expr {return nativeDataTerm{},false}
	return next,true
}

func (s *nativeDataEquationSolver) projected(t nativeDataTerm)([]nativeDataTerm,bool,bool) {
	if s.code==nil || t.kind!=nativeDataSlot || t.slot!=s.code.words.payload {return nil,false,false}
	next,ok:=s.code.projectTerm(t)
	return next,ok,true
}

func (s *nativeDataEquationSolver) discover(terms []nativeDataTerm,owner *types.Var) {
	for _,t:=range terms {
		if _,ok:=s.ingress.knownTerm(t);ok || s.ingress.internalModuleTerm(t) {continue}
		switch t.kind {
		case nativeDataSlot:
			if next,ok,code:=s.projected(t);code {
				if ok {s.discover(next,owner)}
				continue
			}
			v:=t.slot
			if v==nil || len(s.graph.slot[v])==0 {continue}
			if !s.known[v] {s.known[v]=true;s.order=append(s.order,v)}
			if owner!=nil {
				key:=[2]*types.Var{v,owner}
				if !s.reverseSeen[key] {
					s.reverseSeen[key]=true
					s.dependents[v]=append(s.dependents[v],owner)
				}
			}
		case nativeDataNarrow:
			if next,ok:=s.narrowInput(t);ok {s.discover([]nativeDataTerm{next},owner)}
		}
	}
}

func (s *nativeDataEquationSolver) eval(terms []nativeDataTerm)nativeDataFamilySummary {
	var out nativeDataFamilySummary
	for _,t:=range terms {
		if known,ok:=s.ingress.knownTerm(t);ok {
			mergeNativeDataFamily(&out,known);continue
		}
		if s.ingress.internalModuleTerm(t) {
			mergeNativeDataFamily(&out,nativeDataFamilySummary{pending:[]nativeDataTerm{t}});continue
		}
		a:=nativeDataFamilySummary{}
		switch t.kind {
		case nativeDataConcrete:
			if t.t==nil || nativeDataInterface(t.t) {a.pending=[]nativeDataTerm{t}} else {a.types=[]types.Type{t.t}}
		case nativeDataNil:
			a.nilValue=true
		case nativeDataSlot:
			if next,ok,code:=s.projected(t);code {
				if ok {a=s.eval(next)} else {a.pending=[]nativeDataTerm{t}}
			} else if t.slot==nil || len(s.graph.slot[t.slot])==0 {
				a.pending=[]nativeDataTerm{t}
			} else {
				a=s.states[t.slot]
			}
		case nativeDataNarrow:
			if next,ok:=s.narrowInput(t);ok {
				a=filterNativeDataFamily(s.eval([]nativeDataTerm{next}),t)
			} else {
				a.pending=[]nativeDataTerm{t}
				a.nilValue=t.mayNil
			}
		default:
			// Callbacks, pointer aliases and the actual recursively
			// read collection headers still need real source owners.
			a.pending=[]nativeDataTerm{t}
			a.nilValue=t.mayNil
		}
		mergeNativeDataFamily(&out,a)
	}
	return out
}
