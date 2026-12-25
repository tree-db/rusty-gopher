package compiler

// Explicit first v7 direct owned-resource source input. Closed schema,
// exactly one canonical owner, selected direct checked methods, one
// checked constructor/retire, one shared source asset, no dynamic/escape/
// startup omission. Existing v1-v6 manifest behavior stays independent.
import (
	"bytes"
	"encoding/json"
	"fmt"
	"go/ast"
	"go/token"
	"go/types"
	"io"
	"path/filepath"
	"sort"
)

const typedIROwnedV7Schema="go2rust-manual-adapters/v7"
const typedIROwnedV8Schema="go2rust-manual-adapters/v8"
const typedIROwnedV9Schema="go2rust-manual-adapters/v9"
const typedIROwnedV10Schema="go2rust-manual-adapters/v10"

type typedIROwnedV7ResourceSpec struct{
	Package string `json:"package"`
	Type string `json:"type"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	TypeSHA256 string `json:"type_sha256"`
	RustFile string `json:"rust_file"`
	RustSHA256 string `json:"rust_sha256"`
	State string `json:"state"`
}
type typedIROwnedV10ChildSpec struct{
 Package string `json:"package"`
 Type string `json:"type"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 TypeSHA256 string `json:"type_sha256"`
 State string `json:"state"`
}
type typedIROwnedV7AdapterSpec struct{
 Owner string `json:"owner,omitempty"`
 Delegate string `json:"delegate,omitempty"`
 DelegateFields []string `json:"delegate_fields,omitempty"`
	ID string `json:"id"`
	Function string `json:"function"`
	Mode string `json:"mode"`
	Hand string `json:"hand"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	DeclarationSHA256 string `json:"declaration_sha256"`
	BodySHA256 string `json:"body_sha256"`
	ABISHA256 string `json:"abi_sha256"`
	VisibleByte *typedIROwnedVisibleByteMode `json:"visible_byte,omitempty"`
}
type typedIROwnedV7RootSpec struct{
	Variable string `json:"variable"`
	GoFile string `json:"go_file"`
	GoSHA256 string `json:"go_sha256"`
	DeclarationSHA256 string `json:"declaration_sha256"`
	RHSSHA256 string `json:"rhs_sha256"`
}
type typedIROwnedV7Manifest struct{
	Schema string `json:"schema"`
	Resource typedIROwnedV7ResourceSpec `json:"resource"`
 Child *typedIROwnedV10ChildSpec `json:"child,omitempty"`
	Adapters []typedIROwnedV7AdapterSpec `json:"adapters"`
	ErrorRoots []typedIROwnedV7RootSpec `json:"error_roots"`
}
type typedIROwnedV7Operation struct{
	spec typedIROwnedV7AdapterSpec
	contract *typedIROwnedLifecycleContract
	guard *typedIROwnedLifecycleGuard
	roots []*types.Var
	visibleByte *typedIROwnedVisibleByteProof
 delegated *typedIROwnedDelegatedRead
}
type typedIROwnedV7ErrorRoot struct{
	spec typedIROwnedV7RootSpec
	variable *types.Var
	root *typedIRImmutableTextErrorGlobalRoot
}
type typedIROwnedV7Input struct{
	path,root string
	raw []byte
	manifest typedIROwnedV7Manifest
	program *IRProgram
	modules *typedIRMaintenanceModuleSnapshot
	owner *types.Named
	typeNode *ast.TypeSpec
	typeFile IRFileID
	physicalRust string
	rust []byte
	operations []*typedIROwnedV7Operation
	byOrigin map[*types.Func]*typedIROwnedV7Operation
	construct,retire *typedIROwnedV7Operation
	rootBindings map[*types.Var]*typedIROwnedV7ErrorRoot
	forwardSource *typedIROwnedForwarderSourcePlan
	forwardIR *typedIROwnedForwardedIRProof
 derived *typedIROwnedV10Plan
 archiveCut *typedIROwnedV11Manifest
 archiveStartup *typedIRArchivedOwnedStartupSupplement
 archiveStartupRaw []byte
 archiveResourceManifestPath string
 archiveRegistration *typedIRArchivedOwnedCallableRegistrationSupplement
 archiveRegistrationRaw []byte
 archiveStartupManifestPath string
 archiveLibrary *typedIROwnedArchiveLibraryInputs // explicit separate private compile-only source acquisition
 archiveCombined *typedIROwnedArchiveCombinedInputs // explicit separate provisional combined source+IR candidate, no execution
}

func typedIROwnedV7Decode(raw []byte)(typedIROwnedV7Manifest,error){
	var out typedIROwnedV7Manifest
	fail:=func()(typedIROwnedV7Manifest,error){return typedIROwnedV7Manifest{},fmt.Errorf("invalid explicit v7 owned-resource manifest")}
	d:=json.NewDecoder(bytes.NewReader(raw))
	if err:=typedIRManualJSONValue(d);err!=nil{return out,err}
	if _,err:=d.Token();err!=io.EOF{return fail()}
	var header struct{Schema string `json:"schema"`}
	if err:=json.Unmarshal(raw,&header);err!=nil{return out,err}
	if header.Schema!=typedIROwnedV7Schema&&header.Schema!=typedIROwnedV8Schema&&header.Schema!=typedIROwnedV9Schema&&header.Schema!=typedIROwnedV10Schema{return fail()}
	manifestKeys:=[]string{"schema","resource","adapters","error_roots"}
 if header.Schema==typedIROwnedV10Schema{manifestKeys=append(manifestKeys,"child")}
 fields,err:=typedIRDependencyCapsuleKeys(raw,manifestKeys...)
	if err!=nil{return out,err}
	if _,err=typedIRDependencyCapsuleKeys(fields["resource"],"package","type","go_file","go_sha256","type_sha256","rust_file","rust_sha256","state");err!=nil{return out,err}
	adapterKeys:=[]string{"id","function","mode","hand","go_file","go_sha256","declaration_sha256","body_sha256","abi_sha256"}
 if header.Schema==typedIROwnedV10Schema{
  if _,err=typedIRDependencyCapsuleKeys(fields["child"],"package","type","go_file","go_sha256","type_sha256","state");err!=nil{return out,err}
  var rows []json.RawMessage
  if err=json.Unmarshal(fields["adapters"],&rows);err!=nil||rows==nil{return fail()}
  for _,row:=range rows{
   var shape map[string]json.RawMessage
   if err=json.Unmarshal(row,&shape);err!=nil||shape==nil{return fail()}
   keys:=append(append([]string{},adapterKeys...),"owner")
   var role,mode string
   if err=json.Unmarshal(shape["owner"],&role);err!=nil{return out,err}
   if err=json.Unmarshal(shape["mode"],&mode);err!=nil{return out,err}
   if role=="child"&&mode=="read_owned"{keys=append(keys,"delegate","delegate_fields")}
   if _,err=typedIRDependencyCapsuleKeys(row,keys...);err!=nil{return out,err}
  }
 }else if header.Schema==typedIROwnedV7Schema{
		if err=typedIRDependencyCapsuleArray(fields["adapters"],adapterKeys...);err!=nil{return out,err}
	}else{
		var rows []json.RawMessage
		if err=json.Unmarshal(fields["adapters"],&rows);err!=nil||rows==nil{return fail()}
		for _,row:=range rows{
			var shape map[string]json.RawMessage
			if err=json.Unmarshal(row,&shape);err!=nil||shape==nil{return fail()}
			if mode,ok:=shape["visible_byte"];ok{
				keys:=append(append([]string{},adapterKeys...),"visible_byte")
				if _,err=typedIRDependencyCapsuleKeys(row,keys...);err!=nil{return out,err}
				mk,e:=typedIRDependencyCapsuleKeys(mode,"parameter","maximum");if e!=nil{return out,e}
				for _,key:=range []string{"parameter","maximum"}{var value *int;if e=json.Unmarshal(mk[key],&value);e!=nil||value==nil{return fail()}}
			}else if _,err=typedIRDependencyCapsuleKeys(row,adapterKeys...);err!=nil{return out,err}
		}
	}
	if err=typedIRDependencyCapsuleArray(fields["error_roots"],"variable","go_file","go_sha256","declaration_sha256","rhs_sha256");err!=nil{return out,err}
	decoder:=json.NewDecoder(bytes.NewReader(raw));decoder.DisallowUnknownFields()
	if err=decoder.Decode(&out);err!=nil{return out,err}
	r:=out.Resource
	if out.Schema!=header.Schema||!typedIRExternalPackagePath(r.Package)||!token.IsIdentifier(r.Type)||r.Type=="_"||
		!typedIRManualRelative(r.GoFile,".go")||!typedIRManualCanonicalDigest(r.GoSHA256)||!typedIRManualCanonicalDigest(r.TypeSHA256)||
		!typedIRManualRelative(r.RustFile,".rs")||!typedIRManualCanonicalDigest(r.RustSHA256)||!typedIROwnedLifecycleRustIdent(r.State){
		return fail()
	}
	if out.Schema==typedIROwnedV10Schema{return typedIROwnedV10ValidateManifest(out)}
 seen,hand:=map[string]bool{},map[string]bool{}
	counts:=map[string]int{}
	visibleCount:=0
	for _,a:=range out.Adapters{
		if a.ID==""||seen[a.ID]||hand[a.Hand]||!token.IsIdentifier(a.Function)||a.Function=="_"||a.Function=="main"||a.Function=="init"||
			!typedIRManualRelative(a.GoFile,".go")||!typedIRManualCanonicalDigest(a.GoSHA256)||
			!typedIRManualCanonicalDigest(a.DeclarationSHA256)||!typedIRManualCanonicalDigest(a.BodySHA256)||
			!typedIRManualCanonicalDigest(a.ABISHA256)||!typedIRManualLocalResourceRole(a.Hand)||!typedIROwnedLifecycleRustIdent(a.Hand){return fail()}
		switch a.Mode{case "construct_owned","read_owned","retire_idempotent":default:return fail()}
		if m:=a.VisibleByte;m!=nil{
			if out.Schema!=typedIROwnedV8Schema&&out.Schema!=typedIROwnedV9Schema||a.Mode!="read_owned"||m.Parameter<0||m.Maximum<=0||m.Maximum>64*1024*1024{return fail()}
			visibleCount++
		}
		seen[a.ID]=true;hand[a.Hand]=true;counts[a.Mode]++
	}
	if counts["construct_owned"]!=1||counts["retire_idempotent"]!=1||counts["read_owned"]==0||out.Schema==typedIROwnedV8Schema&&visibleCount==0{return fail()}
	rootNames:=map[string]bool{}
	for _,r:=range out.ErrorRoots{
		if !token.IsIdentifier(r.Variable)||!typedIROwnedLifecycleRustIdent(r.Variable)||rootNames[r.Variable]||
			!typedIRManualRelative(r.GoFile,".go")||!typedIRManualCanonicalDigest(r.GoSHA256)||
			!typedIRManualCanonicalDigest(r.DeclarationSHA256)||!typedIRManualCanonicalDigest(r.RHSSHA256){return fail()}
		rootNames[r.Variable]=true
	}
	if len(rootNames)==0{return fail()}
	return out,nil
}

// Probe only the explicitly requested manifest, using its existing
// canonical local module path rule. A non-v7 or unreadable old manifest
// retains its original later loader/error path.
func prepareTypedIROwnedV7Input(src,name string)(*typedIROwnedV7Input,error){
	if name==""{return nil,nil}
	path,raw,err:=typedIRManualInputBytes(&IRProgram{Compiler:&Compiler{root:src}},name)
	if err!=nil{return nil,nil}
	var envelope struct{Schema string `json:"schema"`}
	if err=json.Unmarshal(raw,&envelope);err!=nil{return nil,nil}
 if envelope.Schema==typedIROwnedV13Schema{
  registration,err:=typedIRDecodeArchivedOwnedCallableRegistrationSupplement(raw);if err!=nil{return nil,err}
  root:=filepath.Dir(path)
  startupRaw,startupPath,err:=typedIRReadArchivedOwnedCallableStartupManifest(root,registration);if err!=nil{return nil,err}
  supplement,err:=typedIRDecodeArchivedOwnedStartupSupplement(startupRaw);if err!=nil{return nil,err}
  sourceRaw,sourcePath,err:=typedIRReadArchivedOwnedStartupResourceManifest(root,supplement);if err!=nil{return nil,err}
  m,err:=typedIROwnedV11Decode(sourceRaw);if err!=nil{return nil,err}
  if sourcePath==path||startupPath==path||sourcePath==startupPath{return nil,fmt.Errorf("archive resource/startup/registration manifests must be physically distinct")}
  return &typedIROwnedV7Input{path:path,root:root,raw:append([]byte(nil),sourceRaw...),
   manifest:typedIROwnedV7Manifest{Schema:typedIROwnedV13Schema,Resource:m.Resource},archiveCut:&m,
   archiveStartup:supplement,archiveStartupRaw:append([]byte(nil),startupRaw...),archiveResourceManifestPath:sourcePath,
   archiveRegistration:registration,archiveRegistrationRaw:append([]byte(nil),raw...),archiveStartupManifestPath:startupPath},nil
 }
 if envelope.Schema==typedIROwnedV12Schema{
  supplement,err:=typedIRDecodeArchivedOwnedStartupSupplement(raw);if err!=nil{return nil,err}
  sourceRaw,sourcePath,err:=typedIRReadArchivedOwnedStartupResourceManifest(filepath.Dir(path),supplement)
  if err!=nil{return nil,err}
  m,err:=typedIROwnedV11Decode(sourceRaw);if err!=nil{return nil,err}
  if sourcePath==path{return nil,fmt.Errorf("startup supplement and retained archived resource manifest must be distinct")}
  return &typedIROwnedV7Input{path:path,root:filepath.Dir(path),raw:append([]byte(nil),sourceRaw...),
   manifest:typedIROwnedV7Manifest{Schema:typedIROwnedV12Schema,Resource:m.Resource},archiveCut:&m,
   archiveStartup:supplement,archiveStartupRaw:append([]byte(nil),raw...),archiveResourceManifestPath:sourcePath},nil
 }
 if envelope.Schema==typedIROwnedV11Schema{
  m,err:=typedIROwnedV11Decode(raw);if err!=nil{return nil,err}
  return &typedIROwnedV7Input{path:path,root:filepath.Dir(path),raw:append([]byte(nil),raw...),manifest:typedIROwnedV7Manifest{Schema:m.Schema,Resource:m.Resource},archiveCut:&m},nil
 }
 if envelope.Schema!=typedIROwnedV7Schema&&envelope.Schema!=typedIROwnedV8Schema&&envelope.Schema!=typedIROwnedV9Schema&&envelope.Schema!=typedIROwnedV10Schema{return nil,nil}
	m,err:=typedIROwnedV7Decode(raw);if err!=nil{return nil,err}
	return &typedIROwnedV7Input{path:path,root:filepath.Dir(path),raw:append([]byte(nil),raw...),manifest:m},nil
}

func (in *typedIROwnedV7Input) bindSource(p *IRProgram)error{
 if in!=nil&&in.archiveSourceIntent(){return in.bindArchiveSourceCut(p)}
	fail:=func(reason string)error{return fmt.Errorf("unproved exact v7 owned-resource source: %s",reason)}
	if in==nil||p==nil||p.Compiler==nil||p.Compiler.fs==nil||p.ownedV7!=in||in.program!=nil||len(p.Files)<2||
		p.archiveSource!=nil||p.manualOrdinaryResources!=nil||p.selectedSourceDispositions!=nil||p.localSourceDisposition!=nil{
		return fail("actual selected ordinary source registry")
	}
	r:=in.manifest.Resource
	pkg:=p.Compiler.pkgs[r.Package]
	if pkg==nil||pkg.Type==nil||pkg.Info==nil||pkg.Type.Path()!=r.Package||p.packageIDs[pkg.Type]==0{return fail("actual checked resource package")}
	obj,_:=pkg.Type.Scope().Lookup(r.Type).(*types.TypeName)
	if obj==nil||obj.IsAlias(){return fail("canonical original resource nominal")}
	owner,_:=obj.Type().(*types.Named)
	if _,ok:=typedIROwnedLifecycleNominal(owner);!ok{return fail("actual original resource type")}
	if _,ok:=owner.Underlying().(*types.Struct);!ok{return fail("actual original owner record")}
	var nominal *ast.TypeSpec;var fid IRFileID
	for _,f:=range pkg.Files{
		id:=p.fileIDs[f]
		if id==0||int(id)>=len(p.Files){return fail("actual original physical owner file")}
		for _,node:=range f.Decls{
			d,ok:=node.(*ast.GenDecl);if !ok||d.Tok!=token.TYPE{continue}
			for _,spec:=range d.Specs{
				ts,ok:=spec.(*ast.TypeSpec)
				if !ok||pkg.Info.Defs[ts.Name]!=obj{continue}
				if nominal!=nil||len(d.Specs)!=1||ts.Assign.IsValid(){return fail("actual standalone resource TypeSpec")}
				nominal,fid=ts,id
			}
		}
	}
	if nominal==nil||p.Files[fid].Path!=r.GoFile||typedIRManualDigest(p.Files[fid].Source)!=r.GoSHA256{return fail("exact original nominal source file")}
	sha,err:=typedIRManualMaintenanceRegionSHA(p,fid,nominal)
	if err!=nil||sha!=r.TypeSHA256{return fail("exact original nominal TypeSpec pin")}
	physical,hand,err:=typedIRManualRustBytes(in.root,r.RustFile)
	if err!=nil||typedIRManualDigest(hand)!=r.RustSHA256{return fail("exact shared user hand asset")}
	if in.manifest.Schema==typedIROwnedV10Schema{
  // The actual module snapshot is already captured by the loader.
  // Source-only delegated/view proofs independently call the common
  // snapshot check before a terminal type is admitted. Bind only the
  // program identity provisionally; keep all terminal/ABI fields in
  // a private staged input until every source proof succeeds.
  if in.modules==nil||in.owner!=nil||in.typeNode!=nil||in.typeFile!=0||len(in.operations)!=0||in.derived!=nil{return fail("actual unbound derived source module snapshot")}
  in.program=p
  staged:=*in
  if err:=staged.bindDerivedSource(p,pkg,owner,nominal,fid,physical,hand);err!=nil{in.program=nil;return err}
  *in=staged
  return nil
 }
 var contracts []*typedIROwnedLifecycleContract
	ops:=[]*typedIROwnedV7Operation{}
	by:=map[*types.Func]*typedIROwnedV7Operation{}
	var construct,retire *typedIROwnedV7Operation
	for _,spec:=range in.manifest.Adapters{
		var fn *types.Func
		if spec.Mode=="construct_owned"{fn,_=pkg.Type.Scope().Lookup(spec.Function).(*types.Func)}else{
			sel:=types.NewMethodSet(types.NewPointer(owner)).Lookup(pkg.Type,spec.Function)
			if sel!=nil&&len(sel.Index())==1{fn,_=sel.Obj().(*types.Func)}
		}
		c,err:=typedIROwnedLifecycleContractFor(p,owner,fn,spec.Mode,nil)
		if err!=nil{return err}
		abi:=c.ABI
		if spec.VisibleByte!=nil{abi=typedIROwnedVisibleByteABISHA(abi,*spec.VisibleByte)}
		if c.Declaration.ID!=spec.ID||c.Declaration.GoFile!=spec.GoFile||c.Declaration.GoSHA256!=spec.GoSHA256||
			c.Declaration.DeclarationSHA256!=spec.DeclarationSHA256||c.Declaration.BodySHA256!=spec.BodySHA256||
			abi==""||abi!=spec.ABISHA256||by[fn]!=nil{return fail("exact selected stable declaration/body/ABI")}
		// First real generated wrapper profile accepts canonical
		// scalar arguments and explicitly flattened scalar records.
		// Visible byte/string/zero-only aggregates require later proof.
		sig:=fn.Type().(*types.Signature)
		if spec.VisibleByte!=nil&&(spec.VisibleByte.Parameter<0||spec.VisibleByte.Parameter>=sig.Params().Len()){return fail("actual visible-byte parameter index")}
		for j:=0;j<sig.Params().Len();j++{
			t:=sig.Params().At(j).Type()
			if spec.VisibleByte!=nil&&spec.VisibleByte.Parameter==j{
				if !types.Identical(t,types.NewSlice(types.Typ[types.Uint8])){return fail("actual canonical visible-byte input parameter")};continue
			}
			if _,ok:=typedIROwnedLifecycleRustScalar(t);ok{continue}
			n,ok:=types.Unalias(t).(*types.Named)
			if !ok{return fail("actual scalar or named scalar-record argument")}
			st,ok:=n.Underlying().(*types.Struct)
			if !ok||st.NumFields()==0{return fail("actual nonempty explicit scalar record")}
			for k:=0;k<st.NumFields();k++{
				field:=st.Field(k)
				if field.Embedded()||!field.Exported(){return fail("actual direct exported scalar record field")}
				if _,ok:=typedIROwnedLifecycleRustScalar(field.Type());!ok{return fail("actual canonical scalar record field ABI")}
			}
		}
		op:=&typedIROwnedV7Operation{spec:spec,contract:c}
		by[fn]=op;ops=append(ops,op);contracts=append(contracts,c)
		if spec.Mode=="construct_owned"{construct=op}else if spec.Mode=="retire_idempotent"{retire=op}
	}
	if construct==nil||retire==nil{return fail("actual owner constructor/retire")}
	closed,err:=typedIROwnedLifecycleGuardFor(p,retire.contract,nil,nil);if err!=nil{return err}
	if err=typedIROwnedLifecycleDirectBoolRetire(p,closed);err!=nil{return err}
	retire.guard=closed
	for _,op:=range ops{
		if op!=construct&&op!=retire{
			g,err:=typedIROwnedLifecycleGuardFor(p,op.contract,nil,nil);if err!=nil{return err}
			if g.Closed!=closed.Closed||g.SourceError==nil{return fail("actual common original owner closed-state/root identity")}
			op.guard=g
		}
		roots,err:=typedIROwnedLifecycleReturnRoots(p,op.contract);if err!=nil{return err}
		op.roots=roots
		if op.contract.Mode=="read_owned"{
			t:=op.contract.Origin.Type().(*types.Signature).Results().At(0).Type()
			if types.Identical(t,types.NewSlice(types.Typ[types.Uint8])){
				if err:=typedIROwnedLifecycleFreshByteReturns(p,op.contract);err!=nil{return err}
			}else if _,ok:=typedIROwnedLifecycleRustScalar(t);!ok{return fail("actual direct scalar or fresh bytes result")}
		}
	}
	rootBindings,err:=in.sourceErrorRoots(p,pkg,ops)
 if err!=nil{return err}
	var forward *typedIROwnedForwarderSourcePlan
	if in.manifest.Schema==typedIROwnedV9Schema{
		forward,err=prepareTypedIROwnedForwarderSourcePlan(p,owner,contracts);if err!=nil{return err}
	}else if err:=typedIROwnedLifecycleDirectHandleFence(p,owner,contracts);err!=nil{return err}
	if err:=typedIROwnedLifecycleStableFields(p,owner,nil,contracts,nil,closed,nil);err!=nil{return err}
	for _,op:=range ops{if op.spec.VisibleByte!=nil{
		proof,err:=typedIROwnedLifecycleVisibleByteProofWithForward(p,op.contract,contracts,*op.spec.VisibleByte,forward);if err!=nil{return err}
		op.visibleByte=proof
	}}
	// Stable wrapper numbering follows physical original source, not
	// user manifest order or an arbitrary Rust callable name.
	sort.Slice(ops,func(i,j int)bool{
		a,b:=ops[i].contract.Declaration,ops[j].contract.Declaration
		if a.GoFile!=b.GoFile{return a.GoFile<b.GoFile};return a.decl.Pos()<b.decl.Pos()
	})
	in.program,in.owner,in.typeNode,in.typeFile=p,owner,nominal,fid
	in.operations,in.byOrigin,in.construct,in.retire=ops,by,construct,retire
	in.physicalRust,in.rust=physical,append([]byte(nil),hand...)
	in.rootBindings=rootBindings
	in.forwardSource=forward
	return nil
}

func (in *typedIROwnedV7Input) terminal(p *IRProgram,n *types.Named)bool{
	return in!=nil&&p!=nil&&in.program==p&&p.ownedV7==in&&n!=nil&&(n==in.owner||in.manifest.Schema==typedIROwnedV10Schema&&in.derived!=nil&&n==in.derived.child)&&in.typeNode!=nil&&len(in.operations)>0
}
