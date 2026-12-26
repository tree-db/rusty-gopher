package compiler

import (
    "go/ast"
    "go/token"
    "go/types"
)

// Compound shifts share the ordinary IRBinary trap route, but their
// actual source span is the AssignStmt, not a BinaryExpr. This proof
// accepts only the already checked direct scalar slot transaction:
// sampled RHS, actual slot load, shift, then the exact same slot store.
// A body trap occurs before that final store.
// This does not extend the active-defer, callback or storage profile.
func typedIRNegativeShiftCompoundSite(p *IRProgram,b *typedIRInstanceBindings,owner *Package,
    f *IRFunction,block IRBlockID,index int,i IRInstr,count types.Type)bool{
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||owner==nil||owner.Info==nil||
        f==nil||p.Function(f.Symbol)!=f||f.Body==nil||f.InitOwner||f.Closure!=0||f.RangeDeferOwner!=0||
        block==0||int(block)>=len(f.Blocks)||f.Blocks[block].ID!=block||index<1||
        index+1>=len(f.Blocks[block].Instrs)||i.Op!=IRBinary||len(i.Inputs)!=2||len(i.Results)!=1||
        len(i.Places)!=0||i.Callee!=0||i.Symbol!=0||i.Instance!=0||i.Closure!=0||
        len(i.SelectCases)!=0||!typedIRNegativeShiftSigned(count)||
        i.Span.File==0||int(i.Span.File)>=len(p.Files){return false}
    file:=p.Files[i.Span.File]
    if file.AST==nil||file.Source==nil||file.Package!=f.Package||p.fileIDs[file.AST]!=i.Span.File||
        p.SourcePackage(f.Package)!=owner{return false}
    actual:=f.Blocks[block].Instrs[index]
    if actual.Op!=i.Op||actual.Token!=i.Token||actual.Span!=i.Span||len(actual.Inputs)!=2||len(actual.Results)!=1||
        actual.Inputs[0]!=i.Inputs[0]||actual.Inputs[1]!=i.Inputs[1]||actual.Results[0]!=i.Results[0]{return false}
    var assignToken token.Token
    switch i.Token{case token.SHL:assignToken=token.SHL_ASSIGN;case token.SHR:assignToken=token.SHR_ASSIGN;default:return false}
    var assignment *ast.AssignStmt
    matches:=0
    ast.Inspect(f.Body,func(n ast.Node)bool{
        if _,literal:=n.(*ast.FuncLit);literal{return false}
        a,ok:=n.(*ast.AssignStmt)
        if ok&&p.SpanNode(a)==i.Span{assignment=a;matches++}
        return true
    })
    if matches!=1||assignment==nil||assignment.Tok!=assignToken||
        len(assignment.Lhs)!=1||len(assignment.Rhs)!=1{return false}
    lhs,rhs:=assignment.Lhs[0],assignment.Rhs[0]
    name,ok:=ast.Unparen(lhs).(*ast.Ident);if !ok{return false}
    variable,ok:=owner.Info.ObjectOf(name).(*types.Var)
    if !ok||variable==nil||variable.Pkg()!=owner.Type||!typedIRNegativeShiftScalar(variable.Type(),true){return false}
    source,leftOwner:=typedIRMethodSiteSourceOwner(b,f,lhs)
    rightSource,rightOwner:=typedIRMethodSiteSourceOwner(b,f,rhs)
    if source!=owner||rightSource!=owner||leftOwner==nil||leftOwner!=rightOwner||
        leftOwner!=b.Graph.Instance(f.Instance)||!typedIRMethodSiteIdentical(owner.Info.TypeOf(rhs),count)||
        !typedIRMethodSiteIdentical(owner.Info.TypeOf(lhs),variable.Type()){return false}
    left,right,result:=i.Inputs[0],i.Inputs[1],i.Results[0]
    if left==0||right==0||result==0||left==right||left==result||right==result||
        !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,left),variable.Type())||
        !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,right),count)||
        !typedIRMethodSiteIdentical(typedIRMethodSiteValueType(p,f,result),variable.Type())||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,i.Type),variable.Type()){return false}
    load,store:=f.Blocks[block].Instrs[index-1],f.Blocks[block].Instrs[index+1]
    if load.Op!=IRLoad||len(load.Places)!=1||len(load.Inputs)!=0||len(load.Results)!=1||
        load.Results[0]!=left||load.Span!=i.Span||store.Op!=IRStore||
        len(store.Places)!=1||len(store.Inputs)!=1||len(store.Results)!=0||
        store.Inputs[0]!=result||store.Places[0]!=load.Places[0]||store.Span!=i.Span{return false}
    id:=load.Places[0]
    if id==0||int(id)>=len(f.Places){return false}
    place:=f.Places[id]
    if place.ID!=id||place.Kind!=IRPlaceSymbol||place.Symbol==0||int(place.Symbol)>=len(p.Symbols)||
        place.Parent!=0||place.Base!=0||place.Index!=0||len(place.Field)!=0||
        (place.Span!=p.SpanNode(lhs)&&place.Span!=p.SpanNode(name)){return false}
    sym:=p.Symbols[place.Symbol]
    if sym.ID!=place.Symbol||sym.Kind!=IRSymbolVar||sym.External||sym.Object!=variable||sym.Type!=place.Type||
        !typedIRMethodSiteIdentical(typedIRMethodSiteType(p,place.Type),variable.Type()){return false}
    // The sampled right value must originate in this same checked RHS
    // before the left slot load. The three actual SSA definitions and
    // their only consumers are joined against the whole entered frame.
    rhsSpan,innerSpan:=p.SpanNode(rhs),p.SpanNode(ast.Unparen(rhs))
    defs:=map[IRValueID]int{}
    uses:=map[IRValueID]int{}
    tracked:=func(v IRValueID)bool{return v==left||v==right||v==result}
    for _,bb:=range f.Blocks[1:]{
        for _,v:=range bb.Term.Inputs{if tracked(v){return false}}
        for k,op:=range bb.Instrs{
            if tracked(op.Callee){return false}
            for _,c:=range op.SelectCases{if tracked(c.Channel)||tracked(c.Send){return false}}
            for _,v:=range op.Results{
                if !tracked(v){continue}
                defs[v]++
                if bb.ID!=block{return false}
                switch v{
                case left:if k!=index-1{return false}
                case right:
                    if k>=index-1||(op.Span!=rhsSpan&&op.Span!=innerSpan)||
                        f.Values[right].Span!=op.Span{return false}
                case result:if k!=index{return false}
                }
            }
            for n,v:=range op.Inputs{
                if !tracked(v){continue}
                uses[v]++
                if bb.ID!=block{return false}
                switch v{
                case left:if k!=index||n!=0{return false}
                case right:if k!=index||n!=1{return false}
                case result:if k!=index+1||n!=0{return false}
                }
            }
        }
    }
    for _,pl:=range f.Places{if tracked(pl.Base)||tracked(pl.Index){return false}}
    return defs[left]==1&&defs[right]==1&&defs[result]==1&&uses[left]==1&&uses[right]==1&&uses[result]==1
}
