package compiler

import(
 "encoding/json"
 "go/ast"
 "go/importer"
 "go/parser"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "runtime"
 "strings"
 "testing"
)
const typedIRMetadataNeutralSource=`package base
import "os"
type Cursor struct{File *os.File;Code uint32;Other *os.File}
func accept(code uint32,name string)bool{return code!=0&&name!=""}
func(c *Cursor) Ready()bool{
 if c==nil||c.File==nil{return false}
 return accept(c.Code,c.File.Name())
}
type Packet struct{Label string;Handle *os.File;Other *os.File}
func choose(name,label string)bool{return name<=label}
func(p *Packet) Ready()bool{
 if p==nil||p.Handle==nil{return false}
 return choose(p.Handle.Name(),p.Label)
}
func(p *Packet) WrongGuard()bool{
 if p==nil||p.Other==nil{return false}
 return choose(p.Handle.Name(),p.Label)
}
func Value()bool{var c *Cursor;var p *Packet;return c.Ready()||p.Ready()}
`
func TestTypedIRArchiveRootReadonlyMetadata(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source selection")}
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRMetadataNeutralSource,
  middle:"package middle\nimport \"example.test/base\"\nfunc Value()bool{return base.Value()}\n",
  main:"package main\nimport \"example.test/middle\"\nfunc main(){_=middle.Value()}\n"})
 fragments:=map[string]*typedIRFocusedRootCutFragmentReceipt{}
 for _,probe:=range []struct{name string;fragment,admit bool;file,scalar,operand int}{
  {"Cursor.Ready",false,true,0,1,1},{"Packet.Ready",false,true,1,0,0},{"Cursor.Ready",true,true,0,1,1},{"Packet.Ready",true,true,1,0,0},{"Packet.WrongGuard",false,false,0,0,0},{"Packet.WrongGuard",true,false,0,0,0},
 }{
  label:=probe.name;if probe.fragment{label+="-fragment"}
  t.Run(label,func(t *testing.T){
   root:="go.method/v1:example.test/base#"+probe.name
   work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
   out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
   args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
    "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
    "--archive-admission-focus",root,"--archive-admission-focus-cut-local-ir"}
   if probe.fragment{args=append(args,"--archive-admission-focus-cut-fragment")}
   oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
   log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
   oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}();if e=log.Close();e!=nil{t.Fatal(e)}
   raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
   var reject Reject
   if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatal("different exact private method source stop",got,string(raw))}
   if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private metadata method emitted application")}
   raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
   var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
   a:=report.ArchiveAdmission
   if a==nil||a.TypecheckStarted||a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different private metadata source scope")}
   focus:=a.DiagnosticCheckedSource.FocusedSourceCalls;ir:=focus.RootCutLocalIR
   if !focus.CompleteRootCutCensus||len(focus.CutDeclarations)!=1||len(focus.Sites)!=2||ir==nil||ir.Root!=root||ir.StartupExpanded||ir.EmissionAuthority||ir.ProviderAuthority{t.Fatal("different exact metadata source/IR scope",focus)}
   if !probe.admit{
    if ir.Status!="refused"||!strings.Contains(ir.Failure,"metadata receiver differs from guarded file field")||ir.Metadata!=nil||ir.Instructions!=0||ir.Fragment!=nil{t.Fatal("wrong guarded file acquired IR or fragment",ir)};return
   }
   m:=ir.Metadata
   if ir.Status!="local_ir_checked"||m==nil||len(ir.Calls)!=1||m.FileField!=probe.file||m.ScalarField!=probe.scalar||m.OuterMetadataOperand!=probe.operand||
    !m.Call.CallerOwned||m.Call.Site.Package!="os"||m.Call.Site.Name!="Name"||m.Call.Site.Receiver!="*os.File"||
    m.Call.Result!=ir.Calls[0].Inputs[probe.operand]||m.Call.ReceiverBase==0||m.Call.MethodValue==0||
    len(ir.InstructionRows)!=ir.Instructions||len(ir.PlaceRows)!=ir.Places||len(ir.ValueRows)!=ir.Values||len(ir.TerminatorRows)!=ir.Blocks{t.Fatal("different actual verified metadata local IR",ir)}
   if probe.fragment{
    if ir.Fragment==nil||ir.Fragment.Status!="fragment_rendered"||ir.Fragment.MetadataABI==nil||!reflect.DeepEqual(ir.Fragment.MetadataABI.Call,m.Call){t.Fatal("actual ordinary metadata fragment not admitted",ir.Fragment)}
    fragments[probe.name]=ir.Fragment
   }else if ir.Fragment!=nil{t.Fatal("unrequested metadata fragment")}
  })
 }
 if t.Failed(){return} // no native reference before both actual emitted roots and source refusals
 if len(fragments)!=2{t.Fatal("missing actual neutral metadata fragments")}
 typedIRReadonlyMetadataFreshNative(t,fragments)
}

