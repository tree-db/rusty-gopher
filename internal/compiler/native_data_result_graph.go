package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

// Source equations for interface results and slots in the actual
// selected command. Concrete types are retained even if the ordinary
// ABI does not support them. Unknown providers, aliased writes and
// callback entry arguments remain explicit, never the empty set.
type nativeDataTermKind uint8

const (
	nativeDataConcrete nativeDataTermKind=iota+1
	nativeDataNil
	nativeDataSlot
	nativeDataChild
	nativeDataCallbackInput
	nativeDataForeign
	nativeDataAddress
	nativeDataNarrow
)

type nativeDataTerm struct {
	p *Package
	at ast.Node
	expr ast.Expr
	component int
	kind nativeDataTermKind
	t types.Type
	slot *types.Var
	header ast.Expr
	mayNil bool
	// The original typed assertion/switch may narrow an interface.
	// This is a proof obligation, not an invented concrete value.
	narrow []types.Type
	exclude []types.Type
	narrowAll bool
	narrowNil bool
}

type nativeDataFunctionSource struct {
	p *Package
	decl ast.Node
	body *ast.BlockStmt
	sig *types.Signature
	fn *types.Func
	lit *ast.FuncLit
}

type nativeDataResultGraph struct {
	collections *nativeRecursiveCollectionSource
	fn map[*types.Func]*nativeDataFunctionSource
	literals map[*ast.FuncLit]*nativeDataFunctionSource
	slot map[*types.Var][]nativeDataTerm
	calls map[*ast.CallExpr]*nativeDataFunctionSource
	// Indirect *Any stores can affect a slot with no direct assignment.
	// The actual owner must bind them to their precise alias set.
	indirectWrites []nativeDataTerm
}

func nativeDataInterface(t types.Type)bool {
	if t==nil {
		return false
	}
	_,ok:=types.Unalias(t).Underlying().(*types.Interface)
	return ok
}

func prepareNativeDataResultGraph(src *nativeRecursiveCollectionSource)*nativeDataResultGraph {
	if src==nil || src.c==nil || src.init==nil || len(src.order)==0 {
		return nil
	}
	q:=&nativeDataResultGraph{collections:src,fn:map[*types.Func]*nativeDataFunctionSource{},
		literals:map[*ast.FuncLit]*nativeDataFunctionSource{},slot:map[*types.Var][]nativeDataTerm{},
		calls:map[*ast.CallExpr]*nativeDataFunctionSource{}}
	for _,p:=range src.order {
		for _,f:=range p.Files {
			for node:=range ast.Preorder(f) {
				var d *nativeDataFunctionSource
				switch n:=node.(type) {
				case *ast.FuncDecl:
					fn,_:=p.Info.Defs[n.Name].(*types.Func)
					if fn==nil || n.Body==nil {
						return nil
					}
					sig,_:=fn.Type().(*types.Signature)
					if sig==nil || q.fn[fn]!=nil {
						return nil
					}
					d=&nativeDataFunctionSource{p:p,decl:n,body:n.Body,sig:sig,fn:fn}
					q.fn[fn]=d
				case *ast.FuncLit:
					sig,_:=p.Info.TypeOf(n).(*types.Signature)
					if sig==nil || n.Body==nil || q.literals[n]!=nil {
						return nil
					}
					d=&nativeDataFunctionSource{p:p,decl:n,body:n.Body,sig:sig,lit:n}
					q.literals[n]=d
				}
				if d!=nil {
					for i:=0;i<d.sig.Results().Len();i++ {
						v:=d.sig.Results().At(i)
						if nativeDataInterface(v.Type()) && v.Name()!="" && v.Name()!="_" {
							q.add(v,nativeDataTerm{p:p,at:d.decl,component:i,kind:nativeDataNil})
						}
					}
				}
			}
		}
	}
	// All direct call arguments, even from a nested literal, are
	// entered before examining retained function-valued uses.
	for _,p:=range src.order {
		for _,f:=range p.Files {
			par:=parentNodes(f)
			for node:=range ast.Preorder(f) {
				switch n:=node.(type) {
				case *ast.AssignStmt:
					if !q.assignment(p,n) {
						return nil
					}
				case *ast.ValueSpec:
					if !q.declaration(p,n) {
						return nil
					}
				case *ast.ReturnStmt:
					if !q.result(p,par,n) {
						return nil
					}
				case *ast.CompositeLit:
					if !q.record(p,n) {
						return nil
					}
				case *ast.CallExpr:
					if !q.directCall(p,n) {
						return nil
					}
				case *ast.RangeStmt:
					q.rangeSlots(p,n)
				case *ast.TypeSwitchStmt:
					if !q.switchSlots(p,n) {
						return nil
					}
				case *ast.UnaryExpr:
					if n.Op==token.AND {
						if v:=q.slotObject(p,n.X);v!=nil && nativeDataInterface(v.Type()) {
							q.add(v,nativeDataTerm{p:p,at:n,expr:n.X,component:-1,kind:nativeDataAddress,slot:v})
						}
					}
				}
			}
		}
	}
	q.closeDirectEntries()
	return q
}

