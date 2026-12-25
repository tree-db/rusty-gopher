package compiler

// Transient byte-view borrow closure for actual Get results. The
// resource's owner backing and capacity are preserved by the separately
// selected provider. This proof rejects any retained slice alias/write
// or after-close access in the actual generated caller graph; it does
// not turn arbitrary Go slices or native calls into readonly resources.
import (
	"fmt"
	"go/ast"
	"go/types"
)

type typedIRManualResourceReadonlyBoundary func(f *IRFunction,block IRBlockID,index,argument int)(bool,error)

type typedIRManualResourceViewObservation struct {
	location typedIRManualResourceLocation
	argument int // -1 denotes an actual internal read/view/slot operation
	boundary bool
}
type typedIRManualResourceViews struct {
	values,slots,rangeStates int
	observations []typedIRManualResourceViewObservation
	carriers *typedIRManualResourceCarriers // explicit local record field, never default
	copyOut *typedIRManualResourceCopyOut // explicit proved no-growth spread append, never default
}
type typedIRManualResourceViewSlot struct{ function *IRFunction; symbol IRSymbolID }

func typedIRManualResourceByteSlice(t types.Type)bool{
	return t!=nil&&types.Identical(t,types.NewSlice(types.Typ[types.Uint8]))
}

func typedIRManualResourceViewSlotFor(p *IRProgram,f *IRFunction,id IRSymbolID)(typedIRManualResourceViewSlot,bool){
	var out typedIRManualResourceViewSlot
	if id==0||int(id)>=len(p.Symbols){return out,false}
	s:=p.Symbols[id]
	if s.ID!=id||s.Kind!=IRSymbolVar||s.Global||s.External||
		!typedIRManualResourceByteSlice(typedIRMethodSiteType(p,s.Type)){return out,false}
	for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Results,[]IRSymbolID{f.Receiver}}{
		for _,slot:=range group{if slot==id{return out,false}}
	}
	count:=0
	for _,group:=range [][]IRSymbolID{f.Params,f.Locals}{for _,slot:=range group{if slot==id{count++}}}
	return typedIRManualResourceViewSlot{f,id},count==1
}

func typedIRManualResourceViewPlace(p *IRProgram,f *IRFunction,id IRPlaceID)(typedIRManualResourceViewSlot,bool){
	var out typedIRManualResourceViewSlot
	if id==0||int(id)>=len(f.Places){return out,false}
	place:=f.Places[id]
	if place.ID!=id||place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
		place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||place.Type!=p.Symbols[place.Symbol].Type{return out,false}
	return typedIRManualResourceViewSlotFor(p,f,place.Symbol)
}

