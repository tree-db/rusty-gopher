package compiler

// Private ordinary concrete graph / common IR rejoin for the checked
// constant-true early-return source proof. This is a semantic reduction
// only for an actual ordinary generated instance; no manual, archive,
// selected-source policy, package initializer or closure gets this hook.
// Package selection/initializers and original lexical source indexing
// are unchanged. The unentered tail is accounted as unreachable source,
// not as newly supported operations or an admitted provider.
import(
    "fmt"
    "go/ast"
    "go/types"
)

// The ordinary reduction belongs only to the actual ordinary IR program.
// In particular, a plain archive can have no selectedSourceProgram policy
// but still be an archive. Match the same eligibility before graph
// expansion that the common lowerer requires, rather than discovering a
// disallowed archive only after the graph has omitted source demand.
func typedIRCheckedConstantEarlyReturnOrdinaryProgram(p *IRProgram)bool{
    return p!=nil&&p.Compiler!=nil&&!p.constantEarlyReturnExplicitAppend&&p.Compiler.heapProfileName==""&&
        p.externalPlan==nil&&p.externalValueStartup==nil&&p.dependencyCapsuleInput==nil&&
        p.TestingPackage==nil&&p.TestingType==nil&&len(p.TestRoots)==0&&p.TestingGoVersion==""&&len(p.TestingProfile)==0&&
        p.manualPlan==nil&&p.archiveSource==nil&&p.ownedV7==nil&&p.selectedSourceDispositions==nil&&
        p.manualOrdinaryResources==nil&&p.manualLocalResourcePlan==nil&&p.manualLocalResourceSource==nil&&
        p.localSourceDisposition==nil&&p.privateInitializerPartition==nil&&p.archiveDisposableTerminal==nil&&p.archiveStartupPreview==nil
}
func(q *typedIRInstanceGraph) constantEarlyReturnOrdinaryGraph()bool{
    return q!=nil&&typedIRCheckedConstantEarlyReturnOrdinaryProgram(q.constantEarlyReturnProgram)&&
        q.manualPlan==nil&&q.selectedSourceProgram==nil&&q.archiveCutObservation==nil&&len(q.localResourceCallbacks)==0
}

// A direct checked call from the independently rooted command entry is
// enough to guarantee demand for this exact separately reduced donor. The
// entry itself must not have a checked constant-return proof: its full
// source expansion therefore observes the direct call regardless of which
// candidate is expanded first. No declaration found only in the tail
// under consideration, indirect call, or lexical name may supply coverage.
func(q *typedIRInstanceGraph) constantEarlyReturnEntryAtomicDonor(pkg *Package,dep *types.Package)bool{
    if !q.constantEarlyReturnOrdinaryGraph()||pkg==nil||pkg.Info==nil||pkg.Type==nil||dep==nil{return false}
    p:=q.constantEarlyReturnProgram
    if p.Entry==0||int(p.Entry)>=len(p.Symbols){return false}
    entry,ok:=p.Symbols[p.Entry].Object.(*types.Func)
    if !ok||entry==nil||entry.Pkg()!=pkg.Type||entry.Origin()!=entry{return false}
    row,ok:=q.decls[entry]
    root:=q.byOrigin[entry]
    if !ok||row.p!=pkg||row.decl==nil||row.decl.Body==nil||len(root)!=1{return false}
    x:=q.Instance(root[0])
    if x==nil||x.Origin!=entry||x.Package!=pkg||x.Decl!=row.decl||x.External||x.InitOwner||x.Manual!=nil||x.LocalResource!=nil||len(x.Args)!=0{return false}
    if proof,e:=typedIRCheckedConstantEarlyReturnSourceFor(pkg.Info,row.decl,entry);e==nil||proof!=nil{return false}
    for _,stmt:=range row.decl.Body.List{
        es,ok:=stmt.(*ast.ExprStmt);if !ok{continue}
        call,ok:=ast.Unparen(es.X).(*ast.CallExpr);if !ok||call.Ellipsis.IsValid(){continue}
        id,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok{continue}
        fn,ok:=pkg.Info.Uses[id].(*types.Func)
        if !ok||fn==nil||fn==entry||fn.Pkg()!=pkg.Type||fn.Origin()!=fn{continue}
        sig,ok:=fn.Type().(*types.Signature)
        if !ok||sig.Recv()!=nil||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{continue}
        d,ok:=q.decls[fn]
        if !ok||d.p!=pkg||d.decl==nil||d.decl.Body==nil{continue}
        donor,e:=typedIRCheckedConstantEarlyReturnSourceFor(pkg.Info,d.decl,fn)
        if e!=nil||donor==nil||!donor.matchesCheckedSource(pkg.Info,d.decl,fn)||!typedIRCheckedConstantEarlyReturnAtomicTailRef(donor,dep){continue}
        if q.expanded==len(q.instances){
            // On the complete graph, the independently rooted donor
            // must really have been demanded and reduced. No source-only
            // assertion can substitute for the actual recorded proof.
            ids:=q.byOrigin[fn]
            if len(ids)!=1{continue}
            actual:=q.Instance(ids[0])
            if actual==nil||actual.Origin!=fn||actual.Package!=pkg||actual.Decl!=d.decl||actual.constantEarlyReturn==nil||
                !actual.constantEarlyReturn.matchesCheckedSource(pkg.Info,d.decl,fn)||!typedIRCheckedConstantEarlyReturnAtomicTailRef(actual.constantEarlyReturn,dep){continue}
        }
        return true
    }
    return false
}

