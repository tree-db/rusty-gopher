package compiler

// Issue #802: validate the common semantic representation before any
// backend lowers it. Value definitions dominate uses; a place's evaluated
// base/index have exactly the same obligation as a normal value operand.

import (
	"fmt"
	"go/types"
	"go/token"
)

type irDefinition struct{ block IRBlockID; index int }

func verifyTypedIR(p *IRProgram) error {
	if p==nil||p.Compiler==nil||len(p.Packages)<2||len(p.Files)<2||len(p.Types)==0||len(p.Symbols)==0{return fmt.Errorf("missing typed IR program tables")}
	if p.IntBits!=32&&p.IntBits!=64{return fmt.Errorf("invalid target integer width")}
	hasType:=func(t IRTypeID)bool{return t!=0&&int(t)<len(p.Types)&&p.Types[t].ID==t&&p.Types[t].Kind!=IRTypeInvalid}
	hasSymbol:=func(s IRSymbolID)bool{return s!=0&&int(s)<len(p.Symbols)&&p.Symbols[s].ID==s}
	hasFile:=func(f IRFileID)bool{return f!=0&&int(f)<len(p.Files)&&p.Files[f].ID==f}
	hasPackage:=func(k IRPackageID)bool{return k!=0&&int(k)<len(p.Packages)&&p.Packages[k].ID==k}
	paths:=map[string]bool{}
	for n:=1;n<len(p.Files);n++{
		f:=p.Files[n]
		if f.ID!=IRFileID(n)||!hasPackage(f.Package)||f.Path==""||paths[f.Path]{return fmt.Errorf("invalid or duplicate physical source counterpart")}
		paths[f.Path]=true
	}
	for n:=1;n<len(p.Packages);n++{
		k:=p.Packages[n];if k.ID!=IRPackageID(n){return fmt.Errorf("invalid package identity")}
		for _,f:=range k.Files{if !hasFile(f)||p.Files[f].Package!=k.ID{return fmt.Errorf("file ownership mismatch")}}
		for _,s:=range k.Globals{if !hasSymbol(s)||p.Symbols[s].Package!=k.ID{return fmt.Errorf("global ownership mismatch")}}
	}
	seen:=map[IRSymbolID]bool{}
	for _,fn:=range p.Functions{
		if fn==nil||!hasSymbol(fn.Symbol)||!hasFile(fn.File)||!hasPackage(fn.Package)||p.Files[fn.File].Package!=fn.Package||!hasType(fn.Signature)||seen[fn.Symbol]||p.Function(fn.Symbol)!=fn{return fmt.Errorf("invalid function identity")}
		seen[fn.Symbol]=true
		for _,group:=range [][]IRSymbolID{fn.Params,fn.Results,fn.Locals,fn.Captures,fn.CapturedCells}{
			for _,s:=range group{if !hasSymbol(s)||!hasType(p.Symbols[s].Type){return fmt.Errorf("invalid function storage")}}
		}
		if fn.Receiver!=0&&(!hasSymbol(fn.Receiver)||!hasType(p.Symbols[fn.Receiver].Type)){return fmt.Errorf("invalid receiver")}
		if err:=verifyTypedIRFunction(p,fn);err!=nil{return err}
	}
	if p.Entry!=0&&!seen[p.Entry]{return fmt.Errorf("entry has no IR body")}
	for _,r:=range p.TestRoots{
		if p.Entry!=0||r.Object==nil||!seen[r.Symbol]||!hasFile(r.File)||!hasPackage(r.Package)||p.Files[r.File].Package!=r.Package{return fmt.Errorf("invalid original typed Test root identity")}
		fn:=p.Function(r.Symbol);if fn==nil||fn.File!=r.File||fn.Package!=r.Package||len(fn.Params)!=1||len(fn.Results)!=0{return fmt.Errorf("original Test root lost concrete source body")}
	}
	if p.exampleSourceProofMode!=(p.exampleSourceRoot!=nil){return fmt.Errorf("missing or unexpected private Example root")}
	if p.exampleSourceRoot!=nil{if err:=p.exampleSourceRoot.rejoinConcrete(p);err!=nil{return err}}
	if err:=verifyTypedIRManualProgram(p);err!=nil{return err}
	if err:=verifyTypedIRManualLocalResourceProgram(p);err!=nil{return err}
	if err:=p.verifyExternalManualProgram();err!=nil{return err}
	return verifyTypedIRRangeDeferOwners(p)
}

