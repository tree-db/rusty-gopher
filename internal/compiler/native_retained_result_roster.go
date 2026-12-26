package compiler

import (
	"go/ast"
	"go/constant"
	"go/types"
)

type nativeRetainedResultRow struct {
	key string
	row *ast.KeyValueExpr
	value ast.Expr
	callback *nativeDataFunctionSource
	numeric *ordinaryRetainedNumericWrapper
	native *types.Func
	nilLeaf bool
	iter bool
	result nativeDataFamilySummary
}

// This roster is rooted in the actual same private package initializer
// and option graph, not a second registry of known spellings. Every
// original row has precisely its retained raw body, numeric wrapper or
// genuine nil leaf recorded. Nil leaves are compiler-special cases
// and must not be silently treated as returning nil.
type nativeRetainedResultRoster struct {
	registry *nativeEagerRetainedRegistry
	data *nativeDataResultGraph
	rows []nativeRetainedResultRow
}

func prepareNativeRetainedResultRoster(data *nativeDataResultGraph,
	reg *nativeEagerRetainedRegistry) *nativeRetainedResultRoster {
	if data==nil || data.collections==nil || reg==nil || reg.pkg==nil || reg.graph==nil ||
		reg.graph.pkg!=reg.pkg || reg.graph.arity==nil || reg.graph.numeric==nil ||
		reg.graph.numeric.source==nil || reg.graph.numeric.source.pkg!=reg.pkg ||
		reg.literal==nil || reg.assign==nil || reg.reads==nil || reg.reads.binding!=reg.slot ||
		len(reg.rows)==0 || len(reg.rows)!=len(reg.literal.Elts) {
		return nil
	}
	q:=&nativeRetainedResultRoster{registry:reg,data:data}
	seen:=map[string]bool{}
	for i,raw:=range reg.literal.Elts {
		e,_:=raw.(*ast.KeyValueExpr)
		if e==nil || e.Value!=reg.rows[i] || !reg.retainedValue(e.Value) {
			return nil
		}
		v:=reg.pkg.Info.Types[e.Key].Value
		if v==nil || v.Kind()!=constant.String || seen[constant.StringVal(v)] {
			return nil
		}
		row:=nativeRetainedResultRow{key:constant.StringVal(v),row:e,value:e.Value}
		seen[row.key]=true
		if !q.matchRow(&row) {
			return nil
		}
		q.rows=append(q.rows,row)
	}
	return q
}

