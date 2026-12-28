package compiler

import (
 "fmt"
 "go/ast"
 "go/token"
 "go/types"
 "maps"
 "reflect"
 "slices"
)

// The ordinary function renderer owns one such private transaction for
// one synchronous source-building pass. The complete finite data proof
// is rejoined once at entry, and no output is returned before the whole
// original physical/source/checker snapshot and exact marker census
// have been verified again. Isolated instruction calls without this
// private emission transaction still rebuild the original proof.
type typedIRRecoverInterfaceEmission struct{
 program *IRProgram
 planner *typedIRInterfacePlanner
 plan *typedIRRecoverPlan
 owner *IRFunction
 compiler *Compiler
 fileset *token.FileSet
 source *Package
 sourceType *types.Package
 info *types.Info
 bindings *typedIRInstanceBindings
 graph *typedIRInstanceGraph
 locals map[types.Object]IRSymbolID
 body IRFunction
 sourceRoots []ast.Node
 roots []typedIRLoweredReceiverRootSnapshot
 sourceSpans map[ast.Node]IRSpan
 checked map[ast.Expr]typedIRLoweredReceiverCheckedExpression
 uses,defs map[*ast.Ident]types.Object
 selections map[*ast.SelectorExpr]*types.Selection
 symbols []IRSymbol
 types []IRType
 dynamic []*typedIRDynamicType
 dynamicRows []typedIRDynamicType
 boxed map[IRTypeID]bool
 frame *typedIRRecoverInterfaceFrame
 box,sample typedIRRecoverSite
 boxOp,sampleOp IRInstr
 consumed map[typedIRRecoverSite]bool
 closed bool
}

// Count actual whole-frame joins, including the isolated at-use
// fallback, only when an internal caller supplies an observation
// counter. No counter or cache participates in any admission.
func typedIRRecoverInterfaceDataFrameForEmission(p *IRProgram,q *typedIRInterfacePlanner,f *IRFunction,rebuilds *int)(*typedIRRecoverInterfaceFrame,bool){
 if rebuilds!=nil{(*rebuilds)++}
 return typedIRRecoverInterfaceDataFrame(p,q,f)
}

func typedIRRecoverInterfaceEmissionSourceFacts(p *IRProgram,roots []ast.Node,info *types.Info)(map[ast.Node]IRSpan,map[ast.Expr]typedIRLoweredReceiverCheckedExpression,map[*ast.Ident]types.Object,map[*ast.Ident]types.Object,map[*ast.SelectorExpr]*types.Selection){
 spans:=map[ast.Node]IRSpan{}
 checked:=map[ast.Expr]typedIRLoweredReceiverCheckedExpression{}
 uses,defs:=map[*ast.Ident]types.Object{},map[*ast.Ident]types.Object{}
 selections:=map[*ast.SelectorExpr]*types.Selection{}
 for _,root:=range roots{ast.Inspect(root,func(node ast.Node)bool{
  if node==nil{return false}
  spans[node]=p.SpanNode(node)
  if e,ok:=node.(ast.Expr);ok{
   tv,known:=info.Types[e]
   row:=typedIRLoweredReceiverCheckedExpression{known:known,typ:tv.Type,
    void:tv.IsVoid(),typeSyntax:tv.IsType(),builtin:tv.IsBuiltin(),value:tv.IsValue(),isNil:tv.IsNil(),
    addressable:tv.Addressable(),assignable:tv.Assignable(),hasOK:tv.HasOk()}
   if tv.Value!=nil{row.hasConstant=true;row.constantKind=tv.Value.Kind();row.exactConstant=tv.Value.ExactString()}
   checked[e]=row
  }
  switch n:=node.(type){
  case *ast.Ident:
   uses[n]=info.Uses[n];defs[n]=info.Defs[n]
  case *ast.SelectorExpr:selections[n]=info.Selections[n]
  }
  return true
 })}
 return spans,checked,uses,defs,selections
}

func(r *typedIRRecoverInterfaceEmission) planMatches()bool{
 if r==nil||r.plan==nil||r.plan.program!=r.program||r.frame==nil||r.frame.owner!=r.owner||
    !reflect.DeepEqual(r.plan.interfaceFrames[r.owner],r.frame){return false}
 count:=0
 for at,trap:=range r.plan.interfaceTrapSites{
  if at.owner!=r.owner{continue}
  if trap==nil||trap.site!=at||!reflect.DeepEqual(trap,r.frame.traps[at]){return false}
  count++
 }
 return count==len(r.frame.traps)
}

