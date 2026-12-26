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
    "strconv"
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

// Go1.26.3's no-argument go env builds nonconfigurable GOGCCFLAGS
// with a temporary Builder.WorkDir (work.NewBuilder, os.MkdirTemp
// "go-build"; work.GccCmd maps it to /tmp/go-build). os.nextRandom
// formats a uint32 as canonical decimal. The raw full map is checked
// except that proven generated decimal suffix, not the flag, path
// parent, target, quoting, spacing, or any configured C flags.
func typedIRInitializedLibraryDiagnosticGo1263Workdir(flags string)(string,bool){
    space:=func(c byte)bool{return c==' '||c=='\t'||c=='\n'||c=='\r'}
    replaceStart,replaceEnd:=-1,-1
    for i:=0;i<len(flags);{
        for i<len(flags)&&space(flags[i]){i++}
        if i==len(flags){break}
        var start,end int
        if flags[i]=='\''||flags[i]=='"'{
            quote:=flags[i];i++;start=i
            for i<len(flags)&&flags[i]!=quote{i++}
            if i==len(flags){return flags,false}
            end=i;i++
            // Go's quoted.Join always separates its emitted arguments.
            if i<len(flags)&&!space(flags[i]){return flags,false}
        }else{
            start=i
            for i<len(flags)&&!space(flags[i]){i++}
            end=i
            if strings.ContainsAny(flags[start:end],"'\""){return flags,false}
        }
        word:=flags[start:end]
        prefix:=""
        for _,name:=range []string{"-ffile-prefix-map=","-fdebug-prefix-map="}{
            if strings.HasPrefix(word,name){prefix=name;break}
        }
        const target="=/tmp/go-build"
        if prefix==""||!strings.HasSuffix(word,target){continue}
        if replaceStart>=0{return flags,false}
        path:=strings.TrimSuffix(strings.TrimPrefix(word,prefix),target)
        if !filepath.IsAbs(path)||filepath.Clean(path)!=path{return flags,false}
        leaf:=filepath.Base(path)
        if !strings.HasPrefix(leaf,"go-build"){return flags,false}
        digits:=strings.TrimPrefix(leaf,"go-build")
        value,err:=strconv.ParseUint(digits,10,32)
        if err!=nil||strconv.FormatUint(value,10)!=digits{return flags,false}
        replaceStart=start+len(prefix)+len(path)-len(digits)
        replaceEnd=replaceStart+len(digits)
    }
    if replaceStart<0{return flags,false}
    return flags[:replaceStart]+"<generated-decimal-workdir>"+flags[replaceEnd:],true
}

func typedIRInitializedLibraryDiagnosticEffectiveValueEqual(key,left,right string,original,frozen map[string]string)bool{
    if left==right{return true}
    if key!="GOGCCFLAGS"||original["GOVERSION"]!="go1.26.3"||frozen["GOVERSION"]!="go1.26.3"{return false}
    a,aok:=typedIRInitializedLibraryDiagnosticGo1263Workdir(left)
    b,bok:=typedIRInitializedLibraryDiagnosticGo1263Workdir(right)
    return aok&&bok&&a==b
}

