package compiler

import (
 _ "embed"
 "crypto/sha256"
 "encoding/json"
 "fmt"
 "go/types"
 "reflect"
 "strings"
)

//go:embed runtime/go_typed_flag_bool.rs
var typedIRFlagBoolRuntime []byte
const typedIRFlagBoolRuntimeSHA="b9eb3cc2450f832380cc6df3851d39e60b958a56fec6fffd56d45a42bd38fb20"

type typedIRFlagBoolProvider struct{
 transaction *preparedTypedIRStock
 plan *typedIRFlagBoolSourcePlan
 generic *flagCommandSourcePlan // mutually exclusive exact private generic flag nomination
 boundary *typedIRFlagStartupBoundary
 effects *typedIRFlagWritableEffects
 ready bool
}

func prepareTypedIRFlagBoolProvider(s *preparedTypedIRStock)(*typedIRFlagBoolProvider,error){
 if s==nil||s.program==nil||s.bindings==nil{return nil,nil}
 p:=s.program
 // The actual common eager original source receipt supplies only
 // provenance. Select the exact generic flag path with private process
 // backing and, where separately proved, the inherited stream role.
 original,expected,genericCandidate,err:=typedIRFlagGenericOriginalFor(s)
 if err!=nil{return nil,err}
 if genericCandidate{return prepareTypedIRGenericFlagProvider(s,original,expected)}
 // This is never a package-wide flag import grant. Unrelated profiles
 // or dormant/indirect flag imports retain the preexisting refusal.
 if !typedIRFlagBoolProfile(p,s.bindings){return nil,nil}
 f:=p.Function(p.Entry);src:=p.SourcePackage(f.Package)
 if src==nil||src.Type==nil{return nil,nil}
 var flag,os *types.Package
 for _,dep:=range src.Type.Imports(){if dep!=nil{switch dep.Path(){case "flag":flag=dep;case "os":os=dep}}}
 if flag==nil||os==nil||!typedIRProcessArgsDemand(p,os){return nil,nil}
 plan,err:=prepareTypedIRFlagBoolSourcePlan(p,s.bindings)
 if err!=nil{return nil,nil} // no new authority; existing Args observer veto remains
 if plan==nil||plan.canonical!=flag||plan.os!=os{return nil,fmt.Errorf("different actual ordinary flag source nomination")}
 boundary,err:=prepareTypedIRFlagStartupBoundary(plan)
 if err!=nil{return nil,err}
 effects,err:=prepareTypedIRFlagWritableEffects(plan)
 if err!=nil{return nil,err}
 if boundary==nil||effects==nil{return nil,fmt.Errorf("missing actual flag startup or writable stream effect receipt")}
 return &typedIRFlagBoolProvider{transaction:s,plan:plan,boundary:boundary,effects:effects},nil
}
func(r *typedIRFlagBoolProvider) candidate(s *preparedTypedIRStock)bool{
 if r!=nil&&r.generic!=nil{return r.genericCandidate(s)}
 return r!=nil&&s!=nil&&s.flagBool==r&&r.transaction==s&&r.plan!=nil&&r.plan.p==s.program&&
  r.plan.b==s.bindings&&s.profile==s.program.StockProfile&&r.boundary!=nil&&r.boundary.nomination==r.plan&&r.effects!=nil
}

// The only additional os.Args stock observer allowance. This is used
// during actual process Args preparation, before a final stock owner is
// published. It is tied to the checked flag source/IR+startup+effect
// candidate, not to a package-name carveout. The later final transaction
// must contain exactly the same provider/action before emission.
func(r *typedIRFlagBoolProvider) observer(s *preparedTypedIRStock,path,name string,raw []byte)([4][2]int,bool,error){
 if r!=nil&&r.generic!=nil{return r.genericObserver(s,path,name,raw)}
 var none [4][2]int
 if path!="flag"||name!="flag.go"||r==nil{return none,false,nil}
 if !r.candidate(s)||len(raw)!=40845||fmt.Sprintf("%x",sha256.Sum256(raw))!=typedIRFlagBoolStockDigest||
  r.plan.stock.osArgs!=typedIRProcessArgsVariable(r.plan.os){
  return none,false,fmt.Errorf("different actual flag.Args stock observer candidate")
 }
 if err:=r.plan.revalidate();err!=nil{return none,false,err}
 if err:=r.effects.revalidate(r.plan);err!=nil{return none,false,err}
 return r.plan.stock.observerOffsets,true,nil
}

