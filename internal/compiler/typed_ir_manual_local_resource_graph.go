package compiler

// Exact local original resource source ownership inside an otherwise
// generated package. These roots preserve original checked direct
// callback dependencies without fabricating an IR invocation in a
// replaced body or giving a private owned suboperation ordinary entry.

import (
    "fmt"
    "go/types"
)

type typedIRManualLocalResourceCallbackRoot struct {
    owner IRInstanceID
    edge typedIRManualLocalResourceSourceEdge
    target IRInstanceID
}

func(q *typedIRInstanceGraph) localResourceSources()[]*typedIRManualLocalResourceSource{
    if q==nil||q.selectedSourceProgram==nil{return nil}
    p:=q.selectedSourceProgram
    if p.manualOrdinaryResources!=nil{return p.manualOrdinaryResources.sources}
    if p.manualLocalResourceSource!=nil{return []*typedIRManualLocalResourceSource{p.manualLocalResourceSource}}
    return nil
}
func(q *typedIRInstanceGraph) localResourceSourceFor(origin *types.Func)*typedIRManualLocalResourceSource{
    if origin==nil{return nil}
    for _,s:=range q.localResourceSources(){if s!=nil&&(s.members[origin]!=nil||s.ownedBodies[origin]!=nil||s.callbacks[origin]!=nil){return s}}
    return nil
}
func(q *typedIRInstanceGraph) localResourceMember(origin *types.Func)*typedIRManualLocalResourceMember{
    if s:=q.localResourceSourceFor(origin);s!=nil{return s.members[origin]};return nil
}
func(q *typedIRInstanceGraph) checkLocalResourceDeclarations()error{
    p:=q.selectedSourceProgram
    if p==nil||len(q.localResourceSources())==0{return nil}
    seen:=map[*types.Func]bool{}
    for _,s:=range q.localResourceSources(){
        r:=p.localResourcePlanForSource(s)
        if s==nil||r==nil||r.program!=p||r.source!=s||!s.matchesProgram(p)||s.owner==nil||
            s.owner.Type==nil||q.packages[s.owner.Type]!=s.owner||s.owner!=r.owner||
            len(s.byRole)!=len(s.members)+len(s.ownedBodies)+len(s.callbacks){
            return fmt.Errorf("instance graph: different actual ordinary local resource declaration source")
        }
        for _,roster:=range []map[*types.Func]*typedIRManualLocalResourceMember{s.members,s.ownedBodies,s.callbacks}{
            for fn,m:=range roster{
                d,ok:=q.decls[fn]
                if fn==nil||m==nil||!ok||seen[fn]||fn.Origin()!=fn||m.Origin!=fn||m.Package!=s.owner||
                    fn.Pkg()!=s.owner.Type||m.Decl==nil||m.Decl.Body==nil||d.p!=m.Package||d.decl!=m.Decl||
                    s.byRole[m.Role]!=m||m.Signature==nil||!types.Identical(fn.Type(),m.Signature)||
                    (q.manualPlan!=nil&&q.manualPlan.declaration(fn)!=nil){
                    return fmt.Errorf("instance graph: different or conflicting ordinary local resource source declaration")
                }
                seen[fn]=true
            }
        }
    }
    return nil
}

func(q *typedIRInstanceGraph) localResourceOwnedBodyFailure(origin *types.Func)error{
    s:=q.localResourceSourceFor(origin)
    if s==nil||origin==nil{return nil}
    m:=s.ownedBodies[origin]
    if m==nil{return nil}
    d,ok:=q.decls[origin]
    if !ok||m.Origin!=origin||d.p!=m.Package||d.decl!=m.Decl||m.Decl==nil{
        return fmt.Errorf("instance graph: different explicit local resource owned body")
    }
    // A source dependency in a hand-owned operation does not authorize
    // an ordinary generated callable or an invented implementation.
    p:=q.selectedSourceProgram
    span:=p.SpanNode(m.Decl.Name)
    pos:=p.Compiler.fs.PositionFor(m.Decl.Name.Pos(),false)
    reason:="selected local resource internal owned body is reached: "+m.ID
    if span.File==0||!pos.IsValid(){return fmt.Errorf("%s",reason)}
    return irLowerFailure{pos:m.Decl.Name.Pos(),source:pos,span:span,reason:reason}
}

