package compiler

// Deterministic exact actual ordinary local resource usage receipt.
// It is evidence of the completed source/IR/caller closure, not a
// physical Rust emission claim or a provider/source effect grant.

import "fmt"

type typedIRManualOrdinaryBorrowedReceiptUse struct{
	Kind string `json:"kind"`
	Block IRBlockID `json:"block"`
	Index int `json:"index"`
	LoadBlock IRBlockID `json:"load_block"`
	LoadIndex int `json:"load_index"`
	Value IRValueID `json:"value"`
	HeaderPlace IRPlaceID `json:"header_place"`
	ElementPlace IRPlaceID `json:"element_place,omitempty"`
	GoSpan IRSpan `json:"go_span"`
}
type typedIRManualOrdinaryBorrowedReceiptView struct{
	Function IRSymbolID `json:"function"`
	Instance IRInstanceID `json:"instance"`
	Block IRBlockID `json:"block"`
	Index int `json:"index"`
	GoSpan IRSpan `json:"go_span"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	ViewSymbol IRSymbolID `json:"view_symbol"`
	ErrorSymbol IRSymbolID `json:"error_symbol"`
	ViewPlace IRPlaceID `json:"view_place"`
	ViewStore int `json:"view_store"`
	ErrorStore int `json:"error_store"`
	VisibleOnly bool `json:"visible_only"`
	Uses []typedIRManualOrdinaryBorrowedReceiptUse `json:"uses"`
}
type typedIRManualOrdinaryResourceReceiptGuard struct{
	Block IRBlockID `json:"block"`
	ErrorBlock IRBlockID `json:"error_block"`
	SuccessBlock IRBlockID `json:"success_block"`
	ErrorSymbol IRSymbolID `json:"error_symbol"`
	ErrorPlace IRPlaceID `json:"error_place"`
	GuardPlace IRPlaceID `json:"guard_place"`
	ErrorStore int `json:"error_store"`
	GuardLoad int `json:"guard_load"`
	GuardTest int `json:"guard_test"`
	GoSpan IRSpan `json:"go_span"`
}
type typedIRManualOrdinaryResourceReceiptOwner struct{
	ID string `json:"id"`
	Kind string `json:"kind"`
	Package string `json:"package"`
	Type string `json:"type"`
	NamedType IRTypeID `json:"named_type"`
	PointerType IRTypeID `json:"pointer_type"`
	OwnerFunction IRSymbolID `json:"owner_function"`
	OwnerInstance IRInstanceID `json:"owner_instance"`
	OwnerLocal IRSymbolID `json:"owner_local"`
	ConstructorBlock IRBlockID `json:"constructor_block"`
	ConstructorIndex int `json:"constructor_index"`
	ConstructorStore int `json:"constructor_store"`
	RetireBlock IRBlockID `json:"retire_block"`
	RetireIndex int `json:"retire_index"`
	RetireStore int `json:"retire_store"`
	Guard *typedIRManualOrdinaryResourceReceiptGuard `json:"guard,omitempty"`
	Sites []typedIRManualLocalResourceReceiptSite `json:"sites"`
	Forwards []typedIRManualLocalResourceReceiptForward `json:"forwards"`
	Callbacks []typedIRManualLocalResourceReceiptCallback `json:"callbacks"`
	CallbackDemands []typedIRManualLocalResourceReceiptCallbackDemand `json:"callback_demands"`
	CallbackSites []typedIRManualLocalResourceReceiptCallbackSite `json:"callback_sites"`
	BorrowedViews []typedIRManualOrdinaryBorrowedReceiptView `json:"borrowed_views"`
}

func(r *typedIRManualOrdinaryResourceUseProof) receipt()(any,error){
	if err:=r.revalidate();err!=nil{return nil,err}
	owners:=[]typedIRManualOrdinaryResourceReceiptOwner{}
	for _,source:=range r.input.sources{
		part:=r.resources[source]
		plan:=r.input.plans[source]
		if part==nil||part.base==nil||plan==nil||plan.id==""{return nil,fmt.Errorf("missing actual ordinary resource receipt owner")}
		base:=part.base;slot:=part.owner()
		row:=typedIRManualOrdinaryResourceReceiptOwner{ID:plan.id,Kind:source.spec.Kind,Package:source.spec.Package,Type:source.spec.Type,
			NamedType:base.namedType,PointerType:base.pointerType,OwnerFunction:slot.function.Symbol,OwnerInstance:slot.function.Instance,
			OwnerLocal:slot.symbol,Sites:[]typedIRManualLocalResourceReceiptSite{},Forwards:[]typedIRManualLocalResourceReceiptForward{},
			Callbacks:[]typedIRManualLocalResourceReceiptCallback{},CallbackDemands:[]typedIRManualLocalResourceReceiptCallbackDemand{},
			CallbackSites:[]typedIRManualLocalResourceReceiptCallbackSite{},BorrowedViews:[]typedIRManualOrdinaryBorrowedReceiptView{}}
		if part.guarded!=nil{
			g:=part.guarded
			row.ConstructorBlock,row.ConstructorIndex,row.ConstructorStore=g.construct.block,g.construct.index,g.store
			row.RetireBlock,row.RetireIndex,row.RetireStore=g.retire.block,g.retire.index,g.retireStore
			row.Guard=&typedIRManualOrdinaryResourceReceiptGuard{g.construct.block,g.errorBlock,g.successBlock,g.errorSlot.symbol,
				g.errorPlace,g.guardPlace,g.errorStore,g.guardLoad,g.guardTest,r.program.SpanNode(g.guard)}
		}else{
			g:=base.root
			row.ConstructorBlock,row.ConstructorIndex,row.ConstructorStore=g.construct.block,g.construct.index,g.store
			row.RetireBlock,row.RetireIndex,row.RetireStore=g.retire.block,g.retire.index,g.retireStore
		}
		for _,s:=range base.sites{
			span:=s.instruction.Span
			file,digest,err:=typedIRManualLocalResourceReceiptFile(r.program,span);if err!=nil{return nil,err}
			row.Sites=append(row.Sites,typedIRManualLocalResourceReceiptSite{
				Role:s.member.Role,Mode:s.member.Mode,ID:s.member.ID,Function:s.function.Symbol,Instance:s.function.Instance,
				Target:s.target.Symbol,TargetInstance:s.instance.ID,Block:s.block,Index:s.index,GoSpan:span,
				GoFile:file,GoSHA256:digest,ReceiverSymbol:s.receiver.symbol,ReceiverValue:s.receiverValue,
				ReceiverPlace:s.receiverPlace,ReceiverIndex:s.receiverIndex})
		}
		for _,e:=range base.forwards{
			span:=e.instruction.Span
			file,digest,err:=typedIRManualLocalResourceReceiptFile(r.program,span);if err!=nil{return nil,err}
			row.Forwards=append(row.Forwards,typedIRManualLocalResourceReceiptForward{
				Function:e.location.function.Symbol,Instance:e.location.function.Instance,Target:e.to.function.Symbol,
				TargetInstance:e.to.function.Instance,Block:e.location.block,Index:e.location.index,Argument:e.argument,
				From:e.from.symbol,To:e.to.symbol,Sample:e.sample,Place:e.place,LoadIndex:e.loadIndex,
				GoSpan:span,GoFile:file,GoSHA256:digest})
		}
		for _,entry:=range source.spec.Callbacks{
			m:=source.byRole[entry.Role];f:=base.callbackRoots[m]
			if m==nil||f==nil{return nil,fmt.Errorf("missing actual ordinary generated callback receipt")}
			row.Callbacks=append(row.Callbacks,typedIRManualLocalResourceReceiptCallback{
				Role:m.Role,ID:m.ID,ABI:m.ABI,Function:f.Symbol,Instance:f.Instance})
		}
		for _,d:=range base.callbackDemands{
			e:=d.edge
			if e.Caller==nil||e.Target==nil{return nil,fmt.Errorf("missing actual ordinary source callback demand")}
			row.CallbackDemands=append(row.CallbackDemands,typedIRManualLocalResourceReceiptCallbackDemand{
				OwnerInstance:d.owner,TargetInstance:d.target,CallerID:e.Caller.ID,TargetID:e.Target.ID,
				SignatureSHA256:e.Target.ABI,GoFile:e.GoFile,GoSHA256:e.Caller.Source.GoSHA256,
				Start:e.Start,End:e.End,CallSHA256:e.SHA256})
		}
		for _,site:=range base.callbackSites{
			span:=r.program.SpanNode(site.expression)
			file,digest,err:=typedIRManualLocalResourceReceiptFile(r.program,span);if err!=nil{return nil,err}
			if site.target==nil||site.target.Origin==nil||site.target.Origin.Pkg()==nil||site.external{return nil,fmt.Errorf("unexpected actual ordinary callback source boundary")}
			row.CallbackSites=append(row.CallbackSites,typedIRManualLocalResourceReceiptCallbackSite{
				Function:site.function.Symbol,Instance:site.function.Instance,TargetInstance:site.target.ID,
				TargetPackage:site.target.Origin.Pkg().Path(),TargetFunction:site.target.Origin.Name(),External:site.external,
				GoSpan:span,GoFile:file,GoSHA256:digest})
		}
		for _,v:=range part.views{
			s:=v.site;span:=s.instruction.Span
			file,digest,err:=typedIRManualLocalResourceReceiptFile(r.program,span);if err!=nil{return nil,err}
			view:=typedIRManualOrdinaryBorrowedReceiptView{Function:s.function.Symbol,Instance:s.function.Instance,
				Block:s.block,Index:s.index,GoSpan:span,GoFile:file,GoSHA256:digest,ViewSymbol:v.slot.symbol,ErrorSymbol:v.errorSlot.symbol,
				ViewPlace:v.place,ViewStore:v.store,ErrorStore:v.errorStore,VisibleOnly:true,Uses:[]typedIRManualOrdinaryBorrowedReceiptUse{}}
			for _,u:=range v.uses{
				view.Uses=append(view.Uses,typedIRManualOrdinaryBorrowedReceiptUse{
					Kind:u.kind,Block:u.location.block,Index:u.location.index,LoadBlock:u.load.block,LoadIndex:u.load.index,
					Value:u.value,HeaderPlace:u.headerPlace,ElementPlace:u.elementPlace,GoSpan:r.program.SpanNode(u.node)})
			}
			row.BorrowedViews=append(row.BorrowedViews,view)
		}
		owners=append(owners,row)
	}
	shared:=[]typedIRManualDualResourceReceiptForward{}
	for _,s:=range r.shared{
		a,b:=s.outer,s.local
		span:=a.instruction.Span
		file,digest,err:=typedIRManualLocalResourceReceiptFile(r.program,span);if err!=nil{return nil,err}
		shared=append(shared,typedIRManualDualResourceReceiptForward{
			Function:s.function.Symbol,Instance:s.function.Instance,Target:a.to.function.Symbol,TargetInstance:a.to.function.Instance,
			Block:a.location.block,Index:a.location.index,OuterArgument:a.argument,LocalArgument:b.argument,
			OuterFrom:a.from.symbol,LocalFrom:b.from.symbol,OuterTo:a.to.symbol,LocalTo:b.to.symbol,
			OuterSample:a.sample,LocalSample:b.sample,OuterPlace:a.place,LocalPlace:b.place,
			OuterLoadIndex:a.loadIndex,LocalLoadIndex:b.loadIndex,GoSpan:span,GoFile:file,GoSHA256:digest})
	}
	return struct{
		Schema string `json:"schema"`
		Owners []typedIRManualOrdinaryResourceReceiptOwner `json:"owners"`
		NestedNormalLifetime bool `json:"nested_normal_lifetime"`
		SharedForwards []typedIRManualDualResourceReceiptForward `json:"shared_forwards"`
	}{"go2rust-ordinary-local-resource-use/v1",owners,len(owners)==2,shared},nil
}
