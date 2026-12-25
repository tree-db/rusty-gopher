package compiler

// Explicit downstream Rust check for an immutable ordinary generated
// project. Translation and its normal postprocess transaction are
// unchanged. The input map is an exact custody/ownership receipt, not
// compiler or Cargo execution authority. The user explicitly opts in.
import (
    "bytes"
    "context"
    "encoding/json"
    "flag"
    "fmt"
    "io"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "sort"
    "strings"
    "time"
)

type typedIRRustCheckProcess struct {
    Argv []string `json:"argv"`
    CWD string `json:"cwd"`
    Status typedIRCargoDiagnosticStatus `json:"status"`
    Stdout []byte `json:"stdout"`
    Stderr []byte `json:"stderr"`
}
type typedIRRustCheckReport struct {
    Schema string `json:"schema"`
    Project string `json:"generated_project"`
    CheckedProject string `json:"checked_project,omitempty"`
    CheckedSnapshotSHA256 string `json:"checked_snapshot_sha256,omitempty"`
    CheckedSourceIntact bool `json:"checked_source_intact"`
    Phase string `json:"phase"`
    Status string `json:"status"`
    Failure string `json:"failure,omitempty"`
    MapScope string `json:"map_scope,omitempty"`
    SourceIntact bool `json:"source_intact"`
    SourceMapSHA256 string `json:"source_map_sha256,omitempty"`
    ExpectedSourceMapSHA256 string `json:"expected_source_map_sha256,omitempty"`
    MapIntegrity string `json:"map_integrity,omitempty"`
    ProjectSnapshotSHA256 string `json:"project_snapshot_sha256,omitempty"`
    SourceMap *typedIRRustSourceMap `json:"source_map,omitempty"`
    PackageID string `json:"package_id,omitempty"`
    Environment []string `json:"environment,omitempty"`
    Toolchain map[string]typedIRRustCheckTool `json:"toolchain,omitempty"`
    ToolVersions map[string]typedIRRustCheckProcess `json:"tool_versions,omitempty"`
    Metadata *typedIRRustCheckProcess `json:"cargo_metadata,omitempty"`
    Cargo *typedIRCargoDiagnostics `json:"cargo_check,omitempty"`
    CheckArgv []string `json:"check_argv,omitempty"`
    CheckCWD string `json:"check_cwd,omitempty"`
}
type typedIRRustCheckTool struct {
    Path string `json:"path"`
    SHA256 string `json:"sha256"`
    Bytes int64 `json:"bytes"`
}
func typedIRRustCheckSnapshot(dir string)(*typedIRRustSourceMap,map[string][]byte,error){
    marker:=filepath.Join(dir,typedIRRustSourceMapPath)
    if _,err:=os.Lstat(marker);os.IsNotExist(err){
        // Only the explicitly authenticated active v1 hand receipt is
        // a legacy fallback. A malformed/stale present map is never
        // silently replaced by weaker ownership.
        return typedIRReadLegacyManualRustSourceMap(dir)
    }else if err!=nil{return nil,nil,err}
    return typedIRReadRustSourceMap(dir)
}
func typedIRRustCheckSame(a,b map[string][]byte)bool{
    if len(a)!=len(b){return false}
    for k,v:=range a{if other,ok:=b[k];!ok||!bytes.Equal(v,other){return false}}
    return true
}
func typedIRRustCheckSnapshotSHA(files map[string][]byte)(string,error){
    rows:=map[string]string{}
    for k,v:=range files{rows[k]=typedIRManualDigest(v)}
    raw,err:=json.Marshal(rows)
    if err!=nil{return "",err}
    return typedIRManualDigest(raw),nil
}
func typedIRRustCheckNoCargoConfig(dir string)error{
    for{
        // Cargo can discover a workspace manifest independently of
        // configuration. The private project must have no inherited
        // Cargo workspace or configuration outside its own exact pair.
        target:=filepath.Join(dir,"Cargo.toml")
        if _,err:=os.Lstat(target);!os.IsNotExist(err){return fmt.Errorf("unverified ancestor Cargo workspace: %s",target)}
        for _,name:=range []string{"config","config.toml"}{
            target:=filepath.Join(dir,".cargo",name)
            if _,err:=os.Lstat(target);!os.IsNotExist(err){
                return fmt.Errorf("unverified ancestor Cargo configuration: %s",target)
            }
        }
        next:=filepath.Dir(dir)
        if next==dir{return nil}
        dir=next
    }
}
// Write only the already authenticated in-memory immutable source bytes
// to an exclusive project in the private diagnostic directory. Never
// ask Cargo to reopen the original live generated project or discover
// its workspace configuration.
func typedIRRustCheckStage(work string,files map[string][]byte)(string,error){
    project:=filepath.Join(work,"project")
    if len(files)==0{return "",fmt.Errorf("missing exact generated project snapshot")}
    if err:=os.Mkdir(project,0700);err!=nil{return "",err}
    names:=make([]string,0,len(files))
    for path:=range files{names=append(names,path)}
    sort.Strings(names)
    for _,name:=range names{
        if !typedIRProjectRelative(name){return "",fmt.Errorf("noncanonical checked project source path")}
        path:=filepath.Join(project,filepath.FromSlash(name))
        if !in(project,path){return "",fmt.Errorf("checked project source outside private root")}
        if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{return "",err}
        f,err:=os.OpenFile(path,os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600)
        if err!=nil{return "",err}
        raw:=files[name]
        n,writeErr:=f.Write(raw);closeErr:=f.Close()
        if writeErr!=nil{return "",writeErr};if closeErr!=nil{return "",closeErr}
        if n!=len(raw){return "",fmt.Errorf("short private checked source write")}
        if err:=os.Chmod(path,0400);err!=nil{return "",err}
    }
    err:=filepath.WalkDir(project,func(path string,d os.DirEntry,err error)error{
        if err!=nil{return err}
        if d.IsDir(){return os.Chmod(path,0500)}
        if !d.Type().IsRegular(){return fmt.Errorf("nonregular private checked source")}
        return nil
    })
    if err!=nil{return "",err}
    return project,nil
}
func typedIRRustCheckCleanup(work string){
    // Only this invocation's exclusive disposable directory. Restore
    // directory write permission before removal; WalkDir does not
    // follow symlinks.
    _=filepath.WalkDir(work,func(path string,d os.DirEntry,err error)error{
        if err==nil&&d!=nil&&d.IsDir(){_ = os.Chmod(path,0700)}
        return nil
    })
    _=os.RemoveAll(work)
}

