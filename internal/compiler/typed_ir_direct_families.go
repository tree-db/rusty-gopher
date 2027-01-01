package compiler

// Finite parametric may-families for actual lowered DIRECT functions.
// Formal atoms are substituted by the same checked sampled call operands;
// an unrelated caller (including an indirect/address-taken invocation)
// cannot narrow this proof. Private storage and checked synchronous
// range-result writes are separately fenced; no arbitrary captured
// cell or unknown native result grant. This is source proof, not runtime formatting.

import (
    "fmt"
    "go/types"
)

type typedIRDirectAtomKind uint8
const (
    directFamilyNil typedIRDirectAtomKind=iota+1
    directFamilyConcrete
    directFamilyNativeError
    directFamilyFormal
    directFamilyUnknown
    directFamilyNativeFmtWrap
    directFamilyNativeReturned // actual nonnil payload from a retained native factory provider
)
type typedIRDirectAtom struct{
    kind typedIRDirectAtomKind
    typ IRTypeID
    formal int
    fieldPath string // nonempty only for a checked by-value record formal interface leaf
    native *typedIRNativeReturnedFamilyContract // exact native factory provider, never a bare type grant
}
type typedIRDirectFamily map[typedIRDirectAtom]bool
func directFamilyAtom(k typedIRDirectAtomKind)typedIRDirectFamily{
    return typedIRDirectFamily{typedIRDirectAtom{kind:k}:true}
}
func directFamilyJoin(a,b typedIRDirectFamily)(typedIRDirectFamily,bool){
    if len(b)==0{return a,false}
    if a==nil{a=make(typedIRDirectFamily)}
    changed:=false
    for atom:=range b{if !a[atom]{a[atom]=true;changed=true}}
    return a,changed
}
func directFamilyUnion(a,b typedIRDirectFamily)typedIRDirectFamily{
    // Facts sharing another lattice node must not be mutated.
    out,_:=directFamilyJoin(nil,a);out,_=directFamilyJoin(out,b);return out
}

type typedIRDirectFunctionFamily struct{
    f *IRFunction
    sig *types.Signature
    blocks []IRBlockID
    defs map[IRValueID]bool
    locals,escaped map[IRSymbolID]bool
    formal map[IRSymbolID]int
    writes map[IRSymbolID][]IRValueID
    lastLoad map[IRValueID]IRValueID
    lastReturn map[IRBlockID]map[IRSymbolID]IRValueID
    values map[IRValueID]typedIRDirectFamily
    returns []typedIRDirectFamily
    recordReturns []map[string]typedIRDirectFamily // result ordinal then finite checked interface field path
    deferSeen bool
    storage *typedIRDirectStorage
    rangeResults map[IRSymbolID]*typedIRDirectRangeResultFamily
}
type typedIRDirectFamilies struct{
    q *typedIRInterfacePlanner
    functions map[*IRFunction]*typedIRDirectFunctionFamily
    order []*typedIRDirectFunctionFamily
    rangeResults []*typedIRDirectRangeResultFamily
}

func directFamilySignature(p *IRProgram,id IRTypeID)*types.Signature{
    if p==nil||id==0||int(id)>=len(p.Types)||p.Types[id].Go==nil{return nil}
    return typedIRSignatureWithoutReceiver(p.Types[id].Go.Underlying())
}
func directFamilySlot(p *IRProgram,f *IRFunction,id IRPlaceID)(IRSymbolID,bool){
    if id==0||int(id)>=len(f.Places){return 0,false}
    a:=f.Places[id]
    if a.Kind!=IRPlaceSymbol||a.Symbol==0||int(a.Symbol)>=len(p.Symbols){return 0,false}
    return a.Symbol,true
}
func directFamilyValueInterface(p *IRProgram,f *IRFunction,id IRValueID)bool{
    t,err:=irInterfaceValueType(p,f,id);if err!=nil{return false}
    _,ok:=typedIRRuntimeInterface(t);return ok
}

// Index the actually reachable blocks, exact private symbol stores and
// same-block last writes. A source slot addressed or captured anywhere
// in the actual function is not a proved private slot. Only a local
// nonescaping sibling store can justify dropping its initial zero.
func directFamilyFunction(p *IRProgram,f *IRFunction)*typedIRDirectFunctionFamily{
    return directFamilyFrame(p,f,false)
}