func (q *nativeRetainedResultRoster) matchRow(out *nativeRetainedResultRow)bool {
	g,p:=q.registry.graph,q.registry.pkg
	info:=p.Info
	switch x:=ast.Unparen(out.value).(type) {
	case *ast.CallExpr:
		id,_:=ast.Unparen(x.Fun).(*ast.Ident)
		fn,_:=info.ObjectOf(id).(*types.Func)
		if fn==nil || x.Ellipsis.IsValid() {
			return false
		}
		if w:=g.numeric.source.wrappers[fn];w!=nil {
			if len(x.Args)!=2 || w.literal==nil || w.layout!=g.record ||
				g.arity.leaves[w.literal.lit]!=w.literal || g.numeric.source.invokes[w.invoke]!=w.arity {
				return false
			}
			a,ok:=g.numeric.source.arguments[ast.Unparen(x.Args[1])]
			d:=q.data.literals[w.literal.lit]
			if !ok || a.fn==nil || a.arity!=w.arity || a.stock && g.numeric.native[a.fn]==nil ||
				d==nil || d.p!=p || !types.Identical(p.Info.TypeOf(w.invoke),types.Typ[types.Float64]) {
				return false
			}
			// Actual numeric wrapper success is the raw f64 result
			// (never an inferred host math approximation). The only
			// alternative is its exact already-owned nominal error.
			var failure types.Type
			for _,ret:=range w.fails {
				if ret==nil || len(ret.Results)!=1 {
					return false
				}
				t:=info.TypeOf(ret.Results[0])
				if t==nil { return false }
				ptr,_:=types.Unalias(t).(*types.Pointer)
				if ptr==nil || !types.Implements(ptr,types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) ||
					failure!=nil && !types.Identical(failure,ptr) {
					return false
				}
				failure=ptr
			}
			if failure==nil {
				return false
			}
			result:=q.data.summarize(d,0)
			if result.nilValue || len(result.pending)!=0 || len(result.types)!=2 {
				return false
			}
			hasFloat,hasError:=false,false
			for _,t:=range result.types {
				hasFloat=hasFloat || types.Identical(t,types.Typ[types.Float64])
				hasError=hasError || types.Identical(t,failure)
			}
			if !hasFloat || !hasError {
				return false
			}
			out.callback,out.numeric,out.native,out.result=d,w,a.fn,result
			return true
		}
		if len(x.Args)!=1 {
			return false
		}
		d:=logicalDecl(p,fn)
		if d==nil {
			return false
		}
		factory:=ordinaryRetainedArityFactorySite(p,g.record,g.callback,d,fn)
		arg:=ast.Unparen(x.Args[0])
		if factory==nil || g.arity.outer[factory.plan.lit]==nil ||
			g.arity.invokes[factory.inner]!=factory.n || g.arity.values[arg]!=factory.n ||
			g.arity.raw[factory.n]==nil || !types.Identical(g.arity.raw[factory.n],factory.sig) {
			return false
		}
		if id,yes:=arg.(*ast.Ident);yes && info.ObjectOf(id)==types.Universe.Lookup("nil") {
			out.nilLeaf=true
			return true
		}
		switch leaf:=arg.(type) {
		case *ast.Ident:
			f,_:=info.ObjectOf(leaf).(*types.Func)
			if f==nil || g.arity.statics[f]!=factory.n {
				return false
			}
			out.callback=q.data.fn[f]
		case *ast.FuncLit:
			if g.arity.leaves[leaf]==nil {
				return false
			}
			out.callback=q.data.literals[leaf]
		}
	case *ast.CompositeLit:
		record,_:=g.record.Underlying().(*types.Struct)
		if record==nil || len(x.Elts)!=record.NumFields() {
			return false
		}
		for i,expr:=range x.Elts {
			if record.Field(i)==g.callback {
				id,_:=ast.Unparen(expr).(*ast.Ident)
				f,_:=info.ObjectOf(id).(*types.Func)
				if f==nil || !types.Identical(f.Type(),g.callback.Type()) {
					return false
				}
				out.callback=q.data.fn[f]
			} else if types.Identical(record.Field(i).Type(),types.Typ[types.Bool]) {
				b:=info.Types[expr].Value
				if b==nil || b.Kind()!=constant.Bool {
					return false
				}
				out.iter=constant.BoolVal(b)
			}
		}
	default:
		return false
	}
	if out.callback==nil || out.callback.p!=p || out.callback.sig.Results().Len()!=1 ||
		!exactRecursiveEmptyInterface(out.callback.sig.Results().At(0).Type()) {
		return false
	}
	out.result=q.data.summarize(out.callback,0)
	return true
}

// The arity wrapper retains the raw function, but its return family is
// that raw function's actual result equation. This method deliberately
// gives no value family for a genuine nil leaf. The compiler's special
// call handling must independently prove that no such leaf executes.
func (q *nativeRetainedResultRoster) sourceFor(p *Package,value ast.Expr)(nativeRetainedResultRow,bool) {
	if q==nil || q.registry==nil || q.registry.pkg!=p {
		return nativeRetainedResultRow{},false
	}
	for _,r:=range q.rows {
		if r.value==value {
			r.result.types=append([]types.Type(nil),r.result.types...)
			r.result.pending=append([]nativeDataTerm(nil),r.result.pending...)
			return r,true
		}
	}
	return nativeRetainedResultRow{},false
}

// Actual direct callback values in the selected CLI option calls.
// Source classification below retains the exact closure factory and
// method value; it says nothing yet about the live receiver, effects or
// the argument Data supplied when the stored callback is invoked.
type nativeCustomResultRow struct {
	p *Package
	call *ast.CallExpr
	name string
	min,max int64
	iter bool
	value ast.Expr
	capture *ast.CallExpr
	callback *nativeDataFunctionSource
	result nativeDataFamilySummary
}

