package compiler

import (
	"go/ast"
	"go/token"
	"go/types"
)

type nativeVMRetainedFieldOrigin struct {
	selector *ast.SelectorExpr
	lookup *ast.IndexExpr
	local *types.Var
	custom bool
}

// The original program has function.callback values from both the
// private built-in table and the compiler's custom function table.
// Packet construction retains the actual evaluated function object,
// including its merged arity dispatch and nullable function identity.
// No other record field or arbitrary function-valued selection is
// admitted by this source proof.
type nativeVMRetainedFieldSources struct {
	proof *ordinaryVMCallPacket
	registry *nativeRetainedResultRoster
	custom *nativeCustomResultRoster
	graph *ordinaryRetainedOptionGraph
	packets map[*ast.SelectorExpr]nativeVMRetainedFieldOrigin
	direct map[*ast.CallExpr]nativeVMRetainedFieldOrigin
}

func prepareNativeVMRetainedFieldSources(proof *ordinaryVMCallPacket,
	registry *nativeRetainedResultRoster,custom *nativeCustomResultRoster)*nativeVMRetainedFieldSources {
	if proof==nil || proof.pkg==nil || registry==nil || registry.registry==nil || registry.data==nil ||
		custom==nil || custom.data!=registry.data || custom.graph==nil ||
		registry.registry.graph!=custom.graph || custom.graph.pkg!=proof.pkg ||
		custom.graph.table==nil || custom.graph.table.merge==nil || custom.graph.callback==nil ||
		len(proof.fields)!=1 || len(proof.fields[custom.graph.callback])==0 {
		return nil
	}
	q:=&nativeVMRetainedFieldSources{proof:proof,registry:registry,custom:custom,graph:custom.graph,
		packets:map[*ast.SelectorExpr]nativeVMRetainedFieldOrigin{},direct:map[*ast.CallExpr]nativeVMRetainedFieldOrigin{}}
	if !q.checkCustomTable() {
		return nil
	}
	for sel:=range proof.fields[q.graph.callback] {
		origin,ok:=q.packetOrigin(sel)
		if !ok {
			return nil
		}
		q.packets[sel]=origin
	}
	seen:=map[*ast.SelectorExpr]bool{}
	for _,expr:=range proof.literals {
		sel,_:=ast.Unparen(expr).(*ast.SelectorExpr)
		if sel==nil {
			continue
		}
		if _,found:=q.packets[sel];found {
			seen[sel]=true
		}
	}
	if len(seen)!=len(q.packets) {
		return nil
	}
	// The actual direct invocations are the registry formatting route
	// and the already-certified previous callback in a merged option.
	// A third unexplained field invocation must not acquire this role.
	for call,sel:=range proof.fieldCalls {
		if call==nil || sel==nil || ast.Unparen(call.Fun)!=sel || !q.selection(sel) {
			return nil
		}
		if m:=q.graph.table.merge;call==m.oldCall {
			id,_:=ast.Unparen(sel.X).(*ast.Ident)
			if id==nil || proof.pkg.Info.ObjectOf(id)!=m.previous ||
				q.graph.table.oldRead==nil {
				return nil
			}
			q.direct[call]=nativeVMRetainedFieldOrigin{selector:sel,lookup:q.graph.table.oldRead,local:m.previous,custom:true}
			continue
		}
		idx,_:=ast.Unparen(sel.X).(*ast.IndexExpr)
		if !q.registryIndex(idx) {
			return nil
		}
		q.direct[call]=nativeVMRetainedFieldOrigin{selector:sel,lookup:idx}
	}
	if len(q.direct)!=len(proof.fieldCalls) {
		return nil
	}
	return q
}

func (q *nativeVMRetainedFieldSources) selection(sel *ast.SelectorExpr)bool {
	if q==nil || sel==nil || q.graph==nil {
		return false
	}
	info:=q.proof.pkg.Info
	pick:=info.Selections[sel]
	return pick!=nil && pick.Kind()==types.FieldVal && len(pick.Index())==1 &&
		pick.Obj()==q.graph.callback && types.Identical(info.TypeOf(sel.X),q.graph.record) &&
		ordinaryVMCallableSignature(info.TypeOf(sel))!=nil
}

