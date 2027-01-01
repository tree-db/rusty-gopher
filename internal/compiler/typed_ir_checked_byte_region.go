package compiler

// Optional checked source/physical-IR region lowering for one ordinary
// local byte-window kernel. The independent source and IR proofs retain
// ordered effects; a runtime single-root lease checks all dimensions
// before any mutation. Other programs and failed guards use the
// unchanged ordinary renderer. No source-name admission or native ABI.
import (
 "bytes"
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "os"
 "path/filepath"
 "reflect"
 "strconv"
 "strings"
)

type typedIRByteRegionRefusal string
func typedIRByteRegionNeed(ok bool, detail string){
 if !ok{panic(typedIRByteRegionRefusal(detail))}
}
const typedIRByteRegionLimit = int64(1000000)
const typedIRByteRegionRenderBudget = 2048
// The diagnostic expression is expanded independently by both checked
// proofs. Bound its bytes before allocating any composed string. Each
// canonical term has small fixed syntax; this ceiling leaves generous
// room per renderer visit without replacing the renderer's own limit.
const typedIRByteRegionExprByteLimit = 32 * typedIRByteRegionRenderBudget
// One cumulative composed diagnostic budget belongs to the entire
// attempted optional proof, including both independent source/IR
// frames and their helpers. It is not part of semantic trace equality.
const typedIRByteRegionProofExprByteLimit = 4 * typedIRByteRegionExprByteLimit

type typedIRByteRegionExprBudget struct{ remaining int }
func typedIRByteRegionReserveExpr(limit int, sizes ...int)int{
 typedIRByteRegionNeed(limit>=0,"excessive symbolic scalar expression")
 for _,n:=range sizes{
  // Subtraction after the range check avoids overflow and does not
  // allocate the concatenation merely to discover that it is too big.
  typedIRByteRegionNeed(n>=0&&n<=limit,"excessive symbolic scalar expression")
  limit-=n
 }
 return limit
}
func(b *typedIRByteRegionExprBudget) reserve(sizes ...int){
 typedIRByteRegionReserveExpr(typedIRByteRegionExprByteLimit,sizes...)
 typedIRByteRegionNeed(b!=nil,"missing symbolic scalar expression budget")
 b.remaining=typedIRByteRegionReserveExpr(b.remaining,sizes...)
}

// A symbolic scalar carries a typed expression, plus an independently
// derived interval only when available. A window is an original argument
// ordinal, never an address or an assertion of shared backing.
// Independent checked source and physical IR construct separate trees.
// The canonical display expression remains a test diagnostic only.
type typedIRByteRegionTerm struct{
 kind,typ,atom string
 literal int64
 sample int
 op token.Token
 left,right *typedIRByteRegionTerm
}
type typedIRByteRegionValue struct{
 typ, expr string
 term *typedIRByteRegionTerm
 window int
 bounded bool
 lo,hi int64
}
func typedIRByteRegionType(t types.Type)string{
 if t==nil{return ""}
 if types.Identical(t,types.NewSlice(types.Typ[types.Byte])){return "window"}
 for _,row:=range []struct{k types.BasicKind;s string}{
  {types.Int,"int"},{types.Uint8,"byte"},{types.Uint32,"u32"},{types.Uint64,"u64"},
  {types.Bool,"bool"},{types.UntypedBool,"bool"},{types.UntypedInt,"untyped"},
 }{if types.Identical(t,types.Typ[row.k]){return row.s}}
 return ""
}
func typedIRByteRegionConst(typ string,n int64)typedIRByteRegionValue{
 typedIRByteRegionNeed(n>=0&&(typ=="int"||typ=="untyped"||typ=="u32"||typ=="u64"||typ=="byte"),"unsupported constant")
 typedIRByteRegionNeed((typ!="byte"||n<=255)&&(typ!="u32"||n<=1<<32-1),"typed constant overflow")
 return typedIRByteRegionValue{typ:typ,expr:fmt.Sprintf("c%d",n),term:&typedIRByteRegionTerm{kind:"const",typ:typ,literal:n},bounded:true,lo:n,hi:n}
}
func typedIRByteRegionVar(typ,expr string)typedIRByteRegionValue{
 typedIRByteRegionNeed((typ=="int"&&(expr=="i"||expr=="n"))||(typ=="u64"&&expr=="sum"),"unproved scalar atom")
 return typedIRByteRegionValue{typ:typ,expr:expr,term:&typedIRByteRegionTerm{kind:"atom",typ:typ,atom:expr}}
}
func typedIRByteRegionEqual(a,b typedIRByteRegionValue)bool{return reflect.DeepEqual(a,b)}
func typedIRByteRegionIndex(v typedIRByteRegionValue)bool{return v.typ=="int"&&v.bounded&&v.lo>=0&&v.hi>=v.lo&&v.hi<1<<31}
func typedIRByteRegionConvert(x typedIRByteRegionValue,typ string,budget *typedIRByteRegionExprBudget)typedIRByteRegionValue{
 if x.typ==typ{return x}
 // Context-only integer constants are represented canonically.
 if x.bounded&&x.lo==x.hi&&x.typ=="untyped"{
  if typ=="byte"{typedIRByteRegionNeed(x.hi<=255,"byte constant overflow")}
  if typ=="u32"{typedIRByteRegionNeed(x.hi<=1<<32-1,"u32 constant overflow")}
  return typedIRByteRegionConst(typ,x.lo)
 }
 typedIRByteRegionNeed((x.typ=="int"&&typ=="u32"&&typedIRByteRegionIndex(x))||
  (x.typ=="u32"&&typ=="byte")||(x.typ=="byte"&&typ=="u64"),"unsupported scalar conversion")
 typedIRByteRegionNeed(x.term!=nil,"missing conversion operand tree")
 budget.reserve(len(typ),2,len(x.expr))
 return typedIRByteRegionValue{typ:typ,expr:fmt.Sprintf("%s(%s)",typ,x.expr),term:&typedIRByteRegionTerm{kind:"convert",typ:typ,left:x.term}}
}
func typedIRByteRegionBin(op token.Token,a,b typedIRByteRegionValue,typ string,budget *typedIRByteRegionExprBudget)typedIRByteRegionValue{
 if op!=token.SHL&&op!=token.SHR{
  if a.typ=="untyped"{a=typedIRByteRegionConvert(a,b.typ,budget)}
  if b.typ=="untyped"{b=typedIRByteRegionConvert(b,a.typ,budget)}
 }
 typedIRByteRegionNeed(a.term!=nil&&b.term!=nil,"missing binary operand tree")
 operator:=op.String()
 budget.reserve(3,len(a.expr),len(operator),len(b.expr),len(typ))
 out:=typedIRByteRegionValue{typ:typ,expr:fmt.Sprintf("(%s%s%s:%s)",a.expr,operator,b.expr,typ),term:&typedIRByteRegionTerm{kind:"binary",typ:typ,op:op,left:a.term,right:b.term}}
 if op==token.LSS{
  typedIRByteRegionNeed(a.typ=="int"&&b.typ=="int"&&typ=="bool","unsupported condition")
  return out
 }
 if typ=="int"{
  typedIRByteRegionNeed(typedIRByteRegionIndex(a)&&typedIRByteRegionIndex(b),"unproved signed index interval")
  switch op{
  case token.AND:
   typedIRByteRegionNeed(b.lo==b.hi,"unproved mask constant")
   out.lo,out.hi=0,b.hi
  case token.ADD:
   typedIRByteRegionNeed(a.hi+b.hi<1<<31,"unproved signed add")
   out.lo,out.hi=a.lo+b.lo,a.hi+b.hi
  default:typedIRByteRegionNeed(false,"unproved signed operation")
  }
  out.bounded=true
  return out
 }
 typedIRByteRegionNeed((typ=="u32"||typ=="u64")&&a.typ==typ,"unproved modular arithmetic type")
 switch op{
 case token.ADD,token.MUL:
  typedIRByteRegionNeed(b.typ==typ,"unproved modular operand")
 case token.SHL,token.SHR:
  width:=int64(32);if typ=="u64"{width=64}
  typedIRByteRegionNeed((b.typ=="int"||b.typ=="untyped")&&b.bounded&&b.lo==b.hi&&b.lo>=0&&b.hi<width,"unproved shift")
 default:typedIRByteRegionNeed(false,"unproved modular operation")
 }
 return out
}

