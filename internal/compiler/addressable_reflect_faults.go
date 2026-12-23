package compiler

import (
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
)

type reflectSlotOrigin uint8

const (
	reflectOriginRoot reflectSlotOrigin = iota + 1
	reflectOriginOption
	reflectOriginSliceCopy
)

// This preparation closes actual Go Value-operation faults. It does not
// grant the heap/large-allocation boundary or stage arbitrary unrelated
// traps in non-reflection expressions.
type addressableReflectFaultPlan struct {
	values *addressableReflectValuePlan
	checked map[*ast.CallExpr]bool
	parents map[ast.Node]ast.Node
	maps map[*types.Var]bool
	origins map[*types.Var]reflectSlotOrigin
	types map[*types.Var]bool
}

func (q *addressableReflectFaultPlan) pkg() *Package { return q.values.root.pkg }

func (q *addressableReflectFaultPlan) obj(x ast.Expr) *types.Var {
	id,_:=ast.Unparen(x).(*ast.Ident)
	if id==nil { return nil }
	v,_:=q.pkg().Info.ObjectOf(id).(*types.Var)
	return v
}

func (q *addressableReflectFaultPlan) method(call *ast.CallExpr) *ast.SelectorExpr {
	if call==nil { return nil }
	s,_:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
	if s==nil || q.pkg().Info.Selections[s]==nil { return nil }
	return s
}

func (q *addressableReflectFaultPlan) receiver(call *ast.CallExpr) *types.Var {
	if s:=q.method(call); s!=nil { return q.obj(s.X) }
	return nil
}

func (q *addressableReflectFaultPlan) into(x ast.Expr, op addressableReflectOp) *ast.CallExpr {
	n,_:=ast.Unparen(x).(*ast.CallExpr)
	if n==nil || q.values.calls[n]!=op { return nil }
	return n
}

// A checked expression-switch selector establishes a case fact only
// when the case cannot also be entered from its immediate predecessor.
// Go's fallthrough belongs to the direct case body (a label may wrap it),
// not to a nested switch's case or a nested function.
func reflectCaseDirectEntry(group *ast.BlockStmt, current *ast.CaseClause) bool {
	if group == nil || current == nil {
		return false
	}
	for i, raw := range group.List {
		if raw != current {
			continue
		}
		if i == 0 {
			return true
		}
		prior, ok := group.List[i-1].(*ast.CaseClause)
		if !ok || prior == nil {
			return false
		}
		for _, stmt := range prior.Body {
			for {
				label, ok := stmt.(*ast.LabeledStmt)
				if !ok {
					break
				}
				stmt = label.Stmt
			}
			if branch, ok := stmt.(*ast.BranchStmt); ok && branch.Tok == token.FALLTHROUGH {
				return false
			}
		}
		return true
	}
	return false
}

func (q *addressableReflectFaultPlan) inCase(n ast.Node, receiver *types.Var, kind uint64) *ast.CaseClause {
	if receiver==nil { return nil }
	for x:=q.parents[n]; x!=nil; x=q.parents[x] {
		a,_:=x.(*ast.CaseClause)
		if a==nil || len(a.List)!=1 { continue }
		group,_:=q.parents[a].(*ast.BlockStmt)
		s,_:=q.parents[group].(*ast.SwitchStmt)
		if s==nil || s.Body!=group || s.Init!=nil || q.receiver(q.into(s.Tag,reflectValueKind))!=receiver ||
			!reflectCaseDirectEntry(group,a) {
			continue
		}
		v:=q.pkg().Info.Types[a.List[0]].Value
		if v==nil || v.Kind()!=constant.Int { continue }
		k,ok:=constant.Uint64Val(v)
		if ok && k==kind {
			// No write to this descriptor inside its own case. Setting
			// its underlying field is not an assignment to the Value.
			valid:=true
			ast.Inspect(a,func(n ast.Node) bool {
				if ass,ok:=n.(*ast.AssignStmt); ok {
					for _,lhs:=range ass.Lhs {
						if q.obj(lhs)==receiver { valid=false }
					}
				}
				return valid
			})
			if valid { return a }
		}
	}
	return nil
}

