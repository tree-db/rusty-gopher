package compiler

import (
    "fmt"
    "go/ast"
)

// A range function body is a synthetic callback, but a source defer
// in that body belongs to the nearest original FuncDecl or FuncLit.
// Attach an exact private lexical control owner, not a Go type, value,
// variable, capture-place or result slot. Each actual original
// invocation creates its own runtime registration scope.
type typedIRRangeDeferPlan struct {
    owner *IRFunction
    instance *typedIRInstance
    lexical ast.Node
}
type typedIRRangeDeferFrame struct {
    plan *typedIRRangeDeferPlan
    closure *typedIRClosure
    function *IRFunction
    defers map[*ast.DeferStmt]bool
}

func (b *typedIRInstanceBindings) validRangeDeferPlan(plan *typedIRRangeDeferPlan) bool {
    if b==nil||b.Program==nil||b.Graph==nil||plan==nil||plan.owner==nil||
        plan.instance==nil||plan.lexical==nil{return false}
    owner:=plan.owner
    if owner.Symbol==0||owner.RangeDeferOwner!=owner.Symbol||
        b.Program.Function(owner.Symbol)!=owner||owner.InitOwner||
        owner.Instance!=plan.instance.ID||b.Graph.Instance(owner.Instance)!=plan.instance||
        plan.instance.External||plan.instance.Package==nil||plan.instance.Package.Type==nil||
        owner.Package!=b.Program.packageIDs[plan.instance.Package.Type]||owner.Body==nil{return false}
    switch lexical:=plan.lexical.(type){
    case *ast.FuncDecl:
        return owner.Closure==0&&owner.Decl==lexical&&owner.Body==lexical.Body&&
            plan.instance.Decl==lexical&&b.functions[plan.instance.ID]==owner.Symbol
    case *ast.FuncLit:
        c:=b.Graph.Closure(owner.Closure)
        return c!=nil&&c.Literal==lexical&&c.Range==nil&&b.actualRangeReturnShell(c)==owner
    }
    return false
}

// Return the original lexical owner only for a marked actual source
// frame. An original nested FuncLit never borrows its parent's queue:
// if it has a range defer, its own source invocation is the owner.
func (b *typedIRInstanceBindings) RangeDeferOwner(f *IRFunction) *IRFunction {
    if b==nil||b.Program==nil||b.Graph==nil||f==nil||f.RangeDeferOwner==0||
        b.Program.Function(f.Symbol)!=f{return nil}
    owner:=b.Program.Function(f.RangeDeferOwner)
    plan:=b.rangeDeferOwners[owner]
    if !b.validRangeDeferPlan(plan)||plan.owner!=owner{return nil}
    if f==owner{return owner}
    frame:=b.rangeDeferFrames[f.Closure]
    if frame==nil||frame.plan!=plan||frame.function!=f||frame.closure==nil||
        frame.closure.Range==nil||frame.closure.LexicalOwner!=plan.lexical||
        b.actualRangeReturnShell(frame.closure)!=f||
        f.Instance!=owner.Instance||f.Package!=owner.Package{return nil}
    return owner
}
func (b *typedIRInstanceBindings) RangeDeferStatement(id IRClosureID,stmt *ast.DeferStmt) bool {
    if b==nil||id==0||stmt==nil{return false}
    frame:=b.rangeDeferFrames[id]
    return frame!=nil&&frame.closure!=nil&&frame.closure.ID==id&&frame.plan!=nil&&
        frame.plan.owner!=nil&&b.RangeDeferOwner(frame.function)==frame.plan.owner&&frame.defers[stmt]
}

type typedIRRangeDeferWanted struct {
    owner *IRFunction
    instance *typedIRInstance
    lexical ast.Node
    closure *typedIRClosure
    defers []*ast.DeferStmt
}

