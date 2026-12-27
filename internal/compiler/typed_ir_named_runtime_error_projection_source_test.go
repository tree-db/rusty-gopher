package compiler

import(
 "crypto/sha1"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

func typedIRNamedRuntimeErrorProjectionCommand(t *testing.T,source string)(*IRProgram,*typedIRInterfacePlanner){
 t.Helper()
 p:=diagnosticCheckedCommand(t,source)
 p.StockProfile=&typedIRStockProfile{GoRoot:runtime.GOROOT(),GoVersion:"go1.26.3",GoOS:"linux",GoArch:"amd64",GoAMD64:"v1"}
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||q.stock!=stock||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("actual ordinary checked command",err)}
 return p,q
}

// Exact original private named runtime-error observation, direct
// recover slot, nonnil source branch, canonical-error assertion and
// sole Error call, then ordinary scalar continuation and potential
// checked fresh String guard. Actual runtime is a distinct later gate.
func TestTypedIRNamedRuntimeErrorProjectionSource(t *testing.T){
 raw,err:=os.ReadFile(filepath.Join("..","..","tooling/ci/testdata/ordinary-named-runtime-error-recovery-parity","main.go"))
 if err!=nil||len(raw)!=426||fmt.Sprintf("%x",sha1.Sum(append([]byte(fmt.Sprintf("blob %d\x00",len(raw))),raw...)))!="c58faa83ce8e8a8c8f3ae6e248b449ee0227d787"{
  t.Fatal("different planned original runtime-error observer command",err)
 }
 p,q:=typedIRNamedRuntimeErrorProjectionCommand(t,string(raw))
 var candidate *typedIRRecoverErrorProjection;var stage string
 for _,f:=range p.Functions{
  if f!=nil&&f.Decl!=nil&&f.Decl.Name.Name=="observe"{
   var ok bool
   candidate,ok=typedIRRecoverErrorProjectionCandidateObserved(p,q,f,func(detail string){stage=detail})
   if !ok||candidate==nil{
    typedIRNamedRuntimeErrorPhysicalDiagnostic(t,p,q,f)
    t.Fatalf("actual original named error projection source gate refused at %s",stage)
   }
  }
 }
 if candidate==nil{t.Fatal("actual original observer source frame absent")}
 actualTerm:=candidate.owner.Blocks[candidate.nilTest.block].Term
 nilBlock:=actualTerm.Targets[0]
 actualNil:=candidate.owner.Blocks[candidate.nilTest.block].Instrs[candidate.nilTest.index]
 if actualNil.Token==token.NEQ{nilBlock=actualTerm.Targets[1]}
 structural,ok:=typedIRRecoverProjectionReach(candidate.owner,nilBlock,0,0,nil)
 if !ok{t.Fatal("actual structural nil-side CFG unavailable")}
 t.Logf("actual original nil edge structural reach to assertion: %t; exact checked no-return source projection admitted",structural[candidate.assertion.block])
 var wholeStage string
 plan:=prepareTypedIRRecoverObserved(p,q,func(detail string){wholeStage=detail})
 if plan==nil||len(plan.errorProjections)!=1||len(plan.errorProjectionSites)!=2||len(plan.named)!=1||
    len(plan.namedRegistrations)!=1||len(plan.recoverCalls)!=1||len(plan.divisions)!=1||len(plan.panicCalls)!=2||
    len(plan.literals)!=0||len(plan.nilCalls)!=0{
  typedIRNamedRuntimeErrorPhysicalDiagnostic(t,p,q,candidate.owner)
  t.Fatalf("actual whole named registration/runtime-owner plan missing after exact source projection succeeded: %s",wholeStage)
 }
 var owner *IRFunction;var proof *typedIRRecoverErrorProjection
 for f,r:=range plan.errorProjections{owner,proof=f,r}
 if owner==nil||proof==nil||owner.Decl==nil||owner.Decl.Name.Name!="observe"||proof.owner!=owner||
    plan.errorProjectionSites[proof.assertion]!=proof||plan.errorProjectionSites[proof.errorCall]!=proof||
    proof.recoveryValue==0||proof.errorValue==0||proof.messageValue==0{t.Fatal("actual original error assertion custody differs")}
 var register,divide typedIRRecoverSite
 for site,target:=range plan.namedRegistrations{
  if target!=owner||site.owner==nil||site.owner.Decl==nil||site.owner.Decl.Name.Name!="trap"{t.Fatal("actual original named recovery registration differs")}
  register=site
 }
 for site,op:=range plan.divisions{
  if site.owner==nil||site.owner.Decl==nil||site.owner.Decl.Name.Name!="quotient"||op.Token!=token.QUO||
     !typedIRRecoverIntegerDivision(p,site,op){t.Fatal("actual independently checked transitive runtime-error source differs")}
  divide=site
 }
 if register.owner==nil||divide.owner==nil||register.owner==divide.owner{t.Fatal("runtime-error class was not proven through distinct actual ordinary frames")}
 for site:=range plan.panicCalls{
  if site.owner!=owner||!typedIRRecoverDominates(owner,proof.recovery,site){t.Fatal("actual fresh assertion guard did not follow direct recovery")}
 }
 // Exact checked role-specific emission; ordinary interface dispatch
 // must not fabricate a general Go boxed runtime payload.
 for site,needle:=range map[typedIRRecoverSite]string{proof.assertion:".assert_error()",proof.errorCall:".error_text()"}{
  e:=irRustEmitter{p:p,fn:owner,interfaces:q,recoverPlan:plan,block:site.block,instructionIndex:site.index}
  op:=owner.Blocks[site.block].Instrs[site.index]
  code,handled,err:=e.recoverInstruction(op)
  if err!=nil||!handled||!strings.Contains(code,needle){t.Fatal("actual exact private projection emission missing",site,err)}
  changed:=typedIRRecoverCopiedInstruction(op);changed.Span.Start++
  if _,handled,err=e.recoverInstruction(changed);!handled||err==nil{t.Fatal("different physical projection site accepted")}
 }
 // Verifier-valid adverse controls independently challenge the
 // checked source guard polarity, actual selected edge, and the
 // immutable observation sample. Restore all actual original rows.
 test:=&owner.Blocks[proof.nilTest.block].Instrs[proof.nilTest.index]
 term:=&owner.Blocks[proof.nilTest.block].Term
 restoreCheck:=func(){
  t.Helper();if err:=verifyTypedIR(p);err!=nil||prepareTypedIRRecover(p,q)==nil{t.Fatal("actual restored projection admission differs",err)}
 }
 savedToken:=test.Token
 if savedToken==token.EQL{test.Token=token.NEQ}else if savedToken==token.NEQ{test.Token=token.EQL}else{t.Fatal("actual original nil test operation differs")}
 if err=verifyTypedIR(p);err!=nil{t.Fatal("nil-test polarity substitution should remain verifier-valid",err)}
 if prepareTypedIRRecover(p,q)!=nil{t.Fatal("same typed opposite nil test acquired original source guard")}
 test.Token=savedToken;restoreCheck()
 term.Targets[0],term.Targets[1]=term.Targets[1],term.Targets[0]
 if err=verifyTypedIR(p);err!=nil{t.Fatal("nil branch target substitution should remain verifier-valid",err)}
 if prepareTypedIRRecover(p,q)!=nil{t.Fatal("nil branch acquired nonnil error assertion authority")}
 term.Targets[0],term.Targets[1]=term.Targets[1],term.Targets[0];restoreCheck()
 assertion:=&owner.Blocks[proof.assertion.block].Instrs[proof.assertion.index]
 original:=assertion.Inputs[0]
 if original==proof.recoveryValue{t.Fatal("actual original stored sample not distinct from recovery result")}
 assertion.Inputs[0]=proof.recoveryValue
 if err=verifyTypedIR(p);err!=nil{t.Fatal("same-type dominating observation SSA substitution should remain verifier-valid",err)}
 if prepareTypedIRRecover(p,q)!=nil{t.Fatal("wrong same-type SSA borrowed checked local observation source")}
 assertion.Inputs[0]=original;restoreCheck()
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual whole original named runtime-error source emission refused",err)}
 generated:=string(p.Compiler.files["src/go/program.rs"])
 if !strings.Contains(generated,"crate::go_recover::RecoveryError")||!strings.Contains(generated,".assert_error()")||
    !strings.Contains(generated,".error_text()")||!strings.Contains(generated,"observe_recovery(go_recovery)")||
    !strings.Contains(generated,"recover_integer_divide_by_zero()")||!strings.Contains(generated,"recover_string_panic(")||
    string(p.Compiler.files["src/go_recover.rs"])!=typedIRRecoverRuntime{t.Fatal("actual source-only recovery carrier/callback/continuation output differs")}
}

