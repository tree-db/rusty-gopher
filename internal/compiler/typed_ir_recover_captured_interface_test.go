package compiler

import(
 "bytes"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "strings"
 "testing"
)

const typedIRCapturedInterfaceA=`package main
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func read[T any](v any) T { return v.(T) }
func main() {
    var v any = 17
    invoke(func(){ x:=read[int](v); println(x) })
    println("after")
}
`
const typedIRCapturedInterfaceB=`package main
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func read[T any](v any) T { return v.(T) }
func main() {
    var v any = false
    invoke(func(){ x:=read[int](v); println(x) })
    println("after")
}
`
const typedIRCapturedInterfaceC=`package main
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func read[T any](v any) T { return v.(T) }
func main() {
    var v any = true
    invoke(func(){ x:=read[bool](v); println(x) })
    println("after")
}
`
const typedIRCapturedInterfaceD=`package main
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func read[T any](v any) T { return v.(T) }
func main() {
    var v any = 17
    invoke(func(){ read[bool](v) })
    println("after")
}
`

type typedIRCapturedInterfaceFixture struct{name,source,stderr string}
func typedIRCapturedInterfaceFixtures()[]typedIRCapturedInterfaceFixture{
 return []typedIRCapturedInterfaceFixture{
  {"int-match",typedIRCapturedInterfaceA,"17\ncaught false\nafter\n"},
  {"int-mismatch",typedIRCapturedInterfaceB,"caught true\nafter\n"},
  {"bool-match",typedIRCapturedInterfaceC,"true\ncaught false\nafter\n"},
  {"bool-discard-mismatch",typedIRCapturedInterfaceD,"caught true\nafter\n"},
 }
}
func typedIRCapturedInterfaceCheckMapped(t *testing.T,body []byte){
 t.Helper()
 for _,want:=range []string{"crate::go_callable::Func::new(move","_g_capture_0.clone()",".call_or((), crate::go_callable::nil_call)","crate::go_recover::RecoveryLiteral::formed()","crate::go_recover::observe_recovery(go_recovery)","go_deferred.push(",".assert_concrete::<","crate::go_recover::recover_interface_assertion("}{
  if bytes.Count(body,[]byte(want))!=1{t.Fatal("different actual ordinary carrier source marker",want)}
 }
 if bytes.Contains(body,[]byte("recover_nil_call")){t.Fatal("ordinary carrier borrowed nil-call marker")}
}
func TestTypedIRCapturedInterfaceCarrierSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range typedIRCapturedInterfaceFixtures(){
  for _,layout:=range []string{"default","readable"}{
   t.Run(row.name+"-"+layout,func(t *testing.T){
    p:=readableStraightActualSource(t,row.source)
    p.Compiler.typedIRReadableModules=layout=="readable"
    p.Compiler.typedIRReadableLocals=layout=="readable"
    q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary carrier source",err)}
    var stage string
    plan:=prepareTypedIRRecoverObserved(p,q,func(note string){stage=note})
    if plan==nil||plan.formals==nil||plan.transparent==nil||plan.transparent.carrier==nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||
       len(plan.formals.captured)!=1||len(plan.transparent.callers)!=2||len(plan.transparent.leaves)!=1||len(plan.transparent.transfers)!=1||len(plan.literals)!=1{
       t.Fatal("actual captured interface carrier refused",stage)
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary captured interface source refused",err)}
    if len(p.Files)!=2||!bytes.Equal(p.Files[1].Source,[]byte(row.source)){t.Fatal("different complete carrier source")}
    body:=p.Compiler.files["src/go/"+strings.TrimSuffix(p.Files[1].Path,".go")+".rs"]
    if len(body)==0{t.Fatal("missing actual mapped source")}
    typedIRCapturedInterfaceCheckMapped(t,body)
   })
  }
 }
}
func TestTypedIRCapturedInterfaceCopiedCarrier(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRCapturedInterfaceA)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary carrier source",err)}
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil||plan.formals==nil||plan.transparent==nil||plan.transparent.carrier==nil{t.Fatal("actual original carrier refused")}
 var proof *typedIRRecoverCapturedFormalReceipt
 for _,v:=range plan.formals.captured{proof=v}
 if proof==nil||proof.carrier==nil{t.Fatal("missing exact carrier")}
 e:=irRustEmitter{p:p,fn:proof.owner,interfaces:q,recoverPlan:plan,block:proof.formation.block,instructionIndex:proof.formation.index}
 check:=func(){
  t.Helper()
  if verifyTypedIR(p)!=nil{t.Fatal("copied ordinary carrier mutation invalid")}
  if fresh,yes:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);yes||fresh!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("different ordinary carrier retained custody")}
  if _,handled,err:=e.recoverInstruction(typedIRRecoverFormalAt(proof.owner,proof.formation));!handled||err==nil{t.Fatal("stale emitter accepted different carrier")}
 }
 restore:=func(){t.Helper();if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual carrier not restored")}}
 var input *IRInstr
 for at,i:=range proof.effects{if at.owner==proof.owner&&i.Op==IRConst&&i.Constant!=nil&&i.Constant.Kind()==constant.Int&&i.Constant.ExactString()=="17"{
  if input!=nil{t.Fatal("duplicate actual box sample")};input=&at.owner.Blocks[at.block].Instrs[at.index]
 }}
 if input==nil{t.Fatal("missing actual boxed scalar")}
 old:=input.Constant;input.Constant=constant.MakeInt64(19);check();input.Constant=old;restore()
 var capture *IRPlace
 for at,pl:=range proof.places{if at.owner==proof.target&&pl.Symbol==proof.slot{
  if capture!=nil{t.Fatal("duplicate actual captured slot sample")};capture=&at.owner.Places[pl.ID]
 }}
 if capture==nil{t.Fatal("missing actual captured Place")}
 span:=capture.Span;capture.Span=p.SpanNode(proof.target.Body);check();capture.Span=span;restore()
 call:=proof.carrier.transfer.site
 op:=&call.owner.Blocks[call.block].Instrs[call.index]
 span=op.Span;op.Span=p.SpanNode(call.owner.Body);check();op.Span=span;restore()
 leaf:=proof.carrier.leaf.site
 op=&leaf.owner.Blocks[leaf.block].Instrs[leaf.index];span=op.Span;op.Span=p.SpanNode(leaf.owner.Body);check();op.Span=span;restore()
 // The original predeclared result branch uses Graph.ActualType as well.
 // A copied typed-nil checked target/result is a refusal, never a panic.
 ret,ok:=leaf.owner.Body.List[0].(*ast.ReturnStmt);if !ok||len(ret.Results)!=1{t.Fatal("actual basic leaf")}
 assertion,ok:=ast.Unparen(ret.Results[0]).(*ast.TypeAssertExpr);if !ok||assertion.Type==nil{t.Fatal("actual basic assertion")}
 pkg:=p.SourcePackage(leaf.owner.Package)
 var nilParam *types.TypeParam
 for _,expr:=range []ast.Expr{ast.Unparen(assertion.Type),assertion}{
  tv,ok:=pkg.Info.Types[expr];if !ok||tv.Type==nil{t.Fatal("actual basic checked source")}
  copied:=tv;copied.Type=nilParam;pkg.Info.Types[expr]=copied
  fresh,yes:=prepareTypedIRRecoverFormalWithCaptured(p,q,true)
  formalOK,transparentOK:=plan.formals.current(p,q),plan.transparent.current(p,q)
  current:=prepareTypedIRRecover(p,q)
  pkg.Info.Types[expr]=tv
  if yes||fresh!=nil||formalOK||transparentOK||current!=nil{t.Fatal("copied typednil basic assertion retained recovery authority")}
  restore()
 }
 tv,known:=pkg.Info.Types[assertion]
 if !known||!tv.IsValue()||!types.Identical(tv.Type,pkg.Info.Types[ast.Unparen(assertion.Type)].Type)||types.Identical(tv.Type,proof.carrier.leaf.result){t.Fatal("actual ordinary pre-specialization result")}
 copied:=tv;copied.Type=proof.carrier.leaf.result;pkg.Info.Types[assertion]=copied
 fresh,yes:=prepareTypedIRRecoverFormalWithCaptured(p,q,true)
 formalOK,transparentOK:=plan.formals.current(p,q),plan.transparent.current(p,q)
 current:=prepareTypedIRRecover(p,q)
 pkg.Info.Types[assertion]=tv
 if yes||fresh!=nil||formalOK||transparentOK||current!=nil{t.Fatal("copied ordinary pre-specialized result admitted")}
 restore()
 binding,ok:=proof.carrier.binding.(*ast.ValueSpec)
 if !ok||binding==nil||len(binding.Names)!=1||binding.Names[0].Name!="v"{t.Fatal("actual single captured declaration")}
 cellType,ok:=ast.Unparen(binding.Type).(*ast.Ident)
 if !ok||cellType.Name!="any"{t.Fatal("actual single carrier source type")}
 var resultDef *ast.Ident
 for _,stmt:=range proof.target.Body.List{
  assign,ok:=stmt.(*ast.AssignStmt);if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1{continue}
  id,ok:=ast.Unparen(assign.Lhs[0]).(*ast.Ident);if !ok||id.Name!="x"||resultDef!=nil{t.Fatal("actual single captured result definition")}
  resultDef=id
 }
 if resultDef==nil{t.Fatal("missing actual single result declaration")}
 for _,row:=range []struct{id *ast.Ident;copy string}{{binding.Names[0],"x"},{cellType,"int"},{resultDef,"y"}}{
  original:=row.id.Name;row.id.Name=row.copy;check();row.id.Name=original;restore()
 }
 t.Log("EXACT_SINGLE_CAPTURED_CELL_AND_RESULT_DECLARATION_RESTORED")
}
func TestTypedIRCapturedInterfaceCopiedTrapOrder(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 source:=strings.Replace(typedIRCapturedInterfaceB,"x:=read[int](v); println(x)","println(\"before assertion\"); x:=read[int](v); println(x)",1)
 p:=readableStraightActualSource(t,source)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary trap order source",err)}
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil||plan.formals==nil||plan.transparent==nil||plan.transparent.carrier==nil{t.Fatal("actual trap order carrier refused")}
 var proof *typedIRRecoverCapturedFormalReceipt
 for _,v:=range plan.formals.captured{proof=v}
 if proof==nil||proof.carrier==nil{t.Fatal("missing exact trap order receipt")}
 target:=proof.target
 original:=target.Blocks[1].Instrs
 at:=-1
 for j,i:=range original{if i.Op==IRConst&&i.Constant!=nil&&i.Constant.Kind()==constant.String&&constant.StringVal(i.Constant)=="before assertion"{
  if at!=-1{t.Fatal("duplicate original ordered sample")};at=j
 }}
 call:=proof.carrier.transfer.site
 if at<0||at+1>=call.index||call.index+2>=len(original)||original[at+1].Op!=IRCall||original[call.index+2].Op!=IRStore{t.Fatal("different actual independent print/trapping call geometry")}
 // Move only the independent constant/print pair after the actual
 // trapping call and its scalar result store, preserving its identity.
 copied:=append([]IRInstr(nil),original[:at]...)
 copied=append(copied,original[at+2:call.index+3]...)
 copied=append(copied,original[at:at+2]...)
 copied=append(copied,original[call.index+3:]...)
 target.Blocks[1].Instrs=copied
 if verifyTypedIR(p)!=nil{t.Fatal("copied independent print motion not ordinary-verifier-valid")}
 if fresh,yes:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);yes||fresh!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("moved print retained captured assertion custody")}
 e:=irRustEmitter{p:p,fn:proof.owner,interfaces:q,recoverPlan:plan,block:proof.formation.block,instructionIndex:proof.formation.index}
 if _,handled,err:=e.recoverInstruction(typedIRRecoverFormalAt(proof.owner,proof.formation));!handled||err==nil{t.Fatal("stale emitter accepted reordered trap/print")}
 target.Blocks[1].Instrs=original
 if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual original source order not restored")}
}
func TestTypedIRCapturedInterfaceAdjacentRefusal(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
  {"mutable",strings.Replace(typedIRCapturedInterfaceA,"x:=read[int](v)","v=false; x:=read[int](v)",1)},
  {"extra-use",strings.Replace(typedIRCapturedInterfaceA,"println(x)","println(x); read[int](v)",1)},
  {"second-capture",strings.Replace(strings.Replace(typedIRCapturedInterfaceA,"var v any = 17","var v any = 17; var x int=1",1),"x:=read[int](v); println(x)","println(x); y:=read[int](v); println(y)",1)},
  {"nil",strings.Replace(typedIRCapturedInterfaceA,"var v any = 17","var v any = nil",1)},
  {"retained",strings.Replace(typedIRCapturedInterfaceA,"invoke(func(){ x:=read[int](v); println(x) })","saved:=func(){ x:=read[int](v); println(x) }; invoke(saved)",1)},
 }{
  t.Run(row.name,func(t *testing.T){
   p:=readableStraightActualSource(t,row.source)
   q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual adjacent ordinary carrier source",err)}
   if plan:=prepareTypedIRRecover(p,q);plan!=nil&&plan.transparent!=nil&&plan.transparent.carrier!=nil{t.Fatal("unproved adjacent carrier selected")}
  })
 }
}
func TestTypedIRCapturedInterfaceCarrierProductionParity(t *testing.T){
 for _,row:=range typedIRCapturedInterfaceFixtures(){
  t.Run(row.name,func(t *testing.T){
   module:="example.test/captured-interface-"+row.name
   alias:="captured_interface_"+strings.ReplaceAll(row.name,"-","_")
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalRecover:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.3\n","main.go":row.source},
    aliases:map[string]string{module:alias},packages:map[string]string{"main.go":module},expectedExit:0,expectedStderr:row.stderr,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     for _,dir:=range []string{plain,readable}{typedIRCapturedInterfaceCheckMapped(t,readFile(dir,"src/go/main.rs"))}
    },
   })
  })
 }
}