func typedIRRustCheckToolPath(name string)(typedIRRustCheckTool,error){
    if runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        return typedIRRustCheckTool{},fmt.Errorf("first Rust check diagnostic profile requires Linux amd64")
    }
    home:=os.Getenv("RUSTUP_HOME")
    if home==""{
        user,err:=os.UserHomeDir();if err!=nil{return typedIRRustCheckTool{},err}
        home=filepath.Join(user,".rustup")
    }
    home,err:=filepath.Abs(home);if err!=nil{return typedIRRustCheckTool{},err}
    actual,err:=filepath.EvalSymlinks(filepath.Join(home,"toolchains","1.93.1-x86_64-unknown-linux-gnu","bin"))
    if err!=nil{return typedIRRustCheckTool{},fmt.Errorf("installed pinned Rust 1.93.1 toolchain required: %w",err)}
    path:=filepath.Join(actual,name)
    before,err:=os.Lstat(path)
    if err!=nil||!before.Mode().IsRegular()||before.Mode().Perm()&0111==0||before.Size()<1||before.Size()>128*1024*1024{
        return typedIRRustCheckTool{},fmt.Errorf("missing actual installed pinned Rust tool %s",name)
    }
    f,err:=os.Open(path);if err!=nil{return typedIRRustCheckTool{},err}
    opened,err:=f.Stat()
    if err!=nil||!os.SameFile(before,opened){_ = f.Close();return typedIRRustCheckTool{},fmt.Errorf("different opened Rust tool")}
    raw,err:=io.ReadAll(f)
    after,statErr:=f.Stat()
    closeErr:=f.Close()
    current,pathErr:=os.Lstat(path)
    if err!=nil||statErr!=nil||closeErr!=nil||pathErr!=nil||
        !os.SameFile(opened,after)||!os.SameFile(opened,current)||!current.Mode().IsRegular()||
        int64(len(raw))!=opened.Size()||after.Size()!=opened.Size()||current.Size()!=opened.Size()||
        !before.ModTime().Equal(opened.ModTime())||!after.ModTime().Equal(opened.ModTime())||!current.ModTime().Equal(opened.ModTime()){
        return typedIRRustCheckTool{},fmt.Errorf("Rust tool changed during actual physical read")
    }
    return typedIRRustCheckTool{Path:path,SHA256:typedIRManualDigest(raw),Bytes:int64(len(raw))},nil
}
func typedIRRustCheckCommand(work string,env []string,timeout time.Duration,argv ...string)typedIRRustCheckProcess{
    ctx,cancel:=context.WithTimeout(context.Background(),timeout)
    defer cancel()
    cmd:=exec.CommandContext(ctx,argv[0],argv[1:]...)
    cmd.Dir=work;cmd.Env=env
    cmd.WaitDelay=2*time.Second
    out,stderr,status,_:=typedIRCaptureCargoDiagnosticCommand(ctx,cmd)
    return typedIRRustCheckProcess{Argv:append([]string(nil),argv...),CWD:work,Status:status,Stdout:out,Stderr:stderr}
}
func typedIRRustCheckProcessOK(r typedIRRustCheckProcess)bool{
    return r.Status.Exited&&r.Status.Code==0&&r.Status.Error==""
}
func typedIRRustCheckPackageID(raw []byte,dir,target string)(string,error){
    var m struct{
        Packages []struct{
            Name string `json:"name"`
            Version string `json:"version"`
            ID string `json:"id"`
            Source *string `json:"source"`
            ManifestPath string `json:"manifest_path"`
            Dependencies []json.RawMessage `json:"dependencies"`
            Targets []struct{
                Name string `json:"name"`
                Kind []string `json:"kind"`
                CrateTypes []string `json:"crate_types"`
                SourcePath string `json:"src_path"`
            } `json:"targets"`
        } `json:"packages"`
        WorkspaceMembers []string `json:"workspace_members"`
        WorkspaceRoot string `json:"workspace_root"`
        TargetDirectory string `json:"target_directory"`
    }
    if err:=json.Unmarshal(raw,&m);err!=nil{return "",err}
    if len(m.Packages)!=1||len(m.WorkspaceMembers)!=1||m.WorkspaceRoot!=dir||m.TargetDirectory!=target{
        return "",fmt.Errorf("different actual ordinary Cargo workspace/selection")
    }
    p:=m.Packages[0]
    if p.Name!="go2rust-output"||p.Version!="0.0.0"||p.ID==""||m.WorkspaceMembers[0]!=p.ID||
        p.Source!=nil||p.ManifestPath!=filepath.Join(dir,"Cargo.toml")||len(p.Dependencies)!=0||len(p.Targets)!=1{
        return "",fmt.Errorf("different actual dependency-free selected Cargo package")
    }
    t:=p.Targets[0]
    if t.Name!=p.Name||len(t.Kind)!=1||t.Kind[0]!="bin"||len(t.CrateTypes)!=1||t.CrateTypes[0]!="bin"||
        t.SourcePath!=filepath.Join(dir,"src","main.rs"){
        return "",fmt.Errorf("different actual ordinary Cargo command target")
    }
    return p.ID,nil
}
// A caller-pinned emitted map authenticates exact translation-time bytes
// only if the caller obtained the pin independently. A legacy map is
// derived, not emitted; even a matching pin never invents body intervals.
func typedIRRustCheckMapIntegrity(scope, actual, expected string)(string,error){
    if expected==""{return "local_consistency_only",nil}
    if !typedIRManualCanonicalDigest(expected){
        return "invalid_pin",fmt.Errorf("expected source-map SHA256 must be 64 lowercase hexadecimal characters")
    }
    if actual!=expected{
        return "pin_mismatch",fmt.Errorf("source-map SHA256 differs from independently supplied expectation")
    }
    switch scope{
    case "emitted":return "caller_pinned_emitted",nil
    case "legacy_manual_only":return "caller_pinned_legacy_derived",nil
    default:return "",fmt.Errorf("unrecognized source-map integrity scope")
    }
}

