package compiler

import (
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)

// Builtin slice diagnostics observe cap even when the program never calls
// cap explicitly. A local carrier's Rust shape is insufficient proof of
// descriptor capacity: e.g. runtime string-to-byte-slice allocation may
// round up in Go while the ordinary literal-backed conversion does not.
// This initial proof is per sampled descriptor, not a global ban on
// unrelated conversions. Only actual checked, closed same-frame origins
// participate; indirect/header aliases, unknown calls, unproved globals, captures,
// aggregate loads and unqualified growth remain unsupported.
type typedIRSliceDiagnosticCapacityProof struct {
	e irRustEmitter
	defs map[IRValueID]IRInstr
	counts map[IRValueID]int
	state map[IRValueID]uint8 // 1 visiting, 2 proved, 3 refused
	lengthState,scalarState map[IRValueID]uint8
 globalState map[IRSymbolID]uint8
}
func(e irRustEmitter) sliceDiagnosticCapacity(id IRValueID)bool{
	if e.p==nil||e.fn==nil||e.p.archiveSource!=nil||e.p.manualPlan!=nil||
		e.archiveLibrary!=nil||e.archiveRunnable!=nil||e.ordinaryResource!=nil||
		e.sharedPointers!=nil||e.fn.RangeDeferOwner!=0{return false}
	q:=newTypedIRSliceDiagnosticCapacityProof(e)
	if !q.value(id){return false}
	// A capacity-aware value can also affect branches, local/header
	// stores or a called frame without feeding the final bound SSA
	// directly. The current closed graph has no general scalar/control
	// dependence proof: conservatively reject any entered unproved
	// slice capacity (or length) observation, including the implicit
	// capacity read for slice-backed views and nonempty append, and
	// length checks when converting slices to arrays. An unrelated conversion
	// that never observes unproved capacity is not itself a refusal.
	for _,f:=range e.p.Functions{
		if f==nil{continue}
		owner:=e;owner.fn=f
		fq:=newTypedIRSliceDiagnosticCapacityProof(owner)
        fq.globalState=q.globalState
		for index,block:=range f.Blocks{
			if index==0{continue}
			for _,i:=range block.Instrs{
				// Reslicing a slice implicitly observes its physical
				// capacity even if the view itself is never printed.
				// In particular, an explicit high/max can legally
				// exceed len when Go's conversion allocated extra
				// capacity. With no general in-length bound proof,
				// require checked descriptor/bounds or the narrow
				// omitted-high/max length-only view proof below.
				// Fixed-array and string views do not read slice
				// descriptor capacity.
				if i.Op==IRSliceView{
					if len(i.Places)!=0{
						// The ordinary memory renderer admits a place-backed
						// slice view only for an actual fixed array place.
						// Refuse a changed or unknown representation here.
						if len(i.Places)!=1{return false}
						id:=i.Places[0];if id==0||int(id)>=len(f.Places){return false}
						x,err:=owner.base(f.Places[id].Type)
						if err!=nil||x.Kind!=IRTypeArray{return false}
						continue
					}
					if len(i.Inputs)==0{return false}
					ty,err:=owner.valueType(i.Inputs[0]);if err!=nil{return false}
					x,err:=owner.base(ty);if err!=nil{return false}
					if x.Kind==IRTypeSlice{
						if f.RangeDeferOwner!=0||len(i.Results)!=1||
							!fq.value(i.Results[0])&&!fq.lengthValue(i.Results[0]){return false}
					}
					continue
				}
				// A slice-to-array value/pointer conversion implicitly
				// checks the source length before a fixed-array view can
				// exist. Its resulting capacity is known from N, but
				// that alone does not prove equal conversion behavior.
				if i.Op==IRConvert&&len(i.Inputs)==1{
					from,err:=owner.valueType(i.Inputs[0]);if err!=nil{return false}
					source,err:=owner.base(from);if err!=nil{return false}
					if source.Kind==IRTypeSlice{
						target,err:=owner.base(i.Type);if err!=nil{return false}
						array:=target.Kind==IRTypeArray
						if target.Kind==IRTypePointer{
							elem,err:=owner.base(target.Elem);if err!=nil{return false}
							array=elem.Kind==IRTypeArray
						}
						if array&&(f.RangeDeferOwner!=0||!fq.lengthValue(i.Inputs[0])){return false}
					}
				}
				// Nonempty append implicitly observes capacity to choose
				// backing reuse versus growth. Even an unrelated append
				// can alter aliases before an independent diagnostic.
				// Keep the existing ordinary growth-profile gate, and
				// additionally require the source descriptor capacity.
				if i.Op==IRAppend{
					if len(i.Inputs)==0{return false}
					if !i.Spread&&len(i.Inputs)==1{continue}
					if f.RangeDeferOwner!=0||!fq.value(i.Inputs[0]){return false}
					continue
				}
				if (i.Op!=IRCap&&i.Op!=IRLen)||len(i.Inputs)!=1{continue}
				ty,err:=owner.valueType(i.Inputs[0]);if err!=nil{return false}
				b,err:=owner.base(ty);if err!=nil{return false}
				if b.Kind!=IRTypeSlice{continue}
				if f.RangeDeferOwner!=0{return false}
				if i.Op==IRCap&&!fq.value(i.Inputs[0])||i.Op==IRLen&&!fq.lengthValue(i.Inputs[0]){return false}
			}
		}
	}
	return true
}
func newTypedIRSliceDiagnosticCapacityProof(e irRustEmitter)*typedIRSliceDiagnosticCapacityProof{
	q:=&typedIRSliceDiagnosticCapacityProof{e:e,defs:map[IRValueID]IRInstr{},counts:map[IRValueID]int{},state:map[IRValueID]uint8{},lengthState:map[IRValueID]uint8{},scalarState:map[IRValueID]uint8{},globalState:map[IRSymbolID]uint8{}}
	for index,block:=range e.fn.Blocks{
		if index==0{continue}
		for _,i:=range block.Instrs{
			for _,v:=range i.Results{
				q.defs[v]=i
				q.counts[v]++
			}
		}
	}
	return q
}
func(q *typedIRSliceDiagnosticCapacityProof) value(id IRValueID)bool{
	switch q.state[id]{case 2:return true;case 1,3:return false}
	q.state[id]=1
	ok:=q.prove(id)
	if ok{q.state[id]=2}else{q.state[id]=3}
	return ok
}
func(q *typedIRSliceDiagnosticCapacityProof) prove(id IRValueID)bool{
	e:=q.e
	ty,err:=e.valueType(id);if err!=nil||q.counts[id]!=1{return false}
	i:=q.defs[id]
	if i.Type!=ty||len(i.Results)!=1||i.Results[0]!=id{return false}
	base,err:=e.base(ty);if err!=nil||base.Kind!=IRTypeSlice{return false}
	// The ordinary memory renderer still verifies every operation's
	// detailed checked types, bounds, extent and physical representation.
	switch i.Op{
	case IRZero:
		return len(i.Inputs)==0&&len(i.Places)==0&&i.Symbol==0&&i.Callee==0
	case IRMake:
		symbol,err:=e.symbolRow(i.Symbol)
		return err==nil&&symbol.Kind==IRSymbolBuiltin&&symbol.Object==types.Universe.Lookup("make")&&
			len(i.Places)==0&&(len(i.Inputs)==1||len(i.Inputs)==2)&&q.bounds(i.Inputs)
	case IRComposite:
		return len(i.Places)==0&&i.Index>=0&&len(i.CompositeKeys)==len(i.Inputs)
	case IRLoad:
		return len(i.Inputs)==0&&len(i.Places)==1&&q.descriptorSlot(i.Places[0],ty,0)
	case IRSliceView:
		if i.BoundMask&^7!=0||i.BoundMask&4!=0&&i.BoundMask&2==0{return false}
		boundCount:=0
		for bit:=uint8(1);bit<=4;bit<<=1{if i.BoundMask&bit!=0{boundCount++}}
		if len(i.Places)==1{
			place:=i.Places[0]
			if place==0||int(place)>=len(e.fn.Places)||len(i.Inputs)!=boundCount||!q.bounds(i.Inputs){return false}
			// A checked addressable fixed array (including an actual
			// fixed-array pointer projection) has capacity from N,
			// independently of any original slice descriptor cap.
			return q.fixedArray(e.fn.Places[place].Type,base.Elem)
		}
		if len(i.Places)!=0||len(i.Inputs)!=boundCount+1||!q.bounds(i.Inputs[1:]){return false}
		from,err:=e.valueType(i.Inputs[0]);if err!=nil{return false}
		ptr,err:=e.base(from);if err!=nil{return false}
		if ptr.Kind==IRTypePointer{
			// The current lowerer samples an array pointer as an input,
			// rather than placing it in Places. The actual checked
			// pointer element still fixes N for the memory view.
			row,err:=e.typ(from);if err!=nil||row.Go==nil{return false}
			gp,ok:=types.Unalias(row.Go).Underlying().(*types.Pointer)
			elem,err:=e.typ(ptr.Elem)
			return ok&&err==nil&&elem.Go!=nil&&types.Identical(gp.Elem(),elem.Go)&&q.fixedArray(ptr.Elem,base.Elem)
		}
		return q.sameSlice(i.Inputs[0],ty)&&q.value(i.Inputs[0])
	case IRConvert:
		if len(i.Places)!=0||len(i.Inputs)!=1||!q.sameSlice(i.Inputs[0],ty){return false}
		from,err:=e.valueType(i.Inputs[0]);if err!=nil{return false}
		a,err:=e.typ(from);if err!=nil||a.Go==nil{return false}
		b,err:=e.typ(ty);if err!=nil||b.Go==nil||!types.ConvertibleTo(a.Go,b.Go){return false}
		return q.value(i.Inputs[0])
	case IRAppend:
		// No-element append is an exact descriptor copy. Growth,
		// including capacity-blind/private profiles, requires its own
		// observable-cap theorem before entering diagnostic printing.
		return !i.Spread&&len(i.Inputs)==1&&len(i.Places)==0&&q.sameSlice(i.Inputs[0],ty)&&q.value(i.Inputs[0])
	default:
		return false
	}
}
func(q *typedIRSliceDiagnosticCapacityProof) fixedArray(at,element IRTypeID)bool{
	e:=q.e
	arr,err:=e.base(at);if err!=nil||arr.Kind!=IRTypeArray||arr.Len<0||arr.Elem!=element{return false}
	row,err:=e.typ(at);if err!=nil||row.Go==nil{return false}
	ga,ok:=types.Unalias(row.Go).Underlying().(*types.Array)
	elem,err:=e.typ(arr.Elem)
	return ok&&err==nil&&elem.Go!=nil&&ga.Len()==arr.Len&&types.Identical(ga.Elem(),elem.Go)
}
func(q *typedIRSliceDiagnosticCapacityProof) sameSlice(id IRValueID,ty IRTypeID)bool{
	e:=q.e
	from,err:=e.valueType(id);if err!=nil{return false}
	a,err:=e.base(from);if err!=nil||a.Kind!=IRTypeSlice{return false}
	b,err:=e.base(ty);if err!=nil||b.Kind!=IRTypeSlice||a.Elem!=b.Elem{return false}
	ar,err:=e.rustType(from);if err!=nil{return false}
	br,err:=e.rustType(ty);return err==nil&&ar==br
}
// The first global descriptor cut is a checked constant-size make in the
// ordinary package initializer and a complete immutable-header census.
// This proves equal descriptor capacity, not ownership of the elements or
// validity of later slice bounds. Scalar global bounds remain unsupported.
func(q *typedIRSliceDiagnosticCapacityProof) descriptorSlot(id IRPlaceID,ty IRTypeID,mode uint8)bool{
 e:=q.e
 if id==0||int(id)>=len(e.fn.Places){return false}
 x:=e.fn.Places[id]
 sym,err:=e.symbolRow(x.Symbol)
 if err!=nil||!sym.Global{return q.localSlot(id,ty,mode)}
 if mode>1||!typedIRDiagnosticGlobalHeaderPlace(x,sym.ID,ty)||sym.Type!=ty||
    sym.Kind!=IRSymbolVar||sym.External||e.fn.Package!=sym.Package{return false}
 if q.globalState==nil{q.globalState=map[IRSymbolID]uint8{}}
 switch q.globalState[sym.ID]{case 2:return true;case 1,3:return false}
 q.globalState[sym.ID]=1
 ok:=q.globalDescriptor(sym,ty)
 if ok{q.globalState[sym.ID]=2}else{q.globalState[sym.ID]=3}
 return ok
}
func typedIRDiagnosticGlobalHeaderPlace(x IRPlace,sym IRSymbolID,ty IRTypeID)bool{
 return x.Kind==IRPlaceSymbol&&x.Symbol==sym&&x.Type==ty&&x.Parent==0&&x.Base==0&&x.Index==0&&len(x.Field)==0
}
// A checked synthetic initializer pair must execute on every normal
// startup completion path, not merely occur in an ordered block. The
// actual original checker InitOrder/make/unique store proof is separate.
// This bounded acyclic CFG handles checked short-circuit joins while
// rejecting unreachable pairs, bypass returns and any reentry.
func typedIRDiagnosticInitializerGuaranteedPair(f *IRFunction,block IRBlockID,makeIndex,storeIndex int)bool{
 if f==nil||!f.InitOwner||f.Entry==0||int(f.Entry)>=len(f.Blocks)||block==0||int(block)>=len(f.Blocks)||len(f.Blocks)>4096||
    f.Blocks[block].ID!=block||makeIndex<0||makeIndex>=storeIndex||storeIndex>=len(f.Blocks[block].Instrs){return false}
 makeOp,store:=f.Blocks[block].Instrs[makeIndex],f.Blocks[block].Instrs[storeIndex]
 if makeOp.Op!=IRMake||store.Op!=IRStore||len(makeOp.Results)!=1||len(store.Inputs)!=1||
    makeOp.Results[0]!=store.Inputs[0]{return false}
 type state struct{id IRBlockID;passed bool}
 active:=map[IRBlockID]bool{}
 done:=map[state]bool{}
 reachedPair,returned:=false,false
 var walk func(IRBlockID,bool)bool
 walk=func(id IRBlockID,passed bool)bool{
    if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id||active[id]{return false}
    if id==block{if passed{return false};passed=true;reachedPair=true}
    key:=state{id,passed}
    if done[key]{return true}
    active[id]=true
    term:=f.Blocks[id].Term
    if term.UseResultSlots{return false}
    switch term.Kind{
    case IRReturn:
        if len(term.Inputs)!=0||len(term.Targets)!=0||!passed{return false}
        returned=true
    case IRJump:
        if len(term.Inputs)!=0||len(term.Targets)!=1||!walk(term.Targets[0],passed){return false}
    case IRBranch:
        if len(term.Inputs)!=1||len(term.Targets)!=2{return false}
        for _,target:=range term.Targets{if !walk(target,passed){return false}}
    default:return false
    }
    delete(active,id);done[key]=true
    return true
 }
 return walk(f.Entry,false)&&reachedPair&&returned
}

