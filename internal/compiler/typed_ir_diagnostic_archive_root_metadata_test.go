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
func choose(name,label string)bool{return name==label}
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
 for _,probe:=range []struct{name string;fragment,admit bool;file,scalar,operand int}{
  {"Cursor.Ready",false,true,0,1,1},{"Packet.Ready",false,true,1,0,0},{"Packet.Ready",true,true,1,0,0},{"Packet.WrongGuard",false,false,0,0,0},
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
    if ir.Status!="refused"||!strings.Contains(ir.Failure,"metadata receiver differs from guarded file field")||ir.Metadata!=nil||ir.Instructions!=0{t.Fatal("wrong guarded file acquired IR",ir)};return
   }
   m:=ir.Metadata
   if ir.Status!="local_ir_checked"||m==nil||len(ir.Calls)!=1||m.FileField!=probe.file||m.ScalarField!=probe.scalar||m.OuterMetadataOperand!=probe.operand||
    !m.Call.CallerOwned||m.Call.Site.Package!="os"||m.Call.Site.Name!="Name"||m.Call.Site.Receiver!="*os.File"||
    m.Call.Result!=ir.Calls[0].Inputs[probe.operand]||m.Call.ReceiverBase==0||m.Call.MethodValue==0||
    len(ir.InstructionRows)!=ir.Instructions||len(ir.PlaceRows)!=ir.Places||len(ir.ValueRows)!=ir.Values||len(ir.TerminatorRows)!=ir.Blocks{t.Fatal("different actual verified metadata local IR",ir)}
   if probe.fragment{
    if ir.Fragment==nil||ir.Fragment.Status!="refused"||!strings.Contains(ir.Fragment.Failure,"checked readonly opaque metadata method is source/IR only"){t.Fatal("new metadata obtained private fragment authority",ir.Fragment)}
   }else if ir.Fragment!=nil{t.Fatal("unrequested metadata fragment")}
  })
 }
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
 m:=&typedIRArchiveRootMetadataSource{root:&typedIRArchiveFocusDecl{owner:pkg,decl:f.Decl,origin:origin},method:method,call:inner,outer:outer,
  guard:guard,logical:logical,left:left,right:right,recv:left.X.(*ast.Ident),guardField:right.X.(*ast.SelectorExpr),callField:selector.X.(*ast.SelectorExpr),
  scalarField:outer.Args[1].(*ast.SelectorExpr),falseReturn:guard.Body.List[0].(*ast.ReturnStmt),finalReturn:ret,operand:0,
  site:typedIRArchiveDiagnosticFocusedCall{Site:typedIRArchiveDiagnosticSourceCall{Selection:selection.Index(),Indirect:selection.Indirect()}}}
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
}