type typedIRByteRegionEffect struct{
 write bool
 window int
 index typedIRByteRegionValue
 value typedIRByteRegionValue
}
type typedIRByteRegionStore struct{obj types.Object; value typedIRByteRegionValue}
type typedIRByteRegionStep struct{kind string; obj types.Object; ordinal int; call IRSymbolID}
type typedIRByteRegionTrace struct{
 steps []typedIRByteRegionStep
 effects []typedIRByteRegionEffect
 stores []typedIRByteRegionStore
 calls []IRSymbolID
}
func (r *typedIRByteRegionTrace) access(write bool,w,idx,val typedIRByteRegionValue)typedIRByteRegionValue{
 typedIRByteRegionNeed(w.typ=="window"&&(w.window==0||w.window==1)&&typedIRByteRegionIndex(idx)&&len(r.effects)<32,"unproved indexed byte effect")
 if write{typedIRByteRegionNeed(val.typ=="byte"&&val.term!=nil,"unproved byte store")}else{
  val=typedIRByteRegionValue{typ:"byte",expr:fmt.Sprintf("r%d",len(r.effects)),term:&typedIRByteRegionTerm{kind:"sample",typ:"byte",sample:len(r.effects)}}
 }
 r.steps=append(r.steps,typedIRByteRegionStep{kind:"effect",ordinal:len(r.effects)})
 r.effects=append(r.effects,typedIRByteRegionEffect{write,w.window,idx,val})
 return val
}
type typedIRByteRegionFrame struct{
 p *IRProgram
 bindings *typedIRInstanceBindings
 f *IRFunction
 source *Package
 nodes map[IRSpan][]ast.Node
 symbols map[IRSymbolID]types.Object
 slots map[types.Object]typedIRByteRegionValue
 // Whole physical census, including unused indexed reads.
 values map[IRValueID]bool
 places map[IRPlaceID]bool
 trace *typedIRByteRegionTrace
 exprBudget *typedIRByteRegionExprBudget
}
func typedIRByteRegionScope(p *IRProgram,q *typedIRInterfacePlanner)bool{
 if p==nil||p.Compiler==nil||q==nil||q.program!=p||q.inventoryPending||
  q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||
  q.stock==nil||q.stock.bindings!=q.familyBindings||!q.stock.matches(p,q)||
  p.StockProfile==nil||p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||
  p.StockProfile.GoAMD64!="v1"||p.StockProfile.GoFlags!=""||p.StockProfile.GoExperiment!=""||
  p.Entry==0||p.IntBits!=64||p.GoSizes==nil||
  p.GoSizes.Sizeof(types.Typ[types.Int])!=8||len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||p.TestingGoVersion!=""||p.TestingGoRoot!=""||len(p.TestingProfile)!=0||
  p.pureSDKDiagnostic!=nil||p.readableModulePlan!=nil||p.archiveSource!=nil||
  p.constantEarlyReturnExplicitAppend||p.privateBoundedValueAppend!=nil||p.privateBoundedValueAppendPhases!=nil||
  p.exampleSourceProofMode||p.exampleSourceRoot!=nil||p.exampleCapture!=nil||
  p.manualPlan!=nil||p.localSourceDisposition!=nil||p.selectedSourceDispositions!=nil||
  p.selectedSourceModules!=nil||p.selectedSourceUse!=nil||p.privateInitializerPartition!=nil||
  p.selectedSubsetUse!=nil||p.selectedSubsetEndian!=nil||p.boundedSpreadAppend!=nil||
  p.manualResourcePlan!=nil||p.manualOrdinaryResources!=nil||p.ownedV7!=nil||
  p.archiveDisposableTerminal!=nil||p.archiveStartupPreview!=nil||p.manualLocalResourceSource!=nil||
  p.manualLocalResourcePlan!=nil||p.manualManifestPath!=""||len(p.manualBodies)!=0||
  len(p.manualInitializers)!=0||len(p.manualInitializerOwners)!=0||p.manualUnsafeRegions!=nil||
  p.externalPlan!=nil||p.externalValueStartup!=nil||p.externalValueEmission!=nil||
  p.externalManualProvider!=nil||len(p.externalManualEmissions)!=0||
  p.dependencyCapsuleInput!=nil||p.dependencyCapsuleProgram!=nil||p.capsuleProgress!=nil||
  p.Compiler.typedIRReadableLocals||p.Compiler.typedIRReadableModules||p.Compiler.heapProfileName!=""||p.Compiler.heapClasses!=""||p.Compiler.selectedLibrary!=nil{
  return false
 }
 // Advisory optional optimization predicate, never a normal graph error.
 // In 424e7b actions include iter, ready flag and represented sync.
 if len(q.stock.initializationActions())!=0{return false}
 // The normal graph carries this exact same-program eligibility marker
 // even when no actual reduction exists. This is not a special route.
 // A proof only for the first independent no-reduction profile cannot
 // transfer to an actual reduced sibling or a stale/incomplete graph.
 g:=q.familyBindings.Graph
 if g.constantEarlyReturnProgram!=p||!g.constantEarlyReturnOrdinaryGraph()||g.archiveCutObservation!=nil||
  g.selectedSourceProgram!=nil||g.manualPlan!=nil||g.expanded!=len(g.instances)||len(g.instances)==0{return false}
 for i,inst:=range g.instances{if inst==nil||inst.ID!=IRInstanceID(i+1)||inst.constantEarlyReturn!=nil{return false}}
 // This first checked region profile owns only checked local sources
 // with no package-level state or initializer. Dependency-first
 // normal InitPackages metadata is required and is never removed.
 seenFiles:=map[IRFileID]bool{}
 seenInit:=map[IRPackageID]bool{}
 if len(p.InitPackages)!=len(p.Packages)-1{return false}
 for _,id:=range p.InitPackages{
  if id==0||int(id)>=len(p.Packages)||seenInit[id]{return false}
  pkg:=p.Packages[id];x:=p.SourcePackage(id)
  if pkg.ID!=id||x==nil||x.Type==nil||x.Info==nil||p.packageIDs[x.Type]!=id||
   pkg.Path!=x.Type.Path()||len(x.Info.InitOrder)!=0||len(pkg.InitOrder)!=0||
   len(pkg.Globals)!=0||len(pkg.InitFuncs)!=0||pkg.InitFunction!=0||
   len(pkg.Files)==0||len(pkg.Files)!=len(x.Files){return false}
  for _,dep:=range x.Type.Imports(){
   k:=p.packageIDs[dep]
   if k==0||p.SourcePackage(k)==nil||p.SourcePackage(k).Type!=dep||!seenInit[k]{return false}
  }
  actualAST:=map[*ast.File]bool{};for _,f:=range x.Files{if f==nil||actualAST[f]{return false};actualAST[f]=true}
  checkedImports:=map[*types.Package]bool{}
  for _,fid:=range pkg.Files{
   if fid==0||int(fid)>=len(p.Files)||seenFiles[fid]{return false}
   f:=p.Files[fid]
   if f.ID!=fid||f.Package!=id||f.AST==nil||!actualAST[f.AST]||p.fileIDs[f.AST]!=fid||f.Physical==""||len(f.Source)==0{return false}
   if len(f.Source)>4<<20||!filepath.IsAbs(f.Physical)||filepath.Clean(f.Physical)!=f.Physical{return false}
   actual,err:=filepath.EvalSymlinks(f.Physical);if err!=nil||actual!=f.Physical{return false}
   info,err:=os.Lstat(f.Physical);if err!=nil||!info.Mode().IsRegular()||info.Size()!=int64(len(f.Source)){return false}
   raw,err:=os.ReadFile(f.Physical);if err!=nil||!bytes.Equal(raw,f.Source){return false}
   // Even dormant blank/dot local imports are outside this first
   // source-complete explicit lexical import proof. This is a no-plan
   // result only: the complete ordinary source startup remains intact.
   for _,spec:=range f.AST.Imports{
    if spec==nil||spec.Path==nil||(spec.Name!=nil&&(spec.Name.Name=="."||spec.Name.Name=="_")){return false}
    var binding types.Object
    if spec.Name==nil{binding=x.Info.Implicits[spec]}else{binding=x.Info.Defs[spec.Name]}
    pkgName,ok:=binding.(*types.PkgName)
    if !ok||pkgName==nil||pkgName.Pkg()!=x.Type||pkgName.Imported()==nil{return false}
    dep:=pkgName.Imported();path,err:=strconv.Unquote(spec.Path.Value)
    if err!=nil||path!=dep.Path(){return false}
    joined:=false;for _,actual:=range x.Type.Imports(){if actual==dep{joined=true}}
    if !joined{return false}
    checkedImports[dep]=true
   }
   delete(actualAST,f.AST);seenFiles[fid]=true
  }
  if len(actualAST)!=0||len(checkedImports)!=len(x.Type.Imports()){return false}
  for _,dep:=range x.Type.Imports(){if !checkedImports[dep]{return false}}
  seenInit[id]=true
 }
 if len(seenFiles)!=len(p.Files)-1{return false}
 // Conservative region eligibility only. No new eligibility veto on ordinary
 // rendering, even when a different source graph has these operations.
 for _,f:=range p.Functions{
  if f==nil{return false}
  if f.Closure!=0||f.Receiver!=0||len(f.Captures)+len(f.CapturedCells)!=0||f.ManualAdapter!=0||f.localResource!=nil{return false}
  for _,b:=range f.Blocks{for _,r:=range b.Instrs{
   switch r.Op{
   case IRFuncRef,IRMethodRef,IRMakeClosure,IRCallInterface,IRDefer,IRRangeFuncCall,
     IRManualInvoke,IRManualInit,IRManualLocalResourceInvoke,IRNativeReceiverGuard,
     IRChanSend,IRChanRecv,IRSelectReady,IRSelectChoose,IRSelectDeadlock,IRSelectCommit,IRGo,IRGoMethod,IRGoClosure,IRGoIndirect:return false
   case IRCall:if r.Callee!=0||r.Receiver!=IRReceiverNone{return false}
   }
  }}
 }
 return true
}
func typedIRByteRegionFrameFor(p *IRProgram,bindings *typedIRInstanceBindings,f *IRFunction,r *typedIRByteRegionTrace,args []typedIRByteRegionValue,budget *typedIRByteRegionExprBudget)*typedIRByteRegionFrame{
 typedIRByteRegionNeed(budget!=nil&&budget.remaining>=0&&bindings!=nil&&bindings.Program==p&&bindings.Graph!=nil&&f!=nil&&f.Symbol!=0&&int(f.Symbol)<len(p.Symbols)&&p.Function(f.Symbol)==f&&
  f.Instance!=0&&f.Decl!=nil&&f.Body==f.Decl.Body&&f.Receiver==0&&f.Decl.Recv==nil&&
  f.Closure==0&&!f.InitOwner&&f.ManualAdapter==0&&f.localResource==nil&&
  len(f.Captures)+len(f.CapturedCells)==0&&f.File!=0&&int(f.File)<len(p.Files)&&
  f.RangeDeferOwner==0,"nonordinary function")
 src:=p.SourcePackage(f.Package);file:=p.Files[f.File]
 typedIRByteRegionNeed(src!=nil&&src.Type!=nil&&src.Info!=nil&&file.Package==f.Package&&file.AST!=nil&&file.Physical!="","missing actual source owner")
 found:=false;for _,d:=range file.AST.Decls{if d==f.Decl{found=true}}
 physical,err:=os.ReadFile(file.Physical)
 typedIRByteRegionNeed(found&&err==nil&&len(file.Source)>0&&bytes.Equal(physical,file.Source),"different physical source")
 obj,_:=src.Info.Defs[f.Decl.Name].(*types.Func)
 instance:=bindings.Graph.Instance(f.Instance)
 typedIRByteRegionNeed(instance!=nil&&instance.ID==f.Instance&&!instance.External&&!instance.InitOwner&&instance.Manual==nil&&instance.LocalResource==nil&&
  instance.Origin==obj&&instance.Decl==f.Decl&&instance.Package==src&&instance.Signature!=nil&&len(instance.Args)==0&&
  bindings.functions[f.Instance]==f.Symbol,"different actual concrete source instance")
 typedIRByteRegionNeed(obj!=nil&&obj.Pkg()==src.Type&&obj.Origin()==obj&&p.Symbols[f.Symbol].Object==obj&&
  f.Signature!=0&&int(f.Signature)<len(p.Types)&&types.Identical(obj.Type(),p.Types[f.Signature].Go),"different typed function identity")
 sig,_:=obj.Type().(*types.Signature)
 typedIRByteRegionNeed(sig!=nil&&sig.Recv()==nil&&!sig.Variadic()&&(sig.TypeParams()==nil||sig.TypeParams().Len()==0)&&
  sig.Params().Len()==len(f.Params)&&sig.Results().Len()==len(f.Results)&&len(args)==len(f.Params)&&types.Identical(sig,instance.Signature),"different checked signature")
 x:=&typedIRByteRegionFrame{p:p,bindings:bindings,f:f,source:src,nodes:map[IRSpan][]ast.Node{},symbols:map[IRSymbolID]types.Object{},
  slots:map[types.Object]typedIRByteRegionValue{},values:map[IRValueID]bool{},places:map[IRPlaceID]bool{},trace:r,exprBudget:budget}
 ast.Inspect(f.Decl,func(n ast.Node)bool{
  if n!=nil{sp:=p.Span(f.File,n);typedIRByteRegionNeed(sp.File==f.File&&sp.Start>=0&&sp.End>sp.Start&&sp.End<=len(file.Source),"unproved physical span");x.nodes[sp]=append(x.nodes[sp],n)}
  return true
 })
 for i,id:=range f.Params{
  typedIRByteRegionNeed(id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].Object==sig.Params().At(i)&&bindings.locals[f.Instance][sig.Params().At(i)]==id&&
   !p.Symbols[id].Global&&!p.Symbols[id].External&&p.Symbols[id].Kind==IRSymbolVar&&p.Symbols[id].Package==f.Package&&
   typedIRByteRegionType(sig.Params().At(i).Type())==args[i].typ,"different checked formal")
  x.symbols[id]=sig.Params().At(i);x.slots[sig.Params().At(i)]=args[i]
 }
 for _,id:=range f.Locals{
  typedIRByteRegionNeed(id!=0&&int(id)<len(p.Symbols)&&x.symbols[id]==nil,"unproved local slot")
  v,_:=p.Symbols[id].Object.(*types.Var)
  typedIRByteRegionNeed(v!=nil&&v.Pkg()==src.Type&&bindings.locals[f.Instance][v]==id&&!p.Symbols[id].Global&&!p.Symbols[id].External&&
   p.Symbols[id].Kind==IRSymbolVar&&p.Symbols[id].Package==f.Package&&typedIRByteRegionType(v.Type())!="","unproved actual local")
  x.symbols[id]=v
 }
 return x
}
func (x *typedIRByteRegionFrame) typ(id IRTypeID)string{
 typedIRByteRegionNeed(id!=0&&int(id)<len(x.p.Types),"missing checked type")
 s:=typedIRByteRegionType(x.p.Types[id].Go);typedIRByteRegionNeed(s!="","unsupported checked type")
 return s
}
func (x *typedIRByteRegionFrame) cell(id IRSymbolID)types.Object{
 obj:=x.symbols[id];typedIRByteRegionNeed(obj!=nil,"unowned symbol place");return obj
}
func (x *typedIRByteRegionFrame) node(sp IRSpan,yes func(ast.Node)bool)bool{
 for _,n:=range x.nodes[sp]{if yes(n){return true}};return false
}
func (x *typedIRByteRegionFrame) store(obj types.Object,v typedIRByteRegionValue){
 typedIRByteRegionNeed(obj!=nil&&typedIRByteRegionType(obj.Type())==v.typ&&v.typ!="window","unsupported local storage transition")
 x.slots[obj]=v;x.trace.steps=append(x.trace.steps,typedIRByteRegionStep{kind:"store",obj:obj})
 x.trace.stores=append(x.trace.stores,typedIRByteRegionStore{obj,v})
}
func (x *typedIRByteRegionFrame) slot(obj types.Object)typedIRByteRegionValue{
 v,ok:=x.slots[obj];typedIRByteRegionNeed(ok,"uninitialized slot");return v
}
func (x *typedIRByteRegionFrame) constExpr(e ast.Expr)(typedIRByteRegionValue,bool){
 tv,ok:=x.source.Info.Types[e]
 if !ok||tv.Value==nil{return typedIRByteRegionValue{},false}
 typedIRByteRegionNeed(tv.Value.Kind()==constant.Int,"unproved source constant kind")
 n,ok:=constant.Int64Val(tv.Value);typedIRByteRegionNeed(ok,"unproved integer constant")
 return typedIRByteRegionConst(typedIRByteRegionType(tv.Type),n),true
}
func (x *typedIRByteRegionFrame) sourceObject(e ast.Expr)types.Object{
 id,ok:=ast.Unparen(e).(*ast.Ident);typedIRByteRegionNeed(ok,"nonlocal source object")
 return x.source.Info.ObjectOf(id)
}
func (x *typedIRByteRegionFrame) sourceExpr(e ast.Expr)typedIRByteRegionValue{
 e=ast.Unparen(e)
 if v,ok:=x.constExpr(e);ok{return v}
 typ:=typedIRByteRegionType(x.source.Info.TypeOf(e))
 switch y:=e.(type){
 case *ast.Ident:return x.slot(x.sourceObject(y))
 case *ast.BinaryExpr:return typedIRByteRegionBin(y.Op,x.sourceExpr(y.X),x.sourceExpr(y.Y),typ,x.exprBudget)
 case *ast.CallExpr:
  typedIRByteRegionNeed(len(y.Args)==1&&x.source.Info.Types[y.Fun].IsType()&&!y.Ellipsis.IsValid(),"unproved scalar source conversion")
  return typedIRByteRegionConvert(x.sourceExpr(y.Args[0]),typ,x.exprBudget)
 case *ast.IndexExpr:
  return x.trace.access(false,x.sourceExpr(y.X),x.sourceExpr(y.Index),typedIRByteRegionValue{})
 default:panic(typedIRByteRegionRefusal("unproved source expression"))
 }
}
func (x *typedIRByteRegionFrame) sourceBody(body []ast.Stmt,depth int){
 for _,s:=range body{
  switch y:=s.(type){
  case *ast.AssignStmt:
   typedIRByteRegionNeed(len(y.Lhs)==1&&len(y.Rhs)==1,"unproved source assignment arity")
   lhs:=ast.Unparen(y.Lhs[0])
   switch z:=lhs.(type){
   case *ast.Ident:
    if z.Name=="_"{typedIRByteRegionNeed(y.Tok==token.ASSIGN,"unsupported discarded source");_ = x.sourceExpr(y.Rhs[0]);continue}
    obj:=x.sourceObject(z);typedIRByteRegionNeed(obj!=nil,"missing assignment object")
    value:=x.sourceExpr(y.Rhs[0]);want:=typedIRByteRegionType(obj.Type())
    if y.Tok==token.ADD_ASSIGN{value=typedIRByteRegionBin(token.ADD,x.slot(obj),value,want,x.exprBudget)}else{
     typedIRByteRegionNeed(y.Tok==token.DEFINE||y.Tok==token.ASSIGN,"unsupported assignment")
     value=typedIRByteRegionConvert(value,want,x.exprBudget)
    }
    x.store(obj,value)
   case *ast.IndexExpr:
    typedIRByteRegionNeed(y.Tok==token.ASSIGN,"unsupported indexed assignment")
    w,idx:=x.sourceExpr(z.X),x.sourceExpr(z.Index)
    x.trace.access(true,w,idx,typedIRByteRegionConvert(x.sourceExpr(y.Rhs[0]),"byte",x.exprBudget))
   default:panic(typedIRByteRegionRefusal("unproved destination"))
   }
  case *ast.ExprStmt:
   call,ok:=ast.Unparen(y.X).(*ast.CallExpr);typedIRByteRegionNeed(ok&&!call.Ellipsis.IsValid(),"unproved source helper site")
   target:=x.target(call.Fun)
   args:=make([]typedIRByteRegionValue,len(call.Args))
   for i,e:=range call.Args{args[i]=x.sourceExpr(e)}
   x.helper(target,args,depth,true)
  default:panic(typedIRByteRegionRefusal("unproved source loop body statement"))
  }
 }
}
// Rejoin the actual selected import binding, rather than inferring
// ownership from a selector's spelling or matching package path.
func typedIRByteRegionDirectObject(p *IRProgram,file IRFile,fun ast.Expr)(*types.Func,IRPackageID){
 caller:=p.SourcePackage(file.Package)
 typedIRByteRegionNeed(caller!=nil&&caller.Type!=nil&&caller.Info!=nil&&file.AST!=nil,"missing actual lexical caller package")
 var obj *types.Func
 var owner *types.Package
 switch e:=ast.Unparen(fun).(type){
 case *ast.Ident:
  obj,_=caller.Info.Uses[e].(*types.Func)
  owner=caller.Type
 case *ast.SelectorExpr:
  base,ok:=ast.Unparen(e.X).(*ast.Ident)
  typedIRByteRegionNeed(ok&&caller.Info.Selections[e]==nil,"not a checked package selector")
  imported,_:=caller.Info.Uses[base].(*types.PkgName)
  typedIRByteRegionNeed(imported!=nil&&imported.Pkg()==caller.Type&&imported.Imported()!=nil&&
   imported.Imported()!=caller.Type,"different checked package-name identity")
  owner=imported.Imported()
  obj,_=caller.Info.Uses[e.Sel].(*types.Func)
  typedIRByteRegionNeed(obj!=nil&&obj.Exported(),"unproved checked exported selector")
  imports:=0;for _,dep:=range caller.Type.Imports(){if dep==owner{imports++}}
  typedIRByteRegionNeed(imports==1,"missing canonical actual direct import")
  specs:=0
  for _,spec:=range file.AST.Imports{
   var binding types.Object
   if spec.Name==nil{binding=caller.Info.Implicits[spec]}else{binding=caller.Info.Defs[spec.Name]}
   if binding!=imported{continue}
   path,err:=strconv.Unquote(spec.Path.Value)
   typedIRByteRegionNeed(err==nil&&path==owner.Path()&&(spec.Name==nil||(spec.Name.Name!="."&&spec.Name.Name!="_")),"different exact selected import source")
   specs++
  }
  typedIRByteRegionNeed(specs==1,"missing actual lexical imported package binding")
 default:panic(typedIRByteRegionRefusal("not an actual local direct function target"))
 }
 typedIRByteRegionNeed(obj!=nil&&owner!=nil&&obj.Pkg()==owner&&obj.Origin()==obj&&owner.Scope().Lookup(obj.Name())==obj,"different canonical function declaration")
 pkg:=p.packageIDs[owner]
 typedIRByteRegionNeed(pkg!=0&&p.SourcePackage(pkg)!=nil&&p.SourcePackage(pkg).Type==owner,"unowned local direct function package")
 sig,_:=obj.Type().(*types.Signature)
 typedIRByteRegionNeed(sig!=nil&&sig.Recv()==nil&&!sig.Variadic()&&
  typedIRParamLen(sig.TypeParams())==0&&typedIRParamLen(sig.RecvTypeParams())==0,"unproved direct function signature")
 return obj,pkg
}
func (x *typedIRByteRegionFrame) target(fun ast.Expr)*IRFunction{
 obj,pkg:=typedIRByteRegionDirectObject(x.p,x.p.Files[x.f.File],fun)
 ref,ok:=x.bindings.Graph.Resolve(x.f.Instance,fun)
 typedIRByteRegionNeed(ok&&ref.Kind==typedIRDirectFunction&&ref.Origin==obj&&ref.Instance!=0&&ref.Signature!=nil,"different checked direct graph edge")
 sym:=x.bindings.functions[ref.Instance]
 target:=x.p.Function(sym)
 typedIRByteRegionNeed(sym!=0&&target!=nil&&target.Symbol==sym&&target.Instance==ref.Instance&&target.Package==pkg&&
  int(sym)<len(x.p.Symbols)&&x.p.Symbols[sym].Object==obj&&len(target.Results)==0&&target.Signature!=0&&
  int(target.Signature)<len(x.p.Types)&&types.Identical(x.p.Types[target.Signature].Go,ref.Signature),"unproved direct actual helper target")
 return target
}
func (x *typedIRByteRegionFrame) helper(f *IRFunction,args []typedIRByteRegionValue,depth int,source bool){
 typedIRByteRegionNeed(depth<3&&f!=x.f&&len(f.Blocks)==2&&f.Entry==1&&len(f.Results)==0&&len(x.trace.calls)<8,"unproved helper DAG")
 for _,id:=range x.trace.calls{typedIRByteRegionNeed(id!=f.Symbol,"repeated or recursive helper")}
 x.trace.steps=append(x.trace.steps,typedIRByteRegionStep{kind:"call",call:f.Symbol})
 x.trace.calls=append(x.trace.calls,f.Symbol)
 q:=typedIRByteRegionFrameFor(x.p,x.bindings,f,x.trace,args,x.exprBudget)
 if source{q.sourceBody(f.Body.List,depth+1);return}
 ret:=q.block(f.Blocks[1],depth+1)
 typedIRByteRegionNeed(f.Blocks[1].Term.Kind==IRReturn&&len(ret)==0&&f.Blocks[1].Term.Span==q.p.Span(f.File,f.Decl),"different helper return")
 q.complete()
}
func (x *typedIRByteRegionFrame) complete(){
 typedIRByteRegionNeed(len(x.values)==len(x.f.Values)-1&&len(x.places)==len(x.f.Places)-1,"unaccounted physical rows/places")
}

