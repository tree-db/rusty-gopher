package compiler

import (
    "bytes"
    "encoding/json"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

const archiveTestManualGoFile = "@modules/example.test/base@v1.0.0/same.go"
const archiveTestManualHand = "use super::{Arg0, Result0};\npub(super) fn invoke(v: Arg0) -> Result0 { v.wrapping_mul(2) }\n"
const archiveTestManualUnsupportedScale = "func Scale(v int) int { go close(make(chan int)); return v*2 }"

func archiveTestManualVariation()archiveTestVariation{
    // Valid original Go; the checked builtin goroutine invocation is deliberately outside
    // current generic lowering. The explicit hand body is the sole gap.
    base:=archiveTestBase+"\n"+archiveTestManualUnsupportedScale+"\nfunc Unused(v int) int { return v }\n"
    middle:=archiveTestMiddle+"\nfunc Scale(v int) int { return base.Scale(v) }\n"
    main:=strings.Replace(archiveTestMain,"middle.Run(n)","middle.Run(middle.Scale(n))",1)
    return archiveTestVariation{base:base,middle:middle,main:main,output:strings.Replace(archiveTestOutput,"entry 238","entry 476",1),
        baseMembers:[]archiveTestMember{{"inert-hand.rs",archiveTestManualHand}}}
}

func archiveTestManualSpec(v archiveTestVariation)typedIRManualManifest{
    return typedIRManualManifest{Schema:"go2rust-manual-adapters/v1",Adapters:[]typedIRManualEntry{{
        Package:"example.test/base",GoFile:archiveTestManualGoFile,GoSHA256:typedIRManualDigest([]byte(v.base)),
        Function:"Scale",RustFile:"bridge.rs",RustSHA256:typedIRManualDigest([]byte(archiveTestManualHand)),
        Args:[]typedIRManualArgMode{typedIRManualValueArg},
    }}}
}

func archiveTestManualWrite(t *testing.T, app string, spec typedIRManualManifest)string{
    t.Helper()
    root:=filepath.Join(app,"owned")
    if err:=os.MkdirAll(root,0700);err!=nil{t.Fatal(err)}
    if err:=os.WriteFile(filepath.Join(root,"bridge.rs"),[]byte(archiveTestManualHand),0600);err!=nil{t.Fatal(err)}
    raw,err:=json.MarshalIndent(spec,"","  ");if err!=nil{t.Fatal(err)}
    path:=filepath.Join(root,"manual.json")
    if err=os.WriteFile(path,append(raw,'\n'),0600);err!=nil{t.Fatal(err)}
    return path
}

func archiveTestManualReceipt(t *testing.T, app, crate string, v archiveTestVariation)[]byte{
    t.Helper()
    read:=func(path string)[]byte{t.Helper();raw,err:=os.ReadFile(path);if err!=nil{t.Fatal(err)};return raw}
    raw:=read(filepath.Join(crate,"go2rust-manual-adapters.json"))
    var receipt typedIRManualAssetReceipt
    if err:=json.Unmarshal(raw,&receipt);err!=nil||receipt.Schema!="go2rust-manual-adapters/receipt-v1"||
        receipt.ManifestPath!="owned/manual.json"||receipt.ManualBodies!=1||len(receipt.Adapters)!=1||
        receipt.ManifestSHA256!=typedIRManualDigest(read(filepath.Join(app,"owned","manual.json"))){
        t.Fatalf("different actual v1 archive body ownership receipt: %v",err)
    }
    row:=receipt.Adapters[0]
    if row==nil||row.GoPackage!="example.test/base"||row.GoFile!=archiveTestManualGoFile||
        row.GoSHA256!=typedIRManualDigest([]byte(v.base))||row.Function!="Scale"||row.Role!="manual"||
        row.OriginalRust!="src/go/"+strings.TrimSuffix(archiveTestManualGoFile,".go")+".rs"||
        !typedIRManualRelative(row.SourcePath,".rs")||!typedIRManualRelative(row.WrapperPath,".rs")||
        row.RustSHA256!=typedIRManualDigest([]byte(archiveTestManualHand))||
        !bytes.Equal(read(filepath.Join(crate,filepath.FromSlash(row.SourcePath))),[]byte(archiveTestManualHand))||
        row.WrapperSHA256!=typedIRManualDigest(read(filepath.Join(crate,filepath.FromSlash(row.WrapperPath)))){
        t.Fatalf("different actual archived function/hand source or wrapper ownership: %+v",row)
    }
    if !bytes.Equal(read(filepath.Join(app,"owned","bridge.rs")),[]byte(archiveTestManualHand)){
        t.Fatal("original hand source changed")
    }
    return raw
}

func TestTypedIRArchivedSourceManualV1(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{
        t.Skip("requires exact archive source qualification Go SDK")
    }
    archiveTestProfile(t)
    v:=archiveTestManualVariation()
    app:=archiveTestMakeFixture(t,v)
    outputs:=t.TempDir()
    cache:=os.Getenv("GOMODCACHE")
    path:=archiveTestManualWrite(t,app,archiveTestManualSpec(v))
    oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
    run:=func(name,manual string,extras ...string)int{
        t.Helper()
        out:=filepath.Join(outputs,name)
        os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".",
            "--tests","omit","--postprocess","none","--out",out}
        if manual!=""{os.Args=append(os.Args,"--manual-adapters",manual)}
        os.Args=append(os.Args,extras...)
        code:=Run()
        if code!=0{if _,err:=os.Lstat(out);!os.IsNotExist(err){t.Fatal("manual archive refusal emitted a partial crate")}}
        return code
    }
    report:=filepath.Join(outputs,"original.json")
    if got:=run("original","", "--diagnostics",report,"--diagnostic-scope","selected");got!=2{t.Fatalf("different original unsupported body outcome %d",got)}
    raw,err:=os.ReadFile(report);if err!=nil{t.Fatal(err)}
    var original typedIRDiagnosticReport
    if err=json.Unmarshal(raw,&original);err!=nil||original.ArchivedSourceInput==nil{t.Fatalf("different original archive failure receipt: %v",err)}
    found:=false
    for _,row:=range original.Functions{
        if row.ID=="go.func/v1:example.test/base#Scale"&&row.Status=="direct_failure"&&row.Failure!=nil&&row.GoFile==archiveTestManualGoFile&&
            row.Failure.Reject.Detail=="go invocation requires a direct checked generated function"&&row.Failure.Span.Start>=0&&
            row.Failure.Span.End>row.Failure.Span.Start&&row.Failure.Span.End<=len(v.base)&&v.base[row.Failure.Span.Start:row.Failure.Span.End]=="go close(make(chan int))"{
            found=true
        }
    }
    if !found{t.Fatal("missing exact independently refused archived body")}
    for _,name:=range []string{"wrong-sha","wrong-version","wrong-package","wrong-schema","unused"}{
        t.Run(name,func(t *testing.T){
            spec:=archiveTestManualSpec(v)
            switch name{
            case "wrong-sha":spec.Adapters[0].GoSHA256=strings.Repeat("0",64)
            case "wrong-version":spec.Adapters[0].GoFile=strings.Replace(archiveTestManualGoFile,"v1.0.0","v1.1.0",1)
            case "wrong-package":spec.Adapters[0].Package="example.test/middle"
            case "wrong-schema":spec.Schema="go2rust-manual-adapters/v4"
            case "unused":spec.Adapters[0].Function="Unused"
            }
            bad:=archiveTestManualWrite(t,app,spec)
            if got:=run(name,bad);got!=2{t.Fatalf("invalid archive manual source admitted: %d",got)}
        })
    }
    path=archiveTestManualWrite(t,app,archiveTestManualSpec(v))
    hand:=filepath.Join(app,"owned","bridge.rs")
    if err=os.Remove(hand);err!=nil{t.Fatal(err)}
    donorHand:=filepath.Join(cache,"example.test/base@v1.0.0","inert-hand.rs")
    if err=os.Symlink(donorHand,hand);err!=nil{t.Fatal(err)}
    if got:=run("cache-alias",path);got!=2{t.Fatalf("archive-owned Rust asset admitted as local hand: %d",got)}
    if err=os.Remove(hand);err!=nil{t.Fatal(err)}
    path=archiveTestManualWrite(t,app,archiveTestManualSpec(v))
    if got:=run("manual",path);got!=0{t.Fatalf("actual explicit archive body replacement refused: %d",got)}
    plain:=filepath.Join(outputs,"manual")
    archiveTestManualReceipt(t,app,plain,v)
    if got:=run("mapped",path,"--rust-source-map");got!=0{t.Fatalf("actual explicit archive body source mapping refused: %d",got)}
    mapped:=filepath.Join(outputs,"mapped")
    archiveTestManualSourceMap(t,app,plain,mapped,v)
    if data,err:=os.ReadFile(filepath.Join(cache,"example.test/base@v1.0.0","same.go"));err!=nil||!bytes.Equal(data,[]byte(v.base)){
        t.Fatalf("original archived Go source was edited: %v",err)
    }
    if data,err:=os.ReadFile(donorHand);err!=nil||!bytes.Equal(data,[]byte(archiveTestManualHand)){t.Fatalf("original archive sidecar edited: %v",err)}
    // The same actual adapter can coexist with ordinary archive diagnostics
    // of another body, without advertising automatic ABI/replacement authority.
    failedMain:=strings.Replace(v.main,"middle.Run(middle.Scale(n))","middle.Run(middle.Scale(n)); localBad(1)",1)+
        "\nfunc localBad(v int) int { go println(); return v+1 }\n"
    if err=os.WriteFile(filepath.Join(app,v.mainName()),[]byte(failedMain),0600);err!=nil{t.Fatal(err)}
    mixedReport:=filepath.Join(outputs,"mixed.json")
    if got:=run("mixed",path,"--diagnostics",mixedReport,"--diagnostic-scope","selected");got!=2{t.Fatalf("different actual remaining archive failure %d",got)}
    raw,err=os.ReadFile(mixedReport);if err!=nil{t.Fatal(err)}
    var mixed typedIRDiagnosticReport
    if err=json.Unmarshal(raw,&mixed);err!=nil||mixed.ArchivedSourceInput==nil||mixed.Summary["direct_failure"]!=1||
        mixed.Summary["manual_selected"]!=1||len(mixed.OverrideCandidates)!=0{t.Fatalf("different mixed archive batch evidence: %v %+v",err,mixed.Summary)}
    seen:=map[string]string{}
    for _,row:=range mixed.Functions{
        seen[row.ID]=row.Status
        if row.ManualContract!=nil{t.Fatal("unqualified automatic archive manual contract")}
        if row.ID=="go.func/v1:example.test/command#localBad"&&(row.Failure==nil||row.Failure.Reject.Detail!="go invocation requires a direct checked generated function"||
            row.Failure.Span.Start<0||row.Failure.Span.End<=row.Failure.Span.Start||row.Failure.Span.End>len(failedMain)||failedMain[row.Failure.Span.Start:row.Failure.Span.End]!="go println()"){
            t.Fatal("local failure lost exact current unsupported Go invocation")
        }
    }
    if seen["go.func/v1:example.test/base#Scale"]!="manual_selected"||seen["go.func/v1:example.test/command#localBad"]!="direct_failure"{
        t.Fatalf("different actual mixed archive declaration projection: %+v",seen)
    }
    t.Run("historical runtime defaults remain separate",func(t *testing.T){
        historic:=archiveTestManualVariation();historic.language="1.12"
        local:=archiveTestMakeFixture(t,historic)
        p,err:=loadTypedIRWithOrdinaryArchiveIntent(local,".","omit","","","",false,nil,"","",true)
        if err!=nil||p==nil||p.archiveSource==nil||p.archiveSource.compatibility==nil{
            t.Fatalf("different actual historical archive source selection: %v",err)
        }
        manual:=archiveTestManualWrite(t,local,archiveTestManualSpec(historic))
        if err=prepareTypedIRManualInput(p,manual);err==nil||!strings.Contains(err.Error(),"current runtime defaults"){
            t.Fatalf("historical effect scope implicitly admitted hand body: %v",err)
        }
    })
}
