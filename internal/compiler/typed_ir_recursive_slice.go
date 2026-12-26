package compiler

import (
    "fmt"
    "go/token"
    "go/types"
    "strings"
)

// Direct named-slice edges form a functional graph. Only actual checked
// nongeneric named slice rows in a closed SCC receive a nominal Rust
// shell. All nonrecursive named slice representations remain unchanged.
type typedIRRecursiveSliceMember struct {
    id, underlying, elem IRTypeID
    named *types.Named
}
type typedIRRecursiveSlicePlan struct {
    program *IRProgram
    members map[IRTypeID]typedIRRecursiveSliceMember
}

func typedIRRecursiveSliceMembers(p *IRProgram)map[IRTypeID]typedIRRecursiveSliceMember{
    candidates:=map[IRTypeID]typedIRRecursiveSliceMember{}
    if p==nil{return candidates}
    for index,row:=range p.Types{
        if index==0||row.ID!=IRTypeID(index)||row.Kind!=IRTypeNamed||row.Go==nil||
            row.Underlying==0||int(row.Underlying)>=len(p.Types){continue}
        n,ok:=types.Unalias(row.Go).(*types.Named)
        if !ok||n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0{continue}
        goSlice,ok:=n.Underlying().(*types.Slice)
        u:=p.Types[row.Underlying]
        if !ok||u.ID!=row.Underlying||u.Kind!=IRTypeSlice||u.Go==nil||
            !types.Identical(goSlice,u.Go)||u.Elem==0||int(u.Elem)>=len(p.Types){continue}
        elem:=p.Types[u.Elem]
        if elem.ID!=u.Elem||elem.Kind!=IRTypeNamed||elem.Go==nil||
            !types.Identical(goSlice.Elem(),elem.Go){continue}
        candidates[row.ID]=typedIRRecursiveSliceMember{row.ID,row.Underlying,u.Elem,n}
    }
    members:=map[IRTypeID]typedIRRecursiveSliceMember{}
    complete:=map[IRTypeID]bool{}
    for start:=range candidates{
        path:=[]IRTypeID{}
        index:=map[IRTypeID]int{}
        for at:=start;at!=0;{
            if complete[at]{break}
            if n,ok:=index[at];ok{
                for _,id:=range path[n:]{members[id]=candidates[id]}
                break
            }
            row,ok:=candidates[at];if !ok{break}
            index[at]=len(path);path=append(path,at);at=row.elem
        }
        for _,id:=range path{complete[id]=true}
    }
    return members
}

func(r *typedIRRecursiveSlicePlan)relatedGo(t types.Type,seen map[types.Type]bool)bool{
    if t==nil{return false}
    t=types.Unalias(t)
    if seen[t]{return false};seen[t]=true
    for _,m:=range r.members{if types.Identical(t,m.named){return true}}
    has:=func(v types.Type)bool{return r.relatedGo(v,seen)}
    switch x:=t.Underlying().(type){
    case *types.Array:return has(x.Elem())
    case *types.Slice:return has(x.Elem())
    case *types.Pointer:return has(x.Elem())
    case *types.Map:return has(x.Key())||has(x.Elem())
    case *types.Chan:return has(x.Elem())
    case *types.Struct:
        for j:=0;j<x.NumFields();j++{if has(x.Field(j).Type()){return true}}
    case *types.Tuple:
        for j:=0;j<x.Len();j++{if has(x.At(j).Type()){return true}}
    case *types.Signature:return (x.Recv()!=nil&&has(x.Recv().Type()))||has(x.Params())||has(x.Results())
    case *types.Interface:
        for j:=0;j<x.NumMethods();j++{if has(x.Method(j).Type()){return true}}
        for j:=0;j<x.NumEmbeddeds();j++{if has(x.EmbeddedType(j)){return true}}
    case *types.Union:
        for j:=0;j<x.Len();j++{if has(x.Term(j).Type()){return true}}
    }
    return false
}

