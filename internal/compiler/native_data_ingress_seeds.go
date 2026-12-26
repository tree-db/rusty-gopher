package compiler

import (
	"go/ast"
	"go/types"
)

// Join actual already-prepared source families to their physical seed
// terms. This does not confer ordinary Data permission to the common
// stack parameter, a similarly typed map or any other return. Each
// absent authority leaves the original unresolved source equation.
type nativeDataIngressKey struct {
	p *Package
	at ast.Node
	expr ast.Expr
	component int
}
type nativeDataIngressSeeds struct {
	data *nativeDataResultGraph
	code *nativeVMCodeDataOrigins
	entry *nativeVMInitialDataFamily
	module *nativeJSONModuleValueHandoff
	scope *nativeJSONModuleScopeStoreEffects
	bySite map[nativeDataIngressKey]nativeDataFamilySummary
	moduleChild map[*ast.CompositeLit]nativeDataFamilySummary
}

func prepareNativeDataIngressSeeds(data *nativeDataResultGraph,code *nativeVMCodeDataOrigins)*nativeDataIngressSeeds {
	if data==nil || data.collections==nil || code==nil || code.data!=data || code.words==nil {
		return nil
	}
	return &nativeDataIngressSeeds{data:data,code:code,bySite:map[nativeDataIngressKey]nativeDataFamilySummary{},
		moduleChild:map[*ast.CompositeLit]nativeDataFamilySummary{}}
}
func(q *nativeDataIngressSeeds) copy()*nativeDataIngressSeeds {
	r:=*q
	r.bySite=map[nativeDataIngressKey]nativeDataFamilySummary{}
	for k,v:=range q.bySite {r.bySite[k]=v}
	r.moduleChild=map[*ast.CompositeLit]nativeDataFamilySummary{}
	for k,v:=range q.moduleChild {r.moduleChild[k]=v}
	return &r
}
func nativeDataConcreteFamily(ts []types.Type,nilOK bool)(nativeDataFamilySummary,bool) {
	var out nativeDataFamilySummary
	out.nilValue=nilOK
	for _,t:=range ts {
		if t==nil || nativeDataInterface(t) {return nativeDataFamilySummary{},false}
		out.types=nativeVMAppendFamilyType(out.types,t)
	}
	return out,len(out.types)!=0 || out.nilValue
}

func(q *nativeDataIngressSeeds) withEntry(entry *nativeVMInitialDataFamily)*nativeDataIngressSeeds {
	if q==nil || q.entry!=nil || q.code==nil || q.code.words==nil ||
		entry==nil || entry.entry==nil || entry.entry.owner==nil || entry.entry.owner.source==nil ||
		entry.entry.c!=q.data.collections.c || entry.entry.init!=q.data.collections.init ||
		entry.entry.owner.source.p!=q.code.words.pkg || entry.input==nil ||
		entry.args==nil || entry.args.core==nil || entry.entry.owner.ingress!=entry.args.core {
		return nil
	}
	p:=q.code.words.pkg
	r:=q.copy()
	s:=entry.entry.owner.source
	for _,site:=range []struct{stmt *ast.ExprStmt; arg ast.Expr}{{s.first,s.firstX},{s.arg,s.argX}} {
		if site.stmt==nil || site.arg==nil {return nil}
		call,_:=ast.Unparen(site.stmt.X).(*ast.CallExpr)
		if call==nil || len(call.Args)!=1 || call.Args[0]!=site.arg || call.Ellipsis.IsValid() ||
			ordinaryVMCallDirectMethod(p.Info,call)!=q.code.push {return nil}
		actual:=q.data.calls[call]
		if actual==nil || actual.fn!=q.code.push || actual.sig.Params().Len()!=1 {return nil}
		f,ok:=entry.atPush(p,site.stmt)
		if !ok {return nil}
		family,ok:=nativeDataConcreteFamily(f.types,f.nilOK)
		if !ok {return nil}
		// Confirm the existing source equation contains this very call
		// argument; a by-spelling AST match cannot create a new edge.
		found:=false
		for _,term:=range q.data.slot[actual.sig.Params().At(0)] {
			if term.p==p && term.at==call && term.expr==site.arg && term.component==-1 {found=true}
		}
		k:=nativeDataIngressKey{p,call,site.arg,-1}
		if _,exists:=r.bySite[k];!found || exists {return nil}
		r.bySite[k]=family
	}
	r.entry=entry
	return r
}

func(q *nativeDataIngressSeeds) withModule(module *nativeJSONModuleValueHandoff,
	scope *nativeJSONModuleScopeStoreEffects)*nativeDataIngressSeeds {
	if q==nil || q.module!=nil || q.code==nil || module==nil || scope==nil ||
		module.code!=q.code || scope.handoff!=module || module.loader==nil ||
		module.loader.core!=q.code.words.pkg || module.normalizer==nil || module.ports==nil {
		return nil
	}
	p:=q.code.words.pkg
	r:=q.copy()
	for i,lit:=range module.seeds {
		v:=module.seedValues[i]
		if lit==nil || v==nil {return nil}
		var term *nativeDataTerm
		for j:=range q.code.seed {
			t:=&q.code.seed[j]
			if t.p==p && t.at==lit && t.expr==v {
				if term!=nil || t.component!=-1 {return nil}
				term=t
			}
		}
		root,children,childMayNil,ok:=module.seedFamily(p,lit,v,scope)
		if term==nil || !ok || !types.Identical(root,types.NewSlice(types.Universe.Lookup("any").Type())) {return nil}
		child,ok:=nativeDataConcreteFamily(children,childMayNil)
		if !ok {return nil}
		k:=nativeDataIngressKey{p,lit,v,-1}
		if _,exists:=r.bySite[k];exists {return nil}
		r.bySite[k]=nativeDataFamilySummary{types:[]types.Type{root}}
		r.moduleChild[lit]=child
	}
	if len(r.moduleChild)!=2 {return nil}
	r.module,r.scope=module,scope
	return r
}

func(q *nativeDataIngressSeeds) knownTerm(term nativeDataTerm)(nativeDataFamilySummary,bool) {
	if q==nil {return nativeDataFamilySummary{},false}
	f,ok:=q.bySite[nativeDataIngressKey{term.p,term.at,term.expr,term.component}]
	return f,ok
}

// ModuleLoader is a closed INTERNAL nominal empty interface. Do not
// union its concrete loader pointer into a user ordinary Data family.
// If it ever appears on a user data equation, keep that physical edge
// unresolved for the actual disjoint-interface transport owner.
func(q *nativeDataIngressSeeds) internalModuleTerm(t nativeDataTerm)bool {
	return q!=nil && q.module!=nil && q.module.loader!=nil &&
		t.slot!=nil && types.Identical(t.slot.Type(),q.module.loader.bind.loader)
}

func(q *nativeDataIngressSeeds) moduleChildren(p *Package,lit *ast.CompositeLit)(nativeDataFamilySummary,bool) {
	if q==nil || q.module==nil || q.scope==nil || p!=q.code.words.pkg {return nativeDataFamilySummary{},false}
	f,ok:=q.moduleChild[lit]
	if !ok {return nativeDataFamilySummary{},false}
	f.types=append([]types.Type(nil),f.types...)
	return f,true
}
