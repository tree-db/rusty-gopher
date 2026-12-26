package compiler

// Exact ordinary diagnostic-only source selection receipt. This is
// comparison evidence for independent failure probes, not a new source
// or provider admission route.
import (
    "bytes"
    "crypto/sha256"
    "encoding/json"
    "fmt"
    "io"
    "os"
    "os/exec"
    "path/filepath"
    "sort"
    "strings"
)

type typedIRInitializedLibraryDiagnosticProfile struct {
    goExecutable, executableSHA256, environmentSHA256, selectionSHA256 string
    unavailableStage string // bounded non-sensitive reason; never an environment value
}

func(p typedIRInitializedLibraryDiagnosticProfile) valid()bool{
    return p.unavailableStage==""&&p.goExecutable!=""&&typedIRManualCanonicalDigest(p.executableSHA256)&&typedIRManualCanonicalDigest(p.environmentSHA256)&&typedIRManualCanonicalDigest(p.selectionSHA256)
}

// Hash the actual opened regular Go executable without exposing its contents.
// Verify the opened identity/length/time before and after reading.
func typedIRInitializedLibraryDiagnosticExecutableSHA(path string,expected os.FileInfo)(string,error){
    f,err:=os.Open(path)
    if err!=nil{return "",err}
    defer f.Close()
    before,err:=f.Stat()
    if err!=nil||!before.Mode().IsRegular()||!os.SameFile(expected,before)||before.Size()!=expected.Size()||!before.ModTime().Equal(expected.ModTime()){
        return "",fmt.Errorf("different actual diagnostic Go executable")
    }
    hash:=sha256.New()
    n,err:=io.Copy(hash,f);if err!=nil{return "",err}
    after,err:=f.Stat()
    if err!=nil||!os.SameFile(before,after)||before.Size()!=n||after.Size()!=n||!after.ModTime().Equal(before.ModTime()){
        return "",fmt.Errorf("actual diagnostic Go executable changed during read")
    }
    return fmt.Sprintf("%x",hash.Sum(nil)),nil
}

func typedIRInitializedLibraryDiagnosticEffectiveEnv(cmd *exec.Cmd)(map[string]string,error){
    raw,err:=typedIRGoCommandOutput(cmd,"env")
    if err!=nil{return nil,err}
    var env map[string]string
    if err=json.Unmarshal(raw,&env);err!=nil{return nil,err}
    if env==nil{return nil,fmt.Errorf("missing actual effective Go environment")}
    return env,nil
}

func typedIRInitializedLibraryDiagnosticCoreDifference(actual typedIRGoEnvironment,full map[string]string)string{
    // Exact effective fields from the ordinary loader's original probe.
    // Return only a fixed key/state, not any environment value.
    for _,row:=range []struct{key,value string}{
        {"GOOS",actual.GOOS},{"GOARCH",actual.GOARCH},{"GOFLAGS",actual.GOFLAGS},{"GOVERSION",actual.GOVERSION},
        {"GOROOT",actual.GOROOT},{"GOPROXY",actual.GOPROXY},{"GONOPROXY",actual.GONOPROXY},
        {"GOSUMDB",actual.GOSUMDB},{"GOVCS",actual.GOVCS},{"GOAMD64",actual.GOAMD64},{"GOEXPERIMENT",actual.GOEXPERIMENT},
    }{
        got,ok:=full[row.key]
        if !ok{return "missing_"+row.key}
        if got!=row.value{return "different_"+row.key}
    }
    return ""
}

func typedIRInitializedLibraryDiagnosticFrozenDifference(original,frozen map[string]string,frozenFile string)string{
    want:=frozenFile
    if want=="off"{want=""}
    if v,ok:=frozen["GOENV"];!ok||v!=want{return "different_private_GOENV"}
    if len(original)!=len(frozen){return "different_key_count"}
    if _,ok:=original["GOENV"];!ok{return "missing_original_GOENV"}
    // Full map keys originate in the Go driver. Keep unfamiliar keys and
    // all values private; report only the comparison class.
    keys:=make([]string,0,len(original))
    for k:=range original{keys=append(keys,k)}
    sort.Strings(keys)
    differences,onlyGCCFlags:=0,false
    for _,k:=range keys{
        if k=="GOENV"{continue}
        if actual,ok:=frozen[k];!ok{return "missing_effective_key"}else if actual!=original[k]{
            differences++
            onlyGCCFlags=k=="GOGCCFLAGS"
        }
    }
    if differences==1&&onlyGCCFlags{return "different_only_GOGCCFLAGS"}
    if differences!=0{return "different_effective_value"}
    return ""
}

func typedIRInitializedLibraryDiagnosticSelectionSHA(raw []byte)(string,error){
    // Retain the actual ordered package/file/import/module/export and
    // separately requested compiled-file/dependency selection metadata.
    decoder:=json.NewDecoder(bytes.NewReader(raw))
    var rows []typedIRSelectedListPackage
    seen:=map[string]bool{}
    for {
        var row typedIRSelectedListPackage
        if err:=decoder.Decode(&row);err==io.EOF{break}else if err!=nil{return "",err}
        if row.ImportPath==""||seen[row.ImportPath]{return "",fmt.Errorf("invalid actual diagnostic Go selection")}
        seen[row.ImportPath]=true
        rows=append(rows,row)
    }
    if len(rows)==0{return "",fmt.Errorf("missing actual diagnostic Go selection")}
    canonical,err:=json.Marshal(rows)
    if err!=nil{return "",err}
    return typedIRManualDigest(canonical),nil
}