// A nominal shell closes only its checked slice cycle. Outside that
// boundary, require finite ordinary addressable/value storage, with no
// hidden interface, map, channel, callable or generic carrier.
func(r *typedIRRecursiveSlicePlan)finite(t types.Type,active,done map[types.Type]bool)bool{
    if t==nil{return false}
    t=types.Unalias(t)
    for _,m:=range r.members{if types.Identical(t,m.named){return true}}
    if done[t]{return true}
    if active[t]{return false}
    if n,ok:=t.(*types.Named);ok&&(n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0){return false}
    active[t]=true;defer delete(active,t)
    check:=func(v types.Type)bool{return r.finite(v,active,done)}
    ok:=false
    switch x:=t.Underlying().(type){
    case *types.Basic:
        switch x.Kind(){
        case types.Bool,types.String,types.Int,types.Int8,types.Int16,types.Int32,types.Int64,
            types.Uint,types.Uint8,types.Uint16,types.Uint32,types.Uint64,types.Float32,types.Float64:
            ok=true
        }
    case *types.Array:ok=check(x.Elem())
    case *types.Slice:ok=check(x.Elem())
    case *types.Pointer:ok=check(x.Elem())&&r.program.GoSizes!=nil&&r.program.GoSizes.Sizeof(x.Elem())>0
    case *types.Struct:
        ok=true
        for j:=0;j<x.NumFields();j++{if !check(x.Field(j).Type()){ok=false;break}}
    }
    if ok{done[t]=true};return ok
}

func prepareTypedIRRecursiveSlices(p *IRProgram,shared *typedIRSharedPointerPlan,bindings ...*typedIRInstanceBindings)(*typedIRRecursiveSlicePlan,error){
    return prepareTypedIRRecursiveSlicesAudit(p,shared,nil,bindings...)
}

