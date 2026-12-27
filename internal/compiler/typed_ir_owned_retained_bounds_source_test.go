package compiler

import (
    "encoding/json"
    "fmt"
    "go/ast"
    "go/types"
    "reflect"
    "strings"
    "testing"
)

func TestTypedIROwnedRetainedBoundsNonEscapingSource(t *testing.T){
    archiveTestProfile(t)
    source:=`package main
import "example.test/middle"
var _ = middle.SelectedMarker
type Cursor struct { lower, upper, other []byte }
func (c *Cursor) Bounds() (start,end []byte) {return c.lower,c.upper}
func observe(c *Cursor)(bool,int,int,string,bool,int,int,string){
    a,b:=c.Bounds()
    return a==nil,len(a),cap(a),string(a),b==nil,len(b),cap(b),string(b)
}
func main(){}
`
    root:=archiveTestMakeFixture(t,archiveTestVariation{mainModule:"example.test/retained-bounds-observer",main:source,
        base:"package base\nconst Marker = 1\n",middle:"package middle\nimport \"example.test/base\"\nconst SelectedMarker = base.Marker\n"})
    p,err:=loadTypedIROwnedArchiveAuthor(root,".");if err!=nil{t.Fatal(err)}
    child,err:=typedIROwnedV11CheckedNamed(p,"example.test/retained-bounds-observer","Cursor");if err!=nil{t.Fatal(err)}
    pkg:=p.SourcePackage(p.packageIDs[child.Obj().Pkg()])
    field:=child.Underlying().(*types.Struct)
    members:=types.NewMethodSet(types.NewPointer(child))
    m:=members.Lookup(pkg.Type,"Bounds");if m==nil||len(m.Index())!=1{t.Fatal("exact neutral actual Bounds method")}
    method,ok:=m.Obj().(*types.Func);if !ok{t.Fatal("actual neutral method")}
    caller,ok:=pkg.Type.Scope().Lookup("observe").(*types.Func);if !ok{t.Fatal("actual neutral observer caller")}
    fields:=[2]*types.Var{field.Field(0),field.Field(1)}
    proof,err:=typedIROwnedRetainedBoundsSourceFor(p,child,method,caller,fields)
    if err!=nil||proof==nil||proof.FullSliceReturnAdmission||!proof.NeedsIndependentLiveOwner||!proof.NeedsIndependentRetainedDescriptorObservation||
        !proof.NeedsIndependentSourceBoundInputReceipt||!proof.NeedsIndependentRawStringBytes||!reflect.DeepEqual(proof.Fields,[]typedIROwnedRetainedBoundsField{{"lower",0},{"upper",1}}){t.Fatal("actual neutral source-only nonescaping observer",err)}
    names:=typedIROwnedRetainedBoundsNames{"generated_bounds_observer","Child","RootRole","hand_operations","observe_retained_bounds","RetainedBoundInputReceipt"}
    binding:=typedIROwnedRetainedBoundsBinding{ObserverABI:proof.ObserverABI,QualifiedSymbol:"crate::hand_operations::observe_retained_bounds",QualifiedInputReceipt:"crate::hand_operations::RetainedBoundInputReceipt",Maximum:16}
    digest,err:=typedIROwnedRetainedBoundsBindingSHA(binding);if err!=nil{t.Fatal(err)}
    rendered,err:=typedIROwnedRetainedBoundsRust(proof,names,binding,digest)
    if err!=nil||rendered==nil||rendered.GeneratedABI==proof.SourceABI||rendered.GeneratedABI==proof.ObserverABI||
        !strings.Contains(rendered.Rust,"Option<(Vec<u8>, usize)>")||!strings.Contains(rendered.Rust,"bytes.len() > cap || cap > 16usize")||
        !strings.Contains(rendered.Rust,"None => Some((true, 0, 0, Vec::new()))")||strings.Contains(rendered.Rust,"Slice<u8>"){
        t.Fatal("exact source-only no descriptor escape Rust observer",err)
    }
    wrongNames:=names;wrongNames.Snapshot="other_observe"
    if got,e:=typedIROwnedRetainedBoundsRust(proof,wrongNames,binding,digest);e==nil||got!=nil{t.Fatal("unbound observer symbol")}
    wrongReceipt:=names;wrongReceipt.InputReceipt="OtherInputReceipt"
    if got,e:=typedIROwnedRetainedBoundsRust(proof,wrongReceipt,binding,digest);e==nil||got!=nil{t.Fatal("unbound observer input receipt type")}
    if got,e:=typedIROwnedRetainedBoundsSourceFor(p,child,method,caller,[2]*types.Var{field.Field(0),field.Field(2)});e==nil||got!=nil{t.Fatal("same typed wrong original retained field")}
    _,_,md,e:=typedIROwnedLifecycleSource(p,method);if e!=nil{t.Fatal(e)}
    ret:=md.Body.List[0].(*ast.ReturnStmt);ret.Results[0],ret.Results[1]=ret.Results[1],ret.Results[0]
    got,e:=typedIROwnedRetainedBoundsSourceFor(p,child,method,caller,fields)
    ret.Results[0],ret.Results[1]=ret.Results[1],ret.Results[0]
    if e==nil||got!=nil{t.Fatal("same typed swapped original field result")}
    _,_,cd,e:=typedIROwnedLifecycleSource(p,caller);if e!=nil{t.Fatal(e)}
    use:=cd.Body.List[1].(*ast.ReturnStmt);use.Results[1],use.Results[2]=use.Results[2],use.Results[1]
    got,e=typedIROwnedRetainedBoundsSourceFor(p,child,method,caller,fields)
    use.Results[1],use.Results[2]=use.Results[2],use.Results[1]
    if e==nil||got!=nil{t.Fatal("same typed cap/len swapped original observer")}
    restored,e:=typedIROwnedRetainedBoundsSourceFor(p,child,method,caller,fields)
    if e!=nil||!reflect.DeepEqual(restored,proof){t.Fatal("restored exact original source",e)}
}

