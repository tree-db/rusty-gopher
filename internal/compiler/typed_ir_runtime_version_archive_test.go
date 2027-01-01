package compiler

import (
    "encoding/json"
    "os"
    "path/filepath"
    "strings"
    "testing"
)

const archiveVersionBaseValue = `package base
func Value() int { return 7 }
`
const archiveVersionMiddleValue = `package middle
import "example.test/base"
func Value() int { return base.Value()+1 }
`
const archiveVersionLocalClosure = `package main
import (
    rt "runtime"
    "example.test/middle"
)
func main(){
    first:=rt.Version()
    second:=(func() string { return (rt.Version)() })()
    println(first,second,middle.Value())
}
`
const archiveVersionBaseDirect = `package base
import . "runtime"
func Text() string { return Version() }
`
const archiveVersionMiddleDirect = `package middle
import "example.test/base"
func Text() string { return base.Text() }
`
const archiveVersionDistinctOwners = `package main
import (
    "runtime"
    "example.test/middle"
)
func main(){println(middle.Text(),runtime.Version())}
`

// These are independently authored ordinary original-module fixtures,
// not the actual application or a source-name grant. The existing
// archive factory authenticates real Go-selected locked module bytes;
// the existing checked fixture runner supplies actual native and
// Go-free debug/release execution on the installed pinned host.
func TestTypedIRRuntimeVersionOrdinaryArchiveNativeParity(t *testing.T) {
    for _,row:=range []struct{name,base,middle,main,stderr string}{
        {"local-direct-and-closure",archiveVersionBaseValue,archiveVersionMiddleValue,archiveVersionLocalClosure,"go1.26.3 go1.26.3 8\n"},
        {"distinct-checked-local-and-donor-owner",archiveVersionBaseDirect,archiveVersionMiddleDirect,archiveVersionDistinctOwners,"go1.26.3 go1.26.3\n"},
    }{t.Run(row.name,func(t *testing.T){
        typedIRNumericProductionParityCheckedFixtureMode(t,"","",nil,strings.Count(row.stderr,"\n"),"",&row.stderr,true,func(t *testing.T)typedIRNumericParityArchiveFixture{
            archiveTestProfile(t)
            variation:=archiveTestVariation{base:row.base,middle:row.middle,main:row.main}
            app:=archiveTestMakeFixture(t,variation)
            cache:=os.Getenv("GOMODCACHE")
            if !filepath.IsAbs(cache){t.Fatal("missing actual selected module cache")}
            sum,err:=os.ReadFile(filepath.Join(app,"go.sum"))
            if err!=nil||len(sum)==0{t.Fatal("missing original archive module checksums",err)}
            inputs:=map[string][]byte{
                filepath.Join(app,"go.mod"):[]byte(variation.mainMod()),
                filepath.Join(app,"go.sum"):sum,
                filepath.Join(app,"same.go"):[]byte(row.main),
                filepath.Join(cache,"example.test/base@v1.0.0/same.go"):[]byte(row.base),
                filepath.Join(cache,"example.test/middle@v1.0.0/same.go"):[]byte(row.middle),
            }
            owners:=map[string]struct{pkg,raw string}{
                "same.go":{"example.test/command",row.main},
                "@modules/example.test/base@v1.0.0/same.go":{"example.test/base",row.base},
                "@modules/example.test/middle@v1.0.0/same.go":{"example.test/middle",row.middle},
            }
            return typedIRNumericParityArchiveFixture{
                root:app,inputs:inputs,mainRust:"src/go/same.rs",
                linkedRust:[]string{"src/go/same.rs","src/go/@modules/example.test/base@v1.0.0/same.rs","src/go/@modules/example.test/middle@v1.0.0/same.rs"},
                verifyEmission:func(t *testing.T,generated string){
                    t.Helper()
                    raw,err:=os.ReadFile(filepath.Join(generated,"go2rust-ordinary-archive-source.json"))
                    var got struct{
                        Schema,GoModSHA,GoSumSHA string
                        Modules []typedIRArchivedModulePin
                        Sources []struct{Go,Package,SHA256 string}
                    }
                    if err!=nil||json.Unmarshal(raw,&got)!=nil||got.Schema!="go2rust-ordinary-archive-source/v1"||
                        got.GoModSHA!=externalSHA([]byte(variation.mainMod()))||got.GoSumSHA!=externalSHA(sum)||
                        len(got.Modules)!=2||len(got.Sources)!=2{t.Fatal("different exact actual archive Version source receipt",err)}
                    seen:=map[string]bool{}
                    for _,src:=range got.Sources{
                        want,ok:=owners[src.Go]
                        if !ok||src.Go=="same.go"||seen[src.Go]||src.Package!=want.pkg||src.SHA256!=externalSHA([]byte(want.raw)){t.Fatal("different source counterpart Version receipt",src)}
                        seen[src.Go]=true
                    }
                    checksums:=map[string]string{}
                    for _,line:=range strings.Split(strings.TrimSuffix(string(sum),"\n"),"\n"){
                        fields:=strings.Fields(line)
                        if len(fields)!=3||checksums[fields[0]+" "+fields[1]]!=""{t.Fatal("different actual fixture lock row",line)}
                        checksums[fields[0]+" "+fields[1]]=fields[2]
                    }
                    if len(checksums)!=4{t.Fatal("different actual selected module lock roster")}
                    for i,m:=range got.Modules{
                        want:=[]string{"example.test/base","example.test/middle"}[i]
                        if m.Path!=want||m.Version!="v1.0.0"||m.Language!=variation.moduleLanguage()||
                            len(m.Packages)!=1||m.Packages[0]!=want||m.Sum!=checksums[want+" v1.0.0"]||
                            m.GoModSum!=checksums[want+" v1.0.0/go.mod"]{t.Fatal("different locked archive Version owners",m)}
                    }
                    // The archived receipt lists cached donors only. The
                    // ordinary source manifest includes local main too.
                    manifestRaw,err:=os.ReadFile(filepath.Join(generated,"go2rust-manifest.json"))
                    var manifest struct{Schema,Backend string;Files []Entry;NotSelected []string `json:"not_selected"`}
                    if err!=nil||json.Unmarshal(manifestRaw,&manifest)!=nil||manifest.Schema!="go2rust-manifest/v1"||
                        manifest.Backend!="typed-ir"||len(manifest.Files)!=len(owners)||len(manifest.NotSelected)!=0{t.Fatal("different actual complete source map",err)}
                    all:=map[string]bool{}
                    for _,f:=range manifest.Files{
                        want,ok:=owners[f.Go]
                        if !ok||all[f.Go]||f.Package!=want.pkg||f.Role!="production"||
                            f.Rust!="src/go/"+strings.TrimSuffix(f.Go,".go")+".rs"||
                            f.SHA256!=externalSHA([]byte(want.raw)){t.Fatal("different actual source mapping",f)}
                        all[f.Go]=true
                    }
                },
            }
        })
    })}
}

