package compiler

import(
 "encoding/json"
 "go/ast"
 "go/constant"
 "go/types"
 "os"
 "path/filepath"
 "runtime"
 "reflect"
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
  {"nested_nil",strings.Replace(parent,"child.Build(dst,a,b)","child.Build(nil,a,b)",1),child,"",false},
  {"nested_make",strings.Replace(parent,"child.Build(dst,a,b)","child.Build(make([]byte,len(dst),cap(dst)),a,b)",1),child,"",false},
  {"nested_spread",strings.Replace(parent,"child.Build(dst,a,b)","child.Build(append(dst,dst...),a,b)",1),child,"",false},
  {"nested_copy",strings.Replace(parent,"child.Build(dst,a,b)","child.Build(dst,uint32(copy(dst,dst)),b)",1),child,"",false},
  {"constant_string_len",parent,strings.Replace(child,"base:=len(dst)","var n int=len(string(\"\\xc3\\xa9\"))\n base:=len(dst)+n-n",1),"",false},
  {"fragment_refused",parent,child,"source-only",true},
  {"fragment_heap",parent,child,"",true},
  {"fragment_heap_nested_nil",strings.Replace(parent,"child.Build(dst,a,b)","child.Build(nil,a,b)",1),child,"",true},
  {"fragment_heap_nested_make",strings.Replace(parent,"child.Build(dst,a,b)","child.Build(make([]byte,len(dst),cap(dst)),a,b)",1),child,"",true},
  {"fragment_heap_nested_spread",strings.Replace(parent,"child.Build(dst,a,b)","child.Build(append(dst,dst...),a,b)",1),child,"",true},
  {"fragment_heap_nested_copy",strings.Replace(parent,"child.Build(dst,a,b)","child.Build(dst,uint32(copy(dst,dst)),b)",1),child,"",true},
  {"fragment_heap_clean",parent,child,"",true},
  {"foreign_value",parent,strings.Replace(child,"func Build(","var Extra byte=1\nfunc Build(",1),"unregistered global or foreign value",false},
  {"stock_alias",parent,strings.Replace(strings.Replace(child,"func Build(","var Alias=binary.BigEndian\nfunc Build(",1),"binary.BigEndian.PutUint32","Alias.PutUint32",1),"canonical qualified owner",false},
  {"package_string_not_literal",strings.Replace(parent,`"bounded-neutral"`,`"bounded-"+"neutral"`,1),child,"same-file immutable literal",false},
 }{
  t.Run(tc.name,func(t *testing.T){
   childText:=tc.child
   heap:=strings.HasPrefix(tc.name,"fragment_heap")
   clean:=tc.name=="fragment_heap_clean"
   parentText:=tc.parent;if clean{parentText=strings.Replace(parentText,"//go:noinline\n","",1)}
   if tc.name=="foreign_value"{childText=strings.Replace(childText,"dst[base]='q'","dst[base]=Extra",1)}
   app:=archiveTestMakeFixture(t,archiveTestVariation{base:archiveTestBase,main:archiveTestMain,
    baseMembers:[]archiveTestMember{{"cross_owner_root.go",parentText},{"child/child.go",childText}}})
   out,diag:=filepath.Join(workspace,tc.name),filepath.Join(workspace,tc.name+".json")
   id:="go.func/v1:example.test/base#Join"
   os.Args=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
    "--diagnostics",diag,"--diagnostic-scope","selected","--archive-source-module-limit","24",
    "--archive-admission-census-only","--archive-admission-focus",id,"--archive-admission-local-body"}
   if tc.fragment{os.Args=append(os.Args,"--archive-admission-local-fragment")}
   if heap{os.Args=append(os.Args,"--archive-admission-local-fragment-append-profile",heapMode)}
   log,e:=os.Create(filepath.Join(workspace,tc.name+".stderr"));if e!=nil{t.Fatal(e)}
   oldStderr:=os.Stderr;code:=0
   func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();code=Run()}()
   if e=log.Close();e!=nil{t.Fatal(e)}
   raw,e:=os.ReadFile(filepath.Join(workspace,tc.name+".stderr"));if e!=nil{t.Fatal(e)}
   var reject Reject
   reason:="unproved selected source directive"
   if clean{reason="explicit focused local fragment report-only observation; normal source preflight complete"}
   if code!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||!strings.Contains(reject.Detail,reason){
    t.Fatalf("different report-only normal refusal: %d %s",code,raw)
   }
   if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private function proof emitted a project")}
   raw,e=os.ReadFile(diag);if e!=nil{t.Fatal(e)}
   var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
   a:=report.ArchiveAdmission
   if a==nil||!a.Complete||a.TypecheckStarted||a.DiagnosticFragmentOnlyStop!=clean||a.NormalFailure!=reject.Detail||a.DiagnosticCheckedSource==nil||
      !a.DiagnosticCheckedSource.Complete||report.GraphState!="not_built"||len(report.Functions)!=0||len(report.OverrideCandidates)!=0||report.Emission!=nil{
    t.Fatal("different exact source/ordinary graph distinction")
   }
   focus:=a.DiagnosticCheckedSource.FocusedSourceCalls
   variant:=strings.TrimPrefix(tc.name,"fragment_heap_")
   wantSites:=8
   switch variant{case "constant_string_len","nested_copy":wantSites=10;case "nested_make":wantSites=11;case "nested_spread":wantSites=9}
   if focus==nil||!focus.Complete||focus.Root!=id||len(focus.Bodies)!=2||
      focus.Bodies[1].ID!="go.func/v1:example.test/base/child#Build"||len(focus.Sites)!=wantSites||focus.LocalBody==nil{t.Fatalf("different exact checked finite source focus: %+v",focus)}
   local:=focus.LocalBody
   if tc.reason!=""{
    if local.Status!="refused"||local.FunctionClosure!=nil||!strings.Contains(local.Failure,tc.reason){
     t.Fatalf("different checked adjacent refusal %q: %+v",tc.reason,local)
    };return
   }
   r:=local.FunctionClosure
   if local.Status!="local_function_closure_checked"||r==nil||local.StartupExpanded||local.EmissionAuthority||!heap&&local.Fragment!=nil||r.StartupAuthority||r.EmissionAuthority||
      len(r.Bodies)!=2||len(r.StockCalls)!=2||len(r.Constants)!=1||len(r.ArgumentSources)!=3{t.Fatalf("different actual finite source/IR receipt: %+v",local)}
   root,child:=r.Bodies[0],r.Bodies[1]
   rootAppend:=1;if variant=="nested_spread"{rootAppend=2}
   if root.Declaration!=focus.Bodies[0]||child.Declaration!=focus.Bodies[1]||root.Instance==0||child.Instance==0||
      root.Instance==child.Instance||root.Symbol==child.Symbol||root.Entry==0||child.Entry==0||
      len(root.FormalRows)!=3||len(child.FormalRows)!=3||r.DirectCall.Target!=child.Instance||r.DirectCall.TargetSymbol!=child.Symbol||
      root.Operations["call"]!=1||root.Operations["append"]!=rootAppend||child.Operations["call"]!=2||child.Operations["method_ref"]!=2||
      child.Operations["make"]!=1||child.Operations["copy"]!=1||child.Operations["slice_view"]!=3||len(child.Branches)!=1||len(child.Returns)!=1{
    t.Fatalf("different actual finite direct function/byte operations: %+v",r)
   }
   // The actual checked package tag reaches append as an untyped
   // string constant, rather than a fabricated byte slice or coerced
   // typed string. The existing byte-string arm must handle this type.
   var tagValue IRValueID
   for _,op:=range root.InstructionRows{if op.Op=="append"&&op.Spread&&len(op.Inputs)==2{
    for _,v:=range root.ValueRows{if v.ID==op.Inputs[1]&&v.Type=="untyped string"{
     if tagValue!=0{t.Fatal("duplicate actual checked string spread")}
     tagValue=op.Inputs[1]
    }}
   }}
   // These are actual two-owner source receipts, not only the direct
   // operand helper fixture. Distinguish each nested producer at the
   // physical direct child argument slot.
   if strings.HasPrefix(variant,"nested_"){
    slot:=0;want:=""
    switch variant{case "nested_nil":want="zero";case "nested_make":want="make";case "nested_spread":want="append";case "nested_copy":slot=1;want="convert"}
    if want==""{t.Fatal("unknown qualified nested source variant")}
    producers:=map[IRValueID]typedIRArchiveLocalIRInstruction{}
    for _,op:=range root.InstructionRows{for _,id:=range op.Results{if _,ok:=producers[id];ok{t.Fatal("duplicate actual nested producer")};producers[id]=op}}
    actual:=producers[r.DirectCall.Inputs[slot]]
    if actual.Op!=want||!actual.Span.Known{t.Fatalf("different actual checked cross-owner nested producer: %+v",actual)}
    switch variant{
    case "nested_nil":
     if len(actual.Inputs)!=0||len(actual.Places)!=0{t.Fatal("different actual contextual zero receipt")}
    case "nested_make":
     if len(actual.Inputs)!=2||producers[actual.Inputs[0]].Op!="len"||producers[actual.Inputs[1]].Op!="cap"{t.Fatal("different actual nested allocation extent")}
    case "nested_spread":
     if !actual.Spread||len(actual.Inputs)!=2||actual.Inputs[0]==actual.Inputs[1]{t.Fatal("different actual nested spread operands")}
    case "nested_copy":
     if len(actual.Inputs)!=1||producers[actual.Inputs[0]].Op!="copy"{t.Fatal("different checked nested copy conversion")}
    }
   }
   checkedTag:=0
   for _,v:=range root.ValueRows{if v.ID==tagValue&&v.Type=="untyped string"{checkedTag++}}
   if tagValue==0||checkedTag!=1{t.Fatal("different actual checked untyped string append operand")}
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
   if tc.name=="constant_string_len"{
    folded:=0
    for _,edge:=range focus.Sites{
     if edge.Site.Kind!="builtin"||edge.Site.Name!="len"||edge.Site.SHA256!=externalSHA([]byte(`len(string("\xc3\xa9"))`)){continue}
     for _,op:=range child.InstructionRows{
      if op.Op=="const"&&op.Span.Known&&op.Span.Start==edge.Site.Start&&op.Span.End==edge.Site.End&&op.ScalarConstant=="2"&&
         len(op.Inputs)==0&&len(op.Places)==0&&op.Symbol==0&&len(op.Results)==1{folded++}
     }
    }
    if folded!=1||child.Operations["len"]!=1{t.Fatal("different actual folded typed constant string byte length or dynamic length preservation")}
   }
   if strings.HasPrefix(tc.name,"fragment_heap_nested_"){
    if a.DiagnosticLocalFragmentAppendProfile!=heapMode||!a.DiagnosticLocalFragment||local.Fragment==nil||
       local.Fragment.Status!="refused"||!strings.Contains(local.Fragment.Failure,"new checked nested/direct nil argument profile is source-only")||
       local.Fragment.FunctionClosureReceipt!=nil||local.Fragment.Receipt!=nil||local.Fragment.MethodReceipt!=nil||local.Fragment.SearchMethodReceipt!=nil||
       local.Fragment.EndianAppendReceipt!=nil||local.Fragment.ClosureReceipt!=nil{
      t.Fatalf("new source-only argument acquired a private renderer receipt: %+v",local.Fragment)
    }
    return
   }
   if heap{
    if a.DiagnosticLocalFragmentAppendProfile!=heapMode||!a.DiagnosticLocalFragment||local.Fragment==nil||
       local.Fragment.Status!="fragment_rendered"||local.Fragment.Failure!=""||local.Fragment.FunctionClosureReceipt==nil||
       local.Fragment.Receipt!=nil||local.Fragment.MethodReceipt!=nil||local.Fragment.SearchMethodReceipt!=nil||
       local.Fragment.EndianAppendReceipt!=nil||local.Fragment.ClosureReceipt!=nil{
     t.Fatalf("different exact report-only private two-owner fragment observation: %+v",local.Fragment)
    }
    emitted:=local.Fragment.FunctionClosureReceipt
    if emitted.Schema!="go2rust-focused-private-two-owner-byte-fragment/v1"||emitted.StartupAuthority||emitted.ApplicationAuthority||
       len(emitted.Bodies)!=2||len(emitted.Records)!=2||!reflect.DeepEqual(emitted.StockCalls,r.StockCalls)||
       emitted.HeapProfile!=heapMode||emitted.HeapReceipt==""||emitted.HeapReceiptSHA256!=externalSHA([]byte(emitted.HeapReceipt))||
       emitted.TypesRustSHA256!=externalSHA([]byte(emitted.TypesRust))||len(emitted.StockSources)!=len(typedIREndianSourceFiles()){
     t.Fatalf("different actual complete emitted source/stock/heap custody: %+v",emitted)
    }
    for _,x:=range typedIREndianSourceFiles(){if emitted.StockSources[x.file]!=x.sum{t.Fatal("different exact stock source hash")}}
    if !typedIRStockInventorySameSet(emitted.StockSelectedGoFiles,[]string{"binary.go","native_endian_little.go","varint.go"})||
       !typedIRStockInventorySameSet(emitted.StockCompiledGoFiles,emitted.StockSelectedGoFiles){t.Fatal("different exact selected stock source roster")}
    var heapProof struct{Profile string `json:"profile"`;Flag string `json:"oracle_go_flag"`;Sources map[string]string `json:"go_source_sha256"`}
    if json.Unmarshal([]byte(emitted.HeapReceipt),&heapProof)!=nil||heapProof.Profile!=heapMode||heapProof.Flag!=heapBuildFlag||
       !reflect.DeepEqual(heapProof.Sources,heapSources){t.Fatal("different actual authenticated heap source receipt")}
    wantTypes:=map[string]bool{"encoding/binary.bigEndian":true,"encoding/binary.littleEndian":true}
    names:=map[string]bool{}
    for _,record:=range emitted.Records{
     if !wantTypes[record.GoType]||record.GoOwner!="encoding/binary"||record.RustName==""||names[record.RustName]{t.Fatal("different actual nominal stock record roster")}
     delete(wantTypes,record.GoType);names[record.RustName]=true
     raw:="#[allow(non_camel_case_types)]\n#[derive(Clone, Default)]\npub struct "+record.RustName+" {\n}\n"
     if record.RustSHA256!=externalSHA([]byte(raw))||!strings.Contains(emitted.TypesRust,raw){t.Fatal("different actual empty nominal stock record renderer")}
    }
    aBody,bBody:=emitted.Bodies[0],emitted.Bodies[1]
    for i,body:=range emitted.Bodies{
     if body.Declaration!=focus.Bodies[i]||body.PackageModule==""||body.Symbol==""||body.SHA256!=externalSHA([]byte(body.Rust))||
        !strings.HasPrefix(body.Rust,"pub fn "+body.Symbol+"(")||len(body.Params)!=3||body.Result.RustType!="crate::go_memory::Slice<u8>"||
        body.Params[0].RustType!="crate::go_memory::Slice<u8>"||body.Params[1].RustType!="u32"||body.Params[2].RustType!="u64"{
      t.Fatalf("different actual ordinary private function ABI: %+v",body)
     }
    }
    if aBody.PackageModule==bBody.PackageModule||strings.Count(aBody.Rust,"crate::"+bBody.PackageModule+"::"+bBody.Symbol+"(")!=1||
       strings.Count(aBody.Rust,".append_values(")!=1||strings.Count(bBody.Rust,".to_be_bytes()")!=1||strings.Count(bBody.Rust,".to_le_bytes()")!=1{
     t.Fatal("different actual two-owner ordinary Rust renderer")
    }
    assets:=map[string]string{}
    for _,asset:=range emitted.RuntimeAssets{if _,ok:=assets[asset.Path];ok{t.Fatal("duplicate actual runtime asset")};assets[asset.Path]=asset.SHA256}
    if assets["go_memory.rs"]!=externalSHA([]byte(genericMemoryRuntime))||assets["go_callable.rs"]!=externalSHA(typedIRCallableRuntime()){
     t.Fatal("different actual ordinary runtime assets")
    }
    delete(assets,"go_memory.rs");delete(assets,"go_callable.rs")
    for path,hash:=range assets{if path!="typed_ir_runtime.rs"||hash!=externalSHA([]byte(typedIRRustRuntime)){t.Fatal("unregistered actual runtime asset")}}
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

// The actual checked folded source is ordinary valid typed IR. Copies
// with a wrong value, result type, source extent, or extra operand
// cannot acquire the private folded-length receipt.
func TestTypedIRFiniteByteFoldedStringLengthCustody(t *testing.T){
 const src=`package main
func original() int { var n int=len(string("\xc3\xa9"));return n }
func main(){ _=original() }
`
 p:=diagnosticCheckedCommand(t,src)
 b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
 var f *IRFunction
 for _,frame:=range p.Functions{if frame.Decl!=nil&&frame.Decl.Name.Name=="original"{f=frame}}
 if f==nil||!typedIRDiagnosticPristine(f){t.Fatal("missing actual checked folded fixture shell")}
 if e=lowerIRFunction(p,b,f);e!=nil{t.Fatal(e)}
 if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal(e)}
 owner:=p.SourcePackage(f.Package)
 var call *ast.CallExpr
 ast.Inspect(f.Body,func(n ast.Node)bool{if x,ok:=n.(*ast.CallExpr);ok{
  if id,ok:=x.Fun.(*ast.Ident);ok&&owner.Info.Uses[id]==types.Universe.Lookup("len"){call=x}
 };return true})
 if call==nil||len(call.Args)!=1{t.Fatal("missing actual canonical checked length source")}
 span:=p.SpanNode(call)
 var op *IRInstr
 for i:=1;i<len(f.Blocks);i++{for j:=range f.Blocks[i].Instrs{
  x:=&f.Blocks[i].Instrs[j]
  if x.Op==IRConst&&x.Span==span{if op!=nil{t.Fatal("duplicate actual folded value")};op=x}
 }}
 if op==nil||len(op.Results)!=1{t.Fatal("missing actual folded checked IR constant")}
 actualType:=p.Types[f.Values[op.Results[0]].Type].Go
 tv,arg:=owner.Info.Types[call],owner.Info.Types[call.Args[0]]
 if !typedIRArchiveCrossFoldedStringLength(tv,arg,span,*op,actualType){t.Fatal("actual checked two-byte string length receipt refused")}
 wrongValue:=*op;wrongValue.Constant=constant.MakeInt64(1)
 wrongSource:=*op;wrongSource.Span.Start++
 wrongInput:=*op;wrongInput.Inputs=[]IRValueID{op.Results[0]}
 wrongChecked:=arg;wrongChecked.Value=nil
 if typedIRArchiveCrossFoldedStringLength(tv,arg,span,wrongValue,actualType)||
    typedIRArchiveCrossFoldedStringLength(tv,arg,span,wrongSource,actualType)||
    typedIRArchiveCrossFoldedStringLength(tv,arg,span,wrongInput,actualType)||
    typedIRArchiveCrossFoldedStringLength(tv,arg,span,*op,types.Typ[types.Uint32])||
    typedIRArchiveCrossFoldedStringLength(tv,wrongChecked,span,*op,actualType){
  t.Fatal("different checked value/type/source/operand accepted folded receipt")
 }
}

// The old heap admission and the byte-only special rule remain exact.
// Both actual source frames are ordinarily typed/verified; the nonbyte
// adverse case is a copied physical renderer boundary, not legal Go
// source or a claim that the ordinary verifier accepts that copy.
func TestTypedIRUntypedStringSpreadRetainsHeapAndByteGuards(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned archive source/profile")}
 archiveTestProfile(t)
 const src=`package main
const suffix="neutral"
func bytesOnly(dst []byte) []byte { return append(dst,suffix...) }
func wide(dst,tail []uint16) []uint16 { return append(dst,tail...) }
func main(){ _=bytesOnly(nil);_=wide(nil,nil) }
`
 p:=diagnosticCheckedCommand(t,src)
 b,e:=prepareTypedIRReachableFunctions(p);if e!=nil{t.Fatal(e)}
 var byteFrame,wideFrame *IRFunction
 for _,f:=range p.Functions{if f.Decl!=nil{
  switch f.Decl.Name.Name{case "bytesOnly":byteFrame=f;case "wide":wideFrame=f}
 }}
 if byteFrame==nil||wideFrame==nil||p.Compiler.heapClasses!=""{t.Fatal("missing actual ordinary source/empty heap state")}
 find:=func(f *IRFunction)typedIRArchiveClosureOp{
  if !typedIRDiagnosticPristine(f){t.Fatal("different actual pristine checked source frame")}
  if e:=lowerIRFunction(p,b,f);e!=nil{t.Fatal(e)}
  if e:=verifyTypedIRFunction(p,f);e!=nil{t.Fatal(e)}
  var point typedIRArchiveClosureOp
  for i:=1;i<len(f.Blocks);i++{block:=&f.Blocks[i];for j:=range block.Instrs{
   op:=&block.Instrs[j]
   if op.Op==IRAppend{if point.row!=nil{t.Fatal("duplicate actual checked append")};point=typedIRArchiveClosureOp{block:block.ID,index:j,row:op}}
  }}
  if point.row==nil||!point.row.Spread||len(point.row.Inputs)!=2{t.Fatal("missing actual spread append")}
  return point
 }
 bp,wp:=find(byteFrame),find(wideFrame)
 stringType:=byteFrame.Values[bp.row.Inputs[1]].Type
 if !types.Identical(p.Types[stringType].Go,types.Typ[types.UntypedString]){
  t.Fatal("missing actual untyped string spread operand")
 }
 be:=irRustEmitter{p:p,fn:byteFrame,block:bp.block,instructionIndex:bp.index}
 if _,handled,e:=be.memoryAppend(*bp.row);!handled||e==nil||!strings.Contains(e.Error(),"needs the authenticated Go target heap-growth profile"){
  t.Fatalf("untyped string spread acquired an unproved default heap profile: %v",e)
 }
 raw,e:=typedIRGoOutput(p.Compiler.root,"env","-json","GOVERSION","GOOS","GOARCH","GOAMD64","GOEXPERIMENT","GOFLAGS","GOROOT","CGO_ENABLED")
 var env map[string]string
 if e!=nil||json.Unmarshal(raw,&env)!=nil{t.Fatalf("actual Go target profile unavailable: %v",e)}
 classes,receipt,flag,root,e:=verifiedHeapProfileFromEnvironment(heapMode,env)
 if e!=nil||classes==""||len(receipt)==0||flag!=heapBuildFlag{t.Fatalf("actual authenticated heap source unavailable: %v",e)}
 p.Compiler.heapClasses,p.Compiler.heapGoRoot,p.Compiler.heapProfileName=classes,root,heapMode
 defer func(){p.Compiler.heapClasses,p.Compiler.heapGoRoot,p.Compiler.heapProfileName="","",""}()
 if code,handled,e:=be.memoryAppend(*bp.row);e!=nil||!handled||!strings.Contains(code,".append_values(")||
    !strings.Contains(code,"qualified_heap_capacity"){
  t.Fatalf("actual checked untyped byte string spread under pinned heap refused: %s %v",code,e)
 }
 we:=irRustEmitter{p:p,fn:wideFrame,block:wp.block,instructionIndex:wp.index}
 if code,handled,e:=we.memoryAppend(*wp.row);e!=nil||!handled||!strings.Contains(code,".append_slice("){
  t.Fatalf("existing actual nonbyte slice spread changed: %s %v",code,e)
 }
 copied:=*wideFrame;copied.Values=append([]IRValue(nil),wideFrame.Values...)
 copied.Values[wp.row.Inputs[1]].Type=stringType
 we.fn=&copied
 if _,handled,e:=we.memoryAppend(*wp.row);!handled||e==nil||!strings.Contains(e.Error(),"append spread slice element mismatch"){
  t.Fatalf("untyped string acquired nonbyte spread authority: %v",e)
 }
}
