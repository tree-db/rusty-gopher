package compiler

import "go/ast"

// The existing diagnostic Builder prospect may advance to a real provider
// only by joining the identical actual Builder receiver/sink graph to the
// same completed encoder Writer and its full panic contract. Native
// zero-local Builder and direct pointer methods already share the ordinary
// stream renderer; this ticket does not create a second Builder runtime.
type nativeStartupBuilderReady struct {
    c *Compiler
    init *closedPackageInitPlan
    source *nativeStartupBuilderProspect
    writer *closedEncoderWriterEmission
}

// Pure prospective finalization. Keep the final no-fail compiler install
// in the owning command transaction. The ready Writer must be the actual
// selected encoder plan, not merely its AST shape or a new rederived plan.
func(q *nativeStartupBuilderProspect) withWriter(c *Compiler,init *closedPackageInitPlan,writer *closedEncoderWriterEmission)*nativeStartupBuilderReady{
    if q==nil||c==nil||init==nil||init.stockTestOnly||len(q.imports)==0||
        writer==nil||writer.p==nil||writer.init!=init||writer.owners==nil||writer.preview==nil||
        !writer.panics.complete()||writer.panics.owners!=writer.owners||writer.panics.preview!=writer.preview||
        c.heapProfileName!=heapMode||c.heapClasses==""||!c.stockStringByte||c.pkgs["strings"]!=nil{
        return nil
    }
    units:=0
    for _,unit:=range init.units{if unit.pkg==writer.p{units++}}
    if units!=1{return nil}
    for spec,row:=range q.imports{
        if row==nil||row.pkg!=writer.p||row.spec!=spec||row.writer!=writer.owners||row.sinks==0||
            !row.owns(c,row.pkg,row.file,spec)||!row.matchesWriter(writer){
            return nil
        }
    }
    return &nativeStartupBuilderReady{c:c,init:init,source:q,writer:writer}
}

func(q *nativeStartupBuilderReady) owns(c *Compiler,p *Package,f *ast.File,spec *ast.ImportSpec)bool{
    if q==nil||q.c!=c||q.init==nil||q.writer==nil||q.writer.init!=q.init||
        !q.writer.panics.complete()||p!=q.writer.p||q.source==nil{return false}
    row:=q.source.imports[spec]
    return row!=nil&&row.writer==q.writer.owners&&row.owns(c,p,f,spec)&&row.matchesWriter(q.writer)
}

// Only the actual atomic install and emitter phase may pass this check.
// Diagnostic traversal and pending receiver census cannot impersonate it.
func(q *nativeStartupBuilderReady) matchesInstalled(c *Compiler)bool{
    return q!=nil&&q.c==c&&q.init==c.closedPackageInit&&q.writer==c.closedEncoderWriterEmission&&
        q.writer!=nil&&q.writer.init==q.init&&q.writer.panics.complete()
}