// Optional source-only audit reports the first conservative census refusal without changing normal diagnostics or admission.
func prepareTypedIRRecursiveSlicesAudit(p *IRProgram,shared *typedIRSharedPointerPlan,audit *string,bindings ...*typedIRInstanceBindings)(*typedIRRecursiveSlicePlan,error){
    members:=typedIRRecursiveSliceMembers(p)
    if len(members)==0{return nil,nil}
    r:=&typedIRRecursiveSlicePlan{program:p,members:members}
    bad:=func(reason string)error{if audit!=nil&&*audit==""{*audit=reason};return fmt.Errorf("recursive named slices require the checked ordinary finite nominal-slice and immediate-method ownership profile")}
    var b *typedIRInstanceBindings
    if len(bindings)>1{return nil,bad("binding count")}
    if len(bindings)==1{b=bindings[0];if b==nil||b.Program!=p{return nil,bad("binding identity")}}
    if !typedIRChannelOrdinaryOwnership(p)||shared!=nil||p.ownedV7!=nil||p.Entry==0||len(p.TestRoots)!=0||
        p.GoSizes==nil||p.IntBits!=64{return nil,bad("ordinary ownership")}
    for j,pkg:=range p.Packages{
        if j==0{continue}
        if pkg.Source==nil||pkg.Source.Type==nil||len(pkg.Source.Type.Imports())!=0{return nil,bad("source package imports")}
    }
    related:=map[IRTypeID]bool{}
    for _,t:=range p.Types{
        if t.ID==0||t.Go==nil{continue}
        if r.relatedGo(t.Go,map[types.Type]bool{}){related[t.ID]=true}
    }
    for _,t:=range p.Types{
        if t.Kind==IRTypeRangeState&&(related[t.RangeSource]||related[t.RangeKey]||related[t.RangeValue]){return nil,bad("recursive range state")}
    }
    typeOK:=func(id IRTypeID)bool{return id!=0&&int(id)<len(p.Types)&&p.Types[id].ID==id}
    typ:=func(id IRTypeID)types.Type{if !typeOK(id){return nil};return p.Types[id].Go}
    finite:=func(t types.Type)bool{return r.finite(t,map[types.Type]bool{},map[types.Type]bool{})}
    tuple:=func(t *types.Tuple)bool{
        for j:=0;j<t.Len();j++{
            v:=t.At(j).Type()
            if r.relatedGo(v,map[types.Type]bool{})&&!finite(v){return false}
        }
        return true
    }
    runtimeCarrier:=func(t types.Type)bool{
        if finite(t){return true}
        if t==nil{return false}
        x,ok:=types.Unalias(t).Underlying().(*types.Tuple)
        if !ok{return false}
        for j:=0;j<x.Len();j++{if !finite(x.At(j).Type()){return false}}
        return true
    }
    for id:=range related{
        t:=typ(id)
        if t==nil{return nil,bad(fmt.Sprintf("missing related type id=%d type=%v",id,t))}
        if finite(t){continue}
        switch x:=types.Unalias(t).Underlying().(type){
        case *types.Tuple:if !tuple(x){return nil,bad("related tuple")}
        case *types.Signature:
            if x.TypeParams().Len()!=0||!tuple(x.Params())||!tuple(x.Results()){return nil,bad("related signature tuple")}
        default:return nil,bad(fmt.Sprintf("related nonfinite runtime type id=%d type=%v",id,t))
        }
    }
    for _,sym:=range p.Symbols{
        if sym.Kind!=IRSymbolVar||!sym.Global||!related[sym.Type]{continue}
        v,ok:=sym.Object.(*types.Var)
        owner:=p.SourcePackage(sym.Package)
        if !ok||sym.External||owner==nil||owner.Type==nil||v.Pkg()!=owner.Type||v.Parent()!=owner.Type.Scope()||
            !types.Identical(v.Type(),typ(sym.Type))||!finite(typ(sym.Type)){return nil,bad("global storage")}
    }
    sourceFiles:=newTypedIRRecursiveMethodFileIndex(p)
    for _,f:=range p.Functions{
        if f==nil||f.ManualAdapter!=0||f.localResource!=nil||f.RangeDeferOwner!=0||len(f.Blocks)==0{return nil,bad("function ownership")}
        symbolOK:=func(id IRSymbolID)bool{return id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].ID==id&&typeOK(p.Symbols[id].Type)}
        if f.Receiver!=0{
            if !symbolOK(f.Receiver){return nil,bad("receiver symbol")}
            if related[p.Symbols[f.Receiver].Type]&&(!runtimeCarrier(typ(p.Symbols[f.Receiver].Type))||!typedIRRecursiveDeclaringReceiver(p,members,p.Symbols[f.Receiver].Type)||!typedIRRecursiveCheckedReceiver(b,f)){return nil,bad("declaring receiver")}
        }
        sites,err:=typedIRRecursiveImmediateMethodsAudit(b,p,f,related,members,sourceFiles,audit)
        if err!=nil{return nil,err}
        for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{
            for _,id:=range group{
                if !symbolOK(id)||related[p.Symbols[id].Type]&&!runtimeCarrier(typ(p.Symbols[id].Type)){return nil,bad("runtime symbol")}
            }
        }
        for _,group:=range [][]IRSymbolID{f.Captures,f.CapturedCells}{
            for _,id:=range group{if related[p.Symbols[id].Type]{return nil,bad("related capture")}}
        }
        valueOK:=func(v IRValueID)bool{return v!=0&&int(v)<len(f.Values)&&f.Values[v].ID==v&&typeOK(f.Values[v].Type)}
        valueRelated:=func(v IRValueID)bool{return valueOK(v)&&related[f.Values[v].Type]}
        for index,v:=range f.Values{
            if index==0{continue}
            _,ephemeral:=sites[v.ID]
            if v.ID!=IRValueID(index)||!valueOK(v.ID)||related[v.Type]&&!runtimeCarrier(typ(v.Type))&&!ephemeral{return nil,bad(fmt.Sprintf("runtime value function=%d id=%d type=%d",f.Symbol,v.ID,v.Type))}
        }
        placeRelated:=func(id IRPlaceID)(bool,bool){
            if id==0{return false,false}
            used:=false
            seen:=map[IRPlaceID]bool{}
            for id!=0{
                if int(id)>=len(f.Places)||seen[id]{return false,false}
                seen[id]=true
                pl:=f.Places[id]
                if pl.ID!=id||!typeOK(pl.Type)||related[pl.Type]&&!runtimeCarrier(typ(pl.Type))||pl.Parent>=id{return false,false}
                used=used||related[pl.Type]
                if pl.Base!=0{
                    if !valueOK(pl.Base){return false,false}
                    used=used||valueRelated(pl.Base)
                }
                if pl.Index!=0&&(!valueOK(pl.Index)||valueRelated(pl.Index)){return false,false}
                id=pl.Parent
            }
            return used,true
        }
        for index,pl:=range f.Places{
            if index==0{continue}
            if pl.ID!=IRPlaceID(index){return nil,bad("place identity")}
            if _,ok:=placeRelated(pl.ID);!ok{return nil,bad(fmt.Sprintf("place storage function=%d place=%d type=%d kind=%v",f.Symbol,pl.ID,pl.Type,pl.Kind))}
        }
        for _,block:=range f.Blocks{
            for _,v:=range block.Term.Inputs{
                if !valueOK(v)||valueRelated(v)&&block.Term.Kind!=IRReturn{return nil,bad("terminator operand")}
            }
            for index,i:=range block.Instrs{
                switch i.Op{case IRGo,IRGoMethod,IRGoClosure,IRGoIndirect,IRDefer:return nil,bad("worker or defer")}
                if i.Type!=0&&!typeOK(i.Type)||i.DeclaringReceiver!=0&&!typeOK(i.DeclaringReceiver){return nil,bad("instruction type")}
                used:=related[i.Type]||related[i.DeclaringReceiver]
                for _,v:=range append(append([]IRValueID(nil),i.Inputs...),i.Results...){
                    if !valueOK(v){return nil,bad("instruction value")};used=used||valueRelated(v)
                }
                if i.Callee!=0{
                    if !valueOK(i.Callee){return nil,bad("instruction callee")}
                    _,ephemeral:=sites[i.Callee];used=used||valueRelated(i.Callee)||ephemeral
                }
                for _,choice:=range i.SelectCases{
                    if !typeOK(choice.ChannelType)||!valueOK(choice.Channel)||choice.Send!=0&&!valueOK(choice.Send){return nil,bad("select operand")}
                    used=used||related[choice.ChannelType]||valueRelated(choice.Channel)||valueRelated(choice.Send)
                }
                for _,id:=range i.Places{
                    relatedPlace,valid:=placeRelated(id)
                    if !valid{return nil,bad("instruction place")};used=used||relatedPlace
                }
                if i.Symbol!=0{
                    if int(i.Symbol)>=len(p.Symbols)||p.Symbols[i.Symbol].ID!=i.Symbol||
                        p.Symbols[i.Symbol].Type!=0&&!typeOK(p.Symbols[i.Symbol].Type){return nil,bad("instruction symbol")}
                    used=used||related[p.Symbols[i.Symbol].Type]
                }
                if i.Op==IRMethodRef&&len(i.Results)==1{
                    _,ephemeral:=sites[i.Results[0]];used=used||ephemeral
                }
                if !used{continue}
                switch i.Op{
                case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRTuple,IRExtract,IRConvert,
                    IRAddress,IRLen,IRCap,IRMake,IRNew,IRComposite,IRSliceView,IRCopy,IRClear,IRIsNil:
                case IRBinary:
                    if i.Token!=token.EQL&&i.Token!=token.NEQ{return nil,bad("binary operator")}
                case IRMethodRef:
                    if len(i.Results)!=1{return nil,bad("method result")}
                    site,ok:=sites[i.Results[0]]
                    if !ok||site.formBlock!=block.ID||site.formIndex!=index||site.target==nil||site.target.Symbol!=i.Symbol{return nil,bad("method certificate")}
                case IRCall:
                    if i.Callee!=0{
                        site,ok:=sites[i.Callee]
                        if !ok||site.callBlock!=block.ID||site.callIndex!=index{return nil,bad("indirect certificate")}
                        continue
                    }
                    if i.Symbol==0||i.Closure!=0||i.Receiver!=IRReceiverNone{return nil,bad("ordinary related call shape")}
                    sym:=p.Symbols[i.Symbol]
                    target:=p.Function(i.Symbol)
                    origin,ok:=sym.Object.(*types.Func)
                    if !ok||origin==nil||origin.Origin()!=origin||sym.Kind!=IRSymbolFunc||sym.External||
                        target==nil||target.Symbol!=i.Symbol||target.Decl==nil||target.Decl.Recv!=nil||target.Receiver!=0||
                        target.Decl.Type==nil||target.Decl.Type.TypeParams!=nil&&target.Decl.Type.TypeParams.NumFields()!=0||target.Body==nil||target.Closure!=0||len(target.Captures)!=0{return nil,bad("ordinary related call target")}
                    owner:=p.SourcePackage(target.Package)
                    if owner==nil||owner.Type!=origin.Pkg()||owner.Info==nil||target.Decl.Name==nil||
                        owner.Info.Defs[target.Decl.Name]!=origin{return nil,bad("ordinary related call origin")}
                default:return nil,bad(fmt.Sprintf("related instruction opcode function=%d op=%v",f.Symbol,i.Op))
                }
            }
        }
    }
    return r,nil
}