// Existing external startup ownership is not inferred from removing an
// unreachable call. Canonical sync/atomic has a separate exact checked
// source startup receipt; other external imports retain their previous
// expansion if this tail could remove a real provider operation.
// A tail of direct primitive print statements has no such call edge.
func(q *typedIRInstanceGraph) constantEarlyReturnStartupSafe(proof *typedIRCheckedConstantEarlyReturnSource)bool{
    if proof==nil{return false}
    unknownExternal:=false
    atomicImporters:=0
    for _,pkg:=range q.order{
        if pkg==nil||pkg.Type==nil{return false}
        for _,dep:=range pkg.Type.Imports(){
            if dep!=nil&&q.packages[dep]==nil&&dep.Path()=="sync/atomic"{atomicImporters++}
        }
    }
    for _,pkg:=range q.order{
        if pkg==nil||pkg.Type==nil{return false}
        for _,dep:=range pkg.Type.Imports(){
            if dep==nil{return false}
            if q.packages[dep]!=nil{continue}
            if dep.Path()=="sync/atomic"{
                owner,e:=typedIRAtomicInt64CheckedOwner(dep)
                if e==nil{
                    if _,e=typedIRAtomicBoolCheckedOwner(dep,owner);e==nil{
                        // This tail itself can supply the importer's
                        // existing startup-only credential. For a single
                        // canonical importer only, also allow a separate
                        // exact canonical tail directly demanded by the
                        // independently nonreduced command entry. Prior
                        // traversal order is not an authority.
                        if proof.origin!=nil&&proof.origin.Pkg()==pkg.Type&&
                            typedIRCheckedConstantEarlyReturnAtomicTailRef(proof,dep){continue}
                        if atomicImporters==1&&q.constantEarlyReturnEntryAtomicDonor(pkg,dep){continue}
                    }
                }
            }
            unknownExternal=true
        }
    }
    if !unknownExternal{return true}
    for _,stmt:=range proof.tail{
        es,ok:=stmt.(*ast.ExprStmt)
        if !ok{return false}
        call,ok:=ast.Unparen(es.X).(*ast.CallExpr)
        if !ok||call.Ellipsis.IsValid(){return false}
        id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
        if !ok{return false}
        obj:=proof.info.Uses[id]
        if obj!=types.Universe.Lookup("print")&&obj!=types.Universe.Lookup("println"){return false}
        for _,arg:=range call.Args{
            t:=proof.info.TypeOf(arg)
            if t==nil{return false}
            if _,ok:=types.Unalias(t).(*types.Basic);!ok{return false}
            safe:=true
            ast.Inspect(arg,func(n ast.Node)bool{
                if !safe{return false}
                switch x:=n.(type){
                case *ast.BasicLit,*ast.ParenExpr,*ast.UnaryExpr,*ast.BinaryExpr:
                case *ast.Ident:
                    use:=proof.info.Uses[x]
                    switch v:=use.(type){
                    case *types.Var,*types.Const:
                        if v.Pkg()!=nil&&v.Pkg()!=proof.origin.Pkg(){safe=false}
                    default:safe=false
                    }
                case nil:
                default:safe=false
                }
                return safe
            })
            if !safe{return false}
        }
    }
    return true
}

