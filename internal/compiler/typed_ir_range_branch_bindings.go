package compiler

import (
    "fmt"
    "go/ast"
    "go/token"
    "go/types"
)

// A labeled branch may leave one or more synchronous yield frames
// for an enclosing checked loop (or a switch break) in the same
// original lexical function. Record the exact target-frame source:
// nil means the original frame, otherwise one enclosing actual yield
// callback consumes the transfer. A spelling is never authority.
type typedIRRangeBranchSource struct {
    statement *ast.BranchStmt
    target *ast.LabeledStmt
    label *types.Label
    consumer *ast.RangeStmt
}

// Verify actual node ancestry through the body of this synthetic
// range, not its iterator expression or assignment operands.
func typedIRRangeBranchInsideBody(parents map[ast.Node]ast.Node,n ast.Node,frame *ast.RangeStmt)bool{
    if frame==nil||frame.Body==nil{return false}
    for n!=nil{
        parent:=parents[n]
        if parent==frame{return n==frame.Body}
        n=parent
    }
    return false
}

func typedIRRangeOuterBranch(inst *typedIRInstance,r *ast.RangeStmt,stmt *ast.BranchStmt,
    label *types.Label,parents map[ast.Node]ast.Node,lexical ast.Node)(typedIRRangeBranchSource,error){
    bad:=func()(typedIRRangeBranchSource,error){
        return typedIRRangeBranchSource{},fmt.Errorf("range function nonlocal branch requires a checked enclosing labeled loop or switch break in the same lexical function")
    }
    if inst==nil||inst.Package==nil||inst.Package.Info==nil||r==nil||stmt==nil||
        label==nil||stmt.Label==nil||lexical==nil||
        (stmt.Tok!=token.BREAK&&stmt.Tok!=token.CONTINUE)||
        inst.Package.Info.Uses[stmt.Label]!=label||typedIRNearestOwner(parents,stmt)!=lexical||
        typedIRNearestOwner(parents,r)!=lexical{return bad()}
    // The target must physically enclose this actual synthetic loop
    // with the same checker label object and original lexical owner.
    // Do not infer either its frame or direction from a label name.
    var target *ast.LabeledStmt
    for n:=parents[r];n!=nil&&n!=lexical;n=parents[n]{
        if x,ok:=n.(*ast.LabeledStmt);ok&&inst.Package.Info.Defs[x.Label]==label{
            target=x;break
        }
    }
    if target==nil||typedIRNearestOwner(parents,target)!=lexical{return bad()}
    var consumer *ast.RangeStmt
    switch x:=target.Stmt.(type){
    case *ast.ForStmt:
    case *ast.RangeStmt:
        _,synthetic,err:=typedIRRangeYield(inst,x)
        if err!=nil{return typedIRRangeBranchSource{},err}
        if synthetic{
            // A label on a function-range names its own Bool
            // continuation, not the frame constructing that callback.
            if x==r||!typedIRRangeBranchInsideBody(parents,r,x){return bad()}
            consumer=x
        }
    case *ast.SwitchStmt,*ast.TypeSwitchStmt:
        if stmt.Tok!=token.BREAK{return bad()}
    default:return bad()
    }
    reached:=false
    for child,n:=ast.Node(target),parents[target];n!=nil;child,n=n,parents[n]{
        if n==lexical{reached=true;break}
        if x,ok:=n.(*ast.RangeStmt);ok{
            _,synthetic,err:=typedIRRangeYield(inst,x)
            if err!=nil{return typedIRRangeBranchSource{},err}
            if synthetic{
                if child!=x.Body{return bad()}
                // An ordinary labeled statement belongs to the
                // nearest synthetic callback physically containing it.
                if consumer==nil{consumer=x}
            }
        }
        switch n.(type){case *ast.FuncDecl,*ast.FuncLit:return bad()}
    }
    if !reached||consumer==r||
        consumer!=nil&&!typedIRRangeBranchInsideBody(parents,r,consumer){return bad()}
    return typedIRRangeBranchSource{statement:stmt,target:target,label:label,consumer:consumer},nil
}