type nativeCustomResultRoster struct {
	data *nativeDataResultGraph
	graph *ordinaryRetainedOptionGraph
	helper *nativeDataFunctionSource
	wrappers map[*types.Func]bool
	rows []nativeCustomResultRow
}

func prepareNativeCustomResultRoster(data *nativeDataResultGraph,graph *ordinaryRetainedOptionGraph)*nativeCustomResultRoster {
	if data==nil || data.collections==nil || graph==nil || graph.pkg==nil ||
		graph.table==nil || graph.table.setup==nil || graph.table.setup.lit==nil {
		return nil
	}
	p:=graph.pkg
	var helper *nativeDataFunctionSource
	for _,file:=range p.Files {
		parent:=parentNodes(file)
		if parent[graph.table.setup.lit]==nil {
			continue
		}
		for n:=parent[graph.table.setup.lit];n!=nil;n=parent[n] {
			if d,ok:=n.(*ast.FuncDecl);ok {
				f,_:=p.Info.Defs[d.Name].(*types.Func)
				helper=data.fn[f]
				break
			}
		}
	}
	if helper==nil || helper.p!=p || helper.sig.Params().Len()!=5 || helper.sig.Results().Len()!=1 ||
		!types.Identical(helper.sig.Results().At(0).Type(),graph.option) ||
		!types.Identical(helper.sig.Params().At(3).Type(),types.Typ[types.Bool]) ||
		!ordinaryRetainedAnyCallback(helper.sig.Params().At(4).Type()) {
		return nil
	}
	q:=&nativeCustomResultRoster{data:data,graph:graph,helper:helper,wrappers:map[*types.Func]bool{}}
	wrapperCalls:=map[*ast.CallExpr]bool{}
	seenKind:=map[bool]bool{}
	for f,d:=range data.fn {
		if d.p!=p || d.sig.Recv()!=nil || d.sig.Params().Len()!=4 || d.sig.Results().Len()!=1 ||
			!types.Identical(d.sig.Results().At(0).Type(),graph.option) || len(d.body.List)!=1 {
			continue
		}
		call:=ordinaryRetainedReturnCall(d.body.List[0])
		if call==nil || data.calls[call]!=helper || call.Ellipsis.IsValid() || len(call.Args)!=5 {
			continue
		}
		params:=d.sig.Params()
		for i:=0;i<3;i++ {
			if !ordinaryRetainedBinding(p.Info,call.Args[i],params.At(i)) {
				return nil
			}
		}
		b:=p.Info.Types[call.Args[3]].Value
		if b==nil || b.Kind()!=constant.Bool {
			return nil
		}
		iter:=constant.BoolVal(b)
		if seenKind[iter] {
			return nil
		}
		if !iter {
			if !ordinaryRetainedBinding(p.Info,call.Args[4],params.At(3)) {
				return nil
			}
		} else {
			lit,_:=ast.Unparen(call.Args[4]).(*ast.FuncLit)
			owner:=data.literals[lit]
			if owner==nil || len(owner.body.List)!=1 || !ordinaryRetainedAnyCallback(owner.sig) {
				return nil
			}
			inner:=ordinaryRetainedReturnCall(owner.body.List[0])
			if inner==nil || inner.Ellipsis.IsValid() || len(inner.Args)!=2 ||
				!ordinaryRetainedBinding(p.Info,inner.Fun,params.At(3)) ||
				!ordinaryRetainedBinding(p.Info,inner.Args[0],owner.sig.Params().At(0)) ||
				!ordinaryRetainedBinding(p.Info,inner.Args[1],owner.sig.Params().At(1)) {
				return nil
			}
		}
		seenKind[iter],q.wrappers[f],wrapperCalls[call]=true,iter,true
	}
	if !seenKind[false] || !seenKind[true] {
		return nil
	}
	// Require every physical reference, including the helper itself,
	// to be the exact direct call. No exported function value or
	// unknown custom callback can enter off this selected graph.
	for _,owner:=range data.collections.order {
		for _,file:=range owner.Files {
			parent:=parentNodes(file)
			for n:=range ast.Preorder(file) {
				id,_:=n.(*ast.Ident)
				if id==nil {
					continue
				}
				f,_:=owner.Info.Uses[id].(*types.Func)
				iter,wrapper:=q.wrappers[f]
				if f!=helper.fn && !wrapper {
					continue
				}
				var expr ast.Expr=id
				if sel,yes:=parent[id].(*ast.SelectorExpr);yes && sel.Sel==id {
					expr=sel
				}
				call,_:=parent[expr].(*ast.CallExpr)
				if call==nil || ast.Unparen(call.Fun)!=expr || data.calls[call]!=data.fn[f] {
					return nil
				}
				if f==helper.fn {
					if owner!=p || !wrapperCalls[call] {
						return nil
					}
					continue
				}
				if call.Ellipsis.IsValid() || len(call.Args)!=4 {
					return nil
				}
				nameAt,minAt,maxAt:=owner.Info.Types[call.Args[0]].Value,owner.Info.Types[call.Args[1]].Value,owner.Info.Types[call.Args[2]].Value
				if nameAt==nil || nameAt.Kind()!=constant.String || minAt==nil || minAt.Kind()!=constant.Int || maxAt==nil || maxAt.Kind()!=constant.Int {
					return nil
				}
				min,minOk:=constant.Int64Val(minAt)
				max,maxOk:=constant.Int64Val(maxAt)
				if !minOk || !maxOk || min<0 || min>max || max>30 {
					return nil
				}
				row:=nativeCustomResultRow{p:owner,call:call,name:constant.StringVal(nameAt),min:min,max:max,iter:iter,value:call.Args[3]}
				if !q.matchValue(&row) {
					return nil
				}
				q.rows=append(q.rows,row)
			}
		}
	}
	if len(q.rows)==0 {
		return nil
	}
	return q
}

