package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "testing"
)

const typedIRRuntimeVersionAliasSource=`package main
import rt "runtime"
func main(){
 a:=rt.Version()
 b:=(rt.Version)()
 println(a,b,a==b,len(a),rt.GOOS,rt.GOARCH)
}
`
const typedIRRuntimeVersionDotSource=`package main
import . "runtime"
func main(){
 a:=Version()
 b:=(Version)()
 println(a,b,a==b,len(a),GOOS,GOARCH)
}
`

func TestTypedIRRuntimeVersionOrdinaryDirect(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 // Native oracle for the same checked normal pinned Go toolchain.
 // Do not use a version from the application or an arbitrary target.
 version:=runtime.Version()
 if version!="go1.26.3"{t.Fatal("different actual native test Go linker version",version)}
 expected:=fmt.Sprintf("%s %s true %d linux amd64\n",version,version,len(version))
 for _,row:=range []struct{name,source string}{
  {"alias",typedIRRuntimeVersionAliasSource},{"dot",typedIRRuntimeVersionDotSource},
 }{t.Run(row.name,func(t *testing.T){
  typedIRNumericProductionParityExactSourceFirst(t,"example.test/runtime-version-"+row.name,func(*testing.T)string{return row.source},"",expected)
 })}
}

func TestTypedIRRuntimeVersionActualCopiedProof(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 // Actual two version calls and a separate ordinary noarg string
 // function allow independent source/span/instance substitution checks.
 src:=strings.Replace(typedIRRuntimeVersionAliasSource,"println(a,b,a==b,len(a),rt.GOOS,rt.GOARCH)","println(a,b,a==b,len(a),rt.GOOS,rt.GOARCH,localVersion())",1)+
  "\nfunc localVersion() string { return \"local\" }\n"
 p:=readableStraightActualSource(t,src)
 q,stock,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||stock==nil||stock.runtimeTarget==nil||verifyTypedIR(p)!=nil{t.Fatal("actual checked Version source and IR",err)}
 provider:=stock.runtimeTarget
 if provider.version==nil||provider.version.value!=p.StockProfile.GoVersion||
  len(provider.versionCalls)!=2||len(provider.versionSpans)!=2||provider.checkConcreteIR()!=nil{t.Fatal("different actual Version source receipt")}
 owner:=p.Function(p.Entry)
 var versions []*IRInstr
 var local *IRInstr
 for _,block:=range owner.Blocks[1:]{for j:=range block.Instrs{
  i:=&block.Instrs[j]
  if i.Op!=IRCall{continue}
  if provider.versionSymbol(i.Symbol){versions=append(versions,i);continue}
  if i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
  obj:=p.Symbols[i.Symbol].Object
  if obj!=nil&&obj.Name()=="localVersion"{if local!=nil{t.Fatal("duplicate local actual proof control")};local=i}
 }}
 if len(versions)!=2||local==nil||local.Instance==0||local.Instance==versions[0].Instance{t.Fatal("different actual Version call roster")}
 first,second:=versions[0],versions[1]
 if first.Span==second.Span||len(second.Results)!=1{t.Fatal("different actual checked Version call spans")}
 v:=&owner.Values[second.Results[0]]
 oldSpan,oldValueSpan:=second.Span,v.Span
 // Same checked canonical call/signature/owner, but duplicate first
 // checked source site using the second result. Ordinary valid shape
 // is not authority for a copied source occurrence.
 second.Span,v.Span=first.Span,first.Span
 ordinary:=verifyTypedIR(p)
 failure:=provider.checkConcreteIR()
 second.Span,v.Span=oldSpan,oldValueSpan
 if ordinary!=nil||failure==nil||verifyTypedIR(p)!=nil||provider.checkConcreteIR()!=nil{
  t.Fatal("duplicate physical runtime.Version source occurrence not refused/restored",ordinary,failure)
 }
 // Removing a source call while preserving its ordinary string SSA
 // result and span is not authority to substitute a copied constant.
 originalCall:=*second
 *second=IRInstr{Op:IRConst,Type:v.Type,Results:originalCall.Results,Span:originalCall.Span,Constant:constant.MakeString(provider.version.value)}
 ordinary=verifyTypedIR(p)
 failure=provider.checkConcreteIR()
 *second=originalCall
 if ordinary!=nil||failure==nil||!strings.Contains(failure.Error(),"missing actual runtime.Version source call")||verifyTypedIR(p)!=nil||provider.checkConcreteIR()!=nil{
  t.Fatal("removed physical runtime.Version source occurrence not refused/restored",ordinary,failure)
 }
 oldInstance:=second.Instance
 second.Instance=local.Instance
 failure=provider.checkConcreteIR()
 second.Instance=oldInstance
 if failure==nil||verifyTypedIR(p)!=nil||provider.checkConcreteIR()!=nil{
  t.Fatal("different actual runtime.Version call instance not refused/restored",failure)
 }
 // Source ownership is independent from physical graph identity. A
 // copied source map entry cannot stand in for this actual call span.
 call:=provider.versionSpans[second.Span]
 oldSource:=provider.versionCalls[call]
 if call==nil||oldSource==nil{t.Fatal("missing checked Version source owner")}
 delete(provider.versionCalls,call)
 failure=provider.checkConcreteIR()
 provider.versionCalls[call]=oldSource
 if failure==nil||provider.checkConcreteIR()!=nil{t.Fatal("missing actual Version source ownership not refused",failure)}
 oldFlags,oldExperiment:=p.StockProfile.GoFlags,p.StockProfile.GoExperiment
 p.StockProfile.GoFlags="-ldflags=-X=runtime.buildVersion=other"
 _,flagErr:=authenticateTypedIRRuntimeVersion(provider)
 p.StockProfile.GoFlags=oldFlags
 p.StockProfile.GoExperiment="regabiargs"
 _,experimentErr:=authenticateTypedIRRuntimeVersion(provider)
 p.StockProfile.GoExperiment=oldExperiment
 if flagErr==nil||experimentErr==nil||provider.revalidate(p,p.StockProfile)!=nil{
  t.Fatal("unproved linker/experiment profile not refused/restored",flagErr,experimentErr)
 }
 if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual restored runtime.Version emission",err)}
}

