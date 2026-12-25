package compiler

// Explicit future bounded private value-append phases, separate from
// the existing (single growth loop/no later append/no view) v1 proof.
// Group *all* growth and prefix observations of one checked private
// slice Var. A later bounded acyclic append may reallocate only when
// every older sampled header was consumed locally and all synchronous
// callable aliases have been proved nonescaping. A prefix view has
// exactly high = min(nonnegative constant, len(same current header));
// no arbitrary rebinding, capacity observation, full slice or escape.
// This leaf is proof-only; it does not enable any renderer/profile.

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"sort"
)

type typedIRPrivateAppendPhaseSource struct {
	call *ast.CallExpr
	assignment *ast.AssignStmt
	afterLoop bool
}
type typedIRPrivateAppendPrefixSource struct {
	assignment *ast.AssignStmt
	view *ast.SliceExpr
	minimum, length *ast.CallExpr
	ceiling int64
}
type typedIRPrivateBoundedValueAppendPhasesSource struct {
	base *typedIRPrivateBoundedValueAppendSource
	appends []typedIRPrivateAppendPhaseSource
	prefix *typedIRPrivateAppendPrefixSource
	maximum int64
}

func typedIRPrivateAppendPhaseOwner(parents map[ast.Node]ast.Node,decl *ast.FuncDecl,stmt ast.Stmt)(*ast.ForStmt,bool){
	for n:=parents[stmt];n!=nil;n=parents[n]{
		if n==decl.Body{return nil,true}
		switch x:=n.(type){
		case *ast.BlockStmt,*ast.IfStmt:
		case *ast.ForStmt:
			if !typedIRPrivateAppendTopLevel(decl,x)||x.Body==nil||
				!typedIRPrivateAppendInside(parents,stmt,x.Body){return nil,false}
			return x,true
		default:return nil,false
		}
	}
	return nil,false
}

