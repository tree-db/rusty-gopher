package compiler

// Complete actual retained use of the independently selected local
// opaque resource. The old source-only resource proof continues to run
// separately. Only exact local hand shells, one sampled owner header,
// rooted direct positional borrows, and explicitly checked generated
// callback closures cross this first boundary.

import (
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"reflect"
	"sort"
)

type typedIRManualLocalResourceCallbackBoundary func(f *IRFunction,call *ast.CallExpr,target *typedIRInstance)(bool,error)

type typedIRManualLocalResourceCallbackSite struct {
	function *IRFunction
	target *typedIRInstance
	expression *ast.CallExpr
	source *Package
	external bool
}

type typedIRManualLocalResourceUseProof struct {
	program *IRProgram
	bindings *typedIRInstanceBindings
	planner *typedIRInterfacePlanner
	source *typedIRManualLocalResourceSource
	namedType,pointerType IRTypeID
	shells map[*IRFunction]*typedIRManualLocalResourceMember
	sites []*typedIRManualLocalResourceSite
	root *typedIRManualLocalResourceRoot
	ordinaryGuarded *typedIRManualOrdinaryGuardedRoot
	ordinaryPeerShells map[*IRFunction]*typedIRManualLocalResourceMember
	ordinaryPeerOperations map[IRInstanceID]*typedIRManualLocalResourceMember
	ordinaryBlocked map[*IRFunction]bool
	ordinaryTypes map[IRTypeID]bool
	forwards []typedIRManualResourceForward
	slots map[IRSymbolID]typedIRManualResourceSlot
	forwardTargets map[*IRFunction]bool
	lifetime *typedIRManualLocalResourceNormalRegion
	callbackBoundary typedIRManualLocalResourceCallbackBoundary
	callbackRoots map[*typedIRManualLocalResourceMember]*IRFunction
	callbackDemands []typedIRManualLocalResourceCallbackRoot
	callbackSites []typedIRManualLocalResourceCallbackSite
}

func(s *typedIRManualLocalResourceSource) resourceMethod(origin *types.Func)bool{
	if s==nil||origin==nil{return false}
	if s.members[origin]!=nil||s.ownedBodies[origin]!=nil{return true}
	sig,_:=origin.Type().(*types.Signature)
	return sig!=nil&&sig.Recv()!=nil&&
		(types.Identical(sig.Recv().Type(),s.named)||types.Identical(sig.Recv().Type(),types.NewPointer(s.named)))
}