func(q *typedIRInstanceGraph) checkedLocalResourceInstance(x *typedIRInstance)(*typedIRManualLocalResourceMember,error){
    if q==nil||x==nil{return nil,fmt.Errorf("instance graph: missing actual local resource instance")}
    m:=q.localResourceMember(x.Origin)
    if x.LocalResource!=m{return nil,fmt.Errorf("instance graph: different explicit local resource instance marker")}
    if m==nil{return nil,nil}
    p:=q.selectedSourceProgram
    s:=q.localResourceSourceFor(x.Origin)
    r:=p.localResourcePlanForSource(s)
    d,ok:=q.decls[x.Origin]
    if !ok||s==nil||r==nil||r.program!=p||r.source!=s||r.ordinary!=p.manualOrdinaryResources||
        x.Origin!=m.Origin||x.Origin.Origin()!=x.Origin||x.Package!=m.Package||x.Package!=s.owner||
        x.Decl!=m.Decl||d.p!=m.Package||d.decl!=m.Decl||m.Decl==nil||m.Decl.Body==nil||
        x.InitOwner||x.External||x.Manual!=nil||len(x.Args)!=0||
        x.Signature==nil||m.Signature==nil||!types.Identical(x.Signature,m.Signature)||
        r.hand[m]==nil||s.byRole[m.Role]!=m||
        (m.Mode!="construct"&&m.Mode!="construct_checked"&&m.Mode!="operation"&&m.Mode!="operation_void"&&m.Mode!="read_view"&&m.Mode!="retire"){
        return nil,fmt.Errorf("instance graph: different actual checked local resource operation")
    }
    sig,abi,err:=typedIRManualLocalResourceSignature(s.named,m.Origin,m.Mode)
    if err!=nil{return nil,err}
    if sig!=m.Signature||abi!=m.ABI{return nil,fmt.Errorf("instance graph: changed explicit local resource operation ABI")}
    return m,nil
}

// Traverse the original checked ownership DAG in its immutable source
// roster order, not in a map order. One physical callback site per
// distinct reached operation/owned source body is recorded, independent
// of runtime execution counts. A callback is a normal generated source
// root; the graph never marks the original hand body as entered.
func(q *typedIRInstanceGraph) rootLocalResourceCallbacks(x *typedIRInstance,m *typedIRManualLocalResourceMember)error{
    exact,err:=q.checkedLocalResourceInstance(x)
    if err!=nil{return err}
    if m==nil||exact!=m||x.ID==0||q.Instance(x.ID)!=x{return fmt.Errorf("instance graph: invalid actual local resource callback owner")}
    s:=q.localResourceSourceFor(x.Origin)
    for _,row:=range q.localResourceCallbacks{
        if row.owner==x.ID{return fmt.Errorf("instance graph: duplicate explicit local resource callback demand")}
    }
    seen:=map[*typedIRManualLocalResourceMember]bool{}
    active:=map[*typedIRManualLocalResourceMember]bool{}
    var visit func(*typedIRManualLocalResourceMember)error
    visit=func(caller *typedIRManualLocalResourceMember)error{
        if caller==nil||active[caller]{return fmt.Errorf("instance graph: cyclic explicit local resource owned source")}
        if seen[caller]{return nil}
        active[caller]=true
        for _,edge:=range s.edges{
            if edge.Caller!=caller{continue}
            target:=edge.Target
            if target==nil||target.Origin==nil||edge.Expression==nil||edge.GoFile!=caller.GoFile||
                edge.Start<caller.BodyStart||edge.End>caller.BodyEnd||edge.End<=edge.Start||edge.SHA256==""{
                return fmt.Errorf("instance graph: incomplete actual resource owned source dependency")
            }
            switch edge.Kind{
            case "owned_body":
                if s.ownedBodies[target.Origin]!=target{return fmt.Errorf("instance graph: different actual resource owned suboperation")}
                if err:=visit(target);err!=nil{return err}
            case "callback":
                if s.callbacks[target.Origin]!=target||target.Signature==nil||target.Signature.Recv()!=nil{
                    return fmt.Errorf("instance graph: different actual resource generated callback")
                }
                abi,err:=typedIRManualLocalResourceCallbackSignatureSHA(target.Signature)
                if err!=nil{return err}
                if abi!=target.ABI{return fmt.Errorf("instance graph: changed actual resource callback ABI")}
                id,err:=q.intern(target.Origin,nil)
                if err!=nil{return err}
                entered:=q.Instance(id)
                if entered==nil||entered.ID!=id||entered.Origin!=target.Origin||entered.Package!=target.Package||
                    entered.Decl!=target.Decl||entered.Signature==nil||!types.Identical(entered.Signature,target.Signature)||
                    entered.External||entered.InitOwner||entered.Manual!=nil||entered.LocalResource!=nil||len(entered.Args)!=0{
                    return fmt.Errorf("instance graph: different selected generated resource callback root")
                }
                q.localResourceCallbacks=append(q.localResourceCallbacks,typedIRManualLocalResourceCallbackRoot{x.ID,edge,id})
            default:
                return fmt.Errorf("instance graph: unknown explicit local resource source edge")
            }
        }
        delete(active,caller)
        seen[caller]=true
        return nil
    }
    return visit(m)
}
