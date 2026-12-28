package compiler

import (
    "fmt"
    "go/ast"
)

// The direct Sprint proof alone shares immutable census rows within an
// actual verified inventory-finalization or ordinary-emission phase.
// No cache is retained on the planner or carried across these phases.
type typedIRDirectSprintPhase struct {
    q *typedIRInterfacePlanner
    program *IRProgram
    bindings *typedIRInstanceBindings
    files *typedIRRecursiveMethodFileIndex
    frames map[*IRFunction]*typedIRDirectSprintFrame
    forwarded *typedIRForwardedSprintIndex // lazy immutable whole caller census, only explicit forwarding
}
type typedIRDirectSprintFrame struct {
    source *Package
    instance *typedIRInstance
    membership map[ast.Expr]int
    census *typedIRFmtDomain
}
func newTypedIRDirectSprintPhase(q *typedIRInterfacePlanner)*typedIRDirectSprintPhase{
    if q==nil||q.program==nil||q.familyBindings==nil||q.familyBindings.Program!=q.program||q.familyBindings.Graph==nil{return nil}
    return &typedIRDirectSprintPhase{q:q,program:q.program,bindings:q.familyBindings,
        files:newTypedIRRecursiveMethodFileIndex(q.program),frames:map[*IRFunction]*typedIRDirectSprintFrame{}}
}
func(x *typedIRDirectSprintPhase) frame(q *typedIRInterfacePlanner,f *IRFunction)*typedIRDirectSprintFrame{
    if x==nil||q==nil||x.q!=q||x.program!=q.program||x.bindings!=q.familyBindings||
        f==nil||x.program.Function(f.Symbol)!=f{return nil}
    if row,ok:=x.frames[f];ok{return row}
    source,instance,roots:=typedIRMethodSiteSourceRoots(x.bindings,f)
    if source==nil||instance==nil{x.frames[f]=nil;return nil}
    row:=&typedIRDirectSprintFrame{source:source,instance:instance,membership:map[ast.Expr]int{}}
    // Match the original typedIRMethodSiteInFrame search separately
    // for each original root. Membership counts exactly one root,
    // not merely the presence of an expression in some AST.
    for _,root:=range roots{
        if root==nil{continue}
        seen:=map[ast.Expr]bool{}
        var visit func(ast.Node)
        visit=func(n ast.Node){
            ast.Inspect(n,func(node ast.Node)bool{
                if node==nil{return false}
                if e,ok:=node.(ast.Expr);ok{seen[e]=true}
                switch t:=node.(type){
                case *ast.FuncLit:return false
                case *ast.RangeStmt:
                    if x.bindings.Graph.RangeClosure(f.Instance,t)!=nil{visit(t.X);return false}
                }
                return true
            })
        }
        visit(root)
        for e:=range seen{row.membership[e]++}
    }
    x.frames[f]=row
    return row
}
func(x *typedIRDirectSprintPhase) sourceLookup(q *typedIRInterfacePlanner,f *IRFunction,span IRSpan,accept func(ast.Expr)bool)(ast.Expr,*Package,*typedIRInstance,bool){
    row:=x.frame(q,f)
    if row==nil||accept==nil||span.File==0||int(span.File)>=len(x.program.Files){return nil,nil,nil,false}
    file:=x.program.Files[span.File]
    if file.AST==nil||file.Source==nil||file.Package!=f.Package||x.program.fileIDs[file.AST]!=span.File{return nil,nil,nil,false}
    expressions:=x.files.expressions(x.program,span.File)
    if expressions==nil{return nil,nil,nil,false}
    var found ast.Expr
    count:=0
    for _,e:=range expressions[span]{
        if x.program.SpanNode(e)==span&&accept(e)&&row.membership[e]==1{count++;found=e}
    }
    if count==0{return nil,nil,nil,false}
    return found,row.source,row.instance,count==1
}
func(x *typedIRDirectSprintPhase) domain(q *typedIRInterfacePlanner,f *IRFunction,plan *typedIRStdCallPlan)(*typedIRFmtDomain,error){
    row:=x.frame(q,f)
    if row==nil||plan==nil||(plan.kind!=typedIRStdSprint&&plan.kind!=typedIRStdSprintln){return nil,fmt.Errorf("different actual direct Sprint census owner")}
    if row.census==nil{
        census,err:=q.nativeFmtDomainCensus(f)
        if err!=nil{return nil,err}
        row.census=census
    }
    // Only physical lookup maps are shared. The formatting decision,
    // recursion guard and directive state belong to the current site.
    proof:=*row.census
    proof.plan=plan
    proof.active=map[IRValueID]bool{}
    proof.spec=nil
    return &proof,nil
}
