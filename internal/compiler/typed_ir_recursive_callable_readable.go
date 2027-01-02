package compiler

import "maps"

// A recursive callable nominal family already has one checked ordinary
// carrier, closure/assignment proof and shared-cell ownership. Combined
// readable presentation only composes with that same physical family
// when its active ordinary module plan is the checked source plan and
// no related frame can relocate a declaration or enter a structured
// renderer. The generic local token/name renderer remains unchanged.
func(r *typedIRRecursiveCallablePlan) readableLayoutOwnership() bool {
    if r==nil||r.program==nil||r.bindings==nil||r.bindings.Program!=r.program||
        r.bindings.Graph==nil||len(r.members)==0{return false}
    p,b:=r.program,r.bindings
    if p.Compiler==nil||!p.Compiler.typedIRReadableLocals||!p.Compiler.typedIRReadableModules{return false}
    owner:=p.readableModulePlan
    if owner==nil||owner.program!=p||owner.bindings!=b||owner.packages==nil||owner.files==nil||owner.declarations==nil||owner.globalPresentation==nil{return false}
    fresh,err:=planTypedIRReadableModules(p,b,nil,nil)
    if err!=nil||fresh==nil||fresh.program!=p||fresh.bindings!=b||
        !maps.Equal(owner.packages,fresh.packages)||!maps.Equal(owner.files,fresh.files)||
        !maps.Equal(owner.declarations,fresh.declarations)||!maps.Equal(owner.globalPresentation,fresh.globalPresentation){return false}
    statics,err:=prepareTypedIRReadableStaticNames(p)
    if err!=nil||statics==nil{return false}
    relatedFrames:=0
    for _,f:=range p.Functions{
        if f==nil{return false}
        related:=r.related[f.Signature]
        symbols:=make(map[IRSymbolID]bool)
        for _,group:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{
            for _,id:=range group{
                if id==0||int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return false}
                symbols[id]=true;related=related||r.related[p.Symbols[id].Type]
            }
        }
        if f.Receiver!=0{
            id:=f.Receiver
            if int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return false}
            symbols[id]=true;related=related||r.related[p.Symbols[id].Type]
        }
        for _,v:=range f.Values{if v.ID!=0{related=related||r.related[v.Type]}}
        for _,place:=range f.Places{if place.ID!=0{related=related||r.related[place.Type]}}
        // A discarded related call/conversion still consumes or produces
        // the checked family in the ordinary frame. Include its exact
        // operation metadata even if it materializes no local result.
        for _,block:=range f.Blocks[1:]{
            for _,op:=range block.Instrs{
                related=related||r.related[op.Type]||r.related[op.DeclaringReceiver]
                if op.Symbol!=0{
                    if int(op.Symbol)>=len(p.Symbols)||p.Symbols[op.Symbol].ID!=op.Symbol{return false}
                    related=related||r.related[p.Symbols[op.Symbol].Type]
                }
            }
        }
        if !related{continue}
        relatedFrames++
        set,err:=statics.forFunction(p,f)
        if err!=nil||set==nil||owner.packages[f.Package]==""||owner.files[f.File]==""{return false}
        // Existing ordinary readable CFG/region proof must decline this
        // frame; ordinary PC, value and local storage remain intact.
        if typedIRReadableRegions(p,f,owner)!=nil{return false}
        slots:=typedIRReadableLocalSlotSources(p,f,owner)
        for id:=range symbols{
            if r.related[p.Symbols[id].Type]&&slots[id]!=nil{return false}
        }
    }
    return relatedFrames>0
}
