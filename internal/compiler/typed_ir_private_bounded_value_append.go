package compiler

// Checked private bounded-count nonspread value append, distinct from
// the existing no-growth readonly byte-spread proof. The source admits
// only uninitialized private []T value-record storage, a finite ordinary
// counted loop with one original append, and no observable capacity or
// backing aliases while it grows. A later exact nonescaping local
// capture-free callable may synchronously use the same sampled header.
// Any body not meeting this deliberately narrow proof still needs the
// existing authenticated Go heap growth profile. No package or fixture
// identity special case, arbitrary growth model, or provider authority.

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"sort"
)

const typedIRPrivateValueAppendMaxTrips int64 = 4096
const typedIRPrivateValueAppendMaxBytes int64 = 64 << 20

type typedIRPrivateAppendSourceUse struct {
	kind string
	node ast.Node
	ident *ast.Ident
}
type typedIRPrivateAppendCallableSource struct {
	variable, parameter *types.Var
	assign *ast.AssignStmt
	literal *ast.FuncLit
	uses map[*ast.Ident]typedIRPrivateAppendSourceUse
	calls []*ast.CallExpr
}
type typedIRPrivateAppendCallSource struct {
	call *ast.CallExpr
	callee *typedIRPrivateAppendCallableSource
}
type typedIRPrivateBoundedValueAppendSource struct {
	pkg *Package
	decl *ast.FuncDecl
	origin *types.Func
	dst, counter *types.Var
	slice *types.Slice
	elem types.Type
	spec *ast.ValueSpec
	loop *ast.ForStmt
	init *ast.AssignStmt
	cond *ast.BinaryExpr
	post *ast.IncDecStmt
	appendCall *ast.CallExpr
	appendAssign *ast.AssignStmt
	start, bound int64
	uses map[*ast.Ident]typedIRPrivateAppendSourceUse
	postCalls []typedIRPrivateAppendCallSource
}

func typedIRPrivateAppendBuiltin(info *types.Info,n ast.Expr,name string)bool{
	id,ok:=ast.Unparen(n).(*ast.Ident)
	return ok&&info.Uses[id]==types.Universe.Lookup(name)
}
func typedIRPrivateAppendUse(info *types.Info,n ast.Expr,v *types.Var)bool{
	id,ok:=ast.Unparen(n).(*ast.Ident)
	return ok&&v!=nil&&info.Uses[id]==v
}
func typedIRPrivateAppendConst(info *types.Info,n ast.Expr)(int64,bool){
	tv,ok:=info.Types[ast.Unparen(n)]
	if !ok||tv.Value==nil||tv.Value.Kind()!=constant.Int{return 0,false}
	return constant.Int64Val(tv.Value)
}
func typedIRPrivateAppendSingleShort(info *types.Info,n ast.Stmt)(*ast.AssignStmt,*types.Var){
	a,ok:=n.(*ast.AssignStmt)
	if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{return nil,nil}
	id,ok:=a.Lhs[0].(*ast.Ident)
	if !ok{return nil,nil}
	v,_:=info.Defs[id].(*types.Var)
	if v==nil||v.Name()=="_"||v.Pos()!=id.Pos(){return nil,nil}
	return a,v
}
func typedIRPrivateAppendContains(info *types.Info,n ast.Node,vars map[*types.Var]bool)bool{
	found:=false
	ast.Inspect(n,func(x ast.Node)bool{
		if id,ok:=x.(*ast.Ident);ok{
			v,_:=info.Uses[id].(*types.Var)
			if vars[v]{found=true;return false}
		}
		return !found
	})
	return found
}

func typedIRPrivateAppendValueType(t types.Type, active map[types.Type]bool) bool {
	if t == nil || active[t] { return false }
	active[t] = true
	defer delete(active,t)
	switch x:=t.Underlying().(type){
	case *types.Basic:
		return x.Info()&types.IsUntyped==0 && x.Kind()!=types.Uintptr &&
			(x.Kind()==types.Bool || x.Info()&types.IsInteger!=0 && x.Kind()!=types.UnsafePointer)
	case *types.Array:
		return x.Len()>=0 && typedIRPrivateAppendValueType(x.Elem(),active)
	case *types.Struct:
		for j:=0;j<x.NumFields();j++{
			if !typedIRPrivateAppendValueType(x.Field(j).Type(),active){return false}
		}
		return true
	}
	return false
}
func typedIRPrivateAppendParents(n ast.Node)map[ast.Node]ast.Node{
	out:=map[ast.Node]ast.Node{}
	stack:=[]ast.Node{}
	ast.Inspect(n,func(x ast.Node)bool{
		if x==nil{stack=stack[:len(stack)-1];return true}
		if len(stack)>0{out[x]=stack[len(stack)-1]}
		stack=append(stack,x)
		return true
	})
	return out
}
func typedIRPrivateAppendInside(parents map[ast.Node]ast.Node,n,owner ast.Node)bool{
	for x:=n;x!=nil;x=parents[x]{if x==owner{return true}}
	return false
}
func typedIRPrivateAppendInLiteral(parents map[ast.Node]ast.Node,n ast.Node)bool{
	for x:=n;x!=nil;x=parents[x]{if _,yes:=x.(*ast.FuncLit);yes{return true}}
	return false
}
func typedIRPrivateAppendTopLevel(decl *ast.FuncDecl,n ast.Node)bool{
	for _,x:=range decl.Body.List{if x==n{return true}}
	return false
}
func typedIRPrivateAppendNil(info *types.Info,n ast.Expr)bool{
	id,ok:=ast.Unparen(n).(*ast.Ident)
	return ok&&info.Uses[id]==types.Universe.Lookup("nil")
}
func typedIRPrivateAppendUnsafe(info *types.Info,id *ast.Ident)bool{
	obj:=info.Uses[id]
	if obj==nil{return false}
	pn,_:=obj.(*types.PkgName)
	return obj.Pkg()==types.Unsafe||pn!=nil&&pn.Imported()==types.Unsafe||
		types.Unsafe.Scope().Lookup(obj.Name())==obj
}

// A whole element value has no reference fields in the first proof.
// Its copied value/ordinary field/index use may leave the function;
// an actual address, nested array slice, or implicit pointer-method
// receiver of the destination backing may not.
func typedIRPrivateAppendSafeIndex(info *types.Info, parents map[ast.Node]ast.Node, id *ast.Ident)(*ast.IndexExpr,bool){
	index,ok:=parents[id].(*ast.IndexExpr)
	if !ok||index.X!=id{return nil,false}
	var current ast.Node=index
	for {
		next:=parents[current]
		switch x:=next.(type){
		case *ast.ParenExpr:
			if x.X!=current{return nil,false}
		case *ast.SelectorExpr:
			if x.X!=current{return index,true}
			s:=info.Selections[x]
			if s==nil||s.Kind()!=types.FieldVal||s.Indirect(){return nil,false}
		case *ast.IndexExpr:
			if x.X!=current{return index,true}
			t:=info.TypeOf(x.X)
			if t==nil{return nil,false}
			if _,yes:=t.Underlying().(*types.Array);!yes{return nil,false}
		case *ast.SliceExpr:
			if x.X==current{return nil,false};return index,true
		case *ast.UnaryExpr:
			if x.X==current&&x.Op==token.AND{return nil,false};return index,true
		case *ast.StarExpr:
			return nil,false
		default:
			return index,true
		}
		current=next
	}
}

// Source uses of the actual slice header in the post-growth region
// or the separately checked synchronous callable. This permits only
// nilness/length, ordinary complete element values and ordinary
// nonescaping element field/index operations, and ordinary value
// range in the caller. No capacity or extra-capacity slice view.
func typedIRPrivateAppendReadUse(info *types.Info,parents map[ast.Node]ast.Node,id *ast.Ident,allowRange bool)(typedIRPrivateAppendSourceUse,bool){
	switch x:=parents[id].(type){
	case *ast.CallExpr:
		if len(x.Args)==1&&x.Args[0]==id&&!x.Ellipsis.IsValid()&&typedIRPrivateAppendBuiltin(info,x.Fun,"len"){
			return typedIRPrivateAppendSourceUse{"len",x,id},true
		}
	case *ast.BinaryExpr:
		if (x.Op==token.EQL||x.Op==token.NEQ)&&
			(x.X==id&&typedIRPrivateAppendNil(info,x.Y)||x.Y==id&&typedIRPrivateAppendNil(info,x.X)){
			return typedIRPrivateAppendSourceUse{"nil",x,id},true
		}
	case *ast.IndexExpr:
		if index,ok:=typedIRPrivateAppendSafeIndex(info,parents,id);ok{
			return typedIRPrivateAppendSourceUse{"index",index,id},true
		}
	case *ast.RangeStmt:
		if allowRange&&x.X==id{
			return typedIRPrivateAppendSourceUse{"range",x,id},true
		}
	}
	return typedIRPrivateAppendSourceUse{},false
}