const typedIRCapturedNamedScalarMismatch=`package main
type N int
type M int
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=M(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`

func typedIRCapturedNamedScalarFixtures()[]typedIRCapturedInterfaceFixture{
 return []typedIRCapturedInterfaceFixture{
  {"empty-named-no-method",`package main
type N int
type M int
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=M(17);invoke(func(){read[N](a)})}
`,"caught true\n"},
  {"named-int-matching",`package main
type N int
type M int
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=N(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,"before\nafter leaf\ncaught false\nafter caller\n"},
  {"named-int-mismatch",typedIRCapturedNamedScalarMismatch,"before\ncaught true\nafter caller\n"},
  {"named-string-matching",`package main
type N string
type M string
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=N("sample");invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,"before\nafter leaf\ncaught false\nafter caller\n"},
  {"named-string-mismatch",`package main
type N string
type M string
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=M("sample");invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,"before\ncaught true\nafter caller\n"},
  {"named-bool-matching",`package main
type N bool
type M bool
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=N(true);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,"before\nafter leaf\ncaught false\nafter caller\n"},
  {"named-bool-mismatch",`package main
type N bool
type M bool
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=M(true);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,"before\ncaught true\nafter caller\n"},
 }
}
func TestTypedIRCapturedNamedScalarCarrierSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range typedIRCapturedNamedScalarFixtures(){
  for _,layout:=range []string{"default","readable"}{
   t.Run(row.name+"-"+layout,func(t *testing.T){
    p:=readableStraightActualSource(t,row.source)
    p.Compiler.typedIRReadableModules=layout=="readable"
    p.Compiler.typedIRReadableLocals=layout=="readable"
    q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary named carrier source",err)}
    var stage string
    plan:=prepareTypedIRRecoverObserved(p,q,func(note string){stage=note})
    if plan==nil||plan.formals==nil||plan.transparent==nil||plan.transparent.carrier==nil||
       !plan.formals.current(p,q)||!plan.transparent.current(p,q)||len(plan.formals.captured)!=1||
       len(plan.transparent.callers)!=2||len(plan.transparent.leaves)!=1||len(plan.transparent.transfers)!=1||len(plan.literals)!=1{
       t.Fatal("actual captured named carrier refused",stage)
    }
    c:=plan.transparent.carrier
    if c.transfer==nil||len(c.transfer.call.Results)!=0||typedIRRecoverTransparentScalar(c.dynamic)||typedIRRecoverTransparentScalar(c.leaf.result)||
       !typedIRRecoverCapturedScalar(p,q,c.ownerData.owner,c.dynamic,true)||
       !typedIRRecoverCapturedScalar(p,q,c.leaf.owner,c.leaf.result,false){t.Fatal("different captured named identity")}
    if got:=types.Identical(c.dynamic,c.leaf.result);got!=strings.HasSuffix(row.name,"-matching"){t.Fatal("same underlying nominal identity conflation",got)}
    if leaf,ok:=typedIRRecoverTransparentLeafProof(p,q,c.leaf.owner);ok||leaf!=nil{t.Fatal("named result escaped captured-only proof")}
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual ordinary captured named source refused",err)}
    if len(p.Files)!=2||!bytes.Equal(p.Files[1].Source,[]byte(row.source)){t.Fatal("different complete named source")}
    body:=p.Compiler.files["src/go/"+strings.TrimSuffix(p.Files[1].Path,".go")+".rs"]
    if len(body)==0{t.Fatal("missing actual mapped source")}
    typedIRCapturedInterfaceCheckMapped(t,body)
   })
  }
 }
}
func TestTypedIRCapturedNamedScalarAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 cases:=[]struct{name,source string}{
  {"method-interface-mismatch",`package main
type I interface{foo()}
type N int
func(N)foo(){}
type M int
func(M)foo(){}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I](v I)T{return v.(T)}
func main(){var a I=M(17);invoke(func(){read[N](a)})}
`},
  {"method-interface-match",`package main
type N int
type M int
type I interface{foo()}
func(N)foo(){}
func(M)foo(){}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I](v I)T{return v.(T)}
func main(){var a I=N(17);invoke(func(){x:=read[N](a);println(x)})}
`},
  {"method-interface-float-dynamic",`package main
type I interface{foo()}
type N int
type M float64
func(N)foo(){}
func(M)foo(){}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T I](v I)T{return v.(T)}
func main(){var a I=M(17);invoke(func(){read[N](a)})}
`},
  {"named-result-storage",`package main