// Symbolically interpret one actual block, with no cross-block SSA.
func (x *typedIRByteRegionFrame) block(b IRBlock,depth int)[]typedIRByteRegionValue{
 rowIndex:=-1
 defer func(){if v:=recover();v!=nil{if e,ok:=v.(typedIRByteRegionRefusal);ok{panic(typedIRByteRegionRefusal(fmt.Sprintf("symbol %d block %d row %d: %s",x.f.Symbol,b.ID,rowIndex,e)))};panic(v)}}()
 vals:=map[IRValueID]typedIRByteRegionValue{}
 use:=map[IRValueID]int{}
 discarded:=map[IRValueID]bool{}
 get:=func(id IRValueID)typedIRByteRegionValue{v,ok:=vals[id];typedIRByteRegionNeed(ok,"unsampled or cross-block value");use[id]++;return v}
 place:=func(id IRPlaceID)(IRPlace,types.Object,typedIRByteRegionValue,typedIRByteRegionValue){
  typedIRByteRegionNeed(id!=0&&int(id)<len(x.f.Places),"bad physical place")
  p:=x.f.Places[id];x.places[id]=true
  typedIRByteRegionNeed(p.ID==id&&p.Parent==0&&len(p.Field)==0,"projected or different physical place")
  if p.Kind==IRPlaceSymbol{
   obj:=x.cell(p.Symbol)
   typedIRByteRegionNeed(p.Base==0&&p.Index==0&&x.typ(p.Type)==typedIRByteRegionType(obj.Type()),"different symbol place")
   typedIRByteRegionNeed(x.node(p.Span,func(n ast.Node)bool{
    if z,ok:=n.(*ast.Ident);ok{return x.source.Info.ObjectOf(z)==obj}
    if z,ok:=n.(*ast.ForStmt);ok{a,ok:=z.Init.(*ast.AssignStmt);return ok&&len(a.Lhs)==1&&x.sourceObject(a.Lhs[0])==obj}
    return false
   }),"different symbol source binding")
   return p,obj,typedIRByteRegionValue{},typedIRByteRegionValue{}
  }
  typedIRByteRegionNeed(p.Kind==IRPlaceIndex&&p.Symbol==0&&x.typ(p.Type)=="byte"&&
   x.node(p.Span,func(n ast.Node)bool{z,ok:=n.(*ast.IndexExpr);return ok&&typedIRByteRegionType(x.source.Info.TypeOf(z.X))=="window"}),"different indexed source place")
  return p,nil,get(p.Base),get(p.Index)
 }
 for row,r:=range b.Instrs{
  rowIndex=row
  typedIRByteRegionNeed(len(x.nodes[r.Span])>0&&r.Callee==0&&r.Closure==0&&r.Receiver==IRReceiverNone&&
   r.DeclaringReceiver==0&&len(r.FieldPath)==0&&!r.Spread&&!r.Ellipsis&&r.BoundMask==0&&
   len(r.CompositeKeys)==0&&r.Index==0&&len(r.SelectCases)==0&&!r.SelectDefault,"unproved instruction metadata")
  typedIRByteRegionNeed((r.Op==IRCall||r.Instance==0)&&(r.Op==IRCall||r.Op==IRDeclare||r.Symbol==0)&&
   (r.Op==IRConst||r.Constant==nil)&&(r.Op==IRBinary||r.Token==token.ILLEGAL),"unproved instruction ownership")
  arity:=func(in,out,places int){typedIRByteRegionNeed(len(r.Inputs)==in&&len(r.Results)==out&&len(r.Places)==places,"different instruction arity")}
  put:=func(v typedIRByteRegionValue){
   id:=r.Results[0];typedIRByteRegionNeed(id!=0&&int(id)<len(x.f.Values)&&!x.values[id]&&
    x.f.Values[id].ID==id&&x.f.Values[id].Span==r.Span&&x.typ(x.f.Values[id].Type)==v.typ&&x.typ(r.Type)==v.typ,"different physical SSA destination")
   vals[id]=v;x.values[id]=true
  }
  switch r.Op{
  case IRConst:
   arity(0,1,0);typedIRByteRegionNeed(r.Constant!=nil&&r.Constant.Kind()==constant.Int,"unproved IR constant")
   n,ok:=constant.Int64Val(r.Constant);typedIRByteRegionNeed(ok,"unproved IR constant range")
   typedIRByteRegionNeed(x.node(r.Span,func(z ast.Node)bool{
    if e,ok:=z.(ast.Expr);ok{tv:=x.source.Info.Types[e];return tv.Value!=nil&&constant.Compare(tv.Value,token.EQL,r.Constant)}
    if e,ok:=z.(*ast.IncDecStmt);ok{return e.Tok==token.INC&&n==1}
    return false
   }),"different checked constant node")
   put(typedIRByteRegionConst(x.typ(r.Type),n))
  case IRDeclare:
   arity(0,0,0);obj:=x.cell(r.Symbol)
   typedIRByteRegionNeed(x.typ(r.Type)==typedIRByteRegionType(obj.Type())&&
    x.node(r.Span,func(z ast.Node)bool{switch a:=z.(type){
     case *ast.AssignStmt:return a.Tok==token.DEFINE&&len(a.Lhs)==1&&x.sourceObject(a.Lhs[0])==obj
     case *ast.ForStmt:d,ok:=a.Init.(*ast.AssignStmt);return ok&&len(d.Lhs)==1&&x.sourceObject(d.Lhs[0])==obj
    };return false}),"different source declaration")
   delete(x.slots,obj)
  case IRLoad:
   arity(0,1,1);p,obj,w,i:=place(r.Places[0])
   if obj!=nil{put(x.slot(obj))}else{
    put(x.trace.access(false,w,i,typedIRByteRegionValue{}))
    // The only unused physical value may be the original discarded
    // indexed read, never an unchecked unused load or computation.
    for _,ns:=range x.nodes{for _,n:=range ns{if a,ok:=n.(*ast.AssignStmt);ok&&a.Tok==token.ASSIGN&&len(a.Lhs)==1&&len(a.Rhs)==1{
     if id,ok:=a.Lhs[0].(*ast.Ident);ok&&id.Name=="_"&&x.p.Span(x.f.File,a.Rhs[0])==p.Span{discarded[r.Results[0]]=true}
    }}}
   }
  case IRStore:
   arity(1,0,1);typedIRByteRegionNeed(r.Type==0,"unexpected store type")
   _,obj,w,i:=place(r.Places[0]);v:=get(r.Inputs[0])
   if obj!=nil{x.store(obj,v)}else{x.trace.access(true,w,i,v)}
  case IRBinary:
   arity(2,1,0)
   typedIRByteRegionNeed(x.node(r.Span,func(z ast.Node)bool{switch a:=z.(type){
    case *ast.BinaryExpr:return a.Op==r.Token
    case *ast.AssignStmt:return a.Tok==token.ADD_ASSIGN&&r.Token==token.ADD
    case *ast.IncDecStmt:return a.Tok==token.INC&&r.Token==token.ADD
   };return false}),"different checked binary node")
   put(typedIRByteRegionBin(r.Token,get(r.Inputs[0]),get(r.Inputs[1]),x.typ(r.Type),x.exprBudget))
  case IRConvert:
   arity(1,1,0);v:=get(r.Inputs[0])
   typedIRByteRegionNeed(x.node(r.Span,func(z ast.Node)bool{
    if c,ok:=z.(*ast.CallExpr);ok{return len(c.Args)==1&&x.source.Info.Types[c.Fun].IsType()&&typedIRByteRegionType(x.source.Info.TypeOf(c))==x.typ(r.Type)}
    if e,ok:=z.(ast.Expr);ok{return x.source.Info.Types[e].Value!=nil&&v.typ=="untyped"}
    return false
   }),"different conversion source")
   put(typedIRByteRegionConvert(v,x.typ(r.Type),x.exprBudget))
  case IRCall:
   typedIRByteRegionNeed(r.Symbol!=0&&r.Instance!=0&&int(r.Symbol)<len(x.p.Symbols),"unproved direct call")
   var target *IRFunction
   var call *ast.CallExpr
   for _,z:=range x.nodes[r.Span]{if c,ok:=z.(*ast.CallExpr);ok{
    typedIRByteRegionNeed(call==nil&&!c.Ellipsis.IsValid(),"unproved source call node")
    call=c;target=x.target(c.Fun)
   }}
   typedIRByteRegionNeed(call!=nil&&target!=nil&&target.Symbol==r.Symbol&&target.Instance==r.Instance&&target.Signature==r.Type,"different actual source call/instance")
   arity(len(target.Params),0,0)
   typedIRByteRegionNeed(len(call.Args)==len(r.Inputs),"different argument source arity")
   args:=make([]typedIRByteRegionValue,len(r.Inputs))
   for i,id:=range r.Inputs{
    args[i]=get(id)
    typedIRByteRegionNeed(x.f.Values[id].Span==x.p.Span(x.f.File,ast.Unparen(call.Args[i])),"different actual helper operand source ordinal")
   }
   x.helper(target,args,depth,false)
  default:panic(typedIRByteRegionRefusal("unproved physical operation"))
  }
 }
 rowIndex=len(b.Instrs)
 typedIRByteRegionNeed(!b.Term.UseResultSlots&&len(x.nodes[b.Term.Span])>0,"different physical terminal source")
 var out []typedIRByteRegionValue
 for _,id:=range b.Term.Inputs{out=append(out,get(id))}
 for id:=range vals{typedIRByteRegionNeed(use[id]>0||discarded[id],"unaccounted sampled value")}
 return out
}