func typedIRRunRustCheck(dir string)*typedIRRustCheckReport{
    return typedIRRunRustCheckWithExpectedSourceMap(dir,"")
}

func typedIRRunRustCheckWithExpectedSourceMap(dir,expected string)*typedIRRustCheckReport{
    r:=&typedIRRustCheckReport{Schema:"go2rust-rust-check-diagnostics/v1",Project:dir,Phase:"source_custody",Status:"failed",
        ExpectedSourceMapSHA256:expected}
    stop:=func(err error)*typedIRRustCheckReport{r.Failure=err.Error();return r}
    sourceMap,before,err:=typedIRRustCheckSnapshot(dir)
    if err!=nil{return stop(err)}
    r.MapScope=sourceMap.Scope
    r.SourceIntact=true
    // For legacy output this is the exact derived manual-only map bytes,
    // not a claim that the old compiler emitted a generated body map.
    if raw,ok:=before[typedIRRustSourceMapPath];ok{
        r.SourceMapSHA256=typedIRManualDigest(raw)
    }else{
        raw,err:=json.Marshal(sourceMap);if err!=nil{return stop(err)}
        r.SourceMapSHA256=typedIRManualDigest(raw)
    }
    // Verify the external expectation before staging, selecting or running
    // any tool, and before publishing or using a map for attribution.
    r.MapIntegrity,err=typedIRRustCheckMapIntegrity(r.MapScope,r.SourceMapSHA256,expected)
    if err!=nil{return stop(err)}
    r.SourceMap=sourceMap
    r.ProjectSnapshotSHA256,err=typedIRRustCheckSnapshotSHA(before)
    if err!=nil{return stop(err)}
    recheckOriginal:=func()error{
        after,files,err:=typedIRRustCheckSnapshot(dir)
        if err!=nil||!typedIRRustCheckSame(before,files)||after.Scope!=r.MapScope{
            r.SourceIntact=false
            return fmt.Errorf("generated input changed or no longer has exact source/ownership evidence")
        }
        return nil
    }
    // The explicit first profile is a dependency-free ordinary generated
    // Cargo pair, already authenticated by the exact source-map reader.
    // Do not discover user ancestor Cargo wrappers or config overrides.
    r.Phase="toolchain"
    work,err:=os.MkdirTemp("","go2rust-rust-diagnostics-")
    if err!=nil{return stop(err)}
    defer typedIRRustCheckCleanup(work)
    actual,err:=filepath.EvalSymlinks(work)
    if err!=nil||actual!=work||in(dir,work)||in(work,dir){return stop(fmt.Errorf("different disjoint diagnostic work directory"))}
    if err=typedIRRustCheckNoCargoConfig(work);err!=nil{return stop(err)}
    project,err:=typedIRRustCheckStage(work,before)
    if err!=nil{return stop(err)}
    r.CheckedProject=project
    stageMap,stageFiles,err:=typedIRRustCheckSnapshot(project)
    if err!=nil||stageMap.Scope!=r.MapScope||!typedIRRustCheckSame(before,stageFiles){
        return stop(fmt.Errorf("different exact private checked project snapshot"))
    }
    r.CheckedSnapshotSHA256,err=typedIRRustCheckSnapshotSHA(stageFiles)
    if err!=nil||r.CheckedSnapshotSHA256!=r.ProjectSnapshotSHA256{return stop(fmt.Errorf("different exact private checked source digest"))}
    r.CheckedSourceIntact=true
    recheck:=func()(*typedIRRustSourceMap,error){
        sourceErr:=recheckOriginal()
        after,files,err:=typedIRRustCheckSnapshot(project)
        if err!=nil||!typedIRRustCheckSame(before,files)||after.Scope!=r.MapScope{
            r.CheckedSourceIntact=false
            return nil,fmt.Errorf("private checked source snapshot changed")
        }
        if sourceErr!=nil{return nil,sourceErr}
        if err:=typedIRRustCheckNoCargoConfig(work);err!=nil{return nil,err}
        return after,nil
    }
    if _,err=recheck();err!=nil{return stop(err)}
    cargoHome,target,tmp:=filepath.Join(work,"cargo-home"),filepath.Join(work,"target"),filepath.Join(work,"tmp")
    for _,d:=range []string{cargoHome,target,tmp}{if err=os.Mkdir(d,0700);err!=nil{return stop(err)}}
    cargo,err:=typedIRRustCheckToolPath("cargo");if err!=nil{return stop(err)}
    rustc,err:=typedIRRustCheckToolPath("rustc");if err!=nil{return stop(err)}
    if filepath.Dir(cargo.Path)!=filepath.Dir(rustc.Path){return stop(fmt.Errorf("different installed Rust toolchain locations"))}
    r.Toolchain=map[string]typedIRRustCheckTool{"cargo":cargo,"rustc":rustc}
    env:=[]string{"PATH="+filepath.Dir(cargo.Path),"HOME="+cargoHome,"CARGO_HOME="+cargoHome,
        "CARGO_TARGET_DIR="+target,"TMPDIR="+tmp,"RUSTC="+rustc.Path,"CARGO_NET_OFFLINE=true",
        "CARGO_TERM_COLOR=never","LC_ALL=C","TZ=UTC"}
    r.Environment=append([]string(nil),env...)
    r.ToolVersions=map[string]typedIRRustCheckProcess{}
    for _,tool:=range []struct{name,path string}{{"cargo",cargo.Path},{"rustc",rustc.Path}}{
        v:=typedIRRustCheckCommand(work,env,30*time.Second,tool.path,"--version","--verbose")
        r.ToolVersions[tool.name]=v
        if !typedIRRustCheckProcessOK(v)||len(v.Stderr)!=0||
            !bytes.HasPrefix(v.Stdout,[]byte(tool.name+" 1.93.1 "))||
            !bytes.Contains(v.Stdout,[]byte("\nhost: x86_64-unknown-linux-gnu\n")){
            return stop(fmt.Errorf("different actual installed Rust1.93.1 Linux amd64 toolchain: %s",tool.name))
        }
    }
    if _,err=recheck();err!=nil{return stop(err)}
    r.Phase="cargo_metadata"
    manifest:=filepath.Join(project,"Cargo.toml")
    metadata:=typedIRRustCheckCommand(work,env,60*time.Second,cargo.Path,"metadata","--offline","--locked","--no-deps",
        "--format-version","1","--manifest-path",manifest)
    r.Metadata=&metadata
    if _,err=recheck();err!=nil{return stop(err)}
    if !typedIRRustCheckProcessOK(metadata){return stop(fmt.Errorf("actual offline locked Cargo metadata failed; raw process retained"))}
    packageID,err:=typedIRRustCheckPackageID(metadata.Stdout,project,target)
    if err!=nil{return stop(err)}
    r.PackageID=packageID
    r.Phase="cargo_check"
    argv:=[]string{cargo.Path,"check","--locked","--offline","--message-format=json","--manifest-path",manifest,
        "--target","x86_64-unknown-linux-gnu","--target-dir",target,"--bin","go2rust-output"}
    check:=typedIRRustCheckCommand(work,env,5*time.Minute,argv...)
    r.CheckArgv=check.Argv;r.CheckCWD=check.CWD
    // Even a failed or interrupted actual Cargo process gets its full
    // raw receipt. If the input changed, remove all mapping authority.
    after,snapshotErr:=recheck()
    inputs:=typedIRRustDiagnosticInputs{Root:project,PackageID:packageID}
    if snapshotErr==nil{inputs.Files=after.Files}
    r.Cargo=typedIRCargoDiagnosticReport(check.Stdout,check.Stderr,check.Status,inputs)
    if snapshotErr!=nil{return stop(snapshotErr)}
    for _,name:=range []string{"cargo","rustc"}{
        now,err:=typedIRRustCheckToolPath(name)
        if err!=nil||now!=r.Toolchain[name]{
            inputs.Files=nil
            r.Cargo=typedIRCargoDiagnosticReport(check.Stdout,check.Stderr,check.Status,inputs)
            return stop(fmt.Errorf("actual Rust tool changed during diagnostic check: %s",name))
        }
    }
    if !r.Cargo.Succeeded{return stop(fmt.Errorf("actual Cargo check failed or incomplete; full process and diagnostics retained"))}
    r.Status="checked"
    r.Phase="complete"
    return r
}
func typedIRRustCheckWriteReport(path string,r *typedIRRustCheckReport)error{
    parent:=filepath.Dir(path)
    actual,err:=filepath.EvalSymlinks(parent)
    if err!=nil||actual!=parent{return fmt.Errorf("diagnostic report parent changed")}
    raw,err:=json.MarshalIndent(r,"","  ")
    if err!=nil{return err};raw=append(raw,'\n')
    file,err:=os.CreateTemp(parent,".go2rust-rust-diagnostics-")
    if err!=nil{return err}
    tmp:=file.Name();defer os.Remove(tmp)
    n,err:=file.Write(raw);closeErr:=file.Close()
    if err!=nil{return err};if closeErr!=nil{return closeErr};if n!=len(raw){return fmt.Errorf("short Rust diagnostic report write")}
    return os.Link(tmp,path)
}
func typedIRPrintRustCheckReport(path string,r *typedIRRustCheckReport){
    fmt.Printf("Rust diagnostics: %s (%s, %s)\n",r.Status,r.Phase,r.MapScope)
    if r.MapIntegrity!=""{fmt.Printf("  Source-map integrity: %s\n",r.MapIntegrity)}
    if r.Failure!=""{fmt.Printf("  %s\n",r.Failure)}
    if r.Cargo!=nil{
        groups:=map[string][]typedIRCargoDiagnostic{}
        total:=0
        for _,d:=range r.Cargo.Diagnostics{
            if d.Level!="error"&&d.Level!="failure-note"&&d.Level!="ice"&&!strings.HasPrefix(d.Level,"error:"){continue}
            total++
            for _,o:=range d.PrimaryOwners{
                key:=o.Ownership+" "+o.DeclarationID
                groups[key]=append(groups[key],d)
            }
            if len(d.PrimaryOwners)==0||d.PrimaryStatus=="mixed"{
                role:="unmapped";if d.PrimaryStatus=="global"{role="global"}
                groups[role]=append(groups[role],d)
            }
        }
        fmt.Printf("  %d compiler error diagnostics (correlated ownership groups may share a diagnostic)\n",total)
        keys:=make([]string,0,len(groups));for key:=range groups{keys=append(keys,key)};sort.Strings(keys)
        for _,key:=range keys{
            fmt.Printf("  %s:\n",key)
            for _,d:=range groups[key]{fmt.Printf("    record %d: %s\n",d.Record,d.Message)}
        }
        if len(r.Cargo.StreamIssues)!=0{fmt.Printf("  %d incomplete or unclassified Cargo stream records\n",len(r.Cargo.StreamIssues))}
    }
    fmt.Printf("Rust diagnostics report: %s\n",path)
}
func runTypedIRDiagnoseRust(args []string)int{
    f:=flag.NewFlagSet("diagnose-rust",flag.ContinueOnError)
    generated:=f.String("generated","","canonical existing generated ordinary crate")
    report:=f.String("report","","fresh JSON report outside generated crate")
    expected:=f.String("expected-source-map-sha256","","independently retained exact source-map SHA256")
    if f.Parse(args)!=nil||*generated==""||*report==""||f.NArg()!=0{return 2}
    expectedSpecified:=false
    f.Visit(func(option *flag.Flag){if option.Name=="expected-source-map-sha256"{expectedSpecified=true}})
    if expectedSpecified&&!typedIRManualCanonicalDigest(*expected){
        fmt.Fprintln(os.Stderr,"expected source-map SHA256 must be 64 lowercase hexadecimal characters")
        return 2
    }
    dir,err:=typedIRProjectSnapshotDirectory(*generated)
    if err!=nil{fail("typed-ir-rust-diagnostics",err.Error())}
    dst,err:=filepath.Abs(*report)
    if err!=nil{fail("typed-ir-rust-diagnostics",err.Error())}
    parent,err:=filepath.EvalSymlinks(filepath.Dir(dst))
    if err!=nil||parent!=filepath.Dir(dst)||filepath.Ext(dst)!=".json"||in(dir,dst)||in(dst,dir){
        fail("typed-ir-rust-diagnostics","fresh canonical external JSON report required")
    }
    if _,err=os.Lstat(dst);!os.IsNotExist(err){fail("typed-ir-rust-diagnostics","diagnostic report already exists or cannot be proved fresh")}
    r:=typedIRRunRustCheckWithExpectedSourceMap(dir,*expected)
    if err=typedIRRustCheckWriteReport(dst,r);err!=nil{fail("typed-ir-rust-diagnostics",err.Error())}
    typedIRPrintRustCheckReport(dst,r)
    if r.Status!="checked"{return 2};return 0
}