func (q *addressableReflectFaultPlan) guardedValid(n ast.Node, receiver *types.Var) bool {
	if receiver==nil { return false }
	var positive func(ast.Expr,int) bool
	positive=func(x ast.Expr,depth int) bool {
		if depth<=0 { return false }
		if b,ok:=ast.Unparen(x).(*ast.BinaryExpr); ok {
			return b.Op==token.LAND && (positive(b.X,depth-1) || positive(b.Y,depth-1))
		}
		return q.receiver(q.into(x,reflectValueValid))==receiver
	}
	for p:=q.parents[n]; p!=nil; p=q.parents[p] {
		if s,ok:=p.(*ast.IfStmt); ok && s.Init==nil &&
			s.Body.Lbrace<n.Pos() && n.End()<=s.Body.Rbrace && positive(s.Cond,8) {
			stable:=true
			ast.Inspect(s.Body,func(n ast.Node) bool {
				if a,ok:=n.(*ast.AssignStmt); ok {
					for _,lhs:=range a.Lhs {
						if q.obj(lhs)==receiver { stable=false }
					}
				}
				return stable
			})
			if stable { return true }
		}
	}
	return false
}

func (q *addressableReflectFaultPlan) slice(n ast.Node, v *types.Var) bool {
	switch q.origins[v] {
	case reflectOriginOption:
		return q.inCase(n,v,23)!=nil
	case reflectOriginSliceCopy:
		return q.guardedValid(n,v)
	}
	return false
}

func (q *addressableReflectFaultPlan) expressionStatement(n ast.Node) (*ast.ExprStmt, *ast.BlockStmt, int) {
	s,_:=q.parents[reflectRecordOuter(n,q.parents)].(*ast.ExprStmt)
	if s==nil { return nil,nil,-1 }
	b,_:=q.parents[s].(*ast.BlockStmt)
	if b==nil { return nil,nil,-1 }
	for i,x:=range b.List { if x==s { return s,b,i } }
	return nil,nil,-1
}

func (q *addressableReflectFaultPlan) earlierMapAllocation(call *ast.CallExpr, v *types.Var) bool {
	a:=q.inCase(call,v,21)
	if a==nil { return false }
	for _,s:=range a.Body {
		check,_:=s.(*ast.IfStmt)
		if check==nil || check.Init!=nil || check.Else!=nil || check.End()>=call.Pos() ||
			q.receiver(q.into(check.Cond,reflectValueNil))!=v || len(check.Body.List)!=1 {
			continue
		}
		es,_:=check.Body.List[0].(*ast.ExprStmt)
		if es==nil { continue }
		set:=q.into(es.X,reflectValueSet)
		if q.receiver(set)!=v { continue }
		made:=q.into(set.Args[0],reflectMakeMap)
		if made==nil || q.receiver(q.into(made.Args[0],reflectValueType))!=v { continue }
		// Require the allocation test to be an unconditional preceding
		// case statement. No goto/label can skip it within this case.
		found:=false
		stable:=true
		for _,prev:=range a.Body {
			if prev==s { found=true; continue }
			if !found { continue }
			ast.Inspect(prev,func(n ast.Node) bool {
				switch x:=n.(type) {
				case *ast.LabeledStmt:
					stable=false
				case *ast.BranchStmt:
					if x.Tok==token.GOTO { stable=false }
				case *ast.CallExpr:
					// The final write's operands are evaluated before the
					// write itself. Inspect their calls too, while leaving
					// the one checked host call to the owning proof below.
					if x!=call && x.Pos()>=check.End() && x.Pos()<call.End() {
						switch q.values.calls[x] {
						case reflectValueString, reflectValueKind, reflectValueType, reflectValueValid:
						default:
							stable=false
						}
					}
				}
				return stable
			})
		}
		if stable { return true }
	}
	return false
}

