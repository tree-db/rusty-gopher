package compiler

import (
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "runtime"
    "strings"
    "testing"
)

const archiveTestDonorRetractExtra = "\nretract v0.8.2 // superseded historical release\n\nretract (\n\t// historical metadata only; selected v1.0.0 stays unchanged\n\t[v0.2.0, v0.3.1]\n\tv0.7.0 // retired older release\n)\n"
const archiveTestDonorRetractSHA = "859dc3ed0ce8e9332af82bf988b92077f4657d4a5f9262b3ae42f7e0662be5cc"

func archiveTestDonorParserProfile(t *testing.T,root string)typedIRGoEnvironment{
    t.Helper()
    args:=[]string{"env","-json","GOOS","GOARCH","GOFLAGS","GOVERSION","GOROOT","GOPROXY","GONOPROXY","GOSUMDB","GOVCS",
        "GOAMD64","GOEXPERIMENT","CGO_ENABLED","GOENV","GOPATH","GOMODCACHE","GOCACHE","GO111MODULE","GOFIPS140","GOCACHEPROG","GODEBUG"}
    raw,err:=typedIRGoCommandOutput(typedIRGoCommand(root,args...),"env")
    var profile typedIRGoEnvironment
    if err!=nil||json.Unmarshal(raw,&profile)!=nil{t.Fatalf("missing actual pinned donor parser profile: %v",err)}
    return profile
}
func TestTypedIRArchivedDonorCanonicalManifest(t *testing.T){
    if runtime.Version()!="go1.26.3"||(runtime.GOOS!="linux"&&runtime.GOOS!="darwin"){t.Skip("pinned Go1.26.3 Unix archive parser")}
    archiveTestProfile(t)
    root,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    cacheRoot,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
    for key,leaf:=range map[string]string{"GOMODCACHE":"mod","GOCACHE":"build","GOPATH":"gopath"}{
        dir:=filepath.Join(cacheRoot,leaf)
        if err=os.Mkdir(dir,0700);err!=nil{t.Fatal(err)}
        t.Setenv(key,dir)
    }
    profile:=archiveTestDonorParserProfile(t,root)
    parser,err:=newTypedIRArchiveDonorManifestParser(root,profile)
    if err!=nil{t.Fatal(err)}
    const prefix="module example.test/base\n\ngo 1.26.3\n"
    raw:=[]byte(prefix+archiveTestDonorRetractExtra)
    want:=typedIRArchivedModulePin{Path:"example.test/base",Language:"1.26.3"}
    if len(raw)!=211||externalSHA(raw)!=archiveTestDonorRetractSHA{t.Fatal("independent original donor metadata pin differs")}
    got,err:=parser.parse(raw,want)
    if err!=nil||got==nil||got.SHA256!=archiveTestDonorRetractSHA||got.Language!=want.Language||got.RequireCount!=0||got.RetractCount!=3{
        t.Fatalf("different actual canonical retraction metadata: %+v %v",got,err)
    }
    for _,row:=range []struct{name,extra,detail string}{
        {"missing-comma","\nretract [v0.2.0 v0.3.1]\n","refused syntax"},
        {"unterminated","\nretract (\nv0.2.0\n","refused syntax"},
        {"extra-token","\nretract v0.2.0 blah\n","refused syntax"},
        {"unknown","\nunknown x\n","refused syntax"},
        {"replace","\nreplace example.test/unused => example.test/other v0.1.0\n","Replace"},
        {"exclude","\nexclude example.test/unused v0.1.0\n","Exclude"},
        {"toolchain","\ntoolchain go1.26.3\n","Toolchain"},
        {"godebug","\ngodebug panicnil=1\n","GoDebug"},
        {"tool","\ntool example.test/tool\n","Tool"},
        {"ignore","\nignore ./unselected\n","Ignore"},
    }{
        t.Run(row.name,func(t *testing.T){
            got,err:=parser.parse([]byte(prefix+row.extra),want)
            if got!=nil||err==nil||!strings.Contains(err.Error(),row.detail){t.Fatalf("unexpected canonical donor parser result: %+v %v",got,err)}
        })
    }
    if got,err:=parser.parse(raw,typedIRArchivedModulePin{Path:"example.test/other",Language:"1.26.3"});got!=nil||err==nil{t.Fatal("different actual selected donor identity accepted")}
    if got,err:=parser.parse(raw,typedIRArchivedModulePin{Path:"example.test/base",Language:"1.25"});got!=nil||err==nil{t.Fatal("different actual selected donor language accepted")}
    // A dependency without a go directive retains that actual declaration
    // absence; the separate existing checked-language receipt proves Go1.16.
    implicit:=[]byte("module example.test/base\n")
    got,err=parser.parse(implicit,typedIRArchivedModulePin{Path:"example.test/base"})
    if err!=nil||got.Language!=""||got.SHA256!=externalSHA(implicit){t.Fatalf("different implicit donor metadata: %+v %v",got,err)}
}

