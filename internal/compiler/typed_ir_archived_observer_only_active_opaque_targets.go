package compiler

// Actual active source-only observer census shared by the explicit
// observer-only generated caller. No unentered original startup
// ownership construction or strict effect sealing is available.
import (
    "fmt"
    "go/ast"
    "go/types"
)

// Join actual entered generated/retained source AST objects to the
// complete physical checked call/reference roster. Original unentered
// source is not counted as an executable observer. Runtime proof still
// requires all actual IR external/direct/interface uses independently.
type typedIROwnedArchivedRunnableActiveOpaqueObservers struct{References,Calls map[string]bool}
func typedIROwnedArchivedRunnableActiveOpaqueTargets(source *IRProgram,observed *typedIROwnedArchivedCombinedObservation)(*typedIROwnedArchivedRunnableActiveOpaqueObservers,error){
    fail:=func(reason string)(*typedIROwnedArchivedRunnableActiveOpaqueObservers,error){return nil,fmt.Errorf("unproved actual active opaque source observer: %s",reason)}
    if source==nil||observed==nil||observed.Dynamic==nil||observed.Dynamic.IR==nil||observed.Dynamic.IR.bindings==nil||
        observed.Dynamic.IR.bindings.Graph==nil||source.archiveSource==nil||source.archiveSource.graph==nil||
        source.archiveSource.graph.ownedSource==nil{return fail("actual complete combined source/IR")}
    q:=observed.Dynamic.IR.bindings.Graph;cut:=q.archiveCutObservation
    if cut==nil||cut.combinedStartup!=observed.candidate||cut.retainedStartup==nil{return fail("exact actual combined retained-root graph")}
    report:=source.archiveSource.graph.ownedSource.report
    if report==nil||report.SourceReferences==nil||!report.SourceReferences.Complete||report.SourceCalls==nil||!report.SourceCalls.Complete{
        return fail("complete actual checked source references and calls")
    }
    type key struct{owner,file,pkg,name string;start,end int}
    refs:=map[key]bool{};calls:=map[key]bool{}
    for _,r:=range report.SourceReferences.Sites{
        if r.Package==""||!source.StockPaths[r.Package]{continue}
        k:=key{r.Owner,r.GoFile,r.Package,r.Name,r.Start,r.End};if refs[k]{return fail("duplicate exact opaque checked reference")}
        refs[k]=true
    }
    for _,r:=range report.SourceCalls.Sites{
        if r.Package==""||!source.StockPaths[r.Package]{continue}
        k:=key{r.Owner,r.GoFile,r.Package,r.Name,r.Start,r.End};if calls[k]{return fail("duplicate exact opaque checked call")}
        calls[k]=true
    }
    projected:=observed.ProjectedActive
    get:=observed.ProjectedGetActive
    projectedOwner:="";projectedCalls,getCalls:=0,0
    if cut.combinedStartup.projected!=nil{if projected==nil||projected.source!=source||projected.bindings!=observed.Dynamic.IR.bindings||projected.loadOrigin==nil||projected.loadOrigin.Pkg()==nil{return fail("exact projected source call scope")};projectedOwner=projected.loadOrigin.Pkg().Path()}else if projected!=nil{return fail("unexpected projected source call scope")}
    if cut.combinedStartup.projected!=nil&&cut.combinedStartup.projected.Get!=nil{if get==nil||!get.coexistsWith(projected)||get.loadOrigin==nil||get.loadOrigin.Pkg()==nil||get.loadOrigin.Pkg().Path()!=projectedOwner{return fail("exact additional projected bytes source call scope")}}else if get!=nil{return fail("unexpected projected bytes source call scope")}
    active:=&typedIROwnedArchivedRunnableActiveOpaqueObservers{References:map[string]bool{},Calls:map[string]bool{}}
    for _,inst:=range q.Instances(){
        if inst==nil{return fail("actual instance")}
        if inst.External||cut.seen[inst.ID]!=""{continue}
        if inst.Package==nil||inst.Package.Info==nil{return fail("actual generated checked source owner")}
        type nodeRow struct{node ast.Node;owner string}
        nodes:=[]nodeRow{}
        if inst.InitOwner{
            if q.Initializer(inst.Package.Type)!=inst.ID{return fail("actual retained initializer owner")}
            for ordinal,root:=range inst.Package.Info.InitOrder{
                keep,e:=cut.checkedProjectedInitializer(inst.Package,ordinal,root);if e!=nil{return nil,e};if !keep{continue}
                row,ok:=cut.retainedStartup.allInitializers[root];if !ok||row.pkg!=inst.Package{return fail("exact retained root pointer")}
                nodes=append(nodes,nodeRow{root.Rhs,row.Request.Owner})
            }
        }else{
            if inst.Decl==nil||inst.Decl.Body==nil||len(inst.Args)!=0{return fail("actual nongeneric generated declaration")}
            span:=source.SpanNode(inst.Decl)
            if span.File==0{return fail("actual physical generated declaration")}
            decl,e:=typedIRDiagnosticDeclarationFor(source,span.File,inst.Decl);if e!=nil{return nil,e}
            body,e:=typedIRArchivedProjectedGetAppendActiveSourceBody(source,q,inst);if e!=nil{return nil,e}
            nodes=append(nodes,nodeRow{body,decl.ID})
        }
        for _,n:=range nodes{
            span:=source.SpanNode(n.node)
            if n.node==nil||n.owner==""||span.File==0||int(span.File)>=len(source.Files){return fail("actual generated/retained physical source scope")}
            file:=source.Files[span.File];if file.AST==nil{return fail("actual physical source AST")}
            parents:=typedIRDiagnosticParents(file.AST);invalid:=""
            match:=func(expr ast.Node,obj types.Object,roster map[key]bool,call bool){
                if obj==nil||obj.Pkg()==nil||!source.StockPaths[obj.Pkg().Path()]{return}
                sp:=source.SpanNode(expr)
                k:=key{n.owner,file.Path,obj.Pkg().Path(),obj.Name(),sp.Start,sp.End}
                if sp.File!=span.File||sp.Start<span.Start||sp.End>span.End||sp.End<=sp.Start||!roster[k]{invalid="different actual opaque source target pointer/physical extent";return}
                if call{if projectedOwner!=""&&k.pkg==projectedOwner{
                    hasMatch:=projected.isOpaqueSourceCall(n.owner,expr,obj);getMatch:=get!=nil&&get.isOpaqueSourceCall(n.owner,expr,obj)
                    if hasMatch==getMatch{invalid="unproved or duplicate active projected stock source call";return}
                    if hasMatch{projectedCalls++}else{getCalls++}
                };active.Calls[k.pkg]=true}else{active.References[k.pkg]=true}
                delete(roster,k)
            }
            ast.Inspect(n.node,func(node ast.Node)bool{
                if node==nil||invalid!=""{return false}
                if _,ok:=node.(*ast.FuncLit);ok{invalid="unmodeled active closure source domain";return false}
                if call,ok:=node.(*ast.CallExpr);ok{
                    obj,_,_,_:=typedIRArchiveDiagnosticCallObject(inst.Package.Info,call.Fun)
                    if fn,ok:=obj.(*types.Func);ok{match(call,fn,calls,true)}
                }
                id,ok:=node.(*ast.Ident);if !ok{return true}
                obj:=inst.Package.Info.Uses[id]
                expr:=typedIRArchiveDiagnosticReferenceExpr(id,inst.Package.Info,parents)
                switch o:=obj.(type){
                case *types.Var:if typedIRArchiveDiagnosticGlobalID(o)!=""{match(expr,o,refs,false)}
                case *types.Func:if !typedIRArchiveDiagnosticReferenceIsCall(expr,id,inst.Package.Info,parents){match(expr,o,refs,false)}
                }
                return true
            })
            if invalid!=""{return fail(invalid)}
            // Any physically reported opaque observer inside this
            // actually entered checked source extent must be consumed.
            for k:=range refs{if k.owner==n.owner&&k.file==file.Path&&k.start>=span.Start&&k.end<=span.End{return fail("unjoined active physical opaque reference")}}
            for k:=range calls{if k.owner==n.owner&&k.file==file.Path&&k.start>=span.Start&&k.end<=span.End{return fail("unjoined active physical opaque call")}}
        }
    }
    if projected!=nil&&projectedCalls!=1{return fail("actual sole projected stock source call")}
    if get!=nil&&getCalls!=1||get==nil&&getCalls!=0{return fail("actual sole additional projected bytes stock source call")}
    return active,nil
}

