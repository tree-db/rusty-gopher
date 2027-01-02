package compiler

// Unsealed predecessor-gated source-only qualification. The global
// source/module are EXACT independently native-measured bytes. The local
// no-Args case is a separate source-only witness, not a native oracle.
import(
 "bytes"
 "encoding/json"
 "fmt"
 "go/constant"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)
const typedIRGenericFlagMeasuredMain="package main\n\nimport (\n\t\"flag\"\n\t\"fmt\"\n)\n\nvar greeting = flag.String(\"g\", \"Hello\", \"Greet with `greeting`\")\nvar reverse = flag.Bool(\"r\", false, \"reverse\")\n\nfunc main() {\n\tflag.Parse()\n\targs := flag.Args()\n\tretained := flag.Args()\n\tfmt.Printf(\"value=%q reverse=%t len=%d cap=%d\\n\", *greeting, *reverse, len(args), cap(args))\n\tfor _, arg := range args {\n\t\tfmt.Printf(\"arg=%q\\n\", arg)\n\t}\n\tif len(args) > 0 {\n\t\targs[0] = \"changed\"\n\t\tfmt.Printf(\"alias=%q\\n\", retained[0])\n\t}\n}\n"
const typedIRGenericFlagMeasuredModule="module example.test/flag_matrix\n\ngo 1.26.3\n"
const typedIRGenericFlagLocalNoArgs=`package main
import ("flag";"fmt")
func main(){
 greeting:=flag.String("g","Hello","greeting")
 reverse:=flag.Bool("r",false,"reverse")
 flag.Parse()
 fmt.Printf("%s %t\n",*greeting,*reverse)
}
`

func typedIRGenericFlagProofControls(t *testing.T,p *IRProgram,q *typedIRInterfacePlanner,s *preparedTypedIRStock){
 t.Helper()
 owner:=s.flagBool;g:=owner.generic
 reject:=func(label string,alter func()func()){
  t.Helper()
  undo:=alter();err:=owner.revalidate();undo()
  if err==nil||owner.revalidate()!=nil{t.Fatal("different exact generic flag copied proof refusal/restoration: "+label,err)}
 }
 reject("stale registration receipt",func()func(){old:=g.registrations[0].site.instruction.Instance;g.registrations[0].site.instruction.Instance=0;return func(){g.registrations[0].site.instruction.Instance=old}})
 r:=g.registrations[0];f:=r.site.frame
 // Preserve actual typed graph geometry while changing only the
 // sampled registration name; the common source owner must refuse.
 id:=r.site.instruction.Inputs[0]
 var sample *IRInstr
 for _,block:=range f.Blocks[1:]{for j:=range block.Instrs{
  i:=&block.Instrs[j]
  if len(i.Results)==1&&i.Results[0]==id&&i.Op==IRConvert&&len(i.Inputs)==1{id=i.Inputs[0]}
 }}
 for _,block:=range f.Blocks[1:]{for j:=range block.Instrs{
  i:=&block.Instrs[j];if len(i.Results)==1&&i.Results[0]==id&&i.Op==IRConst{if sample!=nil{t.Fatal("duplicate actual flag registration constant")};sample=i}
 }}
 if sample==nil||sample.Constant==nil||sample.Constant.Kind()!=constant.String||constant.StringVal(sample.Constant)!=r.name{t.Fatal("missing actual generic flag sampled name")}
 reject("actual sampled name differs from original checked source",func()func(){old:=sample.Constant;sample.Constant=constant.MakeString("other");return func(){sample.Constant=old}})
 if r.initial!=nil{
  ordinal:=r.ordinal;row:=&p.Packages[g.entry.Package]
  if ordinal<0||ordinal>=len(row.InitOrder)||row.InitOrder[ordinal]!=r.initial||g.source.Info.InitOrder[ordinal]!=r.initial{t.Fatal("different actual global flag initializer owner")}
  reject("copied coordinated current checker/IR initializer row",func()func(){
   actual:=r.initial;copy:=*actual
   copy.Lhs=append([]*types.Var(nil),actual.Lhs...)
   row.InitOrder[ordinal]=&copy;g.source.Info.InitOrder[ordinal]=&copy
   return func(){row.InitOrder[ordinal]=actual;g.source.Info.InitOrder[ordinal]=actual}
  })
 }
 reject("private backing lost exact flag source receipt",func()func(){old:=s.processExit.args.internalFlag;s.processExit.args.internalFlag=nil;return func(){s.processExit.args.internalFlag=old}})
 reject("private Parse effect copied as direct user Exit",func()func(){s.processExit.exit=true;return func(){s.processExit.exit=false}})
 reject("private backing lost exact provisional flag observer",func()func(){old:=s.processExit.args.flagObserver;s.processExit.args.flagObserver=nil;return func(){s.processExit.args.flagObserver=old}})
 owner.ready=false
 owned:=q.ownsStandardImport(g.source.Type,g.canonical)
 _,actionErr:=owner.startupCode(irRustEmitter{p:p,interfaces:q})
 owner.ready=true
 if owned||actionErr==nil||owner.revalidate()!=nil{t.Fatal("generic flag import/action without actual ready transaction")}
}