// Independently use ordinary actual typed IR to challenge the guarded
// metadata proof. The positive archive fixture above separately tests
// the private selected SDK source, graph, and cut receipt.
func TestTypedIRReadonlyMetadataPhysicalControls(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 const source=`package main
import "os"
type Packet struct{Label string;Handle *os.File;Other *os.File}
func choose(name,label string)bool{return name==label}
func(p *Packet) probe()bool{
 if p==nil||p.Handle==nil{return false}
 return choose(p.Handle.Name(),p.Label)
}
func main(){var p *Packet;_=p.probe()}
`
 // Use the same checked Go SDK importer already used by the ordinary
 // stock tests, rather than the import-free diagnosticCheckedCommand
 // helper. Keep the actual ordinary verifier on the single locally
 // lowered root (as the production private diagnostic does), without
 // expanding imported os startup or treating the Name cut as native.
 rootPath:=t.TempDir();fs:=token.NewFileSet()
 file,e:=parser.ParseFile(fs,filepath.Join(rootPath,"program.go"),source,parser.SkipObjectResolution);if e!=nil{t.Fatal(e)}
 info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},
  Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},
  Scopes:map[ast.Node]*types.Scope{},Implicits:map[ast.Node]types.Object{},
  Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
 sizes:=types.SizesFor("gc","amd64")
 cfg:=types.Config{GoVersion:"go1.26",Sizes:sizes,Importer:importer.Default()}
 checked,e:=cfg.Check("arbitrary/diagnostics",fs,[]*ast.File{file},info);if e!=nil{t.Fatal(e)}
 pkg:=&Package{GoPackage:GoPackage{ImportPath:checked.Path(),Name:checked.Name(),Dir:rootPath},
  Type:checked,Info:info,Files:[]*ast.File{file},State:2}
 c:=&Compiler{root:rootPath,fs:fs,pkgs:map[string]*Package{checked.Path():pkg}}
 var decl *ast.FuncDecl
 for _,item:=range file.Decls{if d,ok:=item.(*ast.FuncDecl);ok&&d.Name.Name=="probe"{if decl!=nil{t.Fatal("ambiguous actual method")};decl=d}}
 if decl==nil{t.Fatal("missing actual method")}
 origin,ok:=info.Defs[decl.Name].(*types.Func);if !ok{t.Fatal("actual root method object")}
 raw:=typedIRArchiveDiagnosticPhysicalFile{"program.go",[]byte(source)}
 loader:=&typedIRLoader{c:c,sizes:sizes}
 row,e:=typedIRArchiveDiagnosticSourceDeclarationFor(loader,pkg,file,raw,decl,pkg.ImportPath);if e!=nil{t.Fatal(e)}
 root:=&typedIRArchiveFocusDecl{owner:pkg,decl:decl,origin:origin,file:file,raw:raw,fileSHA:externalSHA([]byte(source)),row:row}
 p:=&IRProgram{Compiler:c,Packages:make([]IRPackage,2),Files:make([]IRFile,1),Types:make([]IRType,1),
  Symbols:make([]IRSymbol,1),IntBits:64,GoSizes:sizes,StockPaths:map[string]bool{},
  packageIDs:map[*types.Package]IRPackageID{checked:1},fileIDs:map[*ast.File]IRFileID{file:1},
  symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
 p.Packages[1]=IRPackage{ID:1,Path:pkg.ImportPath,Name:pkg.Name,Source:pkg,Files:[]IRFileID{1}}
 p.Files=append(p.Files,IRFile{ID:1,Package:1,Path:raw.logical,Physical:filepath.Join(rootPath,"program.go"),Source:[]byte(source),AST:file})
 scope:=&typedIRArchiveFocusLocalScope{program:p,root:root}
 graph,e:=buildTypedIRInstanceGraphWithFocusedLocal([]*Package{pkg},[]typedIRRoot{{Func:origin}},nil,nil,nil,nil,scope);if e!=nil{t.Fatal(e)}
 b,e:=newTypedIRInstanceBindings(p,graph);if e!=nil{t.Fatal(e)}
 if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
 scratch:=&typedIRBodyDiagnosticScratch{p:p,b:b,focusedExtent:scope}
 result,e:=scratch.probeFocusedMethod(scope);if e!=nil||result.failure!=nil{t.Fatal("actual single-root ordinary lowering",e,result.failure)}
 f:=result.function
 if result.stage!="local_ir_checked"||f==nil||f.Body!=decl.Body||len(p.Functions)!=1||p.Functions[0]!=f||p.Entry!=0||len(p.InitPackages)!=0{
  t.Fatal("different exact single-root checked method frame")
 }
 if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal(e)}
 guard:=f.Body.List[0].(*ast.IfStmt);logical:=guard.Cond.(*ast.BinaryExpr);left:=logical.X.(*ast.BinaryExpr);right:=logical.Y.(*ast.BinaryExpr)
 ret:=f.Body.List[1].(*ast.ReturnStmt);outer:=ret.Results[0].(*ast.CallExpr);inner:=outer.Args[0].(*ast.CallExpr);selector:=inner.Fun.(*ast.SelectorExpr)
 selection:=info.Selections[selector];method,ok:=selection.Obj().(*types.Func);if !ok{t.Fatal("exact actual SDK checked method")}
 sdk,e:=os.ReadFile(filepath.Join(runtime.GOROOT(),"src","os","file.go"));if e!=nil{t.Fatal(e)}
 if len(sdk)!=30167||externalSHA(sdk)!="85a4adcd383c9947d6133b65ccd01e95b68ce1d07b8474b7b7aad8ca9f3b8139"||externalSHA(sdk[2015:2061])!="864ada6f103e2f3a0e490ea8b4490dde145a1f493e6032a738ebf993182efdc1"||string(sdk[2015:2061])!="func (f *File) Name() string { return f.name }"{t.Fatal("different actual pinned SDK Name bytes")}
 m:=&typedIRArchiveRootMetadataSource{root:&typedIRArchiveFocusDecl{owner:pkg,decl:f.Decl,origin:origin},method:method,call:inner,outer:outer,
  guard:guard,logical:logical,left:left,right:right,recv:left.X.(*ast.Ident),guardField:right.X.(*ast.SelectorExpr),callField:selector.X.(*ast.SelectorExpr),
  scalarField:outer.Args[1].(*ast.SelectorExpr),falseReturn:guard.Body.List[0].(*ast.ReturnStmt),finalReturn:ret,operand:0,
  site:typedIRArchiveDiagnosticFocusedCall{Site:typedIRArchiveDiagnosticSourceCall{Selection:selection.Index(),Indirect:selection.Indirect()}},sourceSHA:externalSHA(sdk),declSHA:externalSHA(sdk[2015:2061])}
 type frameReceipt struct{proof *typedIRArchiveRootMetadataReceipt;outer,inner *IRInstr;block IRBlockID;fields map[IRPlaceID]typedIRArchiveRootCutField;points map[IRValueID]typedIRArchiveRootCutProducer}
 prove:=func()(frameReceipt,error){
  points:=map[IRValueID]typedIRArchiveRootCutProducer{};fields:=map[IRPlaceID]typedIRArchiveRootCutField{}
  fieldNodes:=map[IRSpan]*ast.SelectorExpr{p.SpanNode(m.guardField):m.guardField,p.SpanNode(m.callField):m.callField,p.SpanNode(m.scalarField):m.scalarField}
  for _,pl:=range f.Places[1:]{if pl.Kind==IRPlaceField{
   node:=fieldNodes[pl.Span];if node==nil{t.Fatal("unproved ordinary field place")}
   sel:=info.Selections[node];fields[pl.ID]=typedIRArchiveRootCutField{expr:node,field:sel.Obj().(*types.Var),ordinal:sel.Index()[0]}
  }}
  var a,z *IRInstr;var callBlock,outerBlock IRBlockID;var callAt,outerAt int
  for j:=1;j<len(f.Blocks);j++{block:=&f.Blocks[j];for k:=range block.Instrs{
   op:=&block.Instrs[k]
   if op.Op==IRCall&&op.Span==p.SpanNode(inner){a,callBlock,callAt=op,block.ID,k}
   if op.Op==IRCall&&op.Span==p.SpanNode(outer){z,outerBlock,outerAt=op,block.ID,k}
   for _,id:=range op.Results{points[id]=typedIRArchiveRootCutProducer{op:*op,block:block.ID,index:k}}
  }}
  if a==nil||z==nil||callBlock!=outerBlock{t.Fatal("missing actual ordinary nested call source")}
  ref,ok:=b.Graph.Resolve(f.Instance,inner.Fun);if !ok{t.Fatal("actual method graph")}
  symbol,e:=b.FunctionSymbol(ref.Instance);if e!=nil{t.Fatal(e)}
  call,e:=m.callPhysical(p,b,f,callBlock,callAt,*a,points,fields,symbol,ref.Instance);if e!=nil{return frameReceipt{},e}
  direct:=typedIRArchiveRootCutIRCallRow{Site:typedIRArchiveDiagnosticSourceCall{Start:p.SpanNode(outer).Start},Instance:z.Instance,Symbol:z.Symbol,Block:outerBlock,Instruction:outerAt,
   Inputs:append([]IRValueID(nil),z.Inputs...),Results:append([]IRValueID(nil),z.Results...)}
  proof,e:=m.physical(p,f,points,fields,call,[]typedIRArchiveRootCutIRCallRow{direct})
  return frameReceipt{proof:proof,outer:z,inner:a,block:outerBlock,fields:fields,points:points},e
 }
 actual,e:=prove();if e!=nil||actual.proof==nil{t.Fatal("actual ordinary checked metadata proof",e)}
 reject:=func(reason string,restore func()){
  t.Helper();ordinary:=verifyTypedIRFunction(p,f);_,e:=prove();restore()
  if ordinary!=nil||e==nil||!strings.Contains(e.Error(),reason){t.Fatal("different ordinary-valid copied metadata refusal",reason,ordinary,e)}
  if verifyTypedIRFunction(p,f)!=nil{t.Fatal("restored ordinary metadata frame")};if r,e:=prove();e!=nil||r.proof==nil{t.Fatal("restored exact metadata physical proof",e)}
 }
 saved:=actual.outer.Inputs;actual.outer.Inputs=[]IRValueID{saved[1],saved[0]}
 reject("exact guarded nested metadata return continuation",func(){actual.outer.Inputs=saved})
 // Retarget the actual same-typed guarded field to a different field
 // while leaving its original Go source span and all SSA uses intact.
 var guardPlace *IRPlace
 for id,row:=range actual.fields{if row.expr==m.guardField{guardPlace=&f.Places[id]}}
 if guardPlace==nil||len(guardPlace.Field)!=1||guardPlace.Field[0]!=1{t.Fatal("missing actual guarded field ordinal")}
 field:=guardPlace.Field;guardPlace.Field=[]int{2}
 reject("exact short-circuit right nil predicate",func(){guardPlace.Field=field})
 branch:=&f.Blocks[actual.proof.ShortCircuit.Block].Term;targets:=branch.Targets;branch.Targets=[]IRBlockID{targets[1],targets[0]}
 reject("exact nil guard join",func(){branch.Targets=targets})
 // The two original scalar-field producers can be moved before the
 // earlier Name call, preserving both final outer operands. The
 // sampled source argument chronology, not ABI type, rejects it.
 block:=&f.Blocks[actual.block];original:=append([]IRInstr(nil),block.Instrs...)
 scalar:=actual.points[saved[1]]
 if len(scalar.op.Places)!=1{t.Fatal("different actual scalar field sample")}
 place:=f.Places[scalar.op.Places[0]];base:=actual.points[f.Places[place.Parent].Base]
 first:=actual.points[actual.proof.Call.ReceiverBase]
 if base.block!=actual.block||scalar.block!=actual.block||base.index+1!=scalar.index||first.index>=base.index{t.Fatal("different actual metadata/scalar order")}
 copied:=append([]IRInstr(nil),original[:first.index]...)
 copied=append(copied,original[base.index:scalar.index+1]...)
 copied=append(copied,original[first.index:base.index]...)
 copied=append(copied,original[scalar.index+1:]...);block.Instrs=copied
 reject("exact nested metadata argument execution chronology",func(){block.Instrs=original})
 // The ordinary renderer's sealed metadata binding independently
 // refuses a stale same-typed receipt from the actual earlier guard
 // field sample even when the physical root frame remains unchanged.
 current,e:=prove();if e!=nil||current.proof==nil{t.Fatal("restored actual checked metadata frame for renderer binding",e)}
 var earlierFile IRValueID
 for id,at:=range current.points{if at.op.Op==IRLoad&&at.op.Span==p.SpanNode(m.guardField){if earlierFile!=0{t.Fatal("duplicate earlier guard File sample")};earlierFile=id}}
 if earlierFile==0||earlierFile==current.proof.Call.ReceiverValue||f.Values[earlierFile].Type!=f.Values[current.proof.Call.ReceiverValue].Type{t.Fatal("missing distinct actual same-typed guard File sample")}
 bind:=func(proof *typedIRArchiveRootMetadataReceipt)(*typedIRFocusedRootCutMetadataABI,error){
  budget:=&typedIRArchiveFocusBudget{}
  render:=&typedIRFocusedRootCutFragment{p:p,f:f,cutCalls:map[typedIRFocusedRootCutSite]typedIRFocusedRootCutBinding{},methodRefs:map[typedIRFocusedRootCutSite]typedIRFocusedRootCutBinding{},original:map[typedIRFocusedRootCutSite]IRInstr{}}
  emitter:=irRustEmitter{p:p,fn:f,focusedRootCutFragment:render}
  abi:=func(id IRTypeID)(typedIRFocusedMethodFragmentABI,error){
   goText,e:=budget.typeText(p.Types[id].Go);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
   rust,e:=emitter.rustType(id);if e!=nil{return typedIRFocusedMethodFragmentABI{},e}
   return typedIRFocusedMethodFragmentABI{GoType:goText,RustType:rust},nil
  }
  return typedIRFocusedRootCutMetadataBinding(emitter,&typedIRArchiveFocusRootCutPlan{root:m.root,metadata:m},
   &typedIRArchiveRootCutIRReport{Metadata:proof},current.points,abi,typedIRRecoverCopiedInstruction,budget)
 }
 positive,e:=bind(current.proof);if e!=nil||positive==nil||!positive.matchesPointee(p,positive.OpaquePointee){t.Fatal("actual opaque metadata cut binding",e)}
 stale:=*current.proof;stale.Call.ReceiverValue=earlierFile
 bad,e:=bind(&stale)
 if verifyTypedIRFunction(p,f)!=nil||bad!=nil||e==nil||!strings.Contains(e.Error(),"exact sampled metadata method reference"){t.Fatal("accepted stale same-typed metadata emitter receipt",bad,e)}
 again,e:=bind(current.proof);if e!=nil||again==nil||!reflect.DeepEqual(again,positive){t.Fatal("restored actual opaque metadata cut binding",e)}
}