type N int
type M int
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=N(17);invoke(func(){println("before");x:=read[N](a);println(x);println("after leaf")});println("after caller")}
`},
  {"named-folded-initializer",`package main
type N int
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=N(16)+N(1);invoke(func(){read[N](a)})}
`},
  {"named-nested-initializer",`package main
type N int
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=N(N(16)+N(1));invoke(func(){read[N](a)})}
`},
 }
 for _,row:=range cases{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual adjacent ordinary source",err)}
  plan:=prepareTypedIRRecover(p,q)
  if row.name=="method-interface-mismatch"{
   if plan==nil||plan.formals==nil||plan.transparent==nil||plan.transparent.carrier==nil||
      plan.transparent.carrier.nonempty==nil||plan.transparent.carrier.leaf==nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||
      types.Identical(plan.transparent.carrier.dynamic,plan.transparent.carrier.leaf.result){t.Fatal("exact newly proved same-I mismatch not admitted")}
   return
  }
  if plan!=nil{t.Fatal("unproved named carrier admitted")}
  if row.name=="named-folded-initializer"||row.name=="named-nested-initializer"{
   pkg:=p.SourcePackage(1)
   if pkg==nil||pkg.Info==nil{t.Fatal("missing actual folded source")}
   var expr ast.Expr
   var child *ast.Ident
   for _,file:=range pkg.Files{ast.Inspect(file,func(node ast.Node)bool{
    if vs,ok:=node.(*ast.ValueSpec);ok&&len(vs.Names)==1&&vs.Names[0].Name=="a"&&len(vs.Values)==1{expr=ast.Unparen(vs.Values[0])}
    return true
   })}
   if expr==nil{t.Fatal("missing original folded binding")}
   ast.Inspect(expr,func(node ast.Node)bool{
    call,ok:=node.(*ast.CallExpr);if !ok||len(call.Args)!=1{return true}
    if _,ok:=ast.Unparen(call.Args[0]).(*ast.BasicLit);!ok{return true}
    id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
    if ok&&id.Name=="N"&&child==nil{child=id};return true
   })
   tv,has:=pkg.Info.Types[expr]
   if !has||tv.Value==nil||tv.Value.Kind()!=constant.Int||tv.Value.ExactString()!="17"||child==nil||pkg.Info.Uses[child]==nil{t.Fatal("missing current checked folded value and nested type use")}
   frame:=p.Function(p.Entry)
   physical:=0
   if frame==nil{t.Fatal("missing actual folded owner")}
   for _,block:=range frame.Blocks[1:]{for _,op:=range block.Instrs{
    if op.Op==IRConst&&op.Span==p.SpanNode(expr)&&op.Constant!=nil&&op.Constant.Kind()==constant.Int&&
       op.Constant.ExactString()=="17"&&types.Identical(typedIRRecoverFormalType(p,op.Type),tv.Type){physical++}
   }}
   if physical!=1||typedIRRecoverCapturedNamedConversion(pkg,expr,tv.Type){t.Fatal("different actual folded physical constant or unsupported source admitted")}
   old:=pkg.Info.Uses[child];delete(pkg.Info.Uses,child)
   bad:=typedIRRecoverCapturedNamedConversion(pkg,expr,tv.Type)||prepareTypedIRRecover(p,q)!=nil
   pkg.Info.Uses[child]=old
   if bad||verifyTypedIR(p)!=nil||prepareTypedIRRecover(p,q)!=nil{t.Fatal("nested-use deletion borrowed unsupported folded source or restore failed")}
  }
 })}
 t.Run("ordinary-shared-leaf",func(t *testing.T){
  p:=readableStraightActualSource(t,`package main
