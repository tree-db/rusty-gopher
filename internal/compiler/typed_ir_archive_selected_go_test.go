package compiler

import (
    "bytes"
    "encoding/json"
    "fmt"
    "os"
    "path/filepath"
    "reflect"
    "runtime"
    "slices"
    "strings"
    "testing"
)

func TestTypedIRArchiveSelectedGoInventory(t *testing.T){
    members:=map[string]typedIRArchivedMember{}
    for _,name:=range []string{"chosen.go","other_arm64.go","race_test.go","external_test.go","probe_test.go",".hidden.go","_hidden.go"}{
        capture:=!strings.HasSuffix(name,"_test.go")
        m:=typedIRArchivedMember{captured:capture}
        if capture{m.source=[]byte("data:"+name)}
        members[name]=m
    }
    archive:=&typedIRArchivedModuleSnapshot{members:members}
    row:=typedIRSelectedListPackage{GoPackage:GoPackage{
        ImportPath:"example.test/base",GoFiles:[]string{"chosen.go"},IgnoredGoFiles:[]string{"other_arm64.go","race_test.go"},
        TestGoFiles:[]string{"probe_test.go"},XTestGoFiles:[]string{"external_test.go"},
    },CompiledGoFiles:[]string{"/sealed/chosen.go"}}
    got,err:=typedIRArchiveSelectedGoInventory("/sealed",row,archive,"")
    if err!=nil||len(got)!=1||string(got["chosen.go"])!="data:chosen.go"{t.Fatalf("different strict selected production inventory: %v",err)}
    for _,test:=range []struct{name string; change func(*typedIRSelectedListPackage)}{
        {"unrepresented-production",func(r *typedIRSelectedListPackage){r.IgnoredGoFiles=[]string{"race_test.go"}}},
        {"selected-test",func(r *typedIRSelectedListPackage){r.GoFiles=[]string{"race_test.go"};r.CompiledGoFiles=r.GoFiles}},
        {"selected-hidden",func(r *typedIRSelectedListPackage){r.GoFiles=[]string{".hidden.go"};r.CompiledGoFiles=r.GoFiles}},
        {"duplicate-test",func(r *typedIRSelectedListPackage){r.XTestGoFiles=[]string{"probe_test.go"}}},
        {"missing-test",func(r *typedIRSelectedListPackage){r.TestGoFiles=[]string{"missing_test.go"}}},
        {"outside-compiled",func(r *typedIRSelectedListPackage){r.CompiledGoFiles=[]string{"/other/chosen.go"}}},
        {"different-order",func(r *typedIRSelectedListPackage){r.GoFiles=[]string{"chosen.go","other_arm64.go"};r.CompiledGoFiles=[]string{"other_arm64.go","chosen.go"}}},
    }{
        t.Run(test.name,func(t *testing.T){
            candidate:=row
            test.change(&candidate)
            if got,err:=typedIRArchiveSelectedGoInventory("/sealed",candidate,archive,"");err==nil||got!=nil{
                t.Fatal("invalid selected source metadata bypass")
            }
        })
    }
    for _,comment:=range []string{"//go:build linux && (amd64 || arm64)","// +build linux,amd64","//go:generate ignored-command","//go:generate\tignored-command","// ordinary comment"}{
        if err:=typedIRArchiveSourceComment(comment);err!=nil{t.Fatalf("harmless source metadata refused: %q %v",comment,err)}
    }
    for _,comment:=range []string{"//go:build (linux","//go:linkname f g","//go:embed data","//go:noescape","//line spoof.go:1","/*line spoof.go:1*/"}{
        if err:=typedIRArchiveSourceComment(comment);err==nil{t.Fatalf("unproved directive accepted: %q",comment)}
    }
}

