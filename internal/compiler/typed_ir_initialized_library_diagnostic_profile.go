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
    "strings"
)

type typedIRInitializedLibraryDiagnosticProfile struct {
    goExecutable, executableSHA256, environmentSHA256, selectionSHA256 string
}

func(p typedIRInitializedLibraryDiagnosticProfile) valid()bool{
    return p.goExecutable!=""&&typedIRManualCanonicalDigest(p.executableSHA256)&&typedIRManualCanonicalDigest(p.environmentSHA256)&&typedIRManualCanonicalDigest(p.selectionSHA256)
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

func typedIRInitializedLibraryDiagnosticSameCore(actual typedIRGoEnvironment,full map[string]string)bool{
    // Exact effective fields from the ordinary loader's original probe.
    for k,v:=range map[string]string{
        "GOOS":actual.GOOS,"GOARCH":actual.GOARCH,"GOFLAGS":actual.GOFLAGS,"GOVERSION":actual.GOVERSION,
        "GOROOT":actual.GOROOT,"GOPROXY":actual.GOPROXY,"GONOPROXY":actual.GONOPROXY,
        "GOSUMDB":actual.GOSUMDB,"GOVCS":actual.GOVCS,"GOAMD64":actual.GOAMD64,"GOEXPERIMENT":actual.GOEXPERIMENT,
    }{
        if got,ok:=full[k];!ok||got!=v{return false}
    }
    return true
}

func typedIRInitializedLibraryDiagnosticSameFrozenEnv(original,frozen map[string]string,frozenFile string)bool{
    want:=frozenFile
    if want=="off"{want=""}
    if v,ok:=frozen["GOENV"];!ok||v!=want||len(original)!=len(frozen){return false}
    if _,ok:=original["GOENV"];!ok{return false}
    for k,v:=range original{
        if k=="GOENV"{continue}
        if actual,ok:=frozen[k];!ok||actual!=v{return false}
    }
    return true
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
    if receipt==nil||probe==nil{return nil,nil,false}
    *receipt=typedIRInitializedLibraryDiagnosticProfile{}
    executable,e:=filepath.EvalSymlinks(probe.Path)
    if e!=nil||!filepath.IsAbs(executable){return nil,nil,false}
    initial,e:=os.Stat(executable)
    if e!=nil||!initial.Mode().IsRegular(){return nil,nil,false}
    executableSHA,e:=typedIRInitializedLibraryDiagnosticExecutableSHA(executable,initial)
    if e!=nil{return nil,nil,false}
    sameExecutable:=func()bool{
        path,e:=filepath.EvalSymlinks(probe.Path)
        if e!=nil||path!=executable{return false}
        current,e:=os.Stat(path)
        return e==nil&&current.Mode().IsRegular()&&os.SameFile(initial,current)&&initial.Size()==current.Size()&&initial.ModTime().Equal(current.ModTime())
    }
    original,e:=typedIRInitializedLibraryDiagnosticEffectiveEnv(typedIRFrozenGoCommand(probe,probe.Env,"env","-json"))
    if e!=nil||!sameExecutable()||!typedIRInitializedLibraryDiagnosticSameCore(actual,original){return nil,nil,false}
    envFile,ok:=original["GOENV"]
    if !ok{return nil,nil,false}
    actual.GOENV=envFile
    private,release,e:=typedIRFreezeGoEnvironmentFile(probe,actual)
    if e!=nil{return nil,nil,false}
    defer func(){
        if release()!=nil{*receipt=typedIRInitializedLibraryDiagnosticProfile{}}
    }()
    env:=make([]string,0,len(probe.Env)+1)
    for _,v:=range probe.Env{
        if !strings.HasPrefix(v,"GOENV="){env=append(env,v)}
    }
    env=append(env,"GOENV="+private)
    // No target/profile overrides: use the same ordinary effective settings.
    before,e:=typedIRInitializedLibraryDiagnosticEffectiveEnv(typedIRFrozenGoCommand(probe,env,"env","-json"))
    if e!=nil||!sameExecutable()||!typedIRInitializedLibraryDiagnosticSameFrozenEnv(original,before,private){return nil,nil,false}
    raw,err=typedIRGoCommandOutput(typedIRFrozenGoCommand(probe,env,args...),"list")
    if err!=nil{return raw,err,true}
    after,e:=typedIRInitializedLibraryDiagnosticEffectiveEnv(typedIRFrozenGoCommand(probe,env,"env","-json"))
    if e!=nil||!sameExecutable()||!typedIRInitializedLibraryDiagnosticSameFrozenEnv(original,after,private){return raw,nil,true}
    finalExecutableSHA,e:=typedIRInitializedLibraryDiagnosticExecutableSHA(executable,initial)
    if e!=nil||finalExecutableSHA!=executableSHA||!sameExecutable(){return raw,nil,true}
    selection,e:=typedIRInitializedLibraryDiagnosticSelectionSHA(raw)
    if e!=nil{return raw,nil,true}
    canonical,e:=json.Marshal(original)
    if e!=nil{return raw,nil,true}
    *receipt=typedIRInitializedLibraryDiagnosticProfile{executable,executableSHA,typedIRManualDigest(canonical),selection}
    return raw,nil,true
}
