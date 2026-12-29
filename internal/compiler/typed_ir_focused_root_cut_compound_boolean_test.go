package compiler

import(
 "encoding/json"
 "go/ast"
 "go/constant"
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

const typedIRCompoundBooleanNeutralSource=`package base
import by "bytes"
type Probe struct{mode bool}
var Calls int
func New(mode bool)*Probe{return &Probe{mode:mode}}
func(p *Probe) pick(end int)bool{Calls++;return p.mode&&end>=0}
func(p *Probe) Check(a,b []byte,end int)bool{
 flag:=false
 if (end==0||end>0)&&end<=len(a)&&end<=len(b)&&by.Equal(a[:end],b[:end]){
  flag=p.pick(end)
 }
 return flag
}
func Run(){var p Probe;_=p.Check(nil,nil,0)}
`
const typedIRCompoundBooleanNeutralNative=`package main
import("example.test/base";"fmt")
func main(){
 spare:=[]byte{1,2,9}[:1]
 for _,c:=range []struct{label string;a,b []byte;end int;mode bool}{
 {"nil",nil,nil,0,true},{"empty",[]byte{},[]byte{},0,true},
 {"same",[]byte{1,2},[]byte{1,2},2,true},{"prefix",[]byte{1,2,9},[]byte{1,2,8},2,true},
 {"different",[]byte{1,2},[]byte{1,3},2,true},{"negative",[]byte{1},[]byte{1},-1,true},
 {"left-bound",[]byte{1},[]byte{1,2},2,true},{"right-bound",[]byte{1,2},[]byte{1},2,true},
 {"raw",[]byte{0,255},[]byte{0,255},2,true},{"spare",spare,[]byte{1,2},2,true},
 {"cut-false",[]byte{1},[]byte{1},1,false},
 }{
 base.Calls=0;got:=base.New(c.mode).Check(c.a,c.b,c.end)
 fmt.Printf("%s|%t|%d\n",c.label,got,base.Calls)
 }
}
`
const typedIRCompoundBooleanNeutralExpected=`nil|true|1
empty|true|1
same|true|1
prefix|true|1
different|false|0
negative|false|0
left-bound|false|0
right-bound|false|0
raw|true|1
spare|false|0
cut-false|false|1
`
const typedIRCompoundBooleanNeutralRust=`#![allow(non_snake_case,non_camel_case_types,unused_mut,unused_variables,unused_assignments,dead_code,unused_imports)]
mod go_memory;
mod go_memory_types;
@CALLABLE@
@RUNTIME@
mod go_root_cut_abi;
mod root;
use go_memory::{Ptr,Slice};
use go_memory_types::@PROBE@ as Probe;
use std::cell::Cell;
thread_local!{static CALLS:Cell<u32>=Cell::new(0);}
struct Cuts;
impl go_root_cut_abi::RootCuts for Cuts{
 fn @PICK@(receiver:Ptr<Probe>,end:i64)->bool{CALLS.with(|x|x.set(x.get()+1));receiver.deref_place().load().@MODE@&&end>=0}
}
fn main(){
 let arr=|v:Vec<u8>|Slice::literal(v);
 let spare=arr(vec![1,2,9]).view(Some(0),Some(1),None);
 for(label,a,b,end,mode) in [
 ("nil",Slice::default(),Slice::default(),0,true),("empty",arr(vec![]),arr(vec![]),0,true),
 ("same",arr(vec![1,2]),arr(vec![1,2]),2,true),("prefix",arr(vec![1,2,9]),arr(vec![1,2,8]),2,true),
 ("different",arr(vec![1,2]),arr(vec![1,3]),2,true),("negative",arr(vec![1]),arr(vec![1]),-1,true),
 ("left-bound",arr(vec![1]),arr(vec![1,2]),2,true),("right-bound",arr(vec![1,2]),arr(vec![1]),2,true),
 ("raw",arr(vec![0,255]),arr(vec![0,255]),2,true),("spare",spare,arr(vec![1,2]),2,true),
 ("cut-false",arr(vec![1]),arr(vec![1]),1,false)]{
 CALLS.with(|x|x.set(0));let probe=Ptr::new(Probe{@MODE@:mode});
 let got=root::@ROOT@::<Cuts>(probe,a,b,end);
 println!("{}|{}|{}",label,got,CALLS.with(Cell::get));
 }
}
`
const typedIRCompoundBooleanNeutralRoot="go.method/v1:example.test/base#Probe.Check"
func TestTypedIRPrivateRootCutCompoundBooleanNative(t *testing.T){
 if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux checked source")}
 archiveTestProfile(t)
 app:=archiveTestMakeFixture(t,archiveTestVariation{base:typedIRCompoundBooleanNeutralSource,
 middle:"package middle\nimport \"example.test/base\"\nfunc Value(){base.Run()}\n",
 main:"package main\nimport \"example.test/middle\"\nfunc main(){middle.Value()}\n"})
 work,e:=filepath.EvalSymlinks(t.TempDir());if e!=nil{t.Fatal(e)}
 out,diagnostics:=filepath.Join(work,"generated"),filepath.Join(work,"proof.json")
 args:=[]string{"go2rust","translate","--backend","typed-ir","--source",app,"--package",".","--tests","omit","--postprocess","none","--out",out,
 "--diagnostics",diagnostics,"--diagnostic-scope","selected","--archive-source-module-limit","24","--archive-admission-census-only",
 "--archive-admission-focus",typedIRCompoundBooleanNeutralRoot,"--archive-admission-focus-cut-local-ir","--archive-admission-focus-cut-fragment"}
 oldArgs:=os.Args;defer func(){os.Args=oldArgs}();os.Args=args
 log,e:=os.Create(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 oldStderr:=os.Stderr;got:=0;func(){os.Stderr=log;defer func(){os.Stderr=oldStderr}();got=Run()}();if e=log.Close();e!=nil{t.Fatal(e)}
 raw,e:=os.ReadFile(filepath.Join(work,"stderr"));if e!=nil{t.Fatal(e)}
 var reject Reject
 if got!=2||json.Unmarshal(raw,&reject)!=nil||reject.Code!="typed-ir-source"||reject.Detail!="explicit root cuts-only checked source report stop"{t.Fatal("different exact compound boolean source stop",got,string(raw))}
 if _,e=os.Lstat(out);!os.IsNotExist(e){t.Fatal("private compound boolean emitted an application")}
 raw,e=os.ReadFile(diagnostics);if e!=nil{t.Fatal(e)}
 var report typedIRDiagnosticReport;if e=json.Unmarshal(raw,&report);e!=nil{t.Fatal(e)}
 a:=report.ArchiveAdmission
 if a==nil||a.TypecheckStarted||a.DiagnosticCheckedSource==nil||a.DiagnosticCheckedSource.FocusedSourceCalls==nil||report.Stage!="source"||report.GraphState!="not_built"{t.Fatal("different exact actual private route")}
 ir:=a.DiagnosticCheckedSource.FocusedSourceCalls.RootCutLocalIR
 if ir==nil{t.Fatal("missing exact neutral compound local IR receipt")}
 if ir.Status!="local_ir_checked"||ir.Root!=typedIRCompoundBooleanNeutralRoot{t.Fatalf("compound boolean source/local IR refused: status=%q failure=%q",ir.Status,ir.Failure)}
 if ir.Fragment==nil{t.Fatal("missing exact neutral compound fragment receipt")}
 if ir.Fragment.Status!="fragment_rendered"{t.Fatalf("compound boolean fragment refused: status=%q failure=%q",ir.Fragment.Status,ir.Fragment.Failure)}
 r:=ir.Fragment
 if r.CompoundBoolean==nil||r.CompoundBoolean.Stock.CompoundGuard==nil||len(r.CompoundBoolean.Guard.Logical)!=4||r.CompoundBoolean.Stock.ResultUse!="compound_nonterminal_guard"||
 !r.CompoundBoolean.CallerOwnsCutResults||r.CompoundBoolean.ProviderAuthority||r.CompoundBoolean.ExecutionAuthority||r.FullGoLayout||r.ApplicationAuthority||r.CutImplementationAuthority||
 r.RustSHA256!=externalSHA([]byte(r.Rust))||r.TypesRustSHA256!=externalSHA([]byte(r.TypesRust))||r.CutTraitSHA256!=externalSHA([]byte(r.CutTraitRust)){t.Fatal("different exact compound boolean fragment receipt",r)}
 byName:=map[string]typedIRFocusedRootCutRecord{}
 for _,row:=range r.Records{if row.GoType=="example.test/base.Probe"{byName[row.GoType]=row}}
 rec:=byName["example.test/base.Probe"];if len(byName)!=1||len(rec.Fields)!=1||rec.Fields[0].Ordinal!=0||rec.Fields[0].RustType!="bool"||rec.Fields[0].RustName==""{t.Fatal("exact complete Probe field",rec)}
 ptr:="crate::go_memory::Ptr<crate::go_memory_types::"+rec.RustName+">"
 abi:=func(rows []typedIRFocusedMethodFragmentABI,want ...string)bool{if len(rows)!=len(want){return false};for j,x:=range want{if rows[j].RustType!=x{return false}};return true}
 byts:="crate::go_memory::Slice<u8>"
 if r.Receiver.RustType!=ptr||!abi(r.Params,byts,byts,"i64")||!abi(r.Results,"bool")||len(r.Cuts)!=1||len(r.ErrorReadCuts)!=0{t.Fatal("exact compound bool ABI",r.Params,r.Results)}
 cut:=r.Cuts[0]
 if cut.Declaration.Function!="pick"||cut.Calls!=1||!cut.NeedsIndependentImplementation||cut.Receiver==nil||cut.Receiver.RustType!=ptr||!abi(cut.Params,"i64")||!abi(cut.Results,"bool"){t.Fatal("exact checked scalar caller cut",cut)}
 subs:=[]string{"@ROOT@",r.RustSymbol,"@PROBE@",rec.RustName,"@MODE@",rec.Fields[0].RustName,"@PICK@",cut.RustName}
 files:=map[string][]byte{"root.rs":[]byte(r.Rust),"go_memory_types.rs":[]byte(r.TypesRust),"go_root_cut_abi.rs":[]byte(r.CutTraitRust)}
 available:=map[string][]byte{"go_memory.rs":[]byte(genericMemoryRuntime),"go_callable.rs":typedIRCallableRuntime(),"typed_ir_runtime.rs":[]byte(typedIRRustRuntime)}
 rt,callable:="",""
 for _,asset:=range r.RuntimeAssets{data:=available[asset.Path];if len(data)==0||files[asset.Path]!=nil||asset.SHA256!=externalSHA(data){t.Fatal("different actual runtime asset",asset.Path)};files[asset.Path]=data;if asset.Path=="typed_ir_runtime.rs"{rt="mod typed_ir_runtime;"};if asset.Path=="go_callable.rs"{callable="mod go_callable;"}}
 if len(files["go_memory.rs"])==0{t.Fatal("missing actual ordinary memory runtime")}
 subs=append(subs,"@RUNTIME@",rt,"@CALLABLE@",callable)
 driver:=strings.NewReplacer(subs...).Replace(typedIRCompoundBooleanNeutralRust)
 if strings.Contains(driver,"@"){t.Fatal("unresolved exact compound bool driver ABI")}
 files["main.rs"]=[]byte(driver)
 q:=typedIRPrepareNeutralFragmentRuntime(t,work,"neutral-root-cut-compound-boolean");if q==nil{return}
 q.prepareNative(t,map[string][]byte{"go.mod":[]byte("module example.test\n\ngo 1.26.3\n"),"base/base.go":[]byte(typedIRCompoundBooleanNeutralSource),"cmd/neutral/main.go":[]byte(typedIRCompoundBooleanNeutralNative)},nil,[]string{"compound"},map[string]string{"compound":typedIRCompoundBooleanNeutralExpected})
 q.runFragment(t,"compound",files)
}
func TestTypedIRPrivateRootCutCompoundBooleanCopiedPhysical(t *testing.T){
    if runtime.Version()!="go1.26.3"||runtime.GOOS!="linux"||runtime.GOARCH!="amd64"{t.Skip("requires pinned Linux archive source")}
    archiveTestProfile(t)
    const template=`package main
import by "bytes"
type Probe struct{tag uint16}
func(p *Probe)pick(end int)bool{return end>=0}
func(p *Probe) probe(a,b []byte,end int,allow bool)bool{
    flag:=false
    if allow&&end>=0&&end<=len(a)&&end<=len(b)&&by.Equal(a[:end],b[:end]){flag=p.pick(end)}
    return flag
}
func main(){var p Probe;_=p.probe(nil,nil,0,true)}
`
    source:=template
    t.Run("compound",func(t *testing.T){
            rootPath:=t.TempDir();fs:=token.NewFileSet()
            file,e:=parser.ParseFile(fs,filepath.Join(rootPath,"program.go"),source,parser.SkipObjectResolution);if e!=nil{t.Fatal(e)}
            info:=&types.Info{Types:map[ast.Expr]types.TypeAndValue{},Defs:map[*ast.Ident]types.Object{},Uses:map[*ast.Ident]types.Object{},Selections:map[*ast.SelectorExpr]*types.Selection{},
                Scopes:map[ast.Node]*types.Scope{},Implicits:map[ast.Node]types.Object{},Instances:map[*ast.Ident]types.Instance{},FileVersions:map[*ast.File]string{}}
            sizes:=types.SizesFor("gc","amd64");cfg:=types.Config{GoVersion:"go1.26",Sizes:sizes,Importer:importer.Default()}
            checked,e:=cfg.Check("arbitrary/bytesproof",fs,[]*ast.File{file},info);if e!=nil{t.Fatal(e)}
            pkg:=&Package{GoPackage:GoPackage{ImportPath:checked.Path(),Name:checked.Name(),Dir:rootPath},Type:checked,Info:info,Files:[]*ast.File{file},State:2}
            c:=&Compiler{root:rootPath,fs:fs,pkgs:map[string]*Package{checked.Path():pkg}}
            var decl *ast.FuncDecl
            for _,item:=range file.Decls{if d,ok:=item.(*ast.FuncDecl);ok&&d.Name.Name=="probe"{if decl!=nil{t.Fatal("ambiguous checked root")};decl=d}}
            if decl==nil{t.Fatal("missing checked root")}
            origin,ok:=info.Defs[decl.Name].(*types.Func);if !ok{t.Fatal("missing actual root object")}
            raw:=typedIRArchiveDiagnosticPhysicalFile{"program.go",[]byte(source)};loader:=&typedIRLoader{c:c,sizes:sizes}
            sourceRow,e:=typedIRArchiveDiagnosticSourceDeclarationFor(loader,pkg,file,raw,decl,pkg.ImportPath);if e!=nil{t.Fatal(e)}
            root:=&typedIRArchiveFocusDecl{owner:pkg,decl:decl,origin:origin,file:file,raw:raw,fileSHA:externalSHA(raw.raw),row:sourceRow}
            p:=&IRProgram{Compiler:c,Packages:make([]IRPackage,2),Files:make([]IRFile,1),Types:make([]IRType,1),Symbols:make([]IRSymbol,1),
                IntBits:64,GoSizes:sizes,StockPaths:map[string]bool{},packageIDs:map[*types.Package]IRPackageID{checked:1},fileIDs:map[*ast.File]IRFileID{file:1},
                symbolIDs:map[types.Object]IRSymbolID{},funcBySymbol:map[IRSymbolID]*IRFunction{}}
            p.Packages[1]=IRPackage{ID:1,Path:pkg.ImportPath,Name:pkg.Name,Source:pkg,Files:[]IRFileID{1}}
            p.Files=append(p.Files,IRFile{ID:1,Package:1,Path:raw.logical,Physical:filepath.Join(rootPath,"program.go"),Source:[]byte(source),AST:file})
            scope:=&typedIRArchiveFocusLocalScope{program:p,root:root}
            graph,e:=buildTypedIRInstanceGraphWithFocusedLocal([]*Package{pkg},[]typedIRRoot{{Func:origin}},nil,nil,nil,nil,scope);if e!=nil{t.Fatal(e)}
            b,e:=newTypedIRInstanceBindings(p,graph);if e!=nil{t.Fatal(e)}
            if e=b.AddConcreteBodies();e!=nil{t.Fatal(e)}
            scratch:=&typedIRBodyDiagnosticScratch{p:p,b:b,focusedExtent:scope}
            res,e:=scratch.probeFocusedMethod(scope);if e!=nil||res.failure!=nil{t.Fatal("actual local ordinary frame",e,res.failure)}
            f:=res.function
            if res.stage!="local_ir_checked"||f==nil||f.Body!=decl.Body||len(p.Functions)!=1||p.Functions[0]!=f||p.Entry!=0||len(p.InitPackages)!=0{t.Fatal("different actual single-root checked method")}
            if e=verifyTypedIRFunction(p,f);e!=nil{t.Fatal(e)}
            guard:=decl.Body.List[1].(*ast.IfStmt);land,ok:=guard.Cond.(*ast.BinaryExpr);if !ok{t.Fatal("missing actual compound logical root")}
            call,ok:=land.Y.(*ast.CallExpr);if !ok{t.Fatal("missing actual checked stock call")}
            selector:=call.Fun.(*ast.SelectorExpr);fn,ok:=info.Uses[selector.Sel].(*types.Func);if !ok{t.Fatal("missing checked SDK Equal object")}
            sdk,e:=os.ReadFile(filepath.Join(runtime.GOROOT(),"src","bytes","bytes.go"))
            if e!=nil||len(sdk)!=36356||externalSHA(sdk)!=typedIRRootBytesEqualFileSHA||externalSHA(sdk[548:685])!=typedIRRootBytesEqualDeclSHA{t.Fatal("different actual pinned SDK Equal source")}
            src:=&typedIRArchiveRootCutBytesEqualSource{root:root,fn:fn,call:call,qualifier:selector.X.(*ast.Ident),guard:guard,logical:land,next:decl.Body.List[2]}
            ref,ok:=b.Graph.Resolve(f.Instance,call.Fun);if !ok{t.Fatal("missing actual direct stock graph")}
            symbol,e:=b.FunctionSymbol(ref.Instance);if e!=nil{t.Fatal(e)}
            var callBlock IRBlockID;callIndex:=-1
            for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{if op.Op==IRCall&&op.Span==p.SpanNode(call){if callIndex>=0{t.Fatal("duplicate stock call")};callBlock,callIndex=block.ID,i}}}
            if callIndex<0{t.Fatal("missing actual stock physical call")}
            points:=func()map[IRValueID]typedIRArchiveRootCutProducer{
                out:=map[IRValueID]typedIRArchiveRootCutProducer{}
                for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{for _,id:=range op.Results{out[id]=typedIRArchiveRootCutProducer{op:op,block:block.ID,index:i}}}};return out
            }
            prove:=func()(typedIRArchiveRootCutBytesEqualRow,error){
                return typedIRArchiveRootCutBytesEqualPhysical(p,b,f,info,src,callBlock,callIndex,f.Blocks[callBlock].Instrs[callIndex],points(),nil,symbol,ref.Instance,&typedIRArchiveFocusBudget{})
            }
            row,e:=prove();if e!=nil||row.Result==0||row.CompoundGuard==nil||len(row.CompoundGuard.Logical)!=4{t.Fatal("actual ordinary stock proof",row,e)}
            check:=func(label string,change,restore func(),why string){
                change();ordinary:=verifyTypedIRFunction(p,f);_,rejected:=prove();restore();_,again:=prove()
                if ordinary!=nil||rejected==nil||!strings.Contains(rejected.Error(),why)||again!=nil||verifyTypedIRFunction(p,f)!=nil{t.Fatalf("%s ordinary-valid stock contradiction not refused/restored: %v / %v / %v",label,ordinary,rejected,again)}
            }

            var cmp *IRInstr
            for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{if op.Op==IRBinary&&op.Token==token.GEQ{
                if cmp!=nil{t.Fatal("ambiguous checked first comparison")};cmp=&f.Blocks[block.ID].Instrs[i]
            }}}
            if cmp==nil{t.Fatal("missing original first checked comparison")}
            savedToken:=cmp.Token
            check("changed original scalar guard comparison",func(){cmp.Token=token.LSS},func(){cmp.Token=savedToken},"exact recursively sampled condition and effect order")
            logicalRow:=row.CompoundGuard.Logical[len(row.CompoundGuard.Logical)-1]
            branch:=&f.Blocks[logicalRow.Head].Term;prior:=append([]IRBlockID(nil),branch.Targets...)
            check("eager stock right edge",func(){branch.Targets=[]IRBlockID{prior[1],prior[0]}},func(){branch.Targets=prior},"exact recursively sampled condition and effect order")
            yes:=&f.Blocks[row.CompoundGuard.True].Term;priorYes:=append([]IRBlockID(nil),yes.Targets...)
            check("true arm copied bypass",func(){yes.Targets=[]IRBlockID{row.CompoundGuard.False}},func(){yes.Targets=priorYes},"exact true and false entry predecessors")
            op:=&f.Blocks[callBlock].Instrs[callIndex];inputs:=append([]IRValueID(nil),op.Inputs...)
            check("same typed swapped views",func(){op.Inputs=[]IRValueID{inputs[1],inputs[0]}},func(){op.Inputs=inputs},"exact ordered canonical sampled byte descriptor operands")

            // Independently rejoin the actual selected ordinary
            // direct-cut source and physical result, then use the
            // exact local frame verifier on an ordinary-valid hidden
            // write to a different canonical condition formal.
            assign:=guard.Body.List[0].(*ast.AssignStmt)
            direct:=assign.Rhs[0].(*ast.CallExpr)
            selection:=info.Selections[direct.Fun.(*ast.SelectorExpr)]
            target,ok:=selection.Obj().(*types.Func);if !ok{t.Fatal("missing actual checked cut object")}
            var targetDecl *ast.FuncDecl
            for _,item:=range file.Decls{if d,ok:=item.(*ast.FuncDecl);ok&&info.Defs[d.Name]==target{if targetDecl!=nil{t.Fatal("ambiguous actual checked cut declaration")};targetDecl=d}}
            if targetDecl==nil{t.Fatal("missing exact direct cut source")}
            plan:=&typedIRArchiveFocusRootCutPlan{calls:map[*ast.CallExpr]typedIRArchiveRootCutCall{direct:{call:direct,target:&typedIRArchiveFocusDecl{origin:target,decl:targetDecl}}}}
            local:=&typedIRArchiveRootCutIRReport{BytesEqualCalls:[]typedIRArchiveRootCutBytesEqualRow{row}}
            actualRef,ok:=b.Graph.Resolve(f.Instance,direct.Fun);if !ok||actualRef.Origin!=target{t.Fatal("exact actual direct cut graph")}
            for _,block:=range f.Blocks[1:]{for i,op:=range block.Instrs{
                if op.Op==IRCall&&op.Span==p.SpanNode(direct){
                    method:=points()[op.Callee]
                    if method.block!=block.ID||method.index>=i||method.op.Op!=IRMethodRef||method.op.Instance!=actualRef.Instance||method.op.Symbol==0||int(method.op.Symbol)>=len(p.Symbols)||p.Symbols[method.op.Symbol].Object!=target{t.Fatal("exact actual method reference")}
                    local.Calls=append(local.Calls,typedIRArchiveRootCutIRCallRow{Block:block.ID,Instruction:i,Symbol:method.op.Symbol,Instance:method.op.Instance,Results:op.Results})
                }
            }}
            if len(local.Calls)!=1{t.Fatal("exact actual direct-cut result")}
            sig:=origin.Type().(*types.Signature)
            proveFrame:=func()(typedIRFocusedRootCutCompoundBooleanReceipt,error){return typedIRFocusedRootCutCompoundBooleanFrame(p,b,f,info,sig,src,plan,local,&typedIRArchiveFocusBudget{})}
            frame,e:=proveFrame();if e!=nil||frame.Local==0{t.Fatal("actual independently joined compound bool frame",e)}
            var formal IRSymbolID
            for _,id:=range f.Params{if p.Symbols[id].Name=="allow"{formal=id}}
            if formal==0||p.Symbols[formal].Type!=p.Symbols[frame.Local].Type||formal==frame.Local{t.Fatal("independent same-typed condition formal")}
            entry:=&f.Blocks[f.Entry];before:=append([]IRInstr(nil),entry.Instrs...);priorValues,priorPlaces:=len(f.Values),len(f.Places)
            ty:=p.Symbols[formal].Type;span:=p.SpanNode(guard.Cond)
            v:=IRValueID(priorValues);pl:=IRPlaceID(priorPlaces)
            f.Values=append(f.Values,IRValue{ID:v,Type:ty,Span:span})
            f.Places=append(f.Places,IRPlace{ID:pl,Kind:IRPlaceSymbol,Symbol:formal,Type:ty,Span:span})
            extra:=[]IRInstr{{Op:IRConst,Type:ty,Span:span,Constant:constant.MakeBool(false),Results:[]IRValueID{v}},
                {Op:IRStore,Span:span,Inputs:[]IRValueID{v},Places:[]IRPlaceID{pl}}}
            entry.Instrs=append(append(append([]IRInstr{},before[:3]...),extra...),before[3:]...)
            ordinary:=verifyTypedIRFunction(p,f);_,reject:=proveFrame()
            entry.Instrs=before;f.Values=f.Values[:priorValues];f.Places=f.Places[:priorPlaces];_,restored:=proveFrame()
            if ordinary!=nil||reject==nil||!strings.Contains(reject.Error(),"no hidden local or formal store")||restored!=nil||verifyTypedIRFunction(p,f)!=nil{t.Fatalf("ordinary-valid copied hidden condition-formal write: %v / %v / %v",ordinary,reject,restored)}
    })
}
