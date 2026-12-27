package compiler

import(
 "encoding/json"
 "go/ast"
 "os"
 "path/filepath"
 "runtime"
 "slices"
 "strings"
 "testing"
)

// The ordinary selected source check and verifier must own both actual
// declarations in distinct packages; no emitted/startup authority follows.
func TestTypedIRFocusedFiniteCrossOwnerByteFunctions(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned archive source profile")}
 archiveTestProfile(t)
 const parent=`package base
import "example.test/base/child"
const suffix = "bounded-neutral"
func Join(dst []byte, a uint32, b uint64) []byte {
 dst=child.Build(dst,a,b)
 return append(dst,suffix...)
}
//go:noinline
func UnenteredSourceOnlyBoundary() {}
`
 const child=`package child
import "encoding/binary"
func Build(dst []byte,a uint32,b uint64) []byte {
 base:=len(dst)
 if cap(dst)<base+13 {
  grown:=make([]byte,base,base+13)
  copy(grown,dst)
  dst=grown
 }
 dst=dst[:base+13]
 dst[base]='q'
 binary.BigEndian.PutUint32(dst[base+1:base+5],a)
 binary.LittleEndian.PutUint64(dst[base+5:base+13],b)
 return dst
}
`
 workspace,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 oldArgs:=os.Args;defer func(){os.Args=oldArgs}()
 for _,tc:=range []struct{name,parent,child,reason string;fragment bool}{
  {"accepted",parent,child,"",false},
  {"fragment_refused",parent,child,"source-only",true},
  {"foreign_value",parent,strings.Replace(child,"func Build(","var Extra byte=1\nfunc Build(",1),"unregistered global or foreign value",false},
  {"stock_alias",parent,strings.Replace(strings.Replace(child,"func Build(","var Alias=binary.BigEndian\nfunc Build(",1),"binary.BigEndian.PutUint32","Alias.PutUint32",1),"canonical qualified owner",false},
  {"package_string_not_literal",strings.Replace(parent,`"bounded-neutral"`,`"bounded-"+"neutral"`,1),child,"same-file immutable literal",false},
 }{
  t.Run(tc.name,func(t *testing.T){
   childText:=tc.child
   if tc.name=="foreign_value"{childText=strings.Replace(childText,"dst[base]='q'","dst[base]=Extra",1)}
   app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,
    baseMembers:[]archiveTestMember{{"cross_owner_root.go",tc.parent},{"child/child.go",childText}}})
   out,diag:=filepath.Join(workspace,tc.name),filepath.Join(workspace,tc.name+".json")
   id:="go.func/v1:example.test/base#Join"
   os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
    "--diagnostics",diag,"--diagnostic-scope","selected","--archive-source-module-limit","24",
    "--archive-admission-census-only","--archive-admission-focus",id,"--archive-admission-local-body"}
   if tc.fragment{os.Args=append(os.Args,"--archive-admission-local-fragment")}
   log,e:=os.Create(filepath.Join(workspace,tc.name+".stderr"));if e!=nil{t.Fatal(e)}
   oldStderr:=os.Stderr;code:=0
   func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();code=Run()}()
   if e=log.Close();e!=nil{t.Fatal(e)}
   raw,e:=os.ReadFile(filepath.Join(workspace,tc.name+".stderr"));if e!=nil{t.Fatal(e)}
   var reject Reject
   if code!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||!strings.Contains(reject.Detail,"unproved selected source directive"){
    t.Fatalf("different report-only normal refusal: %d %s",code,raw)
   }
   if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private function proof emitted a project")}
   raw,e=os.ReadFile(diag);if e!=nil{t.Fatal(e)}
   var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
   a:=report.ArchiveAdmission
   if a==nil||!a.Complete||a.TypecheckStarted||a.NormalFailure!=reject.Detail||a.DiagnosticCheckedSource==nil||
      !a.DiagnosticCheckedSource.Complete||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0||report.Emission!=nil{
    t.Fatal("different exact source/ordinary graph distinction")
   }
   focus:=a.DiagnosticCheckedSource.FocusedSourceCalls
   if focus==nil||!focus.Complete||focus.Root!=id||len(focus.Bodies)!=2||
      focus.Bodies[1].ID!="go.func/v1:example.test/base/child#Build"||len(focus.Sites)!=8||focus.LocalBody==nil{t.Fatalf("different exact checked finite source focus: %+v",focus)}
   local:=focus.LocalBody
   if tc.reason!=""{
    if local.Status!="refused"||local.FunctionClosure!=nil||!strings.Contains(local.Failure,tc.reason){
     t.Fatalf("different checked adjacent refusal %q: %+v",tc.reason,local)
    };return
   }
   r:=local.FunctionClosure
   if local.Status!="local_function_closure_checked"||r==nil||local.StartupExpanded||local.EmissionAuthority||local.Fragment!=nil||r.StartupAuthority||r.EmissionAuthority||
      len(r.Bodies)!=2||len(r.StockCalls)!=2||len(r.Constants)!=1||len(r.ArgumentSources)!=3{t.Fatalf("different actual finite source/IR receipt: %+v",local)}
   root,child:=r.Bodies[0],r.Bodies[1]
   if root.Declaration!=focus.Bodies[0]||child.Declaration!=focus.Bodies[1]||root.Instance==0||child.Instance==0||
      root.Instance==child.Instance||root.Symbol==child.Symbol||root.Entry==0||child.Entry==0||
      len(root.FormalRows)!=3||len(child.FormalRows)!=3||r.DirectCall.Target!=child.Instance||r.DirectCall.TargetSymbol!=child.Symbol||
      root.Operations["call"]!=1||root.Operations["append"]!=1||child.Operations["call"]!=2||child.Operations["method_ref"]!=2||
      child.Operations["make"]!=1||child.Operations["copy"]!=1||child.Operations["slice_view"]!=3||len(child.Branches)!=1||len(child.Returns)!=1{
    t.Fatalf("different actual finite direct function/byte operations: %+v",r)
   }
   for i,a:=range r.ArgumentSources{
    frame,block,index,values:=root.Instance,r.DirectCall.Block,r.DirectCall.Index,r.DirectCall.Inputs
    if i>0{stock:=r.StockCalls[i-1];frame,block,index,values=stock.Frame,stock.Block,stock.Index,stock.Inputs}
    if a.Frame!=frame||a.Block!=block||a.Index!=index||!slices.Equal(a.Values,values)||len(a.Sources)!=len(values){t.Fatal("different exact checked argument source receipt")}
    for j,s:=range a.Sources{if !s.Known||s.End<=s.Start||j>0&&s.Start<a.Sources[j-1].End{t.Fatal("different actual ordered source argument spans")}}
   }
   first,second:=r.StockCalls[0],r.StockCalls[1]
   if first.Frame!=child.Instance||second.Frame!=child.Instance||first.Little||!second.Little||first.Width!=4||second.Width!=8||
      first.Instance==second.Instance||first.ReceiverPlace==second.ReceiverPlace||first.Callable==second.Callable||
      first.Site.Name!="PutUint32"||second.Site.Name!="PutUint64"||first.Site.Indirect||second.Site.Indirect||
      len(first.Inputs)!=2||len(second.Inputs)!=2||len(first.Site.Selection)!=1||len(second.Site.Selection)!=1||
      first.Site.Selection[0]!=4||second.Site.Selection[0]!=7||r.Constants[0].Name!="suffix"||r.Constants[0].Value!=`"bounded-neutral"`{
    t.Fatalf("different exact canonical stock/immutable constant receipts: %+v",r)
   }
  })
 }
}

