package compiler

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"path/filepath"
	"strings"
)

// A candidate-only source ownership composition. The prior intent and
// descriptor are custody inputs, not a fresh v11 archive/root grant.
// No runtime handle, caller graph, hand class or original startup is admitted.
type typedIROwnedBoolObserverPromotion struct {
	PriorSource typedIROwnedV11AdapterSpec
	PriorDescriptor typedIROwnedArchiveLibraryOperation
	// This roster is prior descriptor custody only. It is not a claim
	// that every historical wrapper is active on the projected profile.
	UnchangedPriorDescriptorCustody []typedIROwnedArchiveLibraryOperation
	PriorNominal typedIROwnedProjectionNominalSource
	PriorAuthoredIntent bool
	Generated *typedIROwnedBoolObserverCandidate
	CallerRust string
	CallerRustSHA256 string
	GeneratedSourceSHA256 string
	SnapshotProvider typedIROwnedBoolObserverSnapshotProvider
	OldOriginalHandExecutable bool
	OriginalGeneratedCandidate bool
	NeedsIndependentAuthoredOwnerAdmission bool
	handSource,readerSource []byte
	lowerInput typedIROwnedBoolObserverLowerInput
}

type typedIROwnedBoolObserverSnapshotProvider struct {
	ContractID string
	SnapshotABI string
	RustFunction string
	StateAccess string
	OwnerNominal string
	BoolOrdinal,ErrorOrdinal int
	BoolField,ErrorField string
	OriginalHandSHA256 string
	QualifiedHandSHA256 string
	CandidateHandSHA256 string
	RemovedHandSHA256 string
	OriginalReaderSHA256 string
	ReaderSHA256 string
	HasOriginalGoDeclaration bool
	NeedsIndependentLiveOwnerSnapshot bool
}

// Exact source-only hand composition: the independently pinned qualified
// input may append source to the complete authored original, never replace
// original bytes. The old direct function item is proved lexically before
// removal. No Rust body/effect or executable provider is admitted.
type typedIROwnedBoolObserverLowerInput struct {
	OriginalHand,QualifiedHand,OriginalReader,QualifiedReader,RemovedHand []byte
	ExpectedOriginalHandSHA256,ExpectedQualifiedHandSHA256,ExpectedOriginalReaderSHA256,ExpectedReaderSHA256,ExpectedRemovedHandSHA256 string
	ExpectedGeneratedABI,ExpectedSnapshotABI string
}

// Recover only the same selected physical TypeSpec source row used by the
// existing v11 ABI. This uses a real checked source Package and FileSet,
// not a fabricated lowered IRProgram or an archive selection credential.
func typedIROwnedBoolObserverNominalSource(pkg *Package,fs *token.FileSet,captured map[*ast.File][]byte,root string,n *types.Named)(typedIROwnedProjectionNominalSource,error){
	fail:=func()(typedIROwnedProjectionNominalSource,error){return typedIROwnedProjectionNominalSource{},fmt.Errorf("unproved checked observer nominal source")}
	id,ok:=typedIROwnedLifecycleNominal(n)
	if !ok||pkg==nil||pkg.Type!=n.Obj().Pkg()||pkg.Info==nil||fs==nil||!filepath.IsAbs(root){return fail()}
	var found *ast.TypeSpec
	var file *ast.File
	for _,f:=range pkg.Files{
		if f==nil{return fail()}
		for _,decl:=range f.Decls{
			gen,ok:=decl.(*ast.GenDecl);if !ok||gen.Tok!=token.TYPE{continue}
			for _,node:=range gen.Specs{
				sp,ok:=node.(*ast.TypeSpec)
				if !ok||pkg.Info.Defs[sp.Name]!=n.Obj(){continue}
				if found!=nil||sp.Assign.IsValid(){return fail()}
				found,file=sp,f
			}
		}
	}
	if found==nil{return fail()}
	tf:=fs.File(file.Pos());raw:=captured[file]
	if tf==nil||len(raw)!=tf.Size()||fs.File(found.Pos())!=tf||fs.File(found.End())!=tf{return fail()}
	path,err:=typedIROwnedBoolObserverRelativeSource(root,tf.Name())
	if err!=nil{return fail()}
	lo,hi:=tf.Offset(found.Pos()),tf.Offset(found.End())
	if lo<0||hi>len(raw)||lo>=hi{return fail()}
	return typedIROwnedProjectionNominalSource{id,path,typedIRManualDigest(raw),typedIRManualDigest(raw[lo:hi])},nil
}

func typedIROwnedBoolObserverRelativeSource(root,path string)(string,error){
	if !filepath.IsAbs(root)||!filepath.IsAbs(path)||filepath.Clean(root)!=root||filepath.Clean(path)!=path{return "",fmt.Errorf("unproved checked source path")}
	rel,err:=filepath.Rel(root,path)
	if err!=nil||rel=="."||rel==".."||strings.HasPrefix(rel,".."+string(filepath.Separator)){return "",fmt.Errorf("unproved checked source relative path")}
	return filepath.ToSlash(rel),nil
}

