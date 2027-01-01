package compiler

// Ordinary Core-discovered report-only test. It does not install a provider, modify
// standardUses, change source selection, or waive imported package startup.

import (
    "bytes"
    "fmt"
    "go/ast"
    "go/doc"
    "go/types"
    "os"
    "path/filepath"
    "reflect"
    "runtime"
    "sort"
    "strings"
    "testing"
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

func rgUnitDormantFmtPrepare(p *IRProgram)(*rgUnitDormantFmtProof,*typedIRInterfacePlanner,error){
    roots:=[]typedIRRoot{}
    for _,root:=range p.TestRoots{roots=append(roots,typedIRRoot{Func:root.Object})}
    b,e:=prepareTypedIRReachableFunctions(p,roots...)
    if e!=nil{return nil,nil,e}
    for {
        if e=lowerTypedIRInstances(p,b);e!=nil{return nil,nil,e}
        inv,e:=collectTypedIRInterfaceInventory(p,b);if e!=nil{return nil,nil,e}
        local,e:=inv.localRoots();if e!=nil{return nil,nil,e}
        ni,nc:=len(b.Graph.instances),len(b.Graph.closures)
        if b.Graph.expanded!=ni{return nil,nil,fmt.Errorf("incomplete local graph")}
        if e=b.Graph.AddRoots(local);e!=nil{return nil,nil,e}
        if len(b.Graph.instances)!=ni||len(b.Graph.closures)!=nc{
            if e=b.AddConcreteBodies();e!=nil{return nil,nil,e};continue
        }
        r,e:=rgUnitDormantFmtSource(p,b);if e!=nil{return nil,nil,e}
        q,e:=inv.finish();if e!=nil{return nil,nil,e}
        if e=bindTypedIRTestRoots(p,b);e!=nil{return nil,nil,e}
        if _,e=prepareTypedIRStockWithStringIndexDiscovery(q,b,true);e!=nil{return nil,nil,e}
        for _,fn:=range p.Functions{for _,block:=range fn.Blocks[1:]{for _,op:=range block.Instrs{
            if _,e=testingNativeFormatPlan(q,fn,op);e!=nil{return nil,nil,e}
        }}}
        more,e:=q.dynamicMethodRoots();if e!=nil{return nil,nil,e}
        ni,nc=len(b.Graph.instances),len(b.Graph.closures)
        if e=b.Graph.AddRoots(more);e!=nil{return nil,nil,e}
        if e=b.AddConcreteBodies();e!=nil{return nil,nil,e}
        if len(b.Graph.instances)!=ni||len(b.Graph.closures)!=nc{continue}
        if e=q.bindDynamicMethods(b);e!=nil{return nil,nil,e}
        if e=bindTypedIRTestRoots(p,b);e!=nil{return nil,nil,e}
        if e=prepareTypedIRTestingShort(q,b,typedIRTestingDefaultFlags);e!=nil{return nil,nil,e}
        if e=verifyTypedIR(p);e!=nil{return nil,nil,e}
        if e=r.final(q);e!=nil{return nil,nil,e}
        return r,q,nil
    }
}

func TestTypedIROriginalQueueDormantFmtSourceBaseline(t *testing.T){
    if os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1"&&
        (runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"){
        t.Fatal("mandatory hosted original Queue source proof requires exact Go1.26.3 linux/amd64")
    }
    typedIRExampleProofProfile(t)
    donor,original:=typedIRExampleCoreOriginal(t)
    work,e:=filepath.EvalSymlinks(t.TempDir())
    if e!=nil||!filepath.IsAbs(work){t.Fatal("different actual private original Queue work root",e)}
    root:=filepath.Join(work,"source")
    if e=os.Mkdir(root,0700);e!=nil{t.Fatal(e)}
    typedIRNeutralFragmentWrite(t,root,original)
    typedIRExampleCoreRequireTree(t,root,original)
    p,e:=loadTypedIR(root,"./queue","unit");if e!=nil{t.Fatal(e)}
    r,q,e:=rgUnitDormantFmtPrepare(p)
    if e!=nil||r==nil||q==nil{t.Fatal("actual closed original unit graph",e)}
    want:=[]int{6355,6457,6586,6685,6798}
    if len(r.sites)!=len(want)||len(p.TestRoots)!=10{t.Fatal("different exact original unit source role",r.sites)}
    for i,site:=range r.sites{
        if site.Span.Start!=want[i]||site.Span.End!=want[i]+11||site.Operation!="Println"||
            !strings.HasSuffix(site.File,"queue_test.go"){t.Fatal("different selected dormant original selector",site)}
    }
    t.Logf("actual dormant local fmt source selectors=%v; startup authority=false",r.sites)
    baseline,e:=prepareTypedIRTestingFmtBaseline(q.stock,r.owner)
    if e!=nil||baseline==nil||baseline.fmtPkg!=r.imported||baseline.stock.bindings!=r.b||
        baseline.revalidate(q.stock,r.owner)!=nil||q.ownsStandardImport(r.owner.Type,r.imported){
        t.Fatal("missing independent redundant testing startup baseline",e)
    }
    if len(baseline.order)!=2||len(baseline.due)!=1||len(baseline.diagnostics)==0{
        t.Fatal("different original local order or existing formatter/startup obligations")
    }
    t.Logf("actual redundant testing startup source order=%v due=%v diagnostics=%d; authority=false",
        baseline.order,baseline.due,len(baseline.diagnostics))
    t.Run("copied-local-startup-order",func(t *testing.T){
        old:=p.InitPackages
        p.InitPackages=append([]IRPackageID(nil),old...)
        p.InitPackages[0],p.InitPackages[1]=p.InitPackages[1],p.InitPackages[0]
        _,e:=prepareTypedIRTestingFmtBaseline(q.stock,r.owner)
        stale:=baseline.revalidate(q.stock,r.owner)
        p.InitPackages=old
        if e==nil||!strings.Contains(e.Error(),"local dependency order")||stale==nil||
            baseline.revalidate(q.stock,r.owner)!=nil{t.Fatal("different local dependency ordering refusal",e,stale)}
    })
    t.Run("copied-testing-metadata-no-fmt-edge",func(t *testing.T){
        old:=q.stock.profile.packages["testing"]
        altered:=old
        altered.Imports=nil
        for _,dep:=range old.Imports{if dep!="fmt"{altered.Imports=append(altered.Imports,dep)}}
        if len(altered.Imports)!=len(old.Imports)-1{t.Fatal("missing actual testing fmt direct edge")}
        q.stock.profile.packages["testing"]=altered
        _,e:=prepareTypedIRTestingFmtBaseline(q.stock,r.owner)
        stale:=baseline.revalidate(q.stock,r.owner)
        q.stock.profile.packages["testing"]=old
        if e==nil||!strings.Contains(e.Error(),"source/import metadata differs")||stale==nil||
            baseline.revalidate(q.stock,r.owner)!=nil{t.Fatal("different actual testing source edge refusal",e,stale)}
    })
    // Distinct checked copies of the entire source. No target execution.
    for _,c:=range []struct{name,code,reason string}{
        {"reachable-example",strings.Replace(string(original["queue/queue_test.go"]),
            "func TestQueueEmpty(t *testing.T) {","func TestQueueEmpty(t *testing.T) { ExampleQueue_Peek();",1),
            "fmt Example is selected by actual demand graph"},
        {"reachable-nested-example",strings.Replace(string(original["queue/queue_test.go"]),
            "func TestQueueEmpty(t *testing.T) {","func TestQueueEmpty(t *testing.T) { Example();",1),
            "fmt Example is selected by actual demand graph"},
        {"live-package-initializer",string(original["queue/queue_test.go"])+
            "\nvar _ = func() bool { fmt.Println(0); return true }()\n",
            "fmt use outside documented unselected Example"},
    }{
        t.Run(c.name,func(t *testing.T){
            dir:=t.TempDir()
            for n,data:=range original{
                if n=="queue/queue_test.go"{data=[]byte(c.code)}
                dst:=filepath.Join(dir,n)
                if e:=os.MkdirAll(filepath.Dir(dst),0700);e!=nil{t.Fatal(e)}
                if e:=os.WriteFile(dst,data,0600);e!=nil{t.Fatal(e)}
            }
            cp,e:=loadTypedIR(dir,"./queue","unit");if e!=nil{t.Fatal(e)}
            roots:=[]typedIRRoot{}
            for _,r:=range cp.TestRoots{roots=append(roots,typedIRRoot{Func:r.Object})}
            b,e:=prepareTypedIRReachableFunctions(cp,roots...);if e!=nil{t.Fatal(e)}
            if _,e=rgUnitDormantFmtSource(cp,b);e==nil||!strings.Contains(e.Error(),c.reason){
                t.Fatal("different actual source/graph refusal",e)
            }
        })
    }
    t.Run("copied-additional-blank-fmt-import",func(t *testing.T){
        dir:=t.TempDir()
        for n,data:=range original{
            dst:=filepath.Join(dir,n)
            if e:=os.MkdirAll(filepath.Dir(dst),0700);e!=nil{t.Fatal(e)}
            if e:=os.WriteFile(dst,data,0600);e!=nil{t.Fatal(e)}
        }
        path:=filepath.Join(dir,"queue","zz_rg_private_blank_fmt_test.go")
        if _,e:=os.Lstat(path);!os.IsNotExist(e){t.Fatal("copied blank-import control path occupied",e)}
        if e:=os.WriteFile(path,[]byte("package queue\nimport _ \"fmt\"\n"),0600);e!=nil{t.Fatal(e)}
        cp,e:=loadTypedIR(dir,"./queue","unit");if e!=nil{t.Fatal(e)}
        roots:=[]typedIRRoot{}
        for _,r:=range cp.TestRoots{roots=append(roots,typedIRRoot{Func:r.Object})}
        b,e:=prepareTypedIRReachableFunctions(cp,roots...);if e!=nil{t.Fatal(e)}
        if _,e=rgUnitDormantFmtSource(cp,b);e==nil||!strings.Contains(e.Error(),"different physical direct fmt import"){
            t.Fatal("different genuine extra blank import source refusal",e)
        }
    })
    // Source-eligible dormant fmt roles alone never imply the independent
    // test baseline. These copied cases retain the genuine lexical source
    // facts but create separately disallowed observer/startup obligations.
    for _,c:=range []struct{name,code,reason string}{
        {"dormant-allocation-observer",strings.Replace(string(original["queue/queue_test.go"]),
            "func ExampleQueue_Peek() {","func ExampleQueue_Peek() { _ = testing.AllocsPerRun(1,func(){});",1),
            "unowned local testing observer"},
        {"independent-local-initializer",string(original["queue/queue_test.go"])+
            "\nvar rgDormantObserver = 1\n",
            "actual local global or initializer observer"},
    }{
        t.Run(c.name,func(t *testing.T){
            dir:=t.TempDir()
            if c.code==string(original["queue/queue_test.go"]){t.Fatal("missing actual copied source control")}
            for n,data:=range original{
                if n=="queue/queue_test.go"{data=[]byte(c.code)}
                dst:=filepath.Join(dir,n)
                if e:=os.MkdirAll(filepath.Dir(dst),0700);e!=nil{t.Fatal(e)}
                if e:=os.WriteFile(dst,data,0600);e!=nil{t.Fatal(e)}
            }
            cp,e:=loadTypedIR(dir,"./queue","unit");if e!=nil{t.Fatal(e)}
            source,planner,e:=rgUnitDormantFmtPrepare(cp)
            if e!=nil||source==nil||planner==nil||len(source.sites)!=5||source.final(planner)!=nil{
                t.Fatal("source-only graph predicate should still prove dormant fmt use",e)
            }
            if _,e=prepareTypedIRTestingFmtBaseline(planner.stock,source.owner);e==nil||!strings.Contains(e.Error(),c.reason){
                t.Fatal("different independent baseline-only refusal",e)
            }
        })
    }
    typedIRExampleCoreRequireTree(t,root,original)
    typedIRExampleCoreRequireTree(t,donor,original)
    if r.final(q)!=nil||baseline.revalidate(q.stock,r.owner)!=nil||
        q.ownsStandardImport(r.owner.Type,r.imported){t.Fatal("original physical graph did not remain unchanged")}
}
