package compiler

// Private source/SSA observation only. No emitter hook, target execution,
// runtime change, new source mode, or storage optimization is installed.
import (
 "fmt"
 "go/ast"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "testing"
)

type rgPrivateUnusedResultRow struct {
 slot IRSymbolID
 object *types.Var
 field *ast.Field
 typ IRTypeID
}
type rgPrivateUnusedResultReturn struct {
 block IRBlockID
 source *ast.ReturnStmt
 inputs []IRValueID
}
type rgPrivateUnusedResultProof struct {
 program *IRProgram
 bindings *typedIRInstanceBindings
 frame *IRFunction
 source *Package
 rows []rgPrivateUnusedResultRow
 returns []rgPrivateUnusedResultReturn
}

func rgPrivateUnusedResultSource(q *typedIRInterfacePlanner,s *preparedTypedIRStock,f *IRFunction)(*rgPrivateUnusedResultProof,error){
 fail:=func(detail string)(*rgPrivateUnusedResultProof,error){return nil,fmt.Errorf("private unused unnamed result: %s",detail)}
 if q==nil||q.program==nil||q.familyBindings==nil||q.inventoryPending||s==nil||q.stock!=s||
  s.program!=q.program||s.bindings!=q.familyBindings||!s.matches(q.program,q)||len(s.initializationActions())!=0{return fail("actual finalized ordinary stock-free transaction")}
 p,b:=q.program,q.familyBindings
 e:=irRustEmitter{p:p,fn:f,interfaces:q}
 if !typedIRLocalErrorOrdinaryProfile(p,b)||!typedIRPlainScalarCommand(e)||
  p.exampleSourceProofMode||p.exampleSourceRoot!=nil||p.exampleCapture!=nil||
  p.StockProfile==nil||p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||
  p.StockProfile.GoArch!="amd64"||p.StockProfile.GoAMD64!="v1"||p.StockProfile.GoFlags!=""||
  p.StockProfile.GoExperiment!=""||p.IntBits!=64||p.Compiler.heapProfileName!=""||p.Compiler.heapClasses!=""||
  b.Graph.constantEarlyReturnProgram!=p||!b.Graph.constantEarlyReturnOrdinaryGraph()||
  b.Graph.expanded!=len(b.Graph.instances){return fail("actual complete ordinary profile")}
 for j,i:=range b.Graph.instances{if i==nil||i.ID!=IRInstanceID(j+1)||i.constantEarlyReturn!=nil{return fail("unreduced actual instance roster")}}
 if f==nil||f.Symbol==0||int(f.Symbol)>=len(p.Symbols)||p.Function(f.Symbol)!=f||f.Instance==0||
  b.functions[f.Instance]!=f.Symbol||f.Closure!=0||f.InitOwner||f.ManualAdapter!=0||f.localResource!=nil||
  f.RangeDeferOwner!=0||b.RangeReturnOwner(f)!=nil||b.RangeBranchOwner(f)!=nil||
  len(f.Captures)!=0||len(f.CapturedCells)!=0||f.Decl==nil||f.Decl.Type==nil||f.Decl.Name==nil||
  f.Body==nil||f.Body!=f.Decl.Body||e.functionHasDefer()||!e.memoryUsesPlaces()||
  len(f.Results)==0||len(f.Results)>8||f.Entry==0||int(f.Entry)>=len(f.Blocks)||len(f.Blocks)>128||
  len(f.Places)>8192||len(f.Values)>8192{return fail("actual ordinary source frame with generic Place representation")}
 i:=b.Graph.Instance(f.Instance)
 src:=p.SourcePackage(f.Package)
 if i==nil||i.ID!=f.Instance||i.External||i.InitOwner||len(i.Args)!=0||i.Origin==nil||i.Signature==nil||
  i.Decl!=f.Decl||src==nil||src.Info==nil||src.Type==nil||i.Package!=src||
  src.Info.Defs[f.Decl.Name]!=i.Origin||p.Symbols[f.Symbol].Object!=i.Origin||
  f.Signature==0||int(f.Signature)>=len(p.Types)||!types.Identical(p.Types[f.Signature].Go,i.Signature){return fail("actual original function declaration")}
 sig,ok:=i.Origin.Type().(*types.Signature)
 if !ok||!types.Identical(sig,i.Signature)||sig.Results().Len()!=len(f.Results)||
  sig.TypeParams()!=nil&&sig.TypeParams().Len()!=0||sig.RecvTypeParams()!=nil&&sig.RecvTypeParams().Len()!=0||
  f.Decl.Type.Results==nil||len(f.Decl.Type.Results.List)!=len(f.Results){return fail("actual nongeneric ordered signature")}
 result:=&rgPrivateUnusedResultProof{program:p,bindings:b,frame:f,source:src}
 target:=map[IRSymbolID]bool{}
 for ordinal,id:=range f.Results{
  if id==0||int(id)>=len(p.Symbols)||target[id]{return fail("distinct actual result slots")}
  object:=sig.Results().At(ordinal)
  actual:=i.Signature.Results().At(ordinal)
  field:=f.Decl.Type.Results.List[ordinal]
  row:=p.Symbols[id]
  if object==nil||actual!=object||object.Name()!=""||field==nil||len(field.Names)!=0||
   !types.Identical(src.Info.TypeOf(field.Type),object.Type())||
   row.ID!=id||row.Object!=object||row.Name!=""||row.Kind!=IRSymbolVar||row.Global||row.External||
   row.Package!=f.Package||b.locals[f.Instance][object]!=id||row.Type==0||int(row.Type)>=len(p.Types)||
   p.Types[row.Type].ID!=row.Type||p.Types[row.Type].Kind!=IRTypeBasic||
   !types.Identical(p.Types[row.Type].Go,object.Type()){return fail("actual unnamed source result ordinal")}
  bt,ok:=object.Type().(*types.Basic)
  if !ok||bt.Kind()==types.Uintptr||bt.Info()&types.IsUntyped!=0||bt.Info()&(types.IsInteger|types.IsBoolean)==0{return fail("plain scalar result only")}
  target[id]=true
  result.rows=append(result.rows,rgPrivateUnusedResultRow{id,object,field,row.Type})
 }
 // No shadow storage occurrence even in another frame. The signature
 // membership above is the sole permitted reference to these symbols.
 for _,other:=range p.Functions{
  if other==nil{return fail("complete actual function roster")}
  if target[other.Receiver]{return fail("result used as receiver")}
  for _,group:=range [][]IRSymbolID{other.Params,other.Locals,other.Captures,other.CapturedCells}{
   for _,id:=range group{if target[id]{return fail("result appears in live storage group")}}
  }
  if other!=f{for _,id:=range other.Results{if target[id]{return fail("foreign result slot")}}}
  for j,place:=range other.Places[1:]{if place.ID!=IRPlaceID(j+1)||target[place.Symbol]{return fail("actual result place or incomplete place table")}}
  for j,block:=range other.Blocks[1:]{
   if block.ID!=IRBlockID(j+1){return fail("actual block table")}
   for _,op:=range block.Instrs{if target[op.Symbol]{return fail("actual result symbol operation")}}
  }
 }
 // Actual source body and physical return rows are closed. A callback,
 // synthetic range or defer owner is not a direct-result proof here.
 sourceReturns:=map[IRSpan]*ast.ReturnStmt{}
 bad:=false
 ast.Inspect(f.Body,func(n ast.Node)bool{
  switch x:=n.(type){
  case *ast.FuncLit,*ast.DeferStmt:bad=true;return false
  case *ast.RangeStmt:if b.Graph.RangeClosure(f.Instance,x)!=nil{bad=true;return false}
  case *ast.ReturnStmt:
   span:=p.SpanNode(x)
   if span.File!=f.File||span.Start>=span.End||sourceReturns[span]!=nil||len(x.Results)==0{bad=true;return false}
   sourceReturns[span]=x
  }
  return true
 })
 if bad||len(sourceReturns)==0{return fail("complete direct original return source")}
 used:=map[IRSpan]bool{}
 for _,block:=range f.Blocks[1:]{
  term:=block.Term
  if term.UseResultSlots{return fail("actual live result-slot terminator")}
  if term.Kind!=IRReturn{continue}
  st:=sourceReturns[term.Span]
  if st==nil||used[term.Span]||len(term.Targets)!=0||len(term.Inputs)!=len(result.rows){return fail("actual direct return source row")}
  for j,id:=range term.Inputs{
   if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id||f.Values[id].Type!=result.rows[j].typ{return fail("ordered returned SSA type")}
  }
  used[term.Span]=true
  result.returns=append(result.returns,rgPrivateUnusedResultReturn{block.ID,st,append([]IRValueID(nil),term.Inputs...)})
 }
 if len(used)!=len(sourceReturns){return fail("unmatched direct source return")}
 if err:=verifyTypedIR(p);err!=nil{return fail("actual common verifier")}
 return result,nil
}