func(q *typedIRSliceDiagnosticCapacityProof) globalDescriptor(sym IRSymbol,ty IRTypeID)bool{
 e,p:=q.e,q.e.p
 if sym.Package==0||int(sym.Package)>=len(p.Packages){return false}
 pkg:=p.Packages[sym.Package]
 src:=p.SourcePackage(sym.Package)
 object,ok:=sym.Object.(*types.Var)
 row,err:=e.typ(ty)
 base,berr:=e.base(ty)
 if !ok||object==nil||src==nil||src.Info==nil||src.Type==nil||object.Pkg()!=src.Type||
    src.Type.Scope().Lookup(object.Name())!=object||p.symbolIDs[object]!=sym.ID||
    err!=nil||row.Go==nil||!types.Identical(row.Go,object.Type())||berr!=nil||base.Kind!=IRTypeSlice{return false}
 count:=0
 for _,id:=range pkg.Globals{if id==sym.ID{count++}}
 if count!=1{return false}
 count=0
 for _,id:=range p.InitPackages{if id==sym.Package{count++}}
 if count!=1{return false}
 initfn:=p.Function(pkg.InitFunction)
 if initfn==nil||!initfn.InitOwner||initfn.Package!=sym.Package{return false}
 // Join the exact original checker InitOrder to the IR package's
 // initializer roster. No lexical initializer guess or source name match.
 if len(pkg.InitOrder)!=len(src.Info.InitOrder){return false}
 var init *types.Initializer
 for i,r:=range src.Info.InitOrder{
    if r==nil||r!=pkg.InitOrder[i]||r.Rhs==nil{return false}
    for _,v:=range r.Lhs{if v==object{
        if init!=nil||len(r.Lhs)!=1{return false};init=r
    }}
 }
 if init==nil{return false}
 call,ok:=init.Rhs.(*ast.CallExpr)
 if !ok||call.Ellipsis.IsValid()||(len(call.Args)!=2&&len(call.Args)!=3){return false}
 name,ok:=ast.Unparen(call.Fun).(*ast.Ident)
 if !ok||src.Info.Uses[name]!=types.Universe.Lookup("make"){return false}
 tv,ok:=src.Info.Types[call.Args[0]]
 if !ok||!tv.IsType()||tv.Type==nil||!types.Identical(tv.Type,object.Type())||
    !types.Identical(src.Info.TypeOf(call),object.Type()){return false}
 bounds:=make([]constant.Value,0,2)
 for _,arg:=range call.Args[1:]{
    v:=src.Info.Types[arg].Value
    if v==nil||v.Kind()!=constant.Int||constant.Sign(v)<0{return false}
    bounds=append(bounds,v)
 }
 if len(bounds)==2&&constant.Compare(bounds[1],token.LSS,bounds[0]){return false}
 span:=p.SpanNode(call)
 if span.File==0||span.End<=span.Start{return false}
 // Complete source use inventory, including unentered declarations:
 // absent/foreign/ambiguous physical counterparts conservatively refuse.
 uses:=map[IRSpan]bool{}
 for _,owner:=range p.Packages{
    if owner.Source==nil||owner.Source.Info==nil{continue}
    for id,o:=range owner.Source.Info.Uses{
        if o!=object{continue}
        sp:=p.SpanNode(id)
        if owner.ID!=sym.Package||sp.File==0||sp.End<=sp.Start||uses[sp]{return false}
        uses[sp]=true
    }
 }
 var store IRInstr
 var storeBlock IRBlockID
 storeIndex:=-1
 stores:=0
 for _,f:=range p.Functions{
    if f==nil{continue}
    if f.Receiver==sym.ID{return false}
    for _,set:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{
        for _,id:=range set{if id==sym.ID{return false}}
    }
    roots:=map[IRPlaceID]bool{}
    for j,x:=range f.Places{
        if j==0||x.Symbol!=sym.ID{continue}
        if !typedIRDiagnosticGlobalHeaderPlace(x,sym.ID,ty)||x.ID!=IRPlaceID(j)||f.Package!=sym.Package{return false}
        roots[x.ID]=true
    }
    for j,x:=range f.Places{if j!=0&&roots[x.Parent]{return false}}
    seen:=map[IRPlaceID]bool{}
    for _,block:=range f.Blocks[1:]{for oi,op:=range block.Instrs{
        switch op.Op{case IRGo,IRGoMethod,IRGoClosure,IRGoIndirect:return false}
        if op.Symbol==sym.ID{return false}
        for _,id:=range op.Places{
            if !roots[id]{continue}
            if len(op.Places)!=1||seen[id]{return false}
            seen[id]=true
            x:=f.Places[id]
            switch op.Op{
            case IRStore:
                if f!=initfn||op.Span!=span||x.Span!=span||len(op.Inputs)!=1||len(op.Results)!=0{return false}
                stores++;store=op;storeBlock=block.ID;storeIndex=oi
            case IRLoad:
                if f.InitOwner||f.Closure!=0||f.Receiver!=0||f.Decl==nil||f.Decl.Body==nil||f.Body!=nil&&f.Body!=f.Decl.Body||
                    op.Span!=x.Span||!uses[op.Span]||len(op.Inputs)!=0||len(op.Results)!=1||op.Type!=ty{return false}
                body:=p.SpanNode(f.Decl.Body)
                if body.File!=op.Span.File||op.Span.Start<body.Start||op.Span.End>body.End{return false}
                if op.Results[0]==0||int(op.Results[0])>=len(f.Values)||f.Values[op.Results[0]].Type!=ty{return false}
                delete(uses,op.Span)
            default:return false
            }
        }
    }}
    if len(seen)!=len(roots){return false}
 }
 if stores!=1||len(uses)!=0||storeBlock==0||int(storeBlock)>=len(initfn.Blocks)||storeIndex<0||storeIndex>=len(initfn.Blocks[storeBlock].Instrs){return false}
 owner:=e;owner.fn=initfn
 iq:=newTypedIRSliceDiagnosticCapacityProof(owner)
 iq.globalState=q.globalState
 v:=store.Inputs[0]
 makeOp:=iq.defs[v]
 if iq.counts[v]!=1||makeOp.Op!=IRMake||makeOp.Span!=span||makeOp.Type!=ty||
    len(makeOp.Inputs)!=len(bounds)||len(makeOp.Results)!=1||makeOp.Results[0]!=v{return false}
 makeIndex:=-1
 constIndices:=map[IRValueID]int{}
 for k,op:=range initfn.Blocks[storeBlock].Instrs[:storeIndex]{
    if op.Op==IRMake&&len(op.Results)==1&&op.Results[0]==v{makeIndex=k}
    if op.Op==IRConst&&len(op.Results)==1{constIndices[op.Results[0]]=k}
 }
 if !typedIRDiagnosticInitializerGuaranteedPair(initfn,storeBlock,makeIndex,storeIndex){return false}
 previous:=-1
 for j,id:=range makeOp.Inputs{
    k,ok:=constIndices[id];if !ok||k<=previous||k>=makeIndex{return false};previous=k
    c:=iq.defs[id]
    if iq.counts[id]!=1||c.Op!=IRConst||c.Span!=p.SpanNode(call.Args[j+1])||
        c.Constant==nil||c.Constant.Kind()!=constant.Int||!constant.Compare(c.Constant,token.EQL,bounds[j]){return false}
 }
 return iq.value(v)
}

