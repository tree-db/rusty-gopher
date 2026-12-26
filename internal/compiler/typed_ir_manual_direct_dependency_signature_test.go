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
func unknown(value Interface){}
`
    const aliases=`package ledger
type Count = int32
type Interface = interface{ Check() }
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
    reportFor:=func(dir,wantSignatureState string)(typedIRManualDirectDependencyReport,*typedIRManualMaintenanceReport,map[string]typedIRManualDependencySource){
        var report typedIRManualDirectDependencyReport
        if err:=json.Unmarshal(read(dir,typedIRManualDirectDependencyReviewPath),&report);err!=nil||
            report.Schema!="go2rust-manual-direct-dependencies/v3"||len(report.Owners)!=1||
            report.Owners[0].OwnerID!=prefix+"Normalize"||report.ManualAuthorityGranted||report.BehavioralQualification{
            t.Fatal("different actual resolved-signature review",err)
        }
        r:=report.Owners[0]
        if len(r.UnknownSites)!=0{t.Fatal("known source target was lost as an unknown call")}
        targets:=map[string]typedIRManualDependencySource{}
        for _,d:=range r.Direct{
            if !typedIRManualDependencyValidSource(d.Source)||len(d.Sites)!=1{t.Fatal("missing exact checked direct source evidence",d.Source.ID)}
            if d.Source.ID==prefix+"unknown"{
                if d.Source.ResolvedSignatureState!=wantSignatureState{t.Fatal("wrong explicit signature availability",d.Source)}
            }else if d.Source.ResolvedSignatureState!="available"{t.Fatal("missing expected resolved signature evidence",d.Source.ID)}
            targets[d.Source.ID]=d.Source
        }
        if len(targets)!=5||targets[prefix+"unknown"].ID==""||targets[prefix+"nominalA"].ResolvedSignatureSHA256==targets[prefix+"nominalB"].ResolvedSignatureSHA256{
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
    first,prior,left:=reportFor(firstDir,"unavailable")
    firstRaw:=read(firstDir,typedIRManualDirectDependencyReviewPath)
    firstLedger:=read(firstDir,typedIRProjectOwnershipPath)
    if _,ok:=typedIRManualDependencyReadPrevious(firstRaw,prior,firstLedger);!ok{t.Fatal("actual v3 prior evidence refused")}
    // Older schemas do not establish the v3 explicit evidence state.
    for _,legacy:=range []string{"go2rust-manual-direct-dependencies/v1","go2rust-manual-direct-dependencies/v2"}{
        var old map[string]any
        if err=json.Unmarshal(firstRaw,&old);err!=nil{t.Fatal(err)}
        old["schema"]=legacy
        altered,e:=json.Marshal(old);if e!=nil{t.Fatal(e)}
        if _,ok:=typedIRManualDependencyReadPrevious(altered,prior,firstLedger);ok{t.Fatal("legacy signature evidence was accepted")}
    }
    // Explicit unavailable is a legitimate direct observation. Omitted
    // or null evidence, and contradictory digest/state combinations are
    // malformed rather than another spelling for unavailable.
    for _,field:=range []string{"resolved_signature_state","resolved_signature_sha256"}{
        for _,omit:=range []bool{true,false}{
            var doc map[string]any
            if err=json.Unmarshal(firstRaw,&doc);err!=nil{t.Fatal(err)}
            direct:=doc["owners"].([]any)[0].(map[string]any)["direct"].([]any)
            var record map[string]any
            for _,row:=range direct{
                source:=row.(map[string]any)["source"].(map[string]any)
                if source["id"]==prefix+"unknown"{record=source}
            }
            if record==nil{t.Fatal("missing actual unavailable direct source record")}
            if omit{delete(record,field)}else{record[field]=nil}
            altered,e:=json.Marshal(doc);if e!=nil{t.Fatal(e)}
            if _,ok:=typedIRManualDependencyReadPrevious(altered,prior,firstLedger);ok{t.Fatal("missing/null required signature observation accepted",field,omit)}
        }
    }
    for _,alter:=range []func(*typedIRManualDependencySource){
        func(s *typedIRManualDependencySource){s.ResolvedSignatureState="available"},
        func(s *typedIRManualDependencySource){s.ResolvedSignatureSHA256=strings.Repeat("f",64)},
    }{
        var adverse typedIRManualDirectDependencyReport
        if err=json.Unmarshal(firstRaw,&adverse);err!=nil{t.Fatal(err)}
        for i:=range adverse.Owners[0].Direct{
            row:=&adverse.Owners[0].Direct[i].Source
            if row.ID==prefix+"unknown"{alter(row)}
        }
        altered,e:=json.Marshal(adverse);if e!=nil{t.Fatal(e)}
        if _,ok:=typedIRManualDependencyReadPrevious(altered,prior,firstLedger);ok{t.Fatal("contradictory signature availability accepted")}
    }
    firstCensus:=census(firstDir)
    files["ledger/types.go"]=strings.Replace(aliases,"Count = int32","Count = int64",1)
    write("ledger/types.go",files["ledger/types.go"])
    secondDir:=filepath.Join(root,"second")
    run(secondDir,firstDir)
    second,_,right:=reportFor(secondDir,"unavailable")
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
    secondCensus:=census(secondDir)
    // Keep the signature unavailable and edit only its known checked
    // helper body. It remains a direct target; body evidence still changes.
    files["ledger/helpers.go"]=strings.Replace(helpers,"func unknown(value Interface){}","func unknown(value Interface){_ = value}",1)
    write("ledger/helpers.go",files["ledger/helpers.go"])
    thirdDir:=filepath.Join(root,"third")
    run(thirdDir,secondDir)
    third,_,afterBody:=reportFor(thirdDir,"unavailable")
    changes=third.Owners[0].Changes
    if len(changes)!=1||changes[0].ID!=prefix+"unknown"||changes[0].Status!="changed_direct_declaration"||
        !slices.Equal(changes[0].ChangedFields,[]string{"declaration_sha256","body_sha256"})||
        right[prefix+"unknown"].BodySHA256==afterBody[prefix+"unknown"].BodySHA256{
        t.Fatal("known direct helper body change lost when signature unavailable",changes)
    }
    thirdCensus:=census(thirdDir)
    // Change only the separate alias target from unproved anonymous
    // interface methods to an admitted empty interface. The same direct
    // helper's signature evidence becomes available, not added/removed.
    files["ledger/types.go"]=strings.Replace(files["ledger/types.go"],"Interface = interface{ Check() }","Interface = any",1)
    write("ledger/types.go",files["ledger/types.go"])
    fourthDir:=filepath.Join(root,"fourth")
    run(fourthDir,thirdDir)
    fourth,_,afterAvailability:=reportFor(fourthDir,"available")
    changes=fourth.Owners[0].Changes
    if len(changes)!=1||changes[0].ID!=prefix+"unknown"||changes[0].Status!="changed_direct_declaration"||
        !slices.Equal(changes[0].ChangedFields,[]string{"resolved_signature_state"}){
        t.Fatal("signature-evidence availability transition was not distinguished",changes)
    }
    // A previous change label cannot claim both a transition in
    // evidence availability and an observed resolved digest difference.
    // A digest-change label also requires an available current digest.
    for _,dir:=range []string{thirdDir,fourthDir}{
        var altered typedIRManualDirectDependencyReport
        if err=json.Unmarshal(read(dir,typedIRManualDirectDependencyReviewPath),&altered);err!=nil{t.Fatal(err)}
        altered.Owners[0].Changes[0].ChangedFields=append(altered.Owners[0].Changes[0].ChangedFields,"resolved_signature_sha256")
        maintenance,e:=typedIRMaintenanceDecode(read(dir,typedIRManualMaintenancePath));if e!=nil{t.Fatal(e)}
        bad,e:=json.Marshal(altered);if e!=nil{t.Fatal(e)}
        if _,ok:=typedIRManualDependencyReadPrevious(bad,maintenance,read(dir,typedIRProjectOwnershipPath));ok{
            t.Fatal("contradictory prior signature change label accepted")
        }
    }
    old,newSource:=afterBody[prefix+"unknown"],afterAvailability[prefix+"unknown"]
    old.ResolvedSignatureState=newSource.ResolvedSignatureState
    old.ResolvedSignatureSHA256=newSource.ResolvedSignatureSHA256
    if old!=newSource{t.Fatal("fixture changed direct helper body/display outside availability")}
    if !reflect.DeepEqual(firstCensus,census(firstDir))||!reflect.DeepEqual(secondCensus,census(secondDir))||!reflect.DeepEqual(thirdCensus,census(thirdDir)){
        t.Fatal("prior owned generation changed")
    }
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

func TestTypedIRManualDirectDependencyResolvedSignaturePayloadBounds(t *testing.T){
    const repeats=64
    repeated:=func(tag string)*types.Signature{
        shared:=types.NewStruct([]*types.Var{
            types.NewField(token.NoPos,nil,"Tagged",types.Typ[types.Int32],false),
        },[]string{tag})
        params:=make([]*types.Var,repeats)
        for i:=range params{params[i]=types.NewVar(token.NoPos,nil,"",shared)}
        return types.NewSignatureType(nil,nil,nil,types.NewTuple(params...),nil,false)
    }
    // This shape uses only 129 expanded type nodes, depth at most 3.
    // The conservative payload boundary counts an outer+signature 256,
    // two nodes, one field frame, six escaped field-name bytes per
    // input byte, and twice the tag length for each shared occurrence.
    const limitTag=(typedIRManualDependencySignaturePayload-256-repeats*(2*128+64+6*len("Tagged")))/(2*repeats)
    if 1+2*repeats>=typedIRManualDependencySignatureNodes||limitTag<=0{t.Fatal("invalid independent payload control")}
    tag:=strings.Repeat("x",limitTag)
    digest,err:=typedIRManualDependencyResolvedSignatureSHA(repeated(tag))
    if err!=nil||!typedIRManualCanonicalDigest(digest){t.Fatal("exact conservative payload boundary refused",err)}
    // Verify byte identity of the established canonical encoding rather
    // than merely comparing two invocations of the changed encoder.
    shape:=[]any{"struct",[]any{[]any{"Tagged","",false,[]byte(tag),[]any{"basic","int32"}}}}
    values:=make([]any,repeats)
    for i:=range values{values[i]=shape}
    raw,e:=json.Marshal([]any{"go2rust.direct-dependency-resolved-signature/v1",[]any{"signature",false,values,[]any{}}})
    if e!=nil||digest!=typedIRManualDigest(raw){t.Fatal("accepted canonical digest changed",e)}
    if digest,err=typedIRManualDependencyResolvedSignatureSHA(repeated(tag+"x"));err==nil||digest!=""{
        t.Fatal("shared tags exceeding cumulative payload budget were not refused without partial evidence")
    }
    // Independently cover the variable-length field and nominal package
    // identity strings; each is shallow and under the node budget.
    huge:=strings.Repeat("X",typedIRManualDependencySignaturePayload/6+1)
    pkg:=types.NewPackage("example.test/"+huge,"ordinary")
    obj:=types.NewTypeName(token.NoPos,pkg,"Nominal",nil)
    named:=types.NewNamed(obj,types.Typ[types.Int32],nil)
    if prior:=pkg.Scope().Insert(obj);prior!=nil{t.Fatal("duplicate nominal fixture")}
    for _,value:=range []types.Type{named,types.NewStruct([]*types.Var{
        types.NewField(token.NoPos,nil,huge,types.Typ[types.Int32],false),
    },nil)}{
        params:=types.NewTuple(types.NewVar(token.NoPos,nil,"value",value))
        sig:=types.NewSignatureType(nil,nil,nil,params,nil,false)
        if digest,err=typedIRManualDependencyResolvedSignatureSHA(sig);err==nil||digest!=""{
            t.Fatal("oversize checked identity was not refused without partial evidence")
        }
    }
}
