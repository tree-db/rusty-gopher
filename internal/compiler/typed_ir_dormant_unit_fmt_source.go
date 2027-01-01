package compiler

// Checked ordinary unit lexical/demand graph evidence only. The caller
// must separately rejoin the actual testing startup baseline.
import (
    "bytes"
    "fmt"
    "go/ast"
    "go/doc"
    "go/types"
    "os"
    "reflect"
    "sort"
    "strings"
)

type rgUnitDormantFmtSite struct {
    File, Declaration, Operation string
    Span IRSpan
}
type rgUnitDormantFmtProof struct {
    p *IRProgram
    b *typedIRInstanceBindings
    owner *Package
    imported *types.Package
    sites []rgUnitDormantFmtSite
}

// One actual original unit graph, one direct fmt importer already directly
// importing canonical testing. Here "dormant" describes ONLY local lexical
// references, never fmt's actual initializer or transitive startup.
func rgUnitDormantFmtSource(p *IRProgram,b *typedIRInstanceBindings)(*rgUnitDormantFmtProof,error){
    bad:=func(s string)(*rgUnitDormantFmtProof,error){return nil,fmt.Errorf("dormant unit fmt source: %s",s)}
    if p==nil||b==nil||b.Program!=p||b.Graph==nil||
        !typedIRMathPureOrdinaryUnit(p,p.StockProfile)||p.exampleSourceProofMode||p.exampleSourceRoot!=nil||p.exampleCapture!=nil||
        p.archiveDisposableTerminal!=nil||
        p.archiveStartupPreview!=nil||p.pureSDKDiagnostic!=nil||b.Graph.archiveCutObservation!=nil||
        p.privateBoundedValueAppend!=nil||p.privateBoundedValueAppendPhases!=nil||
        p.externalValueStartup!=nil||p.externalValueEmission!=nil||p.externalManualProvider!=nil||
        len(p.externalManualEmissions)!=0||p.dependencyCapsuleProgram!=nil||
        p.readableModulePlan!=nil||p.selectedSubsetUse!=nil||p.privateInitializerPartition!=nil||
        p.manualLocalResourceSource!=nil||p.manualResourcePlan!=nil||
        len(p.manualBodies)!=0||len(p.manualInitializers)!=0{
        return bad("not ordinary original typed unit")
    }
    g:=b.Graph
    if g.expanded!=len(g.instances)||len(g.order)!=len(p.Packages)-1||len(g.packages)!=len(g.order){
        return bad("unsaturated checked source graph")
    }
    testingReceipt,e:=typedIRTestingProfile(p.TestingGoVersion,p.TestingGoRoot)
    if e!=nil||!bytes.Equal(testingReceipt,p.TestingProfile){return bad("different testing source receipt")}
    r:=&rgUnitDormantFmtProof{p:p,b:b}
    for _,row:=range p.Packages[1:]{
        src:=row.Source
        if src==nil||src.Info==nil||src.Type==nil||g.packages[src.Type]!=src||p.packageIDs[src.Type]!=row.ID{
            return bad("different local source owner")
        }
        for _,dep:=range src.Type.Imports(){
            if dep==nil||dep.Path()!="fmt"{continue}
            if r.owner!=nil||!dep.Complete()||!p.StockPaths["fmt"]||p.packageIDs[dep]!=0{
                return bad("different direct fmt importer")
            }
            r.owner,r.imported=src,dep
        }
    }
    if r.owner==nil||!p.testingOwnsStandardImport(r.owner.Type,p.TestingPackage){
        return bad("missing canonical direct testing and fmt imports")
    }
    rootFiles:=map[IRFileID]bool{}
    roots:=map[*types.Func]bool{}
    for _,root:=range p.TestRoots{
        if root.Object==nil||root.Object.Pkg()==nil||root.Object.Origin()!=root.Object||
            root.Object.Name()!=root.Name||root.Object.Pkg().Scope().Lookup(root.Name)!=root.Object||
            !typedIRTestName(root.Name)||roots[root.Object]||root.File==0||int(root.File)>=len(p.Files)||
            p.Files[root.File].Package!=root.Package||g.packages[root.Object.Pkg()]!=p.SourcePackage(root.Package)||
            len(g.byOrigin[root.Object])!=1{
            return bad("different selected Test declaration")
        }
        roots[root.Object]=true
        if root.Object.Pkg()==r.owner.Type{rootFiles[root.File]=true}
    }
    aliasCount:=0
    for _,row:=range p.Packages[1:]{
        src:=row.Source
        if len(src.Files)!=len(row.Files){return bad("different selected file inventory")}
        for _,fid:=range row.Files{
            if fid==0||int(fid)>=len(p.Files){return bad("missing selected physical file")}
            file:=p.Files[fid]
            if file.ID!=fid||file.Package!=row.ID||file.AST==nil||p.fileIDs[file.AST]!=fid{
                return bad("different actual selected file")
            }
            raw,err:=os.ReadFile(file.Physical)
            if err!=nil||!bytes.Equal(raw,file.Source){return bad("changed physical selected file")}
            examples:=map[*ast.BlockStmt]bool{}
            if src==r.owner&&rootFiles[fid]&&strings.HasSuffix(file.Path,"_test.go"){
                for _,example:=range doc.Examples(file.AST){
                    body,ok:=example.Code.(*ast.BlockStmt)
                    if !ok||body==nil{continue}
                    // Only runnable genuine documented Example declarations
                    // with explicit output, not arbitrary unentered helpers.
                    if example.Output!=""||example.EmptyOutput{examples[body]=true}
                }
            }
            for _,spec:=range file.AST.Imports{
                var obj types.Object
                if spec.Name!=nil{obj=src.Info.Defs[spec.Name]}else{obj=src.Info.Implicits[spec]}
                pn,ok:=obj.(*types.PkgName)
                if !ok||pn.Imported()!=r.imported{continue}
                if src!=r.owner||!rootFiles[fid]||spec.Name!=nil&&(spec.Name.Name=="."||spec.Name.Name=="_"){
                    return bad("different physical direct fmt import")
                }
                aliasCount++
            }
            parents:=parentNodes(file.AST)
            var failed string
            ast.Inspect(file.AST,func(n ast.Node)bool{
                if failed!=""||n==nil{return false}
                id,ok:=n.(*ast.Ident);if !ok{return true}
                obj:=src.Info.Uses[id]
                if obj==nil{return true}
                alias,aliasUse:=obj.(*types.PkgName)
                isAlias:=aliasUse&&alias.Imported()==r.imported
                member:=obj.Pkg()==r.imported
                if !isAlias&&!member{return true}
                // All uses must pair the actual imported name with its
                // exact canonical direct qualifier and call.
                sel,ok:=parents[id].(*ast.SelectorExpr)
                if !ok||src!=r.owner{failed="fmt use outside direct qualifier";return false}
                base,ok:=sel.X.(*ast.Ident)
                if !ok{failed="fmt selector lacks actual imported name";return false}
                pn,ok:=src.Info.Uses[base].(*types.PkgName)
                if !ok||pn.Imported()!=r.imported||isAlias&&base!=id||member&&sel.Sel!=id{
                    failed="different canonical fmt qualifier";return false
                }
                fn,ok:=src.Info.Uses[sel.Sel].(*types.Func)
                call,called:=parents[sel].(*ast.CallExpr)
                if !ok||fn.Pkg()!=r.imported||r.imported.Scope().Lookup(fn.Name())!=fn||
                    !called||call.Fun!=sel{
                    failed="fmt use outside direct canonical call";return false
                }
                var decl *ast.FuncDecl
                var literals []*ast.FuncLit
                for node:=ast.Node(sel);node!=nil;node=parents[node]{
                    if literal,ok:=node.(*ast.FuncLit);ok{literals=append(literals,literal)}
                    if f,ok:=node.(*ast.FuncDecl);ok{decl=f;break}
                }
                if decl==nil||decl.Recv!=nil||decl.Body==nil||!examples[decl.Body]{
                    failed="fmt use outside documented unselected Example";return false
                }
                origin,ok:=src.Info.Defs[decl.Name].(*types.Func)
                if !ok||origin.Pkg()!=r.owner.Type||origin.Origin()!=origin||
                    r.owner.Type.Scope().Lookup(origin.Name())!=origin||roots[origin]{
                    failed="different original Example declaration";return false
                }
                if len(g.byOrigin[origin])!=0{
                    failed="fmt Example is selected by actual demand graph";return false
                }
                // A selected closure must never be hidden by an unselected
                // lexical parent. The actual upstream Example uses Each's
                // nested literal; retain its exact identity in the census.
                for _,literal:=range literals{for _,closure:=range g.Closures(){
                    if closure==nil||closure.Literal==literal{
                        failed="fmt Example nested literal is selected by actual demand graph";return false
                    }
                }}
                if member{
                    span:=p.SpanNode(sel)
                    if span.File!=fid||span.Start<0||span.End<=span.Start||span.End>len(file.Source){
                        failed="different physical fmt source span";return false
                    }
                    r.sites=append(r.sites,rgUnitDormantFmtSite{file.Path,origin.Name(),fn.Name(),span})
                }
                return true
            })
            if failed!=""{return bad(failed)}
        }
    }
    if aliasCount!=1||len(r.sites)==0{return bad("missing complete dormant direct import and uses")}
    for _,x:=range g.Instances(){
        if x==nil{return bad("invalid actual selected instance")}
        if x.Origin!=nil&&x.Origin.Pkg()==r.imported{return bad("fmt member is selected by actual demand graph")}
    }
    for _,refs:=range g.refs{for _,ref:=range refs{
        if ref.Origin!=nil&&ref.Origin.Pkg()==r.imported{return bad("actual selected fmt callable edge")}
    }}
    sort.Slice(r.sites,func(i,j int)bool{
        if r.sites[i].File!=r.sites[j].File{return r.sites[i].File<r.sites[j].File}
        return r.sites[i].Span.Start<r.sites[j].Span.Start
    })
    return r,nil
}