func (q *nativeCustomResultRoster) matchValue(row *nativeCustomResultRow)bool {
	p,d:=row.p,q.data
	switch value:=ast.Unparen(row.value).(type) {
	case *ast.Ident:
		f,_:=p.Info.ObjectOf(value).(*types.Func)
		row.callback=d.fn[f]
	case *ast.SelectorExpr:
		if sel:=p.Info.Selections[value];sel!=nil {
			f,_:=sel.Obj().(*types.Func)
			if sel.Kind()!=types.MethodVal || len(sel.Index())!=1 || nativeDataInterface(sel.Recv()) {
				return false
			}
			row.callback=d.fn[f]
		} else {
			f,_:=p.Info.ObjectOf(value.Sel).(*types.Func)
			row.callback=d.fn[f]
		}
	case *ast.FuncLit:
		row.callback=d.literals[value]
	case *ast.CallExpr:
		// The real input_filename option uses a single evaluated
		// factory argument and returns that exact inner literal.
		// Preserve both AST owners; capture readiness is separate.
		factory:=d.calls[value]
		if factory==nil || factory.lit==nil || len(factory.body.List)!=1 {
			return false
		}
		ret,_:=factory.body.List[0].(*ast.ReturnStmt)
		if ret==nil || len(ret.Results)!=1 {
			return false
		}
		inner,_:=ast.Unparen(ret.Results[0]).(*ast.FuncLit)
		row.callback=d.literals[inner]
		row.capture=value
	}
	if row.callback==nil || row.callback.sig.Params().Len()!=2 || row.callback.sig.Results().Len()!=1 ||
		!exactRecursiveEmptyInterface(row.callback.sig.Params().At(0).Type()) ||
		ordinaryAnyCollectionTag(types.Unalias(row.callback.sig.Params().At(1).Type()))!="Array" {
		return false
	}
	result:=row.callback.sig.Results().At(0).Type()
	if row.iter {
		t,_:=types.Unalias(result).(*types.Named)
		if t==nil || ordinaryOwnedPullMethod(t)==nil {
			return false
		}
	} else if !exactRecursiveEmptyInterface(result) {
		return false
	}
	row.result=d.summarize(row.callback,0)
	return true
}