func TestTypedIRRuntimeVersionAdjacentRefusals(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,src string}{
  {"retained","package main\nimport \"runtime\"\nfunc main(){f:=runtime.Version;println(f())}\n"},
  {"go","package main\nimport \"runtime\"\nfunc main(){go runtime.Version()}\n"},
  {"defer","package main\nimport \"runtime\"\nfunc main(){defer runtime.Version()}\n"},
  {"discarded","package main\nimport \"runtime\"\nfunc main(){runtime.Version()}\n"},
  {"other-runtime-string","package main\nimport \"runtime\"\nfunc main(){println(runtime.GOROOT())}\n"},
  {"other-runtime-state","package main\nimport \"runtime\"\nfunc main(){println(runtime.NumCPU())}\n"},
  {"blank","package main\nimport _ \"runtime\"\nfunc main(){}\n"},
  {"package-initialization","package main\nimport \"runtime\"\nvar version=runtime.Version()\nfunc main(){println(version)}\n"},
 }{t.Run(row.name,func(t *testing.T){
  dir:=t.TempDir()
  for name,body:=range map[string]string{"go.mod":"module example.test/runtime_version_refusal\n\ngo 1.26.0\n","main.go":row.src}{
   if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);err!=nil{t.Fatal(err)}
  }
  p,err:=loadTypedIR(dir,".","omit")
  if err==nil&&p!=nil{
   q,_,prep:=typedIRErrorsJoinPrepareOrdinary(p);err=prep
   if err==nil&&q!=nil{err=emitTypedIR(p,q)}
  }
  if err==nil{t.Fatal("unproved adjacent runtime operation obtained Version ownership")}
 })}
}