// The synthetic case is used only by the separately authenticated
// synchronous range-result write receipt, never by direct call targets.
func directFamilyFrame(p *IRProgram,f *IRFunction,callback bool)*typedIRDirectFunctionFamily{
    return directFamilyFrameMode(p,f,callback,false)
}

// An actual ordinary method or original literal may be modeled after
// the same checked graph has proved that source body. Only an actual
// statically known call edge can use its return summary. Hidden
// receiver and capture values remain Unknown, not caller formals.
func directFamilyFrameMode(p *IRProgram,f *IRFunction,callback,knownCallable bool)*typedIRDirectFunctionFamily{
    if p==nil||f==nil||f.Symbol==0||f.Instance==0||f.InitOwner||
        (f.Receiver!=0&&!knownCallable)||callback&&knownCallable||
        f.Entry==0||int(f.Entry)>=len(f.Blocks)||p.Function(f.Symbol)!=f{return nil}
    if int(f.Symbol)>=len(p.Symbols)||p.Symbols[f.Symbol].External{return nil}
    if callback{
        if f.Closure==0||f.Decl!=nil||f.Body==nil{return nil}
    }else if knownCallable{
        if f.Receiver==0&&f.Closure==0||f.Receiver!=0&&f.Closure!=0{return nil}
    }else{
        if f.Closure!=0||len(f.Captures)!=0{return nil}
        if object,ok:=p.Symbols[f.Symbol].Object.(*types.Func);!ok||object==nil{return nil}
    }
    sig:=directFamilySignature(p,f.Signature)
    if sig==nil||sig.Params().Len()!=len(f.Params)||sig.Results().Len()!=len(f.Results){return nil}
    if callback&&(sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool])){return nil}
    m:=&typedIRDirectFunctionFamily{f:f,sig:sig,defs:map[IRValueID]bool{},
        locals:map[IRSymbolID]bool{},escaped:map[IRSymbolID]bool{},formal:map[IRSymbolID]int{},
        writes:map[IRSymbolID][]IRValueID{},lastLoad:map[IRValueID]IRValueID{},
        lastReturn:map[IRBlockID]map[IRSymbolID]IRValueID{},values:map[IRValueID]typedIRDirectFamily{},
        returns:make([]typedIRDirectFamily,sig.Results().Len()),
        recordReturns:make([]map[string]typedIRDirectFamily,sig.Results().Len())}
    addSlot:=func(id IRSymbolID)bool{
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].Global{return false}
        m.locals[id]=true;return true
    }
    for _,id:=range f.Locals{if !addSlot(id){return nil}}
    for j,id:=range f.Params{
        if !addSlot(id){return nil}
        ty:=p.Symbols[id].Type
        if ty==0||int(ty)>=len(p.Types)||p.Types[ty].Go==nil||!types.Identical(p.Types[ty].Go,sig.Params().At(j).Type()){return nil}
        m.formal[id]=j
    }
    for j,id:=range f.Results{
        if !addSlot(id){return nil}
        ty:=p.Symbols[id].Type
        if ty==0||int(ty)>=len(p.Types)||p.Types[ty].Go==nil||!types.Identical(p.Types[ty].Go,sig.Results().At(j).Type()){return nil}
    }
    for _,id:=range f.CapturedCells{m.escaped[id]=true}
    for _,id:=range f.Captures{m.escaped[id]=true}
    if knownCallable{
        hidden:=append([]IRSymbolID(nil),f.Captures...)
        if f.Receiver!=0{hidden=append(hidden,f.Receiver)}
        for _,id:=range hidden{
            if id==0||int(id)>=len(p.Symbols){return nil}
            if _,ordinary:=m.formal[id];ordinary{return nil}
            for _,result:=range f.Results{if result==id{return nil}}
            // Neither the interface slot analysis nor the aggregate
            // storage layer may seed a hidden value with local nil.
            delete(m.locals,id)
            m.escaped[id]=true
        }
    }
    seen:=map[IRBlockID]bool{}
    todo:=[]IRBlockID{f.Entry}
    for len(todo)!=0{
        id:=todo[0];todo=todo[1:]
        if id==0||int(id)>=len(f.Blocks)||f.Blocks[id].ID!=id{return nil}
        if seen[id]{continue};seen[id]=true
        b:=f.Blocks[id]
        switch b.Term.Kind{
        case IRJump:if len(b.Term.Targets)!=1{return nil}
        case IRBranch:if len(b.Term.Targets)!=2{return nil}
        case IRReturn,IRUnreachable:if len(b.Term.Targets)!=0{return nil}
        default:return nil
        }
        todo=append(todo,b.Term.Targets...)
    }
    // Keep deterministic physical IR block order, not map order.
    for j:=1;j<len(f.Blocks);j++{
        id:=IRBlockID(j);if !seen[id]{continue};m.blocks=append(m.blocks,id)
        b:=f.Blocks[id];last:=map[IRSymbolID]IRValueID{}
        for _,op:=range b.Instrs{
            for _,v:=range op.Results{
                if v==0||int(v)>=len(f.Values)||m.defs[v]{return nil};m.defs[v]=true
            }
            if op.Op==IRStore{
                if len(op.Places)!=len(op.Inputs){return nil}
                for j,place:=range op.Places{
                    if place==0||int(place)>=len(f.Places){return nil}
                    if slot,ok:=directFamilySlot(p,f,place);ok{
                        m.writes[slot]=append(m.writes[slot],op.Inputs[j]);last[slot]=op.Inputs[j]
                    }
                }
            }
            if op.Op==IRDeclare||op.Op==IRZero{
                if op.Symbol!=0{
                    delete(last,op.Symbol)
                    if op.Op==IRDeclare&&len(op.Inputs)!=0{m.escaped[op.Symbol]=true}
                }
                for _,place:=range op.Places{
                    if slot,ok:=directFamilySlot(p,f,place);ok{
                        delete(last,slot)
                        if op.Op==IRDeclare&&len(op.Inputs)!=0{m.escaped[slot]=true}
                    }
                }
            }
            if op.Op==IRLoad&&len(op.Places)==1&&len(op.Results)==1{
                if slot,ok:=directFamilySlot(p,f,op.Places[0]);ok{m.lastLoad[op.Results[0]]=last[slot]}
            }
            if op.Op==IRDefer{m.deferSeen=true}
            switch op.Op{
            case IRAddress,IRMakeClosure,IRDefer:
                for _,place:=range op.Places{
                    if slot,ok:=directFamilySlot(p,f,place);ok{m.escaped[slot]=true}
                }
            }
        }
        m.lastReturn[id]=last
    }
    return m
}

