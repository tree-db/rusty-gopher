package compiler

import (
 "crypto/sha256"
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
)

// Fresh empty interface-slice returns are a separate ordinary spread
// family, not a grant for existing backing or nonspread append.
// The pinned walk order/assign/slice helpers lower spread before SSA;
// complit.go supplies a zero-length array slice literal. Nonempty
// spread grows from cap 0 using the pinned scan-aware target heap
// capacity, then copies values; empty spread preserves nonnil cap 0.
const typedIRFreshInterfaceSpreadComplitSHA = "32e70177b48ff51c93ea65bf69d7874c708164a23f022bed10aff0dab346142d"

func (e irRustEmitter) defaultFreshInterfaceSpreadClasses(i IRInstr) string {
 p,f:=e.p,e.fn
 if !typedIRCheckedConstantEarlyReturnOrdinaryProgram(p)||p.IntBits!=64||p.Entry==0||p.GoSizes==nil||
  p.Compiler.heapClasses!=""||p.privateBoundedValueAppend!=nil||p.privateBoundedValueAppendPhases!=nil||p.boundedSpreadAppend!=nil||
  p.manualUnsafeRegions!=nil||p.manualResourcePlan!=nil||p.selectedSubsetUse!=nil||p.externalValueEmission!=nil||
  p.externalManualProvider!=nil||p.dependencyCapsuleProgram!=nil||len(p.manualBodies)!=0||len(p.manualInitializers)!=0||
  e.sharedPointers!=nil||e.archiveLibrary!=nil||e.archiveRunnable!=nil||e.defaultGlobalAppend==nil||
  f==nil||p.Function(f.Symbol)!=f||f.Body==nil||f.InitOwner||f.ManualAdapter!=0||f.Receiver!=0||f.localResource!=nil||
  len(f.Captures)!=0||len(f.CapturedCells)!=0||len(f.Params)!=1||f.Instance==0||
  e.interfaces==nil||e.interfaces.program!=p||e.interfaces.inventoryPending||verifyTypedIRFunction(p,f)!=nil{return ""}
 b:=e.interfaces.familyBindings
 if b==nil||b.Program!=p||b.Graph==nil||b.Graph.expanded!=len(b.Graph.instances){return ""}
 if b.Graph.manualPlan!=nil||b.Graph.selectedSourceProgram!=nil||b.Graph.archiveCutObservation!=nil||typedIRHasGoSource(p){return ""}
 // Require actual ordinary local source files and no automatic PGO in
 // any participating source directory, not merely the selected frame.
 for _,file:=range p.Files[1:]{
  if file.AST==nil||file.Source==nil||!filepath.IsAbs(file.Physical){return ""}
  if _,err:=os.Lstat(filepath.Join(filepath.Dir(file.Physical),"default.pgo"));!os.IsNotExist(err){return ""}
 }
 src:=p.SourcePackage(f.Package)
 if src==nil||src.Type==nil||src.Info==nil||p.packageIDs[src.Type]!=f.Package||b.Graph.packages[src.Type]!=src{return ""}
 inst:=b.Graph.Instance(f.Instance)
 if inst==nil||inst.Package!=src||inst.External||inst.InitOwner||inst.Manual!=nil||inst.LocalResource!=nil||len(inst.Args)!=0{return ""}
 var ft *ast.FuncType
 var sig *types.Signature
 if f.Closure==0{
  if b.functions[f.Instance]!=f.Symbol||f.Decl==nil||f.Decl.Body!=f.Body||f.Decl.Name==nil||inst.Decl!=f.Decl||inst.Origin==nil||
   src.Info.Defs[f.Decl.Name]!=inst.Origin{return ""}
  ft=f.Decl.Type;sig=inst.Signature
 }else{
  cl:=b.Graph.Closure(f.Closure)
  if b.closures[f.Closure]!=f.Symbol||cl==nil||cl.Instance!=f.Instance||cl.Package!=src||cl.Literal==nil||cl.Range!=nil||
   cl.Literal.Body!=f.Body||f.Decl!=nil||len(cl.Captures)!=0{return ""}
  ft=cl.Literal.Type;sig=cl.Signature
 }
 if ft==nil||ft.TypeParams!=nil||ft.Params==nil||len(ft.Params.List)!=1||len(ft.Params.List[0].Names)!=1||len(f.Body.List)!=1{return ""}
 formal:=ft.Params.List[0].Names[0]
 obj,_:=src.Info.Defs[formal].(*types.Var)
 if obj==nil||obj.Pkg()!=src.Type||b.locals[f.Instance][obj]!=f.Params[0]{return ""}
 if sig==nil||sig.Recv()!=nil||sig.Variadic()||sig.Params().Len()!=1||sig.Results().Len()!=1||!types.Identical(sig.Params().At(0).Type(),obj.Type())||!types.Identical(sig.Results().At(0).Type(),obj.Type()){return ""}
 slice,ok:=types.Unalias(obj.Type()).(*types.Slice)
 if !ok{return ""}
 in,ok:=types.Unalias(slice.Elem()).Underlying().(*types.Interface)
 if !ok||!in.IsMethodSet(){return ""}
 layout,ok:=concreteGoMemoryLayout(slice.Elem(),types.SizesFor("gc","amd64"))
 actual,actualOK:=concreteGoMemoryLayout(slice.Elem(),p.GoSizes)
 if !ok||!actualOK||layout!=actual||layout.Width!=16||layout.Alignment!=8||!layout.Scan{return ""}
 ret,ok:=f.Body.List[0].(*ast.ReturnStmt)
 if !ok||len(ret.Results)!=1{return ""}
 call,ok:=ast.Unparen(ret.Results[0]).(*ast.CallExpr)
 if !ok||!call.Ellipsis.IsValid()||len(call.Args)!=2||p.SpanNode(call)!=i.Span{return ""}
 id,ok:=ast.Unparen(call.Fun).(*ast.Ident)
 if !ok||src.Info.Uses[id]!=types.Universe.Lookup("append"){return ""}
 lit,ok:=ast.Unparen(call.Args[0]).(*ast.CompositeLit)
 tail,tailOK:=ast.Unparen(call.Args[1]).(*ast.Ident)
 if !ok||!tailOK||len(lit.Elts)!=0||src.Info.Uses[tail]!=obj||
  !types.Identical(src.Info.TypeOf(lit),obj.Type())||!types.Identical(src.Info.TypeOf(tail),obj.Type())||
  !types.Identical(src.Info.TypeOf(call),obj.Type()){return ""}
 source,parent:=typedIRMethodSiteSourceOwner(b,f,call)
 if source!=src||parent!=inst{return ""}
 // Exact actual straight-line body only: literal, sampled formal,
 // spread, immediate returned result. No alias to any existing dst.
 if e.block!=f.Entry||e.block==0||int(e.block)>=len(f.Blocks)||len(f.Blocks)!=2||e.instructionIndex!=2{return ""}
 block:=f.Blocks[e.block]
 if block.ID!=e.block||len(block.Instrs)!=3||!reflect.DeepEqual(block.Instrs[2],i)||
  i.Op!=IRAppend||!i.Spread||i.Ellipsis||len(i.Inputs)!=2||len(i.Results)!=1||len(i.Places)!=0||
  !typedIRNoGrowthIRBuiltin(p,i,"append"){return ""}
 plain:=i;plain.Spread=false
 if !typedIRDefaultGlobalAppendShape(plain)||!types.Identical(typedIRMethodSiteType(p,i.Type),obj.Type())||
  !types.Identical(typedIRNoGrowthValueType(p,f,i.Results[0]),obj.Type()){return ""}
 base:=block.Instrs[0]
 if base.Op!=IRComposite||!typedIRDefaultGlobalAppendShape(base)||len(base.Inputs)!=0||len(base.Results)!=1||
  len(base.Places)!=0||base.Results[0]!=i.Inputs[0]||base.Span!=p.SpanNode(lit)||
  !types.Identical(typedIRNoGrowthValueType(p,f,i.Inputs[0]),obj.Type()){return ""}
 load,ok:=typedIRNoGrowthDirectLoad(p,f,i.Inputs[1],tail,obj,f.Params[0])
 if !ok||load.block!=e.block||load.index!=1||load.op.Token!=token.ILLEGAL{return ""}
 term:=block.Term
 if term.Kind!=IRReturn||term.UseResultSlots||len(term.Inputs)!=1||term.Inputs[0]!=i.Results[0]||len(term.Targets)!=0{return ""}
 // The existing transaction verifies exact compiler and runtime spread
 // source pins, target profile, and size classes; authenticate also the
 // original empty literal lowering. Never mutate the global heap mode.
 profile:=p.StockProfile
 if profile==nil{return ""}
 root,err:=filepath.EvalSymlinks(profile.GoRoot);if err!=nil||!filepath.IsAbs(root){return ""}
 path:=filepath.Join(root,"src","cmd","compile","internal","walk","complit.go")
 canonical,err:=filepath.EvalSymlinks(path);if err!=nil||canonical!=path{return ""}
 st,err:=os.Lstat(path);if err!=nil||!st.Mode().IsRegular(){return ""}
 raw,err:=os.ReadFile(path);if err!=nil||fmt.Sprintf("%x",sha256.Sum256(raw))!=typedIRFreshInterfaceSpreadComplitSHA{return ""}
 return e.defaultGlobalAppend.getSpread(p)
}