// This driver executes actual ordinary Go methods using test-local
// named pipe descriptors only. No data read/write or persistent file
// access; the original SDK File.Name samples its own real metadata.
// The Rust test supplies separate caller-owned opaque identity tokens.
const typedIRReadonlyMetadataNative=`package main
import("fmt";"os";"syscall";"example.test/base")
func named(s string)*os.File{
 r,w,e:=os.Pipe();if e!=nil{panic(e)}
 defer r.Close();defer w.Close()
 fd,e:=syscall.Dup(int(r.Fd()));if e!=nil{panic(e)}
 f:=os.NewFile(uintptr(fd),s);if f==nil{syscall.Close(fd);panic("named test-local descriptor")}
 return f
}
func main(){
 a:=named("alpha");defer a.Close()
 raw:=named(string([]byte{255,0,120}));defer raw.Close()
 empty:=named("");defer empty.Close()
 second:=named("alpha");defer second.Close()
 // The shared native oracle runs once with no arguments and splits
 // the ordered stdout into cursor then packet case transcripts.
 {
  var c *base.Cursor;fmt.Println("nil-root",c.Ready())
  fmt.Println("nil-file",(&base.Cursor{Other:a,Code:7}).Ready())
  fmt.Println("zero-code",(&base.Cursor{File:a,Code:0}).Ready())
  fmt.Println("empty-name",(&base.Cursor{File:empty,Code:7}).Ready())
  fmt.Println("raw-name",(&base.Cursor{File:raw,Code:9}).Ready())
  fmt.Println("second-identical",(&base.Cursor{File:second,Code:8}).Ready())
  fmt.Println("first-name",(&base.Cursor{File:a,Code:1}).Ready())
 }
 {
  var p *base.Packet;fmt.Println("nil-root",p.Ready())
  fmt.Println("nil-file",(&base.Packet{Other:a,Label:"alpha"}).Ready())
  fmt.Println("same-name",(&base.Packet{Handle:a,Label:"alpha"}).Ready())
  fmt.Println("different-name",(&base.Packet{Handle:a,Label:"beta"}).Ready())
  fmt.Println("name-greater",(&base.Packet{Handle:a,Label:"aardvark"}).Ready())
  fmt.Println("raw-match",(&base.Packet{Handle:raw,Label:string([]byte{255,0,120})}).Ready())
  fmt.Println("raw-mismatch",(&base.Packet{Handle:raw,Label:string([]byte{255,0,121})}).Ready())
  fmt.Println("raw-greater",(&base.Packet{Handle:raw,Label:string([]byte{255,0,119})}).Ready())
  fmt.Println("empty-match",(&base.Packet{Handle:empty}).Ready())
  fmt.Println("second-identical",(&base.Packet{Handle:second,Label:"alpha"}).Ready())
 }
}
`

