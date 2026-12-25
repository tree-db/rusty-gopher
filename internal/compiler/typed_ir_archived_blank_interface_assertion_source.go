package compiler

// A selected original blank interface conformance assertion is not a
// private mutable slot, nor an arbitrary ignored initializer. Prove
// the exact checked nil-to-pointer conversion and interface assignment
// only. This source fact never authorizes an ordinary runtime provider.
import(
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
)
type typedIROwnedArchivedBlankInterfaceAssertionSource struct{
 Root typedIROwnedArchivedRetainedRootRequest `json:"original_source_root"`
 PointerType string `json:"actual_nil_pointer_type"`
 InterfaceType string `json:"actual_blank_interface_type"`
 Kind string `json:"checked_pointer_construction"`
 BoundedValueBytes int64 `json:"checked_bounded_zero_value_bytes_not_allocator_effect"`
 RHSSpan IRSpan `json:"actual_original_rhs_span"`
 Status string `json:"status"`
}
func typedIROwnedArchivedBlankInterfaceAssertionSourceFor(source *IRProgram,root typedIROwnedArchivedRetainedRoot)(*typedIROwnedArchivedBlankInterfaceAssertionSource,error){
 fail:=func(reason string)(*typedIROwnedArchivedBlankInterfaceAssertionSource,error){return nil,fmt.Errorf("unproved original blank interface conformance assertion: %s",reason)}
 pkg,init:=root.pkg,root.initializer
 if source==nil||source.Compiler==nil||source.Compiler.fs==nil||pkg==nil||pkg.Type==nil||pkg.Info==nil||init==nil||init.Rhs==nil||len(init.Lhs)!=1||
 root.Request.Kind!="variable_initializer"||root.Request.Ordinal<0||root.Request.Ordinal>=len(pkg.Info.InitOrder)||
 pkg.Info.InitOrder[root.Request.Ordinal]!=init||root.Request.Package!=pkg.Type.Path(){return fail("actual original checked initializer pointer and order")}
 lhs:=init.Lhs[0];if lhs==nil||lhs.Name()!="_"||lhs.Pkg()!=pkg.Type{return fail("exact original blank destination")}
 iface,ok:=types.Unalias(lhs.Type()).Underlying().(*types.Interface);if !ok||!iface.Complete().IsMethodSet(){return fail("actual blank value interface type")}
 // Explicit interface conversion may surround the actual pointer
 // expression. Both syntax forms remain exact checked type conversions,
 // never function calls or arbitrary evaluated expressions.
 expr:=ast.Unparen(init.Rhs)
 if call,ok:=expr.(*ast.CallExpr);ok{
  if len(call.Args)!=1||call.Ellipsis.IsValid()||!pkg.Info.Types[call.Fun].IsType(){return fail("single checked type conversion, not a call")}
  if t:=pkg.Info.TypeOf(call);t!=nil{if _,ok:=types.Unalias(t).Underlying().(*types.Interface);ok{
   if !types.Identical(t,lhs.Type())||!types.Identical(t,pkg.Info.TypeOf(call.Fun)){return fail("exact checked explicit blank interface conversion")}
   expr=ast.Unparen(call.Args[0])
  }}
 }
 actual:=pkg.Info.TypeOf(expr)
 if actual==nil{return fail("actual checked pointer operand type")}
 pointer,ok:=types.Unalias(actual).Underlying().(*types.Pointer)
 if !ok||pointer.Elem()==nil||!types.AssignableTo(actual,lhs.Type())||!types.Implements(actual,iface){return fail("actual pointer implements exact blank interface")}
 named,ok:=types.Unalias(pointer.Elem()).(*types.Named)
 if !ok||named.Obj()==nil||named.Obj().Pkg()==nil||named.Obj().Parent()!=named.Obj().Pkg().Scope()||
 typedIRParamLen(named.TypeParams())!=0||typedIRArgLen(named.TypeArgs())!=0{return fail("actual concrete package-owned pointer type")}
 kind:="";var boundedBytes int64
 switch x:=expr.(type){
 case *ast.CallExpr:
  if len(x.Args)!=1||x.Ellipsis.IsValid()||!pkg.Info.Types[x.Fun].IsType()||!types.Identical(actual,pkg.Info.TypeOf(x.Fun)){return fail("single actual nil pointer type conversion")}
  id,ok:=ast.Unparen(x.Args[0]).(*ast.Ident)
  if !ok||id.Name!="nil"||pkg.Info.Uses[id]!=types.Universe.Lookup("nil"){return fail("exact actual universe nil, no computed value")}
  kind="typed_nil_pointer"
 case *ast.UnaryExpr:
  if x.Op!=token.AND||source.GoSizes==nil{return fail("actual fresh zero value address expression")}
  lit,ok:=ast.Unparen(x.X).(*ast.CompositeLit)
  if !ok||len(lit.Elts)!=0||lit.Type==nil||!types.Identical(pkg.Info.TypeOf(lit),pointer.Elem())||
   !types.Identical(pkg.Info.TypeOf(lit.Type),pointer.Elem()){return fail("empty actual checked concrete composite value")}
  if _,ok:=named.Underlying().(*types.Struct);!ok{return fail("actual concrete zero record")}
  // Concrete nongeneric named record, no evaluated fields; distinct
  // zero allocation and conversion identity is discarded by original
  // blank assignment, not returned/stored/published. Layout bound is
  // source size only, not allocation/runtime parity.
  boundedBytes=source.GoSizes.Sizeof(named)
  if boundedBytes<0||boundedBytes>16<<20{return fail("actual bounded concrete zero record source size")}
  kind="fresh_zero_record_pointer"
 default:return fail("actual nil or fresh zero pointer expression")
 }
 span:=source.SpanNode(init.Rhs)
 if span.File==0||int(span.File)>=len(source.Files)||source.Files[span.File].Path!=root.Request.GoFile||
 span.Start<0||span.End<=span.Start||span.End>len(source.Files[span.File].Source)||
 typedIRManualDigest(source.Files[span.File].Source)!=root.Request.GoSHA256||
 typedIRManualDigest(source.Files[span.File].Source[span.Start:span.End])!=root.Request.RootSHA256{return fail("actual exact original blank RHS physical bytes")}
 return &typedIROwnedArchivedBlankInterfaceAssertionSource{Root:root.Request,PointerType:types.TypeString(actual,func(p *types.Package)string{return p.Path()}),
 InterfaceType:types.TypeString(lhs.Type(),func(p *types.Package)string{return p.Path()}),Kind:kind,BoundedValueBytes:boundedBytes,RHSSpan:span,
 Status:"checked_actual_blank_nil_or_fresh_zero_pointer_interface_assignment_no_stored_state_or_external_call_source_only"},nil
}