func TestTypedIRNamedRuntimeErrorProjectionAdjacentRefusals(t *testing.T){
 const source=`package main
var observations int
func observe(want string){
 v:=recover()
 if v==nil{panic("missing runtime panic")}
 got:=v.(error).Error()
 if got!=want{panic("want: "+want+"; have: "+got)}
 observations++
 println(got)
}
func quotient(a,b int){println(a/b)}
func trap(a,b int,want string){defer observe(want);quotient(a,b)}
func main(){trap(12,0,"runtime error: integer divide by zero");println("continued",observations)}
`
 rows:=[]struct{name,changed string}{
  {"same-text-explicit-string-payload",strings.Replace(source,"quotient(a,b)}","panic(\"runtime error: integer divide by zero\")}",1)},
  {"multiple-deferred-owners",strings.Replace(source,"func trap(a,b int,want string){defer observe(want);","func nop(){}\nfunc trap(a,b int,want string){defer nop();defer observe(want);",1)},
  {"nil-side-assertion",strings.Replace(source,"if v==nil{","if v!=nil{",1)},
  {"unproved-guard",strings.Replace(source," if v==nil{panic(\"missing runtime panic\")}\n","",1)},
  {"own-panic-before-recover",strings.Replace(source," v:=recover()"," if want==\"\"{panic(\"early\")}\n v:=recover()",1)},
  {"different-error-interface",strings.Replace(strings.Replace(source,"var observations int","type Other interface{Error()string}\nvar observations int",1),"v.(error).Error()","v.(Other).Error()",1)},
  {"ordinary-source-reference",strings.Replace(source,"func main(){","func main(){observe(\"ordinary\");",1)},
  {"observation-local-alias",strings.Replace(strings.Replace(source," v:=recover()"," v:=recover();alias:=v",1),"got:=v.(error).Error()","got:=alias.(error).Error()",1)},
 }
 for _,row:=range rows{t.Run(row.name,func(t *testing.T){
  if row.changed==source{t.Fatal("distinct legal adverse source missing")}
  p,q:=typedIRNamedRuntimeErrorProjectionCommand(t,row.changed)
  if prepareTypedIRRecover(p,q)!=nil{t.Fatal("unsupported adjacent named runtime-error observation acquired permission")}
 })}
}


