package compiler

// Actual ordinary v7 manual asset emitter. The shared hand file is
// copied once, each stable checked operation has its own typed ABI
// wrapper, and the existing manual asset receipt owns all paths.
// No derived interface/dynamic method or maintenance admission here.
import (
	_ "embed"
	"encoding/json"
	"fmt"
	"go/types"
	"path/filepath"
	"sort"
	"strings"
)

//go:embed runtime/go_native_owned_resource_lifecycle.rs
var typedIROwnedV7Runtime []byte

//go:embed runtime/go_native_derived_copy.rs
var typedIROwnedV10CopyRuntime []byte

//go:embed runtime/go_native_visible_byte_input.rs
var typedIROwnedVisibleByteRuntime []byte

type typedIROwnedV7RootReceipt struct{
	Spec typedIROwnedV7RootSpec `json:"source"`
	ID string `json:"id"`
	Symbol IRSymbolID `json:"symbol"`
}
type typedIROwnedV7ResourceReceipt struct{
	ID string `json:"id"`
	Spec typedIROwnedV7ResourceSpec `json:"source"`
	HandPath string `json:"hand_path"`
	HandSHA256 string `json:"hand_sha256"`
	RootModulePath string `json:"root_module_path"`
	RootModuleSHA256 string `json:"root_module_sha256"`
	RuntimeSHA256 map[string]string `json:"runtime_sha256"`
	ErrorRoots []typedIROwnedV7RootReceipt `json:"error_roots"`
	OrdinaryForwarding *typedIROwnedForwardingReceipt `json:"ordinary_forwarding,omitempty"`
 Derived *typedIROwnedV10Receipt `json:"derived,omitempty"`
}

func(e irRustEmitter) ownedV7Type(id IRTypeID)(string,bool,error){
	if e.p==nil||e.p.ownedV7==nil||id==0||int(id)>=len(e.p.Types){return "",false,nil}
	in:=e.p.ownedV7;row:=e.p.Types[id]
	if in.manifest.Schema==typedIROwnedV10Schema&&in.derived!=nil&&row.Go==in.derived.child{
  if !in.terminal(e.p,in.derived.child)||row.ID!=id||row.Kind!=IRTypeNamed||row.Underlying!=0||in.manifest.Child==nil||
  !typedIROwnedLifecycleRustIdent(in.manifest.Resource.State)||!typedIROwnedLifecycleRustIdent(in.manifest.Child.State){return "",true,fmt.Errorf("unproved actual derived opaque resource nominal terminal")}
  return "crate::go_native_local_resource::LocalResourceHeader<crate::go_native_owned_resource_lifecycle::DerivedState<crate::hand_operations::"+in.manifest.Resource.State+", crate::hand_operations::"+in.manifest.Child.State+">>",true,nil
 }
 if row.Go!=in.owner{return "",false,nil}
	if !in.terminal(e.p,in.owner)||row.ID!=id||row.Kind!=IRTypeNamed||row.Underlying!=0||
		!typedIROwnedLifecycleRustIdent(in.manifest.Resource.State){return "",true,fmt.Errorf("unproved actual v7 opaque resource nominal terminal")}
	return "crate::go_native_local_resource::LocalResourceHeader<crate::hand_operations::"+in.manifest.Resource.State+">",true,nil
}