const typedIRReadonlyMetadataCursorExpected="nil-root false\nnil-file false\nzero-code false\nempty-name false\nraw-name true\nsecond-identical true\nfirst-name true\n"
const typedIRReadonlyMetadataPacketExpected="nil-root false\nnil-file false\nsame-name true\ndifferent-name true\nname-greater false\nraw-match true\nraw-mismatch true\nraw-greater false\nempty-match true\nsecond-identical true\n"
const typedIRReadonlyMetadataRust=`
mod root;mod go_memory;mod go_callable;mod go_memory_types;mod go_root_cut_abi;
@RUNTIME@
use go_memory::Ptr;
use go_memory_types::{@ROOT_RECORD@,@TOKEN@};
use std::cell::{Cell,RefCell};
thread_local!{
 static TABLE: RefCell<Vec<(Ptr<@TOKEN@>,Vec<u8>,u32)>>=RefCell::new(Vec::new());
 static NAMES: RefCell<Vec<u32>>=RefCell::new(Vec::new());
 static DIRECT: Cell<u32>=Cell::new(0);
 static DIRECT_BYTES: RefCell<Vec<(Vec<u8>,Vec<u8>)>>=RefCell::new(Vec::new());
}
struct Adapter;
impl go_root_cut_abi::RootCuts for Adapter{
 fn @NAME@(receiver: Ptr<@TOKEN@>)->Vec<u8>{
  assert!(!receiver.is_nil());
  let (id,name)=TABLE.with(|table|{
   let rows=table.borrow();let mut matches=rows.iter().filter(|row|row.0.same(&receiver));
   let found=matches.next().expect("unregistered opaque caller identity");
   assert!(matches.next().is_none());(found.2,found.1.clone())
  });
  NAMES.with(|names|names.borrow_mut().push(id));name
 }
 fn @DIRECT@(@DIRECT_PARAMS@)->bool{
  DIRECT.with(|n|n.set(n.get()+1));@DIRECT_OBSERVATION@ @DIRECT_BODY@
 }
}
fn token(id:u32,name:&[u8])->Ptr<@TOKEN@>{
 let token=Ptr::new(@TOKEN@::default());
 TABLE.with(|table|{assert!(table.borrow().iter().all(|row|!row.0.same(&token)));table.borrow_mut().push((token.clone(),name.to_vec(),id))});
 token
}
fn check(label:&str,root:Ptr<@ROOT_RECORD@>,want:bool,identity:Option<u32>,arguments:Option<(Vec<u8>,Vec<u8>)>){
 NAMES.with(|names|names.borrow_mut().clear());DIRECT.with(|n|n.set(0));DIRECT_BYTES.with(|rows|rows.borrow_mut().clear());
 let actual=root::@ROOT@::<Adapter>(root);
 assert_eq!(actual,want,"{}",label);
 NAMES.with(|names|assert_eq!(*names.borrow(),identity.into_iter().collect::<Vec<_>>(),"metadata caller identity/reach {}",label));
 DIRECT.with(|n|assert_eq!(n.get(),if identity.is_some(){1}else{0},"direct cut reach {}",label));
 DIRECT_BYTES.with(|rows|assert_eq!(*rows.borrow(),arguments.into_iter().collect::<Vec<_>>(),"ordered direct argument bytes {}",label));
 println!("{} {}",label,actual);
}
fn main(){
 let a=token(1,b"alpha");let raw=token(2,&[255,0,120]);let empty=token(3,b"");let second=token(4,b"alpha");
 @CASES@
}
`
const typedIRReadonlyMetadataRustCursor=`
 let make=|file:Ptr<@TOKEN@>,code:u32|Ptr::new(@ROOT_RECORD@{@FILE@:file,@SCALAR@:code});
 check("nil-root",Ptr::default(),false,None,None);
 check("nil-file",make(Ptr::default(),7),false,None,None);
 check("zero-code",make(a.clone(),0),false,Some(1),None);
 check("empty-name",make(empty,7),false,Some(3),None);
 check("raw-name",make(raw,9),true,Some(2),None);
 check("second-identical",make(second,8),true,Some(4),None);
 check("first-name",make(a,1),true,Some(1),None);
`
const typedIRReadonlyMetadataRustPacket=`
 let make=|file:Ptr<@TOKEN@>,label:Vec<u8>|Ptr::new(@ROOT_RECORD@{@FILE@:file,@SCALAR@:label});
 check("nil-root",Ptr::default(),false,None,None);
 check("nil-file",make(Ptr::default(),b"alpha".to_vec()),false,None,None);
 check("same-name",make(a.clone(),b"alpha".to_vec()),true,Some(1),Some((b"alpha".to_vec(),b"alpha".to_vec())));
 check("different-name",make(a.clone(),b"beta".to_vec()),true,Some(1),Some((b"alpha".to_vec(),b"beta".to_vec())));
 check("name-greater",make(a,b"aardvark".to_vec()),false,Some(1),Some((b"alpha".to_vec(),b"aardvark".to_vec())));
 check("raw-match",make(raw.clone(),vec![255,0,120]),true,Some(2),Some((vec![255,0,120],vec![255,0,120])));
 check("raw-mismatch",make(raw.clone(),vec![255,0,121]),true,Some(2),Some((vec![255,0,120],vec![255,0,121])));
 check("raw-greater",make(raw,vec![255,0,119]),false,Some(2),Some((vec![255,0,120],vec![255,0,119])));
 check("empty-match",make(empty,vec![]),true,Some(3),Some((vec![],vec![])));
 check("second-identical",make(second,b"alpha".to_vec()),true,Some(4),Some((b"alpha".to_vec(),b"alpha".to_vec())));
`

