package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

// The original formatter's dynamic registry lookup is finite:
// formatToFunc returns the same concrete Func.Name field chosen from
// its actual constant cases. A missing format takes the original
// nominal error return before any callback can be invoked.
type nativeRetainedFormatResultSource struct {
	fields *nativeVMRetainedFieldSources
	p *Package
	call *ast.CallExpr
	lookup *ast.IndexExpr
	helper *types.Func
	names []string
	rows []nativeRetainedResultRow
}

func prepareNativeRetainedFormatResultSource(fields *nativeVMRetainedFieldSources)*nativeRetainedFormatResultSource {
	if fields==nil || fields.proof==nil || fields.registry==nil {
		return nil
	}
	p:=fields.proof.pkg
	q:=&nativeRetainedFormatResultSource{fields:fields,p:p}
	for call,origin:=range fields.direct {
		if origin.custom {
			continue // exact existing merged prior callback
		}
		if q.call!=nil || origin.lookup==nil || !fields.registryIndex(origin.lookup) {
			return nil
		}
		q.call,q.lookup=call,origin.lookup
	}
	if q.call==nil || !q.matchFormatLookup() {
		return nil
	}
	return q
}

func (q *nativeRetainedFormatResultSource) matchFormatLookup()bool {
	p,info:=q.p,q.p.Info
	name,_:=ast.Unparen(q.lookup.Index).(*ast.SelectorExpr)
	if name==nil {
		return false
	}
	pick:=info.Selections[name]
	id,_:=ast.Unparen(name.X).(*ast.Ident)
	f,_:=info.ObjectOf(id).(*types.Var)
	if f==nil || f.Pkg()!=p.Type || pick==nil || pick.Kind()!=types.FieldVal || len(pick.Index())!=1 ||
		!types.Identical(pick.Obj().Type(),types.Typ[types.String]) {
		return false
	}
	field,_:=pick.Obj().(*types.Var)
	ptr,_:=types.Unalias(f.Type()).(*types.Pointer)
	if field==nil || ptr==nil {
		return false
	}
	record,_:=types.Unalias(ptr.Elem()).(*types.Named)
	if record==nil || record.Obj().Pkg()!=p.Type {
		return false
	}
	var decl *ast.FuncDecl
	var parent map[ast.Node]ast.Node
	for _,file:=range p.Files {
		x:=parentNodes(file)
		if x[q.call]==nil {
			continue
		}
		for n:=x[q.call];n!=nil;n=x[n] {
			if d,ok:=n.(*ast.FuncDecl);ok {
				if decl!=nil { return false }
				decl,parent=d,x
				break
			}
		}
	}
	if decl==nil || decl.Body==nil || len(decl.Body.List)<3 {
		return false
	}
	body:=decl.Body.List
	last,_:=body[len(body)-1].(*ast.ReturnStmt)
	bind:=nativeVMF64Assignment(body[len(body)-3],token.DEFINE,1,1)
	guard,_:=body[len(body)-2].(*ast.IfStmt)
	if last==nil || len(last.Results)!=1 || ast.Unparen(last.Results[0])!=q.call ||
		bind==nil || ordinaryKeysDefined(info,bind.Lhs[0])!=f ||
		guard==nil || guard.Init!=nil || guard.Else!=nil || guard.Body==nil || len(guard.Body.List)!=1 {
		return false
	}
	check,_:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	stop,_:=guard.Body.List[0].(*ast.ReturnStmt)
	if check==nil || check.Op!=token.EQL || !nativeReflectRef(p,check.X,f) || stop==nil || len(stop.Results)!=1 {
		return false
	}
	nilID,_:=ast.Unparen(check.Y).(*ast.Ident)
	if nilID==nil || info.ObjectOf(nilID)!=types.Universe.Lookup("nil") {
		return false
	}
	cause:=info.TypeOf(stop.Results[0])
	if cause==nil || !types.Implements(cause,types.Universe.Lookup("error").Type().Underlying().(*types.Interface)) {
		return false
	}
	// No intervening alias/store/escape of the live returned record.
	for use,obj:=range info.Uses {
		if obj==f && parent[use]!=name && parent[use]!=check {
			return false
		}
	}
	call,_:=ast.Unparen(bind.Rhs[0]).(*ast.CallExpr)
	if call==nil || call.Ellipsis.IsValid() || len(call.Args)!=1 {
		return false
	}
	callee,_:=ast.Unparen(call.Fun).(*ast.Ident)
	fn,_:=info.ObjectOf(callee).(*types.Func)
	if fn==nil { return false }
	helper:=logicalDecl(p,fn)
	if helper==nil || helper.Recv!=nil || helper.Body==nil || len(helper.Body.List)!=1 ||
		fn.Pkg()!=p.Type {
		return false
	}
	sig:=fn.Type().(*types.Signature)
	if sig.Params().Len()!=1 || sig.Results().Len()!=1 ||
		!types.Identical(sig.Params().At(0).Type(),types.Typ[types.String]) || !types.Identical(sig.Results().At(0).Type(),ptr) {
		return false
	}
	sw,_:=helper.Body.List[0].(*ast.SwitchStmt)
	if sw==nil || sw.Init!=nil || sw.Tag==nil || !nativeReflectRef(p,sw.Tag,sig.Params().At(0)) {
		return false
	}
	byName:=map[string]nativeRetainedResultRow{}
	for _,row:=range q.fields.registry.rows {
		byName[row.key]=row
	}
	seen:=map[string]bool{}
	defaults:=0
	for _,raw:=range sw.Body.List {
		arm,_:=raw.(*ast.CaseClause)
		if arm==nil || len(arm.Body)!=1 {
			return false
		}
		ret,_:=arm.Body[0].(*ast.ReturnStmt)
		if ret==nil || len(ret.Results)!=1 {
			return false
		}
		if len(arm.List)==0 {
			id,_:=ast.Unparen(ret.Results[0]).(*ast.Ident)
			if id==nil || info.ObjectOf(id)!=types.Universe.Lookup("nil") {
				return false
			}
			defaults++
			continue
		}
		for _,x:=range arm.List {
			v:=info.Types[x].Value
			if v==nil || v.Kind()!=constant.String || seen[constant.StringVal(v)] {
				return false
			}
			seen[constant.StringVal(v)]=true
		}
		addr,_:=ast.Unparen(ret.Results[0]).(*ast.UnaryExpr)
		if addr==nil || addr.Op!=token.AND {
			return false
		}
		lit,_:=ast.Unparen(addr.X).(*ast.CompositeLit)
		if lit==nil || !types.Identical(info.TypeOf(lit),record) || len(lit.Elts)!=1 {
			return false
		}
		pair,_:=lit.Elts[0].(*ast.KeyValueExpr)
		if pair==nil {
			return false
		}
		key,_:=pair.Key.(*ast.Ident)
		v:=info.Types[pair.Value].Value
		if key==nil || info.ObjectOf(key)!=field || v==nil || v.Kind()!=constant.String {
			return false
		}
		n:=constant.StringVal(v)
		row,ok:=byName[n]
		if !ok || row.nilLeaf || row.iter || row.callback==nil {
			return false
		}
		q.names=append(q.names,n)
		q.rows=append(q.rows,row)
	}
	if defaults!=1 || len(q.rows)==0 {
		return false
	}
	q.helper=fn
	return true
}