// Only an actual top-level local callable declaration with one []T
// value parameter, no results/captures/rebinding/escape, and no
// capacity, arbitrary call or header escape in its original body.
func typedIRPrivateAppendCallableFor(r *typedIRPrivateBoundedValueAppendSource,parents map[ast.Node]ast.Node,call *ast.CallExpr)(*typedIRPrivateAppendCallableSource,bool){
	info:=r.pkg.Info
	fun,ok:=call.Fun.(*ast.Ident)
	if !ok||call.Ellipsis.IsValid()||len(call.Args)!=1{return nil,false}
	v,_:=info.Uses[fun].(*types.Var)
	if v==nil||v.Pkg()!=r.pkg.Type{return nil,false}
	var assign *ast.AssignStmt
	var literal *ast.FuncLit
	for _,s:=range r.decl.Body.List{
		a,other:=typedIRPrivateAppendSingleShort(info,s)
		if other!=v{continue}
		if assign!=nil||a==nil{return nil,false}
		assign=a
		literal,_=a.Rhs[0].(*ast.FuncLit)
	}
	if assign==nil||literal==nil||literal.Body==nil||assign.End()>=call.Pos()||
		literal.Type==nil||literal.Type.Params==nil||len(literal.Type.Params.List)!=1{return nil,false}
	sig,_:=info.TypeOf(literal).(*types.Signature)
	if sig==nil||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=0||
		!types.Identical(sig.Params().At(0).Type(),r.dst.Type())||
		!types.Identical(v.Type(),sig){return nil,false}
	field:=literal.Type.Params.List[0]
	if len(field.Names)!=1||info.Defs[field.Names[0]]!=sig.Params().At(0){return nil,false}
	param:=sig.Params().At(0)
	locals:=map[*types.Var]bool{param:true}
	ast.Inspect(literal,func(n ast.Node)bool{
		if id,ok:=n.(*ast.Ident);ok{if x,yes:=info.Defs[id].(*types.Var);yes{locals[x]=true}}
		return true
	})
	out:=&typedIRPrivateAppendCallableSource{variable:v,parameter:param,assign:assign,literal:literal,
		uses:map[*ast.Ident]typedIRPrivateAppendSourceUse{}}
	valid:=true
	ast.Inspect(literal.Body,func(n ast.Node)bool{
		if !valid{return false}
		switch x:=n.(type){
		case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.LabeledStmt,*ast.SendStmt,*ast.SelectStmt:
			valid=false
		case *ast.BranchStmt:
			if x.Tok==token.GOTO||x.Label!=nil{valid=false}
		case *ast.CallExpr:
			if typedIRPrivateAppendBuiltin(info,x.Fun,"len"){break}
			tv:=info.Types[x.Fun]
			if !tv.IsType()||len(x.Args)!=1||x.Ellipsis.IsValid()||
				!typedIRPrivateAppendValueType(info.TypeOf(x),map[types.Type]bool{}){valid=false}
		case *ast.Ident:
			if typedIRPrivateAppendUnsafe(info,x){valid=false;break}
			if obj,yes:=info.Uses[x].(*types.Var);yes{
				if obj.IsField(){break}
				if !locals[obj]{valid=false;break}
				if obj==param{
					use,ok:=typedIRPrivateAppendReadUse(info,parents,x,false)
					if !ok{valid=false;break}
					out.uses[x]=use
				}
			}
		}
		return valid
	})
	if !valid{return nil,false}
	// Every other use of this exact local callable is another ordinary
	// direct source invocation; assignment, closure capture, return,
	// method value, passing it elsewhere or storing it is not allowed.
	ast.Inspect(r.decl.Body,func(n ast.Node)bool{
		if !valid{return false}
		id,ok:=n.(*ast.Ident)
		if !ok||info.Uses[id]!=v{return true}
		c,ok:=parents[id].(*ast.CallExpr)
		valid=ok&&c.Fun==id&&len(c.Args)==1&&!c.Ellipsis.IsValid()&&
			!typedIRPrivateAppendInLiteral(parents,c)&&c.Pos()>assign.End()
		if valid{out.calls=append(out.calls,c)}
		return valid
	})
	sort.Slice(out.calls,func(i,j int)bool{return out.calls[i].Pos()<out.calls[j].Pos()})
	return out,valid
}