func (r *typedIRManualLocalResourceUseProof) checkHeaderUses()error{
	p:=r.program
	contains:=typedIRManualResourceTypeClosure(p,r.namedType)
	var rootSlot typedIRManualResourceSlot
	var construct *typedIRManualLocalResourceSite
	var declare,store int
	var rootPlace IRPlaceID
	if r.ordinaryGuarded!=nil{
		if r.source==nil||r.source.ordinaryInput==nil||r.source.readonly==nil||r.root!=nil{
			return fmt.Errorf("different ordinary guarded source owner")
		}
		g:=r.ordinaryGuarded
		rootSlot,construct,declare,store,rootPlace=g.slot,g.construct,g.declare,g.store,g.place
	}else{
		if r.root==nil{return fmt.Errorf("missing actual local resource owner")}
		rootSlot,construct,declare,store,rootPlace=r.root.slot,r.root.construct,r.root.declare,r.root.store,r.root.place
	}
	allowed,targets,err:=typedIRManualResourceRootedForwardingSlots(p,r.bindings,rootSlot,r.pointerType,r.forwards)
	if err!=nil{return err}
	r.slots,r.forwardTargets=allowed,targets
	instructions:=map[typedIRManualResourceLocation]bool{}
	places:=map[typedIRManualResourcePlace]typedIRManualResourceLocation{}
	values:=map[typedIRManualResourceValue]typedIRManualResourceValueUse{}
	uses:=map[*types.Var]map[*ast.Ident]bool{}
	register:=func(slot typedIRManualResourceSlot,id *ast.Ident)bool{
		if id==nil||slot.variable==nil{return false}
		if uses[slot.variable]==nil{uses[slot.variable]=map[*ast.Ident]bool{}}
		if uses[slot.variable][id]{return false}
		uses[slot.variable][id]=true
		return true
	}
	for _,edge:=range r.forwards{
		if allowed[edge.from.symbol]!=edge.from||allowed[edge.to.symbol]!=edge.to||
			!targets[edge.to.function]||!register(edge.from,edge.name){
			return fmt.Errorf("unproved actual local resource positional borrow")
		}
		loadAt:=typedIRManualResourceLocation{edge.location.function,edge.location.block,edge.loadIndex}
		instructions[loadAt],instructions[edge.location]=true,true
		place:=typedIRManualResourcePlace{edge.location.function,edge.place}
		value:=typedIRManualResourceValue{edge.location.function,edge.sample}
		if _,ok:=places[place];ok{return fmt.Errorf("duplicate local resource forwarding Place")}
		if _,ok:=values[value];ok{return fmt.Errorf("duplicate local resource forwarding sample")}
		places[place]=loadAt
		values[value]=typedIRManualResourceValueUse{loadAt,edge.location,edge.argument}
	}
	f:=construct.function
	ctorAt:=typedIRManualResourceLocation{f,construct.block,construct.index}
	declareAt:=typedIRManualResourceLocation{f,construct.block,declare}
	storeAt:=typedIRManualResourceLocation{f,construct.block,store}
	instructions[ctorAt],instructions[declareAt],instructions[storeAt]=true,true,true
	places[typedIRManualResourcePlace{f,rootPlace}]=storeAt
	values[typedIRManualResourceValue{f,construct.instruction.Results[0]}]=typedIRManualResourceValueUse{ctorAt,storeAt,0}
	for _,site:=range r.sites{
		if site==construct{continue}
		slot,ok:=allowed[site.receiver.symbol]
		if !ok||slot!=site.receiver||slot.function!=site.function||
			(site.member.Mode=="retire"&&slot!=rootSlot){return fmt.Errorf("local resource receiver is not an actual live owner or borrower")}
		name,_:=ast.Unparen(site.selector.X).(*ast.Ident)
		if !register(slot,name){return fmt.Errorf("different actual local resource method source use")}
		loadAt:=typedIRManualResourceLocation{site.function,site.block,site.receiverIndex}
		callAt:=typedIRManualResourceLocation{site.function,site.block,site.index}
		instructions[loadAt],instructions[callAt]=true,true
		place:=typedIRManualResourcePlace{site.function,site.receiverPlace}
		value:=typedIRManualResourceValue{site.function,site.receiverValue}
		if _,ok:=places[place];ok{return fmt.Errorf("duplicate local resource receiver Place")}
		if _,ok:=values[value];ok{return fmt.Errorf("duplicate local resource receiver sample")}
		places[place]=loadAt
		values[value]=typedIRManualResourceValueUse{loadAt,callAt,0}
	}
	for _,slot:=range allowed{
		if slot.function==nil||slot.function.Body==nil||slot.function.localResource!=nil||slot.variable==nil{
			return fmt.Errorf("missing actual ordinary local resource source slot")
		}
		pkg:=p.SourcePackage(slot.function.Package)
		if pkg==nil||pkg.Info==nil{return fmt.Errorf("missing actual local resource source checker")}
		expected:=uses[slot.variable]
		n,bad:=0,false
		ast.Inspect(slot.function.Body,func(x ast.Node)bool{
			if id,ok:=x.(*ast.Ident);ok&&pkg.Info.Uses[id]==slot.variable{
				n++;if !expected[id]{bad=true}
			}
			switch x.(type){case *ast.DeferStmt,*ast.GoStmt:bad=true}
			return !bad
		})
		if bad||n==0||n!=len(expected){return fmt.Errorf("local resource source header escapes exact direct use census")}
	}
	for _,sym:=range p.Symbols[1:]{
		if sym.Kind==IRSymbolVar&&sym.Global&&contains[sym.Type]{
			return fmt.Errorf("local opaque resource in global value storage")
		}
		if fn,ok:=sym.Object.(*types.Func);ok&&r.source.ownedBodies[fn]!=nil{
			return fmt.Errorf("original local resource owned suboperation entered ordinary symbol registry")
		}
	}
	produced,consumed:=map[typedIRManualResourceValue]int{},map[typedIRManualResourceValue]int{}
	usedPlaces:=map[typedIRManualResourcePlace]int{}
	for _,f:=range p.Functions{
		if f==nil||p.Function(f.Symbol)!=f||len(f.Values)==0||len(f.Places)==0||len(f.Blocks)<2{
			return fmt.Errorf("missing actual retained local resource function")
		}
		if f.localResource!=nil{
			// Only the exact real checked operation shell is
			// excluded from ordinary use. F separately verifies
			// its sole dedicated manual invoke/body boundary.
			m:=r.shells[f]
			if m==nil&&r.source.ordinaryInput!=nil{
				// Only the separately authenticated exact peer shell
				// in the same ordinary explicit transaction is skipped
				// by this one header's IR census. Its original source
				// remains observed and its own proof runs independently.
				m=r.ordinaryPeerShells[f]
			}
			if m==nil||m!=f.localResource{return fmt.Errorf("different actual local resource shell census")}
			continue
		}
		if contains[f.Signature]&&!targets[f]{return fmt.Errorf("local opaque resource in unsupported ordinary function signature")}
		for group,slots:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells,[]IRSymbolID{f.Receiver}}{
			for _,id:=range slots{
				if id==0{if group==5{continue};return fmt.Errorf("different local resource formal slot")}
				if int(id)>=len(p.Symbols){return fmt.Errorf("different local resource slot")}
				if !contains[p.Symbols[id].Type]{continue}
				slot,ok:=allowed[id]
				if !ok||slot.function!=f||p.Symbols[id].Type!=r.pointerType||
					(group!=0&&group!=2)||(group==2&&slot!=rootSlot)||(group==0&&slot==rootSlot){
					return fmt.Errorf("local opaque resource in unsupported formal/capture/local storage")
				}
			}
		}
		for j,v:=range f.Values[1:]{
			if v.ID!=IRValueID(j+1){return fmt.Errorf("different actual local resource value")}
			if !contains[v.Type]{continue}
			if v.Type!=r.pointerType{return fmt.Errorf("local opaque whole value, aggregate or callable materialization")}
			if _,ok:=values[typedIRManualResourceValue{f,v.ID}];!ok{return fmt.Errorf("unproved actual local opaque resource header value")}
		}
		for j,place:=range f.Places[1:]{
			if place.ID!=IRPlaceID(j+1)||place.Parent>=place.ID{return fmt.Errorf("different actual local resource Place")}
			if _,ok:=values[typedIRManualResourceValue{f,place.Base}];ok{return fmt.Errorf("local resource pointer projected into Place")}
			if _,ok:=values[typedIRManualResourceValue{f,place.Index}];ok{return fmt.Errorf("local resource pointer used as Place index")}
			if place.Parent!=0&&contains[f.Places[place.Parent].Type]{return fmt.Errorf("local resource private Place projection")}
			if !contains[place.Type]{continue}
			if place.Type!=r.pointerType{return fmt.Errorf("local opaque resource pointee materialized as Place")}
			if _,ok:=places[typedIRManualResourcePlace{f,place.ID}];!ok{return fmt.Errorf("unproved actual local opaque resource header Place")}
		}
		for _,block:=range f.Blocks[1:]{
			for j,i:=range block.Instrs{
				loc:=typedIRManualResourceLocation{f,block.ID,j}
				if contains[i.Type]&&!instructions[loc]{return fmt.Errorf("unsupported actual local opaque resource instruction type")}
				if i.Symbol!=0{
					if int(i.Symbol)>=len(p.Symbols){return fmt.Errorf("different local resource instruction symbol")}
					sym:=p.Symbols[i.Symbol]
					origin,_:=sym.Object.(*types.Func)
					if (contains[sym.Type]||r.source.resourceMethod(origin))&&!instructions[loc]{
						return fmt.Errorf("unsupported actual local opaque resource symbolic observer")
					}
				}
				if _,ok:=values[typedIRManualResourceValue{f,i.Callee}];ok{return fmt.Errorf("local resource header used as callable")}
				for a,v:=range i.Inputs{
					key:=typedIRManualResourceValue{f,v}
					if claim,ok:=values[key];ok{
						if claim.consumer!=loc||claim.operand!=a{return fmt.Errorf("local resource header escapes sampled call/store")}
						consumed[key]++
					}
				}
				for _,v:=range i.Results{
					key:=typedIRManualResourceValue{f,v}
					if claim,ok:=values[key];ok{
						if claim.producer!=loc{return fmt.Errorf("different local resource header producer")}
						produced[key]++
					}
				}
				for _,id:=range i.Places{
					key:=typedIRManualResourcePlace{f,id}
					if claim,ok:=places[key];ok{
						if claim!=loc{return fmt.Errorf("local resource Place escapes actual load/store")}
						usedPlaces[key]++
					}
				}
			}
			for _,id:=range block.Term.Inputs{
				if _,ok:=values[typedIRManualResourceValue{f,id}];ok{return fmt.Errorf("local resource header escapes ordinary return/control")}
			}
		}
	}
	for key:=range values{
		if produced[key]!=1||consumed[key]!=1{return fmt.Errorf("incomplete actual local resource sampled value census")}
	}
	for key:=range places{if usedPlaces[key]!=1{return fmt.Errorf("incomplete actual local resource Place census")}}
	return nil
}

