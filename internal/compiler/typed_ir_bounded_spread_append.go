package compiler

// A deliberately narrow, checked no-growth spread-append theorem.
// The original Go source allocates a private local []byte with len 0
// and capacity int(N), accumulates a checked min(remaining, limit)
// chunk in an ordinary structured loop, and appends the exact byte
// slice only after rejecting a different count. On every normal
// iteration the original cap is unchanged and len <= N by induction.
// No package, function, field, variable or fixture name is special.
// This is NOT a growth-policy implementation or a general alias waiver.

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"go/types"
	"reflect"
	"sort"
)

type typedIRBoundedAppendCapacitySource struct {
	base *types.Var
	field *types.Var
	ordinal int
}

type typedIRBoundedSpreadAppendSource struct {
	pkg *Package
	decl *ast.FuncDecl
	origin *types.Func
	dst, src, count, remaining, want *types.Var
	capacity typedIRBoundedAppendCapacitySource
	makeAssign, countAssign, remainingAssign, wantAssign, minAssign, appendAssign *ast.AssignStmt
	makeCall, makeCap, lenCall, lenConvert, mismatchConvert, highConvert, appendCall *ast.CallExpr
	remainingSub, minCompare, mismatch, highAdd *ast.BinaryExpr
	minIf, guard *ast.IfStmt
	loop *ast.ForStmt
	spread *ast.SliceExpr
	low int64
}

func typedIRBoundedAppendByteSlice(t types.Type)bool {
	return t!=nil&&types.Identical(t,types.NewSlice(types.Typ[types.Uint8]))
}
func typedIRBoundedAppendBuiltin(info *types.Info,n ast.Expr,name string)bool{
	id,ok:=ast.Unparen(n).(*ast.Ident)
	return ok&&info!=nil&&info.Uses[id]==types.Universe.Lookup(name)
}
func typedIRBoundedAppendVar(info *types.Info,n ast.Expr)*types.Var{
	id,ok:=ast.Unparen(n).(*ast.Ident)
	if !ok||info==nil{return nil}
	v,_:=info.ObjectOf(id).(*types.Var)
	return v
}
func typedIRBoundedAppendUse(info *types.Info,n ast.Expr,v *types.Var)bool{
	id,ok:=ast.Unparen(n).(*ast.Ident)
	return ok&&v!=nil&&info.Uses[id]==v
}
func typedIRBoundedAppendCall(n ast.Expr)*ast.CallExpr{
	c,_:=ast.Unparen(n).(*ast.CallExpr);return c
}
func typedIRBoundedAppendConversion(info *types.Info,n ast.Expr,kind types.BasicKind)*ast.CallExpr{
	c:=typedIRBoundedAppendCall(n)
	if c==nil||len(c.Args)!=1||c.Ellipsis.IsValid(){return nil}
	t:=info.Types[ast.Unparen(c.Fun)]
	if !t.IsType()||t.Type==nil||!types.Identical(t.Type,types.Typ[kind])||
		info.TypeOf(c)==nil||!types.Identical(info.TypeOf(c),types.Typ[kind]){return nil}
	return c
}
func typedIRBoundedAppendConst(info *types.Info,n ast.Expr)(int64,bool){
	tv,ok:=info.Types[ast.Unparen(n)]
	if !ok||tv.Value==nil||tv.Value.Kind()!=constant.Int{return 0,false}
	return constant.Int64Val(tv.Value)
}
func typedIRBoundedAppendU64(info *types.Info,n ast.Expr)bool{
	tv,ok:=info.Types[ast.Unparen(n)]
	if !ok||tv.Value==nil||tv.Value.Kind()!=constant.Int||!types.Identical(tv.Type,types.Typ[types.Uint64]){return false}
	_,ok=constant.Uint64Val(tv.Value);return ok
}
func typedIRBoundedAppendSingleShort(info *types.Info,n ast.Stmt)(*ast.AssignStmt,*types.Var){
	a,ok:=n.(*ast.AssignStmt)
	if !ok||a.Tok!=token.DEFINE||len(a.Lhs)!=1||len(a.Rhs)!=1{return nil,nil}
	id,ok:=a.Lhs[0].(*ast.Ident)
	if !ok{return nil,nil}
	v,_:=info.Defs[id].(*types.Var)
	if v==nil||v.Name()=="_"||v.Pos()!=id.Pos(){return nil,nil}
	return a,v
}
func typedIRBoundedAppendSingleSet(info *types.Info,n ast.Stmt,v *types.Var)*ast.AssignStmt{
	a,ok:=n.(*ast.AssignStmt)
	if !ok||a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1||
		!typedIRBoundedAppendUse(info,a.Lhs[0],v){return nil}
	return a
}
func typedIRBoundedAppendParameter(sig *types.Signature,v *types.Var)bool{
	if sig==nil||v==nil{return false}
	for i:=0;i<sig.Params().Len();i++{if sig.Params().At(i)==v{return true}}
	return false
}

// The invariant N is a plain uint64 value parameter, or one actual
// immediate uint64 field of an addressable non-pointer value parameter.
// Retain the exact checker object/field ordinal, never its spelling.
func typedIRBoundedAppendCapacity(info *types.Info,sig *types.Signature,n ast.Expr)(typedIRBoundedAppendCapacitySource,bool){
	var out typedIRBoundedAppendCapacitySource
	if n==nil||info.TypeOf(n)==nil||!types.Identical(info.TypeOf(n),types.Typ[types.Uint64]){return out,false}
	if id,ok:=ast.Unparen(n).(*ast.Ident);ok{
		v,_:=info.Uses[id].(*types.Var)
		if !typedIRBoundedAppendParameter(sig,v)||!types.Identical(v.Type(),types.Typ[types.Uint64]){return out,false}
		return typedIRBoundedAppendCapacitySource{base:v,ordinal:-1},true
	}
	sel,ok:=ast.Unparen(n).(*ast.SelectorExpr)
	if !ok{return out,false}
	id,ok:=ast.Unparen(sel.X).(*ast.Ident)
	if !ok{return out,false}
	v,_:=info.Uses[id].(*types.Var)
	if !typedIRBoundedAppendParameter(sig,v){return out,false}
	s:=info.Selections[sel]
	if s==nil||s.Kind()!=types.FieldVal||s.Indirect()||len(s.Index())!=1||
		!types.Identical(s.Recv(),v.Type())||!info.Types[sel.X].Addressable(){return out,false}
	record,ok:=v.Type().Underlying().(*types.Struct)
	index:=s.Index()[0]
	field,_:=s.Obj().(*types.Var)
	if !ok||field==nil||index<0||index>=record.NumFields()||record.Field(index)!=field||
		field.Embedded()||info.Uses[sel.Sel]!=field||!types.Identical(field.Type(),types.Typ[types.Uint64]){
		return out,false
	}
	return typedIRBoundedAppendCapacitySource{base:v,field:field,ordinal:index},true
}

// Match the canonical min guard, not an arbitrary Boolean implication.
// A false inclusive OR guard implies every operand false, hence the
// exact checked uint64(count) != want term false.
func typedIRBoundedAppendMismatch(info *types.Info,n ast.Expr,count,want *types.Var)(*ast.BinaryExpr,*ast.CallExpr){
	b,ok:=ast.Unparen(n).(*ast.BinaryExpr)
	if !ok{return nil,nil}
	if b.Op==token.LOR{
		x,xc:=typedIRBoundedAppendMismatch(info,b.X,count,want)
		y,yc:=typedIRBoundedAppendMismatch(info,b.Y,count,want)
		if x!=nil&&y!=nil{return nil,nil}
		if x!=nil{return x,xc}
		return y,yc
	}
	if b.Op!=token.NEQ{return nil,nil}
	if c:=typedIRBoundedAppendConversion(info,b.X,types.Uint64);c!=nil&&
		typedIRBoundedAppendUse(info,c.Args[0],count)&&typedIRBoundedAppendUse(info,b.Y,want){return b,c}
	if c:=typedIRBoundedAppendConversion(info,b.Y,types.Uint64);c!=nil&&
		typedIRBoundedAppendUse(info,c.Args[0],count)&&typedIRBoundedAppendUse(info,b.X,want){return b,c}
	return nil,nil
}