// Source-only theorem. The actual final IR binding and complete use
// census are separate; this helper grants no growth renderer.
func typedIRPrivateBoundedValueAppendSourceFor(pkg *Package,decl *ast.FuncDecl,call *ast.CallExpr)(*typedIRPrivateBoundedValueAppendSource,error){
	fail:=func(reason string)(*typedIRPrivateBoundedValueAppendSource,error){
		return nil,fmt.Errorf("unproved checked bounded private value append (%s)",reason)
	}
	if pkg==nil||pkg.Type==nil||pkg.Info==nil||decl==nil||decl.Name==nil||decl.Body==nil||
		decl.Recv!=nil||call==nil||len(call.Args)!=2||call.Ellipsis.IsValid(){return fail("source")}
	info:=pkg.Info
	origin,_:=info.Defs[decl.Name].(*types.Func)
	if origin==nil||origin.Origin()!=origin||origin.Pkg()!=pkg.Type||origin.Parent()!=pkg.Type.Scope()||
		pkg.Type.Scope().Lookup(origin.Name())!=origin{return fail("checked-origin")}
	sig,_:=origin.Type().(*types.Signature)
	if sig==nil||sig.Recv()!=nil||sig.TypeParams().Len()!=0||!typedIRPrivateAppendBuiltin(info,call.Fun,"append"){
		return fail("ordinary-nongeneric-append")
	}
	base,ok:=call.Args[0].(*ast.Ident)
	if !ok{return fail("actual-local-destination")}
	dst,_:=info.Uses[base].(*types.Var)
	if dst==nil{return fail("actual-local-destination")}
	slice,ok:=types.Unalias(dst.Type()).(*types.Slice)
	if !ok||!types.Identical(info.TypeOf(call),dst.Type())||
		!types.Identical(info.TypeOf(call.Args[1]),slice.Elem())||
		!typedIRPrivateAppendValueType(slice.Elem(),map[types.Type]bool{}){
		return fail("ordinary-nonreference-value-element")
	}
	parents:=typedIRPrivateAppendParents(decl.Body)
	appendAssign,ok:=parents[call].(*ast.AssignStmt)
	if !ok||appendAssign.Tok!=token.ASSIGN||len(appendAssign.Lhs)!=1||len(appendAssign.Rhs)!=1||
		appendAssign.Rhs[0]!=call{return fail("sole-destination-assignment")}
	target,ok:=appendAssign.Lhs[0].(*ast.Ident)
	if !ok||info.Uses[target]!=dst{return fail("sole-destination-assignment")}
	var loop *ast.ForStmt
	for n:=parents[appendAssign];n!=nil;n=parents[n]{
		switch x:=n.(type){
		case *ast.BlockStmt,*ast.IfStmt:
			continue
		case *ast.ForStmt:
			loop=x
		default:
			return fail("ordinary-bounded-loop-body")
		}
		break
	}
	if loop==nil||!typedIRPrivateAppendTopLevel(decl,loop)||loop.Body==nil||
		!typedIRPrivateAppendInside(parents,appendAssign,loop.Body){return fail("ordinary-bounded-loop")}
	var spec *ast.ValueSpec
	for _,s:=range decl.Body.List{
		d,ok:=s.(*ast.DeclStmt)
		if !ok{continue}
		g,ok:=d.Decl.(*ast.GenDecl)
		if !ok||g.Tok!=token.VAR{continue}
		for _,row:=range g.Specs{
			v,ok:=row.(*ast.ValueSpec)
			if !ok{continue}
			for _,id:=range v.Names{
				if info.Defs[id]!=dst{continue}
				if spec!=nil||len(v.Names)!=1||len(v.Values)!=0||v.Type==nil||v.End()>=loop.Pos(){
					return fail("private-explicit-zero-slice")
				}
				spec=v
			}
		}
	}
	if spec==nil{return fail("private-explicit-zero-slice")}
	init,counter:=typedIRPrivateAppendSingleShort(info,loop.Init)
	if init==nil||counter==nil{return fail("actual-counted-loop-init")}
	basic,ok:=types.Unalias(counter.Type()).(*types.Basic)
	if !ok||basic.Info()&types.IsInteger==0||basic.Info()&types.IsUntyped!=0||basic.Kind()==types.Uintptr{
		return fail("actual-ordinary-integer-counter")
	}
	start,ok:=typedIRPrivateAppendConst(info,init.Rhs[0])
	cond,ok2:=loop.Cond.(*ast.BinaryExpr)
	if !ok||start<0||!ok2||cond.Op!=token.LSS||!typedIRPrivateAppendUse(info,cond.X,counter){
		return fail("actual-counted-loop-condition")
	}
	bound,ok:=typedIRPrivateAppendConst(info,cond.Y)
	post,ok2:=loop.Post.(*ast.IncDecStmt)
	if !ok||bound<start||bound-start>typedIRPrivateValueAppendMaxTrips||!ok2||post.Tok!=token.INC||
		!typedIRPrivateAppendUse(info,post.X,counter){return fail("actual-counted-loop-post-bound")}
	out:=&typedIRPrivateBoundedValueAppendSource{pkg:pkg,decl:decl,origin:origin,dst:dst,counter:counter,
		slice:slice,elem:slice.Elem(),spec:spec,loop:loop,init:init,cond:cond,post:post,
		appendCall:call,appendAssign:appendAssign,start:start,bound:bound,
		uses:map[*ast.Ident]typedIRPrivateAppendSourceUse{
			base:{"append-base",call,base},target:{"append-store",appendAssign,target}},
	}
	protectCounter:=map[*types.Var]bool{counter:true}
	protectDst:=map[*types.Var]bool{dst:true}
	valid:=true
	cache:=map[*types.Var]*typedIRPrivateAppendCallableSource{}
	ast.Inspect(decl.Body,func(n ast.Node)bool{
		if !valid{return false}
		switch x:=n.(type){
		case *ast.LabeledStmt,*ast.GoStmt,*ast.DeferStmt:
			valid=false
		case *ast.BranchStmt:
			if x.Tok==token.GOTO||x.Label!=nil{valid=false}
		case *ast.FuncLit:
			if typedIRPrivateAppendContains(info,x,protectCounter)||typedIRPrivateAppendContains(info,x,protectDst){
				valid=false
			}
		case *ast.UnaryExpr:
			if x.Op==token.AND&&typedIRPrivateAppendContains(info,x.X,protectCounter){valid=false}
		case *ast.AssignStmt:
			for _,lhs:=range x.Lhs{if typedIRPrivateAppendContains(info,lhs,protectCounter){valid=false}}
		case *ast.IncDecStmt:
			if x!=post&&typedIRPrivateAppendContains(info,x.X,protectCounter){valid=false}
		case *ast.RangeStmt:
			for _,lhs:=range []ast.Expr{x.Key,x.Value}{
				if lhs!=nil&&typedIRPrivateAppendContains(info,lhs,protectCounter){valid=false}
			}
		case *ast.Ident:
			if typedIRPrivateAppendUnsafe(info,x){valid=false;break}
			if info.Uses[x]!=dst{break}
			if _,exists:=out.uses[x];exists{break}
			if x.Pos()<loop.End()||typedIRPrivateAppendInLiteral(parents,x){valid=false;break}
			if u,ok:=typedIRPrivateAppendReadUse(info,parents,x,true);ok{out.uses[x]=u;break}
			c,ok:=parents[x].(*ast.CallExpr)
			if !ok||len(c.Args)!=1||c.Args[0]!=x{valid=false;break}
			fn,ok:=c.Fun.(*ast.Ident)
			if !ok{valid=false;break}
			v,_:=info.Uses[fn].(*types.Var)
			if v==nil{valid=false;break}
			callee:=cache[v]
			if callee==nil{
				var admitted bool
				callee,admitted=typedIRPrivateAppendCallableFor(out,parents,c)
				if !admitted||callee==nil{valid=false;break}
				cache[v]=callee
			}
			out.uses[x]=typedIRPrivateAppendSourceUse{"call",c,x}
			out.postCalls=append(out.postCalls,typedIRPrivateAppendCallSource{c,callee})
		}
		return valid
	})
	if !valid{return fail("capacity/backing-observer-or-unbounded-counter")}
	sort.Slice(out.postCalls,func(i,j int)bool{return out.postCalls[i].call.Pos()<out.postCalls[j].call.Pos()})
	return out,nil
}

// Actual source-to-IR binding. No program table is mutated by this
// proof; all source symbols, values, Places, closures and CFG edges
// must already exist in the normal completed checked graph.
type typedIRPrivateAppendLoc struct { block IRBlockID; index int }
type typedIRPrivateAppendKey struct { symbol IRSymbolID; block IRBlockID; index int }
type typedIRPrivateAppendIR struct{
	p *IRProgram
	b *typedIRInstanceBindings
	f *IRFunction
	defs map[IRValueID]typedIRPrivateAppendLoc
}
type typedIRPrivateAppendRootOps struct{
	decls,loads,stores []typedIRPrivateAppendLoc
}
type typedIRPrivateAppendBoundCall struct{
	call typedIRPrivateAppendLoc
	callee IRSymbolID
	target *IRFunction
	closure IRClosureID
}
type typedIRPrivateBoundedValueAppendSite struct{
	source *typedIRPrivateBoundedValueAppendSource
	function *IRFunction
	block IRBlockID
	index int
	actual *IRInstr
	instruction IRInstr
	destination,element,result IRValueID
	destinationSymbol,counterSymbol IRSymbolID
	declare,zeroStore,appendStore,counterInit,counterPost typedIRPrivateAppendLoc
	loopBranch IRBlockID
	elementBytes int64
	postCalls []typedIRPrivateAppendBoundCall
}
type typedIRPrivateBoundedValueAppendProof struct{
	program *IRProgram
	bindings *typedIRInstanceBindings
	planner *typedIRInterfacePlanner
	sites map[typedIRPrivateAppendKey]*typedIRPrivateBoundedValueAppendSite
}

