package compiler

// Complete explicit standalone ordinary local resource transaction.
// Both checked original local owners remain generated packages; only
// their exact original selected operation bodies use hand shells. This
// is separate from the earlier source-only capsule and grants neither
// external provider scope, hidden callback, dynamic/interface escape,
// arbitrary borrowed view/capacity, nor failure-only unowned header.

import (
	"fmt"
	"go/ast"
	"go/types"
	"reflect"
)

type typedIRManualOrdinaryResourcePerUse struct{
	base *typedIRManualLocalResourceUseProof
	guarded *typedIRManualOrdinaryGuardedRoot
	views []*typedIRManualOrdinaryBorrowedView
}
type typedIRManualOrdinaryResourceUseProof struct{
	program *IRProgram
	bindings *typedIRInstanceBindings
	planner *typedIRInterfacePlanner
	input *typedIRManualOrdinaryResourceInput
	resources map[*typedIRManualLocalResourceSource]*typedIRManualOrdinaryResourcePerUse
	shared []typedIRManualDualResourceForward
}
func(r *typedIRManualOrdinaryResourcePerUse) owner()typedIRManualResourceSlot{
	if r.guarded!=nil{return r.guarded.slot}
	return r.base.root.slot
}
func(r *typedIRManualOrdinaryResourcePerUse) live(loc typedIRManualResourceLocation)bool{
	if loc.function!=r.owner().function{return r.base.forwardTargets[loc.function]}
	if r.guarded!=nil{return r.guarded.live(loc.block,loc.index)}
	return r.base.lifetime!=nil&&r.base.lifetime.live(loc.block,loc.index)
}

