package compiler

// Rust carrier/argument fragments for the explicit private compile-only
// archive library. These consume actual provisional terminal IDs and the
// same checked source objects. No ordinary emitter calls this helper,
// no root is initialized, and no executable profile is inferred.
import(
 "fmt"
 "go/types"
 "strings"
 "sort"
)

func typedIROwnedArchiveLibraryHandModule(b *typedIROwnedArchiveLibraryBinding)(string,error){
 if b==nil||b.inputs==nil{return "",fmt.Errorf("missing exact compile-only library input")}
 row:=b.inputs.source.Resource
 module:=""
 for _,asset:=range b.inputs.source.HandAssets{
  if asset.RustFile==row.RustFile&&asset.RustSHA256==row.RustSHA256{
   if module!=""||!typedIROwnedLifecycleRustIdent(asset.Module){return "",fmt.Errorf("different actual shared compile-only hand module")}
   module=asset.Module
  }
 }
 if module==""{return "",fmt.Errorf("missing exact shared compile-only hand module")}
 return module,nil
}

func typedIROwnedArchiveLibraryNominalType(b *typedIROwnedArchiveLibraryBinding,p *IRProgram,id IRTypeID)(string,bool,error){
 if b==nil||p==nil||b.scratch!=p||id==0||int(id)>=len(p.Types){return "",false,nil}
 terminal:=p.archiveDisposableTerminal
 if terminal==nil||terminal.scratch!=p||terminal.selection==nil||terminal.selection.roster==nil{return "",true,fmt.Errorf("different actual compile-only terminal registry")}
 row:=p.Types[id]
 owner,child:=terminal.selection.owner,terminal.selection.roster.child
 if row.Go!=owner&&row.Go!=child{return "",false,nil}
 if row.ID!=id||row.Kind!=IRTypeNamed||row.Underlying!=0||b.inputs==nil||!terminal.terminal(p,row.Go.(*types.Named)){
  return "",true,fmt.Errorf("unproved actual compile-only selected nominal carrier")
 }
 module,err:=typedIROwnedArchiveLibraryHandModule(b);if err!=nil{return "",true,err}
 parentState,childState:=b.inputs.source.Resource.State,b.inputs.source.Child.State
 if !typedIROwnedLifecycleRustIdent(parentState)||!typedIROwnedLifecycleRustIdent(childState){return "",true,fmt.Errorf("different explicit compile-only state types")}
 parent,derived:="crate::"+module+"::"+parentState,"crate::"+module+"::"+childState
 if row.Go==owner{return "crate::go_native_local_resource::LocalResourceHeader<"+parent+">",true,nil}
 return "crate::go_native_local_resource::LocalResourceHeader<crate::go_native_owned_resource_lifecycle::DerivedState<"+parent+", "+derived+">>",true,nil
}

type typedIROwnedArchiveLibraryProjectedArgs struct {
 Values []string
 Guards []string
}
func (v *typedIROwnedArchiveLibraryProjectedArgs) invoke(hand string)(string,error){
 if v==nil||hand==""||len(v.Values)==0{return "",fmt.Errorf("missing checked projected hand arguments")}
 call:=hand+"("+strings.Join(v.Values,", ")+")"
 if len(v.Guards)==0{return call,nil}
 return "if "+strings.Join(v.Guards," || ")+" { crate::go_native_owned_resource_lifecycle::Outcome::Unsupported(crate::go_native_readonly_snapshot::LocalResourceOperationFault::Unsupported(\"unsupported explicit projected constructor nonzero field\")) } else { "+call+" }",nil
}
func(e irRustEmitter) typedIROwnedArchiveLibraryProjectedArgs(b *typedIROwnedArchiveLibraryBinding,source *typedIROwnedProjectionSource,id IRTypeID)(*typedIROwnedArchiveLibraryProjectedArgs,error){
 fail:=func(reason string)(*typedIROwnedArchiveLibraryProjectedArgs,error){return nil,fmt.Errorf("unproved compile-only projected constructor Rust args: %s",reason)}
 if b==nil||b.scratch!=e.p||source==nil||source.program!=b.source||id==0||int(id)>=len(e.p.Types)||source.recordType==nil{return fail("same actual original projection and terminal scratch")}
 row:=e.p.Types[id]
 if row.Go==nil||!types.Identical(row.Go,source.recordType)||row.Kind!=IRTypeNamed{return fail("actual original named record")}
 st,ok:=source.recordType.Underlying().(*types.Struct);shape,valid:=e.memoryShape(id)
 if !ok||!valid||shape.Kind!=IRTypeStruct||len(shape.Fields)!=st.NumFields()||len(source.Fields)!=st.NumFields(){return fail("actual full generated record shape")}
 out:=&typedIROwnedArchiveLibraryProjectedArgs{Values:[]string{},Guards:[]string{}}
 for j,field:=range shape.Fields{
  spec,f:=source.Fields[j],st.Field(j)
  if spec.Index!=j||spec.Name!=f.Name()||spec.original!=f||field.Go!=f||field.Name!=f.Name()||f.Embedded()||!f.Exported(){return fail("exact checked ordered source field")}
  rt,err:=e.rustType(field.Type);if err!=nil{return nil,err}
  access:="a0."+e.memoryFieldName(j,f.Name())
  switch spec.Mode{
  case "raw_string_bytes":
   if !types.Identical(f.Type(),types.Typ[types.String])||rt!="Vec<u8>"{return fail("actual raw Go string carrier")}
   out.Values=append(out.Values,access+".as_slice()")
  case "value_scalar":
   scalar,ok:=typedIROwnedLifecycleRustScalar(f.Type());if !ok||scalar!=rt{return fail("actual checked scalar field")}
   out.Values=append(out.Values,access)
  case "zero_nil_slice":
   if _,ok:=types.Unalias(f.Type()).(*types.Slice);!ok||!strings.HasPrefix(rt,"crate::go_memory::Slice<")||!strings.HasSuffix(rt,">"){return fail("actual nil-only slice descriptor")}
   out.Guards=append(out.Guards,"!("+access+".is_nil())");out.Values=append(out.Values,"0_i64")
  case "zero_false":
   if !types.Identical(f.Type(),types.Typ[types.Bool])||rt!="bool"{return fail("actual false-only source field")}
   out.Guards=append(out.Guards,access);out.Values=append(out.Values,"false")
  default:return fail("unsupported explicit projection mode")
  }
 }
 return out,nil
}