func newTypedIRPrivateAppendIR(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction)(*typedIRPrivateAppendIR,error){
	if p==nil||b==nil||b.Program!=p||b.Graph==nil||f==nil||
		p.Function(f.Symbol)!=f||f.Entry==0||int(f.Entry)>=len(f.Blocks){
		return nil,fmt.Errorf("different actual private append IR function")
	}
	out:=&typedIRPrivateAppendIR{p:p,b:b,f:f,defs:map[IRValueID]typedIRPrivateAppendLoc{}}
	for j:=1;j<len(f.Blocks);j++{
		block:=&f.Blocks[j]
		if block.ID!=IRBlockID(j)||block.Term.Kind==IRTermInvalid{
			return nil,fmt.Errorf("different actual private append CFG block")
		}
		for _,dest:=range block.Term.Targets{
			if dest==0||int(dest)>=len(f.Blocks){return nil,fmt.Errorf("different actual private append CFG edge")}
		}
		for k,i:=range block.Instrs{
			for _,v:=range i.Results{
				if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v||f.Values[v].Type==0||
					int(f.Values[v].Type)>=len(p.Types)||p.Types[f.Values[v].Type].ID!=f.Values[v].Type||out.defs[v].block!=0{
					return nil,fmt.Errorf("different actual private append value producer")
				}
				out.defs[v]=typedIRPrivateAppendLoc{block.ID,k}
			}
		}
	}
	return out,nil
}
func(c *typedIRPrivateAppendIR) instr(loc typedIRPrivateAppendLoc)*IRInstr{
	if loc.block==0||int(loc.block)>=len(c.f.Blocks)||loc.index<0||loc.index>=len(c.f.Blocks[loc.block].Instrs){return nil}
	return &c.f.Blocks[loc.block].Instrs[loc.index]
}
func(c *typedIRPrivateAppendIR) valueType(v IRValueID)types.Type{
	if v==0||int(v)>=len(c.f.Values)||c.f.Values[v].ID!=v{return nil}
	return c.typeID(c.f.Values[v].Type)
}
func(c *typedIRPrivateAppendIR) typeID(id IRTypeID)types.Type{
	if id==0||int(id)>=len(c.p.Types)||c.p.Types[id].ID!=id{return nil}
	return c.p.Types[id].Go
}
func(c *typedIRPrivateAppendIR) typed(v IRValueID,t types.Type)bool{
	actual:=c.valueType(v)
	return actual!=nil&&t!=nil&&types.Identical(actual,t)
}
func(c *typedIRPrivateAppendIR) originalValue(v IRValueID,n ast.Node)bool{
	return n!=nil&&c.valueType(v)!=nil&&c.f.Values[v].Span==c.p.SpanNode(n)
}
func(c *typedIRPrivateAppendIR) builtin(i *IRInstr,name string)bool{
	return i!=nil&&i.Symbol!=0&&int(i.Symbol)<len(c.p.Symbols)&&c.p.Symbols[i.Symbol].Object==types.Universe.Lookup(name)
}
func(c *typedIRPrivateAppendIR) symbol(v *types.Var,formal bool)IRSymbolID{
	if v==nil{return 0}
	id:=c.b.locals[c.f.Instance][v]
	if id==0||int(id)>=len(c.p.Symbols){return 0}
	s:=c.p.Symbols[id]
	t:=c.typeID(s.Type)
	if s.Object!=v||s.Global||s.Kind!=IRSymbolVar||t==nil||!types.Identical(t,v.Type()){return 0}
	slots:=c.f.Locals
	if formal{slots=c.f.Params}
	count:=0
	for _,x:=range slots{if x==id{count++}}
	if count!=1{return 0}
	for _,x:=range c.f.CapturedCells{if x==id{return 0}}
	for _,x:=range c.f.Captures{if x==id{return 0}}
	return id
}
func(c *typedIRPrivateAppendIR) place(id IRPlaceID)*IRPlace{
	if id==0||int(id)>=len(c.f.Places)||c.f.Places[id].ID!=id{return nil}
	return &c.f.Places[id]
}
func(c *typedIRPrivateAppendIR) rootPlace(id IRPlaceID,s IRSymbolID)bool{
	p:=c.place(id)
	return p!=nil&&p.Kind==IRPlaceSymbol&&p.Symbol==s&&p.Parent==0&&p.Base==0&&p.Index==0
}
func(c *typedIRPrivateAppendIR) rootOps(s IRSymbolID)(typedIRPrivateAppendRootOps,error){
	var out typedIRPrivateAppendRootOps
	fail:=func()(typedIRPrivateAppendRootOps,error){return typedIRPrivateAppendRootOps{},fmt.Errorf("different actual private append root Place/operation")}
	if s==0{return fail()}
	for j:=1;j<len(c.f.Places);j++{
		p:=&c.f.Places[j]
		if p.ID!=IRPlaceID(j){return fail()}
		if p.Symbol==s&&!c.rootPlace(p.ID,s){return fail()}
		if p.Parent!=0&&c.rootPlace(p.Parent,s){return fail()}
	}
	for _,block:=range c.f.Blocks[1:]{for j,i:=range block.Instrs{
		loc:=typedIRPrivateAppendLoc{block.ID,j}
		if i.Symbol==s{
			if i.Op!=IRDeclare||len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0{return fail()}
			out.decls=append(out.decls,loc)
		}
		for _,id:=range i.Places{
			if !c.rootPlace(id,s){continue}
			if len(i.Places)!=1{return fail()}
			switch i.Op{
			case IRLoad:
				if len(i.Inputs)!=0||len(i.Results)!=1{return fail()}
				out.loads=append(out.loads,loc)
			case IRStore:
				if len(i.Inputs)!=1||len(i.Results)!=0{return fail()}
				out.stores=append(out.stores,loc)
			default:return fail()
			}
		}
	}}
	return out,nil
}
func(c *typedIRPrivateAppendIR) load(v IRValueID,s IRSymbolID,n ast.Node)(typedIRPrivateAppendLoc,bool){
	loc:=c.defs[v];i:=c.instr(loc)
	if i==nil||i.Op!=IRLoad||len(i.Places)!=1||!c.rootPlace(i.Places[0],s)||
		len(i.Results)!=1||i.Results[0]!=v||len(i.Inputs)!=0||
		(n!=nil&&i.Span!=c.p.SpanNode(n)){return typedIRPrivateAppendLoc{},false}
	return loc,true
}
func(c *typedIRPrivateAppendIR) constant(v IRValueID,n int64,t types.Type)bool{
	i:=c.instr(c.defs[v])
	if i==nil||i.Op!=IRConst||i.Constant==nil||i.Constant.Kind()!=constant.Int||
		!c.typed(v,t){return false}
	x,ok:=constant.Int64Val(i.Constant)
	return ok&&x==n
}
func(c *typedIRPrivateAppendIR) one(locs []typedIRPrivateAppendLoc,span IRSpan)typedIRPrivateAppendLoc{
	var found typedIRPrivateAppendLoc
	for _,loc:=range locs{
		if i:=c.instr(loc);i!=nil&&i.Span==span{
			if found.block!=0{return typedIRPrivateAppendLoc{}}
			found=loc
		}
	}
	return found
}
func(c *typedIRPrivateAppendIR) find(op IROp,span IRSpan)(typedIRPrivateAppendLoc,*IRInstr){
	var found typedIRPrivateAppendLoc
	for _,block:=range c.f.Blocks[1:]{for j,i:=range block.Instrs{
		if i.Op!=op||i.Span!=span{continue}
		if found.block!=0{return typedIRPrivateAppendLoc{},nil}
		found=typedIRPrivateAppendLoc{block.ID,j}
	}}
	return found,c.instr(found)
}
func(c *typedIRPrivateAppendIR) useCount(v IRValueID)int{
	n:=0
	for _,block:=range c.f.Blocks[1:]{
		for _,i:=range block.Instrs{
			if i.Callee==v{n++}
			for _,x:=range i.Inputs{if x==v{n++}}
		}
		for _,x:=range block.Term.Inputs{if x==v{n++}}
	}
	for _,p:=range c.f.Places[1:]{if p.Base==v{n++};if p.Index==v{n++}}
	return n
}
func(c *typedIRPrivateAppendIR) reaches(from,to IRBlockID,blocked map[IRBlockID]bool)bool{
	if from==0||to==0||int(from)>=len(c.f.Blocks)||int(to)>=len(c.f.Blocks){return false}
	seen:=map[IRBlockID]bool{}
	queue:=[]IRBlockID{from}
	for len(queue)>0{
		id:=queue[0];queue=queue[1:]
		if blocked[id]||seen[id]{continue}
		if id==to{return true}
		seen[id]=true
		queue=append(queue,c.f.Blocks[id].Term.Targets...)
	}
	return false
}
func(c *typedIRPrivateAppendIR) reachesAfter(from,to IRBlockID,blocked map[IRBlockID]bool)bool{
	for _,next:=range c.f.Blocks[from].Term.Targets{
		if c.reaches(next,to,blocked){return true}
	}
	return false
}
func typedIRPrivateAppendBefore(a,b typedIRPrivateAppendLoc)bool{
	return a.block!=0&&a.block==b.block&&a.index<b.index
}