func beginTypedIRRecoverInterfaceEmission(p *IRProgram,q *typedIRInterfacePlanner,s *typedIRRecoverPlan,f *IRFunction,rebuilds *int)(*typedIRRecoverInterfaceEmission,error){
 if s==nil{return nil,nil}
 old:=s.interfaceFrames[f]
 if old==nil||len(old.traps)==0{return nil,nil}
 fail:=func()(*typedIRRecoverInterfaceEmission,error){return nil,fmt.Errorf("different actual finite interface recovery emission frame")}
 if p==nil||p.Compiler==nil||p.Compiler.fs==nil||q==nil||f==nil||s.program!=p||q.program!=p||q.inventoryPending||p.Function(f.Symbol)!=f||
    q.familyBindings==nil||q.familyBindings.Program!=p||q.familyBindings.Graph==nil||
    f.Decl==nil||f.Body==nil||f.Decl.Body!=f.Body{return fail()}
 source:=p.SourcePackage(f.Package)
 if source==nil||source.Type==nil||source.Info==nil||!source.Type.Complete(){return fail()}
 checked,ok:=typedIRRecoverInterfaceDataFrameForEmission(p,q,f,rebuilds)
 if !ok||checked==nil||!reflect.DeepEqual(checked,old){return fail()}
 // The checked source declaration of a missing-method target is
 // outside this frame's body. Retain its exact root and checker
 // identities alongside the existing original function source.
 sourceRoots:=[]ast.Node{f.Decl}
 seenRoots:=map[ast.Node]bool{f.Decl:true}
 for _,block:=range f.Blocks[1:]{for j:=range block.Instrs{
  trap:=checked.traps[typedIRRecoverSite{f,block.ID,j}]
  if trap==nil||trap.targetDecl==nil{continue}
  if trap.kind!=typedIRRecoverInterfaceMissingMethod||!typedIRLoweredReceiverRootSnapshotsMatch(p,[]ast.Node{trap.targetDecl},trap.targetRoots){return fail()}
  if !seenRoots[trap.targetDecl]{seenRoots[trap.targetDecl]=true;sourceRoots=append(sourceRoots,trap.targetDecl)}
 }}
 roots,ok:=typedIRLoweredReceiverRootSnapshots(p,sourceRoots)
 if !ok{return fail()}
 r:=&typedIRRecoverInterfaceEmission{program:p,planner:q,plan:s,owner:f,compiler:p.Compiler,fileset:p.Compiler.fs,source:source,sourceType:source.Type,info:source.Info,
  bindings:q.familyBindings,graph:q.familyBindings.Graph,locals:maps.Clone(q.familyBindings.locals[f.Instance]),
  body:typedIRInterfaceInventoryCloneBody(f),sourceRoots:sourceRoots,roots:roots,frame:checked,consumed:map[typedIRRecoverSite]bool{},
  symbols:slices.Clone(p.Symbols),types:slices.Clone(p.Types),dynamic:slices.Clone(q.dynamic),
  dynamicRows:make([]typedIRDynamicType,len(q.dynamic)),boxed:maps.Clone(q.boxed)}
 r.sourceSpans,r.checked,r.uses,r.defs,r.selections=typedIRRecoverInterfaceEmissionSourceFacts(p,r.sourceRoots,source.Info)
 // The physical table clones follow the already shared inventory
 // snapshot representation. Presentation-only metadata has no
 // effect on a private ordinary finite data frame.
 r.body.readableGlobalOrigin=nil
 for j,row:=range r.types{
  r.types[j].Fields=slices.Clone(row.Fields)
  r.types[j].Params=slices.Clone(row.Params);r.types[j].Results=slices.Clone(row.Results)
 }
 for j,row:=range r.dynamic{
  if row==nil{continue}
  r.dynamicRows[j]=*row
  r.dynamicRows[j].Methods=slices.Clone(row.Methods)
  for k,m:=range row.Methods{r.dynamicRows[j].Methods[k].Index=slices.Clone(m.Index)}
 }
 // The single earlier data box and its evaluated sample were
 // authenticated by the full proof. Rejoin these exact two original
 // rows at each marked operation, without scanning the earlier frame.
 for at,op:=range checked.operations{
  if op.Op!=IRBox{continue}
  if r.box.owner!=nil||at.owner!=f||at.index==0||len(op.Inputs)!=1{return fail()}
  sample:=f.Blocks[at.block].Instrs[at.index-1]
  if len(sample.Results)!=1||sample.Results[0]!=op.Inputs[0]{return fail()}
  r.box,r.sample=at,typedIRRecoverSite{f,at.block,at.index-1}
  r.boxOp,r.sampleOp=typedIRInterfaceInventoryCloneInstruction(op),typedIRInterfaceInventoryCloneInstruction(sample)
 }
 if r.box.owner!=f||!r.planMatches(){return fail()}
 return r,nil
}

