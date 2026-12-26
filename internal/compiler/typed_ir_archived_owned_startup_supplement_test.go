package compiler

import (
    "bytes"
    "encoding/json"
    "go/ast"
    "go/token"
    "go/types"
    "strings"
    "testing"
)

func typedIRArchivedOwnedStartupDecoderFixture()typedIRArchivedOwnedStartupSupplement{
    // Closed schema controls only; no source authenticity or runtime
    // permission is created by these intentionally artificial pins.
    d:=strings.Repeat("a",64)
    pkg:="example.test/base";file:="@modules/example.test/base@v1.0.0/probe.go"
    src:=typedIRArchivedOwnedStartupSourceSpec{Package:pkg,NativePackageIndex:0,RootKind:"explicit_init_function",RootOrdinal:0,
        RootOwner:"go.source-region/v1:"+pkg+"#"+file+":50",RootGoFile:file,RootGoSHA256:d,RootSHA256:d,CallStart:60,CallEnd:67,CallSHA256:d,
        BodylessID:"go.func/v1:"+pkg+"#probe",BodylessGoFile:file,BodylessGoSHA256:d,BodylessDeclarationSHA256:d,
        BodylessStart:10,BodylessEnd:30,GoSignature:"func() (bool, bool)",GlobalIDs:[]string{"go.global/v1:"+pkg+"#x","go.global/v1:"+pkg+"#y"},
        GlobalDeclarationSHA256:[]string{d,d},ResultCount:2}
    object:=typedIRArchivedOwnedStartupObjectSpec{AssemblyGoPath:"@modules/example.test/base@v1.0.0/native_amd64.s",AssemblySHA256:d,
        AssemblyBytes:100,ArchiveSHA256:d,ArchiveBytes:1000,ObjectMember:"native_amd64.o",ObjectSHA256:d,ObjectBytes:100,
        NMSHA256:d,OwnTextSymbol:"example.test/base.probe"}
    hand:=typedIRArchivedOwnedStartupHandSpec{RustFile:"probe.rs",RustSHA256:d,RustSymbol:"probe"}
    return typedIRArchivedOwnedStartupSupplement{Schema:typedIROwnedV12Schema,SourcePolicy:typedIROwnedV12SourcePolicy,
        SourceManifestFile:"adapters.json",SourceManifestSHA256:d,StartupAdapters:[]typedIRArchivedOwnedStartupAdapterSpec{{src,object,hand}}}
}
func TestTypedIRArchivedOwnedStartupSupplementClosedDecoder(t *testing.T){
    m:=typedIRArchivedOwnedStartupDecoderFixture()
    raw,err:=json.Marshal(m);if err!=nil{t.Fatal(err)}
    got,err:=typedIRDecodeArchivedOwnedStartupSupplement(raw)
    if err!=nil||got==nil||len(got.StartupAdapters)!=1||got.StartupAdapters[0].Source.ResultCount!=2||
        got.SourceManifestFile!="adapters.json"{t.Fatalf("different explicit startup supplement decode: %v %v",got,err)}
    for _,pair:=range []struct{old,new string}{
        {`"native_package_index":0`,`"native_package_index":null`},
        {`"root_ordinal":0`,`"root_ordinal":null`},
        {`"source_manifest_file":"adapters.json"`,`"source_manifest_file":"../adapters.json"`},
        {`"bool_result_count":2`,`"bool_result_count":3`},
        {`"object_member":"native_amd64.o"`,`"object_member":"wrong.o"`},
        {`"rust_file":"probe.rs"`,`"rust_file":"../probe.rs"`},
        {`"root_kind":"explicit_init_function"`,`"root_kind":"unproved_ordinary_body"`},
        {`"rust_symbol":"probe"`,`"rust_symbol":"probe","arbitrary_authority":true`},
        {`"schema":"go2rust-manual-adapters/v12"`,`"schema":"go2rust-manual-adapters/v11"`},
    }{
        if bytes.Count(raw,[]byte(pair.old))!=1{t.Fatalf("different focused decoder test anchor: %s",pair.old)}
        bad:=bytes.Replace(raw,[]byte(pair.old),[]byte(pair.new),1)
        if _,err=typedIRDecodeArchivedOwnedStartupSupplement(bad);err==nil{t.Fatalf("unproved supplement admitted: %s",pair.new)}
    }
    m.StartupAdapters=append(m.StartupAdapters,m.StartupAdapters[0])
    bad,err:=json.Marshal(m);if err!=nil{t.Fatal(err)}
    if _,err=typedIRDecodeArchivedOwnedStartupSupplement(bad);err==nil{t.Fatal("duplicate exact bodyless/startup identity admitted")}
}

func TestTypedIRArchivedOwnedStartupSupplementExactUsePointer(t *testing.T){
    // Unit-level exact pointer gate. Production can only obtain a plan
    // from actual checked source/object/hand transaction validation.
    pkg:=types.NewPackage("example.test/base","base")
    sig:=types.NewSignatureType(nil,nil,nil,types.NewTuple(),types.NewTuple(
        types.NewVar(token.NoPos,pkg,"x",types.Typ[types.Bool]),types.NewVar(token.NoPos,pkg,"y",types.Typ[types.Bool])),false)
    fn:=types.NewFunc(token.NoPos,pkg,"probe",sig)
    other:=types.NewFunc(token.NoPos,pkg,"probe",sig)
    use:=ast.NewIdent("probe");call:=&ast.CallExpr{Fun:use}
    spec:=typedIRArchivedOwnedStartupDecoderFixture().StartupAdapters[0]
    receipt:=typedIRArchivedOwnedStartupAdapterReceipt{Source:spec.Source,Object:spec.Object,Hand:spec.Hand,Status:"source_bound_startup_only_observation_no_provider_or_execution"}
    bind:=&typedIRArchivedOwnedStartupAdapterBinding{origin:fn,use:use,call:call,source:&typedIRSelectedBodylessReceipt{origin:fn,id:spec.Source.BodylessID},receipt:receipt}
    plan:=&typedIRArchivedOwnedStartupAdapterPlan{program:&IRProgram{},Receipts:[]typedIRArchivedOwnedStartupAdapterReceipt{receipt},
        byOrigin:map[*types.Func]*typedIRArchivedOwnedStartupAdapterBinding{fn:bind}}
    if id,ok:=plan.checkUse(fn,use);!ok||id!=spec.Source.BodylessID{t.Fatal("different exact observed startup use")}
    for _,n:=range []ast.Node{nil,ast.NewIdent("probe"),call}{
        if _,ok:=plan.checkUse(fn,n);ok{t.Fatal("unbound source position admitted")}
    }
    if _,ok:=plan.matchOrigin(other);ok{t.Fatal("unbound same-spelled function identity admitted")}
    if _,ok:=plan.checkUse(other,use);ok{t.Fatal("different actual function identity admitted")}
}