// For comparisons across independent actual probes, keep the exact map
// and distinguish a recognized generated suffix from an unchanged raw
// setting. The original GOENV is still retained in this digest.
func typedIRInitializedLibraryDiagnosticCanonicalEnvironment(raw map[string]string)([]byte,error){
    values:=make(map[string]string,len(raw))
    for k,v:=range raw{values[k]=v}
    normalized:=false
    if raw["GOVERSION"]=="go1.26.3"{
        if flags,ok:=raw["GOGCCFLAGS"];ok{
            if value,ok:=typedIRInitializedLibraryDiagnosticGo1263Workdir(flags);ok{
                values["GOGCCFLAGS"]=value
                normalized=true
            }
        }
    }
    return json.Marshal(struct{
        Values map[string]string
        Go1263GeneratedWorkdirSuffixNormalized bool
    }{values,normalized})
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
        if actual,ok:=frozen[k];!ok{return "missing_effective_key"}else if !typedIRInitializedLibraryDiagnosticEffectiveValueEqual(k,original[k],actual,original,frozen){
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

// A missing config is only observed as absent when the nearest existing
// ancestor is a canonical physical directory. A dangling or alias
// ancestor is not evidence of an absent regular config.
func typedIRInitializedLibraryDiagnosticMissingGOENV(path string)(string,os.FileInfo,error){
    if !filepath.IsAbs(path)||filepath.Clean(path)!=path{return "",nil,fmt.Errorf("unproved missing diagnostic GOENV path")}
    for current:=path;;current=filepath.Dir(current){
        info,err:=os.Lstat(current)
        if err==nil{
            resolved,e:=filepath.EvalSymlinks(current)
            if current==path||e!=nil||resolved!=current||!info.IsDir(){
                return "",nil,fmt.Errorf("unproved missing diagnostic GOENV ancestor")
            }
            return current,info,nil
        }
        if !os.IsNotExist(err)||filepath.Dir(current)==current{return "",nil,fmt.Errorf("unproved missing diagnostic GOENV ancestor")}
    }
}

func typedIRInitializedLibraryDiagnosticRegularGOENV(path string,expected os.FileInfo)bool{
    resolved,err:=filepath.EvalSymlinks(path)
    if err!=nil||resolved!=path{return false}
    current,err:=os.Lstat(path)
    return err==nil&&current.Mode().IsRegular()&&os.SameFile(expected,current)&&current.Size()==expected.Size()&&current.ModTime().Equal(expected.ModTime())
}

// Ordinary diagnostics can observe a final GOENV symlink when its
// parent and resolved regular target are canonical and their identities
// remain unchanged. The existing external/manual freezer's stricter
// path contract is never relaxed; it receives the actual regular target
// only after this diagnostic-specific proof.
func typedIRInitializedLibraryDiagnosticFreezeGOENV(probe *exec.Cmd,actual typedIRGoEnvironment)(string,func()error,error){
    original:=actual.GOENV
    if original==""{return typedIRFreezeGoEnvironmentFile(probe,actual)}
    if !filepath.IsAbs(original)||filepath.Clean(original)!=original{return "",nil,fmt.Errorf("unproved noncanonical ordinary diagnostic GOENV path")}
    link,err:=os.Lstat(original)
    if os.IsNotExist(err){
        ancestor,identity,e:=typedIRInitializedLibraryDiagnosticMissingGOENV(original)
        if e!=nil{return "",nil,e}
        stable:=func()bool{
            current,now,e:=typedIRInitializedLibraryDiagnosticMissingGOENV(original)
            return e==nil&&current==ancestor&&os.SameFile(identity,now)
        }
        if !stable(){return "",nil,fmt.Errorf("missing diagnostic GOENV changed before snapshot")}
        private,release,e:=typedIRFreezeGoEnvironmentFile(probe,actual)
        if e!=nil{return "",nil,e}
        if private!="off"||!stable(){_ = release();return "",nil,fmt.Errorf("missing diagnostic GOENV changed during snapshot")}
        return private,func()error{
            unchanged:=stable()
            err:=release()
            if !unchanged{return fmt.Errorf("missing diagnostic GOENV changed around selection")}
            return err
        },nil
    }
    if err!=nil{return "",nil,fmt.Errorf("could not inspect ordinary diagnostic GOENV")}
    if link.Mode()&os.ModeSymlink==0{
        if !typedIRInitializedLibraryDiagnosticRegularGOENV(original,link){return "",nil,fmt.Errorf("unproved ordinary diagnostic GOENV regular file")}
        private,release,e:=typedIRFreezeGoEnvironmentFile(probe,actual)
        if e!=nil{return "",nil,e}
        if private=="off"||!typedIRInitializedLibraryDiagnosticRegularGOENV(original,link){_ = release();return "",nil,fmt.Errorf("ordinary diagnostic GOENV changed during snapshot")}
        return private,func()error{
            unchanged:=typedIRInitializedLibraryDiagnosticRegularGOENV(original,link)
            err:=release()
            if !unchanged{return fmt.Errorf("ordinary diagnostic GOENV identity changed around selection")}
            return err
        },nil
    }
    parent:=filepath.Dir(original)
    physicalParent,err:=filepath.EvalSymlinks(parent)
    if err!=nil||physicalParent!=parent{return "",nil,fmt.Errorf("unproved ordinary diagnostic GOENV symlink parent")}
    linkText,err:=os.Readlink(original)
    if err!=nil{return "",nil,fmt.Errorf("unproved ordinary diagnostic GOENV symlink")}
    resolved,err:=filepath.EvalSymlinks(original)
    if err!=nil||resolved==original||!filepath.IsAbs(resolved)||filepath.Clean(resolved)!=resolved{
        return "",nil,fmt.Errorf("unproved ordinary diagnostic GOENV resolved target")
    }
    target,err:=os.Lstat(resolved)
    if err!=nil||!target.Mode().IsRegular(){return "",nil,fmt.Errorf("unproved ordinary diagnostic GOENV regular target")}
    stable:=func()bool{
        nowParent,e:=filepath.EvalSymlinks(parent)
        if e!=nil||nowParent!=parent{return false}
        nowLink,e:=os.Lstat(original)
        if e!=nil||nowLink.Mode()&os.ModeSymlink==0||!os.SameFile(link,nowLink)||link.Size()!=nowLink.Size()||!link.ModTime().Equal(nowLink.ModTime()){return false}
        nowText,e:=os.Readlink(original)
        if e!=nil||nowText!=linkText{return false}
        nowResolved,e:=filepath.EvalSymlinks(original)
        if e!=nil||nowResolved!=resolved{return false}
        nowTarget,e:=os.Lstat(resolved)
        return e==nil&&nowTarget.Mode().IsRegular()&&os.SameFile(target,nowTarget)&&target.Size()==nowTarget.Size()&&target.ModTime().Equal(nowTarget.ModTime())
    }
    if !stable(){return "",nil,fmt.Errorf("ordinary diagnostic GOENV identity changed before snapshot")}
    regular:=actual
    regular.GOENV=resolved
    private,release,err:=typedIRFreezeGoEnvironmentFile(probe,regular)
    if err!=nil{return "",nil,err}
    if !stable(){_ = release();return "",nil,fmt.Errorf("ordinary diagnostic GOENV identity changed during snapshot")}
    return private,func()error{
        unchanged:=stable()
        err:=release()
        if !unchanged{return fmt.Errorf("ordinary diagnostic GOENV identity changed around selection")}
        return err
    },nil
}

// The actual list command is constructed by the ordinary launcher.
// A private GOENV snapshot is comparison evidence for go env only;
// it must never replace the original list command, its bytes or error.
// If evidence cannot be established before launch, the caller runs the
// same ordinary list command unchanged. Once launched, it is not repeated.
func typedIRInitializedLibraryDiagnosticList(probe *exec.Cmd,actual typedIRGoEnvironment,list *exec.Cmd,receipt *typedIRInitializedLibraryDiagnosticProfile)(raw []byte,err error,launched bool){
    if receipt==nil{return nil,nil,false}
    *receipt=typedIRInitializedLibraryDiagnosticProfile{unavailableStage:"missing_launcher"}
    if probe==nil||list==nil{return nil,nil,false}
    // Arbitrary effective Go flags can select external tool hooks. The
    // ordinary list is still authoritative; do not issue a comparative
    // receipt without a closed ordinary launcher profile.
    if actual.GOFLAGS!=""{receipt.unavailableStage="unproved_effective_GOFLAGS";return nil,nil,false}
    receipt.unavailableStage="ordinary_list_launcher"
    if probe.Path!=list.Path||probe.Dir!=list.Dir||len(list.Args)<2||list.Args[1]!="list"{return nil,nil,false}
    var expected []string
    for _,v:=range probe.Env{if !strings.HasPrefix(v,"GOFLAGS="){expected=append(expected,v)}}
    expected=append(expected,"GOFLAGS= ")
    if len(expected)!=len(list.Env){return nil,nil,false}
    for i,v:=range expected{if v!=list.Env[i]{return nil,nil,false}}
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
    private,release,e:=typedIRInitializedLibraryDiagnosticFreezeGOENV(probe,actual)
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
    receipt.unavailableStage="actual_ordinary_list"
    raw,err=typedIRGoCommandOutput(list,"list")
    if err!=nil{return raw,err,true}
    receipt.unavailableStage="read_original_effective_env_after"
    ordinaryAfter,e:=typedIRInitializedLibraryDiagnosticEffectiveEnv(typedIRFrozenGoCommand(probe,probe.Env,"env","-json"))
    if e!=nil{return raw,nil,true}
    if difference:=typedIRInitializedLibraryDiagnosticFrozenDifference(original,ordinaryAfter,envFile);difference!=""{
        receipt.unavailableStage="ordinary_after_"+difference
        return raw,nil,true
    }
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
    canonical,e:=typedIRInitializedLibraryDiagnosticCanonicalEnvironment(original)
    if e!=nil{return raw,nil,true}
    *receipt=typedIRInitializedLibraryDiagnosticProfile{goExecutable:executable,executableSHA256:executableSHA,environmentSHA256:typedIRManualDigest(canonical),selectionSHA256:selection}
    return raw,nil,true
}
