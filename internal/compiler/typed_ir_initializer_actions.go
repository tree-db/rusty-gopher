package compiler

import (
	"fmt"
	"go/types"
	"reflect"
	"strings"
)

// Large ordinary checked initializers can otherwise declare every SSA
// temporary in a single Rust lexical scope. This is a presentation plan,
// not a source admission or a new initializer evaluator.
const typedIRInitializerActionThreshold = 4096

type typedIRInitializerAction struct {
	start, end int // exact half-open physical instruction interval
	values []IRValueID // exact definitions, in original value-ID order
	symbol IRSymbolID
}
type typedIRInitializerActions struct {
	owner *IRFunction
	actions []typedIRInitializerAction
}

func typedIRInitializerTypePresent(t types.Type) bool {
	if t==nil{return false}
	v:=reflect.ValueOf(t)
	return v.Kind()==reflect.Ptr&&!v.IsNil()
}

// The current ordinary runtime has no observable Go finalizer or unsafe
// storage operation for these finite data carriers. Reject other types,
// missing nominal underlyings (in particular opaque resource terminals),
// and recursive representation graphs. Match the actual IR row to the
// checked Go type before reasoning about its children.
func typedIRInitializerActionTypes(p *IRProgram) func(IRTypeID)bool {
	state:=make(map[IRTypeID]uint8)
	var visit func(IRTypeID)bool
	visit=func(id IRTypeID)bool{
		if id==0||int(id)>=len(p.Types){return false}
		if state[id]!=0{return state[id]==2}
		state[id]=1
		row:=p.Types[id]
		if row.ID!=id||!typedIRInitializerTypePresent(row.Go){return false}
		child:=func(cid IRTypeID,want types.Type)bool{
			return typedIRInitializerTypePresent(want)&&visit(cid)&&types.Identical(p.Types[cid].Go,want)
		}
		ok:=false
		switch t:=row.Go.(type){
		case *types.Basic:
			ok=row.Kind==IRTypeBasic&&row.Basic==t.Kind()&&t.Kind()!=types.Invalid&&t.Kind()!=types.UnsafePointer&&
				(t.Info()&(types.IsBoolean|types.IsInteger|types.IsFloat|types.IsComplex|types.IsString))!=0
		case *types.Named:
			o:=t.Obj()
			ok=row.Kind==IRTypeNamed&&o!=nil&&o.Pkg()!=nil&&p.packageIDs[o.Pkg()]!=0&&
				!p.StockPaths[o.Pkg().Path()]&&child(row.Underlying,t.Underlying())
		case *types.Pointer:
			ok=row.Kind==IRTypePointer&&child(row.Elem,t.Elem())
		case *types.Slice:
			ok=row.Kind==IRTypeSlice&&child(row.Elem,t.Elem())
		case *types.Array:
			ok=row.Kind==IRTypeArray&&row.Len==t.Len()&&child(row.Elem,t.Elem())
		case *types.Map:
			ok=row.Kind==IRTypeMap&&child(row.Key,t.Key())&&child(row.Elem,t.Elem())
		case *types.Struct:
			ok=row.Kind==IRTypeStruct&&len(row.Fields)==t.NumFields()
			for n:=0;ok&&n<t.NumFields();n++{
				f:=row.Fields[n];g:=t.Field(n)
				ok=f.Name==g.Name()&&f.Embedded==g.Embedded()&&f.Tag==t.Tag(n)&&child(f.Type,g.Type())
			}
		}
		if ok{state[id]=2}else{state[id]=3}
		return ok
	}
	return visit
}

