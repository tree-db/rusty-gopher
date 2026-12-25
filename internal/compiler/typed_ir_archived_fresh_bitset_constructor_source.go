package compiler

// Narrow source-only proof for a fresh finite unsigned feature bitset
// built by one checked direct variadic helper and one exact local
// receiver update. No general source body interpreter, external call,
// provider, or original dependency-state ownership follows.
import(
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)
type typedIROwnedArchivedFreshBitsetSourceCall struct{
 Span IRSpan `json:"actual_root_call_span"`
 Arguments []uint64 `json:"actual_checked_constant_bit_indices"`
}
type typedIROwnedArchivedFreshBitsetSource struct{
 Root typedIROwnedArchivedRetainedRootRequest `json:"original_source_root"`
 Global string `json:"actual_original_global"`
 Helper,Setter string
 HelperSpan,SetterSpan IRSpan
 HelperSHA,SetterSHA string
 ArrayLength int64
 WordBits int
 IndexShift,BitMask uint64
 Calls []typedIROwnedArchivedFreshBitsetSourceCall
 Status string `json:"status"`
}
func typedIROwnedArchivedFreshBitsetSourceFor(source *IRProgram,root typedIROwnedArchivedRetainedRoot)(*typedIROwnedArchivedFreshBitsetSource,error){
 fail:=func(why string)(*typedIROwnedArchivedFreshBitsetSource,error){return nil,fmt.Errorf("unproved actual original fresh finite bitset source: %s",why)}
 pkg,init:=root.pkg,root.initializer
 if source==nil||source.Compiler==nil||source.Compiler.fs==nil||pkg==nil||pkg.Type==nil||pkg.Info==nil||init==nil||init.Rhs==nil||len(init.Lhs)!=1||
 root.Request.Kind!="variable_initializer"||root.Request.Ordinal<0||root.Request.Ordinal>=len(pkg.Info.InitOrder)||pkg.Info.InitOrder[root.Request.Ordinal]!=init||
 root.Request.Package!=pkg.Type.Path(){return fail("same checked original root")}
 global:=init.Lhs[0]
 if global==nil||global.Name()=="_"||global.Pkg()!=pkg.Type||global.Parent()!=pkg.Type.Scope(){return fail("actual checked original global destination")}
 info:=pkg.Info
 span:=source.SpanNode(init.Rhs)
 if span.File==0||int(span.File)>=len(source.Files)||source.Files[span.File].Path!=root.Request.GoFile||span.Start<0||span.End<=span.Start||
 span.End>len(source.Files[span.File].Source)||typedIRManualDigest(source.Files[span.File].Source)!=root.Request.GoSHA256||
 typedIRManualDigest(source.Files[span.File].Source[span.Start:span.End])!=root.Request.RootSHA256{return fail("exact original checked root source bytes")}
 obj:=func(e ast.Expr)types.Object{id,ok:=ast.Unparen(e).(*ast.Ident);if !ok{return nil};return info.Uses[id]}
 val:=func(e ast.Expr)(uint64,bool){v:=info.Types[e].Value;if v==nil||v.Kind()!=constant.Int{return 0,false};return constant.Uint64Val(v)}
 declaration:=func(fn *types.Func)(*ast.FuncDecl,IRSpan,string,bool){
  if fn==nil||fn.Pkg()!=pkg.Type{return nil,IRSpan{},"",false}
  var d *ast.FuncDecl
  for _,f:=range source.Files[1:]{if f.AST==nil{continue};for _,v:=range f.AST.Decls{
   x,ok:=v.(*ast.FuncDecl);if !ok||info.Defs[x.Name]!=fn{continue};if d!=nil{return nil,IRSpan{},"",false};d=x
  }}
  if d==nil||d.Body==nil{return nil,IRSpan{},"",false}
  sp:=source.SpanNode(d);if sp.File==0||int(sp.File)>=len(source.Files)||sp.Start<0||sp.End<=sp.Start||sp.End>len(source.Files[sp.File].Source){return nil,IRSpan{},"",false}
  return d,sp,typedIRManualDigest(source.Files[sp.File].Source[sp.Start:sp.End]),true
 }
 out:=&typedIROwnedArchivedFreshBitsetSource{Root:root.Request,Global:typedIRArchiveDiagnosticGlobalID(global),Status:"checked_actual_finite_fresh_bitset_construction_source_only_no_ownership"}
 var helper,setter *types.Func
 prove:=func(fn *types.Func)bool{
  ds,hs,hsha,ok:=declaration(fn);if !ok||len(ds.Body.List)!=3{return false}
  sig,ok:=fn.Type().(*types.Signature);if !ok||sig.Recv()!=nil||!sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=1||typedIRParamLen(sig.TypeParams())!=0{return false}
  input,ok:=types.Unalias(sig.Params().At(0).Type()).Underlying().(*types.Slice);if !ok{return false}
  paramType,ok:=types.Unalias(input.Elem()).Underlying().(*types.Basic);if !ok||paramType.Info()&types.IsInteger==0{return false}
  decl,ok:=ds.Body.List[0].(*ast.DeclStmt);if !ok{return false}
  g,ok:=decl.Decl.(*ast.GenDecl);if !ok||g.Tok!=token.VAR||len(g.Specs)!=1{return false}
  spec,ok:=g.Specs[0].(*ast.ValueSpec);if !ok||len(spec.Names)!=1||len(spec.Values)!=0||spec.Type==nil{return false}
  local,ok:=info.Defs[spec.Names[0]].(*types.Var);if !ok||local.Pkg()!=pkg.Type{return false}
  named,ok:=types.Unalias(local.Type()).(*types.Named);if !ok||named.Obj().Pkg()!=pkg.Type||typedIRParamLen(named.TypeParams())!=0{return false}
  array,ok:=named.Underlying().(*types.Array);if !ok||array.Len()<1||array.Len()>4096{return false}
  word,ok:=types.Unalias(array.Elem()).Underlying().(*types.Basic);if !ok||word.Kind()!=types.Uint64{return false}
  result,ok:=types.Unalias(sig.Results().At(0).Type()).Underlying().(*types.Pointer);if !ok||!types.Identical(result.Elem(),named)||!types.AssignableTo(types.NewPointer(named),sig.Results().At(0).Type()){return false}
  loop,ok:=ds.Body.List[1].(*ast.RangeStmt);if !ok||loop.Tok!=token.DEFINE||loop.Key==nil||loop.Value==nil||obj(loop.X)!=sig.Params().At(0)||len(loop.Body.List)!=1{return false}
  key,ok:=loop.Key.(*ast.Ident);if !ok||key.Name!="_"{return false}
  id,ok:=loop.Value.(*ast.Ident);if !ok{return false};iv,ok:=info.Defs[id].(*types.Var);if !ok||!types.Identical(iv.Type(),input.Elem()){return false}
  stmt,ok:=loop.Body.List[0].(*ast.ExprStmt);if !ok{return false}
  c,ok:=stmt.X.(*ast.CallExpr);if !ok||c.Ellipsis.IsValid()||len(c.Args)!=1||obj(c.Args[0])!=iv{return false}
  sel,ok:=c.Fun.(*ast.SelectorExpr);if !ok||obj(sel.X)!=local{return false}
  selection:=info.Selections[sel];if selection==nil||selection.Kind()!=types.MethodVal||len(selection.Index())!=1{return false}
  method,ok:=selection.Obj().(*types.Func);if !ok{return false}
  msig,ok:=method.Type().(*types.Signature);if !ok||msig.Recv()==nil||!types.Identical(msig.Recv().Type(),types.NewPointer(named))||
   msig.Params().Len()!=1||msig.Results().Len()!=0||!types.Identical(msig.Params().At(0).Type(),input.Elem()){return false}
  ret,ok:=ds.Body.List[2].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{return false}
  address,ok:=ast.Unparen(ret.Results[0]).(*ast.UnaryExpr);if !ok||address.Op!=token.AND||obj(address.X)!=local{return false}
  md,mspan,msha,ok:=declaration(method);if !ok||len(md.Body.List)!=1{return false}
  assign,ok:=md.Body.List[0].(*ast.AssignStmt);if !ok||assign.Tok!=token.OR_ASSIGN||len(assign.Lhs)!=1||len(assign.Rhs)!=1{return false}
  slot,ok:=ast.Unparen(assign.Lhs[0]).(*ast.IndexExpr);if !ok||obj(slot.X)!=msig.Recv(){return false}
  index,ok:=ast.Unparen(slot.Index).(*ast.BinaryExpr);if !ok||index.Op!=token.SHR||obj(index.X)!=msig.Params().At(0){return false}
  shift,ok:=val(index.Y);if !ok||shift>6{return false}
  sh,ok:=ast.Unparen(assign.Rhs[0]).(*ast.BinaryExpr);if !ok||sh.Op!=token.SHL{return false}
  one,ok:=val(sh.X);if !ok||one!=1{return false}
  mask,ok:=ast.Unparen(sh.Y).(*ast.BinaryExpr);if !ok||mask.Op!=token.AND||obj(mask.X)!=msig.Params().At(0){return false}
  bits,ok:=val(mask.Y);if !ok||bits>=64{return false}
  helper,setter=fn,method
  out.Helper=fn.FullName();out.Setter=setter.FullName()
  if out.Helper==""||out.Setter==""{return false}
  out.HelperSpan,out.SetterSpan=hs,mspan;out.HelperSHA,out.SetterSHA=hsha,msha
  out.ArrayLength,out.WordBits,out.IndexShift,out.BitMask=array.Len(),64,shift,bits
  return true
 }
 callFor:=func(e ast.Expr)bool{
  call,ok:=ast.Unparen(e).(*ast.CallExpr);if !ok||call.Ellipsis.IsValid()||len(call.Args)>4096{return false}
  fn,ok:=obj(call.Fun).(*types.Func);if !ok||fn==nil||fn.Pkg()!=pkg.Type{return false}
  if helper==nil{if !prove(fn){return false}}else if helper!=fn{return false}
  checked:=typedIROwnedArchivedFreshBitsetSourceCall{Span:source.SpanNode(call)}
  if checked.Span.File!=span.File||checked.Span.Start<span.Start||checked.Span.End>span.End{return false}
  for _,arg:=range call.Args{
   value,ok:=val(arg);if !ok||value>>out.IndexShift>=uint64(out.ArrayLength)||value&out.BitMask>=64{return false}
   checked.Arguments=append(checked.Arguments,value)
  }
  out.Calls=append(out.Calls,checked);return true
 }
 if list,ok:=ast.Unparen(init.Rhs).(*ast.CompositeLit);ok{
  t:=info.TypeOf(list);if t==nil{return fail("actual checked bitset composite type")}
  array,ok:=types.Unalias(t).Underlying().(*types.Array);if !ok||array.Len()<1||array.Len()>4096||len(list.Elts)!=int(array.Len()){return fail("complete actual finite bitset array constructor")}
  for _,e:=range list.Elts{if !callFor(e)||!types.Identical(info.TypeOf(e),array.Elem()){return fail("checked direct bounded bitset array element")}}
 }else if !callFor(init.Rhs){return fail("checked direct bounded bitset construction")}
 if helper==nil||out.Global==""||len(out.Calls)==0||!types.Identical(info.TypeOf(init.Rhs),global.Type()){return fail("actual checked initialized result carrier")}
 return out,nil
}