func(r *typedIRRecoverInterfaceEmission) consume(p *IRProgram,q *typedIRInterfacePlanner,s *typedIRRecoverPlan,k typedIRRecoverSite,i IRInstr)(ok bool){
 if r==nil||r.closed{return false}
 defer func(){if !ok{r.closed=true}}() // a failed marker cannot resume or publish
 if r.program!=p||r.planner!=q||r.plan!=s||s.program!=p||q.program!=p||q.familyBindings!=r.bindings||r.owner!=k.owner||r.consumed[k]||
    p.Function(k.owner.Symbol)!=k.owner||!typedIRRecoverExactInstruction(p,k,i)||
    !typedIRRecoverExactInstruction(p,r.box,r.boxOp)||!typedIRRecoverExactInstruction(p,r.sample,r.sampleOp){return false}
 checked:=r.frame.traps[k]
 if checked==nil||checked.site!=k||!reflect.DeepEqual(checked.instruction,i)||
    !reflect.DeepEqual(s.interfaceTrapSites[k],checked){return false}
 if checked.kind==typedIRRecoverInterfaceMapKey{
  if len(i.Places)!=1||i.Places[0]==0||int(i.Places[0])>=len(k.owner.Places)||
     !typedIRRecoverInterfaceFramePlace(r.frame,k.owner.Places[i.Places[0]]){return false}
 }
 r.consumed[k]=true
 return true
}

// The exact unreachable consumer is not another runtime trap. Its
// assertion marker must already have been consumed in this one
// private emission and the current marker and source consumer rows
// must still join the same checked frame receipt.
func(r *typedIRRecoverInterfaceEmission) consumeUnreachable(p *IRProgram,q *typedIRInterfacePlanner,s *typedIRRecoverPlan,k typedIRRecoverSite,i IRInstr)(ok bool){
 if r==nil||r.closed{return false}
 defer func(){if !ok{r.closed=true}}()
 if r.program!=p||r.planner!=q||r.plan!=s||s.program!=p||q.program!=p||q.familyBindings!=r.bindings||r.owner!=k.owner||
    r.consumed[k]||p.Function(k.owner.Symbol)!=k.owner||!typedIRRecoverExactInstruction(p,r.box,r.boxOp)||
    !typedIRRecoverExactInstruction(p,r.sample,r.sampleOp){return false}
 receipt:=r.frame.unreachable[k]
 live:=s.interfaceFrames[k.owner]
 if receipt==nil||live==nil||!reflect.DeepEqual(live.unreachable[k],receipt)||!r.consumed[receipt.assertion]||
    !reflect.DeepEqual(s.interfaceTrapSites[receipt.assertion],r.frame.traps[receipt.assertion])||
    !typedIRRecoverInterfaceUnreachableMatches(p,r.frame,receipt,k,i){return false}
 r.consumed[k]=true
 return true
}

// This is a linear custody check, not a second semantic frame proof.
// The private builder has no publishing side effect before this check.
// Each emission receives a new transaction; even a completed or
// failed transaction cannot be used for another marker/pass.
func(r *typedIRRecoverInterfaceEmission) finish(p *IRProgram,q *typedIRInterfacePlanner,s *typedIRRecoverPlan,f *IRFunction)bool{
 if r==nil{return true}
 if r.closed{return false};r.closed=true
 if p==nil||q==nil||s==nil||f==nil||r.program!=p||r.planner!=q||r.plan!=s||r.owner!=f||
    p.Compiler!=r.compiler||r.compiler.fs!=r.fileset||p.Function(f.Symbol)!=f||q.program!=p||q.inventoryPending||q.familyBindings!=r.bindings||
    r.bindings.Program!=p||r.bindings.Graph!=r.graph||!maps.Equal(r.locals,r.bindings.locals[f.Instance])||
    p.SourcePackage(f.Package)!=r.source||r.source.Type!=r.sourceType||!r.sourceType.Complete()||r.source.Info!=r.info||
    !r.planMatches()||len(r.consumed)!=len(r.frame.traps)+len(r.frame.unreachable){return false}
 for at:=range r.frame.traps{if !r.consumed[at]{return false}}
 for at:=range r.frame.unreachable{if !r.consumed[at]{return false}}
 physical:=*f;physical.readableGlobalOrigin=nil
 if !reflect.DeepEqual(physical,r.body)||
    !typedIRLoweredReceiverRootSnapshotsMatch(p,r.sourceRoots,r.roots){return false}
 spans,checked,uses,defs,selections:=typedIRRecoverInterfaceEmissionSourceFacts(p,r.sourceRoots,r.info)
 if !maps.Equal(spans,r.sourceSpans)||!maps.Equal(checked,r.checked)||!maps.Equal(uses,r.uses)||!maps.Equal(defs,r.defs)||!maps.Equal(selections,r.selections)||
    !slices.Equal(p.Symbols,r.symbols)||len(p.Types)!=len(r.types)||!maps.Equal(q.boxed,r.boxed)||
    !slices.Equal(q.dynamic,r.dynamic){return false}
 for j,row:=range p.Types{
  prior:=r.types[j]
  if row.Go!=prior.Go||!reflect.DeepEqual(row,prior){return false}
  for k,field:=range row.Fields{if field.Go!=prior.Fields[k].Go{return false}}
 }
 for j,row:=range q.dynamic{
  prior:=r.dynamicRows[j]
  if row==nil{continue}
  if row.Go!=prior.Go||!reflect.DeepEqual(*row,prior){return false}
 }
 return true
}
