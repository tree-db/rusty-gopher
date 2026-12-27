package compiler

// Authenticated source shape of an explicit archived hand cut. This
// stage records each actual checked declaration independently. A source
// shape is not a renderer, source-effect grant, or startup omission.
import (
 "encoding/json"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "sort"
)

type typedIROwnedV11OperationObservation struct{
 Owner string `json:"owner"`
 Function string `json:"function"`
 ID string `json:"id"`
 Status string `json:"status"`
 Detail string `json:"detail,omitempty"`
 Source *typedIRDiagnosticDeclaration `json:"source,omitempty"`
 ABISHA256 string `json:"abi_sha256,omitempty"`
}
type typedIROwnedV11StartupObservation struct{
 Package string `json:"package"`
 Variables int `json:"checked_initializers"`
 ExplicitInit int `json:"explicit_init_functions"`
 Status string `json:"status"`
}
type typedIROwnedV11AuthorReport struct{
 Schema string `json:"schema"`
 Operations []typedIROwnedV11OperationObservation `json:"operations"`
 Startup []typedIROwnedV11StartupObservation `json:"startup"`
 Refusals []string `json:"refusals"`
 ManifestSHA256 string `json:"manifest_sha256,omitempty"`
}

func typedIROwnedV11CheckedNamed(p *IRProgram,path,name string)(*types.Named,error){
 if p==nil||p.Compiler==nil{return nil,fmt.Errorf("missing checked archive source")}
 for _,r:=range p.Packages[1:]{
  q:=p.SourcePackage(r.ID)
  if q==nil||q.Type==nil||q.Type.Path()!=path{continue}
  obj,ok:=q.Type.Scope().Lookup(name).(*types.TypeName)
  if !ok||obj.IsAlias(){break}
  n,ok:=obj.Type().(*types.Named);if !ok||n.Obj()!=obj{break}
  if _,ok:=n.Underlying().(*types.Struct);!ok{break}
  return n,nil
 }
 return nil,fmt.Errorf("missing actual checked nominal %s.%s",path,name)
}

func typedIROwnedV11Pinned(expected,actual string)bool{return expected==""||expected==actual}

func typedIROwnedV11ErrorRoot(p *IRProgram,owner *types.Named,spec typedIROwnedV7RootSpec)(typedIROwnedV7RootSpec,error){
 fail:=func()(typedIROwnedV7RootSpec,error){return typedIROwnedV7RootSpec{},fmt.Errorf("unproved selected actual source error root %s",spec.Variable)}
 pkg:=p.SourcePackage(p.packageIDs[owner.Obj().Pkg()])
 if pkg==nil||pkg.Type!=owner.Obj().Pkg()||pkg.Info==nil{return fail()}
 v,_:=pkg.Type.Scope().Lookup(spec.Variable).(*types.Var)
 if v==nil||!types.Identical(v.Type(),types.Universe.Lookup("error").Type()){return fail()}
 var init *types.Initializer
 for _,x:=range pkg.Info.InitOrder{
  if x==nil{return fail()}
  for _,lhs:=range x.Lhs{if lhs==v{if init!=nil||len(x.Lhs)!=1{return fail()};init=x}}
 }
 if init==nil||init.Rhs==nil{return fail()}
 var out *typedIROwnedV7RootSpec
 for _,f:=range pkg.Files{
  file:=p.fileIDs[f];if file==0||int(file)>=len(p.Files)||p.Files[file].AST!=f{return fail()}
  for _,node:=range f.Decls{
   gen,ok:=node.(*ast.GenDecl);if !ok||gen.Tok!=token.VAR{continue}
   for _,raw:=range gen.Specs{
    d,ok:=raw.(*ast.ValueSpec);if !ok{continue}
    for _,name:=range d.Names{if pkg.Info.Defs[name]==v{
     if out!=nil||len(d.Names)!=1||len(d.Values)!=1||d.Values[0]!=init.Rhs{return fail()}
     declSHA,e:=typedIRManualMaintenanceRegionSHA(p,file,d);if e!=nil{return typedIROwnedV7RootSpec{},e}
     rhsSHA,e:=typedIRManualMaintenanceRegionSHA(p,file,init.Rhs);if e!=nil{return typedIROwnedV7RootSpec{},e}
     x:=typedIROwnedV7RootSpec{Variable:spec.Variable,GoFile:p.Files[file].Path,GoSHA256:typedIRManualDigest(p.Files[file].Source),DeclarationSHA256:declSHA,RHSSHA256:rhsSHA}
     out=&x
    }}
   }
  }
 }
 if out==nil||!typedIROwnedV11Pinned(spec.GoFile,out.GoFile)||!typedIROwnedV11Pinned(spec.GoSHA256,out.GoSHA256)||
 !typedIROwnedV11Pinned(spec.DeclarationSHA256,out.DeclarationSHA256)||!typedIROwnedV11Pinned(spec.RHSSHA256,out.RHSSHA256){return fail()}
 return *out,nil
}