type nativeVMCallResultSourceRow struct {
	literal *ast.CompositeLit
	provider ordinaryVMCallProvider
	// Actual functions known to be possible for this exact packet.
	// A nil factory leaf is retained as a control obligation, never
	// counted as a successful Go nil result.
	raw []nativeDataFamilySummary
	nilLeaves []nativeRetainedResultRow
	dynamicRegistry bool
	custom bool
}

type nativeVMCallResultRoster struct {
	data *nativeDataResultGraph
	packet *ordinaryVMCallEmission
	fields *nativeVMRetainedFieldSources
	format *nativeRetainedFormatResultSource
	results *nativeVMCallResults
	pull *ordinaryOwnedPullProtocol
	rows []nativeVMCallResultSourceRow
}

// Link every original packet to its actual function body or retained
// table row. The actual VM guard is the only reason a concrete
// error-implementing value cannot enter its normal result Cell.
// Unresolved interface values and Iter values do not receive that
// successful ordinary Data permission from their signature alone.
func prepareNativeVMCallResultRoster(data *nativeDataResultGraph,
	packet *ordinaryVMCallEmission, fields *nativeVMRetainedFieldSources,
	format *nativeRetainedFormatResultSource,results *nativeVMCallResults,pull *ordinaryOwnedPullProtocol)*nativeVMCallResultRoster {
	if data==nil || packet==nil || packet.proof==nil || packet.retainedFields!=fields ||
		fields==nil || fields.proof!=packet.proof || fields.registry==nil || fields.registry.data!=data ||
		fields.custom==nil || fields.custom.data!=data || format==nil || format.fields!=fields ||
		results==nil || results.stack==nil || results.stack.calls!=packet ||
		pull==nil || pull.iface==nil || pull.next==nil || !pull.pkgs[packet.proof.pkg] {
		return nil
	}
	q:=&nativeVMCallResultRoster{data:data,packet:packet,fields:fields,format:format,results:results,pull:pull}
	p:=packet.proof.pkg
	// Physical source order, not Go map iteration order, is the
	// deterministic roster even though the family union is commutative.
	for _,file:=range p.Files {
		for node:=range ast.Preorder(file) {
			lit,_:=node.(*ast.CompositeLit)
			if lit==nil {
				continue
			}
			expr:=packet.proof.literals[lit]
			if expr==nil {
				continue
			}
			provider,ok:=packet.providers[expr]
			if !ok {
				return nil
			}
			row:=nativeVMCallResultSourceRow{literal:lit,provider:provider}
			if !q.matchPacket(&row) {
				return nil
			}
			q.rows=append(q.rows,row)
		}
	}
	if len(q.rows)!=len(packet.proof.literals) {
		return nil
	}
	return q
}

