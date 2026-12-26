package compiler

// One actual ordinary, multi-package neutral Get source/IR transaction.
// Its explicit generated owner/child and direct lower source are checked
// in the same completed q/p. The renderer and actual Go/Rust observers
// are separate, and no expected output is an input here.
import(
    "encoding/json"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

const typedIRProjectedGetNeutralModule="example.test/getprobe"

type typedIRProjectedGetNeutralDeclarationPin struct{
    ID string `json:"id"`
    GoFile string `json:"go_file"`
    GoSHA256 string `json:"go_sha256"`
    DeclarationStart int `json:"declaration_start"`
    DeclarationEnd int `json:"declaration_end"`
    DeclarationSHA256 string `json:"declaration_sha256"`
    BodyStart int `json:"body_start"`
    BodyEnd int `json:"body_end"`
    BodySHA256 string `json:"body_sha256"`
}
type typedIRProjectedGetNeutralSourceManifest struct{
    Schema string `json:"schema"`
    SourceScope string `json:"source_scope"`
    Module string `json:"module"`
    Entry string `json:"entry"`
    Files []typedIRProjectedHasNeutralFile `json:"files"`
    RuntimeAuthority bool `json:"runtime_authority"`
    ApplicationExecuted bool `json:"application_executed"`
    SourceRoles struct{
        SourceErrorRoles []typedIRArchivedCheckedSingletonErrorSpec `json:"source_error_roles"`
        Declarations []typedIRProjectedGetNeutralDeclarationPin `json:"declarations"`
    } `json:"source_roles"`
    ObservationScope struct{
        LiteralNilDestinationOnly bool `json:"literal_nil_destination_only"`
        RawValueMaximum int `json:"raw_value_maximum"`
        WrappedErrorProvider bool `json:"wrapped_error_provider"`
        OtherDestinationSupported bool `json:"other_destination_supported"`
        SourceOnlyNoExpectedOutput bool `json:"source_only_no_expected_output"`
    } `json:"observation_scope"`
}

func typedIRProjectedGetNeutralFixture(t *testing.T)(map[string]string,typedIRProjectedGetNeutralSourceManifest){
    t.Helper()
    dir:="../../testdata/typed_ir/projected_get_neutral"
    raw,e:=os.ReadFile(filepath.Join(dir,"source-custody.json"));if e!=nil{t.Fatal(e)}
    var m typedIRProjectedGetNeutralSourceManifest
    if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
    if m.Schema!="go2rust-neutral-projected-get-source-custody/v1"||m.SourceScope!="ordinary_local_checked_source_only_no_runtime_or_provider_authority"||
        m.Module!=typedIRProjectedGetNeutralModule||m.Entry!="./cmd/probe"||m.RuntimeAuthority||m.ApplicationExecuted||
        len(m.SourceRoles.SourceErrorRoles)!=3||len(m.SourceRoles.Declarations)!=10||
        !m.ObservationScope.LiteralNilDestinationOnly||m.ObservationScope.RawValueMaximum!=65536||
        m.ObservationScope.WrappedErrorProvider||m.ObservationScope.OtherDestinationSupported||!m.ObservationScope.SourceOnlyNoExpectedOutput{
        t.Fatal("wrong exact neutral Get source custody and bounded profile")
    }
    allowed:=map[string]bool{"go.mod":true,"gate/gate.go":true,"lookup/lookup.go":true,"cmd/probe/main.go":true}
    out:=map[string]string{}
    if len(m.Files)!=len(allowed){t.Fatal("different exact neutral Get source file roster")}
    for _,r:=range m.Files{
        if !allowed[r.Path]||r.FixturePath!=r.Path+".txt"{t.Fatal("different exact neutral Get fixture source path")}
        delete(allowed,r.Path)
        b,e:=os.ReadFile(filepath.Join(dir,filepath.FromSlash(r.FixturePath)));if e!=nil{t.Fatal(e)}
        if r.Bytes!=len(b)||typedIRManualDigest(b)!=r.SHA{t.Fatal("changed exact neutral Get source bytes",r.Path)}
        out[r.Path]=string(b)
    }
    return out,m
}

func typedIRProjectedGetNeutralDeclarationPins(t *testing.T,p *IRProgram,m typedIRProjectedGetNeutralSourceManifest){
    t.Helper()
    expected:=map[string]typedIRProjectedGetNeutralDeclarationPin{}
    for _,r:=range m.SourceRoles.Declarations{
        if r.ID==""||expected[r.ID].ID!=""{t.Fatal("unique neutral checked declaration source pin")}
        expected[r.ID]=r
    }
    for _,file:=range p.Files[1:]{
        if file.AST==nil{t.Fatal("actual checked physical source")}
        for _,raw:=range file.AST.Decls{
            d,ok:=raw.(*ast.FuncDecl);if !ok||d.Body==nil{continue}
            row,e:=typedIRDiagnosticDeclarationFor(p,file.ID,d)
            if e!=nil{t.Fatal("actual checked neutral declaration identity",e)}
            pin,ok:=expected[row.ID]
            if !ok{t.Fatal("unexpected actual neutral checked source declaration",row.ID)}
            ds,bs:=p.SpanNode(d),p.SpanNode(d.Body)
            if row.GoFile!=pin.GoFile||row.GoSHA256!=pin.GoSHA256||row.DeclarationSHA256!=pin.DeclarationSHA256||
                row.BodySHA256!=pin.BodySHA256||ds.File!=file.ID||bs.File!=file.ID||
                ds.Start!=pin.DeclarationStart||ds.End!=pin.DeclarationEnd||bs.Start!=pin.BodyStart||bs.End!=pin.BodyEnd{
                t.Fatal("different actual neutral Get source declaration/body pin",row.ID)
            }
            delete(expected,row.ID)
        }
    }
    if len(expected)!=0{t.Fatal("missing exact neutral Get checked declaration roster",expected)}
}

func typedIRProjectedGetNeutralRootSource(t *testing.T,p *IRProgram,pkg *Package,name string,newFn *types.Func,
    m typedIRProjectedGetNeutralSourceManifest)(*typedIRArchivedCheckedSingletonErrorSource,typedIRArchivedCheckedSingletonErrorSpec){
    t.Helper()
    v,ok:=pkg.Type.Scope().Lookup(name).(*types.Var)
    if !ok||newFn==nil{t.Fatal("actual original neutral root source and constructor")}
    checked,e:=typedIRArchivedCheckedSingletonErrorSourceFor(pkg.Type,pkg.Info,pkg.Files,v,newFn)
    if e!=nil{t.Fatal(e)}
    var spec *typedIRArchivedCheckedSingletonErrorSpec
    for i:=range m.SourceRoles.SourceErrorRoles{
        r:=&m.SourceRoles.SourceErrorRoles[i]
        if r.Package==pkg.Type.Path()&&r.Variable==name{if spec!=nil{t.Fatal("duplicate exact neutral singleton role")};spec=r}
    }
    if spec==nil{t.Fatal("missing exact neutral singleton source role")}
    ds,rs:=p.SpanNode(checked.declaration),p.SpanNode(checked.call)
    if ds.File==0||ds.File!=rs.File||int(ds.File)>=len(p.Files){t.Fatal("actual source singleton physical file")}
    file:=p.Files[ds.File]
    if file.Path!=spec.GoFile||typedIRManualDigest(file.Source)!=spec.GoSHA256||ds.Start<0||ds.End<=ds.Start||ds.End>len(file.Source)||
        rs.Start<ds.Start||rs.End<=rs.Start||rs.End>ds.End||typedIRManualDigest(file.Source[ds.Start:ds.End])!=spec.DeclarationSHA256||
        typedIRManualDigest(file.Source[rs.Start:rs.End])!=spec.RHSSHA256{t.Fatal("actual exact neutral Get singleton source identity")}
    return checked,*spec
}

func TestTypedIRProjectedGetNeutralActualSource(t *testing.T){
    files,m:=typedIRProjectedGetNeutralFixture(t)
    // The existing helper merely materializes the supplied ordinary module
    // in a fresh temp directory and loads its actual checked ASTs.
    p:=typedIRProjectedHasNeutralLoad(t,files)
    typedIRProjectedGetNeutralDeclarationPins(t,p,m)
    gate,lookup:=p.Compiler.pkgs[m.Module+"/gate"],p.Compiler.pkgs[m.Module+"/lookup"]
    if gate==nil||lookup==nil||gate.Type==nil||lookup.Type==nil||gate.Info==nil||lookup.Info==nil{t.Fatal("actual ordinary neutral Get checked package objects")}
    imported:=false
    var errorsPkg *types.Package
    for _,dep:=range gate.Type.Imports(){if dep==lookup.Type{imported=true};if dep.Path()=="errors"{errorsPkg=dep}}
    if !imported||errorsPkg==nil{t.Fatal("actual original shared checked child and stock error package")}
    sameErrors:=false
    for _,dep:=range lookup.Type.Imports(){if dep==errorsPkg{sameErrors=true}}
    if !sameErrors{t.Fatal("same actual canonical checked stock error package")}
    newFn,_:=errorsPkg.Scope().Lookup("New").(*types.Func)
    isFn,_:=errorsPkg.Scope().Lookup("Is").(*types.Func)
    if newFn==nil||isFn==nil{t.Fatal("actual canonical errors.New and errors.Is objects")}
    missing,missingSpec:=typedIRProjectedGetNeutralRootSource(t,p,lookup,"Missing",newFn,m)
    other,otherSpec:=typedIRProjectedGetNeutralRootSource(t,p,lookup,"Other",newFn,m)
    closed,closedSpec:=typedIRProjectedGetNeutralRootSource(t,p,gate,"Closed",newFn,m)
    if missing.GlobalID==other.GlobalID||missing.GlobalID==closed.GlobalID||other.GlobalID==closed.GlobalID||
        missing.Text!=other.Text||missing.Text!=closed.Text||missing.Text!="same"||missing.constructor!=other.constructor||missing.constructor!=closed.constructor{
        t.Fatal("same text is not the three actual original singleton identities")
    }
    owner:=gate.Type.Scope().Lookup("Owner").Type().(*types.Named)
    view:=lookup.Type.Scope().Lookup("View").Type().(*types.Named)
    ownerField:=owner.Underlying().(*types.Struct).Field(0)
    method:=func(pkg *Package,n *types.Named,name string)*types.Func{
        sel:=types.NewMethodSet(types.NewPointer(n)).Lookup(pkg.Type,name)
        if sel==nil||len(sel.Index())!=1{t.Fatal("actual original direct checked neutral method",name)}
        fn,ok:=sel.Obj().(*types.Func);if !ok{t.Fatal("actual checked method object")}
        return fn
    }
    parentGet,close:=method(gate,owner,"Get"),method(gate,owner,"Close")
    childGet,lowerGet:=method(lookup,view,"Get"),method(lookup,view,"GetAppend")
    open:=gate.Type.Scope().Lookup("Open").(*types.Func)
    contract,e:=typedIROwnedLifecycleContractFor(p,owner,parentGet,"generated_method",nil);if e!=nil{t.Fatal(e)}
    retire,e:=typedIROwnedLifecycleContractFor(p,owner,close,"retire_idempotent",nil);if e!=nil{t.Fatal(e)}
    guard,e:=typedIRArchivedGuardedOwnerBytesProjectionSourceFor(p,contract,retire,"closed","closeMu",closed.variable,open,ownerField,
        view,childGet,missing.variable,isFn,true)
    if e!=nil||guard==nil||guard.OwnershipAuthority{t.Fatal("actual checked neutral byte-owner source delegation",e)}
    nonnil,e:=typedIRNeutralProjectedOwnerNonNilSourceFor(p,guard,[]*types.Func{
        lookup.Type.Scope().Lookup("New").(*types.Func),lookup.Type.Scope().Lookup("NewLimited").(*types.Func)})
    if e!=nil||nonnil==nil||nonnil.OwnershipAuthority{t.Fatal("actual checked neutral owner construction",e)}
    _,_,childDecl,e:=typedIROwnedLifecycleSource(p,childGet);if e!=nil{t.Fatal(e)}
    child,e:=typedIRArchivedNilAppendGetSourceFor(lookup.Info,childDecl,childGet,lowerGet)
    if e!=nil||child==nil||child.SourceAuthority{t.Fatal("actual checked original neutral Get nil destination and cap/copy source",e)}
    _,_,lowerDecl,e:=typedIROwnedLifecycleSource(p,lowerGet);if e!=nil{t.Fatal(e)}
    direct,e:=typedIRArchivedNilAppendDirectLowerSourceFor(lookup.Info,lowerDecl,lowerGet)
    if e!=nil||direct==nil||direct.SourceAuthority||direct.SpreadReturnSites!=1||direct.NilReturnSites!=4{t.Fatal("actual checked direct neutral lower nil-byte-spread source",e)}
    capacity,e:=typedIRArchivedNilByteSpreadCapacityFor(p,m.ObservationScope.RawValueMaximum)
    if e!=nil||capacity==nil||capacity.CapacityAuthority{t.Fatal("actual pinned default Go compiler and nil-byte-spread capacity source profile",e)}
    expectedLowerID:="go.method/v1:"+m.Module+"/lookup#View.GetAppend"
    b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal("actual ordinary Get instance graph",e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual ordinary Get typed CFG",e)}
    for _,f:=range p.Functions{if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal("actual ordinary common verifier",e)}}
    // Both independent checks consume the same completed q/p. Do not launch
    // an emitter until the whole checked owner/child source proof passes.
    childIR,ce:=typedIRArchivedNilAppendGetIRFor(p,p,b,child,expectedLowerID,true)
    guardIR,ge:=typedIRArchivedGuardedOwnerProjectionIRCore(p,p,b,guard,nonnil,true,true)
    if ce!=nil||childIR==nil{t.Errorf("actual neutral Get child nil/cap/copy IR: %v",ce)}
    if ge!=nil||guardIR==nil{t.Errorf("actual neutral Get owner nil/error Is IR: %v",ge)}
    if t.Failed(){t.FailNow()}
    if guardIR.RendererAuthority||childIR.SourceAuthority||guardIR.Delegate==nil||guardIR.Delegate.Target!=childIR.Caller||guardIR.Bytes==nil{
        t.Fatal("same actual ordinary generated neutral byte owner/child registry")
    }
    roots:=map[string]*typedIRArchivedCheckedSingletonErrorIR{}
    rootSymbols:=map[IRSymbolID]bool{}
    for _,row:=range []struct{checked *typedIRArchivedCheckedSingletonErrorSource;spec typedIRArchivedCheckedSingletonErrorSpec}{
        {closed,closedSpec},{missing,missingSpec},{other,otherSpec},
    }{
        root,e:=typedIRNeutralCheckedSingletonErrorRootIRFor(p,b,row.checked,row.spec)
        if e!=nil||root==nil||rootSymbols[root.OriginalStore.Symbol]||root.GlobalID!=row.checked.GlobalID{
            t.Errorf("actual distinct neutral Get singleton source/IR store %s: %v",row.checked.GlobalID,e)
            continue
        }
        roots[root.GlobalID]=root;rootSymbols[root.OriginalStore.Symbol]=true
    }
    if t.Failed(){t.FailNow()}
    if guardIR.Bytes.MissingRoot!=roots[missing.GlobalID].OriginalStore.Symbol||guardIR.Bytes.MissingRoot==roots[other.GlobalID].OriginalStore.Symbol{
        t.Fatal("actual canonical Missing Is target must not collapse to same-text Other")
    }
    provider,e:=typedIRProjectedGetNeutralErrorProviderFor(p,b,[]*typedIRArchivedCheckedSingletonErrorIR{
        roots[closed.GlobalID],roots[missing.GlobalID],roots[other.GlobalID]},guardIR)
    if e!=nil||provider==nil||provider.IsCall==nil||provider.getGuard!=guardIR{t.Fatal("actual selected neutral New and canonical Is stock provider",e)}
    typedIRProjectedGetNeutralCompile(t,p,b,guardIR,childIR,direct,capacity,roots[closed.GlobalID],roots[missing.GlobalID],roots[other.GlobalID],provider)
}
