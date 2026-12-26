package compiler

import (
    "bytes"
    "encoding/json"
    "go/token"
    "go/types"
    "io/fs"
    "os"
    "os/exec"
    "path/filepath"
    "reflect"
    "slices"
    "strings"
    "testing"
)

func TestTypedIRManualDirectDependencyResolvedSignatureAliasRegeneration(t *testing.T){
    root,err:=filepath.EvalSymlinks(t.TempDir())
    if err!=nil||!filepath.IsAbs(root){t.Fatal("could not establish private physical source root",err)}
    raw,err:=typedIRGoOutput(root,"env","-json","GOVERSION","GOOS","GOARCH","GOFLAGS","GOEXPERIMENT")
    var env typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&env)!=nil||env.GOVERSION!="go1.26.3"||env.GOOS!="linux"||env.GOARCH!="amd64"||
        env.GOFLAGS!=""||env.GOEXPERIMENT!=""{t.Skip("ordinary manual resolved signature observation requires pinned source profile")}
    source:=filepath.Join(root,"source")
    const module="example.test/manualaliasobservation"
    const prefix="go.func/v1:"+module+"/ledger#"
    const owner=`package ledger
func Normalize(value int64)int64{
    helper()
    nested()
    nominalA()
    nominalB()
    unknown(nil)
    return value+7
}
`
    const helpers=`package ledger
func helper() Count{return 1}
func nested() map[string][]Count{return nil}
func nominalA() A{return 0}
func nominalB() B{return 0}
func unknown(value interface{ Check() }){}
`
    const aliases=`package ledger
type Count = int32
type A int32
type B int32
`
    const hand=`pub(super) fn invoke(value: super::Arg0) -> super::Result0 { value.wrapping_add(7) }
`
    files:=map[string]string{
        "go.mod":"module "+module+"\n\ngo 1.23\n",
        "cmd/demo/main.go":"package main\nimport \""+module+"/ledger\"\nfunc main(){println(ledger.Normalize(3))}\n",
        "ledger/owner.go":owner,
        "ledger/helpers.go":helpers,
        "ledger/types.go":aliases,
        "manual/normalize.rs":hand,
        "manual/adapters.json":`{"schema":"go2rust-manual-adapters/v1","adapters":[
          {"package":"`+module+`/ledger","go_file":"ledger/owner.go","go_sha256":"`+typedIRManualDigest([]byte(owner))+`",
           "function":"Normalize","rust_file":"normalize.rs","rust_sha256":"`+typedIRManualDigest([]byte(hand))+`","args":["value"]}]}`,
    }
    write:=func(rel,body string){
        path:=filepath.Join(source,filepath.FromSlash(rel))
        if err:=os.MkdirAll(filepath.Dir(path),0700);err!=nil{t.Fatal(err)}
        if err:=os.WriteFile(path,[]byte(body),0600);err!=nil{t.Fatal(err)}
    }
    for rel,body:=range files{write(rel,body)}
    binary,err:=os.Executable();if err!=nil{t.Fatal(err)}
    run:=func(out,previous string){
        args:=[]string{"-test.run=^TestTypedIRManualDirectDependencyReviewCLIChild$","--","translate",
            "--source",source,"--package","./cmd/demo","--backend","typed-ir","--tests","omit","--postprocess","none",
            "--out",out,"--manual-adapters","manual/adapters.json","--manual-maintain","--manual-dependency-review"}
        if previous!=""{args=append(args,"--manual-previous",previous)}
        cmd:=exec.Command(binary,args...)
        cmd.Env=append(os.Environ(),"RG_MANUAL_DIRECT_DEPENDENCY_REVIEW_CHILD=1","GOENV=off","GOWORK=off","GOFLAGS=",
            "GOEXPERIMENT=","GOOS=linux","GOARCH=amd64","GOAMD64=v1","CGO_ENABLED=0","GOTOOLCHAIN=local",
            "GOTELEMETRY=off","GODEBUG=","GOFIPS140=off","GOCACHEPROG=","GOPROXY=off","GONOPROXY=none","GOSUMDB=off","GOVCS=*:off")
        var stderr bytes.Buffer
        cmd.Stderr=&stderr
        if err:=cmd.Run();err!=nil{t.Fatal("actual ordinary alias source regeneration",err,stderr.String())}
    }
    read:=func(dir,name string)[]byte{raw,e:=os.ReadFile(filepath.Join(dir,name));if e!=nil{t.Fatal(e)};return raw}
    census:=func(dir string)map[string]string{
        found:=map[string]string{}
        err:=filepath.WalkDir(dir,func(path string,d fs.DirEntry,e error)error{
            if e!=nil{return e}
            if d.IsDir(){return nil}
            if !d.Type().IsRegular(){t.Fatal("unexpected nonregular output",path)}
            rel,e:=filepath.Rel(dir,path);if e!=nil{return e}
            raw,e:=os.ReadFile(path);if e!=nil{return e}
            found[filepath.ToSlash(rel)]=typedIRManualDigest(raw)
            return nil
        })
        if err!=nil{t.Fatal(err)}
        return found
    }
    reportFor:=func(dir string)(typedIRManualDirectDependencyReport,*typedIRManualMaintenanceReport,map[string]typedIRManualDependencySource){
        var report typedIRManualDirectDependencyReport
        if err:=json.Unmarshal(read(dir,typedIRManualDirectDependencyReviewPath),&report);err!=nil||
            report.Schema!="go2rust-manual-direct-dependencies/v2"||len(report.Owners)!=1||
            report.Owners[0].OwnerID!=prefix+"Normalize"||report.ManualAuthorityGranted||report.BehavioralQualification{
            t.Fatal("different actual resolved-signature review",err)
        }
        r:=report.Owners[0]
        if len(r.UnknownSites)!=1||r.UnknownSites[0].Kind!="unproved_resolved_signature"{t.Fatal("unproved signature was not explicit")}
        targets:=map[string]typedIRManualDependencySource{}
        for _,d:=range r.Direct{
            if !typedIRManualCanonicalDigest(d.Source.ResolvedSignatureSHA256)||len(d.Sites)!=1{t.Fatal("missing exact resolved signature evidence",d.Source.ID)}
            targets[d.Source.ID]=d.Source
        }
        if len(targets)!=4||targets[prefix+"nominalA"].ResolvedSignatureSHA256==targets[prefix+"nominalB"].ResolvedSignatureSHA256{
            t.Fatal("distinct nominal source signature identity or source target census lost")
        }
        prior,err:=typedIRMaintenanceDecode(read(dir,typedIRManualMaintenancePath))
        if err!=nil||prior.Schema!="go2rust-manual-maintenance/v1"{t.Fatal("different ordinary manual maintenance schema",err)}
        for _,row:=range prior.Declarations{
            if _,ok:=targets[row.ID];ok{t.Fatal("source-only signature control became a maintained dependency row",row.ID)}
        }
        return report,prior,targets
    }
    firstDir:=filepath.Join(root,"first")
    run(firstDir,"")
    first,prior,left:=reportFor(firstDir)
    firstRaw:=read(firstDir,typedIRManualDirectDependencyReviewPath)
    if _,ok:=typedIRManualDependencyReadPrevious(firstRaw,prior);!ok{t.Fatal("actual v2 resolved prior evidence refused")}
    // A v1 or missing-digest prior observation has no canonical signature
    // evidence; the decoder must not interpret it as unchanged.
    for _,legacy:=range []bool{true,false}{
        var old map[string]any
        if err=json.Unmarshal(firstRaw,&old);err!=nil{t.Fatal(err)}
        if legacy{old["schema"]="go2rust-manual-direct-dependencies/v1"}
        owners:=old["owners"].([]any)
        direct:=owners[0].(map[string]any)["direct"].([]any)
        delete(direct[0].(map[string]any)["source"].(map[string]any),"resolved_signature_sha256")
        altered,e:=json.Marshal(old);if e!=nil{t.Fatal(e)}
        if _,ok:=typedIRManualDependencyReadPrevious(altered,prior);ok{t.Fatal("missing canonical signature evidence was accepted")}
    }
    firstCensus:=census(firstDir)
    files["ledger/types.go"]=strings.Replace(aliases,"Count = int32","Count = int64",1)
    write("ledger/types.go",files["ledger/types.go"])
    secondDir:=filepath.Join(root,"second")
    run(secondDir,firstDir)
    second,_,right:=reportFor(secondDir)
    if second.PreviousObservation!="verified_previous_observations"||second.Owners[0].Comparison!="compared_direct_observations"||
        first.Owners[0].OwnerBodySHA256!=second.Owners[0].OwnerBodySHA256||first.ManualManifestSHA256!=second.ManualManifestSHA256{
        t.Fatal("alias-only regeneration changed actual owner binding or previous evidence")
    }
    for _,name:=range []string{"helper","nested"}{
        a,b:=left[prefix+name],right[prefix+name]
        if a.ID==""||b.ID!=a.ID||a.ResolvedSignatureSHA256==b.ResolvedSignatureSHA256{t.Fatal("alias target change missing in canonical checked signature",name)}
        a.ResolvedSignatureSHA256=b.ResolvedSignatureSHA256
        if a!=b{t.Fatal("fixture changed checked source display/file/declaration/body outside the resolved signature",name)}
    }
    for _,name:=range []string{"nominalA","nominalB"}{if left[prefix+name]!=right[prefix+name]{t.Fatal("unchanged nominal signature spuriously changed",name)}}
    changes:=second.Owners[0].Changes
    if len(changes)!=2||changes[0].ID!=prefix+"helper"||changes[1].ID!=prefix+"nested"{t.Fatal("different actual alias-only source change set",changes)}
    for _,change:=range changes{
        if change.Status!="changed_direct_declaration"||!slices.Equal(change.ChangedFields,[]string{"resolved_signature_sha256"}){
            t.Fatal("different actual resolved-signature change label",change)
        }
    }
    if !reflect.DeepEqual(firstCensus,census(firstDir)){t.Fatal("prior owned generation changed")}
    for rel,body:=range files{
        got,e:=os.ReadFile(filepath.Join(source,filepath.FromSlash(rel)))
        if e!=nil||string(got)!=body{t.Fatal("source or hand asset changed",rel,e)}
    }
}

