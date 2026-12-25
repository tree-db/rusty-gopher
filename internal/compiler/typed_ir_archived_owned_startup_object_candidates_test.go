//go:build rg_archived_owned_startup_objects

package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "runtime"
    "slices"
    "testing"
)

// Independently specified source-only witness. The real pinned Go
// driver authenticates a local module ZIP and compiles its selected
// assembly into its export archive. No Go executable is built/run.
const archivedOwnedStartupShapeBase = `package base
var Single = directOne()
var Left, Right = directPair()
var InitOne, InitLeft, InitRight bool
func init(){ InitOne = explicitOne() }
func init(){ InitLeft, InitRight = explicitPair() }
var Twice = twice()
func Other() bool { return twice() }
var Aliased = alias()
var Alias = alias
var Wrong = wrong()
var Multi bool
func init(){ Multi = multi(); Multi = !Multi }
//go:noescape
func directOne() (ret bool)
//go:noescape
func directPair() (left, right bool)
//go:noescape
func explicitOne() (ret bool)
//go:noescape
func explicitPair() (left, right bool)
//go:noescape
func twice() (ret bool)
//go:noescape
func alias() (ret bool)
//go:noescape
func wrong() (ret uint8)
//go:noescape
func multi() (ret bool)
`
const archivedOwnedStartupShapeAsm = `#include "textflag.h"
TEXT ·directOne(SB), NOSPLIT, $0-1
    MOVB $1, ret+0(FP)
    RET
TEXT ·directPair(SB), NOSPLIT, $0-2
    MOVB $1, left+0(FP)
    MOVB $0, right+1(FP)
    RET
TEXT ·explicitOne(SB), NOSPLIT, $0-1
    MOVB $0, ret+0(FP)
    RET
TEXT ·explicitPair(SB), NOSPLIT, $0-2
    MOVB $0, left+0(FP)
    MOVB $1, right+1(FP)
    RET
TEXT ·twice(SB), NOSPLIT, $0-1
    MOVB $1, ret+0(FP)
    RET
TEXT ·alias(SB), NOSPLIT, $0-1
    MOVB $1, ret+0(FP)
    RET
TEXT ·wrong(SB), NOSPLIT, $0-1
    MOVB $3, ret+0(FP)
    RET
TEXT ·multi(SB), NOSPLIT, $0-1
    MOVB $1, ret+0(FP)
    RET
`
const archivedOwnedStartupShapeMiddle = `package middle
import "example.test/base"
func directOne() bool { return false }
func Read() bool { return base.Single && !directOne() }
`
const archivedOwnedStartupShapeMain = `package main
import "example.test/middle"
func main(){ println(middle.Read()) }
`