// Keep the two resource pointer terminals nominal and source-pinned.
// By-value records and interface method signatures retain their actual
// recursive checker shape. This records Go ABI shape, not Rust layout.
func typedIROwnedV11Signature(p *IRProgram,sig *types.Signature,owner,child *types.Named)(any,error){
 if sig==nil||sig.Variadic()||typedIRParamLen(sig.TypeParams())!=0||typedIRParamLen(sig.RecvTypeParams())!=0{return nil,fmt.Errorf("unsupported actual selected signature")}
 shape:=func(t types.Type)(any,error){
  for _,n:=range []*types.Named{owner,child}{
   if types.Identical(t,types.NewPointer(n)){
    custody,_,err:=typedIROwnedProjectionNominal(p,n);return []any{"resource_pointer",custody},err
   }
  }
  if types.Identical(t,types.Universe.Lookup("error").Type()){return []any{"canonical_error"},nil}
  return typedIROwnedProjectionTypeShape(p,t)
 }
 tuple:=func(t *types.Tuple)([]any,error){
  out:=[]any{}
  for i:=0;i<t.Len();i++{v,err:=shape(t.At(i).Type());if err!=nil{return nil,err};out=append(out,v)}
  return out,nil
 }
 var recv any
 if sig.Recv()!=nil{v,err:=shape(sig.Recv().Type());if err!=nil{return nil,err};recv=v}
 params,err:=tuple(sig.Params());if err!=nil{return nil,err}
 results,err:=tuple(sig.Results());if err!=nil{return nil,err}
 return []any{"checked_resource_signature",recv,params,results},nil
}

// The stable v11 encoding can be compared by independent checked-source
// candidates. Computing this digest does not grant a source cut.
func typedIROwnedV11OperationABI(id string,shape any,row typedIROwnedV11AdapterSpec)(string,error){
 raw,err:=json.Marshal([]any{"go2rust-owned-archive-cut-abi/v1",id,shape,row.Mode,row.ResultPolicy,row.ProjectedFields,row.ByteInputs})
 if err!=nil{return "",err}
 return typedIRManualDigest(raw),nil
}

