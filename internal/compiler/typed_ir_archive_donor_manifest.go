package compiler

import (
    "bytes"
    "context"
    "encoding/json"
    "fmt"
    "io"
    "os"
    "os/exec"
    "path/filepath"
    "time"
)

// The actual pinned Go driver exposes the canonical module parser via
// its read-only mod edit -json path. In the archive route only the
// independently selected, already authenticated exact original go.mod
// bytes enter this parser. Requirements/retractions are metadata of an
// already selected module, not authority to resolve or change versions.
var typedIRArchiveModParserSources = []struct{rel,sha string}{
    {"src/cmd/go/internal/modcmd/edit.go","8d52d0979859b4a7e3cb73e91376c246d05e93283287e42eb29d894d101d3b6d"},
    {"src/cmd/go/internal/modload/modfile.go","b0fa115f54bd91655a6307c9e1c3cd2296096fc7cc80a711454bd282b9e89104"},
    {"src/cmd/vendor/golang.org/x/mod/modfile/rule.go","f2bdb140f6a94c5d3b9a11770d59205f7a6cf1882f3d745a440bac53dd34dd88"},
    {"src/cmd/vendor/golang.org/x/mod/modfile/read.go","9d2aefbd87d5be050d2c70cddf35321c233253b06da9b1733495b7ef0fbeaa4a"},
}
type typedIRArchiveDonorManifestReceipt struct{
    SHA256 string `json:"sha256"`
    Language string `json:"language"`
    RequireCount int `json:"require_count"`
    RetractCount int `json:"retract_count"`
    IgnoredReplaceCount int `json:"ignored_donor_replace_count,omitempty"`
    IgnoredExcludeCount int `json:"ignored_donor_exclude_count,omitempty"`
}
type typedIRArchiveDonorManifestParser struct{
    root,temp,goTool string
    profile typedIRGoEnvironment
    work *typedIRArchiveWorkBudget // expanded ordinary transaction only
}
func newTypedIRArchiveDonorManifestParser(root string,profile typedIRGoEnvironment)(*typedIRArchiveDonorManifestParser,error){
    if !typedIRDependencyCapsuleProfile(profile)||profile.GOENV!=""{return nil,fmt.Errorf("missing pinned archived donor module parser profile")}
    for _,source:=range typedIRArchiveModParserSources{
        rel,expected:=source.rel,source.sha
        raw,err:=externalSourceReadCache(profile.GOROOT,rel,1<<20)
        if err!=nil||externalSHA(raw)!=expected{return nil,fmt.Errorf("different pinned Go donor module parser source: %s",rel)}
    }
    tool:=filepath.Join(profile.GOROOT,"bin","go")
    actual,err:=filepath.EvalSymlinks(tool)
    info,statErr:=os.Stat(tool)
    if err!=nil||actual!=tool||statErr!=nil||!info.Mode().IsRegular()||info.Mode().Perm()&0111==0{
        return nil,fmt.Errorf("missing canonical pinned Go donor module parser tool")
    }
    tmp,err:=filepath.EvalSymlinks(os.TempDir())
    if err!=nil||!filepath.IsAbs(tmp)||in(root,tmp)||in(profile.GOMODCACHE,tmp){
        return nil,fmt.Errorf("private archived donor parser scratch must be outside source and module cache")
    }
    return &typedIRArchiveDonorManifestParser{root:root,temp:tmp,goTool:tool,profile:profile},nil
}
type typedIRArchiveDonorModJSON struct{
    Module struct{Path,Deprecated string}
    Go,Toolchain string
    GoDebug []struct{Key,Value string}
    Require []struct{Path,Version string; Indirect bool}
    Exclude []struct{Path,Version string}
    Replace []struct{Old,New struct{Path,Version string}}
    Retract []struct{Low,High,Rationale string}
    Tool []struct{Path string}
    Ignore []struct{Path string}
}
// Complete the expanded parser attempt after all validation and cleanup.
// A command that exited before its context deadline is not sufficient to
// certify a successful result returned after the aggregate deadline.
func typedIRArchiveCompleteParserAttempt(work *typedIRArchiveWorkBudget,started,deadline,completed time.Time,successful bool)error{
    if work==nil{return nil}
    elapsed:=completed.Sub(started)
    work.parserSpend(elapsed)
    if successful&&(elapsed<0||!completed.Before(deadline)){return fmt.Errorf("expanded archive aggregate donor parser time budget exceeded")}
    return nil
}
// The pinned Go driver reads its physical user-config mode file, not
// the GOTELEMETRY environment string, before starting local telemetry.
// This HOME is newly owned for one parser invocation. Set the mode before
// any child starts, so a telemetry sidecar cannot outlive RemoveAll(work).
func typedIRArchiveDonorParserTelemetryOff(work string) error {
    for _,leaf:=range []string{".config",".config/go",".config/go/telemetry"}{
        if err:=os.Mkdir(filepath.Join(work,filepath.FromSlash(leaf)),0700);err!=nil{return err}
    }
    return os.WriteFile(filepath.Join(work,".config","go","telemetry","mode"),[]byte("off\n"),0600)
}
func(p *typedIRArchiveDonorManifestParser) parse(raw []byte,want typedIRArchivedModulePin)(receipt *typedIRArchiveDonorManifestReceipt,failure error){
    if p==nil||len(raw)>int(typedIRArchiveGoModMax){return nil,fmt.Errorf("missing bounded authenticated donor manifest")}
    started:=time.Now()
    if p.work!=nil{
        if p.work.parserTimeout()<=0{return nil,fmt.Errorf("expanded archive aggregate donor parser time budget exceeded")}
        deadline:=started.Add(p.work.parserRemaining)
        // Registered before subsequent cleanup defers, so this successful
        // receipt remains withheld until the complete attempt is bounded.
        defer func(){
            if err:=typedIRArchiveCompleteParserAttempt(p.work,started,deadline,time.Now(),failure==nil&&receipt!=nil);err!=nil{
                receipt=nil
                failure=err
            }
        }()
    }
    work,err:=os.MkdirTemp(p.temp,"go2rust-archive-manifest-")
    if err!=nil{return nil,err}
    defer os.RemoveAll(work)
    if err=typedIRArchiveDonorParserTelemetryOff(work);err!=nil{return nil,err}
    name:=filepath.Join(work,"go.mod")
    if err=os.WriteFile(name,raw,0400);err!=nil{return nil,err}
    timeout:=10*time.Second
    aggregateTimeout:=p.work!=nil&&p.work.parserRemaining<=10*time.Second
    if p.work!=nil{
        timeout=p.work.parserTimeout()-time.Since(started)
        if timeout<=0{return nil,fmt.Errorf("expanded archive aggregate donor parser time budget exceeded")}
    }
    ctx,cancel:=context.WithTimeout(context.Background(),timeout)
    defer cancel()
    cmd:=exec.CommandContext(ctx,p.goTool,"mod","edit","-json",name)
    cmd.Dir=work
    cmd.Env=[]string{"HOME="+work,"PATH="+filepath.Dir(p.goTool),"GOROOT="+p.profile.GOROOT,
        "GOMODCACHE="+p.profile.GOMODCACHE,"GOCACHE="+p.profile.GOCACHE,"GOPATH="+p.profile.GOPATH,
        "GOENV=off","GO111MODULE=on","GOWORK=off","GOTOOLCHAIN=local","GOTELEMETRY=off","GOPROXY=off","GONOPROXY=none",
        "GOSUMDB=off","GOVCS=*:off","GOFLAGS=","GOOS=linux","GOARCH=amd64","GOAMD64=v1",
        "CGO_ENABLED=0","GOEXPERIMENT=","GODEBUG=","GOFIPS140=off","GOCACHEPROG="}
    var output []byte
    if p.work==nil{output,err=cmd.Output()}else{
        bounded:=&typedIRArchiveParserOutput{work:p.work}
        cmd.Stdout=bounded
        err=cmd.Run()
        if bounded.failure!=nil{return nil,bounded.failure}
        output=bounded.body.Bytes()
    }
    if err!=nil&&aggregateTimeout&&ctx.Err()==context.DeadlineExceeded{return nil,fmt.Errorf("expanded archive aggregate donor parser time budget exceeded")}
    if err!=nil||len(output)>256<<10{return nil,fmt.Errorf("pinned Go donor module parser refused syntax or extent")}
    current,err:=os.ReadFile(name)
    if err!=nil||!bytes.Equal(current,raw){return nil,fmt.Errorf("private donor module parser changed source input")}
    var parsed typedIRArchiveDonorModJSON
    decoder:=json.NewDecoder(bytes.NewReader(output))
    decoder.DisallowUnknownFields()
    if err=decoder.Decode(&parsed);err!=nil{return nil,fmt.Errorf("different pinned Go donor module parser output")}
    if err=decoder.Decode(new(any));err!=io.EOF{return nil,fmt.Errorf("unexpected trailing donor module parser output")}
    if parsed.Module.Path!=want.Path||parsed.Go!=want.Language{return nil,fmt.Errorf("different selected donor module identity or language")}
    // The exact pinned modfile.ParseLax ignores replace and exclude
    // directives for dependency modules; modload's replacement and
    // exclusion lookup also consults MainModules only. These strict
    // parsed donor rows are observed metadata, never executed or
    // resolved. The ordinary source selection separately refuses any
    // actual Module.Replace, import remap, or main/workspace directive;
    // every selected owner still comes from its pinned physical ZIP.
    // Other recognized fields remain outside this measured profile.
    for _,row:=range []struct{name string; active bool}{
        {"Toolchain",parsed.Toolchain!=""},
        {"GoDebug",len(parsed.GoDebug)!=0},
        {"Tool",len(parsed.Tool)!=0},
        {"Ignore",len(parsed.Ignore)!=0},
    }{
        if row.active{return nil,fmt.Errorf("unsupported donor module directive: %s",row.name)}
    }
    return &typedIRArchiveDonorManifestReceipt{SHA256:externalSHA(raw),Language:parsed.Go,RequireCount:len(parsed.Require),RetractCount:len(parsed.Retract),IgnoredReplaceCount:len(parsed.Replace),IgnoredExcludeCount:len(parsed.Exclude)},nil
}