func TestTypedIRRuntimeVersionFoldedSource(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string;evaluated,folded int}{
  {"constant-only",`package main
import("runtime";"unsafe")
const size=unsafe.Sizeof(runtime.Version())
func main(){println(int(size),int(unsafe.Sizeof(runtime.Version())))}
`,0,2},
  {"mixed",`package main
import("runtime";"unsafe")
func main(){println(runtime.Version(),int(unsafe.Sizeof(runtime.Version())))}
`,1,1},
  {"generic-folded-only",`package main
import("runtime";"unsafe")
func size[T any]() uintptr{return unsafe.Sizeof(struct{x T;s string}{s:runtime.Version()})}
func main(){println(int(size[int8]()),int(size[[32]byte]()))}
`,0,1},
  {"generic-mixed",`package main
import("runtime";"unsafe")
func size[T any]() uintptr{return unsafe.Sizeof(struct{x T;s string}{s:runtime.Version()})}
func main(){println(runtime.Version(),int(size[int8]()),int(size[[32]byte]()))}
`,1,1},
  {"range-nonconstant-call",`package main
import "runtime"
func main(){for range [1]string{runtime.Version()}{println(1)}}
`,1,0},
  {"range-two-value",`package main
import "runtime"
func main(){for i,v:=range [1]string{runtime.Version()}{println(i,v)}}
`,1,0},
  {"range-folded-layout-mixed-body",`package main
import("runtime";"unsafe")
func main(){for range [1]uintptr{unsafe.Sizeof(runtime.Version())}{println(runtime.Version())}}
`,1,1},
  {"folded-closure",`package main
import("runtime";"unsafe")
func main(){println(int(unsafe.Sizeof(func(){println(runtime.Version())})))}
`,0,1},
  {"folded-closure-mixed",`package main
import("runtime";"unsafe")
func main(){println(runtime.Version(),int(unsafe.Sizeof(func(){println(runtime.Version())})))}
`,1,1},
  {"nested-folded-closure",`package main
import("runtime";"unsafe")
func main(){println(int(unsafe.Sizeof(func(){_ = func(){println(runtime.Version())}})))}
`,0,1},
  {"nested-folded-closure-mixed",`package main
import("runtime";"unsafe")
func main(){println(runtime.Version(),int(unsafe.Sizeof(func(){_ = func(){println(runtime.Version())}})))}
`,1,1},
  {"range-folded-literal",`package main
import "runtime"
func main(){for range [1]func(){func(){println(runtime.Version())}}{println(1)}}
`,0,1},
  {"range-evaluated-literal",`package main
import "runtime"
func main(){for _,f:=range [1]func(){func(){println(runtime.Version())}}{f()}}
`,1,0},
  {"range-active-literal-body",`package main
import "runtime"
func main(){for range [1]int{0}{func(){println(runtime.Version())}()}}
`,1,0},
  {"range-transitive-capture",`package main
import "runtime"
func main(){x:=5;f:=func(){for range [1]func(){func(){println(x,runtime.Version())}}{println(1)}};f()}
`,0,1},
  {"range-callback-capture",`package main
import "runtime"
func seq(yield func(int)bool){if !yield(2){return}}
func main(){x:=5;for i:=range seq{for range [1]func(){func(){println(x,runtime.Version())}}{println(i)}}}
`,0,1},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
  if err!=nil||q==nil||s==nil||s.runtimeTarget==nil||verifyTypedIR(p)!=nil{t.Fatal("actual checker-folded Version source",err)}
  provider:=s.runtimeTarget
  if len(provider.versionCalls)!=row.evaluated||len(provider.versionFolded)!=row.folded||provider.checkConcreteIR()!=nil{t.Fatal("different evaluated/folded Version roster")}
  if strings.HasPrefix(row.name,"generic-"){
   for _,site:=range provider.versionFolded{typedIRStockTestRequireGenericFoldedLayout(t,p,s.bindings,site.constant,24,48)}
  }
  typedIRStockTestRequireFoldedClosureGraph(t,p,s.bindings,row.name)
  loads:=0
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for j:=range block.Instrs{
   i:=&block.Instrs[j]
   if !provider.versionSymbol(i.Symbol){continue}
   loads++
   if row.evaluated==1&&row.folded>0{
    var foldedSpan IRSpan
    for call:=range provider.versionFolded{foldedSpan=p.SpanNode(call)}
    if foldedSpan.File==0||len(i.Results)!=1{t.Fatal("missing actual folded Version control")}
    value:=&f.Values[i.Results[0]]
    old,oldValue:=i.Span,value.Span
    i.Span,value.Span=foldedSpan,foldedSpan
    ordinary,bad:=verifyTypedIR(p),provider.checkConcreteIR()
    i.Span,value.Span=old,oldValue
    if ordinary!=nil||bad==nil||verifyTypedIR(p)!=nil||provider.checkConcreteIR()!=nil{t.Fatal("copied runtime.Version call at folded source site not refused/restored",ordinary,bad)}
   }
  }}}
  if loads!=row.evaluated{t.Fatal("different actual physical Version call count",loads,row.evaluated)}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual checker-folded Version emission",err)}
 })}
}