func (q *nativeVMRetainedFieldSources) registryIndex(idx *ast.IndexExpr)bool {
	if idx==nil || q.registry.registry.reads==nil || !q.registry.registry.reads.lookup[idx] {
		return false
	}
	id,_:=ast.Unparen(idx.X).(*ast.Ident)
	return id!=nil && q.proof.pkg.Info.ObjectOf(id)==q.registry.registry.slot &&
		types.Identical(q.proof.pkg.Info.TypeOf(idx),q.graph.record)
}

func (q *nativeVMRetainedFieldSources) customIndex(idx *ast.IndexExpr)bool {
	if idx==nil {
		return false
	}
	p:=q.proof.pkg
	sel,_:=ast.Unparen(idx.X).(*ast.SelectorExpr)
	if sel==nil {
		return false
	}
	pick:=p.Info.Selections[sel]
	return pick!=nil && pick.Kind()==types.FieldVal && len(pick.Index())==1 &&
		pick.Obj()==q.graph.table.field && types.Identical(p.Info.TypeOf(sel.X),types.NewPointer(q.graph.owner)) &&
		types.Identical(p.Info.TypeOf(idx),q.graph.record)
}

func nativeVMFieldWithin(parent map[ast.Node]ast.Node,n,owner ast.Node)bool {
	for ;n!=nil;n=parent[n] {
		if n==owner { return true }
	}
	return false
}

// All uses of the custom table are direct index/range reads, the
// original nil initialization, and the exact two option stores.
// This excludes any separate retained alias that could overwrite a
// callback independently of the already-proved option table graph.
func (q *nativeVMRetainedFieldSources) checkCustomTable()bool {
	p,t:=q.proof.pkg,q.graph.table
	makes:=0
	for _,file:=range p.Files {
		parent:=parentNodes(file)
		for node:=range ast.Preorder(file) {
			sel,_:=node.(*ast.SelectorExpr)
			if sel==nil {
				continue
			}
			pick:=p.Info.Selections[sel]
			if pick==nil || pick.Obj()!=t.field {
				continue
			}
			if pick.Kind()!=types.FieldVal || len(pick.Index())!=1 ||
				!types.Identical(p.Info.TypeOf(sel.X),types.NewPointer(q.graph.owner)) {
				return false
			}
			switch n:=parent[sel].(type) {
			case *ast.IndexExpr:
				if n.X!=sel || !q.customIndex(n) {
					return false
				}
				switch use:=parent[n].(type) {
				case *ast.AssignStmt:
					for _,lhs:=range use.Lhs {
						if ast.Unparen(lhs)==n && use!=t.install && use!=t.replace {
							return false
						}
					}
				case *ast.UnaryExpr:
					if use.Op==token.AND { return false }
				}
			case *ast.RangeStmt:
				if n.X!=sel || n.Tok!=token.DEFINE {
					return false
				}
			case *ast.BinaryExpr:
				if n.Op!=token.EQL && n.Op!=token.NEQ || !nativeVMFieldWithin(parent,n,t.setup.lit) {
					return false
				}
				other:=n.Y
				if n.Y==sel { other=n.X }
				id,_:=ast.Unparen(other).(*ast.Ident)
				if id==nil || p.Info.ObjectOf(id)!=types.Universe.Lookup("nil") {
					return false
				}
			case *ast.AssignStmt:
				if !nativeVMFieldWithin(parent,n,t.setup.lit) || n.Tok!=token.ASSIGN ||
					len(n.Lhs)!=1 || n.Lhs[0]!=sel || len(n.Rhs)!=1 {
					return false
				}
				call,_:=ast.Unparen(n.Rhs[0]).(*ast.CallExpr)
				if call==nil || len(call.Args)!=1 || call.Ellipsis.IsValid() ||
					!types.Identical(p.Info.TypeOf(call),t.field.Type()) {
					return false
				}
				id,_:=ast.Unparen(call.Fun).(*ast.Ident)
				if id==nil || p.Info.ObjectOf(id)!=types.Universe.Lookup("make") {
					return false
				}
				makes++
			default:
				return false
			}
		}
	}
	return makes==1
}

