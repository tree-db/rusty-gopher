package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
    "strings"
)

// Canonical instantiated stock Pointer[T], in the checked ordinary
// sequential profile only. The stock private unsafe.Pointer is never
// a general IR/Rust carrier: the exact owner gets one private typed
// Ptr<T> representation, with the original Go layout facts retained.
type typedIRAtomicPointerOwner struct {
    id IRTypeID
    named *types.Named
    pointer *types.Pointer
    elem types.Type
    elemID IRTypeID
    origin *types.Named
}

func(q *typedIRAtomicUint64Provider) pointerOwnerType(t types.Type)*typedIRAtomicPointerOwner{
    if q==nil||t==nil{return nil}
    for _,o:=range q.pointerOwners{if o!=nil&&types.Identical(types.Unalias(t),o.named){return o}}
    return nil
}
func(q *typedIRAtomicUint64Provider) pointerOwnerID(id IRTypeID)*typedIRAtomicPointerOwner{
    if q==nil||q.program==nil||id==0||int(id)>=len(q.program.Types){return nil}
    o:=q.pointerOwners[id]
    if o==nil||o.id!=id||!types.Identical(q.program.Types[id].Go,o.named){return nil}
    return o
}
func(q *typedIRAtomicUint64Provider) pointerMethodCandidate(obj types.Object)bool{
    fn,ok:=obj.(*types.Func)
    if q==nil||!ok||fn==nil||fn.Pkg()!=q.stock||len(q.pointerOwners)==0{return false}
    sig,ok:=fn.Type().(*types.Signature)
    if !ok||sig.Recv()==nil{return false}
    ptr,ok:=types.Unalias(sig.Recv().Type()).(*types.Pointer)
    if !ok{return false}
    n,ok:=types.Unalias(ptr.Elem()).(*types.Named)
    if !ok{return false}
    for _,owner:=range q.pointerOwners{if n.Origin()==owner.origin{return true}}
    return false
}

func(q *typedIRAtomicUint64Provider) preparePointerOwners()error{
    if q==nil||q.program==nil||q.stock==nil||q.int64Owner==nil{return fmt.Errorf("missing checked stock atomic Pointer prerequisites")}
    p:=q.program
    obj,_:=q.stock.Scope().Lookup("Pointer").(*types.TypeName)
    if obj==nil{return nil}
    origin,ok:=obj.Type().(*types.Named)
    if !ok||obj.Pkg()!=q.stock||obj.IsAlias()||origin.Obj()!=obj||origin.Origin()!=origin||typedIRParamLen(origin.TypeParams())!=1{
        return fmt.Errorf("different canonical stock Pointer declaration")
    }
    for _,row:=range p.Types[1:]{
        if row.Go==nil{continue}
        n,ok:=types.Unalias(row.Go).(*types.Named)
        if !ok||n.Origin()!=origin{continue}
        if n.Obj()!=obj||n==origin||n.TypeArgs().Len()!=1{return fmt.Errorf("uninstantiated canonical stock Pointer owner")}
        elem:=types.Unalias(n.TypeArgs().At(0))
        facts,ok:=concreteGoMemoryLayout(elem,p.GoSizes)
        if !ok||facts.Width<=0{return fmt.Errorf("canonical stock Pointer requires concrete ordinary nonzero-size pointee")}
        record,ok:=n.Underlying().(*types.Struct)
        if !ok||record.NumFields()!=3{return fmt.Errorf("different actual instantiated stock Pointer layout")}
        marker:=record.Field(0)
        arr,ok:=types.Unalias(marker.Type()).(*types.Array)
        if !ok||arr.Len()!=0||marker.Pkg()!=q.stock||marker.Name()!="_"||marker.Embedded()||record.Tag(0)!=""{
            return fmt.Errorf("different canonical stock Pointer generic marker")
        }
        mptr,ok:=types.Unalias(arr.Elem()).(*types.Pointer)
        if !ok||!types.Identical(mptr.Elem(),elem){return fmt.Errorf("different canonical stock Pointer marker pointee")}
        nocopy:=record.Field(1)
        if nocopy.Pkg()!=q.stock||nocopy.Name()!="_"||nocopy.Embedded()||record.Tag(1)!=""||
            !types.Identical(types.Unalias(nocopy.Type()),q.int64Owner.markers[0]){
            return fmt.Errorf("different canonical stock Pointer noCopy marker")
        }
        value:=record.Field(2)
        if value.Pkg()!=q.stock||value.Name()!="v"||value.Embedded()||record.Tag(2)!=""||
            !types.Identical(value.Type(),types.Typ[types.UnsafePointer]){
            return fmt.Errorf("different canonical stock Pointer private storage")
        }
        var elemID IRTypeID
        for _,t:=range p.Types[1:]{if t.Go!=nil&&types.Identical(t.Go,elem){
            if elemID!=0{return fmt.Errorf("ambiguous actual stock Pointer pointee type")}
            elemID=t.ID
        }}
        if elemID==0||row.ID==0{return fmt.Errorf("missing actual stock Pointer concrete type IDs")}
        if q.pointerOwners==nil{q.pointerOwners=map[IRTypeID]*typedIRAtomicPointerOwner{}}
        q.pointerOwners[row.ID]=&typedIRAtomicPointerOwner{id:row.ID,named:n,pointer:types.NewPointer(n),elem:elem,elemID:elemID,origin:origin}
    }
    if len(q.pointerOwners)==0{return nil}
    for _,o:=range q.pointerOwners{
        if !q.pointerAllowedType(o.elem,false,map[types.Type]bool{})&&!q.pointerRecursiveLocalOwner(o){
            return q.pointerRecursiveRecordShapeReject(o)
        }
    }
    return q.checkPointerOwnerProgram()
}