func typedIRStockTestRequireGenericFoldedLayout(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,expr ast.Expr,wantA,wantB uint64){
 t.Helper()
 call,ok:=expr.(*ast.CallExpr)
 if !ok{t.Fatal("generic folded source is not a layout call")}
 seen:=map[uint64]int{}
 frames:=0
 for _,f:=range p.Functions{
  source,instance:=typedIRMethodSiteSourceOwner(b,f,expr)
  if source==nil||instance==nil{continue}
  frames++
  op,checked:=typedIRGoLayoutCall(source,call)
  if !checked||op!=typedIRGoSizeof||source.Info.Types[call].Value!=nil{t.Fatal("expected actual nonconstant checked generic layout")}
  found:=0
  for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   if i.Op!=IRConst||i.Span!=p.SpanNode(call){continue}
   u,ok:=constant.Uint64Val(i.Constant)
   if !ok{t.Fatal("actual specialized layout is not an unsigned constant")}
   seen[u]++;found++
  }}
  if found!=1{t.Fatal("different concrete layout constant census",found)}
 }
 if frames!=2||len(seen)!=2||seen[wantA]!=1||seen[wantB]!=1{t.Fatal("different actual layout instances/constants",frames,seen)}
}

func typedIRStockTestRequireFoldedClosureGraph(t *testing.T,p *IRProgram,b *typedIRInstanceBindings,name string){
 t.Helper()
 want:=-1
 switch name{
 case "nested-folded-closure","nested-folded-closure-mixed","range-folded-literal":want=0
 case "range-evaluated-literal","range-active-literal-body","range-transitive-capture","range-callback-capture":want=1
 }
 if want<0{return}
 graph:=b.Graph.Closures()
 physical:=0
 for _,f:=range p.Functions{if f.Closure!=0{physical++}}
 if len(graph)!=want||physical!=want{t.Fatal("different actual graph/physical closure census",name,len(graph),physical,want)}
 if name=="range-transitive-capture"||name=="range-callback-capture"{
  if len(graph[0].Captures)!=0{t.Fatal("unevaluated range operand created a transitive capture",name,graph[0].Captures)}
 }
}

func TestTypedIRRuntimeVersionLexicalInitializationBoundary(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 for _,row:=range []struct{name,source string;reject,closure bool;evaluated,folded int}{
  {"init-literal",`package main
import "runtime"
func init(){func(){println(runtime.Version())}()}
func main(){}
`,true,true,1,0},
  {"package-variable-literal",`package main
import "runtime"
var version=func()string{return runtime.Version()}()
func main(){println(version)}
`,true,true,1,0},
  {"ordinary-nested-literals",`package main
import "runtime"
func main(){func(){func(){println(runtime.Version())}()}()}
`,false,true,1,0},
  {"ordinary-method-init",`package main
import "runtime"
type meter struct{v int}
func(m meter)init(){println(m.v,runtime.Version())}
func main(){m:=meter{v:3};m.init()}
`,false,false,1,0},
  {"folded-startup",`package main
import("runtime";"unsafe")
var n=int(unsafe.Sizeof(runtime.Version()))
func init(){println(int(unsafe.Sizeof(func(){println(runtime.Version())})))}
func main(){println(n)}
`,false,false,0,2},
 }{t.Run(row.name,func(t *testing.T){
  p:=readableStraightActualSource(t,row.source)
  q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
  observed,closure:=0,false
  for _,f:=range p.Functions{for _,block:=range f.Blocks[1:]{for _,i:=range block.Instrs{
   if i.Op!=IRCall||i.Symbol==0||int(i.Symbol)>=len(p.Symbols){continue}
   fn,_:=p.Symbols[i.Symbol].Object.(*types.Func)
   if fn==nil||fn.Pkg()==nil||fn.Pkg().Path()!="runtime"||fn.Origin()!=fn.Pkg().Scope().Lookup("Version"){continue}
   observed++;closure=closure||f.Closure!=0
  }}}
  if observed!=row.evaluated||closure!=row.closure{t.Fatal("different actual checked physical Version startup control",observed,closure)}
  if row.reject{
   if err==nil||!strings.Contains(err.Error(),"runtime.Version does not own an initializer or package initialization"){t.Fatal("evaluated initializer literal not specifically refused",err)}
   return
  }
  if err!=nil||q==nil||s==nil||s.runtimeTarget==nil||verifyTypedIR(p)!=nil{t.Fatal("ordinary/folded lexical Version control",err)}
  owner:=s.runtimeTarget
  if len(owner.versionCalls)!=row.evaluated||len(owner.versionFolded)!=row.folded||owner.checkConcreteIR()!=nil{t.Fatal("different ordinary/folded Version source roster")}
  if err=emitTypedIR(p,q);err!=nil{t.Fatal("actual lexical Version control emission",err)}
 })}
}