type typedIROwnedArchiveLibraryByteArgs struct{
 values []string
 windows []typedIROwnedV11ByteInput
}
func (v *typedIROwnedArchiveLibraryByteArgs) call(hand string,prefix ...string)string{
 call:=hand+"("+strings.Join(append(append([]string{},prefix...),v.values...),", ")+")"
 for j:=len(v.windows)-1;j>=0;j--{w:=v.windows[j];call=fmt.Sprintf("crate::go_native_visible_byte_input::with_visible_readonly_bytes(&a%d, %dusize, |visible_bytes_%d| %s)",w.Parameter,w.Maximum,w.Parameter,call)}
 return call
}
func(e irRustEmitter) typedIROwnedArchiveLibraryByteArgs(b *typedIROwnedArchiveLibraryBinding,spec typedIROwnedV11AdapterSpec,source typedIRDiagnosticDeclaration,params []IRTypeID)(*typedIROwnedArchiveLibraryByteArgs,error){
 fail:=func(reason string)(*typedIROwnedArchiveLibraryByteArgs,error){return nil,fmt.Errorf("unproved compile-only byte wrapper args: %s",reason)}
 if b==nil||b.scratch!=e.p||source.origin==nil||source.ID!=spec.ID||source.BodySHA256!=spec.BodySHA256||source.GoSHA256!=spec.GoSHA256||source.DeclarationSHA256!=spec.DeclarationSHA256{return fail("same actual selected source")}
 sig,_:=source.origin.Type().(*types.Signature);if sig==nil||sig.Variadic()||sig.Params().Len()!=len(params){return fail("same actual concrete formal roster")}
 rows:=map[int]typedIROwnedV11ByteInput{}
 for _,w:=range spec.ByteInputs{
  if w.Parameter<0||w.Parameter>=len(params)||w.Maximum<=0||w.Maximum>64*1024*1024{return fail("explicit checked byte formal budget")}
  if _,ok:=rows[w.Parameter];ok{return fail("duplicate exact byte formal")}
  if w.Mode!="synchronous_readonly"&&w.Mode!="retained_fresh_bound"||(spec.Mode=="derive_interface")!=(w.Mode=="retained_fresh_bound"){return fail("explicit distinct byte input policy")}
  rows[w.Parameter]=w
 }
 out:=&typedIROwnedArchiveLibraryByteArgs{values:[]string{},windows:[]typedIROwnedV11ByteInput{}}
 for j,id:=range params{
  if id==0||int(id)>=len(e.p.Types)||!types.Identical(e.p.Types[id].Go,sig.Params().At(j).Type()){return fail("actual ordered original IR formal")}
  rt,err:=e.rustType(id);if err!=nil{return nil,err}
  if w,ok:=rows[j];ok{
   if !types.Identical(sig.Params().At(j).Type(),types.NewSlice(types.Typ[types.Uint8]))||rt!="crate::go_memory::Slice<u8>"{return fail("actual Go byte slice carrier")}
   out.values=append(out.values,fmt.Sprintf("visible_bytes_%d",j));out.windows=append(out.windows,w);continue
  }
  scalar,ok:=typedIROwnedLifecycleRustScalar(sig.Params().At(j).Type());if !ok||scalar!=rt{return fail("actual checked scalar formal")}
  out.values=append(out.values,fmt.Sprintf("a%d",j))
 }
 if len(out.windows)!=len(rows){return fail("actual complete byte formal census")}
 sort.Slice(out.windows,func(i,j int)bool{return out.windows[i].Parameter<out.windows[j].Parameter})
 return out,nil
}