// Separate actual checked archive transaction from the ordinary
// nonarchive predicate. The 1.24 language setting also catches
// accidentally treating a source-only Version proof as a historical
// runtime compatibility or startup grant.
func TestTypedIRRuntimeVersionArchiveSourceTransactionAndHistoricalHold(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    archiveTestProfile(t)
    const main=`package main
import ("runtime";"example.test/middle")
func main(){println(runtime.Version(),middle.Value())}
`
    app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveVersionBaseValue,middle:archiveVersionMiddleValue,main:main,language:"1.24"})
    p,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true)
    if err!=nil||p==nil||p.archiveSource==nil||p.archiveSource.compatibility==nil||typedIRMathPureOrdinaryCommand(p,p.StockProfile)||typedIRHasGoSource(p){
        t.Fatal("different actual archived non-GoStmt/ordinary-exclusion discriminator",err)
    }
    q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||stock==nil||stock.runtimeTarget==nil||verifyTypedIR(p)!=nil{t.Fatal("actual archived Version provider source/IR",err)}
    r:=stock.runtimeTarget
    archive:=p.archiveSource
    archiveRaw,err:=archive.sourceReceipt(p)
    if err!=nil||len(archiveRaw)==0{t.Fatal("actual archive source receipt",err)}
    if r.version==nil||r.version.value!=p.StockProfile.GoVersion||r.version.value!="go1.26.3"||
        r.version.archive!=archive||r.version.archiveGraph!=archive.graph||r.version.archiveMain!=p.SourcePackage(p.Function(p.Entry).Package).Type||
        r.version.archiveSourceDigest!=externalSHA(archiveRaw)||r.version.archiveDefaultGODEBUG!=archive.graph.defaultGODEBUG||
        r.version.archiveDefaultGODEBUG==""||
        len(r.versionCalls)!=1||len(r.versionSpans)!=1||len(r.versionFolded)!=0||r.checkConcreteIR()!=nil{t.Fatal("different exact archived Version receipt")}
    check:=func(){
        t.Helper()
        if err:=r.revalidate(p,p.StockProfile);err!=nil||verifyTypedIR(p)!=nil{t.Fatal("actual archived Version source/IR did not restore",err)}
    }
    copied:=*archive
    p.archiveSource=&copied
    bad:=r.revalidate(p,p.StockProfile)
    badConcrete:=r.checkConcreteIR()
    p.archiveSource=archive
    if bad==nil||badConcrete==nil{t.Fatal("copied archived source owner inherited Version receipt")};check()
    originalGraph:=archive.graph
    copiedGraph:=*originalGraph
    archive.graph=&copiedGraph
    bad=r.revalidate(p,p.StockProfile)
    badConcrete=r.checkConcreteIR()
    archive.graph=originalGraph
    if bad==nil||badConcrete==nil{t.Fatal("copied archive graph inherited Version receipt")};check()
    oldMain:=archive.graph.main
    archive.graph.main="example.test/middle"
    bad=r.revalidate(p,p.StockProfile)
    badConcrete=r.checkConcreteIR()
    archive.graph.main=oldMain
    if bad==nil||badConcrete==nil{t.Fatal("different actual archive entry inherited Version receipt")};check()
    oldDefaults:=archive.graph.defaultGODEBUG
    archive.graph.defaultGODEBUG="containermaxprocs=1"
    bad=r.revalidate(p,p.StockProfile)
    badConcrete=r.checkConcreteIR()
    archive.graph.defaultGODEBUG=oldDefaults
    if bad==nil||badConcrete==nil{t.Fatal("different archive defaults inherited Version receipt")};check()
    oldFlags:=archive.env.GOFLAGS
    archive.env.GOFLAGS="-ldflags=-X=runtime.buildVersion=other"
    bad=r.revalidate(p,p.StockProfile)
    archive.env.GOFLAGS=oldFlags
    if bad==nil{t.Fatal("different actual archived linker profile inherited Version receipt")};check()
    file:=filepath.Join(app,"same.go")
    raw,err:=os.ReadFile(file);if err!=nil||string(raw)!=main{t.Fatal("different actual local Version source bytes",err)}
    if err=os.WriteFile(file,append(append([]byte(nil),raw...),[]byte("\n// source changed after Version preparation\n")...),0600);err!=nil{t.Fatal(err)}
    bad=r.revalidate(p,p.StockProfile)
    if err=os.WriteFile(file,raw,0600);err!=nil{t.Fatal(err)}
    if bad==nil{t.Fatal("changed actual archived Version source inherited receipt")};check()
    // The independent historical opaque-import boundary stays exactly
    // where it was. This provider-source proof is not a runnable general
    // historical-archive claim.
    if _,err=archive.compatibilityReceipt(p);err==nil||!strings.Contains(err.Error(),"historical GODEBUG runtime compatibility not proved for direct stock import: runtime"){
        t.Fatal("different unchanged historical direct-stock boundary",err)
    }
    // The production ordinary archive route appends this receipt after
    // emission; direct emitTypedIR alone is not the final public gate.
    if err=archive.appendReceipt(p);err==nil||!strings.Contains(err.Error(),"historical GODEBUG runtime compatibility not proved for direct stock import: runtime")||p.Compiler.files["go2rust-ordinary-archive-source.json"]!=nil{
        t.Fatal("archived Version source proof bypassed final historical archive receipt",err)
    }
}