// Actual loop counter declaration/initial Store, checked '<' branch,
// and unit increment. The pinned ordinary lowerer may make a fresh
// per-iteration variable cell at the post block; that Store must be
// the actual prior sampled cell, not an independent counter write.
func(c *typedIRPrivateAppendIR) bindLoop(r *typedIRPrivateBoundedValueAppendSource,s IRSymbolID,appendBlock,zeroBlock IRBlockID)(typedIRPrivateAppendLoc,typedIRPrivateAppendLoc,IRBlockID,IRBlockID,error){
	fail:=func(reason string)(typedIRPrivateAppendLoc,typedIRPrivateAppendLoc,IRBlockID,IRBlockID,error){
		return typedIRPrivateAppendLoc{},typedIRPrivateAppendLoc{},0,0,fmt.Errorf("different actual private append counted CFG (%s)",reason)
	}
	ops,err:=c.rootOps(s)
	if err!=nil{return fail("counter-place")}
	initSpan,postSpan,loopSpan:=c.p.SpanNode(r.init),c.p.SpanNode(r.post),c.p.SpanNode(r.loop)
	initStore,postStore:=c.one(ops.stores,initSpan),c.one(ops.stores,postSpan)
	initDecl:=c.one(ops.decls,initSpan)
	i,k:=c.instr(initStore),c.instr(postStore)
	t:=r.counter.Type()
	if i==nil||k==nil||initStore==postStore||!typedIRPrivateAppendBefore(initDecl,initStore)||
		!c.constant(i.Inputs[0],r.start,t){return fail("counter-init")}
	incrementLoc:=c.defs[k.Inputs[0]]
	increment:=c.instr(incrementLoc)
	if increment==nil||increment.Op!=IRBinary||increment.Token!=token.ADD||len(increment.Inputs)!=2||
		len(increment.Results)!=1||increment.Results[0]!=k.Inputs[0]||increment.Span!=postSpan||
		!typedIRPrivateAppendBefore(incrementLoc,postStore)||!c.constant(increment.Inputs[1],1,t){return fail("one-increment")}
	load,ok:=c.load(increment.Inputs[0],s,r.post)
	if !ok||!typedIRPrivateAppendBefore(load,incrementLoc){return fail("counter-post-load")}
	freshStore:=c.one(ops.stores,loopSpan)
	freshDecl:=c.one(ops.decls,loopSpan)
	if freshStore.block==0{
		if len(ops.stores)!=2||len(ops.decls)!=1||freshDecl.block!=0{return fail("extra-counter-store")}
	}else{
		if len(ops.stores)!=3||len(ops.decls)!=2||freshDecl.block==0||
			!typedIRPrivateAppendBefore(freshDecl,freshStore)||!typedIRPrivateAppendBefore(freshStore,load){
			return fail("different-fresh-counter-cell")
		}
		copy:=c.instr(freshStore)
		old,ok:=c.load(copy.Inputs[0],s,r.loop)
		if !ok||!typedIRPrivateAppendBefore(old,freshDecl){return fail("different-fresh-counter-value")}
	}
	var guard,body,done IRBlockID
	for _,block:=range c.f.Blocks[1:]{
		if block.Term.Kind!=IRBranch||block.Term.Span!=loopSpan{continue}
		if guard!=0||len(block.Term.Inputs)!=1||len(block.Term.Targets)!=2{return fail("counted-condition-branch")}
		guard,body,done=block.ID,block.Term.Targets[0],block.Term.Targets[1]
		compareLoc:=c.defs[block.Term.Inputs[0]]
		compare:=c.instr(compareLoc)
		if compare==nil||compare.Op!=IRBinary||compare.Token!=token.LSS||compare.Span!=c.p.SpanNode(r.cond)||
			len(compare.Inputs)!=2||len(compare.Results)!=1||compare.Results[0]!=block.Term.Inputs[0]||
			compareLoc.block!=guard||!c.constant(compare.Inputs[1],r.bound,t){return fail("counted-condition-operand")}
		old,ok:=c.load(compare.Inputs[0],s,r.cond.X)
		if !ok||!typedIRPrivateAppendBefore(old,compareLoc){return fail("counted-condition-load")}
	}
	if guard==0||body==done||guard==body||guard==done||postStore.block==guard||postStore.block==done||
		c.f.Blocks[postStore.block].Term.Kind!=IRJump||len(c.f.Blocks[postStore.block].Term.Targets)!=1||
		c.f.Blocks[postStore.block].Term.Targets[0]!=guard{return fail("actual-counter-back-edge")}
	// Both initial Stores dominate the guard and cannot be repeated
	// by an iteration. Any normal append visit must enter through the
	// true guard. No path re-enters the append without a real post
	// increment and another true condition; false exit cannot reenter.
	if !c.reaches(c.f.Entry,guard,nil)||!c.reaches(c.f.Entry,appendBlock,nil)||
		c.reaches(c.f.Entry,guard,map[IRBlockID]bool{initStore.block:true})||
		c.reaches(c.f.Entry,guard,map[IRBlockID]bool{zeroBlock:true})||
		c.reaches(guard,initStore.block,nil)||c.reaches(guard,zeroBlock,nil)||
		c.reaches(c.f.Entry,appendBlock,map[IRBlockID]bool{guard:true})||
		!c.reaches(body,appendBlock,map[IRBlockID]bool{guard:true,postStore.block:true,done:true})||
		c.reaches(done,appendBlock,nil)||c.reaches(done,guard,nil)||
		c.reachesAfter(appendBlock,appendBlock,map[IRBlockID]bool{postStore.block:true,guard:true,done:true})||
		c.reachesAfter(appendBlock,guard,map[IRBlockID]bool{postStore.block:true}){
		return fail("bounded-append-path")
	}
	return initStore,postStore,guard,done,nil
}

// Bind the known original local callable itself, not an arbitrary
// indirect invocation. Its actual MakeClosure and sole local Store
// must precede all the exact original call-site samples. The checked
// lexical frame must have no captures and an actual one-slice formal.
func(c *typedIRPrivateAppendIR) bindCallable(r *typedIRPrivateBoundedValueAppendSource,src *typedIRPrivateAppendCallableSource)(map[*ast.CallExpr]typedIRPrivateAppendBoundCall,error){
	fail:=func(reason string)(map[*ast.CallExpr]typedIRPrivateAppendBoundCall,error){
		return nil,fmt.Errorf("unproved actual private append synchronous callable (%s)",reason)
	}
	if src==nil||src.variable==nil||src.parameter==nil||src.literal==nil||len(src.calls)==0{return fail("source")}
	s:=c.symbol(src.variable,false)
	ops,err:=c.rootOps(s)
	if err!=nil||len(ops.decls)!=1||len(ops.stores)!=1||len(ops.loads)!=len(src.calls){
		return fail("sole-callable-slot")
	}
	constructLoc,construct:=c.find(IRMakeClosure,c.p.SpanNode(src.literal))
	if construct==nil||construct.Closure==0||construct.Instance!=c.f.Instance||
		construct.Symbol==0||len(construct.Inputs)!=0||len(construct.Places)!=0||len(construct.Results)!=1||
		c.b.closures[construct.Closure]!=construct.Symbol||
		!c.typed(construct.Results[0],src.variable.Type()){
		return fail("actual-capture-free-literal")
	}
	g:=c.b.Graph.Closure(construct.Closure)
	target:=c.p.Function(construct.Symbol)
	if g==nil||g.Instance!=c.f.Instance||g.Package!=r.pkg||g.Literal!=src.literal||g.Range!=nil||
		len(g.Captures)!=0||g.Signature==nil||!types.Identical(g.Signature,src.variable.Type())||
		target==nil||target.Instance!=c.f.Instance||target.Closure!=construct.Closure||target.Decl!=nil||
		target.Body!=src.literal.Body||target.InitOwner||target.ManualAdapter!=0||len(target.Params)!=1||
		len(target.Results)!=0||len(target.Captures)!=0||len(target.CapturedCells)!=0{
		return fail("actual-ordinary-closure-frame")
	}
	ref,ok:=c.b.Graph.Resolve(c.f.Instance,src.literal)
	if !ok||ref.Kind!=typedIRClosureValue||ref.Closure!=construct.Closure{
		return fail("actual-lexical-closure-reference")
	}
	span:=c.p.SpanNode(src.assign)
	declare,store:=ops.decls[0],ops.stores[0]
	if c.instr(declare).Span!=span||c.instr(store).Span!=span||
		c.instr(store).Inputs[0]!=construct.Results[0]||
		!typedIRPrivateAppendBefore(constructLoc,store)||!typedIRPrivateAppendBefore(declare,store)||
		c.useCount(construct.Results[0])!=1{
		return fail("actual-single-closure-binding")
	}
	out:=map[*ast.CallExpr]typedIRPrivateAppendBoundCall{}
	used:=map[typedIRPrivateAppendLoc]bool{}
	for _,call:=range src.calls{
		loc,i:=c.find(IRCall,c.p.SpanNode(call))
		if i==nil||i.Symbol!=0||i.Instance!=0||i.Callee==0||i.Ellipsis||
			len(i.Inputs)!=1||len(i.Results)!=0||
			!c.typed(i.Inputs[0],src.parameter.Type())||!c.typed(i.Callee,src.variable.Type()){
			return fail("actual-ordinary-local-call")
		}
		load,ok:=c.load(i.Callee,s,call.Fun)
		if !ok||used[load]||!typedIRPrivateAppendBefore(load,loc)||c.useCount(i.Callee)!=1||
			(!typedIRPrivateAppendBefore(store,loc)&&
			(store.block==loc.block||c.reaches(c.f.Entry,loc.block,map[IRBlockID]bool{store.block:true}))){
			return fail("actual-sampled-callable")
		}
		if ref,ok:=c.b.Graph.Resolve(c.f.Instance,call.Fun);ok&&
			(ref.Kind!=typedIRIndirectFunction||ref.Signature==nil||!types.Identical(ref.Signature,src.variable.Type())){
			return fail("different-actual-indirect-source-call")
		}
		used[load]=true
		out[call]=typedIRPrivateAppendBoundCall{loc,s,target,construct.Closure}
	}
	if len(used)!=len(ops.loads){return fail("complete-callable-load-census")}
	for _,load:=range ops.loads{if !used[load]{return fail("unowned-callable-load")}}
	frame,err:=newTypedIRPrivateAppendIR(c.p,c.b,target)
	if err!=nil{return fail("actual-closure-IR")}
	param:=frame.symbol(src.parameter,true)
	if param==0||target.Params[0]!=param{return fail("actual-closure-formal")}
	params,err:=frame.rootOps(param)
	if err!=nil||len(params.decls)!=0||len(params.stores)!=0{return fail("closure-header-rebind")}
	if err=frame.headerUses(src.uses,params.loads,src.parameter.Type(),nil,0,nil);err!=nil{return nil,err}
	return out,nil
}