func (q *nativeDataResultGraph) add(v *types.Var,t nativeDataTerm) {
	if v==nil || !nativeDataInterface(v.Type()) {
		return
	}
	q.slot[v]=append(q.slot[v],t)
}

func (q *nativeDataResultGraph) slotObject(p *Package,expr ast.Expr)*types.Var {
	switch n:=ast.Unparen(expr).(type) {
	case *ast.Ident:
		v,_:=p.Info.ObjectOf(n).(*types.Var)
		return v
	case *ast.SelectorExpr:
		if sel:=p.Info.Selections[n];sel!=nil && sel.Kind()==types.FieldVal {
			v,_:=sel.Obj().(*types.Var)
			return v
		}
		v,_:=p.Info.Uses[n.Sel].(*types.Var)
		return v
	}
	return nil
}

func (q *nativeDataResultGraph) target(p *Package,call *ast.CallExpr)(*nativeDataFunctionSource,int) {
	if call==nil || p.Info.Types[call.Fun].IsType() {
		return nil,0
	}
	switch n:=ast.Unparen(call.Fun).(type) {
	case *ast.FuncLit:
		return q.literals[n],0
	case *ast.Ident:
		f,_:=p.Info.Uses[n].(*types.Func)
		if d:=q.fn[f];d!=nil && d.sig.TypeParams().Len()==0 {
			return d,0
		}
	case *ast.SelectorExpr:
		if sel:=p.Info.Selections[n];sel!=nil {
			fn,_:=sel.Obj().(*types.Func)
			d:=q.fn[fn]
			if d==nil || sel.Kind()!=types.MethodVal && sel.Kind()!=types.MethodExpr ||
				d.sig.Recv()==nil || d.sig.TypeParams().Len()!=0 || d.sig.RecvTypeParams().Len()!=0 ||
				nativeDataInterface(sel.Recv()) {
				return nil,0
			}
			if sel.Kind()==types.MethodExpr {
				return d,1
			}
			return d,0
		}
		fn,_:=p.Info.Uses[n.Sel].(*types.Func)
		if d:=q.fn[fn];d!=nil && d.sig.TypeParams().Len()==0 {
			return d,0
		}
	}
	return nil,0
}

// Read the type of the exact component; do not classify a tuple itself
// as a dynamic payload. Nonempty interfaces still need their concrete
// producer, including typed-nil pointer distinct from nil interface.
func (q *nativeDataResultGraph) term(p *Package,at ast.Node,x ast.Expr,t types.Type,component int)nativeDataTerm {
	r:=nativeDataTerm{p:p,at:at,expr:x,component:component,t:t,kind:nativeDataForeign}
	if t==types.Typ[types.UntypedNil] {
		r.kind=nativeDataNil
		return r
	}
	if t==nil || x==nil {
		return r
	}
	if !nativeDataInterface(t) {
		r.kind,r.t=nativeDataConcrete,types.Default(t)
		return r
	}
	switch n:=ast.Unparen(x).(type) {
	case *ast.Ident,*ast.SelectorExpr:
		if component<0 {
			if v:=q.slotObject(p,x);v!=nil && nativeDataInterface(v.Type()) {
				r.kind,r.slot=nativeDataSlot,v
			}
		}
	case *ast.IndexExpr:
		if component<0 || component==0 {
			if h,yes:=q.collections.headers[n.X];yes && (h.kind==nativeRecursiveArray || h.kind==nativeRecursiveObject) &&
				!h.named {
				// A comma-ok absent lookup also returns a nil Any.
				// Add that alternate nil separately in the solver.
				r.kind,r.header=nativeDataChild,n.X
				r.mayNil=h.kind==nativeRecursiveObject
			}
		}
	case *ast.TypeAssertExpr:
		if n.Type!=nil && nativeDataInterface(p.Info.TypeOf(n.Type)) {
			r.kind,r.narrow=nativeDataNarrow,[]types.Type{p.Info.TypeOf(n.Type)}
			r.expr=n.X
			// A failed comma-ok assertion to an interface yields its
			// true nil zero value. A panicking one-result assertion
			// has no failed normal result.
			_,r.mayNil=p.Info.TypeOf(n).(*types.Tuple)
		}
	case *ast.CallExpr:
		if p.Info.Types[n.Fun].IsType() {
			if len(n.Args)==1 && !n.Ellipsis.IsValid() && exactRecursiveEmptyInterface(t) {
				return q.term(p,at,n.Args[0],p.Info.TypeOf(n.Args[0]),-1)
			}
			break
		}
		if d,_:=q.target(p,n);d!=nil {
			i:=component
			if i<0 {
				i=0
			}
			if i<d.sig.Results().Len() {
				r.kind,r.slot=nativeDataSlot,d.sig.Results().At(i)
			}
		}
	}
	return r
}

