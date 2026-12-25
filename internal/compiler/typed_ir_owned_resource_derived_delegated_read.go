package compiler

// Checked delegated child read theorem for an explicit derived owned
// resource. This authenticates the original direct parent call and its
// source guard/error roles; it does not substitute a hand implementation,
// grant a new derived ABI, or prove arbitrary parent/cursor lifetimes.
import (
 "encoding/json"
 "fmt"
 "go/ast"
 "go/types"
)

type typedIROwnedDelegatedReadArgument struct {
 Name string `json:"name"`
 Index int `json:"child_field_index"`
 TypeShape any `json:"checked_scalar_shape"`
 Source IRSpan `json:"source"`
 SourceSHA256 string `json:"source_sha256"`
 field *types.Var
}
type typedIROwnedDelegatedRead struct {
 DeriveID string `json:"derive_declaration"`
 ParentID string `json:"parent_declaration"`
 ChildID string `json:"child_declaration"`
 ParentField string `json:"parent_field"`
 ParentFieldIndex int `json:"parent_field_index"`
 ParentClosedField string `json:"parent_closed_field"`
 ParentClosedFieldIndex int `json:"parent_closed_field_index"`
 ChildClosedField string `json:"child_closed_field"`
 ChildClosedFieldIndex int `json:"child_closed_field_index"`
 ErrorRoot string `json:"source_error_root"`
 GoFile string `json:"go_file"`
 GoSHA256 string `json:"go_sha256"`
 Call IRSpan `json:"call"`
 CallSHA256 string `json:"call_sha256"`
 Fields []typedIROwnedDelegatedReadArgument `json:"fields"`
 ABISHA256 string `json:"abi_sha256"`
 parentField *types.Var
 childGuard,parentGuard *typedIROwnedLifecycleGuard
 call *ast.CallExpr
}

