package compiler
import(
 "encoding/binary"
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
)
// Restricted exact checker-source evaluator for an immediate local
// fixed unsigned array initializer. Only one finite range over its
// named result array, local integer arithmetic/branches, one indexed
// write at the current iteration, and return of the result are allowed.
// No arbitrary Go interpreter, source callable provider or ownership.
type typedIROwnedArchivedFiniteArrayIIFESource struct{
 Root typedIROwnedArchivedRetainedRootRequest `json:"original_source_root"`
 Global string `json:"actual_original_global"`
 Source IRSpan `json:"actual_original_iife_source_span"`
 Length int64 `json:"checked_fixed_array_length"`
 ElementBits int `json:"checked_unsigned_element_bits"`
 Iterations int64 `json:"actual_bounded_source_iterations_evaluated"`
 IndexedWrites int64 `json:"actual_local_indexed_writes_evaluated"`
 CanonicalValueSHA256 string `json:"source_evaluated_array_values_canonical_le_sha256_not_runtime_output"`
 Status string `json:"status"`
}
type typedIROwnedArchivedFiniteScalar struct{v uint64; bits int; unsigned,boolean bool}
func typedIROwnedArchivedFiniteMask(n int)uint64{if n>=64{return ^uint64(0)};return (uint64(1)<<uint(n))-1}
func typedIROwnedArchivedFiniteSigned(v typedIROwnedArchivedFiniteScalar)int64{
 if v.bits==64{return int64(v.v)}
 if v.v&(uint64(1)<<uint(v.bits-1))!=0{return int64(v.v|^typedIROwnedArchivedFiniteMask(v.bits))}
 return int64(v.v)
}
func typedIROwnedArchivedFiniteArrayIIFESourceFor(source *IRProgram,root typedIROwnedArchivedRetainedRoot)(*typedIROwnedArchivedFiniteArrayIIFESource,error){
 fail:=func(why string)(*typedIROwnedArchivedFiniteArrayIIFESource,error){return nil,fmt.Errorf("unproved actual finite local array IIFE source: %s",why)}
 pkg,init:=root.pkg,root.initializer
 if source==nil||source.Compiler==nil||source.Compiler.fs==nil||source.GoSizes==nil||pkg==nil||pkg.Type==nil||pkg.Info==nil||
 init==nil||init.Rhs==nil||len(init.Lhs)!=1||root.Request.Kind!="variable_initializer"||root.Request.Ordinal<0||
 root.Request.Ordinal>=len(pkg.Info.InitOrder)||pkg.Info.InitOrder[root.Request.Ordinal]!=init||root.Request.Package!=pkg.Type.Path(){return fail("same checked root and target sizes")}
 global:=init.Lhs[0]
 if global==nil||global.Name()=="_"||global.Pkg()!=pkg.Type||global.Parent()!=pkg.Type.Scope()||typedIRArchiveDiagnosticGlobalID(global)==""{return fail("actual original global")}
 info:=pkg.Info
 invoke,ok:=ast.Unparen(init.Rhs).(*ast.CallExpr);if !ok||len(invoke.Args)!=0||invoke.Ellipsis.IsValid(){return fail("immediate zero-arg closure only")}
 lit,ok:=ast.Unparen(invoke.Fun).(*ast.FuncLit);if !ok||lit.Body==nil||len(lit.Body.List)!=2{return fail("exact finite local initializer form")}
 sig,ok:=info.TypeOf(lit).(*types.Signature);if !ok||sig.Recv()!=nil||sig.Params().Len()!=0||sig.Results().Len()!=1||sig.Results().At(0).Name()==""{return fail("one named fixed array result")}
 result:=sig.Results().At(0)
 arr,ok:=types.Unalias(result.Type()).Underlying().(*types.Array)
 if !ok||arr.Len()<1||arr.Len()>4096||!types.Identical(info.TypeOf(invoke),result.Type())||!types.Identical(global.Type(),result.Type()){return fail("exact bounded array result and source global type")}
 basic,ok:=types.Unalias(arr.Elem()).Underlying().(*types.Basic)
 if !ok||basic.Info()&types.IsUnsigned==0||basic.Kind()==types.Uintptr{return fail("actual fixed unsigned integer array element")}
 obj:=func(e ast.Expr)types.Object{id,ok:=ast.Unparen(e).(*ast.Ident);if !ok{return nil};return info.Uses[id]}
 loop,ok:=lit.Body.List[0].(*ast.RangeStmt)
 if !ok||loop.Tok!=token.DEFINE||loop.Key==nil||loop.Value!=nil||obj(loop.X)!=result{return fail("exact single local array index range")}
 key,ok:=loop.Key.(*ast.Ident);if !ok{return fail("actual checked local index")}
 index,ok:=info.Defs[key].(*types.Var);if !ok||!types.Identical(index.Type(),types.Typ[types.Int]){return fail("actual int range index")}
 ret,ok:=lit.Body.List[1].(*ast.ReturnStmt)
 if !ok||len(ret.Results)!=1||obj(ret.Results[0])!=result{return fail("sole returned exact local array")}
 span:=source.SpanNode(init.Rhs)
 if span.File==0||int(span.File)>=len(source.Files)||source.Files[span.File].Path!=root.Request.GoFile||span.Start<0||span.End<=span.Start||
 span.End>len(source.Files[span.File].Source)||typedIRManualDigest(source.Files[span.File].Source)!=root.Request.GoSHA256||
 typedIRManualDigest(source.Files[span.File].Source[span.Start:span.End])!=root.Request.RootSHA256{return fail("actual checked root physical bytes")}
 scalar:=func(t types.Type)(typedIROwnedArchivedFiniteScalar,bool){
  if t==nil{return typedIROwnedArchivedFiniteScalar{},false}
  b,ok:=types.Unalias(t).Underlying().(*types.Basic);if !ok{return typedIROwnedArchivedFiniteScalar{},false}
  if b.Info()&types.IsBoolean!=0{return typedIROwnedArchivedFiniteScalar{bits:1,boolean:true},true}
  if b.Info()&types.IsInteger==0||b.Kind()==types.Uintptr{return typedIROwnedArchivedFiniteScalar{},false}
  if b.Info()&types.IsUntyped!=0{t=types.Typ[types.Int]}
  n:=source.GoSizes.Sizeof(t)*8;if n!=8&&n!=16&&n!=32&&n!=64{return typedIROwnedArchivedFiniteScalar{},false}
  return typedIROwnedArchivedFiniteScalar{bits:int(n),unsigned:b.Info()&types.IsUnsigned!=0},true
 }
 elem,ok:=scalar(arr.Elem());if !ok||!elem.unsigned{return fail("actual array element width")}
 convert:=func(x,y typedIROwnedArchivedFiniteScalar)(typedIROwnedArchivedFiniteScalar,bool){
  if x.boolean!=y.boolean{return y,false}
  if !x.boolean&&!x.unsigned&&x.bits<64&&typedIROwnedArchivedFiniteSigned(x)<0{x.v=uint64(typedIROwnedArchivedFiniteSigned(x))}
  y.v=x.v&typedIROwnedArchivedFiniteMask(y.bits);return y,true
 }
 localObjects:=map[types.Object]bool{index:true}
 // Validate all syntax, not merely the branches chosen by current values.
 // Every assignment and expression form subsequently used by the bounded
 // evaluator is independently restricted here.
 valid:=true;nodes:=0
 ast.Inspect(loop.Body,func(n ast.Node)bool{
  if n==nil||!valid{return false};nodes++;if nodes>4096{valid=false;return false}
  switch x:=n.(type){
  case *ast.AssignStmt:
   if x.Tok!=token.DEFINE&&x.Tok!=token.ASSIGN&&x.Tok!=token.OR_ASSIGN||len(x.Lhs)==0||len(x.Lhs)!=len(x.Rhs){valid=false;return false}
   if x.Tok==token.DEFINE{for _,e:=range x.Lhs{id,ok:=e.(*ast.Ident);if !ok{valid=false;return false};v,ok:=info.Defs[id].(*types.Var);if !ok||v.Name()=="_"{valid=false;return false};if _,ok:=scalar(v.Type());!ok{valid=false;return false};localObjects[v]=true}}
  case *ast.CallExpr:
   tv,ok:=info.Types[x.Fun];if !ok||!tv.IsType()||len(x.Args)!=1||x.Ellipsis.IsValid(){valid=false;return false};if _,ok:=scalar(tv.Type);!ok{valid=false;return false}
  case *ast.BinaryExpr:
   switch x.Op{case token.ADD,token.SUB,token.MUL,token.AND,token.OR,token.XOR,token.AND_NOT,token.SHL,token.SHR,token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ,token.LAND,token.LOR:default:valid=false}
  case *ast.UnaryExpr:
   switch x.Op{case token.ADD,token.SUB,token.XOR,token.NOT:default:valid=false}
  case *ast.IndexExpr:
   if obj(x.X)!=result||obj(x.Index)!=index{valid=false}
  case *ast.IfStmt:
   if x.Init!=nil||x.Else!=nil{valid=false}
  case *ast.SwitchStmt:
   if x.Init!=nil||x.Tag!=nil{valid=false}
  case *ast.CaseClause,*ast.BlockStmt,*ast.Ident,*ast.BasicLit,*ast.ParenExpr:
  default:valid=false
  }
  return valid
 })
 if !valid{return fail("only local scalar arithmetic, exact index store and finite branches")}
 // All names used by any nonconstant scalar expression must come from
 // the checked local index or local scalar declarations in this body.
 ast.Inspect(loop.Body,func(n ast.Node)bool{
  if n==nil||!valid{return false}
  if id,ok:=n.(*ast.Ident);ok{
   o:=info.Uses[id];if o==nil{return true}
   if _,ok:=o.(*types.Const);ok{return true};if _,ok:=o.(*types.TypeName);ok{return true}
   if o==result||localObjects[o]{return true};valid=false
  }
  return valid
 })
 if !valid{return fail("no original global reads or arbitrary external/local callable objects")}
 var env map[types.Object]typedIROwnedArchivedFiniteScalar
 var eval func(ast.Expr)(typedIROwnedArchivedFiniteScalar,bool)
 ops:=0
 eval=func(e ast.Expr)(typedIROwnedArchivedFiniteScalar,bool){
  bad:=func()(typedIROwnedArchivedFiniteScalar,bool){return typedIROwnedArchivedFiniteScalar{},false}
  ops++;if ops>2_000_000{return bad()}
  e=ast.Unparen(e);shape,ok:=scalar(info.TypeOf(e));if !ok{return bad()}
  if v:=info.Types[e].Value;v!=nil{
   if shape.boolean{if v.Kind()!=constant.Bool{return bad()};if constant.BoolVal(v){shape.v=1};return shape,true}
   if v.Kind()!=constant.Int{return bad()}
   if u,ok:=constant.Uint64Val(v);ok{shape.v=u&typedIROwnedArchivedFiniteMask(shape.bits);return shape,true}
   if n,ok:=constant.Int64Val(v);ok{shape.v=uint64(n)&typedIROwnedArchivedFiniteMask(shape.bits);return shape,true}
   return bad()
  }
  switch x:=e.(type){
  case *ast.Ident:
   v,ok:=env[info.Uses[x]];if !ok{return bad()};return convert(v,shape)
  case *ast.CallExpr:
   if len(x.Args)!=1{return bad()};tv,ok:=info.Types[x.Fun];if !ok||!tv.IsType(){return bad()}
   v,ok:=eval(x.Args[0]);if !ok{return bad()};return convert(v,shape)
  case *ast.UnaryExpr:
   a,ok:=eval(x.X);if !ok{return bad()};a,ok=convert(a,shape);if !ok{return bad()}
   switch x.Op{case token.ADD:case token.SUB:a.v=0-a.v;case token.XOR:a.v=^a.v;case token.NOT:if !a.boolean{return bad()};a.v^=1;default:return bad()}
   a.v&=typedIROwnedArchivedFiniteMask(a.bits);return a,true
  case *ast.BinaryExpr:
   a,ok:=eval(x.X);if !ok{return bad()}
   if x.Op==token.LAND||x.Op==token.LOR{
    if !a.boolean||!shape.boolean{return bad()}
    if x.Op==token.LAND&&a.v==0||x.Op==token.LOR&&a.v!=0{return a,true}
    b,ok:=eval(x.Y);if !ok||!b.boolean{return bad()};return b,true
   }
   b,ok:=eval(x.Y);if !ok{return bad()}
   switch x.Op{
   case token.EQL,token.NEQ,token.LSS,token.LEQ,token.GTR,token.GEQ:
    if !shape.boolean||a.boolean!=b.boolean{return bad()}
    // Checked Go converts an untyped constant to the typed operand.
    if bb,ok:=types.Unalias(info.TypeOf(x.X)).Underlying().(*types.Basic);ok&&bb.Info()&types.IsUntyped!=0{a,ok=convert(a,b);if !ok{return bad()}}
    if bb,ok:=types.Unalias(info.TypeOf(x.Y)).Underlying().(*types.Basic);ok&&bb.Info()&types.IsUntyped!=0{b,ok=convert(b,a);if !ok{return bad()}}
    if a.bits!=b.bits||a.unsigned!=b.unsigned{return bad()}
    less:=a.v<b.v;if !a.unsigned&&!a.boolean{less=typedIROwnedArchivedFiniteSigned(a)<typedIROwnedArchivedFiniteSigned(b)};equal:=a.v==b.v
    yes:=false;switch x.Op{case token.EQL:yes=equal;case token.NEQ:yes=!equal;case token.LSS:yes=less;case token.LEQ:yes=less||equal;case token.GTR:yes=!less&&!equal;case token.GEQ:yes=!less}
    if yes{shape.v=1};return shape,true
   }
   if shape.boolean||a.boolean||b.boolean{return bad()}
   a,ok=convert(a,shape);if !ok{return bad()}
   if x.Op==token.SHL||x.Op==token.SHR{
    if !b.unsigned&&typedIROwnedArchivedFiniteSigned(b)<0||b.v>=uint64(shape.bits){return bad()}
    if x.Op==token.SHL{shape.v=a.v<<uint(b.v)}else if shape.unsigned{shape.v=a.v>>uint(b.v)}else{shape.v=uint64(typedIROwnedArchivedFiniteSigned(a)>>uint(b.v))}
   }else{
    b,ok=convert(b,shape);if !ok{return bad()}
    switch x.Op{case token.ADD:shape.v=a.v+b.v;case token.SUB:shape.v=a.v-b.v;case token.MUL:shape.v=a.v*b.v;case token.AND:shape.v=a.v&b.v;case token.OR:shape.v=a.v|b.v;case token.XOR:shape.v=a.v^b.v;case token.AND_NOT:shape.v=a.v&^b.v;default:return bad()}
   }
   shape.v&=typedIROwnedArchivedFiniteMask(shape.bits);return shape,true
  }
  return bad()
 }
 values:=make([]uint64,arr.Len());var current int64;writes:=int64(0)
 var block func([]ast.Stmt)bool
 block=func(list []ast.Stmt)bool{
  for _,stmt:=range list{switch x:=stmt.(type){
  case *ast.AssignStmt:
   vals:=make([]typedIROwnedArchivedFiniteScalar,len(x.Rhs));for i,r:=range x.Rhs{v,ok:=eval(r);if !ok{return false};vals[i]=v}
   for i,lhs:=range x.Lhs{switch l:=ast.Unparen(lhs).(type){
   case *ast.Ident:
    var object types.Object;if x.Tok==token.DEFINE{object=info.Defs[l]}else{object=info.Uses[l]}
    if object==nil||!localObjects[object]||object==index{return false}
    shape,ok:=scalar(object.Type());if !ok{return false};v,ok:=convert(vals[i],shape);if !ok{return false}
    if x.Tok==token.OR_ASSIGN{old,ok:=env[object];if !ok||old.boolean{return false};v.v|=old.v}
    if x.Tok!=token.DEFINE{if _,ok:=env[object];!ok{return false}}
    env[object]=v
   case *ast.IndexExpr:
    if x.Tok!=token.ASSIGN||obj(l.X)!=result||obj(l.Index)!=index||current<0||current>=arr.Len(){return false}
    v,ok:=convert(vals[i],elem);if !ok{return false};values[current]=v.v;writes++
   default:return false
   }}
  case *ast.IfStmt:
   cond,ok:=eval(x.Cond);if !ok||!cond.boolean{return false};if cond.v!=0&&!block(x.Body.List){return false}
  case *ast.SwitchStmt:
   var fallback *ast.CaseClause;var picked *ast.CaseClause
   for _,raw:=range x.Body.List{c,ok:=raw.(*ast.CaseClause);if !ok{return false}
    if len(c.List)==0{if fallback!=nil{return false};fallback=c;continue}
    if picked!=nil{continue};for _,caseExpr:=range c.List{v,ok:=eval(caseExpr);if !ok||!v.boolean{return false};if v.v!=0{picked=c;break}}
   }
   if picked==nil{picked=fallback};if picked!=nil&&!block(picked.Body){return false}
  default:return false
  }}
  return true
 }
 for current=0;current<arr.Len();current++{
  env=map[types.Object]typedIROwnedArchivedFiniteScalar{};shape,ok:=scalar(index.Type());if !ok{return fail("actual range index type")};shape.v=uint64(current);env[index]=shape
  before:=writes;if !block(loop.Body.List)||writes!=before+1{return fail(fmt.Sprintf("actual bounded iteration %d local arithmetic/index/write proof",current))}
 }
 encoded:=make([]byte,len(values)*8);for i,v:=range values{binary.LittleEndian.PutUint64(encoded[i*8:],v)}
 return &typedIROwnedArchivedFiniteArrayIIFESource{Root:root.Request,Global:typedIRArchiveDiagnosticGlobalID(global),Source:span,Length:arr.Len(),ElementBits:elem.bits,
 Iterations:arr.Len(),IndexedWrites:writes,CanonicalValueSHA256:typedIRManualDigest(encoded),Status:"checked_actual_finite_local_array_iife_source_evaluation_only_no_ownership"},nil
}