func prepareTypedIRDirectFamilies(q *typedIRInterfacePlanner)*typedIRDirectFamilies{
    s:=&typedIRDirectFamilies{q:q,functions:map[*IRFunction]*typedIRDirectFunctionFamily{}}
    if q==nil||q.program==nil{return s}
    for _,f:=range q.program.Functions{
        m:=directFamilyFunction(q.program,f)
        if m==nil&&typedIRStaticCallableFamilyBody(q.familyBindings,f){
            m=directFamilyFrameMode(q.program,f,false,true)
        }
        if m!=nil{
            typedIRRefineDirectLocalErrorLoads(q,m)
            m.storage=newTypedIRDirectStorage(q.program,m)
            s.functions[f]=m;s.order=append(s.order,m)
        }
    }
    s.prepareRangeResultFamilies()
    // Finite monotone fixed point: only the actual IR's concrete types,
    // nil/native/unknown and each function's finite formal ordinals
    // can appear. A not-yet-lowered target is Unknown, never Bottom.
    s.solve()
    // A seeded nil shared slot must not hide a still-unresolved write.
    // Finish that conservative Unknown propagation before any sink uses
    // the fixed point.
    rangeUnknown:=s.finishRangeResultFamilies()
    recordUnknown:=s.finishRecordResultFamilies()
    dynamicUnknown:=s.finishDynamicInterfaceResults()
    if rangeUnknown||recordUnknown||dynamicUnknown{s.solve()}
    return s
}

func(s *typedIRDirectFamilies) solve(){
    for changed:=true;changed;{
        changed=false
        for _,m:=range s.order{if s.step(m){changed=true}}
        if s.stepRangeResultFamilies(){changed=true}
    }
}