// Exact ordinary direct original local call (not a native or handwritten
// boundary). The actual checked byte parameter becomes part of the same
// whole-program borrow census. No function value/unknown callee inference.
func typedIRManualResourceLocalViewArgument(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction,
	block IRBlockID,index,argument int)(typedIRManualResourceViewSlot,bool,error){
	var out typedIRManualResourceViewSlot
	i:=f.Blocks[block].Instrs[index]
	if i.Op!=IRCall||i.Symbol==0||i.Callee!=0||i.Receiver!=IRReceiverNone{return out,false,nil}
	target:=p.Function(i.Symbol)
	if target==nil||target.ManualAdapter!=0{return out,false,nil}
	fail:=func()(typedIRManualResourceViewSlot,bool,error){return out,false,fmt.Errorf("unproved actual local readonly resource view forwarding")}
	inst:=b.Graph.Instance(i.Instance)
	if i.Instance==0||target.Instance!=i.Instance||target.Closure!=0||target.InitOwner||target.Receiver!=0||
		target.Decl==nil||target.Body!=target.Decl.Body||inst==nil||inst.External||inst.InitOwner||inst.Origin==nil||
		inst.Decl!=target.Decl||inst.Signature==nil||inst.Signature.Recv()!=nil||inst.Signature.Variadic()||len(inst.Args)!=0||
		b.functions[inst.ID]!=target.Symbol||p.Symbols[i.Symbol].Object!=inst.Origin||
		i.Ellipsis||i.Spread||i.Closure!=0||i.DeclaringReceiver!=0||len(i.FieldPath)!=0||
		len(i.Inputs)!=len(target.Params)||len(target.Params)!=inst.Signature.Params().Len()||
		argument<0||argument>=len(target.Params)||i.Span.File==0||int(i.Span.File)>=len(p.Files){return fail()}
	sig,ok:=typedIRExternalFunctionSignature(p,i.Type,inst.Signature)
	targetSig,targetOK:=typedIRExternalFunctionSignature(p,target.Signature,inst.Signature)
	if !ok||!targetOK||!typedIRManualSameTypeIDs(sig.Params,targetSig.Params)||
		!typedIRManualSameTypeIDs(sig.Results,targetSig.Results)||
		(len(i.Results)!=0&&len(i.Results)!=len(sig.Results)){return fail()}
	callPos:=typedIRStaticCallablePosition{block,index}
	for j,v:=range i.Inputs{
		def,_,ok:=typedIRManualResourceProducer(f,v)
		if !ok||f.Values[v].Type!=sig.Params[j]||
			!typedIRStaticCallableDominates(f,typedIRStaticCallablePosition{def.block,def.index},callPos){return fail()}
	}
	for j,v:=range i.Results{
		def,_,ok:=typedIRManualResourceProducer(f,v)
		if !ok||f.Values[v].Type!=sig.Results[j]||def.block!=block||def.index!=index{return fail()}
	}
	formal:=inst.Signature.Params().At(argument)
	slot,ok:=typedIRManualResourceViewSlotFor(p,target,target.Params[argument])
	if !ok||p.Symbols[slot.symbol].Object!=formal||!typedIRManualResourceByteSlice(formal.Type()){return fail()}
	file:=p.Files[i.Span.File]
	if file.ID!=i.Span.File||file.AST==nil||file.Source==nil||file.Package!=f.Package||p.fileIDs[file.AST]!=file.ID{return fail()}
	var expr *ast.CallExpr
	var caller *Package
	count:=0
	ast.Inspect(file.AST,func(n ast.Node)bool{
		x,ok:=n.(*ast.CallExpr)
		if ok&&p.SpanNode(x)==i.Span{
			q,owner:=typedIRMethodSiteSourceOwner(b,f,x)
			if q!=nil&&owner==b.Graph.Instance(f.Instance){expr,caller=x,q;count++}
		}
		return true
	})
	if count!=1||caller==nil||caller.Info==nil||caller!=p.SourcePackage(f.Package)||expr==nil||
		expr.Ellipsis.IsValid()||len(expr.Args)!=len(i.Inputs)||
		!typedIRManualResourceByteSlice(caller.Info.TypeOf(expr.Args[argument])){return fail()}
	ref,ok:=b.Graph.Resolve(f.Instance,expr.Fun)
	if !ok||ref.Kind!=typedIRDirectFunction||ref.Origin!=inst.Origin||ref.Instance!=inst.ID||ref.Closure!=0||ref.Selection!=nil||
		ref.ReceiverMode!=typedIRNoReceiver||ref.ReceiverBase!=nil||ref.ReceiverType!=nil||ref.DeclaredReceiver!=nil||
		len(ref.ReceiverPath)!=0||ref.Indirect||ref.DynamicInterface||
		ref.Signature==nil||!types.Identical(ref.Signature,inst.Signature){return fail()}
	return slot,true,nil
}