// A by-value aggregate containing an owner would copy the atomic slot.
// A pointer to such an aggregate is only an address/header. The
// admitted source never loads or transfers an owner-bearing value.
func(q *typedIRAtomicUint64Provider) pointerBearingValue(t types.Type)bool{
    seen:=map[types.Type]bool{}
    var visit func(types.Type)bool
    visit=func(t types.Type)bool{
        if t==nil{return false}
        t=types.Unalias(t)
        if q.pointerOwnerType(t)!=nil{return true}
        if seen[t]{return false};seen[t]=true
        switch x:=t.(type){
        case *types.Named:return visit(x.Underlying())
        case *types.Struct:
            for j:=0;j<x.NumFields();j++{if visit(x.Field(j).Type()){return true}}
        case *types.Array:return visit(x.Elem())
        case *types.Tuple:
            for j:=0;j<x.Len();j++{if visit(x.At(j).Type()){return true}}
        }
        return false
    }
    return visit(t)
}

// The exact private owner is an opaque leaf only for source/IR checks;
// its checked actual unexported unsafe field is never licensed by
// ordinary type traversal. Arrays/slices/maps of by-value owners and
// all channel storage remain outside this scoped operation family.
func(q *typedIRAtomicUint64Provider) pointerAllowedType(raw types.Type,allowOwner bool,seen map[types.Type]bool)bool{
    if raw==nil{return false}
    t:=types.Unalias(raw)
    if q.pointerOwnerType(t)!=nil{return allowOwner}
    if seen[t]{return true};seen[t]=true
    allowed:=func(t types.Type)bool{return q.pointerAllowedType(t,allowOwner,seen)}
    switch x:=t.(type){
    case *types.Basic:return x.Kind()!=types.UnsafePointer&&x.Kind()!=types.Invalid
    case *types.Named:
        if !allowOwner&&x.Obj()!=nil&&x.Obj().Pkg()==q.stock{return false}
        if typedIRParamLen(x.TypeParams())!=x.TypeArgs().Len(){return false}
        for j:=0;j<x.TypeArgs().Len();j++{if !allowed(x.TypeArgs().At(j)){return false}}
        return allowed(x.Underlying())
    case *types.Pointer:return allowed(x.Elem())
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{if !allowed(x.Field(j).Type()){return false}};return true
    case *types.Array:return !q.pointerBearingValue(x.Elem())&&allowed(x.Elem())
    case *types.Slice:return !q.pointerBearingValue(x.Elem())&&allowed(x.Elem())
    case *types.Map:return !q.pointerBearingValue(x.Key())&&!q.pointerBearingValue(x.Elem())&&allowed(x.Key())&&allowed(x.Elem())
    case *types.Tuple:
        for j:=0;j<x.Len();j++{if !allowed(x.At(j).Type()){return false}};return true
    case *types.Signature:
        if typedIRParamLen(x.TypeParams())!=0{return false}
        for _,tuple:=range []*types.Tuple{x.Params(),x.Results()}{
            for j:=0;j<tuple.Len();j++{if q.pointerBearingValue(tuple.At(j).Type())||!allowed(tuple.At(j).Type()){return false}}
        }
        return true
    case *types.Interface:
        x.Complete()
        if !x.IsMethodSet(){return false}
        for j:=0;j<x.NumMethods();j++{if !allowed(x.Method(j).Type()){return false}};return true
    default:return false
    }
}