func (q *addressableReflectFaultPlan) scalarIntCell(elem *ast.CallExpr) bool {
	v:=q.receiver(elem)
	if q.origins[v]!=reflectOriginOption || q.inCase(elem,v,22)==nil { return false }
	sel,_:=q.parents[reflectRecordOuter(elem,q.parents)].(*ast.SelectorExpr)
	if sel==nil { return false }
	op,_:=q.parents[reflectRecordOuter(sel,q.parents)].(*ast.CallExpr)
	if q.values.calls[op]!=reflectValueSetInt { return false }
	_,body,i:=q.expressionStatement(op)
	if body==nil || i<=0 { return false }
	prev,_:=body.List[i-1].(*ast.ExprStmt)
	if prev==nil { return false }
	set:=q.into(prev.X,reflectValueSet)
	if q.receiver(set)!=v { return false }
	makeInt:=q.into(set.Args[0],reflectNewInt)
	return makeInt!=nil && q.typeElemOwner(makeInt.Args[0])==v
}

func (q *addressableReflectFaultPlan) typeElemOwner(x ast.Expr) *types.Var {
	elem:=q.into(x,reflectTypeElem)
	if s:=q.method(elem); s!=nil { return q.receiver(q.into(s.X,reflectValueType)) }
	return nil
}

func (q *addressableReflectFaultPlan) exactlyFieldCall(n *ast.CallExpr, typ bool) bool {
	root,owner:=q.values.root.root,q.receiver(n)
	recv:=q.values.types.value
	if typ {
		if !q.types[owner] { return false }
		recv=q.values.types.typ
	} else if owner!=root {
		return false
	}
	i,fixed,ok:=checkedReflectCountIndex(q.pkg(),n,n.Args[0],owner,recv,q.parents)
	if typ && !ok {
		// The one proved Type descriptor came directly from this same
		// unchanged root Value. Its concrete struct's field count is
		// therefore also the root Value's NumField. Keep the identical
		// counted index proof; do not admit another descriptor or bound.
		i,fixed,ok=checkedReflectCountIndex(q.pkg(),n,n.Args[0],root,q.values.types.value,q.parents)
	}
	return ok && (!fixed || i<int64(len(q.values.root.fields)))
}

func (q *addressableReflectFaultPlan) findStorage() bool {
	p,root:=q.pkg(),q.values.root.root
	q.origins[root]=reflectOriginRoot
	type moved struct { to,from *types.Var; at ast.Node }
	var copies []moved
	defs:=map[*types.Var]int{}
	for n:=range ast.Preorder(q.values.root.decl.Body) {
		switch a:=n.(type) {
		case *ast.ValueSpec:
			for _,id:=range a.Names {
				v:=q.obj(id)
				if v!=nil && q.values.role(v.Type())=="value" && len(a.Values)!=0 { return false }
			}
		case *ast.AssignStmt:
			for i,lhs:=range a.Lhs {
				role:=q.values.role(p.Info.TypeOf(lhs))
				if role!="slots" && role!="value" && role!="type" { continue }
				if i>=len(a.Rhs) || a.Tok!=token.ASSIGN && a.Tok!=token.DEFINE { return false }
				x:=ast.Unparen(a.Rhs[i])
				if index,ok:=ast.Unparen(lhs).(*ast.IndexExpr); ok {
					if role!="value" || !q.maps[q.obj(index.X)] || q.into(x,reflectValueField)==nil ||
						!q.exactlyFieldCall(q.into(x,reflectValueField),false) {
						return false
					}
					continue
				}
				v:=q.obj(lhs)
				if v==nil { return false }
				defs[v]++
				switch role {
				case "slots":
					lit,_:=x.(*ast.CompositeLit)
					if lit==nil || len(lit.Elts)!=0 || a.Tok!=token.DEFINE || defs[v]!=1 { return false }
					q.maps[v]=true
				case "type":
					if q.receiver(q.into(x,reflectValueType))!=root || a.Tok!=token.DEFINE || defs[v]!=1 {
						return false
					}
					q.types[v]=true
				case "value":
					if v==root {
						if x!=q.values.root.elem || defs[v]!=1 { return false }
						continue
					}
					if lookup,ok:=x.(*ast.IndexExpr); ok && q.maps[q.obj(lookup.X)] {
						if q.origins[v]!=0 && q.origins[v]!=reflectOriginOption { return false }
						q.origins[v]=reflectOriginOption
					} else {
						from:=q.obj(x)
						if from==nil { return false }
						copies=append(copies,moved{v,from,a})
					}
				}
			}
		}
	}
	for _,a:=range copies {
		if q.origins[a.from]!=reflectOriginOption || q.inCase(a.at,a.from,23)==nil ||
			q.origins[a.to]!=0 && q.origins[a.to]!=reflectOriginSliceCopy {
			return false
		}
		q.origins[a.to]=reflectOriginSliceCopy
	}
	// The checked map may never be overwritten, have an unknown writer,
	// or be passed out of the scope. This proof does not assume pointer
	// identity for a copied or externally populated Map.
	return defs[root]==1
}

