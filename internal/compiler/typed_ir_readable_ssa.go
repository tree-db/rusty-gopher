package compiler

import (
 "fmt"
 "strings"
)

// These are presentation-only local Rust SSA declarations. The actual
// region proof already authenticates the original CFG definition/use
// dominance. Lexical containment and emission order are additional
// requirements; an uncertain row retains the old mutable predeclaration.
type typedIRReadableSSAScope struct{start,end int}
type typedIRReadableSSAFrame struct{
 kind typedIRReadableRegionEventKind
 block IRBlockID
 parent,current int
 otherwise bool
}
type typedIRReadableSSABinding struct{
 eligible,declared bool
 block IRBlockID
 instruction int
 op IROp
 span IRSpan
 typ IRTypeID
 rustType string
}
type typedIRReadableSSACapture struct{
 id IRValueID
 count int
 invalid bool
 expression,baseline,name string
}
type typedIRReadableSSAPlan struct{
 owner *IRFunction
 bindings []typedIRReadableSSABinding
 active *typedIRReadableSSACapture
}

func typedIRReadableSSAScopes(fn *IRFunction,region *typedIRReadableRegionPlan)([]typedIRReadableSSAScope,[]int,[]int,bool){
 scopes:=[]typedIRReadableSSAScope{{},{start:-1,end:len(region.events)+1}}
 blockScope:=make([]int,len(fn.Blocks))
 blockEvent:=make([]int,len(fn.Blocks))
 current:=1
 var frames []typedIRReadableSSAFrame
 open:=func(kind typedIRReadableRegionEventKind,block IRBlockID,position int){
  next:=len(scopes)
  scopes=append(scopes,typedIRReadableSSAScope{start:position,end:-1})
  frames=append(frames,typedIRReadableSSAFrame{kind:kind,block:block,parent:current,current:next})
  current=next
 }
 close:=func(kind typedIRReadableRegionEventKind,block IRBlockID,position int)bool{
  if len(frames)==0{return false}
  frame:=frames[len(frames)-1]
  if frame.kind!=kind||frame.block!=block||frame.current!=current||
   kind==typedIRReadableRegionIf&&!frame.otherwise{return false}
  scopes[current].end=position
  current=frame.parent
  frames=frames[:len(frames)-1]
  return true
 }
 for position,event:=range region.events{
  if event.block==0||int(event.block)>=len(fn.Blocks){return nil,nil,nil,false}
  switch event.kind{
  case typedIRReadableRegionBlock:
   if blockScope[event.block]!=0||fn.Blocks[event.block].ID!=event.block{return nil,nil,nil,false}
   blockScope[event.block]=current
   blockEvent[event.block]=position
  case typedIRReadableRegionIf:
   if position==0||region.events[position-1].kind!=typedIRReadableRegionBlock||
    region.events[position-1].block!=event.block||fn.Blocks[event.block].Term.Kind!=IRBranch{return nil,nil,nil,false}
   open(event.kind,event.block,position)
  case typedIRReadableRegionElse:
   if len(frames)==0{return nil,nil,nil,false}
   frame:=&frames[len(frames)-1]
   if frame.kind!=typedIRReadableRegionIf||frame.block!=event.block||frame.otherwise||frame.current!=current{return nil,nil,nil,false}
   scopes[current].end=position
   current=len(scopes)
   scopes=append(scopes,typedIRReadableSSAScope{start:position,end:-1})
   frame.current=current
   frame.otherwise=true
  case typedIRReadableRegionEnd:
   if !close(typedIRReadableRegionIf,event.block,position){return nil,nil,nil,false}
  case typedIRReadableRegionLoop:
   open(event.kind,event.block,position)
  case typedIRReadableRegionLoopEnd:
   if !close(typedIRReadableRegionLoop,event.block,position){return nil,nil,nil,false}
  case typedIRReadableRegionBody:
   if len(frames)==0||frames[len(frames)-1].kind!=typedIRReadableRegionLoop||frames[len(frames)-1].block!=event.block{return nil,nil,nil,false}
   open(event.kind,event.block,position)
  case typedIRReadableRegionBodyEnd:
   if !close(typedIRReadableRegionBody,event.block,position){return nil,nil,nil,false}
  case typedIRReadableRegionContinue,typedIRReadableRegionBreak,typedIRReadableRegionBodyExit:
   // The prior exact region edge/action proof owns these transfers;
   // they do not contain any evaluated SSA operands.
  default:return nil,nil,nil,false
  }
 }
 if current!=1||len(frames)!=0{return nil,nil,nil,false}
 for _,scope:=range scopes[1:]{if scope.end<scope.start{return nil,nil,nil,false}}
 for _,scope:=range blockScope[1:]{if scope==0{return nil,nil,nil,false}}
 return scopes,blockScope,blockEvent,true
}
func typedIRReadableSSASingleOp(op IROp)bool{
 switch op{
 case IRConst,IRDeclare,IRZero,IRLoad,IRUnary,IRBinary:return true
 }
 return false
}