// The ordinary lowerer gives a source var declaration its own fresh
// local slot by emitting Declare, Zero, Store in order. This one actual
// zero value is not an observable by-value owner transfer: its only
// use initializes the exact declared slot. Every other owner-bearing
// SSA producer and value place use remains outside the admitted domain.
func(q *typedIRAtomicUint64Provider) pointerInitialOwnerZeros(f *IRFunction)map[IRValueID]IRPlaceID{
    result:=map[IRValueID]IRPlaceID{}
    if q==nil||q.program==nil||q.bindings==nil||q.bindings.Graph==nil||f==nil||f.Decl==nil||
        f.Body!=f.Decl.Body||f.InitOwner||f.Closure!=0||f.Entry==0||int(f.Entry)>=len(f.Blocks){return result}
    p,b:=q.program,q.bindings
    caller:=b.Graph.Instance(f.Instance)
    if caller==nil||caller.Decl!=f.Decl||caller.Package==nil||caller.Package.Info==nil||
        b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f{return result}
    info:=caller.Package.Info
    // Every execution of an original checked local declaration gets
    // its own fresh slot from the ordinary Declare operation. The same
    // adjacent one-use zero initialization proof applies inside a
    // branch or loop block; no later reset or value copy is admitted.
    for k,block:=range f.Blocks[1:]{
        if block.ID!=IRBlockID(k+1){return map[IRValueID]IRPlaceID{}}
        for j:=1;j+1<len(block.Instrs);j++{
        d,z,w:=block.Instrs[j-1],block.Instrs[j],block.Instrs[j+1]
        if z.Op!=IRZero||z.Type==0||int(z.Type)>=len(p.Types)||!q.pointerBearingValue(p.Types[z.Type].Go)||
            len(z.Results)!=1||len(z.Inputs)!=0||len(z.Places)!=0||z.Symbol!=0||z.Callee!=0||z.Instance!=0||z.Closure!=0||
            d.Op!=IRDeclare||d.Type!=z.Type||d.Symbol==0||int(d.Symbol)>=len(p.Symbols)||d.Span!=z.Span||
            len(d.Results)!=0||len(d.Inputs)!=0||len(d.Places)!=0||d.Callee!=0||d.Instance!=0||d.Closure!=0||
            w.Op!=IRStore||w.Span!=z.Span||len(w.Inputs)!=1||w.Inputs[0]!=z.Results[0]||len(w.Places)!=1||
            len(w.Results)!=0||w.Symbol!=0||w.Callee!=0||w.Instance!=0||w.Closure!=0{continue}
        value,placeID:=z.Results[0],w.Places[0]
        if value==0||int(value)>=len(f.Values)||f.Values[value].ID!=value||f.Values[value].Type!=z.Type||
            f.Values[value].Span!=z.Span||placeID==0||int(placeID)>=len(f.Places){continue}
        place:=f.Places[placeID]
        symbol:=p.Symbols[d.Symbol]
        obj,ok:=symbol.Object.(*types.Var)
        if !ok||obj==nil||symbol.Global||symbol.External||symbol.Type!=z.Type||
            !types.Identical(obj.Type(),p.Types[z.Type].Go)||b.locals[f.Instance][obj]!=d.Symbol||
            place.ID!=placeID||place.Kind!=IRPlaceSymbol||place.Symbol!=d.Symbol||place.Type!=z.Type||
            place.Span!=z.Span||place.Parent!=0||place.Base!=0||place.Index!=0{continue}
        locals:=0
        for _,s:=range f.Locals{if s==d.Symbol{locals++}}
        if locals!=1||f.Receiver==d.Symbol{continue}
        forbidden:=false
        for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Captures,f.CapturedCells}{
            for _,s:=range group{if s==d.Symbol{forbidden=true}}
        }
        if forbidden{continue}
        // Rejoin the exact checked explicit no-initializer var spec
        // rather than accepting arbitrary zero-typed IR at this span.
        sourceCount:=0
        ast.Inspect(f.Body,func(n ast.Node)bool{
            decl,ok:=n.(*ast.DeclStmt)
            if !ok{return true}
            group,ok:=decl.Decl.(*ast.GenDecl)
            if !ok||group.Tok!=token.VAR{return true}
            for _,raw:=range group.Specs{
                s,ok:=raw.(*ast.ValueSpec)
                if !ok||s.Type==nil||len(s.Values)!=0||len(s.Names)!=1||p.SpanNode(s)!=z.Span{continue}
                if info.Defs[s.Names[0]]==obj&&types.Identical(info.TypeOf(s.Type),obj.Type()){sourceCount++}
            }
            return true
        })
        if sourceCount!=1{continue}
        // Single actual declaration/producer/use census, including
        // evaluated place operands and terminators. No later reset or
        // by-value owner movement can borrow this initialization token.
        decls,producers,uses:=0,0,0
        for _,bb:=range f.Blocks[1:]{
            for _,i:=range bb.Instrs{
                if i.Op==IRDeclare&&i.Symbol==d.Symbol{decls++}
                for _,v:=range i.Results{if v==value{producers++}}
                for _,v:=range i.Inputs{if v==value{uses++}}
                if i.Callee==value{uses++}
                if len(i.SelectCases)!=0{forbidden=true}
            }
            for _,v:=range bb.Term.Inputs{if v==value{uses++}}
        }
        for _,pl:=range f.Places[1:]{if pl.Base==value||pl.Index==value{forbidden=true}}
        if forbidden||decls!=1||producers!=1||uses!=1||result[value]!=0{continue}
        result[value]=placeID
        }
    }
    return result
}