func(s *typedIRDirectFamilies) value(m *typedIRDirectFunctionFamily,id IRValueID)typedIRDirectFamily{
    if !m.defs[id]||!directFamilyValueInterface(s.q.program,m.f,id){return directFamilyAtom(directFamilyUnknown)}
    return m.values[id]
}
func(s *typedIRDirectFamilies) slot(m *typedIRDirectFunctionFamily,id IRSymbolID,last IRValueID)typedIRDirectFamily{
    if !m.locals[id]||m.escaped[id]{return directFamilyAtom(directFamilyUnknown)}
    if last!=0{return s.value(m,last)}
    var out typedIRDirectFamily
    if j,ok:=m.formal[id];ok{
        out=typedIRDirectFamily{typedIRDirectAtom{kind:directFamilyFormal,formal:j}:true}
    }else{out=directFamilyAtom(directFamilyNil)}
    for _,v:=range m.writes[id]{out,_=directFamilyJoin(out,s.value(m,v))}
    return out
}

// Match the real concrete target and normalized call ABI, never a
// spelling or a generic origin without its actual instance. The
// loader's concrete function table is rebuilt before each q pass.
func(s *typedIRDirectFamilies) target(caller *IRFunction,i IRInstr)*typedIRDirectFunctionFamily{
    p:=s.q.program
    if i.Op==IRCall&&i.Callee!=0{
        edge,err:=typedIRCheckedStaticCallableEdge(s.q.familyBindings,caller,i)
        if err!=nil||edge==nil{return nil}
        // The certified ordinary parameter tuple is still i.Inputs.
        // No hidden receiver or capture participates in substitution.
        return s.functions[edge.target]
    }
    if i.Op!=IRCall||i.Callee!=0||i.Instance==0||i.Symbol==0||int(i.Symbol)>=len(p.Symbols)||
        i.Closure!=0||i.Receiver!=IRReceiverNone||len(i.FieldPath)!=0||len(i.Places)!=0{return nil}
    f:=p.Function(i.Symbol);m:=s.functions[f]
    if m==nil||f.Symbol!=i.Symbol||f.Instance!=i.Instance||p.Symbols[i.Symbol].External||
        f.Receiver!=0||f.Closure!=0||len(f.Captures)!=0{return nil}
    a:=directFamilySignature(p,i.Type);declared:=directFamilySignature(p,p.Symbols[i.Symbol].Type)
    if a==nil||declared==nil||!types.Identical(a,m.sig)||!types.Identical(declared,m.sig)||
        len(i.Inputs)!=m.sig.Params().Len()||len(i.Results)!=m.sig.Results().Len(){return nil}
    for j,v:=range i.Inputs{
        t,err:=irInterfaceValueType(p,caller,v);if err!=nil||!types.Identical(t,m.sig.Params().At(j).Type()){return nil}
    }
    for j,v:=range i.Results{
        t,err:=irInterfaceValueType(p,caller,v);if err!=nil||!types.Identical(t,m.sig.Results().At(j).Type()){return nil}
    }
    return m
}
func(s *typedIRDirectFamilies) substitute(m *typedIRDirectFunctionFamily,i IRInstr,family typedIRDirectFamily)typedIRDirectFamily{
    return s.substituteValues(m,i.Inputs,family)
}

// Infer only the exact actual ordinary sampled argument tuple. For
// an interface invocation the final receipt supplies Inputs[1:],
// never a fabricated direct IR call or hidden receiver formal.
func(s *typedIRDirectFamilies) substituteValues(m *typedIRDirectFunctionFamily,inputs []IRValueID,family typedIRDirectFamily)typedIRDirectFamily{
    var out typedIRDirectFamily
    for atom:=range family{
        if atom.kind!=directFamilyFormal{
            out,_=directFamilyJoin(out,typedIRDirectFamily{atom:true});continue
        }
        if atom.formal<0||atom.formal>=len(inputs){return directFamilyAtom(directFamilyUnknown)}
        actual:=inputs[atom.formal]
        if atom.fieldPath!=""{
            if m.storage==nil{return directFamilyAtom(directFamilyUnknown)}
            // Only the caller's actual sampled same typed by-value
            // record leaf may replace this callee formal projection.
            out,_=directFamilyJoin(out,m.storage.value(s,actual,atom.fieldPath))
        }else{
            out,_=directFamilyJoin(out,s.value(m,actual))
        }
    }
    return out
}

