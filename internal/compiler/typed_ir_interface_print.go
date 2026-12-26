package compiler

import (
 "fmt"
 "go/types"
 "sort"
 "strings"
)

// Go 1.26.3's builtin print/printeface and printiface diagnose the
// implementation's two interface-header addresses, not a fmt value or
// an equality operation. Only the actual checked generated command
// carriers participate, never a manual/native/opaque dynamic owner.
func typedIRInterfaceHeaderPrintScope(p *IRProgram,q *typedIRInterfacePlanner)bool{
 if p==nil||q==nil||q.program!=p||q.inventoryPending||q.familyBindings==nil||q.familyBindings.Program!=p||
    q.nativeReturned!=nil||q.nativeReturnBuilding||q.nativeStringReader!=nil||q.nativeNumError!=nil||
    !typedIRChannelOrdinaryOwnership(p)||p.ownedV7!=nil||p.Entry==0||len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||
    p.GoSizes==nil||p.IntBits!=64||p.StockProfile==nil||p.StockProfile.GoVersion!="go1.26.3"||
    p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||p.StockProfile.GoAMD64!="v1"||
    p.StockProfile.GoFlags!=""||p.StockProfile.GoExperiment!=""||p.checkSourceSnapshot()!=nil{return false}
 owners:=map[*types.Package]bool{}
 for _,pkg:=range p.Packages[1:]{
  if pkg.Source==nil||pkg.Source.Type==nil||!pkg.Source.Type.Complete()||owners[pkg.Source.Type]{return false}
  owners[pkg.Source.Type]=true
 }
 if len(owners)==0{return false}
 for owner:=range owners{for _,imp:=range owner.Imports(){if !owners[imp]{return false}}}
 return true
}

// Pinned Go compiler IsDirectIface uses Size == PtrSize and PtrDataSize
// == PtrSize. For the checked 64-bit source types, direct reference
// leaves and one-word wrappers can recover the actual Rust location
// through the same checked representation. An unsupported direct
// callable/unsafe payload is refused, not treated as indirect storage.
func typedIRInterfaceDiagnosticDirect(p *IRProgram,q *typedIRInterfacePlanner,t types.Type,expr string,active map[types.Type]bool)(string,bool,error){
 if p==nil||p.GoSizes==nil||t==nil||active[t]{return "",false,fmt.Errorf("unproved interface diagnostic type layout")}
 if p.GoSizes.Sizeof(t)!=8{return "",false,nil}
 active[t]=true;defer delete(active,t)
 switch x:=types.Unalias(t).Underlying().(type){
 case *types.Pointer:
  if !typedIRInterfaceDiagnosticPointerScope(p,q,t){return "",true,fmt.Errorf("builtin interface diagnostic pointer requires proved stable direct Go location")}
  return "("+expr+").interface_diagnostic_data_address()",true,nil
 case *types.Map,*types.Chan:
  return "("+expr+").interface_diagnostic_data_address()",true,nil
 case *types.Signature:
  return "",true,fmt.Errorf("builtin interface diagnostic direct callable carrier not yet lowered")
 case *types.Basic:
  if x.Kind()==types.UnsafePointer{return "",true,fmt.Errorf("builtin interface diagnostic unsafe pointer carrier not admitted")}
 case *types.Array:
  if x.Len()==1{return typedIRInterfaceDiagnosticDirect(p,q,x.Elem(),"("+expr+").0[0]",active)}
 case *types.Struct:
  fields:=make([]*types.Var,x.NumFields())
  for j:=range fields{fields[j]=x.Field(j)}
  offsets:=p.GoSizes.Offsetsof(fields)
  if len(offsets)!=len(fields){return "",false,fmt.Errorf("unproved interface diagnostic record offsets")}
  var direct string
  for j,f:=range fields{
   if offsets[j]!=0||p.GoSizes.Sizeof(f.Type())!=8{continue}
   code,hit,err:=typedIRInterfaceDiagnosticDirect(p,q,f.Type(),"("+expr+")."+irInterfaceField(j,f),active)
   if err!=nil{return "",hit,err}
   if hit{
    if direct!=""{return "",true,fmt.Errorf("ambiguous direct interface diagnostic record")}
    direct=code
   }
  }
  if direct!=""{return direct,true,nil}
 }
 return "",false,nil
}

