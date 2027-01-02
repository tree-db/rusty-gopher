package compiler

// Private source-only future proof test. It requires the common original
// loader selector roster to include log provenance. It never executes
// the Go programs, emits Rust, installs a provider or grants a runtime.
import(
 "go/constant"
 "os"
 "path/filepath"
 "reflect"
 "strings"
 "testing"
)

func TestTypedIRLogCanonicalSourceNomination(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 for _,fixture:=range []struct{name,body,want string;ops int}{
  {"ordered",`package main
import "log"
func main(){
 log.SetFlags(0)
 log.SetPrefix("before: ")
 log.Printf("count=%d",3)
 log.SetPrefix("after: ")
 log.Printf("%s","line\n")
 log.Fatalf("terminal %q","done")
}
`,"",6},
  {"both-branches",`package main
import "log"
var choice bool
func main(){
 if choice {log.SetFlags(0)} else {log.SetFlags(0)}
 log.SetPrefix("joined: ")
 log.Printf("%s","line")
}
`,"",4},
  {"one-branch",`package main
import "log"
var choice bool
func main(){
 if choice {log.SetFlags(0)}
 log.Printf("%s","line")
}
`,"actual formatted log write before deterministic flag state",0},
  {"default-header",`package main
import "log"
func main(){log.Printf("%s","line")}
`,"actual formatted log write before deterministic flag state",0},
  {"time-header",`package main
import "log"
func main(){log.SetFlags(1);log.Printf("%s","line")}
`,"actual SetFlags is outside checked deterministic zero-header scope",0},
 }{
  t.Run(fixture.name,func(t *testing.T){
   dir:=t.TempDir()
   inputs:=map[string]string{"go.mod":"module example.test/log_nomination\n\ngo 1.26.3\n","main.go":fixture.body}
   for name,raw:=range inputs{if err:=os.WriteFile(filepath.Join(dir,name),[]byte(raw),0600);err!=nil{t.Fatal(err)}}
   before:=typedIRFlagOrdinaryTree(t,dir)
   defer func(){if !reflect.DeepEqual(before,typedIRFlagOrdinaryTree(t,dir)){t.Fatal("different exact untouched logger source")}}()
   p,e:=loadTypedIR(dir,".","omit");if e!=nil{t.Fatal(e)}
   b,e:=prepareTypedIRReachableFunctions(p);if e!=nil||b==nil||b.Graph==nil{t.Fatal("missing actual logger checked graph",e)}
   if e=lowerTypedIRInstances(p,b);e!=nil{t.Fatal("missing actual ordinary logger lowered graph",e)}
   entry:=p.Function(p.Entry);if entry==nil{t.Fatal("missing actual source entry")}
   source:=p.SourcePackage(entry.Package);selectors:=typedIRStockOriginalSelectors()
   if source==nil||source.Type==nil||source.typedIRStockOriginalCalls==nil||!source.typedIRStockOriginalCalls.matches(source,source.Type,selectors){t.Fatal("missing real eager original source receipt before logger proof")}
   plan,e:=prepareTypedIRLogSourcePlan(p,b,source.typedIRStockOriginalCalls,selectors)
   if fixture.want!=""{
    if e==nil||plan!=nil||!strings.Contains(e.Error(),fixture.want){t.Fatalf("different actual logger source refusal: want %q got %v",fixture.want,e)}
    if len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0{t.Fatal("unexpected refused logger emitted output")}
    t.Logf("ACTUAL_LOG_SOURCE_ONLY_STOP case=%s actual=%v",fixture.name,e);return
   }
   if e!=nil||plan==nil||plan.revalidateSource()!=nil||plan.entry!=entry||plan.source!=source||
     len(plan.operations)!=fixture.ops||len(plan.selected.imports)!=8||plan.selected.log!=plan.canonical||plan.selected.internal==nil{t.Fatal("different actual logger source nomination",e)}
   var setter *typedIRLogSourceOperation
   for i:=range plan.operations{if plan.operations[i].name=="SetFlags"{setter=&plan.operations[i];break}}
   if setter==nil||len(setter.instruction.Inputs)!=1{t.Fatal("missing actual SetFlags physical sample")}
   id:=setter.instruction.Inputs[0];var producer *IRInstr
   for _,block:=range entry.Blocks[1:]{for k:=range block.Instrs{
    op:=&block.Instrs[k];if len(op.Results)==1&&op.Results[0]==id&&op.Op==IRConst{if producer!=nil{t.Fatal("duplicate actual flags constant")};producer=op}
   }}
   if producer==nil||producer.Constant==nil{t.Fatal("missing actual direct flags source sample")}
   saved:=producer.Constant;producer.Constant=constant.MakeInt64(1)
   reject:=plan.revalidateSource();producer.Constant=saved
   if reject==nil||plan.revalidateSource()!=nil{t.Fatal("different actual checked flags sample refusal/restoration",reject)}
   actual:=source.typedIRStockOriginalCalls;copy:=*actual;source.typedIRStockOriginalCalls=&copy
   reject=plan.revalidateSource();source.typedIRStockOriginalCalls=actual
   if reject==nil||plan.revalidateSource()!=nil{t.Fatal("different actual original source receipt refusal/restoration",reject)}
   // The physical variadic pack has an actual single consumer and original
   // ordered scalar operands; reject a copied key retarget and restore exact.
   var packed *IRInstr
   for _,site:=range plan.operations{if site.name=="Printf"||site.name=="Fatalf"{
    packID:=site.instruction.Inputs[1]
    for _,block:=range entry.Blocks[1:]{for i:=range block.Instrs{op:=&block.Instrs[i];if op.Op==IRComposite&&len(op.Results)==1&&op.Results[0]==packID{if packed!=nil{t.Fatal("duplicate actual pack producer")};packed=op}}}
    break
   }}
   if packed==nil||len(packed.CompositeKeys)==0||len(packed.CompositeKeys[0])!=1{t.Fatal("missing actual original ordered pack")}
   keys:=packed.CompositeKeys;copyKeys:=make([][]int,len(keys));for i,k:=range keys{copyKeys[i]=append([]int(nil),k...)}
   copyKeys[0][0]++;packed.CompositeKeys=copyKeys
   reject=plan.revalidateSource();packed.CompositeKeys=keys
   if reject==nil||!strings.Contains(reject.Error(),"actual original ordered argument pack")||plan.revalidateSource()!=nil{t.Fatal("different actual ordered pack refusal/restoration",reject)}
   if len(p.Compiler.files)!=0||len(p.Compiler.manifest)!=0{t.Fatal("unexpected source-only logger emitted output")}
   t.Logf("ACTUAL_LOG_SOURCE_ONLY_NOMINATION case=%s operations=%d imports=8 copied=3 no provider/renderer/runtime",fixture.name,fixture.ops)
  })
 }
}