func(s *typedIRDirectFamilies) producer(m *typedIRDirectFunctionFamily,i IRInstr,ordinal int)typedIRDirectFamily{
    p:=s.q.program;id:=i.Results[ordinal]
    unknown:=func()typedIRDirectFamily{return directFamilyAtom(directFamilyUnknown)}
    switch i.Op{
    case IRZero:
        return directFamilyAtom(directFamilyNil)
    case IRBox,IRConvert:
        if ordinal!=0||len(i.Results)!=1||len(i.Inputs)!=1{return unknown()}
        src,err:=irInterfaceValueType(p,m.f,i.Inputs[0]);if err!=nil{return unknown()}
        dst,err:=irInterfaceValueType(p,m.f,id);if err!=nil{return unknown()}
        if _,iface:=typedIRRuntimeInterface(src);iface{return s.value(m,i.Inputs[0])}
        if i.Op!=IRBox{return unknown()}
        box,err:=s.q.Box(src,dst);if err!=nil{return unknown()}
        if box.Nil{return directFamilyAtom(directFamilyNil)}
        if box.Dynamic==nil{return unknown()}
        return typedIRDirectFamily{typedIRDirectAtom{kind:directFamilyConcrete,typ:box.Dynamic.ID}:true}
    case IRTypeAssert:
        if ordinal!=0||len(i.Inputs)!=1||(len(i.Results)!=1&&len(i.Results)!=2){return unknown()}
        // Conservatively retain every input type (no new assertion
        // filtering rule); comma-ok may also produce true nil.
        out:=s.value(m,i.Inputs[0])
        if len(i.Results)==2{out=directFamilyUnion(out,directFamilyAtom(directFamilyNil))}
        return out
    case IRLoad:
        if ordinal!=0||len(i.Results)!=1||len(i.Places)!=1{return unknown()}
        slot,ok:=directFamilySlot(p,m.f,i.Places[0])
        if !ok{
            if m.storage==nil{return unknown()}
            return m.storage.read(s,i.Places[0],"")
        }
        variant,_,err:=s.q.standardIOError(slot);if err!=nil{return unknown()}
        if variant!=""{return directFamilyAtom(directFamilyNativeError)}
        if m.escaped[slot]&&m.storage!=nil{return m.storage.read(s,i.Places[0],"")}
        return s.slot(m,slot,m.lastLoad[id])
    case IRCallInterface:
        return s.dynamicInterfaceResult(m,i,ordinal,false)
    case IRCall:
        // These exact admitted stock constructors have a known
        // private dynamic family. A not-yet-seen Errorf site may be
        // either fresh errorString or wrapError; keep both atoms rather
        // than narrowing from a prepass ordering accident.
        if i.Symbol!=0&&int(i.Symbol)<len(p.Symbols){
            if fn,ok:=p.Symbols[i.Symbol].Object.(*types.Func);ok&&fn.Pkg()!=nil&&
                (fn.Pkg().Path()=="errors"&&fn.Name()=="New"||fn.Pkg().Path()=="fmt"&&fn.Name()=="Errorf"){
                plan,err:=s.q.standardInterfaceCall(i.Symbol)
                if err==nil&&plan!=nil&&ordinal==0&&len(i.Results)==1{
                    if plan.kind==typedIRStdErrorNew{return directFamilyAtom(directFamilyNativeError)}
                    if plan.kind==typedIRStdErrorf{return directFamilyUnion(directFamilyAtom(directFamilyNativeError),directFamilyAtom(directFamilyNativeFmtWrap))}
                }
            }
        }
        if family,handled,err:=s.q.nativeReturnedFamily(m.f,i,ordinal);handled{
            if err!=nil{return unknown()};return family
        }
        callee:=s.target(m.f,i)
        if callee==nil||ordinal>=len(callee.returns){return unknown()}
        return s.substitute(m,i,callee.returns[ordinal])
    }
    return unknown()
}
func(s *typedIRDirectFamilies) step(m *typedIRDirectFunctionFamily)bool{
    changed:=false;p:=s.q.program
    for _,bid:=range m.blocks{
        b:=m.f.Blocks[bid]
        for _,i:=range b.Instrs{
            if m.storage!=nil&&m.storage.step(s,i){changed=true}
            for j,id:=range i.Results{
                if !directFamilyValueInterface(p,m.f,id){continue}
                next,c:=directFamilyJoin(m.values[id],s.producer(m,i,j));m.values[id]=next;changed=changed||c
            }
        }
        if b.Term.Kind!=IRReturn{continue}
        if s.stepRecordReturns(m,b.Term){changed=true}
        for j:=range m.returns{
            if _,ok:=typedIRRuntimeInterface(m.sig.Results().At(j).Type());!ok{continue}
            fact:=directFamilyAtom(directFamilyUnknown)
            if b.Term.UseResultSlots{
                if !m.deferSeen&&len(b.Term.Inputs)==0{
                    slot:=m.f.Results[j]
                    if shared:=m.rangeResults[slot];shared!=nil{
                        fact=shared.family
                    }else{fact=s.slot(m,slot,m.lastReturn[bid][slot])}
                }
            }else if len(b.Term.Inputs)==len(m.returns){fact=s.value(m,b.Term.Inputs[j])}
            next,c:=directFamilyJoin(m.returns[j],fact);m.returns[j]=next;changed=changed||c
        }
    }
    return changed
}