// One invocation owns one fresh private Go int code cell. Zero means
// ordinary continuation; each positive code identifies one exact
// physical source branch in this concrete lexical invocation. All
// synchronous yield frames carrying the same cell are actual captures,
// not new variables or copied current values.
type typedIRRangeBranchPlan struct {
    Owner *IRFunction
    Code IRSymbolID
    instance *typedIRInstance
    lexical ast.Node
    sites []*typedIRRangeBranchSite
}
type typedIRRangeBranchSite struct {
    Plan *typedIRRangeBranchPlan
    Statement *ast.BranchStmt
    Target *ast.LabeledStmt
    Label *types.Label
    Tok token.Token
    Code int64
    closure *typedIRClosure
    consumer *typedIRClosure // nil means exact original owner
}
type typedIRRangeBranchFrame struct {
    plan *typedIRRangeBranchPlan
    function *IRFunction
    closure *typedIRClosure
    direct map[*ast.BranchStmt]*typedIRRangeBranchSite
    members []*typedIRRangeBranchSite // this frame needs the same cell
    routes []*typedIRRangeBranchSite // only transfers that leave this callback
}
type typedIRRangeBranchWantedSite struct {
    source typedIRRangeBranchSource
    closure *typedIRClosure
    consumer *typedIRClosure
    code int64
}
type typedIRRangeBranchWantedOwner struct {
    owner *IRFunction
    instance *typedIRInstance
    lexical ast.Node
    sites []typedIRRangeBranchWantedSite
}
type typedIRRangeBranchWantedFrame struct {
    owner *typedIRRangeBranchWantedOwner
    closure *typedIRClosure
    members []int64
    routes []int64
}

func(b *typedIRInstanceBindings) RangeBranchOwner(f *IRFunction)*typedIRRangeBranchPlan{
    if b==nil{return nil}
    return b.rangeBranchOwners[f]
}
func(b *typedIRInstanceBindings) RangeBranchClosure(id IRClosureID)*typedIRRangeBranchPlan{
    if b==nil{return nil}
    frame:=b.rangeBranchFrames[id]
    if frame==nil{return nil}
    return frame.plan
}
func(b *typedIRInstanceBindings) RangeBranchStatement(id IRClosureID,stmt *ast.BranchStmt)*typedIRRangeBranchSite{
    if b==nil||stmt==nil{return nil}
    frame:=b.rangeBranchFrames[id]
    if frame==nil{return nil}
    return frame.direct[stmt]
}
func(b *typedIRInstanceBindings) RangeBranchRoutes(id IRClosureID)[]*typedIRRangeBranchSite{
    if b==nil{return nil}
    frame:=b.rangeBranchFrames[id]
    if frame==nil{return nil}
    return append([]*typedIRRangeBranchSite(nil),frame.routes...)
}

// Membership authenticates capture and consumption; an outgoing
// route authenticates returning false to a parent. The consumer and
// its enclosing capture-only frames must not relay that code.
func(b *typedIRInstanceBindings) rangeBranchHasSite(id IRClosureID,site *typedIRRangeBranchSite,outgoing bool)bool{
    if b==nil||site==nil{return false}
    frame:=b.rangeBranchFrames[id]
    if frame==nil||frame.plan!=site.Plan||frame.closure==nil||frame.closure.ID!=id{return false}
    sites:=frame.members
    if outgoing{sites=frame.routes}
    count:=0
    for _,actual:=range sites{if actual==site{count++}}
    return count==1
}

func typedIRRangeBranchCount(ids []IRSymbolID,id IRSymbolID)int{
    n:=0
    for _,v:=range ids{if v==id{n++}}
    return n
}
func(b *typedIRInstanceBindings) rangeBranchCodeValid(plan *typedIRRangeBranchPlan)bool{
    if b==nil||b.Program==nil||b.Graph==nil||plan==nil||plan.Owner==nil||plan.Code==0||
        int(plan.Code)>=len(b.Program.Symbols)||plan.instance==nil||plan.lexical==nil{return false}
    p:=b.Program;owner:=plan.Owner;row:=p.Symbols[plan.Code]
    if _,err:=b.rangeReturnSignature(owner,plan.instance,plan.lexical);err!=nil{return false}
    if p.Function(owner.Symbol)!=owner||owner.InitOwner||owner.Instance!=plan.instance.ID||
        row.ID!=plan.Code||row.Object!=nil||row.Kind!=IRSymbolVar||row.Global||row.External||
        row.Package!=owner.Package||row.Type==0||int(row.Type)>=len(p.Types)||
        p.Types[row.Type].Go==nil||!types.Identical(p.Types[row.Type].Go,types.Typ[types.Int])||
        typedIRRangeBranchCount(owner.Locals,plan.Code)!=1||
        typedIRRangeBranchCount(owner.CapturedCells,plan.Code)!=1||
        typedIRRangeBranchCount(owner.Params,plan.Code)!=0||
        typedIRRangeBranchCount(owner.Results,plan.Code)!=0||owner.Receiver==plan.Code{return false}
    if ret:=b.RangeReturnOwner(owner);ret!=nil&&
        (ret.Flag==plan.Code||typedIRRangeReturnContains(ret.Results,plan.Code)){return false}
    return true
}