// Narrow source proof for a sole private root, using the same canonical
// checked AST and immutable source objects as the original v1 theorem.
// Passing the second append selects the same complete root proof; it
// cannot grant just one site while leaving another unproved.
func typedIRPrivateBoundedValueAppendPhasesSourceFor(pkg *Package,decl *ast.FuncDecl,call *ast.CallExpr)(*typedIRPrivateBoundedValueAppendPhasesSource,error){
	fail:=func(reason string)(*typedIRPrivateBoundedValueAppendPhasesSource,error){
		return nil,fmt.Errorf("unproved checked bounded private value append phases (%s)",reason)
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
	name,ok:=call.Args[0].(*ast.Ident)
	if !ok{return fail("actual-local-destination")}
	dst,_:=info.Uses[name].(*types.Var)
	if dst==nil{return fail("actual-local-destination")}
	slice,ok:=types.Unalias(dst.Type()).(*types.Slice)
	if !ok||!types.Identical(info.TypeOf(call),dst.Type())||
		!types.Identical(info.TypeOf(call.Args[1]),slice.Elem())||
		!typedIRPrivateAppendValueType(slice.Elem(),map[types.Type]bool{}){
		return fail("ordinary-nonreference-value-element")
	}
	parents:=typedIRPrivateAppendParents(decl.Body)
	base:=&typedIRPrivateBoundedValueAppendSource{pkg:pkg,decl:decl,origin:origin,dst:dst,
		slice:slice,elem:slice.Elem(),uses:map[*ast.Ident]typedIRPrivateAppendSourceUse{}}
	r:=&typedIRPrivateBoundedValueAppendPhasesSource{base:base}
	var loop *ast.ForStmt
	reachedSelected:=false
	valid:=true
	// Collect every exact nonspread append of this root before assigning
	// its maximum length. A shadowed builtin or a different checked
	// variable cannot be a phase; remaining root Uses are checked below.
	ast.Inspect(decl.Body,func(node ast.Node)bool{
		if !valid{return false}
		c,ok:=node.(*ast.CallExpr)
		if !ok||len(c.Args)==0||!typedIRPrivateAppendBuiltin(info,c.Fun,"append")||
			!typedIRPrivateAppendUse(info,c.Args[0],dst){return true}
		id,ok:=c.Args[0].(*ast.Ident)
		a,ok2:=parents[c].(*ast.AssignStmt)
		if !ok||!ok2||c.Ellipsis.IsValid()||len(c.Args)!=2||
			!types.Identical(info.TypeOf(c),dst.Type())||!types.Identical(info.TypeOf(c.Args[1]),slice.Elem())||
			a.Tok!=token.ASSIGN||len(a.Lhs)!=1||len(a.Rhs)!=1||a.Rhs[0]!=c{
			valid=false;return false
		}
		target,ok:=a.Lhs[0].(*ast.Ident)
		if !ok||info.Uses[target]!=dst{valid=false;return false}
		owner,ok:=typedIRPrivateAppendPhaseOwner(parents,decl,a)
		if !ok{valid=false;return false}
		if owner!=nil{
			if loop!=nil{valid=false;return false}
			loop=owner
			base.appendCall,base.appendAssign=c,a
		}
		r.appends=append(r.appends,typedIRPrivateAppendPhaseSource{c,a,owner==nil})
		base.uses[id]=typedIRPrivateAppendSourceUse{"append-base",c,id}
		base.uses[target]=typedIRPrivateAppendSourceUse{"append-store",a,target}
		if c==call{reachedSelected=true}
		return true
	})
	if !valid||!reachedSelected||loop==nil||len(r.appends)==0||len(r.appends)>2{
		return fail("one-loop-and-optional-acyclic-late-append")
	}
	sort.Slice(r.appends,func(i,j int)bool{return r.appends[i].call.Pos()<r.appends[j].call.Pos()})
	if r.appends[0].afterLoop||r.appends[0].call!=base.appendCall||
		len(r.appends)==2&&(!r.appends[1].afterLoop||r.appends[1].assignment.Pos()<=loop.End()){
		return fail("ordered-growth-phases")
	}
	base.loop=loop
	for _,stmt:=range decl.Body.List{
		d,ok:=stmt.(*ast.DeclStmt);if !ok{continue}
		g,ok:=d.Decl.(*ast.GenDecl);if !ok||g.Tok!=token.VAR{continue}
		for _,row:=range g.Specs{
			v,ok:=row.(*ast.ValueSpec);if !ok{continue}
			for _,id:=range v.Names{
				if info.Defs[id]!=dst{continue}
				if base.spec!=nil||len(v.Names)!=1||len(v.Values)!=0||v.Type==nil||v.End()>=loop.Pos(){
					return fail("private-explicit-zero-slice")
				}
				base.spec=v
			}
		}
	}
	if base.spec==nil{return fail("private-explicit-zero-slice")}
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
	if !ok||bound<start||bound-start>typedIRPrivateValueAppendMaxTrips-int64(len(r.appends)-1)||
		!ok2||post.Tok!=token.INC||!typedIRPrivateAppendUse(info,post.X,counter){
		return fail("actual-counted-loop-post-bound")
	}
	base.counter,base.init,base.cond,base.post=counter,init,cond,post
	base.start,base.bound=start,bound
	r.maximum=bound-start+int64(len(r.appends)-1)
	if r.maximum<=0{return fail("positive-maximum-growth-length")}

	// A private prefix does not need capacity parity. Its high bound
	// is exactly a canonical min of a nonnegative checked int constant
	// and len of this same root. It cannot add elements, expose extra
	// capacity or leave an independently retained header. Every
	// earlier growth site is physically before this source assignment.
	ast.Inspect(decl.Body,func(node ast.Node)bool{
		if !valid{return false}
		a,ok:=node.(*ast.AssignStmt)
		if !ok||len(a.Lhs)!=1||!typedIRPrivateAppendUse(info,a.Lhs[0],dst){return true}
		for _,site:=range r.appends{if site.assignment==a{return true}}
		if r.prefix!=nil||a.Tok!=token.ASSIGN||len(a.Rhs)!=1||
			a.Pos()<=loop.End()||a.Pos()<=r.appends[len(r.appends)-1].assignment.End(){
			valid=false;return false
		}
		owner,ok:=typedIRPrivateAppendPhaseOwner(parents,decl,a)
		if !ok||owner!=nil{valid=false;return false}
		target,ok:=a.Lhs[0].(*ast.Ident)
		view,ok2:=a.Rhs[0].(*ast.SliceExpr)
		if !ok||!ok2||view.Low!=nil||view.Max!=nil||view.Slice3||view.High==nil||
			!types.Identical(info.TypeOf(view),dst.Type()){
			valid=false;return false
		}
		sample,ok:=view.X.(*ast.Ident)
		minimum,ok2:=view.High.(*ast.CallExpr)
		if !ok||info.Uses[sample]!=dst||!ok2||minimum.Ellipsis.IsValid()||len(minimum.Args)!=2||
			!typedIRPrivateAppendBuiltin(info,minimum.Fun,"min")||
			!types.Identical(info.TypeOf(minimum),types.Typ[types.Int]){
			valid=false;return false
		}
		ceiling,ok:=typedIRPrivateAppendConst(info,minimum.Args[0])
		length,ok2:=minimum.Args[1].(*ast.CallExpr)
		if !ok||ceiling<0||!ok2||length.Ellipsis.IsValid()||len(length.Args)!=1||
			!typedIRPrivateAppendBuiltin(info,length.Fun,"len")||
			!types.Identical(info.TypeOf(length),types.Typ[types.Int]){
			valid=false;return false
		}
		inner,ok:=length.Args[0].(*ast.Ident)
		if !ok||info.Uses[inner]!=dst{valid=false;return false}
		r.prefix=&typedIRPrivateAppendPrefixSource{a,view,minimum,length,ceiling}
		base.uses[target]=typedIRPrivateAppendSourceUse{"prefix-store",a,target}
		base.uses[sample]=typedIRPrivateAppendSourceUse{"prefix-base",view,sample}
		base.uses[inner]=typedIRPrivateAppendSourceUse{"prefix-len",length,inner}
		return true
	})
	if !valid{return fail("exact-post-growth-same-slot-minimum-prefix")}
	protectCounter:=map[*types.Var]bool{counter:true}
	protectDst:=map[*types.Var]bool{dst:true}
	cache:=map[*types.Var]*typedIRPrivateAppendCallableSource{}
	ast.Inspect(decl.Body,func(node ast.Node)bool{
		if !valid{return false}
		switch x:=node.(type){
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
			if _,exists:=base.uses[x];exists{break}
			if x.Pos()<loop.End()||typedIRPrivateAppendInLiteral(parents,x){valid=false;break}
			if u,ok:=typedIRPrivateAppendReadUse(info,parents,x,true);ok{base.uses[x]=u;break}
			c,ok:=parents[x].(*ast.CallExpr)
			if !ok||len(c.Args)!=1||c.Args[0]!=x{valid=false;break}
			fn,ok:=c.Fun.(*ast.Ident)
			if !ok{valid=false;break}
			v,_:=info.Uses[fn].(*types.Var)
			if v==nil{valid=false;break}
			callee:=cache[v]
			if callee==nil{
				var admitted bool
				callee,admitted=typedIRPrivateAppendCallableFor(base,parents,c)
				if !admitted||callee==nil{valid=false;break}
				cache[v]=callee
			}
			base.uses[x]=typedIRPrivateAppendSourceUse{"call",c,x}
			base.postCalls=append(base.postCalls,typedIRPrivateAppendCallSource{c,callee})
		}
		return valid
	})
	if !valid{return fail("capacity/backing-observer-or-unbounded-counter")}
	sort.Slice(base.postCalls,func(i,j int)bool{return base.postCalls[i].call.Pos()<base.postCalls[j].call.Pos()})
	return r,nil
}

// Bind actual grouped IR without weakening the v1 single-site proof.
// The old helper remains the authority for the ordinary pure element,
// nil/length/range and known local callable observations. Special
// append/prefix samples are removed from that observer subset only
// after establishing their exact sole instruction/Store use.
type typedIRPrivateAppendPhaseIRSite struct {
	source typedIRPrivateAppendPhaseSource
	location, store, sample typedIRPrivateAppendLoc
	actual *IRInstr
	instruction IRInstr
	destination,element,result IRValueID
}
type typedIRPrivateAppendPrefixIRSite struct {
	source *typedIRPrivateAppendPrefixSource
	location, store, sample, lengthSample, length, minimum typedIRPrivateAppendLoc
	actual,actualLength,actualMinimum *IRInstr
	instruction,lengthInstruction,minimumInstruction IRInstr
	destination,lengthBase,lengthResult,minimumResult,result IRValueID
}
type typedIRPrivateBoundedValueAppendPhasesRoot struct {
	source *typedIRPrivateBoundedValueAppendPhasesSource
	function *IRFunction
	destinationSymbol,counterSymbol IRSymbolID
	declare,zeroStore,counterInit,counterPost typedIRPrivateAppendLoc
	loopBranch,loopDone IRBlockID
	elementBytes int64
	appends []*typedIRPrivateAppendPhaseIRSite
	prefix *typedIRPrivateAppendPrefixIRSite
	postCalls []typedIRPrivateAppendBoundCall
}
type typedIRPrivateAppendPhasesRootKey struct{function,destination IRSymbolID}
type typedIRPrivateBoundedValueAppendPhasesProof struct {
	program *IRProgram
	bindings *typedIRInstanceBindings
	planner *typedIRInterfacePlanner
	roots map[typedIRPrivateAppendPhasesRootKey]*typedIRPrivateBoundedValueAppendPhasesRoot
	sites map[typedIRPrivateAppendKey]*typedIRPrivateAppendPhaseIRSite
	siteRoots map[typedIRPrivateAppendKey]*typedIRPrivateBoundedValueAppendPhasesRoot
}

func typedIRPrivateAppendSiteAfterDone(c *typedIRPrivateAppendIR,done,guard IRBlockID,loc typedIRPrivateAppendLoc)bool{
	return c!=nil&&done!=0&&guard!=0&&loc.block!=0&&
		c.reaches(done,loc.block,nil)&&
		!c.reaches(c.f.Entry,loc.block,map[IRBlockID]bool{done:true})&&
		!c.reaches(loc.block,guard,nil)
}
func typedIRPrivateAppendAcyclicAfterDone(c *typedIRPrivateAppendIR,done,guard IRBlockID,loc typedIRPrivateAppendLoc)bool{
	return typedIRPrivateAppendSiteAfterDone(c,done,guard,loc)&&
		!c.reachesAfter(loc.block,loc.block,nil)
}

func typedIRPrivateAppendBindPhase(c *typedIRPrivateAppendIR,r *typedIRPrivateBoundedValueAppendPhasesSource,
	dst IRSymbolID,ops typedIRPrivateAppendRootOps,src typedIRPrivateAppendPhaseSource)(*typedIRPrivateAppendPhaseIRSite,error){
	fail:=func(reason string)(*typedIRPrivateAppendPhaseIRSite,error){
		return nil,fmt.Errorf("different actual grouped private append phase (%s)",reason)
	}
	base:=r.base
	loc,i:=c.find(IRAppend,c.p.SpanNode(src.call))
	if i==nil||i.Spread||len(i.Inputs)!=2||len(i.Results)!=1||!c.builtin(i,"append")||
		!c.typed(i.Inputs[0],base.dst.Type())||!c.typed(i.Inputs[1],base.elem)||
		!c.typed(i.Results[0],base.dst.Type())||!c.originalValue(i.Inputs[1],src.call.Args[1])||
		c.typeID(i.Type)==nil||!types.Identical(c.typeID(i.Type),base.dst.Type()){
		return fail("actual-typed-nonspread-append")
	}
	sample,ok:=c.load(i.Inputs[0],dst,src.call.Args[0])
	store:=c.one(ops.stores,c.p.SpanNode(src.assignment))
	write:=c.instr(store)
	if !ok||write==nil||len(write.Inputs)!=1||len(write.Places)!=1||
		!c.rootPlace(write.Places[0],dst)||write.Inputs[0]!=i.Results[0]||
		!typedIRPrivateAppendBefore(sample,loc)||!typedIRPrivateAppendBefore(loc,store)||
		c.useCount(i.Inputs[0])!=1||c.useCount(i.Results[0])!=1{
		return fail("actual-one-sampled-header-one-root-store")
	}
	return &typedIRPrivateAppendPhaseIRSite{src,loc,store,sample,i,typedIRPrivateAppendCopyInstruction(*i),
		i.Inputs[0],i.Inputs[1],i.Results[0]},nil
}

// The actual checked min/max lowerer emits IRCall with the canonical
// builtin Symbol, evaluator-order common typed operands and one int
// result; sliceView emits a sampled base followed by only the selected
// high bound (mask 2). Rejoin the exact actual SSA chain, not textual
// min/len names or a guessed capacities table.
func typedIRPrivateAppendPrefixConstant(c *typedIRPrivateAppendIR,v IRValueID,src *typedIRPrivateAppendPrefixSource)bool{
	expr:=src.minimum.Args[0]
	if c.constant(v,src.ceiling,types.Typ[types.Int])&&c.originalValue(v,expr){return true}
	loc:=c.defs[v];i:=c.instr(loc)
	if i==nil||i.Op!=IRConvert||len(i.Inputs)!=1||len(i.Results)!=1||i.Results[0]!=v||
		len(i.Places)!=0||!c.typed(v,types.Typ[types.Int])||
		(i.Span!=c.p.SpanNode(expr)&&i.Span!=c.p.SpanNode(src.minimum)){return false}
	from:=i.Inputs[0]
	initial:=c.defs[from]
	return c.constant(from,src.ceiling,types.Typ[types.UntypedInt])&&c.originalValue(from,expr)&&
		c.useCount(from)==1&&typedIRPrivateAppendBefore(initial,loc)
}

func typedIRPrivateAppendBindPrefix(c *typedIRPrivateAppendIR,r *typedIRPrivateBoundedValueAppendPhasesSource,
	dst IRSymbolID,ops typedIRPrivateAppendRootOps)(*typedIRPrivateAppendPrefixIRSite,error){
	fail:=func(reason string)(*typedIRPrivateAppendPrefixIRSite,error){
		return nil,fmt.Errorf("different actual grouped private append prefix (%s)",reason)
	}
	src:=r.prefix
	if src==nil{return fail("source")}
	base:=r.base
	loc,view:=c.find(IRSliceView,c.p.SpanNode(src.view))
	if view==nil||view.BoundMask!=2||len(view.Places)!=0||len(view.Inputs)!=2||len(view.Results)!=1||
		!c.typed(view.Inputs[0],base.dst.Type())||!c.typed(view.Inputs[1],types.Typ[types.Int])||
		!c.typed(view.Results[0],base.dst.Type())||c.typeID(view.Type)==nil||
		!types.Identical(c.typeID(view.Type),base.dst.Type()){
		return fail("actual-two-index-prefix-only")
	}
	sample,ok:=c.load(view.Inputs[0],dst,src.view.X)
	minLoc:=c.defs[view.Inputs[1]]
	minimum:=c.instr(minLoc)
	if !ok||minimum==nil||minimum.Op!=IRCall||!c.builtin(minimum,"min")||
		minimum.Span!=c.p.SpanNode(src.minimum)||minimum.Callee!=0||minimum.Instance!=0||minimum.Closure!=0||
		minimum.Receiver!=IRReceiverNone||len(minimum.FieldPath)!=0||len(minimum.Places)!=0||
		minimum.Spread||minimum.Ellipsis||len(minimum.Inputs)!=2||len(minimum.Results)!=1||
		minimum.Results[0]!=view.Inputs[1]||!c.typed(minimum.Inputs[0],types.Typ[types.Int])||
		!c.typed(minimum.Inputs[1],types.Typ[types.Int])||
		c.typeID(minimum.Type)==nil||!types.Identical(c.typeID(minimum.Type),types.Typ[types.Int])||
		!typedIRPrivateAppendPrefixConstant(c,minimum.Inputs[0],src){
		return fail("actual-canonical-int-minimum")
	}
	constantLoc:=c.defs[minimum.Inputs[0]]
	lengthLoc:=c.defs[minimum.Inputs[1]]
	length:=c.instr(lengthLoc)
	if length==nil||length.Op!=IRLen||!c.builtin(length,"len")||length.Span!=c.p.SpanNode(src.length)||
		len(length.Places)!=0||len(length.Inputs)!=1||len(length.Results)!=1||
		length.Results[0]!=minimum.Inputs[1]||!c.typed(length.Inputs[0],base.dst.Type())||
		!c.typed(length.Results[0],types.Typ[types.Int]){
		return fail("actual-same-root-length")
	}
	lengthSample,ok:=c.load(length.Inputs[0],dst,src.length.Args[0])
	store:=c.one(ops.stores,c.p.SpanNode(src.assignment))
	write:=c.instr(store)
	if !ok||sample==lengthSample||view.Inputs[0]==length.Inputs[0]||
		write==nil||len(write.Inputs)!=1||len(write.Places)!=1||
		!c.rootPlace(write.Places[0],dst)||write.Inputs[0]!=view.Results[0]||
		!typedIRPrivateAppendBefore(sample,constantLoc)||!typedIRPrivateAppendBefore(sample,lengthSample)||
		!typedIRPrivateAppendBefore(lengthSample,lengthLoc)||!typedIRPrivateAppendBefore(lengthLoc,minLoc)||
		!typedIRPrivateAppendBefore(constantLoc,minLoc)||!typedIRPrivateAppendBefore(minLoc,loc)||
		!typedIRPrivateAppendBefore(loc,store){
		return fail("actual-sampled-prefix-operand-and-root-store-order")
	}
	// The two evaluated headers must be the same current root value;
	// neither callback nor assignment is allowed to change its private
	// slot between these samples, and each observed SSA use is exact.
	for _,other:=range ops.stores{
		if typedIRPrivateAppendBefore(sample,other)&&typedIRPrivateAppendBefore(other,store){
			return fail("private-header-rebind-between-prefix-samples")
		}
	}
	for _,v:=range []IRValueID{view.Inputs[0],length.Inputs[0],length.Results[0],minimum.Inputs[0],
		minimum.Results[0],view.Results[0]}{
		if c.useCount(v)!=1{return fail("sole-sampled-prefix-value-use")}
	}
	return &typedIRPrivateAppendPrefixIRSite{
		src,loc,store,sample,lengthSample,lengthLoc,minLoc,view,length,minimum,
		typedIRPrivateAppendCopyInstruction(*view),typedIRPrivateAppendCopyInstruction(*length),
		typedIRPrivateAppendCopyInstruction(*minimum),view.Inputs[0],length.Inputs[0],length.Results[0],minimum.Results[0],view.Results[0],
	},nil
}

// The old v1 ordinary observer proof already validates every semantic
// use of these sampled headers and derived element/range Places. In a
// multi-phase root additionally refuse any actual possible live
// header-derived backing observer across a later changing phase.
// This is a physical CFG use test, not an assumption based on source
// text order. A known synchronous checked IRCall is an ordinary use:
// its lexical body was separately proved nonescaping before return.
func typedIRPrivateAppendCanFollow(c *typedIRPrivateAppendIR,a,b typedIRPrivateAppendLoc)bool{
	return a.block!=0&&b.block!=0&&(typedIRPrivateAppendBefore(a,b)||c.reachesAfter(a.block,b.block,nil))
}
func typedIRPrivateAppendPhaseObserverLocations(c *typedIRPrivateAppendIR,v IRValueID)[]typedIRPrivateAppendLoc{
	places:=map[IRPlaceID]bool{}
	rangeStates:=map[IRValueID]bool{}
	for _,p:=range c.f.Places[1:]{if p.Base==v||p.Index==v{places[p.ID]=true}}
	for changed:=true;changed;{
		changed=false
		for _,p:=range c.f.Places[1:]{
			if !places[p.ID]&&places[p.Parent]{places[p.ID]=true;changed=true}
		}
	}
	out:=[]typedIRPrivateAppendLoc{}
	for _,block:=range c.f.Blocks[1:]{for j,i:=range block.Instrs{
		used:=i.Callee==v
		for _,input:=range i.Inputs{if input==v{used=true}}
		for _,place:=range i.Places{if places[place]{used=true}}
		if !used{continue}
		out=append(out,typedIRPrivateAppendLoc{block.ID,j})
		if i.Op==IRRangeInit&&len(i.Results)==1{rangeStates[i.Results[0]]=true}
	}}
	for _,block:=range c.f.Blocks[1:]{for j,i:=range block.Instrs{
		if i.Op==IRRangeNext&&len(i.Inputs)==1&&rangeStates[i.Inputs[0]]{
			out=append(out,typedIRPrivateAppendLoc{block.ID,j})
		}
	}}
	return out
}
func typedIRPrivateAppendNoObserverAcrossPhases(c *typedIRPrivateAppendIR,r *typedIRPrivateBoundedValueAppendPhasesRoot,
	loads []typedIRPrivateAppendLoc)bool{
	changes:=[]typedIRPrivateAppendLoc{}
	if len(r.appends)==2{changes=append(changes,r.appends[1].location)}
	if r.prefix!=nil{changes=append(changes,r.prefix.location)}
	for _,load:=range loads{
		i:=c.instr(load)
		if i==nil||len(i.Results)!=1{return false}
		uses:=typedIRPrivateAppendPhaseObserverLocations(c,i.Results[0])
		for _,change:=range changes{
			if !typedIRPrivateAppendCanFollow(c,load,change){continue}
			for _,use:=range uses{
				if typedIRPrivateAppendCanFollow(c,change,use){return false}
			}
		}
	}
	return true
}

func typedIRPrivateAppendBindRootPhases(c *typedIRPrivateAppendIR,r *typedIRPrivateBoundedValueAppendPhasesSource)(*typedIRPrivateBoundedValueAppendPhasesRoot,error){
	fail:=func(reason string)(*typedIRPrivateBoundedValueAppendPhasesRoot,error){
		return nil,fmt.Errorf("different actual grouped private append root (%s)",reason)
	}
	if c==nil||r==nil||r.base==nil||len(r.appends)==0||len(r.appends)>2||
		r.maximum<=0||r.maximum>typedIRPrivateValueAppendMaxTrips{return fail("source")}
	base:=r.base
	size:=c.p.GoSizes.Sizeof(base.elem)
	if size<=0||size>typedIRPrivateValueAppendMaxBytes||
		r.maximum>typedIRPrivateValueAppendMaxBytes/size{return fail("bounded-normal-value-storage")}
	dst,counter:=c.symbol(base.dst,false),c.symbol(base.counter,false)
	if dst==0||counter==0||dst==counter{return fail("actual-private-slot")}
	ops,err:=c.rootOps(dst)
	wantStores:=1+len(r.appends)
	if r.prefix!=nil{wantStores++}
	if err!=nil||len(ops.decls)!=1||len(ops.stores)!=wantStores{return fail("complete-private-header-slot-census")}
	declare:=ops.decls[0]
	specSpan:=c.p.SpanNode(base.spec)
	zeroStore:=c.one(ops.stores,specSpan)
	d,z:=c.instr(declare),c.instr(zeroStore)
	if d==nil||z==nil||d.Span!=specSpan||len(z.Inputs)!=1||
		!typedIRPrivateAppendBefore(declare,zeroStore){return fail("private-header-initial-store")}
	zeroLoc:=c.defs[z.Inputs[0]];zero:=c.instr(zeroLoc)
	if zero==nil||zero.Op!=IRZero||len(zero.Results)!=1||zero.Results[0]!=z.Inputs[0]||
		zero.Span!=specSpan||!c.typed(z.Inputs[0],base.dst.Type())||
		!typedIRPrivateAppendBefore(declare,zeroLoc)||!typedIRPrivateAppendBefore(zeroLoc,zeroStore)||
		c.useCount(z.Inputs[0])!=1{return fail("actual-nil-slice-initialization")}
	out:=&typedIRPrivateBoundedValueAppendPhasesRoot{source:r,function:c.f,
		destinationSymbol:dst,counterSymbol:counter,declare:declare,zeroStore:zeroStore,elementBytes:size}
	usedStores:=map[typedIRPrivateAppendLoc]bool{zeroStore:true}
	specialSamples:=map[typedIRPrivateAppendLoc]bool{}
	for _,src:=range r.appends{
		s,err:=typedIRPrivateAppendBindPhase(c,r,dst,ops,src)
		if err!=nil{return nil,err}
		if usedStores[s.store]||specialSamples[s.sample]{return fail("duplicate-growth-sample-store")}
		usedStores[s.store],specialSamples[s.sample]=true,true
		out.appends=append(out.appends,s)
	}
	init,post,guard,done,err:=c.bindLoop(base,counter,out.appends[0].location.block,zeroStore.block)
	if err!=nil{return nil,err}
	out.counterInit,out.counterPost,out.loopBranch,out.loopDone=init,post,guard,done
	if len(out.appends)==2{
		late:=out.appends[1]
		if !late.source.afterLoop||!typedIRPrivateAppendAcyclicAfterDone(c,done,guard,late.location)||
			c.reaches(late.location.block,out.appends[0].location.block,nil){
			return fail("actual-acyclic-late-growth-after-complete-loop")
		}
	}
	if r.prefix!=nil{
		prefix,err:=typedIRPrivateAppendBindPrefix(c,r,dst,ops)
		if err!=nil{return nil,err}
		if usedStores[prefix.store]||specialSamples[prefix.sample]||specialSamples[prefix.lengthSample]||
			!typedIRPrivateAppendAcyclicAfterDone(c,done,guard,prefix.location){
			return fail("actual-acyclic-prefix-after-growth-loop")
		}
		for _,s:=range out.appends{
			if prefix.location.block==s.location.block{
				if !typedIRPrivateAppendBefore(s.store,prefix.sample){return fail("append-after-private-prefix")}
			}else if c.reaches(prefix.location.block,s.location.block,nil){return fail("append-after-private-prefix")}
		}
		usedStores[prefix.store]=true
		specialSamples[prefix.sample]=true
		specialSamples[prefix.lengthSample]=true
		out.prefix=prefix
	}
	if len(usedStores)!=len(ops.stores){return fail("unowned-private-header-store")}
	for _,loc:=range ops.stores{if !usedStores[loc]{return fail("unowned-private-header-store")}}

	// Reuse the exact existing synchronous callable source/IR binding.
	// It validates ALL its direct old-header samples and the single
	// capture-free local formal body. Only this root's call arguments
	// become this root's header-use rows; another checked private root
	// independently classifies its own actual samples.
	boundCalls:=map[*ast.CallExpr]typedIRPrivateAppendBoundCall{}
	cache:=map[*typedIRPrivateAppendCallableSource]map[*ast.CallExpr]typedIRPrivateAppendBoundCall{}
	for _,src:=range base.postCalls{
		bound:=cache[src.callee]
		if bound==nil{
			bound,err=c.bindCallable(base,src.callee)
			if err!=nil{return nil,err}
			cache[src.callee]=bound
		}
		x,ok:=bound[src.call]
		if !ok||boundCalls[src.call].callee!=0{return fail("actual-selected-synchronous-caller")}
		boundCalls[src.call]=x
		out.postCalls=append(out.postCalls,x)
	}
	// Complete original header load census. All special samples were
	// independently checked above for exact SSA producer, sole use
	// and paired root Store. The remaining genuine local observers
	// retain the old complete ordinary header/element/range proof.
	original:=map[IRSpan]typedIRPrivateAppendSourceUse{}
	observerSource:=map[*ast.Ident]typedIRPrivateAppendSourceUse{}
	for id,u:=range base.uses{
		if u.kind=="append-store"||u.kind=="prefix-store"{continue}
		span:=c.p.SpanNode(id)
		if span.File==0||original[span].ident!=nil{return fail("original-use-roster")}
		original[span]=u
		if u.kind!="append-base"&&u.kind!="prefix-base"&&u.kind!="prefix-len"{
			observerSource[id]=u
		}
	}
	observed:=map[IRSpan]bool{}
	specialObserved:=map[typedIRPrivateAppendLoc]bool{}
	observerLoads:=[]typedIRPrivateAppendLoc{}
	for _,loc:=range ops.loads{
		i:=c.instr(loc)
		if i==nil||i.Op!=IRLoad||len(i.Results)!=1||!c.typed(i.Results[0],base.dst.Type()){
			return fail("actual-root-source-load")
		}
		u,ok:=original[i.Span]
		if !ok||observed[i.Span]{return fail("actual-root-source-load")}
		observed[i.Span]=true
		if u.kind=="append-base"||u.kind=="prefix-base"||u.kind=="prefix-len"{
			if !specialSamples[loc]||specialObserved[loc]{return fail("unproved-special-header-sample")}
			specialObserved[loc]=true
			continue
		}
		if specialSamples[loc]||!typedIRPrivateAppendSiteAfterDone(c,done,guard,loc){
			return fail("ordinary-observer-before-growth-loop-complete")
		}
		observerLoads=append(observerLoads,loc)
	}
	if len(observed)!=len(original)||len(specialObserved)!=len(specialSamples){
		return fail("complete-original-header-load-census")
	}
	if err:=c.headerUses(observerSource,observerLoads,base.dst.Type(),nil,0,boundCalls);err!=nil{return nil,err}
	if !typedIRPrivateAppendNoObserverAcrossPhases(c,out,observerLoads){return fail("ordinary-header-backing-observer-across-changing-phase")}
	return out,nil
}

// Complete final actual graph. No old v1 profile or ordinary emission
// calls this proof; a separate explicit future integration may opt in.
func prepareTypedIRPrivateBoundedValueAppendPhases(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner)(*typedIRPrivateBoundedValueAppendPhasesProof,error){
	if p==nil||p.Compiler==nil||p.IntBits!=64||p.GoSizes==nil||p.GoSizes.Sizeof(types.Typ[types.Int])!=8||
		b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
		q==nil||q.program!=p||q.familyBindings!=b||q.inventoryPending{
		return nil,fmt.Errorf("missing actual final bounded private append phases proof owner")
	}
	out:=&typedIRPrivateBoundedValueAppendPhasesProof{program:p,bindings:b,planner:q,
		roots:map[typedIRPrivateAppendPhasesRootKey]*typedIRPrivateBoundedValueAppendPhasesRoot{},
		sites:map[typedIRPrivateAppendKey]*typedIRPrivateAppendPhaseIRSite{},
		siteRoots:map[typedIRPrivateAppendKey]*typedIRPrivateBoundedValueAppendPhasesRoot{}}
	actual:=map[typedIRPrivateAppendKey]*IRInstr{}
	for _,f:=range p.Functions{
		if f==nil{return nil,fmt.Errorf("missing actual private append phases function")}
		for j:=1;j<len(f.Blocks);j++{for k:=range f.Blocks[j].Instrs{
			i:=&f.Blocks[j].Instrs[k]
			if i.Op!=IRAppend||i.Spread||len(i.Inputs)==1{continue}
			fail:=func(err error)(*typedIRPrivateBoundedValueAppendPhasesProof,error){return nil,irUnsupported(i.Span,err.Error())}
			key:=typedIRPrivateAppendKey{f.Symbol,f.Blocks[j].ID,k}
			if actual[key]!=nil{return fail(fmt.Errorf("duplicate actual grouped private append instruction"))}
			actual[key]=i
			if admitted:=out.sites[key];admitted!=nil{
				if admitted.actual!=i{return fail(fmt.Errorf("different actual grouped private append instruction"))}
				continue
			}
			if len(i.Inputs)!=2||len(i.Results)!=1||f.Decl==nil||f.Body!=f.Decl.Body||
				f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||f.Receiver!=0||f.Instance==0||
				b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f||f.Entry==0||int(f.Entry)>=len(f.Blocks){
				return fail(fmt.Errorf("private append phases require original ordinary nonspread value elements"))
			}
			pkg:=p.SourcePackage(f.Package)
			inst:=b.Graph.Instance(f.Instance)
			if pkg==nil||pkg.Info==nil||pkg.Type==nil||inst==nil||inst.Package!=pkg||inst.Decl!=f.Decl||
				inst.Origin==nil||pkg.Info.Defs[f.Decl.Name]!=inst.Origin||b.Graph.packages[pkg.Type]!=pkg{
				return fail(fmt.Errorf("different actual private append phases declaration binding"))
			}
			var call *ast.CallExpr
			count:=0
			ast.Inspect(f.Decl.Body,func(node ast.Node)bool{
				x,ok:=node.(*ast.CallExpr)
				if ok&&p.SpanNode(x)==i.Span{call=x;count++}
				return true
			})
			if count!=1||call==nil{return fail(fmt.Errorf("missing exact original grouped private append call"))}
			source,err:=typedIRPrivateBoundedValueAppendPhasesSourceFor(pkg,f.Decl,call)
			if err!=nil{return fail(err)}
			check,err:=newTypedIRPrivateAppendIR(p,b,f)
			if err!=nil{return fail(err)}
			root,err:=typedIRPrivateAppendBindRootPhases(check,source)
			if err!=nil{return fail(err)}
			rootKey:=typedIRPrivateAppendPhasesRootKey{f.Symbol,root.destinationSymbol}
			if out.roots[rootKey]!=nil{return fail(fmt.Errorf("duplicate actual grouped private append root"))}
			out.roots[rootKey]=root
			for _,site:=range root.appends{
				k:=typedIRPrivateAppendKey{f.Symbol,site.location.block,site.location.index}
				if out.sites[k]!=nil||site.actual==nil{return fail(fmt.Errorf("duplicate actual grouped private append site"))}
				out.sites[k],out.siteRoots[k]=site,root
			}
			if out.sites[key]==nil||out.sites[key].actual!=i{return fail(fmt.Errorf("missing actual checked selected grouped append"))}
		}}
	}
	if len(actual)!=len(out.sites)||len(out.sites)!=len(out.siteRoots){
		return nil,fmt.Errorf("incomplete actual grouped private append site census")
	}
	for key,i:=range actual{
		if out.sites[key]==nil||out.sites[key].actual!=i||out.siteRoots[key]==nil{
			return nil,fmt.Errorf("different actual grouped private append site census")
		}
	}
	return out,nil
}

func(r *typedIRPrivateBoundedValueAppendPhasesProof) site(f *IRFunction,block IRBlockID,index int)(*typedIRPrivateAppendPhaseIRSite,*typedIRPrivateBoundedValueAppendPhasesRoot,bool){
	if r==nil||r.program==nil||f==nil||r.program.Function(f.Symbol)!=f||block==0||
		int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return nil,nil,false}
	key:=typedIRPrivateAppendKey{f.Symbol,block,index}
	site,root:=r.sites[key],r.siteRoots[key]
	actual:=&f.Blocks[block].Instrs[index]
	if site==nil||root==nil||root.function!=f||root.source==nil||r.roots[typedIRPrivateAppendPhasesRootKey{f.Symbol,root.destinationSymbol}]!=root||
		site.location!=(typedIRPrivateAppendLoc{block,index})||site.actual!=actual||
		!reflect.DeepEqual(typedIRPrivateAppendCopyInstruction(*actual),site.instruction){
		return nil,nil,false
	}
	count:=0
	for _,bound:=range root.appends{if bound==site{count++}}
	if count!=1{return nil,nil,false}
	return site,root,true
}