func (q *nativeVMCallResultRoster) matchPacket(out *nativeVMCallResultSourceRow)bool {
	p:=q.packet.proof.pkg
	a:=out.provider
	if a.retainedField!=nil {
		origin,ok:=q.fields.packets[a.retainedField]
		if !ok || origin.lookup==nil {
			return false
		}
		if origin.custom {
			out.custom=true
			for _,row:=range q.fields.custom.rows {
				out.raw=append(out.raw,q.resolveFormat(row.result))
			}
			return len(out.raw)>0
		}
		key:=p.Info.Types[origin.lookup.Index].Value
		if key!=nil && key.Kind()!=constant.String {
			return false
		}
		out.dynamicRegistry=key==nil
		for _,row:=range q.fields.registry.rows {
			if key!=nil && row.key!=constant.StringVal(key) {
				continue
			}
			if row.nilLeaf {
				out.nilLeaves=append(out.nilLeaves,row)
			} else {
				out.raw=append(out.raw,q.resolveFormat(row.result))
			}
		}
		return len(out.raw)>0 || len(out.nilLeaves)>0
	}
	var source *nativeDataFunctionSource
	if a.factory!=nil {
		source=q.data.literals[a.factory.literal]
	} else if a.fn!=nil {
		source=q.data.fn[a.fn]
	}
	if source==nil || source.sig.Results().Len()!=1 ||
		!exactRecursiveEmptyInterface(source.sig.Results().At(0).Type()) {
		return false
	}
	out.raw=append(out.raw,q.resolveFormat(q.data.summarize(source,0)))
	return true
}

// Resolve only that exact verified physical formatter call. Its
// selected rows are real original callback bodies; their unclosed
// argument/child/native source terms remain visible.
func (q *nativeVMCallResultRoster) resolveFormat(f nativeDataFamilySummary)nativeDataFamilySummary {
	var out nativeDataFamilySummary
	out.types=append([]types.Type(nil),f.types...)
	out.nilValue=f.nilValue
	for _,term:=range f.pending {
		if term.kind!=nativeDataForeign || term.p!=q.format.p ||
			term.expr!=q.format.call || term.component>0 {
			out.pending=append(out.pending,term)
			continue
		}
		for _,row:=range q.format.rows {
			for _,t:=range row.result.types {
				out.types=nativeVMAppendFamilyType(out.types,t)
			}
			out.nilValue=out.nilValue || row.result.nilValue
			out.pending=append(out.pending,row.result.pending...)
		}
	}
	return out
}

type nativeVMCallProjectedFamily struct {
	data,iterator,errors []types.Type
	nilValue bool
	pending []nativeDataTerm
	// The dynamic name path may create a deliberate compiler-only
	// packet that is later replaced, as for path/1. Its real original
	// control and nil-call panic behavior must still be accounted for.
	nilLeaves []nativeRetainedResultRow
}

func nativeVMAppendFamilyType(dst []types.Type,t types.Type)[]types.Type {
	for _,v:=range dst {
		if types.Identical(v,t) { return dst }
	}
	return append(dst,t)
}

func (q *nativeVMCallResultRoster) projected(row nativeVMCallResultSourceRow)nativeVMCallProjectedFamily {
	var out nativeVMCallProjectedFamily
	if q==nil || q.results==nil || q.pull==nil {
		return out
	}
	err:=types.Universe.Lookup("error").Type().Underlying().(*types.Interface)
	iter:=q.pull.iface.Underlying().(*types.Interface)
	for _,family:=range row.raw {
		for _,t:=range family.types {
			switch {
			case types.Implements(t,err):
				out.errors=nativeVMAppendFamilyType(out.errors,t)
			case types.Implements(t,iter):
				out.iterator=nativeVMAppendFamilyType(out.iterator,t)
			default:
				out.data=nativeVMAppendFamilyType(out.data,t)
			}
		}
		out.nilValue=out.nilValue || family.nilValue
		out.pending=append(out.pending,family.pending...)
	}
	out.nilLeaves=append(out.nilLeaves,row.nilLeaves...)
	return out
}
