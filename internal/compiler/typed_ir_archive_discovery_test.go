package compiler

import (
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
    "time"
)

func TestTypedIRExpandedArchiveDiscoveryBounds(t *testing.T){
    // Neutral authored rows and command output exercise the bounded
    // stream, not any pinned application or external archive workload.
    var inventory strings.Builder
    for i:=0;i<512;i++{fmt.Fprintf(&inventory,"{\"ImportPath\":\"example.test/p%d\"}\n",i)}
    if rows,e:=typedIRArchiveDiscoveryDecode(strings.NewReader(inventory.String()));e!=nil||len(rows)!=512{t.Fatalf("actual row boundary: %d %v",len(rows),e)}
    inventory.WriteString("{\"ImportPath\":\"example.test/p512\"}\n")
    if rows,e:=typedIRArchiveDiscoveryDecode(strings.NewReader(inventory.String()));rows!=nil||e==nil||e.Error()!="archived ordinary Go package inventory exceeds bound"{
        t.Fatalf("different discovery 513th row refusal: %d %v",len(rows),e)
    }
    if runtime.GOOS!="linux"&&runtime.GOOS!="darwin"{t.Skip("local ordinary shell discovery fixture")}
    for _,tc:=range []struct{name,script string;timeout time.Duration;stdout,stderr int;reason string}{
        {"valid","printf '%s\\n' '{\"ImportPath\":\"example.test/p\"}'",time.Second,1024,1024,""},
        {"stdout","printf '%s\\n' '{\"ImportPath\":\"example.test/p\"}'",time.Second,8,1024,"stdout exceeds bound"},
        {"stderr","printf '%s' 'ordinary note' >&2",time.Second,1024,8,"stderr exceeds bound"},
        {"deadline","sleep 1",25*time.Millisecond,1024,1024,"deadline exceeded"},
    }{
        t.Run(tc.name,func(t *testing.T){
            raw,rows,e:=typedIRArchiveDiscoveryList(exec.Command("sh","-c",tc.script),tc.timeout,tc.stdout,tc.stderr)
            if tc.reason==""{
                if e!=nil||len(rows)!=1||rows[0].ImportPath!="example.test/p"||len(raw)==0{t.Fatalf("different actual bounded command result: %s %v",raw,e)}
            }else if e==nil||!strings.Contains(e.Error(),tc.reason)||raw!=nil||rows!=nil{t.Fatalf("different bounded command refusal: %q %v",raw,e)}
        })
    }
    // A complete decoded row and an overflowing stderr writer both
    // cancel the owning driver even when it would keep stdout open.
    // The cap reason precedes the later independent deadline.
    const rowText="{\"ImportPath\":\"example.test/p\"}"
    for _,tc:=range []struct{name,script string;stdout,stderr int}{
        {"stdout-after-row","printf '%s' '"+rowText+" trailing'; exec sleep 10",len(rowText),1024},
        {"stderr-open-stdout","printf '%s' 'ordinary note' >&2; exec sleep 10",1024,8},
    }{
        t.Run(tc.name,func(t *testing.T){
            started:=time.Now()
            raw,rows,e:=typedIRArchiveDiscoveryList(exec.Command("sh","-c",tc.script),5*time.Second,tc.stdout,tc.stderr)
            if e==nil||!strings.Contains(e.Error(),strings.Split(tc.name,"-")[0]+" exceeds bound")||
                raw!=nil||rows!=nil||time.Since(started)>=4*time.Second{
                t.Fatalf("discovery did not promptly cancel at the actual output cap: %v %s",e,time.Since(started))
            }
        })
    }
    var metadata typedIRSelectedListPackage
    metadata.ImportPath="example.test/p";metadata.Name="p";metadata.GoFiles=[]string{"value.go"}
    exported:=metadata;exported.Export="/local/checked/export.a";exported.CompiledGoFiles=[]string{"value.go"}
    if !typedIRArchiveMetadataEqual([]typedIRSelectedListPackage{metadata},[]typedIRSelectedListPackage{exported}){
        t.Fatal("exact same metadata and added export fields not accepted")
    }
    altered:=exported;altered.GoFiles=[]string{"other.go"}
    if typedIRArchiveMetadataEqual([]typedIRSelectedListPackage{metadata},[]typedIRSelectedListPackage{altered}){
        t.Fatal("changed actual source inventory accepted by metadata/export comparison")
    }
}