type typedIRDiagnosticOperand struct{staticKey IRTypeID;shared bool;tags []*typedIRDynamicType}
func(e irRustEmitter) interfaceHeaderDiagnosticOperand(v IRValueID,id IRTypeID)(typedIRDiagnosticOperand,error){
 var bad typedIRDiagnosticOperand
 p,q:=e.p,e.interfaces
 if !typedIRInterfaceHeaderPrintScope(p,q)||e.fn==nil||p.Function(e.fn.Symbol)!=e.fn||
    v==0||int(v)>=len(e.fn.Values)||e.fn.Values[v].ID!=v||e.fn.Values[v].Type!=id||
    id==0||int(id)>=len(p.Types)||p.Types[id].ID!=id{return bad,fmt.Errorf("builtin interface print requires the checked ordinary generated command profile")}
 static:=p.Types[id].Go
 iface,ok:=typedIRRuntimeInterface(static)
 if !ok{return bad,fmt.Errorf("missing actual checked diagnostic interface type")}
 carrier,err:=e.rustType(id)
 if err!=nil{return bad,err}
 shared:=carrier=="crate::go_shared_empty_interface::SharedInterface"
 if !shared&&carrier!="crate::go_interface::InterfaceValue"{return bad,fmt.Errorf("unproved generated interface diagnostic carrier")}
 if shared&&(e.sharedPointers==nil||e.sharedPointers.program!=p||!e.sharedPointers.emptyInterface||iface.NumMethods()!=0){
  return bad,fmt.Errorf("unproved shared interface diagnostic carrier")
 }
 // The ordinary region emitter has its own complete representation
 // authority. Legacy mixed header-only ownership is not automatically
 // a proof of the concrete representation of every diagnostic tag.
 if !shared&&e.sharedPointers!=nil{return bad,fmt.Errorf("unproved mixed ordinary interface diagnostic carrier")}
 staticKey:=IRTypeID(0)
 if iface.NumMethods()!=0{
  staticKey,err=(&e).interfaceExistingCarrier(static);if err!=nil{return bad,err}
 }

 // A shared header can originate only at the actual validated shared
 // concrete box sites of this closed command; ordinary boxes do not
 // add Send authority. The ordinary carrier uses the independently
 // complete checked dynamic inventory filtered by its static interface.
 sharedTags:=map[IRTypeID]bool{}
 if shared{
  for _,f:=range p.Functions{for _,b:=range f.Blocks[1:]{for _,i:=range b.Instrs{
   if i.Op!=IRBox{continue}
   bind,ok:=e.sharedPointers.interfaceBinding(f,i)
   if !ok||bind.dynamic==0{continue}
   if bind.nilBox||bind.reuse||!q.boxed[bind.dynamic]{return bad,fmt.Errorf("different checked shared diagnostic box")}
   sharedTags[bind.dynamic]=true
  }}}
 }
 seen:=map[IRTypeID]bool{}
 var tags []*typedIRDynamicType
 // The existing read-only directional origin proof may narrow this
 // actual SSA operand. Top/unavailable retains the complete inventory.
 var possible map[IRTypeID]bool
 if origins:=prepareTypedIRParentDynamicOrigins(p,q);origins!=nil{
  n:=origins.node(e.fn,v);row:=origins.rows[n]
  if row!=nil&&!row.top&&types.Identical(row.goType,static)&&len(row.tags)>0{possible=row.tags}
 }
 for _,d:=range q.dynamic{
  if d==nil||d.Go==nil||d.ID==0||int(d.ID)>=len(p.Types)||p.Types[d.ID].ID!=d.ID||seen[d.ID]||
     !types.Identical(p.Types[d.ID].Go,d.Go){return bad,fmt.Errorf("different checked interface diagnostic dynamic inventory")}
  actual,err:=(&e).interfaceExistingCarrier(d.Go)
  if err!=nil||actual!=d.ID{return bad,fmt.Errorf("different canonical interface diagnostic tag")}
  seen[d.ID]=true
  if q.boxed[d.ID]&&(!shared||sharedTags[d.ID])&&types.AssignableTo(d.Go,static)&&(possible==nil||possible[d.ID]){tags=append(tags,d)}
 }
 for key,boxed:=range q.boxed{if boxed&&!seen[key]{return bad,fmt.Errorf("missing checked diagnostic box descriptor")}}
 for key:=range sharedTags{if !seen[key]{return bad,fmt.Errorf("missing checked shared diagnostic descriptor")}}
 sort.Slice(tags,func(i,j int)bool{return tags[i].ID<tags[j].ID})
 return typedIRDiagnosticOperand{staticKey:staticKey,shared:shared,tags:tags},nil
}
// Go does not specify absolute header addresses. For one print call
// retain proven nil/alias partitions; independently boxed unknown
// indirect storage is not a claim of equivalent source allocation.
func(e irRustEmitter) interfaceHeaderPrintCallScope(i IRInstr)error{
 p,q:=e.p,e.interfaces
 var possibleHeaders []IRValueID
 unknown:=map[IRTypeID]types.Type{}
 hasStatic,hasDirect,zeroBase,zeroPointer:=false,false,false,false
 for _,v:=range i.Inputs{
  t,err:=irInterfaceValueType(p,e.fn,v);if err!=nil{return err}
  if _,ok:=typedIRRuntimeInterface(t);!ok{continue}
  row,err:=e.interfaceHeaderDiagnosticOperand(v,e.fn.Values[v].Type);if err!=nil{return err}
  if len(row.tags)!=0{possibleHeaders=append(possibleHeaders,v)}
  for _,d:=range row.tags{
   _,direct,err:=typedIRInterfaceDiagnosticDirect(p,q,d.Go,"value",map[types.Type]bool{});if err!=nil{return err}
   if direct{hasDirect=true;zeroPointer=zeroPointer||typedIRDiagnosticZeroPointerLeaf(p,d.Go,map[types.Type]bool{});continue}
   class:=typedIRDiagnosticBackingClass(p,q,d.Go)
   if class==typedIRDiagnosticBackingUnknown{unknown[d.ID]=d.Go
   }else{hasStatic=true;zeroBase=zeroBase||class==typedIRDiagnosticBackingZeroBase}
  }
 }
 if len(possibleHeaders)<2{return nil}
 if zeroBase&&zeroPointer{return fmt.Errorf("builtin interface diagnostic mixed zero-size indirect/direct storage not proved")}
 if len(unknown)==0{return nil}
 same:=IRValueID(0)
 for j,v:=range possibleHeaders{
  root:=typedIRDiagnosticSampledHeader(p,e.fn,e.block,e.instructionIndex,v)
  if j==0{same=root}else if root!=same{same=0;break}
 }
 if same!=0{return nil}
 // A single actual concrete box of this nominal type, in an actual
 // once-executed frame/block, is preserved even across copied channel
 // headers. Other unknown tags/static fast storage can alias it in
 // unproved implementation-specific ways and remain held.
 if len(unknown)==1&&!hasStatic&&!hasDirect{for _,t:=range unknown{if typedIRDiagnosticSingleBox(p,q,t){return nil}}}
 return fmt.Errorf("builtin interface diagnostic independent indirect storage relation not proved")
}