func prepareTypedIRManualOrdinaryResourceUseProof(p *IRProgram,b *typedIRInstanceBindings,
	q *typedIRInterfacePlanner,input *typedIRManualOrdinaryResourceInput)(*typedIRManualOrdinaryResourceUseProof,error){
	fail:=func(reason string)(*typedIRManualOrdinaryResourceUseProof,error){
		return nil,fmt.Errorf("unproved actual complete ordinary local resource transaction: %s",reason)
	}
	if p==nil||b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances)||
		q==nil||q.program!=p||q.familyBindings!=b||q.inventoryPending||input==nil||
		input.compiler!=p.Compiler||input.program!=p||p.manualOrdinaryResources!=input||
		p.dependencyCapsuleInput!=nil||p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil||
		p.manualResourcePlan!=nil||len(input.sources)<1||len(input.sources)>2||len(input.plans)!=len(input.sources){
		return fail("explicit actual ordinary input")
	}
	out:=&typedIRManualOrdinaryResourceUseProof{program:p,bindings:b,planner:q,input:input,
		resources:map[*typedIRManualLocalResourceSource]*typedIRManualOrdinaryResourcePerUse{}}
	allShells:=map[*IRFunction]*typedIRManualLocalResourceMember{}
	allOperations:=map[*types.Func]*typedIRManualLocalResourceMember{}
	operationSources:=map[*typedIRManualLocalResourceMember]*typedIRManualLocalResourceSource{}
	allOwned:=map[*types.Func]bool{}
	allTypes:=map[IRTypeID]bool{}
	owners:=map[*Package]bool{}
	var outer,inner *typedIRManualOrdinaryResourcePerUse
	for _,source:=range input.sources{
		if source==nil||source.ordinaryInput!=input||source.disposition!=nil||
			!input.containsSource(source)||!source.matchesProgram(p)||owners[source.owner]||out.resources[source]!=nil{
			return fail("actual distinct generated local source owners")
		}
		if err:=source.revalidate();err!=nil{return nil,err}
		owners[source.owner]=true
		plan:=input.plans[source]
		if plan==nil||plan.ordinary!=input||plan.program!=p||plan.source!=source||plan.owner!=source.owner{return fail("actual exact ordinary hand plan")}
		r:=&typedIRManualLocalResourceUseProof{program:p,bindings:b,planner:q,source:source,
			shells:map[*IRFunction]*typedIRManualLocalResourceMember{}}
		part:=&typedIRManualOrdinaryResourcePerUse{base:r}
		out.resources[source]=part
		switch source.spec.Kind{
		case typedIRManualLocalReadonlySnapshotKind:
			if outer!=nil||source.readonly==nil{return fail("actual one explicit readonly profile")}
			outer=part
		case typedIRManualLocalResourceKind:
			if inner!=nil||source.readonly!=nil{return fail("actual one explicit one-result profile")}
			inner=part
		default:return fail("unsupported ordinary local source kind")
		}
		for j:=1;j<len(p.Types);j++{
			row:=p.Types[j]
			if row.ID!=IRTypeID(j){return fail("actual type registry")}
			if row.Go==source.named{
				if row.Kind!=IRTypeNamed||r.namedType!=0||row.Underlying!=0||row.Elem!=0||row.Key!=0||row.Len!=0||
					row.Basic!=0||len(row.Fields)!=0||len(row.Params)!=0||len(row.Results)!=0||row.Receiver!=0||
					row.RangeSource!=0||row.RangeKey!=0||row.RangeValue!=0||row.Variadic{return fail("exact terminal nominal metadata")}
				r.namedType=row.ID
			}
			if row.Go!=nil&&types.Identical(row.Go,types.NewPointer(source.named)){
				if row.Kind!=IRTypePointer||r.pointerType!=0{return fail("exact canonical resource pointer")}
				r.pointerType=row.ID
			}
		}
		if r.namedType==0||r.pointerType==0||p.Types[r.pointerType].Elem!=r.namedType||
			allTypes[r.namedType]||allTypes[r.pointerType]{return fail("distinct terminal nominal/pointer IDs")}
		allTypes[r.namedType],allTypes[r.pointerType]=true,true
		for _,op:=range source.spec.Operations{
			m:=source.byRole[op.Role]
			if m==nil||source.members[m.Origin]!=m||allOperations[m.Origin]!=nil||allOwned[m.Origin]{
				return fail("distinct actual local operation members")
			}
			f,_,err:=typedIRManualLocalResourceShell(p,b,source,m)
			if err!=nil{return nil,err}
			if r.shells[f]!=nil||allShells[f]!=nil{return fail("distinct actual original operation shell")}
			r.shells[f],allShells[f],allOperations[m.Origin],operationSources[m]=m,m,m,source
		}
		for origin:=range source.ownedBodies{
			if allOwned[origin]||allOperations[origin]!=nil{return fail("distinct actual original owned body")}
			if _,ok:=b.Graph.concreteOrigin(origin,nil);ok{return fail("source-owned private suboperation acquired ordinary graph entry")}
			allOwned[origin]=true
		}
	}
	if len(input.sources)==2&&(outer==nil||inner==nil||outer.base.source.named==inner.base.source.named||
		types.Identical(outer.base.source.named,inner.base.source.named)){
		return fail("actual two independently selected nominal profiles")
	}
	// No cross-resource private layout ownership is hidden by the
	// terminal registry: the original checked nominal types remain.
	if outer!=nil&&inner!=nil{
		if typedIRManualLocalResourceGoContains(outer.base.source.named,inner.base.source.named)||
			typedIRManualLocalResourceGoContains(inner.base.source.named,outer.base.source.named){
			return fail("cross-resource original private layout alias")
		}
	}

	seenRoles:=map[*typedIRManualLocalResourceMember]int{}
	selected:=map[typedIRManualResourceLocation]bool{}
	expectedBySource:=map[*typedIRManualLocalResourceSource]map[typedIRManualResourceGraphUseKey]*types.Func{}
	for _,s:=range input.sources{expectedBySource[s]=map[typedIRManualResourceGraphUseKey]*types.Func{}}
	for _,f:=range p.Functions{
		if f==nil||p.Function(f.Symbol)!=f||len(f.Blocks)<2||len(f.Values)==0||len(f.Places)==0{return fail("actual retained function roster")}
		if f.localResource!=nil{
			if allShells[f]!=f.localResource{return fail("unowned actual local hand shell")}
			continue
		}
		for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
			if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
			origin,_:=p.Symbols[i.Symbol].Object.(*types.Func)
			m:=allOperations[origin]
			if m==nil{continue}
			source:=operationSources[m]
			site,err:=typedIRManualLocalResourceSiteForCall(p,b,source,f,block.ID,j,m)
			if err!=nil{return nil,err}
			key:=typedIRManualResourceGraphUseKey{f.Instance,ast.Unparen(site.expression.Fun)}
			expected:=expectedBySource[source]
			if expected[key]!=nil{return fail("duplicate actual operation source call")}
			expected[key]=origin
			part:=out.resources[source]
			part.base.sites=append(part.base.sites,site)
			selected[typedIRManualResourceLocation{f,block.ID,j}]=true
			seenRoles[m]++
		}}
	}
	for _,source:=range input.sources{
		part,r:=out.resources[source],out.resources[source].base
		if seenRoles[source.construct]!=1||seenRoles[source.retire]!=1{return fail("one actual materialized constructor and retirement per source")}
		var construct,retire *typedIRManualLocalResourceSite
		for _,m:=range source.members{if seenRoles[m]==0{return fail("unentered selected operation role")}}
		for _,site:=range r.sites{
			if site.member==source.construct{construct=site}
			if site.member==source.retire{retire=site}
		}
		if construct==nil||retire==nil{return fail("actual selected constructor/retire sites")}
		if source.readonly!=nil{
			root,err:=typedIRManualOrdinaryGuardedRootFor(p,construct,retire)
			if err!=nil{return nil,err}
			part.guarded=root;r.ordinaryGuarded=root
		}else{
			root,err:=typedIRManualLocalResourceRootFor(p,construct,retire)
			if err!=nil{return nil,err}
			r.root=root
		}
		r.ordinaryPeerShells=map[*IRFunction]*typedIRManualLocalResourceMember{}
		r.ordinaryPeerOperations=map[IRInstanceID]*typedIRManualLocalResourceMember{}
		for f,m:=range allShells{
			if r.shells[f]==nil{r.ordinaryPeerShells[f]=m;r.ordinaryPeerOperations[f.Instance]=m}
		}
		origins:=map[*types.Func]bool{}
		for fn:=range source.members{origins[fn]=true}
		for fn:=range source.ownedBodies{origins[fn]=true}
		expected:=expectedBySource[source]
		for _,f:=range p.Functions{
			if f.localResource!=nil{continue}
			for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
				if i.Op!=IRCall||selected[typedIRManualResourceLocation{f,block.ID,j}]{continue}
				has:=false
				for _,v:=range i.Inputs{if v!=0&&int(v)<len(f.Values)&&f.Values[v].Type==r.pointerType{has=true}}
				if !has{continue}
				edge,err:=typedIRManualResourceForwardFor(p,b,f,block.ID,j,r.pointerType)
				if err!=nil{return nil,err}
				target:=b.Graph.Instance(edge.to.function.Instance)
				if target==nil||target.Origin==nil||target.LocalResource!=nil||edge.to.function.localResource!=nil{
					return fail("actual ordinary synchronous positional borrower")
				}
				origins[target.Origin]=true
				key:=typedIRManualResourceGraphUseKey{f.Instance,ast.Unparen(edge.expression.Fun)}
				if expected[key]!=nil{return fail("duplicate original positional borrow for this nominal")}
				expected[key]=target.Origin
				r.forwards=append(r.forwards,edge)
			}}
		}
		seen:=map[typedIRManualResourceGraphUseKey]bool{}
		for instance,refs:=range b.Graph.refs{for expression,ref:=range refs{
			if !origins[ref.Origin]{continue}
			if source.ownedBodies[ref.Origin]!=nil{return fail("entered source-owned private suboperation")}
			key:=typedIRManualResourceGraphUseKey{instance,ast.Unparen(expression)}
			if expected[key]!=ref.Origin||seen[key]{return fail("unproved actual selected direct resource/borrower graph reference")}
			seen[key]=true
		}}
		if len(seen)!=len(expected){return fail("incomplete actual direct resource/borrower graph")}
		if err:=r.checkHeaderUses();err!=nil{return nil,err}
		if err:=r.checkOriginalSourceUses();err!=nil{return nil,err}
		if part.guarded==nil{
			var err error
			r.lifetime,err=r.root.lifetime(r.sites,r.forwards)
			if err!=nil{return nil,err}
		}else{
			for _,site:=range r.sites{
				if site==construct||site==retire{continue}
				if !part.live(typedIRManualResourceLocation{site.function,site.block,site.receiverIndex})||
					!part.live(typedIRManualResourceLocation{site.function,site.block,site.index}){
					return fail("actual ordinary resource operation outside live owner/borrower")
				}
			}
			for _,edge:=range r.forwards{
				if !part.live(typedIRManualResourceLocation{edge.location.function,edge.location.block,edge.loadIndex})||
					!part.live(edge.location){return fail("actual ordinary readonly positional forward outside live owner")}
			}
			for _,site:=range r.sites{
				if site.member.Mode!="read_view"{continue}
				view,err:=typedIRManualOrdinaryBorrowedViewFor(p,site)
				if err!=nil{return nil,err}
				if !part.live(typedIRManualResourceLocation{site.function,site.block,view.store}){
					return fail("actual borrowed view materialization outside live resource")
				}
				for _,u:=range view.uses{
					if !part.live(u.load)||!part.live(u.location){return fail("actual borrowed byte observer outside live owner/borrower")}
				}
				part.views=append(part.views,view)
			}
		}
		if err:=r.interfaceScope(q);err!=nil{return nil,err}
	}
	// Rejoin both actual complete owner/borrower closures before any
	// handwritten source callback may enter the generated graph.
	blocked:=map[*IRFunction]bool{}
	contained:=map[IRTypeID]bool{}
	for _,source:=range input.sources{
		r:=out.resources[source].base
		for _,slot:=range r.slots{blocked[slot.function]=true}
		for f:=range r.shells{blocked[f]=true}
		for id,yes:=range typedIRManualResourceTypeClosure(p,r.namedType){if yes{contained[id]=true}}
	}
	for _,source:=range input.sources{
		r:=out.resources[source].base
		r.ordinaryBlocked=blocked;r.ordinaryTypes=contained
		// No standalone external source/provider is authorized by
		// a callback's ordinary local operation role. The first
		// ordinary callback ABI is generated actual pure Go only.
		if err:=r.checkCallbacks();err!=nil{return nil,err}
	}
	if outer!=nil&&inner!=nil{
		guard,local:=outer.guarded,inner.base.root
		f:=outer.owner().function
		if guard==nil||local==nil||f==nil||inner.owner().function!=f||
			outer.owner().symbol==inner.owner().symbol||outer.owner().variable==inner.owner().variable||
			p.Symbols[outer.owner().symbol].Type!=outer.base.pointerType||p.Symbols[inner.owner().symbol].Type!=inner.base.pointerType{
			return fail("same ordinary owner, distinct rooted nominal Places")
		}
		for _,loc:=range []typedIRManualLocalResourcePosition{
			{local.construct.block,local.construct.index},{local.construct.block,local.store},
			{local.retire.block,local.retire.receiverIndex},{local.retire.block,local.retire.index},{local.retire.block,local.retireStore},
		}{
			if !guard.live(loc.block,loc.index){return fail("inner independent acquisition/retirement outside outer successful lifetime")}
		}
		left,right:=map[typedIRManualResourceLocation]typedIRManualResourceForward{},map[typedIRManualResourceLocation]typedIRManualResourceForward{}
		for _,e:=range outer.base.forwards{if _,dup:=left[e.location];dup{return fail("duplicate outer borrowed sample at call")};left[e.location]=e}
		for _,e:=range inner.base.forwards{if _,dup:=right[e.location];dup{return fail("duplicate inner borrowed sample at call")};right[e.location]=e}
		for _,e:=range inner.base.forwards{
			a,ok:=left[e.location]
			if !ok{continue}
			if a.location.function==nil||a.location.function!=e.location.function||a.expression!=e.expression||
				a.from.function!=e.from.function||a.to.function!=e.to.function||a.from.symbol==e.from.symbol||a.to.symbol==e.to.symbol||
				a.from.variable==e.from.variable||a.to.variable==e.to.variable||a.argument==e.argument||a.sample==e.sample||
				a.place==e.place||a.loadIndex==e.loadIndex||!reflect.DeepEqual(a.instruction,e.instruction){
				return fail("distinct same-call positional resource samples")
			}
			out.shared=append(out.shared,typedIRManualDualResourceForward{e.location.function,a,e})
		}
	}
	return out,nil
}

func(r *typedIRManualOrdinaryResourceUseProof) revalidate()error{
	if r==nil||r.input==nil||r.input.use!=r{return fmt.Errorf("missing actual retained ordinary resource transaction")}
	latest,err:=prepareTypedIRManualOrdinaryResourceUseProof(r.program,r.bindings,r.planner,r.input)
	if err!=nil{return err}
	if !reflect.DeepEqual(latest.resources,r.resources)||!reflect.DeepEqual(latest.shared,r.shared){
		return fmt.Errorf("different actual retained ordinary local resource scope")
	}
	return nil
}
