package compiler

// Exact original source boundary for an explicit ordinary local
// readonly snapshot resource. This does not implement Go host effects,
// choose error roots or authorize a borrowed result. It authenticates
// the checked guarded fresh constructor and same direct source byte
// field view/void flag operation independently of the hand bridge.

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
)

const typedIRManualLocalReadonlySnapshotKind = "local_readonly_snapshot_v1"

func typedIRManualLocalResourceConstructMode(mode string)bool{
	return mode=="construct"||mode=="construct_checked"
}

type typedIRManualLocalReadonlyFailure struct{
	Return *ast.ReturnStmt
	Name *ast.Ident
	Root,Local *types.Var
	Guard *ast.IfStmt
	GuardName *ast.Ident
}

type typedIRManualLocalReadonlySource struct{
	Construct,Flag,Count,Read,Retire *typedIRManualLocalResourceMember
	FreshReturn *ast.ReturnStmt
	FreshAddress *ast.UnaryExpr
	FreshLiteral *ast.CompositeLit
	ConstructFailures []typedIRManualLocalReadonlyFailure
	FlagStore *ast.AssignStmt
	FlagField *types.Var
	FlagFieldIndex int
	ViewDecl *ast.AssignStmt
	View *types.Var
	ViewName *ast.Ident
	ViewSlice *ast.SliceExpr
	ViewField *types.Var
	ViewFieldIndex int
	ViewReturn *ast.ReturnStmt
	ViewFailures []typedIRManualLocalReadonlyFailure
}

func typedIRManualLocalReadonlyParents(node ast.Node)map[ast.Node]ast.Node{
	out:=map[ast.Node]ast.Node{}
	var stack []ast.Node
	ast.Inspect(node,func(n ast.Node)bool{
		if n==nil{stack=stack[:len(stack)-1];return true}
		if len(stack)>0{out[n]=stack[len(stack)-1]}
		stack=append(stack,n);return true
	})
	return out
}

func typedIRManualLocalReadonlyNil(info *types.Info,x ast.Expr)bool{
	if info==nil||x==nil{return false}
	id,_:=ast.Unparen(x).(*ast.Ident)
	return id!=nil&&info.Uses[id]==types.Universe.Lookup("nil")&&info.Types[id].IsNil()
}