func(r *typedIRFlagBoolProvider) finalize(s *preparedTypedIRStock)error{
 if r!=nil&&r.generic!=nil{return r.finalizeGeneric(s)}
 if !r.candidate(s)||r.ready||!s.matches(s.program,s.owner)||
  s.processExit==nil||s.processExit.args==nil||s.processExit.args.flagObserver!=r||
  s.processExit.args.variable!=r.plan.stock.osArgs{return fmt.Errorf("missing actual shared Args/flag transaction")}
 if err:=r.boundary.rejoinExistingOwners(s);err!=nil{return err}
 if err:=r.effects.revalidateFinal(s,r.plan);err!=nil{return err}
 source:=r.plan.registration.source.Type
 if s.owner.standardUses[source][r.plan.canonical]{return fmt.Errorf("flag source acquired prior standard import ownership")}
 for _,site:=range []typedIRFlagBoolSite{r.plan.registration,r.plan.parse}{
  if err:=s.owner.recordStandardUse(r.plan.entry.Package,site.instruction.Symbol);err!=nil{
   delete(s.owner.standardUses[source],r.plan.canonical);return err
  }
 }
 r.ready=true
 if err:=r.revalidate();err!=nil{
  r.ready=false;delete(s.owner.standardUses[source],r.plan.canonical);return err
 }
 return nil
}

func(r *typedIRFlagBoolProvider) finalOwner(s *preparedTypedIRStock)bool{
 if r!=nil&&r.generic!=nil{return r.genericFinalOwner(s)}
 return r.candidate(s)&&r.ready&&s.matches(s.program,s.owner)&&s.processExit!=nil&&
  s.processExit.args!=nil&&s.processExit.args.transaction==s&&s.processExit.args.flagObserver==r&&
  s.processExit.args.variable==r.plan.stock.osArgs&&s.processExit.args.classes!=""&&
  s.owner.standardUses[r.plan.registration.source.Type][r.plan.canonical]
}
func(r *typedIRFlagBoolProvider) owns(source,dep *types.Package)bool{
 if r!=nil&&r.generic!=nil{return r.genericOwns(source,dep)}
 return r!=nil&&r.finalOwner(r.transaction)&&source==r.plan.registration.source.Type&&dep==r.plan.canonical
}
func(r *typedIRFlagBoolProvider) revalidate()error{
 if r!=nil&&r.generic!=nil{return r.revalidateGeneric()}
 if r==nil||!r.finalOwner(r.transaction){return fmt.Errorf("different final ordinary flag startup owner")}
 s:=r.transaction
 if err:=r.plan.revalidate();err!=nil{return err}
 if err:=r.effects.revalidateFinal(s,r.plan);err!=nil{return err}
 if err:=r.boundary.revalidateExistingOwners(s,r);err!=nil{return err}
 // Re-run the actual process Args source scan including this exact
 // candidate, preserving every other stock/source observation veto.
 if err:=s.processExit.revalidate(s);err!=nil{return err}
 return nil
}
func(r *typedIRFlagBoolProvider) startupOwner(p *IRProgram,q *typedIRInterfacePlanner)(*types.Package,error){
 if r==nil||!r.finalOwner(r.transaction)||r.transaction.program!=p||r.transaction.owner!=q{
  return nil,fmt.Errorf("different actual ordinary flag startup owner")
 }
 if r.generic!=nil{return r.generic.canonical,nil}
 return r.plan.canonical,nil
}
func(r *typedIRFlagBoolProvider) dueFor(id IRPackageID)bool{
 return r!=nil&&r.ready&&id!=0&&r.boundary!=nil&&id==r.boundary.owner
}
func(r *typedIRFlagBoolProvider) startupCode(e irRustEmitter)(string,error){
 if r==nil||!r.finalOwner(r.transaction)||e.p!=r.transaction.program||e.interfaces!=r.transaction.owner{
  return "",fmt.Errorf("different actual ordinary flag startup emitter")
 }
 // Force the existing actual shared process argument descriptor at
 // the real earlier action, before this dependent local initializer.
 // Later ordinary loads and Parse/Usage sample the SAME backing.
 return fmt.Sprintf("    crate::go_typed_flag_bool::initialize_flag_command(&crate::go_process_args::process_args(&[%s]));\n",
  r.transaction.processExit.args.classes),nil
}