// Failure to match the source theorem leaves ordinary expansion exactly
// as before. A matched theorem is installed only on the actual unique
// generated nongeneric instance, after scanning its pure first guard.
func(q *typedIRInstanceGraph) selectConstantEarlyReturn(x *typedIRInstance)(*typedIRCheckedConstantEarlyReturnSource,error){
    if !q.constantEarlyReturnOrdinaryGraph()||x==nil||x.InitOwner||x.External||x.Manual!=nil||x.LocalResource!=nil||
        len(x.Args)!=0||x.Decl==nil||x.Decl.Body==nil||x.Origin==nil||x.Signature==nil||x.Package==nil||x.Package.Info==nil||
        (x.Origin.Name()=="init"&&x.Signature.Recv()==nil){
        return nil,nil
    }
    if x.constantEarlyReturn!=nil{return nil,fmt.Errorf("duplicate checked ordinary constant-return graph proof")}
    proof,e:=typedIRCheckedConstantEarlyReturnSourceFor(x.Package.Info,x.Decl,x.Origin)
    if e!=nil||!q.constantEarlyReturnStartupSafe(proof){return nil,nil}
    actual,ok:=q.decls[x.Origin]
    ids:=q.byOrigin[x.Origin]
    if proof==nil||!proof.matchesCheckedSource(x.Package.Info,x.Decl,x.Origin)||!q.constantEarlyReturnStartupSafe(proof)||q.Instance(x.ID)!=x||
        !ok||actual.p!=x.Package||actual.decl!=x.Decl||x.Origin.Origin()!=x.Origin||x.Signature==nil||
        !types.Identical(x.Signature,x.Origin.Type())||len(ids)!=1||ids[0]!=x.ID||
        len(q.refs[x.ID])!=0||len(q.closureIDs[x.ID])!=0||len(q.rangeIDs[x.ID])!=0||len(q.captured[x.ID])!=0{
        return nil,fmt.Errorf("different actual ordinary constant-return source instance")
    }
    return proof,nil
}

func(q *typedIRInstanceGraph) recordConstantEarlyReturn(x *typedIRInstance,proof *typedIRCheckedConstantEarlyReturnSource)error{
    if !q.constantEarlyReturnOrdinaryGraph()||x==nil||q.Instance(x.ID)!=x||x.constantEarlyReturn!=nil||
        x.Package==nil||proof==nil||!proof.matchesCheckedSource(x.Package.Info,x.Decl,x.Origin)||!q.constantEarlyReturnStartupSafe(proof)||
        len(q.refs[x.ID])!=0||len(q.closureIDs[x.ID])!=0||len(q.rangeIDs[x.ID])!=0||len(q.captured[x.ID])!=0{
        return fmt.Errorf("different actual checked constant-return guard source demand")
    }
    x.constantEarlyReturn=proof
    return nil
}

type typedIRCheckedConstantEarlyReturnSourceSpan struct{
    Span IRSpan
    SHA256 string
}
type typedIRCheckedConstantEarlyReturnIRReceipt struct{
    Status string
    Instance IRInstanceID
    Declaration string
    GoFile string
    GoSHA256 string
    Guard typedIRCheckedConstantEarlyReturnSourceSpan
    Return typedIRCheckedConstantEarlyReturnSourceSpan
    UnreachableTail []typedIRCheckedConstantEarlyReturnSourceSpan
    TailNodes int
    ConstantUses int
    TailUnreachable bool
    TailOperationsEmitted bool
}