func typedIRManualLocalReadonlyFailureFor(pkg *Package,d *ast.FuncDecl,ret *ast.ReturnStmt,
	parents map[ast.Node]ast.Node,localAllowed bool)(typedIRManualLocalReadonlyFailure,bool){
	var out typedIRManualLocalReadonlyFailure
	if pkg==nil||pkg.Type==nil||pkg.Info==nil||d==nil||d.Body==nil||ret==nil||len(ret.Results)!=2||
		!typedIRManualLocalReadonlyNil(pkg.Info,ret.Results[0])||typedIRManualLocalReadonlyNil(pkg.Info,ret.Results[1]){
		return out,false
	}
	info:=pkg.Info
	name,_:=ast.Unparen(ret.Results[1]).(*ast.Ident)
	if name==nil{return out,false}
	v,_:=info.Uses[name].(*types.Var)
	if v==nil||v.Pkg()!=pkg.Type||!typedIRMethodSiteIdentical(v.Type(),types.Universe.Lookup("error").Type()){
		return out,false
	}
	out.Return,out.Name=ret,name
	if v.Parent()==pkg.Type.Scope()&&pkg.Type.Scope().Lookup(v.Name())==v{
		// Later exact source/native/host error-root custody must prove
		// this original canonical variable, not a created error by text.
		out.Root=v
		return out,true
	}
	if !localAllowed{return typedIRManualLocalReadonlyFailure{},false}
	body,_:=parents[ret].(*ast.BlockStmt)
	if body==nil||len(body.List)==0||body.List[len(body.List)-1]!=ret{return typedIRManualLocalReadonlyFailure{},false}
	guard,_:=parents[body].(*ast.IfStmt)
	if guard==nil||guard.Body!=body||guard.Init!=nil||guard.Else!=nil{return typedIRManualLocalReadonlyFailure{},false}
	cond,_:=ast.Unparen(guard.Cond).(*ast.BinaryExpr)
	if cond==nil||cond.Op!=token.NEQ{return typedIRManualLocalReadonlyFailure{},false}
	var guardName *ast.Ident
	if typedIRManualLocalReadonlyNil(info,cond.X){guardName,_=ast.Unparen(cond.Y).(*ast.Ident)}
	if typedIRManualLocalReadonlyNil(info,cond.Y){guardName,_=ast.Unparen(cond.X).(*ast.Ident)}
	if guardName==nil||info.Uses[guardName]!=v{return typedIRManualLocalReadonlyFailure{},false}
	// The local error slot must never have had its address taken in
	// the original constructor, even before this guard. Otherwise an
	// alias could reset the slot between its nonnil test and return
	// without using the tested local identifier in the guard body.
	bad:=false
	ast.Inspect(d.Body,func(n ast.Node)bool{
		if bad{return false}
		if addr,ok:=n.(*ast.UnaryExpr);ok&&addr.Op==token.AND{
			id,_:=ast.Unparen(addr.X).(*ast.Ident)
			if id!=nil&&info.Uses[id]==v{bad=true}
		}
		return !bad
	})
	if bad{return typedIRManualLocalReadonlyFailure{},false}
	// Actual same local error variable is not reset, addressed,
	// captured or otherwise sampled between the true test and return.
	ast.Inspect(body,func(n ast.Node)bool{
		if bad{return false}
		if id,ok:=n.(*ast.Ident);ok&&(info.Uses[id]==v||info.Defs[id]==v)&&id!=name{bad=true}
		switch n.(type){case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:bad=true}
		return !bad
	})
	if bad{return typedIRManualLocalReadonlyFailure{},false}
	out.Local,out.Guard,out.GuardName=v,guard,guardName
	return out,true
}

