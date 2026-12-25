package compiler
import(
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)
// Exact language-target source probe, not an unsafe provider. Only
// immediate local uint16(1) storage sampled through byte pointer at
// the same address, then discarded after the bool comparison.
type typedIROwnedArchivedLocalEndianProbeSource struct{
 Root typedIROwnedArchivedRetainedRootRequest `json:"original_source_root"`
 Global string `json:"actual_original_global"`
 Source IRSpan `json:"actual_original_local_probe_span"`
 Target string `json:"actual_frozen_language_target"`
 ExpectedLittleEndian bool `json:"target_local_probe_expected_value"`
 Status string `json:"status"`
}
func typedIROwnedArchivedLocalEndianProbeSourceFor(source *IRProgram,root typedIROwnedArchivedRetainedRoot)(*typedIROwnedArchivedLocalEndianProbeSource,error){
 fail:=func(why string)(*typedIROwnedArchivedLocalEndianProbeSource,error){return nil,fmt.Errorf("unproved exact local uint16 endian source probe: %s",why)}
 pkg,init:=root.pkg,root.initializer
 if source==nil||source.Compiler==nil||source.Compiler.fs==nil||source.GoSizes==nil||source.StockProfile==nil||
 pkg==nil||pkg.Type==nil||pkg.Info==nil||init==nil||init.Rhs==nil||len(init.Lhs)!=1||
 root.Request.Kind!="variable_initializer"||root.Request.Ordinal<0||root.Request.Ordinal>=len(pkg.Info.InitOrder)||pkg.Info.InitOrder[root.Request.Ordinal]!=init||
 root.Request.Package!=pkg.Type.Path(){return fail("actual checked source initializer and target profile")}
 profile:=source.StockProfile
 if profile.GoVersion!="go1.26.3"||profile.GoOS!="linux"||profile.GoArch!="amd64"||profile.GoAMD64!="v1"||
 profile.GoFlags!=""||profile.GoExperiment!=""||source.GoSizes.Sizeof(types.Typ[types.Uint16])!=2||source.GoSizes.Sizeof(types.Typ[types.Uint8])!=1{
  return fail("exact pinned current little-endian target and source sizes")
 }
 global:=init.Lhs[0]
 if global==nil||global.Name()=="_"||global.Pkg()!=pkg.Type||global.Parent()!=pkg.Type.Scope()||typedIRArchiveDiagnosticGlobalID(global)==""||!types.Identical(global.Type(),types.Typ[types.Bool]){return fail("actual bool original global")}
 info:=pkg.Info
 one:=func(e ast.Expr)bool{v:=info.Types[e].Value;return v!=nil&&v.Kind()==constant.Int&&constant.Compare(v,token.EQL,constant.MakeInt64(1))}
 convert:=func(e ast.Expr,want types.Type)(ast.Expr,bool){
  c,ok:=ast.Unparen(e).(*ast.CallExpr);if !ok||len(c.Args)!=1||c.Ellipsis.IsValid(){return nil,false}
  fun,ok:=info.Types[c.Fun];if !ok||!fun.IsType()||!types.Identical(fun.Type,want)||!types.Identical(info.TypeOf(c),want){return nil,false}
  return c.Args[0],true
 }
 invoke,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr)
 if !ok||len(invoke.Args)!=0||invoke.Ellipsis.IsValid()||!types.Identical(info.TypeOf(invoke),types.Typ[types.Bool]){return fail("immediate no-argument bool probe")}
 literal,ok:=ast.Unparen(invoke.Fun).(*ast.FuncLit)
 if !ok||literal.Body==nil||len(literal.Body.List)!=2{return fail("exact original local probe body")}
 sig,ok:=info.TypeOf(literal).(*types.Signature)
 if !ok||sig.Recv()!=nil||sig.Params().Len()!=0||sig.Results().Len()!=1||!types.Identical(sig.Results().At(0).Type(),types.Typ[types.Bool]){return fail("actual checked bool probe signature")}
 stmt,ok:=literal.Body.List[0].(*ast.DeclStmt);if !ok{return fail("exact local uint16 declaration")}
 d,ok:=stmt.Decl.(*ast.GenDecl);if !ok||d.Tok!=token.VAR||len(d.Specs)!=1{return fail("one original local variable")}
 spec,ok:=d.Specs[0].(*ast.ValueSpec)
 if !ok||len(spec.Names)!=1||len(spec.Values)!=1||spec.Type==nil||!one(spec.Values[0]){return fail("one checked actual constant one initialization")}
 local,ok:=info.Defs[spec.Names[0]].(*types.Var)
 if !ok||local.Pkg()!=pkg.Type||!types.Identical(local.Type(),types.Typ[types.Uint16])||!types.Identical(info.TypeOf(spec.Type),local.Type()){return fail("actual local uint16 object")}
 ret,ok:=literal.Body.List[1].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return fail("single immediate comparison return")}
 cmp,ok:=ast.Unparen(ret.Results[0]).(*ast.BinaryExpr)
 if !ok||cmp.Op!=token.EQL||!one(cmp.Y){return fail("actual byte compared to checked one")}
 star,ok:=ast.Unparen(cmp.X).(*ast.StarExpr);if !ok||!types.Identical(info.TypeOf(star),types.Typ[types.Uint8]){return fail("actual byte value load")}
 pexpr,ok:=convert(star.X,types.NewPointer(types.Typ[types.Uint8]));if !ok{return fail("exact checked *byte conversion")}
 addr,ok:=convert(pexpr,types.Typ[types.UnsafePointer]);if !ok{return fail("exact checked unsafe.Pointer conversion")}
 unary,ok:=ast.Unparen(addr).(*ast.UnaryExpr)
 if !ok||unary.Op!=token.AND||!types.Identical(info.TypeOf(unary),types.NewPointer(types.Typ[types.Uint16])){return fail("exact current local address")}
 id,ok:=ast.Unparen(unary.X).(*ast.Ident);if !ok||info.Uses[id]!=local{return fail("same actual local uint16 object")}
 span:=source.SpanNode(init.Rhs)
 if span.File==0||int(span.File)>=len(source.Files)||source.Files[span.File].Path!=root.Request.GoFile||span.Start<0||span.End<=span.Start||
 span.End>len(source.Files[span.File].Source)||typedIRManualDigest(source.Files[span.File].Source)!=root.Request.GoSHA256||
 typedIRManualDigest(source.Files[span.File].Source[span.Start:span.End])!=root.Request.RootSHA256{return fail("exact actual source root physical bytes")}
 return &typedIROwnedArchivedLocalEndianProbeSource{Root:root.Request,Global:typedIRArchiveDiagnosticGlobalID(global),Source:span,
 Target:profile.GoVersion+"/"+profile.GoOS+"/"+profile.GoArch+"/"+profile.GoAMD64,ExpectedLittleEndian:true,
 Status:"checked_exact_local_uint16_byte_endian_probe_pinned_target_source_only_no_unsafe_provider"},nil
}