func (r *typedIRManualResourceUseProof) checkViews(boundary typedIRManualResourceReadonlyBoundary)(*typedIRManualResourceViews,error){
	p,b:=r.program,r.bindings
	values:=map[typedIRManualResourceValue]bool{}
	slots:=map[typedIRManualResourceViewSlot]bool{}
	states:=map[typedIRManualResourceValue]bool{}
	seed:=map[typedIRManualResourceLocation]bool{}
	for _,site:=range r.sites{
		if site.member.Spec.Role!="get"{continue}
		if len(site.instruction.Results)!=2{return nil,fmt.Errorf("different resource Get view result")}
		v:=site.instruction.Results[0]
		if !typedIRManualResourceByteSlice(typedIRMethodSiteValueType(p,site.function,v)){return nil,fmt.Errorf("different actual resource byte view")}
		values[typedIRManualResourceValue{site.function,v}]=true
		seed[typedIRManualResourceLocation{site.function,site.block,site.index}]=true
	}
	// Monotone closure over actual local typed slice slots/results and
	// known synchronous direct calls. Every unsupported consumer is
	// classified below after all possible same-backing aliases are known.
	for changed:=true;changed;{
		changed=false
		for _,f:=range p.Functions{
			for _,block:=range f.Blocks[1:]{
				for j,i:=range block.Instrs{
					switch i.Op{
					case IRStore:
						if len(i.Inputs)!=1||!values[typedIRManualResourceValue{f,i.Inputs[0]}]{continue}
						if len(i.Places)!=1{return nil,fmt.Errorf("different resource view Store")}
						slot,ok:=typedIRManualResourceViewPlace(p,f,i.Places[0])
						if !ok{return nil,fmt.Errorf("resource view escapes an ordinary local slice slot")}
						if !slots[slot]{slots[slot]=true;changed=true}
					case IRLoad:
						if len(i.Places)!=1{continue}
						slot,ok:=typedIRManualResourceViewPlace(p,f,i.Places[0])
						if !ok||!slots[slot]{continue}
						if len(i.Results)!=1||!typedIRManualResourceByteSlice(typedIRMethodSiteValueType(p,f,i.Results[0])){
							return nil,fmt.Errorf("different resource view Load")
						}
						key:=typedIRManualResourceValue{f,i.Results[0]}
						if !values[key]{values[key]=true;changed=true}
					case IRSliceView:
						if len(i.Inputs)==0||!values[typedIRManualResourceValue{f,i.Inputs[0]}]{continue}
						if len(i.Places)!=0||len(i.Results)!=1||
							!typedIRManualResourceByteSlice(typedIRMethodSiteValueType(p,f,i.Results[0])){
							return nil,fmt.Errorf("different derived resource byte slice")
						}
						key:=typedIRManualResourceValue{f,i.Results[0]}
						if !values[key]{values[key]=true;changed=true}
					case IRRangeInit:
						if len(i.Inputs)!=1||!values[typedIRManualResourceValue{f,i.Inputs[0]}]{continue}
						if len(i.Results)!=1||i.Type==0||int(i.Type)>=len(p.Types)||p.Types[i.Type].Kind!=IRTypeRangeState||
							!typedIRManualResourceByteSlice(typedIRMethodSiteType(p,p.Types[i.Type].RangeSource)){
							return nil,fmt.Errorf("different readonly resource slice range")
						}
						key:=typedIRManualResourceValue{f,i.Results[0]}
						if !states[key]{states[key]=true;changed=true}
					case IRCall:
						for a,v:=range i.Inputs{
							if !values[typedIRManualResourceValue{f,v}]{continue}
							slot,local,err:=typedIRManualResourceLocalViewArgument(p,b,f,block.ID,j,a)
							if err!=nil{return nil,err}
							if local&&!slots[slot]{slots[slot]=true;changed=true}
						}
					}
				}
			}
		}
	}
	var carriers *typedIRManualResourceCarriers
	switch r.source.spec.ViewCarrierMode{
	case "":
		// Existing scalar-only resource view proof.
	case typedIRManualResourceLocalRecordViewMode:
		var err error
		carriers,err=r.checkRecordCarriers(values,slots)
		if err!=nil{return nil,err}
	default:return nil,fmt.Errorf("unsupported explicit readonly resource view carrier mode")
	}
	copyOut,err:=prepareTypedIRManualResourceCopyOut(r)
	if err!=nil{return nil,err}
	out:=&typedIRManualResourceViews{values:len(values),slots:len(slots),rangeStates:len(states),carriers:carriers,copyOut:copyOut}
	root:=r.root
	owner:=root.open.function
	beforeOpen,_,err:=typedIRManualResourceReach(owner,[]IRBlockID{owner.Entry},root.open.block)
	if err!=nil{return nil,err}
	success,_,err:=typedIRManualResourceReach(owner,[]IRBlockID{root.successBlock},root.close.block)
	if err!=nil{return nil,err}
	after,_,err:=typedIRManualResourceReach(owner,owner.Blocks[root.close.block].Term.Targets,0)
	if err!=nil{return nil,err}
	errorPath,_,err:=typedIRManualResourceReach(owner,[]IRBlockID{root.errorBlock},0)
	if err!=nil{return nil,err}
	observe:=func(loc typedIRManualResourceLocation,arg int,bound bool)error{
		if loc.function==owner&&(!success[loc.block]||beforeOpen[loc.block]||after[loc.block]||errorPath[loc.block]||
			(loc.block==root.close.block&&loc.index>=root.close.index)){
			return fmt.Errorf("resource byte view used outside successful owner lifetime")
		}
		out.observations=append(out.observations,typedIRManualResourceViewObservation{loc,arg,bound})
		return nil
	}
	if carriers!=nil{
		for _,observation:=range carriers.observations{
			if err:=observe(observation.location,observation.argument,observation.boundary);err!=nil{return nil,err}
		}
	}
	produced:=map[typedIRManualResourceValue]int{}
	stateProduced:=map[typedIRManualResourceValue]int{}
	for _,f:=range p.Functions{
		// Borrowed local slice slots and byte-index Places may only be
		// read or have the local header assigned. No address, hidden
		// capture or derived element mutation is permitted.
		ownedPlaces:=map[IRPlaceID]bool{} // true = header slot; false = byte index
		for _,place:=range f.Places[1:]{
			if slot,ok:=typedIRManualResourceViewPlace(p,f,place.ID);ok&&slots[slot]{
				ownedPlaces[place.ID]=true;continue
			}
			if values[typedIRManualResourceValue{f,place.Base}]{
				if place.Kind!=IRPlaceIndex||place.Parent!=0||place.Index==0||
					!types.Identical(typedIRMethodSiteType(p,place.Type),types.Typ[types.Uint8]){
					return nil,fmt.Errorf("resource byte view projected into unsupported Place")
				}
				ownedPlaces[place.ID]=false
			}
			if values[typedIRManualResourceValue{f,place.Index}]||states[typedIRManualResourceValue{f,place.Base}]||
				states[typedIRManualResourceValue{f,place.Index}]{return nil,fmt.Errorf("resource view escapes into Place operands")}
			if _,ok:=ownedPlaces[place.Parent];ok{return nil,fmt.Errorf("resource view Place projected or addressed")}
		}
		for _,block:=range f.Blocks[1:]{
			for j,i:=range block.Instrs{
				loc:=typedIRManualResourceLocation{f,block.ID,j}
				if values[typedIRManualResourceValue{f,i.Callee}]||states[typedIRManualResourceValue{f,i.Callee}]{
					return nil,fmt.Errorf("resource byte view used as callable")
				}
				if i.Symbol!=0&&slots[typedIRManualResourceViewSlot{f,i.Symbol}]&&i.Op!=IRDeclare{
					return nil,fmt.Errorf("resource view storage escapes symbolic observation")
				}
				for _,id:=range i.Places{
					header,ok:=ownedPlaces[id]
					if !ok{continue}
					if i.Op!=IRLoad&&!(header&&i.Op==IRStore){
						return nil,fmt.Errorf("resource byte view mutation or address escape")
					}
					if err:=observe(loc,-1,false);err!=nil{return nil,err}
				}
				for a,v:=range i.Inputs{
					key:=typedIRManualResourceValue{f,v}
					if states[key]{
						if i.Op!=IRRangeNext||a!=0||len(i.Inputs)!=1{return nil,fmt.Errorf("resource slice iterator escapes readonly range")}
						for _,res:=range i.Results{if !typedIRManualValueType(typedIRMethodSiteValueType(p,f,res),map[types.Type]bool{}){
							return nil,fmt.Errorf("resource iterator exposes borrowed view")
						}}
						if err:=observe(loc,a,false);err!=nil{return nil,err}
						continue
					}
					if !values[key]{continue}
					switch i.Op{
					case IRStore:
						if a!=0||len(i.Inputs)!=1||len(i.Places)!=1||!ownedPlaces[i.Places[0]]{return nil,fmt.Errorf("resource view escapes into nonlocal storage")}
					case IRComposite:
						if carriers==nil||a!=0||carriers.composites[loc]!=v{
							return nil,fmt.Errorf("unsupported resource byte view consumer")
						}
					case IRSliceView,IRRangeInit,IRLen,IRCap,IRIsNil:
						if a!=0||i.Op!=IRSliceView&&len(i.Inputs)!=1{return nil,fmt.Errorf("unsupported resource view operand")}
					case IRCopy:
						// The destination is not itself a resource view or
						// any propagated alias from an actual Get. Copy-out
						// transfers bytes, not backing identity.
						if a!=1||len(i.Inputs)!=2||values[typedIRManualResourceValue{f,i.Inputs[0]}]{
							return nil,fmt.Errorf("resource view used as mutation destination")
						}
					case IRAppend:
						if copyOut==nil{return nil,fmt.Errorf("unsupported resource byte view consumer")}
						if err:=copyOut.add(r,f,block.ID,j,a,v,i,values,slots);err!=nil{return nil,err}
						// The proved append reads this suffix into the
						// independent destination backing. The result is
						// not a resource view. Observe the actual read
						// below, within the same owner lifetime.
					case IRCall:
						_,local,err:=typedIRManualResourceLocalViewArgument(p,b,f,block.ID,j,a)
						if err!=nil{return nil,err}
						if !local{
							if boundary==nil{return nil,fmt.Errorf("resource view reaches unproved native or manual readonly boundary")}
							ok,err:=boundary(f,block.ID,j,a)
							if err!=nil{return nil,err}
							if !ok{return nil,fmt.Errorf("unproved actual native/manual readonly resource argument")}
							for _,res:=range i.Results{
								if !typedIRManualValueType(typedIRMethodSiteValueType(p,f,res),map[types.Type]bool{}){
									return nil,fmt.Errorf("readonly resource boundary returns unproved owned result")
								}
							}
							if err:=observe(loc,a,true);err!=nil{return nil,err}
							continue
						}
					default:return nil,fmt.Errorf("unsupported resource byte view consumer")
					}
					if err:=observe(loc,a,false);err!=nil{return nil,err}
				}
				for _,v:=range i.Results{
					key:=typedIRManualResourceValue{f,v}
					if values[key]{
						if !seed[loc]&&i.Op!=IRLoad&&i.Op!=IRSliceView{return nil,fmt.Errorf("different actual resource byte view producer")}
						produced[key]++
						if err:=observe(loc,-1,false);err!=nil{return nil,err}
					}
					if states[key]{
						if i.Op!=IRRangeInit{return nil,fmt.Errorf("different resource range state producer")}
						stateProduced[key]++
					}
				}
			}
			for _,id:=range block.Term.Inputs{
				key:=typedIRManualResourceValue{f,id}
				if values[key]||states[key]{return nil,fmt.Errorf("resource view or iterator escapes normal control/return")}
			}
		}
	}
	for v:=range values{if produced[v]!=1{return nil,fmt.Errorf("incomplete actual resource byte view producer census")}}
	for v:=range states{if stateProduced[v]!=1{return nil,fmt.Errorf("incomplete actual resource byte range producer census")}}
	if copyOut!=nil&&len(copyOut.receipt.Sites)==0{
		return nil,fmt.Errorf("missing actual resource bounded spread append copy-out observation")
	}
	return out,nil
}