func typedIROwnedV11CheckedOperation(p *IRProgram,owner,child *types.Named,row typedIROwnedV11AdapterSpec)(typedIROwnedV11AdapterSpec,*typedIRDiagnosticDeclaration,error){
 fail:=func(detail string)(typedIROwnedV11AdapterSpec,*typedIRDiagnosticDeclaration,error){return row,nil,fmt.Errorf("%s",detail)}
 n:=owner;if row.Owner=="child"{n=child}else if row.Owner!="parent"{return fail("invalid explicit operation owner")}
 var origin *types.Func
 if row.Mode=="construct_owned_projected"{
  origin,_=n.Obj().Pkg().Scope().Lookup(row.Function).(*types.Func)
 }else{
  sel:=types.NewMethodSet(types.NewPointer(n)).Lookup(n.Obj().Pkg(),row.Function)
  if sel==nil||len(sel.Index())!=1{return fail("missing exact original direct pointer method")}
  origin,_=sel.Obj().(*types.Func)
 }
 if origin==nil||origin.Origin()!=origin||origin.Pkg()!=n.Obj().Pkg(){return fail("missing actual selected declaration origin")}
 sig,_:=origin.Type().(*types.Signature)
 if sig==nil{return fail("missing actual checked signature")}
 if row.Mode=="construct_owned_projected"{if sig.Recv()!=nil{return fail("actual receiverless constructor")}}else if sig.Recv()==nil||!types.Identical(sig.Recv().Type(),types.NewPointer(n)){return fail("actual exact declared pointer receiver")}
 _,file,decl,err:=typedIROwnedLifecycleSource(p,origin);if err!=nil{return row,nil,err}
 source,err:=typedIRDiagnosticDeclarationFor(p,file,decl);if err!=nil{return row,nil,err}
 if source.origin!=origin||source.Generic||source.BodySHA256==""{return fail("actual non-generic original function body")}
 if !typedIROwnedV11Pinned(row.ID,source.ID)||!typedIROwnedV11Pinned(row.GoFile,source.GoFile)||!typedIROwnedV11Pinned(row.GoSHA256,source.GoSHA256)||
 !typedIROwnedV11Pinned(row.DeclarationSHA256,source.DeclarationSHA256)||!typedIROwnedV11Pinned(row.BodySHA256,source.BodySHA256){return row,&source,fmt.Errorf("different actual source declaration pins")}
 // Each requested mode must at least match its actual Go signature.
 // More detailed ownership/effect/IR proofs remain separate.
 errType:=types.Universe.Lookup("error").Type()
 bytesType:=types.NewSlice(types.Typ[types.Uint8])
 result:=func(j int,t types.Type)bool{return j>=0&&j<sig.Results().Len()&&types.Identical(sig.Results().At(j).Type(),t)}
 param:=func(j int,t types.Type)bool{return j>=0&&j<sig.Params().Len()&&types.Identical(sig.Params().At(j).Type(),t)}
 results,params:=sig.Results().Len(),sig.Params().Len()
 valid:=false
 switch row.Mode{
 case "construct_owned_projected":
  if params==1{
   record,ok:=types.Unalias(sig.Params().At(0).Type()).(*types.Named)
   if ok&&record.Obj().Pkg()==owner.Obj().Pkg()&&record!=owner{
    st,ok:=record.Underlying().(*types.Struct)
    valid=ok&&results==2&&result(0,types.NewPointer(owner))&&result(1,errType)&&st.NumFields()==len(row.ProjectedFields)
    if valid{for j,spec:=range row.ProjectedFields{
     f:=st.Field(j)
     if !f.Exported()||f.Embedded()||f.Name()!=spec.Name||f.Pkg()!=record.Obj().Pkg(){valid=false;break}
     switch spec.Mode{
     case "value_scalar":_,valid=typedIROwnedLifecycleRustScalar(f.Type())
     case "raw_string_bytes":valid=types.Identical(f.Type(),types.Typ[types.String])
     case "zero_nil_slice":_,valid=types.Unalias(f.Type()).(*types.Slice)
     case "zero_false":valid=types.Identical(f.Type(),types.Typ[types.Bool])
     default:valid=false
     }
     if !valid{break}
    }}
   }
  }
 case "read_owned_observed":valid=params==1&&param(0,bytesType)&&results==2&&result(0,bytesType)&&result(1,errType)
 case "read_scalar_error":valid=params==1&&param(0,bytesType)&&results==2&&result(0,types.Typ[types.Bool])&&result(1,errType)
 case "derive_interface":
  if params==2&&param(0,bytesType)&&param(1,bytesType)&&results==2&&result(1,errType){
   iface,ok:=types.Unalias(sig.Results().At(0).Type()).Underlying().(*types.Interface)
   valid=ok&&types.Implements(types.NewPointer(child),iface)
  }
 case "retire_idempotent_checked","retire_checked","observe_error":valid=params==0&&results==1&&result(0,errType)
 case "observe_scalar":valid=params==0&&results==1&&result(0,types.Typ[types.Bool])
 case "operate_void":valid=results==0&&(params==0&&len(row.ByteInputs)==0||params==1&&param(0,bytesType)&&len(row.ByteInputs)==1)
 case "read_view_single":valid=params==0&&results==1&&result(0,bytesType)
 case "generated_method":
  switch row.ResultPolicy{
  case "original_generated_delegate":valid=params==0&&results==1&&result(0,bytesType)
  case "original_generated_owned_copy":valid=params==1&&param(0,bytesType)&&results==1&&result(0,bytesType)
  }
 }
 if !valid{return row,&source,fmt.Errorf("requested mode differs from actual checked parameter/result shape")}
 shape,err:=typedIROwnedV11Signature(p,sig,owner,child);if err!=nil{return row,&source,err}
 for _,input:=range row.ByteInputs{
  if input.Parameter<0||input.Parameter>=sig.Params().Len()||!types.Identical(sig.Params().At(input.Parameter).Type(),types.NewSlice(types.Typ[types.Uint8])){
   return row,&source,fmt.Errorf("declared byte-input mode differs from actual []byte formal")
  }
 }
 abi,err:=typedIROwnedV11OperationABI(source.ID,shape,row)
 if err!=nil{return row,&source,err}
 if !typedIROwnedV11Pinned(row.ABISHA256,abi){return row,&source,fmt.Errorf("different actual checked ABI pin")}
 row.ID,row.GoFile,row.GoSHA256,row.DeclarationSHA256,row.BodySHA256,row.ABISHA256=source.ID,source.GoFile,source.GoSHA256,source.DeclarationSHA256,source.BodySHA256,abi
 return row,&source,nil
}

