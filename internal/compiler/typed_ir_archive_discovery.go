package compiler

// Explicit expanded ordinary archive discovery has an early bounded
// metadata-only transaction. Ordinary/default and other source profiles
// use their existing selection path. The early observation grants no
// archive/source/provider authority; normal full export/source checks
// still run after the exact count and identity gates.

import (
    "bytes"
    "context"
    "encoding/json"
    "errors"
    "fmt"
    "io"
    "os"
    "os/exec"
    "reflect"
    "slices"
    "sort"
    "strings"
    "time"
)

const (
    typedIRArchiveDiscoveryStdoutMax = 32 << 20
    typedIRArchiveDiscoveryStderrMax = 256 << 10
    typedIRArchiveDiscoveryMetadataTime = 2*time.Minute
    typedIRArchiveDiscoveryExportTime = 5*time.Minute
)

type typedIRArchiveDiscoveryBuffer struct {
    body bytes.Buffer
    limit int
    exceeded bool
    cancel context.CancelFunc
}
func(b *typedIRArchiveDiscoveryBuffer)Write(p []byte)(int,error){
    left:=b.limit-b.body.Len()
    if len(p)>left{
        if !b.exceeded{b.exceeded=true;if b.cancel!=nil{b.cancel()}}
        if left>0{_,_=b.body.Write(p[:left])}
        return max(left,0),fmt.Errorf("expanded archive discovery output exceeds bound")
    }
    return b.body.Write(p)
}

// Decode the same actual Go list rows while the bounded stream is read.
// Never accumulate a 513th row, and terminate the owning driver on any
// early refusal. Capture exact bounded stdout for later ordinary analysis.
func typedIRArchiveDiscoveryDecode(r io.Reader)([]typedIRSelectedListPackage,error){
    dec:=json.NewDecoder(r)
    rows:=[]typedIRSelectedListPackage{}
    for {
        var row typedIRSelectedListPackage
        if err:=dec.Decode(&row);err==io.EOF{break}else if err!=nil{return nil,err}
        if len(rows)==512{return nil,fmt.Errorf("archived ordinary Go package inventory exceeds bound")}
        rows=append(rows,row)
    }
    return rows,nil
}
func typedIRArchiveDiscoveryList(template *exec.Cmd,timeout time.Duration,stdoutMax,stderrMax int)([]byte,[]typedIRSelectedListPackage,error){
    if template==nil||template.Path==""||len(template.Args)==0||timeout<=0||stdoutMax<=0||stderrMax<=0{
        return nil,nil,fmt.Errorf("different bounded expanded archive discovery command")
    }
    ctx,cancel:=context.WithTimeout(context.Background(),timeout);defer cancel()
    cmd:=exec.CommandContext(ctx,template.Path,template.Args[1:]...)
    cmd.Args=slices.Clone(template.Args);cmd.Env=slices.Clone(template.Env);cmd.Dir=template.Dir
    cmd.WaitDelay=2*time.Second
    terminate,err:=typedIRArchiveDiscoveryOwnProcessGroup(cmd);if err!=nil{return nil,nil,err}
    var stdout,stderr typedIRArchiveDiscoveryBuffer
    stdout.limit=stdoutMax;stderr.limit=stderrMax
    stdout.cancel=cancel;stderr.cancel=cancel
    cmd.Stderr=&stderr
    pipe,err:=cmd.StdoutPipe();if err!=nil{return nil,nil,err}
    defer pipe.Close()
    if err=cmd.Start();err!=nil{return nil,nil,err}
    // A descendant retaining the stdout pipe must not keep a timed-out
    // decoder waiting after the owning Go driver has been cancelled.
    stop:=context.AfterFunc(ctx,func(){_=terminate();_=pipe.Close()});defer stop()
    rows,decodeErr:=typedIRArchiveDiscoveryDecode(io.TeeReader(pipe,&stdout))
    if decodeErr!=nil{cancel();_=pipe.Close()}
    waitErr:=cmd.Wait()
    // The Go driver can exit before a child releases a copy pipe.
    // WaitDelay then bounds draining, but may stop the command context
    // watcher. Keep our owned group termination independent of it.
    if waitErr!=nil||decodeErr!=nil||ctx.Err()!=nil{
        if err=terminate();err!=nil&&!errors.Is(err,os.ErrProcessDone){return nil,nil,fmt.Errorf("could not terminate owned expanded archive discovery group: %w",err)}
    }
    if stdout.exceeded{return nil,nil,fmt.Errorf("expanded archive discovery stdout exceeds bound")}
    if stderr.exceeded{return nil,nil,fmt.Errorf("expanded archive discovery stderr exceeds bound")}
    if ctx.Err()==context.DeadlineExceeded{return nil,nil,fmt.Errorf("expanded archive discovery deadline exceeded")}
    if decodeErr!=nil{return nil,nil,decodeErr}
    if waitErr!=nil{
        if errors.Is(waitErr,exec.ErrWaitDelay){return nil,nil,fmt.Errorf("expanded archive discovery output drain exceeds bound")}
        if _,ok:=waitErr.(*exec.ExitError);ok{return nil,nil,fmt.Errorf("go list: %s",strings.TrimSpace(stderr.body.String()))}
        return nil,nil,waitErr
    }
    return stdout.body.Bytes(),rows,nil
}
func typedIRArchiveMetadataListArgs(args []string)([]string,error){
    out:=[]string{}
    export,compiled:=0,0
    if len(args)==0||args[0]!="list"{return nil,fmt.Errorf("different expanded archive list metadata command")}
    for _,arg:=range args{
        switch arg{
        case "-export":export++
        case "-compiled":compiled++
        case "-test":return nil,fmt.Errorf("different expanded archive selected test profile")
        default:out=append(out,arg)
        }
    }
    if export!=1||compiled!=1{return nil,fmt.Errorf("different expanded archive list metadata command")}
    return out,nil
}