func typedIRManualLocalReadonlyFresh(s *typedIRManualLocalResourceSource,
	out *typedIRManualLocalReadonlySource)error{
	fail:=func()error{return fmt.Errorf("unproved original local readonly snapshot constructor source")}
	m:=out.Construct
	if s==nil||m==nil||m.Mode!="construct_checked"||m.Decl==nil||m.Decl.Body==nil||m.Decl.Recv!=nil{return fail()}
	d,info:=m.Decl,s.owner.Info
	parents:=typedIRManualLocalReadonlyParents(d.Body)
	ptr:=types.NewPointer(s.named)
	bad:=false
	ast.Inspect(d.Body,func(n ast.Node)bool{
		if bad{return false}
		switch x:=n.(type){
		case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:
			bad=true
		case *ast.ReturnStmt:
			if len(x.Results)!=2{bad=true;break}
			if typedIRManualLocalReadonlyNil(info,x.Results[0]){
				failure,ok:=typedIRManualLocalReadonlyFailureFor(s.owner,d,x,parents,true)
				if !ok{bad=true;break}
				out.ConstructFailures=append(out.ConstructFailures,failure);break
			}
			if out.FreshReturn!=nil||!typedIRManualLocalReadonlyNil(info,x.Results[1]){bad=true;break}
			addr,_:=ast.Unparen(x.Results[0]).(*ast.UnaryExpr)
			if addr==nil||addr.Op!=token.AND||!typedIRMethodSiteIdentical(info.TypeOf(addr),ptr){bad=true;break}
			lit,_:=ast.Unparen(addr.X).(*ast.CompositeLit)
			if lit==nil||lit.Type==nil||!typedIRMethodSiteIdentical(info.TypeOf(lit),s.named){bad=true;break}
			name,_:=ast.Unparen(lit.Type).(*ast.Ident)
			if name==nil||info.Uses[name]!=s.named.Obj(){bad=true;break}
			record,_:=s.named.Underlying().(*types.Struct)
			fields:=map[int]bool{}
			for _,item:=range lit.Elts{
				kv,ok:=item.(*ast.KeyValueExpr)
				if !ok{bad=true;break}
				key,_:=ast.Unparen(kv.Key).(*ast.Ident)
				if key==nil{bad=true;break}
				field,_:=info.Uses[key].(*types.Var)
				j,ok:=typedIRManualLocalReadonlyDirectField(record,field)
				if !ok||fields[j]||info.TypeOf(kv.Value)==nil||!types.AssignableTo(info.TypeOf(kv.Value),field.Type()){
					bad=true;break
				}
				fields[j]=true
			}
			if bad{break}
			out.FreshReturn,out.FreshAddress,out.FreshLiteral=x,addr,lit
		}
		return !bad
	})
	if bad||out.FreshReturn==nil||out.FreshAddress==nil||out.FreshLiteral==nil||len(out.ConstructFailures)==0{return fail()}
	// No other construction, whole value, hidden resource header or
	// nominal type use occurs anywhere in the original body. Checked
	// failure nil may carry a contextual *T type, but is not a header.
	ast.Inspect(d.Body,func(n ast.Node)bool{
		if bad{return false}
		if id,ok:=n.(*ast.Ident);ok&&info.Uses[id]==s.named.Obj()&&id!=ast.Unparen(out.FreshLiteral.Type){bad=true}
		if x,ok:=n.(ast.Expr);ok{
			t:=info.TypeOf(x)
			if typedIRMethodSiteIdentical(t,s.named)&&x!=out.FreshLiteral&&x!=ast.Unparen(out.FreshLiteral.Type){bad=true}
			if typedIRMethodSiteIdentical(t,ptr)&&x!=out.FreshAddress&&!typedIRManualLocalReadonlyNil(info,x){bad=true}
		}
		return !bad
	})
	if bad{return fail()}
	return nil
}

func typedIRManualLocalReadonlyDirectField(record *types.Struct,field *types.Var)(int,bool){
	if record==nil||field==nil||!field.IsField()||field.Embedded(){return 0,false}
	for j:=0;j<record.NumFields();j++{if record.Field(j)==field{return j,true}}
	return 0,false
}

// Actual direct same nominal receiver field selection, no promotion,
// pointer alias or unknown accessor.
func typedIRManualLocalReadonlyField(s *typedIRManualLocalResourceSource,m *typedIRManualLocalResourceMember,
	selector *ast.SelectorExpr)(*types.Var,int,bool){
	if selector==nil||selector.Sel==nil{return nil,0,false}
	info:=s.owner.Info
	recv,_:=ast.Unparen(selector.X).(*ast.Ident)
	if recv==nil||m.Signature==nil||m.Signature.Recv()==nil||info.Uses[recv]!=m.Signature.Recv(){return nil,0,false}
	field,_:=info.Uses[selector.Sel].(*types.Var)
	record,_:=s.named.Underlying().(*types.Struct)
	index,ok:=typedIRManualLocalReadonlyDirectField(record,field)
	sel:=info.Selections[selector]
	if !ok||sel==nil||sel.Kind()!=types.FieldVal||sel.Obj()!=field||len(sel.Index())!=1||sel.Index()[0]!=index||
		!typedIRMethodSiteIdentical(sel.Recv(),m.Signature.Recv().Type())||
		!typedIRMethodSiteIdentical(info.TypeOf(selector),field.Type()){return nil,0,false}
	return field,index,true
}