func TestTypedIRArchivedOwnedStartupObjectSourceOnly(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Fatal("source-only object metadata fixture requires actual Go1.26.3 linux/amd64")}
    archiveTestProfile(t)
    cache,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    for key,leaf:=range map[string]string{"GOPATH":"gopath","GOCACHE":"build"}{
        d:=filepath.Join(cache,leaf);if err=os.Mkdir(d,0700);err!=nil{t.Fatal(err)};t.Setenv(key,d)
    }
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archivedOwnedStartupShapeBase,middle:archivedOwnedStartupShapeMiddle,
        main:archivedOwnedStartupShapeMain,baseMembers:[]archiveTestMember{{"features_amd64.s",archivedOwnedStartupShapeAsm}}})
    // Author-only acquisition preserves the full real checker registry
    // but never creates an entry, manual plan, generated crate or code.
    p,err:=loadTypedIROwnedArchiveAuthor(app,".");if err!=nil{t.Fatal(err)}
    if p==nil||p.archiveSource==nil||!p.archiveSource.ownedAuthor||p.Entry!=0||p.manualPlan!=nil||
        len(p.Types)!=1||len(p.Symbols)!=1||len(p.InitPackages)!=3{t.Fatal("different source-only actual author registry")}
    evidence:=os.Getenv("RG_ARCHIVED_OWNED_STARTUP_EVIDENCE")
    physical,err:=filepath.EvalSymlinks(evidence)
    if err!=nil||!filepath.IsAbs(evidence)||physical!=evidence||
        in(app,evidence)||in(evidence,app)||in(cache,evidence)||in(evidence,cache){
        t.Fatal("missing disjoint fresh actual source-only evidence directory")
    }
    files,err:=os.ReadDir(evidence);if err!=nil||len(files)!=0{t.Fatal("actual source-only evidence directory not empty")}
    write:=func(name string,raw []byte){
        t.Helper()
        if filepath.Base(name)!=name||name==""{t.Fatal("noncanonical evidence filename")}
        f,e:=os.OpenFile(filepath.Join(evidence,name),os.O_WRONLY|os.O_CREATE|os.O_EXCL,0600);if e!=nil{t.Fatal(e)}
        if _,e=f.Write(raw);e!=nil{_ = f.Close();t.Fatal(e)};if e=f.Close();e!=nil{t.Fatal(e)}
    }
    writeJSON:=func(name string,value any){t.Helper();raw,e:=json.MarshalIndent(value,"","  ");if e!=nil{t.Fatal(e)};write(name,raw)}
    captureCount:=0
    var actualArchive,actualObject,actualNM string
    report,err:=typedIRArchivedOwnedStartupObjectCandidates(p.archiveSource,func(owner,member string,archive,object,nm []byte)error{
        if owner!="example.test/base"||member!="features_amd64.o"||captureCount!=0{t.Fatal("different actual selected startup assembly object member")}
        captureCount++
        actualArchive,actualObject,actualNM=externalSHA(archive),externalSHA(object),externalSHA(nm)
        write("selected-export.a",archive);write("selected-assembly.o",object);write("selected-nm.stdout",nm)
        return nil
    })
    if err!=nil{t.Fatal(err)}
    writeJSON("startup-object-candidates.json",report)
    writeJSON("actual-selected-driver-rows.json",p.archiveSource.rows)
    writeJSON("actual-source-input-pins.json",p.archiveSource.pin)
    writeJSON("actual-checked-source-census.json",p.archiveSource.graph.ownedSource.report)
    write("original-base.go",[]byte(archivedOwnedStartupShapeBase));write("original-features_amd64.s",[]byte(archivedOwnedStartupShapeAsm))
    write("original-middle.go",[]byte(archivedOwnedStartupShapeMiddle));write("original-main.go",[]byte(archivedOwnedStartupShapeMain))
    for _,name:=range []string{"go.mod","go.sum"}{raw,e:=os.ReadFile(filepath.Join(app,name));if e!=nil{t.Fatal(e)};write("original-"+name,raw)}
    if report==nil||report.ToolFailure!=""||captureCount!=1||len(report.Observations)!=4||
        len(report.SDKSourceSHA256)!=len(typedIRArchivedResourceForeignSDKSourcePins)||report.GoDriverSHA256==""||
        report.NMToolSHA256==""||report.NMResolutionSHA256==""{
        t.Fatalf("different actual source-only startup metadata candidate observation: %+v",report)
    }
    want:=[]struct{fn,kind string;ordinal int;globals []string;decl string}{
        {"directOne","variable_initializer",0,[]string{"Single"},"func directOne() (ret bool)"},
        {"directPair","variable_initializer",1,[]string{"Left","Right"},"func directPair() (left, right bool)"},
        {"explicitOne","explicit_init_function",0,[]string{"InitOne"},"func explicitOne() (ret bool)"},
        {"explicitPair","explicit_init_function",1,[]string{"InitLeft","InitRight"},"func explicitPair() (left, right bool)"},
    }
    for i,w:=range want{
        row:=report.Observations[i];c:=row.Candidate
        globals:=[]string{};for _,name:=range w.globals{globals=append(globals,"go.global/v1:example.test/base#"+name)}
        if row.Status!="exact_selected_object_named_text_source_shape_only"||row.Failure!=""||row.Symbol!="example.test/base."+w.fn||
            c.Package!="example.test/base"||c.RootKind!=w.kind||c.RootOrdinal!=w.ordinal||
            c.BodylessID!="go.func/v1:example.test/base#"+w.fn||c.SourceUseCount!=1||c.ResultCount!=len(w.globals)||
            !slices.Equal(c.GlobalIDs,globals)||len(c.GlobalDeclarations)!=len(globals)||
            c.BodylessGoFile!="@modules/example.test/base@v1.0.0/same.go"||c.RootGoFile!=c.BodylessGoFile||
            c.BodylessGoSHA256!=externalSHA([]byte(archivedOwnedStartupShapeBase))||c.RootGoSHA256!=c.BodylessGoSHA256||
            c.BodylessDeclarationSHA256!=externalSHA([]byte(w.decl))||c.CallSHA256!=externalSHA([]byte(w.fn+"()"))||
            c.NativeInputs.ExportSHA256!=actualArchive||c.Disposition!="exact_checked_source_startup_only_candidate_native_effect_unproved_no_linkage_or_provider"||
            row.Object==nil||row.Object.Member!="features_amd64.o"||row.Object.ObjectSHA!=actualObject||
            row.Object.NMSHA!=actualNM||row.Object.ArchiveSHA!=actualArchive||row.Object.GoSHA!=externalSHA([]byte(archivedOwnedStartupShapeAsm)){
            t.Fatalf("different actual checked source startup-only candidate: %+v",row)
        }
    }
    // Actual selected donor includes all eight bodyless declarations,
    // not a fake fixture with only the four successful shapes.
    if len(p.archiveSource.graph.ownedSource.bodylessOrigins)!=8{t.Fatalf("different selected original bodyless roster: %d",len(p.archiveSource.graph.ownedSource.bodylessOrigins))}
}