// The callback demand root was explicitly derived from an original
// hand-owned source call, not an invented executed IR call. The actual
// generated callback and its retained original ordinary descendants
// must have no header/global/capture/dynamic/owner-reentry route.
// External direct operations need a separate actual pure provider site
// receipt; a nil boundary never approves an external call.
func (r *typedIRManualLocalResourceUseProof) checkCallbacks()error{
	p,b,g:=r.program,r.bindings,r.bindings.Graph
	contains:=typedIRManualResourceTypeClosure(p,r.namedType)
	blocked:=map[*IRFunction]bool{}
	for _,slot:=range r.slots{blocked[slot.function]=true}
	for f:=range r.shells{blocked[f]=true}
	if r.source.ordinaryInput!=nil{
		for f,yes:=range r.ordinaryBlocked{if yes{blocked[f]=true}}
		for id,yes:=range r.ordinaryTypes{if yes{contains[id]=true}}
	}
	r.callbackRoots=map[*typedIRManualLocalResourceMember]*IRFunction{}
	var queue []IRInstanceID
	// The manifest order is stable. Every callback root must be a
	// real ordinary generated body, including ones reached elsewhere.
	for _,row:=range r.source.spec.Callbacks{
		m:=r.source.byRole[row.Role]
		if m==nil||r.source.callbacks[m.Origin]!=m{return fmt.Errorf("different actual local resource callback member")}
		id,ok:=g.concreteOrigin(m.Origin,nil)
		if !ok||id==0{return fmt.Errorf("missing actual demanded local resource callback")}
		inst:=g.Instance(id)
		f:=p.Function(b.functions[id])
		if inst==nil||inst.Origin!=m.Origin||inst.Package!=m.Package||inst.Decl!=m.Decl||
			inst.External||inst.LocalResource!=nil||inst.Manual!=nil||f==nil||f.Decl!=m.Decl||f.Body!=m.Decl.Body||
			f.localResource!=nil||blocked[f]||!typedIRMethodSiteIdentical(inst.Signature,m.Signature){
			return fmt.Errorf("different actual generated local resource callback root")
		}
		r.callbackRoots[m]=f
		queue=append(queue,id)
	}
	// Rejoin the real explicit graph demand receipts derived from
	// the original owned-body DAG, one canonical callback source
	// edge per actual root operation instance. These are not fake
	// IR calls and may coexist with normal generated call references.
	type demandKey struct{owner,target IRInstanceID;expr *ast.CallExpr}
	wantDemands:=map[demandKey]typedIRManualLocalResourceSourceEdge{}
	for _,op:=range r.source.spec.Operations{
		owner:=r.source.byRole[op.Role]
		id,ok:=g.concreteOrigin(owner.Origin,nil)
		if !ok||id==0{return fmt.Errorf("missing actual local resource callback owner")}
		visited:=map[*typedIRManualLocalResourceMember]bool{}
		pending:=[]*typedIRManualLocalResourceMember{owner}
		for len(pending)>0{
			m:=pending[0];pending=pending[1:]
			if visited[m]{continue}
			visited[m]=true
			for _,edge:=range r.source.edges{
				if edge.Caller!=m{continue}
				if edge.Kind=="owned_body"{pending=append(pending,edge.Target);continue}
				if edge.Kind!="callback"{return fmt.Errorf("different actual local resource source edge kind")}
				target:=r.callbackRoots[edge.Target]
				if target==nil||edge.Expression==nil{return fmt.Errorf("missing actual local resource generated callback target")}
				key:=demandKey{id,target.Instance,edge.Expression}
				if _,dup:=wantDemands[key];dup{return fmt.Errorf("duplicate actual local resource source callback demand")}
				wantDemands[key]=edge
			}
		}
	}
	for _,row:=range g.localResourceCallbacks{
		key:=demandKey{row.owner,row.target,row.edge.Expression}
		edge,ok:=wantDemands[key]
		if !ok&&r.source.ordinaryInput!=nil&&r.ordinaryPeerOperations[row.owner]!=nil{
			// The peer owner is another exact checked operation.
			// Its own demand receipt checks this row independently
			// before the total ordinary transaction accepts either.
			continue
		}
		if !ok||edge!=row.edge{return fmt.Errorf("different actual original local resource callback demand edge")}
		delete(wantDemands,key)
		r.callbackDemands=append(r.callbackDemands,row)
	}
	if len(wantDemands)!=0{return fmt.Errorf("incomplete actual original local resource callback demand graph")}
	seen:=map[IRInstanceID]bool{}
	for len(queue)>0{
		id:=queue[0];queue=queue[1:]
		if seen[id]{continue}
		seen[id]=true
		x:=g.Instance(id)
		f:=p.Function(b.functions[id])
		if x==nil||x.External||x.InitOwner||x.Origin==nil||x.Decl==nil||x.Decl.Body==nil||
			x.Package==nil||x.Signature==nil||x.Signature.Recv()!=nil||x.Signature.Variadic()||len(x.Args)!=0||
			x.Manual!=nil||x.LocalResource!=nil||f==nil||f.Instance!=id||f.Decl!=x.Decl||f.Body!=x.Decl.Body||
			f.localResource!=nil||f.ManualAdapter!=0||f.InitOwner||f.Closure!=0||f.Receiver!=0||
			len(f.Captures)!=0||len(f.CapturedCells)!=0||blocked[f]||contains[f.Signature]||
			x.Package!=p.SourcePackage(f.Package)||x.Package.Info==nil{
			return fmt.Errorf("local resource callback graph enters unproved body, capture or owner")
		}
		info:=x.Package.Info
		for _,v:=range f.Values[1:]{if contains[v.Type]{return fmt.Errorf("local resource callback observes opaque header value")}}
		for _,place:=range f.Places[1:]{if contains[place.Type]{return fmt.Errorf("local resource callback observes opaque header Place")}}
		refs:=map[*ast.Ident]*types.Func{}
		graphRefs:=map[ast.Expr]*types.Func{}
		var problem error
		bad:=func(n ast.Node,reason string){problem=irUnsupported(p.SpanNode(n),reason)}
		ast.Inspect(f.Body,func(n ast.Node)bool{
			if problem!=nil{return false}
			switch z:=n.(type){
			case *ast.FuncLit,*ast.GoStmt,*ast.DeferStmt,*ast.SendStmt,*ast.SelectStmt:
				bad(n,"unsupported local resource generated callback effect/capture");return false
			case *ast.UnaryExpr:
				if z.Op==token.ARROW{bad(n,"unsupported local resource generated callback channel receive");return false}
			case *ast.Ident:
				obj:=info.Uses[z]
				if v,ok:=obj.(*types.Var);ok&&v.Pkg()!=nil&&v.Parent()==v.Pkg().Scope(){
					bad(n,"local resource generated callback observes original global value");return false
				}
				if obj!=nil{
					pn,_:=obj.(*types.PkgName)
					if obj.Pkg()==types.Unsafe||pn!=nil&&pn.Imported()==types.Unsafe{
						bad(n,"unsafe local resource generated callback");return false
					}
				}
			}
			call,ok:=n.(*ast.CallExpr)
			if !ok{return true}
			fun:=ast.Unparen(call.Fun)
			if info.Types[fun].IsType(){return true}
			var name *ast.Ident
			switch z:=fun.(type){
			case *ast.Ident:name=z
			case *ast.SelectorExpr:
				if info.Selections[z]!=nil{bad(call,"non-direct method in local resource generated callback");return false}
				name=z.Sel
			default:bad(call,"indirect local resource generated callback callee");return false
			}
			obj:=info.Uses[name]
			if builtin,ok:=obj.(*types.Builtin);ok{
				if types.Universe.Lookup(builtin.Name())!=builtin{
					bad(call,"different local resource generated callback builtin");return false
				}
				switch builtin.Name(){case "len","cap","min","max","real","imag","complex":return true}
				bad(call,"unsupported local resource generated callback builtin effect");return false
			}
			origin,_:=obj.(*types.Func)
			ref,ok:=g.Resolve(id,call.Fun)
			if origin==nil||!ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=origin||ref.Instance==0||
				ref.Closure!=0||ref.Selection!=nil||ref.ReceiverMode!=typedIRNoReceiver||ref.ReceiverBase!=nil||
				ref.ReceiverType!=nil||ref.DeclaredReceiver!=nil||len(ref.ReceiverPath)!=0||ref.Indirect||ref.DynamicInterface||
				ref.Signature==nil||!typedIRMethodSiteIdentical(ref.Signature,info.TypeOf(fun))||
				refs[name]!=nil||graphRefs[fun]!=nil||call.Ellipsis.IsValid(){
				bad(call,"unproved actual original local resource generated callback call");return false
			}
			target:=g.Instance(ref.Instance)
			if target==nil||target.Origin!=origin||target.Signature==nil||
				!typedIRMethodSiteIdentical(target.Signature,ref.Signature)||len(target.Args)!=0||
				r.source.resourceMethod(origin){
				bad(call,"different actual local resource generated callback target");return false
			}
			if target.External{
				if r.callbackBoundary==nil{
					bad(call,"missing actual selected pure external callback provider receipt");return false
				}
				allowed,err:=r.callbackBoundary(f,call,target)
				if err!=nil{problem=err;return false}
				if !allowed{bad(call,"unproved actual selected pure external callback provider");return false}
			}else{
				to:=p.Function(b.functions[target.ID])
				if to==nil||blocked[to]||target.LocalResource!=nil||target.Manual!=nil||
					to.localResource!=nil||to.ManualAdapter!=0||to.Decl!=target.Decl||target.Decl==nil||to.Body!=target.Decl.Body{
					bad(call,"local resource callback enters original owner/borrower or hand body");return false
				}
				// Rejoin the physical ordinary direct generated call,
				// not solely its earlier source graph reference.
				calls:=0
				for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
					if i.Op==IRCall&&i.Span==p.SpanNode(call)&&i.Symbol==to.Symbol&&i.Instance==target.ID&&
						i.Callee==0&&i.Closure==0&&i.Receiver==IRReceiverNone{calls++}
				}}
				if calls!=1{bad(call,"different actual generated callback IR direct call");return false}
				queue=append(queue,target.ID)
			}
			refs[name]=origin;graphRefs[fun]=origin
			r.callbackSites=append(r.callbackSites,typedIRManualLocalResourceCallbackSite{
				function:f,target:target,expression:call,source:x.Package,external:target.External})
			return true
		})
		if problem!=nil{return problem}
		ast.Inspect(f.Body,func(n ast.Node)bool{
			if problem!=nil{return false}
			name,ok:=n.(*ast.Ident)
			if !ok{return true}
			if origin,ok:=info.Uses[name].(*types.Func);ok{
				if refs[name]!=origin{bad(n,"retained callable in local resource generated callback");return false}
				delete(refs,name)
			}
			return true
		})
		if problem!=nil{return problem}
		if len(refs)!=0{return fmt.Errorf("incomplete actual local resource generated callback source references")}
		actual,ok:=g.refs[id]
		if !ok||actual==nil{return fmt.Errorf("missing actual local resource generated callback graph references")}
		for expr,ref:=range actual{
			if ref.Origin==nil{
				if ref.Closure!=0||ref.DynamicInterface{return fmt.Errorf("unsupported local resource generated callback graph reference")}
				continue
			}
			if expr==nil||graphRefs[ast.Unparen(expr)]!=ref.Origin{
				return fmt.Errorf("different actual local resource generated callback graph reference")
			}
			delete(graphRefs,ast.Unparen(expr))
		}
		if len(graphRefs)!=0{return fmt.Errorf("incomplete actual local resource generated callback graph references")}
	}
	// Source callback recursion is separate from the header borrow
	// DAG. First typed capability admits no concrete recursive
	// generated closure, even one not receiving the resource.
	adj:=map[IRInstanceID][]IRInstanceID{}
	for _,site:=range r.callbackSites{if !site.external{adj[site.function.Instance]=append(adj[site.function.Instance],site.target.ID)}}
	active,done:=map[IRInstanceID]bool{},map[IRInstanceID]bool{}
	var visit func(IRInstanceID)bool
	visit=func(id IRInstanceID)bool{
		if active[id]{return false}
		if done[id]{return true}
		active[id]=true
		for _,to:=range adj[id]{if !visit(to){return false}}
		delete(active,id);done[id]=true
		return true
	}
	for _,f:=range r.callbackRoots{if !visit(f.Instance){return fmt.Errorf("recursive generated local resource callback closure")}}
	return nil
}