func typedIRInitializerOrdinaryFrame(e irRustEmitter,f *IRFunction)bool{
	p:=e.p
	if p==nil||f==nil||e.fn!=f||!f.InitOwner||f.Symbol==0||p.Function(f.Symbol)!=f||
		f.Package==0||int(f.Package)>=len(p.Packages)||f.File==0||int(f.File)>=len(p.Files)||
		p.Packages[f.Package].InitFunction!=f.Symbol||p.Files[f.File].ID!=f.File||p.Files[f.File].Package!=f.Package||
		f.Closure!=0||f.Receiver!=0||f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||
		len(f.Params)+len(f.Results)+len(f.Locals)+len(f.Captures)+len(f.CapturedCells)!=0||
		f.Decl!=nil||f.Body!=nil||f.Entry!=1||len(f.Blocks)!=2||f.Blocks[1].ID!=f.Entry||
		f.Blocks[1].Term.Kind!=IRReturn||f.Blocks[1].Term.UseResultSlots||
		len(f.Blocks[1].Term.Inputs)+len(f.Blocks[1].Term.Targets)!=0{return false}
	if f.Signature==0||int(f.Signature)>=len(p.Types)||p.Types[f.Signature].Kind!=IRTypeSignature{return false}
	sig,ok:=p.Types[f.Signature].Go.(*types.Signature)
	if !ok||sig==nil||sig.Recv()!=nil||sig.Params().Len()!=0||sig.Results().Len()!=0||sig.Variadic(){return false}
	owners,files:=0,0
	for _,g:=range p.Functions{if g==f{owners++}}
	for _,fid:=range p.Packages[f.Package].Files{if fid==f.File{files++}}
	if owners!=1||files!=1{return false}
	// No separately owned/manual/opaque/fragment execution transaction.
	// The selected checked SDK source owner uses the same ordinary IR and
	// does not confer any additional eligibility on this proof.
	if p.exampleSourceProofMode||p.exampleSourceRoot!=nil||p.exampleCapture!=nil||
		p.manualPlan!=nil||p.manualUnsafeRegions!=nil||len(p.manualBodies)!=0||len(p.manualInitializerOwners)!=0||
		p.privateInitializerPartition!=nil||p.manualResourcePlan!=nil||p.manualOrdinaryResources!=nil||
		p.manualLocalResourceSource!=nil||p.manualLocalResourcePlan!=nil||p.ownedV7!=nil||
		p.externalPlan!=nil||p.externalValueStartup!=nil||p.externalValueEmission!=nil||p.externalManualProvider!=nil||
		p.dependencyCapsuleInput!=nil||p.dependencyCapsuleProgram!=nil||p.archiveSource!=nil||
		p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||p.boundedSpreadAppend!=nil||
		p.localSourceDisposition!=nil||p.selectedSourceDispositions!=nil||p.selectedSubsetUse!=nil||
		e.sharedPointers!=nil||e.recoverPlan!=nil||e.fmtRecovery!=nil||e.negativeShift!=nil||
		e.archiveLibrary!=nil||e.archiveRunnable!=nil||e.frozenArrays!=nil||e.sharedScalarArrays!=nil||
		e.recursiveSlices!=nil||e.recursiveCallables!=nil||e.complexScalars||
		e.privateAppend!=nil||e.privateAppendPhases!=nil||e.ordinaryResource!=nil||
		e.focusedLocalFragment!=nil||e.focusedMethodBinarySearch!=nil||e.focusedEndianAppend!=nil||
		e.focusedEndianRead!=nil||e.focusedScalarStock!=nil||e.focusedFunctionClosure!=nil||
		e.focusedClosureNilPredicate!=nil||e.focusedRootCutFragment!=nil||
		e.readableSSA!=nil||e.readableSlots!=nil||e.atomicInt32Owner().ownsFrame(f){return false}
	// A readable local template may exist, but this frame contains no
	// source locals and the common finalizer still validates every hole.
	return e.localTemplate==nil||e.localTemplate.owner==f
}