type N int
type M int
func read[T any](v any)T{return v.(T)}
func main(){var a any=M(17);read[N](a);println("after caller")}
`)
  q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("ordinary named leaf source",err)}
  found:=0
  for _,f:=range p.Functions{
   if f==nil{continue}
   if leaf,ok:=typedIRRecoverTransparentLeafProofMode(p,q,f,true);ok&&leaf!=nil{
    found++
    if x,yes:=typedIRRecoverTransparentLeafProof(p,q,f);yes||x!=nil{t.Fatal("ordinary shared leaf broadened")}
   }
  }
  if found!=1||prepareTypedIRRecoverTransparent(p,q)!=nil{t.Fatal("ordinary owner escaped captured-only gate",found)}
 })
}
func TestTypedIRCapturedNamedScalarCopiedIdentity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRCapturedNamedScalarMismatch)
 q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual named source",err)}
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil||plan.formals==nil||plan.transparent==nil||plan.transparent.carrier==nil{t.Fatal("actual named carrier refused")}
 c:=plan.transparent.carrier
 if c.leaf==nil||types.Identical(c.dynamic,c.leaf.result){t.Fatal("different actual nominal identities")}
 var dynamic,target *typedIRDynamicType
 for _,d:=range q.dynamic{if d!=nil{
  if types.Identical(d.Go,c.dynamic){dynamic=d}
  if types.Identical(d.Go,c.leaf.result){target=d}
 }}
 if dynamic==nil||target==nil||dynamic.ID==target.ID||!q.boxed[dynamic.ID]{t.Fatal("different exact dynamic and assertion rows")}
 pkg:=p.SourcePackage(c.ownerData.owner.Package)
 if pkg==nil||pkg.Info==nil{t.Fatal("missing actual current checked source")}
 restore:=func(){t.Helper();if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual exact named carrier not restored")}}
 reject:=func(){t.Helper();fresh,ok:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);if ok||fresh!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("copied named metadata retained recovery authority")}}
 // Ordinary IR is untouched by these mutable planner/checker controls.
 orig:=*dynamic;dynamic.Go=target.Go;reject();*dynamic=orig;restore()
 dynamic.Name=target.Name;reject();*dynamic=orig;restore()
 origTarget:=*target;target.ID=dynamic.ID;reject();*target=origTarget;restore()
 delete(q.boxed,dynamic.ID);reject();q.boxed[dynamic.ID]=true;restore()
 oldDemand:=q.demanded;q.demanded=map[typedIRMethodID]bool{1:true};reject();q.demanded=oldDemand;restore()
 n,ok:=types.Unalias(c.dynamic).(*types.Named)
 if !ok{t.Fatal("missing actual named type")}
 var id *ast.Ident
 for key,obj:=range pkg.Info.Defs{if obj==n.Obj(){if id!=nil{t.Fatal("duplicated named declaration")};id=key}}
 if id==nil{t.Fatal("missing exact checked TypeSpec")}
 oldObj:=pkg.Info.Defs[id];delete(pkg.Info.Defs,id);reject();pkg.Info.Defs[id]=oldObj;restore()
 var underlying *ast.Ident
 for _,file:=range pkg.Files{for _,decl:=range file.Decls{
  gen,ok:=decl.(*ast.GenDecl);if !ok{continue}
  for _,spec:=range gen.Specs{
   ts,ok:=spec.(*ast.TypeSpec);if !ok||ts.Name!=id{continue}
   if underlying!=nil{t.Fatal("duplicate actual underlying source")}
   underlying,_=ast.Unparen(ts.Type).(*ast.Ident)
  }
 }}
 if underlying==nil{t.Fatal("missing direct predeclared scalar type name")}
 underlyingTV,ok:=pkg.Info.Types[underlying];if !ok||!underlyingTV.IsType(){t.Fatal("missing current underlying type record")}
 wrongTV:=underlyingTV;wrongTV.Type=target.Go;pkg.Info.Types[underlying]=wrongTV;reject();pkg.Info.Types[underlying]=underlyingTV;restore()
 delete(pkg.Info.Types,underlying);reject();pkg.Info.Types[underlying]=underlyingTV;restore()
 oldUse:=pkg.Info.Uses[underlying];targetNamed,ok:=types.Unalias(target.Go).(*types.Named);if !ok{t.Fatal("missing other named target")}
 pkg.Info.Uses[underlying]=targetNamed.Obj();reject();pkg.Info.Uses[underlying]=oldUse;restore()
 delete(pkg.Info.Uses,underlying);reject();pkg.Info.Uses[underlying]=oldUse;restore()
 // Exact current nominal declaration identities must survive neither a
 // same-underlying M/N Defs exchange nor a missing conversion target.
 var targetDeclID *ast.Ident
 for key,obj:=range pkg.Info.Defs{if obj==targetNamed.Obj(){if targetDeclID!=nil{t.Fatal("duplicated assertion target declaration")};targetDeclID=key}}
 if targetDeclID==nil||targetDeclID==id{t.Fatal("missing other exact named declaration")}
 targetDef:=pkg.Info.Defs[targetDeclID]
 pkg.Info.Defs[id],pkg.Info.Defs[targetDeclID]=targetDef,oldObj
 reject();pkg.Info.Defs[id],pkg.Info.Defs[targetDeclID]=oldObj,targetDef;restore()
 binding,ok:=c.binding.(*ast.ValueSpec)
 if !ok||binding==nil||len(binding.Values)!=1{t.Fatal("missing actual captured named binding")}
 conversion,ok:=ast.Unparen(binding.Values[0]).(*ast.CallExpr)
 if !ok||len(conversion.Args)!=1{t.Fatal("missing actual named conversion")}
 conversionID,ok:=ast.Unparen(conversion.Fun).(*ast.Ident)
 if !ok||pkg.Info.Uses[conversionID]!=n.Obj(){t.Fatal("missing actual conversion target")}
 conversionUse:=pkg.Info.Uses[conversionID]
 delete(pkg.Info.Uses,conversionID);reject();pkg.Info.Uses[conversionID]=conversionUse;restore()
 pkg.Info.Uses[conversionID]=targetNamed.Obj();reject();pkg.Info.Uses[conversionID]=conversionUse;restore()
 literal,ok:=ast.Unparen(conversion.Args[0]).(*ast.BasicLit)
 if !ok||literal.Kind!=token.INT{t.Fatal("missing direct lexical integer conversion")}
 literalTV,has:=pkg.Info.Types[literal]
 if !has||literalTV.Value==nil{t.Fatal("missing exact checked scalar token")}
 delete(pkg.Info.Types,literal);reject();pkg.Info.Types[literal]=literalTV;restore()
 lexical:=literal.Value;literal.Value="18";reject();literal.Value=lexical;restore()
 outerTV,has:=pkg.Info.Types[conversion]
 if !has||outerTV.Value==nil{t.Fatal("missing current conversion value")}
 var nilNamed *types.Named
 var nilAlias *types.Alias
 var nilBasic *types.Basic
 for _,row:=range []struct{expr ast.Expr;bad types.Type}{
  {conversion,nilNamed},{conversion,nilAlias},{conversionID,nilNamed},{literal,nilNamed},{underlying,nilBasic},
 }{
  original,ok:=pkg.Info.Types[row.expr];if !ok||original.Type==nil{t.Fatal("actual checked named source")}
  copied:=original;copied.Type=row.bad;pkg.Info.Types[row.expr]=copied
  reject();pkg.Info.Types[row.expr]=original;restore()
 }
 // The complete captured frame includes actual independent scalar print
 // samples, not only the nominal box. Guard their shared checked source.
 var printed *ast.BasicLit
 ast.Inspect(c.transfer.site.owner.Body,func(node ast.Node)bool{
  call,ok:=node.(*ast.CallExpr);if !ok||len(call.Args)!=1{return true}
  id,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok||pkg.Info.Uses[id]!=types.Universe.Lookup("println"){return true}
  lit,ok:=ast.Unparen(call.Args[0]).(*ast.BasicLit);if ok&&lit.Kind==token.STRING&&printed==nil{printed=lit};return true
 })
 if printed==nil{t.Fatal("actual captured scalar print sample")}
 printTV,ok:=pkg.Info.Types[printed];if !ok||printTV.Value==nil{t.Fatal("actual current scalar print type")}
 badPrintTV:=printTV;badPrintTV.Type=nilBasic;pkg.Info.Types[printed]=badPrintTV;reject();pkg.Info.Types[printed]=printTV;restore()
 var sample *IRInstr
 for at,op:=range c.ownerData.operations{
  if op.Op==IRConst&&op.Span==p.SpanNode(conversion){sample=&at.owner.Blocks[at.block].Instrs[at.index]}
 }
 if sample==nil||sample.Constant==nil{t.Fatal("missing current physical folded scalar")}
 oldSample:=sample.Constant;copiedLiteral,copiedOuter:=literalTV,outerTV
 copiedLiteral.Value=constant.MakeInt64(18);copiedOuter.Value=copiedLiteral.Value
 pkg.Info.Types[literal],pkg.Info.Types[conversion],sample.Constant=copiedLiteral,copiedOuter,copiedLiteral.Value
 reject();pkg.Info.Types[literal],pkg.Info.Types[conversion],sample.Constant=literalTV,outerTV,oldSample;restore()
 // Exact checked source specialization is independently current even
 // when the physical call and graph cached reference remain unchanged.
 indexed,ok:=ast.Unparen(c.transfer.source.Fun).(*ast.IndexExpr)
 if !ok||c.transfer.ident==nil{t.Fatal("missing actual explicit generic transfer")}
 fnID:=c.transfer.ident
 ci,ok:=pkg.Info.Instances[fnID]
 if !ok||ci.TypeArgs==nil||ci.TypeArgs.Len()!=1{t.Fatal("missing current checker instance")}
 delete(pkg.Info.Instances,fnID);reject();pkg.Info.Instances[fnID]=ci;restore()
 alternate,err:=types.Instantiate(nil,c.leaf.origin.Type(),[]types.Type{c.dynamic},true)
 if err!=nil||alternate==nil||types.Identical(alternate,ci.Type){t.Fatal("missing actual distinct nominal specialization",err)}
 wrongInstance:=ci;wrongInstance.Type=alternate
 pkg.Info.Instances[fnID]=wrongInstance;reject();pkg.Info.Instances[fnID]=ci;restore()
 typeID,ok:=ast.Unparen(indexed.Index).(*ast.Ident)
 if !ok||pkg.Info.Uses[typeID]!=targetNamed.Obj(){t.Fatal("missing exact explicit source argument")}
 typeUse:=pkg.Info.Uses[typeID];typeTV:=pkg.Info.Types[typeID]
 copiedType:=typeTV;copiedType.Type=c.dynamic
 pkg.Info.Uses[typeID]=n.Obj();pkg.Info.Types[typeID]=copiedType
 reject();pkg.Info.Uses[typeID]=typeUse;pkg.Info.Types[typeID]=typeTV;restore()
 ret,ok:=c.leaf.owner.Body.List[0].(*ast.ReturnStmt)
 if !ok||len(ret.Results)!=1{t.Fatal("missing actual return")}
 assertion,ok:=ast.Unparen(ret.Results[0]).(*ast.TypeAssertExpr)
 if !ok{t.Fatal("missing actual assertion")}
 leafPkg:=p.SourcePackage(c.leaf.owner.Package)
 targetExpr:=ast.Unparen(assertion.Type)
 tv,ok:=leafPkg.Info.Types[targetExpr]
 if !ok||!tv.IsType(){t.Fatal("missing actual target type record")}
 targetID,ok:=targetExpr.(*ast.Ident)
 if !ok||leafPkg.Info.Uses[targetID]==nil{t.Fatal("missing actual assertion type-name binding")}
 targetUse:=leafPkg.Info.Uses[targetID]
 delete(leafPkg.Info.Uses,targetID);reject();leafPkg.Info.Uses[targetID]=targetUse;restore()
 leafPkg.Info.Uses[targetID]=targetNamed.Obj();reject();leafPkg.Info.Uses[targetID]=targetUse;restore()
 delete(leafPkg.Info.Types,targetExpr);reject();leafPkg.Info.Types[targetExpr]=tv;restore()
 tv,ok=leafPkg.Info.Types[assertion]
 if !ok||!tv.IsValue(){t.Fatal("missing actual assertion result record")}
 delete(leafPkg.Info.Types,assertion);reject();leafPkg.Info.Types[assertion]=tv;restore()
 unspecialized:=leafPkg.Info.Types[targetExpr].Type
 if !types.Identical(tv.Type,unspecialized)||types.Identical(tv.Type,c.leaf.result){t.Fatal("actual distinct pre-specialization assertion result")}
 prespecialized:=tv;prespecialized.Type=c.leaf.result;leafPkg.Info.Types[assertion]=prespecialized
 reject();leafPkg.Info.Types[assertion]=tv;restore()
 // A changed physical named type row is intentionally structural,
 // and must fail the descriptor receipt directly before any use.
 row:=&p.Types[dynamic.ID];oldRow:=*row;row.Go=target.Go
 if typedIRRecoverCapturedScalar(p,q,c.ownerData.owner,c.dynamic,true){t.Fatal("physical named row retarget accepted")}
 *row=oldRow;restore()
 t.Run("named-box-basic-target",func(t *testing.T){
  const source=`package main