func archiveTestSelectedGoCase(t *testing.T)archiveTestStartupCase{
    t.Helper()
    rows:=[]struct{name,body,sha string}{
        {"old.go","//go:build go1.21\n\npackage base\n\nfunc OldLoop() int {\n var fs []func() int\n for i := 0; i < 3; i++ { fs = append(fs, func() int { return i }) }\n return fs[0]()*100 + fs[1]()*10 + fs[2]()\n}\n","bcd72f9316943f2571f34d0062b25c3d607663435b258690325a93c2636eb112"},
        {"new.go","//go:build go1.22\n\npackage base\n\nfunc NewLoop() int {\n var fs []func() int\n for i := 0; i < 3; i++ { fs = append(fs, func() int { return i }) }\n return fs[0]()*100 + fs[1]()*10 + fs[2]()\n}\n","cc0fe617f449c3ae9db024a70c04c81f2820d357be2121fbb1a100d265075cd6"},
        {"platform_amd64.go","package base\n\nconst Platform = 64\n","7af63a4b437836e9c25eb2401f0af31b08d99bd14400ad7f8dfbbff033e056fb"},
        {"platform_arm64.go","package base\n\nconst Platform = 128\n","62a0603199c71e6c7110e6e35e95eb1dc3fb8d664878a8efd85b179f7a363eae"},
        {"tools.go","//go:build tools\n\npackage base\n\nconst ToolOnly = 1\n","5bff341b321ee5ebd66e731df76514af7e8ce0a0d59fa942b097c1e42d4cc80a"},
        {"race_test.go","//go:build race\n\npackage base\n","780622331415eef07e692edefb1e3e56424216c54832c38cd9cc624e78f401d3"},
        {"probe_test.go","package base\n","057832e214e3982112b026cc1c0096580e8310d86c6343c328ee53791fe86824"},
        {"external_test.go","package base_test\n","e9f438c313269b08833b4fb7e15435dbfaa110d1cf3ef5e3fc81c410a306ae83"},
        {".hidden.go","package base\n\nconst Hidden = 99\n","fd16773fdc57946663c67642d2b0d86a5873d4d9f55521a0cd246579f8ce0147"},
        {"entry_tag.go","//go:build linux && amd64\n\npackage main\n\nfunc TagOK() int { return 26 }\n","e3c5d231339b04c5598ddf96c14fc956d33dbde51284ec023ac263336a75c26b"},
    }
    var donors,local []archiveTestMember
    for _,row:=range rows{
        if externalSHA([]byte(row.body))!=row.sha{t.Fatalf("different independent frozen selected source %s",row.name)}
        member:=archiveTestMember{row.name,row.body}
        if row.name=="entry_tag.go"{local=append(local,member)}else{donors=append(donors,member)}
    }
    middle:=archiveTestMiddle+"\nfunc OldSelectedLoop() int { return base.OldLoop() }\nfunc NewSelectedLoop() int { return base.NewLoop() }\nfunc PlatformSelected() int { return base.Platform }\n"
    main:=strings.Replace(archiveTestMain,"func main(){ middle.Run(n) }","func main(){ middle.Report(\"old file loop\", middle.OldSelectedLoop()); middle.Report(\"new file loop\", middle.NewSelectedLoop()); middle.Report(\"platform\", middle.PlatformSelected()); middle.Report(\"entry tag\", TagOK()); middle.Run(n) }",1)
    output:=strings.Replace(archiveTestOutput,"entry 238\n","old file loop 333\nnew file loop 12\nplatform 64\nentry tag 26\nentry 238\n",1)
    return archiveTestStartupCase{"actual-selected-go-variants",archiveTestVariation{
        base:archiveTestBase,middle:middle,main:main,baseMembers:donors,localMembers:local,output:output,
    },""}
}
func archiveTestSelectedGoMetadata(t *testing.T,raw []byte)map[string][]string{
    t.Helper()
    selected,err:=typedIRArchiveSelectedRows(raw);if err!=nil{t.Fatal(err)}
    actual:=map[string]typedIRSelectedListPackage{}
    for _,row:=range selected{if !row.Standard{actual[row.ImportPath]=row}}
    if len(actual)!=3{t.Fatal("different actual selected source owner roster")}
    expected:=map[string][]string{
        "example.test/base":{"new.go","old.go","platform_amd64.go","same.go"},
        "example.test/middle":{"same.go"},
        "example.test/command":{"entry_tag.go","same.go"},
    }
    for owner,files:=range expected{
        row,ok:=actual[owner]
        compiled,err:=typedIRStockInventoryNames(row.Dir,row.CompiledGoFiles,true)
        if !ok||err!=nil||!slices.Equal(row.GoFiles,files)||!slices.Equal(compiled,files)||typedIRArchivedForeign(row.GoPackage){
            t.Fatalf("different actual selected/compiled production metadata: %s %+v",owner,row.GoPackage)
        }
        if owner=="example.test/base"{
            if !slices.Equal(row.IgnoredGoFiles,[]string{"platform_arm64.go","race_test.go","tools.go"})||
                !slices.Equal(row.TestGoFiles,[]string{"probe_test.go"})||!slices.Equal(row.XTestGoFiles,[]string{"external_test.go"}){
                t.Fatalf("different actual selected/ignored test metadata: %+v",row.GoPackage)
            }
        }else if len(row.IgnoredGoFiles)+len(row.TestGoFiles)+len(row.XTestGoFiles)!=0{t.Fatal("unexpected alternate source metadata")}
    }
    return expected
}
func archiveTestSelectedGoFileVersions(t *testing.T,app string)[]byte{
    t.Helper()
    p,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true)
    if err!=nil||p==nil||p.archiveSource==nil{t.Fatalf("different actual checked selected source: %v",err)}
    expected:=map[string]string{"old.go":"go1.21","new.go":"go1.22"}
    proof:=map[string]string{}
    owner:=p.Compiler.pkgs["example.test/base"]
    if owner==nil{t.Fatal("missing selected base owner")}
    for _,source:=range owner.Files{
        leaf:=filepath.Base(p.Compiler.fs.PositionFor(source.Pos(),false).Filename)
        if want,ok:=expected[leaf];ok{
            version:=owner.Info.FileVersions[source]
            if version!=want{t.Fatalf("different actual checked file language %s: %s",leaf,version)}
            proof[leaf]=version
        }
    }
    if len(proof)!=len(expected){t.Fatal("missing selected file-version receipt")}
    raw,err:=json.Marshal(proof)
    if err!=nil{t.Fatal(fmt.Errorf("selected file language proof: %w",err))}
    return raw
}

