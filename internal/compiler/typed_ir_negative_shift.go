package compiler

import (
    "crypto/sha256"
    "fmt"
    "go/ast"
    "go/constant"
    "go/token"
    "go/types"
    "os"
    "path/filepath"
)

// Only a finite direct scalar command graph with trap-free deferred
// targets may transport this private body-origin language trap through
// its ordinary generated defer frames. This is not Go panic/recover,
// arbitrary Rust panic catching, or a general unwind grant.
type typedIRNegativeShiftSite struct{
    fn *IRFunction
    block IRBlockID
    index int
}
type typedIRNegativeShiftOperands struct{
    op token.Token
    left,right IRValueID
    result IRValueID
    span IRSpan
}
type typedIRNegativeShiftPlan struct{
    program *IRProgram
    context *typedIRPanicDeferContexts
    potential map[typedIRNegativeShiftSite]typedIRNegativeShiftOperands
    sites map[typedIRNegativeShiftSite]typedIRNegativeShiftOperands
    enabled bool
}

func typedIRNegativeShiftSigned(t types.Type)bool{
    if t==nil{return false}
    b,ok:=types.Unalias(t).Underlying().(*types.Basic)
    return ok&&b.Info()&types.IsInteger!=0&&b.Info()&types.IsUnsigned==0
}
func typedIRNegativeShiftScalar(t types.Type,storage bool)bool{
    if t==nil{return false}
    t=types.Unalias(t)
    if n,ok:=t.(*types.Named);ok&&(n.TypeParams().Len()!=0||n.TypeArgs().Len()!=0){return false}
    b,ok:=t.Underlying().(*types.Basic)
    if !ok||b.Kind()==types.Uintptr||b.Kind()==types.UnsafePointer||
        storage&&b.Info()&types.IsUntyped!=0{return false}
    return b.Info()&(types.IsInteger|types.IsBoolean|types.IsString)!=0
}
func typedIRNegativeShiftValue(t types.Type)bool{
    if typedIRNegativeShiftScalar(t,false){return true}
    if t==nil{return false}
    q,ok:=t.(*types.Tuple);if !ok{return false}
    for i:=0;i<q.Len();i++{if !typedIRNegativeShiftScalar(q.At(i).Type(),false){return false}}
    return true
}
func typedIRNegativeShiftSDK(p *IRProgram)bool{
    if p==nil||p.StockProfile==nil{return false}
    profile:=p.StockProfile
    if profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""||
        !filepath.IsAbs(profile.GoRoot){return false}
    root,err:=filepath.EvalSymlinks(profile.GoRoot)
    if err!=nil||!filepath.IsAbs(root){return false}
    // The explicit first-line diagnostic corresponds to these exact
    // canonical runtime panicshift and errorString definitions.
    for rel,digest:=range map[string]string{
        "panic.go":"4951c11983710ee957881d230290aa8cb130a873d83c55c86a0e4c7ecd35d190",
        "error.go":"138957e6d2a126af0d6b2d032466fbe2bc3c95bb57b058a00987e814b2385e1f",
    }{
        path:=filepath.Join(root,"src","runtime",rel)
        actual,err:=filepath.EvalSymlinks(path);if err!=nil||actual!=path{return false}
        info,err:=os.Lstat(path);if err!=nil||!info.Mode().IsRegular(){return false}
        raw,err:=os.ReadFile(path);if err!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!=digest{return false}
    }
    return true
}

