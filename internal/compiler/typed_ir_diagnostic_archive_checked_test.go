package compiler

import (
    "bytes"
    "encoding/json"
    "go/types"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

func TestTypedIRArchiveDiagnosticCheckedSource(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
    // Actual ordinary original sidecar fixture, with a real Go
    // bodyless declaration implemented by selected assembly. The
    // diagnostic checker must not claim to check its implementation.
    assembly:=archiveTestSidecarCases()[2].variation
    const selected="//go:build linux && amd64\n\npackage base\nimport \"unsafe\"\n//go:noinline\nfunc selectedDecorated(p *byte) unsafe.Pointer { return unsafe.Pointer(p) }\n"
    const inactive="//go:build windows\n\npackage base\nfunc inactiveDecorated() int { return 9 }\n"
    tagged:=archiveTestVariation{base:archiveTestBase,main:archiveTestMain,baseMembers:[]archiveTestMember{
        {"diagnostic_linux_amd64.go",selected},{"diagnostic_windows.go",inactive},
    }}
    // Keep the independent zeta witness even when inert donor
    // replace/exclude metadata becomes supported. Choose the actual
    // named fixture and substitute one still-refused donor directive.
    var partial archiveTestVariation
    foundPartial:=false
    for _,candidate:=range archiveTestAdmissionCases(t){
        if candidate.name=="archive-admission-batch"{partial=candidate.variation;foundPartial=true;break}
    }
    if !foundPartial{t.Fatal("missing actual independent donor admission fixture")}
    partial.baseManifestExtra="\nignore ./not-selected\n"
    partial.middleManifestExtra=""
    for _,tc:=range []struct{name string;v archiveTestVariation;watchedID,watchedStatus,expectedFile string;wantPackages int;blocked bool}{
        {"foreign-bodyless",assembly,"go.func/v1:example.test/base#archiveProbe","bodyless_source_checked_unprobed","same.go",3,false},
        {"selected-tag-unsafe-directive",tagged,"go.func/v1:example.test/base#selectedDecorated","source_checked_unprobed","diagnostic_linux_amd64.go",3,false},
        {"independent-source-after-module-refusal",partial,"go.func/v1:example.test/zeta#probe","bodyless_source_checked_unprobed","zeta.go",4,true},
    }{
        t.Run(tc.name,func(t *testing.T){
            archiveTestProfile(t)
            app:=archiveTestMakeFixture(t,tc.v);work,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
            oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
            run:=func(name,report string)(Reject,[]byte){
                t.Helper();out:=filepath.Join(work,name)
                args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out}
                if report!=""{args=append(args,"--diagnostics",report,"--diagnostic-scope","selected")}
                os.Args=args
                log,e:=os.Create(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
                oldStderr:=os.Stderr
                got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}()
                if e=log.Close();e!=nil{t.Fatal(e)}
                raw,e:=os.ReadFile(filepath.Join(work,name+".stderr"));if e!=nil{t.Fatal(e)}
                var reject Reject
                if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"{t.Fatalf("different actual original source refusal %d: %s",got,raw)}
                if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("diagnostic source-only selection emitted a partial crate")}
                return reject,raw
            }
            normal,normalRaw:=run("ordinary","")
            reportPath:=filepath.Join(work,"diagnostics.json")
            reject,raw:=run("diagnostic",reportPath)
            if reject!=normal||!bytes.Equal(raw,normalRaw){t.Fatal("independent source checker changed normal source refusal")}
            data,e:=os.ReadFile(reportPath);if e!=nil{t.Fatal(e)}
            var report typedIRDiagnosticReport
            if e=json.Unmarshal(data,&report);e!=nil{t.Fatal(e)}
            a:=report.ArchiveAdmission
            if report.NormalFailure!=normal||report.GlobalFailure==nil||*report.GlobalFailure!=normal||report.Stage!="source"||
                report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0||
                a==nil||!a.Complete||a.TypecheckStarted||a.DiagnosticCheckedSource==nil{
                t.Fatalf("diagnostic source-only path changed ordinary graph/override authority: %+v",report)
            }
            checked:=a.DiagnosticCheckedSource
            if checked.Schema!="go2rust-archive-diagnostic-checked-source/v1"||!checked.Complete||checked.Failure!=""||
                len(checked.Packages)!=tc.wantPackages||checked.CheckedDeclarations==0{t.Fatalf("different actual diagnostic source-only census: %+v",checked)}
            statuses:=map[string]string{};found:=false
            count,bodies:=0,0
            for _,owner:=range checked.Packages{
                statuses[owner.Package]=owner.Status
                for _,d:=range owner.Declarations{
                    if owner.Status!="source_typechecked"||d.Status!="source_checked_unprobed"&&d.Status!="bodyless_source_checked_unprobed"{
                        t.Fatal("diagnostic declaration acquired unsupported graph or IR status")
                    }
                    count++
                    if d.Status=="bodyless_source_checked_unprobed"{bodies++;if d.BodySHA256!=""||d.Role!="bodyless"{t.Fatal("invented bodyless implementation")}}
                    if strings.Contains(d.GoFile,"diagnostic_windows.go")||d.Function=="inactiveDecorated"{t.Fatal("unselected compiled source appeared in diagnostic census")}
                    if d.ID!=tc.watchedID{continue}
                    if found||d.Status!=tc.watchedStatus||!strings.HasSuffix(d.GoFile,"/"+tc.expectedFile)||d.Signature==""{t.Fatalf("different checked original watched declaration: %+v",d)}
                    found=true
                    cachePath:=filepath.Join(os.Getenv("GOMODCACHE"),filepath.FromSlash(strings.TrimPrefix(d.GoFile,"@modules/")))
                    actual,e:=os.ReadFile(cachePath);if e!=nil{t.Fatal(e)}
                    if d.GoSHA256!=externalSHA(actual)||d.Start<0||d.End<=d.Start||d.End>len(actual)||
                        d.DeclarationSHA256!=externalSHA(actual[d.Start:d.End]){t.Fatal("different exact original source/declaration bytes")}
                }
            }
            if !found||count!=checked.CheckedDeclarations||bodies!=checked.BodylessDeclarations{t.Fatal("different actual source-checked declaration totals")}
            if tc.watchedStatus=="bodyless_source_checked_unprobed"{
                metadata:=false
                for _,owner:=range a.Packages{if strings.Contains(tc.watchedID,owner.Package+"#")&&len(owner.Foreign["SFiles"])!=0{metadata=true}}
                if !metadata{t.Fatal("bodyless source declaration lacks its actual selected foreign metadata owner")}
            }
            if tc.blocked{
                if checked.TypecheckedPackages!=1||statuses["example.test/base"]!="blocked_by_module"||
                    (statuses["example.test/middle"]!="blocked_by_module"&&statuses["example.test/middle"]!="blocked_by_dependency")||
                    statuses["example.test/command"]!="blocked_by_dependency"||statuses["example.test/zeta"]!="source_typechecked"{
                    t.Fatalf("failed selected source owner fabricated a dependency check: %+v",statuses)
                }
            }else if checked.TypecheckedPackages!=tc.wantPackages{t.Fatalf("actual complete source-only checker did not check all selected owners: %+v",statuses)}
        })
    }
}