func (q *addressableReflectFaultPlan) optionKindAt(c *ast.CallExpr, v *types.Var, kind uint64) bool {
	return q.origins[v]==reflectOriginOption && q.inCase(c,v,kind)!=nil
}

func (q *addressableReflectFaultPlan) good(n *ast.CallExpr, op addressableReflectOp) bool {
	v:=q.receiver(n)
	switch op {
	case reflectRecordPointer,reflectValueString,reflectValueKind,reflectValueValid,reflectTypeKind,reflectTagLookup,reflectTagGet:
		return true
	case reflectValueCount:
		return v==q.values.root.root
	case reflectValueElem:
		return n==q.values.root.elem || q.scalarIntCell(n)
	case reflectValueType:
		return v==q.values.root.root || q.optionKindAt(n,v,22) || q.optionKindAt(n,v,21) || q.slice(n,v)
	case reflectValueField:
		return q.exactlyFieldCall(n,false)
	case reflectTypeField:
		return q.exactlyFieldCall(n,true)
	case reflectTypeElem:
		s:=q.method(n)
		if s==nil { return false }
		v=q.receiver(q.into(s.X,reflectValueType))
		return q.optionKindAt(n,v,22) || q.slice(n,v)
	case reflectValueBool:
		return q.optionKindAt(n,v,1)
	case reflectValueSetString:
		return q.optionKindAt(n,v,24)
	case reflectValueSetInt:
		s:=q.method(n)
		return s!=nil && q.scalarIntCell(q.into(s.X,reflectValueElem))
	case reflectValueLen:
		return q.slice(n,v)
	case reflectValueNil:
		return q.optionKindAt(n,v,21)
	case reflectValuePut:
		return q.earlierMapAllocation(n,v) && q.into(n.Args[0],reflectValueString)!=nil &&
			q.into(n.Args[1],reflectValueString)!=nil
	case reflectNewInt:
		return q.optionKindAt(n,q.typeElemOwner(n.Args[0]),22)
	case reflectZeroElem:
		return q.slice(n,q.typeElemOwner(n.Args[0]))
	case reflectMakeMap:
		return q.optionKindAt(n,q.receiver(q.into(n.Args[0],reflectValueType)),21)
	case reflectAppendOne:
		v=q.obj(n.Args[0])
		if !q.slice(n,v) { return false }
		return q.into(n.Args[1],reflectValueString)!=nil ||
			q.into(n.Args[1],reflectZeroElem)!=nil && q.typeElemOwner(q.into(n.Args[1],reflectZeroElem).Args[0])==v
	case reflectValueSet:
		x:=n.Args[0]
		if a:=q.into(x,reflectNewInt); a!=nil {
			return q.optionKindAt(n,v,22) && q.typeElemOwner(a.Args[0])==v
		}
		if a:=q.into(x,reflectMakeMap); a!=nil {
			return q.optionKindAt(n,v,21) && q.receiver(q.into(a.Args[0],reflectValueType))==v
		}
		a:=q.into(x,reflectAppendOne)
		return a!=nil && q.obj(a.Args[0])==v && q.slice(n,v)
	}
	return false
}

func proveAddressableReflectFaults(values *addressableReflectValuePlan) *addressableReflectFaultPlan {
	if values==nil || values.root==nil || len(values.calls)==0 {
		return nil
	}
	q:=&addressableReflectFaultPlan{values:values,checked:map[*ast.CallExpr]bool{},
		parents:parentNodes(values.root.decl.Body), maps:map[*types.Var]bool{},
		origins:map[*types.Var]reflectSlotOrigin{},types:map[*types.Var]bool{}}
	if !q.findStorage() { return nil }
	for call,op:=range values.calls {
		if !q.good(call,op) { return nil }
		q.checked[call]=true
	}
	return q
}