// Measure actual neutral checked source and physical rows on a
// candidate/whole-plan refusal. This is test-only diagnosis, never
// source or emission authority. Report complete relevant frame data
// before changing any conservative proof on a later forward revision.
func typedIRNamedRuntimeErrorPhysicalDiagnostic(t *testing.T,p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction){
 t.Helper()
 if p==nil||f==nil{return}
 tt:=func(id IRTypeID)string{
  if id==0||int(id)>=len(p.Types)||p.Types[id].Go==nil{return "<none>"}
  actual:=p.Types[id].Go
  return fmt.Sprintf("%d:%s [any=%t,bool=%t,untyped-bool=%t,error=%t]",id,types.TypeString(actual,nil),
   typedIRRecoveryObservationType(actual),types.Identical(actual,types.Typ[types.Bool]),types.Identical(actual,types.Typ[types.UntypedBool]),
   types.Identical(actual,types.Universe.Lookup("error").Type()))
 }
 vs:=func(owner *IRFunction,ids []IRValueID)[]string{
  out:=[]string{}
  for _,id:=range ids{if id==0||int(id)>=len(owner.Values){out=append(out,fmt.Sprintf("%d:invalid",id));continue}
   out=append(out,fmt.Sprintf("%d=%s",id,tt(owner.Values[id].Type)))
  }
  return out
 }
 symbol:=func(id IRSymbolID)string{
  if id==0||int(id)>=len(p.Symbols){return "<none>"}
  row:=p.Symbols[id];obj:="<nil object>"
  if row.Object!=nil{obj=row.Object.Name();if row.Object.Type()!=nil{obj+=":"+types.TypeString(row.Object.Type(),nil)}}
  return fmt.Sprintf("%d:%s %s %s",id,row.Name,tt(row.Type),obj)
 }
 names:=map[IROp]string{IRDeclare:"declare",IRStore:"store",IRLoad:"load",IRZero:"zero",IRConst:"const",IRIsNil:"is_nil",
  IRCall:"call",IRCallInterface:"call_interface",IRTypeAssert:"type_assert",IRConvert:"convert",IRBox:"box",IRBinary:"binary",IRDefer:"defer"}
 t.Logf("RECOVER_PROJECTION_PHYSICAL original frame=%s symbol=%s entry=%d locals=%v params=%v",f.Decl.Name.Name,symbol(f.Symbol),f.Entry,f.Locals,f.Params)
 for _,id:=range f.Locals{t.Logf("RECOVER_PROJECTION_LOCAL %s",symbol(id))}
 for _,block:=range f.Blocks[1:]{
  for j,op:=range block.Instrs{
   t.Logf("RECOVER_PROJECTION_ROW b%d/%d op=%s(%v) type=%s sym=%s callee=%d instance=%d receiver=%v token=%s inputs=%v results=%v places=%v source=%+v",
    block.ID,j,names[op.Op],op.Op,tt(op.Type),symbol(op.Symbol),op.Callee,op.Instance,op.Receiver,op.Token,vs(f,op.Inputs),vs(f,op.Results),op.Places,op.Span)
  }
  t.Logf("RECOVER_PROJECTION_TERM b%d kind=%v inputs=%v targets=%v source=%+v",block.ID,block.Term.Kind,vs(f,block.Term.Inputs),block.Term.Targets,block.Term.Span)
 }
 for _,pl:=range f.Places[1:]{
  t.Logf("RECOVER_PROJECTION_PLACE id=%d kind=%v sym=%s type=%s parent=%d base=%d index=%d field=%v source=%+v",
   pl.ID,pl.Kind,symbol(pl.Symbol),tt(pl.Type),pl.Parent,pl.Base,pl.Index,pl.Field,pl.Span)
 }
 pkg:=p.SourcePackage(f.Package)
 if pkg!=nil&&pkg.Info!=nil&&f.Body!=nil{
  typeText:=func(t types.Type)string{if t==nil{return "<nil>"};return fmt.Sprintf("%s [any=%t,bool=%t,untyped-bool=%t,error=%t]",types.TypeString(t,nil),
   typedIRRecoveryObservationType(t),types.Identical(t,types.Typ[types.Bool]),types.Identical(t,types.Typ[types.UntypedBool]),types.Identical(t,types.Universe.Lookup("error").Type()))}
  ast.Inspect(f.Body,func(n ast.Node)bool{
   switch x:=n.(type){
   case *ast.IfStmt:
    t.Logf("RECOVER_PROJECTION_CHECKED_IF span=%+v cond=%+v cond_type=%s cond_ast=%T",p.SpanNode(x),p.SpanNode(x.Cond),typeText(pkg.Info.TypeOf(x.Cond)),x.Cond)
   case *ast.AssignStmt:
    t.Logf("RECOVER_PROJECTION_CHECKED_BIND span=%+v token=%s",p.SpanNode(x),x.Tok)
    for _,e:=range append(append([]ast.Expr(nil),x.Lhs...),x.Rhs...){t.Logf("RECOVER_PROJECTION_CHECKED_OPERAND span=%+v node=%T type=%s",p.SpanNode(e),e,typeText(pkg.Info.TypeOf(e)))}
   case *ast.CallExpr:
    if sel,ok:=ast.Unparen(x.Fun).(*ast.SelectorExpr);ok{
     selection:=pkg.Info.Selections[sel]
     if selection!=nil{t.Logf("RECOVER_PROJECTION_CHECKED_SELECTION span=%+v recv=%s method=%s",p.SpanNode(sel),typeText(selection.Recv()),selection.Obj())}
     ref,ok:=q.familyBindings.Graph.Resolve(f.Instance,sel)
     if ok{signature:="<nil>";if ref.Signature!=nil{signature=typeText(ref.Signature)};t.Logf("RECOVER_PROJECTION_CHECKED_CALLABLE kind=%v dynamic=%t origin=%v signature=%s",ref.Kind,ref.DynamicInterface,ref.Origin,signature)}
    }
   }
   return true
  })
 }
 for _,owner:=range p.Functions{
  if owner==nil||owner==f||owner.Decl==nil{continue}
  for _,block:=range owner.Blocks[1:]{for j,op:=range block.Instrs{
   if op.Op==IRDefer||op.Op==IRCall||op.Op==IRBinary&&op.Token==token.QUO{
    site:=typedIRRecoverSite{owner,block.ID,j}
    t.Logf("RECOVER_PROJECTION_OWNER frame=%s b%d/%d op=%s(%v) sym=%s inputs=%v results=%v source=%+v exact_divide=%t",
     owner.Decl.Name.Name,block.ID,j,names[op.Op],op.Op,symbol(op.Symbol),vs(owner,op.Inputs),vs(owner,op.Results),op.Span,
     op.Op==IRBinary&&op.Token==token.QUO&&typedIRRecoverIntegerDivision(p,site,op))
   }
  }}
 }
}
