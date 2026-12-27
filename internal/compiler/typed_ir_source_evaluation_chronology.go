package compiler

import (
 "go/ast"
 "go/types"
 "reflect"
 "slices"
 "sort"
)

// Physical source occurrences are indexed once on the immutable
// checked frame index. Source ranges below are selected from actual
// source AST ownership, never inferred from the receiver SSA rows.
type typedIRCheckedSourceOccurrence struct{
 pos typedIRStaticCallablePosition
 span IRSpan
 op IROp
 term bool
}

func typedIRCheckedSourceSpanContains(parent,child IRSpan)bool{
 return parent.File!=0&&child.File==parent.File&&child.Start>=parent.Start&&child.End<=parent.End&&child.Start<child.End
}

func(ix *typedIRStaticCallableIndex) checkedSourceOccurrences(span IRSpan)[]typedIRCheckedSourceOccurrence{
 if ix==nil||ix.base==nil||ix.f==nil||span.File==0||span.Start>=span.End{return nil}
 if !ix.sourceChronologyBuilt{
  ix.sourceChronologyBuilt=true
  for _,block:=range ix.f.Blocks[1:]{
   for j,op:=range block.Instrs{
    if op.Span.File!=0&&op.Span.Start<op.Span.End{
     ix.sourceChronology=append(ix.sourceChronology,typedIRCheckedSourceOccurrence{typedIRStaticCallablePosition{block.ID,j},op.Span,op.Op,false})
    }
   }
   term:=block.Term
   if term.Span.File!=0&&term.Span.Start<term.Span.End{
    ix.sourceChronology=append(ix.sourceChronology,typedIRCheckedSourceOccurrence{typedIRStaticCallablePosition{block.ID,len(block.Instrs)},term.Span,IRInvalid,true})
   }
  }
  sort.Slice(ix.sourceChronology,func(a,b int)bool{
   x,y:=ix.sourceChronology[a].span,ix.sourceChronology[b].span
   if x.File!=y.File{return x.File<y.File};return x.Start<y.Start
  })
 }
 rows:=ix.sourceChronology
 begin:=sort.Search(len(rows),func(i int)bool{return rows[i].span.File>span.File||rows[i].span.File==span.File&&rows[i].span.Start>=span.Start})
 end:=sort.Search(len(rows),func(i int)bool{return rows[i].span.File>span.File||rows[i].span.File==span.File&&rows[i].span.Start>=span.End})
 result:=make([]typedIRCheckedSourceOccurrence,0,end-begin)
 for _,row:=range rows[begin:end]{if typedIRCheckedSourceSpanContains(span,row.span){result=append(result,row)}}
 return result
}

// This private chronology receipt is sealed by the real common source
// lowerer, not by a later static analysis of mutable IR. It independently
// preserves original checked source identity and complete physical frame
// ordering. It does not prove arbitrary receiver value, storage, target
// semantics, or effects: the existing source-origin/physical operand
// verifier must still independently authorize the selected receiver.
type typedIRLoweredReceiverSite struct{
 expression ast.Expr
 selector *ast.SelectorExpr
 ref typedIRCallableRef
 position typedIRStaticCallablePosition
 value,receiver IRValueID
}
type typedIRLoweredReceiverChronology struct{
 program *IRProgram
 bindings *typedIRInstanceBindings
 function *IRFunction
 instance *typedIRInstance
 source *Package
 info *types.Info
 roots []ast.Node
 sites map[IRValueID]typedIRLoweredReceiverSite
 body IRFunction
 symbols map[IRSymbolID]IRSymbol
}

// Record the actual checked source selection at its original
// physical constructor, before any later planning or graph expansion.
func(l *irASTLower) rememberLoweredReceiverChronology(n ast.Expr,ref typedIRCallableRef,result IRValueID){
 if l==nil||l.binding==nil||l.fn==nil||l.program==nil||l.p==nil||l.p.Info==nil||
    ref.Kind!=typedIRBoundMethod||ref.DynamicInterface||ref.Origin==nil||ref.Selection==nil||
    ref.ReceiverBase==nil||ref.Signature==nil||result==0{return}
 selector,ok:=ast.Unparen(n).(*ast.SelectorExpr)
 if !ok||selector.X!=ref.ReceiverBase||l.p.Info.Selections[selector]!=ref.Selection{return}
 block:=l.current();at:=typedIRStaticCallablePosition{l.cur,len(block.Instrs)-1}
 if at.index<0{return}
 i:=block.Instrs[at.index]
 if i.Op!=IRMethodRef||i.Span!=l.program.SpanNode(n)||len(i.Results)!=1||i.Results[0]!=result||
    len(i.Inputs)!=1||i.Inputs[0]==0{return}
 if l.receiverChronologySites==nil{l.receiverChronologySites=map[IRValueID]typedIRLoweredReceiverSite{}}
 if _,exists:=l.receiverChronologySites[result];exists{l.receiverChronologyInvalid=true;return}
 ref.ReceiverPath=slices.Clone(ref.ReceiverPath)
 l.receiverChronologySites[result]=typedIRLoweredReceiverSite{expression:n,selector:selector,ref:ref,position:at,value:result,receiver:i.Inputs[0]}
}