func nativeDataRHS(info *types.Info,values []ast.Expr,count,i int)(ast.Expr,types.Type,int,bool) {
	if len(values)==count {
		x:=values[i]
		return x,info.TypeOf(x),-1,info.TypeOf(x)!=nil
	}
	if len(values)==1 {
		x:=values[0]
		if t,yes:=info.TypeOf(x).(*types.Tuple);yes && t.Len()==count {
			return x,t.At(i).Type(),i,true
		}
	}
	return nil,nil,0,false
}

func (q *nativeDataResultGraph) declaration(p *Package,n *ast.ValueSpec)bool {
	for i,id:=range n.Names {
		v,_:=p.Info.Defs[id].(*types.Var)
		if v==nil || !nativeDataInterface(v.Type()) {
			continue
		}
		if len(n.Values)==0 {
			q.add(v,nativeDataTerm{p:p,at:n,component:i,kind:nativeDataNil})
			continue
		}
		x,t,j,ok:=nativeDataRHS(p.Info,n.Values,len(n.Names),i)
		if !ok {
			return false
		}
		q.add(v,q.term(p,n,x,t,j))
	}
	return true
}

func (q *nativeDataResultGraph) assignment(p *Package,n *ast.AssignStmt)bool {
	for i,x:=range n.Lhs {
		if id,yes:=ast.Unparen(x).(*ast.Ident);yes && id.Name=="_" {
			continue
		}
		if !nativeDataInterface(p.Info.TypeOf(x)) {
			continue
		}
		if n.Tok!=token.ASSIGN && n.Tok!=token.DEFINE {
			return false
		}
		y,t,j,ok:=nativeDataRHS(p.Info,n.Rhs,len(n.Lhs),i)
		if !ok {
			return false
		}
		if v:=q.slotObject(p,x);v!=nil {
			q.add(v,q.term(p,n,y,t,j))
		} else if _,index:=ast.Unparen(x).(*ast.IndexExpr);!index {
			q.indirectWrites=append(q.indirectWrites,q.term(p,n,y,t,j))
		}
	}
	return true
}

func (q *nativeDataResultGraph) result(p *Package,parents map[ast.Node]ast.Node,n *ast.ReturnStmt)bool {
	var d *nativeDataFunctionSource
	for x:=parents[n];x!=nil;x=parents[x] {
		switch f:=x.(type) {
		case *ast.FuncDecl:
			fn,_:=p.Info.Defs[f.Name].(*types.Func)
			d=q.fn[fn]
		case *ast.FuncLit:
			d=q.literals[f]
		}
		if d!=nil {
			break
		}
	}
	if d==nil {
		return false
	}
	for i:=0;i<d.sig.Results().Len();i++ {
		v:=d.sig.Results().At(i)
		if !nativeDataInterface(v.Type()) {
			continue
		}
		if len(n.Results)==0 {
			// Named result variable already records its stores and
			// exact initial nil; a bare return reads that same slot.
			if v.Name()=="" || v.Name()=="_" {
				return false
			}
			continue
		}
		x,t,j,ok:=nativeDataRHS(p.Info,n.Results,d.sig.Results().Len(),i)
		if !ok {
			return false
		}
		q.add(v,q.term(p,n,x,t,j))
	}
	return true
}