func typedIRArchiveMetadataCounts(profile typedIRGoEnvironment,rows []typedIRSelectedListPackage,limit typedIRArchiveModuleLimit)error{
    if limit==0{return fmt.Errorf("missing explicit expanded archive discovery profile")}
    if _,err:=limit.effective();err!=nil{return err}
    if len(rows)>512{return fmt.Errorf("archived ordinary Go package inventory exceeds bound")}
    seen:=map[string]bool{}
    groups:=map[string]typedIRArchivedModulePin{}
    mainCount,external:=0,0
    for _,row:=range rows{
        if row.ImportPath==""||seen[row.ImportPath]||row.ForTest!=""||row.Standard!=row.Goroot{
            return fmt.Errorf("invalid original selected source graph row")
        }
        seen[row.ImportPath]=true
        if !row.DepOnly{
            if row.Name!="main"||row.Module==nil||!row.Module.Main||row.Module.Replace!=nil{return fmt.Errorf("expected one actual selected main command")}
            mainCount++
        }
        if row.Standard{continue}
        m:=row.Module
        if m==nil||m.Path==""||m.Replace!=nil||len(row.ImportMap)!=0{return fmt.Errorf("invalid original selected source graph row")}
        if m.Main{continue}
        old,ok:=groups[m.Path]
        if ok&&(old.Version!=m.Version||old.Sum!=m.Sum||old.GoModSum!=m.GoModSum||old.Language!=m.GoVersion){
            return fmt.Errorf("different archived ordinary versions of the same module: %s",m.Path)
        }
        if !ok{old=typedIRArchivedModulePin{Path:m.Path,Version:m.Version,Sum:m.Sum,GoModSum:m.GoModSum,Language:m.GoVersion}}
        old.Packages=append(old.Packages,row.ImportPath);groups[m.Path]=old;external++
    }
    if mainCount!=1{return fmt.Errorf("missing actual selected main command")}
    if len(groups)==0{return fmt.Errorf("expanded archive source requires an actual ordinary selected external-module graph")}
    if err:=typedIRArchivedSourceAdmissionLimits(profile,len(rows),len(groups),limit);err!=nil{return err}
    owners:=make([]string,0,len(groups))
    for name:=range groups{owners=append(owners,name)}
    sort.Strings(owners)
    for _,name:=range owners{
        rowsForOwner:=len(groups[name].Packages)
        if !limit.permitsOwnerPackages(rowsForOwner){
            return fmt.Errorf("expanded archived source module %s selected package rows=%d, allowed 1..%d (selected package rows=%d; external module pins=%d)",name,rowsForOwner,limit.ownerPackageLimit(),len(rows),len(groups))
        }
    }
    if !limit.permitsExternalPackages(external){
        return fmt.Errorf("expanded archived source selected external package rows=%d, allowed 1..%d (selected package rows=%d; external module pins=%d)",external,typedIRArchiveExpandedPackageLimit,len(rows),len(groups))
    }
    return nil
}
func typedIRArchiveMetadataEqual(metadata,exported []typedIRSelectedListPackage)bool{
    if len(metadata)!=len(exported){return false}
    expected:=map[string]typedIRSelectedListPackage{}
    for _,row:=range metadata{
        if row.ImportPath==""||row.Export!=""||len(row.CompiledGoFiles)!=0{return false}
        if _,exists:=expected[row.ImportPath];exists{return false}
        row.CompiledGoFiles=nil
        expected[row.ImportPath]=row
    }
    for _,row:=range exported{
        want,ok:=expected[row.ImportPath];if !ok{return false}
        row.Export="";row.CompiledGoFiles=nil
        if !reflect.DeepEqual(want,row){return false}
        delete(expected,row.ImportPath)
    }
    return len(expected)==0
}
func typedIRArchiveExpandedMetadata(probe *exec.Cmd,env []string,listArgs []string,profile typedIRGoEnvironment,limit typedIRArchiveModuleLimit)([]byte,[]typedIRSelectedListPackage,error){
    args,err:=typedIRArchiveMetadataListArgs(listArgs);if err!=nil{return nil,nil,err}
    raw,rows,err:=typedIRArchiveDiscoveryList(typedIRFrozenGoCommand(probe,env,args...),typedIRArchiveDiscoveryMetadataTime,typedIRArchiveDiscoveryStdoutMax,typedIRArchiveDiscoveryStderrMax)
    if err!=nil{return nil,nil,err}
    if err=typedIRArchiveMetadataCounts(profile,rows,limit);err!=nil{return nil,nil,err}
    return raw,rows,nil
}
func typedIRArchiveExpandedExport(probe *exec.Cmd,env []string,listArgs []string,profile typedIRGoEnvironment,limit typedIRArchiveModuleLimit,metadata []typedIRSelectedListPackage)([]byte,[]typedIRSelectedListPackage,error){
    // Reapply the exact admission predicates to the captured prior
    // metadata before asking the trusted Go driver for export files.
    // The pre-export graph count is for stable selection inputs. A
    // concurrent source/cache edit can change what Go resolves before
    // the exact post-export comparison, which refuses any changed
    // roster. This does not freeze the filesystem or bound that race
    // by package count; subprocess time/output limits still apply.
    if err:=typedIRArchiveMetadataCounts(profile,metadata,limit);err!=nil{return nil,nil,err}
    raw,rows,err:=typedIRArchiveDiscoveryList(typedIRFrozenGoCommand(probe,env,listArgs...),typedIRArchiveDiscoveryExportTime,typedIRArchiveDiscoveryStdoutMax,typedIRArchiveDiscoveryStderrMax)
    if err!=nil{return nil,nil,err}
    if !typedIRArchiveMetadataEqual(metadata,rows){return nil,nil,fmt.Errorf("expanded archive metadata and export selection differ")}
    return raw,rows,nil
}