func TestTypedIRExpandedArchiveMetadataBeforeExport(t *testing.T){
    if runtime.Version()!="go1.26.3"||(runtime.GOOS!="linux"&&runtime.GOOS!="darwin"){t.Skip("ordinary archive source uses pinned local Go1.26.3 Unix SDK")}
    for _,tc:=range []struct{name string;limited bool}{{"valid",false},{"owner-count",true}}{
        t.Run(tc.name,func(t *testing.T){
            archiveTestProfile(t)
            var app string
            if tc.limited{app=expandedArchiveManyOwnerFixture(t,[]int{41})
            }else{app=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain})}
            realGo,e:=exec.LookPath("go");if e!=nil{t.Fatal(e)}
            realGo,e=filepath.Abs(realGo);if e!=nil{t.Fatal(e)}
            dir,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
            shim:=filepath.Join(dir,"shim");if e=os.Mkdir(shim,0700);e!=nil{t.Fatal(e)}
            trace:=filepath.Join(dir,"trace")
            script:=`#!/bin/sh
case "$1" in
env) printf '%s\n' env >> "$RG_ARCHIVE_DISCOVERY_TRACE" ;;
list)
    kind=metadata
    for arg in "$@"; do
        if [ "$arg" = "-export" ] || [ "$arg" = "-compiled" ]; then kind=export; fi
    done
    printf '%s\n' "$kind" >> "$RG_ARCHIVE_DISCOVERY_TRACE"
    ;;
esac
exec "$RG_ARCHIVE_DISCOVERY_REAL_GO" "$@"
`
            if e=os.WriteFile(filepath.Join(shim,"go"),[]byte(script),0700);e!=nil{t.Fatal(e)}
            t.Setenv("RG_ARCHIVE_DISCOVERY_TRACE",trace);t.Setenv("RG_ARCHIVE_DISCOVERY_REAL_GO",realGo)
            t.Setenv("PATH",shim+string(os.PathListSeparator)+os.Getenv("PATH"))
            out,report:=filepath.Join(dir,"out"),filepath.Join(dir,"report.json")
            diagnostic,e:=prepareTypedIRDiagnostics(app,out,typedIRDiagnosticOptions{Path:report,Scope:"selected",ArchiveModuleLimit:24})
            if e!=nil{t.Fatal(e)}
            p,e:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true,diagnostic)
            if tc.limited{
                if p!=nil||e==nil||!strings.Contains(e.Error(),"module example.test/group0 selected package rows=41, allowed 1..40"){
                    t.Fatalf("different actual metadata count refusal: %v",e)
                }
                got,e:=os.ReadFile(trace)
                if e!=nil||string(got)!="env\nmetadata\n"{t.Fatalf("export or compilation ran before count refusal: %q %v",got,e)}
                return
            }
            if e!=nil||p==nil||p.archiveSource==nil||p.archiveSource.moduleLimit!=24||len(p.archiveSource.pin.Modules)!=2{
                t.Fatalf("different actual admitted expanded source graph: %v",e)
            }
            got,e:=os.ReadFile(trace)
            if e!=nil||string(got)!="env\nmetadata\nenv\nexport\n"{
                t.Fatalf("different initial bounded metadata/export order: %q %v",got,e)
            }
            if e=p.archiveSource.verify(p);e!=nil{t.Fatalf("actual expanded source final recertification: %v",e)}
            got,e=os.ReadFile(trace)
            if e!=nil||string(got)!="env\nmetadata\nenv\nexport\nenv\nmetadata\nexport\n"{
                t.Fatalf("different final bounded metadata/export order: %q %v",got,e)
            }
            for _,path:=range []string{out,report}{if _,e=os.Lstat(path);!os.IsNotExist(e){t.Fatalf("source-only discovery published %s",path)}}
        })
    }
}