func prepareTypedIRNegativeShift(p *IRProgram,q *typedIRInterfacePlanner,transaction *typedIRPanicDeferContextTransaction)*typedIRNegativeShiftPlan{
    // Other source/provider profiles retain their prior rendering;
    // they are not covered by this bounded language-trap correction.
    if p==nil{return nil}
    hasDefer,hasShift:=false,false
    for _,f:=range p.Functions{if f!=nil&&len(f.Blocks)>1{
        if f.RangeDeferOwner!=0{hasDefer=true}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
            if i.Op==IRDefer{hasDefer=true}
            if i.Op==IRBinary&&(i.Token==token.SHL||i.Token==token.SHR)&&len(i.Inputs)==2&&
                typedIRNegativeShiftSigned(typedIRMethodSiteValueType(p,f,i.Inputs[1])){hasShift=true}
        }}
    }}
    if !hasDefer||!hasShift{return nil}
    if p.Compiler==nil||p.Entry==0||p.Function(p.Entry)==nil||p.IntBits!=64||p.GoSizes==nil||
        len(p.Packages)!=2||len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||
        !typedIRChannelOrdinaryOwnership(p)||p.ownedV7!=nil||p.archiveDisposableTerminal!=nil||
        p.archiveStartupPreview!=nil||p.selectedSourceModules!=nil||p.selectedSourceUse!=nil||
        len(p.manualInitializerOwners)!=0||q==nil||q.program!=p||q.inventoryPending||
        q.stock==nil||!q.stock.matches(p,q)||q.familyBindings==nil||
        transaction==nil||transaction.planner!=q||transaction.program!=p||typedIRHasGoSource(p){return nil}
    profile:=p.StockProfile
    if profile==nil||profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||
        profile.GoAMD64!="v1"||profile.GoFlags!=""||profile.GoExperiment!=""{return nil}
    owner:=p.SourcePackage(1)
    if owner==nil||owner.Type==nil||owner.Info==nil||!owner.Type.Complete()||len(owner.Type.Imports())!=0{return nil}
    context:=transaction.get(p,q.familyBindings)
    plan:=&typedIRNegativeShiftPlan{program:p,context:context,potential:map[typedIRNegativeShiftSite]typedIRNegativeShiftOperands{}}
    // A checked nonnegative constant does not need a panic path.
    // Otherwise a signed count may trap when an actual active source
    // defer is possible. If the exact context proof is unavailable in
    // this ordinary closed single-command profile, conservatively
    // consider each signed site potentially active.
    for _,f:=range p.Functions{
        if f==nil||len(f.Blocks)<2||context!=nil&&!context.active[f]{continue}
        defs:=map[IRValueID]IRInstr{}
        duplicates:=map[IRValueID]bool{}
        for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{for _,id:=range i.Results{
            if _,exists:=defs[id];exists{duplicates[id]=true}
            defs[id]=i
        }}}
        for _,block:=range f.Blocks[1:]{for index,i:=range block.Instrs{
            if i.Op!=IRBinary||(i.Token!=token.SHL&&i.Token!=token.SHR)||
                len(i.Inputs)!=2||len(i.Results)!=1||!typedIRNegativeShiftSigned(typedIRMethodSiteValueType(p,f,i.Inputs[1])){continue}
            count,exists:=defs[i.Inputs[1]]
            if exists&&!duplicates[i.Inputs[1]]&&count.Op==IRConst&&count.Constant!=nil&&
                count.Constant.Kind()==constant.Int&&constant.Sign(count.Constant)>=0{continue}
            plan.potential[typedIRNegativeShiftSite{fn:f,block:block.ID,index:index}]=typedIRNegativeShiftOperands{
                op:i.Token,left:i.Inputs[0],right:i.Inputs[1],result:i.Results[0],span:i.Span}
        }}
    }
    if len(plan.potential)==0{return nil}
    // Keep the explicit refusal disposition unless the whole narrower
    // language-marker proof succeeds. Never fall back to a Rust panic
    // for an unproved potentially active signed runtime shift here.
    if context!=nil&&context.program==p{
        if accepted:=prepareTypedIRNegativeShiftMarker(p,q.familyBindings,owner,plan);accepted!=nil{return accepted}
    }
    return plan
}