func (in *typedIROwnedV7Input) artifact(e irRustEmitter,b *typedIRManualBinding)(*typedIRManualArtifact,error){
	fail:=func(reason string)(*typedIRManualArtifact,error){return nil,fmt.Errorf("unproved actual v7 resource wrapper: %s",reason)}
	if in==nil||e.p==nil||e.p!=in.program||e.p.ownedV7!=in||e.fn==nil||b==nil||b.function!=e.fn||
		b.decl==nil||b.decl.lifecycle==nil||in.byOrigin[b.decl.origin]!=b.decl.lifecycle{return fail("actual retained wrapper owner")}
	if err:=verifyTypedIRManualBody(e.p,e.fn);err!=nil{return nil,err}
	op:=b.decl.lifecycle;c:=op.contract
	if err:=in.revalidateOperation(b.decl);err!=nil{return nil,err}
	d:=b.decl
	module:=fmt.Sprintf("manual_adapter_%d",d.id)
	params,args:=[]string{},[]string{}
	var visibleArg string
	var visibleReceipt *typedIROwnedVisibleByteReceipt
	if op.visibleByte!=nil{
		var contracts []*typedIROwnedLifecycleContract
		for _,part:=range in.operations{contracts=append(contracts,part.contract)}
		if err:=op.visibleByte.revalidate(e.p,c,contracts);err!=nil{return nil,err}
		visibleReceipt=&typedIROwnedVisibleByteReceipt{Mode:op.visibleByte.mode,SourceABI:c.ABI,ABI:op.spec.ABISHA256,RuntimeSHA:typedIRManualDigest(typedIROwnedVisibleByteRuntime),Sites:append([]typedIROwnedVisibleByteSite(nil),op.visibleByte.sites...)}
	}
	if b.receiver!=0{
		r,err:=e.rustType(b.receiver);if err!=nil{return nil,err}
		params=append(params,"receiver: "+r)
	}
	for j,id:=range b.params{
		t,err:=e.rustType(id);if err!=nil{return nil,err}
		arg:=fmt.Sprintf("a%d",j);params=append(params,arg+": "+t)
		gotype:=c.Origin.Type().(*types.Signature).Params().At(j).Type()
		if op.visibleByte!=nil&&op.visibleByte.mode.Parameter==j{
			if visibleArg!=""||t!="crate::go_memory::Slice<u8>"||!types.Identical(gotype,types.NewSlice(types.Typ[types.Uint8])){return fail("actual checked visible byte carrier")}
			visibleArg=arg;args=append(args,"visible_bytes");continue
		}
		if scalar,ok:=typedIROwnedLifecycleRustScalar(gotype);ok{
			if scalar!=t{return fail("actual canonical scalar argument carrier")}
			args=append(args,arg);continue
		}
		// Explicit scalar-field hand ABI: derive each actual generated
		// record field from the bound Go type, never a Rust name guess.
		n,ok:=types.Unalias(gotype).(*types.Named)
		if !ok{return fail("actual named scalar-record argument")}
		st,ok:=n.Underlying().(*types.Struct)
		shape,valid:=e.memoryShape(id)
		if !ok||!valid||shape.Kind!=IRTypeStruct||len(shape.Fields)!=st.NumFields(){return fail("actual generated record shape")}
		for k,field:=range shape.Fields{
			f:=st.Field(k)
			if field.Go!=f||field.Name!=f.Name()||f.Embedded()||!f.Exported(){return fail("actual ordered original record field")}
			rt,err:=e.rustType(field.Type);if err!=nil{return nil,err}
			scalar,ok:=typedIROwnedLifecycleRustScalar(f.Type())
			if !ok||scalar!=rt{return fail("actual checked scalar record field carrier")}
			args=append(args,arg+"."+e.memoryFieldName(k,f.Name()))
		}
	}
	if (visibleArg!="")!=(op.visibleByte!=nil){return fail("actual complete visible-byte formal binding")}
	var results []string
	for _,id:=range b.results{t,err:=e.rustType(id);if err!=nil{return nil,err};results=append(results,t)}
	if len(results)==0||!typedIRImmutableTextErrorType(e.p,b.results[len(results)-1]){return fail("actual trailing Go error result")}
	nilError:="crate::go_interface::InterfaceValue::nil()"
	if results[len(results)-1]!="crate::go_interface::InterfaceValue"{return fail("actual generated Go error carrier")}
	var zero string
	if len(results)==2{
		z,err:=e.zero(b.results[0]);if err!=nil{return nil,err};zero=z
	}
	hand:="crate::hand_operations::"+op.spec.Hand
	joined:=func(prefix ...string)string{return strings.Join(append(append([]string{},prefix...),args...),", ")}
	policy:=func(g *typedIROwnedLifecycleGuard)string{
		v:="RootRole::"+g.SourceError.Name()
		return "ReceiverErrorPolicy { nil: Some("+v+"), retired: Some("+v+") }"
	}
	var invoke,success string
 derived:=in.manifest.Schema==typedIROwnedV10Schema&&in.derived!=nil
 child:=derived&&c.Owner==in.derived.child
 switch c.Mode{
	case "construct_owned":
		if b.receiver!=0||len(results)!=2||op!=in.construct{return fail("actual owned constructor result shape")}
		invoke=hand+"("+joined()+")"
		success="(new_local_resource(value), "+nilError+")"
	case "read_owned":
		if b.receiver==0||len(results)!=2||op.guard==nil||op.guard.SourceError==nil{return fail("actual owned read shape")}
		call:=hand+"("+joined("state")+")"
		if visibleArg!=""{
			// Original nil/retired guard must execute before any input
			// budget/sample effect. The checked fresh argument cannot
			// alias resource state or survive in the generated caller.
			call=fmt.Sprintf("crate::go_native_visible_byte_input::with_visible_readonly_bytes(&%s, %dusize, |visible_bytes| %s)",visibleArg,op.visibleByte.mode.Maximum,call)
		}
		if child{
   if op.delegated==nil||visibleArg!=""||len(args)!=0{return fail("actual exact delegated child read")}
   invoke="checked_derived_read(&receiver, "+policy(op.guard)+", "+policy(op.delegated.parentGuard)+", |parent, child| "+hand+"(parent, child))"
  }else{invoke="checked_resource_read(&receiver, "+policy(op.guard)+", |state| "+call+")"}
		if types.Identical(c.Origin.Type().(*types.Signature).Results().At(0).Type(),types.NewSlice(types.Typ[types.Uint8])){
			if results[0]!="crate::go_memory::Slice<u8>"{return fail("actual owned byte result carrier")}
			success="(materialize_owned_bytes(value).unwrap_or_else(|fault| panic!(\"unsupported owned bytes: {:?}\", fault)), "+nilError+")"
		}else{
			scalar,ok:=typedIROwnedLifecycleRustScalar(c.Origin.Type().(*types.Signature).Results().At(0).Type())
			if !ok||scalar!=results[0]{return fail("actual checked scalar result carrier")}
			success="(value, "+nilError+")"
		}
	case "retire_idempotent":
  if b.receiver==0||len(results)!=1||len(args)!=0||(!child&&op!=in.retire)||(child&&op!=in.derived.childClose){return fail("actual idempotent retire shape")}
  if child{invoke="checked_derived_retire(&receiver, RetirePolicy { nil: RetireAction::Success, retired: RetireAction::Success }, |state| "+hand+"(state))"}else{
   invoke="checked_idempotent_retire(&receiver, RetirePolicy { nil: RetireAction::Success, retired: RetireAction::Success }, |state| "+hand+"(state))"}
  success=nilError
 case "derive_owned_interface":
  if !derived||child||op!=in.derived.derive||in.derived.dynamic==nil||in.derived.dynamic.planner!=e.interfaces||
   b.receiver==0||len(results)!=2||len(args)!=0||results[0]!="crate::go_interface::InterfaceValue"||op.guard==nil{return fail("actual checked derived interface construction")}
  invoke="construct_derived_resource(&receiver, "+policy(op.guard)+", |state| "+hand+"(state))"
  boxed,err:=e.interfaceBoxExpression(in.derived.dynamic.box,"value");if err!=nil{return nil,err}
  success="("+boxed+", "+nilError+")"
 case "read_view":
  if !child||op!=in.derived.view||in.derived.irViews==nil||op.guard==nil||op.guard.Parent!=in.derived.parent||
   b.receiver==0||len(args)!=0||len(results)!=2||results[0]!="crate::go_memory::Slice<u8>"{return fail("actual proved transient derived view")}
  invoke="checked_derived_read(&receiver, "+policy(op.guard)+", "+policy(op.guard)+", |parent, child| "+hand+"(parent, child))"
  success="(match value { Some(view) => crate::go_native_readonly_snapshot::materialize_readonly_view(view), None => crate::go_memory::Slice::default() }, "+nilError+")"
 case "write_error":
  if !child||op.guard==nil||op.guard.Parent!=in.derived.parent||b.receiver==0||len(results)!=1{return fail("actual checked derived write")}
  invoke="checked_derived_write(&receiver, "+policy(op.guard)+", "+policy(op.guard)+", |parent, child| "+hand+"("+joined("parent","child")+"))"
  success=nilError
	default:return fail("actual first v7 operation mode")
	}
	var out strings.Builder
	fmt.Fprintf(&out,"// Explicit generated owned-resource ABI for %s. Hand body is a separate shared asset.\n",c.Declaration.ID)
	out.WriteString("use crate::go_native_owned_resource_lifecycle::*;\nuse crate::go_native_local_resource::new_local_resource;\nuse crate::generated_resource::RootRole;\n")
	fmt.Fprintf(&out,"pub(crate) fn call(%s) -> %s {\n    match %s {\n        Outcome::Success(value) => %s,\n",strings.Join(params,", "),irResultType(results),invoke,success)
	for _,v:=range op.roots{
		binding:=in.rootBindings[v]
		if binding==nil||binding.root==nil||binding.root.variable!=v||binding.root.planner!=e.interfaces||
			binding.root.bindings!=b.bindings||binding.root.symbol==0{return fail("actual initialized source error root role")}
		root:=e.symbol(binding.root.symbol)+".with(|slot| slot.load())"
		if len(results)==2{root="("+zero+", "+root+")"}
		fmt.Fprintf(&out,"        Outcome::SourceError(RootRole::%s) => %s,\n",v.Name(),root)
	}
	out.WriteString("        Outcome::SourceError(_) => panic!(\"unsupported unselected resource source error role\"),\n        Outcome::Unsupported(fault) => panic!(\"unsupported explicit owned resource operation: {:?}\", fault),\n    }\n}\n")
	wrapper:=[]byte(out.String())
	return &typedIRManualArtifact{Module:module,GoPackage:d.spec.Package,GoFile:d.spec.GoFile,GoSHA256:d.spec.GoSHA256,
		Function:d.spec.Function,ReceiverType:d.spec.ReceiverType,ReceiverMode:d.spec.ReceiverMode,
		GoSignature:c.Declaration.GoSignature,Instance:b.function.Instance,Symbol:b.function.Symbol,Span:e.p.Span(d.file,d.decl),
		OriginalRust:"src/go/"+strings.TrimSuffix(d.spec.GoFile,".go")+".rs",WrapperPath:"src/"+module+".rs",
		SourcePath:"src/hand_operations.rs",InputRustFile:d.spec.RustFile,RustSHA256:d.spec.RustSHA256,
		WrapperSHA256:typedIRManualDigest(wrapper),Modes:append([]typedIRManualArgMode{},d.spec.Args...),Role:"manual",
		Wrapper:wrapper,Source:append([]byte(nil),in.rust...),OwnedResourceID:"go.resource/v1:"+in.manifest.Resource.Package+"#"+in.manifest.Resource.Type,
		DeclarationID:c.Declaration.ID,DeclarationSHA256:c.Declaration.DeclarationSHA256,BodySHA256:c.Declaration.BodySHA256,
		OwnedABI:op.spec.ABISHA256,OwnedOperation:c.Mode,HandSymbol:op.spec.Hand,VisibleByteInput:visibleReceipt,
  OperationOwner:op.spec.Owner,DelegatedRead:op.delegated},nil
}

