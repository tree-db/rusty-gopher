package compiler

import (
 "go/ast"
 "go/types"
 "testing"
)

// Source-only frontier for a synchronously invoked immutable function
// formal and a directly deferred captured literal in the same owner.
// No generated Rust, native reference, or unwind grant is requested.
func TestTypedIRCapturedSynchronousRecoveryFrontier(t *testing.T){
 typedIRErrorsJoinRequireOrdinaryProfile(t,false)
 const source=`package main
func invoke(label string, f func()){
 defer func(){println(label,recover()!=nil)}()
 f()
}
func main(){
 n:=0
 invoke("first",func(){n++})
 invoke("second",func(){n++;panic("stop")})
 println(n)
}
`
 p:=readableStraightActualSource(t,source)
 q,stock,prep:=typedIRErrorsJoinPrepareOrdinary(p)
 if prep!=nil{
  t.Fatalf("CAPTURED_RECOVER_FRONTIER preparation refused: %v; no physical or runtime claim",prep)
 }
 if q==nil||stock==nil||!stock.matches(p,q)||verifyTypedIR(p)!=nil{t.Fatal("different actual prepared ordinary source graph")}
 b:=q.familyBindings
 main:=readableStraightActualFunction(t,p,"main")
 helper:=readableStraightActualFunction(t,p,"invoke")
 if b==nil||b.Program!=p||b.Graph==nil||len(helper.Params)!=2||len(helper.Results)!=0||len(main.Params)!=0{t.Fatal("different actual helper/main signature")}
 sp:=p.SourcePackage(helper.Package)
 if sp==nil||sp.Info==nil||p.SourcePackage(main.Package)!=sp||helper.Decl==nil||main.Decl==nil{t.Fatal("different actual checked owner")}
 info:=sp.Info
 formalID:=helper.Decl.Type.Params.List[1].Names[0]
 labelID:=helper.Decl.Type.Params.List[0].Names[0]
 formal,ok:=info.Defs[formalID].(*types.Var)
 label,yes:=info.Defs[labelID].(*types.Var)
 if !ok||!yes||p.Symbols[helper.Params[0]].Object!=label||p.Symbols[helper.Params[1]].Object!=formal||
    !typedIRRecoverCallable(formal.Type())||!types.Identical(label.Type(),types.Typ[types.String])||
    b.locals[helper.Instance][formal]!=helper.Params[1]||b.locals[helper.Instance][label]!=helper.Params[0]{t.Fatal("different canonical helper formal slots")}
 var inv *ast.CallExpr
 var deferred *ast.DeferStmt
 formalUses:=0
 ast.Inspect(helper.Body,func(n ast.Node)bool{
  if d,ok:=n.(*ast.DeferStmt);ok{if deferred!=nil{t.Fatal("duplicate source defer")};deferred=d}
  if c,ok:=n.(*ast.CallExpr);ok{if id,yes:=ast.Unparen(c.Fun).(*ast.Ident);yes&&info.Uses[id]==formal{
    if inv!=nil{t.Fatal("duplicate checked formal call")};inv=c
  }}
  if id,ok:=n.(*ast.Ident);ok&&info.Uses[id]==formal{formalUses++}
  return true
 })
 if inv==nil||deferred==nil||formalUses!=1||len(inv.Args)!=0||len(deferred.Call.Args)!=0{t.Fatal("different actual immutable formal/defer source roster")}
 literal,ok:=ast.Unparen(deferred.Call.Fun).(*ast.FuncLit)
 if !ok{t.Fatal("missing exact direct deferred literal")}
 var mainCalls []*ast.CallExpr
 var local *types.Var
 ast.Inspect(main.Body,func(n ast.Node)bool{
  if id,ok:=n.(*ast.Ident);ok&&id.Name=="n"{if v,yes:=info.Defs[id].(*types.Var);yes{if local!=nil{t.Fatal("duplicate main capture definition")};local=v}}
  if c,ok:=n.(*ast.CallExpr);ok{
   if id,yes:=ast.Unparen(c.Fun).(*ast.Ident);yes&&info.Uses[id]==p.Symbols[helper.Symbol].Object{mainCalls=append(mainCalls,c)}
  }
  return true
 })
 if local==nil||len(mainCalls)!=2{t.Fatal("different actual caller capture/call roster")}
 type point struct{block IRBlockID;row int;op IRInstr}
 locate:=func(f *IRFunction,accept func(IRInstr)bool)point{
  var got point
  for _,blk:=range f.Blocks[1:]{for j,op:=range blk.Instrs{if accept(op){if got.block!=0{t.Fatal("ambiguous physical source role",f.Symbol)};got=point{blk.ID,j,op}}}}
  if got.block==0{t.Fatal("missing physical source role",f.Symbol)}
  return got
 }
 producer:=func(f *IRFunction,v IRValueID)point{
  return locate(f,func(op IRInstr)bool{for _,id:=range op.Results{if id==v{return true}};return false})
 }
 uses:=func(f *IRFunction,v IRValueID)int{
  n:=0
  for _,pl:=range f.Places[1:]{if pl.Base==v{n++};if pl.Index==v{n++}}
  for _,blk:=range f.Blocks[1:]{for _,id:=range blk.Term.Inputs{if id==v{n++}};for _,op:=range blk.Instrs{
   if op.Callee==v{n++};for _,id:=range op.Inputs{if id==v{n++}}
   for _,c:=range op.SelectCases{if c.Channel==v{n++};if c.Send==v{n++}}
  }}
  return n
 }
 whole:=func(f *IRFunction,id IRPlaceID,slot IRSymbolID)bool{
  if id==0||int(id)>=len(f.Places)||slot==0||int(slot)>=len(p.Symbols){return false}
  pl:=f.Places[id]
  return pl.ID==id&&pl.Kind==IRPlaceSymbol&&pl.Symbol==slot&&pl.Parent==0&&pl.Base==0&&pl.Index==0&&len(pl.Field)==0&&pl.Type==p.Symbols[slot].Type
 }
 before:=func(a,b point)bool{return a.block==b.block&&a.row<b.row}
 call:=locate(helper,func(op IRInstr)bool{return op.Op==IRCall&&op.Span==p.SpanNode(inv)})
 if call.op.Symbol!=0||call.op.Callee==0||len(call.op.Inputs)!=0||len(call.op.Results)!=0{t.Fatal("different actual physical immutable indirect call")}
 load:=producer(helper,call.op.Callee)
 if !before(load,call)||load.op.Op!=IRLoad||len(load.op.Results)!=1||len(load.op.Places)!=1||!whole(helper,load.op.Places[0],helper.Params[1])||
    uses(helper,call.op.Callee)!=1||!types.Identical(typedIRMethodSiteValueType(p,helper,call.op.Callee),formal.Type()){t.Fatal("different actual immutable formal load to call")}
 for _,blk:=range helper.Blocks[1:]{for _,op:=range blk.Instrs{
  if op.Op!=IRLoad&&op.Op!=IRStore&&op.Op!=IRAddress{continue}
  for _,pl:=range op.Places{if whole(helper,pl,helper.Params[1])&&(op.Op!=IRLoad||len(op.Results)!=1||op.Results[0]!=call.op.Callee){t.Fatal("extra formal storage effect")}}
 }}
 checkFormation:=func(owner *IRFunction,lit *ast.FuncLit,v IRValueID,consumer point,captured *types.Var)(*IRFunction,point){
  formed:=producer(owner,v);op:=formed.op
  if !before(formed,consumer)||op.Op!=IRMakeClosure||op.Span!=p.SpanNode(lit)||len(op.Results)!=1||len(op.Inputs)!=0||len(op.Places)!=1||uses(owner,v)!=1{t.Fatal("different exact one-use closure formation")}
  c:=b.Graph.Closure(op.Closure)
  target:=p.Function(op.Symbol)
  ref,ok:=b.Graph.Resolve(owner.Instance,lit)
  if c==nil||target==nil||!ok||ref.Kind!=typedIRClosureValue||ref.Closure!=c.ID||
     c.Literal!=lit||c.Instance!=owner.Instance||c.Parent!=owner.Closure||target.Closure!=c.ID||
     target.Instance!=owner.Instance||target.Body!=lit.Body||b.closures[c.ID]!=target.Symbol||
     len(c.Captures)!=1||len(target.Captures)!=1||c.Captures[0].Var!=captured||!c.Captures[0].SharedCell||
     b.Graph.captureFrame(owner.Instance,c.Captures[0])!=owner.Decl{t.Fatal("different exact checked capture owner/target")}
  slots,ok:=typedIRWorkerLocalCaptureSlots(b,c)
  slot:=b.locals[owner.Instance][captured]
  if !ok||len(slots)!=1||slots[0]!=slot||target.Captures[0]!=slot||!whole(owner,op.Places[0],slot)||
     len(owner.CapturedCells)!=1||owner.CapturedCells[0]!=slot||!typedIRWorkerLocalCells(b,owner){t.Fatal("different actual shared owner capture slot")}
  if target.Captures[0]!=p.Symbols[slot].ID||p.Symbols[slot].Object!=captured{t.Fatal("different canonical checked captured object")}
  // Observe whether the existing local-callable helper already proves
  // the exact formal/local capture; never substitute signature optimism.
  got,sig,err:=typedIRWorkerLocalClosure(b,owner,op)
  t.Logf("CAPTURED_RECOVER_FORM owner=%d target=%d block=%d row=%d capture=%d place=%d consumer=%d/%d existing-local-closure=%t reason=%v",owner.Symbol,target.Symbol,formed.block,formed.row,slot,op.Places[0],consumer.block,consumer.row,err==nil&&got==target&&sig!=nil,err)
  return target,formed
 }
 reg:=locate(helper,func(op IRInstr)bool{return op.Op==IRDefer&&op.Span==p.SpanNode(deferred.Call)})
 if reg.op.Symbol!=0||reg.op.Callee==0||len(reg.op.Inputs)!=0||!before(reg,call){t.Fatal("different actual registration before formal invocation")}
 observer,_:=checkFormation(helper,literal,reg.op.Callee,reg,label)
 observed:=locate(observer,func(op IRInstr)bool{return op.Op==IRCall&&op.Symbol!=0&&p.Symbols[op.Symbol].Object==types.Universe.Lookup("recover")})
 if len(observed.op.Inputs)!=0||len(observed.op.Results)!=1||!typedIRRecoverBuiltinSource(p,observer,observed.op,types.Universe.Lookup("recover")){t.Fatal("different actual direct deferred recover")}
 targets:=map[*IRFunction]bool{}
 for _,c:=range mainCalls{
  if len(c.Args)!=2{t.Fatal("different exact helper argument source")}
  lit,ok:=ast.Unparen(c.Args[1]).(*ast.FuncLit);if !ok{t.Fatal("different actual callback literal")}
  physical:=locate(main,func(op IRInstr)bool{return op.Op==IRCall&&op.Span==p.SpanNode(c)})
  if physical.op.Symbol!=helper.Symbol||physical.op.Instance!=helper.Instance||len(physical.op.Inputs)!=2||physical.op.Callee!=0||
    !types.Identical(typedIRMethodSiteValueType(p,main,physical.op.Inputs[1]),formal.Type()){t.Fatal("different exact call argument binding")}
  child,_:=checkFormation(main,lit,physical.op.Inputs[1],physical,local)
  if child==observer||targets[child]{t.Fatal("aliased actual callable target")};targets[child]=true
 }
 if len(targets)!=2{t.Fatal("different actual finite caller target roster")}
 for _,f:=range p.Functions{
  if f==main||f==helper||f==observer||targets[f]{continue}
  if f==nil||!f.InitOwner||f.Closure!=0||len(f.Captures)!=0||len(f.CapturedCells)!=0{t.Fatal("unexpected other ordinary frame")}
  for _,blk:=range f.Blocks[1:]{if len(blk.Instrs)!=0{t.Fatal("unexpected initialized source effect in neutral program")}}
 }
 context,owned:=prepareTypedIRPanicDeferContextsWithPlanner(p,b,q)
 recoverPlan:=prepareTypedIRRecover(p,q)
 t.Logf("CAPTURED_RECOVER_FRONTIER verified frames=%d helper=%d formal=%d register=%d/%d invoke=%d/%d observer=%d recover=%d/%d exact-caller-targets=%d context-owned=%t recover-plan=%t; source only",len(p.Functions),helper.Symbol,helper.Params[1],reg.block,reg.row,call.block,call.row,observer.Symbol,observed.block,observed.row,len(targets),owned&&context!=nil,recoverPlan!=nil)
}