func typedIROwnedV11Author(p *IRProgram,m typedIROwnedV11Manifest)(typedIROwnedV11Manifest,*typedIROwnedV11AuthorReport){
 report:=&typedIROwnedV11AuthorReport{Schema:"go2rust-owned-archive-cut-author-report/v1",Operations:[]typedIROwnedV11OperationObservation{},Startup:[]typedIROwnedV11StartupObservation{},Refusals:[]string{}}
 refuse:=func(e error){report.Refusals=append(report.Refusals,e.Error())}
 if p==nil{refuse(fmt.Errorf("missing actual original checked source registry"));return m,report}
 checked:=map[string]bool{}
 for _,r:=range p.Packages[1:]{
  q:=p.SourcePackage(r.ID);if q==nil||q.Type==nil||q.Info==nil{continue}
  checked[q.Type.Path()]=true
  initCount:=0
  for _,f:=range q.Files{for _,d:=range f.Decls{if fn,ok:=d.(*ast.FuncDecl);ok&&fn.Recv==nil&&fn.Name.Name=="init"{initCount++}}}
  report.Startup=append(report.Startup,typedIROwnedV11StartupObservation{q.Type.Path(),len(q.Info.InitOrder),initCount,"checked_roster_not_execution_authority"})
 }
 for path,selected:=range p.StockPaths{
  if selected&&!checked[path]{report.Startup=append(report.Startup,typedIROwnedV11StartupObservation{path,0,0,"opaque_export_startup_unprobed"})}
 }
 sort.Slice(report.Startup,func(i,j int)bool{return report.Startup[i].Package<report.Startup[j].Package})
 owner,ownerErr:=typedIROwnedV11CheckedNamed(p,m.Resource.Package,m.Resource.Type)
 child,childErr:=typedIROwnedV11CheckedNamed(p,m.Child.Package,m.Child.Type)
 if ownerErr!=nil{refuse(ownerErr)}
 if childErr!=nil{refuse(childErr)}
 if ownerErr==nil{
  pin,_,err:=typedIROwnedProjectionNominal(p,owner)
  if err!=nil{refuse(err)}else if !typedIROwnedV11Pinned(m.Resource.GoFile,pin.GoFile)||!typedIROwnedV11Pinned(m.Resource.GoSHA256,pin.GoSHA256)||!typedIROwnedV11Pinned(m.Resource.TypeSHA256,pin.TypeSHA256){refuse(fmt.Errorf("different actual parent nominal pins"))}else{
   m.Resource.GoFile,m.Resource.GoSHA256,m.Resource.TypeSHA256=pin.GoFile,pin.GoSHA256,pin.TypeSHA256
  }
 }
 if childErr==nil{
  pin,_,err:=typedIROwnedProjectionNominal(p,child)
  if err!=nil{refuse(err)}else if !typedIROwnedV11Pinned(m.Child.GoFile,pin.GoFile)||!typedIROwnedV11Pinned(m.Child.GoSHA256,pin.GoSHA256)||!typedIROwnedV11Pinned(m.Child.TypeSHA256,pin.TypeSHA256){refuse(fmt.Errorf("different actual child nominal pins"))}else{
   m.Child.GoFile,m.Child.GoSHA256,m.Child.TypeSHA256=pin.GoFile,pin.GoSHA256,pin.TypeSHA256
  }
 }
 for j,row:=range m.Adapters{
  obs:=typedIROwnedV11OperationObservation{Owner:row.Owner,Function:row.Function,ID:row.ID,Status:"refused"}
  if ownerErr!=nil||childErr!=nil{obs.Detail="actual checked parent or child nominal unavailable"}else{
   now,source,err:=typedIROwnedV11CheckedOperation(p,owner,child,row)
   obs.Source=source
   if err!=nil{obs.Detail=err.Error()}else{
    m.Adapters[j]=now;obs.ID=now.ID;obs.ABISHA256=now.ABISHA256;obs.Status="checked_source_abi_shape_only"
   }
  }
  if obs.Status=="refused"{refuse(fmt.Errorf("%s.%s: %s",row.Owner,row.Function,obs.Detail))}
  report.Operations=append(report.Operations,obs)
 }
 if ownerErr==nil{for j,root:=range m.ErrorRoots{
  now,err:=typedIROwnedV11ErrorRoot(p,owner,root);if err!=nil{refuse(err)}else{m.ErrorRoots[j]=now}
 }}
 if len(report.Refusals)==0{
  raw,err:=json.Marshal(m);if err!=nil{refuse(err)}else if _,err=typedIROwnedV11Decode(raw);err!=nil{refuse(err)}
 }
 return m,report
}