// Re-prove the lexical and graph facts after actual standard-use and dynamic
// binding finishes. Existing startup refusal remains unchanged. A future
// independently authorized scheduler receipt may consume this fact; this
// function does not own any actual imported package initialization.
func(r *rgUnitDormantFmtProof) final(q *typedIRInterfacePlanner)error{
    bad:=func()error{return fmt.Errorf("different finalized dormant unit fmt source transaction")}
    if r==nil||q==nil||q.program!=r.p||q.familyBindings!=r.b||q.stock==nil||
        !q.stock.matches(r.p,q)||q.stock.bindings!=r.b||q.standardUses[r.owner.Type][r.imported]||
        q.ownsStandardImport(r.owner.Type,r.imported){return bad()}
    again,e:=rgUnitDormantFmtSource(r.p,r.b)
    if e!=nil||again.owner!=r.owner||again.imported!=r.imported||!reflect.DeepEqual(again.sites,r.sites){return bad()}
    for _,f:=range r.p.Functions{
        if f==nil||r.p.Function(f.Symbol)!=f{return bad()}
        for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{
            if op.Symbol==0{continue}
            if int(op.Symbol)>=len(r.p.Symbols){return bad()}
            obj:=r.p.Symbols[op.Symbol].Object
            if obj!=nil&&obj.Pkg()==r.imported{return bad()}
        }}
    }
    return nil
}