// The defensive source/opaque closure check uses the actual selected
// import graph, not an implicit runtime edge or path-only identity.
func TestTypedIRArchiveDiagnosticOpaqueSelectedFence(t *testing.T){
    standard:=func(name string)typedIRSelectedListPackage{return typedIRSelectedListPackage{GoPackage:GoPackage{ImportPath:name,Standard:true,Goroot:true}}}
    q:=&typedIRArchiveDiagnosticOpaqueProof{rows:map[string]typedIRSelectedListPackage{
        "fmt":standard("fmt"),"io":standard("io"),"unsafe":standard("unsafe"),
        "example.test/source":{GoPackage:GoPackage{ImportPath:"example.test/source"}},
    },source:map[string]bool{"example.test/source":true},direct:map[string][]string{"fmt":{"io"},"io":{"example.test/source"}}}
    if _,err:=q.closure("fmt");err==nil{t.Fatal("opaque transitive closure admitted a selected source owner")}
    delete(q.direct,"io")
    seen,err:=q.closure("fmt")
    if err!=nil||len(seen)!=1||!seen["io"]||seen["runtime"]{t.Fatalf("different actual opaque-only source dependency closure %v: %v",seen,err)}
    if err=q.verify(types.NewPackage("unsafe","unsafe"));err==nil{t.Fatal("alternate unsafe object acquired checked identity")}
}