func(e irRustEmitter) recursiveSliceMember(id IRTypeID)(typedIRRecursiveSliceMember,bool){
    if e.recursiveSlices==nil||e.recursiveSlices.program!=e.p{return typedIRRecursiveSliceMember{},false}
    m,ok:=e.recursiveSlices.members[id];return m,ok
}
func(e irRustEmitter) recursiveSliceCarrier(id IRTypeID)string{
    return fmt.Sprintf("crate::go_memory_types::RecursiveSlice_%d",id)
}
func(e irRustEmitter) recursiveSliceWrap(id IRTypeID,header string)string{
    if _,ok:=e.recursiveSliceMember(id);ok{return e.recursiveSliceCarrier(id)+"::from_header("+header+")"}
    return header
}
func(e irRustEmitter) recursiveSliceDecl(id IRTypeID)(string,error){
    m,ok:=e.recursiveSliceMember(id)
    if !ok{return "",fmt.Errorf("missing actual recursive slice member")}
    elem,ok:=e.recursiveSliceMember(m.elem)
    if !ok||elem.id!=m.elem{return "",fmt.Errorf("different actual recursive slice SCC edge")}
    ty,err:=e.rustType(m.elem);if err!=nil{return "",err}
    name:=fmt.Sprintf("RecursiveSlice_%d",id)
    header:="crate::go_memory::Slice<"+ty+">"
    var b strings.Builder
    fmt.Fprintf(&b,"pub struct %s(%s);\n",name,header)
    fmt.Fprintf(&b,"impl Clone for %s { fn clone(&self)->Self { Self(self.0.clone()) } }\n",name)
    fmt.Fprintf(&b,"impl Default for %s { fn default()->Self { Self(Default::default()) } }\n",name)
    fmt.Fprintf(&b,"impl std::ops::Deref for %s { type Target=%s; fn deref(&self)->&Self::Target { &self.0 } }\n",name,header)
    fmt.Fprintf(&b,"impl %s { pub fn from_header(header:%s)->Self { Self(header) } pub fn header_clone(&self)->%s { self.0.clone() } }\n",name,header,header)
    return b.String(),nil
}
func(e irRustEmitter) recursiveSliceConvert(i IRInstr,from,to IRTypeID,a,b IRType)(string,bool,error){
    _,left:=e.recursiveSliceMember(from)
    _,right:=e.recursiveSliceMember(to)
    if !left&&!right{return "",false,nil}
    if a.Kind!=IRTypeSlice||b.Kind!=IRTypeSlice||len(i.Inputs)!=1||len(i.Results)!=1||
        !types.Identical(e.p.Types[a.Elem].Go,e.p.Types[b.Elem].Go)||
        !types.ConvertibleTo(e.p.Types[from].Go,e.p.Types[to].Go)&&!types.AssignableTo(e.p.Types[from].Go,e.p.Types[to].Go){
        return "",true,fmt.Errorf("recursive named-slice conversion lacks exact checked alias-header identity")
    }
    v:="("+e.value(i.Inputs[0])+")"
    if from==to{return v+".clone()",true,nil}
    header:=v+".clone()"
    if left{header=v+".header_clone()"}
    return e.recursiveSliceWrap(to,header),true,nil
}
