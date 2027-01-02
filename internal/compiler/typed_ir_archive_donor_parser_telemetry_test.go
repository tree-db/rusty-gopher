package compiler

import (
    "bytes"
    "context"
    "encoding/json"
    "os"
    "os/exec"
    "path/filepath"
    "reflect"
    "runtime"
    "strings"
    "testing"
    "time"
)

// The pinned driver's actual mode is a file-backed decision. A fresh
// detached parser HOME with only GOTELEMETRY=off is not an off-mode
// guarantee. Use the real helper and native Go to observe the effective
// mode before parsing, then exercise actual production parser cleanup.
func TestTypedIRArchivedDonorParserPrivateTelemetryOff(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("pinned Go1.26.3 Linux amd64 archive parser")}
    physical:=func()string{
        t.Helper()
        p,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
        return p
    }
    home:=physical()
    if err:=typedIRArchiveDonorParserTelemetryOff(home);err!=nil{t.Fatal(err)}
    config:=filepath.Join(home,".config","go","telemetry")
    mode:=filepath.Join(config,"mode")
    raw,err:=os.ReadFile(mode)
    info,statErr:=os.Lstat(mode)
    if err!=nil||statErr!=nil||!info.Mode().IsRegular()||info.Mode().Perm()&0077!=0||string(raw)!="off\n"{t.Fatal("missing actual private telemetry mode",err,statErr)}
    for _,dir:=range []string{filepath.Join(home,".config"),filepath.Join(home,".config","go"),config}{
        st,e:=os.Lstat(dir);if e!=nil||!st.IsDir()||st.Mode().Perm()&0077!=0{t.Fatal("nonprivate telemetry directory",dir,e)}
    }
    if err=typedIRArchiveDonorParserTelemetryOff(home);err==nil{t.Fatal("already present private HOME configuration replaced")}
    if after,e:=os.ReadFile(mode);e!=nil||!bytes.Equal(after,raw){t.Fatal("duplicate preparation changed actual mode",e)}

    // Independent real native Go oracle in the very HOME prepared above.
    // Deliberately omit inherited GOTELEMETRY and XDG_CONFIG_HOME;
    // the physical off file must suffice on its own.
    t.Setenv("HOME",home)
    t.Setenv("XDG_CONFIG_HOME",filepath.Join(home,".config"))
    archiveTestProfile(t)
    root,cacheRoot,scratch:=physical(),physical(),physical()
    for key,leaf:=range map[string]string{"GOMODCACHE":"mod","GOCACHE":"build","GOPATH":"gopath"}{
        dir:=filepath.Join(cacheRoot,leaf)
        if err=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}
        t.Setenv(key,dir)
    }
    t.Setenv("TMPDIR",scratch)
    profile:=archiveTestDonorParserProfile(t,root)
    parser,err:=newTypedIRArchiveDonorManifestParser(root,profile)
    if err!=nil||parser==nil||parser.temp!=scratch{t.Fatal("different canonical production parser scratch",err)}
    invoke:=func(args ...string)[]byte{
        t.Helper()
        ctx,cancel:=context.WithTimeout(context.Background(),10*time.Second);defer cancel()
        cmd:=exec.CommandContext(ctx,parser.goTool,args...)
        cmd.Dir=home
        cmd.Env=[]string{"HOME="+home,"PATH="+filepath.Dir(parser.goTool),"GOROOT="+profile.GOROOT,
            "GOMODCACHE="+profile.GOMODCACHE,"GOCACHE="+profile.GOCACHE,"GOPATH="+profile.GOPATH,
            "GOENV=off","GO111MODULE=on","GOWORK=off","GOTOOLCHAIN=local","GOPROXY=off","GONOPROXY=none",
            "GOSUMDB=off","GOVCS=*:off","GOFLAGS=","GOOS=linux","GOARCH=amd64","GOAMD64=v1",
            "CGO_ENABLED=0","GOEXPERIMENT=","GODEBUG=","GOFIPS140=off","GOCACHEPROG="}
        var stderr bytes.Buffer;cmd.Stderr=&stderr
        stdout,e:=cmd.Output()
        if e!=nil||stderr.Len()!=0{t.Fatal("actual native Go in off-mode HOME",e,stderr.String())}
        return stdout
    }
    var effective struct{GOTELEMETRY,GOTELEMETRYDIR string}
    if err=json.Unmarshal(invoke("env","-json","GOTELEMETRY","GOTELEMETRYDIR"),&effective);err!=nil||effective.GOTELEMETRY!="off"||effective.GOTELEMETRYDIR!=config{
        t.Fatal("native Go did not observe actual physical off mode",effective,err)
    }
    mod:=[]byte("module example.test/base\n\ngo 1.26.3\n"+archiveTestDonorRetractExtra)
    const expectedSHA=archiveTestDonorRetractSHA
    if len(mod)!=211||externalSHA(mod)!=expectedSHA{t.Fatal("different independent donor manifest pin")}
    modPath:=filepath.Join(home,"go.mod")
    if err=os.WriteFile(modPath,mod,0400);err!=nil{t.Fatal(err)}
    var metadata typedIRArchiveDonorModJSON
    if err=json.Unmarshal(invoke("mod","edit","-json",modPath),&metadata);err!=nil||
        metadata.Module.Path!="example.test/base"||metadata.Go!="1.26.3"||len(metadata.Retract)!=3||len(metadata.Require)!=0{t.Fatal("different actual native canonical donor metadata",err)}
    if after,e:=os.ReadFile(modPath);e!=nil||!bytes.Equal(after,mod){t.Fatal("native read-only donor parse changed bytes",e)}
    if entries,e:=os.ReadDir(config);e!=nil||len(entries)!=1||entries[0].Name()!="mode"||entries[0].IsDir(){t.Fatal("native off-mode wrote telemetry files",e)}
    if after,e:=os.ReadFile(mode);e!=nil||!bytes.Equal(after,raw){t.Fatal("native changed actual mode",e)}

    // Exact real production path, never a fake Go executable. Each
    // invocation must preserve source parsing and clean its own work.
    want:=typedIRArchivedModulePin{Path:"example.test/base",Language:"1.26.3"}
    expected:=&typedIRArchiveDonorManifestReceipt{SHA256:expectedSHA,Language:want.Language,RetractCount:3}
    for i:=0;i<3;i++{
        got,e:=parser.parse(mod,want)
        if e!=nil||!reflect.DeepEqual(got,expected){t.Fatal("different actual production parser receipt",got,e)}
        if entries,e:=os.ReadDir(scratch);e!=nil||len(entries)!=0{t.Fatal("production parser left private temporary HOME residue",e)}
    }
    if got,e:=parser.parse([]byte("module example.test/base\n\ngo 1.26.3\nretract [v0.2.0 v0.3.1]\n"),want);got!=nil||e==nil||!strings.Contains(e.Error(),"refused syntax"){
        t.Fatal("actual malformed donor unexpectedly admitted",got,e)
    }
    if entries,e:=os.ReadDir(scratch);e!=nil||len(entries)!=0{t.Fatal("failed production parser left private temporary HOME residue",e)}
    t.Log("actual pinned Go observed off mode in fresh private parser HOME; canonical donor success/refusal and temporary cleanup preserved")
}