// Check actual runtime type/operation use, not merely the existence of
// a named stock type in the source type table. A canonical owner or a
// by-value record containing it may be initialized in an ordinary local
// slot or omitted zero field of a freshly allocated pointer composite;
// its address can be sampled, but its value is never copied or exposed.
func(q *typedIRAtomicUint64Provider) checkPointerOwnerProgram()error{
    p,b:=q.program,q.bindings
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||p.Entry==0||len(p.TestRoots)!=0||
        p.archiveSource!=nil||p.manualPlan!=nil||p.manualResourcePlan!=nil||p.manualOrdinaryResources!=nil||
        p.ownedV7!=nil||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||
        p.manualLocalResourceSource!=nil||p.manualLocalResourcePlan!=nil||p.externalPlan!=nil||
        p.dependencyCapsuleInput!=nil||p.localSourceDisposition!=nil||p.selectedSourceDispositions!=nil||
        p.privateBoundedValueAppend!=nil||p.privateBoundedValueAppendPhases!=nil||
        b.Graph.archiveCutObservation!=nil||b.Graph.manualPlan!=nil{
        return fmt.Errorf("stock Pointer requires distinct ordinary sequential command source/IR")
    }
    goType:=func(id IRTypeID)types.Type{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil}
        return p.Types[id].Go
    }
    good:=func(t types.Type)bool{return q.pointerAllowedType(t,true,map[types.Type]bool{})}
    // Globals/captures cannot even hide an owner behind a pointer. The
    // checked local method shape is the only pointer custody here.
    mentions:=func(raw types.Type)bool{
        seen:=map[types.Type]bool{}
        var visit func(types.Type)bool
        visit=func(t types.Type)bool{
            if t==nil{return false};t=types.Unalias(t)
            if q.pointerOwnerType(t)!=nil{return true}
            if seen[t]{return false};seen[t]=true
            switch x:=t.(type){
            case *types.Named:return visit(x.Underlying())
            case *types.Pointer:return visit(x.Elem())
            case *types.Struct:
                for j:=0;j<x.NumFields();j++{if visit(x.Field(j).Type()){return true}}
            case *types.Array:return visit(x.Elem())
            case *types.Slice:return visit(x.Elem())
            case *types.Map:return visit(x.Key())||visit(x.Elem())
            case *types.Chan:return visit(x.Elem())
            case *types.Tuple:
                for j:=0;j<x.Len();j++{if visit(x.At(j).Type()){return true}}
            case *types.Signature:
                return visit(x.Params())||visit(x.Results())
            }
            return false
        }
        return visit(raw)
    }
    symbolType:=func(id IRSymbolID)types.Type{
        if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return nil}
        return goType(p.Symbols[id].Type)
    }
    for _,pkg:=range p.Packages[1:]{for _,id:=range pkg.Globals{
        t:=symbolType(id)
        if q.pointerOwnerFieldShape(t)!=nil||q.pointerOwnerFieldPointer(t)!=nil{return q.pointerFieldSliceSymbolReject(id)}
        if !good(t)||mentions(t){return fmt.Errorf("stock Pointer ordinary scope refuses global owner or unsafe storage")}
    }}
    borrowPlan,err:=q.pointerDirectBorrowPlan()
    if err!=nil{return err}
    recursiveOwners:=map[*typedIRAtomicPointerOwner]int{}
    for _,f:=range p.Functions{
        borrowed:=borrowPlan.formal(f)
        if borrowed!=nil&&(!borrowed.sealed||borrowed.frame!=f){return fmt.Errorf("stock Pointer direct borrow formal proof differs")}
        if f!=nil&&q.pointerOwnerFieldSignature(goType(f.Signature))&&borrowed==nil{return q.pointerFieldSliceReject(f.Decl)}
        if f==nil||f.ManualAdapter!=0||f.localResource!=nil||(!good(goType(f.Signature))&&borrowed==nil){
            return fmt.Errorf("stock Pointer ordinary scope requires checked concrete function signature")
        }
        for _,group:=range [][]IRSymbolID{f.Params,f.Results}{
            for _,id:=range group{
                if borrowed!=nil&&id==borrowed.slot{continue}
                t:=symbolType(id)
                if !good(t)||q.pointerBearingValue(t){return fmt.Errorf("stock Pointer refuses a by-value owner formal")}
            }
        }
        if f.Receiver!=0{
            t:=symbolType(f.Receiver)
            if q.pointerOwnerFieldShape(t)!=nil||q.pointerOwnerFieldPointer(t)!=nil{return q.pointerFieldSliceReject(f.Decl)}
            if !good(t)||q.pointerBearingValue(t){return fmt.Errorf("stock Pointer refuses a by-value owner receiver")}
        }
        for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells}{
            for _,id:=range group{
                t:=symbolType(id)
                if q.pointerOwnerFieldShape(t)!=nil||q.pointerOwnerFieldPointer(t)!=nil{return q.pointerFieldSliceSymbolReject(id)}
                if !good(t)||mentions(t){return fmt.Errorf("stock Pointer refuses captured owner custody")}
            }
        }
        // A direct owner-element slice is not an ordinary recursive type.
        // Its exact local header/address proof is separate from all other
        // owner-bearing source/IR storage and never changes that type walk.
        fieldProof,err:=q.pointerFieldSliceFrameWithDirectBorrow(f,borrowPlan.frame(f))
        if err!=nil{return err}
        sliceProof,err:=q.pointerSliceFrameWithField(f,fieldProof)
        if err!=nil{return err}
        var recursive *typedIRAtomicPointerRecursiveFrame
        if fieldProof!=nil&&fieldProof.recursive!=nil{
            recursive=fieldProof.recursive
            if recursive.frame!=f||!q.pointerRecursiveLocalOwner(recursive.owner){return fmt.Errorf("stock Pointer recursive local frame proof differs")}
            if err:=q.pointerRecursiveAcyclic(f,fieldProof,sliceProof);err!=nil{return err}
            recursiveOwners[recursive.owner]++
        }
        for _,id:=range f.Locals{
            // Exact actual retained canonical recursive callable slot,
            // not a general signature/type admission.
            if recursive!=nil&&recursive.callableLocals[id]{continue}
            t:=symbolType(id)
            if q.pointerOwnerFieldPointer(t)!=nil{
                if fieldProof==nil||fieldProof.locals[id]==nil{return fmt.Errorf("stock Pointer fixed owner field slice proof differs from actual checked local")}
            }else if q.pointerOwnerSlice(t)!=nil{
                if sliceProof==nil||sliceProof.locals[id]==nil{return fmt.Errorf("stock Pointer fixed owner slice has unproved source/IR use")}
            }else if !good(t){return fmt.Errorf("stock Pointer refuses unsupported ordinary local storage")}
        }
        initialZeros:=q.pointerInitialOwnerZeros(f)
        for _,v:=range f.Values[1:]{
            if recursive!=nil&&recursive.callableValues[v.ID]{continue}
            t:=goType(v.Type)
            if q.pointerOwnerFieldPointer(t)!=nil{
                if fieldProof==nil||!fieldProof.values[v.ID]{return fmt.Errorf("stock Pointer fixed owner field slice proof differs from actual checked value")}
            }else if q.pointerOwnerSlice(t)!=nil{
                if sliceProof==nil||!sliceProof.values[v.ID]{return irUnsupported(v.Span,"stock Pointer fixed owner slice has unproved source/IR use")}
            }else if !good(t)||q.pointerBearingValue(t)&&initialZeros[v.ID]==0{
                return irUnsupported(v.Span,"stock Pointer refuses an unsafe or by-value owner SSA value")
            }
        }
        for _,place:=range f.Places[1:]{
            if recursive!=nil&&recursive.callablePlaces[place.ID]{continue}
            placeGoType:=goType(place.Type)
            if q.pointerOwnerFieldPointer(placeGoType)!=nil||q.pointerOwnerFieldShape(placeGoType)!=nil{
                if fieldProof==nil||!fieldProof.places[place.ID]{return fmt.Errorf("stock Pointer fixed owner field slice proof differs from actual checked place")}
            }else if q.pointerOwnerSlice(placeGoType)!=nil{
                if sliceProof==nil||!sliceProof.places[place.ID]{return irUnsupported(place.Span,"stock Pointer fixed owner slice has unproved source/IR use")}
            }else if !good(placeGoType){return irUnsupported(place.Span,"stock Pointer refuses unsafe/unsupported ordinary place")}
            if place.Kind!=IRPlaceField{continue}
            var t types.Type
            if place.Parent!=0{
                if int(place.Parent)>=len(f.Places){return irUnsupported(place.Span,"invalid ordinary field parent")}
                t=goType(f.Places[place.Parent].Type)
            }else if place.Base!=0&&int(place.Base)<len(f.Values){
                t=goType(f.Values[place.Base].Type)
            }
            if t==nil{return irUnsupported(place.Span,"missing actual ordinary field base")}
            for _,index:=range place.Field{
                if ptr,ok:=types.Unalias(t).(*types.Pointer);ok{t=ptr.Elem()}
                if q.pointerOwnerType(t)!=nil{return irUnsupported(place.Span,"stock Pointer private record field is not an ordinary place")}
                record,ok:=types.Unalias(t).Underlying().(*types.Struct)
                if !ok||index<0||index>=record.NumFields(){return irUnsupported(place.Span,"invalid checked ordinary field route")}
                t=record.Field(index).Type()
            }
        }
        for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
            switch i.Op{
            case IRGo,IRGoMethod,IRGoClosure,IRGoIndirect,IRChanSend,IRChanRecv,IRSelectReady,IRSelectChoose,IRSelectDeadlock,IRSelectCommit:
                return irUnsupported(i.Span,"stock Pointer private sequential owner does not admit concurrent/channel operations")
            }
            for _,id:=range i.Places{
                if id==0||int(id)>=len(f.Places){return irUnsupported(i.Span,"invalid checked ordinary place operand")}
                initialStore:=i.Op==IRStore&&len(i.Inputs)==1&&len(i.Places)==1&&initialZeros[i.Inputs[0]]==id
                if q.pointerBearingValue(goType(f.Places[id].Type))&&i.Op!=IRAddress&&!initialStore{
                    return irUnsupported(i.Span,"stock Pointer owner or containing record is address-only, not a value transfer")
                }
            }
            switch i.Op{
            case IRBox,IRConvert,IRCallInterface:
                for _,v:=range i.Inputs{
                    if v==0||int(v)>=len(f.Values)||mentions(goType(f.Values[v].Type)){
                        return irUnsupported(i.Span,"stock Pointer owner alias cannot enter an interface, conversion, or dynamic source route")
                    }
                }
            case IRCall:
                for _,v:=range i.Inputs{
                    if v==0||int(v)>=len(f.Values){return irUnsupported(i.Span,"invalid ordinary call operand")}
                    if mentions(goType(f.Values[v].Type)){
                        if recursive!=nil&&recursive.allowsCallInput(f,block.ID,j,i,v){continue}
                        if borrowPlan!=nil&&borrowPlan.targets[i.Instance]!=nil{
                            if !borrowPlan.admitsCall(f,block.ID,j,i,v){return irUnsupported(i.Span,"stock Pointer direct borrowed call lacks exact caller ownership")}
                            continue
                        }
                        inst:=b.Graph.Instance(i.Instance)
                        if inst==nil||inst.External||inst.Manual!=nil||inst.LocalResource!=nil{
                            return irUnsupported(i.Span,"stock Pointer owner pointer cannot enter an opaque or indirect argument route")
                        }
                    }
                }
            case IRMethodRef:
                if len(i.Inputs)==1&&i.Inputs[0]!=0&&int(i.Inputs[0])<len(f.Values)&&mentions(goType(f.Values[i.Inputs[0]].Type)){
                    inst:=b.Graph.Instance(i.Instance)
                    if inst==nil||inst.Manual!=nil||inst.LocalResource!=nil||inst.External&&!q.pointerMethodCandidate(q.symbol(i.Symbol)){
                        return irUnsupported(i.Span,"stock Pointer owner method receiver lacks a checked local/canonical target")
                    }
                    if err:=q.checkPointerLocalCallable(f,i);err!=nil{return err}
                }
            }
            if i.Op==IRComposite{
                for _,v:=range i.Results{
                    if v==0||int(v)>=len(f.Values){return irUnsupported(i.Span,"invalid ordinary composite result")}
                    if ptr,ok:=types.Unalias(goType(f.Values[v].Type)).(*types.Pointer);ok&&q.pointerOwnerType(ptr.Elem())!=nil{
                        return irUnsupported(i.Span,"stock Pointer private owner supports zero declaration/new, not direct record composite")
                    }
                }
            }
        }}
        for _,block:=range f.Blocks[1:]{
            if block.Term.Kind!=IRReturn{continue}
            for _,v:=range block.Term.Inputs{
                if v==0||int(v)>=len(f.Values)||mentions(goType(f.Values[v].Type)){
                    return irUnsupported(block.Term.Span,"stock Pointer owner pointer cannot escape as a return")
                }
            }
            if block.Term.UseResultSlots{
                for _,id:=range f.Results{if mentions(symbolType(id)){return irUnsupported(block.Term.Span,"stock Pointer owner result slot cannot escape")}}
            }
        }
    }
    // The recursive carrier shape alone never creates source
    // authority. Exactly one actual checked local recursive frame must
    // rejoin every such selected owner, with all call/identity uses
    // independently proved above; no unknown recursive dereference.
    for _,owner:=range q.pointerOwners{
        if q.pointerRecursiveLocalOwner(owner)&&recursiveOwners[owner]!=1{
            return fmt.Errorf("stock Pointer recursive local owner has no unique actual fixed field frame")
        }
    }
    return nil
}