type M int
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=M(17);invoke(func(){println("before");read[int](a);println("after leaf")});println("after caller")}
`
  for _,layout:=range []string{"default","readable"}{t.Run(layout,func(t *testing.T){
   p:=readableStraightActualSource(t,source)
   p.Compiler.typedIRReadableModules=layout=="readable"
   p.Compiler.typedIRReadableLocals=layout=="readable"
   q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual named-to-basic source",err)}
   plan:=prepareTypedIRRecover(p,q)
   if plan==nil||plan.formals==nil||plan.transparent==nil||plan.transparent.carrier==nil{t.Fatal("actual named-to-basic carrier refused")}
   c:=plan.transparent.carrier
   n,ok:=c.dynamic.(*types.Named)
   if !ok||n==nil||c.leaf==nil||!types.Identical(c.leaf.result,types.Typ[types.Int])||
      c.transfer==nil||len(c.transfer.call.Results)!=0||types.Identical(c.dynamic,c.leaf.result){t.Fatal("different actual nominal-box/basic-result mismatch")}
   pkg:=p.SourcePackage(c.ownerData.owner.Package)
   if pkg==nil||pkg.Info==nil{t.Fatal("missing actual current source")}
   reject:=func(){t.Helper();fresh,ok:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);if ok||fresh!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("copied named-to-basic metadata retained recovery authority")}}
   restore:=func(){t.Helper();if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual named-to-basic carrier not restored")}}
   restore()
   ind,ok:=ast.Unparen(c.transfer.source.Fun).(*ast.IndexExpr)
   if !ok||c.transfer.ident==nil{t.Fatal("missing actual explicit basic transfer")}
   id,ok:=ast.Unparen(ind.Index).(*ast.Ident)
   if !ok||pkg.Info.Uses[id]!=types.Universe.Lookup("int"){t.Fatal("missing exact lexical basic argument")}
   fn:=c.transfer.ident;ci,has:=pkg.Info.Instances[fn]
   if !has||ci.TypeArgs==nil||ci.TypeArgs.Len()!=1{t.Fatal("missing exact current basic checker instance")}
   delete(pkg.Info.Instances,fn);reject();pkg.Info.Instances[fn]=ci;restore()
   alternate,err:=types.Instantiate(nil,c.leaf.origin.Type(),[]types.Type{c.dynamic},true)
   if err!=nil||alternate==nil||types.Identical(alternate,ci.Type){t.Fatal("different exact alternate nominal specialization",err)}
   wrong:=ci;wrong.Type=alternate;pkg.Info.Instances[fn]=wrong;reject();pkg.Info.Instances[fn]=ci;restore()
   oldName,oldUse,oldTV:=id.Name,pkg.Info.Uses[id],pkg.Info.Types[id]
   copied:=oldTV;copied.Type=c.dynamic
   id.Name=n.Obj().Name();pkg.Info.Uses[id]=n.Obj();pkg.Info.Types[id]=copied
   reject();id.Name=oldName;pkg.Info.Uses[id]=oldUse;pkg.Info.Types[id]=oldTV;restore()
   ret,ok:=c.leaf.owner.Body.List[0].(*ast.ReturnStmt)
   if !ok||len(ret.Results)!=1{t.Fatal("missing actual basic leaf return")}
   assertion,ok:=ast.Unparen(ret.Results[0]).(*ast.TypeAssertExpr)
   if !ok{t.Fatal("missing actual checked basic-target assertion")}
   target,ok:=ast.Unparen(assertion.Type).(*ast.Ident)
   if !ok||pkg.Info.Uses[target]==nil{t.Fatal("missing actual lexical type parameter")}
   use:=pkg.Info.Uses[target];delete(pkg.Info.Uses,target);reject();pkg.Info.Uses[target]=use;restore()
   pkg.Info.Uses[target]=n.Obj();reject();pkg.Info.Uses[target]=use;restore()
   tv,has:=pkg.Info.Types[assertion]
   if !has||!tv.IsValue(){t.Fatal("missing current checked basic assertion value")}
   delete(pkg.Info.Types,assertion);reject();pkg.Info.Types[assertion]=tv;restore()
   unspecialized:=pkg.Info.Types[target].Type
   if !types.Identical(tv.Type,unspecialized)||types.Identical(tv.Type,c.leaf.result){t.Fatal("actual distinct pre-specialization basic assertion result")}
   prespecialized:=tv;prespecialized.Type=c.leaf.result;pkg.Info.Types[assertion]=prespecialized
   reject();pkg.Info.Types[assertion]=tv;restore()
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual named-to-basic ordinary source refused",err)}
   if len(p.Files)!=2||!bytes.Equal(p.Files[1].Source,[]byte(source)){t.Fatal("different complete named-to-basic source")}
   body:=p.Compiler.files["src/go/"+strings.TrimSuffix(p.Files[1].Path,".go")+".rs"]
   if len(body)==0{t.Fatal("missing actual named-to-basic mapped source")}
   typedIRCapturedInterfaceCheckMapped(t,body)
  })}
 })
}

const typedIRCapturedDormantMethodTwoSignatures=`package main
type N int
type M int
func(N)foo(){}
func(M)foo(){}
func(N)bar(x int)int{return x}
func(M)bar(x int)int{return x}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=M(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`
const typedIRCapturedDirectMethodCalled=`package main
type N int
type M int
func(N)foo(){}
func(M)foo(){println("method")}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){M(17).foo();var a any=M(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`
const typedIRCapturedInterfaceDemandedMethod=`package main
type N int
type M int
type I interface{foo()}
func(N)foo(){println("N")}
func(M)foo(){println("M")}
func main(){var a I=M(17);a.foo();n,ok:=a.(N);println(n,ok)}
`
func typedIRCapturedDormantMethodFixtures()[]typedIRCapturedInterfaceFixture{
 return []typedIRCapturedInterfaceFixture{
  {"empty-named-method",`package main
type N int
type M int
func(N)foo(){}
func(M)foo(){}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=M(17);invoke(func(){read[N](a)})}
`,"caught true\n"},
  {"method-bearing-match",`package main
type N int
type M int
func(N)foo(){}
func(M)foo(){}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=N(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,"before\nafter leaf\ncaught false\nafter caller\n"},
  {"method-bearing-mismatch",`package main
type N int
type M int
func(N)foo(){}
func(M)foo(){}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=M(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`,"before\ncaught true\nafter caller\n"},
  {"method-bearing-two-signatures",typedIRCapturedDormantMethodTwoSignatures,"before\ncaught true\nafter caller\n"},
 }
}
func TestTypedIRCapturedDormantMethodCarrierSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range typedIRCapturedDormantMethodFixtures(){
  for _,layout:=range []string{"default","readable"}{t.Run(row.name+"-"+layout,func(t *testing.T){
   p:=readableStraightActualSource(t,row.source)
   p.Compiler.typedIRReadableModules=layout=="readable";p.Compiler.typedIRReadableLocals=layout=="readable"
   q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
   if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual dormant method source",err)}
   if !typedIRRecoverCapturedNoActiveMethods(p,q){t.Fatal("dormant source has actual method activity")}
   var stage string
   plan:=prepareTypedIRRecoverObserved(p,q,func(note string){stage=note})
   if plan==nil||plan.formals==nil||plan.transparent==nil||plan.transparent.carrier==nil||
      !plan.formals.current(p,q)||!plan.transparent.current(p,q){t.Fatal("actual dormant method carrier refused",stage)}
   c:=plan.transparent.carrier
   if c.leaf==nil||c.transfer==nil||len(c.transfer.call.Results)!=0||
      !typedIRRecoverCapturedScalar(p,q,c.ownerData.owner,c.dynamic,true)||
      !typedIRRecoverCapturedScalar(p,q,c.leaf.owner,c.leaf.result,false){t.Fatal("missing exact dormant method carrier")}
   if types.Identical(c.dynamic,c.leaf.result)!=(row.name=="method-bearing-match"){t.Fatal("different nominal identities")}
   expected:=1;if row.name=="method-bearing-two-signatures"{expected=2}
   for _,typ:=range []types.Type{c.dynamic,c.leaf.result}{
    count:=0
    for _,d:=range q.dynamic{if d!=nil&&types.Identical(d.Go,typ){
     count++;if len(d.Methods)!=expected{t.Fatal("different exact method roster")}
    }}
    if count!=1{t.Fatal("different exact descriptor")}
   }
   if leaf,ok:=typedIRRecoverTransparentLeafProof(p,q,c.leaf.owner);ok||leaf!=nil{t.Fatal("dormant method escaped captured-only path")}
   if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual dormant source refused",err)}
   if len(p.Files)!=2||!bytes.Equal(p.Files[1].Source,[]byte(row.source)){t.Fatal("different source")}
   body:=p.Compiler.files["src/go/"+strings.TrimSuffix(p.Files[1].Path,".go")+".rs"]
   if len(body)==0{t.Fatal("missing mapped source")}
   typedIRCapturedInterfaceCheckMapped(t,body)
  })}
 }
}

func TestTypedIRCapturedDormantMethodAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
  {"pointer-only",`package main
type N int
type M int
func(*N)foo(){}
func(*M)foo(){}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=M(17);invoke(func(){println("before");read[N](a);println("after leaf")});println("after caller")}
`},
  {"named-result-storage",`package main
type N int
type M int
func(N)foo(){}
func(M)foo(){}
func invoke(f func()){defer func(){println("caught",recover()!=nil)}();f()}
func read[T any](v any)T{return v.(T)}
func main(){var a any=N(17);invoke(func(){println("before");x:=read[N](a);println(x);println("after leaf")});println("after caller")}
`},
  {"direct-method-active",typedIRCapturedDirectMethodCalled},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual adjacent source",err)}
  if plan:=prepareTypedIRRecover(p,q);plan!=nil&&plan.transparent!=nil&&plan.transparent.carrier!=nil{t.Fatal("unproved adjacent carrier admitted")}
  if row.name!="direct-method-active"{return}
  if len(q.demanded)!=0||len(q.methodSymbols)!=0{t.Fatal("different direct-method control")}
  var method *IRFunction
  for _,f:=range p.Functions{if f!=nil&&f.Receiver!=0{if method!=nil{t.Fatal("duplicate active method frame")};method=f}}
  if method==nil||method.Decl==nil||method.Decl.Recv==nil||typedIRRecoverCapturedNoActiveMethods(p,q){t.Fatal("active static method frame not refused")}
  inst:=q.familyBindings.Graph.Instance(method.Instance)
  if inst==nil||inst.Signature==nil||inst.Signature.Recv()==nil{t.Fatal("missing actual checked method receiver")}
  // Deliberately structural copies: the independently retained source,
  // physical and graph layers must not substitute for an erased one.
  slot:=method.Receiver;method.Receiver=0
  if typedIRRecoverCapturedNoActiveMethods(p,q){t.Fatal("erased physical receiver bypassed active method")}
  method.Receiver=slot
  oldRec:=method.Decl.Recv;method.Decl.Recv=nil
  if typedIRRecoverCapturedNoActiveMethods(p,q){t.Fatal("erased checked receiver bypassed active method")}
  method.Decl.Recv=oldRec
  oldSig:=inst.Signature;inst.Signature=typedIRSignatureWithoutReceiver(oldSig)
  if typedIRRecoverCapturedNoActiveMethods(p,q){t.Fatal("erased graph receiver bypassed active method")}
  inst.Signature=oldSig
  if verifyTypedIR(p)!=nil||typedIRRecoverCapturedNoActiveMethods(p,q){t.Fatal("actual active method not restored")}
 })}
 t.Run("dynamic-demand-active",func(t *testing.T){
  p:=readableStraightActualSource(t,typedIRCapturedInterfaceDemandedMethod)
  q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil||len(q.demanded)==0||len(q.methodSymbols)==0{t.Fatal("actual dynamic demand control",err)}
  demand,symbols:=q.demanded,q.methodSymbols;q.demanded=map[typedIRMethodID]bool{};q.methodSymbols=map[*types.Selection]IRSymbolID{}
  if typedIRRecoverCapturedNoActiveMethods(p,q){t.Fatal("erased dynamic demand bypassed physical active method")}
  q.demanded=demand;q.methodSymbols=symbols
  if verifyTypedIR(p)!=nil||typedIRRecoverCapturedNoActiveMethods(p,q){t.Fatal("actual demand not restored")}
 })
}

func TestTypedIRCapturedDormantMethodCopiedIdentity(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRCapturedDormantMethodTwoSignatures)
 q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil{t.Fatal("actual two-method source",err)}
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil||plan.formals==nil||plan.transparent==nil||plan.transparent.carrier==nil{t.Fatal("actual dormant carrier refused")}
 c:=plan.transparent.carrier
 var dynamic,target *typedIRDynamicType
 for _,d:=range q.dynamic{if d!=nil{
  if types.Identical(d.Go,c.dynamic){dynamic=d};if types.Identical(d.Go,c.leaf.result){target=d}
 }}
 if dynamic==nil||target==nil||dynamic.ID==target.ID||len(dynamic.Methods)!=2||len(target.Methods)!=2{t.Fatal("different actual method-bearing nominal roster")}
 var m,other *typedIRMethodBinding
 for i:=range dynamic.Methods{if dynamic.Methods[i].Signature.Params().Len()==1{m=&dynamic.Methods[i]}}
 if m==nil{t.Fatal("missing actual bar signature")}
 for i:=range target.Methods{if target.Methods[i].ID==m.ID{other=&target.Methods[i]}}
 if other==nil||m.Method==other.Method||m.SignatureID!=other.SignatureID{t.Fatal("missing shared method ID with distinct concrete receiver")}
 restore:=func(){t.Helper();if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("dormant method proof not restored")}}
 reject:=func(){t.Helper();fresh,ok:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);if ok||fresh!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("copied dormant method authority granted")}}
 original:=*m
 m.Method=other.Method;reject();*m=original;restore()
 m.Selection=other.Selection;reject();*m=original;restore()
 m.Receiver=other.Receiver;reject();*m=original;restore()
 m.Index=[]int{99};reject();*m=original;restore()
 m.Indirect=true;reject();*m=original;restore()
 m.SignatureID=dynamic.Methods[1].SignatureID
 if m.SignatureID==original.SignatureID{m.SignatureID=dynamic.Methods[0].SignatureID}
 if m.SignatureID==original.SignatureID{t.Fatal("missing distinct physical signature")}
 reject();*m=original;restore()
 methods:=dynamic.Methods;dynamic.Methods=append(append([]typedIRMethodBinding(nil),methods...),*m);reject();dynamic.Methods=methods;restore()
 dynamic.Methods=methods[:1];reject();dynamic.Methods=methods;restore()
 var identity *typedIRMethodIdentity
 for i:=range q.methods{if q.methods[i].ID==m.ID{identity=&q.methods[i]}}
 if identity==nil{t.Fatal("missing actual registry identity")}
 oldIdentity:=*identity;identity.IDName+=".copied";reject();*identity=oldIdentity;restore()
 source:=p.SourcePackage(c.ownerData.owner.Package)
 var decl *ast.FuncDecl
 for _,file:=range source.Files{for _,raw:=range file.Decls{if fd,ok:=raw.(*ast.FuncDecl);ok&&source.Info.Defs[fd.Name]==m.Method{if decl!=nil{t.Fatal("duplicate actual method source")};decl=fd}}}
 if decl==nil||decl.Recv==nil||len(decl.Recv.List)!=1{t.Fatal("missing actual method source")}
 recv,ok:=ast.Unparen(decl.Recv.List[0].Type).(*ast.Ident)
 if !ok{t.Fatal("missing direct checked receiver")}
 oldDef:=source.Info.Defs[decl.Name];source.Info.Defs[decl.Name]=other.Method;reject();source.Info.Defs[decl.Name]=oldDef;restore()
 oldUse:=source.Info.Uses[recv];otherNamed,ok:=types.Unalias(target.Go).(*types.Named);if !ok{t.Fatal("missing alternate receiver")}
 source.Info.Uses[recv]=otherNamed.Obj();reject();source.Info.Uses[recv]=oldUse;restore()
 tv,ok:=source.Info.Types[recv];if !ok||!tv.IsType(){t.Fatal("missing actual receiver type")}
 delete(source.Info.Types,recv);reject();source.Info.Types[recv]=tv;restore()
 if decl.Type==nil||decl.Type.Params==nil||len(decl.Type.Params.List)!=1{t.Fatal("actual dormant method parameter")}
 parameter,ok:=ast.Unparen(decl.Type.Params.List[0].Type).(*ast.Ident)
 if !ok||parameter.Name!="int"{t.Fatal("actual dormant scalar method signature")}
 parameter.Name="any";reject();parameter.Name="int";restore()
 t.Log("EXACT_CAPTURED_DORMANT_METHOD_SIGNATURE_SOURCE_RESTORED")
 // Complete paired checked metadata retarget: two actual methods on
 // the same receiver, or the same-name/signature on different receivers.
 var sibling *types.Func
 for _,x:=range dynamic.Methods{if x.Method!=m.Method{sibling=x.Method}}
 if sibling==nil{t.Fatal("missing actual same-receiver other method")}
 var siblingDecl,otherDecl *ast.FuncDecl
 for _,file:=range source.Files{for _,raw:=range file.Decls{if fd,ok:=raw.(*ast.FuncDecl);ok{
  if source.Info.Defs[fd.Name]==sibling{if siblingDecl!=nil{t.Fatal("duplicate same-receiver declaration")};siblingDecl=fd}
  if source.Info.Defs[fd.Name]==other.Method{if otherDecl!=nil{t.Fatal("duplicate other-receiver declaration")};otherDecl=fd}
 }}}
 if siblingDecl==nil||otherDecl==nil||otherDecl.Recv==nil||len(otherDecl.Recv.List)!=1{t.Fatal("missing actual adjacent method declarations")}
 siblingDef:=source.Info.Defs[siblingDecl.Name]
 source.Info.Defs[decl.Name]=siblingDef;source.Info.Defs[siblingDecl.Name]=oldDef
 reject()
 source.Info.Defs[decl.Name]=oldDef;source.Info.Defs[siblingDecl.Name]=siblingDef;restore()
 otherRecv,ok:=ast.Unparen(otherDecl.Recv.List[0].Type).(*ast.Ident)
 if !ok{t.Fatal("missing actual other-receiver lexical identifier")}
 otherDef:=source.Info.Defs[otherDecl.Name];otherUse:=source.Info.Uses[otherRecv]
 otherTV,ok:=source.Info.Types[otherRecv];if !ok||!otherTV.IsType(){t.Fatal("missing actual other-receiver checked type")}
 if decl.Name.Name!=otherDecl.Name.Name||recv.Name==otherRecv.Name||oldUse==otherUse{t.Fatal("different exact cross-nominal source control")}
 source.Info.Defs[decl.Name]=otherDef;source.Info.Defs[otherDecl.Name]=oldDef
 source.Info.Uses[recv]=otherUse;source.Info.Uses[otherRecv]=oldUse
 source.Info.Types[recv]=otherTV;source.Info.Types[otherRecv]=tv
 reject()
 source.Info.Defs[decl.Name]=oldDef;source.Info.Defs[otherDecl.Name]=otherDef
 source.Info.Uses[recv]=oldUse;source.Info.Uses[otherRecv]=otherUse
 source.Info.Types[recv]=tv;source.Info.Types[otherRecv]=otherTV;restore()
 // Independently copied physical row and operation controls are structural;
 // they need not pass the ordinary verifier before the local predicate.
 sigRow:=&p.Types[m.SignatureID]
 if len(sigRow.Params)!=1{t.Fatal("missing actual physical parameter")}
 oldParams:=sigRow.Params;sigRow.Params=[]IRTypeID{dynamic.ID}
 if typedIRRecoverCapturedMethodSignature(p,m.SignatureID,m.Signature){t.Fatal("wrong physical parameter accepted")}
 sigRow.Params=oldParams;restore()
 var operation *IRInstr
 for i:=range c.ownerData.owner.Blocks[1].Instrs{candidate:=&c.ownerData.owner.Blocks[1].Instrs[i];if candidate.Op==IRCall{operation=candidate;break}}
 if operation==nil{t.Fatal("missing actual ordinary call")}
 oldOp:=*operation;operation.Op=IRMethodRef
 if typedIRRecoverCapturedNoActiveMethods(p,q){t.Fatal("physical method ref accepted")}
 *operation=oldOp;restore()
 operation.Receiver=IRReceiverCopy
 if typedIRRecoverCapturedNoActiveMethods(p,q){t.Fatal("physical receiver mode accepted")}
 *operation=oldOp;restore()
}

