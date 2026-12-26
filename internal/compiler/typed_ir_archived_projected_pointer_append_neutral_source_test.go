package compiler

import(
    "encoding/json"
    "go/ast"
    "go/types"
    "os"
    "path/filepath"
    "testing"
)

// Fresh neutral native source with structurally independent declared
// types and actual ordinary concrete appender. All original branches
// remain Go source. The generated component has a bounded sequential
// projected-owner/nil-destination premise and explicitly refuses the
// inactive paths, rather than rewriting this source function.
const typedIRProjectedPointerAppendNeutralModule="example.test/pointerprobe"

func TestTypedIRProjectedPointerAppendNeutralActualSource(t *testing.T){
    fixture:=filepath.Join("..","..","testdata","typed_ir","projected_pointer_append_neutral")
    raw,e:=os.ReadFile(filepath.Join(fixture,"source-custody.json"))
    if e!=nil{t.Fatal(e)}
    var m typedIRProjectedGetNeutralSourceManifest
    if e=json.Unmarshal(raw,&m);e!=nil{t.Fatal(e)}
    if m.Schema!="go2rust-neutral-projected-pointer-append-source-custody/v1"||m.SourceScope!="ordinary_local_checked_source_only_no_runtime_or_provider_authority"||
        m.Module!=typedIRProjectedPointerAppendNeutralModule||m.Entry!="."||m.RuntimeAuthority||m.ApplicationExecuted||
        len(m.SourceRoles.SourceErrorRoles)!=1||len(m.SourceRoles.Declarations)!=6||!m.ObservationScope.LiteralNilDestinationOnly||
        m.ObservationScope.RawValueMaximum!=65536||m.ObservationScope.WrappedErrorProvider||m.ObservationScope.OtherDestinationSupported||
        !m.ObservationScope.SourceOnlyNoExpectedOutput{t.Fatal("different exact neutral pointer source custody")}
    root:=t.TempDir()
    allowed:=map[string]bool{"go.mod":true,"main.go":true}
    if len(m.Files)!=len(allowed){t.Fatal("actual exact pointer neutral source roster")}
    for _,r:=range m.Files{
        if !allowed[r.Path]||r.FixturePath!=r.Path+".txt"{t.Fatal("different pointer neutral source path")}
        delete(allowed,r.Path)
        data,e:=os.ReadFile(filepath.Join(fixture,r.FixturePath))
        if e!=nil||len(data)!=r.Bytes||typedIRManualDigest(data)!=r.SHA{t.Fatal("different exact actual pointer neutral fixture",r.Path,e)}
        if e=os.WriteFile(filepath.Join(root,r.Path),data,0600);e!=nil{t.Fatal(e)}
    }
    p,e:=loadTypedIR(root,".","omit")
    if e!=nil||p==nil||p.Compiler==nil||p.StockProfile==nil{t.Fatal("actual checked pointer component source",e)}
    typedIRProjectedGetNeutralDeclarationPins(t,p,m)
    pkg:=p.Compiler.pkgs[typedIRProjectedPointerAppendNeutralModule]
    if pkg==nil||pkg.Type==nil||pkg.Info==nil||len(pkg.Type.Imports())!=1{t.Fatal("actual checked pointer component package")}
    errorsPkg:=pkg.Type.Imports()[0]
    if errorsPkg.Path()!="errors"||!p.StockPaths[errorsPkg.Path()]{t.Fatal("actual selected canonical error constructor package")}
    newFn,_:=errorsPkg.Scope().Lookup("New").(*types.Func)
    checked,spec:=typedIRProjectedGetNeutralRootSource(t,p,pkg,"Other",newFn,m)
    if checked==nil||checked.Text!="same"{t.Fatal("actual checked neutral error role")}
    owner:=pkg.Type.Scope().Lookup("Reader").Type().(*types.Named)
    concrete:=pkg.Type.Scope().Lookup("Store").Type().(*types.Named)
    fields:=owner.Underlying().(*types.Struct)
    keyAppender,keyReader,appender:=fields.Field(0),fields.Field(1),fields.Field(2)
    // The independently checked neutral factory passes the concrete
    // selected Store pointer into only the ordinary appender field.
    // The hand neutral state carries this same explicit premise.
    factory:=pkg.Type.Scope().Lookup("New").(*types.Func)
    factoryPkg,_,factoryDecl,e:=typedIROwnedLifecycleSource(p,factory)
    if e!=nil||factoryPkg!=pkg||len(factoryDecl.Body.List)!=2{t.Fatal("actual neutral keyed owner source factory",e)}
    assign:=factoryDecl.Body.List[0].(*ast.AssignStmt)
    lit:=ast.Unparen(ast.Unparen(assign.Rhs[0]).(*ast.UnaryExpr).X).(*ast.CompositeLit)
    if len(lit.Elts)!=1||!types.Identical(pkg.Info.TypeOf(lit),owner){t.Fatal("actual exact neutral fresh owner literal")}
    kv:=lit.Elts[0].(*ast.KeyValueExpr)
    if pkg.Info.Uses[kv.Key.(*ast.Ident)]!=appender||pkg.Info.Uses[kv.Value.(*ast.Ident)]!=factory.Type().(*types.Signature).Params().At(0){
        t.Fatal("actual neutral selected concrete appender field")}
    if _,e=typedIRArchivedProjectedNonNilFactoryFor(p,factory,owner,nil);e!=nil{t.Fatal("actual neutral nonescaping owner factory",e)}
    storeAppend:=concrete.Method(0)
    if !types.Implements(types.NewPointer(concrete),appender.Type().Underlying().(*types.Interface))||
        types.Implements(types.NewPointer(concrete),keyAppender.Type().Underlying().(*types.Interface))||
        types.Implements(types.NewPointer(concrete),keyReader.Type().Underlying().(*types.Interface)){t.Fatal("actual concrete neutral ordinary-only appender method set")}
    b,e:=prepareTypedIRReachableFunctions(p)
    if e!=nil||b==nil||b.Graph==nil{t.Fatal("actual pointer component graph",e)}
    if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("actual pointer component common typed IR",e)}
    if e=verifyTypedIR(p);e!=nil{t.Fatal("actual verified pointer component IR",e)}
    fn:=owner.Method(0)
    ids:=b.Graph.byOrigin[fn]
    if len(ids)!=1{t.Fatal("actual unique original-shaped pointer helper")}
    f:=p.Function(b.functions[ids[0]])
    stats:=pkg.Type.Scope().Lookup("record").(*types.Func)
    guard:=pkg.Type.Scope().Lookup("StatsEnabled").(*types.Const)
    proof,e:=typedIRArchivedProjectedPointerAppendIRFor(p,p,b,f,storeAppend,stats,guard,appender,keyAppender,keyReader,concrete,true)
    if e!=nil||proof==nil||proof.SourceAuthority||len(proof.Fields)!=4||len(proof.Facts.Infeasible)==0{t.Fatal("actual original-shaped bounded pointer CFG",e)}
    capacity,e:=typedIRArchivedNilByteSpreadCapacityFor(p,65536)
    if e!=nil||capacity==nil{t.Fatal("actual checked neutral nil-spread capacity source",e)}
    otherRoot,e:=typedIRNeutralCheckedSingletonErrorRootIRFor(p,b,checked,spec)
    if e!=nil{t.Fatal("actual checked neutral error root/store",e)}
    provider,e:=typedIRProjectedHasNeutralErrorProviderFor(p,b,[]*typedIRArchivedCheckedSingletonErrorIR{otherRoot})
    if e!=nil||provider==nil{t.Fatal("actual neutral canonical error constructor scope",e)}
    typedIRProjectedPointerAppendNeutralCompile(t,p,b,proof,capacity,otherRoot,provider)
}