// A sampled owner pointer can enter a generated bound callable only
// for direct invocation in its checked ordinary frame. A retained
// local method value is allowed when its sole store and later loads
// are explicitly checked; no global/return/interface/capture escape.
func(q *typedIRAtomicUint64Provider) checkPointerLocalCallable(f *IRFunction,method IRInstr)error{
    fail:=func()error{return irUnsupported(method.Span,"stock Pointer local bound owner callable escapes or has unproved use")}
    if f==nil||len(method.Results)!=1||method.Results[0]==0{return fail()}
    type point struct{block IRBlockID;index int;i IRInstr}
    findUse:=func(v IRValueID)(point,bool){
        var use point
        count:=0
        for _,block:=range f.Blocks[1:]{
            for j,i:=range block.Instrs{
                for _,arg:=range i.Inputs{if arg==v{use=point{block.ID,j,i};count++}}
                if i.Callee==v{use=point{block.ID,j,i};count++}
            }
            for _,arg:=range block.Term.Inputs{if arg==v{return point{},false}}
        }
        for _,place:=range f.Places[1:]{if place.Base==v||place.Index==v{return point{},false}}
        return use,count==1
    }
    result:=method.Results[0]
    use,ok:=findUse(result)
    if !ok{return fail()}
    if use.i.Op==IRCall&&use.i.Callee==result{return nil}
    if use.i.Op!=IRStore||len(use.i.Inputs)!=1||use.i.Inputs[0]!=result||len(use.i.Places)!=1{return fail()}
    id:=use.i.Places[0]
    if id==0||int(id)>=len(f.Places){return fail()}
    place:=f.Places[id]
    if place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(q.program.Symbols){return fail()}
    slot:=place.Symbol
    symbol:=q.program.Symbols[slot]
    obj,ok:=symbol.Object.(*types.Var)
    if !ok||symbol.Global||symbol.External||q.bindings.locals[f.Instance][obj]!=slot{return fail()}
    local:=false
    for _,s:=range f.Locals{if s==slot{local=true}}
    if !local{return fail()}
    for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells,f.Params,f.Results}{
        for _,s:=range group{if s==slot{return fail()}}
    }
    // No escaped address, reassignment, indirect place path or
    // non-invoking read of this particular retained callable.
    reads:=0
    for _,block:=range f.Blocks[1:]{for j,i:=range block.Instrs{
        if i.Symbol==slot&&i.Op!=IRDeclare{return fail()}
        for _,placeID:=range i.Places{
            if placeID==0||int(placeID)>=len(f.Places){return fail()}
            pl:=f.Places[placeID]
            root:=pl
            for root.Parent!=0{
                if int(root.Parent)>=len(f.Places)||root.Parent>=root.ID{return fail()}
                root=f.Places[root.Parent]
            }
            if root.Symbol!=slot{continue}
            if pl.Kind!=IRPlaceSymbol||pl.Symbol!=slot{return fail()}
            if block.ID==use.block&&j==use.index&&i.Op==IRStore{continue}
            if i.Op!=IRLoad||len(i.Results)!=1||block.ID!=use.block||j<=use.index{return fail()}
            call,ok:=findUse(i.Results[0])
            if !ok||call.block!=block.ID||call.index<=j||call.i.Op!=IRCall||call.i.Callee!=i.Results[0]{return fail()}
            reads++
        }
    }}
    if reads==0{return fail()}
    return nil
}