func archiveTestSelectedGoFixedCase(t *testing.T)archiveTestStartupCase{
    t.Helper()
    // Distinct independent source witness: only the two file-language
    // closure slots differ. The original frozen slice/append case and
    // its actual heap-growth refusal are never rewritten or replayed.
    row:=archiveTestSelectedGoCase(t)
    row.name="actual-selected-go-fixed-slots"
    variants:=map[string]struct{body,sha string}{
        "old.go":{"//go:build go1.21\n\npackage base\n\nfunc OldLoop() int {\n var fs [3]func() int\n for i := 0; i < 3; i++ { fs[i] = func() int { return i } }\n return fs[0]()*100 + fs[1]()*10 + fs[2]()\n}\n","fb4033a1297f539db749fee9444471ff9f6923481a65c7944d557acf5a69f468"},
        "new.go":{"//go:build go1.22\n\npackage base\n\nfunc NewLoop() int {\n var fs [3]func() int\n for i := 0; i < 3; i++ { fs[i] = func() int { return i } }\n return fs[0]()*100 + fs[1]()*10 + fs[2]()\n}\n","e35668fc47b689c40a49b11f9f9b871b3cb25b04b18c6cf9b4bb31c5bb10af68"},
    }
    count:=0
    for i,member:=range row.variation.baseMembers{
        if fixed,ok:=variants[member.name];ok{
            if member.body==fixed.body||externalSHA([]byte(fixed.body))!=fixed.sha{t.Fatal("different independent fixed-slot source")}
            row.variation.baseMembers[i].body=fixed.body
            count++
        }
    }
    if count!=len(variants){t.Fatal("missing frozen fixed-slot source members")}
    return row
}
func TestTypedIRArchiveSelectedGoOriginalSourceCheck(t *testing.T){
    if runtime.Version()!="go1.26.3"||(runtime.GOOS!="linux"&&runtime.GOOS!="darwin"){t.Skip("pinned Go1.26.3 Unix archive source profile")}
    archiveTestProfile(t)
    original:=archiveTestSelectedGoCase(t)
    app:=archiveTestMakeFixture(t,original.variation)
    raw,err:=typedIRGoCommandOutput(typedIRGoCommand(app,"list","-mod=readonly","-deps","-compiled","-json","."),"list")
    if err!=nil{t.Fatal(err)}
    archiveTestSelectedGoMetadata(t,raw)
    if path:=os.Getenv("RG_ORDINARY_ARCHIVE_SELECTED_PRIOR_SOURCE_METADATA");path!=""{
        actual,err:=filepath.EvalSymlinks(path)
        if err!=nil||actual!=path||!filepath.IsAbs(path){t.Fatal("different retained original source metadata path")}
        old,err:=os.ReadFile(path)
        if err!=nil||len(old)!=124113||externalSHA(old)!="f873fb5693b7a03c2f5e546a3e1f144a3a4a03e4c9e71e81374479d1565187de"{t.Fatal("different exact prior selected metadata bytes")}
        prior,err:=archiveTestNormalizedSelected(old)
        current,err2:=archiveTestNormalizedSelected(raw)
        if err!=nil||err2!=nil||!reflect.DeepEqual(prior,current){t.Fatalf("original source-only selection differs from prior actual native: %v %v",err,err2)}
    }
    // Actual Go source graph, not native application execution and no
    // attempt to lower the previously measured unsupported append.
    proof:=archiveTestSelectedGoFileVersions(t,app)
    t.Logf("original frozen source-only checked file versions %s; no native or Rust application execution",proof)
}