func (q *nativeDataResultGraph) record(p *Package,n *ast.CompositeLit)bool {
	t:=p.Info.TypeOf(n)
	if t==nil {
		return false
	}
	st,_:=types.Unalias(t).Underlying().(*types.Struct)
	if st==nil {
		return true
	}
	seen:=map[*types.Var]bool{}
	for i,x:=range n.Elts {
		var v *types.Var
		if pair,yes:=x.(*ast.KeyValueExpr);yes {
			id,_:=pair.Key.(*ast.Ident)
			v,_=p.Info.ObjectOf(id).(*types.Var)
			x=pair.Value
		} else if i<st.NumFields() {
			v=st.Field(i)
		}
		if v==nil || seen[v] {
			return false
		}
		seen[v]=true
		if nativeDataInterface(v.Type()) {
			q.add(v,q.term(p,n,x,p.Info.TypeOf(x),-1))
		}
	}
	for i:=0;i<st.NumFields();i++ {
		v:=st.Field(i)
		if !seen[v] && nativeDataInterface(v.Type()) {
			q.add(v,nativeDataTerm{p:p,at:n,component:i,kind:nativeDataNil})
		}
	}
	return true
}

func (q *nativeDataResultGraph) directCall(p *Package,n *ast.CallExpr)bool {
	d,offset:=q.target(p,n)
	if d==nil {
		return true
	}
	q.calls[n]=d
	actual:=p.Info.TypeOf(n.Fun)
	if actual==nil { return false }
	sig,_:=types.Unalias(actual).Underlying().(*types.Signature)
	if sig==nil {
		return false
	}
	fixed:=d.sig.Params().Len()
	if d.sig.Variadic() {
		fixed--
	}
	args:=n.Args
	if len(args)==1 && !n.Ellipsis.IsValid() {
		if tuple,yes:=p.Info.TypeOf(args[0]).(*types.Tuple);yes {
			if tuple.Len()<fixed+offset {
				return false
			}
			for i:=0;i<fixed;i++ {
				if v:=d.sig.Params().At(i);nativeDataInterface(v.Type()) {
					q.add(v,q.term(p,n,args[0],tuple.At(i+offset).Type(),i+offset))
				}
			}
			return true
		}
	}
	if len(args)<fixed+offset {
		return false
	}
	for i:=0;i<fixed;i++ {
		v:=d.sig.Params().At(i)
		if nativeDataInterface(v.Type()) {
			x:=args[i+offset]
			q.add(v,q.term(p,n,x,p.Info.TypeOf(x),-1))
		}
	}
	return true
}

func (q *nativeDataResultGraph) rangeSlots(p *Package,n *ast.RangeStmt) {
	h,known:=q.collections.headers[n.X]
	var typesAt [2]types.Type
	if known {
		switch t:=types.Unalias(h.t).Underlying().(type) {
		case *types.Slice:
			typesAt[0],typesAt[1]=types.Typ[types.Int],t.Elem()
		case *types.Array:
			typesAt[0],typesAt[1]=types.Typ[types.Int],t.Elem()
		case *types.Map:
			typesAt[0],typesAt[1]=t.Key(),t.Elem()
		}
	}
	for i,x:=range []ast.Expr{n.Key,n.Value} {
		if x==nil {
			continue
		}
		if !nativeDataInterface(p.Info.TypeOf(x)) {
			continue
		}
		v:=q.slotObject(p,x)
		term:=nativeDataTerm{p:p,at:n,expr:n.X,component:i,t:typesAt[i],kind:nativeDataForeign}
		if known && typesAt[i]!=nil && !nativeDataInterface(typesAt[i]) {
			term.kind=nativeDataConcrete
		} else if known && !h.named && i==1 &&
			(h.kind==nativeRecursiveArray || h.kind==nativeRecursiveObject) {
			term.kind,term.header=nativeDataChild,n.X
		}
		if v!=nil {
			q.add(v,term)
		} else if _,index:=ast.Unparen(x).(*ast.IndexExpr);!index {
			q.indirectWrites=append(q.indirectWrites,term)
		}
	}
}