func TestTypedIRCapturedNamedScalarCarrierProductionParity(t *testing.T){
 count:=0
 for _,row:=range typedIRCapturedNamedScalarFixtures(){
  if !strings.HasPrefix(row.name,"named-"){continue}
  count++
  t.Run(row.name,func(t *testing.T){
   module:="example.test/captured-named-scalar-"+row.name
   alias:="captured_named_scalar_"+strings.ReplaceAll(row.name,"-","_")
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalRecover:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.3\n","main.go":row.source},
    aliases:map[string]string{module:alias},packages:map[string]string{"main.go":module},expectedExit:0,expectedStderr:row.stderr,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     for _,dir:=range []string{plain,readable}{typedIRCapturedInterfaceCheckMapped(t,readFile(dir,"src/go/main.rs"))}
    },
   })
  })
 }
 if count!=6{t.Fatal("different exact matched named scalar production fixture roster",count)}
}

func TestTypedIRCapturedDormantMethodCarrierProductionParity(t *testing.T){
 count:=0
 for _,row:=range typedIRCapturedDormantMethodFixtures(){
  if !strings.HasPrefix(row.name,"method-bearing-"){continue}
  count++
  t.Run(row.name,func(t *testing.T){
   module:="example.test/captured-dormant-method-"+row.name
   alias:="captured_dormant_method_"+strings.ReplaceAll(row.name,"-","_")
   typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
    layout:"readable",canonicalRecover:true,
    source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.3\n","main.go":row.source},
    aliases:map[string]string{module:alias},packages:map[string]string{"main.go":module},expectedExit:0,expectedStderr:row.stderr,
    verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
     for _,dir:=range []string{plain,readable}{typedIRCapturedInterfaceCheckMapped(t,readFile(dir,"src/go/main.rs"))}
    },
   })
  })
 }
 if count!=3{t.Fatal("different exact matched dormant method production fixture roster",count)}
}

const typedIRMultiCapturedInterfaceForward=`package main
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func read[T any](v any) T { return v.(T) }
func main() {
    var a any = 17
    invoke(func(){ x:=read[int](a); println(x) })
    var b any = 17
    invoke(func(){ read[bool](b) })
    println("after")
}
`
const typedIRMultiCapturedInterfaceReverse=`package main
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func read[T any](v any) T { return v.(T) }
func main() {
    var b any = 17
    invoke(func(){ read[bool](b) })
    var a any = 17
    invoke(func(){ x:=read[int](a); println(x) })
    println("after")
}
`

// This was already an admissible captured-only constant expression family;
// the fresh expression checker must retain it, not replace it by a
// literal-only grammar.
const typedIRMultiCapturedInterfaceFolded=`package main
func invoke(f func()) {
    defer func(){ println("caught",recover()!=nil) }()
    f()
}
func read[T any](v any) T { return v.(T) }
func main() {
    var a any = 8 + 9
    invoke(func(){ println("be"+"fore"); x:=read[int](a); println(x) })
    var b any = 16 + 1
    invoke(func(){ read[bool](b) })
    println("after")
}
`

func TestTypedIRMultiCapturedInterfaceSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string}{
  {"forward",typedIRMultiCapturedInterfaceForward},
  {"reverse",typedIRMultiCapturedInterfaceReverse},
  {"folded",typedIRMultiCapturedInterfaceFolded},
 }{for _,layout:=range []string{"default","readable"}{t.Run(row.name+"-"+layout,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  p.Compiler.typedIRReadableModules=layout=="readable";p.Compiler.typedIRReadableLocals=layout=="readable"
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary checked multi source",err)}
  var stage string
  plan:=prepareTypedIRRecoverObserved(p,q,func(s string){stage=s})
  if plan==nil||plan.formals==nil||plan.transparent==nil||len(plan.formals.captured)!=2||
     len(plan.formals.capturedOwners)!=1||len(plan.transparent.callers)!=3||len(plan.transparent.leaves)!=2||
     len(plan.transparent.transfers)!=2||len(plan.literals)!=1||!plan.formals.current(p,q)||!plan.transparent.current(p,q){
   t.Fatal("actual finite multi capture receipt",stage)
  }
  cells:=map[IRSymbolID]bool{}
  owner:=p.Function(p.Entry)
  for _,proof:=range plan.formals.captured{
   if proof==nil||proof.owner!=owner||proof.carrier==nil||cells[proof.slot]{t.Fatal("actual distinct captured owner cells")}
   cells[proof.slot]=true
  }
  for _,id:=range owner.CapturedCells{if !cells[id]{t.Fatal("unowned actual capture")}}
  if err:=emitTypedIR(p,q);err!=nil{t.Fatal("actual finite multi capture emission",err)}
  if len(p.Files)!=2||!bytes.Equal(p.Files[1].Source,[]byte(row.source)){t.Fatal("actual source custody")}
 })}}
}

