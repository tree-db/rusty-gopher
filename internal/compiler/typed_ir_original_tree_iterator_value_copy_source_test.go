package compiler

import (
    "encoding/json"
    "go/ast"
    "go/types"
    "strings"
    "testing"
)

// Called only by the explicitly selected actual source-author diagnostic,
// after its fresh checked source profile has been authenticated. This
// source evidence does not execute the previous Valid application or
// the new ValueCopy application.
func typedIRCheckActualOriginalValueCopyMutableSource(t *testing.T,p *IRProgram,intentRaw []byte,profile *typedIROwnedBoolObserverFreshProfile,libraryRaw []byte)([]byte,[]byte){
    t.Helper()
    const copyID="go.method/v1:treedb.dev/internal/tree#Iterator.ValueCopy"
    const viewID="go.method/v1:treedb.dev/internal/tree#Iterator.UnsafeValue"
    const keyCopyID="go.method/v1:treedb.dev/internal/tree#Iterator.KeyCopy"
    const keyViewID="go.method/v1:treedb.dev/internal/tree#Iterator.UnsafeKey"
    const librarySHA="f8c90c3d76c2c91a54883c245f549c1285aba2baf1dc3c1a1c22fa7562aefc23"
    candidate,err:=typedIROwnedByteCopyCandidateForAuthoredMutableLower(p,intentRaw,profile,libraryRaw,librarySHA,copyID,viewID,"generated_iterator_value_copy","Child")
    if err!=nil{t.Fatalf("actual checked mutable ValueCopy candidate: %v",err)}
    if candidate.Declaration!=copyID||candidate.ViewDeclaration!=viewID||
        candidate.FileSHA256!="39b864102630b7156cc07590a100b818d6b730c4e3743b057816559d52f20e6c"||candidate.ViewFileSHA256!=candidate.FileSHA256||
        candidate.DeclarationSHA256!="80a727b148959182e76ec46b82e52e99ad920c07c3c9f47e37bebe7d471e5f9a"||
        candidate.BodySHA256!="d56f0c38f6f5f95a43d4afa8ce8b8340b29e4a1c58765839c38a3f7f8c60cb77"||
        candidate.ViewDeclarationSHA256!="fac6e3579023d87c3065b4e16d7a48bc8346fdc17389edb5b9777a03164ed9df"||
        candidate.ViewBodySHA256!="b2df003abb43b81e78e177f07032a35f7d00b1522b23142c7a923955eb399e2d"||
        candidate.GeneratedABI!="50a319f9a3a76530cf1f627b2650364f7a682778ca44f27c1bf950604203cf4d"||
        candidate.SnapshotABI!="4e4107928da607fc5b6a01dd9c620181ebe6fd9c8ae4a4df8ee77a9e1c188dbf"||
        candidate.LowerSourceABI!="ffe9c802390b87eeb23cd05dfe7080b58ca6260fb9414eba7018eabc151ba295"||
        candidate.LowerStateAccess!="parent_read_child_write"||candidate.LowerDescriptorSHA256!=librarySHA||
        candidate.ViewField!=""||candidate.ViewOrdinal!=-1||!candidate.NeedsIndependentLiveOwnerSnapshot||!candidate.NeedsQualifiedByteGrowth||
        !candidate.NeedsIndependentLowerEffectAdmission||
        !strings.Contains(candidate.Rust,"let sampled: Outcome<Option<Vec<u8>>, RootRole> = checked_derived_write(receiver,")||
        !strings.Contains(candidate.Rust,"crate::hand_operations::unsafe_value(parent, state)")||
        strings.Contains(candidate.Rust,"checked_derived_read(")||
        !strings.Contains(candidate.Rust,"dst.view(None, Some(0), None).append_values(values"){
        t.Fatalf("different exact checked mutable lower/source copy receipt: declaration=%s generated=%s snapshot=%s lower=%s body=%s",candidate.Declaration,candidate.GeneratedABI,candidate.SnapshotABI,candidate.LowerStateAccess,typedIRManualDigest([]byte(candidate.Rust)))
    }
    // Wrong lower row or wrong upper target is not admitted merely because
    // the public signatures and copy grammar match.
    for _,row:=range []struct{copy,view string}{{copyID,keyViewID},{keyCopyID,viewID}}{
        if got,e:=typedIROwnedByteCopyCandidateForAuthoredMutableLower(p,intentRaw,profile,libraryRaw,librarySHA,row.copy,row.view,"generated_iterator_value_copy","Child");e==nil||got!=nil{
            t.Fatalf("accepted wrong actual upper/lower checked target: %+v",row)
        }
    }
    altered,err:=typedIROwnedArchiveLibraryDecode(libraryRaw);if err!=nil{t.Fatal(err)}
    found:=0
    for j:=range altered.Operations{if altered.Operations[j].Declaration==viewID{altered.Operations[j].StateAccess="parent_read_child_read";found++}}
    if found!=1{t.Fatal("different exact mutable lower prior descriptor roster")}
    changed,err:=json.Marshal(altered);if err!=nil{t.Fatal(err)}
    if _,err=typedIROwnedArchiveLibraryDecode(changed);err!=nil{t.Fatalf("different valid adjacent changed descriptor control: %v",err)}
    for _,pin:=range []string{librarySHA,typedIRManualDigest(changed)}{
        if got,e:=typedIROwnedByteCopyCandidateForAuthoredMutableLower(p,intentRaw,profile,changed,pin,copyID,viewID,"generated_iterator_value_copy","Child");e==nil||got!=nil{
            t.Fatal("accepted mutated prior lower read-only descriptor even with recomputed digest")
        }
    }
    // The original KeyCopy direct getter remains the exact prior checked
    // byte-copy body/ABI. The mutable ValueCopy lower cannot use that path.
    nominal,err:=typedIROwnedV11CheckedNamed(p,profile.AuthoredSource.Child.Package,profile.AuthoredSource.Child.Type);if err!=nil{t.Fatal(err)}
    pkg:=p.SourcePackage(p.packageIDs[nominal.Obj().Pkg()])
    captured:=map[*ast.File][]byte{}
    for _,f:=range pkg.Files{id:=p.fileIDs[f];if id==0||int(id)>=len(p.Files)||p.Files[id].AST!=f{t.Fatal("different actual child parser receipt")};captured[f]=p.Files[id].Source}
    lookup:=func(name string)*types.Func{
        sel:=types.NewMethodSet(types.NewPointer(nominal)).Lookup(pkg.Type,name)
        if sel==nil{t.Fatalf("missing actual checked %s",name)}
        origin,ok:=sel.Obj().(*types.Func);if !ok{t.Fatal("different actual checked method object")};return origin
    }
    previous,err:=typedIROwnedByteCopyCandidateFor(pkg,p.Compiler.fs,captured,lookup("KeyCopy"),"generated_iterator_key_copy","Child","crate::hand_operations::unsafe_key")
    if err!=nil||previous.Declaration!=keyCopyID||previous.ViewDeclaration!=keyViewID||
        previous.GeneratedABI!="b56a2741058684f7e0ac44948d7e81e215b4b6f81bf7eda0a19c76e499a8ab91"||
        previous.SnapshotABI!="c9c4b6a358d3e0ccbbbbf4fd505bfd6047a8823b9f7a90cb2d96aaf2025b936a"||
        typedIRManualDigest([]byte(previous.Rust))!="7b2885e57df2fad922e4432333e8afd3d76607876e978481501b79d1b4134604"||
        previous.NeedsIndependentLowerEffectAdmission{t.Fatalf("different existing checked KeyCopy source candidate: %v",err)}
    if got,e:=typedIROwnedByteCopyCandidateFor(pkg,p.Compiler.fs,captured,lookup("ValueCopy"),"generated_iterator_value_copy","Child","crate::hand_operations::unsafe_value");e==nil||got!=nil{
        t.Fatal("accepted mutable lower as direct read-only getter")
    }
    preserved,err:=json.Marshal(previous);if err!=nil{t.Fatal(err)}
    receipt,err:=json.Marshal(candidate);if err!=nil{t.Fatal(err)}
    return preserved,receipt
}
