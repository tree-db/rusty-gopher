package compiler

import (
    "fmt"
    "go/token"
    "go/types"
    "strings"
)

// A direct checked named pointer edge is a functional graph. A nominal
// shell closes only its actual cyclic SCC, not unrelated named pointers
// or arbitrary recursive aggregate layouts.
type typedIRRecursivePointerMember struct {
    id,underlying,elem IRTypeID
    named *types.Named
}
type typedIRRecursivePointerPlan struct{
    program *IRProgram
    members map[IRTypeID]typedIRRecursivePointerMember
}
func typedIRRecursivePointerMembers(p *IRProgram)map[IRTypeID]typedIRRecursivePointerMember{
    candidates:=map[IRTypeID]typedIRRecursivePointerMember{}
    if p==nil{return candidates}
    for j,row:=range p.Types{
        if j==0||row.ID!=IRTypeID(j)||row.Kind!=IRTypeNamed||row.Go==nil||row.Underlying==0||int(row.Underlying)>=len(p.Types){continue}
        named,ok:=types.Unalias(row.Go).(*types.Named)
        if !ok||named.Obj()==nil||named.Obj().Pkg()==nil||named.Origin()!=named||named.TypeParams().Len()!=0||named.TypeArgs().Len()!=0||named.NumMethods()!=0{continue}
        ptr,ok:=named.Underlying().(*types.Pointer)
        u:=p.Types[row.Underlying]
        if !ok||u.ID!=row.Underlying||u.Kind!=IRTypePointer||u.Go==nil||!types.Identical(ptr,u.Go)||u.Elem==0||int(u.Elem)>=len(p.Types){continue}
        elem:=p.Types[u.Elem]
        if elem.ID!=u.Elem||elem.Kind!=IRTypeNamed||elem.Go==nil||!types.Identical(ptr.Elem(),elem.Go){continue}
        candidates[row.ID]=typedIRRecursivePointerMember{row.ID,row.Underlying,u.Elem,named}
    }
    members:=map[IRTypeID]typedIRRecursivePointerMember{}
    done:=map[IRTypeID]bool{}
    for start:=range candidates{
        path:=[]IRTypeID{};atIndex:=map[IRTypeID]int{}
        for at:=start;at!=0;{
            if done[at]{break}
            if n,ok:=atIndex[at];ok{for _,id:=range path[n:]{members[id]=candidates[id]};break}
            row,ok:=candidates[at];if !ok{break}
            atIndex[at]=len(path);path=append(path,at);at=row.elem
        }
        for _,id:=range path{done[id]=true}
    }
    return members
}