type typedIRByteRegionProof struct{
 extent [2]int64
 writer,observer int
 transition string
 transitionTerm *typedIRByteRegionTerm
 effects []typedIRByteRegionEffect
 calls []IRSymbolID
 rows int
 noReduction, emissionAuthority bool
}
func typedIRByteRegionProofFor(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction)(proof *typedIRByteRegionProof,refusal string){
 defer func(){if v:=recover();v!=nil{if e,ok:=v.(typedIRByteRegionRefusal);ok{proof=nil;refusal=string(e)}else{panic(v)}}}()
 typedIRByteRegionNeed(typedIRByteRegionScope(p,q),"no plan: nonordinary or active startup owner")
 args:=[]typedIRByteRegionValue{{typ:"window",window:0},{typ:"window",window:1},typedIRByteRegionVar("int","n"),typedIRByteRegionVar("u64","sum")}
 irTrace,srcTrace:=new(typedIRByteRegionTrace),new(typedIRByteRegionTrace)
 budget:=&typedIRByteRegionExprBudget{remaining:typedIRByteRegionProofExprByteLimit}
 x:=typedIRByteRegionFrameFor(p,q.familyBindings,f,irTrace,args,budget)
 src:=typedIRByteRegionFrameFor(p,q.familyBindings,f,srcTrace,args,budget)
 typedIRByteRegionNeed(len(f.Results)==1&&f.Results[0]!=0&&int(f.Results[0])<len(p.Symbols)&&p.Symbols[f.Results[0]].Type!=0&&int(p.Symbols[f.Results[0]].Type)<len(p.Types)&&
  typedIRByteRegionType(p.Types[p.Symbols[f.Results[0]].Type].Go)=="u64"&&len(f.Body.List)==2,"unproved result or source loop")
 loop,ok:=f.Body.List[0].(*ast.ForStmt);typedIRByteRegionNeed(ok&&loop.Init!=nil&&loop.Cond!=nil&&loop.Post!=nil,"unproved source loop")
 init,ok:=loop.Init.(*ast.AssignStmt);typedIRByteRegionNeed(ok&&init.Tok==token.DEFINE&&len(init.Lhs)==1&&len(init.Rhs)==1,"unproved induction declaration")
 iObj:=src.sourceObject(init.Lhs[0]);i0:=src.sourceExpr(init.Rhs[0])
 typedIRByteRegionNeed(iObj!=nil&&typedIRByteRegionType(iObj.Type())=="int"&&i0.bounded&&i0.lo==0&&i0.hi==0,"unproved induction start")
 cond,ok:=loop.Cond.(*ast.BinaryExpr);typedIRByteRegionNeed(ok&&cond.Op==token.LSS&&src.sourceObject(cond.X)==iObj&&src.sourceObject(cond.Y)==src.cell(f.Params[2]),"unproved signed loop condition")
 inc,ok:=loop.Post.(*ast.IncDecStmt);typedIRByteRegionNeed(ok&&inc.Tok==token.INC&&src.sourceObject(inc.X)==iObj,"unproved induction increment")
 ret,ok:=f.Body.List[1].(*ast.ReturnStmt);typedIRByteRegionNeed(ok&&len(ret.Results)==1&&src.sourceObject(ret.Results[0])==src.cell(f.Params[3]),"unproved scalar result")
 fresh,err:=typedIRLoopFresh(src.source,loop);typedIRByteRegionNeed(err==nil&&fresh,"unproved checker-effective loop variable lifetime")
 // Physical topology, derived from exact targets, not fixture block IDs.
 graph:=typedIRReadablePhysicalGraph(p,f)
 typedIRByteRegionNeed(graph!=nil&&len(f.Blocks)==6,"unproved physical single-loop graph")
 pre:=f.Entry;typedIRByteRegionNeed(f.Blocks[pre].Term.Kind==IRJump,"unproved preheader")
 head:=f.Blocks[pre].Term.Targets[0];typedIRByteRegionNeed(f.Blocks[head].Term.Kind==IRBranch,"unproved loop header")
 body,done:=f.Blocks[head].Term.Targets[0],f.Blocks[head].Term.Targets[1]
 typedIRByteRegionNeed(f.Blocks[body].Term.Kind==IRJump&&f.Blocks[done].Term.Kind==IRReturn,"unproved loop exit/body")
 latch:=f.Blocks[body].Term.Targets[0];typedIRByteRegionNeed(f.Blocks[latch].Term.Kind==IRJump&&f.Blocks[latch].Term.Targets[0]==head,"unproved latch")
 blocks:=map[IRBlockID]bool{pre:true,head:true,body:true,done:true,latch:true}
 typedIRByteRegionNeed(len(blocks)==5&&len(graph.predecessors[pre])==0&&len(graph.predecessors[head])==2&&
  len(graph.predecessors[body])==1&&len(graph.predecessors[latch])==1&&len(graph.predecessors[done])==1,"unproved physical dominance/edges")
 loopSpan:=p.Span(f.File,loop)
 for _,id:=range []IRBlockID{pre,head,body,latch}{typedIRByteRegionNeed(f.Blocks[id].Term.Span==loopSpan,"different loop terminal source")}
 typedIRByteRegionNeed(f.Blocks[done].Term.Span==p.Span(f.File,ret),"different return source")
 _=x.block(f.Blocks[pre],0)
 typedIRByteRegionNeed(len(irTrace.stores)==1&&irTrace.stores[0].obj==iObj&&x.slot(iObj).expr==i0.expr&&len(irTrace.effects)+len(irTrace.calls)==0,"unproved preheader state")
 irTrace.stores=nil;irTrace.steps=nil
 i:=typedIRByteRegionVar("int","i");i.bounded=true;i.lo=0;i.hi=typedIRByteRegionLimit-1
 x.slots[iObj]=i;src.slots[iObj]=i
 h:=x.block(f.Blocks[head],0)
 typedIRByteRegionNeed(len(h)==1&&typedIRByteRegionEqual(h[0],src.sourceExpr(loop.Cond))&&len(irTrace.stores)+len(irTrace.effects)+len(irTrace.calls)+len(irTrace.steps)==0,"different checked header")
 src.sourceBody(loop.Body.List,0)
 _=x.block(f.Blocks[body],0)
 typedIRByteRegionNeed(reflect.DeepEqual(irTrace,srcTrace)&&typedIRByteRegionEqual(x.slot(iObj),i)&&typedIRByteRegionEqual(src.slot(iObj),i)&&
  typedIRByteRegionEqual(x.slot(x.cell(f.Params[3])),src.slot(src.cell(f.Params[3]))),"different source/IR ordered effect or scalar transfer")
 carry:=x.cell(f.Params[3]);updates:=0
 for _,s:=range irTrace.stores{if s.obj==carry{updates++};typedIRByteRegionNeed(s.obj!=iObj&&s.obj!=x.cell(f.Params[2]),"unproved induction/bound mutation")}
 typedIRByteRegionNeed(updates==1&&len(irTrace.steps)>0&&irTrace.steps[len(irTrace.steps)-1]==(typedIRByteRegionStep{kind:"store",obj:carry}),"unproved final accumulator transition after ordered byte effects")
 proof=&typedIRByteRegionProof{effects:append([]typedIRByteRegionEffect(nil),irTrace.effects...),calls:append([]IRSymbolID(nil),irTrace.calls...),transition:x.slot(carry).expr,transitionTerm:x.slot(carry).term,noReduction:true}
 proof.writer=-1;proof.observer=-1
 seenObservedRead:=false
 for _,e:=range proof.effects{
  if e.write{
   if proof.writer==-1{proof.writer=e.window;proof.observer=1-e.window}
   typedIRByteRegionNeed(proof.writer==e.window,"unproved single writer role")
  }
  if !e.write&&proof.writer!=-1&&e.window==proof.observer{seenObservedRead=true}
  if e.index.hi+1>proof.extent[e.window]{proof.extent[e.window]=e.index.hi+1}
 }
 typedIRByteRegionNeed(proof.writer!=-1&&seenObservedRead&&proof.extent[0]>0&&proof.extent[1]>0,"missing ordered writer/observer effect")
 irTrace.effects=nil;irTrace.calls=nil;irTrace.stores=nil;irTrace.steps=nil
 _=x.block(f.Blocks[latch],0)
 next:=typedIRByteRegionBin(token.ADD,i,typedIRByteRegionConst("int",1),"int",budget)
 typedIRByteRegionNeed(len(irTrace.stores)==2&&reflect.DeepEqual(irTrace.stores[0],typedIRByteRegionStore{iObj,i})&&
  reflect.DeepEqual(irTrace.stores[1],typedIRByteRegionStore{iObj,next})&&typedIRByteRegionEqual(x.slot(iObj),next)&&len(irTrace.effects)+len(irTrace.calls)==0,"different physical copy-through latch")
 irTrace.stores=nil;irTrace.steps=nil
 // Exit uses the live accumulator, not one stale SSA sample from the body.
 x.slots[carry]=typedIRByteRegionVar("u64","sum")
 end:=x.block(f.Blocks[done],0)
 typedIRByteRegionNeed(len(end)==1&&typedIRByteRegionEqual(end[0],x.slot(carry))&&len(irTrace.stores)+len(irTrace.effects)+len(irTrace.calls)+len(irTrace.steps)==0,"different checked return")
 x.complete()
 for _,b:=range f.Blocks{proof.rows+=len(b.Instrs)}
 // Every source use of the exact candidate/helper objects must be a
 // checked physical direct call site. Other functions are not granted.
 targets:=map[types.Object]*IRFunction{p.Symbols[f.Symbol].Object:f}
 for _,id:=range proof.calls{target:=p.Function(id);targets[p.Symbols[id].Object]=target}
 type callKey struct{
  caller,target IRSymbolID; callerInstance,targetInstance IRInstanceID; span IRSpan
 }
 astCalls:=map[callKey]*ast.CallExpr{}
 irCalls:=map[callKey]bool{}
 for i:=1;i<len(p.Files);i++{
  file:=p.Files[i];owner:=p.SourcePackage(file.Package)
  typedIRByteRegionNeed(owner!=nil&&owner.Info!=nil,"missing checked ingress file package")
  direct:=map[*ast.Ident]*ast.CallExpr{}
  ast.Inspect(file.AST,func(n ast.Node)bool{
   if c,ok:=n.(*ast.CallExpr);ok{switch fun:=ast.Unparen(c.Fun).(type){
    case *ast.Ident:direct[fun]=c
    case *ast.SelectorExpr:direct[fun.Sel]=c
   }}
   return true
  })
  ast.Inspect(file.AST,func(n ast.Node)bool{
   if id,ok:=n.(*ast.Ident);ok{if target:=targets[owner.Info.Uses[id]];target!=nil{
    c:=direct[id]
    typedIRByteRegionNeed(c!=nil&&!c.Ellipsis.IsValid(),"noncall source ingress")
    obj,pkg:=typedIRByteRegionDirectObject(p,file,c.Fun)
    typedIRByteRegionNeed(target.Package==pkg&&p.Symbols[target.Symbol].Object==obj,"different checked ingress target source")
    // A real selected ancestor function, not a guessed name or span.
    // This first profile has no global initializer or closure ingress.
    var caller *IRFunction
    for _,fn:=range p.Functions{
     if fn==nil||fn.File!=file.ID||fn.Decl==nil||fn.Body==nil||fn.Closure!=0||fn.InitOwner{continue}
     contains:=false
     ast.Inspect(fn.Body,func(z ast.Node)bool{if z==c{contains=true};return !contains})
     if !contains{continue}
     typedIRByteRegionNeed(caller==nil,"multiple actual concrete ingress callers")
     caller=fn
    }
    typedIRByteRegionNeed(caller!=nil&&caller.Package==file.Package&&caller.Instance!=0&&
     q.familyBindings.functions[caller.Instance]==caller.Symbol&&p.Function(caller.Symbol)==caller,"missing actual concrete ingress caller")
    actual:=q.familyBindings.Graph.Instance(caller.Instance)
    typedIRByteRegionNeed(actual!=nil&&!actual.External&&!actual.InitOwner&&actual.Decl==caller.Decl&&actual.Package==owner&&
     actual.Origin==owner.Info.Defs[caller.Decl.Name]&&len(actual.Args)==0,"different checked ingress caller identity")
    ref,ok:=q.familyBindings.Graph.Resolve(caller.Instance,c.Fun)
    typedIRByteRegionNeed(ok&&ref.Kind==typedIRDirectFunction&&ref.Origin==obj&&ref.Instance==target.Instance&&ref.Signature!=nil&&
     types.Identical(ref.Signature,p.Types[target.Signature].Go),"different actual source ingress graph edge")
    key:=callKey{caller.Symbol,target.Symbol,caller.Instance,target.Instance,p.Span(file.ID,c)}
    typedIRByteRegionNeed(astCalls[key]==nil,"duplicate actual checked ingress")
    astCalls[key]=c
   }};return true
  })
 }
 for _,fn:=range p.Functions{if fn!=nil{for _,b:=range fn.Blocks{for _,r:=range b.Instrs{
  var target *IRFunction
  if r.Symbol!=0&&int(r.Symbol)<len(p.Symbols){target=targets[p.Symbols[r.Symbol].Object]}
  if r.Instance!=0{for _,candidate:=range targets{if candidate.Instance==r.Instance{typedIRByteRegionNeed(target==candidate,"different direct physical instance ingress")}}}
  if target!=nil{
   typedIRByteRegionNeed(r.Op==IRCall&&r.Symbol==target.Symbol&&r.Instance==target.Instance&&r.Callee==0&&r.Receiver==IRReceiverNone&&
    r.Type==target.Signature&&len(r.Inputs)==len(target.Params)&&len(r.Results)==len(target.Results),"noncall/different physical ingress")
   key:=callKey{fn.Symbol,target.Symbol,fn.Instance,target.Instance,r.Span}
   c:=astCalls[key]
   typedIRByteRegionNeed(c!=nil&&!irCalls[key]&&len(c.Args)==len(r.Inputs),"unjoined physical ingress")
   for ordinal,id:=range r.Inputs{
    typedIRByteRegionNeed(id!=0&&int(id)<len(fn.Values)&&fn.Values[id].ID==id&&
     fn.Values[id].Type==p.Symbols[target.Params[ordinal]].Type&&
     fn.Values[id].Span==p.Span(fn.File,ast.Unparen(c.Args[ordinal])),"different physical ingress argument ordinal")
   }
   irCalls[key]=true
  }
 }}}}
 typedIRByteRegionNeed(len(irCalls)>0&&len(irCalls)==len(astCalls),"different source/physical direct ingress")
 for key:=range astCalls{typedIRByteRegionNeed(irCalls[key],"missing physical direct ingress")}
 return proof,""
}