func(e irRustEmitter) interfaceHeaderPrintOperand(v IRValueID,id IRTypeID)(string,error){
 p,q:=e.p,e.interfaces
 row,err:=e.interfaceHeaderDiagnosticOperand(v,id);if err!=nil{return "",err}
 shared,staticKey,tags:=row.shared,row.staticKey,row.tags
 arms:=[]string{"None => 0usize"}
 for _,d:=range tags{
  code,direct,err:=typedIRInterfaceDiagnosticDirect(p,q,d.Go,"__rg_concrete",map[types.Type]bool{})
  if err!=nil{return "",err}
  body:="__rg_header.diagnostic_payload_address()"
  if !direct{
   switch typedIRDiagnosticBackingClass(p,q,d.Go){
   case typedIRDiagnosticBackingZeroBase:
    body="crate::go_interface::diagnostic_zero_base_address()"
   case typedIRDiagnosticBackingByte:
    bits,ok:=typedIRDiagnosticByteExpression(p,d.Go,"__rg_concrete",map[types.Type]bool{});if !ok{return "",fmt.Errorf("different checked byte diagnostic backing")}
    code="crate::go_interface::diagnostic_static_byte_address("+bits+")";direct=true
   case typedIRDiagnosticBackingEscapingInteger:
    bits:=p.GoSizes.Sizeof(d.Go)*8
    code=fmt.Sprintf("crate::go_interface::diagnostic_small_integer_address((__rg_concrete as u%d) as u64, __rg_header.diagnostic_payload_address())",bits);direct=true
   case typedIRDiagnosticBackingEscapingSlice:
    code="crate::go_interface::diagnostic_slice_address(__rg_concrete.is_nil(), __rg_header.diagnostic_payload_address())";direct=true
   }
  }
  if direct{
   repr,err:=e.rustType(d.ID);if err!=nil{return "",err}
   tag:=fmt.Sprintf("%du32",d.ID)
   if !shared{tag="crate::go_interface::TypeKey("+tag+")"}
   body=fmt.Sprintf("{ let __rg_concrete = __rg_header.assert_concrete::<%s>(%s).expect(\"checked interface diagnostic tag\"); %s }",repr,tag,code)
  }
  arms=append(arms,fmt.Sprintf("Some(%du32) => %s",d.ID,body))
 }
 arms=append(arms,"_ => panic!(\"unproved interface diagnostic dynamic tag\")")
 tagExpr:="__rg_header.dynamic_type().map(|info| info.key.0)"
 if shared{tagExpr="__rg_header.tag()"}
 return fmt.Sprintf("{ let __rg_header = &%s; let __rg_tag = %s; let __rg_data = match __rg_tag { %s }; crate::go_interface::diagnostic_header_bytes(%du32, __rg_tag, __rg_data) }.as_slice()",e.value(v),tagExpr,strings.Join(arms,", "),staticKey),nil
}