func rgPrivateUnusedResultLoad(t *testing.T,source string)(*IRProgram,*typedIRInterfacePlanner,*preparedTypedIRStock){
 t.Helper()
 dir:=t.TempDir()
 for path,data:=range map[string]string{"go.mod":"module example.test/immediate-method-bench\n\ngo 1.26.0\n","main.go":source}{
  if err:=os.WriteFile(filepath.Join(dir,path),[]byte(data),0600);err!=nil{t.Fatal(err)}
 }
 p,err:=loadTypedIR(dir,".","omit")
 if err!=nil||p==nil{t.Fatal("actual ordinary source",err)}
 q,s,err:=typedIRErrorsJoinPrepareOrdinary(p)
 if err!=nil||q==nil||s==nil||verifyTypedIR(p)!=nil||len(p.Compiler.files)!=0{t.Fatal("actual ordinary graph and stock",err)}
 return p,q,s
}

// Exact authored historical method benchmark source, not an upstream app.
const rgPrivateUnusedResultHistoricalSource="package main\n\ntype Counter struct {\n\tvalue int\n\tnext *Counter\n}\n\nfunc (c *Counter) bump() int {\n\tc.value++\n\treturn c.value\n}\n\nfunc (c *Counter) read() int {\n\tif c == nil {\n\t\treturn -1\n\t}\n\treturn c.value\n}\n\nfunc (c Counter) copyRead() int {\n\treturn c.value\n}\n\nfunc step(c *Counter) int {\n\treturn c.next.bump()\n}\n\nfunc relay(f func() int) int {\n\treturn f()\n}\n\nfunc main() {\n\tp := &Counter{value: 4}\n\tq := &Counter{value: 7}\n\tp.next = q\n\ta := p.bump()\n\tb := step(p)\n\tc := p.read()\n\tvar none *Counter\n\td := none.read()\n\told := p\n\tsaved := p.bump\n\tp = q\n\te := relay(saved)\n\tz := q.copyRead()\n\toriginal, current := old.value, p.value\n\tprintln(a, b, c, d, e, z, original, current)\n\tprintln(repeated(3), repeatedNil(3), repeatedRetained(3))\n}\n\nfunc repeated(n int) int {\n\tp := &Counter{value: 4}\n\tq := &Counter{value: 7}\n\tp.next = q\n\ttotal := 0\n\tfor i := 0; i < n; i++ {\n\t\ttotal += step(p)\n\t}\n\treturn total\n}\n\nfunc repeatedNil(n int) int {\n\tvar none *Counter\n\ttotal := 0\n\tfor i := 0; i < n; i++ {\n\t\ttotal += none.read()\n\t}\n\treturn total\n}\n\nfunc repeatedRetained(n int) int {\n\tp := &Counter{value: 4}\n\tq := &Counter{value: 7}\n\told := p\n\tsaved := p.bump\n\tp = q\n\ttotal := 0\n\tfor i := 0; i < n; i++ {\n\t\ttotal += saved()\n\t}\n\treturn total + old.value + p.value\n}\n"

