package compiler

import(
    "encoding/json"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

const typedIRProjectedGetAppendNeutralModule="example.test/appendprobe"

// One actual checked source graph and common IR transaction for the
// original eight-statement generic append control. Both lower source
// methods remain present and checked; the separate component emitter
// uses explicit hand boundaries and the actual typed result slots.
func TestTypedIRProjectedGetAppendNeutralActualSource(t *testing.T){
    dir:=filepath.Join("..","..","testdata","typed_ir","projected_get_append_neutral")
    raw,e:=os.ReadFile(filepath.Join(dir,"source-custody.json"))
    if e!=nil{t.Fatal(e)}
    var m typedIRProjectedGetNeutralSourceManifest
    if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
    if m.Schema!="go2rust-neutral-projected-get-append-source-custody/v1"||m.SourceScope!="ordinary_local_checked_source_only_no_runtime_or_provider_authority"||
        m.Module!=typedIRProjectedGetAppendNeutralModule||m.Entry!="."||m.RuntimeAuthority||m.ApplicationExecuted||
        len(m.SourceRoles.SourceErrorRoles)!=2||len(m.SourceRoles.Declarations)!=6||!m.ObservationScope.LiteralNilDestinationOnly||
        m.ObservationScope.RawValueMaximum!=65536||m.ObservationScope.WrappedErrorProvider||m.ObservationScope.OtherDestinationSupported||
        !m.ObservationScope.SourceOnlyNoExpectedOutput{t.Fatal("wrong exact neutral GetAppend source custody and bounded profile")}
    root:=t.TempDir()
    allowed:=map[string]bool{"go.mod":true,"main.go":true}
    if len(m.Files)!=len(allowed){t.Fatal("different actual neutral source roster")}
    for _,r:=range m.Files{
        if !allowed[r.Path]||r.FixturePath!=r.Path+".txt"{t.Fatal("different neutral source fixture path")}
        delete(allowed,r.Path)
        data,e:=os.ReadFile(filepath.Join(dir,r.FixturePath))
        if e!=nil||len(data)!=r.Bytes||typedIRManualDigest(data)!=r.SHA{t.Fatal("actual exact neutral fixture source",r.Path,e)}
        if e=os.WriteFile(filepath.Join(root,r.Path),data,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil||p.archiveSource!=nil||p.manualPlan!=nil||p.ownedV7!=nil||p.selectedSourceDispositions!=nil{
        t.Fatal("actual distinct ordinary checked source",e)
    }
    typedIRProjectedGetNeutralDeclarationPins(t,p,m)
    pkg:=p.Compiler.pkgs[m.Module]
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||len(pkg.Type.Imports())!=1{t.Fatal("actual checked neutral source package")}
    errorsPkg:=pkg.Type.Imports()[0]
    if errorsPkg.Path()!="errors"||!p.StockPaths[errorsPkg.Path()]{t.Fatal("actual selected canonical errors package")}
    newFn,_:=errorsPkg.Scope().Lookup("New").(*types.Func)
    missing,missingSpec:=typedIRProjectedGetNeutralRootSource(t,p,pkg,"Missing",newFn,m)
    other,otherSpec:=typedIRProjectedGetNeutralRootSource(t,p,pkg,"Other",newFn,m)
    if missing.GlobalID==other.GlobalID||missing.Text!="same"||other.Text!="same"||missing.constructor!=other.constructor{
        t.Fatal("actual distinct checked same-text singleton identities")
    }
    scope:=pkg.Type.Scope()
    owner:=scope.Lookup("Reader").Type().(*types.Named)
    location:=scope.Lookup("Location").Type().(*types.Named)
    revision:=scope.Lookup("Revision").Type()
    missingVar:=scope.Lookup("Missing").(*types.Var)
    stats:=scope.Lookup("record").(*types.Func)
    guard:=scope.Lookup("StatsEnabled").(*types.Const)
    methods:=map[string]*types.Func{}
    for i:=0;i<owner.NumMethods();i++{fn:=owner.Method(i);methods[fn.Name()]=fn}
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual neutral GetAppend graph",e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual common neutral GetAppend IR",e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual verified neutral GetAppend IR",e)}
    ids:=b.Graph.byOrigin[methods["GetAppend"]]
    if len(ids)!=1{t.Fatal("actual unique checked GetAppend method")}
    f:=p.Function(b.functions[ids[0]])
    flags:=&typedIRArchivedNilAppendCapacitySpec{TombstoneFlag:2,PointerFlag:1}
    proof,e:=typedIRArchivedGetAppendProjectedIRFor(p,p,b,f,methods["view"],methods["pointer"],stats,missingVar,guard,location,revision,flags,true)
    if e!=nil||proof==nil{t.Fatal("actual checked whole GetAppend source/IR",e)}
    capacity,e:=typedIRArchivedNilByteSpreadCapacityFor(p,m.ObservationScope.RawValueMaximum)
    if e!=nil||capacity==nil{t.Fatal("actual selected default nil-byte-spread capacity source",e)}
    missingRoot,e:=typedIRNeutralCheckedSingletonErrorRootIRFor(p,b,missing,missingSpec)
    if e!=nil{t.Fatal("actual selected Missing singleton and original store",e)}
    otherRoot,e:=typedIRNeutralCheckedSingletonErrorRootIRFor(p,b,other,otherSpec)
    if e!=nil{t.Fatal("actual selected Other singleton and original store",e)}
    provider,e:=typedIRProjectedHasNeutralErrorProviderFor(p,b,[]*typedIRArchivedCheckedSingletonErrorIR{missingRoot,otherRoot})
    if e!=nil||provider==nil{t.Fatal("actual selected neutral canonical error constructors",e)}
    typedIRProjectedGetAppendNeutralCompile(t,p,b,proof,capacity,missingRoot,otherRoot,provider)
}
