package compiler

import (
    "fmt"
    "go/ast"
    "go/types"
)

// One lexical original invocation owns the private return flag and its
// already existing ordered Go result slots. Synthetic yield callbacks
// capture these SAME Place handles; their own result remains the Bool
// continuation. No synthetic checker source Var is invented.
type typedIRRangeReturnPlan struct {
    Owner *IRFunction
    Flag IRSymbolID
    Results []IRSymbolID
    Signature *types.Signature
    instance *typedIRInstance
    lexical ast.Node
}
type typedIRRangeReturnFrame struct {
    plan *typedIRRangeReturnPlan
    closure *typedIRClosure
    function *IRFunction
    returns map[*ast.ReturnStmt]bool
    hidden []IRSymbolID // ordered, only IDs not already in actual source captures
}
type typedIRRangeReturnWantedFrame struct {
    owner *IRFunction
    lexical ast.Node
    instance *typedIRInstance
    closure *typedIRClosure
    returns []*ast.ReturnStmt
}

func (b *typedIRInstanceBindings) RangeReturnOwner(f *IRFunction) *typedIRRangeReturnPlan {
    if b==nil{return nil}
    return b.rangeReturnOwners[f]
}
func (b *typedIRInstanceBindings) RangeReturnClosure(id IRClosureID) *typedIRRangeReturnPlan {
    if b==nil{return nil}
    frame:=b.rangeReturnFrames[id]
    if frame==nil{return nil}
    return frame.plan
}
func (b *typedIRInstanceBindings) RangeReturnStatement(id IRClosureID,s *ast.ReturnStmt) bool {
    if b==nil||s==nil{return false}
    frame:=b.rangeReturnFrames[id]
    return frame!=nil&&frame.returns[s]
}

func typedIRRangeReturnIDsSame(a,b []IRSymbolID) bool {
    if len(a)!=len(b){return false}
    for j:=range a{if a[j]!=b[j]{return false}}
    return true
}
func typedIRRangeReturnContains(ids []IRSymbolID,id IRSymbolID) bool {
    for _,v:=range ids{if v==id{return true}}
    return false
}
func typedIRRangeReturnAppendMissing(dst []IRSymbolID,more ...IRSymbolID) []IRSymbolID {
    for _,id:=range more{
        if !typedIRRangeReturnContains(dst,id){dst=append(dst,id)}
    }
    return dst
}
func typedIRRangeReturnUnlowered(f *IRFunction) bool {
    return f!=nil&&f.Entry!=0&&int(f.Entry)<len(f.Blocks)&&len(f.Blocks)==2&&
        len(f.Values)==1&&len(f.Places)==1&&len(f.Blocks[f.Entry].Instrs)==0&&
        f.Blocks[f.Entry].Term.Kind==IRTermInvalid
}

func (b *typedIRInstanceBindings) actualRangeReturnShell(c *typedIRClosure) *IRFunction {
    if b==nil||b.Graph==nil||b.Program==nil||c==nil||c.Instance==0||
        b.Graph.Closure(c.ID)!=c||c.Package==nil||c.Package.Type==nil{return nil}
    id:=b.closures[c.ID]
    f:=b.Program.Function(id)
    if id==0||f==nil||f.Symbol!=id||f.Closure!=c.ID||f.Instance!=c.Instance||
        f.Package!=b.Program.packageIDs[c.Package.Type]||f.InitOwner||f.Decl!=nil {
        return nil
    }
    if c.Range!=nil {
        if c.Literal!=nil||c.Range.Body==nil||f.Body!=c.Range.Body||
            b.Graph.RangeClosure(c.Instance,c.Range)!=c{return nil}
    }else{
        if c.Literal==nil||c.Literal.Body==nil||f.Body!=c.Literal.Body||
            b.Graph.closureIDs[c.Instance][c.Literal]!=c.ID{return nil}
    }
    return f
}