type typedIRAtomicPointerMethodPlan struct{
    owner *typedIRAtomicPointerOwner
    sig *types.Signature
    op string
}

// Direct ordinary receiver only. Rejoin the original checked selection
// with the actual concrete external method instance; the generic origin
// signature by itself is not an instantiated callable ABI.
func(q *typedIRAtomicUint64Provider) checkPointerRef(f *IRFunction,i IRInstr)(*typedIRAtomicPointerMethodPlan,error){
    fail:=func(detail string)(*typedIRAtomicPointerMethodPlan,error){return nil,irUnsupported(i.Span,"typed sequential stock Pointer: "+detail)}
    if q==nil||q.program==nil||q.bindings==nil||q.bindings.Program!=q.program||q.bindings.Graph==nil||f==nil||
        f.Decl==nil||f.Body!=f.Decl.Body||f.InitOwner||f.Closure!=0||i.Op!=IRMethodRef||i.Receiver!=IRReceiverPointer||
        i.DeclaringReceiver!=0||len(i.FieldPath)!=0||i.Instance==0||i.Callee!=0||i.Closure!=0||i.Spread||i.Ellipsis||
        len(i.Inputs)!=1||len(i.Results)!=1||len(i.Places)!=0||i.Type==0||int(i.Type)>=len(q.program.Types){
        return fail("expected checked direct sampled canonical pointer method")
    }
    p,b:=q.program,q.bindings
    if b.functions[f.Instance]!=f.Symbol||p.Function(f.Symbol)!=f{return fail("actual ordinary caller frame")}
    ptrType:=typedIRMethodSiteValueType(p,f,i.Inputs[0])
    ptr,ok:=types.Unalias(ptrType).(*types.Pointer)
    if !ok{return fail("actual typed pointer receiver")}
    owner:=q.pointerOwnerType(ptr.Elem())
    if owner==nil||!types.Identical(ptr,owner.pointer){return fail("exact instantiated stock Pointer owner")}
    fn,ok:=q.symbol(i.Symbol).(*types.Func)
    if !ok||fn==nil||fn.Pkg()!=q.stock||fn.Origin()!=fn||!q.pointerMethodCandidate(fn){return fail("canonical stock Pointer method origin")}
    inst:=b.Graph.Instance(i.Instance)
    if inst==nil||!inst.External||inst.Origin!=fn||inst.Signature==nil||inst.Signature.Recv()==nil||
        b.functions[i.Instance]!=i.Symbol||len(inst.Args)!=1||!types.Identical(inst.Args[0],owner.elem)||
        !types.Identical(inst.Signature.Recv().Type(),owner.pointer)||
        typedIRParamLen(inst.Signature.TypeParams())!=0{return fail("actual concrete stock method instance and argument")}
    selected:=types.NewMethodSet(owner.pointer).Lookup(q.stock,fn.Name())
    if selected==nil||len(selected.Index())!=1{return fail("actual instantiated stock method set")}
    concrete,ok:=selected.Obj().(*types.Func)
    if !ok||concrete.Origin()!=fn||!types.Identical(concrete.Type(),inst.Signature){return fail("actual selected concrete stock method signature")}
    sig:=typedIRSignatureWithoutReceiver(inst.Signature)
    var params,results []types.Type
    value:=types.NewPointer(owner.elem)
    switch fn.Name(){
    case "Load":results=[]types.Type{value}
    case "Store":params=[]types.Type{value}
    case "Swap":params,results=[]types.Type{value},[]types.Type{value}
    case "CompareAndSwap":params,results=[]types.Type{value,value},[]types.Type{types.Typ[types.Bool]}
    default:return fail("unsupported canonical Pointer method")
    }
    if !irStdSignature(sig,false,params,results)||!typedIRStockBoundSignatureMatches(p.Types[i.Type].Go,sig){
        return fail("exact concrete atomic.Pointer callable signature")
    }
    result,err:=irInterfaceValueType(p,f,i.Results[0])
    if err!=nil||!typedIRStockBoundSignatureMatches(result,sig){return fail("actual retained concrete callable type")}
    caller:=b.Graph.Instance(f.Instance)
    if caller==nil||caller.Decl!=f.Decl||caller.Package==nil||caller.Package.Info==nil{return fail("actual checked caller declaration")}
    info:=caller.Package.Info
    var selector *ast.SelectorExpr
    count:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if s,ok:=n.(*ast.SelectorExpr);ok&&p.SpanNode(s)==i.Span{selector=s;count++}
        return true
    })
    if count!=1{return fail("actual unique source selector span")}
    ref,ok:=b.Graph.Resolve(f.Instance,selector)
    if !ok||ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Origin!=fn||ref.Instance!=i.Instance||
        ref.Selection==nil||ref.Selection!=info.Selections[selector]||ref.Selection.Kind()!=types.MethodVal||
        ref.ReceiverBase!=selector.X||ref.ReceiverMode!=typedIRPointerReceiver||len(ref.ReceiverPath)!=0||
        !types.Identical(ref.DeclaredReceiver,owner.pointer)||!typedIRStockBoundSignatureMatches(ref.Signature,sig){
        return fail("exact checked direct source selection")
    }
    baseType:=ref.ReceiverType
    if baseType==nil||!types.Identical(info.TypeOf(selector.X),baseType){return fail("actual checked receiver base type")}
    wantOp:=IRAddress
    if types.Identical(baseType,owner.pointer){wantOp=IRLoad}else if !types.Identical(baseType,owner.named){return fail("different direct receiver adaptation")}
    sampleCount:=0
    var sample IRInstr
    var sampleBlock IRBlockID
    sampleIndex:=-1
    for _,bb:=range f.Blocks[1:]{for j,op:=range bb.Instrs{
        if op.Op!=IRMethodRef||len(op.Results)!=1||op.Results[0]!=i.Results[0]{continue}
        if j==0{return fail("missing immediate actual sampled receiver")}
        sample=bb.Instrs[j-1];sampleBlock=bb.ID;sampleIndex=j-1;sampleCount++
    }}
    if sampleCount!=1||sample.Op!=wantOp||sample.Span!=i.Span||len(sample.Results)!=1||sample.Results[0]!=i.Inputs[0]||
        len(sample.Inputs)!=0||len(sample.Places)!=1||sample.Symbol!=0||sample.Instance!=0||sample.Callee!=0||
        sample.Places[0]==0||int(sample.Places[0])>=len(f.Places){return fail("actual direct receiver sampled before method binding")}
    place:=f.Places[sample.Places[0]]
    if place.Span!=p.SpanNode(selector.X)||place.Type==0||int(place.Type)>=len(p.Types)||!types.Identical(p.Types[place.Type].Go,baseType){
        return fail("actual receiver place type and source span")
    }
    localPlace:=func(place IRPlace,id *ast.Ident)bool{
        v,ok:=info.Uses[id].(*types.Var)
        if !ok||v==nil||place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||
            place.Parent!=0||place.Base!=0||place.Span!=p.SpanNode(id){return false}
        return b.locals[f.Instance][v]==place.Symbol&&p.Symbols[place.Symbol].Object==v
    }
    switch base:=ast.Unparen(selector.X).(type){
    case *ast.Ident:
        if !localPlace(place,base){return fail("actual original local receiver slot")}
    case *ast.SelectorExpr:
        field:=info.Selections[base]
        id,ok:=ast.Unparen(base.X).(*ast.Ident)
        if !ok||field==nil||field.Kind()!=types.FieldVal||len(field.Index())!=1||place.Kind!=IRPlaceField||
            len(place.Field)!=1||place.Field[0]!=field.Index()[0]||place.Parent==0||int(place.Parent)>=len(f.Places)||place.Base!=0{
            return fail("actual direct checked owner field place")
        }
        parent:=f.Places[place.Parent]
        if rootPtr,ok:=types.Unalias(info.TypeOf(base.X)).(*types.Pointer);ok{
            if parent.Kind!=IRPlaceDeref||parent.Base==0||parent.Type==0||int(parent.Type)>=len(p.Types)||
                !types.Identical(p.Types[parent.Type].Go,rootPtr.Elem()){return fail("actual owner field pointer base")}
            found:=0
            bb:=f.Blocks[sampleBlock]
            for j,op:=range bb.Instrs{
                if op.Op!=IRLoad||len(op.Results)!=1||op.Results[0]!=parent.Base{continue}
                if j>=sampleIndex||op.Span!=p.SpanNode(id)||len(op.Places)!=1||op.Places[0]==0||int(op.Places[0])>=len(f.Places)||!localPlace(f.Places[op.Places[0]],id){
                    return fail("actual original containing pointer source slot")
                }
                found++
            }
            if found!=1{return fail("actual unique containing pointer producer")}
        }else if !localPlace(parent,id){return fail("actual original containing local record slot")}
    case *ast.IndexExpr:
        sliceProof,e:=q.pointerSliceFrame(f)
        if e!=nil||sliceProof==nil||sliceProof.indices[place.ID]!=base||wantOp!=IRAddress||place.Kind!=IRPlaceIndex{
            return fail("actual original fixed owner-element slice indexed address")
        }
    default:return fail("unproved receiver expression outside direct local, direct field, or proved fixed owner slice index")
    }
    return &typedIRAtomicPointerMethodPlan{owner:owner,sig:sig,op:fn.Name()},nil
}