func typedIRManualLocalReadonlyFlag(s *typedIRManualLocalResourceSource,out *typedIRManualLocalReadonlySource)error{
	fail:=func()error{return fmt.Errorf("unproved original local readonly snapshot flag setter source")}
	m:=out.Flag
	if m==nil||m.Mode!="operation_void"||m.Decl==nil||m.Decl.Body==nil||len(m.Decl.Body.List)!=1{return fail()}
	a,ok:=m.Decl.Body.List[0].(*ast.AssignStmt)
	if !ok||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1{return fail()}
	sel,_:=ast.Unparen(a.Lhs[0]).(*ast.SelectorExpr)
	value,_:=ast.Unparen(a.Rhs[0]).(*ast.Ident)
	field,index,ok:=typedIRManualLocalReadonlyField(s,m,sel)
	if !ok||value==nil||s.owner.Info.Uses[value]!=m.Signature.Params().At(0)||
		!typedIRMethodSiteIdentical(field.Type(),types.Typ[types.Bool]){return fail()}
	out.FlagStore,out.FlagField,out.FlagFieldIndex=a,field,index
	return nil
}

// A direct byte read can flow as ordinary copied scalar. It cannot
// become a write/address target, including within a containing Place.
func typedIRManualLocalReadonlyReadUse(parents map[ast.Node]ast.Node,x ast.Node)bool{
	child:=x
	for ancestor:=parents[child];ancestor!=nil;child,ancestor=ancestor,parents[ancestor]{
		switch a:=ancestor.(type){
		case *ast.UnaryExpr:if a.Op==token.AND{return false}
		case *ast.IncDecStmt:return false
		case *ast.AssignStmt:
			for _,lhs:=range a.Lhs{if child==lhs{return false}}
		case *ast.RangeStmt:
			if child==a.Key||child==a.Value{return false}
		case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:return false
		}
	}
	return true
}

func typedIRManualLocalReadonlyRead(s *typedIRManualLocalResourceSource,out *typedIRManualLocalReadonlySource)error{
	fail:=func()error{return fmt.Errorf("unproved original local readonly snapshot borrowed byte view source")}
	m:=out.Read
	if m==nil||m.Mode!="read_view"||m.Decl==nil||m.Decl.Body==nil{return fail()}
	info,d:=s.owner.Info,m.Decl
	bytesType:=types.NewSlice(types.Typ[types.Uint8])
	parents:=typedIRManualLocalReadonlyParents(d.Body)
	for _,stmt:=range d.Body.List{
		a,ok:=stmt.(*ast.AssignStmt)
		if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{continue}
		slice,_:=ast.Unparen(a.Rhs[0]).(*ast.SliceExpr)
		if slice==nil||slice.Slice3||slice.Low==nil||slice.High==nil||slice.Max!=nil||
			!typedIRMethodSiteIdentical(info.TypeOf(slice),bytesType){continue}
		selector,_:=ast.Unparen(slice.X).(*ast.SelectorExpr)
		field,index,ok:=typedIRManualLocalReadonlyField(s,m,selector)
		if !ok||!typedIRMethodSiteIdentical(field.Type(),bytesType){continue}
		name,_:=ast.Unparen(a.Lhs[0]).(*ast.Ident)
		if name==nil||name.Name=="_"||out.ViewDecl!=nil{return fail()}
		view,_:=info.Defs[name].(*types.Var)
		if view==nil||!typedIRMethodSiteIdentical(view.Type(),bytesType){return fail()}
		out.ViewDecl,out.View,out.ViewName,out.ViewSlice=a,view,name,slice
		out.ViewField,out.ViewFieldIndex=field,index
	}
	if out.ViewDecl==nil||out.ViewField==nil{return fail()}
	bad:=false
	ast.Inspect(d.Body,func(n ast.Node)bool{
		if bad{return false}
		switch x:=n.(type){
		case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt:bad=true
		case *ast.ReturnStmt:
			if len(x.Results)!=2{bad=true;break}
			if typedIRManualLocalReadonlyNil(info,x.Results[0]){
				failure,ok:=typedIRManualLocalReadonlyFailureFor(s.owner,d,x,parents,false)
				if !ok{bad=true;break}
				out.ViewFailures=append(out.ViewFailures,failure);break
			}
			id,_:=ast.Unparen(x.Results[0]).(*ast.Ident)
			if out.ViewReturn!=nil||id==nil||info.Uses[id]!=out.View||!typedIRManualLocalReadonlyNil(info,x.Results[1]){
				bad=true;break
			}
			out.ViewReturn=x
		case *ast.Ident:
			obj:=info.Uses[x]
			switch obj{
			case m.Signature.Recv():
				sel,_:=parents[x].(*ast.SelectorExpr)
				if sel==nil||sel.X!=x{bad=true;break}
				if _,_,ok:=typedIRManualLocalReadonlyField(s,m,sel);!ok||!typedIRManualLocalReadonlyReadUse(parents,sel){bad=true}
			case out.ViewField:
				sel,_:=parents[x].(*ast.SelectorExpr)
				if sel==nil||sel.Sel!=x||sel!=ast.Unparen(out.ViewSlice.X){bad=true}
			case out.View:
				switch y:=parents[x].(type){
				case *ast.ReturnStmt:
					if y!=out.ViewReturn||len(y.Results)!=2||ast.Unparen(y.Results[0])!=x{bad=true}
				case *ast.IndexExpr:
					if y.X!=x||!typedIRManualLocalReadonlyReadUse(parents,y){bad=true}
				case *ast.SliceExpr:
					if y.X!=x||y.Slice3||y.Max!=nil{bad=true;break}
					rng,_:=parents[y].(*ast.RangeStmt)
					if rng==nil||rng.X!=y{bad=true}
				case *ast.RangeStmt:if y.X!=x{bad=true}
				case *ast.CallExpr:
					fn,_:=ast.Unparen(y.Fun).(*ast.Ident)
					if fn==nil||info.Uses[fn]!=types.Universe.Lookup("len")||len(y.Args)!=1||y.Args[0]!=x||y.Ellipsis.IsValid(){bad=true}
				default:bad=true
				}
			}
		}
		return !bad
	})
	if bad||out.ViewReturn==nil||len(out.ViewFailures)==0{return fail()}
	return nil
}