func planTypedIRReadableSSA(p *IRProgram,fn *IRFunction,region *typedIRReadableRegionPlan)*typedIRReadableSSAPlan{
 if p==nil||fn==nil||region==nil||region.program!=p||region.owner!=fn||len(fn.Values)==0{return nil}
 scopes,blockScope,blockEvent,ok:=typedIRReadableSSAScopes(fn,region)
 if !ok{return nil}
 plan:=&typedIRReadableSSAPlan{owner:fn,bindings:make([]typedIRReadableSSABinding,len(fn.Values))}
 // The existing scalar region proof excludes address and pointer-value
 // operands hidden in places, callables or select cases. Check that
 // boundary again before using explicit instruction/terminator inputs.
 for _,place:=range fn.Places[1:]{
  if place.Kind!=IRPlaceSymbol||place.Parent!=0||place.Base!=0||place.Index!=0{return nil}
 }
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{
   if op.Callee!=0||op.Receiver!=0||op.DeclaringReceiver!=0||len(op.SelectCases)!=0{return nil}
   for _,id:=range op.Results{
    if id==0||int(id)>=len(plan.bindings)||plan.bindings[id].block!=0{return nil}
    value:=fn.Values[id]
    if value.ID!=id{return nil}
    eligible:=len(op.Results)==1&&typedIRReadableSSASingleOp(op.Op)&&
     (typedIRReadableScalarType(p,value.Type)||typedIRReadableUntypedBool(p,value.Type))
    plan.bindings[id]=typedIRReadableSSABinding{eligible:eligible,block:block.ID,instruction:index,op:op.Op,span:op.Span,typ:value.Type}
   }
  }
 }
 for _,row:=range plan.bindings[1:]{if row.block==0{return nil}}
 use:=func(id IRValueID,block IRBlockID,index int)bool{
  if id==0||int(id)>=len(plan.bindings){return false}
  row:=&plan.bindings[id]
  d,u:=scopes[blockScope[row.block]],scopes[blockScope[block]]
  // Lexical order is separate from CFG domination. A header value,
  // for instance, may dominate a latch but be inside the labeled
  // body that is exited before the latch executes.
  if d.start>u.start||u.end>d.end||
   blockEvent[row.block]>blockEvent[block]||row.block==block&&row.instruction>=index{
   row.eligible=false
  }
  return true
 }
 for _,block:=range fn.Blocks[1:]{
  for index,op:=range block.Instrs{for _,id:=range op.Inputs{if !use(id,block.ID,index){return nil}}}
  for _,id:=range block.Term.Inputs{if !use(id,block.ID,len(block.Instrs)){return nil}}
 }
 for _,row:=range plan.bindings[1:]{if row.eligible{return plan}}
 return nil
}

// The actual original prelude computes the type and zero exactly once.
// Only a subsequently authenticated actual single-expression occurrence
// may omit that corresponding prelude row.
func(p *typedIRReadableSSAPlan) prepare(id IRValueID,typ string){
 if p==nil||id==0||int(id)>=len(p.bindings)||!p.bindings[id].eligible{return}
 p.bindings[id].rustType=typ
}
func(p *typedIRReadableSSAPlan) matches(fn *IRFunction,block IRBlockID,index int,op IRInstr,id IRValueID)bool{
 if p==nil||fn!=p.owner||id==0||int(id)>=len(p.bindings)||block==0||int(block)>=len(fn.Blocks)||
  index<0||index>=len(fn.Blocks[block].Instrs)||len(op.Results)!=1||op.Results[0]!=id{return false}
 row:=p.bindings[id]
 actual:=fn.Blocks[block].Instrs[index]
 if !row.eligible||row.block!=block||row.instruction!=index||row.op!=op.Op||row.span!=op.Span||
  row.typ!=fn.Values[id].Type||actual.Op!=op.Op||actual.Span!=op.Span||actual.Type!=op.Type||
  actual.Token!=op.Token||actual.Symbol!=op.Symbol||
  len(actual.Results)!=1||actual.Results[0]!=id||len(actual.Inputs)!=len(op.Inputs)||len(actual.Places)!=len(op.Places){return false}
 for i,value:=range actual.Inputs{if value!=op.Inputs[i]{return false}}
 for i,place:=range actual.Places{if place!=op.Places[i]{return false}}
 return true
}
func(p *typedIRReadableSSAPlan) begin(fn *IRFunction,block IRBlockID,index int,op IRInstr){
 p.active=nil
 if len(op.Results)!=1{return}
 id:=op.Results[0]
 if !p.matches(fn,block,index,op,id)||p.bindings[id].declared||p.bindings[id].rustType==""{return}
 p.active=&typedIRReadableSSACapture{id:id}
}
func(p *typedIRReadableSSAPlan) observeSingle(fn *IRFunction,block IRBlockID,index int,op IRInstr,name,expr,baseline string){
 if p.active==nil{return}
 c:=p.active
 c.count++
 if c.count!=1||!p.matches(fn,block,index,op,c.id)||name!=fmt.Sprintf("t_%d",c.id)||expr==""{
  c.invalid=true
  return
 }
 c.name,c.expression,c.baseline=name,expr,baseline
}
func(p *typedIRReadableSSAPlan) finish(fn *IRFunction,block IRBlockID,index int,op IRInstr,baseline string)string{
 c:=p.active
 p.active=nil
 if c==nil||c.invalid||c.count!=1||!p.matches(fn,block,index,op,c.id)||
  p.bindings[c.id].declared||p.bindings[c.id].rustType==""||baseline!=c.baseline{return baseline}
 row:=&p.bindings[c.id]
 row.declared=true
 return fmt.Sprintf("let %s: %s = %s;\n",c.name,row.rustType,c.expression)
}

// Assemble typed prelude rows and the once-rendered ordinary function
// segments. There is no textual substitution of instructions or second
// code generation. Any unmarked candidate retains the original row.
func(p *typedIRReadableSSAPlan) assemble(raw string,start int,prelude []string)(string,error){
 if p==nil||p.active!=nil||start<0||start>len(raw)||len(prelude)!=len(p.bindings){
  return "",fmt.Errorf("invalid readable SSA prelude custody")
 }
 var out strings.Builder
 out.WriteString(raw[:start])
 for id,row:=range p.bindings[1:]{
  if prelude[id+1]==""{return "",fmt.Errorf("missing exact readable SSA prelude row")}
  if !row.declared{out.WriteString(prelude[id+1])}
 }
 out.WriteString(raw[start:])
 return out.String(),nil
}