// The only original return owner is the same nearest original
// FuncDecl/FuncLit. Traverse the actual synthetic Parent chain and stop
// at that function, not at another range callback's Bool signature.
func (b *typedIRInstanceBindings) rangeReturnChain(c *typedIRClosure) (*IRFunction,*typedIRInstance,[]*typedIRClosure,error) {
    bad:=func()(*IRFunction,*typedIRInstance,[]*typedIRClosure,error){
        return nil,nil,nil,fmt.Errorf("range return lacks its exact enclosing source invocation")
    }
    if b==nil||b.Graph==nil||b.Program==nil||c==nil||c.Range==nil||c.LexicalOwner==nil {
        return bad()
    }
    inst:=b.Graph.Instance(c.Instance)
    if inst==nil||inst.External||inst.Package!=c.Package{return bad()}
    var chain []*typedIRClosure
    for current:=c;current!=nil; {
        if current.Instance!=c.Instance||current.Package!=c.Package||
            current.Range==nil||current.LexicalOwner!=c.LexicalOwner||
            b.actualRangeReturnShell(current)==nil{return bad()}
        chain=append(chain,current)
        if current.Parent==0 {
            lexical,ok:=c.LexicalOwner.(*ast.FuncDecl)
            if !ok||inst.InitOwner||inst.Decl!=lexical||lexical.Body==nil{return bad()}
            id:=b.functions[inst.ID]
            f:=b.Program.Function(id)
            if id==0||f==nil||f.Symbol!=id||f.Instance!=inst.ID||f.Closure!=0||f.InitOwner||
                f.Package!=b.Program.packageIDs[c.Package.Type]||f.Decl!=lexical||f.Body!=lexical.Body {
                return bad()
            }
            return f,inst,chain,nil
        }
        // Graph creates the enclosing closure before scanning its
        // children. Reject cycles or unrelated/forward frames.
        if current.Parent>=current.ID{return bad()}
        parent:=b.Graph.Closure(current.Parent)
        if parent==nil||parent.Instance!=c.Instance||parent.Package!=c.Package{return bad()}
        if parent.Range!=nil {
            if parent.Literal!=nil||parent.LexicalOwner!=c.LexicalOwner{return bad()}
            current=parent
            continue
        }
        literal,ok:=c.LexicalOwner.(*ast.FuncLit)
        if !ok||parent.Literal!=literal{return bad()}
        f:=b.actualRangeReturnShell(parent)
        if f==nil{return bad()}
        return f,inst,chain,nil
    }
    return bad()
}

// Authenticate all actual result slots against the lexical function's
// original checker result objects and its concrete signature. In
// particular names and anonymous slots are not inferred from the
// canonical interned callable signature, which ignores names.
func (b *typedIRInstanceBindings) rangeReturnSignature(f *IRFunction,inst *typedIRInstance,lexical ast.Node) (*types.Signature,error) {
    bad:=func()(*types.Signature,error){return nil,fmt.Errorf("range return has different actual lexical result slots")}
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||inst==nil||f.Instance!=inst.ID||
        inst.Package==nil||inst.Package.Info==nil||b.Graph.Instance(inst.ID)!=inst||
        b.Program.Function(f.Symbol)!=f||f.InitOwner{return bad()}
    var original,actual *types.Signature
    switch owner:=lexical.(type){
    case *ast.FuncDecl:
        if f.Closure!=0||inst.Decl!=owner||inst.Origin==nil||f.Decl!=owner{return bad()}
        original,_=inst.Origin.Type().(*types.Signature)
        actual=inst.Signature
    case *ast.FuncLit:
        c:=b.Graph.Closure(f.Closure)
        if c==nil||c.Literal!=owner||b.actualRangeReturnShell(c)!=f{return bad()}
        original,_=inst.Package.Info.TypeOf(owner).(*types.Signature)
        actual=c.Signature
    default:return bad()
    }
    p:=b.Program
    if original==nil||actual==nil||actual.TypeParams().Len()!=0||
        actual.Results().Len()!=original.Results().Len()||actual.Results().Len()!=len(f.Results)||
        f.Signature==0||int(f.Signature)>=len(p.Types)||p.Types[f.Signature].Go==nil||
        !types.Identical(p.Types[f.Signature].Go,actual){return bad()}
    seen:=map[IRSymbolID]bool{}
    for j,id:=range f.Results{
        if id==0||int(id)>=len(p.Symbols)||seen[id]{return bad()}
        seen[id]=true
        old,concrete:=original.Results().At(j),actual.Results().At(j)
        row:=p.Symbols[id]
        if old==nil||concrete==nil||old.Name()!=concrete.Name()||
            b.locals[f.Instance][old]!=id||row.Object!=old||row.Kind!=IRSymbolVar||
            row.Global||row.External||row.Package!=f.Package||row.Type==0||
            int(row.Type)>=len(p.Types)||p.Types[row.Type].Go==nil||
            !types.Identical(p.Types[row.Type].Go,concrete.Type()){return bad()}
    }
    return actual,nil
}

