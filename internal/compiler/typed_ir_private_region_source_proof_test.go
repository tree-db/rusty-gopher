package compiler

// Private source/IR proof experiment only. No emitter/loader integration,
// no output asset, no normal-graph admission change or runtime authority.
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
 "strings"
 "testing"
)

const rgRegionExperimentA = `package main
func FoldPair(dst, observe []byte, rounds int, carry uint64) uint64 {
 for i:=0;i<rounds;i++ {
  j:=i&7
  word:=uint32(i)*37+0x91
  dst[j+1]=byte(word)
  dst[j+3]=byte(word>>8)
  carry+=uint64(observe[j+2])<<8+uint64(observe[j])
 }
 return carry
}
func main(){a:=make([]byte,32);println(FoldPair(a[5:21:29],a[4:24:30],9,3))}`
const rgRegionExperimentB = `package main
func scatterBytes(p []byte,pos int,word uint32){
 _=p[pos+4]
 p[pos+2]=byte(word>>16)
 p[pos+4]=byte(word)
}
func sendBytes(p []byte,pos int,word uint32){scatterBytes(p,pos,word)}
func FoldWire(w,v []byte,n int,total uint64)uint64{
 for i:=0;i<n;i++{
  k:=i&3
  word:=uint32(i)*257+0x362be1
  sendBytes(w,k,word)
  total+=uint64(v[k+1])+uint64(v[k+3])<<8
 }
 return total
}
func main(){a:=make([]byte,32);println(FoldWire(a[2:16:26],a[3:20:29],5,3))}`

type rgRegionExperimentRefusal string
func rgRegionExperimentNeed(ok bool, detail string){
 if !ok{panic(rgRegionExperimentRefusal(detail))}
}
const rgRegionExperimentLimit = int64(1000000)

// A symbolic scalar carries a typed expression, plus an independently
// derived interval only when available. A window is an original argument
// ordinal, never an address or an assertion of shared backing.
type rgRegionExperimentValue struct{
 typ, expr string
 window int
 bounded bool
 lo,hi int64
}
func rgRegionExperimentType(t types.Type)string{
 if t==nil{return ""}
 if types.Identical(t,types.NewSlice(types.Typ[types.Byte])){return "window"}
 for _,row:=range []struct{k types.BasicKind;s string}{
  {types.Int,"int"},{types.Uint8,"byte"},{types.Uint32,"u32"},{types.Uint64,"u64"},
  {types.Bool,"bool"},{types.UntypedBool,"bool"},{types.UntypedInt,"untyped"},
 }{if types.Identical(t,types.Typ[row.k]){return row.s}}
 return ""
}
func rgRegionExperimentConst(typ string,n int64)rgRegionExperimentValue{
 rgRegionExperimentNeed(n>=0&&(typ=="int"||typ=="untyped"||typ=="u32"||typ=="u64"||typ=="byte"),"unsupported constant")
 rgRegionExperimentNeed((typ!="byte"||n<=255)&&(typ!="u32"||n<=1<<32-1),"typed constant overflow")
 return rgRegionExperimentValue{typ:typ,expr:fmt.Sprintf("c%d",n),bounded:true,lo:n,hi:n}
}
func rgRegionExperimentVar(typ,expr string)rgRegionExperimentValue{return rgRegionExperimentValue{typ:typ,expr:expr}}
func rgRegionExperimentIndex(v rgRegionExperimentValue)bool{return v.typ=="int"&&v.bounded&&v.lo>=0&&v.hi>=v.lo&&v.hi<1<<31}
func rgRegionExperimentConvert(x rgRegionExperimentValue,typ string)rgRegionExperimentValue{
 if x.typ==typ{return x}
 // Context-only integer constants are represented canonically.
 if x.bounded&&x.lo==x.hi&&x.typ=="untyped"{
  if typ=="byte"{rgRegionExperimentNeed(x.hi<=255,"byte constant overflow")}
  if typ=="u32"{rgRegionExperimentNeed(x.hi<=1<<32-1,"u32 constant overflow")}
  return rgRegionExperimentConst(typ,x.lo)
 }
 rgRegionExperimentNeed((x.typ=="int"&&typ=="u32"&&rgRegionExperimentIndex(x))||
  (x.typ=="u32"&&typ=="byte")||(x.typ=="byte"&&typ=="u64"),"unsupported scalar conversion")
 return rgRegionExperimentVar(typ,fmt.Sprintf("%s(%s)",typ,x.expr))
}
func rgRegionExperimentBin(op token.Token,a,b rgRegionExperimentValue,typ string)rgRegionExperimentValue{
 if op!=token.SHL&&op!=token.SHR{
  if a.typ=="untyped"{a=rgRegionExperimentConvert(a,b.typ)}
  if b.typ=="untyped"{b=rgRegionExperimentConvert(b,a.typ)}
 }
 out:=rgRegionExperimentVar(typ,fmt.Sprintf("(%s%s%s:%s)",a.expr,op.String(),b.expr,typ))
 if op==token.LSS{
  rgRegionExperimentNeed(a.typ=="int"&&b.typ=="int"&&typ=="bool","unsupported condition")
  return out
 }
 if typ=="int"{
  rgRegionExperimentNeed(rgRegionExperimentIndex(a)&&rgRegionExperimentIndex(b),"unproved signed index interval")
  switch op{
  case token.AND:
   rgRegionExperimentNeed(b.lo==b.hi,"unproved mask constant")
   out.lo,out.hi=0,b.hi
  case token.ADD:
   rgRegionExperimentNeed(a.hi+b.hi<1<<31,"unproved signed add")
   out.lo,out.hi=a.lo+b.lo,a.hi+b.hi
  default:rgRegionExperimentNeed(false,"unproved signed operation")
  }
  out.bounded=true
  return out
 }
 rgRegionExperimentNeed((typ=="u32"||typ=="u64")&&a.typ==typ,"unproved modular arithmetic type")
 switch op{
 case token.ADD,token.MUL:
  rgRegionExperimentNeed(b.typ==typ,"unproved modular operand")
 case token.SHL,token.SHR:
  width:=int64(32);if typ=="u64"{width=64}
  rgRegionExperimentNeed((b.typ=="int"||b.typ=="untyped")&&b.bounded&&b.lo==b.hi&&b.lo>=0&&b.hi<width,"unproved shift")
 default:rgRegionExperimentNeed(false,"unproved modular operation")
 }
 return out
}