func(q *typedIRSliceDiagnosticCapacityProof) localSlot(place IRPlaceID,ty IRTypeID,mode uint8)bool{
	e:=q.e
	if place==0||int(place)>=len(e.fn.Places){return false}
	p:=e.fn.Places[place]
	if p.Kind!=IRPlaceSymbol||p.Type!=ty||p.Symbol==0||p.Parent!=0||p.Base!=0||p.Index!=0||len(p.Field)!=0{return false}
	sym,err:=e.symbolRow(p.Symbol);if err!=nil||sym.Type!=ty||sym.Global||sym.External{return false}
	local:=false
	for _,v:=range e.fn.Locals{if v==p.Symbol{if local{return false};local=true}}
	if !local||e.fn.Receiver==p.Symbol{return false}
	for _,set:=range [][]IRSymbolID{e.fn.Params,e.fn.Results,e.fn.Captures,e.fn.CapturedCells}{
		for _,v:=range set{if v==p.Symbol{return false}}
	}
	// Capture ownership may be recorded on the entered child rather
	// than only on this source frame. Refuse every foreign reference
	// to the same physical header slot before trusting local stores.
	for _,other:=range e.p.Functions{
		if other==nil||other==e.fn{continue}
		for _,set:=range [][]IRSymbolID{other.Captures,other.CapturedCells}{
			for _,v:=range set{if v==p.Symbol{return false}}
		}
		for index,place:=range other.Places{
			if index==0{continue}
			if place.Kind==IRPlaceSymbol&&place.Symbol==p.Symbol{return false}
		}
		for index,block:=range other.Blocks{
			if index==0{continue}
			for _,i:=range block.Instrs{if i.Symbol==p.Symbol{return false}}
		}
	}
	decls,stores:=0,0
	// Every actual direct header-slot store is checked, not merely
	// the last lexical write. An address or any other direct effect
	// on this slot would invalidate that census. Element places of
	// this primitive slice are not descriptor-header aliases.
	for _,block:=range e.fn.Blocks[1:]{
		for _,i:=range block.Instrs{
			if i.Symbol==p.Symbol{
				if i.Op!=IRDeclare||i.Type!=ty||len(i.Inputs)!=0||len(i.Results)!=0||len(i.Places)!=0{return false}
				decls++
			}
			for _,id:=range i.Places{
				if id==0||int(id)>=len(e.fn.Places){return false}
				x:=e.fn.Places[id]
				if x.Kind!=IRPlaceSymbol||x.Symbol!=p.Symbol{continue}
				if x.Type!=ty||x.Parent!=0||x.Base!=0||x.Index!=0||len(x.Field)!=0||len(i.Places)!=1{return false}
				switch i.Op{
				case IRLoad:
					if len(i.Inputs)!=0||len(i.Results)!=1{return false}
				case IRStore:
					if len(i.Inputs)!=1||len(i.Results)!=0{return false}
					switch mode{
					case 0:
						if !q.sameSlice(i.Inputs[0],ty)||!q.value(i.Inputs[0]){return false}
					case 1:
						if !q.sameSlice(i.Inputs[0],ty)||!q.lengthValue(i.Inputs[0]){return false}
					case 2:
						t,err:=e.valueType(i.Inputs[0]);if err!=nil||t!=ty||!q.scalarValue(i.Inputs[0]){return false}
					default:return false
					}
					stores++
				default:
					return false
				}
			}
		}
	}
	return decls==1&&stores>0
}