// Install private owner markers only after all actual concrete shells
// exist and before lowering. The same lexical ancestry proof already
// used for nonlocal range returns also proves the enclosing original
// invocation here; no return plan needs to exist. Nested synthetic
// frames that construct an inner callback relay the same scope even
// when they themselves contain no direct defer statement.
func (b *typedIRInstanceBindings) prepareRangeDeferPlans() error {
    if b==nil||b.Program==nil||b.Graph==nil{return fmt.Errorf("missing range defer binding graph")}
    p:=b.Program
    direct:=map[IRClosureID][]*ast.DeferStmt{}
    for _,c:=range b.Graph.Closures(){
        if c.Range==nil{continue}
        local,err:=typedIRRangeLocalPlan(b.Graph.Instance(c.Instance),c.Range)
        if err!=nil{return err}
        if len(local.defers)!=0&&local.returnOwner!=c.LexicalOwner{
            return fmt.Errorf("range defer has a different original lexical owner")
        }
        for _,stmt:=range local.defers{if stmt==nil||stmt.Call==nil{return fmt.Errorf("missing actual range defer source")}}
        direct[c.ID]=append([]*ast.DeferStmt(nil),local.defers...)
    }
    wantedOwners:=map[*IRFunction]*typedIRRangeDeferWanted{}
    wantedFrames:=map[IRClosureID]*typedIRRangeDeferWanted{}
    var ownerOrder []*IRFunction
    for _,c:=range b.Graph.Closures(){
        if c.Range==nil||len(direct[c.ID])==0{continue}
        owner,inst,chain,err:=b.rangeReturnChain(c)
        if err!=nil{return err}
        if old:=wantedOwners[owner];old!=nil{
            if old.instance!=inst||old.lexical!=c.LexicalOwner{return fmt.Errorf("conflicting lexical range defer owner")}
        }else{
            wantedOwners[owner]=&typedIRRangeDeferWanted{owner:owner,instance:inst,lexical:c.LexicalOwner}
            ownerOrder=append(ownerOrder,owner)
        }
        for _,frame:=range chain{
            if old:=wantedFrames[frame.ID];old!=nil{
                if old.closure!=frame||old.owner!=owner||old.instance!=inst||old.lexical!=c.LexicalOwner{
                    return fmt.Errorf("conflicting synthetic range defer frame")
                }
                continue
            }
            wantedFrames[frame.ID]=&typedIRRangeDeferWanted{owner:owner,instance:inst,lexical:c.LexicalOwner,
                closure:frame,defers:direct[frame.ID]}
        }
    }
    if b.rangeDeferOwners==nil{b.rangeDeferOwners=map[*IRFunction]*typedIRRangeDeferPlan{}}
    if b.rangeDeferFrames==nil{b.rangeDeferFrames=map[IRClosureID]*typedIRRangeDeferFrame{}}

    // Repeated dynamic-root saturation must preserve actual owners
    // and direct source statements, not replace or retrofit lowered
    // control frames. No existing marker may borrow another plan.
    for owner,plan:=range b.rangeDeferOwners{
        w:=wantedOwners[owner]
        if w==nil||plan==nil||plan.owner!=owner||plan.instance!=w.instance||plan.lexical!=w.lexical||
            !b.validRangeDeferPlan(plan){return fmt.Errorf("lost actual lexical range defer owner")}
    }
    for id,frame:=range b.rangeDeferFrames{
        w:=wantedFrames[id]
        if w==nil||frame==nil||frame.closure!=w.closure||frame.plan==nil||frame.plan.owner!=w.owner||
            b.RangeDeferOwner(frame.function)!=w.owner||len(frame.defers)!=len(w.defers){
            return fmt.Errorf("lost actual synthetic range defer frame")
        }
        for _,stmt:=range w.defers{if !frame.defers[stmt]{return fmt.Errorf("different retained range defer source")}}
    }
    for _,f:=range p.Functions{
        if f.RangeDeferOwner!=0&&b.RangeDeferOwner(f)==nil{return fmt.Errorf("unproved existing range defer owner marker")}
    }
    for _,owner:=range ownerOrder{
        w:=wantedOwners[owner]
        if b.rangeDeferOwners[owner]!=nil{continue}
        if owner.RangeDeferOwner!=0||!typedIRRangeReturnUnlowered(owner){
            return fmt.Errorf("cannot retrofit lowered lexical range defer owner")
        }
        plan:=&typedIRRangeDeferPlan{owner:owner,instance:w.instance,lexical:w.lexical}
        owner.RangeDeferOwner=owner.Symbol
        if !b.validRangeDeferPlan(plan){return fmt.Errorf("different actual lexical range defer owner")}
        b.rangeDeferOwners[owner]=plan
    }
    for _,closure:=range b.Graph.Closures(){
        w:=wantedFrames[closure.ID]
        if w==nil||b.rangeDeferFrames[closure.ID]!=nil{continue}
        owner:=w.owner
        plan:=b.rangeDeferOwners[owner]
        f:=b.actualRangeReturnShell(closure)
        if plan==nil||f==nil||f==owner||closure.Range==nil||f.RangeDeferOwner!=0||
            !typedIRRangeReturnUnlowered(f)||!typedIRRangeReturnUnlowered(owner){
            return fmt.Errorf("cannot retrofit lowered synthetic range defer scope")
        }
        statements:=map[*ast.DeferStmt]bool{}
        for _,stmt:=range w.defers{
            if stmt==nil||stmt.Call==nil||statements[stmt]{return fmt.Errorf("duplicate actual range defer source")}
            statements[stmt]=true
        }
        f.RangeDeferOwner=owner.Symbol
        b.rangeDeferFrames[closure.ID]=&typedIRRangeDeferFrame{plan:plan,closure:closure,function:f,defers:statements}
        if b.RangeDeferOwner(f)!=owner{return fmt.Errorf("different actual synthetic range defer scope")}
    }
    return nil
}