// The return plan's capture prefix retains its existing order. The
// independent branch code is always one final extra cell. This also
// lets later fixed-point passes recheck an already lowered mixed plan
// without retrofitting its capture list.
func(b *typedIRInstanceBindings) rangeBranchAppendCapture(id IRClosureID,expected []IRSymbolID)([]IRSymbolID,error){
    if b==nil{return nil,fmt.Errorf("missing actual range branch bindings")}
    frame:=b.rangeBranchFrames[id]
    if frame==nil{return expected,nil}
    if frame.plan==nil||frame.plan.Owner==nil||frame.closure==nil||frame.closure.ID!=id||frame.function==nil||
        b.actualRangeReturnShell(frame.closure)!=frame.function||
        frame.closure.Range==nil||frame.closure.LexicalOwner!=frame.plan.lexical||
        frame.function.Instance!=frame.plan.Owner.Instance||frame.function.Package!=frame.plan.Owner.Package||
        b.RangeBranchOwner(frame.plan.Owner)!=frame.plan||len(frame.members)==0||
        !b.rangeBranchCodeValid(frame.plan)||typedIRRangeReturnContains(expected,frame.plan.Code){
        return nil,fmt.Errorf("different actual range branch capture suffix")
    }
    for _,site:=range frame.members{
        if site==nil||site.Plan!=frame.plan||!b.rangeBranchHasSite(id,site,false){
            return nil,fmt.Errorf("different actual range branch member")
        }
    }
    for _,site:=range frame.routes{
        if !b.rangeBranchHasSite(id,site,false)||!b.rangeBranchHasSite(id,site,true)||
            site.consumer==frame.closure{
            return nil,fmt.Errorf("different actual outgoing range branch route")
        }
    }
    return append(expected,frame.plan.Code),nil
}

func typedIRRangeBranchSameSite(site *typedIRRangeBranchSite,plan *typedIRRangeBranchPlan,
    wanted typedIRRangeBranchWantedSite)bool{
    return site!=nil&&site.Plan==plan&&site.Statement==wanted.source.statement&&
        site.Target==wanted.source.target&&site.Label==wanted.source.label&&
        site.Statement!=nil&&site.Tok==site.Statement.Tok&&site.Code==wanted.code&&
        site.closure==wanted.closure&&site.consumer==wanted.consumer
}