// A range body's deferred calls belong to the original lexical function,
// not to the synthetic yield callback. The frontend authenticates that
// source ownership; verify that the lowered hidden queue can only travel
// along actual synthetic range callback constructions and continuations.
func verifyTypedIRRangeDeferOwners(p *IRProgram) error {
	fail:=func(f *IRFunction,msg string)error{return irUnsupported(IRSpan{File:f.File},"invalid typed IR range-defer ownership: "+msg)}
	deferred:=map[IRSymbolID]bool{}
	parents:=map[IRSymbolID]*IRFunction{}
	for _,f:=range p.Functions{
		for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
			if i.Op==IRDefer{deferred[f.Symbol]=true}
		}}
		if f.RangeDeferOwner==0{continue}
		owner:=p.Function(f.RangeDeferOwner)
		if owner==nil||owner.RangeDeferOwner!=owner.Symbol||owner.InitOwner||owner.Body==nil||
			f.InitOwner||f.Body==nil||f.Package!=owner.Package||f.Instance!=owner.Instance||
			(f!=owner&&f.Closure==0){
			return fail(f,"different actual lexical function")
		}
	}
	for _,f:=range p.Functions{
		closures:=map[IRValueID]*IRFunction{}
		marked:=map[IRValueID]*IRFunction{}
		uses:=map[IRValueID]int{}
		for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
			target:=p.Function(i.Symbol)
			if target==nil{continue}
			synthetic:=target.RangeDeferOwner!=0&&target.RangeDeferOwner!=target.Symbol
			if synthetic&&(i.Op!=IRMakeClosure||i.Closure!=target.Closure||i.Instance!=target.Instance||
				len(i.Results)!=1||f.RangeDeferOwner!=target.RangeDeferOwner||f==target){
				return fail(f,"synthetic deferred range callback lacks its actual parent construction")
			}
			if i.Op==IRMakeClosure&&len(i.Results)==1{
				closures[i.Results[0]]=target
				if synthetic{marked[i.Results[0]]=target}
			}
		}}
		for _,place:=range f.Places{
			if marked[place.Base]!=nil||marked[place.Index]!=nil{
				return fail(f,"synthetic deferred range callback used as storage")
			}
		}
		for _,block:=range f.Blocks[1:]{
			for _,i:=range block.Instrs{
				if marked[i.Callee]!=nil{return fail(f,"synthetic deferred range callback used as ordinary callee")}
				for j,v:=range i.Inputs{
					if marked[v]!=nil{
						if i.Op!=IRRangeFuncCall||j!=1{return fail(f,"synthetic deferred range callback escaped its range invocation")}
						uses[v]++
					}
				}
				if i.Op!=IRRangeFuncCall{continue}
				// The per-function verifier has already proved this exact
				// two-operand instruction and its actual closure producer.
				child:=closures[i.Inputs[1]]
				if child==nil{return fail(f,"missing actual synthetic range callback")}
				if child.RangeDeferOwner==child.Symbol||deferred[child.Symbol]&&child.RangeDeferOwner==0{
					return fail(f,"synthetic callback cannot own a private defer queue")
				}
				if child.RangeDeferOwner!=0{
					if marked[i.Inputs[1]]!=child||parents[child.Symbol]!=nil||
						f.RangeDeferOwner!=child.RangeDeferOwner{
						return fail(f,"different or repeated synthetic defer owner edge")
					}
					parents[child.Symbol]=f
				}
			}
			for _,v:=range block.Term.Inputs{if marked[v]!=nil{return fail(f,"synthetic deferred range callback returned")}}
		}
		for v:=range marked{if uses[v]!=1{return fail(f,"synthetic deferred range callback lacks its sole range invocation")}}
	}
	for _,f:=range p.Functions{
		if f.RangeDeferOwner==0||f.RangeDeferOwner==f.Symbol{continue}
		seen:=map[IRSymbolID]bool{}
		for current:=f;current.Symbol!=f.RangeDeferOwner;{
			if seen[current.Symbol]{return fail(f,"cyclic synthetic range owner chain")}
			seen[current.Symbol]=true
			parent:=parents[current.Symbol]
			if parent==nil||parent.RangeDeferOwner!=f.RangeDeferOwner{
				return fail(f,"synthetic range chain does not reach lexical defer owner")
			}
			current=parent
		}
	}
	return nil
}

