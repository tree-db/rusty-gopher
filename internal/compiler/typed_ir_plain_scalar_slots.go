package compiler

import "go/types"

// The first stack-slot path is intentionally independent of the immediate
// slice-read runtime variant: no runtime asset changes or new permissions.
// Only the complete actual ordinary serial stock-free command may select it.
func typedIRPlainScalarCommand(e irRustEmitter) bool {
	p := e.p
	if p == nil || p.Compiler == nil || p.Entry == 0 || len(p.Packages) < 2 || e.readableLocals ||
		p.readableModulePlan != nil || p.archiveSource != nil || p.pureSDKDiagnostic != nil ||
		p.TestingPackage != nil || p.TestingType != nil || len(p.TestRoots) != 0 ||
		p.manualPlan != nil || p.externalPlan != nil || p.externalManualProvider != nil ||
		p.externalValueStartup != nil || p.externalValueEmission != nil || len(p.externalManualEmissions) != 0 ||
		p.dependencyCapsuleInput != nil || p.dependencyCapsuleProgram != nil || p.capsuleProgress != nil ||
		p.ownedV7 != nil || p.archiveDisposableTerminal != nil || p.archiveStartupPreview != nil ||
		p.manualResourcePlan != nil || p.manualOrdinaryResources != nil || p.manualLocalResourcePlan != nil ||
		p.manualLocalResourceSource != nil || len(p.manualBodies) != 0 || len(p.manualInitializers) != 0 ||
		p.manualUnsafeRegions != nil || p.selectedSourceDispositions != nil || p.selectedSourceModules != nil || p.selectedSourceUse != nil ||
		p.localSourceDisposition != nil || p.selectedSubsetUse != nil || p.selectedSubsetEndian != nil ||
		p.privateInitializerPartition != nil || p.privateBoundedValueAppend != nil ||
		p.privateBoundedValueAppendPhases != nil || p.boundedSpreadAppend != nil ||
		e.sharedPointers != nil || e.frozenArrays != nil || e.sharedScalarArrays != nil ||
		e.recoverPlan != nil || e.negativeShift != nil || e.fmtRecovery != nil ||
		e.recursiveSlices != nil || e.recursiveCallables != nil || e.complexScalars ||
		e.ordinaryResource != nil {
		return false
	}
	for _, pkg := range p.Packages[1:] {
		if pkg.Source == nil || pkg.Source.Type == nil {
			return false
		}
		for _, dep := range pkg.Source.Type.Imports() {
			if p.packageIDs[dep] == 0 {
				return false
			}
		}
	}
	// The first variant is serial. Also reject real channel/thread ops
	// even when they require no shared-pointer runtime transaction.
	for _, f := range p.Functions {
		if f == nil { return false }
		for _, block := range f.Blocks {
			for _, i := range block.Instrs {
				switch i.Op {
				case IRGo, IRGoMethod, IRGoClosure, IRGoIndirect, IRChanSend, IRChanRecv,
					IRSelectReady, IRSelectChoose, IRSelectDeadlock, IRSelectCommit:
					return false
				}
			}
		}
	}
	return true
}

// One actual function's scalar symbol places. No value or pointer is
// rewritten; only the storage representation of proven unaddressed slots.
type typedIRPlainScalarSlots struct {
	program *IRProgram
	owner *IRFunction
	slots map[IRSymbolID]bool
}

func (s *typedIRPlainScalarSlots) owns(p *IRProgram, f *IRFunction, id IRSymbolID) bool {
	return s != nil && s.program == p && s.owner == f && s.slots[id]
}