func prepareTypedIRNegativeShiftMarker(p *IRProgram,b *typedIRInstanceBindings,owner *Package,disposition *typedIRNegativeShiftPlan)*typedIRNegativeShiftPlan{
    roster,ok:=typedIRPanicCallableRoster(p,b);if !ok{return nil}
    plan:=&typedIRNegativeShiftPlan{program:p,context:disposition.context,potential:disposition.potential,sites:map[typedIRNegativeShiftSite]typedIRNegativeShiftOperands{}}
    checkedType:=func(id IRTypeID,storage bool)bool{
        if id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return false}
        if storage{return typedIRNegativeShiftScalar(p.Types[id].Go,true)}
        return typedIRNegativeShiftValue(p.Types[id].Go)
    }
    globals:=map[IRSymbolID]bool{}
    for _,id:=range p.Packages[1].Globals{
        if id==0||int(id)>=len(p.Symbols)||globals[id]{return nil}
        s:=p.Symbols[id]
        v,ok:=s.Object.(*types.Var)
        if s.ID!=id||s.Kind!=IRSymbolVar||!s.Global||s.External||s.Package!=1||
            !checkedType(s.Type,true)||!ok||v==nil||v.Pkg()!=owner.Type||v.Parent()!=owner.Type.Scope(){return nil}
        globals[id]=true
    }
    calls:=map[*IRFunction]map[*IRFunction]bool{}
    deferred:=map[*IRFunction]bool{}
    unsafeDeferred:=map[*IRFunction]bool{}
    for f,sig:=range roster{
        if f.Package!=1||f.Closure!=0||f.RangeDeferOwner!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||
            sig!=nil&&sig.Variadic(){return nil}
        locals:=map[IRSymbolID]bool{}
        for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals}{
            seenGroup:=map[IRSymbolID]bool{}
            for _,id:=range group{
                if id==0||int(id)>=len(p.Symbols)||seenGroup[id]{return nil}
                seenGroup[id]=true
                s:=p.Symbols[id]
                if s.ID!=id||s.Kind!=IRSymbolVar||s.Global||s.External||s.Package!=1||!checkedType(s.Type,true){return nil}
                locals[id]=true
            }
        }
        for j,v:=range f.Values[1:]{if int(v.ID)!=j+1||!checkedType(v.Type,false){return nil}}
        for j,pl:=range f.Places[1:]{
            if int(pl.ID)!=j+1||pl.Parent!=0||pl.Base!=0||pl.Index!=0||len(pl.Field)!=0{return nil}
            if pl.Kind==IRPlaceBlank{
                if pl.Symbol!=0||pl.Type!=0&&!checkedType(pl.Type,true){return nil}
                continue
            }
            if pl.Kind!=IRPlaceSymbol||!locals[pl.Symbol]&&!globals[pl.Symbol]||
                !checkedType(pl.Type,true)||p.Symbols[pl.Symbol].Type!=pl.Type{return nil}
        }
        for j,block:=range f.Blocks[1:]{
            if int(block.ID)!=j+1{return nil}
            switch block.Term.Kind{case IRJump,IRBranch,IRReturn,IRUnreachable:default:return nil}
            for index,i:=range block.Instrs{
                if i.Callee!=0||i.Closure!=0||i.Receiver!=IRReceiverNone||i.DeclaringReceiver!=0||
                    len(i.FieldPath)!=0||i.Spread||i.Ellipsis||i.BoundMask!=0||len(i.CompositeKeys)!=0||
                    len(i.SelectCases)!=0||i.SelectDefault{return nil}
                if i.Op!=IRCall&&i.Op!=IRDefer&&i.Instance!=0{return nil}
                switch i.Op{
                case IRConst,IRDeclare,IRZero,IRLoad,IRStore,IRConvert,IRTuple,IRExtract:
                    if i.Symbol!=0&&!locals[i.Symbol]&&!globals[i.Symbol]{return nil}
                case IRUnary:
                    switch i.Token{case token.ADD,token.SUB,token.NOT,token.XOR:default:return nil}
                case IRBinary:
                    if len(i.Inputs)!=2||len(i.Results)!=1{return nil}
                    switch i.Token{
                    case token.ADD,token.SUB,token.MUL,token.AND,token.OR,token.XOR,token.AND_NOT,
                        token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ,token.LAND,token.LOR:
                    case token.SHL,token.SHR:
                        unsafeDeferred[f]=true
                        count:=typedIRMethodSiteValueType(p,f,i.Inputs[1])
                        key:=typedIRNegativeShiftSite{fn:f,block:block.ID,index:index}
                        if _,potential:=plan.potential[key];!potential{continue}
                        // The precise current source binary expression
                        // must own the actual sampled signed-count IR.
                        expr,_,_,ok:=typedIRWorkerLocalSource(b,f,i.Span,func(x ast.Expr)bool{
                            op,ok:=ast.Unparen(x).(*ast.BinaryExpr)
                            return ok&&op.Op==i.Token&&typedIRMethodSiteIdentical(owner.Info.TypeOf(op.Y),count)
                        })
                        if (!ok||expr==nil)&&!typedIRNegativeShiftCompoundSite(p,b,owner,f,block.ID,index,i,count){return nil}
                        plan.sites[key]=typedIRNegativeShiftOperands{
                            op:i.Token,left:i.Inputs[0],right:i.Inputs[1],result:i.Results[0],span:i.Span}
                    default:return nil // No division, remainder or unknown trap.
                    }
                case IRCall,IRDefer:
                    if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){return nil}
                    s:=p.Symbols[i.Symbol]
                    if s.Kind==IRSymbolBuiltin{
                        if i.Op!=IRCall||i.Instance!=0||
                            s.Object!=types.Universe.Lookup("print")&&s.Object!=types.Universe.Lookup("println"){return nil}
                        continue
                    }
                    target:=p.Function(i.Symbol)
                    ts,exists:=roster[target]
                    if !exists||ts==nil||target.InitOwner||target.Instance!=i.Instance||
                        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.Type),ts){return nil}
                    // The already prepared context proved every actual
                    // direct call/registration source binding.
                    if i.Op==IRDefer{
                        deferred[target]=true
                        unsafeDeferred[f]=true
                    }else{
                        if calls[f]==nil{calls[f]=map[*IRFunction]bool{}}
                        calls[f][target]=true
                    }
                default:return nil
                }
            }
        }
    }
    if len(plan.sites)!=len(plan.potential)||len(deferred)==0{return nil}
    // Deferred targets are synchronous acyclic direct scalar graphs.
    // No deferred invocation can create another language trap or
    // registration under this profile; callback panic handling remains
    // the unchanged backend behavior.
    active,done:=map[*IRFunction]bool{},map[*IRFunction]bool{}
    var safe func(*IRFunction)bool
    safe=func(f *IRFunction)bool{
        if done[f]{return true}
        if active[f]||unsafeDeferred[f]{return false}
        active[f]=true
        for child:=range calls[f]{if !safe(child){return false}}
        delete(active,f);done[f]=true;return true
    }
    for f:=range deferred{if !safe(f){return nil}}
    if !typedIRNegativeShiftSDK(p){return nil}
    plan.enabled=true
    return plan
}

