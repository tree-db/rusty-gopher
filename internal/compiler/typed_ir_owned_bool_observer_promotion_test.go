package compiler

import (
	"bytes"
	"go/ast"
	"go/types"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// Compare the independent selected-source promotion to the actual existing
// v11 author and ordinary lifecycle checker, without wrapper execution.
func TestTypedIROwnedBoolObserverPromotionSource(t *testing.T){
	type fixture struct{root string;p *IRProgram;pkg *Package;owner,child *types.Named;fn *types.Func;source map[*ast.File][]byte}
	load:=func(other string)fixture{
		t.Helper()
		root:=t.TempDir()
		files:=map[string]string{"go.mod":"module example.test/observer-promotion\n\ngo 1.26.0\n",
			"types.go":"package main\ntype Parent struct { marker int }\ntype Child struct { visible bool; failure error; "+other+" bool; key []byte }\n",
			"main.go":"package main\nfunc (c *Child) Healthy() bool { return c.visible && c.failure == nil }\nfunc (c *Child) Shadow() bool { return c.visible && c.failure == nil }\nfunc (c *Child) KeyCopy(dst []byte) []byte { v:=c.UnsafeKey(); if v==nil{return nil};return append(dst[:0],v...) }\nfunc (c *Child) UnsafeKey() []byte { if c.key==nil{return nil}; return c.key }\nfunc main(){ c:=Child{visible:true};println(c.Healthy(),c.Shadow()) }\n"}
		for name,content:=range files{if err:=os.WriteFile(filepath.Join(root,name),[]byte(content),0600);err!=nil{t.Fatal(err)}}
		p,err:=loadTypedIR(root,".","omit");if err!=nil||p==nil{t.Fatal(err)}
		pkg:=p.SourcePackage(p.Function(p.Entry).Package)
		owner:=pkg.Type.Scope().Lookup("Parent").Type().(*types.Named)
		child:=pkg.Type.Scope().Lookup("Child").Type().(*types.Named)
		fn:=types.NewMethodSet(types.NewPointer(child)).Lookup(pkg.Type,"Healthy").Obj().(*types.Func)
		source:=map[*ast.File][]byte{}
		for _,f:=range pkg.Files{
			content,err:=os.ReadFile(p.Compiler.fs.PositionFor(f.Pos(),false).Filename);if err!=nil{t.Fatal(err)}
			source[f]=content
		}
		return fixture{root,p,pkg,owner,child,fn,source}
	}
	f:=load("other")
	prior,orig,err:=typedIROwnedV11CheckedOperation(f.p,f.owner,f.child,typedIROwnedV11AdapterSpec{Owner:"child",Function:"Healthy",Mode:"observe_scalar",Hand:"valid",ResultPolicy:"scalar"})
	if err!=nil||orig==nil||orig.origin!=f.fn{t.Fatal("actual existing checked v11 source ABI",err)}
	descriptor:=typedIROwnedArchiveLibraryOperation{Declaration:prior.ID,ABISHA256:prior.ABISHA256,Hand:prior.Hand,StateAccess:"parent_read_child_read"}
	generated,err:=typedIROwnedBoolObserverCandidateFor(f.pkg,f.p.Compiler.fs,f.source,f.fn,"generated_healthy","Child","crate::hand_operations::observations")
	if err!=nil{t.Fatal(err)}
	oldHand:=[]byte("pub(crate) fn valid(c:&Cursor)->bool { c.core.valid() }\n")
	stillHand:=[]byte("pub(crate) fn observations(c:&Cursor)->(bool,bool) { (c.core.current(),c.core.clean()) }\n")
	qualified:=append(append([]byte(nil),oldHand...),stillHand...)
	reader:=[]byte("existing internal cursor valid guard retained\n")
	lower:=typedIROwnedBoolObserverLowerInput{OriginalHand:oldHand,QualifiedHand:qualified,OriginalReader:reader,QualifiedReader:reader,RemovedHand:oldHand,
		ExpectedOriginalHandSHA256:typedIRManualDigest(oldHand),ExpectedQualifiedHandSHA256:typedIRManualDigest(qualified),ExpectedOriginalReaderSHA256:typedIRManualDigest(reader),ExpectedReaderSHA256:typedIRManualDigest(reader),ExpectedRemovedHandSHA256:typedIRManualDigest(oldHand),
		ExpectedGeneratedABI:generated.GeneratedABI,ExpectedSnapshotABI:generated.SnapshotABI}
	check:=func(in fixture,row typedIROwnedV11AdapterSpec,d typedIROwnedArchiveLibraryOperation,l typedIROwnedBoolObserverLowerInput)(*typedIROwnedBoolObserverPromotion,error){
		return typedIROwnedBoolObserverPromotionFor(in.pkg,in.p.Compiler.fs,in.source,in.root,in.fn,row,[]typedIROwnedArchiveLibraryOperation{d},"generated_healthy","Child","crate::hand_operations::observations",l)
	}
	receipt,err:=check(f,prior,descriptor,lower)
	nominal,_,nominalErr:=typedIROwnedProjectionNominal(f.p,f.child)
	if err!=nil||nominalErr!=nil||receipt==nil||receipt.PriorNominal!=nominal||receipt.PriorSource.ABISHA256!=prior.ABISHA256||
		receipt.PriorDescriptor!=descriptor||!receipt.PriorAuthoredIntent||receipt.OldOriginalHandExecutable||!receipt.OriginalGeneratedCandidate||
		!receipt.NeedsIndependentAuthoredOwnerAdmission||receipt.SnapshotProvider.HasOriginalGoDeclaration||
		!receipt.SnapshotProvider.NeedsIndependentLiveOwnerSnapshot||receipt.SnapshotProvider.SnapshotABI!=generated.SnapshotABI||
		receipt.Generated.GeneratedABI!=generated.GeneratedABI||receipt.Generated.Rust!=generated.Rust||
		!bytes.Equal(receipt.handSource,stillHand)||!bytes.Equal(receipt.readerSource,reader)||
		!strings.Contains(receipt.CallerRust,"pub(crate) fn invoke(receiver: Child) -> bool")||
		!strings.Contains(receipt.CallerRust,"Outcome::Success(value) => value")||
		!strings.Contains(receipt.CallerRust,"match generated_healthy(&receiver)"){
		t.Fatal("actual candidate-only source ownership and compatible bool outcome boundary",err,receipt)
	}
	want:=prior.ABISHA256;intent:=prior;intent.ABISHA256=""
	fromIntent,err:=check(f,intent,descriptor,lower)
	if err!=nil||fromIntent.PriorAuthoredIntent||fromIntent.PriorSource.ABISHA256!=want{t.Fatal("exact source intent and prior descriptor distinct from authored admission",err)}
	// Actual same source method and same selected bool/error fields, but a
	// different checked physical nominal TypeSpec elsewhere in the package.
	changed:=load("spare")
	adjacent,_,err:=typedIROwnedV11CheckedOperation(changed.p,changed.owner,changed.child,typedIROwnedV11AdapterSpec{Owner:"child",Function:"Healthy",Mode:"observe_scalar",Hand:"valid",ResultPolicy:"scalar"})
	if err!=nil||adjacent.GoSHA256!=prior.GoSHA256||adjacent.BodySHA256!=prior.BodySHA256||adjacent.ABISHA256==want{t.Fatal("actual distinct checked prior nominal ABI",err)}
	if r,e:=check(changed,prior,descriptor,lower);e==nil||r!=nil{t.Fatal("different nominal original source retained old v11 ABI")}
	d:=descriptor;d.ABISHA256=generated.GeneratedABI
	if r,e:=check(f,prior,d,lower);e==nil||r!=nil{t.Fatal("new generated ABI substituted for prior v11 hand descriptor")}
	d=descriptor;d.StateAccess="parent_read_child_write"
	if r,e:=check(f,prior,d,lower);e==nil||r!=nil{t.Fatal("different old state access admitted")}
	row:=prior;row.ProjectedFields=[]typedIROwnedProjectionFieldSpec{}
	if r,e:=check(f,row,descriptor,lower);e==nil||r!=nil{t.Fatal("nil/empty prior projection source shape changed")}
	l:=lower;l.ExpectedSnapshotABI=prior.ABISHA256
	if r,e:=check(f,prior,descriptor,l);e==nil||r!=nil{t.Fatal("prior source ABI substituted for lower snapshot ABI")}
	l=lower;l.RemovedHand=stillHand;l.ExpectedRemovedHandSHA256=typedIRManualDigest(stillHand)
	if r,e:=check(f,prior,descriptor,l);e==nil||r!=nil{t.Fatal("removed separately retained snapshot instead of old hand wrapper")}
    // A separately self-pinned qualified file may not replace authored
    // bytes. The only source composition is an append to the exact original.
    l=lower;l.QualifiedHand=append([]byte("// unrelated prefix\n"),lower.QualifiedHand...);l.ExpectedQualifiedHandSHA256=typedIRManualDigest(l.QualifiedHand)
    if r,e:=check(f,prior,descriptor,l);e==nil||r!=nil{t.Fatal("unrelated qualified hand source passed independent original custody")}
    l=lower;l.QualifiedReader=append([]byte("// unrelated reader prefix\n"),lower.QualifiedReader...);l.ExpectedReaderSHA256=typedIRManualDigest(l.QualifiedReader)
    if r,e:=check(f,prior,descriptor,l);e==nil||r!=nil{t.Fatal("unrelated qualified reader source passed independent original custody")}
    // The old exact byte fragment is hidden inside a nested comment; the
    // actual wrapper is formatted differently. Both pins are recomputed.
    ghost:=append([]byte("/* outer /* nested */\n"),oldHand...)
    ghost=append(ghost,[]byte("*/\npub(crate) fn\nvalid(c:&Cursor)->bool { c.core.valid() }\n")...)
    l=lower;l.OriginalHand=ghost;l.ExpectedOriginalHandSHA256=typedIRManualDigest(ghost)
    l.QualifiedHand=append(append([]byte(nil),ghost...),stillHand...);l.ExpectedQualifiedHandSHA256=typedIRManualDigest(l.QualifiedHand)
    if r,e:=check(f,prior,descriptor,l);e==nil||r!=nil{t.Fatal("comment-shaped old wrapper retired instead of actual item")}
    // Direct module path and exact physical alias/import namespace are
    // separately bound even though the checked Go ABI remains unchanged.
    for _,names:=range [][3]string{{"checked_derived_read","Child","crate::hand_operations::observations"},{"generated_healthy","OtherChild","crate::hand_operations::observations"},{"generated_healthy","Child","crate::hand_operations::nested::observations"}}{
        if r,e:=typedIROwnedBoolObserverPromotionFor(f.pkg,f.p.Compiler.fs,f.source,f.root,f.fn,prior,[]typedIROwnedArchiveLibraryOperation{descriptor},names[0],names[1],names[2],lower);e==nil||r!=nil{t.Fatal("unbound physical module namespace accepted",names)}
    }
    // The lexical helper can see the real item despite nested comments,
    // literal braces and a lifetime in an unrelated function. It refuses
    // top-level macros, attributes, glob imports and raw target aliases.
    prefix:=[]byte("/* fake pub(crate) fn valid() -> bool {false} /* nested */ */\nfn helper<'a>(v:&'a str)->&'a str { let _=r###\"pub(crate) fn valid(){ } \"###;v }\n")
    physical:=append(append([]byte(nil),prefix...),qualified...)
    lo,hi,e:=typedIROwnedHandRustItem(physical,"valid",true)
    if e!=nil||lo!=len(prefix)||!bytes.Equal(physical[lo:hi],bytes.TrimRight(oldHand,"\n")){t.Fatal("different actual lexical item extent",lo,hi,e)}
    for _,bad:=range []string{"include!(\"other.rs\");\n","#[cfg(any())]\n","use other::*;\n","pub use other::{valid};\n","pub use other::{different as valid};\n","extern \"C\" {fn valid();}\n"}{
        if _,_,e:=typedIROwnedHandRustItem(append([]byte(bad),qualified...),"valid",true);e==nil{t.Fatal("ambiguous top-level Rust scope accepted",bad)}
    }
    rawName:=bytes.Replace(qualified,[]byte("fn valid("),[]byte("fn r#valid("),1)
    if _,_,e:=typedIROwnedHandRustItem(rawName,"valid",true);e==nil{t.Fatal("unapproved raw target identifier")}

    // A separately pinned function already in the complete authored hand
    // module cannot be relabelled a new independent snapshot provider.
    existing:=lower
    existing.OriginalHand=qualified
    existing.ExpectedOriginalHandSHA256=typedIRManualDigest(qualified)
    if got,e:=check(f,prior,descriptor,existing);e==nil||got!=nil{t.Fatal("accepted existing retained function as new snapshot")}
    shadow,_,e:=typedIROwnedV11CheckedOperation(f.p,f.owner,f.child,typedIROwnedV11AdapterSpec{Owner:"child",Function:"Shadow",Mode:"observe_scalar",Hand:"observations",ResultPolicy:"scalar"})
    if e!=nil{t.Fatal("actual independent retained method source",e)}
    shadowDescriptor:=typedIROwnedArchiveLibraryOperation{Declaration:shadow.ID,ABISHA256:shadow.ABISHA256,Hand:shadow.Hand,StateAccess:"parent_read_child_read"}
    if got,e:=typedIROwnedBoolObserverPromotionFor(f.pkg,f.p.Compiler.fs,f.source,f.root,f.fn,prior,[]typedIROwnedArchiveLibraryOperation{descriptor,shadowDescriptor},"generated_healthy","Child","crate::hand_operations::observations",lower);e==nil||got!=nil{t.Fatal("accepted prior retained source descriptor hand role as new snapshot")}
    // Actual direct read-only checked byte-copy source must reject the
    // same shared runtime namespace helper collision as the mutable path.
    copyMember:=types.NewMethodSet(types.NewPointer(f.child)).Lookup(f.pkg.Type,"KeyCopy")
    if copyMember==nil{t.Fatal("missing exact direct byte copy source")}
    copyOrigin,ok:=copyMember.Obj().(*types.Func);if !ok{t.Fatal("different actual direct byte copy declaration")}
    direct,e:=typedIROwnedByteCopyCandidateFor(f.pkg,f.p.Compiler.fs,f.source,copyOrigin,"generated_key_copy","Child","crate::hand_operations::unsafe_key")
    if e!=nil||direct==nil{t.Fatal("actual valid direct byte-copy candidate",e)}
    for _,name:=range []string{"checked_derived_read","checked_derived_write"}{
        if got,e:=typedIROwnedByteCopyCandidateFor(f.pkg,f.p.Compiler.fs,f.source,copyOrigin,name,"Child","crate::hand_operations::unsafe_key");e==nil||got!=nil{t.Fatal("direct copy wrapper shadowed a runtime helper",name)}
    }

}