func typedIRBoundedAppendContains(info *types.Info,n ast.Node,vars map[*types.Var]bool)bool{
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

// Refuse any destination observer before or within the append loop
// except the exact len and append header operations. No pointer,
// callable capture, escaping alias, field/slice of that backing or
// independent assignment can enter the induction. After the loop the
// ordinary returned/read destination is allowed. No goto can re-enter.
func typedIRBoundedAppendUnobservedSource(r *typedIRBoundedSpreadAppendSource)bool{
	info:=r.pkg.Info
	allowed:=map[ast.Node]bool{ast.Unparen(r.lenCall.Args[0]):true,
		ast.Unparen(r.appendCall.Args[0]):true,r.appendAssign.Lhs[0]:true}
	protected:=map[*types.Var]bool{r.dst:true,r.capacity.base:true,r.count:true,r.remaining:true,r.want:true}
	stack:=[]ast.Node{}
	ok:=true
	ast.Inspect(r.decl.Body,func(n ast.Node)bool{
		if !ok{return false}
		if n==nil{
			if len(stack)!=0{stack=stack[:len(stack)-1]}
			return true
		}
		var parent ast.Node
		if len(stack)!=0{parent=stack[len(stack)-1]}
		switch x:=n.(type){
		case *ast.LabeledStmt,*ast.GoStmt,*ast.DeferStmt:
			ok=false;return false
		case *ast.BranchStmt:
			if x.Tok==token.GOTO{ok=false;return false}
		case *ast.FuncLit:
			if typedIRBoundedAppendContains(info,x,protected){ok=false;return false}
		case *ast.UnaryExpr:
			if x.Op==token.AND&&typedIRBoundedAppendContains(info,x.X,protected){ok=false;return false}
		case *ast.AssignStmt:
			for _,lhs:=range x.Lhs{
				if !typedIRBoundedAppendContains(info,lhs,protected){continue}
				if x==r.appendAssign&&lhs==r.appendAssign.Lhs[0]||
					x==r.minAssign&&lhs==r.minAssign.Lhs[0]{continue}
				// Defining short declarations have Defs, not Uses.
				// Anything else may invalidate the invariant.
				ok=false;return false
			}
		case *ast.IncDecStmt:
			if typedIRBoundedAppendContains(info,x.X,protected){ok=false;return false}
		case *ast.RangeStmt:
			for _,lhs:=range []ast.Expr{x.Key,x.Value}{
				if lhs!=nil&&typedIRBoundedAppendContains(info,lhs,protected){ok=false;return false}
			}
		case *ast.Ident:
			obj:=info.Uses[x]
			if obj!=nil{
				pn,_:=obj.(*types.PkgName)
				if obj.Pkg()==types.Unsafe||pn!=nil&&pn.Imported()==types.Unsafe||
					types.Unsafe.Scope().Lookup(obj.Name())==obj{ok=false;return false}
			}
			v,_:=obj.(*types.Var)
			if v==r.dst&&x.Pos()<r.loop.End()&&!allowed[x]{ok=false;return false}
			if v==r.capacity.base&&r.capacity.field!=nil{
				sel,yes:=parent.(*ast.SelectorExpr)
				if !yes||sel.X!=x{ok=false;return false}
				s:=info.Selections[sel]
				if s==nil||s.Kind()!=types.FieldVal||s.Indirect()||len(s.Index())!=1||
					!types.Identical(s.Recv(),v.Type()){ok=false;return false}
			}
		}
		stack=append(stack,n)
		return true
	})
	return ok
}

// Source-only proof over the one actual checked original declaration.
// This helper deliberately has no IR or emitter authority; the final
// binding below must rejoin the actual make, load, slice, append and
// store and actual rejecting CFG edge before granting a site receipt.
func typedIRBoundedSpreadAppendSourceFor(pkg *Package,decl *ast.FuncDecl,call *ast.CallExpr)(*typedIRBoundedSpreadAppendSource,error){
	fail:=func()(*typedIRBoundedSpreadAppendSource,error){return nil,fmt.Errorf("unproved checked capacity-bound local spread append")}
	if pkg==nil||pkg.Type==nil||pkg.Info==nil||decl==nil||decl.Name==nil||decl.Body==nil||
		decl.Recv!=nil||call==nil||len(call.Args)!=2||!call.Ellipsis.IsValid(){return fail()}
	info:=pkg.Info
	origin,_:=info.Defs[decl.Name].(*types.Func)
	if origin==nil||origin.Pkg()!=pkg.Type||origin.Origin()!=origin||
		origin.Parent()!=pkg.Type.Scope()||pkg.Type.Scope().Lookup(origin.Name())!=origin{return fail()}
	sig,ok:=origin.Type().(*types.Signature)
	if !ok||sig.Recv()!=nil||sig.TypeParams().Len()!=0||!typedIRBoundedAppendBuiltin(info,call.Fun,"append")||
		!typedIRBoundedAppendByteSlice(info.TypeOf(call)){return fail()}
	dst:=typedIRBoundedAppendVar(info,call.Args[0])
	spread,_:=ast.Unparen(call.Args[1]).(*ast.SliceExpr)
	if dst==nil||!typedIRBoundedAppendByteSlice(dst.Type())||spread==nil||spread.Low==nil||spread.High==nil||
		spread.Slice3||spread.Max!=nil||!typedIRBoundedAppendByteSlice(info.TypeOf(spread)){return fail()}
	src:=typedIRBoundedAppendVar(info,spread.X)
	high,_:=ast.Unparen(spread.High).(*ast.BinaryExpr)
	if src==nil||src==dst||!typedIRBoundedAppendByteSlice(src.Type())||high==nil||high.Op!=token.ADD{return fail()}
	low,valid:=typedIRBoundedAppendConst(info,spread.Low)
	other,valid2:=typedIRBoundedAppendConst(info,high.X)
	countConv:=typedIRBoundedAppendConversion(info,high.Y,types.Int)
	if !valid||!valid2||low!=other||low<0||low>int64(1<<63-1)-int64(1<<32-1)||countConv==nil{return fail()}
	count:=typedIRBoundedAppendVar(info,countConv.Args[0])
	if count==nil||!types.Identical(count.Type(),types.Typ[types.Uint32]){return fail()}
	r:=&typedIRBoundedSpreadAppendSource{pkg:pkg,decl:decl,origin:origin,dst:dst,src:src,count:count,
		appendCall:call,spread:spread,highAdd:high,highConvert:countConv,low:low}
	makeAt,loopAt:=-1,-1
	for i,stmt:=range decl.Body.List{
		if a,v:=typedIRBoundedAppendSingleShort(info,stmt);v==dst{
			if makeAt!=-1{return fail()}
			makeAt=i;r.makeAssign=a
		}
		loop,ok:=stmt.(*ast.ForStmt)
		if !ok||loop.Body==nil||len(loop.Body.List)<6{continue}
		last:=loop.Body.List[len(loop.Body.List)-1]
		a:=typedIRBoundedAppendSingleSet(info,last,dst)
		if a==nil||typedIRBoundedAppendCall(a.Rhs[0])!=call{continue}
		if loopAt!=-1{return fail()}
		r.loop,r.appendAssign=loop,a;loopAt=i
	}
	if makeAt<0||loopAt<=makeAt||r.loop==nil||r.makeAssign==nil{return fail()}
	r.makeCall=typedIRBoundedAppendCall(r.makeAssign.Rhs[0])
	m:=r.makeCall
	if m==nil||m.Ellipsis.IsValid()||len(m.Args)!=3||!typedIRBoundedAppendBuiltin(info,m.Fun,"make")||
		!info.Types[ast.Unparen(m.Args[0])].IsType()||!typedIRBoundedAppendByteSlice(info.TypeOf(m.Args[0]))||
		!typedIRBoundedAppendByteSlice(info.TypeOf(m)){return fail()}
	zero,ok:=typedIRBoundedAppendConst(info,m.Args[1])
	r.makeCap=typedIRBoundedAppendConversion(info,m.Args[2],types.Int)
	if !ok||zero!=0||r.makeCap==nil{return fail()}
	r.capacity,ok=typedIRBoundedAppendCapacity(info,sig,r.makeCap.Args[0])
	if !ok{return fail()}

	x:=r.loop.Body.List[len(r.loop.Body.List)-6:]
	var v *types.Var
	r.countAssign,v=typedIRBoundedAppendSingleShort(info,x[0])
	if r.countAssign==nil||v!=count{return fail()}
	r.remainingAssign,r.remaining=typedIRBoundedAppendSingleShort(info,x[1])
	r.wantAssign,r.want=typedIRBoundedAppendSingleShort(info,x[2])
	if r.remaining==nil||r.want==nil||r.remaining==r.want||r.remaining==count||r.want==count||
		r.remaining==r.capacity.base||r.want==r.capacity.base||
		!types.Identical(r.remaining.Type(),types.Typ[types.Uint64])||
		!types.Identical(r.want.Type(),types.Typ[types.Uint64])||
		!typedIRBoundedAppendU64(info,r.wantAssign.Rhs[0]){return fail()}
	r.remainingSub,_=ast.Unparen(r.remainingAssign.Rhs[0]).(*ast.BinaryExpr)
	if r.remainingSub==nil||r.remainingSub.Op!=token.SUB{return fail()}
	bound,ok:=typedIRBoundedAppendCapacity(info,sig,r.remainingSub.X)
	if !ok||bound!=r.capacity{return fail()}
	r.lenConvert=typedIRBoundedAppendConversion(info,r.remainingSub.Y,types.Uint64)
	if r.lenConvert==nil{return fail()}
	r.lenCall=typedIRBoundedAppendCall(r.lenConvert.Args[0])
	if r.lenCall==nil||r.lenCall.Ellipsis.IsValid()||len(r.lenCall.Args)!=1||
		!typedIRBoundedAppendBuiltin(info,r.lenCall.Fun,"len")||
		!typedIRBoundedAppendUse(info,r.lenCall.Args[0],dst){return fail()}

	r.minIf,_=x[3].(*ast.IfStmt)
	r.guard,_=x[4].(*ast.IfStmt)
	if r.minIf==nil||r.minIf.Init!=nil||r.minIf.Else!=nil||r.minIf.Body==nil||len(r.minIf.Body.List)!=1||
		r.guard==nil||r.guard.Init!=nil||r.guard.Else!=nil||r.guard.Body==nil||len(r.guard.Body.List)!=1{return fail()}
	r.minCompare,_=ast.Unparen(r.minIf.Cond).(*ast.BinaryExpr)
	r.minAssign=typedIRBoundedAppendSingleSet(info,r.minIf.Body.List[0],r.want)
	if r.minCompare==nil||r.minCompare.Op!=token.LSS||
		!typedIRBoundedAppendUse(info,r.minCompare.X,r.remaining)||
		!typedIRBoundedAppendUse(info,r.minCompare.Y,r.want)||r.minAssign==nil||
		!typedIRBoundedAppendUse(info,r.minAssign.Rhs[0],r.remaining){return fail()}
	if _,ok:=r.guard.Body.List[0].(*ast.ReturnStmt);!ok{return fail()}
	r.mismatch,r.mismatchConvert=typedIRBoundedAppendMismatch(info,r.guard.Cond,count,r.want)
	if r.mismatch==nil||r.mismatchConvert==nil||!typedIRBoundedAppendUnobservedSource(r){return fail()}
	return r,nil
}


type typedIRBoundedAppendLoc struct { block IRBlockID; index int }
type typedIRBoundedAppendKey struct { symbol IRSymbolID; block IRBlockID; index int }
type typedIRBoundedSpreadAppendSite struct {
	source *typedIRBoundedSpreadAppendSource
	function *IRFunction
	block IRBlockID
	index int
	actual *IRInstr
	instruction IRInstr
	destination,suffix,result IRValueID
	destinationSymbol IRSymbolID
	make,makeStore,remainingStore,wantStore,minBranch,guardBranch,appendStore typedIRBoundedAppendLoc
}
type typedIRBoundedSpreadAppendProof struct{
	program *IRProgram
	bindings *typedIRInstanceBindings
	planner *typedIRInterfacePlanner
	sites map[typedIRBoundedAppendKey]*typedIRBoundedSpreadAppendSite
}
type typedIRBoundedAppendIR struct{
	p *IRProgram
	b *typedIRInstanceBindings
	f *IRFunction
	s *typedIRBoundedSpreadAppendSource
	defs map[IRValueID]typedIRBoundedAppendLoc
}

func(s *typedIRBoundedAppendIR) instruction(loc typedIRBoundedAppendLoc)*IRInstr{
	if loc.block==0||int(loc.block)>=len(s.f.Blocks)||loc.index<0||loc.index>=len(s.f.Blocks[loc.block].Instrs){return nil}
	return &s.f.Blocks[loc.block].Instrs[loc.index]
}
func(s *typedIRBoundedAppendIR) typeOf(id IRValueID)types.Type{
	if id==0||int(id)>=len(s.f.Values)||s.f.Values[id].ID!=id{return nil}
	t:=s.f.Values[id].Type
	if t==0||int(t)>=len(s.p.Types)||s.p.Types[t].ID!=t{return nil}
	return s.p.Types[t].Go
}
func(s *typedIRBoundedAppendIR) typed(id IRValueID,t types.Type)bool{
	return s.typeOf(id)!=nil&&types.Identical(s.typeOf(id),t)
}
func(s *typedIRBoundedAppendIR) valueExpr(id IRValueID,n ast.Expr)bool{
	return n!=nil&&s.typeOf(id)!=nil&&s.f.Values[id].Span==s.p.SpanNode(ast.Unparen(n))
}
func(s *typedIRBoundedAppendIR) builtin(i *IRInstr,n string)bool{
	return i!=nil&&i.Symbol!=0&&int(i.Symbol)<len(s.p.Symbols)&&
		s.p.Symbols[i.Symbol].ID==i.Symbol&&s.p.Symbols[i.Symbol].Object==types.Universe.Lookup(n)&&
		s.p.Symbols[i.Symbol].Kind==IRSymbolBuiltin
}
func(s *typedIRBoundedAppendIR) place(id IRPlaceID)*IRPlace{
	if id==0||int(id)>=len(s.f.Places)||s.f.Places[id].ID!=id{return nil}
	return &s.f.Places[id]
}
func(s *typedIRBoundedAppendIR) symbol(v *types.Var)IRSymbolID{
	if v==nil{return 0}
	// Locals have actual per-instance IDs; never intern a fresh
	// source object or guess its program-global SymbolID here.
	var out IRSymbolID
	for _,set:=range [][]IRSymbolID{s.f.Params,s.f.Locals}{
		for _,id:=range set{
			if id==0||int(id)>=len(s.p.Symbols)||s.p.Symbols[id].ID!=id{return 0}
			x:=s.p.Symbols[id]
			if x.Object!=v{continue}
			if out!=0||x.Kind!=IRSymbolVar||x.Global||x.External||x.Package!=s.f.Package{return 0}
			out=id
		}
	}
	if s.b==nil||s.b.locals[s.f.Instance][v]!=out{return 0}
	return out
}
func(s *typedIRBoundedAppendIR) rootPlace(id IRPlaceID,symbol IRSymbolID)bool{
	p:=s.place(id)
	return p!=nil&&symbol!=0&&p.Kind==IRPlaceSymbol&&p.Symbol==symbol&&p.Parent==0&&
		p.Base==0&&p.Index==0&&len(p.Field)==0&&p.Type==s.p.Symbols[symbol].Type
}
func(s *typedIRBoundedAppendIR) rootOf(id IRPlaceID)IRSymbolID{
	for count:=0;count<len(s.f.Places);count++{
		p:=s.place(id);if p==nil{return 0}
		if p.Kind==IRPlaceSymbol{return p.Symbol}
		if p.Parent==0||p.Parent>=id{return 0}
		id=p.Parent
	}
	return 0
}

func(s *typedIRBoundedAppendIR) operation(id IRValueID,op IROp,n ast.Node,inputs,places int)(typedIRBoundedAppendLoc,*IRInstr){
	loc:=s.defs[id]
	i:=s.instruction(loc)
	if i==nil||n==nil||i.Op!=op||i.Span!=s.p.SpanNode(n)||len(i.Results)!=1||i.Results[0]!=id||
		len(i.Inputs)!=inputs||len(i.Places)!=places||s.f.Values[id].Span!=i.Span||s.f.Values[id].Type!=i.Type||
		i.Callee!=0||i.Instance!=0||i.Closure!=0||i.Receiver!=IRReceiverNone{return typedIRBoundedAppendLoc{},nil}
	return loc,i
}
func(s *typedIRBoundedAppendIR) unique(op IROp,n ast.Node)(typedIRBoundedAppendLoc,*IRInstr){
	var out typedIRBoundedAppendLoc
	for j:=1;j<len(s.f.Blocks);j++{for k:=range s.f.Blocks[j].Instrs{
		i:=&s.f.Blocks[j].Instrs[k]
		if i.Op!=op||i.Span!=s.p.SpanNode(n){continue}
		if out.block!=0{return typedIRBoundedAppendLoc{},nil}
		out=typedIRBoundedAppendLoc{IRBlockID(j),k}
	}}
	return out,s.instruction(out)
}
func(s *typedIRBoundedAppendIR) rootLoad(id IRValueID,n ast.Expr,v *types.Var)(typedIRBoundedAppendLoc,bool){
	loc,i:=s.operation(id,IRLoad,ast.Unparen(n),0,1)
	return loc,i!=nil&&s.rootPlace(i.Places[0],s.symbol(v))&&s.typed(id,v.Type())
}
func(s *typedIRBoundedAppendIR) capacityLoad(id IRValueID,n ast.Expr)(typedIRBoundedAppendLoc,bool){
	r:=s.s.capacity
	if r.field==nil{return s.rootLoad(id,n,r.base)}
	loc,i:=s.operation(id,IRLoad,ast.Unparen(n),0,1)
	if i==nil||!s.typed(id,types.Typ[types.Uint64]){return loc,false}
	p:=s.place(i.Places[0])
	return loc,p!=nil&&p.Kind==IRPlaceField&&p.Symbol==0&&p.Base==0&&p.Index==0&&
		len(p.Field)==1&&p.Field[0]==r.ordinal&&s.rootPlace(p.Parent,s.symbol(r.base))
}
func(s *typedIRBoundedAppendIR) conversion(id IRValueID,n *ast.CallExpr,kind types.BasicKind)(typedIRBoundedAppendLoc,IRValueID,bool){
	loc,i:=s.operation(id,IRConvert,n,1,0)
	if i==nil||!s.typed(id,types.Typ[kind])||!s.valueExpr(i.Inputs[0],n.Args[0]){return loc,0,false}
	return loc,i.Inputs[0],true
}
func(s *typedIRBoundedAppendIR) exactConst(id IRValueID,n ast.Expr,kind types.BasicKind)bool{
	n=ast.Unparen(n)
	tv:=s.s.pkg.Info.Types[n]
	if tv.Value==nil||tv.Value.Kind()!=constant.Int{return false}
	_,i:=s.operation(id,IRConst,n,0,0)
	if i==nil&&kind==types.Int{
		// The actual binary-context conversion may materialize an
		// untyped integer before the final int operand.
		loc,c:=s.operation(id,IRConvert,n,1,0)
		if c==nil||!s.typed(id,types.Typ[types.Int])||
			!s.typed(c.Inputs[0],types.Typ[types.UntypedInt]){return false}
		other,raw:=s.operation(c.Inputs[0],IRConst,n,0,0)
		if raw==nil||!typedIRBoundedAppendBefore(other,loc){return false}
		i=raw
	}
	if i==nil||i.Constant==nil||i.Constant.Kind()!=constant.Int||
		!constant.Compare(i.Constant,token.EQL,tv.Value){return false}
	if s.typed(id,types.Typ[kind]){return true}
	return kind==types.Int&&types.Identical(tv.Type,types.Typ[types.UntypedInt])&&
		s.typed(id,types.Typ[types.UntypedInt])
}
func(s *typedIRBoundedAppendIR) boolean(id IRValueID)bool{
	t:=s.typeOf(id)
	if t==nil{return false}
	b,ok:=t.Underlying().(*types.Basic)
	return ok&&b.Info()&types.IsBoolean!=0
}
func(s *typedIRBoundedAppendIR) booleanStored(loc typedIRBoundedAppendLoc,value IRValueID,expr ast.Expr,or *ast.BinaryExpr,target types.Type)(IRValueID,bool){
	if !s.boolean(value)||target==nil||!types.Identical(s.typeOf(value),target){return 0,false}
	if s.valueExpr(value,expr){return value,true}
	at,c:=s.operation(value,IRConvert,or,1,0)
	if c==nil||!s.valueExpr(c.Inputs[0],expr)||!s.boolean(c.Inputs[0])||
		!types.AssignableTo(s.typeOf(c.Inputs[0]),target)||!typedIRBoundedAppendBefore(at,loc){return 0,false}
	return c.Inputs[0],true
}
func(s *typedIRBoundedAppendIR) rootStores(symbol IRSymbolID)[]typedIRBoundedAppendLoc{
	rows:=[]typedIRBoundedAppendLoc{}
	for j:=1;j<len(s.f.Blocks);j++{for k:=range s.f.Blocks[j].Instrs{
		i:=&s.f.Blocks[j].Instrs[k]
		if i.Op==IRStore&&len(i.Places)==1&&s.rootPlace(i.Places[0],symbol){
			rows=append(rows,typedIRBoundedAppendLoc{IRBlockID(j),k})
		}
	}}
	return rows
}
func(s *typedIRBoundedAppendIR) store(n ast.Node,v *types.Var)(typedIRBoundedAppendLoc,*IRInstr){
	var loc typedIRBoundedAppendLoc
	for _,row:=range s.rootStores(s.symbol(v)){
		i:=s.instruction(row)
		if i.Span!=s.p.SpanNode(n){continue}
		if loc.block!=0{return typedIRBoundedAppendLoc{},nil}
		loc=row
	}
	i:=s.instruction(loc)
	if i==nil||len(i.Inputs)!=1||len(i.Results)!=0{return typedIRBoundedAppendLoc{},nil}
	return loc,i
}
func(s *typedIRBoundedAppendIR) declareBefore(v *types.Var,n ast.Node,after,before typedIRBoundedAppendLoc)bool{
	count:=0
	for j:=1;j<len(s.f.Blocks);j++{for k:=range s.f.Blocks[j].Instrs{
		i:=&s.f.Blocks[j].Instrs[k]
		if i.Op!=IRDeclare||i.Symbol!=s.symbol(v){continue}
		if i.Span!=s.p.SpanNode(n)||IRBlockID(j)!=after.block||after.block!=before.block||
			k<=after.index||k>=before.index{return false}
		count++
	}}
	return count==1
}
func(s *typedIRBoundedAppendIR) soleInputUse(id IRValueID,want typedIRBoundedAppendLoc,arg int)bool{
	count:=0
	for j:=1;j<len(s.f.Blocks);j++{
		block:=&s.f.Blocks[j]
		for k:=range block.Instrs{for a,v:=range block.Instrs[k].Inputs{
			if v==id{
				if (typedIRBoundedAppendLoc{IRBlockID(j),k})!=want||a!=arg{return false}
				count++
			}
		}}
		for _,v:=range block.Term.Inputs{if v==id{return false}}
	}
	for _,place:=range s.f.Places[1:]{if place.Base==id||place.Index==id{return false}}
	return count==1
}
func typedIRBoundedAppendBefore(a,b typedIRBoundedAppendLoc)bool{
	return a.block!=0&&a.block==b.block&&a.index<b.index
}

func(s *typedIRBoundedAppendIR) reaches(from,to,cut IRBlockID)bool{
	queue:=[]IRBlockID{from};seen:=map[IRBlockID]bool{}
	for len(queue)!=0{
		x:=queue[0];queue=queue[1:]
		if x==0||x==cut||seen[x]||int(x)>=len(s.f.Blocks){continue}
		if x==to{return true}
		seen[x]=true;queue=append(queue,s.f.Blocks[x].Term.Targets...)
	}
	return false
}
// A necessary source-region step must execute on the first and every
// repeated visit to the actual append site, not merely on one path.
func(s *typedIRBoundedAppendIR) eachAppendBefore(step,appendLoc typedIRBoundedAppendLoc)bool{
	if step.block==appendLoc.block{return typedIRBoundedAppendBefore(step,appendLoc)}
	if step.block==0||s.reaches(s.f.Entry,appendLoc.block,step.block){return false}
	for _,next:=range s.f.Blocks[appendLoc.block].Term.Targets{
		if s.reaches(next,appendLoc.block,step.block){return false}
	}
	return true
}
func(s *typedIRBoundedAppendIR) branch(n ast.Node)(typedIRBoundedAppendLoc,*IRTerminator){
	var loc typedIRBoundedAppendLoc
	for j:=1;j<len(s.f.Blocks);j++{
		b:=&s.f.Blocks[j]
		if b.Term.Kind!=IRBranch||b.Term.Span!=s.p.SpanNode(n){continue}
		if loc.block!=0||len(b.Term.Inputs)!=1||len(b.Term.Targets)!=2||b.Term.Targets[0]==b.Term.Targets[1]{
			return typedIRBoundedAppendLoc{},nil
		}
		loc=typedIRBoundedAppendLoc{IRBlockID(j),len(b.Instrs)}
	}
	if loc.block==0{return loc,nil}
	return loc,&s.f.Blocks[loc.block].Term
}
func(s *typedIRBoundedAppendIR) jumpTo(from,to IRBlockID,n ast.Node)bool{
	if from==0||int(from)>=len(s.f.Blocks){return false}
	t:=s.f.Blocks[from].Term
	return t.Kind==IRJump&&t.Span==s.p.SpanNode(n)&&len(t.Targets)==1&&t.Targets[0]==to
}
func(s *typedIRBoundedAppendIR) predExactly(block IRBlockID,want map[IRBlockID]bool)bool{
	seen:=map[IRBlockID]bool{}
	for j:=1;j<len(s.f.Blocks);j++{for _,to:=range s.f.Blocks[j].Term.Targets{
		if to!=block{continue}
		id:=IRBlockID(j)
		if !want[id]||seen[id]{return false};seen[id]=true
	}}
	return reflect.DeepEqual(seen,want)
}

func typedIRBoundedAppendHasNode(n,needle ast.Node)bool{
	found:=false
	ast.Inspect(n,func(x ast.Node)bool{if x==needle{found=true;return false};return !found})
	return found
}

// Rejoin the exact original OR short-circuit lowering around the one
// mismatch comparison. Do not infer the guard from an unrelated
// same-typed Boolean. The actual true skip stores its true left result;
// the false route stores the actual right result, and only these two
// predecessors supply the final load.
func(s *typedIRBoundedAppendIR) guardResult(n ast.Expr,mismatch IRValueID)(IRValueID,bool){
	x:=ast.Unparen(n)
	if x==s.s.mismatch{return mismatch,true}
	or,ok:=x.(*ast.BinaryExpr)
	if !ok||or.Op!=token.LOR{return 0,false}
	leftHas,rightHas:=typedIRBoundedAppendHasNode(or.X,s.s.mismatch),typedIRBoundedAppendHasNode(or.Y,s.s.mismatch)
	if leftHas==rightHas{return 0,false}
	branch,t:=s.branch(or)
	done,load:=s.unique(IRLoad,or)
	if t==nil||load==nil||len(load.Places)!=1||len(load.Inputs)!=0||len(load.Results)!=1||
		!s.boolean(load.Results[0])||!types.Identical(s.typeOf(load.Results[0]),s.s.pkg.Info.TypeOf(or)){return 0,false}
	p:=s.place(load.Places[0])
	if p==nil||p.Symbol==0||int(p.Symbol)>=len(s.p.Symbols)||
		s.p.Symbols[p.Symbol].Object!=nil||!s.rootPlace(load.Places[0],p.Symbol){return 0,false}
	left:=t.Inputs[0]
	if !s.valueExpr(left,or.X)||!s.boolean(left)||!typedIRBoundedAppendBefore(s.defs[left],branch){return 0,false}
	skip:=t.Targets[0];rhs:=t.Targets[1]
	stores:=s.rootStores(p.Symbol)
	var leftStore,rightStore,zeroStore typedIRBoundedAppendLoc
	var right IRValueID
	for _,loc:=range stores{
		i:=s.instruction(loc)
		if i==nil||i.Span!=s.p.SpanNode(or)||len(i.Inputs)!=1{return 0,false}
		switch{
		case loc.block==skip:
			base,ok:=s.booleanStored(loc,i.Inputs[0],or.X,or,s.typeOf(load.Results[0]))
			if !ok||base!=left||leftStore.block!=0{return 0,false};leftStore=loc
		case loc.block==branch.block&&s.instruction(s.defs[i.Inputs[0]])!=nil&&s.instruction(s.defs[i.Inputs[0]]).Op==IRZero:
			if zeroStore.block!=0{return 0,false};zeroStore=loc
		default:
			base,ok:=s.booleanStored(loc,i.Inputs[0],or.Y,or,s.typeOf(load.Results[0]))
			if rightStore.block!=0||!ok{return 0,false}
			rightStore,right=loc,base
		}
	}
	if len(stores)!=3||leftStore.block==0||rightStore.block==0||zeroStore.block!=branch.block||
		!typedIRBoundedAppendBefore(zeroStore,branch)||!typedIRBoundedAppendBefore(s.defs[right],rightStore)||
		skip==rightStore.block||!s.jumpTo(skip,done.block,or)||!s.jumpTo(rightStore.block,done.block,or)||
		!s.predExactly(done.block,map[IRBlockID]bool{skip:true,rightStore.block:true})||
		!s.reaches(rhs,rightStore.block,branch.block)||s.reaches(skip,rightStore.block,branch.block)||
		s.reaches(s.f.Entry,rightStore.block,branch.block){return 0,false}
	if leftHas{
		v,ok:=s.guardResult(or.X,mismatch)
		if !ok||v!=left{return 0,false}
	}else{
		v,ok:=s.guardResult(or.Y,mismatch)
		if !ok||v!=right{return 0,false}
	}
	return load.Results[0],true
}


func(s *typedIRBoundedAppendIR) bindAppend(appendLoc typedIRBoundedAppendLoc,i *IRInstr)(*typedIRBoundedSpreadAppendSite,error){
	fail:=func()(*typedIRBoundedSpreadAppendSite,error){return nil,fmt.Errorf("different actual checked capacity-bound spread append IR")}
	r,p,f:=s.s,s.p,s.f
	if i==nil||i!=s.instruction(appendLoc)||i.Op!=IRAppend||!i.Spread||i.Ellipsis||
		len(i.Inputs)!=2||len(i.Results)!=1||len(i.Places)!=0||!s.builtin(i,"append")||
		i.Span!=p.SpanNode(r.appendCall)||!typedIRBoundedAppendByteSlice(s.typeOf(i.Inputs[0]))||
		!typedIRBoundedAppendByteSlice(s.typeOf(i.Inputs[1]))||!typedIRBoundedAppendByteSlice(s.typeOf(i.Results[0]))||
		s.defs[i.Results[0]]!=appendLoc||i.Type!=f.Values[i.Results[0]].Type{return fail()}
	dst,capSymbol,countSymbol,remSymbol,wantSymbol:=s.symbol(r.dst),s.symbol(r.capacity.base),s.symbol(r.count),s.symbol(r.remaining),s.symbol(r.want)
	srcSymbol:=s.symbol(r.src)
	if dst==0||capSymbol==0||countSymbol==0||remSymbol==0||wantSymbol==0||srcSymbol==0{return fail()}
	local:=map[IRSymbolID]bool{}
	for _,id:=range f.Locals{local[id]=true}
	param:=map[IRSymbolID]bool{}
	for _,id:=range f.Params{param[id]=true}
	if !local[dst]||!local[countSymbol]||!local[remSymbol]||!local[wantSymbol]||!param[capSymbol]||
		(!local[srcSymbol]&&!param[srcSymbol]){return fail()}
	protected:=map[IRSymbolID]bool{dst:true,capSymbol:true,countSymbol:true,remSymbol:true,wantSymbol:true}
	for _,id:=range append(append([]IRSymbolID(nil),f.Captures...),f.CapturedCells...){if protected[id]{return fail()}}

	// Original fresh header allocation and sole first store.
	makeStore,ms:=s.store(r.makeAssign,r.dst)
	if ms==nil{return fail()}
	makeLoc,m:=s.operation(ms.Inputs[0],IRMake,r.makeCall,2,0)
	if m==nil||!s.builtin(m,"make")||!typedIRBoundedAppendByteSlice(s.typeOf(m.Results[0]))||
		!s.exactConst(m.Inputs[0],r.makeCall.Args[1],types.Int)||
		!typedIRBoundedAppendBefore(makeLoc,makeStore)||!s.declareBefore(r.dst,r.makeAssign,makeLoc,makeStore)||
		!s.soleInputUse(m.Results[0],makeStore,0){return fail()}
	capLoc,capInput,ok:=s.conversion(m.Inputs[1],r.makeCap,types.Int)
	capLoad,ok2:=s.capacityLoad(capInput,r.makeCap.Args[0])
	if !ok||!ok2||!typedIRBoundedAppendBefore(capLoad,capLoc)||!typedIRBoundedAppendBefore(capLoc,makeLoc){return fail()}
	if !s.reaches(f.Entry,appendLoc.block,0)||
		(makeStore.block!=appendLoc.block&&s.reaches(f.Entry,appendLoc.block,makeStore.block))||
		(makeStore.block==appendLoc.block&&!typedIRBoundedAppendBefore(makeStore,appendLoc)){return fail()}

	// Exact current destination header and source slice expression.
	dstLoad,ok:=s.rootLoad(i.Inputs[0],r.appendCall.Args[0],r.dst)
	viewLoc,view:=s.operation(i.Inputs[1],IRSliceView,r.spread,3,0)
	if !ok||view==nil||view.BoundMask!=3||
		!typedIRBoundedAppendBefore(dstLoad,viewLoc)||!typedIRBoundedAppendBefore(viewLoc,appendLoc)||
		!s.soleInputUse(i.Inputs[0],appendLoc,0)||!s.soleInputUse(i.Inputs[1],appendLoc,1){return fail()}
	srcLoad,ok:=s.rootLoad(view.Inputs[0],r.spread.X,r.src)
	highLoc,high:=s.operation(view.Inputs[2],IRBinary,r.highAdd,2,0)
	if !ok||high==nil||high.Token!=token.ADD||!s.typed(high.Results[0],types.Typ[types.Int])||
		!s.exactConst(view.Inputs[1],r.spread.Low,types.Int)||!s.exactConst(high.Inputs[0],r.highAdd.X,types.Int)||
		!typedIRBoundedAppendBefore(dstLoad,srcLoad)||!typedIRBoundedAppendBefore(srcLoad,highLoc)||
		!typedIRBoundedAppendBefore(highLoc,viewLoc){return fail()}
	highConvert,countInput,ok:=s.conversion(high.Inputs[1],r.highConvert,types.Int)
	highCount,ok2:=s.rootLoad(countInput,r.highConvert.Args[0],r.count)
	if !ok||!ok2||!typedIRBoundedAppendBefore(highCount,highConvert)||!typedIRBoundedAppendBefore(highConvert,highLoc){return fail()}
	appendStore,as:=s.store(r.appendAssign,r.dst)
	if as==nil||as.Inputs[0]!=i.Results[0]||!typedIRBoundedAppendBefore(appendLoc,appendStore)||
		!s.soleInputUse(i.Results[0],appendStore,0){return fail()}

	// Original current loop count and exact remaining capacity calculation.
	countStore,cs:=s.store(r.countAssign,r.count)
	if cs==nil||!s.valueExpr(cs.Inputs[0],r.countAssign.Rhs[0])||
		!s.typed(cs.Inputs[0],types.Typ[types.Uint32])||
		!s.declareBefore(r.count,r.countAssign,s.defs[cs.Inputs[0]],countStore){return fail()}
	remainingStore,rs:=s.store(r.remainingAssign,r.remaining)
	wantStore,ws:=s.store(r.wantAssign,r.want)
	if rs==nil||ws==nil{return fail()}
	remLoc,rem:=s.operation(rs.Inputs[0],IRBinary,r.remainingSub,2,0)
	if rem==nil||rem.Token!=token.SUB||!s.typed(rem.Results[0],types.Typ[types.Uint64])||
		!s.exactConst(ws.Inputs[0],r.wantAssign.Rhs[0],types.Uint64)||
		!typedIRBoundedAppendBefore(countStore,remLoc)||!typedIRBoundedAppendBefore(remLoc,remainingStore)||
		!typedIRBoundedAppendBefore(remainingStore,s.defs[ws.Inputs[0]])||
		!s.declareBefore(r.remaining,r.remainingAssign,remLoc,remainingStore)||
		!s.declareBefore(r.want,r.wantAssign,s.defs[ws.Inputs[0]],wantStore){return fail()}
	remainingBound,ok:=s.capacityLoad(rem.Inputs[0],r.remainingSub.X)
	lenConvert,lenInput,ok2:=s.conversion(rem.Inputs[1],r.lenConvert,types.Uint64)
	lenLoc,l:=s.operation(lenInput,IRLen,r.lenCall,1,0)
	if !ok||!ok2||l==nil||!s.builtin(l,"len")||!s.typed(l.Results[0],types.Typ[types.Int])||
		!typedIRBoundedAppendBefore(remainingBound,lenLoc)||!typedIRBoundedAppendBefore(lenLoc,lenConvert)||
		!typedIRBoundedAppendBefore(lenConvert,remLoc){return fail()}
	lenLoad,ok:=s.rootLoad(l.Inputs[0],r.lenCall.Args[0],r.dst)
	if !ok||!typedIRBoundedAppendBefore(remainingBound,lenLoad)||!typedIRBoundedAppendBefore(lenLoad,lenLoc)||
		!s.soleInputUse(l.Inputs[0],lenLoc,0){return fail()}

	// Exact min guard: its only true arm writes remaining to want.
	minLoc,min:=s.unique(IRBinary,r.minCompare)
	minBranch,minTerm:=s.branch(r.minIf)
	if min==nil||len(min.Inputs)!=2||len(min.Results)!=1||min.Token!=token.LSS||!s.boolean(min.Results[0])||
		minTerm==nil||minTerm.Inputs[0]!=min.Results[0]||
		!typedIRBoundedAppendBefore(wantStore,minLoc)||!typedIRBoundedAppendBefore(minLoc,minBranch){return fail()}
	a,ok:=s.rootLoad(min.Inputs[0],r.minCompare.X,r.remaining)
	b,ok2:=s.rootLoad(min.Inputs[1],r.minCompare.Y,r.want)
	minStore,mi:=s.store(r.minAssign,r.want)
	if !ok||!ok2||mi==nil||minStore.block!=minTerm.Targets[0]||
		!typedIRBoundedAppendBefore(a,b)||!typedIRBoundedAppendBefore(b,minLoc){return fail()}
	mr,ok:=s.rootLoad(mi.Inputs[0],r.minAssign.Rhs[0],r.remaining)
	if !ok||!typedIRBoundedAppendBefore(mr,minStore){return fail()}
	yes,no:=minTerm.Targets[0],minTerm.Targets[1]
	jump:=f.Blocks[yes].Term
	if jump.Kind!=IRJump||len(jump.Targets)!=1||
		!s.jumpTo(yes,jump.Targets[0],r.minIf)||!s.jumpTo(no,jump.Targets[0],r.minIf)||
		!s.predExactly(jump.Targets[0],map[IRBlockID]bool{yes:true,no:true}){return fail()}

	// Exact mismatch comparison and rejecting condition; the return arm
	// cannot reach the append. Verify the shared short-circuit OR
	// lowering from its checked mismatch through the actual branch.
	mismatchLoc,mismatch:=s.unique(IRBinary,r.mismatch)
	if mismatch==nil||mismatch.Token!=token.NEQ||len(mismatch.Inputs)!=2||len(mismatch.Results)!=1||
		!s.boolean(mismatch.Results[0]){return fail()}
	countAt,wantAt:=0,1
	var wantExpr ast.Expr=r.mismatch.Y
	if ast.Unparen(r.mismatch.X)!=r.mismatchConvert{countAt,wantAt=1,0;wantExpr=r.mismatch.X}
	convertLoc,converted,ok:=s.conversion(mismatch.Inputs[countAt],r.mismatchConvert,types.Uint64)
	guardCount,ok2:=s.rootLoad(converted,r.mismatchConvert.Args[0],r.count)
	guardWant,ok3:=s.rootLoad(mismatch.Inputs[wantAt],wantExpr,r.want)
	if !ok||!ok2||!ok3||!typedIRBoundedAppendBefore(guardCount,convertLoc)||
		!typedIRBoundedAppendBefore(convertLoc,mismatchLoc)||!typedIRBoundedAppendBefore(guardWant,mismatchLoc){return fail()}
	guardValue,ok:=s.guardResult(r.guard.Cond,mismatch.Results[0])
	guardBranch,guardTerm:=s.branch(r.guard)
	if !ok||guardTerm==nil||guardTerm.Inputs[0]!=guardValue||!typedIRBoundedAppendBefore(s.defs[guardValue],guardBranch)||
		!s.reaches(guardTerm.Targets[1],appendLoc.block,0)||s.reaches(guardTerm.Targets[0],appendLoc.block,0)||
		!s.eachAppendBefore(minBranch,appendLoc)||!s.eachAppendBefore(remainingStore,appendLoc)||
		!s.eachAppendBefore(wantStore,appendLoc)||!s.eachAppendBefore(countStore,appendLoc)||
		!s.eachAppendBefore(guardBranch,appendLoc){return fail()}

	// Actual local root stores are exhausted. The checked theorem
	// rejects all source aliases before/in the loop; additionally
	// every actual early load/address/derived place use of the
	// destination is limited to those two independently bound values.
	wantStores:=map[IRSymbolID]map[typedIRBoundedAppendLoc]bool{
		dst:{makeStore:true,appendStore:true},countSymbol:{countStore:true},
		remSymbol:{remainingStore:true},wantSymbol:{wantStore:true,minStore:true},capSymbol:{},
	}
	for sym,want:=range wantStores{
		actual:=map[typedIRBoundedAppendLoc]bool{}
		for _,loc:=range s.rootStores(sym){actual[loc]=true}
		if !reflect.DeepEqual(actual,want){return fail()}
	}
	loopSpan:=p.SpanNode(r.loop)
	for j:=1;j<len(f.Blocks);j++{for k:=range f.Blocks[j].Instrs{
		instr:=&f.Blocks[j].Instrs[k]
		loc:=typedIRBoundedAppendLoc{IRBlockID(j),k}
		for _,id:=range instr.Places{
			root:=s.rootOf(id)
			if root==dst&&instr.Span.File!=loopSpan.File{return fail()}
			if root==dst&&instr.Span.Start<loopSpan.End{
				if loc!=makeStore&&loc!=appendStore&&loc!=lenLoad&&loc!=dstLoad{return fail()}
				if !s.rootPlace(id,dst){return fail()}
			}
			if protected[root]&&root!=dst{
				if instr.Op==IRAddress||instr.Op==IRStore&&!s.rootPlace(id,root){return fail()}
			}
		}
	}}
	return &typedIRBoundedSpreadAppendSite{source:r,function:f,block:appendLoc.block,index:appendLoc.index,
		actual:i,instruction:typedIRBoundedAppendCopyInstruction(*i),destination:i.Inputs[0],suffix:i.Inputs[1],result:i.Results[0],
		destinationSymbol:dst,make:makeLoc,makeStore:makeStore,remainingStore:remainingStore,wantStore:wantStore,
		minBranch:minBranch,guardBranch:guardBranch,appendStore:appendStore},nil
}
func typedIRBoundedAppendCopyInstruction(i IRInstr)IRInstr{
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

func prepareTypedIRBoundedSpreadAppend(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(*typedIRBoundedSpreadAppendProof,error){
	if p==nil||p.Compiler==nil||p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
		b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
		q==nil||q.program!=p||q.inventoryPending||q.familyBindings!=nil&&q.familyBindings!=b{
		return nil,fmt.Errorf("missing actual final checked bounded spread append proof owner")
	}
	proof:=&typedIRBoundedSpreadAppendProof{program:p,bindings:b,planner:q,sites:map[typedIRBoundedAppendKey]*typedIRBoundedSpreadAppendSite{}}
	for _,f:=range p.Functions{
		if f==nil{return nil,fmt.Errorf("missing actual bounded spread append function")}
		for j:=1;j<len(f.Blocks);j++{for k:=range f.Blocks[j].Instrs{
			i:=&f.Blocks[j].Instrs[k]
			if i.Op!=IRAppend||!i.Spread&&len(i.Inputs)==1{continue}
			fail:=func(err error)(*typedIRBoundedSpreadAppendProof,error){return nil,irUnsupported(i.Span,err.Error())}
			if f.Decl==nil||f.Body!=f.Decl.Body||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||
				f.Instance==0||b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f||f.Entry==0||
				int(f.Entry)>=len(f.Blocks){
				return fail(fmt.Errorf("bounded spread append requires an original ordinary function"))
			}
			pkg:=p.SourcePackage(f.Package)
			inst:=b.Graph.Instance(f.Instance)
			if pkg==nil||pkg.Info==nil||pkg.Type==nil||inst==nil||inst.Package!=pkg||inst.Decl!=f.Decl||
				inst.Origin==nil||pkg.Info.Defs[f.Decl.Name]!=inst.Origin||b.Graph.packages[pkg.Type]!=pkg{
				return fail(fmt.Errorf("different actual bounded spread append declaration binding"))
			}
			var call *ast.CallExpr
			count:=0
			ast.Inspect(f.Decl.Body,func(n ast.Node)bool{
				x,ok:=n.(*ast.CallExpr)
				if ok&&p.SpanNode(x)==i.Span{call=x;count++}
				return true
			})
			if count!=1||call==nil{return fail(fmt.Errorf("missing exact original bounded spread append call"))}
			source,err:=typedIRBoundedSpreadAppendSourceFor(pkg,f.Decl,call)
			if err!=nil{return fail(err)}
			check:=&typedIRBoundedAppendIR{p:p,b:b,f:f,s:source,defs:map[IRValueID]typedIRBoundedAppendLoc{}}
			for bi:=1;bi<len(f.Blocks);bi++{
				block:=&f.Blocks[bi]
				if block.ID!=IRBlockID(bi)||block.Term.Kind==IRTermInvalid{return fail(fmt.Errorf("different actual checked bounded append CFG"))}
				for _,to:=range block.Term.Targets{
					if to==0||int(to)>=len(f.Blocks){return fail(fmt.Errorf("different actual checked bounded append CFG successor"))}
				}
				for ii,instr:=range block.Instrs{for _,id:=range instr.Results{
					if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id||check.defs[id].block!=0{
						return fail(fmt.Errorf("different actual checked bounded append value definitions"))
					}
					check.defs[id]=typedIRBoundedAppendLoc{block.ID,ii}
				}}
			}
			loc:=typedIRBoundedAppendLoc{IRBlockID(j),k}
			site,err:=check.bindAppend(loc,i)
			if err!=nil{return fail(err)}
			key:=typedIRBoundedAppendKey{f.Symbol,loc.block,loc.index}
			if proof.sites[key]!=nil{return fail(fmt.Errorf("duplicate actual bounded spread append site"))}
			proof.sites[key]=site
		}}
	}
	return proof,nil
}
func(r *typedIRBoundedSpreadAppendProof) site(f *IRFunction,block IRBlockID,index int)(*typedIRBoundedSpreadAppendSite,bool){
	if r==nil||r.program==nil||f==nil||r.program.Function(f.Symbol)!=f||block==0||
		int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return nil,false}
	site:=r.sites[typedIRBoundedAppendKey{f.Symbol,block,index}]
	actual:=&f.Blocks[block].Instrs[index]
	if site==nil||site.function!=f||site.block!=block||site.index!=index||site.actual!=actual||
		!reflect.DeepEqual(typedIRBoundedAppendCopyInstruction(*actual),site.instruction){return nil,false}
	return site,true
}
func(r *typedIRBoundedSpreadAppendProof) revalidate()error{
	if r==nil{return fmt.Errorf("missing actual explicit bounded spread append proof")}
	next,err:=prepareTypedIRBoundedSpreadAppend(r.program,r.bindings,r.planner)
	if err!=nil{return err}
	if len(next.sites)!=len(r.sites){return fmt.Errorf("different actual bounded spread append proof roster")}
	for k,old:=range r.sites{
		now:=next.sites[k]
		if old==nil||now==nil||old.function!=now.function||old.actual!=now.actual||
			!reflect.DeepEqual(*old.source,*now.source)||!reflect.DeepEqual(old.instruction,now.instruction)||
			old.destination!=now.destination||old.suffix!=now.suffix||old.result!=now.result||
			old.destinationSymbol!=now.destinationSymbol||old.make!=now.make||old.makeStore!=now.makeStore||
			old.remainingStore!=now.remainingStore||old.wantStore!=now.wantStore||old.minBranch!=now.minBranch||
			old.guardBranch!=now.guardBranch||old.appendStore!=now.appendStore{
			return fmt.Errorf("different actual checked bounded spread append site receipt")
		}
		if _,ok:=r.site(old.function,k.block,k.index);!ok{return fmt.Errorf("different actual retained bounded spread append instruction")}
	}
	return nil
}


type typedIRBoundedSpreadPhysicalSource struct {
	Span IRSpan `json:"span"`
	SHA256 string `json:"sha256"`
}
type typedIRBoundedSpreadAppendReceiptRow struct{
	GoPackage string `json:"go_package"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	Declaration typedIRBoundedSpreadPhysicalSource `json:"declaration"`
	Allocation typedIRBoundedSpreadPhysicalSource `json:"allocation"`
	Remaining typedIRBoundedSpreadPhysicalSource `json:"remaining"`
	MinGuard typedIRBoundedSpreadPhysicalSource `json:"min_guard"`
	RejectGuard typedIRBoundedSpreadPhysicalSource `json:"reject_guard"`
	Append typedIRBoundedSpreadPhysicalSource `json:"append"`
	Function IRSymbolID `json:"function"`
	Instance IRInstanceID `json:"instance"`
	Block IRBlockID `json:"block"`
	Instruction int `json:"instruction"`
	DestinationSymbol IRSymbolID `json:"destination_symbol"`
	Destination IRValueID `json:"destination"`
	Suffix IRValueID `json:"suffix"`
	Result IRValueID `json:"result"`
	CapacityFieldOrdinal int `json:"capacity_field_ordinal"`
	CopyOutNoGrowth bool `json:"copy_out_no_growth"`
}
func(r *typedIRBoundedSpreadAppendProof) receipt()(any,error){
	if err:=r.revalidate();err!=nil{return nil,err}
	keys:=make([]typedIRBoundedAppendKey,0,len(r.sites))
	for key:=range r.sites{keys=append(keys,key)}
	sort.Slice(keys,func(i,j int)bool{
		a,b:=keys[i],keys[j]
		if a.symbol!=b.symbol{return a.symbol<b.symbol}
		if a.block!=b.block{return a.block<b.block}
		return a.index<b.index
	})
	rows:=[]typedIRBoundedSpreadAppendReceiptRow{}
	for _,key:=range keys{
		s:=r.sites[key];p:=r.program;src:=s.source
		if s.function.File==0||int(s.function.File)>=len(p.Files){return nil,fmt.Errorf("missing actual bounded spread source file")}
		file:=p.Files[s.function.File]
		if file.Source==nil||file.AST==nil||p.SourcePackage(file.Package)!=src.pkg||
			p.fileIDs[file.AST]!=file.ID{return nil,fmt.Errorf("different actual bounded spread physical source owner")}
		physical:=func(n ast.Node)(typedIRBoundedSpreadPhysicalSource,error){
			var out typedIRBoundedSpreadPhysicalSource
			if n==nil||p.Compiler==nil||p.Compiler.fs==nil{return out,fmt.Errorf("missing bounded append original source region")}
			tf:=p.Compiler.fs.File(n.Pos())
			span:=p.SpanNode(n)
			if tf==nil||tf!=p.Compiler.fs.File(n.End())||tf!=p.Compiler.fs.File(file.AST.Pos())||
				tf.Size()!=len(file.Source)||span.File!=file.ID||
				span.Start!=int(n.Pos())-tf.Base()||span.End!=int(n.End())-tf.Base()||
				span.Start<0||span.End<=span.Start||span.End>len(file.Source){
				return out,fmt.Errorf("different actual bounded append original physical source region")
			}
			return typedIRBoundedSpreadPhysicalSource{span,typedIRManualDigest(file.Source[span.Start:span.End])},nil
		}
		row:=typedIRBoundedSpreadAppendReceiptRow{GoPackage:src.pkg.Type.Path(),GoFile:file.Path,GoSHA256:typedIRManualDigest(file.Source),
			Function:key.symbol,Instance:s.function.Instance,Block:key.block,Instruction:key.index,
			DestinationSymbol:s.destinationSymbol,Destination:s.destination,Suffix:s.suffix,Result:s.result,
			CapacityFieldOrdinal:src.capacity.ordinal,CopyOutNoGrowth:true}
		var err error
		for _,part:=range []struct{node ast.Node;dst *typedIRBoundedSpreadPhysicalSource}{
			{src.decl,&row.Declaration},{src.makeCall,&row.Allocation},{src.remainingSub,&row.Remaining},
			{src.minIf,&row.MinGuard},{src.guard,&row.RejectGuard},{src.appendCall,&row.Append},
		}{
			*part.dst,err=physical(part.node);if err!=nil{return nil,err}
		}
		rows=append(rows,row)
	}
	return struct{
		Schema string `json:"schema"`
		NoGrowthOnly bool `json:"no_growth_only"`
		Sites []typedIRBoundedSpreadAppendReceiptRow `json:"sites"`
	}{"go2rust-bounded-spread-append/receipt-v1",true,rows},nil
}