func TestTypedIRPrivateUnusedUnnamedResultHistoricalMethod(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 p,q,s:=rgPrivateUnusedResultLoad(t,rgPrivateUnusedResultHistoricalSource)
 // These names are only the exact expected fixture census, not the proof.
 want:=map[string]int{"bump":1,"step":1,"read":2,"copyRead":1,"repeated":1,"repeatedNil":1,"repeatedRetained":1}
 seen:=map[string]bool{}
 for _,f:=range p.Functions{
  r,err:=rgPrivateUnusedResultSource(q,s,f)
  if f.Decl==nil{continue}
  name:=f.Decl.Name.Name
  n,yes:=want[name]
  if !yes{if err==nil||r!=nil{t.Fatal("unexpected frame storage proof",name)};continue}
  if err!=nil||r==nil||seen[name]||len(r.rows)!=1||len(r.returns)!=n{t.Fatal("actual expected unused result frame",name,err)}
  seen[name]=true
  e:=irRustEmitter{p:p,fn:f,interfaces:q}
  slot:=r.rows[0].slot
  init,handled,e2:=e.memorySlotInit(slot,"0")
  if e2!=nil||!handled||init!="crate::go_memory::Place::new(0)"{t.Fatal("actual old required slot initializer spelling",name,init,e2)}
 }
 if len(seen)!=len(want)||len(p.Compiler.files)!=0{t.Fatal("whole actual source result census")}
}

func TestTypedIRPrivateUnusedUnnamedResultOrdinalAndNamed(t *testing.T){
 typedIRFlagOrdinaryRequireProfile(t)
 p,q,s:=rgPrivateUnusedResultLoad(t,`package main
type R struct{ n int }
func pair(r *R)(int,int){return r.n,7}
func named(r *R)(out int){out=r.n;return}
func main(){ r:= &R{n:3};a,b:=pair(r);println(a,b,named(r)) }
`)
 var pair,named *IRFunction
 for _,f:=range p.Functions{if f.Decl!=nil{switch f.Decl.Name.Name{case "pair":pair=f;case "named":named=f}}}
 if pair==nil||named==nil{t.Fatal("actual selected original two controls")}
 old,err:=rgPrivateUnusedResultSource(q,s,pair)
 if err!=nil||old==nil||len(old.rows)!=2||len(old.returns)!=1{t.Fatal("actual same-type two result proof",err)}
 if no,e:=rgPrivateUnusedResultSource(q,s,named);no!=nil||e==nil{t.Fatal("named slot gained unused-result proof")}
 // Swap only two same-type result symbols. Common IR can accept the
 // ABI shape, but the immutable actual checked signature cannot.
 pair.Results[0],pair.Results[1]=pair.Results[1],pair.Results[0]
 ordinary:=verifyTypedIR(p)
 copied,ce:=rgPrivateUnusedResultSource(q,s,pair)
 pair.Results[0],pair.Results[1]=pair.Results[1],pair.Results[0]
 restored,re:=rgPrivateUnusedResultSource(q,s,pair)
 if ordinary!=nil||copied!=nil||ce==nil||re!=nil||!reflect.DeepEqual(old,restored)||verifyTypedIR(p)!=nil{
  t.Fatal("same-type result ordinal copy did not reject and restore",ordinary,ce,re)
 }
 if len(p.Compiler.files)!=0{t.Fatal("private source proof emitted target")}
}