// Prepare once per actual original lexical owner after the existing
// return-binding pass, before any bodies are lowered. Dynamic graph
// growth may introduce new owners but must never change the stored
// private codes, source identities or capture order of old owners.
func(b *typedIRInstanceBindings) prepareRangeBranchPlans()error{
    if b==nil||b.Program==nil||b.Graph==nil{return fmt.Errorf("missing range branch binding graph")}
    p:=b.Program
    owners:=map[*IRFunction]*typedIRRangeBranchWantedOwner{}
    frames:=map[IRClosureID]*typedIRRangeBranchWantedFrame{}
    var order []*typedIRRangeBranchWantedOwner
    for _,c:=range b.Graph.Closures(){
        if c.Range==nil{continue}
        inst:=b.Graph.Instance(c.Instance)
        local,err:=typedIRRangeLocalPlan(inst,c.Range)
        if err!=nil{return err}
        if len(local.outerBranches)==0{continue}
        owner,actual,chain,err:=b.rangeReturnChain(c)
        if err!=nil{return err}
        if actual!=inst||owner==nil||local.returnOwner!=c.LexicalOwner||len(chain)==0||
            chain[0]!=c{return fmt.Errorf("range branch differs from actual original lexical owner")}
        want:=owners[owner]
        if want==nil{
            want=&typedIRRangeBranchWantedOwner{owner:owner,instance:inst,lexical:c.LexicalOwner}
            owners[owner]=want;order=append(order,want)
        }else if want.instance!=inst||want.lexical!=c.LexicalOwner{
            return fmt.Errorf("conflicting actual range branch owner")
        }
        for _,source:=range local.outerBranches{
            if source.statement==nil||source.target==nil||source.label==nil{
                return fmt.Errorf("missing checked nonlocal range branch source")
            }
            for _,old:=range want.sites{
                if old.source.statement==source.statement{return fmt.Errorf("duplicate physical range branch")}
            }
            code:=int64(len(want.sites))+1
            if code<=0||(p.IntBits!=32&&p.IntBits!=64)||p.IntBits==32&&code>int64(^uint32(0)>>1){
                return fmt.Errorf("actual range branch code exceeds Go int")
            }
            // Authenticate the physical target frame against the
            // exact original lexical synthetic-parent chain. The
            // consumer must be a strict ancestor, never this source
            // callback (local labels are handled by the local plan).
            var consumer *typedIRClosure
            consumerIndex:=len(chain)
            if source.consumer!=nil{
                consumer=b.Graph.RangeClosure(inst.ID,source.consumer)
                if consumer==nil||consumer.Range!=source.consumer||consumer==c||
                    consumer.LexicalOwner!=c.LexicalOwner||b.actualRangeReturnShell(consumer)==nil{
                    return fmt.Errorf("missing actual enclosing range branch consumer")
                }
                found:=false
                for j:=1;j<len(chain);j++{
                    if chain[j]==consumer{consumerIndex=j;found=true;break}
                }
                if !found{return fmt.Errorf("range branch consumer outside actual synthetic ancestors")}
            }
            want.sites=append(want.sites,typedIRRangeBranchWantedSite{source:source,closure:c,consumer:consumer,code:code})
            // All enclosing constructors, even those above the
            // consumer, need the actual cell for descendant capture.
            // Only frames below the consumer may relay this code.
            for j,ancestor:=range chain{
                pending:=frames[ancestor.ID]
                if pending==nil{
                    pending=&typedIRRangeBranchWantedFrame{owner:want,closure:ancestor}
                    frames[ancestor.ID]=pending
                }else if pending.owner!=want||pending.closure!=ancestor{
                    return fmt.Errorf("conflicting actual range branch propagation frame")
                }
                pending.members=append(pending.members,code)
                if j<consumerIndex{pending.routes=append(pending.routes,code)}
            }
        }
    }
    if b.rangeBranchOwners==nil{b.rangeBranchOwners=map[*IRFunction]*typedIRRangeBranchPlan{}}
    if b.rangeBranchFrames==nil{b.rangeBranchFrames=map[IRClosureID]*typedIRRangeBranchFrame{}}
    for owner,plan:=range b.rangeBranchOwners{
        if plan==nil||owners[owner]==nil{return fmt.Errorf("lost actual range branch owner")}
    }
    for id,frame:=range b.rangeBranchFrames{
        want:=frames[id]
        if frame==nil||want==nil||frame.plan==nil||frame.plan.Owner!=want.owner.owner||
            frame.closure!=want.closure{return fmt.Errorf("lost actual range branch frame")}
    }
    for _,w:=range order{
        owner:=w.owner
        plan:=b.rangeBranchOwners[owner]
        if plan!=nil{
            if plan.Owner!=owner||plan.instance!=w.instance||plan.lexical!=w.lexical||
                !b.rangeBranchCodeValid(plan)||len(plan.sites)!=len(w.sites){
                return fmt.Errorf("different retained actual range branch owner")
            }
            for j,source:=range w.sites{
                if !typedIRRangeBranchSameSite(plan.sites[j],plan,source){
                    return fmt.Errorf("different retained actual range branch source")
                }
            }
            continue
        }
        if !typedIRRangeReturnUnlowered(owner)||p.Compiler==nil||p.Compiler.fs==nil{
            return fmt.Errorf("cannot retrofit lowered range branch owner")
        }
        span:=p.SpanNode(w.lexical)
        if span.File==0||span.File!=owner.File{return fmt.Errorf("range branch owner lacks actual source span")}
        id:=p.NewTemp(owner,p.TypeID(types.Typ[types.Int]),span)
        plan=&typedIRRangeBranchPlan{Owner:owner,Code:id,instance:w.instance,lexical:w.lexical}
        for _,site:=range w.sites{
            plan.sites=append(plan.sites,&typedIRRangeBranchSite{Plan:plan,Statement:site.source.statement,
                Target:site.source.target,Label:site.source.label,Tok:site.source.statement.Tok,
                Code:site.code,closure:site.closure,consumer:site.consumer})
        }
        owner.CapturedCells=typedIRRangeReturnAppendMissing(owner.CapturedCells,id)
        if !b.rangeBranchCodeValid(plan){return fmt.Errorf("invalid fresh range branch control cell")}
        b.rangeBranchOwners[owner]=plan
    }
    for _,c:=range b.Graph.Closures(){
        w:=frames[c.ID]
        if w==nil{continue}
        plan:=b.rangeBranchOwners[w.owner.owner]
        f:=b.actualRangeReturnShell(c)
        if plan==nil||f==nil||len(w.members)==0{return fmt.Errorf("missing actual range branch frame")}
        original,err:=b.closureSourceCaptures(c.ID)
        if err!=nil{return err}
        if ret:=b.rangeReturnFrames[c.ID];ret!=nil{
            if ret.plan==nil||ret.plan.Owner!=plan.Owner||ret.function!=f||ret.closure!=c{
                return fmt.Errorf("different actual return/branch owner")
            }
            original=append(original,ret.hidden...)
        }
        if typedIRRangeReturnContains(original,plan.Code){
            return fmt.Errorf("duplicate hidden range branch code")
        }
        expected:=append(append([]IRSymbolID(nil),original...),plan.Code)
        direct:=map[*ast.BranchStmt]*typedIRRangeBranchSite{}
        var members,routes []*typedIRRangeBranchSite
        seen:=map[int64]bool{}
        for _,code:=range w.members{
            if code<=0||code>int64(len(plan.sites))||seen[code]{
                return fmt.Errorf("invalid actual range branch member code")
            }
            seen[code]=true
            site:=plan.sites[code-1]
            if site==nil||site.Plan!=plan||site.Code!=code{return fmt.Errorf("different actual range branch member")}
            members=append(members,site)
            if site.closure==c{
                if direct[site.Statement]!=nil||site.consumer==c{return fmt.Errorf("different direct range branch")}
                direct[site.Statement]=site
            }
        }
        outgoing:=map[int64]bool{}
        for _,code:=range w.routes{
            if !seen[code]||outgoing[code]{return fmt.Errorf("invalid actual outgoing range branch code")}
            outgoing[code]=true
            site:=plan.sites[code-1]
            if site.consumer==c{return fmt.Errorf("range branch consumer cannot relay its own code")}
            routes=append(routes,site)
        }
        for _,site:=range direct{
            if !outgoing[site.Code]{return fmt.Errorf("range branch source lacks its actual outgoing route")}
        }
        if frame:=b.rangeBranchFrames[c.ID];frame!=nil{
            if frame.plan!=plan||frame.function!=f||frame.closure!=c||
                !typedIRRangeReturnIDsSame(f.Captures,expected)||
                len(frame.members)!=len(members)||len(frame.routes)!=len(routes)||len(frame.direct)!=len(direct){
                return fmt.Errorf("different retained actual range branch frame")
            }
            for i,site:=range members{if frame.members[i]!=site{return fmt.Errorf("different retained actual range branch member")}}
            for i,site:=range routes{if frame.routes[i]!=site{return fmt.Errorf("different retained actual range branch route")}}
            for stmt,site:=range direct{if frame.direct[stmt]!=site{return fmt.Errorf("different retained actual range branch statement")}}
            continue
        }
        if !typedIRRangeReturnUnlowered(f)||!typedIRRangeReturnUnlowered(plan.Owner)||
            !typedIRRangeReturnIDsSame(f.Captures,original){
            return fmt.Errorf("cannot retrofit lowered synthetic range branch captures")
        }
        b.rangeBranchFrames[c.ID]=&typedIRRangeBranchFrame{plan:plan,function:f,closure:c,direct:direct,members:members,routes:routes}
        f.Captures=expected
    }
    return nil
}
