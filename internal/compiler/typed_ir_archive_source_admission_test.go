package compiler

import (
    "bytes"
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "runtime"
    "reflect"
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
    inert:=[]byte(prefix+"\nreplace example.test/unused => ./never-read\n\nexclude example.test/middle v1.0.0\n")
    ignored,err:=parser.parse(inert,want)
    if err!=nil||ignored==nil||ignored.SHA256!=externalSHA(inert)||ignored.IgnoredReplaceCount!=1||ignored.IgnoredExcludeCount!=1{
        t.Fatalf("different exact ignored donor metadata: %+v %v",ignored,err)
    }
    if typedIRArchivedModuleLanguage(inert,want){t.Fatal("ignored donor metadata widened main module admission")}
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
    const inertBase="\nexclude example.test/middle v1.0.0\n"
    const inertMiddle="\nreplace example.test/base => ./never-read\n"
    if externalSHA([]byte(inertBase))!="1cd81ac51fedca439084084c591c9e96970d86d584a2ca711a20045d782622f0"||
        externalSHA([]byte(inertMiddle))!="d542bd93402657761eb228c39640c6b20d27dd241e2ecc76b2d3367d81643177"{
        t.Fatal("independent ignored metadata inputs differ")
    }
    main:=strings.Replace(archiveTestMain,"import \"example.test/middle\"","import (\"example.test/middle\"; _ \"example.test/zeta\")",1)
    return []archiveTestStartupCase{
        {"canonical-donor-retract",archiveTestVariation{base:archiveTestBase,main:archiveTestMain,baseManifestExtra:archiveTestDonorRetractExtra},""},
        {"canonical-donor-inert",archiveTestVariation{base:archiveTestBase,main:archiveTestMain,baseManifestExtra:inertBase,middleManifestExtra:inertMiddle},""},
        {"archive-admission-batch",archiveTestVariation{base:archiveTestBase,main:main,baseManifestExtra:baseExtra,middleManifestExtra:middleExtra,
            mainManifestExtra:"\nrequire example.test/zeta v1.0.0\n",extraModules:[]archiveTestModule{foreign}},
            "invalid selected archived package metadata: example.test/zeta"},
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
        {"example.test/base","manifest_authenticated",""},
        {"example.test/middle","manifest_authenticated",""},
        {"example.test/zeta","manifest_authenticated",""},
    }{
        row:=a.Modules[i]
        if row.Path!=want.path||row.Version!="v1.0.0"||row.Language!="1.26.3"||row.Status!=want.status||
            !strings.Contains(row.Failure,want.failure)||row.ArchiveH1==""||row.GoModSHA256==""||
            (row.Manifest!=nil)!=(want.status=="manifest_authenticated"){t.Fatalf("different module admission row: %+v",row)}
        if pin:=a.Input.Modules[i];pin.Path!=row.Path||pin.Sum!=row.ArchiveH1{t.Fatal("module admission not bound to actual selected H1")}
        if row.Manifest==nil||row.Manifest.IgnoredExcludeCount!=([]int{1,0,0})[i]||row.Manifest.IgnoredReplaceCount!=([]int{0,1,0})[i]{
            t.Fatalf("ignored fixed donor metadata counts differ: %+v",row)
        }
    }
    for i,want:=range []struct{owner,status,detail string}{
        {"example.test/base","source_preflight_checked",""},
        {"example.test/command","source_preflight_checked",""},
        {"example.test/middle","source_preflight_checked",""},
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

type archiveTestInertRetainedPin struct{bytes int;sha string}
var archiveTestInertRetainedPins=map[string]archiveTestInertRetainedPin{
    "archive-admission-batch-donor-0.mod":{72,"ae0e8188f1364196e6d0bdc418d0239db3801d5f2c06f84433b2d4aeda96c084"},
    "archive-admission-batch-donor-1.mod":{136,"2a004ccf2baa2826f90e4fc1c6410a1b30c715e18467653ffa7e451d012d172c"},
    "archive-admission-batch-donor-2.mod":{36,"d5f5994b3eff5ee3593b2b57a453f76343aedf53de178fccb52f98bd3be57f70"},
    "archive-admission-batch-go-build.status":{2,"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"},
    "archive-admission-batch-go-build.stderr":{0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
    "archive-admission-batch-go-build.stdout":{0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
    "archive-admission-batch-go.status":{2,"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"},
    "archive-admission-batch-go.stderr":{0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
    "archive-admission-batch-go.stdout":{92,"b506358edf6c9bad36299d468e76b5f14129132c3d00073389e5646011096942"},
    "archive-admission-batch-selected-graph.status":{2,"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"},
    "archive-admission-batch-selected-graph.stderr":{0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
    "archive-admission-batch-selected-graph.stdout":{124728,"7e1c08f86ef6fa6d85624830307d07d3190ff0352773c1abce105164c9e35fbe"},
    "archive-admission-batch-source-admission.json":{6354,"6c813055e9ad58abc391bd32bbda5bfa65921dcbe00931972dbde17b9fd4a9e5"},
    "archive-admission-batch-zeta-0.bin":{47,"8342700c9de22c42cf88129ddfe17bb3d7dded617b18076ed47abd901bdfaa98"},
    "archive-admission-batch-zeta-1.bin":{59,"09adab8ba01eda51bd7f78202fd1d691c4f93c31586c34cc69520c58cc43d93b"},
    "identity.txt":{251,"3c56d4336c3e479dd2327e844bc2f65e34ce563caa1e214d5299844c7d8db6c1"},
}
func archiveTestInertRetained(t *testing.T,dir string)map[string][]byte{
    t.Helper()
    actual,err:=filepath.EvalSymlinks(dir)
    if err!=nil||actual!=dir||!filepath.IsAbs(dir){t.Fatal("different canonical retained native evidence directory")}
    entries,err:=os.ReadDir(dir)
    if err!=nil||len(entries)!=len(archiveTestInertRetainedPins){t.Fatal("different exact retained evidence roster")}
    result:=map[string][]byte{}
    for _,e:=range entries{
        pin,ok:=archiveTestInertRetainedPins[e.Name()]
        if !ok||!e.Type().IsRegular(){t.Fatal("unowned prior native evidence")}
        raw,err:=os.ReadFile(filepath.Join(dir,e.Name()))
        if err!=nil||len(raw)!=pin.bytes||externalSHA(raw)!=pin.sha{t.Fatal("different exact retained native evidence bytes")}
        result[e.Name()]=raw
    }
    return result
}
func archiveTestInertJoinRetained(t *testing.T,prior map[string][]byte,app,cache string,currentSelected []byte){
    t.Helper()
    const name="archive-admission-batch"
    var report typedIRDiagnosticReport
    if json.Unmarshal(prior[name+"-source-admission.json"],&report)!=nil||report.ArchiveAdmission==nil||
        report.ArchiveAdmission.TypecheckStarted||len(report.ArchiveAdmission.Modules)!=3||len(report.ArchiveAdmission.Packages)!=4{
        t.Fatal("different exact retained prior source admission evidence")
    }
    local,err:=os.ReadFile(filepath.Join(app,"same.go"))
    if err!=nil||externalSHA(local)!=report.ArchiveAdmission.Input.LocalSourceSHA["same.go"]{
        t.Fatal("different actual local source from retained original")
    }
    for leaf,want:=range map[string]string{"go.mod":report.ArchiveAdmission.Input.GoModSHA,"go.sum":report.ArchiveAdmission.Input.GoSumSHA}{
        raw,err:=os.ReadFile(filepath.Join(app,leaf))
        if err!=nil||externalSHA(raw)!=want{t.Fatal("different retained original command module metadata")}
    }
    old,err:=archiveTestNormalizedSelected(prior[name+"-selected-graph.stdout"])
    now,err2:=archiveTestNormalizedSelected(currentSelected)
    if err!=nil||err2!=nil||!reflect.DeepEqual(old,now){t.Fatalf("different actual selected retained native metadata: %v %v",err,err2)}
    for i,module:=range []string{"example.test/base","example.test/middle","example.test/zeta"}{
        data,err:=os.ReadFile(filepath.Join(cache,"cache/download",filepath.FromSlash(module),"@v","v1.0.0.mod"))
        if err!=nil||!bytes.Equal(data,prior[fmt.Sprintf("%s-donor-%d.mod",name,i)]){
            t.Fatal("different actual original selected donor metadata from retained native")
        }
    }
    for i,member:=range []string{"zeta.go","probe_amd64.s"}{
        data,err:=os.ReadFile(filepath.Join(cache,"example.test/zeta@v1.0.0",member))
        if err!=nil||!bytes.Equal(data,prior[fmt.Sprintf("%s-zeta-%d.bin",name,i)]){
            t.Fatal("different actual original foreign source from retained native")
        }
    }
}

// The prior test independently selected original versioned sources.
// Compare every decoded selected field, including original module sums
// and linker-inclusive Deps. Only the test-owned temp cache/entry paths
// and opaque compiler export path may differ across the two runs.
func archiveTestNormalizedSelected(raw []byte)(map[string]typedIRSelectedListPackage,error){
	rows,err:=typedIRArchiveSelectedRows(raw)
	if err!=nil{return nil,err}
	out:=map[string]typedIRSelectedListPackage{}
	for _,row:=range rows{
		if row.ImportPath==""||out[row.ImportPath].ImportPath!=""{return nil,fmt.Errorf("different selected original row identity")}
		row.Dir,row.Export="",""
		if row.Module!=nil{row.Module.Dir=""}
		out[row.ImportPath]=row
	}
	return out,nil
}