func appendTypedIROwnedV7Assets(e irRustEmitter,root *strings.Builder,out map[string][]byte)error{
	p:=e.p
	if p==nil||p.ownedV7==nil||p.manualPlan==nil||p.manualPlan.ownedV7!=p.ownedV7||root==nil||out==nil{return fmt.Errorf("missing exact emitted v7 manual owner")}
	in:=p.ownedV7
	if err:=verifyTypedIRManualProgram(p);err!=nil{return err}
	var bindings *typedIRInstanceBindings
	for _,own:=range p.manualBodies{
		if own==nil||own.bindings==nil{return fmt.Errorf("missing actual retained v7 shell")}
		if bindings!=nil&&bindings!=own.bindings{return fmt.Errorf("different actual retained v7 graph")}
		bindings=own.bindings
	}
	if err:=verifyTypedIRManualMethodInterfaceScope(p,bindings,e.interfaces);err!=nil{return err}
	if err:=p.recheckManualInput();err!=nil{return err}
	if err:=in.bindErrorRoots(p,bindings,e.interfaces);err!=nil{return err}
	rel,err:=filepath.Rel(p.Compiler.root,p.manualManifestPath)
	if err!=nil||!inPathOwnedV7(p.Compiler.root,p.manualManifestPath){return fmt.Errorf("different actual v7 manifest custody")}
	receipt:=typedIRManualAssetReceipt{Schema:"go2rust-manual-adapters/receipt-v6",ManifestPath:filepath.ToSlash(rel),ManifestSHA256:typedIRManualDigest(p.manualPlan.manifest)}
	if in.manifest.Schema==typedIROwnedV8Schema{receipt.Schema="go2rust-manual-adapters/receipt-v7"}
	if in.manifest.Schema==typedIROwnedV9Schema{receipt.Schema="go2rust-manual-adapters/receipt-v8"}
 if in.manifest.Schema==typedIROwnedV10Schema{receipt.Schema="go2rust-manual-adapters/receipt-v9"}
	resource:=&typedIROwnedV7ResourceReceipt{ID:"go.resource/v1:"+in.manifest.Resource.Package+"#"+in.manifest.Resource.Type,
		Spec:in.manifest.Resource,HandPath:"src/hand_operations.rs",HandSHA256:typedIRManualDigest(in.rust),
		RootModulePath:"src/generated_resource.rs",RuntimeSHA256:map[string]string{},ErrorRoots:[]typedIROwnedV7RootReceipt{}}
	if in.manifest.Schema==typedIROwnedV10Schema{
  derived,err:=in.derivedReceipt(p,out);if err!=nil{return err};resource.Derived=derived
 }
 if in.manifest.Schema==typedIROwnedV9Schema{
		if in.forwardIR==nil{return fmt.Errorf("missing actual generated forwarder receipt")}
		forward,err:=in.forwardIR.receipt(p);if err!=nil{return err};resource.OrdinaryForwarding=forward
	}
	add:=func(path string,data []byte)error{
		if len(data)==0{return fmt.Errorf("empty actual v7 asset %s",path)}
		if _,ok:=out[path];ok{return fmt.Errorf("duplicate actual v7 asset %s",path)}
		out[path]=append([]byte(nil),data...);return nil
	}
	if err:=add(resource.HandPath,in.rust);err!=nil{return err}
	root.WriteString("#[forbid(unsafe_code)]\nmod hand_operations;\n")
	var role strings.Builder
	role.WriteString("// Generated checked source error roles for the explicit owned resource.\n#[derive(Clone,Copy,Debug,PartialEq,Eq)]\npub(crate) enum RootRole {\n")
	var roots []*typedIROwnedV7ErrorRoot
	for _,r:=range in.rootBindings{roots=append(roots,r)}
	sort.Slice(roots,func(i,j int)bool{return roots[i].variable.Name()<roots[j].variable.Name()})
	for _,r:=range roots{
		fmt.Fprintf(&role,"    %s,\n",r.variable.Name())
		resource.ErrorRoots=append(resource.ErrorRoots,typedIROwnedV7RootReceipt{r.spec,r.variable.Pkg().Path()+"#"+r.variable.Name(),r.root.symbol})
	}
	role.WriteString("}\n")
	roleRaw:=[]byte(role.String());resource.RootModuleSHA256=typedIRManualDigest(roleRaw)
	if err:=add(resource.RootModulePath,roleRaw);err!=nil{return err}
	root.WriteString("mod generated_resource;\n")
	runtimes:=[]struct{name string;raw []byte}{
		{"go_native_local_resource",typedIRManualLocalResourceRuntime},
		{"go_native_readonly_snapshot",typedIRManualReadonlySnapshotRuntime},
		{"go_native_owned_resource_lifecycle",typedIROwnedV7Runtime},
	}
	if in.manifest.Schema==typedIROwnedV10Schema{runtimes=append(runtimes,struct{name string;raw []byte}{"go_native_derived_copy",typedIROwnedV10CopyRuntime})}
 hasVisible:=false
	for _,op:=range in.operations{if op.visibleByte!=nil{hasVisible=true}}
	if in.manifest.Schema==typedIROwnedV8Schema||in.manifest.Schema==typedIROwnedV9Schema&&hasVisible{runtimes=append(runtimes,struct{name string;raw []byte}{"go_native_visible_byte_input",typedIROwnedVisibleByteRuntime})}
	for _,rt:=range runtimes{
		path:="src/"+rt.name+".rs"
		if err:=add(path,rt.raw);err!=nil{return err}
		resource.RuntimeSHA256[path]=typedIRManualDigest(rt.raw)
		fmt.Fprintf(root,"mod %s;\n",rt.name)
	}
	byID:=map[int]*typedIRManualBinding{}
	for _,f:=range p.Functions{
		count:=0;for _,b:=range f.Blocks[1:]{count+=len(b.Instrs)}
		if f.ManualAdapter!=0{
			if byID[f.ManualAdapter]!=nil{return fmt.Errorf("duplicate actual v7 manual adapter ID")}
			byID[f.ManualAdapter]=p.manualBodies[f.Symbol]
			receipt.ManualBodies++;receipt.ManualWrapperOperations+=count
			continue
		}
		receipt.GeneratedOperations+=count
		switch{case f.InitOwner:receipt.GeneratedPackageInitializers++
		case f.Closure!=0:receipt.GeneratedClosureBodies++
		case f.Instance!=0:receipt.GeneratedConcreteInstances++}
	}
	for _,d:=range p.manualPlan.decls{
		bound:=byID[d.id]
		if bound==nil||bound.decl!=d{return fmt.Errorf("missing actual emitted v7 manual adapter")}
		local:=e;local.fn=bound.function
		artifact,err:=in.artifact(local,bound);if err!=nil{return err}
		if len(out[artifact.OriginalRust])==0||artifact.SourcePath!=resource.HandPath||artifact.OwnedResourceID!=resource.ID{return fmt.Errorf("missing actual original v7 source counterpart")}
		if err:=add(artifact.WrapperPath,artifact.Wrapper);err!=nil{return err}
		fmt.Fprintf(root,"mod %s;\n",artifact.Module)
		receipt.Adapters=append(receipt.Adapters,artifact)
	}
	receipt.OwnedResource=resource
	raw,err:=json.MarshalIndent(receipt,"","  ");if err!=nil{return err}
	return add("go2rust-manual-adapters.json",append(raw,'\n'))
}

// Keep the existing module-relative physical manifest test, but avoid
// shadowing the common package helper by the local v7 input variable.
func inPathOwnedV7(root,path string)bool{return in(root,path)}