func archiveTestAdmissionCases(t *testing.T)[]archiveTestStartupCase{
    baseExtra:="\nexclude example.test/unused v0.1.0\n"
    middleExtra:="\nreplace example.test/unused => example.test/notselected v0.1.0\n"
    foreign:=archiveTestModule{path:"example.test/zeta",language:"1.26.3",members:[]archiveTestMember{
        {"zeta.go","package zeta\nfunc probe()\nfunc init(){probe()}\n"},
        {"probe_amd64.s","#include \"textflag.h\"\nTEXT ·probe(SB), NOSPLIT, $0-0\n\tRET\n"},
    }}
    for _,row:=range []struct{raw,sha string}{
        {baseExtra,"3631a1412f7d663605b5aa6358939396fc3c333b38f6f05b148873e552054dee"},
        {middleExtra,"f655117c3fff2ea38da679fb7362eed6e01c763fd6df0ca70ab049dcab6da60a"},
        {foreign.members[0].body,"8342700c9de22c42cf88129ddfe17bb3d7dded617b18076ed47abd901bdfaa98"},
        {foreign.members[1].body,"09adab8ba01eda51bd7f78202fd1d691c4f93c31586c34cc69520c58cc43d93b"},
        {"module example.test/zeta\n\ngo 1.26.3\n","d5f5994b3eff5ee3593b2b57a453f76343aedf53de178fccb52f98bd3be57f70"},
    }{
        if externalSHA([]byte(row.raw))!=row.sha{t.Fatal("independent batch donor source/metadata pin differs")}
    }
    main:=strings.Replace(archiveTestMain,"import \"example.test/middle\"","import (\"example.test/middle\"; _ \"example.test/zeta\")",1)
    return []archiveTestStartupCase{
        {"canonical-donor-retract",archiveTestVariation{base:archiveTestBase,main:archiveTestMain,baseManifestExtra:archiveTestDonorRetractExtra},""},
        {"archive-admission-batch",archiveTestVariation{base:archiveTestBase,main:main,baseManifestExtra:baseExtra,middleManifestExtra:middleExtra,
            mainManifestExtra:"\nrequire example.test/zeta v1.0.0\n",extraModules:[]archiveTestModule{foreign}},
            "archived dependency Go language or module file mismatch: example.test/base: unsupported donor module directive: Exclude"},
    }
}
func archiveTestAdmissionReport(t *testing.T,raw []byte,normal Reject){
    t.Helper()
    var report typedIRDiagnosticReport
    if err:=json.Unmarshal(raw,&report);err!=nil{t.Fatal(err)}
    a:=report.ArchiveAdmission
    if report.NormalFailure!=normal||report.GlobalFailure==nil||*report.GlobalFailure!=normal||report.Stage!="source"||report.GraphState!="not_built"||
        len(report.Functions)!=0||len(report.OverrideCandidates)!=0||a==nil||a.Schema!="go2rust-archive-source-admission/v1"||
        a.NormalFailure!=normal.Detail||!a.Complete||a.TypecheckStarted||len(a.Modules)!=3||len(a.Input.Modules)!=3||len(a.Packages)!=4{
        t.Fatalf("different actual failed source admission batch: %+v",report)
    }
    for i,want:=range []struct{path,status,failure string}{
        {"example.test/base","refused","unsupported donor module directive: Exclude"},
        {"example.test/middle","refused","unsupported donor module directive: Replace"},
        {"example.test/zeta","manifest_authenticated",""},
    }{
        row:=a.Modules[i]
        if row.Path!=want.path||row.Version!="v1.0.0"||row.Language!="1.26.3"||row.Status!=want.status||
            !strings.Contains(row.Failure,want.failure)||row.ArchiveH1==""||row.GoModSHA256==""||
            (row.Manifest!=nil)!=(want.status=="manifest_authenticated"){t.Fatalf("different module admission row: %+v",row)}
        if pin:=a.Input.Modules[i];pin.Path!=row.Path||pin.Sum!=row.ArchiveH1{t.Fatal("module admission not bound to actual selected H1")}
    }
    for i,want:=range []struct{owner,status,detail string}{
        {"example.test/base","blocked_by_module","Exclude"},
        {"example.test/command","source_preflight_checked",""},
        {"example.test/middle","blocked_by_module","Replace"},
        {"example.test/zeta","refused","invalid selected archived package metadata"},
    }{
        row:=a.Packages[i]
        if row.Package!=want.owner||row.Status!=want.status||!strings.Contains(row.Failure,want.detail)||len(row.GoFiles)!=1||len(row.CompiledGoFiles)!=1{
            t.Fatalf("different actual package admission row: %+v",row)
        }
        if want.owner=="example.test/zeta"{
            if fmt.Sprint(row.Foreign["SFiles"])!="[probe_amd64.s]"{t.Fatalf("missing actual selected assembly metadata: %+v",row)}
        }else if len(row.Foreign)!=0{t.Fatalf("unexpected foreign metadata: %+v",row)}
    }
}