func prepareTypedIRPlainScalarSlots(e irRustEmitter) *typedIRPlainScalarSlots {
	p,f:=e.p,e.fn
	if !e.plainScalarEnabled||p==nil||f==nil||p.Function(f.Symbol)!=f||
		f.InitOwner||f.Closure!=0||f.Decl==nil||f.Body==nil||f.Instance==0||
		f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||
		len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Blocks)<2||
		e.sharedPointers!=nil||e.ordinaryRegion||e.recoverPlan!=nil||
		e.functionHasDefer()||!e.memoryUsesPlaces(){
		return nil
	}
	// Generic concrete frames have independent physical source/slot
	// ownership witnesses. Keep their exact ordinary storage spelling;
	// a concrete scalar type alone is not permission to reinterpret the
	// generic instance's slot. Bind the real final checked graph, not a
	// synthesized origin or a textual specialization name.
	q:=e.interfaces
	if q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||
		q.familyBindings.Program!=p||q.familyBindings.Graph==nil{
		return nil
	}
	b:=q.familyBindings
	inst:=b.Graph.Instance(f.Instance)
	if inst==nil||inst.ID!=f.Instance||inst.External||inst.InitOwner||
		inst.Origin==nil||inst.Signature==nil||inst.Decl!=f.Decl||
		inst.Package==nil||inst.Package.Info==nil||inst.Package!=p.SourcePackage(f.Package)||
		f.Decl.Name==nil||inst.Package.Info.Defs[f.Decl.Name]!=inst.Origin||
		b.functions[f.Instance]!=f.Symbol||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||
		p.Symbols[f.Symbol].Object!=inst.Origin||len(inst.Args)!=0{
		return nil
	}
	originSig,ok:=inst.Origin.Type().(*types.Signature)
	if !ok||(originSig.TypeParams()!=nil&&originSig.TypeParams().Len()!=0)||
		(originSig.RecvTypeParams()!=nil&&originSig.RecvTypeParams().Len()!=0){
		return nil
	}
	// Restrict the first implementation to actual basic integers/bools,
	// neither nominal/uintptr nor any recursively reference-bearing value.
	candidates:=map[IRSymbolID]bool{}
	privateBool:=map[IRSymbolID]bool{}
	for _, group:=range [][]IRSymbolID{f.Params,f.Locals}{
		for _,id:=range group{
			if id==0||int(id)>=len(p.Symbols){return nil}
			s:=p.Symbols[id]
			if s.ID!=id||s.Kind!=IRSymbolVar||s.Global||s.External||
				s.Type==0||int(s.Type)>=len(p.Types){return nil}
			t:=p.Types[s.Type]
			b,ok:=t.Go.(*types.Basic)
			if t.ID==s.Type&&t.Kind==IRTypeBasic&&ok&&b.Kind()!=types.Uintptr&&
				b.Info()&types.IsUntyped==0&&b.Info()&(types.IsInteger|types.IsBoolean)!=0{
				candidates[id]=true
			} else if e.plainScalarBoolTemps.slot(e,id){
				// The existing short-circuit certificate is the only
				// exception to the ordinary IsUntyped exclusion.
				candidates[id]=true
				privateBool[id]=true
			}
		}
	}
	// Result slots (including named/deferred return storage), receiver,
	// every actual captured cell and every actual hidden capture stay Places.
	for _,id:=range append(append([]IRSymbolID(nil),f.Results...),f.Receiver){delete(candidates,id)}
	for _,other:=range p.Functions{
		if other==nil{return nil}
		for _,group:=range [][]IRSymbolID{other.Captures,other.CapturedCells}{
			for _,id:=range group{delete(candidates,id)}
		}
	}
	if len(candidates)==0{return nil}
	placeSlot:=map[IRPlaceID]IRSymbolID{}
	used:=map[IRSymbolID]bool{}
	// Recount the exact certified storage operations in the actual
	// emitter frame, not just the earlier whole-graph candidate list.
	boolUses:=map[IRSymbolID][3]int{} // declaration, stores, joined load
	for k,place:=range f.Places[1:]{
		if place.ID!=IRPlaceID(k+1){return nil}
		if !candidates[place.Symbol]{continue}
		if place.Kind!=IRPlaceSymbol||place.Type!=p.Symbols[place.Symbol].Type||
			place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
			(privateBool[place.Symbol]&&!e.plainScalarBoolTemps.place(e,place)){
			delete(candidates,place.Symbol)
			continue
		}
		placeSlot[place.ID]=place.Symbol
	}
	// No candidate can support a storage projection rather than a value
	// transfer, even if a copied shape later enters a generic emitter.
	for _,place:=range f.Places[1:]{
		if owner:=placeSlot[place.Parent];owner!=0{delete(candidates,owner)}
	}
	valueIs:=func(id IRValueID,typ IRTypeID)bool{
		return id!=0&&int(id)<len(f.Values)&&f.Values[id].ID==id&&f.Values[id].Type==typ
	}
	for _,block:=range f.Blocks[1:]{
		if block.ID==0{return nil}
		for _,i:=range block.Instrs{
			if i.Op==IRMakeClosure {return nil}
			if candidates[i.Symbol]&&
				(i.Op!=IRDeclare||i.Type!=p.Symbols[i.Symbol].Type||len(i.Places)!=0||len(i.Inputs)!=0||len(i.Results)!=0){
				delete(candidates,i.Symbol)
			}
			if candidates[i.Symbol]&&privateBool[i.Symbol]{
				if i.Span!=p.Symbols[i.Symbol].Span||i.Callee!=0{
					delete(candidates,i.Symbol)
				}else{
					uses:=boolUses[i.Symbol];uses[0]++;boolUses[i.Symbol]=uses
				}
			}
			for _,id:=range i.Places{
				slot:=placeSlot[id]
				if slot==0||!candidates[slot]{continue}
				typ:=p.Symbols[slot].Type
				valid:=i.Symbol==0&&len(i.Places)==1&&
					(i.Op==IRLoad&&i.Type==typ&&len(i.Inputs)==0&&len(i.Results)==1&&valueIs(i.Results[0],typ)||
						i.Op==IRStore&&len(i.Results)==0&&len(i.Inputs)==1&&valueIs(i.Inputs[0],typ))
				if !valid{delete(candidates,slot);continue}
				if privateBool[slot]{
					if i.Span!=p.Symbols[slot].Span||i.Callee!=0{
						delete(candidates,slot);continue
					}
					uses:=boolUses[slot]
					if i.Op==IRStore{uses[1]++}else{uses[2]++}
					boolUses[slot]=uses
				}
				used[slot]=true
			}
		}
	}
	for id:=range candidates{
		if !used[id]||(privateBool[id]&&boolUses[id]!=([3]int{1,3,1})){delete(candidates,id)}
	}
	if len(candidates)==0{return nil}
	return &typedIRPlainScalarSlots{program:p,owner:f,slots:candidates}
}