func typedIRByteRegionRenderTerm(t *typedIRByteRegionTerm,read map[int]bool,budget *int)(string,error){
 if t==nil||budget==nil||*budget<=0{return "",fmt.Errorf("missing or excessive typed scalar tree")}
 *budget=*budget-1
 leaf:=t.left==nil&&t.right==nil
 switch t.kind{
 case "const":
  if !leaf||t.atom!=""||t.sample!=0||t.op!=token.ILLEGAL||t.literal<0{return "",fmt.Errorf("unproved typed constant")}
  typ:=""
  switch t.typ{
  case "int":typ="i64"
  case "byte":if t.literal>255{return "",fmt.Errorf("byte constant overflow")};typ="u8"
  case "u32":if t.literal>1<<32-1{return "",fmt.Errorf("u32 constant overflow")};typ="u32"
  case "u64":typ="u64"
  default:return "",fmt.Errorf("unsupported scalar constant type")
  }
  return fmt.Sprintf("%d%s",t.literal,typ),nil
 case "atom":
  if !leaf||t.literal!=0||t.sample!=0||t.op!=token.ILLEGAL{return "",fmt.Errorf("unproved scalar atom")}
  switch{
  case t.atom=="i"&&t.typ=="int":return "rg_i",nil
  case t.atom=="sum"&&t.typ=="u64":return "rg_sum",nil
  default:return "",fmt.Errorf("unsupported emitted scalar atom")
  }
 case "sample":
  if !leaf||t.typ!="byte"||t.atom!=""||t.literal!=0||t.op!=token.ILLEGAL||t.sample<0||!read[t.sample]{return "",fmt.Errorf("unsampled or reordered byte operand")}
  return fmt.Sprintf("rg_r%d",t.sample),nil
 case "convert":
  if t.left==nil||t.right!=nil||t.atom!=""||t.sample!=0||t.literal!=0||t.op!=token.ILLEGAL{return "",fmt.Errorf("unproved typed conversion")}
  x,err:=typedIRByteRegionRenderTerm(t.left,read,budget);if err!=nil{return "",err}
  switch{
  case t.left.typ=="int"&&t.typ=="u32":return "("+x+" as u32)",nil
  case t.left.typ=="u32"&&t.typ=="byte":return "("+x+" as u8)",nil
  case t.left.typ=="byte"&&t.typ=="u64":return "u64::from("+x+")",nil
  default:return "",fmt.Errorf("unsupported emitted typed conversion")
  }
 case "binary":
  if t.left==nil||t.right==nil||t.atom!=""||t.sample!=0||t.literal!=0{return "",fmt.Errorf("unproved typed binary")}
  a,err:=typedIRByteRegionRenderTerm(t.left,read,budget);if err!=nil{return "",err}
  if t.op==token.SHL||t.op==token.SHR{
   // The actual checked proof has constant nonnegative shift < width.
   // Do not render a general dynamic int or untyped expression.
   width:=int64(32);if t.typ=="u64"{width=64}
   r:=t.right
   if (t.typ!="u32"&&t.typ!="u64")||t.left.typ!=t.typ||r.kind!="const"||
    (r.typ!="untyped"&&r.typ!="int")||r.literal<0||r.literal>=width||
    r.left!=nil||r.right!=nil||r.atom!=""||r.sample!=0||r.op!=token.ILLEGAL{return "",fmt.Errorf("unproved emitted constant shift")}
   method:="wrapping_shl";if t.op==token.SHR{method="wrapping_shr"}
   return fmt.Sprintf("(%s).%s(%du32)",a,method,r.literal),nil
  }
  b,err:=typedIRByteRegionRenderTerm(t.right,read,budget);if err!=nil{return "",err}
  if t.left.typ!=t.typ||t.right.typ!=t.typ{return "",fmt.Errorf("different emitted binary operand types")}
  if t.typ=="int"{
   switch t.op{
   case token.AND:if t.right.kind!="const"{return "",fmt.Errorf("unproved emitted mask")};return "("+a+" & "+b+")",nil
   case token.ADD:return "("+a+" + "+b+")",nil
   default:return "",fmt.Errorf("unsupported emitted signed arithmetic")
   }
  }
  if t.typ=="u32"||t.typ=="u64"{
   switch t.op{
   case token.ADD:return "("+a+").wrapping_add("+b+")",nil
   case token.MUL:return "("+a+").wrapping_mul("+b+")",nil
   }
  }
  return "",fmt.Errorf("unsupported emitted binary")
 default:return "",fmt.Errorf("unknown typed scalar tree")
 }
}