func typedIROwnedBoolObserverPromotionFor(pkg *Package,fs *token.FileSet,captured map[*ast.File][]byte,root string,
	origin *types.Func,prior typedIROwnedV11AdapterSpec,priorRoster []typedIROwnedArchiveLibraryOperation,
	wrapper,child,snapshot string,lower typedIROwnedBoolObserverLowerInput)(*typedIROwnedBoolObserverPromotion,error){
	fail:=func(detail string)(*typedIROwnedBoolObserverPromotion,error){return nil,fmt.Errorf("unproved source-only observer promotion: %s",detail)}
	if !typedIROwnedLifecycleWrapperRole(wrapper)||child!="Child"||!typedIROwnedLifecycleRustIdent(prior.Hand){return fail("exact supported generated wrapper and Child carrier identity")}
	for _,name:=range []string{"invoke","checked_derived_read","Child","RootRole","DerivedHandle","Outcome","ReceiverErrorPolicy","LocalResourceOperationFault"}{if wrapper==name{return fail("generated wrapper collides with physical module role")}}
	parts:=strings.Split(snapshot,"::");if len(parts)!=3||parts[0]!="crate"||!typedIROwnedLifecycleRustIdent(parts[1])||!typedIROwnedLifecycleRustIdent(parts[2]){return fail("exact direct module snapshot binding")}
	var descriptor typedIROwnedArchiveLibraryOperation
	unchanged:=[]typedIROwnedArchiveLibraryOperation{}
	seen:=map[string]bool{}
	for _,row:=range priorRoster{
		if row.Declaration==""||seen[row.Declaration]{return fail("exact unique prior descriptor custody")}
		seen[row.Declaration]=true
		if row.Declaration==prior.ID{descriptor=row}else{unchanged=append(unchanged,row)}
	}
	current,err:=typedIROwnedBoolObserverCandidateFor(pkg,fs,captured,origin,wrapper,child,snapshot)
	if err!=nil{return nil,err}
	if prior.Owner!="child"||prior.Mode!="observe_scalar"||prior.ResultPolicy!="scalar"||prior.Function!=origin.Name()||
		prior.ID!=current.Declaration||prior.GoSHA256!=current.FileSHA256||prior.DeclarationSHA256!=current.DeclarationSHA256||
		prior.BodySHA256!=current.BodySHA256||prior.ProjectedFields!=nil||prior.ByteInputs!=nil||
		descriptor.Declaration!=prior.ID||descriptor.Hand!=prior.Hand||descriptor.StateAccess!="parent_read_child_read"{
		return fail("exact retained original source and descriptor")
	}
	path,err:=typedIROwnedBoolObserverRelativeSource(root,fs.PositionFor(origin.Pos(),false).Filename)
	if err!=nil||path!=prior.GoFile{return fail("actual prior source file")}
	sig:=origin.Type().(*types.Signature)
	n:=types.Unalias(types.Unalias(sig.Recv().Type()).(*types.Pointer).Elem()).(*types.Named)
	nominal,err:=typedIROwnedBoolObserverNominalSource(pkg,fs,captured,root,n)
	if err!=nil{return nil,err}
	basic,ok:=types.Unalias(sig.Results().At(0).Type()).(*types.Basic)
	if !ok||basic.Kind()!=types.Bool{return fail("actual checked bool result")}
	// The exact pointer-only v11 signature shape for this checked observer.
	// Independently compared to the existing full checked v11 author on
	// neutral source; no synthetic IR rows or missing parent type are used.
	shape:=[]any{"checked_resource_signature",[]any{"resource_pointer",nominal},[]any{},[]any{[]any{"basic",int(basic.Kind()),basic.Name()}}}
	oldABI,err:=typedIROwnedV11OperationABI(prior.ID,shape,prior)
	if err!=nil{return nil,err}
	authored:=prior.ABISHA256!=""
	if descriptor.ABISHA256!=oldABI||(authored&&prior.ABISHA256!=oldABI){return fail("same exact checked prior v11 ABI")}
	prior.ABISHA256=oldABI
	if oldABI==current.GeneratedABI||oldABI==current.RetainedABI||oldABI==current.SnapshotABI||
		current.GeneratedABI!=lower.ExpectedGeneratedABI||current.SnapshotABI!=lower.ExpectedSnapshotABI{return fail("distinct exact generated and snapshot ABIs")}
	if len(lower.OriginalHand)==0||len(lower.QualifiedHand)==0||len(lower.OriginalReader)==0||len(lower.QualifiedReader)==0||len(lower.RemovedHand)==0||
		typedIRManualDigest(lower.OriginalReader)!=lower.ExpectedOriginalReaderSHA256||!bytes.HasPrefix(lower.QualifiedReader,lower.OriginalReader)||
		typedIRManualDigest(lower.OriginalHand)!=lower.ExpectedOriginalHandSHA256||!bytes.HasPrefix(lower.QualifiedHand,lower.OriginalHand)||
		typedIRManualDigest(lower.QualifiedHand)!=lower.ExpectedQualifiedHandSHA256||
		typedIRManualDigest(lower.QualifiedReader)!=lower.ExpectedReaderSHA256||
		typedIRManualDigest(lower.RemovedHand)!=lower.ExpectedRemovedHandSHA256{return fail("independent qualified handwritten source pins")}
	snapName:=parts[2]
	if snapName==prior.Hand{return fail("distinct snapshot and original hand item")}
	for _,row:=range priorRoster{if row.Hand==snapName{return fail("fresh snapshot cannot reuse any prior hand operation role")}}
	if _,_,err=typedIROwnedHandRustItem(lower.OriginalHand,snapName,false);err!=nil{return nil,err}
	oldStart,oldEnd,err:=typedIROwnedHandRustItem(lower.OriginalHand,prior.Hand,true)
	if err!=nil{return nil,err}
	start,end,err:=typedIROwnedHandRustItem(lower.QualifiedHand,prior.Hand,true)
	if err!=nil{return nil,err}
	if start!=oldStart||end!=oldEnd||len(lower.RemovedHand)<end-start||start+len(lower.RemovedHand)>len(lower.OriginalHand)||
		!bytes.Equal(lower.OriginalHand[start:start+len(lower.RemovedHand)],lower.RemovedHand)||
		!bytes.Equal(lower.QualifiedHand[start:start+len(lower.RemovedHand)],lower.RemovedHand)||
		len(bytes.TrimSpace(lower.RemovedHand[end-start:]))!=0{return fail("exact actual module-scope original item and pinned trailing whitespace")}
	snapshotStart,_,err:=typedIROwnedHandRustItem(lower.QualifiedHand,snapName,true)
	if err!=nil{return nil,err}
	if snapshotStart<len(lower.OriginalHand){return fail("fresh snapshot actual item must be in the qualified append")}
	hand:=append(append([]byte(nil),lower.QualifiedHand[:start]...),lower.QualifiedHand[start+len(lower.RemovedHand):]...)
	if _,_,err=typedIROwnedHandRustItem(hand,prior.Hand,false);err!=nil{return nil,err}
	if _,_,err=typedIROwnedHandRustItem(hand,snapName,true);err!=nil{return nil,err}
	// Keep private physical bytes normalised to immutable copies so a
	// later overlay can independently reauthor and recheck this transaction.
	lower.OriginalHand=bytes.Clone(lower.OriginalHand)
	lower.QualifiedHand=bytes.Clone(lower.QualifiedHand)
	lower.OriginalReader=bytes.Clone(lower.OriginalReader)
	lower.QualifiedReader=bytes.Clone(lower.QualifiedReader)
	lower.RemovedHand=bytes.Clone(lower.RemovedHand)
	caller:=fmt.Sprintf(`pub(crate) fn invoke(receiver: %s) -> bool {
    match %s(&receiver) {
        Outcome::Success(value) => value,
        Outcome::SourceError(_) => panic!("unsupported handwritten source error role in private compile-only library"),
        Outcome::Unsupported(fault) => panic!("unsupported explicit handwritten operation: {:?}", fault),
    }
}
`,child,wrapper)
	snap:=typedIROwnedBoolObserverSnapshotProvider{
		ContractID:"go2rust.owned-bool-observer-snapshot/v1:"+current.SnapshotABI,SnapshotABI:current.SnapshotABI,
		RustFunction:snapshot,StateAccess:descriptor.StateAccess,OwnerNominal:nominal.ID,BoolOrdinal:current.BoolOrdinal,ErrorOrdinal:current.ErrorOrdinal,
		BoolField:current.BoolField,ErrorField:current.ErrorField,OriginalHandSHA256:lower.ExpectedOriginalHandSHA256,QualifiedHandSHA256:lower.ExpectedQualifiedHandSHA256,
		CandidateHandSHA256:typedIRManualDigest(hand),RemovedHandSHA256:lower.ExpectedRemovedHandSHA256,OriginalReaderSHA256:lower.ExpectedOriginalReaderSHA256,ReaderSHA256:lower.ExpectedReaderSHA256,
		HasOriginalGoDeclaration:false,NeedsIndependentLiveOwnerSnapshot:true,
	}
	return &typedIROwnedBoolObserverPromotion{PriorSource:prior,PriorDescriptor:descriptor,UnchangedPriorDescriptorCustody:unchanged,PriorNominal:nominal,PriorAuthoredIntent:authored,
		Generated:current,CallerRust:caller,CallerRustSHA256:typedIRManualDigest([]byte(caller)),
		GeneratedSourceSHA256:typedIRManualDigest([]byte(current.Rust+caller)),SnapshotProvider:snap,
		OldOriginalHandExecutable:false,OriginalGeneratedCandidate:true,NeedsIndependentAuthoredOwnerAdmission:true,
		handSource:hand,readerSource:append([]byte(nil),lower.QualifiedReader...),lowerInput:lower},nil
}