func prepareTypedIRManualLocalResourceUseProof(p *IRProgram,b *typedIRInstanceBindings,q *typedIRInterfacePlanner,
	source *typedIRManualLocalResourceSource,callbackBoundary typedIRManualLocalResourceCallbackBoundary)(*typedIRManualLocalResourceUseProof,error){
	fail:=func()(*typedIRManualLocalResourceUseProof,error){return nil,fmt.Errorf("unproved actual complete local opaque resource retained use")}
	if p==nil||b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
		q==nil||q.program!=p||q.familyBindings!=b||q.inventoryPending||source==nil||!source.matchesProgram(p)||
		p.manualLocalResourceSource!=source||p.manualLocalResourcePlan==nil||p.manualLocalResourcePlan.program!=p||
		p.manualLocalResourcePlan.source!=source||p.dependencyCapsuleInput==nil||p.dependencyCapsuleInput.plan==nil||
		!p.dependencyCapsuleInput.plan.localV5(){return fail()}
	if err:=source.revalidate();err!=nil{return nil,err}
	r:=&typedIRManualLocalResourceUseProof{program:p,bindings:b,planner:q,source:source,
		shells:map[*IRFunction]*typedIRManualLocalResourceMember{},callbackBoundary:callbackBoundary}
	for j:=1;j<len(p.Types);j++{
		row:=p.Types[j]
		if row.ID!=IRTypeID(j){return fail()}
		if row.Go==source.named{
			if row.Kind!=IRTypeNamed||r.namedType!=0||row.Underlying!=0||row.Elem!=0||row.Key!=0||row.Len!=0||
				row.Basic!=0||len(row.Fields)!=0||len(row.Params)!=0||len(row.Results)!=0||row.Receiver!=0||
				row.RangeSource!=0||row.RangeKey!=0||row.RangeValue!=0||row.Variadic{return fail()}
			r.namedType=row.ID
		}
		if row.Go!=nil&&types.Identical(row.Go,types.NewPointer(source.named)){
			if row.Kind!=IRTypePointer||r.pointerType!=0{return fail()}
			r.pointerType=row.ID
		}
	}
	if r.namedType==0||r.pointerType==0||p.Types[r.pointerType].Elem!=r.namedType{return fail()}
	origins:=map[*types.Func]bool{}
	for _,op:=range source.spec.Operations{
		m:=source.byRole[op.Role]
		if m==nil||source.members[m.Origin]!=m{return fail()}
		f,_,err:=typedIRManualLocalResourceShell(p,b,source,m)
		if err!=nil{return nil,err}
		if r.shells[f]!=nil{return fail()}
		r.shells[f]=m;origins[m.Origin]=true
	}
	for origin:=range source.ownedBodies{
		if _,ok:=b.Graph.concreteOrigin(origin,nil);ok{return fail()}
		origins[origin]=true
	}
	seenRoles:=map[*typedIRManualLocalResourceMember]int{}
	var construct,retire *typedIRManualLocalResourceSite
	selected:=map[typedIRManualResourceLocation]bool{}
	expected:=map[typedIRManualResourceGraphUseKey]*types.Func{}
	for _,f:=range p.Functions{
		if f==nil||p.Function(f.Symbol)!=f||len(f.Blocks)<2||len(f.Values)==0||len(f.Places)==0{return fail()}
		if f.localResource!=nil{
			if r.shells[f]!=f.localResource{return fail()}
			continue
		}
		for _,block:=range f.Blocks[1:]{
			for j,i:=range block.Instrs{
				if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
				origin,_:=p.Symbols[i.Symbol].Object.(*types.Func)
				m:=source.members[origin]
				if m==nil{continue}
				site,err:=typedIRManualLocalResourceSiteForCall(p,b,source,f,block.ID,j,m)
				if err!=nil{return nil,err}
				key:=typedIRManualResourceGraphUseKey{f.Instance,ast.Unparen(site.expression.Fun)}
				if expected[key]!=nil{return fail()}
				expected[key]=origin
				r.sites=append(r.sites,site)
				selected[typedIRManualResourceLocation{f,block.ID,j}]=true
				seenRoles[m]++
				switch m.Mode{case "construct":construct=site;case "retire":retire=site}
			}
		}
	}
	if seenRoles[source.construct]!=1||seenRoles[source.retire]!=1||len(seenRoles)!=len(source.members){return fail()}
	root,err:=typedIRManualLocalResourceRootFor(p,construct,retire)
	if err!=nil{return nil,err}
	r.root=root
	for _,f:=range p.Functions{
		if f.localResource!=nil{continue}
		for _,block:=range f.Blocks[1:]{
			for j,i:=range block.Instrs{
				if i.Op!=IRCall||selected[typedIRManualResourceLocation{f,block.ID,j}]{continue}
				has:=false
				for _,v:=range i.Inputs{if v!=0&&int(v)<len(f.Values)&&f.Values[v].Type==r.pointerType{has=true}}
				if !has{continue}
				edge,err:=typedIRManualResourceForwardFor(p,b,f,block.ID,j,r.pointerType)
				if err!=nil{return nil,err}
				target:=b.Graph.Instance(edge.to.function.Instance)
				if target==nil||target.Origin==nil||target.LocalResource!=nil||edge.to.function.localResource!=nil{return fail()}
				origins[target.Origin]=true
				key:=typedIRManualResourceGraphUseKey{f.Instance,ast.Unparen(edge.expression.Fun)}
				if expected[key]!=nil{return fail()}
				expected[key]=target.Origin
				r.forwards=append(r.forwards,edge)
			}
		}
	}
	seen:=map[typedIRManualResourceGraphUseKey]bool{}
	for instance,refs:=range b.Graph.refs{
		for expression,ref:=range refs{
			if !origins[ref.Origin]{continue}
			if source.ownedBodies[ref.Origin]!=nil{return fail()}
			key:=typedIRManualResourceGraphUseKey{instance,ast.Unparen(expression)}
			if expected[key]!=ref.Origin||seen[key]{return fail()}
			seen[key]=true
		}
	}
	if len(seen)!=len(expected){return fail()}
	if err:=r.checkHeaderUses();err!=nil{return nil,err}
	if err:=r.checkOriginalSourceUses();err!=nil{return nil,err}
	r.lifetime,err=root.lifetime(r.sites,r.forwards)
	if err!=nil{return nil,err}
	if err:=r.checkCallbacks();err!=nil{return nil,err}
	if err:=r.interfaceScope(q);err!=nil{return nil,err}
	return r,nil
}

