package compiler

import (
 "fmt"
 "go/ast"
 "go/constant"
 "go/token"
 "go/types"
 "reflect"
)

// Only the view immediately consumed by an authenticated local default
// spread append is newly admitted by this feature. Keep independent view
// routes and the existing checked recovery emitter unchanged.
func(e irRustEmitter) defaultLocalSpreadTailViewSite(i IRInstr)bool{
 p,f:=e.p,e.fn
 if p==nil||f==nil||e.block==0||int(e.block)>=len(f.Blocks)||e.instructionIndex<0||
  e.instructionIndex+1>=len(f.Blocks[e.block].Instrs)||i.Op!=IRSliceView||
  i.BoundMask&^3!=0||len(i.Places)!=0||len(i.Results)!=1||len(i.Inputs)<1||
  !reflect.DeepEqual(f.Blocks[e.block].Instrs[e.instructionIndex],i){return false}
 consumer:=f.Blocks[e.block].Instrs[e.instructionIndex+1]
 if consumer.Op!=IRAppend||!consumer.Spread||consumer.Ellipsis||len(consumer.Inputs)!=2||
  consumer.Inputs[1]!=i.Results[0]||
  !typedIRDefaultLocalSpreadUniqueValue(f,i.Results[0],typedIRStaticCallablePosition{e.block,e.instructionIndex},typedIRStaticCallablePosition{e.block,e.instructionIndex+1}){return false}
 next:=e
 next.instructionIndex++
 return next.defaultLocalSpreadAppendSite(consumer)
}

// Reauthenticate the literal syntax and exact current physical constant.
// The stock Go target accepts these actual contextual int literals; do not
// infer another bound type or a wider operand family at this new site.
func(e irRustEmitter) defaultLocalSpreadTailViewLiteralBounds(i IRInstr)bool{
 p,f:=e.p,e.fn
 src:=p.SourcePackage(f.Package)
 if src==nil||src.Info==nil||f.Body==nil{return false}
 var view *ast.SliceExpr
 count:=0
 ast.Inspect(f.Body,func(n ast.Node)bool{
  if _,ok:=n.(*ast.FuncLit);ok{return false}
  x,ok:=n.(*ast.SliceExpr)
  if ok&&p.SpanNode(x)==i.Span{view=x;count++}
  return true
 })
 if count!=1||view==nil||view.Slice3||view.Max!=nil{return false}
 offset:=1
 var mask uint8
 for k,node:=range []ast.Expr{view.Low,view.High}{
  if node==nil{continue}
  mask|=1<<uint(k)
  lit,ok:=node.(*ast.BasicLit);if !ok||lit.Kind!=token.INT||offset>=len(i.Inputs){return false}
  tv,ok:=src.Info.Types[lit]
  if !ok||!tv.IsValue()||tv.Type==nil||!types.Identical(types.Default(tv.Type),types.Typ[types.Int])||
   tv.Value==nil||tv.Value.Kind()!=constant.Int{return false}
  parsed:=constant.MakeFromLiteral(lit.Value,token.INT,0)
  if parsed.Kind()!=constant.Int||!constant.Compare(parsed,token.EQL,tv.Value){return false}
  n,ok:=constant.Int64Val(parsed);if !ok||n<0{return false}
  id:=i.Inputs[offset];offset++
  if id==0||int(id)>=len(f.Values)||f.Values[id].ID!=id||f.Values[id].Span!=p.SpanNode(lit)||
   !typedIRMethodSiteIdentical(typedIRNoGrowthValueType(p,f,id),types.Typ[types.Int]){return false}
  defs:=0
  for _,block:=range f.Blocks{for j,row:=range block.Instrs{for _,v:=range row.Results{if v==id{
   defs++
   if block.ID!=e.block||j>=e.instructionIndex||row.Constant==nil||row.Constant.Kind()!=constant.Int||
    !constant.Compare(parsed,token.EQL,row.Constant)||
    !reflect.DeepEqual(row,IRInstr{Op:IRConst,Results:[]IRValueID{id},Type:f.Values[id].Type,Span:p.SpanNode(lit),Constant:row.Constant}){return false}
  }}}}
  if defs!=1{return false}
 }
 return mask==i.BoundMask&&offset==len(i.Inputs)
}

func(e irRustEmitter) defaultLocalSpreadTailViewBounds(i IRInstr,base string,bounds []string)(string,bool,error){
 if !e.defaultLocalSpreadTailViewSite(i){return "",false,nil}
 p,f:=e.p,e.fn
 // recoverInstruction already checks high/cap and low/high before
 // invoking memorySliceView for its proved success branch. Retain that
 // exact checked owner, never replace an unwind marker by process exit.
 if s:=e.recoverPlan;s!=nil{
  if s.program==p&&s.sliceIndexes!=nil{
   k:=s.site(e)
   if _,ok:=s.sliceIndexes.views[k];ok&&s.sliceIndexes.matchesView(p,k,i,false){return "",false,nil}
  }
  return "",true,fmt.Errorf("typed memory: checked local spread-tail view requires its Go bounds unwind owner")
 }
 if len(bounds)!=3||bounds[2]!="None"||!e.defaultLocalSpreadTailViewLiteralBounds(i){
  return "",true,fmt.Errorf("typed memory: checked local spread-tail view requires exact literal bounds")
 }
 // Process-exiting diagnostic requires the existing ordinary fatal
 // scope. Do not extend to a worker or other unprepared panic owner.
 for _,frame:=range p.Functions{
  if frame==nil{return "",true,fmt.Errorf("typed memory: checked local spread-tail view requires ordinary panic owner")}
  for _,block:=range frame.Blocks{for _,row:=range block.Instrs{
   if row.Op==IRGo||row.Op==IRGoMethod||row.Op==IRGoClosure||row.Op==IRGoIndirect{
    return "",true,fmt.Errorf("typed memory: checked local spread-tail view requires ordinary panic owner")
   }
  }}
 }
 if err:=typedIRPlainStringPanicScopeWithTransaction(p,e.interfaces,e.panicDeferContext,f);err!=nil{return "",true,err}
 // Sample both optional bounds and the current header exactly once.
 // Go checks high against capacity before low against high. Omitted
 // high uses this sampled header's current length, not its capacity.
 // This literal receipt cannot supply negative bounds, but preserve
 // the ordinary Go formatting order if a negative is encountered.
 code:="{ let go_view_base = &("+base+"); let go_view_low: Option<i64> = "+bounds[0]+"; let go_view_high: Option<i64> = "+bounds[1]+"; "+
  "let go_view_lo = go_view_low.unwrap_or(0i64); let go_view_hi = go_view_high.unwrap_or_else(|| go_view_base.len()); let go_view_cap = go_view_base.cap(); "+
  `let go_view_failure = if go_view_hi < 0 { Some(format!("panic: runtime error: slice bounds out of range [:{}]\n", go_view_hi)) } else if go_view_hi > go_view_cap { Some(format!("panic: runtime error: slice bounds out of range [:{}] with capacity {}\n", go_view_hi, go_view_cap)) } else if go_view_lo < 0 { Some(format!("panic: runtime error: slice bounds out of range [{}:]\n", go_view_lo)) } else if go_view_lo > go_view_hi { Some(format!("panic: runtime error: slice bounds out of range [{}:{}]\n", go_view_lo, go_view_hi)) } else { None }; `+
  `if let Some(go_view_message) = go_view_failure { crate::typed_ir_runtime::write_bytes(go_view_message.as_bytes()); std::process::exit(2); } go_view_base.view(go_view_low, go_view_high, None) }`
 return e.recursiveSliceWrap(i.Type,code),true,nil
}