// Reuse the generic checked Go type graph walk for named recursive
// storage. Only the nominal boundary predicate differs from slices.
func(r *typedIRRecursivePointerPlan)related(t types.Type)bool{
    return typedIRRecursiveNominalRelated(t,map[types.Type]bool{},func(t types.Type)bool{
        for _,m:=range r.members{if types.Identical(t,m.named){return true}}
        return false
    })
}
func(r *typedIRRecursivePointerPlan)finite(t types.Type,active map[types.Type]bool)bool{
    if t==nil{return false}
    t=types.Unalias(t)
    for _,m:=range r.members{if types.Identical(t,m.named){return true}}
    if active[t]{return false};active[t]=true;defer delete(active,t)
    if n,ok:=t.(*types.Named);ok&&(n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0){return false}
    switch x:=t.Underlying().(type){
    case *types.Pointer:return r.program.GoSizes!=nil&&r.program.GoSizes.Sizeof(x.Elem())>0&&r.finite(x.Elem(),active)
    case *types.Basic:return x.Info()&(types.IsBoolean|types.IsInteger|types.IsString|types.IsFloat)!=0&&x.Kind()!=types.UnsafePointer
    case *types.Tuple:
        for i:=0;i<x.Len();i++{if !r.finite(x.At(i).Type(),active){return false}};return true
    }
    // No recursive aggregate, interface, array, slice, map, channel,
    // callable, or foreign ownership extension in this first route.
    return false
}
func prepareTypedIRRecursivePointers(p *IRProgram,shared *typedIRSharedPointerPlan,slices *typedIRRecursiveSlicePlan,complex bool,b *typedIRInstanceBindings,planners ...*typedIRInterfacePlanner)(*typedIRRecursivePointerPlan,error){
    members:=typedIRRecursivePointerMembers(p)
    if len(members)==0{return nil,nil}
    bad:=func()(*typedIRRecursivePointerPlan,error){return nil,fmt.Errorf("recursive named pointers require checked ordinary finite nominal-pointer storage")}
    if !typedIRChannelOrdinaryOwnership(p)||p.Entry==0||p.GoSizes==nil||p.IntBits!=64||len(p.TestRoots)!=0||p.ownedV7!=nil||
        shared!=nil||slices!=nil||complex||b==nil||b.Program!=p||b.Graph==nil{return bad()}
    if len(planners)>1{return bad()}
    var target *typedIRRuntimeTargetProvider
    for j,pkg:=range p.Packages{
        if j==0{continue}
        if pkg.Source==nil||pkg.Source.Type==nil{return bad()}
        for _,dep:=range pkg.Source.Type.Imports(){
            // Canonical target facts are already folded checked constants,
            // not foreign pointer storage, startup, or callable authority.
            if dep==nil||dep.Path()!="runtime"||len(planners)!=1{return bad()}
            q:=planners[0]
            if q==nil||q.inventoryPending||q.familyBindings!=b||q.stock==nil||
                !q.stock.matches(p,q)||q.stock.bindings!=b{return bad()}
            if target==nil{
                target=q.stock.runtimeTarget
                if target==nil||target.program!=p||target.bindings!=b||target.stock!=dep||
                    target.scheduler!=nil||len(target.schedulerCalls)!=0||
                    target.revalidate(p,p.StockProfile)!=nil{return bad()}
            }
            receipt,ok:=target.owners[pkg.Source.Type]
            if !ok||!target.ownsStandardImport(pkg.Source.Type,dep)||receipt.imports<=0||
                receipt.goos+receipt.goarch<=0||receipt.gosched!=0{return bad()}
        }
    }
    plan:=&typedIRRecursivePointerPlan{p,members}
    for _,m:=range members{
        if members[m.elem].id!=m.elem||p.GoSizes.Sizeof(m.named)<=0{return bad()}
        owner:=p.packageIDs[m.named.Obj().Pkg()]
        sp:=p.SourcePackage(owner)
        if owner==0||sp==nil||sp.Info==nil||sp.Type!=m.named.Obj().Pkg()||sp.Type.Scope().Lookup(m.named.Obj().Name())!=m.named.Obj(){return bad()}
    }
    typ:=func(id IRTypeID)types.Type{if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return nil};return p.Types[id].Go}
    related:=map[IRTypeID]bool{}
    finite:=func(t types.Type)bool{return plan.finite(t,map[types.Type]bool{})}
    for _,row:=range p.Types[1:]{
        if row.Go==nil||!plan.related(row.Go){continue}
        related[row.ID]=true
        if finite(row.Go){continue}
        sig,ok:=types.Unalias(row.Go).Underlying().(*types.Signature)
        if !ok||sig.Recv()!=nil||sig.Variadic()||sig.TypeParams().Len()!=0||!finite(sig.Params())||!finite(sig.Results()){return bad()}
    }
    for _,row:=range p.Types[1:]{if row.Kind==IRTypeRangeState&&(related[row.RangeSource]||related[row.RangeKey]||related[row.RangeValue]){return bad()}}
    for _,s:=range p.Symbols{if related[s.Type]&&s.Kind==IRSymbolVar&&(s.Global||s.External){return bad()}}
    for _,f:=range p.Functions{
        if f==nil||f.ManualAdapter!=0||f.localResource!=nil||f.Closure!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||f.RangeDeferOwner!=0||len(f.Blocks)==0{return bad()}
        if f.Receiver!=0&&related[p.Symbols[f.Receiver].Type]{return bad()}
        for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{for _,id:=range group{
            if id==0||int(id)>=len(p.Symbols)||related[p.Symbols[id].Type]&&!finite(typ(p.Symbols[id].Type)){return bad()}
        }}
        valueType:=func(v IRValueID)IRTypeID{if v==0||int(v)>=len(f.Values)||f.Values[v].ID!=v{return 0};return f.Values[v].Type}
        for _,v:=range f.Values[1:]{if related[v.Type]&&!finite(typ(v.Type)){return bad()}}
        placeRelated:=func(id IRPlaceID)(bool,bool){
            used:=false
            for id!=0{
                if int(id)>=len(f.Places){return false,false}
                pl:=f.Places[id]
                if pl.ID!=id||pl.Parent>=id||related[pl.Type]&&!finite(typ(pl.Type)){return false,false}
                used=used||related[pl.Type]
                if pl.Base!=0{t:=valueType(pl.Base);if t==0{return false,false};used=used||related[t]}
                if pl.Index!=0{t:=valueType(pl.Index);if t==0||related[t]{return false,false}}
                id=pl.Parent
            }
            return used,true
        }
        for _,pl:=range f.Places[1:]{if _,ok:=placeRelated(pl.ID);!ok{return bad()}}
        for _,block:=range f.Blocks{
            for _,v:=range block.Term.Inputs{t:=valueType(v);if t==0||related[t]&&block.Term.Kind!=IRReturn{return bad()}}
            for _,i:=range block.Instrs{
                switch i.Op{case IRGo,IRGoMethod,IRGoClosure,IRGoIndirect,IRDefer:return bad()}
                use:=related[i.Type]||related[i.DeclaringReceiver]
                for _,v:=range append(append([]IRValueID{},i.Inputs...),i.Results...){t:=valueType(v);if t==0{return bad()};use=use||related[t]}
                if i.Callee!=0{t:=valueType(i.Callee);if t==0{return bad()};use=use||related[t]}
                for _,pl:=range i.Places{selected,ok:=placeRelated(pl);if !ok{return bad()};use=use||selected}
                if i.Symbol!=0{
                    if int(i.Symbol)>=len(p.Symbols){return bad()}
                    use=use||related[p.Symbols[i.Symbol].Type]
                }
                if !use{continue}
                switch i.Op{
                case IRDeclare,IRZero,IRLoad,IRStore,IRTuple,IRExtract,IRNew,IRIsNil:
                case IRAddress:return bad()
                case IRConvert:
                    if len(i.Inputs)!=1||len(i.Results)!=1{return bad()}
                    a,b:=typ(valueType(i.Inputs[0])),typ(valueType(i.Results[0]))
                    if a==nil||b==nil||!types.AssignableTo(a,b)&&!types.ConvertibleTo(a,b){return bad()}
                    pa,ok:=types.Unalias(a).Underlying().(*types.Pointer);pb,ok2:=types.Unalias(b).Underlying().(*types.Pointer)
                    if !ok||!ok2||!types.Identical(pa.Elem(),pb.Elem()){return bad()}
                case IRBinary:
                    if len(i.Inputs)!=2||i.Token!=token.EQL&&i.Token!=token.NEQ{return bad()}
                    a,b:=typ(valueType(i.Inputs[0])),typ(valueType(i.Inputs[1]))
                    if a==nil||b==nil||!types.AssignableTo(a,b)&&!types.AssignableTo(b,a){return bad()}
                    pa,ok:=types.Unalias(a).Underlying().(*types.Pointer);pb,ok2:=types.Unalias(b).Underlying().(*types.Pointer)
                    if !ok||!ok2||!types.Identical(pa.Elem(),pb.Elem())||p.GoSizes.Sizeof(pa.Elem())<=0{return bad()}
                case IRCall:
                    if i.Symbol==0||i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone{return bad()}
                    sym:=p.Symbols[i.Symbol];target:=p.Function(i.Symbol)
                    origin,ok:=sym.Object.(*types.Func)
                    if !ok||origin==nil||origin.Origin()!=origin||sym.Kind!=IRSymbolFunc||sym.External||target==nil||target.Symbol!=i.Symbol||
                        target.Decl==nil||target.Decl.Recv!=nil||target.Receiver!=0||target.Body==nil||target.Closure!=0{return bad()}
                    owner:=p.SourcePackage(target.Package)
                    if owner==nil||owner.Info==nil||owner.Type!=origin.Pkg()||owner.Info.Defs[target.Decl.Name]!=origin{return bad()}
                default:return bad()
                }
            }
        }
        if !plan.acyclicStores(f,related){return nil,fmt.Errorf("recursive named pointers require proved acyclic fresh cell initialization or nil clearing")}
    }
    return plan,nil
}