// No ordinary unsafe.Pointer type is rendered. Only the already
// prepared exact canonical instantiated record gets this private typed
// field and internal methods, independently of the Go layout facts.
func(q *typedIRAtomicUint64Provider) pointerRecordDecl(e irRustEmitter,id IRTypeID)(string,bool,error){
    owner:=q.pointerOwnerID(id)
    if owner==nil{return "",false,nil}
    if q.program!=e.p||q.source==nil||e.sharedPointers!=nil{return "",true,fmt.Errorf("unprepared or shared stock Pointer owner")}
    if _,ok:=concreteGoMemoryLayout(owner.named,e.p.GoSizes);!ok{return "",true,fmt.Errorf("invalid checked stock Pointer Go layout")}
    elem,err:=e.rustType(owner.elemID)
    if err!=nil{return "",true,err}
    value:="crate::go_memory::Ptr<"+elem+">"
    name:=e.memoryRecordName(id)
    var out strings.Builder
    fmt.Fprintf(&out,"#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct %s { __rg_pointer_value: %s }\n",name,value)
    fmt.Fprintf(&out,"impl %s {\n",name)
    fmt.Fprintf(&out,"    fn __rg_slot(receiver: &crate::go_memory::Ptr<Self>) -> crate::go_memory::Place<%s> { receiver.deref_place().field(2, |v| &v.__rg_pointer_value, |v| &mut v.__rg_pointer_value) }\n",value)
    fmt.Fprintf(&out,"    pub(crate) fn __rg_load(receiver: &crate::go_memory::Ptr<Self>) -> %s { Self::__rg_slot(receiver).load() }\n",value)
    fmt.Fprintf(&out,"    pub(crate) fn __rg_store(receiver: &crate::go_memory::Ptr<Self>, value: %s) { Self::__rg_slot(receiver).store(value); }\n",value)
    fmt.Fprintf(&out,"    pub(crate) fn __rg_swap(receiver: &crate::go_memory::Ptr<Self>, value: %s) -> %s { let slot = Self::__rg_slot(receiver); let previous = slot.load(); slot.store(value); previous }\n",value,value)
    fmt.Fprintf(&out,"    pub(crate) fn __rg_compare_and_swap(receiver: &crate::go_memory::Ptr<Self>, expected: %s, value: %s) -> bool { let slot = Self::__rg_slot(receiver); let matched = slot.load().same(&expected); if matched { slot.store(value); } matched }\n",value,value)
    out.WriteString("}\n")
    return out.String(),true,nil
}