// Called only with an exact preflighted versioned ordinary memory asset.
func typedIRByteRegionExtendMemory(before string)(string,bool){
 anchors:=[]struct{before,add string}{
  {"trait Location<T> {\n","    fn checked_byte_region_root(&self) -> Option<&RefCell<T>> { None }\n"},
  {"impl<T> Location<T> for Root<T> {\n","    fn checked_byte_region_root(&self) -> Option<&RefCell<T>> { Some(&self.0) }\n"},
  {"trait SliceBacking<T: 'static> {\n","    fn checked_byte_region_vec_slot(&self) -> Option<&Place<Vec<T>>> { None }\n"},
  {"impl<T: 'static> SliceBacking<T> for VecBacking<T> {\n","    fn checked_byte_region_vec_slot(&self) -> Option<&Place<Vec<T>>> { Some(&self.slot) }\n"},
 }
 if strings.Contains(before,"checked_byte_region_root")||strings.Contains(before,"checked_byte_region_vec_slot"){return before,false}
 after:=before
 for _,a:=range anchors{
  if strings.Count(after,a.before)!=1{return before,false}
  after=strings.Replace(after,a.before,a.before+a.add,1)
 }
 inverse:=after
 for _,a:=range anchors{
  if strings.Count(inverse,a.before+a.add)!=1{return before,false}
  inverse=strings.Replace(inverse,a.before+a.add,a.before,1)
 }
 if inverse!=before{return before,false}
 return after,true
}
func typedIRByteRegionRenderHelper(name string,proof *typedIRByteRegionProof)(string,error){
 if proof==nil||!proof.noReduction||proof.emissionAuthority||proof.writer<0||proof.writer>1||proof.observer!=1-proof.writer||
  proof.extent[0]<1||proof.extent[1]<1||proof.extent[0]>=1<<31||proof.extent[1]>=1<<31||
  len(proof.effects)==0||len(proof.effects)>32||proof.transitionTerm==nil||proof.transitionTerm.typ!="u64"{
  return "",fmt.Errorf("missing conditional checked proof")
 }
 var b strings.Builder
 // The helper is a compiler-internal actual symbol/instance key, not source-name admission. No raw pointer/FFI or callback acquires the lease.
 fmt.Fprintf(&b,"\npub(crate) fn %s(rg_w0: &Slice<u8>, rg_w1: &Slice<u8>, rg_n: i64, mut rg_sum: u64) -> Option<u64> {\n",name)
 fmt.Fprintf(&b,"    if rg_n <= 0 || rg_n > %di64 { return None; }\n",typedIRByteRegionLimit)
 b.WriteString(`    let rg_b0 = rg_w0.backing.as_ref()?;
    let rg_b1 = rg_w1.backing.as_ref()?;
    if !Rc::ptr_eq(rg_b0, rg_b1) { return None; }
    let rg_slot = rg_b0.checked_byte_region_vec_slot()?;
    let rg_cell = rg_slot.location.checked_byte_region_root()?;
    let mut rg_lease = rg_cell.try_borrow_mut().ok()?;
    if i64::try_from(rg_lease.len()).is_err() { return None; }
    for rg_w in [rg_w0, rg_w1] {
        if rg_w.len > rg_w.cap
            || i64::try_from(rg_w.len).is_err()
            || i64::try_from(rg_w.cap).is_err()
            || i64::try_from(rg_w.offset).is_err()
            || rg_w.offset.checked_add(rg_w.cap)? > rg_lease.len() {
            return None;
        }
    }
`)
 fmt.Fprintf(&b,"    if rg_w0.len < %dusize || rg_w1.len < %dusize { return None; }\n",proof.extent[0],proof.extent[1])
 b.WriteString(`    let rg_base0 = rg_w0.offset;
    let rg_base1 = rg_w1.offset;
    let rg_data: &mut [u8] = rg_lease.as_mut_slice();
    for rg_i in 0i64..rg_n {
`)
 read:=map[int]bool{};max:=[2]int64{};budget:=typedIRByteRegionRenderBudget
 written,observed:=false,false
 for ordinal,e:=range proof.effects{
  if e.window<0||e.window>1||e.index.term==nil||e.index.term.typ!="int"||!typedIRByteRegionIndex(e.index)||e.value.typ!="byte"||e.value.term==nil||e.value.term.typ!="byte"{
   return "",fmt.Errorf("different checked byte effect")
  }
  if e.index.hi+1>max[e.window]{max[e.window]=e.index.hi+1}
  ix,err:=typedIRByteRegionRenderTerm(e.index.term,read,&budget);if err!=nil{return "",err}
  // Absolute checked offsets into one &mut backing. The proved signed
  // interval fits all per-window validated visible/cap boundaries.
  addr:=fmt.Sprintf("rg_base%d + (%s as usize)",e.window,ix)
  if e.write{
   if e.window!=proof.writer{return "",fmt.Errorf("different checked writer role")}
   v,err:=typedIRByteRegionRenderTerm(e.value.term,read,&budget);if err!=nil{return "",err}
   fmt.Fprintf(&b,"        rg_data[%s] = %s;\n",addr,v);written=true
  }else{
   if e.value.term.kind!="sample"||e.value.term.sample!=ordinal||e.value.term.left!=nil||e.value.term.right!=nil||e.value.term.atom!=""||e.value.term.literal!=0||e.value.term.op!=token.ILLEGAL||read[ordinal]{
    return "",fmt.Errorf("different checked sample ordinal")
   }
   fmt.Fprintf(&b,"        let rg_r%d = rg_data[%s];\n",ordinal,addr)
   read[ordinal]=true
   if written&&e.window==proof.observer{observed=true}
  }
 }
 if max!=proof.extent||!written||!observed{return "",fmt.Errorf("different derived visible interval/effect roster")}
 final,err:=typedIRByteRegionRenderTerm(proof.transitionTerm,read,&budget);if err!=nil{return "",err}
 fmt.Fprintf(&b,"        rg_sum = %s;\n",final)
 b.WriteString("    }\n    Some(rg_sum)\n}\n")
 return b.String(),nil
}