const typedIRActualOriginalDomainNativeSHA = "949e275f2aaa04fa639b31a08d5650d32973419624a6063d09318e0477f2f5fc"

func typedIRActualOriginalRetainedBoundsSource(p *IRProgram,profile *typedIROwnedBoolObserverFreshProfile,
    factories []typedIRActualOriginalDBFactoryEvidence)([]byte,error){
    fail:=func(reason string)([]byte,error){return nil,fmt.Errorf("unproved actual selected original Domain observation: %s",reason)}
    if p==nil||profile==nil||profile.ExecutableOwnerAdmission||profile.CompleteHandAssetVerification||len(factories)!=2||
        profile.AuthoredSourceSHA256!="8a42bf8f6b0f618e31ce8d55f83a2aa4ed0ed7236080c8c46e3d2a11df7ffecb"{return fail("actual nonactivated source author and both directions")}
    child,err:=typedIROwnedV11CheckedNamed(p,profile.AuthoredSource.Child.Package,profile.AuthoredSource.Child.Type)
    if err!=nil{return nil,err}
    if child.Obj().Pkg().Path()!="treedb.dev/internal/tree"||child.Obj().Name()!="Iterator"{return fail("actual selected concrete")}
    pkg:=p.SourcePackage(p.packageIDs[child.Obj().Pkg()])
    record,ok:=child.Underlying().(*types.Struct)
    if !ok||record.NumFields()<11||record.Field(9).Name()!="start"||record.Field(10).Name()!="end"{return fail("actual original retained bound fields")}
    sel:=types.NewMethodSet(types.NewPointer(child)).Lookup(pkg.Type,"Domain")
    if sel==nil||len(sel.Index())!=1{return fail("actual direct wider original method")}
    method,ok:=sel.Obj().(*types.Func);if !ok{return fail("actual selected method")}
    var caller *types.Func
    for _,r:=range p.Packages[1:]{
        q:=p.SourcePackage(r.ID)
        if q==nil||q.Type==nil||q.Type.Path()!="treedb.dev/cmd/rustygopher_source_author_valid"{continue}
        got,ok:=q.Type.Scope().Lookup("observe_bounds").(*types.Func);if !ok||caller!=nil{return fail("unique fresh checked concrete observer caller")}
        caller=got
    }
    if caller==nil{return fail("missing exact concrete caller")}
    source,err:=typedIROwnedRetainedBoundsSourceFor(p,child,method,caller,[2]*types.Var{record.Field(9),record.Field(10)})
    if err!=nil{return nil,err}
    if source.Method.ID!="go.method/v1:treedb.dev/internal/tree#Iterator.Domain"||
        source.Method.GoSHA256!="39b864102630b7156cc07590a100b818d6b730c4e3743b057816559d52f20e6c"||
        source.Method.DeclarationSHA256!="e0a7d4d8fe20d3af84d77e6810fdba7bfbe5dc7652c458951cd535607d0d8e17"||
        source.Method.BodySHA256!="e0630c3c0686503099161c694f7d089fe45a85215e3dbe59c9beed9febb7b089"||
        source.Caller.GoSHA256!=typedIRActualOriginalDomainNativeSHA||source.Caller.DeclarationSHA256!="bbad911eb1c0bd96749fe235ca89f150aa965cb03763bfe8ab8ef9939177f7bb"||source.Caller.BodySHA256!="776744657d277b708e8420e450222af02c2a4be4a3fb9464018904d6cfd8950c"||
        source.FullSliceReturnAdmission||!source.NeedsIndependentRetainedDescriptorObservation||!source.NeedsIndependentSourceBoundInputReceipt{return fail("exact original method and distinct observer source pins")}
    for _,factory:=range factories{
        if factory.Projection==nil||factory.Rendered==nil||factory.Rendered.ExecutableOwnerAdmission||
            factory.Projection.Lower.Nominal!="treedb.dev/internal/iterator#UnsafeIterator"||len(factory.Projection.Lower.Members)!=14||
            len(factory.Projection.Public.Members)!=9{return fail("actual prior selected-class source projection")}
        selectedCount,methodCount:=0,0
        for _,class:=range factory.Projection.Classes{
            if !class.SelectedForCandidate{continue};selectedCount++
            if class.Nominal!=source.SelectedConcrete{return fail("different selected source class")}
            for _,m:=range class.Methods{if m.Name=="Domain"{methodCount++
                if m.Public||m.Declaration!=source.Method.ID||m.DeclarationSHA256!=source.Method.DeclarationSHA256||
                    m.BodySHA256!=source.Method.BodySHA256{return fail("exact wider-only original selected method source")}
            }}
        }
        if selectedCount!=1||methodCount!=1{return fail("missing exact wider-only selected method")}
    }
    names:=typedIROwnedRetainedBoundsNames{"generated_bounds_observer","Child","RootRole","hand_operations","observe_retained_bounds","RetainedBoundInputReceipt"}
    binding:=typedIROwnedRetainedBoundsBinding{ObserverABI:source.ObserverABI,QualifiedSymbol:"crate::hand_operations::observe_retained_bounds",QualifiedInputReceipt:"crate::hand_operations::RetainedBoundInputReceipt",Maximum:65536}
    digest,err:=typedIROwnedRetainedBoundsBindingSHA(binding);if err!=nil{return nil,err}
    rendered,err:=typedIROwnedRetainedBoundsRust(source,names,binding,digest);if err!=nil{return nil,err}
    return json.Marshal(rendered)
}