func(q *typedIRAtomicUint64Provider) pointerInstruction(e irRustEmitter,i IRInstr)(string,bool,error){
    plan,err:=q.checkPointerRef(e.fn,i)
    if err!=nil{return "",true,err}
    if e.sharedPointers!=nil||q.source==nil{return "",true,irUnsupported(i.Span,"stock Pointer requires prepared ordinary sequential carrier")}
    recv,capture,callReceiver,err:=q.atomicMethodReceiver(e,i)
    if err!=nil{return "",true,err}
    ptr,ok:=e.memoryShape(recv)
    if !ok||ptr.Kind!=IRTypePointer||ptr.Elem!=plan.owner.id||callReceiver!=""{
        return "",true,irUnsupported(i.Span,"different actual sampled private stock Pointer carrier")
    }
    a,r,err:=e.interfaceMethodTypes(plan.sig)
    if err!=nil{return "",true,err}
    record:="crate::go_memory_types::"+e.memoryRecordName(plan.owner.id)
    var body string
    switch plan.op{
    case "Load":body=record+"::__rg_load(&receiver)"
    case "Store":body=record+"::__rg_store(&receiver, arguments.0)"
    case "Swap":body=record+"::__rg_swap(&receiver, arguments.0)"
    case "CompareAndSwap":body=record+"::__rg_compare_and_swap(&receiver, arguments.0, arguments.1)"
    default:return "",true,irUnsupported(i.Span,"missing prepared stock Pointer method")
    }
    expr:=fmt.Sprintf("{ %scrate::go_callable::Func::<%s,%s>::new(move |arguments: %s| -> %s { %s }) }",capture,a,r,a,r,body)
    return e.value(i.Results[0])+" = "+expr+";\n",true,nil
}