// If a coherent ordinary profile cannot be established before list,
// return launched=false and let the original normal loader run unchanged.
// Once the actual list is launched, never repeat it just to make a report.
// An unproved profile yields no selected-root diagnostic rows.
func typedIRInitializedLibraryDiagnosticList(probe *exec.Cmd,actual typedIRGoEnvironment,args []string,receipt *typedIRInitializedLibraryDiagnosticProfile)(raw []byte,err error,launched bool){
    if receipt==nil{return nil,nil,false}
    *receipt=typedIRInitializedLibraryDiagnosticProfile{unavailableStage:"missing_launcher"}
    if probe==nil{return nil,nil,false}
    receipt.unavailableStage="resolve_launcher"
    executable,e:=filepath.EvalSymlinks(probe.Path)
    if e!=nil||!filepath.IsAbs(executable){return nil,nil,false}
    receipt.unavailableStage="stat_launcher"
    initial,e:=os.Stat(executable)
    if e!=nil||!initial.Mode().IsRegular(){return nil,nil,false}
    receipt.unavailableStage="digest_launcher_before"
    executableSHA,e:=typedIRInitializedLibraryDiagnosticExecutableSHA(executable,initial)
    if e!=nil{return nil,nil,false}
    sameExecutable:=func()bool{
        path,e:=filepath.EvalSymlinks(probe.Path)
        if e!=nil||path!=executable{return false}
        current,e:=os.Stat(path)
        return e==nil&&current.Mode().IsRegular()&&os.SameFile(initial,current)&&initial.Size()==current.Size()&&initial.ModTime().Equal(current.ModTime())
    }
    receipt.unavailableStage="read_original_effective_env"
    original,e:=typedIRInitializedLibraryDiagnosticEffectiveEnv(typedIRFrozenGoCommand(probe,probe.Env,"env","-json"))
    if e!=nil{return nil,nil,false}
    receipt.unavailableStage="original_launcher_identity"
    if !sameExecutable(){return nil,nil,false}
    if difference:=typedIRInitializedLibraryDiagnosticCoreDifference(actual,original);difference!=""{
        receipt.unavailableStage="original_core_"+difference
        return nil,nil,false
    }
    receipt.unavailableStage="missing_original_GOENV"
    envFile,ok:=original["GOENV"]
    if !ok{return nil,nil,false}
    actual.GOENV=envFile
    receipt.unavailableStage="freeze_original_GOENV"
    private,release,e:=typedIRFreezeGoEnvironmentFile(probe,actual)
    if e!=nil{return nil,nil,false}
    defer func(){
        if release()!=nil{*receipt=typedIRInitializedLibraryDiagnosticProfile{unavailableStage:"release_private_GOENV"}}
    }()
    env:=make([]string,0,len(probe.Env)+1)
    for _,v:=range probe.Env{
        if !strings.HasPrefix(v,"GOENV="){env=append(env,v)}
    }
    env=append(env,"GOENV="+private)
    // No target/profile overrides: use the same ordinary effective settings.
    receipt.unavailableStage="read_frozen_effective_env_before"
    before,e:=typedIRInitializedLibraryDiagnosticEffectiveEnv(typedIRFrozenGoCommand(probe,env,"env","-json"))
    if e!=nil{return nil,nil,false}
    receipt.unavailableStage="frozen_launcher_before_identity"
    if !sameExecutable(){return nil,nil,false}
    if difference:=typedIRInitializedLibraryDiagnosticFrozenDifference(original,before,private);difference!=""{
        receipt.unavailableStage="frozen_before_"+difference
        return nil,nil,false
    }
    receipt.unavailableStage="actual_list"
    raw,err=typedIRGoCommandOutput(typedIRFrozenGoCommand(probe,env,args...),"list")
    if err!=nil{return raw,err,true}
    receipt.unavailableStage="read_frozen_effective_env_after"
    after,e:=typedIRInitializedLibraryDiagnosticEffectiveEnv(typedIRFrozenGoCommand(probe,env,"env","-json"))
    if e!=nil{return raw,nil,true}
    receipt.unavailableStage="frozen_launcher_after_identity"
    if !sameExecutable(){return raw,nil,true}
    if difference:=typedIRInitializedLibraryDiagnosticFrozenDifference(original,after,private);difference!=""{
        receipt.unavailableStage="frozen_after_"+difference
        return raw,nil,true
    }
    receipt.unavailableStage="digest_launcher_after"
    finalExecutableSHA,e:=typedIRInitializedLibraryDiagnosticExecutableSHA(executable,initial)
    if e!=nil||finalExecutableSHA!=executableSHA||!sameExecutable(){return raw,nil,true}
    receipt.unavailableStage="canonical_actual_selection"
    selection,e:=typedIRInitializedLibraryDiagnosticSelectionSHA(raw)
    if e!=nil{return raw,nil,true}
    receipt.unavailableStage="canonical_effective_env"
    canonical,e:=json.Marshal(original)
    if e!=nil{return raw,nil,true}
    *receipt=typedIRInitializedLibraryDiagnosticProfile{goExecutable:executable,executableSHA256:executableSHA,environmentSHA256:typedIRManualDigest(canonical),selectionSHA256:selection}
    return raw,nil,true
}