func TestTypedIRManualDirectDependencyResolvedSignatureBounds(t *testing.T){
    signature:=func(value types.Type)*types.Signature{
        params:=types.NewTuple(types.NewVar(token.NoPos,nil,"value",value))
        return types.NewSignatureType(nil,nil,nil,params,nil,false)
    }
    var small types.Type=types.Typ[types.Int32]
    for i:=0;i<4;i++{
        small=types.NewStruct([]*types.Var{
            types.NewField(token.NoPos,nil,"Left",small,false),
            types.NewField(token.NoPos,nil,"Right",small,false),
        },nil)
    }
    first,err:=typedIRManualDependencyResolvedSignatureSHA(signature(small))
    second,e:=typedIRManualDependencyResolvedSignatureSHA(signature(small))
    if err!=nil||e!=nil||first!=second||!typedIRManualCanonicalDigest(first){t.Fatal("small shared checked type shape not canonical",err,e)}
    var deep types.Type=types.Typ[types.Int32]
    for i:=0;i<=typedIRManualDependencySignatureDepth;i++{deep=types.NewPointer(deep)}
    if digest,err:=typedIRManualDependencyResolvedSignatureSHA(signature(deep));err==nil||digest!=""{
        t.Fatal("deep shape was not refused without partial signature evidence")
    }
    var dag types.Type=types.Typ[types.Int32]
    for i:=0;i<16;i++{
        dag=types.NewStruct([]*types.Var{
            types.NewField(token.NoPos,nil,"Left",dag,false),
            types.NewField(token.NoPos,nil,"Right",dag,false),
        },nil)
    }
    if digest,err:=typedIRManualDependencyResolvedSignatureSHA(signature(dag));err==nil||digest!=""{
        t.Fatal("repeated structural type DAG was not refused without partial signature evidence")
    }
}