type archiveTestSelectedFixedPin struct{bytes int;sha string}
var archiveTestSelectedFixedPins=map[string]archiveTestSelectedFixedPin{
    "actual-selected-go-fixed-slots-checked-file-versions.json":{37,"5ceea729efcaeb5b8072bf82da6739b75eadea6466aaa4b0acbb5a9134c80487"},
    "actual-selected-go-fixed-slots-go.stdout":{152,"76e868b9847815ec7289e762641fdd153445f693cefab96a48f000d632b1d3b3"},
    "actual-selected-go-fixed-slots-selected-go-metadata.stdout":{124113,"a7a150017068f5cee223c77ae0e0fb61439191e9aca69cfe17b25da932e392bc"},
    "actual-selected-go-fixed-slots-translate.stdout":{45,"836a13b4bcbe8a1a475f66cdb1536274acd15ca90f7de48d42eedfcaf53b1841"},
    "actual-selected-go-fixed-slots-go-build.status":{2,"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"},
    "actual-selected-go-fixed-slots-go.status":{2,"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"},
    "actual-selected-go-fixed-slots-selected-go-metadata.status":{2,"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"},
    "actual-selected-go-fixed-slots-translate.status":{2,"9a271f2a916b0b6ee6cecb2426f0b3206ef074578be55d9bc94f6f3fe3ab86aa"},
    "actual-selected-go-fixed-slots-go-build.stdout":{0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
    "actual-selected-go-fixed-slots-go-build.stderr":{0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
    "actual-selected-go-fixed-slots-go.stderr":{0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
    "actual-selected-go-fixed-slots-selected-go-metadata.stderr":{0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
    "actual-selected-go-fixed-slots-translate.stderr":{0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855"},
    "actual-selected-go-fixed-slots-original-donor-0.bin":{181,"fb4033a1297f539db749fee9444471ff9f6923481a65c7944d557acf5a69f468"},
    "actual-selected-go-fixed-slots-original-donor-1.bin":{181,"e35668fc47b689c40a49b11f9f9b871b3cb25b04b18c6cf9b4bb31c5bb10af68"},
    "actual-selected-go-fixed-slots-original-donor-2.bin":{34,"7af63a4b437836e9c25eb2401f0af31b08d99bd14400ad7f8dfbbff033e056fb"},
    "actual-selected-go-fixed-slots-original-donor-3.bin":{35,"62a0603199c71e6c7110e6e35e95eb1dc3fb8d664878a8efd85b179f7a363eae"},
    "actual-selected-go-fixed-slots-original-donor-4.bin":{51,"5bff341b321ee5ebd66e731df76514af7e8ce0a0d59fa942b097c1e42d4cc80a"},
    "actual-selected-go-fixed-slots-original-donor-5.bin":{30,"780622331415eef07e692edefb1e3e56424216c54832c38cd9cc624e78f401d3"},
    "actual-selected-go-fixed-slots-original-donor-6.bin":{13,"057832e214e3982112b026cc1c0096580e8310d86c6343c328ee53791fe86824"},
    "actual-selected-go-fixed-slots-original-donor-7.bin":{18,"e9f438c313269b08833b4fb7e15435dbfaa110d1cf3ef5e3fc81c410a306ae83"},
    "actual-selected-go-fixed-slots-original-donor-8.bin":{32,"fd16773fdc57946663c67642d2b0d86a5873d4d9f55521a0cd246579f8ce0147"},
    "actual-selected-go-fixed-slots-original-local-0.bin":{72,"e3c5d231339b04c5598ddf96c14fc956d33dbde51284ec023ac263336a75c26b"},
}
func archiveTestSelectedFixedRetained(t *testing.T,dir string)map[string][]byte{
    t.Helper()
    actual,err:=filepath.EvalSymlinks(dir)
    if err!=nil||actual!=dir||!filepath.IsAbs(dir){t.Fatal("different canonical retained fixed-slot evidence directory")}
    entries,err:=os.ReadDir(dir)
    if err!=nil||len(entries)!=len(archiveTestSelectedFixedPins){t.Fatal("different exact retained fixed-slot evidence roster")}
    result:=map[string][]byte{}
    for _,entry:=range entries{
        pin,ok:=archiveTestSelectedFixedPins[entry.Name()]
        if !ok||!entry.Type().IsRegular(){t.Fatal("unowned retained fixed-slot evidence")}
        raw,err:=os.ReadFile(filepath.Join(dir,entry.Name()))
        if err!=nil||len(raw)!=pin.bytes||externalSHA(raw)!=pin.sha{t.Fatalf("different retained fixed-slot source/native receipt: %s",entry.Name())}
        result[entry.Name()]=raw
    }
    return result
}
func archiveTestSelectedFixedJoinRetained(t *testing.T,prior map[string][]byte,app,cache string,v archiveTestVariation,selected []byte){
    t.Helper()
    const name="actual-selected-go-fixed-slots"
    old,err:=archiveTestNormalizedSelected(prior[name+"-selected-go-metadata.stdout"])
    now,err2:=archiveTestNormalizedSelected(selected)
    if err!=nil||err2!=nil||!reflect.DeepEqual(old,now){t.Fatalf("different actual fixed-slot selected native metadata: %v %v",err,err2)}
    for i,member:=range v.baseMembers{
        raw,err:=os.ReadFile(filepath.Join(cache,"example.test/base@v1.0.0",member.name))
        if err!=nil||!bytes.Equal(raw,prior[fmt.Sprintf("%s-original-donor-%d.bin",name,i)]){t.Fatal("different retained original fixed-slot donor bytes")}
    }
    for i,member:=range v.localMembers{
        raw,err:=os.ReadFile(filepath.Join(app,member.name))
        if err!=nil||!bytes.Equal(raw,prior[fmt.Sprintf("%s-original-local-%d.bin",name,i)]){t.Fatal("different retained original fixed-slot local bytes")}
    }
}