func(r *typedIRPrivateBoundedValueAppendPhasesProof) prefixSite(f *IRFunction,block IRBlockID,index int)(*typedIRPrivateAppendPrefixIRSite,*typedIRPrivateBoundedValueAppendPhasesRoot,bool){
	if r==nil||r.program==nil||f==nil||r.program.Function(f.Symbol)!=f||block==0||
		int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){return nil,nil,false}
	var match *typedIRPrivateBoundedValueAppendPhasesRoot
	for key,root:=range r.roots{
		if root==nil||root.function!=f||root.prefix==nil||root.prefix.location!=(typedIRPrivateAppendLoc{block,index}){continue}
		if match!=nil||root.source==nil||key.function!=f.Symbol||key.destination!=root.destinationSymbol{return nil,nil,false}
		match=root
	}
	if match==nil{return nil,nil,false}
	prefix:=match.prefix
	exact:=func(loc typedIRPrivateAppendLoc,actual *IRInstr,snapshot IRInstr)bool{
		return loc.block!=0&&int(loc.block)<len(f.Blocks)&&loc.index>=0&&loc.index<len(f.Blocks[loc.block].Instrs)&&
			actual==&f.Blocks[loc.block].Instrs[loc.index]&&reflect.DeepEqual(typedIRPrivateAppendCopyInstruction(*actual),snapshot)
	}
	if !exact(prefix.location,prefix.actual,prefix.instruction)||!exact(prefix.length,prefix.actualLength,prefix.lengthInstruction)||
		!exact(prefix.minimum,prefix.actualMinimum,prefix.minimumInstruction){return nil,nil,false}
	return prefix,match,true
}