func prepareTypedIRManualLocalReadonlySnapshotSource(s *typedIRManualLocalResourceSource)(*typedIRManualLocalReadonlySource,error){
	fail:=func()(*typedIRManualLocalReadonlySource,error){return nil,fmt.Errorf("different explicit ordinary local readonly snapshot source roster")}
	if s==nil||s.spec.Kind!=typedIRManualLocalReadonlySnapshotKind||s.owner==nil||s.owner.Info==nil||s.named==nil||
		len(s.members)!=5||len(s.ownedBodies)!=0||len(s.callbacks)!=0||len(s.edges)!=0{return fail()}
	out:=&typedIRManualLocalReadonlySource{}
	for _,op:=range s.spec.Operations{
		m:=s.byRole[op.Role]
		if m==nil||s.members[m.Origin]!=m{return fail()}
		var slot **typedIRManualLocalResourceMember
		switch m.Mode{
		case "construct_checked":slot=&out.Construct
		case "operation_void":slot=&out.Flag
		case "operation":
			if m.Signature.Params().Len()!=0||m.Signature.Results().Len()!=1||
				!typedIRMethodSiteIdentical(m.Signature.Results().At(0).Type(),types.Typ[types.Uint64]){return fail()}
			slot=&out.Count
		case "read_view":slot=&out.Read
		case "retire":slot=&out.Retire
		default:return fail()
		}
		if *slot!=nil{return fail()};*slot=m
	}
	if out.Construct==nil||out.Construct!=s.construct||out.Flag==nil||out.Count==nil||out.Read==nil||
		out.Retire==nil||out.Retire!=s.retire{return fail()}
	if err:=typedIRManualLocalReadonlyFresh(s,out);err!=nil{return nil,err}
	if err:=typedIRManualLocalReadonlyFlag(s,out);err!=nil{return nil,err}
	if err:=typedIRManualLocalReadonlyRead(s,out);err!=nil{return nil,err}
	return out,nil
}