func(r *typedIRManualLocalResourceUseProof) interfaceScope(q *typedIRInterfacePlanner)error{
	if r==nil||q==nil||q!=r.planner||q.program!=r.program||q.familyBindings!=r.bindings||q.inventoryPending{
		return fmt.Errorf("different actual final local resource interface scope")
	}
	contains:=typedIRManualResourceTypeClosure(r.program,r.namedType)
	seen:=map[IRTypeID]bool{}
	for _,d:=range q.dynamic{
		if d==nil||d.ID==0||seen[d.ID]||!typedIRMethodSiteIdentical(typedIRMethodSiteType(r.program,d.ID),d.Go){
			return fmt.Errorf("different actual final local resource dynamic type inventory")
		}
		seen[d.ID]=true
		if !q.boxed[d.ID]&&q.fmtNestedMethods[d.ID]==0{continue}
		if contains[d.ID]{return fmt.Errorf("local opaque resource cannot be boxed or formatted")}
		for _,m:=range d.Methods{
			if m.Method==nil||m.Selection==nil{return fmt.Errorf("different actual local resource dynamic method inventory")}
			if r.source.resourceMethod(m.Method.Origin())&&(q.boxed[d.ID]||q.fmtNestedMethods[d.ID]==m.ID){
				return fmt.Errorf("local opaque resource method cannot enter dynamic dispatch")
			}
		}
	}
	for id,boxed:=range q.boxed{if boxed&&!seen[id]{return fmt.Errorf("missing local resource boxed type inventory")}}
	for id,method:=range q.fmtNestedMethods{if method!=0&&!seen[id]{return fmt.Errorf("missing local resource formatter type inventory")}}
	for selection:=range q.methodSymbols{
		if selection==nil{return fmt.Errorf("missing actual local resource dynamic method selection")}
		if method,ok:=selection.Obj().(*types.Func);ok&&r.source.resourceMethod(method.Origin()){
			return fmt.Errorf("local opaque resource method cannot be dynamically selected")
		}
	}
	return nil
}