func TestTypedIRGenericFlagCommandSource(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 for _,fixture:=range []struct{name,body,module string;global bool;args int}{
  {"measured-global",typedIRGenericFlagMeasuredMain,typedIRGenericFlagMeasuredModule,true,2},
  {"local-no-args",typedIRGenericFlagLocalNoArgs,"module example.test/local_flag_no_args\n\ngo 1.26.3\n",false,0},
 }{t.Run(fixture.name,func(t *testing.T){
  for _,readable:=range []bool{false,true}{
   layout:="default";if readable{layout="readable"}
   t.Run(layout,func(t *testing.T){
    dir:=t.TempDir()
    if err:=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte(fixture.module),0600);err!=nil{t.Fatal(err)}
    if err:=os.WriteFile(filepath.Join(dir,"main.go"),[]byte(fixture.body),0600);err!=nil{t.Fatal(err)}
    before:=typedIRFlagOrdinaryTree(t,dir)
    p,err:=loadTypedIR(dir,".","omit");if err!=nil{t.Fatal(err)}
    p.Compiler.typedIRReadableLocals=readable;p.Compiler.typedIRReadableModules=readable
    q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
    if err!=nil||q==nil||s==nil||s.flagBool==nil||s.flagBool.generic==nil||s.processExit==nil{t.Fatal("missing actual generic flag source/IR/provider",err)}
    owner:=s.flagBool;g:=owner.generic
    if !owner.genericFinalOwner(s)||owner.revalidate()!=nil||len(g.registrations)!=2||len(g.args)!=fixture.args||
      s.processExit.exit||s.processExit.streams!=nil||s.processExit.internalFlag!=g||s.processExit.args==nil||
      s.processExit.args.internalFlag!=g||len(s.processExit.args.source)!=0||len(s.processExit.args.physical)!=0||
      !q.ownsStandardImport(g.source.Type,g.canonical)||q.ownsStandardImport(g.source.Type,g.os){t.Fatal("different exact private generic flag process backing authority")}
    for _,reg:=range g.registrations{
     if (reg.initial!=nil)!=fixture.global||reg.site.frame==nil||reg.storeIndex<=reg.site.index||reg.slot==0{t.Fatal("different actual flag registration storage/frame")}
    }
    actions:=s.initializationActions()
    if len(actions)!=2||actions[0]!=s.iterStartup||actions[1]!=owner||!owner.dueFor(g.entry.Package){t.Fatal("different actual existing iter then generic flag action")}
    typedIRGenericFlagProofControls(t,p,q,s)
    // The emitter installs and then clears its readable module plan. Keep
    // an independent pure alias plan for the actual source-owned InitOwner
    // before emission, rather than recomputing a default symbol afterward.
    var initModule,initSource,initSymbol,entrySymbol string
    if fixture.global{
     initID:=p.Packages[g.entry.Package].InitFunction;initFn:=p.Function(initID)
     if initID==0||initFn==nil||!initFn.InitOwner||initFn.Package!=g.entry.Package||initFn.File==0{t.Fatal("missing actual checked source initializer owner")}
     e:=irRustEmitter{p:p,interfaces:q}
     initModule=e.packageName(g.entry.Package);initSource=fmt.Sprintf("source_%d",initFn.File)
     initSymbol=e.unqualified(initID);entrySymbol=e.unqualified(p.Entry)
     if readable{
      plan,e2:=planTypedIRReadableModules(p,q.familyBindings,nil,nil)
      if e2!=nil||plan==nil||plan.program!=p||plan.bindings!=q.familyBindings||plan.packages[g.entry.Package]==""||plan.files[initFn.File]==""||plan.packages[g.entry.Package]==initModule{t.Fatal("missing independent actual readable initializer alias plan",e2)}
      initModule,initSource=plan.packages[g.entry.Package],plan.files[initFn.File]
     }
    }
    if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual generic flag ordinary source emission",err)}
    out:=p.Compiler.files
    if !bytes.Equal(out["src/go_typed_flag_bool.rs"],typedIRFlagBoolRuntime)||len(out["src/go_process_args.rs"])==0||
      len(out["go2rust-stock-flag-bool.json"])!=0{t.Fatal("different actual single generic flag runtime/legacy asset")}
    var receipt struct{Schema string;Operations []struct{Operation string};Private bool `json:"private_process_backing_only"`;Direct bool `json:"direct_user_os_owner"`}
    if err=json.Unmarshal(out["go2rust-stock-flag-command.json"],&receipt);err!=nil||receipt.Schema!="go2rust-stock-flag-command/v1"||!receipt.Private||receipt.Direct||len(receipt.Operations)!=3+fixture.args{t.Fatal("different actual generic flag receipt",err)}
    wantOps:=[]string{"String","Bool","Parse"}
    for j:=0;j<fixture.args;j++{wantOps=append(wantOps,"Args")}
    gotOps:=[]string{};for _,op:=range receipt.Operations{gotOps=append(gotOps,op.Operation)}
    if !reflect.DeepEqual(gotOps,wantOps){t.Fatal("different actual ordered flag operations",gotOps)}
    var process struct{
     Schema string;Operations []string;Direct bool `json:"direct_user_os_owner"`
     Source *int `json:"args_actual_checked_source_sites"`
     Folded *int `json:"args_actual_folded_source_sites"`
     Physical *int `json:"args_actual_physical_loads"`
    }
    if err=json.Unmarshal(out["go2rust-stock-process-exit.json"],&process);err!=nil||process.Schema!="go2rust-ordinary-flag-private-process-backing/v1"||len(process.Operations)!=0||process.Direct||
      process.Source==nil||*process.Source!=0||process.Folded==nil||*process.Folded!=0||process.Physical==nil||*process.Physical!=0{t.Fatal("different exact private no-user-os receipt",err)}
    body:=out["src/main.rs"];iterAt:=bytes.Index(body,[]byte("crate::go_iter_startup::initialize();"));flagAt:=bytes.Index(body,[]byte("crate::go_typed_flag_bool::initialize_flag_command("))
    if iterAt<0||flagAt<=iterAt||bytes.Count(body,[]byte("crate::go_typed_flag_bool::initialize_flag_command("))!=1{t.Fatal("missing exact generic startup order")}
    if fixture.global{
     if p.readableModulePlan!=nil{t.Fatal("unexpected retained readable emission plan")}
     initCall:=[]byte("    crate::"+initModule+"::"+initSymbol+"();\n")
     entryCall:=[]byte("    crate::"+initModule+"::"+entrySymbol+"();\n")
     initAt,entryAt:=bytes.Index(body,initCall),bytes.Index(body,entryCall)
     if initAt<=flagAt||entryAt<=initAt||bytes.Count(body,initCall)!=1||bytes.Count(body,entryCall)!=1{t.Fatalf("different actual iter -> flag -> initializer -> entry chronology: module=%s init=%d entry=%d",initModule,initAt,entryAt)}
     wrapper:=out["src/"+initModule+".rs"]
     if bytes.Count(body,[]byte("pub mod "+initModule+";\n"))!=1||bytes.Count(wrapper,[]byte("#[path = \"go/main.rs\"]\nmod "+initSource+";\n"))!=1||bytes.Count(wrapper,[]byte("pub use self::"+initSource+"::"+initSymbol+";\n"))!=1||bytes.Count(wrapper,[]byte("pub use self::"+initSource+"::"+entrySymbol+";\n"))!=1{t.Fatal("different actual source package root/physical wrapper initializer and entry reexports")}
     counterpart:=out["src/go/main.rs"];decl:=[]byte("pub fn "+initSymbol+"(");declAt:=bytes.Index(counterpart,decl)
     if declAt<0||bytes.Count(counterpart,decl)!=1{t.Fatal("different actual checked source initializer function declaration")}
     end:=len(counterpart);if next:=bytes.Index(counterpart[declAt+len(decl):],[]byte("\npub fn "));next>=0{end=declAt+len(decl)+next}
     initBody:=counterpart[declAt:end]
     if bytes.Count(initBody,[]byte("crate::go_typed_flag_bool::flag_string("))!=1||bytes.Count(initBody,[]byte("crate::go_typed_flag_bool::flag_bool("))!=1||bytes.Contains(initBody,[]byte("crate::go_typed_flag_bool::flag_parse(")){t.Fatal("different actual two registrations in source initializer counterpart")}
     t.Logf("GENERIC_FLAG_ACTUAL_GLOBAL_CHRONOLOGY case=%s layout=%s module=%s source=%s init=%s entry=%s iter_at=%d flag_at=%d init_at=%d entry_at=%d",fixture.name,layout,initModule,initSource,initSymbol,entrySymbol,iterAt,flagAt,initAt,entryAt)
    }
    rs:=out["src/go/main.rs"]
    if len(rs)==0||!bytes.HasPrefix(rs,[]byte("// Typed Go source counterpart: main.go\n"))||
      bytes.Count(rs,[]byte("crate::go_typed_flag_bool::flag_string("))!=1||bytes.Count(rs,[]byte("crate::go_typed_flag_bool::flag_bool("))!=1||
      bytes.Count(rs,[]byte("crate::go_typed_flag_bool::flag_parse("))!=1||bytes.Count(rs,[]byte("crate::go_typed_flag_bool::flag_args("))!=fixture.args{t.Fatal("different actual common renderer generic flag operation roster")}
    if len(p.Compiler.manifest)!=1||p.Compiler.manifest[0].Go!="main.go"||!reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){t.Fatal("different untouched original generic flag source")}
    t.Logf("GENERIC_FLAG_COMMAND_SOURCE case=%s layout=%s global=%v registrations=2 parse=1 args=%d private_backing=1",fixture.name,layout,fixture.global,fixture.args)
   })
  }
 })}
}