type typedIRPrivateAppendHeaderUse struct {
	source typedIRPrivateAppendSourceUse
	loc typedIRPrivateAppendLoc
}
type typedIRPrivateAppendRangeUse struct{
	source ast.Node
	uses int
}

// Independently classify every actual whole header SSA/Place use,
// including those in the checked ordinary synchronous lexical frame.
// Pure element values may subsequently flow normally; no reference
// can leave the backing through an address, extra-capacity slice,
// conversion, Store, unknown callable, return or range state escape.
func(c *typedIRPrivateAppendIR) headerUses(source map[*ast.Ident]typedIRPrivateAppendSourceUse,loads []typedIRPrivateAppendLoc,
	slice types.Type,site *typedIRPrivateBoundedValueAppendSite,done IRBlockID,calls map[*ast.CallExpr]typedIRPrivateAppendBoundCall)error{
	fail:=func(reason string)error{return fmt.Errorf("unproved actual private append header use (%s)",reason)}
	expected:=map[IRSpan]typedIRPrivateAppendSourceUse{}
	for _,u:=range source{
		if u.kind=="append-store"{continue}
		span:=c.p.SpanNode(u.ident)
		if span.File==0||expected[span].ident!=nil{return fail("original-use-roster")}
		expected[span]=u
	}
	headers:=map[IRValueID]typedIRPrivateAppendHeaderUse{}
	used:=map[IRSpan]bool{}
	for _,loc:=range loads{
		i:=c.instr(loc)
		if i==nil||i.Op!=IRLoad||len(i.Results)!=1{return fail("root-load")}
		u,ok:=expected[i.Span]
		if !ok||used[i.Span]||!c.typed(i.Results[0],slice)||headers[i.Results[0]].loc.block!=0{
			return fail("actual-root-source-load")
		}
		used[i.Span]=true
		if site!=nil&&u.kind!="append-base"{
			if done==0||c.reaches(c.f.Entry,loc.block,map[IRBlockID]bool{done:true})||
				c.reaches(loc.block,site.block,nil)||c.reaches(loc.block,site.loopBranch,nil){
				return fail("post-growth-load-before-final-growth")
			}
		}
		headers[i.Results[0]]=typedIRPrivateAppendHeaderUse{u,loc}
	}
	if len(used)!=len(expected){return fail("complete-original-load-census")}
	if site!=nil{
		if site.result==0||headers[site.result].loc.block!=0{return fail("actual-append-result")}
		headers[site.result]=typedIRPrivateAppendHeaderUse{
			typedIRPrivateAppendSourceUse{kind:"append-result",node:site.source.appendAssign},
			typedIRPrivateAppendLoc{site.block,site.index}}
	}
	uses:=map[IRValueID]int{}
	ranges:=map[IRValueID]typedIRPrivateAppendRangeUse{}
	derived:=map[IRPlaceID]bool{}
	for j:=1;j<len(c.f.Places);j++{
		p:=&c.f.Places[j]
		if p.ID!=IRPlaceID(j){return fail("actual-place-index")}
		if u,ok:=headers[p.Base];ok{
			t:=c.typeID(p.Type)
			if u.source.kind!="index"||p.Kind!=IRPlaceIndex||p.Parent!=0||
				p.Span!=c.p.SpanNode(u.source.node)||!typedIRPrivateAppendValueType(t,map[types.Type]bool{}){
				return fail("actual-element-place")
			}
			derived[p.ID]=true;uses[p.Base]++
		}
		if _,ok:=headers[p.Index];ok{return fail("header-as-index")}
	}
	// Field/array indexing below a previously selected pure value
	// element remains its ordinary contained Place, never dereference.
	for changed:=true;changed;{
		changed=false
		for _,p:=range c.f.Places[1:]{
			if derived[p.ID]||!derived[p.Parent]{continue}
			if p.Kind!=IRPlaceField&&p.Kind!=IRPlaceIndex||!typedIRPrivateAppendValueType(c.typeID(p.Type),map[types.Type]bool{}){
				return fail("derived-element-place")
			}
			derived[p.ID]=true;changed=true
		}
	}
	for _,block:=range c.f.Blocks[1:]{for j,i:=range block.Instrs{
		loc:=typedIRPrivateAppendLoc{block.ID,j}
		if _,ok:=headers[i.Callee];ok{return fail("header-as-callable")}
		for _,id:=range i.Places{
			if derived[id]&&(i.Op!=IRLoad&&i.Op!=IRStore||len(i.Places)!=1){
				return fail("element-address-or-escape")
			}
		}
		for arg,id:=range i.Inputs{
			u,ok:=headers[id]
			if !ok{continue}
			uses[id]++
			if arg!=0{return fail("header-not-original-first-operand")}
			switch u.source.kind{
			case "append-base":
				if site==nil||loc!=(typedIRPrivateAppendLoc{site.block,site.index})||i.Op!=IRAppend||
					id!=site.destination||i.Spread||len(i.Inputs)!=2{return fail("actual-append-base")}
			case "append-result":
				if site==nil||loc!=site.appendStore||i.Op!=IRStore||len(i.Places)!=1||
					!c.rootPlace(i.Places[0],site.destinationSymbol)||len(i.Inputs)!=1{
					return fail("actual-append-result-store")
				}
			case "len":
				if i.Op!=IRLen||len(i.Inputs)!=1||len(i.Results)!=1||i.Span!=c.p.SpanNode(u.source.node)||
					!c.builtin(&i,"len"){return fail("actual-original-len")}
			case "nil":
				if i.Op!=IRIsNil||len(i.Inputs)!=1||len(i.Results)!=1||i.Span!=c.p.SpanNode(u.source.node){
					return fail("actual-original-nil-comparison")
				}
			case "range":
				if i.Span!=c.p.SpanNode(u.source.node)||len(i.Inputs)!=1||len(i.Results)!=1{return fail("actual-original-range")}
				if i.Op==IRLen{break}
				if i.Op!=IRRangeInit||ranges[i.Results[0]].source!=nil{return fail("actual-range-state")}
				ranges[i.Results[0]]=typedIRPrivateAppendRangeUse{source:u.source.node}
			case "call":
				call,ok:=u.source.node.(*ast.CallExpr)
				bound,exists:=calls[call]
				if !ok||!exists||bound.call!=loc||bound.target==nil||i.Op!=IRCall||
					len(i.Inputs)!=1||len(i.Results)!=0||i.Span!=c.p.SpanNode(call){return fail("actual-synchronous-callable-argument")}
			default:return fail("unknown-header-operation")
			}
		}
	}}
	for _,block:=range c.f.Blocks[1:]{
		for _,v:=range block.Term.Inputs{if _,ok:=headers[v];ok{return fail("header-return-or-control-escape")}}
		for _,i:=range block.Instrs{
			if _,ok:=ranges[i.Callee];ok{return fail("range-state-callable-escape")}
			for arg,v:=range i.Inputs{
				state,ok:=ranges[v]
				if !ok{continue}
				if i.Op!=IRRangeNext||arg!=0||len(i.Inputs)!=1||len(i.Results)<1||len(i.Results)>3||
					i.Span!=c.p.SpanNode(state.source){return fail("range-state-escape")}
				if !c.typed(i.Results[0],types.Typ[types.Bool])||
					len(i.Results)>=2&&!c.typed(i.Results[1],types.Typ[types.Int]){
					return fail("actual-range-scalar")
				}
				if len(i.Results)==3{
					x,_:=slice.Underlying().(*types.Slice)
					if x==nil||!c.typed(i.Results[2],x.Elem())||
						!typedIRPrivateAppendValueType(x.Elem(),map[types.Type]bool{}){
						return fail("actual-range-element-value")
					}
				}
				state.uses++;ranges[v]=state
			}
		}
		for _,v:=range block.Term.Inputs{if _,ok:=ranges[v];ok{return fail("range-state-control-escape")}}
	}
	for _,p:=range c.f.Places[1:]{if _,ok:=ranges[p.Base];ok{return fail("range-state-Place-escape")}
		if _,ok:=ranges[p.Index];ok{return fail("range-state-index-escape")}}
	for _,state:=range ranges{if state.uses!=1{return fail("complete-range-state-census")}}
	for v:=range headers{if uses[v]!=1{return fail("complete-single-header-use-census")}}
	return nil
}

