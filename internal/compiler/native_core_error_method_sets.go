package compiler

import (
	"go/ast"
	"go/types"
)

// Distinct method-set questions asked by the actual unmodified VM and
// CLI. This table describes ONLY the complete known core pointer-error
// family; an external or CLI-local dynamic type is expressly unknown.
// In particular a successful ValueError membership query does not
// change the earlier Halt/Break escape arm, invoke the method, or
// justify replacing original pointer identity with a string.
type nativeCoreErrorMethodView uint8

const (
	nativeCoreErrorValueView nativeCoreErrorMethodView = iota+1
	nativeCoreErrorExitView
	nativeCoreErrorQueryView
	nativeCoreErrorJSONView
	nativeCoreErrorEmptyView
)

type nativeCoreErrorMethodViewSource struct {
	p *Package
	iface *types.Interface
	method *types.Func
	site ast.Node
}

type nativeCoreErrorMethodSets struct {
	domain *nativeCoreErrorDomainSource
	views map[nativeCoreErrorMethodView]nativeCoreErrorMethodViewSource
	known map[*types.Named]bool
	// A nil method for a known type means genuine non-membership; an
	// unlisted dynamic type cannot be answered by these maps.
	matches map[nativeCoreErrorMethodView]map[*types.Named]*types.Func
}

func nativeCoreErrorActualNode(p *Package, site ast.Node) bool {
	if p==nil || site==nil {
		return false
	}
	for _,file:=range p.Files {
		for n:=range ast.Preorder(file) {
			if n==site {
				return true
			}
		}
	}
	return false
}

func nativeCoreErrorViewFromAssertion(p *Package, at *ast.TypeAssertExpr, spelling string,
	results []types.Type) (nativeCoreErrorMethodViewSource,bool) {
	if p==nil || p.Info==nil || at==nil || at.Type==nil ||
		!nativeCoreErrorActualNode(p,at) || !goError(p.Info.TypeOf(at.X)) {
		return nativeCoreErrorMethodViewSource{},false
	}
	t:=p.Info.TypeOf(at.Type)
	if t==nil {
		return nativeCoreErrorMethodViewSource{},false
	}
	iface,_:=types.Unalias(t).Underlying().(*types.Interface)
	if iface==nil || iface.NumMethods()!=1 || !iface.IsMethodSet() {
		return nativeCoreErrorMethodViewSource{},false
	}
	method:=iface.Method(0)
	if method==nil || method.Name()!=spelling || !nativeVMTrySignature(method,nil,results) {
		return nativeCoreErrorMethodViewSource{},false
	}
	r,_:=p.Info.TypeOf(at).(*types.Tuple)
	if r==nil || r.Len()!=2 || !types.Identical(r.At(0).Type(),t) ||
		!types.Identical(r.At(1).Type(),types.Typ[types.Bool]) {
		return nativeCoreErrorMethodViewSource{},false
	}
	return nativeCoreErrorMethodViewSource{p,iface,method,at},true
}