// Structural type verification intentionally accepts either ordering of
// two dominating same-typed SSA operands. The source proof must not.
func TestTypedIRFiniteByteArgumentCustodyRejectsSameTypeSwaps(t *testing.T){
 const src=`package main
func sink(dst,left,right []byte,a,b uint32) []byte { return dst }
func caller(dst []byte,a,b uint32) []byte {
 return sink(dst,dst[:2],dst[2:4],a,b)
}
func main(){ _=caller([]byte{1,2,3,4},1,2) }
`
 p:=diagnosticCheckedCommand(t,src)
 b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
 var f *IRFunction
 for _,frame:=range p.Functions{if frame.Decl!=nil&&frame.Decl.Name.Name=="caller"{if f!=nil{t.Fatal("duplicate checked caller frame")};f=frame}}
 if f==nil||!typedIRDiagnosticPristine(f){t.Fatal("missing original checked caller shell")}
 if e=lowerIRFunction(p,b,f);e!=nil{t.Fatal(e)}
 if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal(e)}
 var call *ast.CallExpr
 ast.Inspect(f.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.CallExpr);ok{if call!=nil{t.Fatal("unexpected original source call")};call=x};return true})
 if call==nil{t.Fatal("missing exact checked source call")}
 get:=func(frame *IRFunction)(typedIRArchiveClosureOp,map[IRValueID]typedIRArchiveClosureOp){
  var point typedIRArchiveClosureOp;producers:=map[IRValueID]typedIRArchiveClosureOp{}
  for i:=1;i<len(frame.Blocks);i++{block:=&frame.Blocks[i];for j:=range block.Instrs{
   op:=&block.Instrs[j];row:=typedIRArchiveClosureOp{block:block.ID,index:j,row:op}
   if op.Op==IRCall&&op.Span==p.SpanNode(call){if point.row!=nil{t.Fatal("duplicate actual checked call")};point=row}
   for _,id:=range op.Results{if producers[id].row!=nil{t.Fatal("duplicate actual SSA producer")};producers[id]=row}
  }}
  if point.row==nil||len(point.row.Inputs)!=5{t.Fatal("missing exact original physical argument census")}
  return point,producers
 }
 point,producers:=get(f)
 owner:=p.SourcePackage(f.Package)
 spans,e:=typedIRArchiveCrossVerifyArguments(p,b,f,owner,call,point,producers)
 if e!=nil||len(spans)!=5{t.Fatalf("actual checked source operand proof refused: %v",e)}
 for _,pair:=range [][2]int{{1,2},{3,4}}{
  copied:=*f
  copied.Blocks=append([]IRBlock(nil),f.Blocks...)
  block:=&copied.Blocks[point.block]
  block.Instrs=append([]IRInstr(nil),block.Instrs...)
  op:=&block.Instrs[point.index]
  op.Inputs=append([]IRValueID(nil),op.Inputs...)
  i,j:=pair[0],pair[1]
  op.Inputs[i],op.Inputs[j]=op.Inputs[j],op.Inputs[i]
  if e=verifyTypedIRFunction(p,&copied);e!=nil{t.Fatalf("same-type swapped receipt is not ordinary typed IR: %v",e)}
  swapped,defs:=get(&copied)
  if result,e:=typedIRArchiveCrossVerifyArguments(p,b,&copied,owner,call,swapped,defs);e==nil||result!=nil||
      !strings.Contains(e.Error(),"different original argument physical producer/source order"){
   t.Fatalf("same-type swapped source operand not specifically refused: %+v %v",result,e)
  }
 }
}