func(r *typedIRManualLocalResourceUseProof) revalidate()error{
	if r==nil||r.program==nil||r.program.manualLocalResourcePlan==nil||r.program.manualLocalResourcePlan.use!=r{
		return fmt.Errorf("missing actual retained local resource proof")
	}
	now,err:=prepareTypedIRManualLocalResourceUseProof(r.program,r.bindings,r.planner,r.source,r.callbackBoundary)
	if err!=nil{return err}
	if now.namedType!=r.namedType||now.pointerType!=r.pointerType||len(now.sites)!=len(r.sites)||
		len(now.forwards)!=len(r.forwards)||!reflect.DeepEqual(now.shells,r.shells)||!reflect.DeepEqual(now.slots,r.slots)||
		!reflect.DeepEqual(now.forwardTargets,r.forwardTargets)||!reflect.DeepEqual(now.lifetime,r.lifetime)||
		!reflect.DeepEqual(now.callbackRoots,r.callbackRoots)||!reflect.DeepEqual(now.callbackDemands,r.callbackDemands)||
		!reflect.DeepEqual(now.callbackSites,r.callbackSites){
		return fmt.Errorf("different actual complete local resource retained use")
	}
	for j,s:=range r.sites{if !s.same(now.sites[j]){return fmt.Errorf("different actual retained local resource call site")}}
	for j,edge:=range r.forwards{
		if !reflect.DeepEqual(edge,now.forwards[j]){return fmt.Errorf("different actual retained local resource positional borrow")}
	}
	a,b:=r.root,now.root
	if a==nil||b==nil||!a.construct.same(b.construct)||!a.retire.same(b.retire)||
		a.slot!=b.slot||a.retireErrorSlot!=b.retireErrorSlot||a.assignment!=b.assignment||
		a.retireAssignment!=b.retireAssignment||a.declare!=b.declare||a.store!=b.store||a.place!=b.place||
		a.retireDeclare!=b.retireDeclare||a.retireStore!=b.retireStore||a.retirePlace!=b.retirePlace{
		return fmt.Errorf("different actual retained local resource owner and retirement")
	}
	return nil
}