func(c *typedIRPrivateAppendIR) bindSite(r *typedIRPrivateBoundedValueAppendSource,loc typedIRPrivateAppendLoc)(*typedIRPrivateBoundedValueAppendSite,error){
	fail:=func(reason string)(*typedIRPrivateBoundedValueAppendSite,error){
		return nil,fmt.Errorf("different actual bounded private value append (%s)",reason)
	}
	i:=c.instr(loc)
	if r==nil||i==nil||i.Op!=IRAppend||i.Spread||len(i.Inputs)!=2||len(i.Results)!=1||
		!c.builtin(i,"append")||i.Span!=c.p.SpanNode(r.appendCall)||
		!c.typed(i.Inputs[0],r.dst.Type())||!c.typed(i.Inputs[1],r.elem)||!c.typed(i.Results[0],r.dst.Type())||
		!c.originalValue(i.Inputs[1],r.appendCall.Args[1])||
		c.typeID(i.Type)==nil||!types.Identical(c.typeID(i.Type),r.dst.Type()){
		return fail("actual-typed-nonspread-append")
	}
	size:=c.p.GoSizes.Sizeof(r.elem)
	trips:=r.bound-r.start
	if size<=0||size>typedIRPrivateValueAppendMaxBytes||
		trips>typedIRPrivateValueAppendMaxBytes/size{
		return fail("bounded-normal-value-storage")
	}
	dst,counter:=c.symbol(r.dst,false),c.symbol(r.counter,false)
	if dst==0||counter==0||dst==counter{return fail("actual-private-slot")}
	root,err:=c.rootOps(dst)
	if err!=nil||len(root.decls)!=1||len(root.stores)!=2{return fail("private-header-slot-census")}
	declare:=root.decls[0]
	specSpan:=c.p.SpanNode(r.spec)
	zeroStore:=c.one(root.stores,specSpan)
	appendStore:=c.one(root.stores,c.p.SpanNode(r.appendAssign))
	d,z,a:=c.instr(declare),c.instr(zeroStore),c.instr(appendStore)
	if d==nil||z==nil||a==nil||zeroStore==appendStore||d.Span!=specSpan||
		!typedIRPrivateAppendBefore(declare,zeroStore)||!typedIRPrivateAppendBefore(loc,appendStore)||
		a.Inputs[0]!=i.Results[0]{return fail("actual-private-header-stores")}
	zeroLoc:=c.defs[z.Inputs[0]]
	zero:=c.instr(zeroLoc)
	if zero==nil||zero.Op!=IRZero||len(zero.Results)!=1||zero.Results[0]!=z.Inputs[0]||
		zero.Span!=specSpan||!c.typed(z.Inputs[0],r.dst.Type())||
		!typedIRPrivateAppendBefore(declare,zeroLoc)||!typedIRPrivateAppendBefore(zeroLoc,zeroStore)||
		c.useCount(z.Inputs[0])!=1{return fail("actual-nil-slice-initialization")}
	sample,ok:=c.load(i.Inputs[0],dst,r.appendCall.Args[0])
	if !ok||!typedIRPrivateAppendBefore(sample,loc)||c.useCount(i.Results[0])!=1{
		return fail("actual-sampled-private-header")
	}
	init,post,branch,done,err:=c.bindLoop(r,counter,loc.block,zeroStore.block)
	if err!=nil{return nil,err}
	site:=&typedIRPrivateBoundedValueAppendSite{
		source:r,function:c.f,block:loc.block,index:loc.index,actual:i,
		instruction:typedIRPrivateAppendCopyInstruction(*i),destination:i.Inputs[0],element:i.Inputs[1],result:i.Results[0],
		destinationSymbol:dst,counterSymbol:counter,declare:declare,zeroStore:zeroStore,appendStore:appendStore,
		counterInit:init,counterPost:post,loopBranch:branch,elementBytes:size,
	}
	boundCalls:=map[*ast.CallExpr]typedIRPrivateAppendBoundCall{}
	cache:=map[*typedIRPrivateAppendCallableSource]map[*ast.CallExpr]typedIRPrivateAppendBoundCall{}
	for _,src:=range r.postCalls{
		bound:=cache[src.callee]
		if bound==nil{
			bound,err=c.bindCallable(r,src.callee)
			if err!=nil{return nil,err}
			cache[src.callee]=bound
		}
		x,ok:=bound[src.call]
		if !ok||boundCalls[src.call].callee!=0{return fail("actual-selected-post-growth-caller")}
		boundCalls[src.call]=x
		site.postCalls=append(site.postCalls,x)
	}
	if err=c.headerUses(r.uses,root.loads,r.dst.Type(),site,done,boundCalls);err!=nil{return nil,err}
	return site,nil
}

func typedIRPrivateAppendCopyInstruction(i IRInstr)IRInstr{
	i.Inputs=append([]IRValueID{},i.Inputs...)
	i.Results=append([]IRValueID{},i.Results...)
	if i.Places!=nil{i.Places=append([]IRPlaceID{},i.Places...)}
	if i.FieldPath!=nil{i.FieldPath=append([]int{},i.FieldPath...)}
	if i.CompositeKeys!=nil{
		rows:=make([][]int,len(i.CompositeKeys))
		for j,k:=range i.CompositeKeys{rows[j]=append([]int(nil),k...)}
		i.CompositeKeys=rows
	}
	return i
}

// Prepare only independently proved nonspread value append sites.
// The separate byte-spread proof and ordinary authenticated heap
// growth route are untouched. This helper never renders or publishes.
func prepareTypedIRPrivateBoundedValueAppend(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(*typedIRPrivateBoundedValueAppendProof,error){
	if p==nil||p.Compiler==nil||p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
		b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
		q==nil||q.program!=p||q.familyBindings!=b||q.inventoryPending{
		return nil,fmt.Errorf("missing actual final bounded private value append proof owner")
	}
	proof:=&typedIRPrivateBoundedValueAppendProof{program:p,bindings:b,planner:q,
		sites:map[typedIRPrivateAppendKey]*typedIRPrivateBoundedValueAppendSite{}}
	for _,f:=range p.Functions{
		if f==nil{return nil,fmt.Errorf("missing actual private append function")}
		for j:=1;j<len(f.Blocks);j++{for k:=range f.Blocks[j].Instrs{
			i:=&f.Blocks[j].Instrs[k]
			if i.Op!=IRAppend||i.Spread||len(i.Inputs)==1{continue}
			fail:=func(err error)(*typedIRPrivateBoundedValueAppendProof,error){return nil,irUnsupported(i.Span,err.Error())}
			if len(i.Inputs)!=2||len(i.Results)!=1||f.Decl==nil||f.Body!=f.Decl.Body||
				f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||f.Receiver!=0||f.Instance==0||
				b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f||f.Entry==0||
				int(f.Entry)>=len(f.Blocks){
				return fail(fmt.Errorf("private bounded value append requires one original ordinary nonspread element"))
			}
			pkg:=p.SourcePackage(f.Package)
			inst:=b.Graph.Instance(f.Instance)
			if pkg==nil||pkg.Info==nil||pkg.Type==nil||inst==nil||inst.Package!=pkg||inst.Decl!=f.Decl||
				inst.Origin==nil||pkg.Info.Defs[f.Decl.Name]!=inst.Origin||b.Graph.packages[pkg.Type]!=pkg{
				return fail(fmt.Errorf("different actual bounded private append declaration binding"))
			}
			var call *ast.CallExpr
			count:=0
			ast.Inspect(f.Decl.Body,func(n ast.Node)bool{
				x,ok:=n.(*ast.CallExpr)
				if ok&&p.SpanNode(x)==i.Span{call=x;count++}
				return true
			})
			if count!=1||call==nil{return fail(fmt.Errorf("missing exact original private value append call"))}
			source,err:=typedIRPrivateBoundedValueAppendSourceFor(pkg,f.Decl,call)
			if err!=nil{return fail(err)}
			check,err:=newTypedIRPrivateAppendIR(p,b,f)
			if err!=nil{return fail(err)}
			key:=typedIRPrivateAppendKey{f.Symbol,f.Blocks[j].ID,k}
			site,err:=check.bindSite(source,typedIRPrivateAppendLoc{key.block,key.index})
			if err!=nil{return fail(err)}
			if proof.sites[key]!=nil{return fail(fmt.Errorf("duplicate actual private append site"))}
			proof.sites[key]=site
		}}
	}
	return proof,nil
}

func(r *typedIRPrivateBoundedValueAppendProof) site(f *IRFunction,block IRBlockID,index int)(*typedIRPrivateBoundedValueAppendSite,bool){
	if r==nil||r.program==nil||f==nil||r.program.Function(f.Symbol)!=f||block==0||
		int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return nil,false}
	key:=typedIRPrivateAppendKey{f.Symbol,block,index}
	site:=r.sites[key]
	actual:=&f.Blocks[block].Instrs[index]
	if site==nil||site.function!=f||site.block!=block||site.index!=index||site.actual!=actual||
		!reflect.DeepEqual(typedIRPrivateAppendCopyInstruction(*actual),site.instruction){return nil,false}
	return site,true
}
func(r *typedIRPrivateBoundedValueAppendProof) revalidate()error{
	if r==nil{return fmt.Errorf("missing actual explicit bounded private value append proof")}
	next,err:=prepareTypedIRPrivateBoundedValueAppend(r.program,r.bindings,r.planner)
	if err!=nil{return err}
	if len(next.sites)!=len(r.sites){return fmt.Errorf("different actual bounded private append proof roster")}
	for key,old:=range r.sites{
		now:=next.sites[key]
		if old==nil||now==nil||old.function!=now.function||old.actual!=now.actual||
			!reflect.DeepEqual(*old.source,*now.source)||!reflect.DeepEqual(old.instruction,now.instruction)||
			old.destination!=now.destination||old.element!=now.element||old.result!=now.result||
			old.destinationSymbol!=now.destinationSymbol||old.counterSymbol!=now.counterSymbol||
			old.declare!=now.declare||old.zeroStore!=now.zeroStore||old.appendStore!=now.appendStore||
			old.counterInit!=now.counterInit||old.counterPost!=now.counterPost||old.loopBranch!=now.loopBranch||
			old.elementBytes!=now.elementBytes||!reflect.DeepEqual(old.postCalls,now.postCalls){
			return fmt.Errorf("different actual checked bounded private append proof receipt")
		}
		if _,ok:=r.site(old.function,key.block,key.index);!ok{return fmt.Errorf("different actual retained private append instruction")}
	}
	return nil
}