func(s *typedIRNegativeShiftPlan) marker(p *IRProgram,f *IRFunction,block IRBlockID,index int,op token.Token,left,right IRValueID)(bool,error){
    if s==nil{return false,nil}
    if p==nil||s.program!=p||f==nil||p.Function(f.Symbol)!=f{
        return false,fmt.Errorf("different actual negative shift language-trap owner")
    }
    key:=typedIRNegativeShiftSite{fn:f,block:block,index:index}
    proof,potential:=s.potential[key]
    if !potential{return false,nil}
    if block==0||int(block)>=len(f.Blocks)||index<0||index>=len(f.Blocks[block].Instrs){
        return false,fmt.Errorf("different actual active-frame signed shift site")
    }
    actual:=f.Blocks[block].Instrs[index]
    if actual.Op!=IRBinary||actual.Token!=op||proof.op!=op||len(actual.Inputs)!=2||len(actual.Results)!=1||
        proof.left!=left||proof.right!=right||actual.Inputs[0]!=left||actual.Inputs[1]!=right||
        actual.Results[0]!=proof.result||actual.Span!=proof.span{
        return false,fmt.Errorf("different actual sampled negative shift operands")
    }
    if !s.enabled{return false,fmt.Errorf("negative signed shift may unwind a deferred source frame outside the checked language-trap profile")}
    if s.context==nil||s.context.program!=p||s.sites[key]!=proof{
        return false,fmt.Errorf("different actual checked negative shift marker site")
    }
    return true,nil
}