func (q *nativeDataResultGraph) switchSlots(p *Package,n *ast.TypeSwitchStmt)bool {
	input:=nativeReflectSwitchInput(n,true)
	if input==nil {return true}
	// The first matching case wins, including interface cases and
	// nil. Default excludes *every* explicit case, even one written
	// below default. A multiple-type variable carries the same
	// actual interface, not a newly manufactured union of case labels.
	type armFilter struct {
		arm *ast.CaseClause
		types []types.Type
		nilCase bool
	}
	var arms []armFilter
	var all []types.Type
	allNil:=false
	for _,raw:=range n.Body.List {
		arm,_:=raw.(*ast.CaseClause)
		if arm==nil {return false}
		a:=armFilter{arm:arm}
		for _,expr:=range arm.List {
			if id,yes:=ast.Unparen(expr).(*ast.Ident);yes && p.Info.ObjectOf(id)==types.Universe.Lookup("nil") {
				a.nilCase=true;allNil=true
				continue
			}
			t:=p.Info.TypeOf(expr)
			if t==nil {return false}
			a.types=append(a.types,t)
			all=append(all,t)
		}
		arms=append(arms,a)
	}
	var earlier []types.Type
	earlierNil:=false
	for _,a:=range arms {
		v,_:=p.Info.Implicits[a.arm].(*types.Var)
		if v!=nil && nativeDataInterface(v.Type()) {
			term:=nativeDataTerm{p:p,at:a.arm,expr:input,component:-1,kind:nativeDataNarrow,
				narrow:append([]types.Type(nil),a.types...),exclude:append([]types.Type(nil),earlier...),
				narrowNil:a.nilCase && !earlierNil}
			if len(a.arm.List)==0 {
				term.narrowAll=true;term.narrowNil=!allNil
				term.exclude=append([]types.Type(nil),all...)
			}
			q.add(v,term)
		}
		earlier=append(earlier,a.types...)
		earlierNil=earlierNil || a.nilCase
	}
	return true
}

// Function-as-value uses, exported interfaces, and callback literals
// are not assumed to have only their visible direct callers.
func (q *nativeDataResultGraph) closeDirectEntries() {
	open:=map[*nativeDataFunctionSource]bool{}
	for _,p:=range q.collections.order {
		for _,f:=range p.Files {
			parent:=parentNodes(f)
			for node:=range ast.Preorder(f) {
				switch n:=node.(type) {
				case *ast.Ident:
					fn,_:=p.Info.Uses[n].(*types.Func)
					d:=q.fn[fn]
					if d==nil {
						continue
					}
					var expr ast.Expr=n
					if sel,yes:=parent[n].(*ast.SelectorExpr);yes && sel.Sel==n {
						expr=sel
					}
					call,_:=parent[expr].(*ast.CallExpr)
					if call==nil || ast.Unparen(call.Fun)!=expr || q.calls[call]!=d {
						open[d]=true
					}
				case *ast.FuncLit:
					d:=q.literals[n]
					call,_:=parent[n].(*ast.CallExpr)
					if d!=nil && (call==nil || ast.Unparen(call.Fun)!=n || q.calls[call]!=d) {
						open[d]=true
					}
				}
			}
		}
	}
	all:=make([]*nativeDataFunctionSource,0,len(q.fn)+len(q.literals))
	for _,d:=range q.fn { all=append(all,d) }
	for _,d:=range q.literals { all=append(all,d) }
	for _,d:=range all {
		for i:=0;i<d.sig.Params().Len();i++ {
			v:=d.sig.Params().At(i)
			if nativeDataInterface(v.Type()) && (open[d] || d.sig.Recv()!=nil || d.fn!=nil && d.fn.Exported() || len(q.slot[v])==0) {
				q.add(v,nativeDataTerm{p:d.p,at:d.decl,component:i,kind:nativeDataCallbackInput,slot:v})
			}
		}
	}
}

type nativeDataFamilySummary struct {
	types []types.Type
	nilValue bool
	pending []nativeDataTerm
	filteredBottom bool // an actual guard eliminated a closed source family
}

// This is a least finite source equation, not a runtime qualification.
// Shared recursive slots are traversed once. Any provider, child,
// callback entry, narrowing, pointer writer or missing slot remains
// visible as an exact unresolved term for the real owner.
func (q *nativeDataResultGraph) summarize(d *nativeDataFunctionSource,index int) nativeDataFamilySummary {
	if q==nil || d==nil || index<0 || index>=d.sig.Results().Len() {
		return nativeDataFamilySummary{}
	}
	return q.summarizeTerms([]nativeDataTerm{{p:d.p,at:d.decl,component:index,kind:nativeDataSlot,slot:d.sig.Results().At(index)}})
}

func (q *nativeDataResultGraph) summarizeTerms(roots []nativeDataTerm) nativeDataFamilySummary {
	return q.summarizeTermsWithCode(roots,nil)
}