func (q *nativeVMRetainedFieldSources) packetOrigin(sel *ast.SelectorExpr)(nativeVMRetainedFieldOrigin,bool) {
	var out nativeVMRetainedFieldOrigin
	if !q.selection(sel) {
		return out,false
	}
	p:=q.proof.pkg
	idx,_:=ast.Unparen(sel.X).(*ast.IndexExpr)
	var local *types.Var
	if idx==nil {
		id,_:=ast.Unparen(sel.X).(*ast.Ident)
		local,_=p.Info.ObjectOf(id).(*types.Var)
		if local==nil || local.Pkg()!=p.Type || local.Parent()==p.Type.Scope() ||
			!types.Identical(local.Type(),q.graph.record) {
			return out,false
		}
		idx=q.localRecordLookup(local)
	}
	if idx==nil {
		return out,false
	}
	registry,custom:=q.registryIndex(idx),q.customIndex(idx)
	if registry==custom {
		return out,false
	}
	return nativeVMRetainedFieldOrigin{selector:sel,lookup:idx,local:local,custom:custom},true
}

// The actual local fn record is born in its one map lookup (including
// the original comma-ok form). All later uses are direct field reads
// or a value receiver method. No local rebind/address/field store or
// retained pointer is substituted for the evaluated Go function value.
func (q *nativeVMRetainedFieldSources) localRecordLookup(local *types.Var)*ast.IndexExpr {
	p:=q.proof.pkg
	var lookup *ast.IndexExpr
	for _,file:=range p.Files {
		parent:=parentNodes(file)
		for node:=range ast.Preorder(file) {
			id,_:=node.(*ast.Ident)
			if id==nil {
				continue
			}
			if p.Info.Defs[id]==local {
				a,_:=parent[id].(*ast.AssignStmt)
				if lookup!=nil || a==nil || a.Tok!=token.DEFINE ||
					len(a.Lhs)<1 || len(a.Lhs)>2 || a.Lhs[0]!=id || len(a.Rhs)!=1 {
					return nil
				}
				lookup,_=ast.Unparen(a.Rhs[0]).(*ast.IndexExpr)
				if lookup==nil {
					return nil
				}
			}
			if p.Info.Uses[id]!=local {
				continue
			}
			sel,_:=parent[id].(*ast.SelectorExpr)
			if sel==nil || sel.X!=id {
				return nil
			}
			s:=p.Info.Selections[sel]
			if s==nil || len(s.Index())!=1 {
				return nil
			}
			switch s.Kind() {
			case types.FieldVal:
				switch use:=parent[sel].(type) {
				case *ast.AssignStmt:
					for _,lhs:=range use.Lhs {
						if ast.Unparen(lhs)==sel { return nil }
					}
				case *ast.UnaryExpr:
					if use.Op==token.AND { return nil }
				case *ast.IncDecStmt:
					return nil
				}
			case types.MethodVal:
				f,_:=s.Obj().(*types.Func)
				call,_:=parent[sel].(*ast.CallExpr)
				if f==nil || call==nil || ast.Unparen(call.Fun)!=sel {
					return nil
				}
				sig:=f.Type().(*types.Signature)
				if sig.Recv()==nil || !types.Identical(sig.Recv().Type(),q.graph.record) {
					return nil
				}
			default:
				return nil
			}
		}
	}
	return lookup
}

func (q *nativeVMRetainedFieldSources) owns(p *Package,sel *ast.SelectorExpr)bool {
	if q==nil || q.proof==nil || q.proof.pkg!=p || !q.selection(sel) {
		return false
	}
	r,ok:=q.packets[sel]
	return ok && r.selector==sel && r.lookup!=nil
}