func (b *typedIRInstanceBindings) rangeReturnPlanFlagValid(plan *typedIRRangeReturnPlan) bool {
    if b==nil||b.Program==nil||plan==nil||plan.Owner==nil||plan.Flag==0||
        int(plan.Flag)>=len(b.Program.Symbols){return false}
    p:=b.Program
    flag:=p.Symbols[plan.Flag]
    if flag.Object!=nil||flag.Global||flag.External||flag.Kind!=IRSymbolVar||
        flag.Package!=plan.Owner.Package||flag.Type==0||int(flag.Type)>=len(p.Types)||
        p.Types[flag.Type].Go==nil||!types.Identical(p.Types[flag.Type].Go,types.Typ[types.Bool])||
        !typedIRRangeReturnContains(plan.Owner.Locals,plan.Flag)||
        !typedIRRangeReturnContains(plan.Owner.CapturedCells,plan.Flag){return false}
    for _,id:=range plan.Results {
        if id==plan.Flag||!typedIRRangeReturnContains(plan.Owner.CapturedCells,id){return false}
    }
    return true
}

// Derive exact marked callbacks from the fully demand-expanded actual
// source graph. A callback with a source Return marks every synthetic
// ancestor that must propagate it; original literals are separate
// return domains. Existing plans are reconciled, never retrofitted.
func (b *typedIRInstanceBindings) prepareRangeReturnPlans() error {
    if b==nil||b.Program==nil||b.Graph==nil{return fmt.Errorf("missing range return binding graph")}
    p:=b.Program
    returns:=map[IRClosureID][]*ast.ReturnStmt{}
    for _,c:=range b.Graph.Closures(){
        if c.Range==nil{continue}
        inst:=b.Graph.Instance(c.Instance)
        local,err:=typedIRRangeLocalPlan(inst,c.Range)
        if err!=nil{return err}
        if len(local.returns)!=0&&local.returnOwner!=c.LexicalOwner {
            return fmt.Errorf("range return has a different original lexical owner")
        }
        for _,stmt:=range local.returns{if stmt==nil{return fmt.Errorf("missing actual range return source")}}
        returns[c.ID]=append([]*ast.ReturnStmt(nil),local.returns...)
    }
    want:=map[IRClosureID]*typedIRRangeReturnWantedFrame{}
    owners:=map[*IRFunction]*typedIRRangeReturnWantedFrame{}
    var ownerOrder []*IRFunction
    for _,c:=range b.Graph.Closures(){
        if c.Range==nil||len(returns[c.ID])==0{continue}
        owner,inst,chain,err:=b.rangeReturnChain(c)
        if err!=nil{return err}
        // Same actual owner and lexical source for every route that
        // shares a result/flag. Identity is not a function name.
        if old:=owners[owner];old!=nil {
            if old.lexical!=c.LexicalOwner||old.instance!=inst{return fmt.Errorf("conflicting range return source owner")}
        }else{
            owners[owner]=&typedIRRangeReturnWantedFrame{owner:owner,lexical:c.LexicalOwner,instance:inst}
            ownerOrder=append(ownerOrder,owner)
        }
        for _,frame:=range chain{
            if old:=want[frame.ID];old!=nil {
                if old.owner!=owner||old.closure!=frame{return fmt.Errorf("conflicting synthetic range return frame")}
                continue
            }
            want[frame.ID]=&typedIRRangeReturnWantedFrame{owner:owner,lexical:c.LexicalOwner,
                instance:inst,closure:frame,returns:returns[frame.ID]}
        }
    }
    if b.rangeReturnOwners==nil{b.rangeReturnOwners=map[*IRFunction]*typedIRRangeReturnPlan{}}
    if b.rangeReturnFrames==nil{b.rangeReturnFrames=map[IRClosureID]*typedIRRangeReturnFrame{}}
    // No already granted source frame may silently vanish or gain a
    // new owner as the dynamic-call fixed point appends bodies.
    for owner:=range b.rangeReturnOwners {
        if owners[owner]==nil{return fmt.Errorf("lost actual range return owner")}
    }
    for id,frame:=range b.rangeReturnFrames {
        if frame==nil||want[id]==nil||frame.closure!=want[id].closure||frame.plan==nil||
            frame.plan.Owner!=want[id].owner{return fmt.Errorf("lost actual synthetic range return frame")}
    }
    for _,owner:=range ownerOrder {
        w:=owners[owner]
        sig,err:=b.rangeReturnSignature(owner,w.instance,w.lexical)
        if err!=nil{return err}
        plan:=b.rangeReturnOwners[owner]
        if plan!=nil {
            if plan.instance!=w.instance||plan.lexical!=w.lexical||plan.Signature!=sig||
                !typedIRRangeReturnIDsSame(plan.Results,owner.Results)||!b.rangeReturnPlanFlagValid(plan) {
                return fmt.Errorf("different retained range return owner binding")
            }
            continue
        }
        if !typedIRRangeReturnUnlowered(owner) {
            return fmt.Errorf("cannot retrofit lowered range return owner")
        }
        // The fresh flag is a private IR storage symbol, not a Go
        // source object. The original result slots already exist.
        if p.Compiler==nil||p.Compiler.fs==nil{return fmt.Errorf("range return owner lacks checked source")}
        span:=p.SpanNode(w.lexical)
        if span.File==0{return fmt.Errorf("range return owner lacks actual source span")}
        id:=p.NewTemp(owner,p.TypeID(types.Typ[types.Bool]),span)
        plan=&typedIRRangeReturnPlan{Owner:owner,Flag:id,Results:append([]IRSymbolID(nil),owner.Results...),
            Signature:sig,instance:w.instance,lexical:w.lexical}
        owner.CapturedCells=typedIRRangeReturnAppendMissing(owner.CapturedCells,id)
        owner.CapturedCells=typedIRRangeReturnAppendMissing(owner.CapturedCells,plan.Results...)
        if !b.rangeReturnPlanFlagValid(plan){return fmt.Errorf("invalid fresh range return flag/result owner")}
        b.rangeReturnOwners[owner]=plan
    }
    for _,c:=range b.Graph.Closures(){
        w:=want[c.ID]
        if w==nil{continue}
        plan:=b.rangeReturnOwners[w.owner]
        f:=b.actualRangeReturnShell(c)
        if plan==nil||f==nil{return fmt.Errorf("missing synthetic range return binding")}
        original,err:=b.closureSourceCaptures(c.ID)
        if err!=nil{return err}
        var hidden []IRSymbolID
        for _,id:=range append([]IRSymbolID{plan.Flag},plan.Results...){
            if !typedIRRangeReturnContains(original,id){hidden=typedIRRangeReturnAppendMissing(hidden,id)}
        }
        expected:=append(append([]IRSymbolID(nil),original...),hidden...)
        if frame:=b.rangeReturnFrames[c.ID];frame!=nil {
            // An already retained independent branch plan contributes
            // only its authenticated final private code cell.
            if branch:=b.RangeBranchClosure(c.ID);branch!=nil&&branch.Owner!=plan.Owner{
                return fmt.Errorf("different retained return/branch owner")
            }
            full,err:=b.rangeBranchAppendCapture(c.ID,expected)
            if err!=nil{return err}
            if frame.plan!=plan||frame.function!=f||frame.closure!=c||
                !typedIRRangeReturnIDsSame(frame.hidden,hidden)||
                !typedIRRangeReturnIDsSame(f.Captures,full)||len(frame.returns)!=len(w.returns) {
                return fmt.Errorf("different retained synthetic range return capture binding")
            }
            for _,stmt:=range w.returns{if !frame.returns[stmt]{return fmt.Errorf("different retained range return source")}}
            continue
        }
        if !typedIRRangeReturnUnlowered(f)||!typedIRRangeReturnUnlowered(plan.Owner)||
            !typedIRRangeReturnIDsSame(f.Captures,original) {
            return fmt.Errorf("cannot retrofit lowered synthetic range return captures")
        }
        direct:=map[*ast.ReturnStmt]bool{}
        for _,stmt:=range w.returns{
            if stmt==nil||direct[stmt]{return fmt.Errorf("duplicate exact range return source")}
            direct[stmt]=true
        }
        b.rangeReturnFrames[c.ID]=&typedIRRangeReturnFrame{plan:plan,closure:c,function:f,
            returns:direct,hidden:append([]IRSymbolID(nil),hidden...)}
        f.Captures=expected
    }
    return nil
}