// Only the same exact prepared code record projection may replace its five
// certified payload reads. With no projection old analysis is unchanged.
func (q *nativeDataResultGraph) summarizeTermsWithCode(roots []nativeDataTerm,code *nativeVMCodeDataOrigins) nativeDataFamilySummary {
	return solveNativeDataFamilies(q,code,roots)
}

// The real recursive child edges use the same slot equations as
// original callback/output results. The returned rows remain tied to
// their physical destination; a variadic formatting pack, internal
// fixed word, mixed YAML map or VM scratch may not be unioned into the
// ordinary recursive family merely because its children use Any.
type nativeDataChildEquation struct {
	origin nativeRecursiveChildOrigin
	result nativeDataFamilySummary
}

func (q *nativeDataResultGraph) childEquations() []nativeDataChildEquation {
	return q.childEquationsWithCode(nil)
}

func (q *nativeDataResultGraph) childEquationsWithCode(code *nativeVMCodeDataOrigins) []nativeDataChildEquation {
	return q.childEquationsWithIngress(code,nil)
}
func (q *nativeDataResultGraph) childEquationsWithIngress(code *nativeVMCodeDataOrigins,ingress *nativeDataIngressSeeds) []nativeDataChildEquation {
	if q==nil || q.collections==nil {
		return nil
	}
	var out []nativeDataChildEquation
	for _,origin:=range q.collections.childOrigins() {
		site:=origin.site
		row:=nativeDataChildEquation{origin:origin}
		if site.kind==nativeRecursiveRemoveChild {
			out=append(out,row)
			continue
		}
		t:=nativeDataTerm{p:site.p,at:site.node,expr:site.source,component:site.component,t:site.t,kind:nativeDataForeign}
		switch {
		case origin.nilValue:
			t.kind=nativeDataNil
		case origin.concrete!=nil:
			t.kind,t.t=nativeDataConcrete,origin.concrete
		case origin.transfer!=nil:
			t.kind,t.header=nativeDataChild,origin.transfer
		case site.kind==nativeRecursiveRangeStore:
			if h,ok:=q.collections.headers[site.source];ok && !h.named &&
				(h.kind==nativeRecursiveArray || h.kind==nativeRecursiveObject) {
				if site.component==1 {
					t.kind,t.header=nativeDataChild,site.source
				} else if site.component==0 {
					t.kind,t.t=nativeDataConcrete,types.Typ[types.Int]
					if h.kind==nativeRecursiveObject {
						t.t=types.Typ[types.String]
					}
				}
			}
		case site.source!=nil && !site.bulk:
			t=q.term(site.p,site.node,site.source,site.t,site.component)
		}
		row.result=solveNativeDataFamiliesWithIngress(q,code,ingress,[]nativeDataTerm{t})
		out=append(out,row)
	}
	return out
}

// D's exact physical Writer/Preview roots may query only the same
// actual original call argument. A concrete result is source evidence;
// pending edges and indirect writers still require the corresponding
// live provider, child and callback input authority before coverage.
func (q *nativeDataResultGraph) argumentSource(p *Package,call *ast.CallExpr,arg ast.Expr)(nativeDataFamilySummary,bool) {
	return q.argumentSourceWithCode(p,call,arg,nil)
}

func (q *nativeDataResultGraph) argumentSourceWithCode(p *Package,call *ast.CallExpr,arg ast.Expr,code *nativeVMCodeDataOrigins)(nativeDataFamilySummary,bool) {
	return q.argumentSourceWithIngress(p,call,arg,code,nil)
}
func (q *nativeDataResultGraph) argumentSourceWithIngress(p *Package,call *ast.CallExpr,arg ast.Expr,code *nativeVMCodeDataOrigins,
	ingress *nativeDataIngressSeeds)(nativeDataFamilySummary,bool) {
	if q==nil || q.collections==nil || p==nil || call==nil || arg==nil ||
		q.collections.calls[call]!=p {
		return nativeDataFamilySummary{},false
	}
	found:=false
	for _,x:=range call.Args {
		found=found || x==arg
	}
	t:=p.Info.TypeOf(arg)
	if !found || t==nil {
		return nativeDataFamilySummary{},false
	}
	return solveNativeDataFamiliesWithIngress(q,code,ingress,[]nativeDataTerm{q.term(p,call,arg,t,-1)}),true
}