func(r *typedIRPrivateBoundedValueAppendPhasesProof) revalidate()error{
	if r==nil{return fmt.Errorf("missing actual grouped private append proof")}
	next,err:=prepareTypedIRPrivateBoundedValueAppendPhases(r.program,r.bindings,r.planner)
	if err!=nil{return err}
	if len(next.roots)!=len(r.roots)||len(next.sites)!=len(r.sites)||len(r.siteRoots)!=len(r.sites){
		return fmt.Errorf("different actual grouped private append proof roster")
	}
	for key,old:=range r.roots{
		now:=next.roots[key]
		if old==nil||now==nil||old.function!=now.function||!reflect.DeepEqual(*old,*now){
			return fmt.Errorf("different actual grouped private append root proof receipt")
		}
		if old.prefix!=nil{
			prefix,root,ok:=r.prefixSite(old.function,old.prefix.location.block,old.prefix.location.index)
			if !ok||prefix!=old.prefix||root!=old{return fmt.Errorf("different actual grouped private prefix proof receipt")}
		}
	}
	for key,old:=range r.sites{
		now:=next.sites[key]
		oldRoot,nowRoot:=r.siteRoots[key],next.siteRoots[key]
		if old==nil||now==nil||oldRoot==nil||nowRoot==nil||old.actual!=now.actual||
			oldRoot.function!=nowRoot.function||oldRoot.destinationSymbol!=nowRoot.destinationSymbol||
			!reflect.DeepEqual(*old,*now){
			return fmt.Errorf("different actual grouped private append site receipt")
		}
		if _,_,ok:=r.site(oldRoot.function,key.block,key.index);!ok{return fmt.Errorf("different actual grouped append instruction")}
	}
	return nil
}