// One optional product emission transaction, bound to one final checked
// ordinary program, actual instance and one actual Rust runtime choice.
// It grants no independent borrowing or external-call authority.
type typedIRByteRegionEmission struct {
 program *IRProgram
 planner *typedIRInterfacePlanner
 owner *IRFunction
 proof *typedIRByteRegionProof
 helper,helperName string
 predecessors map[string]string
 used bool
}

func typedIRByteRegionCandidate(p *IRProgram,f *IRFunction)bool{
 if p==nil||f==nil||f.Body==nil||len(f.Body.List)!=2||len(f.Params)!=4||len(f.Results)!=1||f.Receiver!=0||f.Closure!=0||f.InitOwner{return false}
 if _,ok:=f.Body.List[0].(*ast.ForStmt);!ok{return false}
 if _,ok:=f.Body.List[1].(*ast.ReturnStmt);!ok{return false}
 ids:=append(append([]IRSymbolID(nil),f.Params...),f.Results...)
 want:=[]string{"window","window","int","u64","u64"}
 for i,id:=range ids{
  if id==0||int(id)>=len(p.Symbols){return false}
  typ:=p.Symbols[id].Type
  if typ==0||int(typ)>=len(p.Types)||typedIRByteRegionType(p.Types[typ].Go)!=want[i]{return false}
 }
 return true
}

