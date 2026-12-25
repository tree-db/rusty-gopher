//go:build rg_ordinary_archive_replay

package compiler

import (
    "bytes"
    "context"
    "debug/buildinfo"
    "encoding/json"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
    "time"
)

// Exact caller-pinned emitted map and actual staged Cargo diagnostic.
// The prior native/Rust maintenance parity workloads are not rebuilt or executed.
func TestTypedIRArchivedMaintenanceMapCargoReplay(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Fatal("requires pinned ordinary Linux compiler")
    }
    archiveTestProfile(t)
    cli,evidence:=os.Getenv("RG_ORDINARY_ARCHIVE_CLI"),os.Getenv("RG_ORDINARY_ARCHIVE_EVIDENCE")
    if !filepath.IsAbs(cli)||!filepath.IsAbs(evidence){t.Fatal("exact compiler and fresh evidence directory required")}
    canonical,err:=filepath.EvalSymlinks(cli);if err!=nil||canonical!=cli{t.Fatal("different exact compiler path")}
    info,err:=buildinfo.ReadFile(cli)
    if err!=nil||info.GoVersion!="go1.26.3"||info.Main.Path!="example.invalid/go2rust"{t.Fatalf("different actual compiler build: %v",err)}
    gitField:=func(ref string)string{t.Helper();raw,e:=exec.Command("git","--no-replace-objects","rev-parse",ref).Output();if e!=nil{t.Fatal(e)};return strings.TrimSpace(string(raw))}
    commit,tree:=gitField("HEAD"),gitField("HEAD^{tree}")
    claims:=map[string]string{}
    for _,row:=range info.Settings{claims[row.Key]=row.Value}
    if claims["vcs"]!="git"||claims["vcs.revision"]!=commit||claims["vcs.modified"]!="false"||
        claims["GOOS"]!="linux"||claims["GOARCH"]!="amd64"||claims["GOAMD64"]!="v1"||claims["CGO_ENABLED"]!="0"{
        t.Fatal("compiler is not from exact clean qualification checkout")
    }
    if err=os.Mkdir(evidence,0700);err!=nil{t.Fatal(err)}
    read:=func(path string)[]byte{t.Helper();raw,e:=os.ReadFile(path);if e!=nil{t.Fatal(e)};return raw}
    write:=func(name string,raw []byte){t.Helper();path:=filepath.Join(evidence,filepath.FromSlash(name));if e:=os.MkdirAll(filepath.Dir(path),0700);e!=nil{t.Fatal(e)};if e:=os.WriteFile(path,raw,0600);e!=nil{t.Fatal(e)}}
    write("identity.txt",[]byte(fmt.Sprintf("commit %s\ntree %s\ncompiler SHA256 %s\nnative_application_execution=false\nrust_application_execution=false\n",
        commit,tree,typedIRManualDigest(read(cli)))))
    v:=archiveTestMaintenanceVariation()
    app:=archiveTestMakeFixture(t,v)
    cache:=os.Getenv("GOMODCACHE")
    originalDonor:=filepath.Join(cache,"example.test/base@v1.0.0","same.go")
    sourceBytes:=read(originalDonor)
    sum:=read(filepath.Join(app,"go.sum"))
    if !bytes.Equal(sourceBytes,[]byte(v.base)){t.Fatal("different actual original archive source")}
    write("original-archive.go",sourceBytes)
    write("original-go.mod",read(filepath.Join(app,"go.mod")))
    write("original-go.sum",sum)
    work:=t.TempDir()
    env:=typedIRGoCommand(app,"version").Env
    run:=func(label string,want int,args ...string){
        t.Helper()
        ctx,cancel:=context.WithTimeout(context.Background(),120*time.Second);defer cancel()
        cmd:=exec.CommandContext(ctx,cli,args...);cmd.Dir=work;cmd.Env=env
        var stdout,stderr bytes.Buffer;cmd.Stdout=&stdout;cmd.Stderr=&stderr
        raw,e:=json.MarshalIndent(args,"","  ");if e!=nil{t.Fatal(e)}
        write(label+".args.json",append(raw,'\n'))
        err:=cmd.Run();status:=0
        if failed,ok:=err.(*exec.ExitError);ok{status=failed.ExitCode()}else if err!=nil{status=-1}
        write(label+".stdout",stdout.Bytes());write(label+".stderr",stderr.Bytes());write(label+".status",[]byte(fmt.Sprintf("%d\n",status)))
        if ctx.Err()!=nil||status!=want{t.Fatalf("%s exit %d expected %d: %v %s",label,status,want,err,stderr.Bytes())}
    }
    const identity="go.func/v1:example.test/base#Scale"
    diagnose:=func(p archiveMaintenanceMapPhase,want int){
        label,crate:=p.label,p.dir
        t.Helper()
        m,files,err:=typedIRReadRustSourceMap(crate)
        if err!=nil{t.Fatal(err)}
        if m.Schema!=typedIRRustSourceMapMaintenanceSchema||!typedIRRustCheckSame(files,p.files){t.Fatal("different actual archived mapped maintenance project")}
        mapRaw:=files[typedIRRustSourceMapPath]
        pin:=typedIRManualDigest(mapRaw)
        reportPath:=filepath.Join(evidence,label+"-rust-check.json")
        run(label+"-diagnose",want,"diagnose-rust","--generated",crate,"--report",reportPath,"--expected-source-map-sha256",pin)
        if !typedIRRustCheckSame(files,archiveTestMappedPhysicalFiles(t,crate)){t.Fatal("diagnose-rust changed original archived hand project")}
        var report typedIRRustCheckReport
        if err=json.Unmarshal(read(reportPath),&report);err!=nil||report.SourceMap==nil||report.MapScope!="emitted"||
            report.MapIntegrity!="caller_pinned_emitted"||report.SourceMapSHA256!=pin||report.ExpectedSourceMapSHA256!=pin||
            !report.SourceIntact||!report.CheckedSourceIntact||report.CheckedSnapshotSHA256!=report.ProjectSnapshotSHA256||report.Cargo==nil{
            t.Fatalf("different actual caller-pinned archive map diagnostic custody: %v",err)
        }
        expected,err:=typedIRRustSourceMapEncode(*report.SourceMap)
        if err!=nil||!bytes.Equal(expected,mapRaw){t.Fatalf("different actual emitted source map in report: %v",err)}
        cargo:=report.Cargo
        if !cargo.Process.Exited||cargo.BuildFinished==nil||len(cargo.MapIssues)!=0||len(cargo.StreamIssues)!=0{
            t.Fatal("different actual retained Cargo diagnostic protocol")
        }
        errors:=[]typedIRCargoDiagnostic{}
        for _,d:=range cargo.Diagnostics{if d.Level=="error"{errors=append(errors,d)}}
        if want==0{
            if report.Status!="checked"||report.Phase!="complete"||cargo.Process.Code!=0||!cargo.Succeeded||!*cargo.BuildFinished||len(errors)!=0{
                t.Fatal("actual archived hand Cargo check did not succeed")
            }
            return
        }
        if report.Status!="failed"||report.Phase!="cargo_check"||cargo.Process.Code!=101||cargo.Succeeded||*cargo.BuildFinished||len(errors)!=1{
            t.Fatalf("different actual archived hand error: %v",errors)
        }
        d:=errors[0]
        var event struct{Message struct{Code *struct{ Code string `json:"code"` } `json:"code"`} `json:"message"`}
        if err=json.Unmarshal(d.RawEvent,&event);err!=nil||event.Message.Code==nil||event.Message.Code.Code!="E0308"||
            d.PrimaryStatus!="mapped"||len(d.PrimaryOwners)!=1||
            d.PrimaryOwners[0]!=(typedIRCargoDiagnosticOwner{DeclarationID:identity,Ownership:typedIRRustDiagnosticHandwrittenAdapter}){
            t.Fatalf("actual Cargo mismatch not attributed to exact archived handwritten owner: %+v",d)
        }
        exact:=false
        for _,span:=range d.Spans{
            if span.Primary==nil||!*span.Primary||span.Range==nil||span.Status!="mapped"||span.Start==nil||span.End==nil{continue}
            row:=span.Range;body:=files[span.RustPath]
            if row.DeclarationID==identity&&row.Ownership==typedIRRustDiagnosticHandwrittenAdapter&&
                row.GoFile==archiveTestManualGoFile&&row.GoSHA256==typedIRManualDigest(sourceBytes)&&
                *span.Start>=0&&*span.End<=len(body)&&*span.End>*span.Start&&string(body[*span.Start:*span.End])=="\"not an integer\""{
                exact=true
            }
        }
        if !exact{t.Fatal("missing actual exact archived original and faulty handwritten primary span")}
    }
    invoke:=func(label string,args ...string){t.Helper();run(label+"-translate",0,args...)}
    observe:=func(p archiveMaintenanceMapPhase){
        t.Helper()
        for path,raw:=range p.files{write(p.label+"-generated/"+path,raw)}
        if p.label=="active"||p.label=="regenerated"{
            write(p.label+"-manual-input.json",read(filepath.Join(app,"owned","manual.json")))
            write(p.label+"-local-hand.rs",read(filepath.Join(app,"owned","bridge.rs")))
        }
        switch p.label{
        case "active":diagnose(p,0)
        case "regenerated":diagnose(p,2)
        case "candidate":diagnose(p,0)
        case "promoted": // Separate actual explicit promotion; no duplicate Cargo workload.
        default:t.Fatal("different mapped archived maintenance phase")
        }
    }
    archiveTestMaintenanceMappedLifecycle(t,app,work,v,invoke,observe,true)
    for _,label:=range []string{"retagged-map","stale-origin-map","wrong-package-map","duplicate-key-map"}{
        crate:=filepath.Join(work,label)
        files:=archiveTestMappedPhysicalFiles(t,crate)
        for path,raw:=range files{write(label+"-generated/"+path,raw)}
        reportPath:=filepath.Join(evidence,label+"-rust-check.json")
        pin:=typedIRManualDigest(files[typedIRRustSourceMapPath])
        run(label+"-diagnose",2,"diagnose-rust","--generated",crate,"--report",reportPath,"--expected-source-map-sha256",pin)
        var report typedIRRustCheckReport
        if err=json.Unmarshal(read(reportPath),&report);err!=nil||report.Status!="failed"||report.Phase!="source_custody"||report.Cargo!=nil{
            t.Fatalf("coherent counterfeit reached Cargo: %s: %v",label,err)
        }
        if !typedIRRustCheckSame(files,archiveTestMappedPhysicalFiles(t,crate)){t.Fatal("counterfeit source changed")}
    }
    if !bytes.Equal(sourceBytes,read(originalDonor))||!bytes.Equal(sum,read(filepath.Join(app,"go.sum"))){
        t.Fatal("original archived Go source or module sums changed")
    }
}