type typedIRManualLocalResourceReceiptSite struct {
	Role string `json:"role"`
	Mode string `json:"mode"`
	ID string `json:"id"`
	Function IRSymbolID `json:"function"`
	Instance IRInstanceID `json:"instance"`
	Target IRSymbolID `json:"target"`
	TargetInstance IRInstanceID `json:"target_instance"`
	Block IRBlockID `json:"block"`
	Index int `json:"index"`
	GoSpan IRSpan `json:"go_span"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	ReceiverSymbol IRSymbolID `json:"receiver_symbol,omitempty"`
	ReceiverValue IRValueID `json:"receiver_value,omitempty"`
	ReceiverPlace IRPlaceID `json:"receiver_place,omitempty"`
	ReceiverIndex int `json:"receiver_index"`
}
type typedIRManualLocalResourceReceiptForward struct {
	Function IRSymbolID `json:"function"`
	Instance IRInstanceID `json:"instance"`
	Target IRSymbolID `json:"target"`
	TargetInstance IRInstanceID `json:"target_instance"`
	Block IRBlockID `json:"block"`
	Index int `json:"index"`
	Argument int `json:"argument"`
	From IRSymbolID `json:"from_symbol"`
	To IRSymbolID `json:"to_symbol"`
	Sample IRValueID `json:"sample"`
	Place IRPlaceID `json:"place"`
	LoadIndex int `json:"load_index"`
	GoSpan IRSpan `json:"go_span"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
}
type typedIRManualLocalResourceReceiptCallback struct {
	Role string `json:"role"`
	ID string `json:"id"`
	ABI string `json:"signature_sha256"`
	Function IRSymbolID `json:"function"`
	Instance IRInstanceID `json:"instance"`
}
type typedIRManualLocalResourceReceiptCallbackDemand struct {
	OwnerInstance IRInstanceID `json:"owner_instance"`
	TargetInstance IRInstanceID `json:"target_instance"`
	CallerID string `json:"caller_id"`
	TargetID string `json:"target_id"`
	SignatureSHA256 string `json:"signature_sha256"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	Start int `json:"start"`
	End int `json:"end"`
	CallSHA256 string `json:"call_sha256"`
}
type typedIRManualLocalResourceReceiptCallbackSite struct {
	Function IRSymbolID `json:"function"`
	Instance IRInstanceID `json:"instance"`
	TargetInstance IRInstanceID `json:"target_instance"`
	TargetPackage string `json:"target_package"`
	TargetFunction string `json:"target_function"`
	External bool `json:"external"`
	GoSpan IRSpan `json:"go_span"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
}
func typedIRManualLocalResourceReceiptFile(p *IRProgram,span IRSpan)(string,string,error){
	if p==nil||span.File==0||int(span.File)>=len(p.Files){
		return "","",fmt.Errorf("missing local resource physical selected source")
	}
	file:=p.Files[span.File]
	if file.ID!=span.File||file.Source==nil||span.Start<0||span.End<=span.Start||span.End>len(file.Source){
		return "","",fmt.Errorf("different local resource physical selected source")
	}
	return file.Path,typedIRManualDigest(file.Source),nil
}
func(r *typedIRManualLocalResourceUseProof) receipt()(any,error){
	if err:=r.revalidate();err!=nil{return nil,err}
	sites:=[]typedIRManualLocalResourceReceiptSite{}
	for _,s:=range r.sites{
		span:=s.instruction.Span
		file,digest,err:=typedIRManualLocalResourceReceiptFile(r.program,span)
		if err!=nil{return nil,err}
		sites=append(sites,typedIRManualLocalResourceReceiptSite{Role:s.member.Role,Mode:s.member.Mode,ID:s.member.ID,
			Function:s.function.Symbol,Instance:s.function.Instance,Target:s.target.Symbol,TargetInstance:s.instance.ID,
			Block:s.block,Index:s.index,GoSpan:span,GoFile:file,GoSHA256:digest,ReceiverSymbol:s.receiver.symbol,
			ReceiverValue:s.receiverValue,ReceiverPlace:s.receiverPlace,ReceiverIndex:s.receiverIndex})
	}
	forwards:=[]typedIRManualLocalResourceReceiptForward{}
	for _,e:=range r.forwards{
		span:=e.instruction.Span
		file,digest,err:=typedIRManualLocalResourceReceiptFile(r.program,span)
		if err!=nil{return nil,err}
		forwards=append(forwards,typedIRManualLocalResourceReceiptForward{
			Function:e.from.function.Symbol,Instance:e.from.function.Instance,Target:e.to.function.Symbol,TargetInstance:e.to.function.Instance,
			Block:e.location.block,Index:e.location.index,Argument:e.argument,From:e.from.symbol,To:e.to.symbol,
			Sample:e.sample,Place:e.place,LoadIndex:e.loadIndex,GoSpan:span,GoFile:file,GoSHA256:digest})
	}
	callbacks:=[]typedIRManualLocalResourceReceiptCallback{}
	for _,row:=range r.source.spec.Callbacks{
		m:=r.source.byRole[row.Role];f:=r.callbackRoots[m]
		if f==nil{return nil,fmt.Errorf("missing actual retained generated callback root")}
		callbacks=append(callbacks,typedIRManualLocalResourceReceiptCallback{m.Role,m.ID,m.ABI,f.Symbol,f.Instance})
	}
	callbackDemands:=[]typedIRManualLocalResourceReceiptCallbackDemand{}
	for _,row:=range r.callbackDemands{
		edge:=row.edge
		callbackDemands=append(callbackDemands,typedIRManualLocalResourceReceiptCallbackDemand{
			OwnerInstance:row.owner,TargetInstance:row.target,CallerID:edge.Caller.ID,TargetID:edge.Target.ID,
			SignatureSHA256:edge.Target.ABI,GoFile:edge.GoFile,GoSHA256:edge.Caller.Source.GoSHA256,
			Start:edge.Start,End:edge.End,CallSHA256:edge.SHA256})
	}
	callbackSites:=[]typedIRManualLocalResourceReceiptCallbackSite{}
	for _,s:=range r.callbackSites{
		span:=r.program.SpanNode(s.expression)
		file,digest,err:=typedIRManualLocalResourceReceiptFile(r.program,span)
		if err!=nil{return nil,err}
		callbackSites=append(callbackSites,typedIRManualLocalResourceReceiptCallbackSite{
			Function:s.function.Symbol,Instance:s.function.Instance,TargetInstance:s.target.ID,
			TargetPackage:s.target.Origin.Pkg().Path(),TargetFunction:s.target.Origin.Name(),External:s.external,
			GoSpan:span,GoFile:file,GoSHA256:digest})
	}
	sort.Slice(callbackSites,func(i,j int)bool{
		a,b:=callbackSites[i],callbackSites[j]
		if a.Function!=b.Function{return a.Function<b.Function}
		if a.GoSpan.File!=b.GoSpan.File{return a.GoSpan.File<b.GoSpan.File}
		return a.GoSpan.Start<b.GoSpan.Start
	})
	return struct{
		Schema string `json:"schema"`
		TypeID string `json:"type_id"`
		NamedType IRTypeID `json:"named_type"`
		PointerType IRTypeID `json:"pointer_type"`
		OwnerFunction IRSymbolID `json:"owner_function"`
		OwnerInstance IRInstanceID `json:"owner_instance"`
		OwnerSymbol IRSymbolID `json:"owner_symbol"`
		OwnerDeclare int `json:"owner_declare"`
		OwnerStore int `json:"owner_store"`
		OwnerPlace IRPlaceID `json:"owner_place"`
		RetireErrorSymbol IRSymbolID `json:"retire_error_symbol"`
		RetireDeclare int `json:"retire_declare"`
		RetireStore int `json:"retire_store"`
		RetirePlace IRPlaceID `json:"retire_place"`
		Sites []typedIRManualLocalResourceReceiptSite `json:"sites"`
		Forwards []typedIRManualLocalResourceReceiptForward `json:"forwards"`
		Callbacks []typedIRManualLocalResourceReceiptCallback `json:"callbacks"`
		CallbackDemands []typedIRManualLocalResourceReceiptCallbackDemand `json:"callback_demands"`
		CallbackSites []typedIRManualLocalResourceReceiptCallbackSite `json:"callback_sites"`
	}{"go2rust-local-nominal-resource-use/v1","go.type/v1:"+r.source.spec.Package+"#"+r.source.spec.Type,
		r.namedType,r.pointerType,r.root.slot.function.Symbol,r.root.slot.function.Instance,r.root.slot.symbol,
		r.root.declare,r.root.store,r.root.place,r.root.retireErrorSlot.symbol,r.root.retireDeclare,r.root.retireStore,r.root.retirePlace,
		sites,forwards,callbacks,callbackDemands,callbackSites},nil
}