func(e irRustEmitter)recursivePointerMember(id IRTypeID)(typedIRRecursivePointerMember,bool){
    if e.recursivePointers==nil||e.recursivePointers.program!=e.p{return typedIRRecursivePointerMember{},false}
    m,ok:=e.recursivePointers.members[id];return m,ok
}
func(e irRustEmitter)recursivePointerCarrier(id IRTypeID)string{
    return fmt.Sprintf("crate::go_memory_types::RecursivePointer_%d",id)
}
func(e irRustEmitter)recursivePointerWrap(id IRTypeID,header string)string{
    if _,ok:=e.recursivePointerMember(id);ok{return e.recursivePointerCarrier(id)+"::from_header("+header+")"}
    return header
}
func(e irRustEmitter)recursivePointerDecl(id IRTypeID)(string,error){
    m,ok:=e.recursivePointerMember(id)
    if !ok{return "",fmt.Errorf("missing actual recursive named pointer member")}
    child,ok:=e.recursivePointerMember(m.elem)
    if !ok||child.id!=m.elem{return "",fmt.Errorf("different actual recursive pointer SCC edge")}
    ty,err:=e.rustType(m.elem);if err!=nil{return "",err}
    name:=fmt.Sprintf("RecursivePointer_%d",id)
    header:="crate::go_memory::Ptr<"+ty+">"
    var b strings.Builder
    fmt.Fprintf(&b,"pub struct %s(%s);\n",name,header)
    fmt.Fprintf(&b,"impl Clone for %s { fn clone(&self)->Self { Self(self.0.clone()) } }\n",name)
    fmt.Fprintf(&b,"impl Default for %s { fn default()->Self { Self(Default::default()) } }\n",name)
    fmt.Fprintf(&b,"impl Drop for %s { fn drop(&mut self) { crate::go_memory::drop_recursive_pointer(std::mem::take(&mut self.0)); } }\n",name)
    fmt.Fprintf(&b,"impl std::ops::Deref for %s { type Target=%s; fn deref(&self)->&Self::Target { &self.0 } }\n",name,header)
    fmt.Fprintf(&b,"impl %s { pub fn from_header(header:%s)->Self { Self(header) } pub fn header_clone(&self)->%s { self.0.clone() } }\n",name,header,header)
    return b.String(),nil
}
func(e irRustEmitter)recursivePointerConvert(i IRInstr,from,to IRTypeID,a,b IRType)(string,bool,error){
    _,left:=e.recursivePointerMember(from);_,right:=e.recursivePointerMember(to)
    if !left&&!right{return "",false,nil}
    if a.Kind!=IRTypePointer||b.Kind!=IRTypePointer||len(i.Inputs)!=1||len(i.Results)!=1||
        !types.Identical(e.p.Types[a.Elem].Go,e.p.Types[b.Elem].Go)||
        !types.ConvertibleTo(e.p.Types[from].Go,e.p.Types[to].Go)&&!types.AssignableTo(e.p.Types[from].Go,e.p.Types[to].Go){
        return "",true,fmt.Errorf("recursive pointer conversion lacks exact actual checked pointer identity")
    }
    v:="("+e.value(i.Inputs[0])+")"
    if from==to{return v+".clone()",true,nil}
    header:=v+".clone()";if left{header=v+".header_clone()"}
    return e.recursivePointerWrap(to,header),true,nil
}
func(e irRustEmitter)recursivePointerEqual(i IRInstr,left,right IRTypeID)(string,bool,error){
    _,l:=e.recursivePointerMember(left);_,r:=e.recursivePointerMember(right)
    if e.recursivePointers==nil||e.recursivePointers.program!=e.p{return "",false,nil}
    if left==0||right==0||int(left)>=len(e.p.Types)||int(right)>=len(e.p.Types){return "",false,nil}
    if !l&&!r&&!e.recursivePointers.related(e.p.Types[left].Go)&&!e.recursivePointers.related(e.p.Types[right].Go){return "",false,nil}
    a,ok:=e.memoryShape(left);b,ok2:=e.memoryShape(right)
    if !ok||!ok2||a.Kind!=IRTypePointer||b.Kind!=IRTypePointer||!types.Identical(e.p.Types[a.Elem].Go,e.p.Types[b.Elem].Go)||
        !types.AssignableTo(e.p.Types[left].Go,e.p.Types[right].Go)&&!types.AssignableTo(e.p.Types[right].Go,e.p.Types[left].Go)||
        e.p.GoSizes==nil||e.p.GoSizes.Sizeof(e.p.Types[a.Elem].Go)<=0||len(i.Inputs)!=2||
        i.Token!=token.EQL&&i.Token!=token.NEQ{return "",true,fmt.Errorf("recursive pointer comparison lacks exact checked pointer identity")}
    x,y:="("+e.value(i.Inputs[0])+")","("+e.value(i.Inputs[1])+")"
    if l{x+=".header_clone()"};if r{y+=".header_clone()"}
    code:=x+".same(&"+y+")"
    if i.Token==token.NEQ{code="!("+code+")"}
    return code,true,nil
}