func verifyTypedIRFunction(p *IRProgram,f *IRFunction) error {
	fail:=func(span IRSpan,msg string,args ...any)error{return irUnsupported(span,"invalid typed IR: "+msg,args...)}
	hasBlock:=func(b IRBlockID)bool{return b!=0&&int(b)<len(f.Blocks)&&f.Blocks[b].ID==b}
	hasValue:=func(v IRValueID)bool{return v!=0&&int(v)<len(f.Values)&&f.Values[v].ID==v}
	hasPlace:=func(v IRPlaceID)bool{return v!=0&&int(v)<len(f.Places)&&f.Places[v].ID==v}
	hasType:=func(v IRTypeID)bool{return v!=0&&int(v)<len(p.Types)&&p.Types[v].ID==v}
	hasSymbol:=func(v IRSymbolID)bool{return v!=0&&int(v)<len(p.Symbols)&&p.Symbols[v].ID==v}
	same:=func(a,b IRTypeID)bool{if a==b{return hasType(a)};return hasType(a)&&hasType(b)&&p.Types[a].Go!=nil&&p.Types[b].Go!=nil&&types.Identical(p.Types[a].Go,p.Types[b].Go)}
	if !hasBlock(f.Entry){return fail(IRSpan{File:f.File},"invalid entry")}
	owned:=map[IRSymbolID]bool{}
	for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,s:=range group{owned[s]=true}}
	if f.Receiver!=0{owned[f.Receiver]=true}
	defs:=map[IRValueID]irDefinition{}
	pred:=map[IRBlockID][]IRBlockID{}
	for n:=1;n<len(f.Values);n++{v:=f.Values[n];if v.ID!=IRValueID(n)||!hasType(v.Type){return fail(v.Span,"invalid typed value")}}
	for n:=1;n<len(f.Places);n++{
		x:=f.Places[n];if x.ID!=IRPlaceID(n)||!hasType(x.Type){return fail(x.Span,"invalid typed place")}
		if x.Parent!=0&&(!hasPlace(x.Parent)||x.Parent>=x.ID){return fail(x.Span,"invalid place parent")}
		if x.Base!=0&&!hasValue(x.Base)||x.Index!=0&&!hasValue(x.Index){return fail(x.Span,"invalid place operands")}
		switch x.Kind{
		case IRPlaceSymbol:
			if !hasSymbol(x.Symbol)||p.Symbols[x.Symbol].Kind!=IRSymbolVar||!same(x.Type,p.Symbols[x.Symbol].Type){return fail(x.Span,"place does not own typed variable")}
			if !p.Symbols[x.Symbol].Global&&!owned[x.Symbol]{return fail(x.Span,"unowned local or missing explicit capture")}
		case IRPlaceBlank:
		case IRPlaceField:
			if len(x.Field)==0||x.Parent==0&&x.Base==0{return fail(x.Span,"missing field storage")}
		case IRPlaceIndex:
			if x.Index==0||x.Parent==0&&x.Base==0{return fail(x.Span,"missing index storage")}
		case IRPlaceDeref:
			if x.Base==0{return fail(x.Span,"missing pointer value")}
		default:return fail(x.Span,"unknown place kind")
		}
	}
	for n:=1;n<len(f.Blocks);n++{
		b:=f.Blocks[n];if b.ID!=IRBlockID(n){return fail(b.Term.Span,"block identity")}
		for i,x:=range b.Instrs{
			if x.Op==IRInvalid||x.Op>IRGoIndirect{return fail(x.Span,"invalid operation")}
			if x.Op!=IRSelectCommit&&(len(x.SelectCases)!=0||x.SelectDefault){return fail(x.Span,"unexpected select communication metadata")}
			if x.Op==IRManualInvoke&&f.ManualAdapter==0{return fail(x.Span,"manual invocation without actual owned local body")}
			if x.Op==IRManualLocalResourceInvoke&&f.localResource==nil{return fail(x.Span,"opaque local resource invocation without actual checked shell")}
			if x.Op==IRManualInit{if _,err:=verifyTypedIRManualInitInstruction(p,f,x);err!=nil{return err}}
			for _,v:=range x.Results{
				if !hasValue(v){return fail(x.Span,"invalid result")}
				if _,ok:=defs[v];ok{return fail(x.Span,"duplicate value definition %d",v)}
				defs[v]=irDefinition{b.ID,i}
			}
			if x.Symbol!=0&&!hasSymbol(x.Symbol){return fail(x.Span,"invalid operation symbol")}
			if x.Type!=0&&!hasType(x.Type){return fail(x.Span,"invalid operation type")}
			if x.Receiver==IRReceiverConstraint{
				if x.Op!=IRMethodRef||len(x.Inputs)!=1||!hasValue(x.Inputs[0])||len(x.Results)!=1||
					x.Symbol==0||p.Symbols[x.Symbol].Kind!=IRSymbolFunc||x.Instance==0||x.Callee!=0||x.Closure!=0||
					len(x.Places)!=0||x.Spread||x.Ellipsis||!hasType(x.DeclaringReceiver)||
					!same(x.Type,f.Values[x.Results[0]].Type)||!same(x.Type,p.Symbols[x.Symbol].Type){
					return fail(x.Span,"constraint-bound method requires actual sampled T and checked callable target")
				}
				root:=p.Types[f.Values[x.Inputs[0]].Type].Go
				decl:=p.Types[x.DeclaringReceiver].Go
				if root==nil||decl==nil{return fail(x.Span,"constraint-bound method receiver types missing")}
				if _,ok:=root.Underlying().(*types.Interface);ok{return fail(x.Span,"dynamic constraint-bound receiver not yet lowered")}
				reached,err:=typedIRSelectedReceiver(root,x.FieldPath)
				if err!=nil{return fail(x.Span,"constraint-bound method has invalid checked projection")}
				compatible:=types.Identical(reached,decl)
				if ptr,ok:=reached.Underlying().(*types.Pointer);ok&&types.Identical(ptr.Elem(),decl){compatible=true}
				if ptr,ok:=decl.Underlying().(*types.Pointer);ok&&types.Identical(ptr.Elem(),reached){compatible=true}
				if !compatible{return fail(x.Span,"constraint-bound method declaring receiver differs from actual projection")}
				if target:=p.Function(x.Symbol);target!=nil{
					if target.Receiver==0||!hasSymbol(target.Receiver)||target.Instance!=x.Instance||
						!same(x.DeclaringReceiver,p.Symbols[target.Receiver].Type){return fail(x.Span,"constraint-bound method translated target identity")}
				}else if !p.Symbols[x.Symbol].External{return fail(x.Span,"constraint-bound method lacks actual concrete target")}
			}else if x.Receiver==IRReceiverConstraintInterface{
				if x.Op!=IRMethodRef||len(x.Inputs)!=1||!hasValue(x.Inputs[0])||len(x.Results)!=1||
					x.Symbol==0||p.Symbols[x.Symbol].Kind!=IRSymbolFunc||x.Instance!=0||x.Callee!=0||x.Closure!=0||
					len(x.Places)!=0||x.Spread||x.Ellipsis||!hasType(x.DeclaringReceiver)||len(x.FieldPath)==0||
					!same(x.Type,f.Values[x.Results[0]].Type)||!same(x.Type,p.Symbols[x.Symbol].Type)||
					p.Function(x.Symbol)!=nil{
					return fail(x.Span,"constraint-bound interface method requires actual sampled T and checked dynamic target")
				}
				if _,_,_,err:=typedIRConstraintInterfaceProjection(p,f,x);err!=nil{
					return fail(x.Span,"constraint-bound interface receiver has invalid checked projection: %s",err)
				}
			}else if x.DeclaringReceiver!=0{return fail(x.Span,"declaring receiver type only belongs to constraint-bound method")}
		}
		for _,to:=range b.Term.Targets{
			if !hasBlock(to){return fail(b.Term.Span,"unknown branch target")}
			pred[to]=append(pred[to],b.ID)
		}
	}
	reach:=map[IRBlockID]bool{}
	work:=[]IRBlockID{f.Entry}
	for len(work)!=0{b:=work[len(work)-1];work=work[:len(work)-1];if reach[b]{continue};reach[b]=true;work=append(work,f.Blocks[b].Term.Targets...)}
	dom:=map[IRBlockID]map[IRBlockID]bool{}
	for b:=range reach{dom[b]=map[IRBlockID]bool{b:true};if b!=f.Entry{for x:=range reach{dom[b][x]=true}}}
	changed:=true
	for changed{
		changed=false
		for b:=range reach{
			if b==f.Entry{continue}
			next:=map[IRBlockID]bool{b:true}
			for x:=range reach{
				if x==b{continue}
				all:=true
				for _,q:=range pred[b]{if reach[q]&&!dom[q][x]{all=false;break}}
				if all{next[x]=true}
			}
			if len(next)!=len(dom[b]){dom[b]=next;changed=true}
		}
	}
	use:=func(b IRBlockID,index int,v IRValueID,span IRSpan)error{
		d,ok:=defs[v];if !hasValue(v)||!ok{return fail(span,"value %d lacks a definition",v)}
		if d.block==b{
			if d.index>=index{return fail(span,"value %d used before definition",v)}
		}else if reach[b]&&!dom[b][d.block]{return fail(span,"value %d definition does not dominate its use",v)}
		return nil
	}
	var placeUse func(IRBlockID,int,IRPlaceID,IRSpan)error
	placeUse=func(b IRBlockID,index int,id IRPlaceID,span IRSpan)error{
		if !hasPlace(id){return fail(span,"invalid place operand")}
		x:=f.Places[id]
		if x.Parent!=0{if err:=placeUse(b,index,x.Parent,span);err!=nil{return err}}
		if x.Base!=0{if err:=use(b,index,x.Base,span);err!=nil{return err}}
		if x.Index!=0{return use(b,index,x.Index,span)}
		return nil
	}
	for n:=1;n<len(f.Blocks);n++{
		b:=f.Blocks[n]
		for index,x:=range b.Instrs{
			for _,v:=range x.Inputs{if err:=use(b.ID,index,v,x.Span);err!=nil{return err}}
			if x.Callee!=0{if err:=use(b.ID,index,x.Callee,x.Span);err!=nil{return err}}
			for _,v:=range x.Places{if err:=placeUse(b.ID,index,v,x.Span);err!=nil{return err}}
			switch x.Op{
			case IRLoad,IRMapLookup:
				if len(x.Places)!=1||len(x.Results)==0||!same(f.Places[x.Places[0]].Type,f.Values[x.Results[0]].Type){return fail(x.Span,"load type/arity mismatch")}
			case IRIsNil:
				if len(x.Inputs)!=1||len(x.Results)!=1||x.Token!=token.EQL&&x.Token!=token.NEQ{return fail(x.Span,"nil comparison arity/operator")}
				g:=p.Types[f.Values[x.Results[0]].Type].Go;if g==nil{return fail(x.Span,"nil test result type")};bt,ok:=g.Underlying().(*types.Basic);if !ok||bt.Info()&types.IsBoolean==0{return fail(x.Span,"nil test does not produce bool")}
			case IRNativeReceiverGuard:
				// First explicit native receiver formation guard: the actual
				// opaque canonical *testing.T's promoted Log/Logf selection.
				// A separate provider proves the same original deferred source
				// site and exact guard/registration sampling order.
				if p.TestingPackage==nil||p.TestingType==nil||len(p.TestRoots)==0||
					!p.StockPaths["testing"]||p.packageIDs[p.TestingPackage]!=0||
					len(x.Inputs)!=1||len(x.Results)!=0||len(x.Places)!=0||
					x.Symbol==0||!hasSymbol(x.Symbol)||x.Instance==0||x.Callee!=0||x.Closure!=0||
					x.Receiver!=IRReceiverPointer||x.DeclaringReceiver!=0||len(x.FieldPath)==0||
					x.Spread||x.Ellipsis||x.BoundMask!=0||len(x.CompositeKeys)!=0||
					x.Token!=token.ILLEGAL||x.Constant!=nil||x.Index!=0||
					!same(x.Type,f.Values[x.Inputs[0]].Type){
					return fail(x.Span,"invalid native receiver formation guard shape")
				}
				receiver:=p.Types[x.Type].Go
				if receiver==nil||!types.Identical(receiver,types.NewPointer(p.TestingType)){
					return fail(x.Span,"different actual native receiver formation type")
				}
				row:=p.Symbols[x.Symbol]
				method,_:=row.Object.(*types.Func)
				if method==nil||method.Pkg()!=p.TestingPackage||method.Origin()!=method||
					(method.Name()!="Log"&&method.Name()!="Logf")||
					row.Kind!=IRSymbolFunc||!row.External||p.Function(x.Symbol)!=nil{
					return fail(x.Span,"different actual native receiver formation method")
				}
				chosen:=types.NewMethodSet(receiver).Lookup(p.TestingPackage,method.Name())
				if chosen==nil||chosen.Kind()!=types.MethodVal||chosen.Obj()!=method||
					len(chosen.Index())!=len(x.FieldPath)+1{
					return fail(x.Span,"different actual native receiver formation selection")
				}
				for j,field:=range x.FieldPath{
					if chosen.Index()[j]!=field{return fail(x.Span,"different actual native receiver formation path")}
				}
				producer:=defs[x.Inputs[0]]
				if producer.block!=b.ID||producer.index+1!=index{
					return fail(x.Span,"native receiver formation guard must immediately follow its sample")
				}
			case IRGoIndirect:
                if err:=verifyTypedIRGoIndirectInstruction(p,f,x);err!=nil{return fail(x.Span,"%s",err)}
			case IRGo:
                if err:=verifyTypedIRGoInstruction(p,f,x);err!=nil{return fail(x.Span,"%s",err)}
			case IRGoMethod:
                if err:=verifyTypedIRGoMethodInstruction(p,f,x);err!=nil{return fail(x.Span,"%s",err)}
            case IRGoClosure:
                if err:=verifyTypedIRGoClosureInstruction(p,f,x);err!=nil{return fail(x.Span,"%s",err)}
                if !verifyTypedIRGoClosureSamples(f,x){
                    return fail(x.Span,"go closure capture lacks its exact ordered sampled lexical value")
                }
			case IRSelectCommit:
                if err:=verifyTypedIRSelectCommitCandidate(p,f,x);err!=nil{return fail(x.Span,"%s",err)}
			case IRSelectReady,IRSelectChoose,IRSelectDeadlock:
                if err:=verifyTypedIRSelectInstruction(p,f,x);err!=nil{return fail(x.Span,"%s",err)}
                if x.Op==IRSelectChoose{
                    for k,v:=range x.Inputs{
                        d:=defs[v]
                        if d.block!=b.ID||d.index!=index-len(x.Inputs)+k||b.Instrs[d.index].Op!=IRSelectReady{
                            return fail(x.Span,"select choice requires the exact ordered readiness samples")
                        }
                    }
                }
			case IRChanSend,IRChanRecv:
                if !hasType(x.Type)||p.Types[x.Type].Go==nil||len(x.Inputs)==0||
                    !same(x.Type,f.Values[x.Inputs[0]].Type)||len(x.Places)!=0||
                    x.Symbol!=0||x.Callee!=0||x.Instance!=0||x.Closure!=0||x.Receiver!=IRReceiverNone||
                    x.DeclaringReceiver!=0||len(x.FieldPath)!=0||x.Spread||x.Ellipsis||x.BoundMask!=0||
                    len(x.CompositeKeys)!=0||x.Token!=0||x.Constant!=nil||x.Index!=0{
                    return fail(x.Span,"malformed sampled channel operation")
                }
                q,ok:=p.Types[x.Type].Go.Underlying().(*types.Chan)
                if !ok{return fail(x.Span,"channel operation requires an actual checked channel")}
                isElem:=func(v IRValueID)bool{
                    t:=p.Types[f.Values[v].Type].Go
                    return t!=nil&&types.Identical(t,q.Elem())
                }
                if x.Op==IRChanSend{
                    if q.Dir()==types.RecvOnly||len(x.Inputs)!=2||len(x.Results)!=0||!isElem(x.Inputs[1]){
                        return fail(x.Span,"invalid checked send direction or element")
                    }
                }else{
                    if q.Dir()==types.SendOnly||len(x.Inputs)!=1||len(x.Results)>2||
                        len(x.Results)>0&&!isElem(x.Results[0]){
                        return fail(x.Span,"invalid checked receive direction or element")
                    }
                    if len(x.Results)==2{
                        t:=p.Types[f.Values[x.Results[1]].Type].Go
                        if t==nil{return fail(x.Span,"missing checked receive status")}
                        b,ok:=t.Underlying().(*types.Basic)
                        if !ok||b.Info()&types.IsBoolean==0||b.Info()&types.IsUntyped!=0{
                            return fail(x.Span,"invalid checked receive status")
                        }
                    }
                }
			case IRRangeFuncCall:
				if len(x.Inputs)!=2||len(x.Results)!=0||len(x.Places)!=0||x.Symbol!=0||x.Callee!=0||
					x.Closure==0||x.Instance==0||x.Instance!=f.Instance{
					return fail(x.Span,"range function requires actual iterator and synthetic yield body")
				}
				// The body operand must be produced by this exact concrete
				// lexical callback, not another value of a similar signature.
				producerDef:=defs[x.Inputs[1]]
				producer:=f.Blocks[producerDef.block].Instrs[producerDef.index]
				if producer.Op!=IRMakeClosure||len(producer.Results)!=1||producer.Results[0]!=x.Inputs[1]||
					producer.Closure!=x.Closure||producer.Instance!=x.Instance{
					return fail(x.Span,"range callback producer identity")
				}
				owner:=p.Function(producer.Symbol)
				if owner==nil||owner.Closure!=x.Closure||owner.Instance!=x.Instance||owner.Body==nil||
					owner.Package!=f.Package||!same(f.Values[x.Inputs[1]].Type,owner.Signature){
					return fail(x.Span,"range callback concrete owner")
				}
				iterGo:=p.Types[f.Values[x.Inputs[0]].Type].Go
				bodyGo:=p.Types[f.Values[x.Inputs[1]].Type].Go
				if iterGo==nil||bodyGo==nil{return fail(x.Span,"range function without checked Go signatures")}
				iter,ok:=iterGo.Underlying().(*types.Signature)
				if !ok||iter.Variadic()||iter.Params().Len()!=1||iter.Results().Len()!=0{
					return fail(x.Span,"range iterator signature")
				}
				body,ok:=bodyGo.Underlying().(*types.Signature)
				if !ok||body.Variadic()||body.Params().Len()>2||body.Results().Len()!=1||
					!types.Identical(body.Results().At(0).Type(),types.Typ[types.Bool]){
					return fail(x.Span,"range continuation signature")
				}
				yield,ok:=iter.Params().At(0).Type().Underlying().(*types.Signature)
				if !ok||!types.Identical(yield,body){return fail(x.Span,"range iterator/yield signature mismatch")}
			case IRStore:
				if len(x.Places)!=len(x.Inputs){return fail(x.Span,"store arity mismatch")}
				for j,v:=range x.Places{if f.Places[v].Kind!=IRPlaceBlank&&!same(f.Places[v].Type,f.Values[x.Inputs[j]].Type){return fail(x.Span,"store type mismatch")}}
			}
		}
		t:=b.Term
		for _,v:=range t.Inputs{if err:=use(b.ID,len(b.Instrs),v,t.Span);err!=nil{return err}}
		switch t.Kind{
		case IRJump:
			if len(t.Targets)!=1||len(t.Inputs)!=0{return fail(t.Span,"jump arity")}
		case IRBranch:
			if len(t.Targets)!=2||len(t.Inputs)!=1{return fail(t.Span,"branch arity")}
			g:=p.Types[f.Values[t.Inputs[0]].Type].Go
			if g==nil{return fail(t.Span,"branch without Go type")}
			v,ok:=g.Underlying().(*types.Basic);if !ok||v.Info()&types.IsBoolean==0{return fail(t.Span,"branch condition is not boolean")}
		case IRReturn:
			if len(t.Targets)!=0{return fail(t.Span,"return branch target")}
			if t.UseResultSlots{
				if len(t.Inputs)!=0||len(f.Results)==0{return fail(t.Span,"named return slot arity")}
				for _,v:=range f.Results{if p.Symbols[v].Name==""{return fail(t.Span,"named return lost result slot")}}
			}else{
				if len(t.Inputs)!=len(f.Results){return fail(t.Span,"return arity")}
				for j,v:=range t.Inputs{if !same(f.Values[v].Type,p.Symbols[f.Results[j]].Type){return fail(t.Span,"return type mismatch")}}
			}
		case IRUnreachable:
			if len(t.Inputs)!=0||len(t.Targets)!=0{return fail(t.Span,"unreachable arity")}
		default:return fail(t.Span,"missing terminator")
		}
	}
	if len(defs)!=len(f.Values)-1{return fail(IRSpan{File:f.File},"value table contains undefined slots")}
	return nil
}