// Integer bounds require actual producer provenance, not just an IR type.
// Cycles, opaque values, global/parameter/header aliases and unsupported
// computations are refused by the same closed local store census.
func(q *typedIRSliceDiagnosticCapacityProof) bounds(ids []IRValueID)bool{
	for _,id:=range ids{if !q.scalarValue(id){return false}}
	return true
}
func(q *typedIRSliceDiagnosticCapacityProof) scalarValue(id IRValueID)bool{
	switch q.scalarState[id]{case 2:return true;case 1,3:return false}
	q.scalarState[id]=1
	ok:=q.scalarProve(id)
	if ok{q.scalarState[id]=2}else{q.scalarState[id]=3}
	return ok
}
func(q *typedIRSliceDiagnosticCapacityProof) scalarProve(id IRValueID)bool{
	e:=q.e
	ty,err:=e.valueType(id);if err!=nil||q.counts[id]!=1{return false}
	base,err:=e.base(ty)
	if err!=nil||base.Kind!=IRTypeBasic||base.Basic==types.Uintptr||!e.isInteger(ty){return false}
	i:=q.defs[id];if i.Type!=ty||len(i.Results)!=1||i.Results[0]!=id{return false}
	switch i.Op{
	case IRConst:
		return len(i.Inputs)==0&&len(i.Places)==0&&i.Constant!=nil&&i.Constant.Kind()==constant.Int
	case IRZero:
		return len(i.Inputs)==0&&len(i.Places)==0&&i.Symbol==0
	case IRLoad:
		return len(i.Inputs)==0&&len(i.Places)==1&&q.localSlot(i.Places[0],ty,2)
	case IRConvert:
		if len(i.Places)!=0||len(i.Inputs)!=1||!q.scalarValue(i.Inputs[0]){return false}
		from,err:=e.valueType(i.Inputs[0]);if err!=nil{return false}
		a,err:=e.typ(from);if err!=nil||a.Go==nil{return false}
		b,err:=e.typ(ty);return err==nil&&b.Go!=nil&&types.ConvertibleTo(a.Go,b.Go)
	case IRUnary:
		if len(i.Inputs)!=1||len(i.Places)!=0{return false}
		switch i.Token{case token.ADD,token.SUB,token.XOR:return q.bounds(i.Inputs)}
	case IRBinary:
		if len(i.Inputs)!=2||len(i.Places)!=0{return false}
		switch i.Token{
		case token.ADD,token.SUB,token.MUL,token.AND,token.OR,token.XOR,token.AND_NOT:
			return q.bounds(i.Inputs)
		}
	case IRLen,IRCap:
		if len(i.Inputs)!=1||len(i.Places)!=0{return false}
		from,err:=e.valueType(i.Inputs[0]);if err!=nil{return false}
		x,err:=e.base(from);if err!=nil{return false}
		if x.Kind==IRTypeSlice{
			if i.Op==IRCap{return q.value(i.Inputs[0])}
			return q.lengthValue(i.Inputs[0])
		}
		if x.Kind==IRTypeArray{return q.fixedArray(from,x.Elem)}
		if x.Kind==IRTypePointer{
			arr,err:=e.base(x.Elem);if err!=nil||arr.Kind!=IRTypeArray{return false}
			row,err:=e.typ(from);if err!=nil||row.Go==nil{return false}
			p,ok:=types.Unalias(row.Go).Underlying().(*types.Pointer)
			elem,err:=e.typ(x.Elem)
			return ok&&err==nil&&elem.Go!=nil&&types.Identical(p.Elem(),elem.Go)&&q.fixedArray(x.Elem,arr.Elem)
		}
		if i.Op==IRLen&&e.isString(from){
			// The admitted string representation is the existing exact
			// Go byte string. Unproved observed cap/len dependencies
			// in the entered graph have already been fenced separately.
			rt,err:=e.rustType(from);return err==nil&&rt=="Vec<u8>"
		}
	}
	return false
}
// Some descriptor origins lack an observable-cap proof but preserve
// length exactly (notably ordinary runtime string -> []byte). Do not
// turn an unrelated len-only use of that conversion into a refusal.
func(q *typedIRSliceDiagnosticCapacityProof) lengthValue(id IRValueID)bool{
	if q.value(id){return true}
	switch q.lengthState[id]{case 2:return true;case 1,3:return false}
	q.lengthState[id]=1
	ok:=q.lengthProve(id)
	if ok{q.lengthState[id]=2}else{q.lengthState[id]=3}
	return ok
}
func(q *typedIRSliceDiagnosticCapacityProof) lengthProve(id IRValueID)bool{
	e:=q.e
	ty,err:=e.valueType(id);if err!=nil||q.counts[id]!=1{return false}
	x,err:=e.base(ty);if err!=nil||x.Kind!=IRTypeSlice{return false}
	i:=q.defs[id];if i.Type!=ty||len(i.Results)!=1||i.Results[0]!=id{return false}
	switch i.Op{
	case IRLoad:
		return len(i.Inputs)==0&&len(i.Places)==1&&q.descriptorSlot(i.Places[0],ty,1)
	case IRSliceView:
		// With both high and max omitted, Go and Rust use the
		// original len as high. A proved equal low therefore
		// yields equal valid result length and identical len-based
		// bounds even if the inherited result cap can differ.
		// This is deliberately not a capacity proof: printing the
		// view, explicit capacity reads, explicit high/max reslices,
		// and nonempty append remain subject to value().
		if len(i.Places)!=0||i.BoundMask&^1!=0{return false}
		want:=1;if i.BoundMask&1!=0{want++}
		return len(i.Inputs)==want&&q.sameSlice(i.Inputs[0],ty)&&
			q.bounds(i.Inputs[1:])&&q.lengthValue(i.Inputs[0])
	case IRConvert:
		if len(i.Inputs)!=1||len(i.Places)!=0{return false}
		from,err:=e.valueType(i.Inputs[0]);if err!=nil{return false}
		a,err:=e.base(from);if err!=nil{return false}
		if a.Kind==IRTypeSlice{return q.sameSlice(i.Inputs[0],ty)&&q.lengthValue(i.Inputs[0])}
		// Existing ordinary string -> byte slice renderer copies
		// the byte sequence. The length, unlike allocation-rounded
		// capacity, exactly equals the source string byte count.
		if a.Kind==IRTypeBasic&&a.Basic==types.String&&e.memoryByteType(x.Elem){
			rt,err:=e.rustType(from);return err==nil&&rt=="Vec<u8>"
		}
	case IRAppend:
		return !i.Spread&&len(i.Inputs)==1&&len(i.Places)==0&&q.sameSlice(i.Inputs[0],ty)&&q.lengthValue(i.Inputs[0])
	}
	return false
}