// The successful original checked body is sealed once, after its
// actual source lowering. The existing common interface inventory
// owns a complete nested-slice physical clone helper; reuse that
// representation, but retain our different source origin/owner and
// never reconstruct or reseal the receipt from later mutable IR.
func(l *irASTLower) sealLoweredReceiverChronology(){
 if l==nil||l.binding==nil||l.program==nil||l.fn==nil||l.receiverChronologyInvalid||len(l.receiverChronologySites)==0{return}
 b,p,f:=l.binding,l.program,l.fn
 if b.Program!=p||b.Graph==nil||p.Function(f.Symbol)!=f||len(f.Blocks)<2||len(f.Places)==0||b.receiverChronology[f]!=nil{return}
 source,inst,roots:=typedIRMethodSiteSourceRoots(b,f)
 if source==nil||source!=l.p||inst==nil||source.Info==nil||len(roots)==0{return}
 o:=&typedIRLoweredReceiverChronology{program:p,bindings:b,function:f,instance:inst,source:source,info:source.Info,
  roots:slices.Clone(roots),sites:map[IRValueID]typedIRLoweredReceiverSite{},symbols:map[IRSymbolID]IRSymbol{}}
 rememberSymbol:=func(id IRSymbolID)bool{
  if id==0{return true}
  if int(id)>=len(p.Symbols)||p.Symbols[id].ID!=id{return false}
  o.symbols[id]=p.Symbols[id];return true
 }
 if !rememberSymbol(f.Symbol)||!rememberSymbol(f.Receiver){return}
 for _,ids:=range [][]IRSymbolID{f.Params,f.Results,f.Locals,f.Captures,f.CapturedCells}{for _,id:=range ids{if !rememberSymbol(id){return}}}
 for _,place:=range f.Places[1:]{if !rememberSymbol(place.Symbol){return}}
 for _,block:=range f.Blocks[1:]{for _,op:=range block.Instrs{if !rememberSymbol(op.Symbol){return}}}
 for value,row:=range l.receiverChronologySites{
  at:=row.position
  if at.block==0||int(at.block)>=len(f.Blocks)||at.index<0||at.index>=len(f.Blocks[at.block].Instrs){return}
  i:=f.Blocks[at.block].Instrs[at.index]
  if i.Op!=IRMethodRef||len(i.Results)!=1||i.Results[0]!=value||len(i.Inputs)!=1||i.Inputs[0]!=row.receiver{return}
  o.sites[value]=row
 }
 o.body=typedIRInterfaceInventoryCloneBody(f)
 // Presentation-specific metadata is not part of physical lowering
 // chronology and cannot invalidate an otherwise identical body.
 o.body.readableGlobalOrigin=nil
 if b.receiverChronology==nil{b.receiverChronology=map[*IRFunction]*typedIRLoweredReceiverChronology{}}
 b.receiverChronology[f]=o
}

// Rejoin the selected receiver to original source and the complete
// original frame physical chronology. Independent receiver value/Place
// and source-event proofs still run; this is the additional protection
// against an intact local receiver window or a surrounding source store,
// declaration, or conditional edge moved after real checked lowering.
func typedIRCheckedLoweredReceiverChronology(ix *typedIRStaticCallableIndex,selected ast.Expr,ref typedIRCallableRef,ctor IRInstr,formation typedIRStaticCallablePosition)bool{
 if ix==nil||ix.bindings==nil||ix.bindings.Graph==nil||ix.p==nil||ix.f==nil||ix.base==nil||selected==nil||
    !ix.matches(ix.bindings,ix.f)||len(ctor.Results)!=1||len(ctor.Inputs)!=1||!ix.instructionAt(formation,ctor){return false}
 b,p,f:=ix.bindings,ix.p,ix.f
 o:=b.receiverChronology[f]
 if o==nil||o.bindings!=b||o.program!=p||o.function!=f||o.instance!=b.Graph.Instance(f.Instance)||
    o.source==nil||o.source!=ix.base.source||o.info==nil||o.info!=ix.base.source.Info||!ix.base.frame[selected]{return false}
 source,inst,roots:=typedIRMethodSiteSourceRoots(b,f)
 if source!=o.source||inst!=o.instance||!slices.Equal(roots,o.roots){return false}
 row,ok:=o.sites[ctor.Results[0]]
 if !ok||row.value!=ctor.Results[0]||row.receiver!=ctor.Inputs[0]||row.position!=formation||
    row.expression!=selected||row.selector!=ast.Unparen(selected)||source.Info.Selections[row.selector]!=ref.Selection||
    !typedIRSameBoundMethodRef(row.ref,ref){return false}
 actual,ok:=b.Graph.Resolve(f.Instance,row.selector)
 if !ok||!typedIRSameBoundMethodRef(actual,row.ref){return false}
 for id,saved:=range o.symbols{if id==0||int(id)>=len(p.Symbols)||p.Symbols[id]!=saved{return false}}
 physical:=*f;physical.readableGlobalOrigin=nil
 return reflect.DeepEqual(physical,o.body)
}