func(r *typedIRFlagBoolProvider) instruction(e irRustEmitter,i IRInstr)(string,bool,error){
 if r!=nil&&r.generic!=nil{return r.genericInstruction(e,i)}
 if r==nil||r.plan==nil||e.p==nil||i.Symbol==0||int(i.Symbol)>=len(e.p.Symbols){return "",false,nil}
 obj:=e.p.Symbols[i.Symbol].Object
 if obj==nil||obj.Pkg()!=r.plan.canonical{return "",false,nil}
 bad:=func()(string,bool,error){return "",true,irUnsupported(i.Span,"different actual prepared ordinary flag.Bool/Parse operation")}
 if !r.finalOwner(r.transaction)||e.p!=r.transaction.program||e.interfaces!=r.transaction.owner||e.fn!=r.plan.entry{return bad()}
 var site typedIRFlagBoolSite
 switch obj{case r.plan.boolDecl:site=r.plan.registration;case r.plan.parseDecl:site=r.plan.parse;default:return bad()}
 if site.call==nil||site.block!=e.block||site.index!=e.instructionIndex||!reflect.DeepEqual(site.instruction,i){return bad()}
 if obj==r.plan.boolDecl{
  return fmt.Sprintf("%s = crate::go_typed_flag_bool::flag_bool(%s.clone(), %s, %s.clone());\n",
   e.value(i.Results[0]),e.value(i.Inputs[0]),e.value(i.Inputs[1]),e.value(i.Inputs[2])),true,nil
 }
 // Explicit ordinary writable stderr contract only: real inherited
 // stream, one callback per original logical fmt call, no custom
 // Writer/callback/returned count, no closed pipe signal claim.
 // ExitOnError uses the existing independently authenticated direct
 // process exit boundary (flush then terminate, no user defers).
 return typedIRFlagParseCode(r.transaction.processExit.args.classes),true,nil
}

func(r *typedIRFlagBoolProvider) appendAssets(s *preparedTypedIRStock,root *strings.Builder,out map[string][]byte)error{
 if r!=nil&&r.generic!=nil{return r.appendGenericAssets(s,root,out)}
 if !r.finalOwner(s)||root==nil||out==nil{return fmt.Errorf("different actual ordinary flag asset owner")}
 if err:=r.revalidate();err!=nil{return err}
 if fmt.Sprintf("%x",sha256.Sum256(typedIRFlagBoolRuntime))!=typedIRFlagBoolRuntimeSHA{return fmt.Errorf("different actual typed flag runtime asset")}
 if len(out["src/go_process_args.rs"])==0||len(out["src/go_fmt_scalar.rs"])==0{return fmt.Errorf("missing actual shared Args/formatter runtime asset")}
 const path="src/go_typed_flag_bool.rs"
 const receipt="go2rust-stock-flag-bool.json"
 if _,ok:=out[path];ok{return fmt.Errorf("duplicate actual flag runtime module")}
 if _,ok:=out[receipt];ok{return fmt.Errorf("duplicate actual flag stock receipt")}
 // Private errors never escape as canonical Go error interface
 // values. This receipt describes only the bounded writable stream
 // profile, not general File/Writer or closed-pipe signal semantics.
 data:=map[string]any{
  "schema":"go2rust-stock-flag-bool/v1","profile":"ordinary-linux-amd64-v1-go1.26.3-writable-process-streams",
  "source_sha256":typedIRFlagBoolStockDigest,"runtime_sha256":typedIRFlagBoolRuntimeSHA,
  "stock":"flag","startup":"actual_command_line_before_entry_source_init","due_source":r.plan.registration.source.Type.Path(),
  "source_observer_offsets":r.plan.stock.observerOffsets,"source_initializer_names":r.plan.stock.initNames,
  "shared_args_proof":s.processExit.args.proof,"stock_dependency_delta":r.boundary.delta,
  "writable_stream_source_census":r.effects.streamCensus,"process_exit_source_proof":s.processExit.sourceProof,
  "startup_action_order":[]string{"iter","flag"},"iter_due_source_ids":r.boundary.priorIterDue,
  "registration_symbol":r.plan.registration.instruction.Symbol,"registration_result":r.plan.registration.instruction.Results[0],
  "result_slot":r.plan.slot,"registration_span":r.plan.registration.instruction.Span,
  "parse_symbol":r.plan.parse.instruction.Symbol,"parse_span":r.plan.parse.instruction.Span,
  "operations":[]string{"flag.Bool(string,bool,string)*bool","flag.Parse()"},
  "writable_stdout_stderr_only":true,"closed_pipe_signal_parity":false,"go_error_allocation_parity":false,
 }
 if relative:=r.boundary.redundant;relative!=nil{
  data["redundant_source_startup_edge"]=map[string]any{"source":relative.edge.source.Path(),"stock":"strconv","via":"fmt",
   "active":relative.active.Path(),"relative_stock_closure_count":relative.closureCount,
   "dormant_source_call_emitted":false,"stock_action_added":false}
 }
 if dormant:=r.boundary.dormantFmt;dormant!=nil{
  data["dormant_source_startup_edge"]=map[string]any{"source":dormant.source.edge.source.Path(),"stock":"fmt",
   "active":dormant.effects.active.Path(),"original_stock_closure_count":len(dormant.effects.earlierClosure),
   "source_import_retained":true,"dormant_source_call_emitted":false,"stock_action_added":false}
 }
 raw,err:=json.Marshal(data)
 if err!=nil{return err}
 out[receipt]=append(raw,'\n')
 out[path]=append([]byte(nil),typedIRFlagBoolRuntime...)
 root.WriteString("mod go_typed_flag_bool;\n")
 return nil
}