func typedIRReadonlyMetadataFreshNative(t *testing.T,fragments map[string]*typedIRFocusedRootCutFragmentReceipt){
 t.Helper()
 work,err:=filepath.EvalSymlinks(t.TempDir());if err!=nil{t.Fatal(err)}
 prepared:=map[string]map[string][]byte{}
 for _,tc:=range []struct{name,label,record string;file,scalar int;scalarType,directName,directParams,directObservation,directBody,cases string;args []string}{
  {"Cursor.Ready","cursor","Cursor",0,1,"u32","accept","code:u32,name:Vec<u8>","","code!=0&&!name.is_empty()",typedIRReadonlyMetadataRustCursor,[]string{"u32","Vec<u8>"}},
  {"Packet.Ready","packet","Packet",1,0,"Vec<u8>","choose","name:Vec<u8>,label:Vec<u8>","DIRECT_BYTES.with(|rows|rows.borrow_mut().push((name.clone(),label.clone())));","name<=label",typedIRReadonlyMetadataRustPacket,[]string{"Vec<u8>","Vec<u8>"}},
 }{
  r:=fragments[tc.name];if r==nil||r.MetadataABI==nil||r.Status!="fragment_rendered"||r.CallerState!=nil||r.NamedErrorResult!=nil||
   len(r.Records)!=1||len(r.Cuts)!=1||len(r.Writes)!=0||len(r.ErrorReadCuts)!=0||!r.FullRootControl||r.ErrorNilnessOnly||r.FullGoLayout||r.ApplicationAuthority||r.CutImplementationAuthority||
   r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust)){t.Fatal("different exact readonly metadata fragment",tc.name,r)}
  m:=r.MetadataABI
  if !m.CallerOwned||!m.NeedsIndependentImplementation||m.PointeeLayoutAuthority||m.Calls!=1||m.OpaqueGoType!="os.File"||m.OpaquePointee==0||
   m.OpaqueRustSHA256!=externalSHA([]byte(m.tokenSource()))||strings.Count(r.TypesRust,m.tokenSource())!=1||
   m.Receiver.GoType!="*os.File"||m.Receiver.RustType!="crate::go_memory::Ptr<crate::go_memory_types::"+m.OpaqueRustName+">"||m.Result.GoType!="string"||m.Result.RustType!="Vec<u8>"{t.Fatal("different exact opaque metadata token ABI",m)}
  rec:=r.Records[0]
  if rec.GoType!="example.test/base."+tc.record||rec.RustName==m.OpaqueRustName||rec.Disposition!="root_field_projection"||len(rec.Fields)!=3||
   rec.Fields[2].Disposition!="omitted_nonobserved"||rec.Fields[2].RustName!=""||rec.Fields[tc.file].RustType!=m.Receiver.RustType||rec.Fields[tc.scalar].RustType!=tc.scalarType||
   rec.Fields[tc.file].RustName==""||rec.Fields[tc.scalar].RustName==""||
   r.Receiver.RustType!="crate::go_memory::Ptr<crate::go_memory_types::"+rec.RustName+">"||len(r.Params)!=0||len(r.Results)!=1||r.Results[0].RustType!="bool"{t.Fatal("different actual root projection without opaque File layout",rec,r.Receiver)}
  cut:=r.Cuts[0]
  if cut.Declaration.Function!=tc.directName||cut.Receiver!=nil||cut.Calls!=1||!cut.NeedsIndependentImplementation||len(cut.Params)!=2||
   cut.Params[0].RustType!=tc.args[0]||cut.Params[1].RustType!=tc.args[1]||len(cut.Results)!=1||cut.Results[0].RustType!="bool"{t.Fatal("different actual separate direct boolean cut",cut)}
  files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.CutTraitRust)}
  assets:=map[string]string{};for _,a:=range r.RuntimeAssets{if assets[a.Path]!=""{t.Fatal("duplicate metadata runtime asset")};assets[a.Path]=a.SHA256}
  runtimeDecl:=""
  for _,a:=range r.MetadataRuntimeSources{
   if files[a.Path]!=nil||assets[a.Path]!=a.SHA256||a.SHA256!=externalSHA([]byte(a.Source)){t.Fatal("different exact metadata runtime source",a.Path)}
   switch a.Path{case "go_memory.rs","go_callable.rs":case "typed_ir_runtime.rs":runtimeDecl="mod typed_ir_runtime;";default:t.Fatal("unproved metadata runtime",a.Path)}
   files[a.Path]=[]byte(a.Source);delete(assets,a.Path)
  }
  if len(assets)!=0||len(files["go_memory.rs"])==0||len(files["go_callable.rs"])==0{t.Fatal("incomplete exact metadata runtime asset roster")}
  subst:=strings.NewReplacer("@ROOT@",r.RustSymbol,"@ROOT_RECORD@",rec.RustName,"@TOKEN@",m.OpaqueRustName,"@FILE@",rec.Fields[tc.file].RustName,
   "@SCALAR@",rec.Fields[tc.scalar].RustName,"@NAME@",m.RustName,"@DIRECT@",cut.RustName,"@DIRECT_PARAMS@",tc.directParams,"@DIRECT_OBSERVATION@",tc.directObservation,"@DIRECT_BODY@",tc.directBody,"@RUNTIME@",runtimeDecl)
  // Resolve the case template independently before splicing it into the
  // same actual generated ABI driver's local test assertions.
  cases:=subst.Replace(tc.cases)
  driver:=subst.Replace(strings.Replace(typedIRReadonlyMetadataRust,"@CASES@",cases,1))
  if strings.Contains(driver,"@"){t.Fatal("unresolved exact metadata ABI")}
  files["main.rs"]=[]byte(driver);prepared[tc.label]=files
 }
 q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-guarded-readonly-metadata");if q==nil{return}
 q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test\n\ngo 1.26.3\n"),"base/base.go":[]byte(typedIRMetadataNeutralSource),"cmd/neutral/main.go":[]byte(typedIRReadonlyMetadataNative)},nil,
  []string{"cursor","packet"},map[string]string{"cursor":typedIRReadonlyMetadataCursorExpected,"packet":typedIRReadonlyMetadataPacketExpected})
 q.runFragment(t,"cursor",prepared["cursor"]);q.runFragment(t,"packet",prepared["packet"])
}