func planTypedIRInitializerActions(e irRustEmitter,f *IRFunction)*typedIRInitializerActions{
	if !typedIRInitializerOrdinaryFrame(e,f)||len(f.Values)-1<typedIRInitializerActionThreshold{return nil}
	p:=e.p;pkg:=p.Packages[f.Package]
	if pkg.ID!=f.Package||pkg.Source==nil||pkg.Source.Type==nil||pkg.Source.Info==nil||
		p.packageIDs[pkg.Source.Type]!=f.Package||len(pkg.InitOrder)<2||
		len(pkg.InitOrder)!=len(pkg.Source.Info.InitOrder){return nil}
	isType:=typedIRInitializerActionTypes(p)
	global:=make(map[IRSymbolID]bool)
	for _,id:=range pkg.Globals{if id==0||int(id)>=len(p.Symbols)||global[id]{return nil};global[id]=true}
	usedPlace:=make(map[IRPlaceID]bool)
	place:=func(id IRPlaceID,span IRSpan)(IRSymbolID,IRTypeID,bool){
		if id==0||int(id)>=len(f.Places){return 0,0,false}
		q:=f.Places[id]
		if q.ID!=id||q.Kind!=IRPlaceSymbol||q.Span!=span||q.Symbol==0||int(q.Symbol)>=len(p.Symbols)||
			q.Parent!=0||q.Base!=0||q.Index!=0||len(q.Field)!=0||!isType(q.Type){return 0,0,false}
		s:=p.Symbols[q.Symbol]
		v,ok:=s.Object.(*types.Var)
		if !ok||v==nil||s.ID!=q.Symbol||s.Type!=q.Type||s.Kind!=IRSymbolVar||!s.Global||s.External||
			s.Name!=v.Name()||s.Name=="_"||p.symbolIDs[v]!=s.ID||v.Pkg()==nil||v.Parent()!=v.Pkg().Scope()||
			s.Package==0||int(s.Package)>=len(p.Packages)||p.packageIDs[v.Pkg()]!=s.Package||
			!typedIRInitializerTypePresent(v.Type())||!types.Identical(p.Types[q.Type].Go,v.Type()){return 0,0,false}
		usedPlace[id]=true
		return s.ID,q.Type,true
	}
	definition:=make([]int,len(f.Values)) // 0 unseen, otherwise source action ordinal+1
	useCount:=make([]int,len(f.Values))
	destinations:=make(map[IRSymbolID]bool)
	ops:=f.Blocks[1].Instrs
	out:=&typedIRInitializerActions{owner:f}
	begin:=0
	action:=typedIRInitializerAction{}
	for index,i:=range ops{
		ordinal:=len(out.actions)
		if ordinal>=len(pkg.InitOrder){return nil}
		init:=pkg.InitOrder[ordinal]
		if init==nil||init!=pkg.Source.Info.InitOrder[ordinal]||init.Rhs==nil||len(init.Lhs)!=1||init.Lhs[0]==nil||
			init.Lhs[0].Pkg()!=pkg.Source.Type||init.Lhs[0].Parent()!=pkg.Source.Type.Scope()||
			init.Lhs[0].Name()=="_"{return nil}
		sourceType:=pkg.Source.Info.TypeOf(init.Rhs)
		if !typedIRInitializerTypePresent(sourceType)||!typedIRInitializerTypePresent(init.Lhs[0].Type())||
			!types.AssignableTo(sourceType,init.Lhs[0].Type()){return nil}
		rhs:=p.SpanNode(init.Rhs)
		if rhs.File==0||i.Span.File!=rhs.File||i.Span.Start<rhs.Start||i.Span.End>rhs.End||i.Span.Start>i.Span.End{return nil}
		// All physical value operands of the admitted op are Inputs.
		// IRCompositeKeys contains field/element indexes, never value IDs.
		// No hidden call, receiver, closure, selection, place projection,
		// operator or future instruction field may cross this boundary.
		plain:=i;plain.Type=0;plain.Inputs=nil;plain.Results=nil;plain.Places=nil
		if i.Op==IRConst{plain.Constant=nil}
		if i.Op==IRComposite{plain.CompositeKeys=nil;plain.Index=0}
		if !reflect.DeepEqual(plain,IRInstr{Op:i.Op,Span:i.Span}){return nil}
		for _,v:=range i.Inputs{
			if v==0||int(v)>=len(f.Values)||definition[v]!=ordinal+1{return nil}
			useCount[v]++
		}
		if i.Op==IRStore{
			if len(i.Results)!=0||len(i.Inputs)!=1||len(i.Places)!=1||i.Type!=0||i.Span!=rhs{return nil}
			id,tid,ok:=place(i.Places[0],rhs)
			if !ok||!global[id]||p.Symbols[id].Package!=f.Package||p.Symbols[id].Object!=init.Lhs[0]||
				p.symbolIDs[init.Lhs[0]]!=id||destinations[id]||f.Values[i.Inputs[0]].Type!=tid{return nil}
			destinations[id]=true
			for _,v:=range action.values{if useCount[v]==0{return nil}}
			if len(action.values)==0{return nil}
			// Physical definition order is canonical value-ID order.
			action.start,action.end,action.symbol=begin,index+1,id
			out.actions=append(out.actions,action)
			begin=index+1;action=typedIRInitializerAction{}
			continue
		}
		if len(i.Results)!=1{return nil}
		v:=i.Results[0]
		if v==0||int(v)>=len(f.Values)||definition[v]!=0||
			f.Values[v].ID!=v||f.Values[v].Type!=i.Type||f.Values[v].Span!=i.Span||!isType(i.Type){return nil}
		switch i.Op{
		case IRConst:
			if len(i.Inputs)!=0||len(i.Places)!=0{return nil}
		case IRComposite:
			if len(i.Places)!=0||!typedIRInitializerComposite(p,f,i){return nil}
		case IRConvert:
			if len(i.Inputs)!=1||len(i.Places)!=0{return nil}
		case IRLoad:
			if len(i.Inputs)!=0||len(i.Places)!=1{return nil}
			_,tid,ok:=place(i.Places[0],i.Span)
			if !ok||tid!=i.Type{return nil}
		default:return nil
		}
		if n:=len(action.values);n!=0&&action.values[n-1]>=v{return nil}
		definition[v]=ordinal+1;action.values=append(action.values,v)
	}
	if begin!=len(ops)||len(out.actions)!=len(pkg.InitOrder)||len(action.values)!=0||
		len(usedPlace)!=len(f.Places)-1||f.Blocks[1].Term.Span!=p.SpanNode(pkg.InitOrder[len(pkg.InitOrder)-1].Rhs){return nil}
	for id:=1;id<len(f.Values);id++{if definition[id]==0||useCount[id]==0{return nil}}
	// Reserved item prefix cannot equal the normal s_<symbol>_... ABI.
	// Explicitly compare all actual ordinary symbols too.
	names:=make(map[string]bool)
	for id:=1;id<len(p.Symbols);id++{names[e.unqualified(IRSymbolID(id))]=true}
	for n:=range out.actions{
		key:=typedIRInitializerActionName(f,n)
		if names[key]{return nil};names[key]=true
	}
	return out
}