type rgRegionExperimentEffect struct{
 write bool
 window int
 index rgRegionExperimentValue
 value rgRegionExperimentValue
}
type rgRegionExperimentStore struct{obj types.Object; value rgRegionExperimentValue}
type rgRegionExperimentTrace struct{
 effects []rgRegionExperimentEffect
 stores []rgRegionExperimentStore
 calls []IRSymbolID
}
func (r *rgRegionExperimentTrace) access(write bool,w,idx,val rgRegionExperimentValue)rgRegionExperimentValue{
 rgRegionExperimentNeed(w.typ=="window"&&(w.window==0||w.window==1)&&rgRegionExperimentIndex(idx)&&len(r.effects)<32,"unproved indexed byte effect")
 if write{rgRegionExperimentNeed(val.typ=="byte","unproved byte store")}else{val=rgRegionExperimentVar("byte",fmt.Sprintf("r%d",len(r.effects)))}
 r.effects=append(r.effects,rgRegionExperimentEffect{write,w.window,idx,val})
 return val
}
type rgRegionExperimentFrame struct{
 p *IRProgram
 bindings *typedIRInstanceBindings
 f *IRFunction
 source *Package
 nodes map[IRSpan][]ast.Node
 symbols map[IRSymbolID]types.Object
 slots map[types.Object]rgRegionExperimentValue
 // Whole physical census, including unused indexed reads.
 values map[IRValueID]bool
 places map[IRPlaceID]bool
 trace *rgRegionExperimentTrace
}
func rgRegionExperimentScope(p *IRProgram,q *typedIRInterfacePlanner)bool{
 if p==nil||p.Compiler==nil||q==nil||q.program!=p||q.inventoryPending||
  q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||
  q.stock==nil||q.stock.bindings!=q.familyBindings||!q.stock.matches(p,q)||
  p.StockProfile==nil||p.StockProfile.GoVersion!="go1.26.3"||p.StockProfile.GoOS!="linux"||p.StockProfile.GoArch!="amd64"||
  p.StockProfile.GoAMD64!="v1"||p.StockProfile.GoFlags!=""||p.StockProfile.GoExperiment!=""||
  p.Entry==0||p.IntBits!=64||p.GoSizes==nil||
  p.GoSizes.Sizeof(types.Typ[types.Int])!=8||len(p.TestRoots)!=0||p.TestingPackage!=nil||p.TestingType!=nil||p.TestingGoVersion!=""||len(p.TestingProfile)!=0||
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
 // This is an advisory test predicate, never a normal graph error.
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
 for i:=1;i<len(p.Packages);i++{
  x:=p.SourcePackage(IRPackageID(i))
  if x==nil||x.Type==nil||p.packageIDs[x.Type]!=IRPackageID(i){return false}
  for _,dep:=range x.Type.Imports(){
   k:=p.packageIDs[dep]
   if k==0||p.SourcePackage(k)==nil||p.SourcePackage(k).Type!=dep{return false}
  }
 }
 // Conservative experiment only. No new eligibility veto on ordinary
 // rendering, even when a different source graph has these operations.
 for _,f:=range p.Functions{
  if f==nil{continue}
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
func rgRegionExperimentFrameFor(p *IRProgram,bindings *typedIRInstanceBindings,f *IRFunction,r *rgRegionExperimentTrace,args []rgRegionExperimentValue)*rgRegionExperimentFrame{
 rgRegionExperimentNeed(bindings!=nil&&bindings.Program==p&&bindings.Graph!=nil&&f!=nil&&f.Symbol!=0&&int(f.Symbol)<len(p.Symbols)&&p.Function(f.Symbol)==f&&
  f.Instance!=0&&f.Decl!=nil&&f.Body==f.Decl.Body&&f.Receiver==0&&f.Decl.Recv==nil&&
  f.Closure==0&&!f.InitOwner&&f.ManualAdapter==0&&f.localResource==nil&&
  len(f.Captures)+len(f.CapturedCells)==0&&f.File!=0&&int(f.File)<len(p.Files)&&
  f.RangeDeferOwner==0,"nonordinary function")
 src:=p.SourcePackage(f.Package);file:=p.Files[f.File]
 rgRegionExperimentNeed(src!=nil&&src.Type!=nil&&src.Info!=nil&&file.Package==f.Package&&file.AST!=nil&&file.Physical!="","missing actual source owner")
 found:=false;for _,d:=range file.AST.Decls{if d==f.Decl{found=true}}
 physical,err:=os.ReadFile(file.Physical)
 rgRegionExperimentNeed(found&&err==nil&&len(file.Source)>0&&bytes.Equal(physical,file.Source),"different physical source")
 obj,_:=src.Info.Defs[f.Decl.Name].(*types.Func)
 instance:=bindings.Graph.Instance(f.Instance)
 rgRegionExperimentNeed(instance!=nil&&instance.ID==f.Instance&&!instance.External&&!instance.InitOwner&&instance.Manual==nil&&instance.LocalResource==nil&&
  instance.Origin==obj&&instance.Decl==f.Decl&&instance.Package==src&&instance.Signature!=nil&&len(instance.Args)==0&&
  bindings.functions[f.Instance]==f.Symbol,"different actual concrete source instance")
 rgRegionExperimentNeed(obj!=nil&&obj.Pkg()==src.Type&&obj.Origin()==obj&&p.Symbols[f.Symbol].Object==obj&&
  f.Signature!=0&&int(f.Signature)<len(p.Types)&&types.Identical(obj.Type(),p.Types[f.Signature].Go),"different typed function identity")
 sig,_:=obj.Type().(*types.Signature)
 rgRegionExperimentNeed(sig!=nil&&sig.Recv()==nil&&!sig.Variadic()&&(sig.TypeParams()==nil||sig.TypeParams().Len()==0)&&
  sig.Params().Len()==len(f.Params)&&sig.Results().Len()==len(f.Results)&&len(args)==len(f.Params)&&types.Identical(sig,instance.Signature),"different checked signature")
 x:=&rgRegionExperimentFrame{p:p,bindings:bindings,f:f,source:src,nodes:map[IRSpan][]ast.Node{},symbols:map[IRSymbolID]types.Object{},
  slots:map[types.Object]rgRegionExperimentValue{},values:map[IRValueID]bool{},places:map[IRPlaceID]bool{},trace:r}
 ast.Inspect(f.Decl,func(n ast.Node)bool{
  if n!=nil{sp:=p.Span(f.File,n);rgRegionExperimentNeed(sp.File==f.File&&sp.Start>=0&&sp.End>sp.Start&&sp.End<=len(file.Source),"unproved physical span");x.nodes[sp]=append(x.nodes[sp],n)}
  return true
 })
 for i,id:=range f.Params{
  rgRegionExperimentNeed(id!=0&&int(id)<len(p.Symbols)&&p.Symbols[id].Object==sig.Params().At(i)&&bindings.locals[f.Instance][sig.Params().At(i)]==id&&
   !p.Symbols[id].Global&&!p.Symbols[id].External&&p.Symbols[id].Kind==IRSymbolVar&&p.Symbols[id].Package==f.Package&&
   rgRegionExperimentType(sig.Params().At(i).Type())==args[i].typ,"different checked formal")
  x.symbols[id]=sig.Params().At(i);x.slots[sig.Params().At(i)]=args[i]
 }
 for _,id:=range f.Locals{
  rgRegionExperimentNeed(id!=0&&int(id)<len(p.Symbols)&&x.symbols[id]==nil,"unproved local slot")
  v,_:=p.Symbols[id].Object.(*types.Var)
  rgRegionExperimentNeed(v!=nil&&v.Pkg()==src.Type&&bindings.locals[f.Instance][v]==id&&!p.Symbols[id].Global&&!p.Symbols[id].External&&
   p.Symbols[id].Kind==IRSymbolVar&&p.Symbols[id].Package==f.Package&&rgRegionExperimentType(v.Type())!="","unproved actual local")
  x.symbols[id]=v
 }
 return x
}
func (x *rgRegionExperimentFrame) typ(id IRTypeID)string{
 rgRegionExperimentNeed(id!=0&&int(id)<len(x.p.Types),"missing checked type")
 s:=rgRegionExperimentType(x.p.Types[id].Go);rgRegionExperimentNeed(s!="","unsupported checked type")
 return s
}
func (x *rgRegionExperimentFrame) cell(id IRSymbolID)types.Object{
 obj:=x.symbols[id];rgRegionExperimentNeed(obj!=nil,"unowned symbol place");return obj
}
func (x *rgRegionExperimentFrame) node(sp IRSpan,yes func(ast.Node)bool)bool{
 for _,n:=range x.nodes[sp]{if yes(n){return true}};return false
}
func (x *rgRegionExperimentFrame) store(obj types.Object,v rgRegionExperimentValue){
 rgRegionExperimentNeed(obj!=nil&&rgRegionExperimentType(obj.Type())==v.typ&&v.typ!="window","unsupported local storage transition")
 x.slots[obj]=v;x.trace.stores=append(x.trace.stores,rgRegionExperimentStore{obj,v})
}
func (x *rgRegionExperimentFrame) slot(obj types.Object)rgRegionExperimentValue{
 v,ok:=x.slots[obj];rgRegionExperimentNeed(ok,"uninitialized slot");return v
}
func (x *rgRegionExperimentFrame) constExpr(e ast.Expr)(rgRegionExperimentValue,bool){
 tv,ok:=x.source.Info.Types[e]
 if !ok||tv.Value==nil{return rgRegionExperimentValue{},false}
 rgRegionExperimentNeed(tv.Value.Kind()==constant.Int,"unproved source constant kind")
 n,ok:=constant.Int64Val(tv.Value);rgRegionExperimentNeed(ok,"unproved integer constant")
 return rgRegionExperimentConst(rgRegionExperimentType(tv.Type),n),true
}
func (x *rgRegionExperimentFrame) sourceObject(e ast.Expr)types.Object{
 id,ok:=ast.Unparen(e).(*ast.Ident);rgRegionExperimentNeed(ok,"nonlocal source object")
 return x.source.Info.ObjectOf(id)
}
func (x *rgRegionExperimentFrame) sourceExpr(e ast.Expr)rgRegionExperimentValue{
 e=ast.Unparen(e)
 if v,ok:=x.constExpr(e);ok{return v}
 typ:=rgRegionExperimentType(x.source.Info.TypeOf(e))
 switch y:=e.(type){
 case *ast.Ident:return x.slot(x.sourceObject(y))
 case *ast.BinaryExpr:return rgRegionExperimentBin(y.Op,x.sourceExpr(y.X),x.sourceExpr(y.Y),typ)
 case *ast.CallExpr:
  rgRegionExperimentNeed(len(y.Args)==1&&x.source.Info.Types[y.Fun].IsType()&&!y.Ellipsis.IsValid(),"unproved scalar source conversion")
  return rgRegionExperimentConvert(x.sourceExpr(y.Args[0]),typ)
 case *ast.IndexExpr:
  return x.trace.access(false,x.sourceExpr(y.X),x.sourceExpr(y.Index),rgRegionExperimentValue{})
 default:panic(rgRegionExperimentRefusal("unproved source expression"))
 }
}
func (x *rgRegionExperimentFrame) sourceBody(body []ast.Stmt,depth int){
 for _,s:=range body{
  switch y:=s.(type){
  case *ast.AssignStmt:
   rgRegionExperimentNeed(len(y.Lhs)==1&&len(y.Rhs)==1,"unproved source assignment arity")
   lhs:=ast.Unparen(y.Lhs[0])
   switch z:=lhs.(type){
   case *ast.Ident:
    if z.Name=="_"{rgRegionExperimentNeed(y.Tok==token.ASSIGN,"unsupported discarded source");_ = x.sourceExpr(y.Rhs[0]);continue}
    obj:=x.sourceObject(z);rgRegionExperimentNeed(obj!=nil,"missing assignment object")
    value:=x.sourceExpr(y.Rhs[0]);want:=rgRegionExperimentType(obj.Type())
    if y.Tok==token.ADD_ASSIGN{value=rgRegionExperimentBin(token.ADD,x.slot(obj),value,want)}else{
     rgRegionExperimentNeed(y.Tok==token.DEFINE||y.Tok==token.ASSIGN,"unsupported assignment")
     value=rgRegionExperimentConvert(value,want)
    }
    x.store(obj,value)
   case *ast.IndexExpr:
    rgRegionExperimentNeed(y.Tok==token.ASSIGN,"unsupported indexed assignment")
    w,idx:=x.sourceExpr(z.X),x.sourceExpr(z.Index)
    x.trace.access(true,w,idx,rgRegionExperimentConvert(x.sourceExpr(y.Rhs[0]),"byte"))
   default:panic(rgRegionExperimentRefusal("unproved destination"))
   }
  case *ast.ExprStmt:
   call,ok:=ast.Unparen(y.X).(*ast.CallExpr);rgRegionExperimentNeed(ok&&!call.Ellipsis.IsValid(),"unproved source helper site")
   obj,_:=x.sourceObject(call.Fun).(*types.Func)
   target:=x.target(obj)
   ref,ok:=x.bindings.Graph.Resolve(x.f.Instance,call.Fun)
   rgRegionExperimentNeed(ok&&ref.Kind==typedIRDirectFunction&&ref.Instance==target.Instance&&ref.Origin==obj,"different graph source helper edge")
   args:=make([]rgRegionExperimentValue,len(call.Args))
   for i,e:=range call.Args{args[i]=x.sourceExpr(e)}
   x.helper(target,args,depth,true)
  default:panic(rgRegionExperimentRefusal("unproved source loop body statement"))
  }
 }
}
func (x *rgRegionExperimentFrame) target(obj *types.Func)*IRFunction{
 rgRegionExperimentNeed(obj!=nil&&obj.Pkg()!=nil,"missing source helper object")
 var target *IRFunction
 for _,f:=range x.p.Functions{if f!=nil&&f.Symbol!=0&&int(f.Symbol)<len(x.p.Symbols)&&x.p.Symbols[f.Symbol].Object==obj{
  rgRegionExperimentNeed(target==nil,"multiple concrete helper instances");target=f
 }}
 rgRegionExperimentNeed(target!=nil&&target.Package==x.f.Package&&len(target.Results)==0,"unproved local helper target")
 return target
}
func (x *rgRegionExperimentFrame) helper(f *IRFunction,args []rgRegionExperimentValue,depth int,source bool){
 rgRegionExperimentNeed(depth<3&&f!=x.f&&len(f.Blocks)==2&&f.Entry==1&&len(f.Results)==0&&len(x.trace.calls)<8,"unproved helper DAG")
 for _,id:=range x.trace.calls{rgRegionExperimentNeed(id!=f.Symbol,"repeated or recursive helper")}
 x.trace.calls=append(x.trace.calls,f.Symbol)
 q:=rgRegionExperimentFrameFor(x.p,x.bindings,f,x.trace,args)
 if source{q.sourceBody(f.Body.List,depth+1);return}
 ret:=q.block(f.Blocks[1],depth+1)
 rgRegionExperimentNeed(f.Blocks[1].Term.Kind==IRReturn&&len(ret)==0&&f.Blocks[1].Term.Span==q.p.Span(f.File,f.Decl),"different helper return")
 q.complete()
}
func (x *rgRegionExperimentFrame) complete(){
 rgRegionExperimentNeed(len(x.values)==len(x.f.Values)-1&&len(x.places)==len(x.f.Places)-1,"unaccounted physical rows/places")
}

// Symbolically interpret one actual block, with no cross-block SSA.
func (x *rgRegionExperimentFrame) block(b IRBlock,depth int)[]rgRegionExperimentValue{
 rowIndex:=-1
 defer func(){if v:=recover();v!=nil{if e,ok:=v.(rgRegionExperimentRefusal);ok{panic(rgRegionExperimentRefusal(fmt.Sprintf("symbol %d block %d row %d: %s",x.f.Symbol,b.ID,rowIndex,e)))};panic(v)}}()
 vals:=map[IRValueID]rgRegionExperimentValue{}
 use:=map[IRValueID]int{}
 discarded:=map[IRValueID]bool{}
 get:=func(id IRValueID)rgRegionExperimentValue{v,ok:=vals[id];rgRegionExperimentNeed(ok,"unsampled or cross-block value");use[id]++;return v}
 place:=func(id IRPlaceID)(IRPlace,types.Object,rgRegionExperimentValue,rgRegionExperimentValue){
  rgRegionExperimentNeed(id!=0&&int(id)<len(x.f.Places),"bad physical place")
  p:=x.f.Places[id];x.places[id]=true
  rgRegionExperimentNeed(p.ID==id&&p.Parent==0&&len(p.Field)==0,"projected or different physical place")
  if p.Kind==IRPlaceSymbol{
   obj:=x.cell(p.Symbol)
   rgRegionExperimentNeed(p.Base==0&&p.Index==0&&x.typ(p.Type)==rgRegionExperimentType(obj.Type()),"different symbol place")
   rgRegionExperimentNeed(x.node(p.Span,func(n ast.Node)bool{
    if z,ok:=n.(*ast.Ident);ok{return x.source.Info.ObjectOf(z)==obj}
    if z,ok:=n.(*ast.ForStmt);ok{a,ok:=z.Init.(*ast.AssignStmt);return ok&&len(a.Lhs)==1&&x.sourceObject(a.Lhs[0])==obj}
    return false
   }),"different symbol source binding")
   return p,obj,rgRegionExperimentValue{},rgRegionExperimentValue{}
  }
  rgRegionExperimentNeed(p.Kind==IRPlaceIndex&&p.Symbol==0&&x.typ(p.Type)=="byte"&&
   x.node(p.Span,func(n ast.Node)bool{z,ok:=n.(*ast.IndexExpr);return ok&&rgRegionExperimentType(x.source.Info.TypeOf(z.X))=="window"}),"different indexed source place")
  return p,nil,get(p.Base),get(p.Index)
 }
 for row,r:=range b.Instrs{
  rowIndex=row
  rgRegionExperimentNeed(len(x.nodes[r.Span])>0&&r.Callee==0&&r.Closure==0&&r.Receiver==IRReceiverNone&&
   r.DeclaringReceiver==0&&len(r.FieldPath)==0&&!r.Spread&&!r.Ellipsis&&r.BoundMask==0&&
   len(r.CompositeKeys)==0&&r.Index==0&&len(r.SelectCases)==0&&!r.SelectDefault,"unproved instruction metadata")
  rgRegionExperimentNeed((r.Op==IRCall||r.Instance==0)&&(r.Op==IRCall||r.Op==IRDeclare||r.Symbol==0)&&
   (r.Op==IRConst||r.Constant==nil)&&(r.Op==IRBinary||r.Token==token.ILLEGAL),"unproved instruction ownership")
  arity:=func(in,out,places int){rgRegionExperimentNeed(len(r.Inputs)==in&&len(r.Results)==out&&len(r.Places)==places,"different instruction arity")}
  put:=func(v rgRegionExperimentValue){
   id:=r.Results[0];rgRegionExperimentNeed(id!=0&&int(id)<len(x.f.Values)&&!x.values[id]&&
    x.f.Values[id].ID==id&&x.f.Values[id].Span==r.Span&&x.typ(x.f.Values[id].Type)==v.typ&&x.typ(r.Type)==v.typ,"different physical SSA destination")
   vals[id]=v;x.values[id]=true
  }
  switch r.Op{
  case IRConst:
   arity(0,1,0);rgRegionExperimentNeed(r.Constant!=nil&&r.Constant.Kind()==constant.Int,"unproved IR constant")
   n,ok:=constant.Int64Val(r.Constant);rgRegionExperimentNeed(ok,"unproved IR constant range")
   rgRegionExperimentNeed(x.node(r.Span,func(z ast.Node)bool{
    if e,ok:=z.(ast.Expr);ok{tv:=x.source.Info.Types[e];return tv.Value!=nil&&constant.Compare(tv.Value,token.EQL,r.Constant)}
    if e,ok:=z.(*ast.IncDecStmt);ok{return e.Tok==token.INC&&n==1}
    return false
   }),"different checked constant node")
   put(rgRegionExperimentConst(x.typ(r.Type),n))
  case IRDeclare:
   arity(0,0,0);obj:=x.cell(r.Symbol)
   rgRegionExperimentNeed(x.typ(r.Type)==rgRegionExperimentType(obj.Type())&&
    x.node(r.Span,func(z ast.Node)bool{switch a:=z.(type){
     case *ast.AssignStmt:return a.Tok==token.DEFINE&&len(a.Lhs)==1&&x.sourceObject(a.Lhs[0])==obj
     case *ast.ForStmt:d,ok:=a.Init.(*ast.AssignStmt);return ok&&len(d.Lhs)==1&&x.sourceObject(d.Lhs[0])==obj
    };return false}),"different source declaration")
   delete(x.slots,obj)
  case IRLoad:
   arity(0,1,1);p,obj,w,i:=place(r.Places[0])
   if obj!=nil{put(x.slot(obj))}else{
    put(x.trace.access(false,w,i,rgRegionExperimentValue{}))
    // The only unused physical value may be the original discarded
    // indexed read, never an unchecked unused load or computation.
    for _,ns:=range x.nodes{for _,n:=range ns{if a,ok:=n.(*ast.AssignStmt);ok&&a.Tok==token.ASSIGN&&len(a.Lhs)==1&&len(a.Rhs)==1{
     if id,ok:=a.Lhs[0].(*ast.Ident);ok&&id.Name=="_"&&x.p.Span(x.f.File,a.Rhs[0])==p.Span{discarded[r.Results[0]]=true}
    }}}
   }
  case IRStore:
   arity(1,0,1);rgRegionExperimentNeed(r.Type==0,"unexpected store type")
   _,obj,w,i:=place(r.Places[0]);v:=get(r.Inputs[0])
   if obj!=nil{x.store(obj,v)}else{x.trace.access(true,w,i,v)}
  case IRBinary:
   arity(2,1,0)
   rgRegionExperimentNeed(x.node(r.Span,func(z ast.Node)bool{switch a:=z.(type){
    case *ast.BinaryExpr:return a.Op==r.Token
    case *ast.AssignStmt:return a.Tok==token.ADD_ASSIGN&&r.Token==token.ADD
    case *ast.IncDecStmt:return a.Tok==token.INC&&r.Token==token.ADD
   };return false}),"different checked binary node")
   put(rgRegionExperimentBin(r.Token,get(r.Inputs[0]),get(r.Inputs[1]),x.typ(r.Type)))
  case IRConvert:
   arity(1,1,0);v:=get(r.Inputs[0])
   rgRegionExperimentNeed(x.node(r.Span,func(z ast.Node)bool{
    if c,ok:=z.(*ast.CallExpr);ok{return len(c.Args)==1&&x.source.Info.Types[c.Fun].IsType()&&rgRegionExperimentType(x.source.Info.TypeOf(c))==x.typ(r.Type)}
    if e,ok:=z.(ast.Expr);ok{return x.source.Info.Types[e].Value!=nil&&v.typ=="untyped"}
    return false
   }),"different conversion source")
   put(rgRegionExperimentConvert(v,x.typ(r.Type)))
  case IRCall:
   rgRegionExperimentNeed(r.Symbol!=0&&r.Instance!=0&&int(r.Symbol)<len(x.p.Symbols),"unproved direct call")
   obj,_:=x.p.Symbols[r.Symbol].Object.(*types.Func);target:=x.target(obj)
   arity(len(target.Params),0,0)
   rgRegionExperimentNeed(target.Symbol==r.Symbol&&target.Instance==r.Instance&&target.Signature==r.Type&&
    x.node(r.Span,func(z ast.Node)bool{
     c,ok:=z.(*ast.CallExpr);if !ok||x.sourceObject(c.Fun)!=obj||c.Ellipsis.IsValid(){return false}
     ref,ok:=x.bindings.Graph.Resolve(x.f.Instance,c.Fun)
     return ok&&ref.Kind==typedIRDirectFunction&&ref.Instance==target.Instance&&ref.Origin==obj
    }),"different actual source call/instance")
   args:=make([]rgRegionExperimentValue,len(r.Inputs));for i,id:=range r.Inputs{args[i]=get(id)}
   x.helper(target,args,depth,false)
  default:panic(rgRegionExperimentRefusal("unproved physical operation"))
  }
 }
 rowIndex=len(b.Instrs)
 rgRegionExperimentNeed(!b.Term.UseResultSlots&&len(x.nodes[b.Term.Span])>0,"different physical terminal source")
 var out []rgRegionExperimentValue
 for _,id:=range b.Term.Inputs{out=append(out,get(id))}
 for id:=range vals{rgRegionExperimentNeed(use[id]>0||discarded[id],"unaccounted sampled value")}
 return out
}

type rgRegionExperimentProof struct{
 extent [2]int64
 writer,observer int
 transition string
 effects []rgRegionExperimentEffect
 calls []IRSymbolID
 rows int
 noReduction, emissionAuthority bool
}
func rgRegionExperimentProofFor(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction)(proof *rgRegionExperimentProof,refusal string){
 defer func(){if v:=recover();v!=nil{if e,ok:=v.(rgRegionExperimentRefusal);ok{proof=nil;refusal=string(e)}else{panic(v)}}}()
 rgRegionExperimentNeed(rgRegionExperimentScope(p,q),"no plan: nonordinary or active startup owner")
 args:=[]rgRegionExperimentValue{{typ:"window",window:0},{typ:"window",window:1},rgRegionExperimentVar("int","n"),rgRegionExperimentVar("u64","sum")}
 irTrace,srcTrace:=new(rgRegionExperimentTrace),new(rgRegionExperimentTrace)
 x:=rgRegionExperimentFrameFor(p,q.familyBindings,f,irTrace,args)
 src:=rgRegionExperimentFrameFor(p,q.familyBindings,f,srcTrace,args)
 rgRegionExperimentNeed(len(f.Results)==1&&f.Results[0]!=0&&int(f.Results[0])<len(p.Symbols)&&p.Symbols[f.Results[0]].Type!=0&&int(p.Symbols[f.Results[0]].Type)<len(p.Types)&&
  rgRegionExperimentType(p.Types[p.Symbols[f.Results[0]].Type].Go)=="u64"&&len(f.Body.List)==2,"unproved result or source loop")
 loop,ok:=f.Body.List[0].(*ast.ForStmt);rgRegionExperimentNeed(ok&&loop.Init!=nil&&loop.Cond!=nil&&loop.Post!=nil,"unproved source loop")
 init,ok:=loop.Init.(*ast.AssignStmt);rgRegionExperimentNeed(ok&&init.Tok==token.DEFINE&&len(init.Lhs)==1&&len(init.Rhs)==1,"unproved induction declaration")
 iObj:=src.sourceObject(init.Lhs[0]);i0:=src.sourceExpr(init.Rhs[0])
 rgRegionExperimentNeed(iObj!=nil&&rgRegionExperimentType(iObj.Type())=="int"&&i0.bounded&&i0.lo==0&&i0.hi==0,"unproved induction start")
 cond,ok:=loop.Cond.(*ast.BinaryExpr);rgRegionExperimentNeed(ok&&cond.Op==token.LSS&&src.sourceObject(cond.X)==iObj&&src.sourceObject(cond.Y)==src.cell(f.Params[2]),"unproved signed loop condition")
 inc,ok:=loop.Post.(*ast.IncDecStmt);rgRegionExperimentNeed(ok&&inc.Tok==token.INC&&src.sourceObject(inc.X)==iObj,"unproved induction increment")
 ret,ok:=f.Body.List[1].(*ast.ReturnStmt);rgRegionExperimentNeed(ok&&len(ret.Results)==1&&src.sourceObject(ret.Results[0])==src.cell(f.Params[3]),"unproved scalar result")
 fresh,err:=typedIRLoopFresh(src.source,loop);rgRegionExperimentNeed(err==nil&&fresh,"unproved checker-effective loop variable lifetime")
 // Physical topology, derived from exact targets, not fixture block IDs.
 graph:=typedIRReadablePhysicalGraph(p,f)
 rgRegionExperimentNeed(graph!=nil&&len(f.Blocks)==6,"unproved physical single-loop graph")
 pre:=f.Entry;rgRegionExperimentNeed(f.Blocks[pre].Term.Kind==IRJump,"unproved preheader")
 head:=f.Blocks[pre].Term.Targets[0];rgRegionExperimentNeed(f.Blocks[head].Term.Kind==IRBranch,"unproved loop header")
 body,done:=f.Blocks[head].Term.Targets[0],f.Blocks[head].Term.Targets[1]
 rgRegionExperimentNeed(f.Blocks[body].Term.Kind==IRJump&&f.Blocks[done].Term.Kind==IRReturn,"unproved loop exit/body")
 latch:=f.Blocks[body].Term.Targets[0];rgRegionExperimentNeed(f.Blocks[latch].Term.Kind==IRJump&&f.Blocks[latch].Term.Targets[0]==head,"unproved latch")
 blocks:=map[IRBlockID]bool{pre:true,head:true,body:true,done:true,latch:true}
 rgRegionExperimentNeed(len(blocks)==5&&len(graph.predecessors[pre])==0&&len(graph.predecessors[head])==2&&
  len(graph.predecessors[body])==1&&len(graph.predecessors[latch])==1&&len(graph.predecessors[done])==1,"unproved physical dominance/edges")
 loopSpan:=p.Span(f.File,loop)
 for _,id:=range []IRBlockID{pre,head,body,latch}{rgRegionExperimentNeed(f.Blocks[id].Term.Span==loopSpan,"different loop terminal source")}
 rgRegionExperimentNeed(f.Blocks[done].Term.Span==p.Span(f.File,ret),"different return source")
 _=x.block(f.Blocks[pre],0)
 rgRegionExperimentNeed(len(irTrace.stores)==1&&irTrace.stores[0].obj==iObj&&x.slot(iObj).expr==i0.expr&&len(irTrace.effects)+len(irTrace.calls)==0,"unproved preheader state")
 irTrace.stores=nil
 i:=rgRegionExperimentValue{typ:"int",expr:"i",bounded:true,lo:0,hi:rgRegionExperimentLimit-1}
 x.slots[iObj]=i;src.slots[iObj]=i
 h:=x.block(f.Blocks[head],0)
 rgRegionExperimentNeed(len(h)==1&&h[0]==src.sourceExpr(loop.Cond)&&len(irTrace.stores)+len(irTrace.effects)+len(irTrace.calls)==0,"different checked header")
 src.sourceBody(loop.Body.List,0)
 _=x.block(f.Blocks[body],0)
 rgRegionExperimentNeed(reflect.DeepEqual(irTrace,srcTrace)&&x.slot(iObj)==i&&src.slot(iObj)==i&&
  x.slot(x.cell(f.Params[3]))==src.slot(src.cell(f.Params[3])),"different source/IR ordered effect or scalar transfer")
 carry:=x.cell(f.Params[3]);updates:=0
 for _,s:=range irTrace.stores{if s.obj==carry{updates++};rgRegionExperimentNeed(s.obj!=iObj&&s.obj!=x.cell(f.Params[2]),"unproved induction/bound mutation")}
 rgRegionExperimentNeed(updates==1,"unproved accumulator transition")
 proof=&rgRegionExperimentProof{effects:append([]rgRegionExperimentEffect(nil),irTrace.effects...),calls:append([]IRSymbolID(nil),irTrace.calls...),transition:x.slot(carry).expr,noReduction:true}
 proof.writer=-1;proof.observer=-1
 seenObservedRead:=false
 for _,e:=range proof.effects{
  if e.write{
   if proof.writer==-1{proof.writer=e.window;proof.observer=1-e.window}
   rgRegionExperimentNeed(proof.writer==e.window,"unproved single writer role")
  }
  if !e.write&&proof.writer!=-1&&e.window==proof.observer{seenObservedRead=true}
  if e.index.hi+1>proof.extent[e.window]{proof.extent[e.window]=e.index.hi+1}
 }
 rgRegionExperimentNeed(proof.writer!=-1&&seenObservedRead&&proof.extent[0]>0&&proof.extent[1]>0,"missing ordered writer/observer effect")
 irTrace.effects=nil;irTrace.calls=nil;irTrace.stores=nil
 _=x.block(f.Blocks[latch],0)
 next:=rgRegionExperimentBin(token.ADD,i,rgRegionExperimentConst("int",1),"int")
 rgRegionExperimentNeed(len(irTrace.stores)==2&&irTrace.stores[0]==(rgRegionExperimentStore{iObj,i})&&
  irTrace.stores[1]==(rgRegionExperimentStore{iObj,next})&&x.slot(iObj)==next&&len(irTrace.effects)+len(irTrace.calls)==0,"different physical copy-through latch")
 irTrace.stores=nil
 // Exit uses the live accumulator, not one stale SSA sample from the body.
 x.slots[carry]=rgRegionExperimentVar("u64","sum")
 end:=x.block(f.Blocks[done],0)
 rgRegionExperimentNeed(len(end)==1&&end[0]==x.slot(carry)&&len(irTrace.stores)+len(irTrace.effects)+len(irTrace.calls)==0,"different checked return")
 x.complete()
 for _,b:=range f.Blocks{proof.rows+=len(b.Instrs)}
 // Every source use of the exact candidate/helper objects must be a
 // checked physical direct call site. Other functions are not granted.
 targets:=map[types.Object]*IRFunction{p.Symbols[f.Symbol].Object:f}
 for _,id:=range proof.calls{target:=p.Function(id);targets[p.Symbols[id].Object]=target}
 type callKey struct{symbol IRSymbolID; span IRSpan}
 astCalls,irCalls:=map[callKey]int{},map[callKey]int{}
 for i:=1;i<len(p.Files);i++{
  file:=p.Files[i];owner:=p.SourcePackage(file.Package)
  direct:=map[*ast.Ident]*ast.CallExpr{}
  ast.Inspect(file.AST,func(n ast.Node)bool{if c,ok:=n.(*ast.CallExpr);ok{if id,ok:=ast.Unparen(c.Fun).(*ast.Ident);ok{direct[id]=c}};return true})
  ast.Inspect(file.AST,func(n ast.Node)bool{
   if id,ok:=n.(*ast.Ident);ok{if target:=targets[owner.Info.Uses[id]];target!=nil{
    c:=direct[id];rgRegionExperimentNeed(c!=nil,"noncall source ingress")
    astCalls[callKey{target.Symbol,p.Span(file.ID,c)}]++
   }};return true
  })
 }
 for _,fn:=range p.Functions{if fn!=nil{for _,b:=range fn.Blocks{for _,r:=range b.Instrs{
  var t *IRFunction
  if r.Symbol!=0&&int(r.Symbol)<len(p.Symbols){t=targets[p.Symbols[r.Symbol].Object]}
  if r.Instance!=0{for _,candidate:=range targets{if candidate.Instance==r.Instance{rgRegionExperimentNeed(t==candidate,"different direct physical instance ingress")}}}
  if t!=nil{
   rgRegionExperimentNeed(r.Op==IRCall&&r.Symbol==t.Symbol&&r.Instance==t.Instance&&r.Callee==0,"noncall physical ingress")
   irCalls[callKey{t.Symbol,r.Span}]++
  }
 }}}}
 rgRegionExperimentNeed(len(irCalls)>0&&reflect.DeepEqual(astCalls,irCalls),"different source/physical direct ingress")
 return proof,""
}

func rgRegionExperimentProgram(t *testing.T,source string)(*IRProgram,*typedIRInterfacePlanner){
 t.Helper();dir:=t.TempDir()
 for name,body:=range map[string]string{"go.mod":"module example.test/region-proof\n\ngo 1.26.0\n","main.go":source}{
  if err:=os.WriteFile(filepath.Join(dir,name),[]byte(body),0600);err!=nil{t.Fatal(err)}
 }
 p,err:=loadTypedIR(dir,".","omit");if err!=nil||p==nil{t.Fatalf("actual ordinary source load: %v",err)}
 q,_,err:=typedIRErrorsJoinPrepareOrdinary(p);if err!=nil||q==nil{t.Fatalf("actual ordinary graph prepare: %v",err)}
 if err=verifyTypedIR(p);err!=nil{t.Fatalf("actual final verified graph: %v",err)}
 return p,q
}
func TestTypedIRPrivateRegionSourceProof(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 type effectShape struct{write bool;window int;lo,hi int64}
 for _,row:=range []struct{name,source string;extent [2]int64;writes,reads,helperCalls int;order []effectShape;transition string}{
  {"direct",rgRegionExperimentA,[2]int64{11,10},2,2,0,[]effectShape{{true,0,1,8},{true,0,3,10},{false,1,2,9},{false,1,0,7}},"(sum+((u64(r2)<<c8:u64)+u64(r3):u64):u64)"},
  {"forwarded",rgRegionExperimentB,[2]int64{8,7},2,3,2,[]effectShape{{false,0,4,7},{true,0,2,5},{true,0,4,7},{false,1,1,4},{false,1,3,6}},"(sum+(u64(r3)+(u64(r4)<<c8:u64):u64):u64)"},
 }{t.Run(row.name,func(t *testing.T){
  p,q:=rgRegionExperimentProgram(t,row.source)
  var before map[string][]byte;if p.Compiler.files!=nil{before=make(map[string][]byte);for k,v:=range p.Compiler.files{if v==nil{before[k]=nil}else{before[k]=append(make([]byte,0,len(v)),v...)}}}
  var f *IRFunction
  // Candidate discovery is actual canonical signature, no source name.
  for _,fn:=range p.Functions{if fn!=nil&&len(fn.Params)==4&&len(fn.Results)==1&&
   rgRegionExperimentType(p.Symbols[fn.Params[0]].Object.Type())=="window"&&
   rgRegionExperimentType(p.Symbols[fn.Params[1]].Object.Type())=="window"&&
   rgRegionExperimentType(p.Symbols[fn.Params[2]].Object.Type())=="int"&&
   rgRegionExperimentType(p.Symbols[fn.Params[3]].Object.Type())=="u64"{
    if f!=nil{t.Fatal("multiple actual candidate shapes")};f=fn
   }}
  if f==nil{t.Fatal("missing actual candidate")}
  got,why:=rgRegionExperimentProofFor(p,q,f);if got==nil{t.Fatal("no checked region plan:",why)}
  writes,reads:=0,0;var order []effectShape
  for _,e:=range got.effects{if e.write{writes++}else{reads++};order=append(order,effectShape{e.write,e.window,e.index.lo,e.index.hi})}
  if !reflect.DeepEqual(order,row.order)||got.transition!=row.transition{t.Fatalf("different source-specific predicted assertion: %v %s",order,got.transition)}
  if got.extent!=row.extent||got.writer!=0||got.observer!=1||writes!=row.writes||reads!=row.reads||len(got.calls)!=row.helperCalls||got.rows==0||!got.noReduction||got.emissionAuthority{t.Fatalf("different conditional proof: %+v",got)}
  if !reflect.DeepEqual(before,p.Compiler.files){t.Fatal("private report changed normal output assets")}
  // Real registered action API is the only startup predicate; these
  // copied markers are negative controls, not real stock owner grants.
  originalStock:=*q.stock
  for _,activate:=range []func(*preparedTypedIRStock){
   func(s *preparedTypedIRStock){s.iterStartup=&typedIRIterStartup{}},
   func(s *preparedTypedIRStock){s.flagBool=&typedIRFlagBoolProvider{ready:true}},
   func(s *preparedTypedIRStock){s.syncStartup=&typedIRSyncStartup{}},
  }{
   activate(q.stock)
   actionCount:=len(q.stock.initializationActions())
   x,why:=rgRegionExperimentProofFor(p,q,f)
   *q.stock=originalStock
   if actionCount!=1||x!=nil||why!="no plan: nonordinary or active startup owner"{t.Fatal("active stock action admitted or scope control missed",why)}
  }
  // The same-program eligibility marker is required, not forbidden;
  // the actual completed graph separately records whether it reduced.
  g:=q.familyBindings.Graph
  foreign:=*p
  savedOwner:=g.constantEarlyReturnProgram
  g.constantEarlyReturnProgram=&foreign
  wrongOwner,_:=rgRegionExperimentProofFor(p,q,f)
  g.constantEarlyReturnProgram=savedOwner
  if wrongOwner!=nil{t.Fatal("foreign copied graph owner admitted")}
  g.expanded--
  incomplete,_:=rgRegionExperimentProofFor(p,q,f)
  g.expanded++
  if incomplete!=nil{t.Fatal("incomplete actual instance census admitted")}
  originalBindings:=q.familyBindings
  copiedBindings:=*originalBindings
  q.familyBindings=&copiedBindings
  foreignBinding,_:=rgRegionExperimentProofFor(p,q,f)
  q.familyBindings=originalBindings
  if foreignBinding!=nil{t.Fatal("foreign concrete binding acquired authority")}
  // Same physical original graph with one copied place changed to
  // another checked same-type formal. Restore before any further use.
  didPlace:=false
  for i,pl:=range f.Places{if pl.Kind==IRPlaceSymbol&&pl.Symbol==f.Params[0]{
   didPlace=true
   orig:=f.Places[i];f.Places[i].Symbol=f.Params[1]
   wrong,_:=rgRegionExperimentProofFor(p,q,f);f.Places[i]=orig
   if wrong!=nil{t.Fatal("wrong same-type source formal admitted")};break
  }}
  if !didPlace{t.Fatal("missing actual place control")}
  // Swap two actual distinct same-typed operands on a live binary
  // row. No semantic commutativity guess may bypass source order.
  didOrdinal:=false
  for i,b:=range f.Blocks{if !didOrdinal{for j,r:=range b.Instrs{if r.Op==IRBinary&&r.Token==token.ADD&&len(r.Inputs)==2&&r.Inputs[0]!=r.Inputs[1]&&
    f.Values[r.Inputs[0]].Type==f.Values[r.Inputs[1]].Type{
    old:=r.Inputs;f.Blocks[i].Instrs[j].Inputs=[]IRValueID{old[1],old[0]}
    wrong,_:=rgRegionExperimentProofFor(p,q,f);f.Blocks[i].Instrs[j].Inputs=old
    if wrong!=nil{t.Fatal("wrong same-typed physical operand ordinal admitted")};didOrdinal=true;break
  }}}}
  if !didOrdinal{t.Fatal("missing actual operand ordinal control")}
  // Reverse the two actual branch targets; do not fabricate a new IR.
  didBranch:=false
  for i,b:=range f.Blocks{if b.Term.Kind==IRBranch{
   didBranch=true
   orig:=append([]IRBlockID(nil),b.Term.Targets...)
   f.Blocks[i].Term.Targets[0],f.Blocks[i].Term.Targets[1]=orig[1],orig[0]
   wrong,_:=rgRegionExperimentProofFor(p,q,f);copy(f.Blocks[i].Term.Targets,orig)
   if wrong!=nil{t.Fatal("wrong physical branch polarity admitted")};break
  }}
  if !didBranch{t.Fatal("missing actual branch control")}
  if row.helperCalls!=0{
   didCall:=false
   for i,b:=range f.Blocks{for j,r:=range b.Instrs{if r.Op==IRCall{
    orig:=f.Blocks[i].Instrs[j];f.Blocks[i].Instrs[j].Instance=p.Function(got.calls[1]).Instance
    wrong,_:=rgRegionExperimentProofFor(p,q,f);f.Blocks[i].Instrs[j]=orig
    if wrong!=nil{t.Fatal("wrong actual helper instance admitted")};didCall=true
   }}}
   if !didCall{t.Fatal("missing actual call control")}
  }else{
   didOrder:=false
   for i,b:=range f.Blocks{
    var stores []int
    for j,r:=range b.Instrs{if r.Op==IRStore&&f.Places[r.Places[0]].Kind==IRPlaceIndex{stores=append(stores,j)}}
    if len(stores)==2{
     orig:=f.Blocks[i].Instrs;copyRows:=append([]IRInstr(nil),orig...)
     first,last:=stores[0],stores[1];saved:=copyRows[first];copy(copyRows[first:last],copyRows[first+1:last+1]);copyRows[last]=saved
     f.Blocks[i].Instrs=copyRows;wrong,_:=rgRegionExperimentProofFor(p,q,f);f.Blocks[i].Instrs=orig
     if wrong!=nil{t.Fatal("reordered actual byte store admitted")};didOrder=true
    }
   }
   if !didOrder{t.Fatal("missing actual store-order control")}
  }
  again,why:=rgRegionExperimentProofFor(p,q,f);if !reflect.DeepEqual(got,again){t.Fatalf("restored actual proof changed: %v",why)}
  if !reflect.DeepEqual(before,p.Compiler.files){t.Fatal("private proof or refusal changed ordinary output")}
  if err:=emitTypedIR(p,q);err!=nil||len(p.Compiler.files["src/go/main.rs"])==0{t.Fatal("ordinary source emission after private proof",err)}
  t.Logf("actual checked source/IR only: rows=%d extents=%v effects=%v calls=%v no_reduction=%v emission_authority=%v",got.rows,got.extent,got.effects,got.calls,got.noReduction,got.emissionAuthority)
 })}
}

func TestTypedIRPrivateRegionNoReductionPreservesOrdinary(t *testing.T){
 t.Setenv("CGO_ENABLED","0")
 typedIRErrorsJoinRequireOrdinaryProfile(t,os.Getenv("RUSTY_GOPHER_REQUIRE_NEUTRAL_FRAGMENT_RUST")=="1")
 // Valid ordinary source with a genuine inner branch. This is not a
 // supported region; normal source rendering must remain available.
 innerBranch:=`package main
func candidate(a,b []byte,n int,s uint64)uint64{
 for i:=0;i<n;i++{if i&1==0{a[i&1]=byte(i)};s+=uint64(b[i&1])}
 return s
}
func main(){a:=[]byte{1,2};println(candidate(a,a,2,3))}`
 // A genuine, separately demanded checked early-return reduction
 // must forbid this first optional region plan, not ordinary output.
 const anchor="func main(){"
 if strings.Count(rgRegionExperimentA,anchor)!=1{t.Fatal("different authored fixture anchor")}
 withReduction:=strings.Replace(rgRegionExperimentA,anchor,"func dormant(){if true{return};println(77)}\nfunc main(){dormant();",1)
 for _,tc:=range []struct{name,source string;reduced int}{
  {"inner-branch",innerBranch,0},{"actual-reduced-sibling",withReduction,1},
 }{t.Run(tc.name,func(t *testing.T){
  p,q:=rgRegionExperimentProgram(t,tc.source)
  g:=q.familyBindings.Graph
  if g.constantEarlyReturnProgram!=p||!g.constantEarlyReturnOrdinaryGraph()||g.expanded!=len(g.instances){t.Fatal("missing actual ordinary graph eligibility")}
  reductions:=0
  for i,inst:=range g.instances{
   if inst==nil||inst.ID!=IRInstanceID(i+1){t.Fatal("missing actual concrete instance")}
   if inst.constantEarlyReturn!=nil{
    reductions++
    if inst.Origin==nil||inst.Origin.Name()!="dormant"{t.Fatal("different actual reduced sibling")}
   }
  }
  if reductions!=tc.reduced{t.Fatal("different actual reduced-instance census",reductions)}
  var f *IRFunction
  for _,fn:=range p.Functions{if fn!=nil&&len(fn.Params)==4&&len(fn.Results)==1{f=fn}}
  if f==nil{t.Fatal("missing actual unsupported candidate")}
  if got,_:=rgRegionExperimentProofFor(p,q,f);got!=nil{t.Fatal("unsupported ordinary graph acquired unproved region")}
  if err:=verifyTypedIR(p);err!=nil{t.Fatal("ordinary graph vetoed",err)}
  if err:=emitTypedIR(p,q);err!=nil||len(p.Compiler.files["src/go/main.rs"])==0{t.Fatal("ordinary source emission vetoed",err)}
 })}
}