// Every runtime predecessor that the currently admitted ordinary owners
// can select after all unchanged fallbacks are rendered must be known.
// If a versioned owner is unavailable or cannot be extended, decline
// before emitting any dispatch. No new runtime owner is inferred.
func typedIRByteRegionPredecessors(e irRustEmitter)(map[string]string,bool){
 if e.immediateSliceReads==nil||e.immediateSliceReads.program!=e.p{return nil,false}
 direct,ok:=typedIRImmediateSliceReadRuntime(genericMemoryRuntime)
 if !ok||direct!=e.immediateSliceReads.runtime{return nil,false}
 ranged,ok:=typedIRImmediateSliceRangeReadRuntime(direct)
 if !ok||ranged!=e.immediateSliceReads.rangeRuntime{return nil,false}
 known:=[]string{genericMemoryRuntime,direct,ranged}
 if e.immediateFieldReads!=nil{
  if e.immediateFieldReads.program!=e.p{return nil,false}
  for _,before:=range append([]string(nil),known...){
   after,ok:=typedIRImmediateFieldReadRuntime(before);if !ok{return nil,false};known=append(known,after)
  }
 }
 if e.immediateFieldStores!=nil{
  if e.immediateFieldStores.program!=e.p{return nil,false}
  for _,before:=range append([]string(nil),known...){
   after,ok:=typedIRImmediateFieldStoreRuntime(before);if !ok{return nil,false};known=append(known,after)
  }
 }
 out:=map[string]string{}
 for _,before:=range known{
  if _,duplicate:=out[before];duplicate{return nil,false}
  after,ok:=typedIRByteRegionExtendMemory(before);if !ok{return nil,false};out[before]=after
 }
 return out,true
}

func prepareTypedIRByteRegionEmission(e irRustEmitter)*typedIRByteRegionEmission{
 p,q:=e.p,e.interfaces
 if p==nil||q==nil||e.fn!=nil||e.readableLocals||e.readableStatics!=nil||e.localTemplate!=nil||
  e.sharedPointers!=nil||e.frozenArrays!=nil||e.sharedScalarArrays!=nil||e.ordinaryRegion||e.regionProof!=nil||
  e.complexScalars||e.recursiveSlices!=nil||e.recursiveCallables!=nil||e.negativeShift!=nil||e.recoverPlan!=nil||e.fmtRecovery!=nil||
  e.recoverInterfaceEmission!=nil||e.archiveLibrary!=nil||e.archiveRunnable!=nil||e.privateAppend!=nil||e.privateAppendPhases!=nil||
  e.ordinaryResource!=nil||e.focusedLocalFragment!=nil||e.focusedMethodBinarySearch!=nil||e.focusedEndianAppend!=nil||
  e.focusedEndianRead!=nil||e.focusedScalarStock!=nil||e.focusedFunctionClosure!=nil||e.focusedClosureNilPredicate!=nil||
  e.focusedRootCutFragment!=nil||len(p.Functions)>4096{return nil}
 // Avoid expensive whole-source rejoin on programs with no candidate.
 // First independently measured production scope supports one region
 // transaction per command. Multiple candidates keep ordinary output.
 var owner *IRFunction
 for _,f:=range p.Functions{if typedIRByteRegionCandidate(p,f){if owner!=nil{return nil};owner=f}}
 if owner==nil{return nil}
 proof,_:=typedIRByteRegionProofFor(p,q,owner)
 if proof==nil{return nil}
 predecessors,ok:=typedIRByteRegionPredecessors(e);if !ok{return nil}
 name:=fmt.Sprintf("checked_byte_region_s%d_i%d",owner.Symbol,owner.Instance)
 helper,err:=typedIRByteRegionRenderHelper(name,proof);if err!=nil{return nil}
 return &typedIRByteRegionEmission{program:p,planner:q,owner:owner,proof:proof,helper:helper,helperName:name,predecessors:predecessors}
}

// Receives the actual just-rendered function ABI before any ordinary
// parameter Place/header-slot initialization. The exact old renderer
// still renders every fallback statement and records every existing
// source/runtime-plan use. A declined activation returns no bytes.
func (r *typedIRByteRegionEmission) dispatch(e irRustEmitter,fn *IRFunction,params,rets []string,generic string)string{
 if r==nil||fn!=r.owner||r.used||e.p!=r.program||e.interfaces!=r.planner||e.fn!=fn||!e.memoryUsesPlaces()||
  generic!=""||len(params)!=4||len(rets)!=1||rets[0]!="u64"||len(fn.Params)!=4{return ""}
 actual:=[]string{"crate::go_memory::Slice<u8>","crate::go_memory::Slice<u8>","i64","u64"}
 var names []string
 for i,id:=range fn.Params{
  sym,err:=e.symbolRow(id);if err!=nil{return ""}
  typ,err:=e.rustType(sym.Type);if err!=nil||typ!=actual[i]{return ""}
  name:=e.local(id);if name==""||params[i]!="mut "+name+": "+typ{return ""}
  for _,old:=range names{if old==name{return ""}}
  names=append(names,name)
 }
 checked,_:=typedIRByteRegionProofFor(e.p,e.interfaces,fn)
 if checked==nil||!reflect.DeepEqual(checked,r.proof){return ""}
 helper,err:=typedIRByteRegionRenderHelper(r.helperName,checked);if err!=nil||helper!=r.helper{return ""}
 r.used=true
 return fmt.Sprintf("if let Some(checked_region_result) = crate::go_memory::%s(&%s, &%s, %s, %s) { return checked_region_result; }\n",r.helperName,names[0],names[1],names[2],names[3])
}

// The existing source-map capture records the actual emitted dispatch
// and unchanged fallback in their final source file. At runtime asset
// finish, exact preflighted bytes alone may receive the private lease
// helper. An impossible changed transaction is atomic compiler failure,
// not permission to publish an unlinked or partially lowered crate.
func (r *typedIRByteRegionEmission) finish(e irRustEmitter,out map[string][]byte)error{
 if r==nil||!r.used{return nil}
 if r.program!=e.p||r.planner!=e.interfaces||r.owner==nil||r.helper==""||r.helperName==""{return fmt.Errorf("different checked byte region emission transaction")}
 old:=string(out["src/go_memory.rs"]);next,ok:=r.predecessors[old]
 if !ok||strings.Contains(old,r.helperName){return fmt.Errorf("different final checked byte region runtime predecessor")}
 checked,yes:=typedIRByteRegionExtendMemory(old);if !yes||checked!=next{return fmt.Errorf("changed exact checked byte region runtime extension")}
 out["src/go_memory.rs"]=[]byte(next+r.helper)
 return nil
}