func typedIROwnedLifecycleDelegatedReadFor(p *IRProgram,derive,parent,child *typedIROwnedLifecycleContract,expectedFields []string)(*typedIROwnedDelegatedRead,error){
 fail:=func(reason string)(*typedIROwnedDelegatedRead,error){return nil,fmt.Errorf("unproved exact derived delegated parent read: %s",reason)}
 if p==nil||derive==nil||parent==nil||child==nil||derive.Mode!="derive_owned_interface"||derive.Owner==nil||derive.Derived==nil||
 parent.Mode!="read_owned"||child.Mode!="read_owned"||parent.Owner!=derive.Owner||child.Owner!=derive.Derived||
 parent.Origin==nil||child.Origin==nil||expectedFields==nil{return fail("explicit checked contracts/field roster")}
 for _,c:=range []*typedIROwnedLifecycleContract{derive,parent,child}{
  now,err:=typedIROwnedLifecycleContractFor(p,c.Owner,c.Origin,c.Mode,c.Derived)
  if err!=nil||now.ABI!=c.ABI||now.Declaration.decl!=c.Declaration.decl{return fail("actual source contract rejoin")}
 }
 ps:=parent.Origin.Type().(*types.Signature);cs:=child.Origin.Type().(*types.Signature)
 if cs.Params().Len()!=0||ps.Params().Len()!=len(expectedFields)||cs.Results().Len()!=ps.Results().Len(){return fail("exact direct parent argument/result shape")}
 for j:=0;j<cs.Results().Len();j++{if !types.Identical(cs.Results().At(j).Type(),ps.Results().At(j).Type()){return fail("actual child result differs from delegated parent")}}
 capture,err:=typedIROwnedLifecycleDirectParentCapture(p,derive)
 if err!=nil||capture==nil||capture.Exported()||capture.Embedded(){return fail("exact checked private parent pointer capture")}
 pg,err:=typedIROwnedLifecycleGuardFor(p,parent,nil,nil);if err!=nil{return nil,err}
 cg,err:=typedIROwnedLifecycleGuardFor(p,child,nil,nil);if err!=nil{return nil,err}
 if pg.SourceError==nil||cg.SourceError!=pg.SourceError{return fail("actual child and parent source error roots differ")}
 pkg,file,decl,err:=typedIROwnedLifecycleSource(p,child.Origin);if err!=nil{return nil,err}
 if pkg.Info==nil||len(decl.Body.List)!=2||decl.Body.List[0]!=cg.Guard{return fail("only exact child guard and direct returned delegate")}
 ret,ok:=decl.Body.List[1].(*ast.ReturnStmt)
 if !ok||len(ret.Results)!=1{return fail("exact returned direct delegate")}
 call,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
 if !ok||call.Ellipsis.IsValid()||len(call.Args)!=ps.Params().Len(){return fail("actual returned delegated call")}
 sel,ok:=ast.Unparen(call.Fun).(*ast.SelectorExpr)
 if !ok{return fail("actual directly selected parent method")}
 info:=pkg.Info;method:=info.Selections[sel]
 if method==nil||method.Kind()!=types.MethodVal||len(method.Index())!=1||method.Obj()!=parent.Origin||
 !types.Identical(method.Recv(),types.NewPointer(derive.Owner)){return fail("different actual delegated parent method")}
 childLayout,ok:=derive.Derived.Underlying().(*types.Struct)
 if !ok{return fail("actual child nominal layout")}
 parentLayout,ok:=derive.Owner.Underlying().(*types.Struct)
 if !ok{return fail("actual parent nominal layout")}
 fieldOrdinal:=func(layout *types.Struct,field *types.Var)int{for j:=0;j<layout.NumFields();j++{if layout.Field(j)==field{return j}};return -1}
 parentClosed,childClosed:=fieldOrdinal(parentLayout,pg.Closed),fieldOrdinal(childLayout,cg.Closed)
 if parentClosed<0||childClosed<0{return fail("exact original parent/child closed field identity")}
 // Exactly a private direct field of the actual child receiver, not
 // another owner, an alias, promoted path, or evaluated field accessor.
 directChildField:=func(e ast.Expr)(*types.Var,int,bool){
  x,ok:=ast.Unparen(e).(*ast.SelectorExpr)
  if !ok||!typedIROwnedLifecycleLocal(info,x.X,cg.Receiver){return nil,0,false}
  choice:=info.Selections[x]
  if choice==nil||choice.Kind()!=types.FieldVal||len(choice.Index())!=1||!types.Identical(choice.Recv(),types.NewPointer(derive.Derived)){return nil,0,false}
  j:=choice.Index()[0];field,ok:=choice.Obj().(*types.Var)
  if !ok||j<0||j>=childLayout.NumFields()||childLayout.Field(j)!=field||field.Exported()||field.Embedded(){return nil,0,false}
  return field,j,true
 }
 receiver,index,ok:=directChildField(sel.X)
 if !ok||receiver!=capture{return fail("delegated call not exact captured parent field")}
 resultType,ok:=info.TypeOf(call).(*types.Tuple)
 if !ok||resultType.Len()!=ps.Results().Len(){return fail("actual returned tuple type")}
 for j:=0;j<resultType.Len();j++{if !types.Identical(resultType.At(j).Type(),ps.Results().At(j).Type()){return fail("actual delegated tuple result type")}}
 region,err:=typedIRManualMaintenanceRegionSHA(p,file,call);if err!=nil{return nil,err}
 row:=&typedIROwnedDelegatedRead{DeriveID:derive.Declaration.ID,ParentID:parent.Declaration.ID,ChildID:child.Declaration.ID,ParentField:capture.Name(),
 ParentFieldIndex:index,ParentClosedField:pg.Closed.Name(),ParentClosedFieldIndex:parentClosed,ChildClosedField:cg.Closed.Name(),ChildClosedFieldIndex:childClosed,ErrorRoot:pg.SourceError.Pkg().Path()+"#"+pg.SourceError.Name(),
 GoFile:p.Files[file].Path,GoSHA256:typedIRManualDigest(p.Files[file].Source),Call:p.Span(file,call),CallSHA256:region,
 Fields:[]typedIROwnedDelegatedReadArgument{},parentField:capture,childGuard:cg,parentGuard:pg,call:call}
 for j,arg:=range call.Args{
  field,index,ok:=directChildField(arg)
  if !ok||field==capture||field==cg.Closed||field.Name()!=expectedFields[j]||!types.Identical(field.Type(),ps.Params().At(j).Type()){
   return fail("actual ordered private child argument field differs")
  }
  if _,ok:=typedIROwnedLifecycleRustScalar(field.Type());!ok{return fail("actual delegated scalar argument field")}
  shape,err:=typedIRManualMaintenanceType(field.Type(),false,map[types.Type]bool{});if err!=nil{return nil,err}
  hash,err:=typedIRManualMaintenanceRegionSHA(p,file,arg);if err!=nil{return nil,err}
  row.Fields=append(row.Fields,typedIROwnedDelegatedReadArgument{field.Name(),index,shape,p.Span(file,arg),hash,field})
 }
 // Physical call/argument evidence is retained above, but a checked
 // ABI does not depend on byte offsets or displayed source positions.
 fieldABI:=[]any{}
 for _,field:=range row.Fields{fieldABI=append(fieldABI,[]any{field.Name,field.Index,field.TypeShape})}
 data,err:=json.Marshal([]any{"go2rust-derived-delegated-read/v1",derive.ABI,parent.ABI,child.ABI,row.ParentField,row.ParentFieldIndex,
 row.ParentClosedField,row.ParentClosedFieldIndex,row.ChildClosedField,row.ChildClosedFieldIndex,row.ErrorRoot,fieldABI});if err!=nil{return nil,err}
 row.ABISHA256=typedIRManualDigest(data)
 if err=p.checkSourceSnapshot();err!=nil{return nil,err}
 return row,nil
}