type typedIRPrivateAppendPhysicalSource struct{
	Span IRSpan `json:"span"`
	SHA256 string `json:"sha256"`
}
type typedIRPrivateAppendCallableReceiptRow struct{
	Source typedIRPrivateAppendPhysicalSource `json:"source"`
	ClosureSource typedIRPrivateAppendPhysicalSource `json:"closure_source"`
	Block IRBlockID `json:"block"`
	Index int `json:"index"`
	CallableSymbol IRSymbolID `json:"callable_symbol"`
	ClosureSymbol IRSymbolID `json:"closure_symbol"`
	Closure IRClosureID `json:"closure"`
}
type typedIRPrivateBoundedValueAppendReceiptRow struct{
	GoPackage string `json:"go_package"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	Declaration typedIRPrivateAppendPhysicalSource `json:"declaration"`
	PrivateZeroSlice typedIRPrivateAppendPhysicalSource `json:"private_zero_slice"`
	Loop typedIRPrivateAppendPhysicalSource `json:"loop"`
	Append typedIRPrivateAppendPhysicalSource `json:"append"`
	Assignment typedIRPrivateAppendPhysicalSource `json:"assignment"`
	Function IRSymbolID `json:"function"`
	Instance IRInstanceID `json:"instance"`
	Block IRBlockID `json:"block"`
	Instruction int `json:"instruction"`
	DestinationSymbol IRSymbolID `json:"destination_symbol"`
	CounterSymbol IRSymbolID `json:"counter_symbol"`
	Destination IRValueID `json:"destination"`
	Element IRValueID `json:"element"`
	Result IRValueID `json:"result"`
	LoopBranch IRBlockID `json:"loop_branch"`
	Start int64 `json:"start"`
	Bound int64 `json:"bound"`
	MaximumAppends int64 `json:"maximum_appends"`
	ElementBytes int64 `json:"element_bytes"`
	PostGrowthCallables []typedIRPrivateAppendCallableReceiptRow `json:"post_growth_callables"`
	CapacityAndGrowthBackingUnobserved bool `json:"capacity_and_growth_backing_unobserved"`
}
func(r *typedIRPrivateBoundedValueAppendProof) receipt()(any,error){
	if err:=r.revalidate();err!=nil{return nil,err}
	keys:=make([]typedIRPrivateAppendKey,0,len(r.sites))
	for key:=range r.sites{keys=append(keys,key)}
	sort.Slice(keys,func(i,j int)bool{
		a,b:=keys[i],keys[j]
		if a.symbol!=b.symbol{return a.symbol<b.symbol}
		if a.block!=b.block{return a.block<b.block}
		return a.index<b.index
	})
	rows:=[]typedIRPrivateBoundedValueAppendReceiptRow{}
	for _,key:=range keys{
		s:=r.sites[key];p:=r.program;src:=s.source
		if s.function.File==0||int(s.function.File)>=len(p.Files){return nil,fmt.Errorf("missing actual private append source file")}
		file:=p.Files[s.function.File]
		if file.Source==nil||file.AST==nil||p.SourcePackage(file.Package)!=src.pkg||
			p.fileIDs[file.AST]!=file.ID{return nil,fmt.Errorf("different actual private append physical source owner")}
		physical:=func(n ast.Node)(typedIRPrivateAppendPhysicalSource,error){
			var out typedIRPrivateAppendPhysicalSource
			if n==nil||p.Compiler==nil||p.Compiler.fs==nil{return out,fmt.Errorf("missing original source region")}
			tf:=p.Compiler.fs.File(n.Pos());span:=p.SpanNode(n)
			if tf==nil||tf!=p.Compiler.fs.File(n.End())||tf!=p.Compiler.fs.File(file.AST.Pos())||
				tf.Size()!=len(file.Source)||span.File!=file.ID||
				span.Start!=int(n.Pos())-tf.Base()||span.End!=int(n.End())-tf.Base()||
				span.Start<0||span.End<=span.Start||span.End>len(file.Source){
				return out,fmt.Errorf("different actual private append physical source region")
			}
			return typedIRPrivateAppendPhysicalSource{span,typedIRManualDigest(file.Source[span.Start:span.End])},nil
		}
		row:=typedIRPrivateBoundedValueAppendReceiptRow{GoPackage:src.pkg.Type.Path(),GoFile:file.Path,
			GoSHA256:typedIRManualDigest(file.Source),Function:key.symbol,Instance:s.function.Instance,
			Block:key.block,Instruction:key.index,DestinationSymbol:s.destinationSymbol,CounterSymbol:s.counterSymbol,
			Destination:s.destination,Element:s.element,Result:s.result,LoopBranch:s.loopBranch,
			Start:src.start,Bound:src.bound,MaximumAppends:src.bound-src.start,ElementBytes:s.elementBytes,
			PostGrowthCallables:[]typedIRPrivateAppendCallableReceiptRow{},CapacityAndGrowthBackingUnobserved:true}
		var err error
		for _,part:=range []struct{node ast.Node;dst *typedIRPrivateAppendPhysicalSource}{
			{src.decl,&row.Declaration},{src.spec,&row.PrivateZeroSlice},{src.loop,&row.Loop},
			{src.appendCall,&row.Append},{src.appendAssign,&row.Assignment},
		}{
			*part.dst,err=physical(part.node);if err!=nil{return nil,err}
		}
		if len(src.postCalls)!=len(s.postCalls){return nil,fmt.Errorf("different actual post-growth callable receipt")}
		for j,call:=range src.postCalls{
			bound:=s.postCalls[j]
			a,err:=physical(call.call);if err!=nil{return nil,err}
			b,err:=physical(call.callee.literal);if err!=nil{return nil,err}
			row.PostGrowthCallables=append(row.PostGrowthCallables,typedIRPrivateAppendCallableReceiptRow{
				a,b,bound.call.block,bound.call.index,bound.callee,bound.target.Symbol,bound.closure})
		}
		rows=append(rows,row)
	}
	return struct{
		Schema string `json:"schema"`
		CapacityAndGrowthBackingUnobservedOnly bool `json:"capacity_and_growth_backing_unobserved_only"`
		Sites []typedIRPrivateBoundedValueAppendReceiptRow `json:"sites"`
	}{"go2rust-private-bounded-value-append/receipt-v1",true,rows},nil
}
