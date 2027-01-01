package compiler

// Ordinary Core-discovered report-only test. It does not install a provider, modify
// standardUses, change source selection, or waive imported package startup.

import (
    "fmt"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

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