func TestTypedIRRuntimeVersionArchiveAdjacentRefusals(t *testing.T){
    typedIRErrorsJoinRequireOrdinaryProfile(t,false)
    archiveTestProfile(t)
    for _,row:=range []struct{name,source string}{
        {"retained","`PACKAGE`func main(){f:=runtime.Version; println(f(),middle.Value())}\n"},
        {"initializer","`PACKAGE`var v=runtime.Version(); func main(){println(v,middle.Value())}\n"},
        {"discarded","`PACKAGE`func main(){println(middle.Value()); runtime.Version()}\n"},
        {"source-goroutine","`PACKAGE`func worker(){};func main(){go worker();println(runtime.Version(),middle.Value())}\n"},
        {"other-runtime-state","`PACKAGE`func main(){println(middle.Value(),runtime.Version(),runtime.NumCPU())}\n"},
    }{t.Run(row.name,func(t *testing.T){
        source:=strings.Replace(row.source,"`PACKAGE`","package main\nimport (\"runtime\";\"example.test/middle\")\n",1)
        app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveVersionBaseValue,middle:archiveVersionMiddleValue,main:source})
        p,err:=loadTypedIRWithOrdinaryArchiveIntent(app,".","omit","","","",false,nil,"","",true)
        if err==nil&&p!=nil{
            if row.name=="source-goroutine"&&!typedIRHasGoSource(p){t.Fatal("different genuine authored GoStmt census")}
            q,_,prep:=typedIRErrorsJoinPrepareOrdinary(p);err=prep
            if err==nil&&q!=nil{err=emitTypedIR(p,q)}
        }
        if err==nil{t.Fatal("unproved adjacent archive runtime operation obtained Version ownership")}
    })}
}