type typedIRPrivateAppendPhaseReceiptRow struct {
	Call typedIRPrivateAppendPhysicalSource `json:"call"`
	Assignment typedIRPrivateAppendPhysicalSource `json:"assignment"`
	AfterLoop bool `json:"after_loop"`
	Block IRBlockID `json:"block"`
	Index int `json:"index"`
	Destination IRValueID `json:"destination"`
	Element IRValueID `json:"element"`
	Result IRValueID `json:"result"`
}
type typedIRPrivateAppendPrefixReceiptRow struct {
	Assignment typedIRPrivateAppendPhysicalSource `json:"assignment"`
	View typedIRPrivateAppendPhysicalSource `json:"view"`
	Minimum typedIRPrivateAppendPhysicalSource `json:"minimum"`
	Length typedIRPrivateAppendPhysicalSource `json:"length"`
	Ceiling int64 `json:"ceiling"`
	CeilingValue IRValueID `json:"ceiling_value"`
	Block IRBlockID `json:"block"`
	Index int `json:"index"`
	LengthBlock IRBlockID `json:"length_block"`
	LengthIndex int `json:"length_index"`
	MinimumBlock IRBlockID `json:"minimum_block"`
	MinimumIndex int `json:"minimum_index"`
	Destination IRValueID `json:"destination"`
	LengthBase IRValueID `json:"length_base"`
	LengthResult IRValueID `json:"length_result"`
	MinimumResult IRValueID `json:"minimum_result"`
	Result IRValueID `json:"result"`
}
type typedIRPrivateAppendPhasesRootReceiptRow struct {
	GoPackage string `json:"go_package"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	Declaration typedIRPrivateAppendPhysicalSource `json:"declaration"`
	PrivateZeroSlice typedIRPrivateAppendPhysicalSource `json:"private_zero_slice"`
	Loop typedIRPrivateAppendPhysicalSource `json:"loop"`
	Function IRSymbolID `json:"function"`
	Instance IRInstanceID `json:"instance"`
	DestinationSymbol IRSymbolID `json:"destination_symbol"`
	CounterSymbol IRSymbolID `json:"counter_symbol"`
	LoopBranch IRBlockID `json:"loop_branch"`
	LoopDone IRBlockID `json:"loop_done"`
	Start int64 `json:"start"`
	Bound int64 `json:"bound"`
	MaximumLength int64 `json:"maximum_length"`
	ElementBytes int64 `json:"element_bytes"`
	Appends []typedIRPrivateAppendPhaseReceiptRow `json:"appends"`
	Prefix *typedIRPrivateAppendPrefixReceiptRow `json:"prefix,omitempty"`
	PostGrowthCallables []typedIRPrivateAppendCallableReceiptRow `json:"post_growth_callables"`
}
type typedIRPrivateAppendPhasesReceipt struct {
	Schema string `json:"schema"`
	CapacityAndGrowthBackingUnobservedOnly bool `json:"capacity_and_growth_backing_unobserved_only"`
	Roots []typedIRPrivateAppendPhasesRootReceiptRow `json:"roots"`
}

// This is only a checked source/IR observation. A future explicitly
// selected renderer must separately bind every actual emitted growth
// and prefix site and its immutable bytes before publication.
func(r *typedIRPrivateBoundedValueAppendPhasesProof) receipt()(*typedIRPrivateAppendPhasesReceipt,error){
	if err:=r.revalidate();err!=nil{return nil,err}
	out:=&typedIRPrivateAppendPhasesReceipt{
		Schema:"go2rust-private-bounded-value-append-phases/receipt-v1",
		CapacityAndGrowthBackingUnobservedOnly:true,
		Roots:[]typedIRPrivateAppendPhasesRootReceiptRow{},
	}
	keys:=make([]typedIRPrivateAppendPhasesRootKey,0,len(r.roots))
	for key:=range r.roots{keys=append(keys,key)}
	sort.Slice(keys,func(i,j int)bool{
		if keys[i].function!=keys[j].function{return keys[i].function<keys[j].function}
		return keys[i].destination<keys[j].destination
	})
	for _,key:=range keys{
		root,p:=r.roots[key],r.program
		src:=root.source.base
		if root.function.File==0||int(root.function.File)>=len(p.Files){return nil,fmt.Errorf("missing grouped append source file")}
		file:=p.Files[root.function.File]
		if file.Source==nil||file.AST==nil||p.SourcePackage(file.Package)!=src.pkg||p.fileIDs[file.AST]!=file.ID{
			return nil,fmt.Errorf("different actual grouped append physical source owner")
		}
		physical:=func(node ast.Node)(typedIRPrivateAppendPhysicalSource,error){
			var out typedIRPrivateAppendPhysicalSource
			if node==nil||p.Compiler==nil||p.Compiler.fs==nil{return out,fmt.Errorf("missing grouped append original source region")}
			tf:=p.Compiler.fs.File(node.Pos())
			span:=p.SpanNode(node)
			if tf==nil||tf!=p.Compiler.fs.File(node.End())||tf!=p.Compiler.fs.File(file.AST.Pos())||
				tf.Size()!=len(file.Source)||span.File!=file.ID||span.Start!=int(node.Pos())-tf.Base()||
				span.End!=int(node.End())-tf.Base()||span.Start<0||span.End<=span.Start||span.End>len(file.Source){
				return out,fmt.Errorf("different actual grouped append physical source region")
			}
			return typedIRPrivateAppendPhysicalSource{span,typedIRManualDigest(file.Source[span.Start:span.End])},nil
		}
		row:=typedIRPrivateAppendPhasesRootReceiptRow{GoPackage:src.pkg.Type.Path(),GoFile:file.Path,
			GoSHA256:typedIRManualDigest(file.Source),Function:key.function,Instance:root.function.Instance,
			DestinationSymbol:root.destinationSymbol,CounterSymbol:root.counterSymbol,
			LoopBranch:root.loopBranch,LoopDone:root.loopDone,Start:src.start,Bound:src.bound,
			MaximumLength:root.source.maximum,ElementBytes:root.elementBytes,
			Appends:[]typedIRPrivateAppendPhaseReceiptRow{},PostGrowthCallables:[]typedIRPrivateAppendCallableReceiptRow{}}
		for _,part:=range []struct{node ast.Node;dest *typedIRPrivateAppendPhysicalSource}{
			{src.decl,&row.Declaration},{src.spec,&row.PrivateZeroSlice},{src.loop,&row.Loop},
		}{
			var err error
			*part.dest,err=physical(part.node)
			if err!=nil{return nil,err}
		}
		for _,appendSite:=range root.appends{
			call,err:=physical(appendSite.source.call);if err!=nil{return nil,err}
			assign,err:=physical(appendSite.source.assignment);if err!=nil{return nil,err}
			row.Appends=append(row.Appends,typedIRPrivateAppendPhaseReceiptRow{
				Call:call,Assignment:assign,AfterLoop:appendSite.source.afterLoop,
				Block:appendSite.location.block,Index:appendSite.location.index,
				Destination:appendSite.destination,Element:appendSite.element,Result:appendSite.result})
		}
		if root.prefix!=nil{
			s:=root.prefix
			prefix:=&typedIRPrivateAppendPrefixReceiptRow{Ceiling:s.source.ceiling,CeilingValue:s.actualMinimum.Inputs[0],
				Block:s.location.block,Index:s.location.index,LengthBlock:s.length.block,LengthIndex:s.length.index,
				MinimumBlock:s.minimum.block,MinimumIndex:s.minimum.index,Destination:s.destination,
				LengthBase:s.lengthBase,LengthResult:s.lengthResult,MinimumResult:s.minimumResult,Result:s.result}
			for _,part:=range []struct{node ast.Node;dest *typedIRPrivateAppendPhysicalSource}{
				{s.source.assignment,&prefix.Assignment},{s.source.view,&prefix.View},
				{s.source.minimum,&prefix.Minimum},{s.source.length,&prefix.Length},
			}{
				var err error
				*part.dest,err=physical(part.node)
				if err!=nil{return nil,err}
			}
			row.Prefix=prefix
		}
		if len(src.postCalls)!=len(root.postCalls){return nil,fmt.Errorf("different actual grouped synchronous callable receipt")}
		for j,call:=range src.postCalls{
			bound:=root.postCalls[j]
			a,err:=physical(call.call);if err!=nil{return nil,err}
			b,err:=physical(call.callee.literal);if err!=nil{return nil,err}
			row.PostGrowthCallables=append(row.PostGrowthCallables,typedIRPrivateAppendCallableReceiptRow{
				a,b,bound.call.block,bound.call.index,bound.callee,bound.target.Symbol,bound.closure})
		}
		out.Roots=append(out.Roots,row)
	}
	return out,nil
}