// Every composite operand is an already evaluated physical value. Check
// its shape and the non-value positional metadata independently here,
// before shortening the lifetime of its containing action.
func typedIRInitializerComposite(p *IRProgram,f *IRFunction,i IRInstr)bool{
	base:=func(id IRTypeID)IRType{
		r:=p.Types[id]
		for r.Kind==IRTypeNamed{r=p.Types[r.Underlying]}
		return r
	}
	row:=base(i.Type)
	if row.Kind==IRTypePointer{row=base(row.Elem)}
	switch row.Kind{
	case IRTypeMap:
		if len(i.Inputs)%2!=0||len(i.CompositeKeys)!=0||i.Index!=0{return false}
		for n,v:=range i.Inputs{
			want:=row.Key;if n%2==1{want=row.Elem}
			if f.Values[v].Type!=want{return false}
		}
		return true
	case IRTypeStruct,IRTypeArray,IRTypeSlice:
		if len(i.CompositeKeys)!=len(i.Inputs)||i.Index<0{return false}
		if row.Kind==IRTypeStruct&&i.Index!=0||row.Kind==IRTypeArray&&int64(i.Index)>row.Len{return false}
		seen:=make(map[int]bool);extent:=0
		for n,key:=range i.CompositeKeys{
			if len(key)!=1||key[0]<0||seen[key[0]]{return false}
			k:=key[0];seen[k]=true;want:=row.Elem
			if row.Kind==IRTypeStruct{
				if k>=len(row.Fields){return false};want=row.Fields[k].Type
			}else if k>=i.Index{return false}
			if f.Values[i.Inputs[n]].Type!=want{return false}
			if k+1>extent{extent=k+1}
		}
		return row.Kind==IRTypeStruct||extent==i.Index
	}
	return false
}

func typedIRInitializerActionName(f *IRFunction,n int)string{
	return fmt.Sprintf("__rg_init_action_%d_%d",f.Symbol,n+1)
}

func renderTypedIRInitializerActions(e irRustEmitter,plan *typedIRInitializerActions)(string,error){
	f:=e.fn
	if plan==nil||f==nil||plan.owner!=f{return "",fmt.Errorf("different checked initializer action owner")}
	var b strings.Builder
	fmt.Fprintf(&b,"pub fn %s() -> () {\n",e.unqualified(f.Symbol))
	for n:=range plan.actions{fmt.Fprintf(&b,"%s();\n",typedIRInitializerActionName(f,n))}
	b.WriteString("}\n")
	for n,action:=range plan.actions{
		fmt.Fprintf(&b,"fn %s() -> () {\n",typedIRInitializerActionName(f,n))
		for _,id:=range action.values{
			v:=f.Values[id]
			rt,err:=e.rustType(v.Type);if err!=nil{return "",irUnsupported(v.Span,"%s",err)}
			z,err:=e.zero(v.Type);if err!=nil{return "",irUnsupported(v.Span,"%s",err)}
			fmt.Fprintf(&b,"let mut %s: %s = %s;\n",e.value(id),rt,z)
		}
		for index:=action.start;index<action.end;index++{
			e.block,e.instructionIndex=f.Entry,index
			x,err:=e.instruction(f.Blocks[f.Entry].Instrs[index])
			if err!=nil{return "",err}
			b.WriteString(x)
		}
		b.WriteString("}\n")
	}
	return b.String(),nil
}