func TestTypedIRGenericFlagCommandRefusals(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 for _,fixture:=range []struct{name,body,want string}{
  {"runtime-name",`package main;import("flag";"fmt");func label() string{return "g"};func main(){p:=flag.String(label(),"Hello","greeting");flag.Parse();fmt.Println(*p)}`,"unproved exact flag registration source/physical owner"},
  {"duplicate-name",`package main;import("flag";"fmt");var a=flag.String("g","Hello","greeting");var b=flag.Bool("g",false,"reverse");func main(){flag.Parse();fmt.Println(*a,*b)}`,"duplicate checked registration name/storage"},
  {"multiple-parse",`package main;import("flag";"fmt");func main(){p:=flag.String("g","Hello","greeting");flag.Parse();flag.Parse();fmt.Println(*p)}`,"unique actual Parse entry operation"},
  {"args-before-parse",`package main;import("flag";"fmt");func main(){p:=flag.String("g","Hello","greeting");args:=flag.Args();flag.Parse();fmt.Println(*p,len(args))}`,"actual Args after Parse"},
  {"late-custom-usage",`package main;import("flag";"fmt");func usage(){fmt.Println("usage")};func main(){p:=flag.String("g","Hello","greeting");flag.Parse();flag.Usage=usage;fmt.Println(*p)}`,"missing actual Usage callback assignment before Parse"},
  {"print-defaults",`package main;import("flag";"fmt");func main(){p:=flag.String("g","Hello","greeting");flag.Parse();flag.PrintDefaults();fmt.Println(*p)}`,"additional selected flag source observation"},
  {"deferred-init-entry-reentry",`package main;import("flag";"fmt");func init(){defer main()};func main(){p:=flag.String("g","Hello","greeting");flag.Parse();fmt.Println(*p)}`,"reachable repeated or escaped flag-bearing generated entry invocation"},
  {"go-init-entry-reentry",`package main;import("flag";"fmt");func init(){go main()};func main(){p:=flag.String("g","Hello","greeting");flag.Parse();fmt.Println(*p)}`,"typed-ir external package initialization not yet lowered: flag"},
  {"init-entry-reentry",`package main;import("flag";"fmt");func init(){main()};func main(){p:=flag.String("g","Hello","greeting");flag.Parse();fmt.Println(*p)}`,"reachable repeated or escaped flag-bearing generated entry invocation"},
  {"helper-entry-reentry",`package main;import("flag";"fmt");func helper(){main()};func main(){p:=flag.String("g","Hello","greeting");flag.Parse();fmt.Println(*p);if *p=="again"{helper()}}`,"reachable repeated or escaped flag-bearing generated entry invocation"},
  {"entry-callable",`package main;import("flag";"fmt");func call(f func()){f()};func main(){p:=flag.String("g","Hello","greeting");flag.Parse();fmt.Println(*p);if *p=="again"{call(main)}}`,"reachable repeated or escaped flag-bearing generated entry invocation"},
 }{t.Run(fixture.name,func(t *testing.T){
  dir:=t.TempDir()
  if err:=os.WriteFile(filepath.Join(dir,"go.mod"),[]byte("module example.test/held_generic_flag\n\ngo 1.26.3\n"),0600);err!=nil{t.Fatal(err)}
  if err:=os.WriteFile(filepath.Join(dir,"main.go"),[]byte(fixture.body),0600);err!=nil{t.Fatal(err)}
  before:=typedIRFlagOrdinaryTree(t,dir)
  p,err:=loadTypedIR(dir,".","omit");if err!=nil{t.Fatal("valid ordinary flag source fixture failed actual Go checking",err)}
  entry:=p.Function(p.Entry);if entry==nil{t.Fatal("missing actual ordinary flag refusal entry")}
  source:=p.SourcePackage(entry.Package);selectors:=typedIRStockOriginalSelectors()
  if source==nil||source.Type==nil||source.typedIRStockOriginalCalls==nil||!source.typedIRStockOriginalCalls.matches(source,source.Type,selectors){t.Fatal("actual original common flag receipt must be present before semantic refusal")}
  q,_,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err==nil&&q!=nil{err=emitTypedIR(p,q)}
  if err==nil||!strings.Contains(err.Error(),fixture.want){t.Fatalf("different actual generic flag semantic refusal: want %q, got %v",fixture.want,err)}
  // Honest source-only STOP, no native execution or SDK edits. The
  // actual diagnostic names the first supported-boundary failure; do
  // not promote a refusal from an earlier ordinary graph gate.
  if len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0||!reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){t.Fatal("different refused generic flag ordinary output/source inverse")}
  t.Logf("GENERIC_FLAG_COMMAND_STOP case=%s actual=%v",fixture.name,err)
 })}
}