// Rejoin the same actual source proof to this exact complete ordinary
// q/p/frame before permitting the common lowerer to produce only the
// checked original return. This helper also derives the physical source
// interval receipt for the actual test and later independent consumers.
func typedIRCheckedConstantEarlyReturnForLowering(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction)(*typedIRCheckedConstantEarlyReturnSource,*typedIRCheckedConstantEarlyReturnIRReceipt,error){
    fail:=func(detail string)(*typedIRCheckedConstantEarlyReturnSource,*typedIRCheckedConstantEarlyReturnIRReceipt,error){
        return nil,nil,fmt.Errorf("unproved actual checked constant early-return lowering: %s",detail)
    }
    if b==nil{return nil,nil,nil}
    if b.Graph==nil||f==nil{return fail("actual concrete frame and graph")}
    q:=b.Graph
    x:=q.Instance(f.Instance)
    if x==nil||x.constantEarlyReturn==nil{return nil,nil,nil}
    proof:=x.constantEarlyReturn
    if p==nil||b.Program!=p||q.constantEarlyReturnProgram!=p||!q.constantEarlyReturnOrdinaryGraph()||q.expanded!=len(q.instances)||
        p.manualPlan!=nil||p.archiveSource!=nil||p.ownedV7!=nil||p.selectedSourceDispositions!=nil||
        p.manualOrdinaryResources!=nil||p.manualLocalResourcePlan!=nil||p.manualLocalResourceSource!=nil||
        p.localSourceDisposition!=nil||p.privateInitializerPartition!=nil||p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||
        x.InitOwner||x.External||x.Manual!=nil||x.LocalResource!=nil||len(x.Args)!=0||x.Origin==nil||x.Decl==nil||
        x.Package==nil||x.Package.Info==nil||x.Signature==nil||(x.Origin.Name()=="init"&&x.Signature.Recv()==nil)||!types.Identical(x.Signature,x.Origin.Type())||
        !proof.matchesCheckedSource(x.Package.Info,x.Decl,x.Origin)||!q.constantEarlyReturnStartupSafe(proof){
        return fail("same complete ordinary generated source instance")
    }
    actual,ok:=q.decls[x.Origin]
    ids:=q.byOrigin[x.Origin]
    if !ok||actual.decl!=x.Decl||actual.p!=x.Package||len(ids)!=1||ids[0]!=x.ID||
        len(q.refs[x.ID])!=0||len(q.closureIDs[x.ID])!=0||len(q.rangeIDs[x.ID])!=0||len(q.captured[x.ID])!=0||
        f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||f.localResource!=nil||f.Decl!=x.Decl||f.Body!=x.Decl.Body||
        p.SourcePackage(f.Package)!=x.Package||f.Symbol==0||b.functions[x.ID]!=f.Symbol||p.Function(f.Symbol)!=f||
        len(f.Results)!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0||f.RangeDeferOwner!=0||
        b.rangeReturnOwners[f]!=nil||b.rangeBranchOwners[f]!=nil||b.rangeDeferOwners[f]!=nil||
        f.Signature==0||int(f.Signature)>=len(p.Types)||!types.Identical(p.Types[f.Signature].Go,x.Signature){
        return fail("same actual complete ordinary lowered function frame without source effects")
    }
    if f.File==0||int(f.File)>=len(p.Files)||p.Files[f.File].AST==nil{return fail("actual physical original source file")}
    file:=p.Files[f.File]
    owned:=false
    for _,decl:=range file.AST.Decls{if decl==x.Decl{if owned{return fail("duplicate actual source declaration")};owned=true}}
    if !owned{return fail("actual original declaration physical file custody")}
    row,e:=typedIRDiagnosticDeclarationFor(p,f.File,x.Decl)
    if e!=nil{return nil,nil,e}
    if row.origin!=x.Origin||row.GoSHA256!=typedIRManualDigest(file.Source){return fail("actual original source identity")}
    region:=func(n ast.Node)(typedIRCheckedConstantEarlyReturnSourceSpan,bool){
        var r typedIRCheckedConstantEarlyReturnSourceSpan
        if n==nil{return r,false}
        s:=p.Span(f.File,n)
        if s.File!=f.File||s.Start<0||s.End<=s.Start||s.End>len(file.Source){return r,false}
        return typedIRCheckedConstantEarlyReturnSourceSpan{s,typedIRManualDigest(file.Source[s.Start:s.End])},true
    }
    guard,gok:=region(proof.guard);returned,rok:=region(proof.returned)
    if !gok||!rok||returned.Span.Start<guard.Span.Start||returned.Span.End>guard.Span.End{
        return fail("actual checked guard and original return physical intervals")
    }
    tail:=make([]typedIRCheckedConstantEarlyReturnSourceSpan,0,len(proof.tail))
    last:=guard.Span.End
    for _,stmt:=range proof.tail{
        r,ok:=region(stmt);if !ok||r.Span.Start<last{return fail("actual ordered unreachable tail physical source intervals")}
        tail=append(tail,r);last=r.Span.End
    }
    receipt:=&typedIRCheckedConstantEarlyReturnIRReceipt{
        Status:"checked_actual_ordinary_constant_return_source_graph_no_ir_execution_claim",
        Instance:x.ID,Declaration:row.ID,GoFile:row.GoFile,GoSHA256:row.GoSHA256,
        Guard:guard,Return:returned,UnreachableTail:tail,TailNodes:proof.TailNodes,ConstantUses:proof.ConstantUses,TailUnreachable:true,
    }
    return proof,receipt,nil
}

func typedIRCheckedConstantEarlyReturnIRFor(p *IRProgram,b *typedIRInstanceBindings,f *IRFunction)(*typedIRCheckedConstantEarlyReturnIRReceipt,error){
    proof,receipt,e:=typedIRCheckedConstantEarlyReturnForLowering(p,b,f)
    if e!=nil||proof==nil{return receipt,e}
    if f.Entry!=1||len(f.Blocks)!=2||len(f.Values)!=1||len(f.Places)!=1||len(f.Locals)!=0||
        f.Blocks[1].ID!=f.Entry||len(f.Blocks[1].Instrs)!=0||
        f.Blocks[1].Term.Kind!=IRReturn||f.Blocks[1].Term.Span!=receipt.Return.Span||
        f.Blocks[1].Term.UseResultSlots||len(f.Blocks[1].Term.Inputs)!=0||len(f.Blocks[1].Term.Targets)!=0{
        return nil,fmt.Errorf("actual constant-return CFG differs from exact original no-result return")
    }
    receipt.Status="checked_actual_ordinary_constant_return_source_graph_ir_unreachable_tail"
    return receipt,nil
}