// Evaluate the parametric summary at this actual sink call, preserving
// the existing caller-local proof for forwarded formal atoms. A
// concrete box born in another function gets no speculative pointer
// nonnil certificate; the existing formatter predicate remains final.
func(d *typedIRFmtDomain) directReturnedValue(i IRInstr,v IRValueID)error{
    ordinal:=-1
    for j,id:=range i.Results{if id==v{ordinal=j;break}}
    if ordinal<0{return fmt.Errorf("native fmt direct returned value has no actual result ordinal")}
    if family,handled,err:=d.q.nativeReturnedFamily(d.fn,i,ordinal);handled{
        if err!=nil{return err}
        return d.checkReturnedFamily(i,ordinal,family)
    }
    if d.q.directFamilies==nil{d.q.directFamilies=prepareTypedIRDirectFamilies(d.q)}
    s:=d.q.directFamilies;callee:=s.target(d.fn,i)
    if callee==nil{return irUnsupported(i.Span,"native fmt returned dynamic value has no checked direct formatter-family proof")}
    if ordinal>=len(callee.returns){return fmt.Errorf("native fmt direct returned value has no actual result ordinal")}
    family:=s.closeProjectedFormalsAtSink(d.fn,i,callee.returns[ordinal])
    return d.checkReturnedFamily(i,ordinal,family)
}
func(d *typedIRFmtDomain) checkReturnedFamily(i IRInstr,ordinal int,family typedIRDirectFamily)error{
    if len(family)==0{return irUnsupported(i.Span,"native fmt direct result %d has no proved normal dynamic family",ordinal+1)}
    // Unknown taints the whole family, irrespective of the order in
    // which concrete candidates were discovered at the fixed point.
    if family[typedIRDirectAtom{kind:directFamilyUnknown}]{return irUnsupported(i.Span,"native fmt direct result %d has an unresolved dynamic family",ordinal+1)}
    // Iterate a deterministic concrete/formal order for stable method
    // preparation and diagnostics, not Go map iteration order.
    checked:=0
    if family[typedIRDirectAtom{kind:directFamilyNil}]{checked++;if !d.nilFmtSupported(){return fmt.Errorf("typed fmt direct result may be a nil interface")}}
    if family[typedIRDirectAtom{kind:directFamilyNativeError}]{checked++;if err:=d.nativeErrorFmt();err!=nil{return err}}
    if family[typedIRDirectAtom{kind:directFamilyNativeFmtWrap}]{checked++;if err:=d.nativeErrorFmt();err!=nil{return err}}
    for id:=IRTypeID(1);int(id)<len(d.q.program.Types);id++{
        if family[typedIRDirectAtom{kind:directFamilyConcrete,typ:id}]{
            checked++
            if err:=d.concreteFormattedWithNonNil(d.q.program.Types[id].Go,false);err!=nil{return err}
        }
    }
    if proof:=d.q.nativeReturned;proof!=nil{
        for _,contract:=range proof.contracts{
            atom:=typedIRDirectAtom{kind:directFamilyNativeReturned,typ:contract.provider.dynamicID(),native:contract}
            if family[atom]{checked++;if err:=contract.provider.proveFormatter(d);err!=nil{return err}}
        }
    }
    for j,input:=range i.Inputs{
        if family[typedIRDirectAtom{kind:directFamilyFormal,formal:j}]{
            checked++
            if err:=d.value(input);err!=nil{return err}
        }
    }
    if checked!=len(family){return fmt.Errorf("typed fmt direct result contains an unbound family member")}
    return nil
}