func TestTypedIRMultiCapturedInterfaceCopiedCustody(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 p:=readableStraightActualSource(t,typedIRMultiCapturedInterfaceForward)
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary multi source",err)}
 plan:=prepareTypedIRRecover(p,q)
 if plan==nil||plan.formals==nil||plan.transparent==nil||len(plan.formals.captured)!=2{t.Fatal("actual multi receipt")}
 var a,b *typedIRRecoverCapturedFormalReceipt
 for _,proof:=range plan.formals.captured{
  if a==nil{a=proof}else{b=proof}
 }
 if a.formation.index>b.formation.index{a,b=b,a}
 check:=func(){
  t.Helper()
  if verifyTypedIR(p)!=nil{t.Fatal("copied ordinary-valid multi mutation invalid")}
  if fresh,yes:=prepareTypedIRRecoverFormalWithCaptured(p,q,true);yes||fresh!=nil||plan.formals.current(p,q)||plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)!=nil{t.Fatal("copied multi source/physical receipt retained")}
  e:=irRustEmitter{p:p,fn:a.owner,interfaces:q,recoverPlan:plan,block:a.formation.block,instructionIndex:a.formation.index}
  if _,handled,err:=e.recoverInstruction(typedIRRecoverFormalAt(a.owner,a.formation));!handled||err==nil{t.Fatal("stale multi renderer accepted copied receipt")}
 }
 restore:=func(){t.Helper();if verifyTypedIR(p)!=nil||!plan.formals.current(p,q)||!plan.transparent.current(p,q)||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual multi receipt not restored")}}
 pkg:=p.SourcePackage(a.owner.Package)
 arg,ok:=a.carrier.transfer.source.Args[0].(*ast.Ident)
 if !ok||pkg.Info.Uses[arg]!=a.object||a.object==b.object{t.Fatal("actual source capture identities")}
 // Equal typed but different original cell: the ordinary physical IR
 // is unchanged and the old proof may not reuse stale checked source.
 pkg.Info.Uses[arg]=b.object;check();pkg.Info.Uses[arg]=a.object;restore()
 // Preserve actual lexical identity even when the checker Use and
 // physical load remain unchanged after a same-width source rename.
 oldArgName:=arg.Name
 if len(oldArgName)!=len(b.object.Name())||oldArgName==b.object.Name(){t.Fatal("actual adjacent source capture names")}
 arg.Name=b.object.Name();check();arg.Name=oldArgName;restore()
 var resultPrint *ast.Ident
 for _,stmt:=range a.target.Body.List{
  expr,ok:=stmt.(*ast.ExprStmt);if !ok{continue}
  call,ok:=ast.Unparen(expr.X).(*ast.CallExpr);if !ok||len(call.Args)!=1{continue}
  fun,ok:=ast.Unparen(call.Fun).(*ast.Ident);if !ok||pkg.Info.Uses[fun]!=types.Universe.Lookup("println"){continue}
  id,ok:=ast.Unparen(call.Args[0]).(*ast.Ident)
  if !ok||resultPrint!=nil||id.Name!="x"||pkg.Info.Uses[id]==nil{t.Fatal("actual captured scalar result print")}
  resultPrint=id
 }
 if resultPrint==nil||len(resultPrint.Name)!=len(oldArgName){t.Fatal("actual captured result print identity")}
 oldResultName:=resultPrint.Name;resultPrint.Name=oldArgName;check();resultPrint.Name=oldResultName;restore()
 t.Log("EXACT_CAPTURED_ONLY_ARGUMENT_AND_RESULT_LEXICAL_RESTORED")
 var sample *IRInstr
 for at,op:=range a.carrier.ownerData.operations{if op.Op==IRConst{if sample!=nil{t.Fatal("duplicate box sample")};sample=&at.owner.Blocks[at.block].Instrs[at.index]}}
 if sample==nil||sample.Constant==nil{t.Fatal("missing actual box sample")}
 oldConst:=sample.Constant;sample.Constant=constant.MakeInt64(19);check();sample.Constant=oldConst;restore()
 // The live lexical initializer can change without changing the checked
 // record, IR constant, span or any copied snapshot.
 binding,ok:=a.carrier.binding.(*ast.ValueSpec)
 if !ok||binding==nil||len(binding.Values)!=1{t.Fatal("actual captured-only initializer")}
 literal,ok:=ast.Unparen(binding.Values[0]).(*ast.BasicLit)
 if !ok||literal.Value!="17"{t.Fatal("actual captured-only direct literal")}
 literal.Value="19";check();literal.Value="17";restore()
 cellType,ok:=ast.Unparen(binding.Type).(*ast.Ident)
 if !ok||cellType.Name!="any"||len(binding.Names)!=1||binding.Names[0].Name!=oldArgName{t.Fatal("actual multi captured source declaration")}
 var resultDef *ast.Ident
 for _,stmt:=range a.target.Body.List{
  assign,ok:=stmt.(*ast.AssignStmt);if !ok||assign.Tok!=token.DEFINE||len(assign.Lhs)!=1{continue}
  id,ok:=ast.Unparen(assign.Lhs[0]).(*ast.Ident);if !ok||id.Name!="x"||resultDef!=nil{t.Fatal("actual multi captured result definition")}
  resultDef=id
 }
 if resultDef==nil{t.Fatal("missing actual multi result definition")}
 for _,row:=range []struct{id *ast.Ident;copy string}{{binding.Names[0],b.object.Name()},{cellType,"int"},{resultDef,"y"}}{
  original:=row.id.Name;if len(original)!=len(row.copy){t.Fatal("different copied live declaration span")}
  row.id.Name=row.copy;check();row.id.Name=original;restore()
 }
 t.Log("EXACT_MULTI_CAPTURED_CELL_AND_RESULT_DECLARATION_RESTORED")
 // A same-width spelling change must not borrow the cached explicit
 // instantiated function reference or unchanged physical callee.
 indexed,ok:=ast.Unparen(b.carrier.transfer.source.Fun).(*ast.IndexExpr)
 if !ok{t.Fatal("actual captured-only explicit specialization")}
 typeID,ok:=ast.Unparen(indexed.Index).(*ast.Ident)
 if !ok||typeID.Name!="bool"{t.Fatal("actual captured-only bool specialization")}
 typeID.Name="byte";check();typeID.Name="bool";restore()
 t.Log("EXACT_CAPTURED_ONLY_LEXICAL_INITIALIZER_AND_TYPEARG_RESTORED")
 ops:=a.owner.Blocks[1].Instrs
 ai,az,bi,bz:=a.formation.index-4,a.transfer.index+1,b.formation.index-4,b.transfer.index+1
 if ai<0||az!=bi||bz>len(ops)||ai>=az||bi>=bz{t.Fatal("actual adjacent independent binding/transfer groups")}
 // Swap both complete physically independent groups without changing
 // their individual producers/consumers. Source order must still hold.
 copied:=append([]IRInstr(nil),ops[:ai]...)
 copied=append(copied,ops[bi:bz]...)
 copied=append(copied,ops[ai:az]...)
 copied=append(copied,ops[bz:]...)
 a.owner.Blocks[1].Instrs=copied;check();a.owner.Blocks[1].Instrs=ops;restore()
}

func TestTypedIRMultiCapturedInterfaceProductionParity(t *testing.T){
 for _,row:=range []struct{name,source,stderr string}{
  {"forward",typedIRMultiCapturedInterfaceForward,"17\ncaught false\ncaught true\nafter\n"},
  {"reverse",typedIRMultiCapturedInterfaceReverse,"caught true\n17\ncaught false\nafter\n"},
  {"folded",typedIRMultiCapturedInterfaceFolded,"before\n17\ncaught false\ncaught true\nafter\n"},
 }{t.Run(row.name,func(t *testing.T){
  module:="example.test/multi-captured-interface-"+row.name
  alias:="multi_captured_interface_"+row.name
  typedIRReadableNamingCurrentCLIParity(t,typedIRReadableNamingParityFixture{
   layout:"readable",canonicalRecover:true,
   source:map[string]string{"go.mod":"module "+module+"\n\ngo 1.26.3\n","main.go":row.source},
   aliases:map[string]string{module:alias},packages:map[string]string{"main.go":module},expectedExit:0,expectedStderr:row.stderr,
   verifySources:func(t *testing.T,readFile func(string,string)[]byte,plain,readable string){
    for _,dir:=range []string{plain,readable}{
     body:=readFile(dir,"src/go/main.rs")
     if bytes.Count(body,[]byte("crate::go_callable::Func::new(move"))!=2||
        bytes.Count(body,[]byte("crate::go_recover::recover_interface_assertion("))!=2||
        bytes.Count(body,[]byte("crate::go_recover::RecoveryLiteral::formed()"))!=1{t.Fatal("actual exact finite captured and deferred source roster")}
    }
   },
  })
 })}
}