// Source identities for Query/JSON are the exact E/D reroute assertions
// already proved in the real Compile failure branch. Exit/Empty are the
// exact F command-run pair, not freshly fabricated structural types.
// A final dynamic provider proof must attest these physical sites and
// all non-core producers separately before any runtime dispatch.
func prepareNativeCoreErrorMethodSets(domain *nativeCoreErrorDomainSource,
	query *nativeCLIQueryParseError, moduleJSON *nativeCLIModuleJSONReroute,
	exit,empty *ast.TypeAssertExpr,
	ownsExitPair func(*Package,*ast.TypeAssertExpr,*ast.TypeAssertExpr)bool) *nativeCoreErrorMethodSets {
	if domain==nil || domain.p==nil || domain.records==nil || domain.mixed==nil ||
		domain.mixed.valueArm==nil || domain.mixed.b.value==nil || domain.mixed.breakRole==nil ||
		domain.moduleQuery==nil || domain.moduleJSON==nil || ownsExitPair==nil ||
		query==nil || query.module==nil || query.module.source!=domain.moduleQuery ||
		moduleJSON==nil || moduleJSON.query==nil || moduleJSON.query.source!=query ||
		moduleJSON.input==nil || moduleJSON.input.source!=domain.moduleJSON ||
		query.p!=domain.mixed.cli || exit==nil || empty==nil || exit==empty {
		return nil
	}
	p,cli:=domain.p,domain.mixed.cli
	b:=domain.mixed.b
	if p.Info==nil || cli==nil || cli.Info==nil || !ownsExitPair(cli,exit,empty) ||
		!nativeCoreErrorActualNode(p,domain.mixed.valueArm) ||
		len(domain.mixed.valueArm.List)!=1 || !types.Identical(p.Info.TypeOf(domain.mixed.valueArm.List[0]),b.value) {
		return nil
	}
	value,_:=b.value.Underlying().(*types.Interface)
	if value==nil || value.NumMethods()!=2 || !value.IsMethodSet() {
		return nil
	}
	a:=types.Universe.Lookup("any").Type()
	errorType:=types.Universe.Lookup("error").Type()
	var valueMethod *types.Func
	var includesError bool
	for i:=0;i<value.NumMethods();i++ {
		m:=value.Method(i)
		switch m.Name() {
		case "Value":
			if !nativeVMTrySignature(m,nil,[]types.Type{a}) || valueMethod!=nil {
				return nil
			}
			valueMethod=m
		case "Error":
			includesError=nativeVMTrySignature(m,nil,[]types.Type{types.Typ[types.String]})
		default:
			return nil
		}
	}
	if valueMethod==nil || !includesError || !types.Implements(value,errorType.Underlying().(*types.Interface)) {
		return nil
	}
	q:=&nativeCoreErrorMethodSets{domain:domain,known:map[*types.Named]bool{},
		views:map[nativeCoreErrorMethodView]nativeCoreErrorMethodViewSource{
			nativeCoreErrorValueView:{p,value,valueMethod,domain.mixed.valueArm},
		},matches:map[nativeCoreErrorMethodView]map[*types.Named]*types.Func{}}
	str:=types.Typ[types.String]
	for _,row:=range []struct {
		kind nativeCoreErrorMethodView
		at *ast.TypeAssertExpr
		name string
		results []types.Type
	}{
		{nativeCoreErrorExitView,exit,"ExitCode",[]types.Type{types.Typ[types.Int]}},
		{nativeCoreErrorEmptyView,empty,"isEmptyError",nil},
		{nativeCoreErrorQueryView,query.fromMod.assert,"QueryParseError",[]types.Type{str,str,errorType}},
		{nativeCoreErrorJSONView,moduleJSON.assert,"JSONParseError",[]types.Type{str,str,errorType}},
	} {
		view,ok:=nativeCoreErrorViewFromAssertion(cli,row.at,row.name,row.results)
		if !ok {
			return nil
		}
		q.views[row.kind]=view
	}

	for n:=range domain.special {
		q.known[n]=true
	}
	for n:=range domain.records.records {
		if q.known[n] {
			return nil
		}
		q.known[n]=true
	}
	// Use the actual *types.Package identity for private empty-marker
	// membership. A method with the same spelling in another package
	// cannot implement that private interface.
	for kind,view:=range q.views {
		observers:=map[*types.Named]*types.Func{}
		q.matches[kind]=observers
		for n:=range q.known {
			ptr:=types.NewPointer(n)
			if !types.Implements(ptr,view.iface) {
				continue
			}
			sel:=types.NewMethodSet(ptr).Lookup(view.method.Pkg(),view.method.Name())
			if sel==nil || len(sel.Index())!=1 {
				return nil
			}
			method,_:=sel.Obj().(*types.Func)
			if method==nil || method.Pkg()!=p.Type {
				return nil
			}
			observers[n]=method
		}
	}
	// Exact method-object partition for the known original core family.
	// Its two Value members are not both catchable: the previously
	// checked combined Break/Halt arm has priority.
	vals:=q.matches[nativeCoreErrorValueView]
	exiters:=q.matches[nativeCoreErrorExitView]
	querys:=q.matches[nativeCoreErrorQueryView]
	jsons:=q.matches[nativeCoreErrorJSONView]
	br:=domain.mixed.breakRole
	breakCode:=types.NewMethodSet(types.NewPointer(br.nominal)).Lookup(p.Type,"ExitCode")
	if breakCode==nil || len(vals)!=2 || vals[b.exit]!=b.exitValue || vals[b.halt]!=b.haltValue ||
		len(exiters)!=3 || exiters[b.exit]!=b.exitCode || exiters[b.halt]!=b.haltCode ||
		exiters[br.nominal]!=breakCode.Obj() ||
		len(querys)!=1 || querys[domain.moduleQuery.named]!=domain.moduleQuery.view ||
		len(jsons)!=1 || jsons[domain.moduleJSON.named]!=domain.moduleJSON.view ||
		len(q.matches[nativeCoreErrorEmptyView])!=0 {
		return nil
	}
	return q
}

// Output is (actual method object, known family member). If known is
// false, the result cannot establish a negative interface assertion.
// A known typed nil has the SAME membership as a nonnil pointer;
// evaluating the returned method still needs the real nil/identity
// semantics of that particular nominal runtime owner.
func (q *nativeCoreErrorMethodSets) localMethod(p *Package,kind nativeCoreErrorMethodView,
	site ast.Node, t types.Type) (*types.Func,bool) {
	if q==nil || t==nil {
		return nil,false
	}
	view,ok:=q.views[kind]
	if !ok || p!=view.p || site!=view.site {
		return nil,false
	}
	ptr,_:=types.Unalias(t).(*types.Pointer)
	if ptr==nil {
		return nil,false
	}
	n,_:=types.Unalias(ptr.Elem()).(*types.Named)
	if n==nil || !q.known[n] {
		return nil,false
	}
	return q.matches[kind][n],true
}
